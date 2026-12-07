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
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.stereotype.Service;

/**
 * Opt-in Jobs activity. Collection is off until {@code NAUKRI247_USAGE_ACTIVITY_COLLECTION} is
 * true. A row is the account and one IST day. The account and the day both come from the server.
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

  /** Test seam. Runs at the start of a summary read. */
  static volatile Runnable beforeSummary;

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
            accounts.db.update(
                """
                INSERT INTO app.usage_activity_consent (user_id, opted_in_at)
                VALUES (?, ?) ON CONFLICT (user_id) DO NOTHING
                """,
                id,
                accounts.now());
          } else {
            deleteAccount(id);
          }
          return new Preference(optedIn(id), enabled());
        });
  }

  /**
   * Records today when collection is on and the account is still opted in. The user row lock
   * serializes this insert with withdrawal and account deletion.
   */
  void record(String token) {
    accounts.transaction(
        () -> {
          long id = accounts.session(token, true).user().id();
          if (!enabled()) return null;
          lockUser(id);
          LocalDate day = LocalDate.ofInstant(accounts.clock.instant(), IST);
          accounts.db.update(
              """
              INSERT INTO app.usage_activity_days (user_id, activity_day)
              SELECT user_id, ? FROM app.usage_activity_consent WHERE user_id = ?
              ON CONFLICT DO NOTHING
              """,
              Date.valueOf(day),
              id);
          var seam = afterInsert;
          if (seam != null) seam.run();
          return null;
        });
  }

  void deleteAccount(long id) {
    accounts.db.update("DELETE FROM app.usage_activity_days WHERE user_id=?", id);
    accounts.db.update("DELETE FROM app.usage_activity_consent WHERE user_id=?", id);
  }

  @Scheduled(fixedDelayString = "PT10M", initialDelayString = "PT1M")
  public void heartbeat() {
    if (enabled()) {
      accounts.db.update(
          """
          INSERT INTO app.usage_collection_beats (beat_at) VALUES (?) ON CONFLICT DO NOTHING
          """,
          accounts.now());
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
  }

  Map<String, Object> summary(Instant now) {
    var seam = beforeSummary;
    if (seam != null) seam.run();
    LocalDate openDay = LocalDate.ofInstant(now, IST);
    LocalDate reportDay = openDay.minusDays(1);
    LocalDate wauStart = reportDay.minusDays(6);
    LocalDate mauStart = reportDay.minusDays(29);
    var observed = observedDays(mauStart, reportDay);
    var body = new LinkedHashMap<String, Object>();
    body.put("population", "opt_in_jobs_open");
    body.put("collectionStartedAt", collectionStartedAt());
    body.put("reportDay", reportDay.toString());
    body.put("openDay", openDay.toString());
    body.put(
        "windows",
        Map.of(
            "dau", window(reportDay, reportDay, 1),
            "wau", window(wauStart, reportDay, 7),
            "mau", window(mauStart, reportDay, 30)));
    var dau = count(reportDay, reportDay, observed);
    var wau = count(wauStart, reportDay, observed);
    var mau = count(mauStart, reportDay, observed);
    body.put("dau", dau);
    body.put("wau", wau);
    body.put("mau", mau);
    body.put("dauOverMau", ratio(dau, mau));
    return body;
  }

  private void closeCompletedDays(Instant now) {
    LocalDate openDay = LocalDate.ofInstant(now, IST);
    LocalDate lastEnded = openDay.minusDays(1);
    LocalDate first = openDay.minusDays(RETENTION_DAYS);
    if (lastEnded.isBefore(first)) return;
    Instant from = first.atStartOfDay(IST).toInstant().minus(MAX_GAP);
    Instant to = openDay.atStartOfDay(IST).toInstant().plus(MAX_GAP);
    List<Instant> beats = beatsBetween(from, to);
    var already = new HashSet<>(observedDays(first, lastEnded));
    for (LocalDate day = first; !day.isAfter(lastEnded); day = day.plusDays(1)) {
      if (already.contains(day)) continue;
      Instant start = day.atStartOfDay(IST).toInstant();
      Instant end = day.plusDays(1).atStartOfDay(IST).toInstant();
      if (!covered(start, end, beats)) continue;
      accounts.db.update(
          """
          INSERT INTO app.usage_observed_days (activity_day) VALUES (?) ON CONFLICT DO NOTHING
          """,
          Date.valueOf(day));
    }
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

  static boolean covered(Instant start, Instant end, List<Instant> beats) {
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

  private Map<String, Object> count(LocalDate start, LocalDate end, List<LocalDate> observed) {
    LocalDate day = start;
    while (!day.isAfter(end)) {
      if (!observed.contains(day)) return Map.of("status", "missing");
      day = day.plusDays(1);
    }
    Long total =
        accounts.db.queryForObject(
            """
            SELECT count(DISTINCT user_id) FROM app.usage_activity_days
            WHERE activity_day BETWEEN ? AND ?
            """,
            Long.class,
            Date.valueOf(start),
            Date.valueOf(end));
    var measured = new LinkedHashMap<String, Object>();
    measured.put("status", "measured");
    measured.put("count", total == null ? 0L : total);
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
    Timestamp first =
        accounts.db.queryForObject(
            "SELECT min(beat_at) FROM app.usage_collection_beats", Timestamp.class);
    return first == null ? null : first.toInstant().toString();
  }

  private boolean optedIn(long id) {
    return Boolean.TRUE.equals(
        accounts.db.queryForObject(
            "SELECT EXISTS (SELECT 1 FROM app.usage_activity_consent WHERE user_id=?)",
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
}
