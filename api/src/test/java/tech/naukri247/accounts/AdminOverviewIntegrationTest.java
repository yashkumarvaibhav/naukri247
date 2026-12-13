package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import com.nimbusds.jose.util.JSONObjectUtils;
import java.net.URI;
import java.net.http.*;
import java.sql.Timestamp;
import java.time.*;
import java.time.temporal.ChronoUnit;
import java.util.*;
import java.util.stream.Collectors;
import org.junit.jupiter.api.*;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.web.server.LocalServerPort;
import org.springframework.core.env.ConfigurableEnvironment;
import org.springframework.core.env.MapPropertySource;
import org.springframework.jdbc.core.JdbcTemplate;

/** Synthetic owner id and account rows. No production data. */
class AdminOverviewIntegrationTest extends JobsIntegrationSupport {
  static final Instant FIXED = Instant.parse("2026-12-07T12:00:00Z");
  static final LocalDate TODAY = LocalDate.ofInstant(FIXED, AdminOverview.IST);
  static final LocalDate START_7 = TODAY.minusDays(6);
  static final LocalDate START_30 = TODAY.minusDays(29);

  @LocalServerPort int port;
  @Autowired Accounts accounts;
  @Autowired JdbcTemplate db;
  @Autowired ConfigurableEnvironment environment;
  final Map<String, Object> ownerProperties = new HashMap<>();
  final Map<String, String> adminCookies = new HashMap<>();
  final HttpClient http =
      HttpClient.newBuilder().followRedirects(HttpClient.Redirect.NEVER).build();

  @BeforeEach
  void prepare() {
    if (environment.getPropertySources().get("admin-owner-test") == null) {
      environment
          .getPropertySources()
          .addFirst(new MapPropertySource("admin-owner-test", ownerProperties));
    }
    ownerProperties.clear();
    adminCookies.clear();
    clock.instant = FIXED;
    cleanup();
    assertEquals(LocalDate.of(2026, 12, 7), TODAY);
    assertEquals(LocalDate.of(2026, 12, 1), START_7);
    assertEquals(LocalDate.of(2026, 11, 8), START_30);
  }

  @AfterEach
  void restore() {
    AdminOverview.betweenAccountReads = null;
    cleanup();
    ownerProperties.clear();
    System.clearProperty(OwnerId.PROPERTY);
    clock.reset();
  }

  @Test
  void ownerIdAcceptsOnlyACanonicalPositiveLong() {
    assertNull(OwnerId.parse(null));
    for (String raw :
        new String[] {
          "", " ", "0", "-1", "042", "1.5", "1e2", "+1", "1 ", " 1", "9999999999999999999"
        }) assertNull(OwnerId.parse(raw), raw);
    assertEquals(SyntheticOwner.ID, OwnerId.parse(Long.toString(SyntheticOwner.ID)));
    assertFalse(OwnerId.matches(null, SyntheticOwner.ID));
    assertFalse(OwnerId.matches("1", SyntheticOwner.ID));
    assertTrue(OwnerId.matches(Long.toString(SyntheticOwner.ID), SyntheticOwner.ID));
  }

  @Test
  void deniesMissingInvalidOrdinaryExpiredAndRevokedSessions() throws Exception {
    ownerSetting(Long.toString(SyntheticOwner.ID));
    var signedOut = get("/api/admin/overview", null);
    assertEquals(401, signedOut.statusCode());
    assertPrivate(signedOut);
    assertEquals("signed_out", code(signedOut));

    String owner = ownerToken();
    var ordinary = insert("ordinary", FIXED, FIXED, "active");
    ConsentFixture.accepted(accounts, ordinary);
    String ordinaryToken = accounts.transaction(() -> accounts.issueSession(ordinary)).token();
    denied(ordinaryToken, "admin_mode_required");
    denied(get("/api/admin/overview?owner=1", ordinaryToken, ownerHeader()), "admin_mode_required");
    denied(
        request("GET", "/api/admin/overview", ordinaryToken, ownerHeader()), "admin_mode_required");
    openAdmin(owner);

    for (String setting : new String[] {null, "", "nope", "0", "042", Long.toString(ordinary)}) {
      ownerSetting(setting);
      denied(owner, "forbidden");
    }
    ownerSetting(Long.toString(SyntheticOwner.ID));
    db.update("UPDATE app.users SET status='locked' WHERE id=?", SyntheticOwner.ID);
    denied(owner, "account_unavailable");
    db.update("UPDATE app.users SET status='deleting' WHERE id=?", SyntheticOwner.ID);
    denied(owner, "account_unavailable");
    db.update("UPDATE app.users SET status='active' WHERE id=?", SyntheticOwner.ID);

    db.update(
        "UPDATE app.sessions SET expires_at=? WHERE token_hash=?",
        Timestamp.from(FIXED.minusSeconds(5)),
        Crypto.hash(owner));
    denied(owner, "signed_out");
    String renewed = accounts.transaction(() -> accounts.issueSession(SyntheticOwner.ID)).token();
    db.update("DELETE FROM app.sessions WHERE token_hash=?", Crypto.hash(renewed));
    denied(renewed, "signed_out");

    String current = accounts.transaction(() -> accounts.issueSession(SyntheticOwner.ID)).token();
    openAdmin(current);
    db.update(
        "UPDATE app.users SET last_login_at=? WHERE id=?",
        Timestamp.from(FIXED.minus(Duration.ofDays(400))),
        SyntheticOwner.ID);
    var queried = get("/api/admin/overview?accountId=" + SyntheticOwner.ID, current, ownerHeader());
    assertEquals(
        SyntheticOwner.ID,
        db.queryForObject(
                "SELECT user_id FROM app.sessions WHERE token_hash=?",
                Long.class,
                Crypto.hash(current))
            .longValue());
    assertEquals(Long.toString(SyntheticOwner.ID), environment.getProperty(OwnerId.PROPERTY));
    assertEquals(400, queried.statusCode(), queried.body());
    assertPrivate(queried);
    assertEquals("invalid_request", code(queried));
    assertFalse(queried.body().contains("signupsByDay"));

    var post =
        request("POST", "/api/admin/overview", current, Map.of("Content-Type", "application/json"));
    assertEquals(403, post.statusCode());
    assertEquals("private, no-store", post.headers().firstValue("Cache-Control").orElse(""));
    assertEquals("no-referrer", post.headers().firstValue("Referrer-Policy").orElse(""));
    assertEquals("csrf", code(post));

    var ok = get("/api/admin/overview", current, ownerHeader());
    assertEquals(200, ok.statusCode());
    assertPrivate(ok);
    assertFalse(ok.body().contains("@"));
    assertFalse(ok.body().contains(Long.toString(SyntheticOwner.ID)));
    var body = JSONObjectUtils.parse(ok.body());
    assertEquals(
        Set.of("generatedAt", "timezone", "windows", "accounts", "catalog"), body.keySet());
    assertEquals("Asia/Kolkata", body.get("timezone"));
    assertEquals(FIXED.toString(), body.get("generatedAt"));
    var shaped = get("/api/admin/overview", current, Map.of("X-Naukri247-Overview", "2"));
    assertEquals(200, shaped.statusCode(), shaped.body());
    var shapedBody = JSONObjectUtils.parse(shaped.body());
    assertTrue(shapedBody.containsKey("usageActivity"));
    assertTrue(shapedBody.containsKey("accounts"));
    assertFalse(shaped.body().contains("@"));
  }

  @Test
  void windowsAreInclusiveIstDaysAndDeletionRemovesTheAccount() throws Exception {
    ownerSetting(Long.toString(SyntheticOwner.ID));
    String token = ownerToken();
    var baseline = read(token);
    var past = FIXED.minus(Duration.ofDays(400));
    var people = new ArrayList<Person>();
    people.add(new Person("on7", istStart(START_7), istStart(START_7)));
    people.add(new Person("before7", istStart(START_7).minus(1, ChronoUnit.MICROS), past));
    people.add(new Person("on30", istStart(START_30), past));
    people.add(new Person("before30", istStart(START_30).minus(1, ChronoUnit.MICROS), FIXED));
    people.add(new Person("future", istStart(TODAY.plusDays(1)), istStart(TODAY.plusDays(1))));
    people.add(new Person("today", FIXED, FIXED));
    people.add(new Person("locked", FIXED, FIXED));
    people.add(new Person("deleting", FIXED, FIXED));
    people.add(new Person("sessions", FIXED, FIXED));
    var gone = new Person("gone", FIXED, FIXED);
    for (var person : people) insert(person, "active");
    insert(gone, "active");
    db.update("UPDATE app.users SET status='locked' WHERE email=?", email("locked"));
    db.update("UPDATE app.users SET status='deleting' WHERE email=?", email("deleting"));
    long sessionUser = userId("sessions");
    insertSession(sessionUser, "overview-session-a");
    insertSession(sessionUser, "overview-session-b");

    var withGone = new ArrayList<>(people);
    withGone.add(gone);
    assertDeltas(baseline, read(token), withGone);

    db.update("DELETE FROM app.sessions WHERE token_hash=?", "overview-session-b");
    db.update("DELETE FROM app.sessions WHERE user_id=?", userId("gone"));
    db.update("DELETE FROM app.security_log WHERE user_id=?", userId("gone"));
    db.update("DELETE FROM app.users WHERE email=?", email("gone"));
    db.update(
        """
        INSERT INTO app.auth_flows(id,preauth_hash,kind,stage,email,created_at,expires_at)
        VALUES (?::uuid,?,?,?,?,?,?)
        """,
        UUID.randomUUID(),
        "overview-pending-flow",
        "signup",
        "username",
        "overview-pending@example.test",
        Timestamp.from(FIXED),
        Timestamp.from(FIXED.plus(Duration.ofMinutes(30))));
    assertDeltas(baseline, read(token), people);
  }

  @Test
  void accountSnapshotSurvivesACommittedDeletionBetweenItsReads() throws Exception {
    ownerSetting(Long.toString(SyntheticOwner.ID));
    String token = ownerToken();
    var baseline = read(token);
    var person = new Person("snapshot", FIXED, FIXED);
    insert(person, "active");
    var source = java.util.Objects.requireNonNull(db.getDataSource());
    AdminOverview.betweenAccountReads =
        () -> {
          try (var connection = source.getConnection();
              var sql = connection.prepareStatement("DELETE FROM app.users WHERE email=?")) {
            connection.setAutoCommit(true);
            sql.setString(1, email("snapshot"));
            assertEquals(1, sql.executeUpdate());
          } catch (java.sql.SQLException ex) {
            throw new IllegalStateException("snapshot delete failed");
          }
        };
    Map<String, Object> during;
    try {
      during = read(token);
    } finally {
      AdminOverview.betweenAccountReads = null;
    }
    assertDeltas(baseline, during, List.of(person));
    var accountsBody = obj(during.get("accounts"));
    assertTrue(count(accountsBody, "newVerified", "days30") <= num(accountsBody.get("verified")));
    assertDeltas(baseline, read(token), List.of());
  }

  @Test
  void catalogMatchesPublishedStatsAndCoverage() throws Exception {
    ownerSetting(Long.toString(SyntheticOwner.ID));
    String token = ownerToken();
    var body = read(token);
    var catalog = obj(body.get("catalog"));
    assertNotNull(catalog);
    assertEquals(
        Set.of(
            "jobs",
            "companies",
            "trackedCompanies",
            "fullTime",
            "internships",
            "updatedAt",
            "boards",
            "systems"),
        catalog.keySet());
    long jobs =
        db.queryForObject("SELECT count(*) FROM jobs.published_jobs", Long.class).longValue();
    long companies =
        db.queryForObject("SELECT count(DISTINCT company) FROM jobs.published_jobs", Long.class);
    long internships =
        db.queryForObject(
            "SELECT count(*) FILTER (WHERE job_type='internship') FROM jobs.published_jobs",
            Long.class);
    long fullTime =
        db.queryForObject(
            "SELECT count(*) FILTER (WHERE job_type='full-time') FROM jobs.published_jobs",
            Long.class);
    assertEquals(jobs, num(catalog.get("jobs")));
    assertEquals(companies, num(catalog.get("companies")));
    assertEquals(internships, num(catalog.get("internships")));
    assertEquals(fullTime, num(catalog.get("fullTime")));
    var refreshed =
        db.query(
            "SELECT refreshed_at FROM jobs.catalog_status",
            (rs, n) -> rs.getObject(1, OffsetDateTime.class));
    String freshness =
        refreshed.getFirst() == null ? null : refreshed.getFirst().toInstant().toString();
    assertEquals(freshness, catalog.get("updatedAt"));
    assertEquals(
        coverageSignature(),
        signature(catalog.get("systems"), catalog.get("boards"), catalog.get("trackedCompanies")));
    assertFalse(JSONObjectUtils.toJSONString(body).contains("PayPal"));
    assertFalse(JSONObjectUtils.toJSONString(body).contains("@"));

    Object systemsBefore = catalog.get("systems");
    long verified = num(obj(body.get("accounts")).get("verified"));
    try (var crawler = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var sql = crawler.createStatement()) {
      sql.execute("REVOKE SELECT ON jobs.published_jobs FROM naukri247_api");
      var during = obj(read(token).get("catalog"));
      assertNotNull(during);
      assertNull(during.get("jobs"));
      assertNull(during.get("companies"));
      assertNull(during.get("fullTime"));
      assertNull(during.get("internships"));
      assertEquals(
          signature(systemsBefore, catalog.get("boards"), catalog.get("trackedCompanies")),
          signature(during.get("systems"), during.get("boards"), during.get("trackedCompanies")));
      assertEquals(verified, num(obj(read(token).get("accounts")).get("verified")));
    } finally {
      try (var crawler = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
          var sql = crawler.createStatement()) {
        sql.execute("GRANT SELECT ON jobs.published_jobs TO naukri247_api");
      }
    }
    assertEquals(jobs, num(obj(read(token).get("catalog")).get("jobs")));
  }

  record Person(String slug, Instant verified, Instant login) {}

  void assertDeltas(Map<String, Object> before, Map<String, Object> after, List<Person> people) {
    int verified = people.size();
    int new7 = 0;
    int new30 = 0;
    int sign7 = 0;
    int sign30 = 0;
    var days = new HashMap<LocalDate, Integer>();
    for (var person : people) {
      LocalDate created = LocalDate.ofInstant(person.verified, AdminOverview.IST);
      LocalDate seen = LocalDate.ofInstant(person.login, AdminOverview.IST);
      if (!created.isBefore(START_7) && !created.isAfter(TODAY)) new7++;
      if (!created.isBefore(START_30) && !created.isAfter(TODAY)) new30++;
      if (!seen.isBefore(START_7) && !seen.isAfter(TODAY)) sign7++;
      if (!seen.isBefore(START_30) && !seen.isAfter(TODAY)) sign30++;
      if (!created.isBefore(START_30) && !created.isAfter(TODAY))
        days.merge(created, 1, Integer::sum);
    }
    var beforeAccounts = obj(before.get("accounts"));
    var afterAccounts = obj(after.get("accounts"));
    assertEquals(
        verified, num(afterAccounts.get("verified")) - num(beforeAccounts.get("verified")));
    assertEquals(
        new7,
        count(afterAccounts, "newVerified", "days7")
            - count(beforeAccounts, "newVerified", "days7"));
    assertEquals(
        new30,
        count(afterAccounts, "newVerified", "days30")
            - count(beforeAccounts, "newVerified", "days30"));
    assertEquals(
        sign7,
        count(afterAccounts, "signInActivity", "days7")
            - count(beforeAccounts, "signInActivity", "days7"));
    assertEquals(
        sign30,
        count(afterAccounts, "signInActivity", "days30")
            - count(beforeAccounts, "signInActivity", "days30"));
    var beforeDays = dayCounts(beforeAccounts);
    var afterDays = dayCounts(afterAccounts);
    assertEquals(30, afterDays.size());
    long signupDelta = 0;
    long recentDelta = 0;
    for (LocalDate date = START_30; !date.isAfter(TODAY); date = date.plusDays(1)) {
      assertTrue(beforeDays.containsKey(date.toString()), date.toString());
      assertTrue(afterDays.containsKey(date.toString()), date.toString());
      long delta = afterDays.get(date.toString()) - beforeDays.get(date.toString());
      assertEquals(days.getOrDefault(date, 0).longValue(), delta, date.toString());
      signupDelta += delta;
      if (!date.isBefore(START_7)) recentDelta += delta;
    }
    assertEquals(new30, signupDelta);
    assertEquals(new7, recentDelta);
    var windows = obj(after.get("windows"));
    assertEquals(START_7.toString(), obj(windows.get("days7")).get("start"));
    assertEquals(TODAY.toString(), obj(windows.get("days7")).get("end"));
    assertEquals(START_30.toString(), obj(windows.get("days30")).get("start"));
    assertEquals(TODAY.toString(), obj(windows.get("days30")).get("end"));
  }

  static Instant istStart(LocalDate day) {
    return day.atStartOfDay(AdminOverview.IST).toInstant();
  }

  String ownerToken() {
    var past = Timestamp.from(FIXED.minus(Duration.ofDays(400)));
    db.update(
        """
        INSERT INTO app.users(
          id,email,email_verified_at,username,full_name,created_at,last_login_at,profile_prompt_ack_at)
        OVERRIDING SYSTEM VALUE VALUES (?,?,?,?,?,?,?,?)
        """,
        SyntheticOwner.ID,
        email("owner"),
        past,
        "overview.owner",
        "Overview Owner",
        past,
        past,
        past);
    ConsentFixture.accepted(accounts, SyntheticOwner.ID);
    String token = accounts.transaction(() -> accounts.issueSession(SyntheticOwner.ID)).token();
    db.update("UPDATE app.users SET last_login_at=? WHERE id=?", past, SyntheticOwner.ID);
    return token;
  }

  long insert(Person person, String status) {
    return insert(person.slug, person.verified, person.login, status);
  }

  long insert(String slug, Instant verified, Instant login, String status) {
    db.update(
        """
        INSERT INTO app.users(
          email,email_verified_at,username,full_name,created_at,last_login_at,status)
        VALUES (?,?,?,?,?,?,?)
        """,
        email(slug),
        Timestamp.from(verified),
        "overview." + slug,
        "Overview Fixture",
        Timestamp.from(verified),
        Timestamp.from(login),
        status);
    return userId(slug);
  }

  void insertSession(long user, String hash) {
    db.update(
        """
        INSERT INTO app.sessions(token_hash,id,user_id,created_at,last_seen_at,expires_at)
        VALUES (?,?::uuid,?,?,?,?)
        """,
        hash,
        UUID.randomUUID(),
        user,
        Timestamp.from(FIXED),
        Timestamp.from(FIXED),
        Timestamp.from(FIXED.plus(Duration.ofDays(1))));
  }

  long userId(String slug) {
    return db.queryForObject("SELECT id FROM app.users WHERE email=?", Long.class, email(slug));
  }

  static String email(String slug) {
    return "overview-" + slug + "@example.test";
  }

  void ownerSetting(String value) {
    environment.getPropertySources().remove("admin-owner-test");
    ownerProperties.clear();
    if (value == null) System.clearProperty(OwnerId.PROPERTY);
    else {
      ownerProperties.put(OwnerId.PROPERTY, value);
      System.setProperty(OwnerId.PROPERTY, value);
    }
    environment
        .getPropertySources()
        .addFirst(new MapPropertySource("admin-owner-test", ownerProperties));
  }

  Map<String, Object> read(String token) throws Exception {
    openAdmin(token);
    var response = get("/api/admin/overview", token);
    assertEquals(
        200,
        response.statusCode(),
        response.body() + " owner=" + environment.getProperty(OwnerId.PROPERTY));
    assertPrivate(response);
    return JSONObjectUtils.parse(response.body());
  }

  void denied(String token, String expected) throws Exception {
    denied(get("/api/admin/overview", token), expected);
  }

  void denied(HttpResponse<String> response, String expected) throws Exception {
    assertNotEquals(200, response.statusCode());
    assertPrivate(response);
    assertEquals(expected, code(response));
    assertFalse(response.body().contains("signupsByDay"));
    assertFalse(response.body().contains("@"));
  }

  HttpResponse<String> get(String path, String session) throws Exception {
    return get(path, session, Map.of());
  }

  HttpResponse<String> get(String path, String session, Map<String, String> headers)
      throws Exception {
    return request("GET", path, session, headers);
  }

  HttpResponse<String> request(
      String method, String path, String session, Map<String, String> headers) throws Exception {
    var builder = HttpRequest.newBuilder(URI.create("http://127.0.0.1:" + port + path));
    if (method.equals("GET")) builder.GET();
    else builder.method(method, HttpRequest.BodyPublishers.ofString("{}"));
    if (session != null) {
      String cookie = "__Host-naukri247_session=" + session;
      if (adminCookies.containsKey(session))
        cookie += "; " + AdminGuard.COOKIE + "=" + adminCookies.get(session);
      builder.header("Cookie", cookie);
    }
    headers.forEach(builder::header);
    return http.send(builder.build(), HttpResponse.BodyHandlers.ofString());
  }

  static Map<String, String> ownerHeader() {
    return Map.of(
        "X-Naukri247-Owner",
        Long.toString(SyntheticOwner.ID),
        "X-Owner-Account-Id",
        Long.toString(SyntheticOwner.ID));
  }

  static void assertPrivate(HttpResponse<?> response) {
    assertEquals("private, no-store", response.headers().firstValue("Cache-Control").orElse(""));
    assertTrue(response.headers().firstValue("Vary").orElse("").contains("Cookie"));
    assertEquals("no-referrer", response.headers().firstValue("Referrer-Policy").orElse(""));
  }

  static String code(HttpResponse<String> response) throws Exception {
    return (String) JSONObjectUtils.parse(response.body()).get("code");
  }

  @SuppressWarnings("unchecked")
  static Map<String, Object> obj(Object value) {
    return (Map<String, Object>) value;
  }

  @SuppressWarnings("unchecked")
  static List<Map<String, Object>> rows(Object value) {
    return (List<Map<String, Object>>) value;
  }

  static long num(Object value) {
    return ((Number) value).longValue();
  }

  static long count(Map<String, Object> accounts, String group, String field) {
    return num(obj(accounts.get(group)).get(field));
  }

  static LinkedHashMap<String, Long> dayCounts(Map<String, Object> accounts) {
    var counts = new LinkedHashMap<String, Long>();
    for (var row : rows(accounts.get("signupsByDay"))) {
      assertEquals(Set.of("date", "count"), row.keySet());
      counts.put((String) row.get("date"), num(row.get("count")));
    }
    return counts;
  }

  String coverageSignature() {
    var table =
        db.queryForList("SELECT domain, platform, boards FROM jobs.published_coverage_boards");
    if (table.isEmpty()) return "unavailable";
    var totals = new TreeMap<String, Long>();
    var domains = new HashSet<String>();
    for (var row : table) {
      String domain = (String) row.get("domain");
      if (domain == null) continue;
      domains.add(domain);
      totals.merge(
          (String) row.get("platform"), ((Number) row.get("boards")).longValue(), Long::sum);
    }
    long boards = totals.values().stream().mapToLong(Long::longValue).sum();
    return domains.size()
        + ":"
        + boards
        + ":"
        + totals.entrySet().stream()
            .map(entry -> entry.getKey() + "=" + entry.getValue())
            .collect(Collectors.joining(","));
  }

  static String signature(Object systems, Object boards, Object tracked) {
    if (systems == null && boards == null && tracked == null) return "unavailable";
    return num(tracked)
        + ":"
        + num(boards)
        + ":"
        + rows(systems).stream()
            .map(row -> row.get("platform") + "=" + num(row.get("boards")))
            .collect(Collectors.joining(","));
  }

  void openAdmin(String session) {
    adminCookies.computeIfAbsent(session, token -> AdminTestSessions.mint(db, accounts, token));
  }

  void cleanup() {
    db.update(
        """
        DELETE FROM jobs.admin_sessions WHERE account_id=?
          OR account_id IN (SELECT id FROM app.users WHERE email LIKE 'overview-%@example.test')
        """,
        SyntheticOwner.ID);
    db.update(
        "DELETE FROM app.auth_flows WHERE email LIKE 'overview-%@example.test' OR user_id=?",
        SyntheticOwner.ID);
    db.update(
        """
        DELETE FROM app.sessions WHERE token_hash LIKE 'overview-session-%' OR user_id=?
          OR user_id IN (SELECT id FROM app.users WHERE email LIKE 'overview-%@example.test')
        """,
        SyntheticOwner.ID);
    db.update(
        """
        DELETE FROM app.security_log WHERE user_id=?
          OR user_id IN (SELECT id FROM app.users WHERE email LIKE 'overview-%@example.test')
        """,
        SyntheticOwner.ID);
    db.update(
        "DELETE FROM app.users WHERE id=? OR email LIKE 'overview-%@example.test'",
        SyntheticOwner.ID);
  }
}
