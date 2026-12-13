package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import com.nimbusds.jose.util.JSONObjectUtils;
import com.sun.net.httpserver.HttpServer;
import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.net.InetSocketAddress;
import java.net.ServerSocket;
import java.net.Socket;
import java.net.URI;
import java.net.http.*;
import java.nio.charset.StandardCharsets;
import java.sql.Date;
import java.sql.Timestamp;
import java.time.*;
import java.time.temporal.ChronoUnit;
import java.util.*;
import java.util.concurrent.*;
import org.junit.jupiter.api.*;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.web.server.LocalServerPort;
import org.springframework.core.env.ConfigurableEnvironment;
import org.springframework.core.env.MapPropertySource;
import org.springframework.dao.DataRetrievalFailureException;
import org.springframework.jdbc.core.JdbcTemplate;

/** Synthetic accounts and clocks only. Collection stays off unless a test turns the flag on. */
class UsageActivityIntegrationTest extends JobsIntegrationSupport {
  static final Instant REPORT_NOW = Instant.parse("2026-12-07T18:40:00Z");
  static final String ORIGIN = "https://naukri247.test";

  @LocalServerPort int port;
  @Autowired Accounts accounts;
  @Autowired AccountSettings settings;
  @Autowired UsageActivity usage;
  @Autowired JdbcTemplate db;
  @Autowired ConfigurableEnvironment environment;
  final Map<String, Object> properties = new HashMap<>();
  final HttpClient http =
      HttpClient.newBuilder().followRedirects(HttpClient.Redirect.NEVER).build();

  @BeforeEach
  void prepare() {
    if (environment.getPropertySources().get("usage-activity-test") == null) {
      environment
          .getPropertySources()
          .addFirst(new MapPropertySource("usage-activity-test", properties));
    }
    properties.clear();
    UsageActivity.afterInsert = null;
    UsageActivity.beforeWrite = null;
    UsageActivity.beforeSummary = null;
    UsageActivity.betweenUsageReads = null;
    clock.instant = REPORT_NOW;
    cleanup();
  }

  @AfterEach
  void restore() {
    UsageActivity.afterInsert = null;
    UsageActivity.beforeWrite = null;
    UsageActivity.beforeSummary = null;
    UsageActivity.betweenUsageReads = null;
    properties.clear();
    System.clearProperty(UsageActivity.PROPERTY);
    System.clearProperty(UsageActivity.ROUTE);
    System.clearProperty(OwnerId.PROPERTY);
    cleanup();
    clock.reset();
  }

  @Test
  void collectionStaysOffUntilTheServerFlagAndTheAccountOptIn() throws Exception {
    long quiet = insert("quiet");
    var session = accounts.transaction(() -> accounts.issueSession(quiet));
    var before = get("/api/account/usage-activity", session.token());
    assertEquals(200, before.statusCode(), before.body());
    assertPrivate(before);
    assertEquals(false, json(before).get("enabled"));
    assertEquals(false, json(before).get("collectionEnabled"));
    assertEquals(0, days(quiet));

    var opted = put(session.token(), Map.of("enabled", true));
    assertEquals(200, opted.statusCode(), opted.body());
    assertEquals(true, json(opted).get("enabled"));
    assertEquals(false, json(opted).get("collectionEnabled"));
    post(session.token(), "{}", Map.of());
    assertEquals(0, days(quiet));

    enableCollection();
    var on = get("/api/account/usage-activity", session.token());
    assertEquals(true, json(on).get("collectionEnabled"));
    var recorded = post(session.token(), "{}", Map.of());
    assertEquals(204, recorded.statusCode());
    assertEquals("", recorded.body());
    assertEquals(List.of(LocalDate.of(2026, 12, 8)), activityDays(quiet));

    setFlag(false);
    clock.instant = REPORT_NOW.plus(Duration.ofDays(1));
    assertEquals(204, post(session.token(), "{}", Map.of()).statusCode());
    assertEquals(List.of(LocalDate.of(2026, 12, 8)), activityDays(quiet));
  }

  @Test
  void oneAccountOneIstDayAcrossDevicesRetriesAndRejectedClients() throws Exception {
    enableCollection();
    clock.instant = Instant.parse("2026-12-07T18:29:59.999Z");
    long user = insert("dedup");
    var phone = accounts.transaction(() -> accounts.issueSession(user));
    var laptop = accounts.transaction(() -> accounts.issueSession(user));
    assertEquals(200, put(phone.token(), Map.of("enabled", true)).statusCode());

    var prefetch =
        post(phone.token(), "{}", Map.of("Sec-Purpose", "prefetch", "Purpose", "prefetch"));
    assertEquals(204, prefetch.statusCode());
    assertEquals(0, days(user));
    var prerender = post(phone.token(), "{}", Map.of("Sec-Purpose", "prefetch;prerender"));
    assertEquals(204, prerender.statusCode());
    assertEquals(0, days(user));

    var forged =
        post(
            phone.token(),
            "{\"activityDay\":\"2020-01-01\",\"userId\":1,\"accountId\":\"acct-a1\"}",
            Map.of());
    assertEquals(400, forged.statusCode());
    assertEquals("invalid_usage", json(forged).get("code"));
    assertEquals(0, days(user));

    var missing = post(phone.token(), "{}", Map.of("omit-csrf", "1"));
    assertEquals(403, missing.statusCode());
    assertEquals(0, days(user));
    var crossOrigin =
        send(
            "POST",
            "/api/account/usage-activity",
            phone.token(),
            "https://evil.test",
            "{}",
            Map.of());
    assertEquals(403, crossOrigin.statusCode());
    assertEquals(0, days(user));

    assertEquals(204, post(phone.token(), "{}", Map.of()).statusCode());
    assertEquals(204, post(phone.token(), "{}", Map.of()).statusCode());
    assertEquals(204, post(laptop.token(), "{}", Map.of()).statusCode());
    assertEquals(List.of(LocalDate.of(2026, 12, 7)), activityDays(user));

    clock.instant = Instant.parse("2026-12-07T18:30:00.000Z");
    assertEquals(204, post(laptop.token(), "{}", Map.of()).statusCode());
    assertEquals(List.of(LocalDate.of(2026, 12, 7), LocalDate.of(2026, 12, 8)), activityDays(user));
  }

  @Test
  void withdrawalAndAccountDeletionRemoveTheDays() throws Exception {
    enableCollection();
    long user = insert("gone");
    var session = accounts.transaction(() -> accounts.issueSession(user));
    assertEquals(200, put(session.token(), Map.of("enabled", true)).statusCode());
    assertEquals(204, post(session.token(), "{}", Map.of()).statusCode());
    assertEquals(1, days(user));

    var off = put(session.token(), Map.of("enabled", false));
    assertEquals(200, off.statusCode(), off.body());
    assertEquals(false, json(off).get("enabled"));
    assertEquals(0, days(user));
    assertEquals(204, post(session.token(), "{}", Map.of()).statusCode());
    assertEquals(0, days(user));

    assertEquals(200, put(session.token(), Map.of("enabled", true)).statusCode());
    assertEquals(204, post(session.token(), "{}", Map.of()).statusCode());
    db.update(
        """
        INSERT INTO app.account_step_up (session_id, purpose, expires_at)
        VALUES (?::uuid, 'delete', ?)
        """,
        UUID.fromString(session.id()),
        Timestamp.from(clock.instant().plus(Duration.ofMinutes(10))));
    settings.delete(session.token(), "usage.gone", "203.0.113.10");
    assertEquals(0, days(user));
    assertEquals(
        0,
        db.queryForObject(
            "SELECT count(*) FROM app.users WHERE email=?", Integer.class, email("gone")));
    assertEquals(
        0,
        db.queryForObject(
            "SELECT count(*) FROM app.usage_activity_consent WHERE user_id=?",
            Integer.class,
            user));
  }

  @Test
  void withdrawalWaitsOutAnOpenWrite() throws Exception {
    enableCollection();
    long user = insert("race");
    var writing = accounts.transaction(() -> accounts.issueSession(user));
    var other = accounts.transaction(() -> accounts.issueSession(user));
    usage.save(writing.token(), true);
    var holding = new CountDownLatch(1);
    var release = new CountDownLatch(1);
    UsageActivity.afterInsert =
        () -> {
          holding.countDown();
          try {
            if (!release.await(10, TimeUnit.SECONDS)) throw new IllegalStateException("release");
          } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
            throw new IllegalStateException("interrupted");
          }
        };
    var writers = Executors.newSingleThreadExecutor();
    var readers = Executors.newSingleThreadExecutor();
    try {
      var write = writers.submit(() -> usage.record(writing.token()));
      assertTrue(holding.await(10, TimeUnit.SECONDS));
      var withdraw = readers.submit(() -> usage.save(other.token(), false));
      Thread.sleep(300);
      assertFalse(withdraw.isDone());
      release.countDown();
      write.get(10, TimeUnit.SECONDS);
      assertFalse(withdraw.get(10, TimeUnit.SECONDS).enabled());
      assertEquals(0, days(user));
    } finally {
      release.countDown();
      UsageActivity.afterInsert = null;
      writers.shutdownNow();
      readers.shutdownNow();
    }
  }

  @Test
  void expiryKeepsFortyFiveDaysAndDropsTheDayBefore() {
    clock.instant = Instant.parse("2026-12-07T12:00:00Z");
    long user = insert("expiry");
    db.update(
        "INSERT INTO app.usage_activity_consent (user_id, opted_in_at, generation) VALUES (?, ?,"
            + " 1)",
        user,
        Timestamp.from(clock.instant));
    db.update(
        "INSERT INTO app.usage_activity_days (user_id, activity_day) VALUES (?, ?), (?, ?)",
        user,
        Date.valueOf(LocalDate.of(2026, 10, 22)),
        user,
        Date.valueOf(LocalDate.of(2026, 10, 23)));
    db.update(
        "INSERT INTO app.usage_observed_days (activity_day) VALUES (?), (?)",
        Date.valueOf(LocalDate.of(2026, 10, 22)),
        Date.valueOf(LocalDate.of(2026, 10, 23)));
    db.update(
        "INSERT INTO app.usage_collection_beats (beat_at) VALUES (?), (?)",
        Timestamp.from(Instant.parse("2026-10-22T18:00:00Z")),
        Timestamp.from(Instant.parse("2026-10-22T18:10:00Z")));
    usage.expire();
    assertEquals(List.of(LocalDate.of(2026, 10, 23)), activityDays(user));
    assertEquals(
        List.of(LocalDate.of(2026, 10, 23)),
        db.query(
            "SELECT activity_day FROM app.usage_observed_days ORDER BY 1",
            (rs, n) -> rs.getObject(1, LocalDate.class)));
    assertEquals(
        List.of(Instant.parse("2026-10-22T18:10:00Z")),
        db.query(
            "SELECT beat_at FROM app.usage_collection_beats ORDER BY 1",
            (rs, n) -> rs.getTimestamp(1).toInstant()));
  }

  @Test
  void aGapIsMissingAndACoveredEmptyWindowIsMeasuredZero() throws Exception {
    enableCollection();
    clock.instant = Instant.parse("2026-12-08T18:40:00Z");
    long owner = insert("owner");
    setOwner(owner);
    var session = accounts.transaction(() -> accounts.issueSession(owner));
    cover(LocalDate.of(2026, 11, 9), LocalDate.of(2026, 12, 9));
    Instant holeStart = Instant.parse("2026-12-02T00:30:00Z");
    Instant holeEnd = Instant.parse("2026-12-02T02:30:00Z");
    db.update(
        "DELETE FROM app.usage_collection_beats WHERE beat_at >= ? AND beat_at < ?",
        Timestamp.from(holeStart),
        Timestamp.from(holeEnd));
    db.update(
        "DELETE FROM app.usage_observed_days WHERE activity_day=?",
        Date.valueOf(LocalDate.of(2026, 12, 2)));
    usage.maintain();

    var gapped = usageOf(overview(session.token()));
    assertEquals("missing", obj(gapped.get("mau")).get("status"));
    assertEquals("missing", obj(gapped.get("wau")).get("status"));
    assertEquals("missing", obj(gapped.get("dauOverMau")).get("status"));
    assertFalse(obj(gapped.get("mau")).containsKey("count"));
    var dau = obj(gapped.get("dau"));
    assertEquals("measured", dau.get("status"));
    assertEquals(0, num(dau.get("count")));
    assertEquals(
        0,
        db.queryForObject(
            "SELECT count(*) FROM app.usage_observed_days WHERE activity_day=?",
            Integer.class,
            Date.valueOf(LocalDate.of(2026, 12, 2))));

    db.update(
        """
        INSERT INTO app.usage_collection_beats (beat_at)
        SELECT gs FROM generate_series(?::timestamptz, ?::timestamptz, interval '20 minutes') AS gs
        ON CONFLICT DO NOTHING
        """,
        Timestamp.from(holeStart.minus(Duration.ofMinutes(1))),
        Timestamp.from(holeEnd.plus(Duration.ofMinutes(20))));
    usage.maintain();
    var closed = usageOf(overview(session.token()));
    assertEquals(0, num(obj(closed.get("mau")).get("count")));
    assertEquals("undefined", obj(closed.get("dauOverMau")).get("status"));
    assertEquals("zero_denominator", obj(closed.get("dauOverMau")).get("reason"));
    assertEquals("2026-12-08", closed.get("reportDay"));
    assertEquals("2026-12-09", closed.get("openDay"));
  }

  @Test
  void auditedWindowBoundariesCountDistinctOptedInOpens() throws Exception {
    enableCollection();
    var tokens = new LinkedHashMap<String, String>();
    for (String slug :
        List.of("a1", "a2", "a3", "a4", "a5", "a6", "a7", "a8", "s1", "s2", "s3", "s4")) {
      long id = insert(slug);
      var session = accounts.transaction(() -> accounts.issueSession(id));
      usage.save(session.token(), true);
      tokens.put(slug, session.token());
    }
    var second = accounts.transaction(() -> accounts.issueSession(userId("a6")));
    recordAt(tokens.get("a1"), "2026-11-08T04:30:00.000Z");
    recordAt(tokens.get("a1"), "2026-11-30T02:30:00.000Z");
    recordAt(tokens.get("a1"), "2026-12-01T02:30:00.000Z");
    recordAt(tokens.get("a1"), "2026-12-06T04:30:00.000Z");
    recordAt(tokens.get("a1"), "2026-12-07T04:30:00.000Z");
    recordAt(tokens.get("a1"), "2026-12-07T05:05:00.000Z");
    recordAt(tokens.get("a2"), "2026-12-07T06:00:00.000Z");
    recordAt(tokens.get("a3"), "2026-11-30T18:30:00.000Z");
    recordAt(tokens.get("a4"), "2026-11-07T18:30:00.000Z");
    recordAt(tokens.get("a5"), "2026-11-07T18:29:59.999Z");
    recordAt(tokens.get("a6"), "2026-12-07T07:00:00.000Z");
    clock.instant = Instant.parse("2026-12-07T07:05:00.000Z");
    usage.record(second.token());
    recordAt(tokens.get("a7"), "2026-11-30T04:30:00.000Z");
    recordAt(tokens.get("a7"), "2026-12-01T04:30:00.000Z");
    recordAt(tokens.get("a8"), "2026-11-30T05:00:00.000Z");
    recordAt(tokens.get("s1"), "2026-12-01T08:00:00.000Z");
    recordAt(tokens.get("s1"), "2026-12-07T08:00:00.000Z");
    recordAt(tokens.get("s4"), "2026-12-07T09:00:00.000Z");
    assertEquals(List.of(LocalDate.of(2026, 11, 7)), activityDays(userId("a5")));
    assertEquals(List.of(LocalDate.of(2026, 11, 8)), activityDays(userId("a4")));
    assertEquals(List.of(LocalDate.of(2026, 12, 1)), activityDays(userId("a3")));
    assertEquals(
        1,
        db.queryForObject(
            """
            SELECT count(*) FROM app.usage_activity_days
            WHERE user_id=? AND activity_day=?
            """,
            Integer.class,
            userId("a1"),
            Date.valueOf(LocalDate.of(2026, 12, 7))));
    assertEquals(0, days(userId("s2")));
    assertEquals(0, days(userId("s3")));

    clock.instant = REPORT_NOW;
    cover(LocalDate.of(2026, 11, 8), LocalDate.of(2026, 12, 8));
    usage.maintain();
    long owner = insert("reader");
    setOwner(owner);
    var ownerSession = accounts.transaction(() -> accounts.issueSession(owner));
    long ordinary = insert("member");
    var member = accounts.transaction(() -> accounts.issueSession(ordinary));

    var denied = get("/api/admin/overview", member.token());
    assertEquals(401, denied.statusCode());
    assertEquals("admin_mode_required", json(denied).get("code"));
    assertPrivate(denied);
    assertFalse(denied.body().contains("dauOverMau"));
    assertFalse(denied.body().contains("opt_in_jobs_open"));
    assertFalse(denied.body().contains(email("member")));
    var header =
        get(
            "/api/admin/overview",
            member.token(),
            Map.of("X-Naukri247-Owner", Long.toString(owner)));
    assertEquals(401, header.statusCode());
    openAdmin(ownerSession.token());
    var queried = get("/api/admin/overview?owner=1", ownerSession.token());
    assertEquals(400, queried.statusCode());
    assertFalse(queried.body().contains("dauOverMau"));

    var legacy = json(get("/api/admin/overview", ownerSession.token()));
    assertFalse(legacy.containsKey("usageActivity"));
    assertTrue(legacy.containsKey("accounts"));
    assertTrue(legacy.containsKey("catalog"));
    var shaped = get("/api/admin/overview", member.token(), Map.of("X-Naukri247-Overview", "2"));
    assertEquals(401, shaped.statusCode());
    assertFalse(shaped.body().contains("dauOverMau"));
    var response =
        get("/api/admin/overview", ownerSession.token(), Map.of("X-Naukri247-Overview", "2"));
    assertEquals(200, response.statusCode(), response.body());
    assertPrivate(response);
    assertFalse(response.body().contains(email("a1")));
    assertFalse(response.body().contains("usage.a1"));
    assertNoAccount(json(response));
    var usageBody = usageOf(json(response));
    assertEquals("opt_in_jobs_open", usageBody.get("population"));
    assertEquals("2026-12-07", usageBody.get("reportDay"));
    assertEquals("2026-12-08", usageBody.get("openDay"));
    assertEquals("2026-12-07", obj(obj(usageBody.get("windows")).get("dau")).get("end"));
    assertEquals("2026-12-01", obj(obj(usageBody.get("windows")).get("wau")).get("start"));
    assertEquals("2026-11-08", obj(obj(usageBody.get("windows")).get("mau")).get("start"));
    assertEquals(5, num(obj(usageBody.get("dau")).get("count")));
    assertEquals(7, num(obj(usageBody.get("wau")).get("count")));
    assertEquals(9, num(obj(usageBody.get("mau")).get("count")));
    var ratio = obj(usageBody.get("dauOverMau"));
    assertEquals("measured", ratio.get("status"));
    assertEquals(5, num(ratio.get("numerator")));
    assertEquals(9, num(ratio.get("denominator")));
    assertNotNull(usageBody.get("collectionStartedAt"));

    UsageActivity.beforeSummary =
        () -> {
          throw new IllegalStateException("usage read failed");
        };
    var survived =
        json(get("/api/admin/overview", ownerSession.token(), Map.of("X-Naukri247-Overview", "2")));
    assertEquals(null, survived.get("usageActivity"));
    assertTrue(survived.containsKey("accounts"));
    assertTrue(survived.containsKey("catalog"));
  }

  void enableCollection() {
    setFlag(true);
  }

  void setFlag(boolean enabled) {
    String value = Boolean.toString(enabled);
    properties.put(UsageActivity.PROPERTY, value);
    System.setProperty(UsageActivity.PROPERTY, value);
  }

  void setOwner(long id) {
    String value = Long.toString(id);
    properties.put(OwnerId.PROPERTY, value);
    System.setProperty(OwnerId.PROPERTY, value);
    environment.getPropertySources().remove("usage-activity-test");
    environment
        .getPropertySources()
        .addFirst(new MapPropertySource("usage-activity-test", properties));
  }

  @Test
  void withdrawalBetweenReadsKeepsOneSnapshot() throws Exception {
    enableCollection();
    long actor = insert("split");
    var actorSession = accounts.transaction(() -> accounts.issueSession(actor));
    assertEquals(200, put(actorSession.token(), Map.of("enabled", true)).statusCode());
    clock.instant = Instant.parse("2026-12-07T12:00:00Z");
    assertEquals(204, post(actorSession.token(), "{}", Map.of()).statusCode());
    clock.instant = REPORT_NOW;
    long owner = insert("splitowner");
    setOwner(owner);
    var ownerSession = accounts.transaction(() -> accounts.issueSession(owner));
    cover(LocalDate.of(2026, 11, 8), LocalDate.of(2026, 12, 8));
    usage.maintain();
    UsageActivity.betweenUsageReads =
        () -> {
          var source = java.util.Objects.requireNonNull(db.getDataSource());
          try (var connection = source.getConnection();
              var days =
                  connection.prepareStatement(
                      "DELETE FROM app.usage_activity_days WHERE user_id=?");
              var consent =
                  connection.prepareStatement(
                      "DELETE FROM app.usage_activity_consent WHERE user_id=?")) {
            connection.setAutoCommit(true);
            days.setLong(1, actor);
            assertEquals(1, days.executeUpdate());
            consent.setLong(1, actor);
            assertEquals(1, consent.executeUpdate());
          } catch (java.sql.SQLException ex) {
            throw new IllegalStateException("snapshot withdraw failed", ex);
          }
        };
    try {
      var during = usageOf(overview(ownerSession.token()));
      assertEquals(1, num(obj(during.get("dau")).get("count")));
      assertEquals(1, num(obj(during.get("wau")).get("count")));
      assertEquals(1, num(obj(during.get("mau")).get("count")));
      assertEquals(0, days(actor));
    } finally {
      UsageActivity.betweenUsageReads = null;
    }
    var after = usageOf(overview(ownerSession.token()));
    assertEquals(0, num(obj(after.get("dau")).get("count")));
    assertEquals(0, num(obj(after.get("wau")).get("count")));
    assertEquals(0, num(obj(after.get("mau")).get("count")));
  }

  @Test
  void failedIntakeDoesNotCloseADayAsMeasuredZero() throws Exception {
    enableCollection();
    clock.instant = Instant.parse("2026-12-08T10:00:00Z");
    long owner = insert("intakeowner");
    setOwner(owner);
    var session = accounts.transaction(() -> accounts.issueSession(owner));
    long person = insert("intake");
    var subject = accounts.transaction(() -> accounts.issueSession(person));
    assertEquals(200, put(subject.token(), Map.of("enabled", true)).statusCode());
    db.update("DELETE FROM app.usage_collection_beats");
    UsageActivity.beforeWrite =
        () -> {
          throw new DataRetrievalFailureException("collector");
        };
    try {
      assertEquals(204, post(subject.token(), "{}", Map.of()).statusCode());
      usage.heartbeat();
      assertEquals(
          0, db.queryForObject("SELECT count(*) FROM app.usage_collection_beats", Integer.class));
      assertTrue(
          db.queryForObject("SELECT count(*) FROM app.usage_intake_gaps", Integer.class) >= 1);
    } finally {
      UsageActivity.beforeWrite = null;
    }
    assertEquals(0, days(person));
    clock.instant = Instant.parse("2026-12-08T18:40:00Z");
    cover(LocalDate.of(2026, 12, 8), LocalDate.of(2026, 12, 9));
    usage.maintain();
    var gapped = usageOf(overview(session.token()));
    assertEquals("missing", obj(gapped.get("dau")).get("status"));
    assertFalse(obj(gapped.get("dau")).containsKey("count"));

    db.update("DELETE FROM app.usage_intake_gaps");
    db.update("DELETE FROM app.usage_observed_days");
    usage.maintain();
    var measured = usageOf(overview(session.token()));
    assertEquals("measured", obj(measured.get("dau")).get("status"));
    assertEquals(0, num(obj(measured.get("dau")).get("count")));
  }

  @Test
  void collectionStartDoesNotMoveWhenBeatsAreDeleted() throws Exception {
    enableCollection();
    clock.instant = Instant.parse("2026-12-01T00:00:00Z");
    long user = insert("start");
    var session = accounts.transaction(() -> accounts.issueSession(user));
    assertEquals(200, put(session.token(), Map.of("enabled", true)).statusCode());
    assertEquals(204, post(session.token(), "{}", Map.of()).statusCode());
    Instant started =
        db.queryForObject("SELECT started_at FROM app.usage_collection_start", Timestamp.class)
            .toInstant();
    assertEquals(clock.instant().truncatedTo(ChronoUnit.MICROS), started);
    db.update("DELETE FROM app.usage_collection_beats");
    clock.instant = Instant.parse("2026-12-20T00:00:00Z");
    assertEquals(204, post(session.token(), "{}", Map.of()).statusCode());
    Instant again =
        db.queryForObject("SELECT started_at FROM app.usage_collection_start", Timestamp.class)
            .toInstant();
    assertEquals(started, again);
  }

  @Test
  void brokenRouteDoesNotObserveADayWhenTheDatabaseProbeSucceeds() throws Exception {
    enableCollection();
    HttpServer broken = HttpServer.create(new InetSocketAddress("127.0.0.1", 0), 0);
    broken.createContext(
        "/api/account/usage-activity",
        exchange -> {
          exchange.getRequestBody().readAllBytes();
          exchange.sendResponseHeaders(404, -1);
          exchange.close();
        });
    broken.start();
    try {
      clock.instant = Instant.parse("2026-12-08T10:00:00Z");
      int beats =
          db.queryForObject("SELECT count(*) FROM app.usage_collection_beats", Integer.class);
      var proof = usage.proveRoute(URI.create("http://127.0.0.1:" + broken.getAddress().getPort()));
      assertTrue(proof.probeOk());
      assertFalse(proof.delivered());
      assertEquals(
          beats,
          db.queryForObject("SELECT count(*) FROM app.usage_collection_beats", Integer.class));
      assertEquals(
          0,
          db.queryForObject(
              "SELECT count(*) FROM app.usage_activity_days WHERE user_id=0", Integer.class));
      assertTrue(
          db.queryForObject("SELECT count(*) FROM app.usage_intake_gaps", Integer.class) >= 1);
      long owner = insert("broken");
      setOwner(owner);
      var session = accounts.transaction(() -> accounts.issueSession(owner));
      cover(LocalDate.of(2026, 12, 8), LocalDate.of(2026, 12, 9));
      clock.instant = Instant.parse("2026-12-08T18:40:00Z");
      usage.maintain();
      var day = usageOf(overview(session.token()));
      assertEquals("missing", obj(day.get("dau")).get("status"));
      assertFalse(obj(day.get("dau")).containsKey("count"));
    } finally {
      broken.stop(0);
    }
  }

  @Test
  void aDeliveredRouteObservesAQuietDayWithoutCountingTheCanary() throws Exception {
    enableCollection();
    HttpServer worker = HttpServer.create(new InetSocketAddress("127.0.0.1", 0), 0);
    worker.createContext(
        "/api/account/usage-activity",
        exchange -> {
          byte[] body = exchange.getRequestBody().readAllBytes();
          var headers = exchange.getRequestHeaders();
          var forward = activityRequest(headers, body);
          try {
            var response = http.send(forward, HttpResponse.BodyHandlers.discarding());
            exchange.sendResponseHeaders(response.statusCode(), -1);
          } catch (Exception failure) {
            exchange.sendResponseHeaders(502, -1);
          } finally {
            exchange.close();
          }
        });
    worker.start();
    try {
      Instant start =
          LocalDate.of(2026, 12, 8)
              .atStartOfDay(UsageActivity.IST)
              .toInstant()
              .minus(Duration.ofMinutes(1));
      Instant end =
          LocalDate.of(2026, 12, 9)
              .atStartOfDay(UsageActivity.IST)
              .toInstant()
              .plus(Duration.ofMinutes(20));
      URI route = URI.create("http://127.0.0.1:" + worker.getAddress().getPort());
      for (Instant at = start; !at.isAfter(end); at = at.plus(Duration.ofMinutes(20))) {
        clock.instant = at;
        var proof = usage.proveRoute(route);
        assertTrue(proof.probeOk(), at.toString());
        assertTrue(proof.delivered(), at.toString());
      }
      clock.instant = Instant.parse("2026-12-08T18:40:00Z");
      usage.maintain();
      long owner = insert("quietday");
      setOwner(owner);
      var session = accounts.transaction(() -> accounts.issueSession(owner));
      var body = overview(session.token());
      var day = usageOf(body);
      assertEquals("measured", obj(day.get("dau")).get("status"));
      assertEquals(0, num(obj(day.get("dau")).get("count")));
      assertTrue(
          db.queryForObject(
                  """
                  SELECT count(*) FROM app.usage_activity_days d
                  JOIN app.usage_intake_canary c ON c.user_id = d.user_id
                  """,
                  Integer.class)
              >= 1);
      assertEquals(
          0,
          db.queryForObject(
              """
              SELECT count(*) FROM app.usage_activity_days d
              WHERE NOT EXISTS (
                SELECT 1 FROM app.usage_intake_canary c WHERE c.user_id = d.user_id)
              """,
              Integer.class));
      int people = db.queryForObject("SELECT count(*) FROM app.users", Integer.class);
      var accounts = obj(body.get("accounts"));
      assertEquals(people - 1L, num(accounts.get("verified")));
      LocalDate today = LocalDate.ofInstant(clock.instant(), UsageActivity.IST);
      assertEquals(
          peopleIn("last_login_at", today.minusDays(6), today, false),
          num(obj(accounts.get("signInActivity")).get("days7")));
      assertEquals(
          peopleIn("last_login_at", today.minusDays(29), today, false),
          num(obj(accounts.get("signInActivity")).get("days30")));
      assertEquals(
          peopleIn("email_verified_at", today.minusDays(6), today, false),
          num(obj(accounts.get("newVerified")).get("days7")));
      assertEquals(
          peopleIn("email_verified_at", today.minusDays(29), today, false),
          num(obj(accounts.get("newVerified")).get("days30")));
      assertEquals(
          peopleIn("last_login_at", today.minusDays(6), today, true),
          num(obj(accounts.get("signInActivity")).get("days7")) + 1);
      assertEquals(
          peopleIn("last_login_at", today.minusDays(29), today, true),
          num(obj(accounts.get("signInActivity")).get("days30")) + 1);
      assertEquals(
          peopleIn("email_verified_at", today.minusDays(6), today, true),
          num(obj(accounts.get("newVerified")).get("days7")) + 1);
      assertEquals(
          peopleIn("email_verified_at", today.minusDays(29), today, true),
          num(obj(accounts.get("newVerified")).get("days30")) + 1);
    } finally {
      worker.stop(0);
    }
  }

  @Test
  void failedCanaryRecordsAGapWhileAnOrdinaryHeartbeatCommits() throws Exception {
    enableCollection();
    clock.instant = Instant.parse("2026-12-08T10:00:00Z");
    long ordinary = insert("ordinary");
    var session = accounts.transaction(() -> accounts.issueSession(ordinary));
    assertEquals(200, put(session.token(), Map.of("enabled", true)).statusCode());
    var arrived = new CountDownLatch(1);
    var release = new CountDownLatch(1);
    HttpServer broken = HttpServer.create(new InetSocketAddress("127.0.0.1", 0), 0);
    broken.createContext(
        "/api/account/usage-activity",
        exchange -> {
          exchange.getRequestBody().readAllBytes();
          arrived.countDown();
          try {
            if (!release.await(10, TimeUnit.SECONDS)) exchange.sendResponseHeaders(500, -1);
            else exchange.sendResponseHeaders(404, -1);
          } catch (InterruptedException interrupted) {
            Thread.currentThread().interrupt();
            exchange.sendResponseHeaders(500, -1);
          }
          exchange.close();
        });
    broken.start();
    var calls = Executors.newSingleThreadExecutor();
    try {
      var pending =
          calls.submit(
              () ->
                  usage.proveRoute(
                      URI.create("http://127.0.0.1:" + broken.getAddress().getPort())));
      assertTrue(arrived.await(10, TimeUnit.SECONDS));
      assertEquals(204, post(session.token(), "{}", Map.of()).statusCode());
      assertEquals(
          1, db.queryForObject("SELECT count(*) FROM app.usage_collection_beats", Integer.class));
      release.countDown();
      var proof = pending.get(10, TimeUnit.SECONDS);
      assertTrue(proof.probeOk());
      assertFalse(proof.delivered());
      assertEquals(
          1, db.queryForObject("SELECT count(*) FROM app.usage_intake_gaps", Integer.class));
      assertEquals(
          0,
          db.queryForObject(
              """
              SELECT count(*) FROM app.usage_intake_canary
              WHERE acknowledged_at IS NOT NULL
              """,
              Integer.class));
      long owner = insert("gapowner");
      setOwner(owner);
      var ownerSession = accounts.transaction(() -> accounts.issueSession(owner));
      cover(LocalDate.of(2026, 12, 8), LocalDate.of(2026, 12, 9));
      clock.instant = Instant.parse("2026-12-08T18:40:00Z");
      usage.maintain();
      var day = usageOf(overview(ownerSession.token()));
      assertEquals("missing", obj(day.get("dau")).get("status"));
      assertFalse(obj(day.get("dau")).containsKey("count"));
    } finally {
      release.countDown();
      calls.shutdown();
      calls.awaitTermination(10, TimeUnit.SECONDS);
      broken.stop(0);
    }
  }

  @Test
  void committedCanaryIsAcknowledgedWhenTheResponseIsLost() throws Exception {
    enableCollection();
    clock.instant = Instant.parse("2026-12-08T12:00:00Z");
    try (ServerSocket listen = new ServerSocket()) {
      listen.setReuseAddress(true);
      listen.bind(new InetSocketAddress("127.0.0.1", 0));
      listen.setSoTimeout(10_000);
      var done = new CountDownLatch(1);
      var failure = new Exception[1];
      var server =
          new Thread(
              () -> {
                try (Socket socket = listen.accept()) {
                  socket.setSoTimeout(5_000);
                  byte[] request = readHttpRequest(socket.getInputStream());
                  int split = headerEnd(request);
                  int length = contentLength(request, split);
                  var headers = httpHeaders(request, split);
                  byte[] body = Arrays.copyOfRange(request, split + 4, split + 4 + length);
                  int status =
                      http.send(
                              activityRequest(headers, body),
                              HttpResponse.BodyHandlers.discarding())
                          .statusCode();
                  if (status != 204)
                    failure[0] = new IllegalStateException("collector status " + status);
                } catch (Exception error) {
                  failure[0] = error;
                } finally {
                  done.countDown();
                }
              });
      server.start();
      try {
        int gaps = db.queryForObject("SELECT count(*) FROM app.usage_intake_gaps", Integer.class);
        var proof = usage.proveRoute(URI.create("http://127.0.0.1:" + listen.getLocalPort()));
        assertTrue(done.await(10, TimeUnit.SECONDS));
        if (failure[0] != null) throw failure[0];
        assertTrue(proof.probeOk());
        assertTrue(proof.delivered());
        assertEquals(
            gaps, db.queryForObject("SELECT count(*) FROM app.usage_intake_gaps", Integer.class));
        assertEquals(
            1,
            db.queryForObject(
                """
                SELECT count(*) FROM app.usage_intake_canary
                WHERE acknowledged_at IS NOT NULL
                """,
                Integer.class));
        assertEquals(
            1,
            db.queryForObject(
                """
                SELECT count(*) FROM app.usage_activity_days d
                JOIN app.usage_intake_canary c ON c.user_id = d.user_id
                """,
                Integer.class));
        assertEquals(
            0,
            db.queryForObject(
                """
                SELECT count(*) FROM app.usage_activity_days d
                WHERE NOT EXISTS (
                  SELECT 1 FROM app.usage_intake_canary c WHERE c.user_id = d.user_id)
                """,
                Integer.class));
      } finally {
        server.join(2_000);
      }
    }
  }

  byte[] readHttpRequest(InputStream in) throws IOException {
    var raw = new ByteArrayOutputStream();
    byte[] buf = new byte[1024];
    while (true) {
      byte[] seen = raw.toByteArray();
      int split = headerEnd(seen);
      if (split >= 0 && seen.length >= split + 4 + contentLength(seen, split)) return seen;
      int n = in.read(buf);
      if (n < 0) throw new IOException("closed before the request finished");
      raw.write(buf, 0, n);
    }
  }

  static int headerEnd(byte[] raw) {
    for (int i = 0; i + 3 < raw.length; i++) {
      if (raw[i] == '\r' && raw[i + 1] == '\n' && raw[i + 2] == '\r' && raw[i + 3] == '\n')
        return i;
    }
    return -1;
  }

  static int contentLength(byte[] raw, int split) {
    for (String line : new String(raw, 0, split, StandardCharsets.ISO_8859_1).split("\r\n")) {
      int colon = line.indexOf(':');
      if (colon > 0 && line.substring(0, colon).trim().equalsIgnoreCase("content-length"))
        return Integer.parseInt(line.substring(colon + 1).trim());
    }
    throw new IllegalArgumentException("missing content-length");
  }

  static com.sun.net.httpserver.Headers httpHeaders(byte[] raw, int split) {
    var headers = new com.sun.net.httpserver.Headers();
    for (String line : new String(raw, 0, split, StandardCharsets.ISO_8859_1).split("\r\n")) {
      int colon = line.indexOf(':');
      if (colon > 0) headers.add(line.substring(0, colon).trim(), line.substring(colon + 1).trim());
    }
    return headers;
  }

  HttpRequest activityRequest(com.sun.net.httpserver.Headers headers, byte[] body) {
    var builder =
        HttpRequest.newBuilder(
                URI.create("http://127.0.0.1:" + port + "/api/account/usage-activity"))
            .timeout(Duration.ofSeconds(5))
            .header("Cookie", headers.getFirst("Cookie"))
            .header("Origin", headers.getFirst("Origin"))
            .header("Content-Type", "application/json")
            .header("X-CSRF-Token", headers.getFirst("X-CSRF-Token"));
    String probe = headers.getFirst(UsageActivity.PROBE);
    if (probe != null) builder.header(UsageActivity.PROBE, probe);
    return builder.POST(HttpRequest.BodyPublishers.ofByteArray(body)).build();
  }

  int peopleIn(String column, LocalDate start, LocalDate end, boolean includeCanary) {
    if (!column.equals("last_login_at") && !column.equals("email_verified_at"))
      throw new IllegalArgumentException(column);
    return db.queryForObject(
        """
        SELECT count(*) FROM app.users AS u
        WHERE (timezone('Asia/Kolkata', u.%s))::date BETWEEN ? AND ?
          AND (CAST(? AS boolean) OR NOT EXISTS (
            SELECT 1 FROM app.usage_intake_canary c WHERE c.user_id = u.id))
        """
            .formatted(column),
        Integer.class,
        Date.valueOf(start),
        Date.valueOf(end),
        includeCanary);
  }

  @Test
  void restoredConsentDoesNotResumeUntilAFreshOptIn() throws Exception {
    enableCollection();
    long user = insert("restored");
    var session = accounts.transaction(() -> accounts.issueSession(user));
    assertEquals(200, put(session.token(), Map.of("enabled", true)).statusCode());
    clock.instant = Instant.parse("2026-12-07T12:00:00Z");
    assertEquals(204, post(session.token(), "{}", Map.of()).statusCode());
    assertEquals(1, days(user));
    var saved =
        db.queryForMap(
            "SELECT opted_in_at, generation FROM app.usage_activity_consent WHERE user_id=?", user);
    assertEquals(200, put(session.token(), Map.of("enabled", false)).statusCode());
    assertEquals(0, days(user));
    db.update("DELETE FROM app.usage_recording_generation");
    db.update(
        """
        INSERT INTO app.usage_activity_consent (user_id, opted_in_at, generation)
        VALUES (?, ?, ?)
        """,
        user,
        saved.get("opted_in_at"),
        saved.get("generation"));
    assertEquals(false, json(get("/api/account/usage-activity", session.token())).get("enabled"));
    clock.instant = Instant.parse("2026-12-08T12:00:00Z");
    assertEquals(204, post(session.token(), "{}", Map.of()).statusCode());
    assertEquals(0, days(user));
    assertEquals(200, put(session.token(), Map.of("enabled", true)).statusCode());
    assertEquals(204, post(session.token(), "{}", Map.of()).statusCode());
    assertEquals(List.of(LocalDate.of(2026, 12, 8)), activityDays(user));
  }

  void recordAt(String token, String instant) {
    clock.instant = Instant.parse(instant);
    usage.record(token);
  }

  void cover(LocalDate firstDay, LocalDate dayAfterLast) {
    Instant start =
        firstDay.atStartOfDay(UsageActivity.IST).toInstant().minus(Duration.ofMinutes(1));
    Instant end =
        dayAfterLast.atStartOfDay(UsageActivity.IST).toInstant().plus(Duration.ofMinutes(20));
    db.update(
        """
        INSERT INTO app.usage_collection_beats (beat_at)
        SELECT gs FROM generate_series(?::timestamptz, ?::timestamptz, interval '20 minutes') AS gs
        ON CONFLICT DO NOTHING
        """,
        Timestamp.from(start),
        Timestamp.from(end));
  }

  final Map<String, String> adminCookies = new HashMap<>();

  void openAdmin(String token) {
    adminCookies.put(token, AdminTestSessions.mint(db, accounts, token));
  }

  Map<String, Object> overview(String token) throws Exception {
    openAdmin(token);
    var response = get("/api/admin/overview", token, Map.of("X-Naukri247-Overview", "2"));
    assertEquals(200, response.statusCode(), response.body());
    assertPrivate(response);
    return json(response);
  }

  @SuppressWarnings("unchecked")
  static Map<String, Object> usageOf(Map<String, Object> body) {
    return (Map<String, Object>) body.get("usageActivity");
  }

  @SuppressWarnings("unchecked")
  static Map<String, Object> obj(Object value) {
    return (Map<String, Object>) value;
  }

  static long num(Object value) {
    return ((Number) value).longValue();
  }

  long insert(String slug) {
    var when = Timestamp.from(Instant.parse("2026-01-01T00:00:00Z"));
    db.update(
        """
        INSERT INTO app.users(
          email,email_verified_at,username,full_name,created_at,last_login_at,status)
        VALUES (?,?,?,?,?,?,?)
        """,
        email(slug),
        when,
        "usage." + slug,
        "Usage Fixture",
        when,
        when,
        "active");
    ConsentFixture.accepted(accounts, userId(slug));
    return userId(slug);
  }

  long userId(String slug) {
    return db.queryForObject("SELECT id FROM app.users WHERE email=?", Long.class, email(slug));
  }

  static String email(String slug) {
    return "usage-" + slug + "@example.test";
  }

  int days(long user) {
    return db.queryForObject(
        "SELECT count(*) FROM app.usage_activity_days WHERE user_id=?", Integer.class, user);
  }

  List<LocalDate> activityDays(long user) {
    return db.query(
        "SELECT activity_day FROM app.usage_activity_days WHERE user_id=? ORDER BY 1",
        (rs, n) -> rs.getObject(1, LocalDate.class),
        user);
  }

  HttpResponse<String> get(String path, String token) throws Exception {
    return get(path, token, Map.of());
  }

  HttpResponse<String> get(String path, String token, Map<String, String> headers)
      throws Exception {
    return send("GET", path, token, null, null, headers);
  }

  HttpResponse<String> put(String token, Map<String, Object> body) throws Exception {
    return send(
        "PUT",
        "/api/account/usage-activity",
        token,
        ORIGIN,
        JSONObjectUtils.toJSONString(body),
        Map.of());
  }

  HttpResponse<String> post(String token, String body, Map<String, String> headers)
      throws Exception {
    return send("POST", "/api/account/usage-activity", token, ORIGIN, body, headers);
  }

  HttpResponse<String> send(
      String method,
      String path,
      String token,
      String origin,
      String body,
      Map<String, String> headers)
      throws Exception {
    var builder = HttpRequest.newBuilder(URI.create("http://127.0.0.1:" + port + path));
    if (token != null) {
      String cookie = "__Host-naukri247_session=" + token;
      if (adminCookies.containsKey(token))
        cookie += "; " + AdminGuard.COOKIE + "=" + adminCookies.get(token);
      builder.header("Cookie", cookie);
    }
    if (origin != null) builder.header("Origin", origin);
    if (body != null) {
      builder.header("Content-Type", "application/json");
      if (!headers.containsKey("omit-csrf")) builder.header("X-CSRF-Token", accounts.csrf(token));
      builder.method(method, HttpRequest.BodyPublishers.ofString(body));
    } else builder.GET();
    headers.forEach(
        (name, value) -> {
          if (!name.equals("omit-csrf")) builder.header(name, value);
        });
    return http.send(builder.build(), HttpResponse.BodyHandlers.ofString());
  }

  static Map<String, Object> json(HttpResponse<String> response) throws Exception {
    return JSONObjectUtils.parse(response.body());
  }

  static void assertNoAccount(Object value) {
    if (value instanceof Map<?, ?> map) {
      for (var entry : map.entrySet()) {
        assertFalse(
            Set.of("userId", "accountId", "email", "username", "user_id").contains(entry.getKey()));
        assertNoAccount(entry.getValue());
      }
    } else if (value instanceof Iterable<?> list) {
      for (Object item : list) assertNoAccount(item);
    } else if (value instanceof String text) {
      assertFalse(text.contains("@"));
      assertFalse(text.contains("usage."));
    }
  }

  static void assertPrivate(HttpResponse<?> response) {
    assertEquals("private, no-store", response.headers().firstValue("Cache-Control").orElse(""));
    assertTrue(response.headers().firstValue("Vary").orElse("").contains("Cookie"));
    assertEquals("no-referrer", response.headers().firstValue("Referrer-Policy").orElse(""));
  }

  void cleanup() {
    db.update(
        """
        DELETE FROM app.security_log WHERE user_id IN
          (SELECT id FROM app.users WHERE email LIKE 'usage-%@example.test')
        """);
    db.update(
        """
        DELETE FROM app.sessions WHERE user_id IN
          (SELECT id FROM app.users WHERE email LIKE 'usage-%@example.test')
        """);
    db.update("DELETE FROM app.users WHERE email LIKE 'usage-%@example.test'");
    db.update("DELETE FROM app.usage_observed_days");
    db.update("DELETE FROM app.usage_collection_beats");
    db.update("DELETE FROM app.usage_intake_gaps");
    db.update("DELETE FROM app.usage_collection_start");
  }
}
