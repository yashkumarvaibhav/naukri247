package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.time.Duration;
import java.util.List;
import org.junit.jupiter.api.*;
import org.junit.jupiter.api.extension.ExtendWith;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.system.CapturedOutput;
import org.springframework.boot.test.system.OutputCaptureExtension;
import org.springframework.boot.test.web.server.LocalServerPort;
import org.springframework.jdbc.core.JdbcTemplate;

/** Job alerts on and off with the key from a mail, over HTTP and without a session. */
@ExtendWith(OutputCaptureExtension.class)
class AlertLinkIntegrationTest extends JobsIntegrationSupport {
  private static final String INVALID = "{\"code\":\"invalid_link\"}";
  private static final HttpClient HTTP = HttpClient.newHttpClient();
  @LocalServerPort int port;
  @Autowired Accounts accounts;
  @Autowired EmailAlerts alerts;
  @Autowired Profiles profiles;
  @Autowired JdbcTemplate db;
  private long user;
  private String key;

  @BeforeEach
  void prepare() {
    clean();
    user = user("holder");
    complete(user);
    key = key(user);
    alerts(user);
  }

  @AfterEach
  void clean() {
    String users = "(SELECT id FROM app.users WHERE username LIKE 'link-ci-%')";
    db.update("DELETE FROM app.security_log WHERE user_id IN " + users);
    db.update("DELETE FROM app.sessions WHERE user_id IN " + users);
    db.update("DELETE FROM app.users WHERE username LIKE 'link-ci-%'");
    clock.reset();
  }

  @Test
  void theLinkTurnsAlertsOffAndOnAgainAndNothingElse(CapturedOutput output) throws Exception {
    long other = user("other");
    alerts(other);
    assertAnswer(200, "{\"enabled\":false}", send(key, false));
    assertFalse(on(user));
    assertAnswer(200, "{\"enabled\":false}", send(key, false)); // used twice
    assertFalse(on(user));
    assertAnswer(200, "{\"enabled\":true}", send(key, true));
    assertAnswer(200, "{\"enabled\":true}", send(key, true));
    assertTrue(on(user));
    assertTrue(on(other), "another account stays as it was");
    // Only the switch: no session comes back, and the key is not one.
    assertTrue(send(key, true).headers().firstValue("set-cookie").isEmpty());
    var me =
        HTTP.send(
            HttpRequest.newBuilder(uri("/api/account/email-alerts"))
                .header("Cookie", "__Host-naukri247_session=" + key.substring(0, 43))
                .build(),
            HttpResponse.BodyHandlers.ofString());
    assertEquals(401, me.statusCode());
    assertFalse(output.getAll().contains(key));
  }

  @Test
  void oldChangedForeignAndDeletedLinksGetOneAnswer() throws Exception {
    String changed = (key.startsWith("B") ? "C" : "B") + key.substring(1);
    String foreign =
        new AlertLinks(new Crypto(RecordedProvider.settings()), clock).create(user);
    long gone = user("gone");
    String deleted = key(gone);
    db.update("DELETE FROM app.users WHERE id=?", gone);
    for (String bad : List.of(changed, foreign, deleted, "", "x", Long.toString(user)))
      for (boolean enabled : new boolean[] {false, true})
        assertAnswer(404, INVALID, send(bad, enabled));
    assertTrue(on(user));
    clock.advance(Duration.ofDays(60));
    assertAnswer(404, INVALID, send(key, false));
    assertTrue(on(user));
  }

  @Test
  void turningOnNeedsWhatAccountSettingsNeeds() throws Exception {
    String settings = "{\"code\":\"settings_required\"}";
    send(key, false);
    db.update("UPDATE app.users SET status='locked' WHERE id=?", user);
    assertAnswer(409, settings, send(key, true));
    db.update("UPDATE app.users SET status='active' WHERE id=?", user);
    db.update("DELETE FROM app.profiles WHERE user_id=?", user);
    assertAnswer(409, settings, send(key, true));
    assertFalse(on(user));

    // This account hasn't accepted the current Terms. Turning off still works.
    long pending = insert("pending");
    complete(pending);
    String withoutConsent = key(pending);
    alerts(pending);
    assertAnswer(200, "{\"enabled\":false}", send(withoutConsent, false));
    assertAnswer(409, settings, send(withoutConsent, true));
    assertFalse(on(pending));
  }

  @Test
  void onlyTheExactRequestIsAccepted() throws Exception {
    String off = body(key, false);
    assertEquals(403, post("/api/alerts/link", off, null, "application/json").statusCode());
    assertEquals(
        403, post("/api/alerts/link", off, "https://evil.example", "application/json").statusCode());
    String form = "application/x-www-form-urlencoded";
    assertEquals(415, post("/api/alerts/link", "a=b", RecordedProvider.ORIGIN, form).statusCode());
    assertEquals(
        400,
        post("/api/alerts/link?key=" + key, off, RecordedProvider.ORIGIN, "application/json")
            .statusCode());
    for (String bad :
        List.of(
            "",
            "[]",
            "{\"key\":\"" + key + "\"}",
            "{\"key\":\"" + key + "\",\"enabled\":\"false\"}",
            "{\"key\":1,\"enabled\":false}",
            "{\"key\":\"" + key + "\",\"enabled\":false,\"user\":1}"))
      assertEquals(
          400,
          post("/api/alerts/link", bad, RecordedProvider.ORIGIN, "application/json").statusCode(),
          bad);
    var opened =
        HTTP.send(
            HttpRequest.newBuilder(uri("/api/alerts/link")).build(),
            HttpResponse.BodyHandlers.ofString());
    assertNotEquals(200, opened.statusCode());
    assertTrue(on(user));
  }

  private HttpResponse<String> send(String key, boolean enabled) throws Exception {
    return post(
        "/api/alerts/link", body(key, enabled), RecordedProvider.ORIGIN, "application/json");
  }

  private static String body(String key, boolean enabled) {
    return "{\"key\":\"" + key + "\",\"enabled\":" + enabled + "}";
  }

  private HttpResponse<String> post(String path, String body, String origin, String type)
      throws Exception {
    var request =
        HttpRequest.newBuilder(uri(path))
            .header("Content-Type", type)
            .POST(HttpRequest.BodyPublishers.ofString(body));
    if (origin != null) request.header("Origin", origin);
    return HTTP.send(request.build(), HttpResponse.BodyHandlers.ofString());
  }

  private URI uri(String path) {
    return URI.create("http://127.0.0.1:" + port + path);
  }

  private static void assertAnswer(int status, String body, HttpResponse<String> response) {
    assertEquals(status, response.statusCode(), response.body());
    assertEquals(body, response.body());
    assertEquals("private, no-store", response.headers().firstValue("cache-control").orElseThrow());
  }

  private String key(long id) {
    String address = alerts.offAddress(id);
    assertTrue(address.startsWith(RecordedProvider.ORIGIN + "/alerts/off?key="));
    return address.substring(address.indexOf('=') + 1);
  }

  private void alerts(long id) {
    db.update(
        """
        INSERT INTO app.email_alert_preferences (user_id,opted_in_at,next_check_at) VALUES (?,?,?)
        """,
        id,
        accounts.now(),
        accounts.after(Duration.ofDays(1)));
  }

  private boolean on(long id) {
    return db.queryForObject(
        "SELECT EXISTS (SELECT FROM app.email_alert_preferences WHERE user_id=?)",
        Boolean.class,
        id);
  }

  private long user(String suffix) {
    long id = insert(suffix);
    ConsentFixture.accepted(accounts, id);
    return id;
  }

  private long insert(String suffix) {
    String name = "link-ci-" + suffix;
    return db.queryForObject(
            """
            INSERT INTO app.users(email,email_verified_at,username,full_name,created_at,last_login_at,profile_prompt_ack_at)
            VALUES (?,now(),?,'Private synthetic profile',now(),now(),now()) RETURNING id
            """,
            Long.class,
            name + "@example.test",
            name);
  }

  private void complete(long id) {
    var p = Profiles.JSON.createObjectNode();
    p.putObject("basics").put("name", "Private profile").put("headline", "Engineer").put("city", "Pune");
    p.put("experienceOverride", 4);
    var preferences = p.putObject("preferences");
    preferences.putArray("roles").add("backend");
    preferences.putArray("jobTypes").add("full_time");
    preferences.putArray("workModes").add("hybrid");
    preferences.putArray("locations").add("Pune");
    var skills = p.putArray("skills");
    for (int i = 0; i < 5; i++) skills.addObject().put("name", "Skill" + i).put("custom", true);
    p.putArray("projects")
        .addObject()
        .put("title", "Fixture project")
        .put("oneLiner", "Fixture experience")
        .put("start", "2026-09")
        .put("end", "2026-10")
        .putArray("skills");
    String token = accounts.transaction(() -> accounts.issueSession(id)).token();
    profiles.save(token, Profiles.JSON.createObjectNode().put("version", 0).set("profile", p));
  }
}
