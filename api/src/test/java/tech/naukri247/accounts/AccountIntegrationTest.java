package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import com.nimbusds.jose.util.JSONObjectUtils;
import java.net.*;
import java.net.http.*;
import java.time.*;
import java.util.*;
import java.util.concurrent.*;
import org.junit.jupiter.api.*;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.test.web.server.LocalServerPort;
import org.springframework.context.annotation.*;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.test.context.*;

@SpringBootTest(
    webEnvironment = SpringBootTest.WebEnvironment.RANDOM_PORT,
    classes = {Application.class, AccountIntegrationTest.Fixtures.class})
class AccountIntegrationTest {
  static final FakeProviders provider = new FakeProviders(0);
  static final TestClock clock = new TestClock();
  static final String PEPPER = UUID.randomUUID().toString() + UUID.randomUUID(),
      TOTP_KEY =
          Base64.getEncoder().encodeToString(new java.security.SecureRandom().generateSeed(32));
  static final String PASSWORD = "River lanterns in November 2026";

  static class Fixtures {
    @Bean
    @Primary
    Clock testClock() {
      return clock;
    }

    @Bean
    @Primary
    EmailSender fakeSender() {
      return provider::send;
    }
  }

  @DynamicPropertySource
  static void properties(DynamicPropertyRegistry p) {
    p.add(JobSeed.POOL_INIT, () -> JobSeed.JIT_OFF);
    p.add("NAUKRI247_AUTH_PEPPER", () -> PEPPER);
    p.add("NAUKRI247_TOTP_KEY", () -> TOTP_KEY);
    p.add("NAUKRI247_PUBLIC_ORIGIN", () -> "https://naukri247.test");
    p.add("NAUKRI247_GOOGLE_CLIENT_ID", () -> "ci-client");
    p.add("NAUKRI247_GOOGLE_CLIENT_SECRET", () -> "ci-only-generated-config");
    p.add("NAUKRI247_GOOGLE_ISSUER", provider::origin);
    p.add("NAUKRI247_GOOGLE_AUTHORIZE", () -> provider.origin() + "/authorize");
    p.add("NAUKRI247_GOOGLE_TOKEN", () -> provider.origin() + "/token");
    p.add("NAUKRI247_GOOGLE_JWKS", () -> provider.origin() + "/jwks");
  }

  @LocalServerPort int port;
  @Autowired Accounts a;
  @Autowired UsageActivity usageActivity;
  @Autowired AuthFlows flows;
  @Autowired EmailCodes codes;
  @Autowired JdbcTemplate db;
  @Autowired Totp totp;
  @Autowired Resumes resumes;
  @Autowired Tracker tracker;
  final HttpClient http =
      HttpClient.newBuilder().followRedirects(HttpClient.Redirect.NEVER).build();

  @BeforeEach
  void reset() {
    db.execute(
        "TRUNCATE"
            + " app.resume_delete_queue,app.users,app.sessions,app.security_log,app.preauth,app.google_flows,app.auth_flows,app.username_claims,app.pending_recovery_codes,app.recovery_codes,app.email_codes,app.code_requests,app.password_attempts,app.factor_attempts,app.claim_attempts,app.erased_account_ip_attempts"
            + " RESTART IDENTITY CASCADE");
    clock.reset();
    provider.mail.clear();
    provider.failMail.set(false);
    provider.email = "google@example.test";
    provider.sub = "stable-sub";
    provider.mode = "valid";
    provider.name = null;
  }

  @Test
  void healthReportsEmbeddedActionsShaAndActualDatabaseOnly() throws Exception {
    var response =
        http.send(
            HttpRequest.newBuilder(URI.create("http://127.0.0.1:" + port + "/api/health"))
                .GET()
                .build(),
            HttpResponse.BodyHandlers.ofString());
    assertEquals(200, response.statusCode());
    var payload = JSONObjectUtils.parse(response.body());
    assertEquals(Set.of("sha", "databaseReachable"), payload.keySet());
    assertEquals(System.getenv().getOrDefault("GITHUB_SHA", "development"), payload.get("sha"));
    assertEquals(true, payload.get("databaseReachable"));
    assertTrue(response.headers().firstValue("Cache-Control").orElse("").contains("no-store"));
  }

  private void emailStepUp(Browser browser, String email, String purpose) {
    clock.advance(Duration.ofSeconds(61));
    browser.post("/api/account/step-up/email", Map.of("purpose", purpose));
    browser.post(
        "/api/account/step-up/verify",
        Map.of("purpose", purpose, "method", "email", "code", provider.mail.get(email)));
  }

  @Test
  void accountPasswordStepUpBindingOriginAndSessionRevocation() {
    var owner = new Browser();
    String email = "settings-password@example.test";
    owner.signup("settings-password", email);
    var other = new Browser();
    other.password(email);
    Map<String, Object> body =
        Map.of(
            "currentPassword",
            PASSWORD,
            "password",
            PASSWORD + " new",
            "confirmation",
            PASSWORD + " new");
    assertEquals(403, owner.call("POST", "/api/account/password", body).statusCode());
    emailStepUp(owner, email, "password");
    assertEquals(403, other.call("POST", "/api/account/password", body).statusCode());
    assertEquals(
        403,
        owner.call("DELETE", "/api/account", Map.of("username", "settings-password")).statusCode());
    assertEquals(
        403,
        owner
            .call(
                "POST",
                "/api/account/password",
                body,
                "https://other.example.test",
                owner.csrf,
                Map.of())
            .statusCode());
    assertEquals(
        403,
        owner
            .call(
                "POST",
                "/api/account/password",
                body,
                "https://naukri247.test",
                "invalid",
                Map.of())
            .statusCode());
    assertEquals(
        400,
        owner
            .call(
                "POST",
                "/api/account/password",
                Map.of("password", "password123", "confirmation", "password123"))
            .statusCode());
    assertEquals(
        400,
        owner
            .call(
                "POST",
                "/api/account/password",
                Map.of(
                    "currentPassword",
                    "incorrect",
                    "password",
                    PASSWORD + " new",
                    "confirmation",
                    PASSWORD + " new"))
            .statusCode());
    assertEquals(429, owner.call("POST", "/api/account/password", body).statusCode());
    clock.advance(Duration.ofSeconds(10));
    String session = owner.session;
    owner.post("/api/account/password", body);
    assertEquals(session, owner.session);
    assertEquals(200, owner.call("GET", "/api/auth/me", null).statusCode());
    assertEquals(401, other.call("GET", "/api/auth/me", null).statusCode());
    assertEquals(403, owner.call("POST", "/api/account/password", body).statusCode());
    assertTrue(
        db.queryForObject("SELECT password_hash FROM app.users WHERE email=?", String.class, email)
            .startsWith("$argon2id$"));
    var fresh = new Browser();
    fresh.boot();
    fresh.post("/api/auth/password", Map.of("identifier", email, "password", PASSWORD + " new"));
    owner.post("/api/account/sessions/revoke-others", Map.of());
    assertEquals(401, fresh.call("GET", "/api/auth/me", null).statusCode());
    assertEquals(200, owner.call("GET", "/api/auth/me", null).statusCode());
  }

  @Test
  void googleOnlyAccountCanSetPasswordAndExpiredProofCannotBeUsed() {
    var owner = new Browser();
    owner.signup("google-settings", "google-settings@example.test");
    db.update(
        "UPDATE app.users SET password_hash=NULL,google_sub='settings-fixture' WHERE username=?",
        "google-settings");
    assertEquals(false, owner.accept(owner.call("GET", "/api/auth/me", null)).get("hasPassword"));
    Map<String, Object> body = Map.of("password", PASSWORD, "confirmation", PASSWORD);
    emailStepUp(owner, "google-settings@example.test", "password");
    clock.advance(Duration.ofMinutes(10));
    assertEquals(403, owner.call("POST", "/api/account/password", body).statusCode());
    emailStepUp(owner, "google-settings@example.test", "password");
    owner.post("/api/account/password", body);
    assertEquals(true, owner.accept(owner.call("GET", "/api/auth/me", null)).get("hasPassword"));
    new Browser().password("google-settings");
  }

  @Test
  void settingsEnrollmentRequiresFreshPurposeBoundStepUpThroughFinish() {
    var owner = new Browser();
    String email = "enrollment-proof@example.test";
    owner.signup("enrollment-proof", email);
    var other = new Browser();
    other.password(email);
    assertEquals(403, owner.call("POST", "/api/account/totp/setup", Map.of()).statusCode());
    assertEquals(
        403,
        owner.call("POST", "/api/account/totp/confirm", Map.of("code", "000000")).statusCode());
    assertEquals(
        403, owner.call("POST", "/api/account/totp/finish", Map.of("saved", true)).statusCode());
    emailStepUp(owner, email, "password");
    assertEquals(403, owner.call("POST", "/api/account/totp/setup", Map.of()).statusCode());
    emailStepUp(owner, email, "two_step_on");
    assertEquals(403, other.call("POST", "/api/account/totp/setup", Map.of()).statusCode());

    clock.advance(Duration.ofMinutes(8));
    var setup = owner.post("/api/account/totp/setup", Map.of());
    String secret = (String) setup.get("secret");
    clock.advance(Duration.ofMinutes(2));
    String otp = Totp.code(secret, clock.instant().getEpochSecond() / 30);
    assertEquals(
        403, owner.call("POST", "/api/account/totp/confirm", Map.of("code", otp)).statusCode());
    assertEquals(
        1, db.queryForObject("SELECT count(*) FROM app.account_totp_setup", Integer.class));

    emailStepUp(owner, email, "two_step_on");
    clock.advance(Duration.ofMinutes(8));
    setup = owner.post("/api/account/totp/setup", Map.of());
    secret = (String) setup.get("secret");
    otp = Totp.code(secret, clock.instant().getEpochSecond() / 30);
    owner.post("/api/account/totp/confirm", Map.of("code", otp));
    clock.advance(Duration.ofMinutes(2));
    assertEquals(
        403, owner.call("POST", "/api/account/totp/finish", Map.of("saved", true)).statusCode());
    assertEquals(false, owner.accept(owner.call("GET", "/api/auth/me", null)).get("totpEnabled"));
    assertEquals(0, db.queryForObject("SELECT count(*) FROM app.recovery_codes", Integer.class));

    emailStepUp(owner, email, "two_step_on");
    setup = owner.post("/api/account/totp/setup", Map.of());
    secret = (String) setup.get("secret");
    otp = Totp.code(secret, clock.instant().getEpochSecond() / 30);
    owner.post("/api/account/totp/confirm", Map.of("code", otp));
    owner.post("/api/account/totp/finish", Map.of("saved", true));
    clock.advance(Duration.ofSeconds(31));
    otp = Totp.code(secret, clock.instant().getEpochSecond() / 30);
    owner.post(
        "/api/account/step-up/verify",
        Map.of("purpose", "password", "method", "factor", "code", otp));
    assertEquals(
        "password", db.queryForObject("SELECT purpose FROM app.account_step_up", String.class));
  }

  @Test
  void settingsEnrollmentUsesHashedCodesAndRotationAndDisableRequireFreshFactors() {
    var browser = new Browser();
    String email = "settings-factor@example.test";
    browser.signup("settings-factor", email);
    emailStepUp(browser, email, "two_step_on");
    var setup = browser.post("/api/account/totp/setup", Map.of());
    String secret = (String) setup.get("secret");
    assertFalse(((List<?>) setup.get("qr")).isEmpty());
    assertNotEquals(
        secret, db.queryForObject("SELECT secret_enc FROM app.account_totp_setup", String.class));
    String otp = Totp.code(secret, clock.instant().getEpochSecond() / 30);
    var confirmation = browser.post("/api/account/totp/confirm", Map.of("code", otp));
    var original = (List<?>) confirmation.get("recoveryCodes");
    assertEquals(10, new HashSet<>(original).size());
    assertFalse(
        db.queryForList("SELECT code_hash FROM app.account_totp_recovery", String.class)
            .contains(original.getFirst()));
    assertEquals(
        400, browser.call("POST", "/api/account/totp/finish", Map.of("saved", false)).statusCode());
    browser.post("/api/account/totp/finish", Map.of("saved", true));
    assertEquals(0, db.queryForObject("SELECT count(*) FROM app.account_step_up", Integer.class));
    assertEquals(
        403, browser.call("POST", "/api/account/totp/finish", Map.of("saved", true)).statusCode());

    UUID sessionId =
        db.queryForObject(
            "SELECT id FROM app.sessions WHERE token_hash=?",
            UUID.class,
            Crypto.hash(browser.session));
    for (String purpose :
        List.of("password", "two_step_on", "two_step_off", "recovery", "delete")) {
      var blockedSend =
          browser.call("POST", "/api/account/step-up/email", Map.of("purpose", purpose));
      assertEquals(400, blockedSend.statusCode());
      assertEquals("factor_required", browser.json(blockedSend).get("code"));

      // Even a matching, unexpired email challenge cannot bypass the enrolled factor.
      UUID request = UUID.randomUUID();
      String code = a.crypto.code();
      db.update(
          """
          INSERT INTO app.email_codes(email,purpose,request_id,code_hash,expires_at,attempts,state,flow_id)
          VALUES (?,?,?,?,?,0,'active',?)
          """,
          email,
          "step_up_" + purpose,
          request,
          a.crypto.mac("code:" + request + ":" + code),
          a.after(Duration.ofMinutes(10)),
          sessionId);
      var blockedProof =
          browser.call(
              "POST",
              "/api/account/step-up/verify",
              Map.of("purpose", purpose, "method", "email", "code", code));
      assertEquals(400, blockedProof.statusCode());
      assertEquals("factor_required", browser.json(blockedProof).get("code"));
      assertEquals(
          "active",
          db.queryForObject(
              "SELECT state FROM app.email_codes WHERE request_id=?", String.class, request));
    }
    assertEquals(0, db.queryForObject("SELECT count(*) FROM app.account_step_up", Integer.class));
    assertEquals(403, browser.call("POST", "/api/account/totp/recovery", Map.of()).statusCode());
    assertEquals(
        400,
        browser
            .call(
                "POST",
                "/api/account/step-up/verify",
                Map.of("purpose", "recovery", "method", "factor", "code", otp))
            .statusCode());
    clock.advance(Duration.ofSeconds(3));
    browser.post(
        "/api/account/step-up/verify",
        Map.of("purpose", "recovery", "method", "factor", "code", original.getFirst()));
    var replacement =
        (List<?>) browser.post("/api/account/totp/recovery", Map.of()).get("recoveryCodes");
    assertEquals(10, new HashSet<>(replacement).size());
    assertEquals(
        400,
        browser
            .call(
                "POST",
                "/api/account/step-up/verify",
                Map.of("purpose", "two_step_off", "method", "factor", "code", original.get(1)))
            .statusCode());
    clock.advance(Duration.ofSeconds(5));
    browser.post(
        "/api/account/step-up/verify",
        Map.of("purpose", "two_step_off", "method", "factor", "code", replacement.getFirst()));
    browser.post("/api/account/totp/disable", Map.of());
    assertEquals(
        false, browser.accept(browser.call("GET", "/api/auth/me", null)).get("totpEnabled"));
    assertEquals(0, db.queryForObject("SELECT count(*) FROM app.recovery_codes", Integer.class));
    assertEquals(0, db.queryForObject("SELECT count(*) FROM app.account_step_up", Integer.class));
  }

  @Test
  void stepUpEmailSharesCooldownAndCannotCrossPurposeSessionOrExpiry() {
    var browser = new Browser();
    String email = "settings-code@example.test";
    browser.signup("settings-code", email);
    var second = new Browser();
    second.password(email);
    Map<String, Object> purpose = Map.of("purpose", "delete");
    assertEquals(429, browser.call("POST", "/api/account/step-up/email", purpose).statusCode());
    clock.advance(Duration.ofSeconds(61));
    browser.post("/api/account/step-up/email", purpose);
    assertEquals(
        429,
        browser
            .call("POST", "/api/account/step-up/email", Map.of("purpose", "password"))
            .statusCode());
    var proof = Map.of("purpose", "delete", "method", "email", "code", provider.mail.get(email));
    assertEquals(400, second.call("POST", "/api/account/step-up/verify", proof).statusCode());
    clock.advance(Duration.ofSeconds(3));
    assertEquals(
        400,
        browser
            .call(
                "POST",
                "/api/account/step-up/verify",
                Map.of("purpose", "password", "method", "email", "code", provider.mail.get(email)))
            .statusCode());
    clock.advance(Duration.ofMinutes(10));
    var expired = browser.call("POST", "/api/account/step-up/verify", proof);
    assertEquals(400, expired.statusCode());
    assertEquals("code_expired", browser.json(expired).get("code"));
    assertEquals(0, db.queryForObject("SELECT count(*) FROM app.account_step_up", Integer.class));
  }

  @Test
  void deleteAccountCoversEveryUsersForeignKeyAndRetriesPrivateObjectDeletion() {
    var owner = new Browser();
    String email = "erase-settings@example.test", username = "erase-settings";
    owner.signup(username, email);
    long id = db.queryForObject("SELECT id FROM app.users WHERE email=?", Long.class, email);
    db.update("UPDATE app.users SET google_sub='erase-fixture' WHERE id=?", id);
    db.update("INSERT INTO app.profiles VALUES (?,1,'{}',?)", id, a.now());
    db.update(
        "INSERT INTO app.search_preferences(user_id,name,filters) VALUES"
            + " (?,NULL,'{}'),(?,'Saved','{}')",
        id,
        id);
    UUID application = UUID.randomUUID();
    db.update(
        """
        INSERT INTO app.applications
          (id,user_id,job_id,status,title,company,location,job_link,description,notes,updated_at,
           no_reply_dismissed)
        VALUES (?, ?, 9010, 'interview', 'Synthetic role', 'Fixture Co', 'Pune',
          'https://example.test/jobs/role', 'Synthetic snapshot', 'Synthetic note', ?, true)
        """,
        application,
        id,
        a.now());
    db.update(
        """
        INSERT INTO app.application_status_history
          (application_id, version, status, changed_at, happened_on)
        VALUES (?,1,'interview',?,DATE '2026-11-20')
        """,
        application,
        a.now());
    db.update("INSERT INTO app.job_actions VALUES (?,9010,'hidden')", id);
    db.update(
        "INSERT INTO app.email_alert_preferences(user_id,opted_in_at,next_check_at) VALUES (?,?,?)",
        id,
        a.now(),
        a.now());
    db.update(
        "INSERT INTO app.email_alert_deliveries VALUES (?,?,?,?,'uncertain')",
        UUID.randomUUID(),
        id,
        Jobs.istDay(a.clock.instant()),
        a.now());
    db.update("INSERT INTO app.resume_limits VALUES (?,?,1)", id, a.now());
    db.update("INSERT INTO app.recovery_codes VALUES (?,?)", id, "synthetic-hash");
    var other = new Browser();
    other.password(email);
    var reset = new Browser();
    reset.boot();
    clock.advance(Duration.ofSeconds(61));
    reset.post("/api/auth/reset/start", Map.of("email", email));
    emailStepUp(owner, email, "two_step_on");
    owner.post("/api/account/totp/setup", Map.of());
    emailStepUp(owner, email, "delete");
    assertEquals(
        400, owner.call("DELETE", "/api/account", Map.of("username", "wrong")).statusCode());
    clock.advance(Duration.ofSeconds(3));

    // One more send fills the shared IP's five-per-hour budget.
    db.update(
        "INSERT INTO app.code_requests VALUES (?,?,?,?)",
        UUID.randomUUID(),
        email,
        a.crypto.mac("ip:127.0.0.1"),
        a.now());

    var explicit =
        Set.of(
            "app.auth_flows.user_id",
            "app.recovery_codes.user_id",
            "app.security_log.user_id",
            "app.sessions.user_id");
    var foreignKeys =
        db.queryForList(
            """
            SELECT k.table_schema, k.table_name, k.column_name, fk.delete_rule
            FROM information_schema.referential_constraints fk
            JOIN information_schema.key_column_usage k
              ON (k.constraint_catalog,k.constraint_schema,k.constraint_name) =
                 (fk.constraint_catalog,fk.constraint_schema,fk.constraint_name)
            JOIN information_schema.table_constraints parent
              ON (parent.constraint_catalog,parent.constraint_schema,parent.constraint_name) =
                 (fk.unique_constraint_catalog,fk.unique_constraint_schema,fk.unique_constraint_name)
            WHERE parent.table_schema='app' AND parent.table_name='users'
            """);
    var covered = new HashSet<String>();
    for (var fk : foreignKeys) {
      String column =
          fk.get("table_schema") + "." + fk.get("table_name") + "." + fk.get("column_name");
      if (!"CASCADE".equals(fk.get("delete_rule"))) {
        assertTrue(explicit.contains(column), "Account deletion must cover " + column);
        covered.add(column);
      }
    }
    assertEquals(explicit, covered);

    try (var fake = new FakeResumeS3()) {
      var storage = fake.storage();
      var queue =
          new ResumeDeletionQueue(a, storage, new org.springframework.mock.env.MockEnvironment());
      String object = "resumes/" + UUID.randomUUID();
      db.update(
          """
          INSERT INTO app.resume_uploads VALUES
            (?,?,?,'application/pdf',3,1,?,'stored')
          """,
          UUID.randomUUID(),
          id,
          object,
          a.now());
      storage.put(object, new byte[] {1, 2, 3}, "application/pdf");
      assertFalse(fake.objects.isEmpty());
      String staleSession = owner.session, staleCsrf = owner.csrf;
      var deleted = owner.call("DELETE", "/api/account", Map.of("username", username));
      assertEquals(200, deleted.statusCode());
      assertEquals(
          "private, no-store", deleted.headers().firstValue("cache-control").orElseThrow());
      assertNull(owner.session);
      assertNull(owner.preauth);
      assertEquals(
          0,
          db.queryForObject(
              "SELECT count(*) FROM app.account_consent WHERE user_id=?", Integer.class, id));
      assertEquals(401, other.call("GET", "/api/auth/me", null).statusCode());
      owner.session = staleSession;
      owner.csrf = staleCsrf;
      assertEquals(
          401, owner.call("DELETE", "/api/account", Map.of("username", username)).statusCode());
      for (String table :
          List.of(
              "users",
              "profiles",
              "resume_uploads",
              "resume_limits",
              "search_preferences",
              "applications",
              "application_status_history",
              "job_actions",
              "email_alert_preferences",
              "email_alert_deliveries",
              "sessions",
              "auth_flows",
              "account_step_up",
              "account_totp_setup",
              "account_totp_recovery",
              "recovery_codes",
              "security_log",
              "email_codes",
              "code_requests")) {
        assertEquals(
            0, db.queryForObject("SELECT count(*) FROM app." + table, Integer.class), table);
      }
      assertEquals(
          object,
          db.queryForObject("SELECT object_key FROM app.resume_delete_queue", String.class));
      assertEquals(
          5,
          db.queryForObject(
              "SELECT count(*) FROM app.erased_account_ip_attempts WHERE kind='email'",
              Integer.class));
      var retryFromSameIp = new Browser();
      retryFromSameIp.boot();
      assertEquals(
          429,
          retryFromSameIp
              .call(
                  "POST", "/api/auth/reset/start", Map.of("email", "another-settings@example.test"))
              .statusCode());
      fake.failDelete = true;
      queue.retry();
      assertEquals(
          1, db.queryForObject("SELECT count(*) FROM app.resume_delete_queue", Integer.class));
      assertFalse(fake.objects.isEmpty());
      clock.advance(Duration.ofHours(24));
      queue.alert();
      assertEquals(
          1,
          db.queryForObject(
              "SELECT count(*) FROM app.resume_delete_queue WHERE alerted_at IS NOT NULL",
              Integer.class));
      fake.failDelete = false;
      queue.retry();
      assertTrue(fake.objects.isEmpty());
      assertEquals(
          0, db.queryForObject("SELECT count(*) FROM app.resume_delete_queue", Integer.class));
    }
    new Browser().signup(username, email);
  }

  @BeforeAll
  static void publicationGrant() throws Exception {
    JobsIntegrationSupport.grantDates();
  }

  @AfterAll
  static void close() throws Exception {
    JobsIntegrationSupport.revokeDates();
    provider.close();
  }

  @Test
  void trackerActionsEntriesAndTimelineArePrivateAndValidated() throws Exception {
    clock.instant = Instant.parse("2026-12-05T20:00:00Z");
    var owner = new Browser();
    owner.signup("tracker-owner", "tracker-owner@example.test");
    owner.post("/api/account/profile-prompt", Map.of());
    var other = new Browser();
    other.signup("tracker-other", "tracker-other@example.test");
    other.post("/api/account/profile-prompt", Map.of());
    String action = "/api/tracker/jobs/1930001";
    String browse = "/api/jobs?q=Tracker%20Fixture%20Role";
    try (var crawler = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var sql = crawler.createStatement()) {
      try {
        JobSeed.insert(
            crawler,
            new HashMap<>(),
            JobSeed.job(
                1930001,
                "Tracker Fixture Role",
                "Tracker Fixture Co",
                JobSeed.SW,
                "Pune",
                "full-time",
                1,
                3,
                "2026-11-01T00:00:00Z",
                "https://example.test/jobs/fixture",
                "Short description fixture"));
        assertEquals(401, new Browser().call("GET", "/api/tracker", null).statusCode());
        assertEquals(
            403,
            owner
                .call(
                    "PUT",
                    action,
                    Map.of("action", "save"),
                    "https://naukri247.test",
                    null,
                    Map.of())
                .statusCode());
        assertEquals(
            403,
            owner
                .call(
                    "PUT",
                    action,
                    Map.of("action", "save"),
                    "https://other.example.test",
                    owner.csrf,
                    Map.of())
                .statusCode());
        for (String path : List.of("/api/tracker/session", "/api/tracker", action)) {
          var response = owner.call("GET", path, null);
          assertEquals(200, response.statusCode());
          assertTrue(response.headers().allValues("Set-Cookie").isEmpty());
          assertEquals(
              "private, no-store", response.headers().firstValue("Cache-Control").orElseThrow());
        }
        var save = owner.call("PUT", action, Map.of("action", "save"));
        assertTrue(save.headers().allValues("Set-Cookie").isEmpty());
        var saved = owner.accept(save);
        String id = (String) ((Map<?, ?>) saved.get("entry")).get("id");
        String entry = "/api/tracker/" + id;
        assertTrue(owner.call("GET", "/api/tracker", null).body().contains(id));
        assertEquals("[]", other.call("GET", "/api/tracker", null).body());
        assertEquals(404, other.call("GET", entry, null).statusCode());
        assertEquals(
            404, other.call("PUT", entry, Map.of("status", "applied", "version", 1)).statusCode());
        assertEquals(404, other.call("DELETE", entry, Map.of()).statusCode());
        assertEquals(
            "Short description fixture",
            owner.accept(owner.call("GET", entry, null)).get("description"));
        assertEquals(
            List.of(new TrackerStep(1, "saved", "2026-12-06")),
            trackerSteps(owner.accept(owner.call("GET", entry, null))));

        for (String choice : List.of("hide", "not_interested")) {
          owner.accept(owner.call("PUT", action, Map.of("action", choice)));
          assertEquals(
              0, ((Number) owner.accept(owner.call("GET", browse, null)).get("total")).intValue());
          assertEquals(
              1, ((Number) other.accept(other.call("GET", browse, null)).get("total")).intValue());
          owner.accept(owner.call("PUT", action, Map.of("action", "show")));
          assertEquals(
              1, ((Number) owner.accept(owner.call("GET", browse, null)).get("total")).intValue());
        }

        clock.advance(Duration.ofDays(1));
        owner.accept(owner.call("PUT", action, Map.of("action", "applied")));
        owner.accept(owner.call("PUT", action, Map.of("action", "applied")));
        var edit =
            Map.<String, Object>ofEntries(
                Map.entry("status", "interview"),
                Map.entry("statusOn", "2026-11-20"),
                Map.entry("version", 2),
                Map.entry("appliedOn", "2026-11-02"),
                Map.entry("appliedAtUrl", "https://example.test/applied"),
                Map.entry("referralPerson", "Fixture Referrer"),
                Map.entry("referralContact", "fixture@example.test"),
                Map.entry("referralStatus", "referred"),
                Map.entry("notes", "Fixture notes"),
                Map.entry("nextStep", "Prepare conversation"),
                Map.entry("nextStepOn", "2026-11-09"),
                Map.entry("resumeVersion", "Backend v2"));
        for (var bad :
            Map.of(
                    "appliedAtUrl",
                    "javascript:alert(1)",
                    "appliedOn",
                    "2026-12-08",
                    "statusOn",
                    "2026-12-08",
                    "notes",
                    "x".repeat(4001),
                    "status",
                    "unknown",
                    "referralStatus",
                    "pending")
                .entrySet()) {
          var invalid = new HashMap<>(edit);
          invalid.put(bad.getKey(), bad.getValue());
          assertEquals(400, owner.call("PUT", entry, invalid).statusCode());
        }
        var updated = owner.accept(owner.call("PUT", entry, edit));
        assertEquals(409, owner.call("PUT", entry, edit).statusCode());
        edit.forEach(
            (key, value) -> {
              if (!Set.of("version", "statusOn").contains(key))
                assertEquals(value, updated.get(key), key);
            });
        var history =
            List.of(
                new TrackerStep(1, "saved", "2026-12-06"),
                new TrackerStep(3, "interview", "2026-11-20"),
                new TrackerStep(2, "applied", "2026-11-02"));
        assertEquals(history, trackerSteps(updated));
        UUID application = UUID.fromString(id);
        var recorded =
            db.queryForList(
                "SELECT changed_at FROM app.application_status_history WHERE application_id=? ORDER"
                    + " BY version",
                application);
        assertEquals(
            "2026-11-20",
            db.queryForObject(
                "SELECT happened_on::text FROM app.application_status_history WHERE"
                    + " application_id=? AND version=3",
                String.class,
                application));
        var sameStatus = new HashMap<>(edit);
        sameStatus.put("version", 3);
        assertEquals(history, trackerSteps(owner.accept(owner.call("PUT", entry, sameStatus))));

        String correction = entry + "/timeline/3";
        var correctedDate = Map.of("version", 4, "statusOn", "2026-12-06");
        assertEquals(404, other.call("PUT", correction, correctedDate).statusCode());
        assertEquals(404, owner.call("PUT", entry + "/timeline/99", correctedDate).statusCode());
        for (String bad : List.of("2026-12-08", "1999-12-31", "2026-02-30", "2026-1-01", "")) {
          assertEquals(
              400,
              owner.call("PUT", correction, Map.of("version", 4, "statusOn", bad)).statusCode());
        }
        var corrected = owner.accept(owner.call("PUT", correction, correctedDate));
        assertEquals(409, owner.call("PUT", correction, correctedDate).statusCode());
        assertEquals("Fixture notes", corrected.get("notes"));
        assertEquals("interview", corrected.get("status"));
        assertEquals(
            List.of(new TrackerStep(3, "interview", "2026-12-06"), history.get(0), history.get(2)),
            trackerSteps(corrected));
        var appliedCorrected =
            owner.accept(
                owner.call(
                    "PUT", entry + "/timeline/2", Map.of("version", 5, "statusOn", "2026-11-03")));
        assertEquals("2026-11-03", appliedCorrected.get("appliedOn"));
        assertTrue(
            trackerSteps(appliedCorrected).contains(new TrackerStep(2, "applied", "2026-11-03")));
        assertEquals(
            "2026-11-03",
            db.queryForObject(
                "SELECT happened_on::text FROM app.application_status_history WHERE"
                    + " application_id=? AND version=2",
                String.class,
                application));
        assertEquals(
            recorded,
            db.queryForList(
                "SELECT changed_at FROM app.application_status_history WHERE application_id=? ORDER"
                    + " BY version",
                application));
        owner.accept(owner.call("DELETE", entry, Map.of()));
        assertEquals(404, owner.call("GET", entry, null).statusCode());
        assertEquals(
            0,
            db.queryForObject(
                "SELECT count(*) FROM app.application_status_history WHERE application_id=?",
                Integer.class,
                UUID.fromString(id)));
      } finally {
        sql.execute("DELETE FROM jobs.jobs WHERE id=1930001");
        sql.execute("DELETE FROM jobs.job_closures WHERE id=1930001");
      }
    }
  }

  @Test
  void trackerNudgeUsesNewestDisplayedDayAndPersistsUntilStatusOrDateChanges() {
    clock.instant = Instant.parse("2026-12-05T20:00:00Z"); // 6 Dec in India.
    var owner = new Browser();
    owner.signup("tracker-wait", "tracker-wait@example.test");
    owner.post("/api/account/profile-prompt", Map.of());
    var other = new Browser();
    other.signup("tracker-check", "tracker-check@example.test");
    other.post("/api/account/profile-prompt", Map.of());
    long user =
        db.queryForObject("SELECT id FROM app.users WHERE username='tracker-wait'", Long.class);
    UUID id = UUID.randomUUID();
    String entry = "/api/tracker/" + id;
    String dismissal = entry + "/no-reply-dismissal";
    // Insert rows with the V007 shape. The newest recorded step has the older displayed date.
    db.update(
        """
        INSERT INTO app.applications
          (id, user_id, job_id, status, version, title, company, location, job_link,
           description, applied_on, updated_at)
        VALUES (?, ?, 1930003, 'applied', 2, 'Fixture role', 'Fixture Co', 'Pune',
          'https://example.test/jobs/role', '', DATE '2026-11-05', ?)
        """,
        id,
        user,
        a.now());
    db.update(
        """
        INSERT INTO app.application_status_history (application_id, version, status, changed_at)
        VALUES (?, 1, 'saved', TIMESTAMPTZ '2026-11-07 20:00:00+00'),
               (?, 2, 'applied', TIMESTAMPTZ '2026-11-20 20:00:00+00')
        """,
        id,
        id);

    var at29 = owner.accept(owner.call("GET", entry, null));
    assertEquals(false, at29.get("suggestNoReply"));
    assertEquals(
        List.of(
            new TrackerStep(1, "saved", "2026-11-07"), new TrackerStep(2, "applied", "2026-11-05")),
        trackerSteps(at29));
    clock.advance(Duration.ofDays(1));
    assertEquals(true, owner.accept(owner.call("GET", entry, null)).get("suggestNoReply"));
    assertEquals(404, other.call("PUT", dismissal, Map.of("version", 2)).statusCode());
    assertEquals(
        false,
        owner.accept(owner.call("PUT", dismissal, Map.of("version", 2))).get("suggestNoReply"));
    assertEquals(409, owner.call("PUT", dismissal, Map.of("version", 2)).statusCode());
    assertEquals(false, owner.accept(owner.call("GET", entry, null)).get("suggestNoReply"));
    assertEquals(
        false,
        owner
            .accept(
                owner.call(
                    "PUT",
                    entry,
                    Map.of("status", "applied", "version", 3, "notes", "Still interested")))
            .get("suggestNoReply"));
    assertEquals(
        true,
        owner
            .accept(
                owner.call(
                    "PUT", entry + "/timeline/1", Map.of("version", 4, "statusOn", "2026-11-06")))
            .get("suggestNoReply"));
    var noReply =
        owner.accept(owner.call("PUT", entry, Map.of("status", "no_reply", "version", 5)));
    assertEquals(false, noReply.get("suggestNoReply"));
    assertEquals(new TrackerStep(6, "no_reply", "2026-12-07"), trackerSteps(noReply).getFirst());
  }

  private record TrackerStep(int version, String status, String date) {}

  private static List<TrackerStep> trackerSteps(Map<String, Object> entry) {
    return ((List<?>) entry.get("timeline"))
        .stream()
            .map(
                item -> {
                  var step = (Map<?, ?>) item;
                  return new TrackerStep(
                      ((Number) step.get("version")).intValue(),
                      (String) step.get("status"),
                      (String) step.get("date"));
                })
            .toList();
  }

  @Test
  void trackerKeepsTheSnapshotUntilSixCalendarMonthsFromActualDeletion() throws Exception {
    clock.instant = Instant.parse("2026-02-28T09:00:00Z");
    var owner = new Browser();
    owner.signup("tracker-expiry", "tracker-expiry@example.test");
    String action = "/api/tracker/jobs/1930002";
    try (var crawler = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var sql = crawler.createStatement()) {
      try {
        JobSeed.insert(
            crawler,
            new HashMap<>(),
            JobSeed.job(
                1930002,
                "Closing Fixture Role",
                "Closing Fixture Co",
                JobSeed.SW,
                "Pune",
                "full-time",
                1,
                3,
                "2026-02-27T00:00:00Z",
                "https://example.test/jobs/closed",
                "Original job description"));
        var started = owner.accept(owner.call("PUT", action, Map.of("action", "save")));
        String id = (String) ((Map<?, ?>) started.get("entry")).get("id");
        String entry = "/api/tracker/" + id;
        sql.execute(
            "INSERT INTO jobs.publication_holds(job_id,batch_id,reason)"
                + " VALUES(1930002,'scope-review','Non-technical role')");
        var reviewed = owner.accept(owner.call("GET", entry, null));
        assertEquals("saved", reviewed.get("status"));
        assertEquals("Original job description", reviewed.get("description"));
        assertNull(reviewed.get("publication"));
        assertNull(reviewed.get("closedOn"));
        sql.execute(
            "UPDATE jobs.publication_holds SET active=false,released_at=now()"
                + " WHERE job_id=1930002 AND active AND batch_id='scope-review'");
        // Visit every combination, changing only one hold at each step.
        var batches = List.of("automatic-judge", "automatic-age", "scope-review");
        for (boolean expired : List.of(false, true)) {
          if (expired) {
            sql.execute("UPDATE jobs.jobs SET apply_by='2001-01-01' WHERE id=1930002");
          }
          int previous = 0;
          for (int mask : List.of(1, 3, 2, 6, 7, 5, 4, 0)) {
            int changed = previous ^ mask;
            String query =
                (mask & changed) != 0
                    ? "INSERT INTO jobs.publication_holds(job_id,batch_id,reason)"
                        + " VALUES(1930002,?,'Publication hold')"
                    : "UPDATE jobs.publication_holds SET active=false,released_at=now()"
                        + " WHERE job_id=1930002 AND active AND batch_id=?";
            try (var statement = crawler.prepareStatement(query)) {
              statement.setString(1, batches.get(Integer.numberOfTrailingZeros(changed)));
              assertEquals(1, statement.executeUpdate());
            }
            var tracked = owner.accept(owner.call("GET", entry, null));
            assertEquals("Original job description", tracked.get("description"));
            var publication = tracked.get("publication");
            assertEquals(
                !expired && mask == 0,
                publication != null,
                "expired=" + expired + ", mask=" + mask);
            previous = mask;
          }
          sql.execute("UPDATE jobs.jobs SET apply_by=NULL WHERE id=1930002");
        }
        for (String status : List.of("saved", "applied")) {
          if (status.equals("applied")) {
            owner.accept(owner.call("PUT", action, Map.of("action", "applied")));
          }
          sql.execute("UPDATE jobs.jobs SET apply_by='2001-01-01' WHERE id=1930002");
          tracker.clean();
          var ended = owner.accept(owner.call("GET", entry, null));
          assertEquals(status, ended.get("status"));
          assertNull(ended.get("publication"));
          assertNull(ended.get("closedOn"));
          sql.execute("UPDATE jobs.jobs SET apply_by=NULL WHERE id=1930002");
          for (String batch : List.of("automatic-age", "automatic-judge")) {
            try (var statement =
                crawler.prepareStatement(
                    "INSERT INTO jobs.publication_holds(job_id,batch_id,reason)"
                        + " VALUES(1930002,?,'Publication hold')")) {
              statement.setString(1, batch);
              statement.executeUpdate();
            }
            tracker.clean();
            var hidden = owner.accept(owner.call("GET", entry, null));
            assertEquals(status, hidden.get("status"));
            assertEquals("Closing Fixture Role", hidden.get("title"));
            assertEquals("Original job description", hidden.get("description"));
            assertNull(hidden.get("publication"));
            assertNull(hidden.get("closedOn"));
            assertNull(hidden.get("keptUntil"));
            try (var statement =
                crawler.prepareStatement(
                    "UPDATE jobs.publication_holds SET active=false,released_at=now()"
                        + " WHERE job_id=1930002 AND active AND batch_id=?")) {
              statement.setString(1, batch);
              statement.executeUpdate();
            }
            assertNotNull(owner.accept(owner.call("GET", entry, null)).get("publication"));
          }
        }
        sql.execute("DELETE FROM jobs.jobs WHERE id=1930002");
        assertEquals(
            1,
            sql.executeUpdate(
                "UPDATE jobs.job_closures SET closed_at='2026-01-31T10:00:00Z' WHERE id=1930002"));
        var closed = owner.accept(owner.call("GET", entry, null));
        assertEquals("Closing Fixture Role", closed.get("title"));
        assertEquals("Closing Fixture Co", closed.get("company"));
        assertEquals("Pune", closed.get("location"));
        assertEquals("https://example.test/jobs/closed", closed.get("jobLink"));
        assertEquals("Original job description", closed.get("description"));
        assertEquals("2026-01-31", closed.get("closedOn"));
        assertEquals("2026-07-31", closed.get("keptUntil"));
        tracker.clean();
        assertEquals(200, owner.call("GET", entry, null).statusCode());

        clock.instant = Instant.parse("2026-07-31T10:00:00Z");
        db.update("UPDATE app.sessions SET expires_at=?", a.after(Duration.ofHours(1)));
        assertEquals(404, owner.call("GET", entry, null).statusCode());

        // Simulate the cleanup waking after the seven-month boundary with the entry still present.
        // A marker younger than seven months must survive that same sweep.
        clock.instant = Instant.parse("2026-09-01T10:00:00Z");
        sql.execute(
            "INSERT INTO jobs.job_closures VALUES (1930003,'2026-02-02T10:00:00Z'),"
                + " (1930004,'2026-02-01T10:00:00Z')");
        tracker.clean();
        assertEquals(0, db.queryForObject("SELECT count(*) FROM app.applications", Integer.class));
        assertEquals(
            0,
            db.queryForObject(
                "SELECT count(*) FROM app.application_status_history", Integer.class));
        assertEquals(
            List.of(1930003L, 1930004L),
            db.queryForList(
                "SELECT id FROM jobs.published_job_closures"
                    + " WHERE id BETWEEN 1930002 AND 1930004 ORDER BY id",
                Long.class));
        tracker.clean();
        assertEquals(
            2,
            db.queryForObject(
                "SELECT count(*) FROM jobs.published_job_closures WHERE id BETWEEN 1930002 AND"
                    + " 1930004",
                Integer.class));
      } finally {
        sql.execute("DELETE FROM jobs.jobs WHERE id=1930002");
        sql.execute("DELETE FROM jobs.job_closures WHERE id BETWEEN 1930002 AND 1930004");
      }
    }
  }

  static class TestClock extends Clock {
    volatile Instant instant = Instant.now();

    void reset() {
      instant = Instant.now();
    }

    void advance(Duration d) {
      instant = instant.plus(d);
    }

    public Instant instant() {
      return instant;
    }

    public ZoneId getZone() {
      return ZoneOffset.UTC;
    }

    public Clock withZone(ZoneId zone) {
      return this;
    }
  }

  class Browser {
    String preauth, session, csrf, flowId;
    Map<String, Object> state = new HashMap<>();

    Map<String, Object> json(HttpResponse<String> r) {
      try {
        return JSONObjectUtils.parse(r.body());
      } catch (Exception e) {
        throw new AssertionError("Non-JSON response status " + r.statusCode());
      }
    }

    HttpResponse<String> call(String method, String path, Object body) {
      return call(method, path, body, "https://naukri247.test", csrf, Map.of());
    }

    HttpResponse<String> call(
        String method,
        String path,
        Object body,
        String origin,
        String token,
        Map<String, String> extra) {
      var b =
          HttpRequest.newBuilder(URI.create("http://127.0.0.1:" + port + path))
              .timeout(Duration.ofSeconds(30));
      var cookies = new ArrayList<String>();
      if (preauth != null) cookies.add("__Host-naukri247_preauth=" + preauth);
      if (session != null) cookies.add("__Host-naukri247_session=" + session);
      if (!cookies.isEmpty()) b.header("Cookie", String.join("; ", cookies));
      if (origin != null) b.header("Origin", origin);
      if (token != null) b.header("X-CSRF-Token", token);
      b.header("Content-Type", "application/json");
      extra.forEach(b::header);
      b.method(
          method,
          body == null
              ? HttpRequest.BodyPublishers.noBody()
              : HttpRequest.BodyPublishers.ofString(
                  JSONObjectUtils.toJSONString((Map<String, Object>) body)));
      try {
        var r = http.send(b.build(), HttpResponse.BodyHandlers.ofString());
        for (String cookie : r.headers().allValues("set-cookie")) {
          String[] pair = cookie.split(";", 2)[0].split("=", 2);
          if (pair[0].endsWith("_preauth")) preauth = pair[1].isEmpty() ? null : pair[1];
          if (pair[0].endsWith("_session")) session = pair[1].isEmpty() ? null : pair[1];
        }
        return r;
      } catch (Exception e) {
        throw new AssertionError(e);
      }
    }

    Map<String, Object> accept(HttpResponse<String> r) {
      assertEquals(200, r.statusCode(), "API status must be 200");
      state = json(r);
      if (state.get("csrf") != null) csrf = (String) state.get("csrf");
      if (state.get("flowId") != null) flowId = (String) state.get("flowId");
      return state;
    }

    Map<String, Object> post(String path, Map<String, Object> fields) {
      return accept(call("POST", path, fields));
    }

    Map<String, Object> step(String path, Map<String, Object> fields) {
      var body = new HashMap<String, Object>(fields);
      body.put("flowId", flowId);
      return post(path, body);
    }

    HttpResponse<String> tryStep(String path, Map<String, Object> fields) {
      var body = new HashMap<String, Object>(fields);
      body.put("flowId", flowId);
      return call("POST", path, body);
    }

    void boot() {
      accept(call("GET", "/api/auth/bootstrap", null));
    }

    void pending(String username, String email) {
      boot();
      post("/api/auth/signup/username", Map.of("username", username));
      step(
          "/api/auth/signup/credentials",
          Map.of(
              "accepted",
              true,
              "fullName",
              "Test Person",
              "email",
              email,
              "password",
              PASSWORD,
              "confirmation",
              PASSWORD));
      assertNull(session);
    }

    void verified(String username, String email) {
      pending(username, email);
      step("/api/auth/flow/verify", Map.of("code", provider.mail.get(email)));
      assertNull(session);
      assertEquals("totp", state.get("stage"));
    }

    void signup(String username, String email) {
      verified(username, email);
      step("/api/auth/signup/totp/skip", Map.of());
      assertNotNull(session);
    }

    void logout() {
      post("/api/auth/signout", Map.of());
      boot();
    }

    void password(String identifier) {
      boot();
      post("/api/auth/password", Map.of("identifier", identifier, "password", PASSWORD));
    }

    String[] authorization() {
      boot();
      var start = post("/api/auth/google/start", Map.of());
      try {
        var response =
            http.send(
                HttpRequest.newBuilder(URI.create((String) start.get("url"))).GET().build(),
                HttpResponse.BodyHandlers.ofString());
        var params =
            FakeProviders.params(
                URI.create(response.headers().firstValue("location").orElseThrow()).getRawQuery());
        return new String[] {params.get("state"), params.get("code")};
      } catch (Exception e) {
        throw new AssertionError(e);
      }
    }

    HttpResponse<String> callback(String[] auth) {
      return call("GET", "/api/auth/google/callback?state=" + auth[0] + "&code=" + auth[1], null);
    }

    void googleSignup(String username) {
      assertEquals(
          "/signup", callback(authorization()).headers().firstValue("location").orElseThrow());
      assertNull(session);
      boot();
      step(
          "/api/auth/google/onboard",
          Map.of("accepted", true, "username", username, "fullName", "Google Person"));
      step("/api/auth/signup/totp/skip", Map.of());
    }
  }

  String setup(Browser b) {
    var setup = b.step("/api/auth/signup/totp/setup", Map.of());
    String secret = (String) setup.get("secret");
    assertTrue(((List<?>) setup.get("qr")).size() > 20);
    return secret;
  }

  List<String> enable(Browser b, String secret) {
    var data =
        b.step(
            "/api/auth/signup/totp/confirm",
            Map.of("code", Totp.code(secret, clock.instant().getEpochSecond() / 30)));
    var recovery = (List<String>) data.get("recoveryCodes");
    assertEquals(10, recovery.size());
    assertNull(b.session);
    assertEquals(
        400, b.tryStep("/api/auth/signup/totp/finish", Map.of("saved", false)).statusCode());
    b.step("/api/auth/signup/totp/finish", Map.of("saved", true));
    return recovery;
  }

  <T> List<T> race(java.util.function.Supplier<T> work, int count) throws Exception {
    try (var pool = Executors.newVirtualThreadPerTaskExecutor()) {
      var start = new CountDownLatch(1);
      var list = new ArrayList<Future<T>>();
      for (int i = 0; i < count; i++)
        list.add(
            pool.submit(
                () -> {
                  start.await();
                  return work.get();
                }));
      start.countDown();
      var result = new ArrayList<T>();
      for (var item : list) result.add(item.get(40, TimeUnit.SECONDS));
      return result;
    }
  }

  @Test
  void freshMigrationsAndLegacyPasswordlessRoutesFailClosed() {
    assertEquals(
        13,
        db.queryForObject(
            "SELECT count(*) FROM app.flyway_schema_history WHERE type='SQL' AND success",
            Integer.class));
    Browser b = new Browser();
    b.boot();
    for (String path :
        List.of("/api/auth/email/request", "/api/auth/email/verify", "/api/account/username"))
      assertNotEquals(
          200,
          b.call("POST", path, Map.of("email", "unknown@example.test", "code", "000000"))
              .statusCode());
    assertEquals(0, db.queryForObject("SELECT count(*) FROM app.users", Integer.class));
  }

  @Test
  void orderedSignupArgonConfirmationAndProfileAcknowledgement() {
    Browser b = new Browser();
    b.boot();
    assertEquals(400, b.tryStep("/api/auth/signup/totp/skip", Map.of()).statusCode());
    b.post("/api/auth/signup/username", Map.of("username", "ordered.user"));
    assertEquals(409, b.tryStep("/api/auth/signup/totp/skip", Map.of()).statusCode());
    assertEquals(
        400,
        b.tryStep(
                "/api/auth/signup/credentials",
                Map.of(
                    "accepted",
                    true,
                    "fullName",
                    "Test Person",
                    "email",
                    "ordered@example.test",
                    "password",
                    PASSWORD,
                    "confirmation",
                    "different"))
            .statusCode());
    for (String weak : List.of("short", "password123", "1234567890"))
      assertEquals(
          400,
          b.tryStep(
                  "/api/auth/signup/credentials",
                  Map.of(
                      "accepted",
                      true,
                      "fullName",
                      "Test Person",
                      "email",
                      "ordered@example.test",
                      "password",
                      weak,
                      "confirmation",
                      weak))
              .statusCode());
    b.step(
        "/api/auth/signup/credentials",
        Map.of(
            "accepted",
            true,
            "fullName",
            "  Test Person  ",
            "email",
            " ORDERED@EXAMPLE.TEST ",
            "password",
            PASSWORD,
            "confirmation",
            PASSWORD));
    assertNull(b.session);
    assertEquals(0, db.queryForObject("SELECT count(*) FROM app.users", Integer.class));
    String hash = db.queryForObject("SELECT password_hash FROM app.auth_flows", String.class);
    assertTrue(hash.startsWith("$argon2id$") && hash.contains("m=19456,t=2,p=1"));
    assertFalse(hash.contains(PASSWORD));
    assertEquals(409, b.tryStep("/api/auth/signup/totp/skip", Map.of()).statusCode());
    b.step("/api/auth/flow/verify", Map.of("code", provider.mail.get("ordered@example.test")));
    assertNull(b.session);
    assertEquals(
        409,
        b.tryStep(
                "/api/auth/flow/verify", Map.of("code", provider.mail.get("ordered@example.test")))
            .statusCode());
    b.step("/api/auth/signup/totp/skip", Map.of());
    assertEquals(true, b.state.get("profilePrompt"));
    assertEquals("Test Person", b.state.get("fullName"));
    b.post("/api/account/profile-prompt", Map.of());
    b.boot();
    assertEquals(false, b.state.get("profilePrompt"));
    b.logout();
    b.password("ordered.user");
    assertNotNull(b.session);
    assertEquals(false, b.state.get("profilePrompt"));
  }

  @Test
  void reservationsAreScopedExpireAndCannotSkipSteps() {
    Browser a1 = new Browser();
    a1.boot();
    a1.post("/api/auth/signup/username", Map.of("username", "reserved.name"));
    Browser b = new Browser();
    b.boot();
    assertEquals(
        409,
        b.call("POST", "/api/auth/signup/username", Map.of("username", "reserved.name"))
            .statusCode());
    assertEquals(
        409,
        b.call(
                "POST",
                "/api/auth/signup/credentials",
                Map.of(
                    "accepted",
                    true,
                    "flowId",
                    a1.flowId,
                    "fullName",
                    "Cross User",
                    "email",
                    "cross@example.test",
                    "password",
                    PASSWORD,
                    "confirmation",
                    PASSWORD))
            .statusCode());
    clock.advance(Duration.ofMinutes(31));
    assertEquals(403, a1.tryStep("/api/auth/signup/totp/skip", Map.of()).statusCode());
    b.boot();
    b.post("/api/auth/signup/username", Map.of("username", "reserved.name"));
    assertEquals("credentials", b.state.get("stage"));
  }

  @Test
  void usernameRulesCollisionAndFinalImmutability() throws Exception {
    for (String invalid :
        List.of("ab", "Admin", "admin", "naukri247", "naukri24x7", "a/b", "a".repeat(31))) {
      Browser b = new Browser();
      b.boot();
      assertEquals(
          400,
          b.call("POST", "/api/auth/signup/username", Map.of("username", invalid)).statusCode());
    }
    Browser first = new Browser();
    first.boot();
    Browser second = new Browser();
    second.boot();
    try (var pool = Executors.newVirtualThreadPerTaskExecutor()) {
      var x =
          pool.submit(
              () ->
                  first
                      .call("POST", "/api/auth/signup/username", Map.of("username", "same.name"))
                      .statusCode());
      var y =
          pool.submit(
              () ->
                  second
                      .call("POST", "/api/auth/signup/username", Map.of("username", "same.name"))
                      .statusCode());
      assertEquals(Set.of(200, 409), Set.of(x.get(), y.get()));
    }
    Browser complete = new Browser();
    complete.signup("immutable.name", "immutable@example.test");
    assertThrows(Exception.class, () -> db.update("UPDATE app.users SET username='changed.name'"));
    assertThrows(
        Exception.class, () -> db.update("UPDATE app.users SET email='changed@example.test'"));
  }

  @Test
  void emailCodesHaveDurableTriesExpiryCooldownAndOneUse() {
    Browser b = new Browser();
    b.pending("codes.member", "codes@example.test");
    String code = provider.mail.get("codes@example.test");
    assertNotEquals(code, db.queryForObject("SELECT code_hash FROM app.email_codes", String.class));
    assertEquals(429, b.tryStep("/api/auth/flow/resend", Map.of()).statusCode());
    for (int left = 4; left >= 0; left--) {
      var response =
          b.tryStep(
              "/api/auth/flow/verify", Map.of("code", code.equals("000000") ? "000001" : "000000"));
      assertEquals(left, ((Number) b.json(response).get("triesLeft")).intValue());
    }
    assertEquals(400, b.tryStep("/api/auth/flow/verify", Map.of("code", code)).statusCode());
    assertEquals(5, db.queryForObject("SELECT attempts FROM app.email_codes", Integer.class));
    clock.advance(Duration.ofSeconds(60));
    b.step("/api/auth/flow/resend", Map.of());
    clock.advance(Duration.ofMinutes(10));
    assertEquals(
        "code_expired",
        b.json(
                b.tryStep(
                    "/api/auth/flow/verify",
                    Map.of("code", provider.mail.get("codes@example.test"))))
            .get("code"));
    b.step("/api/auth/flow/resend", Map.of());
    String fresh = provider.mail.get("codes@example.test");
    b.step("/api/auth/flow/verify", Map.of("code", fresh));
    assertEquals("used", db.queryForObject("SELECT state FROM app.email_codes", String.class));
    assertEquals(409, b.tryStep("/api/auth/flow/verify", Map.of("code", fresh)).statusCode());
  }

  @Test
  void sendFailureSurvivesAndResendCannotRefundQuota() {
    provider.failMail.set(true);
    Browser b = new Browser();
    b.boot();
    b.post("/api/auth/signup/username", Map.of("username", "send.failure"));
    assertEquals(
        503,
        b.tryStep(
                "/api/auth/signup/credentials",
                Map.of(
                    "accepted",
                    true,
                    "fullName",
                    "Send Failure",
                    "email",
                    "failure@example.test",
                    "password",
                    PASSWORD,
                    "confirmation",
                    PASSWORD))
            .statusCode());
    assertEquals("failed", db.queryForObject("SELECT state FROM app.email_codes", String.class));
    assertEquals(1, db.queryForObject("SELECT count(*) FROM app.code_requests", Integer.class));
    assertEquals(429, b.tryStep("/api/auth/flow/resend", Map.of()).statusCode());
    assertEquals(400, b.tryStep("/api/auth/flow/verify", Map.of("code", "000000")).statusCode());
  }

  @Test
  void exactRollingLimitsShareEmailIpAndIgnoreForgedForwarding() {
    Browser b = new Browser();
    b.pending("limits.member", "limits@example.test");
    for (int i = 1; i < 5; i++) {
      clock.advance(Duration.ofSeconds(59));
      assertEquals(429, b.tryStep("/api/auth/flow/resend", Map.of()).statusCode());
      clock.advance(Duration.ofSeconds(1));
      b.step("/api/auth/flow/resend", Map.of());
    }
    clock.advance(Duration.ofSeconds(60));
    assertEquals(429, b.tryStep("/api/auth/flow/resend", Map.of()).statusCode());
    Browser other = new Browser();
    other.boot();
    other.post("/api/auth/signup/username", Map.of("username", "limits.other"));
    assertEquals(
        429,
        other
            .call(
                "POST",
                "/api/auth/signup/credentials",
                Map.of(
                    "accepted",
                    true,
                    "flowId",
                    other.flowId,
                    "fullName",
                    "Another User",
                    "email",
                    "another@example.test",
                    "password",
                    PASSWORD,
                    "confirmation",
                    PASSWORD),
                "https://naukri247.test",
                other.csrf,
                Map.of("X-Forwarded-For", "8.8.8.8", "X-Naukri247-Client-IP", "8.8.8.8"))
            .statusCode());
    assertEquals(5, db.queryForObject("SELECT count(*) FROM app.code_requests", Integer.class));
  }

  @Test
  void concurrentVerifyAttemptsAndResendAreAtomic() throws Exception {
    Browser b = new Browser();
    b.pending("race.codes", "race@example.test");
    String code = provider.mail.get("race@example.test");
    var outcomes =
        race(() -> b.tryStep("/api/auth/flow/verify", Map.of("code", code)).statusCode(), 8);
    assertEquals(1, outcomes.stream().filter(v -> v == 200).count());
    assertNull(b.session);
    assertEquals(0, db.queryForObject("SELECT count(*) FROM app.users", Integer.class));
    var finish = race(() -> b.tryStep("/api/auth/signup/totp/skip", Map.of()).statusCode(), 8);
    assertEquals(1, finish.stream().filter(v -> v == 200).count());
    assertEquals(1, db.queryForObject("SELECT count(*) FROM app.users", Integer.class));
    assertEquals(1, db.queryForObject("SELECT count(*) FROM app.sessions", Integer.class));
  }

  @Test
  void duplicateVerifiedEmailCannotReplacePasswordOrCreateSecondIdentity() throws Exception {
    Browser a1 = new Browser();
    a1.verified("duplicate.first", "duplicate@example.test");
    clock.advance(Duration.ofSeconds(60));
    Browser b = new Browser();
    b.verified("duplicate.second", "duplicate@example.test");
    try (var pool = Executors.newVirtualThreadPerTaskExecutor()) {
      var x = pool.submit(() -> a1.tryStep("/api/auth/signup/totp/skip", Map.of()).statusCode());
      var y = pool.submit(() -> b.tryStep("/api/auth/signup/totp/skip", Map.of()).statusCode());
      assertEquals(Set.of(200, 409), Set.of(x.get(), y.get()));
    }
    assertEquals(1, db.queryForObject("SELECT count(*) FROM app.users", Integer.class));
    assertEquals(1, db.queryForObject("SELECT count(*) FROM app.sessions", Integer.class));
  }

  @Test
  void passwordFailuresAreGenericAndDurablyThrottledAcrossAliases() {
    Browser b = new Browser();
    b.signup("password.member", "password@example.test");
    b.logout();
    var unknown =
        b.call(
            "POST",
            "/api/auth/password",
            Map.of("identifier", "unknown@example.test", "password", PASSWORD));
    assertEquals("password_invalid", b.json(unknown).get("code"));
    clock.advance(Duration.ofSeconds(2));
    var wrong =
        b.call(
            "POST",
            "/api/auth/password",
            Map.of("identifier", "password.member", "password", "incorrect phrase here"));
    assertEquals("password_invalid", b.json(wrong).get("code"));
    assertEquals(
        429,
        b.call(
                "POST",
                "/api/auth/password",
                Map.of("identifier", "password@example.test", "password", PASSWORD))
            .statusCode());
    assertEquals(2, db.queryForObject("SELECT count(*) FROM app.password_attempts", Integer.class));
    clock.advance(Duration.ofMinutes(1));
    b.password("PASSWORD@EXAMPLE.TEST");
    assertNotNull(b.session);
    b.logout();
    db.update("UPDATE app.users SET status='locked'");
    var locked =
        b.call(
            "POST",
            "/api/auth/password",
            Map.of("identifier", "password.member", "password", PASSWORD));
    assertEquals("password_invalid", b.json(locked).get("code"));
    clock.advance(Duration.ofMinutes(1));
    db.update("UPDATE app.users SET status='deleting'");
    assertEquals(
        "password_invalid",
        b.json(
                b.call(
                    "POST",
                    "/api/auth/password",
                    Map.of("identifier", "password.member", "password", PASSWORD)))
            .get("code"));
  }

  @Test
  void totpSetupEncryptedRecoverySavedAndRestrictedPasswordTicket() {
    Browser b = new Browser();
    b.verified("totp.member", "totp@example.test");
    String secret = setup(b);
    assertNotEquals(
        secret, db.queryForObject("SELECT totp_secret_enc FROM app.auth_flows", String.class));
    var recovery = enable(b, secret);
    assertEquals(10, db.queryForObject("SELECT count(*) FROM app.recovery_codes", Integer.class));
    assertFalse(
        db.queryForList("SELECT code_hash FROM app.recovery_codes", String.class)
            .contains(recovery.getFirst()));
    String session = b.session;
    b.logout();
    b.password("totp.member");
    assertNull(b.session);
    assertEquals("login_factor", b.state.get("stage"));
    assertEquals(401, b.call("GET", "/api/account/sessions", null).statusCode());
    assertEquals(409, b.tryStep("/api/auth/signup/totp/skip", Map.of()).statusCode());
    assertEquals(
        400,
        b.tryStep(
                "/api/auth/factor",
                Map.of("code", Totp.code(secret, clock.instant().getEpochSecond() / 30)))
            .statusCode());
    clock.advance(Duration.ofSeconds(30));
    b.step(
        "/api/auth/factor",
        Map.of("code", Totp.code(secret, clock.instant().getEpochSecond() / 30)));
    assertNotNull(b.session);
    assertNotEquals(session, b.session);
    b.logout();
    b.password("totp@example.test");
    b.step("/api/auth/factor", Map.of("code", recovery.getFirst()));
    assertEquals(9, db.queryForObject("SELECT count(*) FROM app.recovery_codes", Integer.class));
    b.logout();
    b.password("totp.member");
    assertEquals(
        400, b.tryStep("/api/auth/factor", Map.of("code", recovery.getFirst())).statusCode());
  }

  @Test
  void factorTicketCannotCrossUsersExpireOrReplay() {
    Browser b = new Browser();
    b.verified("ticket.member", "ticket@example.test");
    String secret = setup(b);
    var recovery = enable(b, secret);
    b.logout();
    b.password("ticket.member");
    String ticket = b.flowId;
    Browser other = new Browser();
    other.boot();
    assertEquals(
        409,
        other
            .call("POST", "/api/auth/factor", Map.of("flowId", ticket, "code", recovery.getFirst()))
            .statusCode());
    b.step("/api/auth/factor", Map.of("code", recovery.getFirst()));
    assertEquals(
        409,
        b.call("POST", "/api/auth/factor", Map.of("flowId", ticket, "code", recovery.get(1)))
            .statusCode());
    b.logout();
    b.password("ticket.member");
    clock.advance(Duration.ofMinutes(11));
    assertEquals(409, b.tryStep("/api/auth/factor", Map.of("code", recovery.get(1))).statusCode());
  }

  @Test
  void concurrentRecoveryAndTotpConsumptionAreOneUse() throws Exception {
    Browser owner = new Browser();
    owner.verified("recovery.member", "recovery@example.test");
    String secret = setup(owner);
    var recovery = enable(owner, secret);
    owner.logout();
    Browser a1 = new Browser();
    a1.password("recovery.member");
    Browser b = new Browser();
    b.password("recovery@example.test");
    try (var pool = Executors.newVirtualThreadPerTaskExecutor()) {
      var x =
          pool.submit(
              () ->
                  a1.tryStep("/api/auth/factor", Map.of("code", recovery.getFirst())).statusCode());
      var y =
          pool.submit(
              () ->
                  b.tryStep("/api/auth/factor", Map.of("code", recovery.getFirst())).statusCode());
      var statuses = List.of(x.get(), y.get());
      assertTrue(statuses.contains(200) && statuses.contains(400));
    }
    assertEquals(9, db.queryForObject("SELECT count(*) FROM app.recovery_codes", Integer.class));
  }

  @Test
  void factorGuessingIsBoundedEvenAcrossFreshTickets() {
    Browser b = new Browser();
    b.verified("guess.member", "guess@example.test");
    enable(b, setup(b));
    b.logout();
    for (int i = 0; i < 5; i++) {
      b.password("guess.member");
      assertEquals(400, b.tryStep("/api/auth/factor", Map.of("code", "wrong-code")).statusCode());
    }
    b.password("guess.member");
    assertEquals(429, b.tryStep("/api/auth/factor", Map.of("code", "wrong-code")).statusCode());
    assertEquals(0, db.queryForObject("SELECT count(*) FROM app.sessions", Integer.class));
  }

  @Test
  void resetRequiresEmailThenFactorAndInvalidatesAllSessions() {
    Browser b = new Browser();
    b.verified("reset.member", "reset@example.test");
    var recovery = enable(b, setup(b));
    String old = b.session;
    Browser stale = new Browser();
    stale.password("reset.member");
    clock.advance(Duration.ofSeconds(60));
    Browser reset = new Browser();
    reset.boot();
    reset.post("/api/auth/reset/start", Map.of("email", "reset@example.test"));
    assertEquals(
        409,
        reset
            .tryStep(
                "/api/auth/reset/finish",
                Map.of("password", PASSWORD + "new", "confirmation", PASSWORD + "new"))
            .statusCode());
    reset.step("/api/auth/flow/verify", Map.of("code", provider.mail.get("reset@example.test")));
    assertEquals("reset_factor", reset.state.get("stage"));
    assertNull(reset.session);
    assertEquals(
        409,
        reset
            .tryStep(
                "/api/auth/reset/finish",
                Map.of("password", PASSWORD + "new", "confirmation", PASSWORD + "new"))
            .statusCode());
    reset.step("/api/auth/factor", Map.of("code", recovery.getFirst()));
    assertEquals("reset_password", reset.state.get("stage"));
    reset.step(
        "/api/auth/reset/finish",
        Map.of("password", PASSWORD + "new", "confirmation", PASSWORD + "new"));
    assertNull(reset.session);
    assertEquals(401, b.call("GET", "/api/auth/me", null).statusCode());
    assertEquals(0, db.queryForObject("SELECT count(*) FROM app.sessions", Integer.class));
    assertEquals(
        400, stale.tryStep("/api/auth/factor", Map.of("code", recovery.get(2))).statusCode());
    reset.boot();
    reset.post(
        "/api/auth/password", Map.of("identifier", "reset.member", "password", PASSWORD + "new"));
    assertNull(reset.session);
    reset.step("/api/auth/factor", Map.of("code", recovery.get(1)));
    assertNotNull(reset.session);
    assertNotEquals(old, reset.session);
  }

  @Test
  void resetWithoutTotpStillCreatesNoSessionAndUnknownAccountIsGeneric() {
    Browser b = new Browser();
    b.signup("reset.simple", "simple@example.test");
    clock.advance(Duration.ofSeconds(60));
    Browser reset = new Browser();
    reset.boot();
    reset.post("/api/auth/reset/start", Map.of("email", "simple@example.test"));
    reset.step("/api/auth/flow/verify", Map.of("code", provider.mail.get("simple@example.test")));
    assertEquals("reset_password", reset.state.get("stage"));
    assertNull(reset.session);
    reset.step(
        "/api/auth/reset/finish",
        Map.of("password", PASSWORD + "fresh", "confirmation", PASSWORD + "fresh"));
    assertNull(reset.session);
    Browser unknown = new Browser();
    unknown.boot();
    unknown.post("/api/auth/reset/start", Map.of("email", "noaccount@example.test"));
    unknown.step(
        "/api/auth/flow/verify", Map.of("code", provider.mail.get("noaccount@example.test")));
    assertEquals(
        400,
        unknown
            .tryStep(
                "/api/auth/reset/finish", Map.of("password", PASSWORD, "confirmation", PASSWORD))
            .statusCode());
    assertEquals(1, db.queryForObject("SELECT count(*) FROM app.users", Integer.class));
  }

  @Test
  void consentIsExplicitAndVersioned() {
    Browser b = new Browser();
    b.boot();
    b.post("/api/auth/signup/username", Map.of("username", "consent.user"));
    var fields =
        new HashMap<String, Object>(
            Map.of(
                "fullName",
                "Consent User",
                "email",
                "consent@example.test",
                "password",
                PASSWORD,
                "confirmation",
                PASSWORD));
    assertEquals(400, b.tryStep("/api/auth/signup/credentials", fields).statusCode());
    fields.put("accepted", false);
    assertEquals(400, b.tryStep("/api/auth/signup/credentials", fields).statusCode());
    fields.put("accepted", true);
    var at = a.now();
    b.step("/api/auth/signup/credentials", fields);
    clock.advance(Duration.ofSeconds(2));
    b.step("/api/auth/flow/verify", Map.of("code", provider.mail.get("consent@example.test")));
    b.step("/api/auth/signup/totp/skip", Map.of());
    var row = db.queryForMap("SELECT * FROM app.account_consent");
    assertEquals("password", row.get("method"));
    assertEquals("2026-12-13", row.get("terms_version").toString());
    assertEquals("2027-01-01", row.get("privacy_version").toString());
    assertEquals(at, row.get("accepted_at"));
    b.logout();
    db.execute("TRUNCATE app.account_consent");
    b.password("consent.user");
    b.boot();
    assertEquals(true, b.state.get("acceptanceRequired"));
    assertEquals(403, b.call("GET", "/api/profile", null).statusCode());
    assertEquals(400, b.call("POST", "/api/auth/accept", Map.of()).statusCode());
    b.post("/api/auth/accept", Map.of("accepted", true));
    b.post("/api/auth/accept", Map.of("accepted", true));
    b.boot();
    assertEquals(false, b.state.get("acceptanceRequired"));
    assertEquals(
        "reaccept", db.queryForObject("SELECT method FROM app.account_consent", String.class));
  }

  @Test
  void returningGoogleAccountWithOlderTermsMustAcceptOnce() {
    Browser g = new Browser();
    g.googleSignup("return.google");
    g.logout();
    db.execute("TRUNCATE app.account_consent");
    db.execute(
        """
        INSERT INTO app.account_consent
        SELECT id, DATE '2026-01-01', DATE '2026-01-01', now(), 'google' FROM app.users
        """);
    g.callback(g.authorization());
    g.boot();
    assertEquals(true, g.state.get("acceptanceRequired"));
    assertEquals(403, g.call("GET", "/api/profile", null).statusCode());
    g.post("/api/auth/accept", Map.of("accepted", true));
    g.logout();
    g.callback(g.authorization());
    g.boot();
    assertEquals(false, g.state.get("acceptanceRequired"));
    assertEquals(2, db.queryForObject("SELECT count(*) FROM app.account_consent", Integer.class));
  }

  @Test
  void googleRequiresAcceptance() {
    Browser g = new Browser();
    g.callback(g.authorization());
    g.boot();
    assertEquals(
        400,
        g.tryStep(
                "/api/auth/google/onboard",
                Map.of("username", "no.consent", "fullName", "Google Person"))
            .statusCode());
    assertEquals(409, g.tryStep("/api/auth/signup/totp/skip", Map.of()).statusCode());
  }

  @Test
  void googleNewOnboardingAndExistingLinkDoNotRequireLocalPasswordOrOtp() {
    Browser google = new Browser();
    google.googleSignup("google.member");
    assertEquals(
        "google", db.queryForObject("SELECT method FROM app.account_consent", String.class));
    assertEquals(0, db.queryForObject("SELECT count(*) FROM app.code_requests", Integer.class));
    assertNull(db.queryForObject("SELECT password_hash FROM app.users", String.class));
    google.logout();
    assertEquals(
        "/signin",
        google.callback(google.authorization()).headers().firstValue("location").orElseThrow());
    assertNotNull(google.session);
    Browser email = new Browser();
    email.signup("linked.member", "linked@example.test");
    provider.email = "linked@example.test";
    provider.sub = "linked-stable";
    Browser linked = new Browser();
    assertEquals(
        "/signin",
        linked.callback(linked.authorization()).headers().firstValue("location").orElseThrow());
    assertEquals(2, db.queryForObject("SELECT count(*) FROM app.users", Integer.class));
    assertEquals(
        "linked-stable",
        db.queryForObject(
            "SELECT google_sub FROM app.users WHERE email='linked@example.test'", String.class));
  }

  @Test
  void googleRejectsWrongSignatureIssuerAudienceExpiryNonceAndUnverified() {
    for (String mode :
        List.of(
            "signature",
            "issuer",
            "audience",
            "expired",
            "nonce",
            "unverified",
            "unsigned",
            "noexpiry")) {
      provider.mode = mode;
      Browser b = new Browser();
      assertTrue(
          b.callback(b.authorization())
              .headers()
              .firstValue("location")
              .orElseThrow()
              .contains("notice="),
          mode);
      assertNull(b.session);
    }
    assertEquals(0, db.queryForObject("SELECT count(*) FROM app.users", Integer.class));
  }

  @Test
  void googleStateBindingExpiryReplayPkceAndLinkConflict() throws Exception {
    Browser b = new Browser();
    String[] auth = b.authorization();
    Browser other = new Browser();
    other.boot();
    assertTrue(
        other.callback(auth).headers().firstValue("location").orElseThrow().contains("notice="));
    int before = provider.exchanges.get();
    var outcomes = race(() -> b.callback(auth).headers().firstValue("location").orElseThrow(), 6);
    assertEquals(1, outcomes.stream().filter("/signup"::equals).count());
    assertEquals(before + 1, provider.exchanges.get());
    b.boot();
    b.step(
        "/api/auth/google/onboard",
        Map.of("accepted", true, "username", "google.race", "fullName", "Google Race"));
    b.step("/api/auth/signup/totp/skip", Map.of());
    provider.email = "conflict@example.test";
    Browser conflict = new Browser();
    assertTrue(
        conflict
            .callback(conflict.authorization())
            .headers()
            .firstValue("location")
            .orElseThrow()
            .contains("notice="));
    provider.email = "google@example.test";
    Browser pkce = new Browser();
    String[] altered = pkce.authorization();
    db.update(
        "UPDATE app.google_flows SET verifier=? WHERE state_hash=?",
        a.crypto.token(),
        Crypto.hash(altered[0]));
    assertTrue(
        pkce.callback(altered).headers().firstValue("location").orElseThrow().contains("notice="));
    Browser expired = new Browser();
    String[] exp = expired.authorization();
    clock.advance(Duration.ofMinutes(11));
    assertTrue(
        expired.callback(exp).headers().firstValue("location").orElseThrow().contains("notice="));
  }

  @Test
  void csrfEveryAnonymousMutationAndArbitraryCookiesCannotAuthenticate() {
    Browser b = new Browser();
    b.boot();
    for (String path :
        List.of(
            "/api/auth/signup/username",
            "/api/auth/password",
            "/api/auth/reset/start",
            "/api/auth/google/start",
            "/api/auth/flow/verify",
            "/api/auth/signup/totp/skip",
            "/api/auth/factor",
            "/api/auth/reset/finish",
            "/api/auth/flow/resend",
            "/api/auth/flow/cancel",
            "/api/auth/signup/back",
            "/api/auth/signup/totp/setup",
            "/api/auth/signup/totp/confirm",
            "/api/auth/signup/totp/recovery",
            "/api/auth/signup/totp/finish",
            "/api/auth/google/onboard",
            "/api/auth/login/complete",
            "/api/account/profile-prompt",
            "/api/auth/signout")) {
      assertEquals(
          403,
          b.call("POST", path, Map.of(), "https://evil.test", b.csrf, Map.of()).statusCode(),
          path);
      assertEquals(
          403,
          b.call("POST", path, Map.of(), "https://naukri247.test", "forged", Map.of()).statusCode(),
          path);
    }
    b.session = "arbitrary-cookie";
    assertEquals(401, b.call("GET", "/api/auth/me", null).statusCode());
    assertEquals(0, db.queryForObject("SELECT count(*) FROM app.users", Integer.class));
  }

  @Test
  void secureSlidingSessionsOwnershipRevocationAndInactiveSignout() throws Exception {
    Browser b = new Browser();
    b.signup("session.member", "session@example.test");
    String raw = b.session;
    var me = b.call("GET", "/api/auth/me", null);
    String cookie = me.headers().firstValue("set-cookie").orElseThrow();
    assertTrue(
        cookie.contains("Secure")
            && cookie.contains("HttpOnly")
            && cookie.contains("SameSite=Lax")
            && cookie.contains("Max-Age=2592000"));
    clock.advance(Duration.ofDays(29));
    b.boot();
    assertEquals(
        clock.instant().plus(Duration.ofDays(30)).getEpochSecond(),
        db.queryForObject(
                "SELECT expires_at FROM app.sessions WHERE token_hash=?",
                java.sql.Timestamp.class,
                Crypto.hash(raw))
            .toInstant()
            .getEpochSecond());
    Browser other = new Browser();
    other.signup("session.other", "other@example.test");
    String foreign =
        db.queryForObject(
                "SELECT id FROM app.sessions WHERE token_hash=?",
                UUID.class,
                Crypto.hash(other.session))
            .toString();
    assertFalse(b.call("GET", "/api/account/sessions", null).body().contains(foreign));
    assertEquals(200, b.call("DELETE", "/api/account/sessions/" + foreign, Map.of()).statusCode());
    assertEquals(200, other.call("GET", "/api/auth/me", null).statusCode());
    b.post("/api/auth/signout", Map.of());
    b.session = raw;
    assertEquals(401, b.call("GET", "/api/auth/me", null).statusCode());
    db.update("UPDATE app.users SET status='locked' WHERE email='other@example.test'");
    assertEquals(403, other.call("GET", "/api/auth/me", null).statusCode());
    db.update("UPDATE app.users SET status='deleting' WHERE email='other@example.test'");
    assertEquals(403, other.call("GET", "/api/auth/me", null).statusCode());
    other.post("/api/auth/signout", Map.of());
    assertEquals(0, db.queryForObject("SELECT count(*) FROM app.sessions", Integer.class));
  }

  @Test
  void cleanupPreservesLiveQuotaButReleasesExpiredClaims() {
    Browser b = new Browser();
    b.pending("cleanup.member", "cleanup@example.test");
    clock.advance(Duration.ofMinutes(31));
    new AuthCleanup(a, usageActivity).clean();
    assertEquals(0, db.queryForObject("SELECT count(*) FROM app.username_claims", Integer.class));
    assertEquals(1, db.queryForObject("SELECT count(*) FROM app.code_requests", Integer.class));
    clock.advance(Duration.ofHours(2));
    new AuthCleanup(a, usageActivity).clean();
    assertEquals(0, db.queryForObject("SELECT count(*) FROM app.code_requests", Integer.class));
  }

  @Test
  void concurrentFailedAttemptsAndResendsCannotResetCounters() throws Exception {
    Browser b = new Browser();
    b.pending("attempt.race", "attempt@example.test");
    String original = provider.mail.get("attempt@example.test"),
        wrong = original.equals("000000") ? "000001" : "000000";
    race(() -> b.tryStep("/api/auth/flow/verify", Map.of("code", wrong)).statusCode(), 10);
    assertEquals(5, db.queryForObject("SELECT attempts FROM app.email_codes", Integer.class));
    clock.advance(Duration.ofSeconds(60));
    var statuses = race(() -> b.tryStep("/api/auth/flow/resend", Map.of()).statusCode(), 8);
    assertEquals(1, statuses.stream().filter(v -> v == 200).count());
    assertEquals(2, db.queryForObject("SELECT count(*) FROM app.code_requests", Integer.class));
  }

  @Test
  void concurrentPasswordAdmissionAndSuccessStillEnforceBothHardLimits() throws Exception {
    var limited = race(() -> flows.limits.password("one-user", "one-ip").retry(), 10);
    assertEquals(1, limited.stream().filter(v -> v == 0).count());
    assertEquals(1, db.queryForObject("SELECT count(*) FROM app.password_attempts", Integer.class));
    for (int i = 0; i < 10; i++) {
      var admission = flows.limits.password("successful-user", "success-ip");
      assertEquals(0, admission.retry());
      flows.limits.success(admission.id());
    }
    assertTrue(flows.limits.password("successful-user", "new-ip").retry() > 0);
    for (int i = 0; i < 20; i++) {
      var admission = flows.limits.password("shared-user" + i, "shared-ip");
      assertEquals(0, admission.retry());
      flows.limits.success(admission.id());
    }
    assertTrue(flows.limits.password("new-user", "shared-ip").retry() > 0);
  }

  @Test
  void concurrentPasswordResetsHaveOneWinnerAndReplayedResetFails() throws Exception {
    Browser owner = new Browser();
    owner.signup("reset.race", "resetrace@example.test");
    clock.advance(Duration.ofSeconds(60));
    Browser one = new Browser();
    one.boot();
    one.post("/api/auth/reset/start", Map.of("email", "resetrace@example.test"));
    one.step("/api/auth/flow/verify", Map.of("code", provider.mail.get("resetrace@example.test")));
    clock.advance(Duration.ofSeconds(60));
    Browser two = new Browser();
    two.boot();
    two.post("/api/auth/reset/start", Map.of("email", "resetrace@example.test"));
    two.step("/api/auth/flow/verify", Map.of("code", provider.mail.get("resetrace@example.test")));
    try (var pool = Executors.newVirtualThreadPerTaskExecutor()) {
      var x =
          pool.submit(
              () ->
                  one.tryStep(
                          "/api/auth/reset/finish",
                          Map.of("password", PASSWORD + "one", "confirmation", PASSWORD + "one"))
                      .statusCode());
      var y =
          pool.submit(
              () ->
                  two.tryStep(
                          "/api/auth/reset/finish",
                          Map.of("password", PASSWORD + "two", "confirmation", PASSWORD + "two"))
                      .statusCode());
      assertEquals(Set.of(200, 400), Set.of(x.get(), y.get()));
    }
    assertEquals(1, db.queryForObject("SELECT auth_version FROM app.users", Integer.class));
    assertEquals(0, db.queryForObject("SELECT count(*) FROM app.sessions", Integer.class));
  }

  @Test
  void consumedEmailAndRecoveryAreNotRefundedByLaterSessionSqlFailure() {
    Browser signup = new Browser();
    signup.verified("durable.signup", "durable@example.test");
    db.execute(
        "CREATE FUNCTION app.test_fail_session() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE"
            + " EXCEPTION 'test-only session failure'; END $$");
    db.execute(
        "CREATE TRIGGER test_fail_session BEFORE INSERT ON app.sessions FOR EACH ROW EXECUTE"
            + " FUNCTION app.test_fail_session()");
    try {
      assertEquals(503, signup.tryStep("/api/auth/signup/totp/skip", Map.of()).statusCode());
      assertEquals("used", db.queryForObject("SELECT state FROM app.email_codes", String.class));
    } finally {
      db.execute("DROP TRIGGER test_fail_session ON app.sessions");
      db.execute("DROP FUNCTION app.test_fail_session()");
    }
    signup.step("/api/auth/signup/totp/skip", Map.of());
    Browser owner = new Browser();
    owner.verified("durable.factor", "factor@example.test");
    var recovery = enable(owner, setup(owner));
    owner.logout();
    owner.password("durable.factor");
    db.execute(
        "CREATE FUNCTION app.test_fail_session() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE"
            + " EXCEPTION 'test-only session failure'; END $$");
    db.execute(
        "CREATE TRIGGER test_fail_session BEFORE INSERT ON app.sessions FOR EACH ROW EXECUTE"
            + " FUNCTION app.test_fail_session()");
    try {
      assertEquals(
          503, owner.tryStep("/api/auth/factor", Map.of("code", recovery.getFirst())).statusCode());
      assertEquals(9, db.queryForObject("SELECT count(*) FROM app.recovery_codes", Integer.class));
      assertEquals(
          "login_ready",
          db.queryForObject(
              "SELECT stage FROM app.auth_flows WHERE id=?::uuid", String.class, owner.flowId));
    } finally {
      db.execute("DROP TRIGGER test_fail_session ON app.sessions");
      db.execute("DROP FUNCTION app.test_fail_session()");
    }
    owner.step("/api/auth/login/complete", Map.of());
    assertNotNull(owner.session);
    assertEquals(409, owner.tryStep("/api/auth/login/complete", Map.of()).statusCode());
  }

  @Test
  void googleEmailRaceKeepsOneAccountAndNeverReplacesCredentials() {
    Browser email = new Browser();
    email.verified("mixed.email", "mixed@example.test");
    provider.email = "mixed@example.test";
    Browser google = new Browser();
    assertEquals(
        "/signup",
        google.callback(google.authorization()).headers().firstValue("location").orElseThrow());
    google.boot();
    google.step(
        "/api/auth/google/onboard",
        Map.of("accepted", true, "username", "mixed.google", "fullName", "Google Name"));
    email.step("/api/auth/signup/totp/skip", Map.of());
    String hash = db.queryForObject("SELECT password_hash FROM app.users", String.class);
    google.step("/api/auth/signup/totp/skip", Map.of());
    assertEquals(1, db.queryForObject("SELECT count(*) FROM app.users", Integer.class));
    assertEquals("mixed.email", google.state.get("username"));
    assertEquals(hash, db.queryForObject("SELECT password_hash FROM app.users", String.class));
    assertEquals(2, db.queryForObject("SELECT count(*) FROM app.sessions", Integer.class));
  }

  @Test
  void sessionRevocationAndExpiryCannotBeRaced() throws Exception {
    Browser b = new Browser();
    b.signup("revoke.race", "revoke@example.test");
    String raw = b.session, id = a.sessions(raw).getFirst().get("id").toString();
    try (var pool = Executors.newVirtualThreadPerTaskExecutor()) {
      var x = pool.submit(() -> a.revoke(raw, id));
      var y =
          pool.submit(
              () -> {
                try {
                  a.me(raw);
                  return 200;
                } catch (ApiError e) {
                  return e.status;
                }
              });
      assertTrue(x.get());
      assertTrue(List.of(200, 401).contains(y.get()));
    }
    assertThrows(ApiError.class, () -> a.me(raw));
    b.session = null;
    b.boot();
    b.password("revoke.race");
    clock.advance(Duration.ofDays(30));
    assertEquals(401, b.call("GET", "/api/auth/me", null).statusCode());
  }

  @Test
  void totpRfcVectorWindowAndEncryptedContextAreStrict() {
    String secret = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ";
    assertEquals("287082", Totp.code(secret, 1));
    Instant now = Instant.ofEpochSecond(60);
    assertEquals(1, totp.verify(secret, Totp.code(secret, 1), now, -1));
    assertEquals(3, totp.verify(secret, Totp.code(secret, 3), now, -1));
    assertEquals(-1, totp.verify(secret, Totp.code(secret, 0), now, -1));
    assertEquals(-1, totp.verify(secret, Totp.code(secret, 2), now, 2));
    String encrypted = totp.encrypt(secret, "flow:one");
    assertEquals(secret, totp.decrypt(encrypted, "flow:one"));
    assertThrows(IllegalStateException.class, () -> totp.decrypt(encrypted, "flow:two"));
  }

  @Test
  void googleProvidedNameAndTotpProtectedExistingIdentityRemainIntact() {
    provider.name = "Provider Full Name";
    Browser google = new Browser();
    assertEquals(
        "/signup",
        google.callback(google.authorization()).headers().firstValue("location").orElseThrow());
    google.boot();
    assertEquals("Provider Full Name", google.state.get("fullName"));
    google.step("/api/auth/google/onboard", Map.of("accepted", true, "username", "provider.name"));
    google.step("/api/auth/signup/totp/skip", Map.of());
    assertEquals("Provider Full Name", google.state.get("fullName"));
    Browser email = new Browser();
    email.verified("google.factor", "googlefactor@example.test");
    enable(email, setup(email));
    String before =
        db.queryForObject(
            "SELECT totp_secret_enc FROM app.users WHERE email='googlefactor@example.test'",
            String.class);
    provider.email = "googlefactor@example.test";
    provider.sub = "google-factor-sub";
    Browser linked = new Browser();
    assertEquals(
        "/signin",
        linked.callback(linked.authorization()).headers().firstValue("location").orElseThrow());
    assertNotNull(linked.session);
    assertEquals(
        before,
        db.queryForObject(
            "SELECT totp_secret_enc FROM app.users WHERE email='googlefactor@example.test'",
            String.class));
  }

  @Test
  void missingProviderSecretsFailClosedAndDocumentedGoogleIssuersAreExact() throws Exception {
    var env =
        new org.springframework.mock.env.MockEnvironment()
            .withProperty("NAUKRI247_AUTH_PEPPER", PEPPER)
            .withProperty("NAUKRI247_TOTP_KEY", TOTP_KEY);
    Settings missing = new Settings(env);
    assertThrows(
        IllegalStateException.class,
        () -> new ResendEmailSender(missing).send("unknown@example.test", "000000"));
    assertEquals(
        503,
        assertThrows(
                ApiError.class,
                () -> new GoogleLogin(missing, a, a.crypto, flows).start(a.newPreauth()))
            .status);
    env.withProperty("NAUKRI247_GOOGLE_CLIENT_ID", "ci-client")
        .withProperty("NAUKRI247_GOOGLE_CLIENT_SECRET", "ci-only-generated-config")
        .withProperty("NAUKRI247_GOOGLE_AUTHORIZE", provider.origin() + "/authorize")
        .withProperty("NAUKRI247_GOOGLE_TOKEN", provider.origin() + "/token")
        .withProperty("NAUKRI247_GOOGLE_JWKS", provider.origin() + "/jwks");
    GoogleLogin login = new GoogleLogin(new Settings(env), a, a.crypto, flows);
    for (String mode : List.of("google_https", "google_bare")) {
      provider.mode = mode;
      String preauth = a.newPreauth();
      var response =
          http.send(
              HttpRequest.newBuilder(URI.create(login.start(preauth))).GET().build(),
              HttpResponse.BodyHandlers.ofString());
      var params =
          FakeProviders.params(
              URI.create(response.headers().firstValue("location").orElseThrow()).getRawQuery());
      assertNull(login.callback(preauth, params.get("state"), params.get("code")).session());
    }
    assertEquals(0, db.queryForObject("SELECT count(*) FROM app.sessions", Integer.class));
  }

  @Test
  void switchingFromAnExistingSessionRotatesCsrfBeforeRestrictedFactor() {
    Browser protectedUser = new Browser();
    protectedUser.verified("switch.target", "target@example.test");
    var recovery = enable(protectedUser, setup(protectedUser));
    Browser current = new Browser();
    current.signup("switch.current", "current@example.test");
    String old = current.session;
    current.post("/api/auth/password", Map.of("identifier", "switch.target", "password", PASSWORD));
    assertNull(current.session);
    assertEquals("login_factor", current.state.get("stage"));
    assertEquals(401, current.call("GET", "/api/auth/me", null).statusCode());
    current.step("/api/auth/factor", Map.of("code", recovery.getFirst()));
    assertEquals("switch.target", current.state.get("username"));
    assertNotEquals(old, current.session);
    assertFalse(
        db.queryForObject(
            "SELECT EXISTS(SELECT 1 FROM app.sessions WHERE token_hash=?)",
            Boolean.class,
            Crypto.hash(old)));
  }

  @Test
  void choosingAnotherPendingUsernameInvalidatesStaleTabsWithoutRenewingExpiry() {
    Browser b = new Browser();
    b.boot();
    b.post("/api/auth/signup/username", Map.of("username", "first.choice"));
    String old = b.flowId;
    Object expiry = b.state.get("expiresAt");
    clock.advance(Duration.ofMinutes(2));
    b.post("/api/auth/signup/username", Map.of("username", "second.choice"));
    assertNotEquals(old, b.flowId);
    assertEquals(expiry, b.state.get("expiresAt"));
    assertEquals(
        409,
        b.call(
                "POST",
                "/api/auth/signup/credentials",
                Map.of(
                    "accepted",
                    true,
                    "flowId",
                    old,
                    "fullName",
                    "Stale Tab",
                    "email",
                    "stale@example.test",
                    "password",
                    PASSWORD,
                    "confirmation",
                    PASSWORD))
            .statusCode());
    assertEquals(
        "second.choice",
        db.queryForObject("SELECT username FROM app.username_claims", String.class));
  }

  @Test
  void backAndResubmitCannotBypassPreHashSignupAdmission() {
    Browser b = new Browser();
    b.pending("hash.budget", "hashbudget@example.test");
    for (int i = 0; i < 18; i++) {
      b.step("/api/auth/signup/back", Map.of());
      clock.advance(Duration.ofSeconds(61));
      var response =
          b.tryStep(
              "/api/auth/signup/credentials",
              Map.of(
                  "accepted",
                  true,
                  "fullName",
                  "Budget User",
                  "email",
                  "hashbudget@example.test",
                  "password",
                  PASSWORD,
                  "confirmation",
                  PASSWORD));
      assertTrue(List.of(200, 429).contains(response.statusCode()));
      assertEquals("verify", db.queryForObject("SELECT stage FROM app.auth_flows", String.class));
    }
    b.step("/api/auth/signup/back", Map.of());
    assertEquals(
        429,
        b.tryStep(
                "/api/auth/signup/credentials",
                Map.of(
                    "accepted",
                    true,
                    "fullName",
                    "Budget User",
                    "email",
                    "hashbudget@example.test",
                    "password",
                    PASSWORD,
                    "confirmation",
                    PASSWORD))
            .statusCode());
    assertEquals(
        "credentials", db.queryForObject("SELECT stage FROM app.auth_flows", String.class));
    assertEquals(20, db.queryForObject("SELECT count(*) FROM app.claim_attempts", Integer.class));
    assertTrue(db.queryForObject("SELECT count(*) FROM app.code_requests", Integer.class) <= 5);
  }

  @Test
  void switchingResetToSignupRequiresOwnedCsrfCancellationAndInvalidatesOldProof() {
    Browser owner = new Browser();
    owner.signup("switch.reset", "switchreset@example.test");
    Browser reset = new Browser();
    reset.boot();
    clock.advance(Duration.ofSeconds(61));
    reset.post("/api/auth/reset/start", Map.of("email", "switchreset@example.test"));
    String old = reset.flowId;
    String proof = provider.mail.get("switchreset@example.test");
    String wrong = proof.equals("000000") ? "111111" : "000000";
    assertEquals(400, reset.tryStep("/api/auth/flow/verify", Map.of("code", wrong)).statusCode());
    Browser other = new Browser();
    other.boot();
    other.post("/api/auth/reset/start", Map.of("email", "other@example.test"));
    String otherId = other.flowId;
    assertEquals(
        409, other.call("POST", "/api/auth/flow/cancel", Map.of("flowId", old)).statusCode());
    assertEquals(
        403,
        reset
            .call(
                "POST",
                "/api/auth/flow/cancel",
                Map.of("flowId", old),
                "https://evil.test",
                reset.csrf,
                Map.of())
            .statusCode());
    assertEquals(
        403,
        reset
            .call(
                "POST",
                "/api/auth/flow/cancel",
                Map.of("flowId", old),
                "https://naukri247.test",
                "wrong",
                Map.of())
            .statusCode());
    reset.boot();
    assertEquals(old, reset.flowId);
    int requests = db.queryForObject("SELECT count(*) FROM app.code_requests", Integer.class);
    int claims = db.queryForObject("SELECT count(*) FROM app.claim_attempts", Integer.class);
    reset.step("/api/auth/flow/cancel", Map.of());
    assertEquals(
        requests, db.queryForObject("SELECT count(*) FROM app.code_requests", Integer.class));
    assertEquals(
        claims, db.queryForObject("SELECT count(*) FROM app.claim_attempts", Integer.class));
    assertEquals(
        0,
        db.queryForObject(
            "SELECT count(*) FROM app.email_codes WHERE flow_id=?",
            Integer.class,
            UUID.fromString(old)));
    reset.post("/api/auth/signup/username", Map.of("username", "switch.new"));
    String replacement = reset.flowId;
    assertNotEquals(old, replacement);
    assertEquals("credentials", reset.state.get("stage"));
    Object expiry = reset.state.get("expiresAt");
    assertEquals(
        409, reset.call("POST", "/api/auth/flow/cancel", Map.of("flowId", old)).statusCode());
    assertEquals(
        409,
        reset
            .call("POST", "/api/auth/flow/verify", Map.of("flowId", old, "code", proof))
            .statusCode());
    assertEquals(409, reset.tryStep("/api/auth/flow/verify", Map.of("code", proof)).statusCode());
    reset.boot();
    assertEquals(replacement, reset.flowId);
    assertEquals(expiry, reset.state.get("expiresAt"));
    other.boot();
    assertEquals(otherId, other.flowId);
    reset.step(
        "/api/auth/signup/credentials",
        Map.of(
            "accepted",
            true,
            "fullName",
            "New Signup",
            "email",
            "newsignup@example.test",
            "password",
            PASSWORD,
            "confirmation",
            PASSWORD));
    assertEquals("verify", reset.state.get("stage"));
    assertNull(reset.session);
  }

  @Test
  void switchingRestrictedLoginToSignupPreservesDurableAttemptsAndClaimExpiry() {
    Browser user = new Browser();
    user.verified("switch.factor", "switchfactor@example.test");
    var recovery = enable(user, setup(user));
    Browser login = new Browser();
    login.password("switch.factor");
    String old = login.flowId;
    assertEquals(400, login.tryStep("/api/auth/factor", Map.of("code", "invalid")).statusCode());
    int factors = db.queryForObject("SELECT count(*) FROM app.factor_attempts", Integer.class);
    int passwords = db.queryForObject("SELECT count(*) FROM app.password_attempts", Integer.class);
    int recoveries = db.queryForObject("SELECT count(*) FROM app.recovery_codes", Integer.class);
    login.step("/api/auth/flow/cancel", Map.of());
    login.post("/api/auth/signup/username", Map.of("username", "factor.new"));
    Object expiry = login.state.get("expiresAt");
    assertEquals(
        factors, db.queryForObject("SELECT count(*) FROM app.factor_attempts", Integer.class));
    assertEquals(
        passwords, db.queryForObject("SELECT count(*) FROM app.password_attempts", Integer.class));
    assertEquals(
        recoveries, db.queryForObject("SELECT count(*) FROM app.recovery_codes", Integer.class));
    assertEquals(
        409,
        login
            .call("POST", "/api/auth/factor", Map.of("flowId", old, "code", recovery.getFirst()))
            .statusCode());
    assertEquals(
        409, login.tryStep("/api/auth/factor", Map.of("code", recovery.getFirst())).statusCode());
    assertEquals(401, login.call("GET", "/api/auth/me", null).statusCode());
    clock.advance(Duration.ofMinutes(2));
    login.post("/api/auth/signup/username", Map.of("username", "factor.next"));
    assertEquals(expiry, login.state.get("expiresAt"));
    int claims = db.queryForObject("SELECT count(*) FROM app.claim_attempts", Integer.class);
    login.step("/api/auth/flow/cancel", Map.of());
    assertEquals(
        claims, db.queryForObject("SELECT count(*) FROM app.claim_attempts", Integer.class));
    assertEquals(0, db.queryForObject("SELECT count(*) FROM app.username_claims", Integer.class));
  }

  @Test
  void cancellingConsumedResetProofCannotRestoreRecoveryOrRefundRequestQuota() {
    Browser user = new Browser();
    user.verified("cancel.proof", "cancelproof@example.test");
    var recovery = enable(user, setup(user));
    Browser reset = new Browser();
    reset.boot();
    clock.advance(Duration.ofSeconds(61));
    reset.post("/api/auth/reset/start", Map.of("email", "cancelproof@example.test"));
    reset.step(
        "/api/auth/flow/verify", Map.of("code", provider.mail.get("cancelproof@example.test")));
    reset.step("/api/auth/factor", Map.of("code", recovery.getFirst()));
    assertEquals("reset_password", reset.state.get("stage"));
    int requests = db.queryForObject("SELECT count(*) FROM app.code_requests", Integer.class);
    int factors = db.queryForObject("SELECT count(*) FROM app.factor_attempts", Integer.class);
    reset.step("/api/auth/flow/cancel", Map.of());
    reset.post("/api/auth/signup/username", Map.of("username", "proof.new"));
    assertEquals(
        requests, db.queryForObject("SELECT count(*) FROM app.code_requests", Integer.class));
    assertEquals(
        factors, db.queryForObject("SELECT count(*) FROM app.factor_attempts", Integer.class));
    assertEquals(9, db.queryForObject("SELECT count(*) FROM app.recovery_codes", Integer.class));
    reset.step("/api/auth/flow/cancel", Map.of());
    clock.advance(Duration.ofSeconds(61));
    reset.post("/api/auth/reset/start", Map.of("email", "cancelproof@example.test"));
    reset.step(
        "/api/auth/flow/verify", Map.of("code", provider.mail.get("cancelproof@example.test")));
    assertEquals(
        400, reset.tryStep("/api/auth/factor", Map.of("code", recovery.getFirst())).statusCode());
    assertNull(reset.session);
  }

  @Autowired Profiles profiles;
  @Autowired ProfileCatalog profileCatalog;

  @SuppressWarnings("unchecked")
  Map<String, Object> profile(Map<String, Object> response) {
    return (Map<String, Object>) response.get("profile");
  }

  Map<String, Object> readProfile(Browser b) {
    return b.accept(b.call("GET", "/api/profile", null));
  }

  Map<String, Object> saveProfile(Browser b, long version, Map<String, Object> p) {
    return b.accept(b.call("PUT", "/api/profile", Map.of("version", version, "profile", p)));
  }

  Map<String, Object> skill(String name) {
    return new HashMap<>(
        Map.of(
            "name", name, "custom", false, "group", "languages", "level", "advanced", "years", 2));
  }

  Map<String, Object> richProfile() {
    var p = new HashMap<String, Object>();
    p.put(
        "basics",
        Map.of(
            "name",
            "Synthetic Person",
            "headline",
            "Embedded developer",
            "city",
            "Delhi NCR",
            "contactEmail",
            "profile@example.test",
            "phone",
            "+91 synthetic",
            "links",
            List.of(Map.of("label", "Portfolio", "url", "https://example.test/person"))));
    p.put("summary", "I build test systems. <script>never executable</script>");
    p.put(
        "education",
        List.of(
            Map.of(
                "institute",
                "Synthetic Institute",
                "degree",
                "BTech",
                "branch",
                "ECE",
                "start",
                "2020-08",
                "end",
                "2024-06",
                "expectedGraduation",
                false,
                "grade",
                "8.5/10",
                "coursework",
                List.of("Circuits", "Operating systems"))));
    p.put(
        "experience",
        List.of(
            Map.of(
                "company",
                "Synthetic One",
                "role",
                "Engineer",
                "type",
                "full_time",
                "start",
                "2024-01",
                "end",
                "2024-12",
                "location",
                "Delhi",
                "workMode",
                "hybrid",
                "skills",
                List.of(skill("Golang")),
                "bullets",
                List.of("Built devices"))));
    p.put(
        "projects",
        List.of(
            Map.of(
                "title",
                "Synthetic sensor",
                "oneLiner",
                "A sensor emulator",
                "role",
                "Developer",
                "teamSize",
                1,
                "start",
                "2023-01",
                "end",
                "2023-06",
                "links",
                List.of(Map.of("label", "Code", "url", "https://example.test/code")),
                "skills",
                List.of(skill("Verilog")),
                "bullets",
                List.of("Tested hardware"))));
    p.put(
        "skills",
        List.of(
            skill("JS"),
            skill("JavaScript"),
            skill("Python"),
            skill("k8s"),
            skill("Postgres"),
            skill("Go"),
            Map.of("name", "Synthetic custom tool", "custom", true, "group", "tools", "years", 1)));
    p.put(
        "achievements",
        List.of(
            Map.of(
                "title",
                "Synthetic award",
                "issuer",
                "Test institute",
                "date",
                "2023-02-03",
                "description",
                "First place",
                "link",
                "https://example.test/award")));
    p.put(
        "certifications",
        List.of(
            Map.of(
                "title",
                "Synthetic cert",
                "issuer",
                "Test issuer",
                "date",
                "2023-02-03",
                "expiry",
                "2028-01-01",
                "credentialId",
                "TEST-ID",
                "description",
                "Practice certificate",
                "link",
                "https://example.test/cert")));
    p.put(
        "publications",
        List.of(
            Map.of(
                "title",
                "Synthetic paper",
                "publisher",
                "Test journal",
                "authors",
                "A and B",
                "date",
                "2024-01-01",
                "description",
                "A test paper",
                "link",
                "https://example.test/paper")));
    p.put(
        "availability",
        Map.of("noticeDays", 30, "earliestJoining", "2027-01-01", "graduation", "2024-06-01"));
    p.put(
        "preferences",
        Map.of(
            "roles",
            List.of("embedded_firmware", "backend", "design_verification"),
            "jobTypes",
            List.of("full_time", "internship"),
            "workModes",
            List.of("remote", "hybrid"),
            "locations",
            List.of("Delhi NCR"),
            "remoteIndia",
            true,
            "relocate",
            false,
            "salaryMin",
            1000000,
            "salaryMax",
            2000000,
            "stipendMin",
            30000,
            "companyTypes",
            List.of("startup", "gcc")));
    return p;
  }

  @Test
  void profileEverySectionPersistsCanonicalAliasesAndIdentityIsSeparate() {
    var b = new Browser();
    b.signup("profile-one", "identity@example.test");
    var draft = readProfile(b);
    assertEquals(0, ((Number) draft.get("version")).intValue());
    assertEquals("Test Person", ((Map<?, ?>) profile(draft).get("basics")).get("name"));
    assertEquals(0, db.queryForObject("SELECT count(*) FROM app.profiles", Integer.class));
    var saved = saveProfile(b, 0, richProfile());
    assertEquals(profile(saved), profile(readProfile(b)));
    var json = JSONObjectUtils.toJSONString(profile(saved));
    assertTrue(json.contains("Kubernetes"));
    assertTrue(json.contains("PostgreSQL"));
    assertFalse(json.contains("Golang"));
    assertTrue(json.contains("Synthetic custom tool"));
    assertEquals(6, ((List<?>) profile(saved).get("skills")).size());
    assertEquals(
        "identity@example.test", db.queryForObject("SELECT email FROM app.users", String.class));
    assertEquals("profile-one", db.queryForObject("SELECT username FROM app.users", String.class));
    assertEquals(true, ((Map<?, ?>) saved.get("computed")).get("complete"));
    assertTrue(
        b.call("GET", "/api/profile", null)
            .headers()
            .firstValue("cache-control")
            .orElse("")
            .contains("no-store"));
    assertFalse(JSONObjectUtils.toJSONString(saved).contains("password_hash"));
  }

  @Test
  void profileRepeatedEditsReorderRemoveClearAndIntentionalBlanks() {
    var b = new Browser();
    b.signup("profile-edit", "edit@example.test");
    var p = richProfile();
    p.put(
        "projects",
        List.of(Map.of("title", "First"), Map.of("title", "Second"), Map.of("title", "Third")));
    saveProfile(b, 0, p);
    p.put("projects", List.of(Map.of("title", "Third"), Map.of("title", "First edited")));
    var second = saveProfile(b, 1, p);
    assertEquals(
        p.get("projects"),
        profile(second).get("projects") instanceof List<?> rows
            ? rows.stream()
                .map(
                    r -> {
                      var m = new HashMap<>((Map<String, Object>) r);
                      m.remove("skills");
                      return m;
                    })
                .toList()
            : null);
    for (var key :
        List.of(
            "education",
            "experience",
            "projects",
            "skills",
            "achievements",
            "certifications",
            "publications")) p.put(key, List.of());
    p.put("basics", Map.of("name", "", "contactEmail", ""));
    p.put("summary", "");
    p.put("availability", Map.of());
    p.put("preferences", Map.of());
    var empty = saveProfile(b, 2, p);
    assertEquals(profile(empty), profile(readProfile(b)));
    assertEquals("", ((Map<?, ?>) profile(empty).get("basics")).get("name"));
    assertEquals(
        0, ((Number) ((Map<?, ?>) empty.get("computed")).get("completionPercent")).intValue());
    b.post("/api/account/profile-prompt", Map.of());
    assertEquals(false, b.accept(b.call("GET", "/api/auth/me", null)).get("profilePrompt"));
  }

  @Test
  void profileExperienceUsesInclusiveUnionMonthsFixedClockAndExplicitOverride() {
    clock.instant = Instant.parse("2026-11-05T00:00:00Z");
    var b = new Browser();
    b.signup("profile-years", "years@example.test");
    clock.instant = Instant.parse("2026-11-05T00:00:00Z");
    var p = richProfile();
    p.put(
        "experience",
        List.of(
            Map.of("type", "full_time", "start", "2024-01", "end", "2024-12"),
            Map.of("type", "full_time", "start", "2024-07", "end", "2025-06"),
            Map.of("type", "full_time", "start", "2026-10", "ongoing", true),
            Map.of("type", "full_time", "start", "2025-01"),
            Map.of("type", "internship", "start", "2023-01", "end", "2023-06"),
            Map.of("type", "internship"),
            Map.of("type", "contract", "start", "2020-01", "end", "2021-12")));
    var c = (Map<?, ?>) saveProfile(b, 0, p).get("computed");
    assertEquals(20, ((Number) c.get("fullTimeMonths")).intValue());
    assertEquals(6, ((Number) c.get("internshipMonths")).intValue());
    assertEquals(1, ((Number) c.get("unknownFullTimePeriods")).intValue());
    assertEquals(1, ((Number) c.get("unknownInternshipPeriods")).intValue());
    assertEquals(1.7, ((Number) c.get("fullTimeYears")).doubleValue());
    p.put("experienceOverride", 4.5);
    c = (Map<?, ?>) saveProfile(b, 1, p).get("computed");
    assertEquals(4.5, ((Number) c.get("effectiveYears")).doubleValue());
    assertEquals(true, c.get("overridden"));
    p.put("experienceOverride", null);
    c = (Map<?, ?>) saveProfile(b, 2, p).get("computed");
    assertEquals(1.7, ((Number) c.get("effectiveYears")).doubleValue());
  }

  @Test
  void profileEmptyPlaceholdersCannotCompleteAndCustomDistinctSkillsCount() {
    var b = new Browser();
    b.signup("profile-empty", "empty@example.test");
    var p = new HashMap<String, Object>();
    p.put("basics", Map.of("name", " ", "headline", " ", "city", " "));
    p.put("projects", List.of(Map.of("title", " ", "oneLiner", " ")));
    p.put("skills", List.of(skill("JS"), skill("JavaScript")));
    p.put("preferences", Map.of("locations", List.of(" ")));
    var saved = saveProfile(b, 0, p);
    assertEquals(
        0, ((Number) ((Map<?, ?>) saved.get("computed")).get("completionPercent")).intValue());
    assertEquals(1, ((List<?>) profile(saved).get("skills")).size());
  }

  @Test
  void profileCatalogCoversAllSourceSkillsRolesAndAliases() {
    var b = new Browser();
    b.signup("profile-catalog", "catalog@example.test");
    var c = b.accept(b.call("GET", "/api/profile/catalog", null));
    assertEquals(((List<?>) c.get("skills")).size(), ((Number) c.get("skillCount")).intValue());
    assertEquals(profileCatalog.canonical.size(), ((List<?>) c.get("skills")).size());
    assertEquals(31, ((List<?>) c.get("roles")).size());
    assertEquals("Kubernetes", profileCatalog.resolve("k8s"));
    assertEquals("JavaScript", profileCatalog.resolve("js"));
    assertEquals("PostgreSQL", profileCatalog.resolve("Postgres"));
    assertNotNull(profileCatalog.resolve("UVM"));
    var p = richProfile();
    p.put("preferences", Map.of("roles", new ArrayList<>(profileCatalog.roles)));
    saveProfile(b, 0, p);
    for (String id : profileCatalog.roles)
      assertTrue(JSONObjectUtils.toJSONString(readProfile(b)).contains(id));
    assertFalse(profileCatalog.document.get("sources").isEmpty());
  }

  HttpResponse<String> rawProfile(Browser b, String body) throws Exception {
    return http.send(
        HttpRequest.newBuilder(URI.create("http://127.0.0.1:" + port + "/api/profile"))
            .header("Cookie", "__Host-naukri247_session=" + b.session)
            .header("Origin", "https://naukri247.test")
            .header("X-CSRF-Token", b.csrf)
            .header("Content-Type", "application/json")
            .PUT(HttpRequest.BodyPublishers.ofString(body))
            .build(),
        HttpResponse.BodyHandlers.ofString());
  }

  @Test
  void profileLargePayloadStrictBoundsMalformedAndInvalidDataRollBack() throws Exception {
    var b = new Browser();
    b.signup("profile-bounds", "bounds@example.test");
    var p = richProfile();
    p.put("summary", "Synthetic description ".repeat(200));
    p.put(
        "projects",
        List.of(
            Map.of(
                "title",
                "Large project",
                "oneLiner",
                "A real larger manual profile",
                "bullets",
                Collections.nCopies(20, "Synthetic bullet ".repeat(40)))));
    String body = JSONObjectUtils.toJSONString(Map.of("version", 0, "profile", p));
    assertTrue(body.length() > 8192);
    var saved = saveProfile(b, 0, p);
    var before = readProfile(b);
    assertEquals(413, rawProfile(b, " ".repeat(Profiles.LIMIT + 1)).statusCode());
    for (String raw :
        List.of(
            "{",
            "{}{}",
            "[]",
            "{\"version\":1,\"version\":2,\"profile\":{}}",
            "{\"version\":1,\"profile\":null}")) assertEquals(400, rawProfile(b, raw).statusCode());
    for (var bad :
        List.<Map<String, Object>>of(
            Map.of("ownerId", 2),
            Map.of("computed", Map.of("complete", true)),
            Map.of("basics", Map.of("userId", 2)),
            Map.of("basics", Map.of("links", List.of(Map.of("url", "javascript:alert(1)")))),
            Map.of("preferences", Map.of("roles", List.of("fake-role"))),
            Map.of("experienceOverride", -1),
            Map.of("availability", Map.of("noticeDays", 1.5)),
            Map.of("experience", List.of(Map.of("start", "2025-12", "end", "2025-01"))),
            Map.of(
                "experience",
                List.of(Map.of("start", "2025-01", "end", "2025-02", "ongoing", true))),
            Map.of("projects", Collections.nCopies(41, Map.of())),
            Map.of("summary", "x".repeat(5001)),
            Map.of("skills", List.of(Map.of("name", "Unlisted", "custom", false))))) {
      assertEquals(
          400, b.call("PUT", "/api/profile", Map.of("version", 1, "profile", bad)).statusCode());
      assertEquals(profile(before), profile(readProfile(b)));
    }
    assertEquals(
        400,
        b.call("PUT", "/api/profile", Map.of("version", 1, "profile", p, "userId", 99))
            .statusCode());
    assertEquals(1, db.queryForObject("SELECT version FROM app.profiles", Integer.class));
  }

  @Test
  void profileStaleVersionsAndConcurrentFirstSaveNeverLoseUpdates() throws Exception {
    var b = new Browser();
    b.signup("profile-race", "race-profile@example.test");
    var other = new Browser();
    other.session = b.session;
    other.csrf = b.csrf;
    var one =
        CompletableFuture.supplyAsync(
            () ->
                b.call(
                    "PUT",
                    "/api/profile",
                    Map.of("version", 0, "profile", Map.of("summary", "One"))));
    var two =
        CompletableFuture.supplyAsync(
            () ->
                other.call(
                    "PUT",
                    "/api/profile",
                    Map.of("version", 0, "profile", Map.of("summary", "Two"))));
    var statuses = List.of(one.get().statusCode(), two.get().statusCode());
    assertTrue(statuses.contains(200));
    assertTrue(statuses.contains(409));
    assertEquals(
        409,
        b.call("PUT", "/api/profile", Map.of("version", 0, "profile", richProfile())).statusCode());
    assertEquals(1, db.queryForObject("SELECT version FROM app.profiles", Integer.class));
  }

  @Test
  void profileOwnershipCurrentSessionsOriginAndRestrictedFlowsFailClosed() {
    var one = new Browser();
    one.signup("profile-owner", "owner-profile@example.test");
    saveProfile(one, 0, richProfile());
    var two = new Browser();
    two.signup("profile-other", "other-profile@example.test");
    assertEquals(0, ((Number) readProfile(two).get("version")).intValue());
    saveProfile(two, 0, Map.of("summary", "Other user only"));
    assertEquals("Other user only", profile(readProfile(two)).get("summary"));
    assertNotEquals(profile(readProfile(one)), profile(readProfile(two)));
    assertEquals(404, one.call("GET", "/api/profile/2", null).statusCode());
    assertEquals(
        403,
        one.call(
                "PUT",
                "/api/profile",
                Map.of("version", 1, "profile", richProfile()),
                "https://evil.test",
                one.csrf,
                Map.of())
            .statusCode());
    assertEquals(
        403,
        one.call("PUT", "/api/profile", Map.of(), "https://naukri247.test", "wrong", Map.of())
            .statusCode());
    var pending = new Browser();
    pending.verified("profile-pending", "pending-profile@example.test");
    assertEquals(401, pending.call("GET", "/api/profile", null).statusCode());
    assertEquals(401, pending.call("GET", "/api/profile/catalog", null).statusCode());
    assertEquals(
        401,
        pending
            .call("PUT", "/api/profile", Map.of("version", 0, "profile", Map.of()))
            .statusCode());
    for (String status : List.of("locked", "deleting")) {
      db.update("UPDATE app.users SET status=? WHERE username='profile-owner'", status);
      assertEquals(403, one.call("GET", "/api/profile", null).statusCode());
      assertEquals(
          403,
          one.call("PUT", "/api/profile", Map.of("version", 1, "profile", richProfile()))
              .statusCode());
    }
    db.update("UPDATE app.users SET status='active' WHERE username='profile-owner'");
    db.update(
        "UPDATE app.sessions SET expires_at=? WHERE token_hash=?",
        a.now(),
        Crypto.hash(one.session));
    assertEquals(401, one.call("GET", "/api/profile", null).statusCode());
    assertEquals(
        401,
        one.call("PUT", "/api/profile", Map.of("version", 1, "profile", Map.of())).statusCode());
    two.post("/api/auth/signout", Map.of());
    assertEquals(401, two.call("GET", "/api/profile", null).statusCode());
  }

  @Test
  void profileDatabaseFailureRollsBackDocumentVersionAndSessionRenewal() {
    var b = new Browser();
    b.signup("profile-rollback", "rollback-profile@example.test");
    saveProfile(b, 0, richProfile());
    var before = readProfile(b);
    var expiry =
        db.queryForObject(
            "SELECT expires_at FROM app.sessions WHERE token_hash=?",
            java.sql.Timestamp.class,
            Crypto.hash(b.session));
    db.execute(
        "ALTER TABLE app.profiles ADD CONSTRAINT ci_profile_failure CHECK (document->>'summary' IS"
            + " DISTINCT FROM 'synthetic failure')");
    try {
      clock.advance(Duration.ofMinutes(1));
      assertEquals(
          503,
          b.call(
                  "PUT",
                  "/api/profile",
                  Map.of("version", 1, "profile", Map.of("summary", "synthetic failure")))
              .statusCode());
      assertEquals(
          expiry,
          db.queryForObject(
              "SELECT expires_at FROM app.sessions WHERE token_hash=?",
              java.sql.Timestamp.class,
              Crypto.hash(b.session)));
      var after = readProfile(b);
      assertEquals(before.get("version"), after.get("version"));
      assertEquals(profile(before), profile(after));
    } finally {
      db.execute("ALTER TABLE app.profiles DROP CONSTRAINT ci_profile_failure");
    }
  }

  @Test
  void profileStoredJsonbBudgetIsCheckedBeforeConstraintFailure() throws Exception {
    var b = new Browser();
    b.signup("profile-storage", "storage-profile@example.test");
    var before = saveProfile(b, 0, richProfile());
    var p = new HashMap<String, Object>();
    p.put("summary", "");
    p.put(
        "projects",
        Collections.nCopies(
            40,
            Map.of(
                "title",
                "t".repeat(160),
                "role",
                "r".repeat(160),
                "oneLiner",
                "d".repeat(80),
                "bullets",
                Collections.nCopies(6, "b".repeat(1000)))));
    var normalized = profiles.validate(Profiles.JSON.readTree(JSONObjectUtils.toJSONString(p)));
    int padding = Profiles.LIMIT - 100 - Profiles.JSON.writeValueAsBytes(normalized).length;
    assertTrue(padding > 0 && padding <= 5000);
    normalized.put("summary", "s".repeat(padding));
    String body = Profiles.JSON.writeValueAsString(Map.of("version", 1, "profile", normalized));
    assertTrue(body.length() <= Profiles.LIMIT);
    assertTrue(
        db.queryForObject(
                "SELECT octet_length(?::jsonb::text)",
                Integer.class,
                Profiles.JSON.writeValueAsString(normalized))
            > Profiles.LIMIT);
    assertEquals(413, rawProfile(b, body).statusCode());
    var after = readProfile(b);
    assertEquals(before.get("version"), after.get("version"));
    assertEquals(profile(before), profile(after));
  }

  @Test
  void resumeAdmissionIsDurablePerUserAndStorageDefaultsToNone() {
    var one = new Browser();
    one.signup("resume-owner", "resume-owner@example.test");
    assertEquals(false, resumes.list(one.session).get("storageEnabled"));
    for (int i = 0; i < 10; i++) resumes.admit(one.session);
    var limit = assertThrows(ApiError.class, () -> resumes.admit(one.session));
    assertEquals(429, limit.status);
    assertEquals("resume_rate_limited", limit.code);
    assertTrue(limit.retryAfter > 0);
    assertEquals(0, db.queryForObject("SELECT count(*) FROM app.resume_uploads", Integer.class));
    var other = new Browser();
    other.signup("resume-other", "resume-other@example.test");
    resumes.admit(other.session);
    clock.advance(Duration.ofHours(1));
    resumes.admit(one.session);
    assertEquals(
        1,
        db.queryForObject(
            "SELECT attempts FROM app.resume_limits WHERE user_id=(SELECT id FROM app.users WHERE"
                + " username='resume-owner')",
            Integer.class));
  }

  @Test
  void resumeCopiesRequireSavedVersionAndOwnershipWithRealS3Adapter() throws Exception {
    var one = new Browser();
    one.signup("copy-owner", "copy-owner@example.test");
    var two = new Browser();
    two.signup("copy-other", "copy-other@example.test");
    try (var fake = new FakeResumeS3();
        var store = (ResumeStorageConfig.S3) fake.storage()) {
      var service = new Resumes(a, profiles, store);
      long owner = service.admit(one.session);
      byte[] bytes = ResumeFixtures.pdf("Synthetic", 1, false);
      assertEquals(
          "profile_conflict",
          assertThrows(
                  ApiError.class,
                  () -> service.keep(one.session, owner, 1, bytes, "application/pdf"))
              .code);
      assertTrue(fake.objects.isEmpty());
      one.call(
          "PUT",
          "/api/profile",
          Map.of("version", 0, "profile", Map.of("summary", "Synthetic saved")));
      var kept = service.keep(one.session, owner, 1, bytes, "application/pdf");
      var id = UUID.fromString((String) kept.get("copyId"));
      assertEquals(1, fake.objects.size());
      assertEquals(1, ((List<?>) service.list(one.session).get("copies")).size());
      assertTrue(((List<?>) service.list(two.session).get("copies")).isEmpty());
      assertEquals(
          "resume_not_found",
          assertThrows(ApiError.class, () -> service.delete(two.session, id)).code);
      assertEquals(1, fake.objects.size());
      service.delete(one.session, id);
      assertTrue(fake.objects.isEmpty());
      assertEquals(
          "resume_not_found",
          assertThrows(ApiError.class, () -> service.delete(one.session, id)).code);
      assertEquals("Synthetic saved", profile(readProfile(one)).get("summary"));
      assertEquals(
          "resume_storage_disabled",
          assertThrows(
                  ApiError.class,
                  () -> resumes.keep(one.session, owner, 1, bytes, "application/pdf"))
              .code);
      for (int i = 0; i < 5; i++) service.keep(one.session, owner, 1, bytes, "application/pdf");
      assertEquals(
          "resume_copy_limit",
          assertThrows(
                  ApiError.class,
                  () -> service.keep(one.session, owner, 1, bytes, "application/pdf"))
              .code);
    }
  }

  HttpResponse<String> binary(
      Browser b, String path, byte[] bytes, String origin, String csrf, String type)
      throws Exception {
    var req =
        HttpRequest.newBuilder(URI.create("http://127.0.0.1:" + port + path))
            .timeout(Duration.ofSeconds(15))
            .header("Content-Type", type);
    if (b.session != null) req.header("Cookie", "__Host-naukri247_session=" + b.session);
    else if (b.preauth != null) req.header("Cookie", "__Host-naukri247_preauth=" + b.preauth);
    if (origin != null) req.header("Origin", origin);
    if (csrf != null) req.header("X-CSRF-Token", csrf);
    return http.send(
        req.POST(HttpRequest.BodyPublishers.ofByteArray(bytes)).build(),
        HttpResponse.BodyHandlers.ofString());
  }

  HttpResponse<String> upload(Browser b, byte[] bytes) throws Exception {
    return binary(
        b,
        "/api/profile/resume",
        bytes,
        "https://naukri247.test",
        b.csrf,
        "application/octet-stream");
  }

  @Test
  void accurateResumeDraftsRoundTripThroughTheExistingProfileSchema() throws Exception {
    var b = new Browser();
    b.signup("accuracy-fixture", "accuracy-fixture@example.test");
    int version = 0;
    for (byte[] bytes :
        new byte[][] {ResumeAccuracyFixtures.linkedPdf(), ResumeAccuracyFixtures.linkedDocx()}) {
      var response = upload(b, bytes);
      assertEquals(200, response.statusCode());
      assertTrue(response.headers().firstValue("Cache-Control").orElse("").contains("no-store"));
      assertFalse(response.body().contains("résumé"));
      assertEquals(
          version,
          db.queryForObject("SELECT coalesce(max(version),0) FROM app.profiles", Integer.class));
      var parsed = b.json(response);
      var save =
          b.call(
              "PUT", "/api/profile", Map.of("version", version, "profile", parsed.get("profile")));
      assertEquals(200, save.statusCode(), save.body());
      version++;
      var saved = profile(readProfile(b));
      assertEquals(2, ((List<?>) saved.get("education")).size());
      assertEquals(
          "9.52", ((Map<?, ?>) ((List<?>) saved.get("education")).getFirst()).get("grade"));
      assertTrue(saved.toString().contains("https://github.com/fake-river/beacon"));
      assertTrue(saved.toString().contains("Software Engineer"));
      assertEquals(0, db.queryForObject("SELECT count(*) FROM app.resume_uploads", Integer.class));
    }
  }

  @Test
  void binaryResumeRouteParsesOnlyDraftsAndCoversEveryFileErrorAndRateLimit() throws Exception {
    var b = new Browser();
    b.signup("upload-files", "upload-files@example.test");
    var pdf = upload(b, ResumeFixtures.pdf(ResumeRulesTest.SYNTHETIC, 1, false));
    assertEquals(200, pdf.statusCode());
    assertTrue(pdf.headers().firstValue("Cache-Control").orElse("").contains("no-store"));
    assertTrue(pdf.body().contains("Synthetic Candidate"));
    assertEquals(0, db.queryForObject("SELECT count(*) FROM app.profiles", Integer.class));
    assertEquals(0, db.queryForObject("SELECT count(*) FROM app.resume_uploads", Integer.class));
    var docx = upload(b, ResumeFixtures.docx(ResumeRulesTest.SYNTHETIC));
    assertEquals(200, docx.statusCode());
    var parsed = b.json(docx);
    var save =
        b.call("PUT", "/api/profile", Map.of("version", 0, "profile", parsed.get("profile")));
    assertEquals(200, save.statusCode());
    assertEquals(1, db.queryForObject("SELECT version FROM app.profiles", Integer.class));
    var bodies =
        List.of(
            "not a pdf".getBytes(),
            ResumeFixtures.zip("word/vbaProject.bin", "synthetic"),
            ResumeFixtures.pdf("Synthetic", 1, true),
            ResumeFixtures.pdf("", 1, false),
            "%PDF-1.7\ninvalid".getBytes(),
            ResumeFixtures.pdf("Synthetic", 21, false),
            ResumeFixtures.zip("word/document.xml", "X".repeat(9000000)),
            new byte[2097153]);
    var expected =
        List.of(
            "resume_wrong_type",
            "resume_wrong_type",
            "resume_password",
            "resume_scanned",
            "resume_invalid",
            "resume_limit",
            "resume_limit",
            "resume_too_large");
    for (int i = 0; i < bodies.size(); i++) {
      var r = upload(b, bodies.get(i));
      assertEquals(expected.get(i), b.json(r).get("code"), "fixture " + i);
    }
    var limited = upload(b, new byte[0]);
    assertEquals(429, limited.statusCode());
    assertEquals("resume_rate_limited", b.json(limited).get("code"));
    assertTrue(Long.parseLong(limited.headers().firstValue("Retry-After").orElse("0")) > 0);
    assertEquals(1, db.queryForObject("SELECT version FROM app.profiles", Integer.class));
  }

  @Test
  void binaryUploadRequiresFullSessionExactOriginAndBoundCsrfAndNoOtherBinaryRoutes()
      throws Exception {
    var b = new Browser();
    b.signup("upload-security", "upload-security@example.test");
    byte[] bytes = ResumeFixtures.pdf("Synthetic", 1, false);
    for (String origin : List.of("https://evil.test", "https://naukri247.test.evil", "null"))
      assertEquals(
          403,
          binary(b, "/api/profile/resume", bytes, origin, b.csrf, "application/octet-stream")
              .statusCode());
    assertEquals(
        403,
        binary(b, "/api/profile/resume", bytes, null, b.csrf, "application/octet-stream")
            .statusCode());
    assertEquals(
        403,
        binary(
                b,
                "/api/profile/resume",
                bytes,
                "https://naukri247.test",
                "wrong",
                "application/octet-stream")
            .statusCode());
    assertEquals(
        415,
        binary(
                b,
                "/api/auth/signout",
                bytes,
                "https://naukri247.test",
                b.csrf,
                "application/octet-stream")
            .statusCode());
    assertEquals(
        415,
        binary(
                b,
                "/api/profile/resume",
                bytes,
                "https://naukri247.test",
                b.csrf,
                "application/json")
            .statusCode());
    assertEquals(
        400,
        binary(
                b,
                "/api/profile/resume?userId=1",
                bytes,
                "https://naukri247.test",
                b.csrf,
                "application/octet-stream")
            .statusCode());
    assertEquals(0, db.queryForObject("SELECT count(*) FROM app.resume_limits", Integer.class));
    var pending = new Browser();
    pending.verified("upload-pending", "upload-pending@example.test");
    assertEquals(401, upload(pending, bytes).statusCode());
    assertEquals(403, upload(new Browser(), bytes).statusCode());
    db.update("UPDATE app.users SET status='locked' WHERE username='upload-security'");
    assertEquals(403, upload(b, bytes).statusCode());
    db.update("UPDATE app.users SET status='active' WHERE username='upload-security'");
    db.update("DELETE FROM app.sessions WHERE token_hash=?", Crypto.hash(b.session));
    assertEquals(401, upload(b, bytes).statusCode());
  }

  @Test
  void noStorageCannotRetainFileEvenAfterSavedProfileAndUploadsRecheckSession() throws Exception {
    var b = new Browser();
    b.signup("upload-none", "upload-none@example.test");
    b.call("PUT", "/api/profile", Map.of("version", 0, "profile", Map.of("summary", "Synthetic")));
    var r =
        binary(
            b,
            "/api/profile/resume?saveVersion=1",
            ResumeFixtures.pdf("Synthetic", 1, false),
            "https://naukri247.test",
            b.csrf,
            "application/octet-stream");
    assertEquals(409, r.statusCode());
    assertEquals("resume_storage_disabled", b.json(r).get("code"));
    assertEquals(0, db.queryForObject("SELECT count(*) FROM app.resume_uploads", Integer.class));
    assertFalse(b.call("GET", "/api/profile/resume", null).body().contains("object_key"));
  }

  @Test
  void stalledBinaryBodyTimesOutAndDoesNotAdmitAnotherParse() throws Exception {
    var b = new Browser();
    b.signup("upload-slow", "upload-slow@example.test");
    try (var socket = new java.net.Socket("127.0.0.1", port)) {
      socket.setSoTimeout(10000);
      String headers =
          "POST /api/profile/resume HTTP/1.1\r\n"
              + "Host: 127.0.0.1\r\n"
              + "Origin: https://naukri247.test\r\n"
              + "Cookie: __Host-naukri247_session="
              + b.session
              + "\r\nX-CSRF-Token: "
              + b.csrf
              + "\r\n"
              + "Content-Type: application/octet-stream\r\n"
              + "Content-Length: 100000\r\n"
              + "Connection: close\r\n\r\n"
              + "%PDF-";
      socket.getOutputStream().write(headers.getBytes(java.nio.charset.StandardCharsets.US_ASCII));
      socket.getOutputStream().flush();
      long until = System.nanoTime() + TimeUnit.SECONDS.toNanos(2);
      while (db.queryForObject("SELECT count(*) FROM app.resume_limits", Integer.class) == 0
          && System.nanoTime() < until) Thread.onSpinWait();
      var other = upload(b, ResumeFixtures.pdf("Synthetic", 1, false));
      assertEquals(503, other.statusCode());
      assertEquals("resume_busy", b.json(other).get("code"));
      assertEquals(200, b.call("GET", "/api/profile", null).statusCode());
      socket.getInputStream().readAllBytes();
    }
    assertEquals(200, upload(b, ResumeFixtures.pdf("Synthetic", 1, false)).statusCode());
  }

  @Test
  void ambiguousStorageFailureRetainsOwnedDeletionHandleAndNeverRollsBackSavedProfile()
      throws Exception {
    var b = new Browser();
    b.signup("copy-outage", "copy-outage@example.test");
    b.call(
        "PUT",
        "/api/profile",
        Map.of("version", 0, "profile", Map.of("summary", "Saved before storage")));
    try (var fake = new FakeResumeS3();
        var store = (ResumeStorageConfig.S3) fake.storage()) {
      var service = new Resumes(a, profiles, store);
      var owner = service.admit(b.session);
      fake.failPut = true;
      assertEquals(
          "resume_storage_unavailable",
          assertThrows(
                  ApiError.class,
                  () -> service.keep(b.session, owner, 1, new byte[] {1}, "application/pdf"))
              .code);
      var rows = db.queryForList("SELECT id FROM app.resume_uploads");
      assertEquals(1, rows.size());
      var id = (UUID) rows.getFirst().get("id");
      assertEquals(
          "resume_storage_unavailable",
          assertThrows(ApiError.class, () -> resumes.delete(b.session, id)).code);
      assertEquals(1, db.queryForObject("SELECT count(*) FROM app.resume_uploads", Integer.class));
      fake.failPut = false;
      service.delete(b.session, id);
      assertEquals(0, db.queryForObject("SELECT count(*) FROM app.resume_uploads", Integer.class));
      assertEquals("Saved before storage", profile(readProfile(b)).get("summary"));
    }
  }

  @Test
  void concurrentCopyDeletionCannotOrphanAnInflightPut() throws Exception {
    var b = new Browser();
    b.signup("copy-race", "copy-race@example.test");
    b.call("PUT", "/api/profile", Map.of("version", 0, "profile", Map.of()));
    try (var fake = new FakeResumeS3();
        var store = (ResumeStorageConfig.S3) fake.storage();
        var pool = Executors.newFixedThreadPool(2)) {
      var service = new Resumes(a, profiles, store);
      long owner = service.admit(b.session);
      fake.putStarted = new CountDownLatch(1);
      fake.continuePut = new CountDownLatch(1);
      try {
        var put =
            pool.submit(() -> service.keep(b.session, owner, 1, new byte[] {1}, "application/pdf"));
        assertTrue(fake.putStarted.await(2, TimeUnit.SECONDS));
        var id = db.queryForObject("SELECT id FROM app.resume_uploads", UUID.class);
        var delete = pool.submit(() -> service.delete(b.session, id));
        assertThrows(TimeoutException.class, () -> delete.get(100, TimeUnit.MILLISECONDS));
        fake.continuePut.countDown();
        put.get(5, TimeUnit.SECONDS);
        delete.get(5, TimeUnit.SECONDS);
        assertTrue(fake.objects.isEmpty());
        assertEquals(
            0, db.queryForObject("SELECT count(*) FROM app.resume_uploads", Integer.class));
      } finally {
        fake.continuePut.countDown();
      }
    }
  }
}
