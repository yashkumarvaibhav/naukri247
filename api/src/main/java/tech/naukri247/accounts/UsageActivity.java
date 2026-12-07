package tech.naukri247.accounts;

import java.sql.Date;
import java.sql.Timestamp;
import java.time.Duration;
import java.time.Instant;
import java.time.LocalDate;
import java.time.ZoneId;
import java.util.HashSet;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import org.springframework.core.env.Environment;
import org.springframework.dao.DataAccessException;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.stereotype.Service;
import org.springframework.transaction.TransactionDefinition;
import org.springframework.transaction.support.TransactionTemplate;

/**
 * Opt-in Jobs activity. Collection is off until {@code NAUKRI247_USAGE_ACTIVITY_COLLECTION} is
 * true. A row is the account and one IST day. The account and the day both come from the server.
 *
 * <p>A beat is written only after the same insert the collector uses has succeeded. A known failure
 * of that insert is a gap, and a day that contains a gap stays unobserved. The collection-start
 * marker is written once and is not moved when old beats expire.
 *
 * <p>Consent stores the recording generation it was given. That generation row is omitted from the
 * logical backup. After restore the application mints a newer generation, so the restored choice
 * does not match and recording stays off until the account opts in again.
 *
 * <p>DAU, WAU and MAU end on the latest IST day that has already ended. The current day stays open
 * and is never reported as zero. A window is measured only when every day in it was closed by the
 * server. A fully observed count of zero stays zero. DAU/MAU is undefined when that MAU is zero.
 */
@Service
public class UsageActivity {
  static final String PROPERTY = "NAUKRI247_USAGE_ACTIVITY_COLLECTION";
  static final ZoneId IST = AdminOverview.IST;
  static final Duration MAX_GAP = Duration.ofMinutes(25);
  static final int RETENTION_DAYS = 45;

  /** Test seam. Runs inside the write transaction after the insert and before commit. */
  static volatile Runnable afterInsert;

  /** Test seam. Runs immediately before the activity insert, including the collector probe. */
  static volatile Runnable beforeWrite;

  /** Test seam. Runs at the start of a summary read. */
  static volatile Runnable beforeSummary;

  /**
   * Test seam. Runs after the observed-day read and before the 1/7/30 counts, inside one snapshot.
   */
  static volatile Runnable betweenUsageReads;

  private final Accounts accounts;
  private final Environment environment;

  UsageActivity(Accounts accounts, Environment environment) {
    this.accounts = accounts;
    this.environment = environment;
  }

  public record Preference(boolean enabled, boolean collectionEnabled) {}

  boolean enabled() {
    return Boolean.TRUE.equals(environment.getProperty(PROPERTY, Boolean.class, false));
  }

  Preference load(String token) {
    return accounts.transaction(
        () -> {
          long id = accounts.session(token, true).user().id();
          return new Preference(optedIn(id), enabled());
        });
  }

  Preference save(String token, boolean enabled) {
    return accounts.transaction(
        () -> {
          long id = accounts.session(token, true).user().id();
          lockUser(id);
          if (enabled) {
            long generation = currentGeneration();
            accounts.db.update(
                """
                INSERT INTO app.usage_activity_consent (user_id, opted_in_at, generation)
                VALUES (?, ?, ?)
                ON CONFLICT (user_id) DO UPDATE
                SET generation = EXCLUDED.generation,
                    opted_in_at = CASE
                      WHEN app.usage_activity_consent.generation = EXCLUDED.generation
                      THEN app.usage_activity_consent.opted_in_at
                      ELSE EXCLUDED.opted_in_at
                    END
                """,
                id,
                accounts.now(),
                generation);
          } else {
            deleteAccount(id);
          }
          return new Preference(optedIn(id), enabled());
        });
  }

  /**
   * Records today when collection is on and the account's opt-in matches the current generation.
   * The user row lock serializes this insert with withdrawal and account deletion.
   */
  void record(String token) {
    accounts.transaction(
        () -> {
          long id = accounts.session(token, true).user().id();
          if (!enabled()) return null;
          lockUser(id);
          LocalDate day = LocalDate.ofInstant(accounts.clock.instant(), IST);
          writeActivity(id, day);
          var seam = afterInsert;
          if (seam != null) seam.run();
          return null;
        });
  }

  void deleteAccount(long id) {
    accounts.db.update("DELETE FROM app.usage_activity_days WHERE user_id=?", id);
    accounts.db.update("DELETE FROM app.usage_activity_consent WHERE user_id=?", id);
  }

  /**
   * While collection is on, runs the activity insert and records a beat only if that insert
   * succeeds. A failure is a gap, so a healthy timer cannot close the day as a measured zero.
   */
  @Scheduled(fixedDelayString = "PT10M", initialDelayString = "PT1M")
  public void heartbeat() {
    if (enabled()) {
      try {
        accounts.transaction(
            () -> {
              intakeProbe();
              return null;
            });
      } catch (DataAccessException failure) {
        noteIntakeFailure();
      }
    }
    maintain();
  }

  void maintain() {
    closeCompletedDays(accounts.clock.instant());
    expire();
  }

  public void expire() {
    LocalDate today = LocalDate.ofInstant(accounts.clock.instant(), IST);
    LocalDate keepFrom = today.minusDays(RETENTION_DAYS);
    accounts.db.update(
        "DELETE FROM app.usage_activity_days WHERE activity_day < ?", Date.valueOf(keepFrom));
    accounts.db.update(
        "DELETE FROM app.usage_observed_days WHERE activity_day < ?", Date.valueOf(keepFrom));
    Instant beatsFrom = keepFrom.atStartOfDay(IST).toInstant().minus(MAX_GAP);
    accounts.db.update(
        "DELETE FROM app.usage_collection_beats WHERE beat_at < ?", Timestamp.from(beatsFrom));
    accounts.db.update(
        "DELETE FROM app.usage_intake_gaps WHERE gap_at < ?", Timestamp.from(beatsFrom));
  }

  /** Records a known intake failure. A later successful probe does not erase it. */
  void noteIntakeFailure() {
    try {
      accounts.db.update(
          "INSERT INTO app.usage_intake_gaps (gap_at) VALUES (?) ON CONFLICT DO NOTHING",
          accounts.now());
    } catch (DataAccessException ignored) {
      // The database that cannot store the gap also cannot store a covering beat.
    }
  }

  Map<String, Object> summary(Instant now) {
    var seam = beforeSummary;
    if (seam != null) seam.run();
    LocalDate openDay = LocalDate.ofInstant(now, IST);
    LocalDate reportDay = openDay.minusDays(1);
    LocalDate wauStart = reportDay.minusDays(6);
    LocalDate mauStart = reportDay.minusDays(29);
    var manager = accounts.tx.getTransactionManager();
    if (manager == null) throw new IllegalStateException("usage snapshot unavailable");
    var snapshot = new TransactionTemplate(manager);
    snapshot.setIsolationLevel(TransactionDefinition.ISOLATION_REPEATABLE_READ);
    snapshot.setReadOnly(true);
    var read =
        snapshot.execute(
            status -> {
              var observed = new HashSet<>(observedDays(mauStart, reportDay));
              var pause = betweenUsageReads;
              if (pause != null) pause.run();
              return new Snapshot(
                  observed, windowCounts(mauStart, wauStart, reportDay), collectionStartedAt());
            });
    if (read == null) throw new IllegalStateException("usage snapshot unavailable");
    var body = new LinkedHashMap<String, Object>();
    body.put("population", "opt_in_jobs_open");
    body.put("collectionStartedAt", read.startedAt());
    body.put("reportDay", reportDay.toString());
    body.put("openDay", openDay.toString());
    body.put(
        "windows",
        Map.of(
            "dau", window(reportDay, reportDay, 1),
            "wau", window(wauStart, reportDay, 7),
            "mau", window(mauStart, reportDay, 30)));
    var dau = count(reportDay, reportDay, read.observed(), read.counts()[0]);
    var wau = count(wauStart, reportDay, read.observed(), read.counts()[1]);
    var mau = count(mauStart, reportDay, read.observed(), read.counts()[2]);
    body.put("dau", dau);
    body.put("wau", wau);
    body.put("mau", mau);
    body.put("dauOverMau", ratio(dau, mau));
    return body;
  }

  private void intakeProbe() {
    // No account has id 0, so the insert runs and matches no consent row.
    writeActivity(0, LocalDate.ofInstant(accounts.clock.instant(), IST));
    noteIntakeSuccess();
  }

  private int writeActivity(long user, LocalDate day) {
    var probe = beforeWrite;
    if (probe != null) probe.run();
    return accounts.db.update(
        """
        INSERT INTO app.usage_activity_days (user_id, activity_day)
        SELECT c.user_id, ? FROM app.usage_activity_consent c
        WHERE c.user_id = ?
          AND c.generation = (SELECT generation FROM app.usage_recording_generation WHERE id)
        ON CONFLICT DO NOTHING
        """,
        Date.valueOf(day),
        user);
  }

  private void noteIntakeSuccess() {
    Timestamp at = accounts.now();
    accounts.db.update(
        "INSERT INTO app.usage_collection_beats (beat_at) VALUES (?) ON CONFLICT DO NOTHING", at);
    rememberStart(at);
  }

  private void rememberStart(Timestamp at) {
    accounts.db.update(
        """
        INSERT INTO app.usage_collection_start (id, started_at) VALUES (true, ?)
        ON CONFLICT (id) DO NOTHING
        """,
        at);
  }

  private void rememberEarliestBeat() {
    accounts.db.update(
        """
        INSERT INTO app.usage_collection_start (id, started_at)
        SELECT true, min(beat_at) FROM app.usage_collection_beats
        HAVING min(beat_at) IS NOT NULL
        ON CONFLICT (id) DO NOTHING
        """);
  }

  private long currentGeneration() {
    var existing =
        accounts.db.query(
            "SELECT generation FROM app.usage_recording_generation WHERE id",
            (rs, row) -> rs.getLong(1));
    if (!existing.isEmpty()) return existing.get(0);
    Long highest =
        accounts.db.queryForObject(
            "SELECT max(generation) FROM app.usage_activity_consent", Long.class);
    long next = highest == null ? 1L : highest + 1L;
    accounts.db.update(
        """
        INSERT INTO app.usage_recording_generation (id, generation) VALUES (true, ?)
        ON CONFLICT (id) DO NOTHING
        """,
        next);
    var stored =
        accounts.db.query(
            "SELECT generation FROM app.usage_recording_generation WHERE id",
            (rs, row) -> rs.getLong(1));
    if (stored.isEmpty()) throw new IllegalStateException("usage generation missing");
    return stored.get(0);
  }

  private void closeCompletedDays(Instant now) {
    LocalDate openDay = LocalDate.ofInstant(now, IST);
    LocalDate lastEnded = openDay.minusDays(1);
    LocalDate first = openDay.minusDays(RETENTION_DAYS);
    if (lastEnded.isBefore(first)) return;
    Instant from = first.atStartOfDay(IST).toInstant().minus(MAX_GAP);
    Instant to = openDay.atStartOfDay(IST).toInstant().plus(MAX_GAP);
    List<Instant> beats = beatsBetween(from, to);
    List<Instant> gaps = gapsBetween(from, to);
    var already = new HashSet<>(observedDays(first, lastEnded));
    for (LocalDate day = first; !day.isAfter(lastEnded); day = day.plusDays(1)) {
      if (already.contains(day)) continue;
      Instant start = day.atStartOfDay(IST).toInstant();
      Instant end = day.plusDays(1).atStartOfDay(IST).toInstant();
      if (!covered(start, end, beats, gaps)) continue;
      accounts.db.update(
          """
          INSERT INTO app.usage_observed_days (activity_day) VALUES (?) ON CONFLICT DO NOTHING
          """,
          Date.valueOf(day));
    }
    rememberEarliestBeat();
  }

  private List<LocalDate> observedDays(LocalDate start, LocalDate end) {
    return accounts.db.query(
        """
        SELECT activity_day FROM app.usage_observed_days
        WHERE activity_day BETWEEN ? AND ? ORDER BY activity_day
        """,
        (rs, n) -> rs.getObject(1, LocalDate.class),
        Date.valueOf(start),
        Date.valueOf(end));
  }

  private List<Instant> beatsBetween(Instant start, Instant end) {
    return accounts.db.query(
        """
        SELECT beat_at FROM app.usage_collection_beats
        WHERE beat_at >= ? AND beat_at <= ? ORDER BY beat_at
        """,
        (rs, n) -> rs.getTimestamp(1).toInstant(),
        Timestamp.from(start),
        Timestamp.from(end));
  }

  private List<Instant> gapsBetween(Instant start, Instant end) {
    return accounts.db.query(
        """
        SELECT gap_at FROM app.usage_intake_gaps
        WHERE gap_at >= ? AND gap_at < ? ORDER BY gap_at
        """,
        (rs, n) -> rs.getTimestamp(1).toInstant(),
        Timestamp.from(start),
        Timestamp.from(end));
  }

  static boolean covered(Instant start, Instant end, List<Instant> beats, List<Instant> gaps) {
    for (Instant gap : gaps) {
      if (!gap.isBefore(start) && gap.isBefore(end)) return false;
    }
    int anchor = -1;
    for (int i = 0; i < beats.size(); i++) {
      Instant beat = beats.get(i);
      if (beat.isAfter(start)) break;
      Duration lead = Duration.between(beat, start);
      if (!lead.isNegative() && lead.compareTo(MAX_GAP) <= 0) anchor = i;
    }
    if (anchor < 0) return false;
    for (int i = anchor; i < beats.size(); i++) {
      if (i > anchor) {
        Duration gap = Duration.between(beats.get(i - 1), beats.get(i));
        if (gap.compareTo(MAX_GAP) > 0) return false;
      }
      Instant beat = beats.get(i);
      if (beat.isBefore(end)) continue;
      Duration tail = Duration.between(end, beat);
      return !tail.isNegative() && tail.compareTo(MAX_GAP) <= 0;
    }
    return false;
  }

  private long[] windowCounts(LocalDate mauStart, LocalDate wauStart, LocalDate reportDay) {
    var counts =
        accounts.db.queryForObject(
            """
            SELECT
              count(DISTINCT user_id) FILTER (WHERE activity_day = ?),
              count(DISTINCT user_id) FILTER (WHERE activity_day BETWEEN ? AND ?),
              count(DISTINCT user_id) FILTER (WHERE activity_day BETWEEN ? AND ?)
            FROM app.usage_activity_days
            WHERE activity_day BETWEEN ? AND ?
            """,
            (rs, row) -> new long[] {rs.getLong(1), rs.getLong(2), rs.getLong(3)},
            Date.valueOf(reportDay),
            Date.valueOf(wauStart),
            Date.valueOf(reportDay),
            Date.valueOf(mauStart),
            Date.valueOf(reportDay),
            Date.valueOf(mauStart),
            Date.valueOf(reportDay));
    return counts == null ? new long[] {0, 0, 0} : counts;
  }

  private Map<String, Object> count(
      LocalDate start, LocalDate end, HashSet<LocalDate> observed, long total) {
    LocalDate day = start;
    while (!day.isAfter(end)) {
      if (!observed.contains(day)) return Map.of("status", "missing");
      day = day.plusDays(1);
    }
    var measured = new LinkedHashMap<String, Object>();
    measured.put("status", "measured");
    measured.put("count", total);
    return measured;
  }

  private static Map<String, Object> ratio(Map<String, Object> dau, Map<String, Object> mau) {
    if (!"measured".equals(dau.get("status")) || !"measured".equals(mau.get("status"))) {
      return Map.of("status", "missing");
    }
    long denominator = ((Number) mau.get("count")).longValue();
    if (denominator == 0) return Map.of("status", "undefined", "reason", "zero_denominator");
    var measured = new LinkedHashMap<String, Object>();
    measured.put("status", "measured");
    measured.put("numerator", ((Number) dau.get("count")).longValue());
    measured.put("denominator", denominator);
    return measured;
  }

  private String collectionStartedAt() {
    var rows =
        accounts.db.query(
            "SELECT started_at FROM app.usage_collection_start WHERE id",
            (rs, row) -> rs.getTimestamp(1).toInstant().toString());
    return rows.isEmpty() ? null : rows.get(0);
  }

  private boolean optedIn(long id) {
    return Boolean.TRUE.equals(
        accounts.db.queryForObject(
            """
            SELECT EXISTS (
              SELECT 1 FROM app.usage_activity_consent c
              JOIN app.usage_recording_generation g ON g.generation = c.generation
              WHERE c.user_id = ?)
            """,
            Boolean.class,
            id));
  }

  private void lockUser(long id) {
    accounts.db.queryForObject("SELECT id FROM app.users WHERE id=? FOR UPDATE", Long.class, id);
  }

  private static Map<String, Object> window(LocalDate start, LocalDate end, int days) {
    var row = new LinkedHashMap<String, Object>();
    row.put("start", start.toString());
    row.put("end", end.toString());
    row.put("days", days);
    return row;
  }

  /** A usage read failure leaves the rest of the owner response in place. */
  static Map<String, Object> orNull(UsageActivity usage, Instant now) {
    try {
      return usage.summary(now);
    } catch (RuntimeException e) {
      return null;
    }
  }

  private record Snapshot(HashSet<LocalDate> observed, long[] counts, String startedAt) {}
}
