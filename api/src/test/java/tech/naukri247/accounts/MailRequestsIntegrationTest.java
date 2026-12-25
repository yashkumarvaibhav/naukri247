package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;
import static org.mockito.ArgumentMatchers.*;
import static org.mockito.Mockito.*;

import java.nio.file.Files;
import java.nio.file.Path;
import java.sql.Timestamp;
import java.time.Duration;
import java.time.Instant;
import java.util.*;
import org.junit.jupiter.api.*;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.core.env.Environment;
import org.springframework.jdbc.core.JdbcTemplate;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.node.ArrayNode;

/** Every mail the site sends, from the code that decides to send it to the provider's request. */
class MailRequestsIntegrationTest extends JobsIntegrationSupport {
  private static final String RECORDED = "mail-requests-before-branding.json";
  private static final String COMPANY = "Synthetic Mail Company";
  private static final long BASE = 151000;
  private static final List<String> SKILLS =
      List.of("Required0", "Required1", "Required2", "Required3", "Required4");
  private static final List<String> STEP_UPS =
      List.of("password", "two_step_on", "two_step_off", "recovery", "delete");

  @Autowired Accounts accounts;
  @Autowired EmailAlerts alerts;
  @Autowired Profiles profiles;
  @Autowired SearchPreferences searches;
  @Autowired MatchingJobsRead read;
  @Autowired Matching matching;
  @Autowired AdminFlags flags;
  @Autowired Totp totp;
  @Autowired AuthLimits limits;
  @Autowired Environment environment;
  @Autowired JdbcTemplate db;
  private final RecordedProvider provider = new RecordedProvider();
  private final Map<String, Long> companies = new HashMap<>();

  @BeforeEach
  void reset() throws Exception {
    clean();
    clock.instant = Instant.parse("2026-12-07T08:00:00Z");
  }

  @AfterEach
  void clean() throws Exception {
    db.update("DELETE FROM jobs.admin_staff_invites WHERE email LIKE 'mail-ci-%'");
    db.update("DELETE FROM app.auth_flows WHERE email LIKE 'mail-ci-%'");
    db.update("DELETE FROM app.email_codes WHERE email LIKE 'mail-ci-%'");
    db.update("DELETE FROM app.code_requests WHERE email LIKE 'mail-ci-%'");
    String users = "(SELECT id FROM app.users WHERE username LIKE 'mail-ci-%')";
    db.update("DELETE FROM app.security_log WHERE user_id IN " + users);
    db.update("DELETE FROM app.sessions WHERE user_id IN " + users);
    db.update("DELETE FROM app.users WHERE username LIKE 'mail-ci-%'");
    db.update(
        "UPDATE app.email_alert_budget SET"
            + " utc_day='-infinity',attempts=0,next_attempt_at='-infinity'");
    crawlerSql("DELETE FROM jobs.jobs WHERE id BETWEEN 151000 AND 151099");
    crawlerSql(
        "DELETE FROM jobs.boards WHERE company_id IN (SELECT id FROM jobs.companies WHERE"
            + " domain='syntheticmailcompany.example')");
    crawlerSql("DELETE FROM jobs.companies WHERE domain='syntheticmailcompany.example'");
    clock.reset();
  }

  /**
   * The file was recorded from f7a7a62, the last commit without branded mails. Every run leaves its
   * own requests beside the test reports.
   */
  @Test
  void switchedOffEveryRequestIsTheRecordedOne() throws Exception {
    sendAll(RecordedProvider.settings());
    assertEquals(10, provider.requests.size());
    var sent = Profiles.JSON.createArrayNode();
    for (int i = 0; i < provider.requests.size(); i++) sent.add(request(i));
    var reports = Files.createDirectories(Path.of("target/surefire-reports"));
    Files.writeString(
        reports.resolve(RECORDED),
        Profiles.JSON.writerWithDefaultPrettyPrinter().writeValueAsString(sent) + "\n");
    var recorded = Path.of("src/test/resources", RECORDED);
    assertTrue(Files.exists(recorded), "nothing recorded in " + recorded);
    var expected = (ArrayNode) Profiles.JSON.readTree(Files.readString(recorded));
    var actual = Profiles.JSON.readTree(sent.toString());
    assertEquals(expected.size(), actual.size());
    for (int i = 0; i < expected.size(); i++)
      assertEquals(expected.get(i), actual.get(i), RECORDED + " " + i);
  }

  /** Sign-up, recovery, five step-ups, support confirmation, staff invite and digest, in order. */
  private void sendAll(Settings settings) throws Exception {
    var sender = provider.sender(settings);
    var a = new Accounts(db, accounts.tx, clock, accounts.crypto, sender, environment);
    var codes = new EmailCodes(a);
    flow(a, codes, "signup", "198.51.100.1");
    flow(a, codes, "reset", "198.51.100.2");

    var user = user("member");
    var stepUp = new AccountStepUp(a, codes, totp, limits);
    for (int i = 0; i < STEP_UPS.size(); i++) {
      clock.advance(Duration.ofSeconds(61));
      assertEquals(
          200, stepUp.email(user.token, STEP_UPS.get(i), "198.51.100." + (10 + i)).status());
    }

    var guard = mock(AdminGuard.class);
    var context =
        new AdminContext(
            accounts.transaction(() -> accounts.session(user.token, false)),
            UUID.randomUUID(),
            true,
            List.of(),
            Set.of(),
            true,
            null,
            null,
            null,
            "recorded");
    when(guard.authorize(any(), anyString(), anyBoolean(), anyString())).thenReturn(context);
    when(guard.reason(any(), any(), anyString())).thenReturn("recorded for the test");
    var admin =
        new AdminSuite(
            a, guard, mock(AdminAudit.class), flags, null, sender, settings, List.of());
    admin.resendVerification(null, user.id, Map.of());
    var invite = admin.invite(null, Map.of("email", user.email, "roles", List.of("catalog")));
    masks.put(invite.get("token").toString(), "TOKEN");

    complete(user);
    assertTrue(alerts.settings(user.token, true).enabled());
    clock.advance(Duration.ofMinutes(1));
    job(0, "Backend Engineer, Payments");
    job(1, "Lead <b>Engineer</b>\n& \"Platform\"");
    var publisher =
        new AlertPublisher(
            a, alerts, searches, read, matching, settings, sender, flags, environment);
    var claim = publisher.claim();
    assertNotNull(claim);
    masks.put(claim.id().toString(), "ATTEMPT");
    publisher.dispatch(claim);
  }

  private final Map<String, String> masks = new HashMap<>();

  /** One request as JSON. The three random values are replaced by a word. */
  private JsonNode request(int index) {
    var request = provider.requests.get(index);
    var out = Profiles.JSON.createObjectNode();
    out.put("method", request.method());
    out.put("uri", request.uri().toString());
    out.put("timeout", request.timeout().orElseThrow().toString());
    var headers = out.putObject("headers");
    new TreeMap<>(request.headers().map())
        .forEach((name, values) -> headers.put(name, mask(String.join("\n", values))));
    out.set("body", Profiles.JSON.readTree(mask(RecordedProvider.body(request))));
    return out;
  }

  private String mask(String text) {
    for (var mask : masks.entrySet()) text = text.replace(mask.getKey(), mask.getValue());
    return text.replaceAll("\\bcode is [0-9]{6}\\b", "code is CODE");
  }

  private void flow(Accounts a, EmailCodes codes, String kind, String ip) {
    var id = UUID.randomUUID();
    String preauth = "mail-ci-" + id;
    db.update(
        """
        INSERT INTO app.auth_flows(id,preauth_hash,kind,stage,email,created_at,expires_at)
        VALUES (?,?,?,'verify',?,?,?)
        """,
        id,
        Crypto.hash(preauth),
        kind,
        "mail-ci-" + kind + "@example.test",
        a.now(),
        a.after(Duration.ofMinutes(15)));
    assertEquals(200, codes.request(preauth, id, ip).status());
  }

  private record User(long id, String token, String email) {}

  private User user(String suffix) {
    String name = "mail-ci-" + suffix, email = name + "@example.test";
    long id =
        db.queryForObject(
            """
            INSERT INTO app.users(email,email_verified_at,username,full_name,created_at,last_login_at,profile_prompt_ack_at)
            VALUES (?,now(),?,'Private synthetic profile',now(),now(),now()) RETURNING id
            """,
            Long.class,
            email,
            name);
    ConsentFixture.accepted(accounts, id);
    return new User(id, accounts.transaction(() -> accounts.issueSession(id)).token(), email);
  }

  private void complete(User user) {
    var p = Profiles.JSON.createObjectNode();
    p.putObject("basics")
        .put("name", "Private synthetic profile")
        .put("headline", "Engineer")
        .put("city", "Bengaluru");
    p.put("experienceOverride", 10);
    var pref = p.putObject("preferences");
    pref.putArray("roles").add("backend");
    pref.putArray("jobTypes").add("full_time");
    pref.putArray("workModes").add("hybrid");
    pref.putArray("locations").add("Bengaluru");
    var skills = p.putArray("skills");
    var use =
        p.putArray("projects")
            .addObject()
            .put("title", "Fixture project")
            .put("oneLiner", "Fixture experience")
            .put("start", "2026-09")
            .put("end", "2026-10")
            .putArray("skills");
    for (String name : SKILLS) {
      skills.addObject().put("name", name).put("custom", true);
      use.addObject().put("name", name).put("custom", true);
    }
    profiles.save(user.token, Profiles.JSON.createObjectNode().put("version", 0).set("profile", p));
  }

  private void job(int number, String title) throws Exception {
    long id = BASE + number;
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"))) {
      JobSeed.insert(
          c,
          companies,
          JobSeed.job(
              id,
              title,
              COMPANY,
              "software_it",
              "Bengaluru",
              "full-time",
              4,
              6,
              "2026-11-01T00:00:00Z",
              "https://example.test/" + id,
              null));
      try (var ps =
          c.prepareStatement(
              """
              UPDATE jobs.jobs SET first_seen_at=?,work_mode='hybrid',subdomains='{backend}',seniority='senior',
                details=?::jsonb || '{"work_mode":{"value":"hybrid","source":"api","confidence":"high"},
                                      "seniority":{"value":"senior","confidence":"high"}}'::jsonb WHERE id=?
              """)) {
        ps.setTimestamp(1, Timestamp.from(clock.instant()));
        ps.setString(
            2,
            Profiles.JSON.writeValueAsString(Map.of("skills_required", Map.of("value", SKILLS))));
        ps.setLong(3, id);
        ps.executeUpdate();
      }
    }
  }

  private static void crawlerSql(String sql) throws Exception {
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var s = c.createStatement()) {
      s.executeUpdate(sql);
    }
  }
}
