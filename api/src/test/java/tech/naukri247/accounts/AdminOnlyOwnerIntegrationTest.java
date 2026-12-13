package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import com.nimbusds.jose.util.JSONObjectUtils;
import java.net.URI;
import java.net.http.*;
import java.sql.Date;
import java.sql.Timestamp;
import java.time.*;
import java.util.*;
import org.junit.jupiter.api.*;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.web.server.LocalServerPort;
import org.springframework.core.env.ConfigurableEnvironment;
import org.springframework.core.env.MapPropertySource;
import org.springframework.jdbc.core.JdbcTemplate;

/**
 * AS-1b: the configured owner is refused by job-seeker routes and left out of the dashboard counts.
 */
class AdminOnlyOwnerIntegrationTest extends JobsIntegrationSupport {
  private static final String ORIGIN = "https://naukri247.test";

  @LocalServerPort int port;
  @Autowired Accounts accounts;
  @Autowired JdbcTemplate db;
  @Autowired ConfigurableEnvironment environment;
  @Autowired AlertPublisher publisher;
  final Map<String, Object> ownerProperties = new HashMap<>();
  final HttpClient http =
      HttpClient.newBuilder().followRedirects(HttpClient.Redirect.NEVER).build();

  @BeforeEach
  void prepare() {
    if (environment.getPropertySources().get("admin-only-owner") == null)
      environment
          .getPropertySources()
          .addFirst(new MapPropertySource("admin-only-owner", ownerProperties));
    ownerProperties.clear();
    System.clearProperty(OwnerId.PROPERTY);
    clock.reset();
  }

  @AfterEach
  void cleanup() {
    db.update(
        """
        DELETE FROM jobs.admin_sessions WHERE account_id IN
          (SELECT id FROM app.users WHERE email LIKE 'adminonly-%@example.test')
        """);
    db.update(
        """
        DELETE FROM jobs.admin_grants WHERE account_id IN
          (SELECT id FROM app.users WHERE email LIKE 'adminonly-%@example.test')
        """);
    db.update(
        """
        DELETE FROM app.sessions WHERE user_id IN
          (SELECT id FROM app.users WHERE email LIKE 'adminonly-%@example.test')
        """);
    db.update(
        """
        DELETE FROM app.security_log WHERE user_id IN
          (SELECT id FROM app.users WHERE email LIKE 'adminonly-%@example.test')
        """);
    db.update("DELETE FROM app.users WHERE email LIKE 'adminonly-%@example.test'");
    ownerProperties.clear();
    System.clearProperty(OwnerId.PROPERTY);
    environment.getPropertySources().remove("admin-only-owner");
    clock.reset();
  }

  @Test
  void meFlagFollowsTheConfiguredOwnerAndClearsWhenTheSettingMoves() throws Exception {
    Person owner = person("owner");
    Person ordinary = person("ordinary");
    Person staff = person("staff");
    grant(staff, owner);
    own(owner.id);

    var ownerMe = json(send("GET", "/api/auth/me", owner.token, null));
    var ordinaryMe = json(send("GET", "/api/auth/me", ordinary.token, null));
    var staffMe = json(send("GET", "/api/auth/me", staff.token, null));
    assertEquals(true, ownerMe.get("adminOnly"));
    assertEquals(false, ownerMe.get("profilePrompt"));
    assertEquals(false, ordinaryMe.get("adminOnly"));
    assertEquals(false, staffMe.get("adminOnly"));

    clearOwner();
    assertEquals(false, json(send("GET", "/api/auth/me", owner.token, null)).get("adminOnly"));
    own("not-an-id");
    assertEquals(false, json(send("GET", "/api/auth/me", owner.token, null)).get("adminOnly"));

    own(staff.id);
    assertEquals(false, json(send("GET", "/api/auth/me", owner.token, null)).get("adminOnly"));
    assertEquals(true, json(send("GET", "/api/auth/me", staff.token, null)).get("adminOnly"));
    assertEquals(
        1,
        db.queryForObject(
            "SELECT count(*) FROM app.profiles WHERE user_id=?", Integer.class, staff.id));
  }

  @Test
  void jobSeekerRoutesRefuseTheOwnerAndLeaveOrdinaryAndStaffAlone() throws Exception {
    Person owner = person("gate-owner");
    Person ordinary = person("gate-ordinary");
    Person staff = person("gate-staff");
    grant(staff, owner);
    own(owner.id);
    int profiles = count("app.profiles");
    int resumes = count("app.resume_uploads");
    int searches = count("app.search_preferences");
    int alerts = count("app.email_alert_preferences");
    int days = count("app.usage_activity_days");
    int reports = count("jobs.job_reports");
    Timestamp ack =
        db.queryForObject(
            "SELECT profile_prompt_ack_at FROM app.users WHERE id=?", Timestamp.class, owner.id);

    var reads =
        List.of(
            "/api/profile",
            "/api/profile/catalog",
            "/api/profile/resume",
            "/api/search/preferences",
            "/api/jobs",
            "/api/jobs/9001",
            "/api/jobs/outage/catalog",
            "/api/tracker",
            "/api/tracker/suppressed",
            "/api/account/email-alerts",
            "/api/account/usage-activity");
    for (String path : reads) {
      var refused = send("GET", path, owner.token, null);
      assertEquals(403, refused.statusCode(), path + " " + refused.body());
      assertEquals("admin_only_account", code(refused), path);
      for (Person person : List.of(ordinary, staff)) {
        var allowed = send("GET", path, person.token, null);
        assertNotEquals(
            "admin_only_account",
            allowed.statusCode() == 403 ? code(allowed) : "",
            person.email + " " + path + " " + allowed.body());
      }
    }
    assertEquals(200, send("GET", "/api/jobs", ordinary.token, null).statusCode());
    assertEquals(200, send("GET", "/api/jobs", staff.token, null).statusCode());
    assertEquals(200, send("GET", "/api/account/sessions", owner.token, null).statusCode());
    var preview = send("GET", "/api/jobs/9001/preview", owner.token, null);
    assertNotEquals("admin_only_account", preview.statusCode() == 403 ? code(preview) : "");

    var writes =
        List.of(
            new Write("PUT", "/api/profile", "{\"version\":0,\"profile\":{}}"),
            new Write("POST", "/api/search/saved", "{\"name\":\"Later\",\"filters\":{}}"),
            new Write("PUT", "/api/search/default", "{\"filters\":{}}"),
            new Write("POST", "/api/matching/jobs", "{}"),
            new Write("POST", "/api/jobs/9001/report", "{\"reason\":\"other\"}"),
            new Write("PUT", "/api/tracker/jobs/9001", "{\"status\":\"saved\"}"),
            new Write("PUT", "/api/account/email-alerts", "{\"enabled\":true}"),
            new Write("PUT", "/api/account/usage-activity", "{\"enabled\":true}"),
            new Write("POST", "/api/account/usage-activity", "{}"),
            new Write("POST", "/api/account/profile-prompt", "{}"));
    for (Write write : writes) {
      var refused = send(write.method, write.path, owner.token, write.body);
      assertEquals(403, refused.statusCode(), write.path + " " + refused.body());
      assertEquals("admin_only_account", code(refused), write.path);
    }
    var resume =
        sendRaw(
            "POST",
            "/api/profile/resume",
            owner.token,
            "application/octet-stream",
            new byte[] {1, 2, 3});
    assertEquals(403, resume.statusCode(), resume.body());
    assertEquals("admin_only_account", code(resume));

    assertEquals(profiles, count("app.profiles"));
    assertEquals(resumes, count("app.resume_uploads"));
    assertEquals(searches, count("app.search_preferences"));
    assertEquals(alerts, count("app.email_alert_preferences"));
    assertEquals(days, count("app.usage_activity_days"));
    assertEquals(reports, count("jobs.job_reports"));
    assertEquals(
        ack,
        db.queryForObject(
            "SELECT profile_prompt_ack_at FROM app.users WHERE id=?", Timestamp.class, owner.id));

    var deleted =
        send("DELETE", "/api/account", owner.token, "{\"username\":\"" + owner.username + "\"}");
    assertEquals(403, deleted.statusCode(), deleted.body());
    assertEquals("owner_account", code(deleted));
    assertEquals(
        1, db.queryForObject("SELECT count(*) FROM app.users WHERE id=?", Integer.class, owner.id));

    own(staff.id);
    assertEquals(200, send("GET", "/api/jobs", owner.token, null).statusCode());
    assertEquals(403, send("GET", "/api/profile", staff.token, null).statusCode());
    assertEquals("admin_only_account", code(send("GET", "/api/profile", staff.token, null)));
    assertEquals(
        1,
        db.queryForObject(
            "SELECT count(*) FROM app.profiles WHERE user_id=?", Integer.class, staff.id));
  }

  @Test
  void dashboardCountsLeaveOutTheOwnerProfileAlertsAndActivity() throws Exception {
    clock.instant = Instant.parse("2026-06-15T08:00:00Z");
    LocalDate today = LocalDate.ofInstant(clock.instant, AdminOverview.IST);
    LocalDate reportDay = today.minusDays(1);
    var insertedDays = new ArrayList<LocalDate>();
    for (LocalDate day = reportDay.minusDays(29); !day.isAfter(reportDay); day = day.plusDays(1)) {
      int added =
          db.update(
              "INSERT INTO app.usage_observed_days(activity_day) VALUES (?) ON CONFLICT DO NOTHING",
              Date.valueOf(day));
      if (added == 1) insertedDays.add(day);
    }
    try {
      Person owner = person("kpiowner");
      own(owner.id);
      var before = overview(owner);
      Person ordinary = person("kpiordinary");
      Person staff = person("kpistaff");
      grant(staff, owner);
      for (Person person : List.of(owner, ordinary, staff)) {
        db.update(
            """
            INSERT INTO app.email_alert_preferences(user_id, opted_in_at, next_check_at)
            VALUES (?,?,?)
            """,
            person.id,
            accounts.now(),
            accounts.now());
        db.update(
            "INSERT INTO app.usage_activity_days(user_id, activity_day) VALUES (?,?)",
            person.id,
            Date.valueOf(reportDay));
      }
      var after = overview(owner);
      var beforeAccounts = accountsOf(before);
      var afterAccounts = accountsOf(after);
      assertEquals(2, num(after, "newVerified", "days7") - num(before, "newVerified", "days7"));
      assertEquals(2, num(after, "newVerified", "days30") - num(before, "newVerified", "days30"));
      assertEquals(
          2L,
          ((Number) afterAccounts.get("profiles")).longValue()
              - ((Number) beforeAccounts.get("profiles")).longValue());
      assertEquals(
          2L,
          ((Number) afterAccounts.get("alerts")).longValue()
              - ((Number) beforeAccounts.get("alerts")).longValue());
      var beforeUsage = usage(before);
      var afterUsage = usage(after);
      assertEquals(
          "measured", afterUsage.get("dau") instanceof Map<?, ?> dau ? dau.get("status") : null);
      assertEquals(2, countOf(afterUsage, "dau") - countOf(beforeUsage, "dau"));
      assertEquals(2, countOf(afterUsage, "mau") - countOf(beforeUsage, "mau"));
      String todayKey = today.toString();
      long signupDelta = 0;
      var beforeDays = days(before);
      var afterDays = days(after);
      for (String date : afterDays.keySet()) {
        signupDelta += afterDays.get(date) - beforeDays.getOrDefault(date, 0L);
        if (date.equals(todayKey))
          assertEquals(2L, afterDays.get(date) - beforeDays.getOrDefault(date, 0L));
      }
      assertEquals(2L, signupDelta);
    } finally {
      for (LocalDate day : insertedDays)
        db.update("DELETE FROM app.usage_observed_days WHERE activity_day=?", Date.valueOf(day));
    }
  }

  @Test
  void emailAlertSenderSkipsTheOwner() throws Exception {
    var budget =
        db.queryForMap("SELECT utc_day, attempts, next_attempt_at FROM app.email_alert_budget");
    db.update(
        "UPDATE app.email_alert_budget SET utc_day='-infinity', attempts=0,"
            + " next_attempt_at='-infinity'");
    clock.instant = Instant.parse("2020-06-15T06:00:00Z");
    List<Map.Entry<Long, Timestamp>> parked = List.of();
    try {
      Person owner = person("mail-owner");
      Person ordinary = person("mail-ordinary");
      own(owner.id);
      var due = Timestamp.from(Instant.parse("2019-01-01T00:00:00Z"));
      for (Person person : List.of(owner, ordinary))
        db.update(
            """
            INSERT INTO app.email_alert_preferences(user_id, opted_in_at, next_check_at)
            VALUES (?,?,?)
            """,
            person.id,
            due,
            due);
      parked =
          db.query(
              """
              SELECT user_id, next_check_at FROM app.email_alert_preferences
              WHERE user_id NOT IN (?, ?)
              """,
              (rs, n) -> Map.entry(rs.getLong(1), rs.getTimestamp(2)),
              owner.id,
              ordinary.id);
      db.update(
          """
          UPDATE app.email_alert_preferences SET next_check_at=?
          WHERE user_id NOT IN (?, ?)
          """,
          Timestamp.from(Instant.parse("2099-01-01T00:00:00Z")),
          owner.id,
          ordinary.id);
      var claim = publisher.claim();
      assertNotNull(claim);
      assertEquals(ordinary.id, claim.user());
      assertNull(
          db.queryForObject(
              "SELECT claim_id FROM app.email_alert_preferences WHERE user_id=?",
              UUID.class,
              owner.id));
      db.update("DELETE FROM app.email_alert_preferences WHERE user_id=?", ordinary.id);
      assertNull(publisher.claim());
    } finally {
      for (var row : parked)
        db.update(
            "UPDATE app.email_alert_preferences SET next_check_at=? WHERE user_id=?",
            row.getValue(),
            row.getKey());
      db.update(
          "UPDATE app.email_alert_budget SET utc_day=?, attempts=?, next_attempt_at=?",
          budget.get("utc_day"),
          budget.get("attempts"),
          budget.get("next_attempt_at"));
    }
  }

  private Map<String, Object> overview(Person owner) throws Exception {
    String admin = AdminTestSessions.mint(db, accounts, owner.token);
    var response =
        send(
            "GET",
            "/api/admin/overview",
            owner.token,
            null,
            admin,
            Map.of("X-Naukri247-Overview", "2"));
    assertEquals(200, response.statusCode(), response.body());
    return json(response);
  }

  @SuppressWarnings("unchecked")
  private static Map<String, Object> accountsOf(Map<String, Object> body) {
    return (Map<String, Object>) body.get("accounts");
  }

  @SuppressWarnings("unchecked")
  private static Map<String, Object> usage(Map<String, Object> body) {
    return (Map<String, Object>) body.get("usageActivity");
  }

  private static long num(Map<String, Object> body, String group, String window) {
    return ((Number) ((Map<?, ?>) accountsOf(body).get(group)).get(window)).longValue();
  }

  @SuppressWarnings("unchecked")
  private static long countOf(Map<String, Object> usage, String window) {
    return ((Number) ((Map<String, Object>) usage.get(window)).get("count")).longValue();
  }

  @SuppressWarnings("unchecked")
  private static Map<String, Long> days(Map<String, Object> body) {
    var rows = (List<Map<String, Object>>) accountsOf(body).get("signupsByDay");
    var counts = new LinkedHashMap<String, Long>();
    for (var row : rows)
      counts.put((String) row.get("date"), ((Number) row.get("count")).longValue());
    return counts;
  }

  private int count(String table) {
    return db.queryForObject("SELECT count(*) FROM " + table, Integer.class);
  }

  private void grant(Person staff, Person owner) {
    db.update(
        """
        INSERT INTO jobs.admin_grants(account_id, roles, granted_by, granted_at)
        VALUES (?, string_to_array(?, ','), ?, ?)
        """,
        staff.id,
        "support",
        owner.id,
        accounts.now());
  }

  private void clearOwner() {
    applyOwner("");
  }

  private void own(long id) {
    applyOwner(Long.toString(id));
  }

  private void own(String value) {
    applyOwner(value);
  }

  private void applyOwner(String value) {
    ownerProperties.clear();
    ownerProperties.put(OwnerId.PROPERTY, value);
    if (value.isEmpty()) System.clearProperty(OwnerId.PROPERTY);
    else System.setProperty(OwnerId.PROPERTY, value);
    environment.getPropertySources().remove("admin-only-owner");
    environment
        .getPropertySources()
        .addFirst(new MapPropertySource("admin-only-owner", ownerProperties));
  }

  private Person person(String slug) {
    String email = "adminonly-" + slug + "@example.test";
    String username = ("ao" + slug.replaceAll("[^a-z0-9]", ""));
    if (username.length() > 30) username = username.substring(0, 30);
    db.update(
        """
        INSERT INTO app.users(
          email,email_verified_at,username,full_name,created_at,last_login_at,profile_prompt_ack_at)
        VALUES (?,?,?,?,?,?,?)
        """,
        email,
        accounts.now(),
        username,
        "Admin Only",
        accounts.now(),
        accounts.now(),
        accounts.now());
    long id = db.queryForObject("SELECT id FROM app.users WHERE email=?", Long.class, email);
    db.update(
        "INSERT INTO app.profiles(user_id, version, document, updated_at) VALUES"
            + " (?,1,'{}'::jsonb,?)",
        id,
        accounts.now());
    ConsentFixture.accepted(accounts, id);
    String token = accounts.transaction(() -> accounts.issueSession(id)).token();
    return new Person(id, email, username, token);
  }

  private HttpResponse<String> send(String method, String path, String session, String json)
      throws Exception {
    return send(method, path, session, json, null, Map.of());
  }

  private HttpResponse<String> send(
      String method,
      String path,
      String session,
      String json,
      String admin,
      Map<String, String> headers)
      throws Exception {
    var builder = HttpRequest.newBuilder(URI.create("http://127.0.0.1:" + port + path));
    headers.forEach(builder::header);
    if (session != null) {
      String cookie = "__Host-naukri247_session=" + session;
      if (admin != null) cookie += "; " + AdminGuard.COOKIE + "=" + admin;
      builder.header("Cookie", cookie);
      if (json != null) builder.header("X-CSRF-Token", accounts.csrf(session));
    }
    if (json != null) {
      builder.header("Origin", ORIGIN);
      builder.header("Content-Type", "application/json");
      builder.method(method, HttpRequest.BodyPublishers.ofString(json));
    } else if (method.equals("GET")) builder.GET();
    else builder.method(method, HttpRequest.BodyPublishers.noBody());
    return http.send(builder.build(), HttpResponse.BodyHandlers.ofString());
  }

  private HttpResponse<String> sendRaw(
      String method, String path, String session, String type, byte[] body) throws Exception {
    var builder =
        HttpRequest.newBuilder(URI.create("http://127.0.0.1:" + port + path))
            .header("Cookie", "__Host-naukri247_session=" + session)
            .header("X-CSRF-Token", accounts.csrf(session))
            .header("Origin", ORIGIN)
            .header("Content-Type", type)
            .method(method, HttpRequest.BodyPublishers.ofByteArray(body));
    return http.send(builder.build(), HttpResponse.BodyHandlers.ofString());
  }

  private static Map<String, Object> json(HttpResponse<String> response) throws Exception {
    return JSONObjectUtils.parse(response.body());
  }

  private static String code(HttpResponse<String> response) throws Exception {
    return (String) json(response).get("code");
  }

  private record Person(long id, String email, String username, String token) {}

  private record Write(String method, String path, String body) {}
}
