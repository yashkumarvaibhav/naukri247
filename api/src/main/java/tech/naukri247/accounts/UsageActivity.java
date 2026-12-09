package tech.naukri247.accounts;

import java.io.IOException;
import java.net.ProxySelector;
import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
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
import java.util.UUID;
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
 * <p>A database probe that matches no consent does not certify a day. A beat is written only when
 * an authenticated, opted-in request reaches the collector. The scheduled check posts that request
 * through the configured Worker origin. A broken or older Worker that does not deliver it leaves
 * the day unobserved. The synthetic witness account is excluded from the reported counts. A known
 * failure is a gap, and a day that contains a gap stays unobserved. The collection-start marker is
 * written once and is not moved when old beats expire.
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
  static final String ROUTE = "NAUKRI247_USAGE_ACTIVITY_ROUTE";
  static final String CANARY_EMAIL = "usage-canary@example.test";
  static final String PROBE = "X-Naukri247-Usage-Probe";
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
  private final AdminFlags adminFlags;
  private final HttpClient http =
      HttpClient.newBuilder()
          .connectTimeout(Duration.ofSeconds(3))
          .followRedirects(HttpClient.Redirect.NEVER)
          .version(HttpClient.Version.HTTP_1_1)
          .proxy(ProxySelector.of(null))
          .build();

  UsageActivity(Accounts accounts, Environment environment, AdminFlags adminFlags) {
    this.accounts = accounts;
    this.environment = environment;
    this.adminFlags = adminFlags;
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
    record(token, null);
  }

  void record(String token, String probe) {
    accounts.transaction(
        () -> {
          long id = accounts.session(token, true).user().id();
          if (!enabled() || !adminFlags.enabled("jobs_activity.enabled", true)) return null;
          lockUser(id);
          LocalDate day = LocalDate.ofInstant(accounts.clock.instant(), IST);
          writeActivity(id, day);
          var seam = afterInsert;
          if (seam != null) seam.run();
          if (consented(id)) {
            noteIntakeSuccess();
            acknowledgeProbe(id, probe);
          }
          return null;
        });
  }

  void deleteAccount(long id) {
    accounts.db.update("DELETE FROM app.usage_activity_days WHERE user_id=?", id);
    accounts.db.update("DELETE FROM app.usage_activity_consent WHERE user_id=?", id);
  }

  /**
   * While collection is on, proves the activity insert still runs, then asks the configured Worker
   * to deliver an authenticated opt-in request. The insert alone does not write a beat.
   */
  @Scheduled(fixedDelayString = "PT10M", initialDelayString = "PT1M")
  public void heartbeat() {
    if (enabled()) proveRoute(route());
    maintain();
  }

  /** SQL probe plus, when {@code route} is set, one authenticated delivery through that origin. */
  record RouteProof(boolean probeOk, boolean delivered) {}

  RouteProof proveRoute(URI route) {
    try {
      accounts.transaction(
          () -> {
            intakeProbe();
            return null;
          });
    } catch (DataAccessException failure) {
      noteIntakeFailure();
      return new RouteProof(false, false);
    }
    if (route == null) return new RouteProof(true, false);
    if (!deliverCanary(route)) {
      noteIntakeFailure();
      return new RouteProof(true, false);
    }
    return new RouteProof(true, true);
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
    // No account has id 0. A completed insert with no consent is not a beat.
    writeActivity(0, LocalDate.ofInstant(accounts.clock.instant(), IST));
  }

  private URI route() {
    String raw = environment.getProperty(ROUTE, "");
    if (raw.isBlank()) return null;
    URI parsed = parseRoute(raw);
    if (parsed == null) {
      noteIntakeFailure();
      return null;
    }
    return parsed;
  }

  static URI parseRoute(String raw) {
    try {
      URI uri = URI.create(raw.trim());
      String scheme = uri.getScheme();
      String path = uri.getPath();
      if (uri.getUserInfo() != null
          || uri.getHost() == null
          || uri.getQuery() != null
          || uri.getFragment() != null
          || (path != null && !path.isEmpty() && !"/".equals(path))
          || (!"http".equalsIgnoreCase(scheme) && !"https".equalsIgnoreCase(scheme))) return null;
      return uri;
    } catch (IllegalArgumentException invalid) {
      return null;
    }
  }

  private boolean deliverCanary(URI route) {
    Accounts.Session session = openCanary();
    String origin = environment.getProperty("NAUKRI247_PUBLIC_ORIGIN", "");
    if (origin.isBlank() || session == null) return false;
    UUID probe = UUID.randomUUID();
    int marked =
        accounts.db.update(
            """
            UPDATE app.usage_intake_canary
            SET probe_id = CAST(? AS uuid), acknowledged_at = NULL
            WHERE user_id = ?
            """,
            probe.toString(),
            session.user().id());
    if (marked != 1) return false;
    HttpRequest request =
        HttpRequest.newBuilder(route.resolve("/api/account/usage-activity"))
            .timeout(Duration.ofSeconds(5))
            .header("Cookie", "__Host-naukri247_session=" + session.token())
            .header("Origin", origin)
            .header("Content-Type", "application/json")
            .header("X-CSRF-Token", accounts.csrf(session.token()))
            .header(PROBE, probe.toString())
            .POST(HttpRequest.BodyPublishers.ofString("{}"))
            .build();
    try {
      http.send(request, HttpResponse.BodyHandlers.discarding());
    } catch (IOException failure) {
      return acknowledged(probe);
    } catch (InterruptedException interrupted) {
      Thread.currentThread().interrupt();
      return acknowledged(probe);
    }
    // Only this probe's acknowledgement counts, including when the response never returns.
    return acknowledged(probe);
  }

  private boolean acknowledged(UUID probe) {
    return Boolean.TRUE.equals(
        accounts.db.queryForObject(
            """
            SELECT EXISTS (
              SELECT 1 FROM app.usage_intake_canary
              WHERE probe_id = CAST(? AS uuid) AND acknowledged_at IS NOT NULL)
            """,
            Boolean.class,
            probe.toString()));
  }

  private void acknowledgeProbe(long user, String probe) {
    if (probe == null || probe.isBlank()) return;
    UUID id;
    try {
      id = UUID.fromString(probe.trim());
    } catch (IllegalArgumentException invalid) {
      return;
    }
    accounts.db.update(
        """
        UPDATE app.usage_intake_canary
        SET acknowledged_at = ?
        WHERE user_id = ? AND probe_id = CAST(? AS uuid)
        """,
        accounts.now(),
        user,
        id.toString());
  }

  /** Opens the synthetic witness and returns the session the Worker must forward. */
  record CanaryAccess(String token, String csrf) {}

  CanaryAccess prepareCanary() {
    Accounts.Session session = openCanary();
    if (session == null) return null;
    return new CanaryAccess(session.token(), accounts.csrf(session.token()));
  }

  private Accounts.Session openCanary() {
    return accounts.transaction(
        () -> {
          var existing =
              accounts.db.query(
                  "SELECT id FROM app.users WHERE email=?",
                  (rs, row) -> rs.getLong(1),
                  CANARY_EMAIL);
          long id;
          if (existing.isEmpty()) {
            Timestamp now = accounts.now();
            accounts.db.update(
                """
                INSERT INTO app.users(
                  email,email_verified_at,username,full_name,created_at,last_login_at,status)
                VALUES (?,?,?,?,?,?,?)
                """,
                CANARY_EMAIL,
                now,
                "usage.canary",
                "Usage Canary",
                now,
                now,
                "active");
            id =
                accounts.db.queryForObject(
                    "SELECT id FROM app.users WHERE email=?", Long.class, CANARY_EMAIL);
          } else {
            id = existing.get(0);
          }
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
          accounts.db.update(
              """
              INSERT INTO app.usage_intake_canary (id, user_id) VALUES (true, ?)
              ON CONFLICT (id) DO UPDATE SET user_id = EXCLUDED.user_id
              """,
              id);
          AdminGuard.revokeAccount(accounts.db, id);
          accounts.db.update("DELETE FROM app.sessions WHERE user_id=?", id);
          return accounts.issueSession(id);
        });
  }

  private boolean consented(long user) {
    return Boolean.TRUE.equals(
        accounts.db.queryForObject(
            """
            SELECT EXISTS (
              SELECT 1 FROM app.usage_activity_consent c
              WHERE c.user_id = ?
                AND c.generation = (
                  SELECT generation FROM app.usage_recording_generation WHERE id))
            """,
            Boolean.class,
            user));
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
              AND user_id NOT IN (SELECT user_id FROM app.usage_intake_canary)
              AND user_id <> ?
            """,
            (rs, row) -> new long[] {rs.getLong(1), rs.getLong(2), rs.getLong(3)},
            Date.valueOf(reportDay),
            Date.valueOf(wauStart),
            Date.valueOf(reportDay),
            Date.valueOf(mauStart),
            Date.valueOf(reportDay),
            Date.valueOf(mauStart),
            Date.valueOf(reportDay),
            accounts.excludedOwner());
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
