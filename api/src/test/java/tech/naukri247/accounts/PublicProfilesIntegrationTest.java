package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.net.URI;
import java.net.http.*;
import java.sql.Timestamp;
import java.time.*;
import java.util.*;
import org.junit.jupiter.api.*;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.beans.factory.annotation.Qualifier;
import org.springframework.boot.test.web.server.LocalServerPort;
import org.springframework.core.env.ConfigurableEnvironment;
import org.springframework.core.env.MapPropertySource;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.web.bind.annotation.RequestMethod;
import org.springframework.web.servlet.mvc.method.annotation.RequestMappingHandlerMapping;
import tools.jackson.databind.JsonNode;

class PublicProfilesIntegrationTest extends JobsIntegrationSupport {
  private static final String ORIGIN = "https://naukri247.test";
  private static final String SWITCH = "NAUKRI247_PUBLIC_PROFILES";
  private static final String PASSWORD = "River lanterns in November 2026";
  private static final String COMPANY = "Synthetic Public Profile Co";
  private static final long JOB_BASE = 160000;
  private static final List<String> STRONG =
      List.of("Required0", "Required1", "Required2", "Unmatched0", "Unmatched1");

  static final FakeResumeS3 s3 = new FakeResumeS3();
  static ResumeStorage s3Storage;

  @BeforeAll
  static void startStorage() {
    s3Storage = s3.storage();
  }

  @AfterAll
  static void stopStorage() {
    resumeStorageDelegate = null;
    if (s3Storage instanceof AutoCloseable closeable) {
      try {
        closeable.close();
      } catch (Exception ignored) {
      }
    }
    s3.close();
  }

  record SentMail(String to, String subject, String html, String text, String idempotencyKey) {}

  static final List<SentMail> SENT_MAILS = Collections.synchronizedList(new ArrayList<>());
  static volatile RuntimeException NEXT_MAIL_ERROR = null;
  static volatile Runnable BEFORE_MAIL_SEND = null;
  static final EmailSender RECORDING_SENDER =
      new EmailSender() {
        @Override
        public void send(String email, String code) {
          SENT_MAILS.add(new SentMail(email, "code", "", code, null));
          EmailDeliveryLog.observe("accepted", null);
        }

        @Override
        public void sendMail(String email, Mail mail) {
          sendMail(email, mail, null);
        }

        @Override
        public void sendMail(String email, Mail mail, String idempotencyKey) {
          Runnable hook = BEFORE_MAIL_SEND;
          if (hook != null) hook.run();
          RuntimeException err = NEXT_MAIL_ERROR;
          if (err != null) {
            EmailDeliveryLog.observe("failed", null);
            throw err;
          }
          SENT_MAILS.add(
              new SentMail(email, mail.subject(), mail.html(), mail.text(), idempotencyKey));
          EmailDeliveryLog.observe("accepted", null);
        }
      };

  @LocalServerPort int port;
  @Autowired Accounts accounts;
  @Autowired AccountSettings accountSettings;
  @Autowired AccountStepUp stepUp;
  @Autowired JdbcTemplate db;
  @Autowired ConfigurableEnvironment environment;
  @Autowired AlertEntitlement entitlement;
  @Autowired AlertPublisher publisher;
  @Autowired AlertPublisherIntegrationTest.FakeDigestSender digestSender;
  @Autowired EmailAlerts emailAlerts;
  @Autowired Profiles profiles;
  @Autowired SearchPreferences searches;
  @Autowired MatchingJobsRead read;
  @Autowired Matching matching;
  @Autowired JudgeSweep judgeSweep;
  @Autowired PrivacyMailCampaign privacyMail;
  @Autowired Settings settings;

  @Autowired
  @Qualifier("requestMappingHandlerMapping")
  RequestMappingHandlerMapping mappings;

  final Map<String, Object> overrides = new HashMap<>();
  final HttpClient http =
      HttpClient.newBuilder().followRedirects(HttpClient.Redirect.NEVER).build();

  @BeforeEach
  void reset() {
    if (environment.getPropertySources().get("public-profiles-test") == null) {
      environment
          .getPropertySources()
          .addFirst(new MapPropertySource("public-profiles-test", overrides));
    }
    overrides.clear();
    System.clearProperty(OwnerId.PROPERTY);
    System.clearProperty(SWITCH);
    alertEntitlementRule = id -> true;
    resumeStorageDelegate = s3Storage;
    mailDelegate = RECORDING_SENDER;
    SENT_MAILS.clear();
    NEXT_MAIL_ERROR = null;
    BEFORE_MAIL_SEND = null;
    s3.objects.clear();
    s3.failPut = false;
    s3.failDelete = false;
    digestSender.messages.clear();
    digestSender.next = AlertEmailSender.Outcome.ACCEPTED;
    digestSender.delay = null;
    clock.instant = Instant.parse("2027-01-16T06:00:00Z"); // 11:30 IST
    db.update(
        "UPDATE app.email_alert_budget SET utc_day='-infinity', attempts=0, privacy_attempts=0,"
            + " next_attempt_at='-infinity'");
    db.update(
        "UPDATE app.privacy_mail_campaign SET state='idle', started_at=NULL, stopped_at=NULL,"
            + " updated_at='-infinity', paused_until='-infinity', privacy_version=NULL,"
            + " terms_version=NULL WHERE singleton");
  }

  @AfterEach
  void cleanup() throws Exception {
    cleanUsers();
    crawlerSql("DELETE FROM jobs.jobs WHERE id BETWEEN 160000 AND 160199");
    crawlerSql(
        "DELETE FROM jobs.boards WHERE company_id IN (SELECT id FROM jobs.companies WHERE"
            + " domain='syntheticpublicprofile.example')");
    crawlerSql("DELETE FROM jobs.companies WHERE domain='syntheticpublicprofile.example'");
    overrides.clear();
    environment.getPropertySources().remove("public-profiles-test");
    System.clearProperty(OwnerId.PROPERTY);
    System.clearProperty(SWITCH);
    mailDelegate = null;
    resumeStorageDelegate = null;
    alertEntitlementRule = null;
    NEXT_MAIL_ERROR = null;
    BEFORE_MAIL_SEND = null;
    db.update(
        "UPDATE app.email_alert_budget SET utc_day='-infinity', attempts=0, privacy_attempts=0,"
            + " next_attempt_at='-infinity'");
    db.update(
        "UPDATE app.privacy_mail_campaign SET state='idle', started_at=NULL, stopped_at=NULL,"
            + " updated_at='-infinity', paused_until='-infinity', privacy_version=NULL,"
            + " terms_version=NULL WHERE singleton");
    clock.reset();
  }

  private void cleanUsers() {
    String ids =
        "SELECT id FROM app.users WHERE username LIKE 'pp-%' OR email LIKE 'pp-%@example.test'";
    db.update("DELETE FROM jobs.admin_sessions WHERE account_id IN (" + ids + ")");
    db.update("DELETE FROM jobs.admin_grants WHERE account_id IN (" + ids + ")");
    db.update("DELETE FROM jobs.admin_suspensions WHERE account_id IN (" + ids + ")");
    db.update("DELETE FROM app.sessions WHERE user_id IN (" + ids + ")");
    db.update("DELETE FROM app.security_log WHERE user_id IN (" + ids + ")");
    db.update("DELETE FROM app.auth_flows WHERE email LIKE 'pp-%@example.test'");
    db.update("DELETE FROM app.email_codes WHERE email LIKE 'pp-%@example.test'");
    db.update("DELETE FROM app.code_requests WHERE email LIKE 'pp-%@example.test'");
    db.update("DELETE FROM app.users WHERE username LIKE 'pp-%' OR email LIKE 'pp-%@example.test'");
  }

  private void switchOn() {
    overrides.put(SWITCH, "on");
    refreshProps();
  }

  private void switchOff() {
    overrides.remove(SWITCH);
    refreshProps();
  }

  private void owner(long id) {
    overrides.put(OwnerId.PROPERTY, Long.toString(id));
    refreshProps();
  }

  private void refreshProps() {
    environment.getPropertySources().remove("public-profiles-test");
    environment
        .getPropertySources()
        .addFirst(new MapPropertySource("public-profiles-test", overrides));
  }

  private record Person(long id, String email, String username, String token) {}

  private Person createUser(String slug, boolean acceptCurrent, boolean saveProfile) {
    String username = ("pp-" + slug).toLowerCase(Locale.ROOT);
    String email = username + "@example.test";
    long id =
        db.queryForObject(
            """
            INSERT INTO app.users(
              email, email_verified_at, username, full_name, created_at, last_login_at,
              profile_prompt_ack_at, status)
            VALUES (?,?,?,?,?,?,?,'active') RETURNING id
            """,
            Long.class,
            email,
            accounts.now(),
            username,
            "Person " + slug,
            accounts.now(),
            accounts.now(),
            accounts.now());
    if (acceptCurrent) {
      ConsentFixture.accepted(accounts, id);
      if (PublicProfiles.enabled(environment)) {
        db.update(
            "INSERT INTO"
                + " app.account_consent(user_id,terms_version,privacy_version,accepted_at,method)"
                + " VALUES (?,?,?,?,'password') ON CONFLICT DO NOTHING",
            id,
            Consent.PUBLIC_PROFILES_TERMS,
            Consent.PUBLIC_PROFILES_PRIVACY,
            accounts.now());
        db.update(
            "INSERT INTO"
                + " app.account_privacy_consent(user_id,terms_version,privacy_version,accepted_at,method)"
                + " VALUES (?,?,?,?,'password') ON CONFLICT DO NOTHING",
            id,
            Consent.PUBLIC_PROFILES_TERMS,
            Consent.PUBLIC_PROFILES_PRIVACY,
            accounts.now());
      }
    }
    if (saveProfile) {
      db.update(
          "INSERT INTO app.profiles(user_id, version, document, updated_at) VALUES"
              + " (?,?,?::jsonb,?)",
          id,
          1,
          richProfileJson(username, email),
          accounts.now());
    }
    String token = accounts.transaction(() -> accounts.issueSession(id)).token();
    return new Person(id, email, username, token);
  }

  private void acceptOnly20261225(long id) {
    db.update(
        "INSERT INTO app.account_consent(user_id,terms_version,privacy_version,accepted_at,method)"
            + " VALUES (?,?,?,?,'password') ON CONFLICT DO NOTHING",
        id,
        LocalDate.parse("2026-12-13"),
        LocalDate.parse("2026-12-25"),
        accounts.now());
  }

  private static String richProfileJson(String username, String loginEmail) {
    return """
    {
      "basics": {
        "name": "Asha Rao",
        "headline": "Backend Engineer",
        "city": "Bengaluru",
        "contactEmail": "public-contact@example.test",
        "phone": "+91 98765 43210",
        "links": [
          {"label": "GitHub", "url": "https://github.com/example-asha"},
          {"label": "UnsafeJS", "url": "javascript:alert(1)"},
          {"label": "UnsafeData", "url": "data:text/html,hi"},
          {"label": "UnsafeCreds", "url": "https://user:pass@example.com/x"},
          {"label": "HTTP", "url": "http://example.com/portfolio"}
        ]
      },
      "summary": "Builds Go and Java services.",
      "education": [
        {"institute": "Example Institute", "degree": "B.Tech", "branch": "CS",
         "start": "2020-08", "end": "2024-05", "expectedGraduation": false,
         "grade": "8.9", "coursework": ["DBMS", "OS"]}
      ],
      "experience": [
        {"company": "Acme Corp", "role": "Software Engineer", "type": "full_time",
         "start": "2024-06", "end": "", "ongoing": true, "location": "Bengaluru",
         "workMode": "hybrid",
         "skills": [{"name": "Java", "custom": false, "group": "languages", "level": "advanced", "years": 2}],
         "bullets": ["Built APIs."]}
      ],
      "projects": [
        {"title": "QueueLite", "oneLiner": "Small queue", "role": "Author", "teamSize": 2,
         "start": "2023-01", "end": "2023-04",
         "links": [
           {"label": "Code", "url": "https://example.com/repo"},
           {"label": "Bad", "url": "javascript:void(0)"}
         ],
         "skills": [{"name": "Go", "custom": false, "group": "languages", "level": "intermediate", "years": 1}],
         "bullets": ["Fast."]}
      ],
      "skills": [
        {"name": "Java", "custom": false, "group": "languages", "level": "advanced", "years": 2},
        {"name": "Go", "custom": false, "group": "languages", "level": "intermediate", "years": 1},
        {"name": "PostgreSQL", "custom": false, "group": "databases", "level": "intermediate", "years": 2},
        {"name": "Docker", "custom": false, "group": "cloud_devops", "level": "beginner", "years": 1},
        {"name": "Linux", "custom": false, "group": "tools", "level": "intermediate", "years": 2}
      ],
      "achievements": [
        {"title": "Hackathon Winner", "issuer": "ExampleConf", "date": "2024-03-01",
         "description": "First place", "link": "https://example.com/win"}
      ],
      "certifications": [
        {"title": "Cloud Cert", "issuer": "ExampleCloud", "date": "2024-01-01",
         "expiry": "2027-01-01", "credentialId": "CRED-1", "description": "Core",
         "link": "mailto:bad@example.test"}
      ],
      "publications": [
        {"title": "Paper One", "publisher": "Example Journal", "authors": "Asha Rao",
         "date": "2023-09-01", "description": "Notes", "link": "https://example.com/paper"}
      ],
      "availability": {"noticeDays": 30, "earliestJoining": "2027-02-01", "graduation": "2024-05-01"},
      "preferences": {
        "roles": ["backend"], "jobTypes": ["full_time"], "workModes": ["remote", "hybrid"],
        "locations": ["Bengaluru"], "relocate": true, "remoteIndia": true,
        "salaryMin": 1200000, "salaryMax": 2000000, "stipendMin": 50000,
        "companyTypes": ["product"]
      },
      "experienceOverride": 2
    }
    """;
  }

  private UUID storeResume(long userId, byte[] bytes, String mediaType, String state) {
    UUID id = UUID.randomUUID();
    String key = "resumes/" + UUID.randomUUID();
    db.update(
        "INSERT INTO"
            + " app.resume_uploads(id,user_id,object_key,media_type,size_bytes,profile_version,created_at,state)"
            + " VALUES (?,?,?,?,?,?,?,?)",
        id,
        userId,
        key,
        mediaType,
        bytes.length,
        1,
        accounts.now(),
        state);
    if ("stored".equals(state)) s3.objects.put("/synthetic-private/" + key, bytes);
    return id;
  }

  private HttpResponse<byte[]> sendBytes(
      String method,
      String path,
      String session,
      String adminCookie,
      String contentType,
      byte[] body,
      Map<String, String> extraHeaders)
      throws Exception {
    var b = HttpRequest.newBuilder(URI.create("http://127.0.0.1:" + port + path));
    if (session != null) {
      String cookie = "__Host-naukri247_session=" + session;
      if (adminCookie != null) cookie += "; " + AdminGuard.COOKIE + "=" + adminCookie;
      b.header("Cookie", cookie);
      if (Set.of("POST", "PUT", "PATCH", "DELETE").contains(method)) {
        b.header("X-CSRF-Token", accounts.csrf(session));
      }
    }
    if (Set.of("POST", "PUT", "PATCH", "DELETE").contains(method)) {
      b.header("Origin", ORIGIN);
      b.header("Content-Type", contentType == null ? "application/json" : contentType);
    }
    extraHeaders.forEach(b::header);
    var publisher =
        body == null
            ? (Set.of("POST", "PUT", "PATCH", "DELETE").contains(method)
                ? HttpRequest.BodyPublishers.ofString("{}")
                : HttpRequest.BodyPublishers.noBody())
            : HttpRequest.BodyPublishers.ofByteArray(body);
    b.method(method, publisher);
    return http.send(b.build(), HttpResponse.BodyHandlers.ofByteArray());
  }

  private HttpResponse<String> send(String method, String path, String session, String json)
      throws Exception {
    return send(method, path, session, null, json, Map.of());
  }

  private HttpResponse<String> send(
      String method,
      String path,
      String session,
      String adminCookie,
      String json,
      Map<String, String> extraHeaders)
      throws Exception {
    var res =
        sendBytes(
            method,
            path,
            session,
            adminCookie,
            "application/json",
            json == null ? null : json.getBytes(java.nio.charset.StandardCharsets.UTF_8),
            extraHeaders);
    return new StringResponse(res);
  }

  private record StringResponse(HttpResponse<byte[]> raw) implements HttpResponse<String> {
    @Override
    public int statusCode() {
      return raw.statusCode();
    }

    @Override
    public HttpRequest request() {
      return raw.request();
    }

    @Override
    public Optional<HttpResponse<String>> previousResponse() {
      return Optional.empty();
    }

    @Override
    public HttpHeaders headers() {
      return raw.headers();
    }

    @Override
    public String body() {
      return new String(raw.body(), java.nio.charset.StandardCharsets.UTF_8);
    }

    @Override
    public Optional<javax.net.ssl.SSLSession> sslSession() {
      return raw.sslSession();
    }

    @Override
    public URI uri() {
      return raw.uri();
    }

    @Override
    public HttpClient.Version version() {
      return raw.version();
    }
  }

  private static JsonNode json(HttpResponse<String> res) {
    return Profiles.JSON.readTree(res.body());
  }

  @Test
  void switchOffBehavesExactlyAsToday() throws Exception {
    switchOff();
    Person accepted = createUser("off-ok", true, true);
    Person pending = createUser("off-pending", false, true);
    acceptOnly20261225(pending.id);

    // 2026-12-25 account is NOT pending when switch is off.
    assertEquals(
        false,
        json(send("GET", "/api/auth/me", pending.token, null))
            .path("acceptanceRequired")
            .asBoolean());
    assertEquals(200, send("GET", "/api/profile", pending.token, null).statusCode());

    // Account without any consent gets legacy 403 acceptance_required.
    Person none = createUser("off-none", false, false);
    var blocked = send("GET", "/api/profile", none.token, null);
    assertEquals(403, blocked.statusCode());
    assertEquals("acceptance_required", json(blocked).path("code").asString());

    // New routes are absent (404) when switch is off.
    assertEquals(
        404, send("GET", "/api/public/profiles/" + accepted.username, null, null).statusCode());
    assertEquals(
        404,
        send("GET", "/api/public/profiles/" + accepted.username + "/resume", null, null)
            .statusCode());
    assertEquals(404, send("GET", "/api/profile/visibility", accepted.token, null).statusCode());
    assertEquals(
        404,
        send(
                "PUT",
                "/api/profile/visibility",
                accepted.token,
                "{\"version\":0,\"pagePublic\":true,\"showPhone\":false,\"showEmail\":false,\"showCity\":false,\"showLinks\":false,\"showResume\":false,\"resumeId\":null}")
            .statusCode());

    // Email alerts endpoint keeps exact legacy 4-field shape and unversioned PUT.
    Person acceptedNoProfile = createUser("off-noprofile", true, false);
    var alertsRes = send("GET", "/api/account/email-alerts", acceptedNoProfile.token, null);
    assertEquals(200, alertsRes.statusCode());
    assertEquals(
        Profiles.JSON.readTree(
            "{\"enabled\":false,\"emailVerified\":true,\"profileComplete\":false,\"deliveryEnabled\":false}"),
        json(alertsRes));
    assertEquals(
        409,
        send("PUT", "/api/account/email-alerts", acceptedNoProfile.token, "{\"enabled\":true}")
            .statusCode());
  }

  @Test
  void accepted20261225AloneIsPendingAndNotPublic() throws Exception {
    switchOn();
    Person old = createUser("old-privacy", false, true);
    acceptOnly20261225(old.id);
    assertEquals(
        true,
        json(send("GET", "/api/auth/me", old.token, null)).path("acceptanceRequired").asBoolean());
    var profileRes = send("GET", "/api/profile", old.token, null);
    assertEquals(403, profileRes.statusCode());
    assertEquals("consent_required", json(profileRes).path("code").asString());
    assertEquals(404, send("GET", "/api/public/profiles/" + old.username, null, null).statusCode());

    // Terms-only bump or privacy-only bump must still be pending.
    Person termsOnly = createUser("terms-only", false, true);
    db.update(
        "INSERT INTO app.account_consent(user_id,terms_version,privacy_version,accepted_at,method)"
            + " VALUES (?,?,?,?,'password')",
        termsOnly.id,
        Consent.PUBLIC_PROFILES_TERMS,
        LocalDate.parse("2026-12-25"),
        accounts.now());
    assertTrue(Consent.pending(accounts, termsOnly.id));

    Person privacyOnly = createUser("privacy-only", false, true);
    db.update(
        "INSERT INTO app.account_consent(user_id,terms_version,privacy_version,accepted_at,method)"
            + " VALUES (?,?,?,?,'password')",
        privacyOnly.id,
        LocalDate.parse("2026-12-13"),
        Consent.PUBLIC_PROFILES_PRIVACY,
        accounts.now());
    assertTrue(Consent.pending(accounts, privacyOnly.id));
  }

  @Test
  void sameTermsWithNewPrivacyVersionRecordsAppendOnlyWithoutChangingOldRow() throws Exception {
    switchOn();
    Person p = createUser("same-terms", false, true);
    LocalDate sameTerms = LocalDate.parse("2026-12-13");
    Instant firstAt = Instant.parse("2026-12-25T10:00:00Z");
    db.update(
        "INSERT INTO app.account_consent(user_id,terms_version,privacy_version,accepted_at,method)"
            + " VALUES (?,?,?,?,'password')",
        p.id,
        sameTerms,
        LocalDate.parse("2026-12-25"),
        Timestamp.from(firstAt));

    clock.instant = Instant.parse("2027-01-16T08:00:00Z");
    Consent.reaccept(accounts, p.token, sameTerms, LocalDate.parse("2027-02-01"));
    clock.advance(Duration.ofMinutes(5));
    Consent.reaccept(accounts, p.token, sameTerms, LocalDate.parse("2027-02-01"));

    // Old row in app.account_consent is untouched.
    var oldRow =
        db.queryForMap(
            "SELECT privacy_version, accepted_at, method FROM app.account_consent WHERE user_id=?"
                + " AND terms_version=?",
            p.id,
            sameTerms);
    assertEquals("2026-12-25", oldRow.get("privacy_version").toString());
    assertEquals(Timestamp.from(firstAt), oldRow.get("accepted_at"));
    assertEquals("password", oldRow.get("method"));

    // New privacy row recorded once with original time and method.
    var newRow =
        db.queryForMap(
            "SELECT terms_version, privacy_version, accepted_at, method FROM"
                + " app.account_privacy_consent WHERE user_id=? AND terms_version=? AND"
                + " privacy_version=?",
            p.id,
            sameTerms,
            LocalDate.parse("2027-02-01"));
    assertEquals(Timestamp.from(Instant.parse("2027-01-16T08:00:00Z")), newRow.get("accepted_at"));
    assertEquals("reaccept", newRow.get("method"));
    assertFalse(Consent.pending(accounts, p.id, sameTerms, LocalDate.parse("2027-02-01")));

    // Append-only trigger rejects UPDATE and DELETE while user exists.
    assertThrows(
        Exception.class,
        () ->
            db.update(
                "UPDATE app.account_privacy_consent SET method='google' WHERE user_id=?", p.id));
    assertThrows(
        Exception.class,
        () -> db.update("DELETE FROM app.account_privacy_consent WHERE user_id=?", p.id));
  }

  @Test
  void switchOnThenOffThenOnHandlesAccountsCreatedInEveryPhase() throws Exception {
    // Phase 0: before switch on (2026-12-25).
    switchOff();
    Person aAccepts = createUser("phase-a", false, true);
    acceptOnly20261225(aAccepts.id);
    Person dNever = createUser("phase-d", false, true);
    acceptOnly20261225(dNever.id);

    // Phase 1: switch ON.
    switchOn();
    assertTrue(Consent.pending(accounts, aAccepts.id));
    assertTrue(Consent.pending(accounts, dNever.id));
    assertEquals(
        200, send("POST", "/api/auth/accept", aAccepts.token, "{\"accepted\":true}").statusCode());
    assertFalse(Consent.pending(accounts, aAccepts.id));
    assertEquals(
        200, send("GET", "/api/public/profiles/" + aAccepts.username, null, null).statusCode());
    assertEquals(
        1,
        db.queryForObject(
            "SELECT count(*) FROM app.email_alert_default_schedule WHERE user_id=?",
            Integer.class,
            aAccepts.id));

    // Account B created while switch is ON.
    Person bNew = createUser("phase-b", true, true);
    emailAlerts.startDefault(bNew.id);
    assertEquals(
        200, send("GET", "/api/public/profiles/" + bNew.username, null, null).statusCode());
    assertEquals(
        1,
        db.queryForObject(
            "SELECT count(*) FROM app.email_alert_default_schedule WHERE user_id=?",
            Integer.class,
            bNew.id));

    // Phase 2: switch OFF (way back).
    switchOff();
    for (Person p : List.of(aAccepts, bNew, dNever)) {
      assertEquals(
          false,
          json(send("GET", "/api/auth/me", p.token, null)).path("acceptanceRequired").asBoolean(),
          p.username);
      assertEquals(200, send("GET", "/api/profile", p.token, null).statusCode(), p.username);
      assertEquals(
          404,
          send("GET", "/api/public/profiles/" + p.username, null, null).statusCode(),
          p.username);
      assertEquals(
          false,
          json(send("GET", "/api/account/email-alerts", p.token, null)).path("enabled").asBoolean(),
          p.username);
    }
    assertNull(publisher.claim());

    // Account C created while switch is OFF.
    Person cOff = createUser("phase-c", true, true);
    assertEquals(200, send("GET", "/api/profile", cOff.token, null).statusCode());

    // Phase 3: switch ON again.
    switchOn();
    assertFalse(Consent.pending(accounts, aAccepts.id));
    assertFalse(Consent.pending(accounts, bNew.id));
    assertTrue(Consent.pending(accounts, cOff.id));
    assertTrue(Consent.pending(accounts, dNever.id));
    assertEquals(
        200, send("GET", "/api/public/profiles/" + aAccepts.username, null, null).statusCode());
    assertEquals(
        200, send("GET", "/api/public/profiles/" + bNew.username, null, null).statusCode());
    assertEquals(
        404, send("GET", "/api/public/profiles/" + cOff.username, null, null).statusCode());
    assertEquals(
        404, send("GET", "/api/public/profiles/" + dNever.username, null, null).statusCode());
  }

  @Test
  void pendingAccountBlockedOnEveryRegisteredSignedInRouteForOrdinaryStaffAndOwner()
      throws Exception {
    switchOn();
    Person ordinary = createUser("pend-ord", false, true);
    acceptOnly20261225(ordinary.id);
    Person staff = createUser("pend-staff", false, true);
    acceptOnly20261225(staff.id);
    Person adminOnly = createUser("pend-owner", false, true);
    acceptOnly20261225(adminOnly.id);
    owner(adminOnly.id);
    db.update(
        "INSERT INTO jobs.admin_grants(account_id, roles, granted_by, granted_at)"
            + " VALUES (?, string_to_array(?, ','), ?, ?)",
        staff.id,
        "support,catalog",
        adminOnly.id,
        accounts.now());

    // Enumerate every handler method registered in Spring MVC.
    var handlerMethods = mappings.getHandlerMethods();
    assertTrue(handlerMethods.size() >= 60, "Expected full Spring route table");
    int checked = 0;
    for (var entry : handlerMethods.entrySet()) {
      var info = entry.getKey();
      var patterns = info.getPatternValues();
      var methods = info.getMethodsCondition().getMethods();
      var effectiveMethods = methods.isEmpty() ? Set.of(RequestMethod.GET) : methods;
      for (String pattern : patterns) {
        if (!pattern.startsWith("/api")) continue;
        // Public no-session profile endpoints ignore viewer session cookies entirely.
        if (pattern.startsWith("/api/public/profiles/")) continue;
        String concrete =
            pattern
                .replace("{id}", UUID.randomUUID().toString())
                .replace("{slug}", "9001")
                .replace("{accountId}", Long.toString(ordinary.id))
                .replace("{username}", ordinary.username)
                .replace("{key:.+}", "digest.enabled")
                .replace("{key}", "digest_scheduled")
                .replace("{version}", "1");
        for (RequestMethod m : effectiveMethods) {
          String method = m.name();
          if (isExemptWhenPending(method, pattern)) continue;
          String contentType =
              "POST".equals(method) && "/api/profile/resume".equals(pattern)
                  ? "application/octet-stream"
                  : "application/json";
          byte[] body =
              "POST".equals(method) && "/api/profile/resume".equals(pattern)
                  ? new byte[] {1, 2, 3}
                  : ("{\"purpose\":\"password\"}"
                      .getBytes(java.nio.charset.StandardCharsets.UTF_8));
          for (Person p : List.of(ordinary, staff, adminOnly)) {
            var res =
                sendBytes(
                    method,
                    concrete,
                    p.token,
                    null,
                    contentType,
                    Set.of("POST", "PUT", "PATCH", "DELETE").contains(method) ? body : null,
                    Map.of());
            assertEquals(
                403,
                res.statusCode(),
                p.username + " " + method + " " + pattern + " -> " + new String(res.body()));
            assertEquals(
                "consent_required",
                Profiles.JSON.readTree(res.body()).path("code").asString(),
                p.username + " " + method + " " + pattern);
          }
          checked++;
        }
      }
    }
    assertTrue(checked >= 70, "Expected to verify at least 70 method+route pairs, got " + checked);

    // Non-delete step-up purposes are refused with 403 consent_required.
    for (String purpose : List.of("password", "two_step_on", "two_step_off", "recovery")) {
      var e =
          send(
              "POST",
              "/api/account/step-up/email",
              ordinary.token,
              "{\"purpose\":\"" + purpose + "\"}");
      assertEquals(403, e.statusCode(), purpose);
      assertEquals("consent_required", json(e).path("code").asString(), purpose);
      var v =
          send(
              "POST",
              "/api/account/step-up/verify",
              ordinary.token,
              "{\"purpose\":\"" + purpose + "\",\"method\":\"email\",\"code\":\"123456\"}");
      assertEquals(403, v.statusCode(), purpose);
      assertEquals("consent_required", json(v).path("code").asString(), purpose);
    }

    // Wrong methods on exempt paths are also blocked.
    assertEquals(
        "consent_required",
        json(send("GET", "/api/account", ordinary.token, null)).path("code").asString());
    assertEquals(
        "consent_required",
        json(send("GET", "/api/auth/accept", ordinary.token, null)).path("code").asString());

    // Exempt routes work: who am I, bootstrap, delete step-up + delete, signout.
    assertEquals(200, send("GET", "/api/auth/me", ordinary.token, null).statusCode());
    assertEquals(200, send("GET", "/api/auth/bootstrap", ordinary.token, null).statusCode());
    clock.advance(Duration.ofSeconds(61));
    assertEquals(
        200,
        send("POST", "/api/account/step-up/email", ordinary.token, "{\"purpose\":\"delete\"}")
            .statusCode());
    String code = SENT_MAILS.getLast().text();
    assertEquals(
        200,
        send(
                "POST",
                "/api/account/step-up/verify",
                ordinary.token,
                "{\"purpose\":\"delete\",\"method\":\"email\",\"code\":\"" + code + "\"}")
            .statusCode());
    assertEquals(
        200,
        send(
                "DELETE",
                "/api/account",
                ordinary.token,
                "{\"username\":\"" + ordinary.username + "\"}")
            .statusCode());
    assertEquals(200, send("POST", "/api/auth/signout", staff.token, "{}").statusCode());
    assertEquals(
        200, send("POST", "/api/auth/accept", adminOnly.token, "{\"accepted\":true}").statusCode());
  }

  private static boolean isExemptWhenPending(String method, String pattern) {
    if ("GET".equals(method) && Set.of("/api/auth/me", "/api/auth/bootstrap").contains(pattern))
      return true;
    if ("POST".equals(method)
        && Set.of(
                "/api/auth/accept",
                "/api/auth/signout",
                "/api/account/step-up/email",
                "/api/account/step-up/verify")
            .contains(pattern)) return true;
    return "DELETE".equals(method) && "/api/account".equals(pattern);
  }

  @Test
  void publicProfileRespectsAll32SwitchCombinationsAndNeverLeaksPrivateFields() throws Exception {
    switchOn();
    Person p = createUser("combos", true, true);
    UUID resumeId = storeResume(p.id, "%PDF-1.4 synthetic".getBytes(), "application/pdf", "stored");

    for (int mask = 0; mask < 32; mask++) {
      boolean showPhone = (mask & 1) != 0;
      boolean showEmail = (mask & 2) != 0;
      boolean showCity = (mask & 4) != 0;
      boolean showLinks = (mask & 8) != 0;
      boolean showResume = (mask & 16) != 0;
      var cur = json(send("GET", "/api/profile/visibility", p.token, null));
      long version = cur.path("version").asLong();
      String body =
          """
          {"version":%d,"pagePublic":true,"showPhone":%s,"showEmail":%s,"showCity":%s,"showLinks":%s,"showResume":%s,"resumeId":%s}
          """
              .formatted(
                  version,
                  showPhone,
                  showEmail,
                  showCity,
                  showLinks,
                  showResume,
                  showResume ? "\"" + resumeId + "\"" : "null");
      assertEquals(200, send("PUT", "/api/profile/visibility", p.token, body).statusCode(), body);

      if (mask == 16) clock.advance(Duration.ofMinutes(1));
      var res = send("GET", "/api/public/profiles/" + p.username, null, null);
      assertEquals(200, res.statusCode(), "mask=" + mask);
      assertEquals("no-store", res.headers().firstValue("cache-control").orElse(""));
      assertEquals("nosniff", res.headers().firstValue("x-content-type-options").orElse(""));
      var doc = json(res);

      // Required fixed public fields.
      assertEquals("Asha Rao", doc.path("name").asString());
      assertEquals(p.username, doc.path("username").asString());
      assertEquals("Backend Engineer", doc.path("headline").asString());
      assertEquals("Builds Go and Java services.", doc.path("summary").asString());
      for (String key :
          List.of(
              "education",
              "work",
              "projects",
              "skills",
              "achievements",
              "certifications",
              "publications")) {
        assertTrue(doc.has(key), "missing " + key);
      }

      // Conditional fields: strictly ABSENT when off.
      assertEquals(showPhone, doc.has("phone"), "phone mask=" + mask);
      assertEquals(showEmail, doc.has("email"), "email mask=" + mask);
      if (showEmail) {
        assertEquals("public-contact@example.test", doc.path("email").asString());
        assertFalse(res.body().contains(p.email), "login email must never leak");
      }
      assertEquals(showCity, doc.has("city"), "city mask=" + mask);
      assertEquals(showLinks, doc.has("links"), "links mask=" + mask);
      if (showLinks) {
        assertEquals(2, doc.path("links").size());
        for (JsonNode link : doc.path("links")) {
          String url = link.path("url").asString();
          assertTrue(url.startsWith("https://") || url.startsWith("http://"), url);
        }
      }
      assertEquals(showResume, doc.has("hasResume"), "hasResume mask=" + mask);
      if (showResume) assertTrue(doc.path("hasResume").asBoolean());

      // Project/achievement/certification/publication links are http/https only.
      assertEquals(1, doc.path("projects").get(0).path("links").size());
      assertFalse(doc.path("certifications").get(0).has("link"));
      assertFalse(res.body().contains("javascript:"));
      assertFalse(res.body().contains("data:text/html"));
      assertFalse(res.body().contains("mailto:"));
      assertFalse(res.body().contains("user:pass@"));

      // Forbidden fields must never appear anywhere.
      for (String banned :
          List.of(
              "availability",
              "noticeDays",
              "earliestJoining",
              "preferences",
              "salaryMin",
              "salaryMax",
              "stipendMin",
              "experienceOverride",
              "tracker",
              "notes",
              "savedSearches",
              "matches",
              "alerts",
              "lastLoginAt",
              "accountId",
              "resumeId",
              "objectKey",
              resumeId.toString(),
              "CRED-SECRET",
              p.email)) {
        assertFalse(res.body().contains(banned), "leaked " + banned + " mask=" + mask);
      }
    }

    // Immediate update when profile changes.
    clock.advance(Duration.ofMinutes(1));
    db.update(
        "UPDATE app.profiles SET document=jsonb_set(document, '{basics,headline}', '\"Staff"
            + " Engineer\"'::jsonb), version=2 WHERE user_id=?",
        p.id);
    assertEquals(
        "Staff Engineer",
        json(send("GET", "/api/public/profiles/" + p.username, null, null))
            .path("headline")
            .asString());

    // Blank contactEmail with showEmail=true must NEVER fall back to login email.
    clock.advance(Duration.ofMinutes(1));
    Person blankEmail = createUser("blank-email", true, true);
    db.update(
        "UPDATE app.profiles SET document=jsonb_set(document, '{basics,contactEmail}',"
            + " '\"\"'::jsonb) WHERE user_id=?",
        blankEmail.id);
    send(
        "PUT",
        "/api/profile/visibility",
        blankEmail.token,
        "{\"version\":0,\"pagePublic\":true,\"showPhone\":false,\"showEmail\":true,\"showCity\":false,\"showLinks\":false,\"showResume\":false,\"resumeId\":null}");
    var blankRes = send("GET", "/api/public/profiles/" + blankEmail.username, null, null);
    assertEquals(200, blankRes.statusCode());
    assertFalse(json(blankRes).has("email"));
    assertFalse(blankRes.body().contains(blankEmail.email));

    // Deleting an account removes all visibility, privacy consent, alert choice, default schedule,
    // and privacy mail rows.
    Person doomed = createUser("doomed", true, true);
    UUID doomedResume =
        storeResume(doomed.id, "%PDF doomed".getBytes(), "application/pdf", "stored");
    send(
        "PUT",
        "/api/profile/visibility",
        doomed.token,
        "{\"version\":0,\"pagePublic\":true,\"showPhone\":true,\"showEmail\":true,\"showCity\":true,\"showLinks\":true,\"showResume\":true,\"resumeId\":\""
            + doomedResume
            + "\"}");
    emailAlerts.startDefault(doomed.id);
    db.update(
        "INSERT INTO app.email_alert_choices(user_id,version,choice,updated_at) VALUES"
            + " (?,1,'off',?)",
        doomed.id,
        accounts.now());
    db.update(
        "INSERT INTO app.privacy_mail_deliveries(user_id,attempt_id,utc_day,reserved_at,outcome)"
            + " VALUES (?,?,?,?, 'accepted')",
        doomed.id,
        UUID.randomUUID(),
        LocalDate.ofInstant(clock.instant(), ZoneOffset.UTC),
        accounts.now());
    accounts.transaction(
        () -> {
          accountSettings.eraseAccount(doomed.id);
          return null;
        });
    db.update("DELETE FROM app.resume_delete_queue");
    for (String table :
        List.of(
            "profile_visibility",
            "account_privacy_consent",
            "email_alert_choices",
            "email_alert_default_schedule",
            "privacy_mail_deliveries")) {
      assertEquals(
          0,
          db.queryForObject(
              "SELECT count(*) FROM app." + table + " WHERE user_id=?", Integer.class, doomed.id),
          table);
    }
    assertEquals(
        404, send("GET", "/api/public/profiles/" + doomed.username, null, null).statusCode());

    // Nothing lists or searches profiles.
    assertEquals(404, send("GET", "/api/public/profiles", null, null).statusCode());
  }

  @Test
  void sixNotFoundCasesShareStatusBodyHeadersAndSameDbWork() throws Exception {
    switchOn();
    clock.advance(Duration.ofMinutes(1));
    Person hidden = createUser("nf-hidden", true, true);
    send(
        "PUT",
        "/api/profile/visibility",
        hidden.token,
        "{\"version\":0,\"pagePublic\":false,\"showPhone\":false,\"showEmail\":false,\"showCity\":false,\"showLinks\":false,\"showResume\":false,\"resumeId\":null}");
    Person pending = createUser("nf-pending", false, true);
    acceptOnly20261225(pending.id);
    Person suspended = createUser("nf-suspended", true, true);
    db.update(
        "INSERT INTO jobs.admin_suspensions(account_id,reason,until,suspended_by,suspended_at)"
            + " VALUES (?,?,NULL,?,?)",
        suspended.id,
        "Test suspension",
        suspended.id,
        accounts.now());
    Person deleted = createUser("nf-deleted", true, true);
    accounts.transaction(
        () -> {
          accountSettings.eraseAccount(deleted.id);
          return null;
        });
    Person adminOnly = createUser("nf-admin", true, true);
    owner(adminOnly.id);
    Person noProfile = createUser("nf-noprofile", true, false);

    // Staff account who accepted IS public.
    Person staff = createUser("nf-staff-ok", true, true);
    db.update(
        "INSERT INTO jobs.admin_grants(account_id, roles, granted_by, granted_at)"
            + " VALUES (?, string_to_array(?, ','), ?, ?)",
        staff.id,
        "support",
        adminOnly.id,
        accounts.now());
    assertEquals(
        200, send("GET", "/api/public/profiles/" + staff.username, null, null).statusCode());

    var names =
        List.of(
            "pp-does-not-exist-999",
            hidden.username,
            pending.username,
            suspended.username,
            deleted.username,
            adminOnly.username,
            noProfile.username);

    HttpResponse<String> baseline = null;
    Map<String, List<String>> baseHeaders = null;
    for (String name : names) {
      try (var counter = SqlGate.counter("app.profile_visibility")) {
        var res = send("GET", "/api/public/profiles/" + name, null, null);
        assertEquals(404, res.statusCode(), name);
        assertEquals("{\"code\":\"not_found\"}", res.body(), name);
        assertEquals(1, counter.seen(), "Expected identical single DB query for " + name);
        var filteredHeaders = new TreeMap<String, List<String>>(String.CASE_INSENSITIVE_ORDER);
        res.headers()
            .map()
            .forEach(
                (k, v) -> {
                  if (!k.equalsIgnoreCase("date")) filteredHeaders.put(k, v);
                });
        if (baseline == null) {
          baseline = res;
          baseHeaders = filteredHeaders;
        } else {
          assertEquals(baseline.body(), res.body(), name);
          assertEquals(baseHeaders, filteredHeaders, name);
        }
      }
      // Resume endpoint also matches status, body, headers and DB work.
      try (var counter = SqlGate.counter("app.profile_visibility")) {
        var res = send("GET", "/api/public/profiles/" + name + "/resume", null, null);
        assertEquals(404, res.statusCode(), "resume " + name);
        assertEquals("{\"code\":\"not_found\"}", res.body(), "resume " + name);
        assertEquals(1, counter.seen(), "Expected identical single DB query for resume " + name);
      }
    }
    // Pending viewer cookie does not block viewing someone else's public page.
    clock.advance(Duration.ofMinutes(1));
    assertEquals(
        200,
        send("GET", "/api/public/profiles/" + staff.username, pending.token, null).statusCode());
  }

  @Test
  void publicResumeServesOnlyChosenCopyAndStopsImmediately() throws Exception {
    switchOn();
    clock.advance(Duration.ofMinutes(10));
    Person p = createUser("res-owner", true, true);
    byte[] pdfA = "%PDF-1.4 resume A".getBytes();
    byte[] docxB = "PK\u0003\u0004 resume B".getBytes();
    UUID copyA = storeResume(p.id, pdfA, "application/pdf", "stored");
    UUID copyB =
        storeResume(
            p.id,
            docxB,
            "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
            "stored");
    UUID pendingCopy = storeResume(p.id, "%PDF pending".getBytes(), "application/pdf", "pending");

    Person other = createUser("res-other", true, true);
    UUID foreignCopy =
        storeResume(other.id, "%PDF foreign".getBytes(), "application/pdf", "stored");

    // Cannot pick foreign or pending copy or enable without resumeId.
    assertEquals(
        400,
        send(
                "PUT",
                "/api/profile/visibility",
                p.token,
                "{\"version\":0,\"pagePublic\":true,\"showPhone\":false,\"showEmail\":false,\"showCity\":false,\"showLinks\":false,\"showResume\":true,\"resumeId\":null}")
            .statusCode());
    assertEquals(
        404,
        send(
                "PUT",
                "/api/profile/visibility",
                p.token,
                "{\"version\":0,\"pagePublic\":true,\"showPhone\":false,\"showEmail\":false,\"showCity\":false,\"showLinks\":false,\"showResume\":true,\"resumeId\":\""
                    + foreignCopy
                    + "\"}")
            .statusCode());
    assertEquals(
        404,
        send(
                "PUT",
                "/api/profile/visibility",
                p.token,
                "{\"version\":0,\"pagePublic\":true,\"showPhone\":false,\"showEmail\":false,\"showCity\":false,\"showLinks\":false,\"showResume\":true,\"resumeId\":\""
                    + pendingCopy
                    + "\"}")
            .statusCode());

    // Hidden by default.
    assertEquals(
        404,
        send("GET", "/api/public/profiles/" + p.username + "/resume", null, null).statusCode());

    // Enable copyA.
    assertEquals(
        200,
        send(
                "PUT",
                "/api/profile/visibility",
                p.token,
                "{\"version\":0,\"pagePublic\":true,\"showPhone\":false,\"showEmail\":false,\"showCity\":false,\"showLinks\":false,\"showResume\":true,\"resumeId\":\""
                    + copyA
                    + "\"}")
            .statusCode());
    // Stale version fails.
    assertEquals(
        409,
        send(
                "PUT",
                "/api/profile/visibility",
                p.token,
                "{\"version\":0,\"pagePublic\":true,\"showPhone\":false,\"showEmail\":false,\"showCity\":false,\"showLinks\":false,\"showResume\":false,\"resumeId\":null}")
            .statusCode());
    var rA =
        sendBytes(
            "GET",
            "/api/public/profiles/" + p.username + "/resume",
            null,
            null,
            null,
            null,
            Map.of());
    assertEquals(200, rA.statusCode());
    assertArrayEquals(pdfA, rA.body());
    assertEquals(
        "attachment; filename=\"resume.pdf\"",
        rA.headers().firstValue("content-disposition").orElse(""));
    assertEquals("nosniff", rA.headers().firstValue("x-content-type-options").orElse(""));
    assertEquals("no-store", rA.headers().firstValue("cache-control").orElse(""));
    assertFalse(rA.headers().firstValue("content-disposition").orElse("").contains(p.username));

    // Replace with copyB -> serves copyB immediately.
    assertEquals(
        200,
        send(
                "PUT",
                "/api/profile/visibility",
                p.token,
                "{\"version\":1,\"pagePublic\":true,\"showPhone\":false,\"showEmail\":false,\"showCity\":false,\"showLinks\":false,\"showResume\":true,\"resumeId\":\""
                    + copyB
                    + "\"}")
            .statusCode());
    var rB =
        sendBytes(
            "GET",
            "/api/public/profiles/" + p.username + "/resume",
            null,
            null,
            null,
            null,
            Map.of());
    assertEquals(200, rB.statusCode());
    assertArrayEquals(docxB, rB.body());
    assertEquals(
        "attachment; filename=\"resume.docx\"",
        rB.headers().firstValue("content-disposition").orElse(""));

    // Page off -> resume 404 immediately.
    assertEquals(
        200,
        send(
                "PUT",
                "/api/profile/visibility",
                p.token,
                "{\"version\":2,\"pagePublic\":false,\"showPhone\":false,\"showEmail\":false,\"showCity\":false,\"showLinks\":false,\"showResume\":true,\"resumeId\":\""
                    + copyB
                    + "\"}")
            .statusCode());
    assertEquals(
        404,
        send("GET", "/api/public/profiles/" + p.username + "/resume", null, null).statusCode());

    // Re-enable page, then delete copyB -> stops immediately.
    assertEquals(
        200,
        send(
                "PUT",
                "/api/profile/visibility",
                p.token,
                "{\"version\":3,\"pagePublic\":true,\"showPhone\":false,\"showEmail\":false,\"showCity\":false,\"showLinks\":false,\"showResume\":true,\"resumeId\":\""
                    + copyB
                    + "\"}")
            .statusCode());
    assertEquals(200, send("DELETE", "/api/profile/resume/" + copyB, p.token, null).statusCode());
    assertEquals(
        404,
        send("GET", "/api/public/profiles/" + p.username + "/resume", null, null).statusCode());
    assertFalse(
        json(send("GET", "/api/public/profiles/" + p.username, null, null)).has("hasResume"));
  }

  @Test
  void alertThreeStatesBeforeAndAfterAcceptingAndJudgeSweepSkipsInactiveDefaults()
      throws Exception {
    switchOn();
    // 1. unset before accepting -> no default alert row, no mail.
    Person unset = createUser("al-unset", false, true);
    acceptOnly20261225(unset.id);
    assertEquals(
        0,
        db.queryForObject(
            "SELECT count(*) FROM app.email_alert_default_schedule WHERE user_id=?",
            Integer.class,
            unset.id));
    // Accepting starts default alert.
    assertEquals(
        200, send("POST", "/api/auth/accept", unset.token, "{\"accepted\":true}").statusCode());
    assertEquals(
        1,
        db.queryForObject(
            "SELECT count(*) FROM app.email_alert_default_schedule WHERE user_id=?",
            Integer.class,
            unset.id));
    var unsetState = json(send("GET", "/api/account/email-alerts", unset.token, null));
    assertTrue(unsetState.path("enabled").asBoolean());
    assertEquals("unset", unsetState.path("choice").asString());
    assertEquals(0, unsetState.path("version").asLong());
    assertTrue(unsetState.path("allowed").asBoolean());

    // Turning off via versioned PUT sets choice='off' and removes default schedule.
    assertEquals(
        409,
        send("PUT", "/api/account/email-alerts", unset.token, "{\"version\":9,\"enabled\":false}")
            .statusCode());
    var offRes =
        send("PUT", "/api/account/email-alerts", unset.token, "{\"version\":0,\"enabled\":false}");
    assertEquals(200, offRes.statusCode());
    assertFalse(json(offRes).path("enabled").asBoolean());
    assertEquals("off", json(offRes).path("choice").asString());
    assertEquals(1, json(offRes).path("version").asLong());
    assertEquals(
        0,
        db.queryForObject(
            "SELECT count(*) FROM app.email_alert_default_schedule WHERE user_id=?",
            Integer.class,
            unset.id));
    // Calling startDefault again must keep explicit off!
    emailAlerts.startDefault(unset.id);
    assertEquals(
        0,
        db.queryForObject(
            "SELECT count(*) FROM app.email_alert_default_schedule WHERE user_id=?",
            Integer.class,
            unset.id));

    // 2. Prior delivery history with no preference row -> stays OFF after accepting.
    Person priorOff = createUser("al-prior-off", false, true);
    acceptOnly20261225(priorOff.id);
    db.update(
        "INSERT INTO app.email_alert_deliveries(id,user_id,ist_day,reserved_at,outcome)"
            + " VALUES (?,?,?,?,'accepted')",
        UUID.randomUUID(),
        priorOff.id,
        Jobs.istDay(clock.instant()),
        accounts.now());
    assertEquals(
        200, send("POST", "/api/auth/accept", priorOff.token, "{\"accepted\":true}").statusCode());
    assertEquals(
        0,
        db.queryForObject(
            "SELECT count(*) FROM app.email_alert_default_schedule WHERE user_id=?",
            Integer.class,
            priorOff.id));
    assertFalse(
        json(send("GET", "/api/account/email-alerts", priorOff.token, null))
            .path("enabled")
            .asBoolean());

    // 2b. Prior jobs.email_delivery_events (type='digest') with no preference row -> stays OFF
    // after accepting.
    Person priorEventOff = createUser("al-event-off", false, true);
    acceptOnly20261225(priorEventOff.id);
    db.update(
        "INSERT INTO jobs.email_delivery_events(account_id,type,provider_message_id,status,at)"
            + " VALUES (?,'digest',NULL,'accepted',?)",
        priorEventOff.id,
        accounts.now());
    assertEquals(
        200,
        send("POST", "/api/auth/accept", priorEventOff.token, "{\"accepted\":true}").statusCode());
    assertEquals(
        0,
        db.queryForObject(
            "SELECT count(*) FROM app.email_alert_default_schedule WHERE user_id=?",
            Integer.class,
            priorEventOff.id));
    assertFalse(
        json(send("GET", "/api/account/email-alerts", priorEventOff.token, null))
            .path("enabled")
            .asBoolean());

    // 3. Explicit on stays on after accepting.
    Person explicitOn = createUser("al-on", false, true);
    acceptOnly20261225(explicitOn.id);
    db.update(
        "INSERT INTO app.email_alert_preferences(user_id,opted_in_at,next_check_at) VALUES (?,?,?)",
        explicitOn.id,
        accounts.now(),
        accounts.now());
    assertEquals(
        200,
        send("POST", "/api/auth/accept", explicitOn.token, "{\"accepted\":true}").statusCode());
    assertEquals(
        1,
        db.queryForObject(
            "SELECT count(*) FROM app.email_alert_preferences WHERE user_id=?",
            Integer.class,
            explicitOn.id));
    assertEquals(
        0,
        db.queryForObject(
            "SELECT count(*) FROM app.email_alert_default_schedule WHERE user_id=?",
            Integer.class,
            explicitOn.id));

    // 4. Mail off-link (/api/alerts/link) turns off a default-on alert and keeps it off.
    Person linked = createUser("al-link", true, true);
    emailAlerts.startDefault(linked.id);
    String offUrl = emailAlerts.offAddress(linked.id);
    String key = offUrl.substring(offUrl.indexOf("?key=") + 5);
    var linkRes =
        send("POST", AlertLinkController.PATH, null, "{\"key\":\"" + key + "\",\"enabled\":false}");
    assertEquals(200, linkRes.statusCode());
    assertEquals(
        "off",
        db.queryForObject(
            "SELECT choice FROM app.email_alert_choices WHERE user_id=?", String.class, linked.id));
    assertEquals(
        0,
        db.queryForObject(
            "SELECT count(*) FROM app.email_alert_default_schedule WHERE user_id=?",
            Integer.class,
            linked.id));

    // JudgeSweep must NOT check default-alert user who has been away > 30 days.
    Person staleDefault = createUser("al-stale", true, true);
    emailAlerts.startDefault(staleDefault.id);
    Timestamp oldTime = Timestamp.from(clock.instant().minus(Duration.ofDays(45)));
    db.update("UPDATE app.users SET last_login_at=? WHERE id=?", oldTime, staleDefault.id);
    db.update("UPDATE app.sessions SET last_seen_at=? WHERE user_id=?", oldTime, staleDefault.id);
    assertEquals(
        0,
        db.queryForObject(
            "SELECT count(*) FROM app.email_alert_preferences WHERE user_id=?",
            Integer.class,
            staleDefault.id));
    // Verify the JudgeSweep query skips staleDefault while still not touching existing behavior.
    alertEntitlementRule = id -> false;
    var eligible =
        judgeSweep.candidates(
            0,
            true,
            List.of(),
            Timestamp.from(clock.instant().minus(Duration.ofDays(30))),
            Timestamp.from(clock.instant()));
    assertFalse(eligible.contains(staleDefault.id));
  }

  @Test
  void entitlementCheckedAgainRightBeforeSendingAnd70DayFairCap() throws Exception {
    switchOn();
    Person one = createUser("fair-1", true, true);
    emailAlerts.startDefault(one.id);
    clock.advance(Duration.ofMinutes(2));
    seedStrongJob(1);
    // Flip entitlement to false -> claim defers the ineligible account and sends nothing.
    alertEntitlementRule = id -> false;
    var blockedClaim = publisher.claim();
    assertNull(blockedClaim);
    assertEquals(0, digestSender.messages.size());

    // 1) Denied before authorize -> neither reserved nor sent.
    db.update(
        "UPDATE app.email_alert_default_schedule SET next_check_at=? WHERE user_id=?",
        Timestamp.from(clock.instant().minus(Duration.ofMinutes(1))),
        one.id);
    alertEntitlementRule = id -> true;
    var claimBeforeAuth = publisher.claim();
    assertNotNull(claimBeforeAuth);
    alertEntitlementRule = id -> false;
    publisher.dispatch(claimBeforeAuth);
    assertEquals(0, digestSender.messages.size());
    assertEquals(
        0,
        db.queryForObject(
            "SELECT count(*) FROM app.email_alert_deliveries WHERE id=?",
            Integer.class,
            claimBeforeAuth.id()));

    // 2) Flip from allowed (claim + authorize) to denied right before send in dispatch().
    db.update(
        "UPDATE app.email_alert_default_schedule SET next_check_at=? WHERE user_id=?",
        Timestamp.from(clock.instant().minus(Duration.ofMinutes(1))),
        one.id);
    var calls = new java.util.concurrent.atomic.AtomicInteger();
    alertEntitlementRule = id -> calls.incrementAndGet() <= 2;
    var claim = publisher.claim();
    assertNotNull(claim);
    publisher.dispatch(claim);
    assertEquals(0, digestSender.messages.size());
    assertEquals(
        "cancelled",
        db.queryForObject(
            "SELECT outcome FROM app.email_alert_deliveries WHERE id=?", String.class, claim.id()));

    // 70/day cap and oldest-waiter-first fairness.
    alertEntitlementRule = id -> true;
    db.update("DELETE FROM app.email_alert_deliveries WHERE user_id=?", one.id);
    db.update(
        "UPDATE app.email_alert_budget SET utc_day=?, attempts=69, next_attempt_at='-infinity'",
        LocalDate.ofInstant(clock.instant(), ZoneOffset.UTC));
    Person waiter = createUser("fair-waiter", true, true);
    db.update(
        "INSERT INTO"
            + " app.email_alert_default_schedule(user_id,opted_in_at,next_check_at,last_sent_at)"
            + " VALUES (?,?,?,?)",
        waiter.id,
        Timestamp.from(clock.instant().minus(Duration.ofDays(3))),
        Timestamp.from(clock.instant().minus(Duration.ofDays(2))),
        Timestamp.from(clock.instant().minus(Duration.ofDays(5))));
    db.update(
        "UPDATE app.email_alert_default_schedule SET next_check_at=?, last_sent_at=? WHERE"
            + " user_id=?",
        Timestamp.from(clock.instant().minus(Duration.ofDays(2))),
        Timestamp.from(clock.instant().minus(Duration.ofDays(1))),
        one.id);
    // 70th attempt picks waiter (older last_sent_at) first.
    var picked = publisher.claim();
    assertNotNull(picked);
    assertEquals(waiter.id, picked.user());
    publisher.dispatch(picked);
    assertEquals(1, digestSender.messages.size());
    // 71st attempt blocked by daily cap of 70.
    assertEquals(
        70, db.queryForObject("SELECT attempts FROM app.email_alert_budget", Integer.class));
    assertNull(publisher.claim());
  }

  @Test
  void privacyMailCampaignRequiresOwnerTwoStepCountsFirstCapsAt40AndNeverSendsTwice()
      throws Exception {
    // Isolate from active users left behind by earlier suites in the shared CI database.
    var otherActive =
        db.queryForList(
            "SELECT id FROM app.users WHERE status='active' AND username NOT LIKE 'pp-%'",
            Long.class);
    for (long id : otherActive) db.update("UPDATE app.users SET status='locked' WHERE id=?", id);
    try {
      runPrivacyMailCampaignTest();
    } finally {
      for (long id : otherActive) db.update("UPDATE app.users SET status='active' WHERE id=?", id);
    }
  }

  private void runPrivacyMailCampaignTest() throws Exception {
    switchOn();
    Person owner = createUser("pm-owner", true, true);
    owner(owner.id);
    String ownerAdmin = AdminTestSessions.mint(db, accounts, owner.token);
    Person staff = createUser("pm-staff", true, true);
    db.update(
        "INSERT INTO jobs.admin_grants(account_id, roles, granted_by, granted_at)"
            + " VALUES (?, string_to_array(?, ','), ?, ?)",
        staff.id,
        "privacy,support",
        owner.id,
        accounts.now());
    String staffAdmin = AdminTestSessions.mint(db, accounts, staff.token);

    // Test failure after reservation never retries/double-sends that account.
    Person failUser = createUser("pm-fail", false, false);
    acceptOnly20261225(failUser.id);
    db.update(
        "INSERT INTO"
            + " app.users(email,email_verified_at,username,full_name,created_at,last_login_at,profile_prompt_ack_at,status)"
            + " VALUES ('pp-pm-locked@example.test',?,'pp-pm-locked','Locked',?,?,?,'locked')",
        accounts.now(),
        accounts.now(),
        accounts.now(),
        accounts.now());
    long lockedId =
        db.queryForObject("SELECT id FROM app.users WHERE username='pp-pm-locked'", Long.class);
    acceptOnly20261225(lockedId);

    // Seed 41 more eligible pending users (total 42 eligible).
    for (int i = 0; i < 41; i++) {
      Person u = createUser("pm-u" + i, false, false);
      acceptOnly20261225(u.id);
    }
    Person already = createUser("pm-done", true, false);
    Person susp = createUser("pm-susp", false, false);
    acceptOnly20261225(susp.id);
    db.update(
        "INSERT INTO jobs.admin_suspensions(account_id,reason,until,suspended_by,suspended_at)"
            + " VALUES (?,?,NULL,?,?)",
        susp.id,
        "Suspended account",
        owner.id,
        accounts.now());

    // Never sends by itself.
    privacyMail.tick();
    assertTrue(SENT_MAILS.isEmpty());

    // Staff denied.
    assertEquals(
        403,
        send("GET", "/api/admin/privacy-mail", staff.token, staffAdmin, null, Map.of())
            .statusCode());

    // Owner sees count first (no PII).
    var countRes = send("GET", "/api/admin/privacy-mail", owner.token, ownerAdmin, null, Map.of());
    assertEquals(200, countRes.statusCode());
    assertEquals(42, json(countRes).path("eligibleCount").asInt());
    assertEquals("idle", json(countRes).path("state").asString());
    assertFalse(countRes.body().contains("@example.test"));
    assertFalse(countRes.body().contains("pm-u0"));

    // Without fresh step-up -> 428 step_up_required.
    db.update("UPDATE jobs.admin_sessions SET step_up_until=NULL WHERE account_id=?", owner.id);
    assertEquals(
        428,
        send(
                "POST",
                "/api/admin/privacy-mail/start",
                owner.token,
                ownerAdmin,
                "{\"reason\":\"Start privacy notice campaign\"}",
                Map.of("X-Naukri247-Admin", "1"))
            .statusCode());

    // With step-up -> start succeeds.
    db.update(
        "UPDATE jobs.admin_sessions SET step_up_until=? WHERE account_id=?",
        Timestamp.from(clock.instant().plus(Duration.ofMinutes(5))),
        owner.id);
    assertEquals(
        200,
        send(
                "POST",
                "/api/admin/privacy-mail/start",
                owner.token,
                ownerAdmin,
                "{\"reason\":\"Start privacy notice campaign\"}",
                Map.of("X-Naukri247-Admin", "1"))
            .statusCode());

    // Send 10 (first one fails after reservation and must NOT be sent twice), stop, restart,
    // resume.
    NEXT_MAIL_ERROR = new IllegalStateException("provider down");
    privacyMail.sendOne();
    NEXT_MAIL_ERROR = null;
    assertEquals(
        "failed",
        db.queryForObject(
            "SELECT outcome FROM app.privacy_mail_deliveries WHERE user_id=?",
            String.class,
            failUser.id));
    for (int i = 0; i < 9; i++) privacyMail.sendOne();
    assertEquals(9, SENT_MAILS.size());
    var midStatus =
        json(send("GET", "/api/admin/privacy-mail", owner.token, ownerAdmin, null, Map.of()));
    assertEquals(9, midStatus.path("acceptedTotal").asLong());
    assertEquals(1, midStatus.path("failedTotal").asLong());
    assertEquals(
        9,
        db.queryForObject(
            "SELECT count(*) FROM app.privacy_mail_deliveries WHERE outcome='accepted'",
            Integer.class));
    assertEquals(
        9,
        db.queryForObject(
            """
            SELECT count(*) FROM jobs.email_delivery_events e
            JOIN app.privacy_mail_deliveries d ON d.user_id = e.account_id
            WHERE d.outcome='accepted' AND e.status='accepted' AND e.type='other'
            """,
            Integer.class));
    assertEquals(
        200,
        send(
                "POST",
                "/api/admin/privacy-mail/stop",
                owner.token,
                ownerAdmin,
                "{\"reason\":\"Pause privacy notice campaign\"}",
                Map.of("X-Naukri247-Admin", "1"))
            .statusCode());
    // Stopped -> sends nothing.
    privacyMail.sendOne();
    assertEquals(9, SENT_MAILS.size());

    // Switching NAUKRI247_PUBLIC_PROFILES off stops sending even if resumed.
    assertEquals(
        200,
        send(
                "POST",
                "/api/admin/privacy-mail/resume",
                owner.token,
                ownerAdmin,
                "{\"reason\":\"Resume privacy notice campaign\"}",
                Map.of("X-Naukri247-Admin", "1"))
            .statusCode());
    switchOff();
    privacyMail.sendOne();
    assertEquals(9, SENT_MAILS.size());
    switchOn();

    // Fresh instance simulates process restart and keeps state + 40/day cap (10 reserved + 30
    // more).
    var restarted = new PrivacyMailCampaign(accounts, settings, environment);
    for (int i = 0; i < 35; i++) restarted.sendOne();
    assertEquals(39, SENT_MAILS.size()); // 1 failed + 39 accepted = 40 daily cap!

    // Next IST day sends the remaining 2 and marks done; no duplicate addresses, failUser never
    // retried.
    clock.advance(Duration.ofDays(1));
    for (int i = 0; i < 5; i++) restarted.sendOne();
    assertEquals(41, SENT_MAILS.size());
    var uniqueRecipients = SENT_MAILS.stream().map(SentMail::to).distinct().count();
    assertEquals(41, uniqueRecipients);
    assertFalse(SENT_MAILS.stream().anyMatch(m -> m.to().equals(failUser.email)));
    assertFalse(SENT_MAILS.stream().anyMatch(m -> m.to().equals("pp-pm-locked@example.test")));
    assertFalse(SENT_MAILS.stream().anyMatch(m -> m.to().equals(already.email)));
    assertFalse(SENT_MAILS.stream().anyMatch(m -> m.to().equals(susp.email)));
    String freshOwnerAdmin = AdminTestSessions.mint(db, accounts, owner.token);
    var doneRes =
        send("GET", "/api/admin/privacy-mail", owner.token, freshOwnerAdmin, null, Map.of());
    assertEquals(200, doneRes.statusCode());
    assertEquals("done", json(doneRes).path("state").asString());
    assertEquals(41, json(doneRes).path("acceptedTotal").asLong());
    assertEquals(1, json(doneRes).path("failedTotal").asLong());
    assertEquals(
        41,
        db.queryForObject(
            """
            SELECT count(*) FROM jobs.email_delivery_events e
            JOIN app.privacy_mail_deliveries d ON d.user_id = e.account_id
            WHERE d.outcome='accepted' AND e.status='accepted' AND e.type='other'
            """,
            Integer.class));
    assertEquals(
        0,
        db.queryForObject(
            """
            SELECT count(*) FROM jobs.email_delivery_events e
            JOIN app.privacy_mail_deliveries d ON d.user_id = e.account_id
            WHERE e.type='digest'
            """,
            Integer.class));
  }

  private interface ThrowingRunnable {
    void run() throws Exception;
  }

  private void withIsolatedActiveUsers(ThrowingRunnable work) throws Exception {
    var otherActive =
        db.queryForList(
            "SELECT id FROM app.users WHERE status='active' AND username NOT LIKE 'pp-%'",
            Long.class);
    for (long id : otherActive) db.update("UPDATE app.users SET status='locked' WHERE id=?", id);
    try {
      work.run();
    } finally {
      for (long id : otherActive) db.update("UPDATE app.users SET status='active' WHERE id=?", id);
    }
  }

  private void startCampaignAsOwner(Person owner) throws Exception {
    owner(owner.id);
    String ownerAdmin = AdminTestSessions.mint(db, accounts, owner.token);
    db.update(
        "UPDATE jobs.admin_sessions SET step_up_until=? WHERE account_id=?",
        Timestamp.from(clock.instant().plus(Duration.ofMinutes(5))),
        owner.id);
    assertEquals(
        200,
        send(
                "POST",
                "/api/admin/privacy-mail/start",
                owner.token,
                ownerAdmin,
                "{\"reason\":\"Start privacy notice campaign\"}",
                Map.of("X-Naukri247-Admin", "1"))
            .statusCode());
  }

  @Test
  void sharedUtcDailyCapAppliesInBothOrdersConcurrentlyAndAcrossMidnights() throws Exception {
    withIsolatedActiveUsers(
        () -> {
          switchOn();
          Person owner = createUser("cap-owner", true, true);
          clock.instant = Instant.parse("2027-01-20T10:00:00Z"); // 15:30 IST
          seedStrongJob(10);

          // Order A: privacy first (capped at 40), then alerts share remaining 30 of 70 UTC cap.
          for (int i = 0; i < 45; i++) {
            Person u = createUser("cap-p" + i, false, false);
            acceptOnly20261225(u.id);
          }
          startCampaignAsOwner(owner);
          for (int i = 0; i < 45; i++) privacyMail.sendOne();
          assertEquals(40, SENT_MAILS.size());
          assertEquals(
              40,
              db.queryForObject(
                  "SELECT attempts FROM app.email_alert_budget WHERE singleton", Integer.class));
          assertEquals(
              40,
              db.queryForObject(
                  "SELECT privacy_attempts FROM app.email_alert_budget WHERE singleton",
                  Integer.class));
          for (int i = 0; i < 31; i++) {
            Person a = createUser("cap-a" + i, true, true);
            db.update(
                "INSERT INTO app.email_alert_default_schedule(user_id,opted_in_at,next_check_at)"
                    + " VALUES (?,?,?)",
                a.id,
                Timestamp.from(Instant.parse("2027-01-01T00:00:00Z")),
                Timestamp.from(clock.instant().minus(Duration.ofMinutes(2))));
            clock.advance(Duration.ofMinutes(2));
            var c = publisher.claim();
            if (i < 30) {
              assertNotNull(c, "Expected alert slot " + (i + 1) + " of 30 remaining");
              publisher.dispatch(c);
            } else {
              assertNull(c, "Expected 31st alert (71st combined) to be blocked");
            }
          }
          assertEquals(30, digestSender.messages.size());
          assertEquals(
              70,
              db.queryForObject(
                  "SELECT attempts FROM app.email_alert_budget WHERE singleton", Integer.class));
          assertFalse(privacyMail.sendOne());

          // Order B: alerts first (35 already sent today UTC), privacy gets only 35 of 40.
          db.update("DELETE FROM app.email_alert_default_schedule");
          SENT_MAILS.clear();
          digestSender.messages.clear();
          clock.instant = Instant.parse("2027-01-21T10:00:00Z");
          db.update(
              "UPDATE app.email_alert_budget SET utc_day=?, attempts=35, privacy_attempts=0,"
                  + " next_attempt_at='-infinity' WHERE singleton",
              LocalDate.of(2027, 1, 21));
          for (int i = 0; i < 40; i++) {
            Person u = createUser("cap-b" + i, false, false);
            acceptOnly20261225(u.id);
          }
          db.update("UPDATE app.privacy_mail_campaign SET state='running' WHERE singleton");
          for (int i = 0; i < 45; i++) privacyMail.sendOne();
          assertEquals(35, SENT_MAILS.size());
          assertEquals(
              70,
              db.queryForObject(
                  "SELECT attempts FROM app.email_alert_budget WHERE singleton", Integer.class));
          assertEquals(
              35,
              db.queryForObject(
                  "SELECT privacy_attempts FROM app.email_alert_budget WHERE singleton",
                  Integer.class));
          assertNull(publisher.claim());

          // India midnight (18:29 UTC -> 18:30 UTC): UTC day unchanged, cap MUST stay exhausted.
          clock.instant = Instant.parse("2027-01-22T18:29:00Z"); // 23:59 IST on Jan 22
          db.update(
              "UPDATE app.email_alert_budget SET utc_day=?, attempts=70, privacy_attempts=0,"
                  + " next_attempt_at='-infinity' WHERE singleton",
              LocalDate.of(2027, 1, 22));
          SENT_MAILS.clear();
          digestSender.messages.clear();
          Person istBorder = createUser("cap-ist", false, false);
          acceptOnly20261225(istBorder.id);
          Person alertBorder = createUser("cap-ist-al", true, true);
          db.update(
              "INSERT INTO app.email_alert_default_schedule(user_id,opted_in_at,next_check_at)"
                  + " VALUES (?,?,?)",
              alertBorder.id,
              Timestamp.from(Instant.parse("2027-01-01T00:00:00Z")),
              Timestamp.from(clock.instant().minus(Duration.ofMinutes(2))));
          assertFalse(privacyMail.sendOne());
          assertNull(publisher.claim());
          clock.instant =
              Instant.parse("2027-01-22T18:30:00Z"); // 00:00 IST on Jan 23 (still Jan 22 UTC)
          assertFalse(privacyMail.sendOne());
          assertNull(publisher.claim());
          assertEquals(0, SENT_MAILS.size());

          // UTC midnight (23:59 UTC -> 00:00 UTC): resets at 00:00 UTC, NOT before.
          clock.instant = Instant.parse("2027-01-22T23:59:00Z"); // 05:29 IST on Jan 23
          assertFalse(privacyMail.sendOne());
          clock.instant =
              Instant.parse("2027-01-23T00:00:00Z"); // 05:30 IST on Jan 23 (new UTC day)
          seedStrongJob(11);
          assertTrue(privacyMail.sendOne());
          assertEquals(1, SENT_MAILS.size());
          var alertAfterUtc = publisher.claim();
          assertNotNull(alertAfterUtc);
          publisher.dispatch(alertAfterUtc);
          assertEquals(1, digestSender.messages.size());
          assertEquals(
              2,
              db.queryForObject(
                  "SELECT attempts FROM app.email_alert_budget WHERE singleton", Integer.class));
          assertEquals(
              1,
              db.queryForObject(
                  "SELECT privacy_attempts FROM app.email_alert_budget WHERE singleton",
                  Integer.class));

          // Concurrent race at 69/70: at most one of alert and privacy may pass.
          db.update("DELETE FROM app.email_alert_default_schedule");
          SENT_MAILS.clear();
          digestSender.messages.clear();
          clock.instant = Instant.parse("2027-01-24T10:00:00Z");
          db.update(
              "UPDATE app.email_alert_budget SET utc_day=?, attempts=69, privacy_attempts=0,"
                  + " next_attempt_at='-infinity' WHERE singleton",
              LocalDate.of(2027, 1, 24));
          Person raceAlert = createUser("cap-race-al", true, true);
          db.update(
              "INSERT INTO app.email_alert_default_schedule(user_id,opted_in_at,next_check_at)"
                  + " VALUES (?,?,?)",
              raceAlert.id,
              Timestamp.from(Instant.parse("2027-01-01T00:00:00Z")),
              Timestamp.from(clock.instant().minus(Duration.ofMinutes(2))));
          seedStrongJob(12);
          Person racePriv = createUser("cap-race-pm", false, false);
          acceptOnly20261225(racePriv.id);
          var raceClaim = publisher.claim();
          assertNotNull(raceClaim);
          var ready = new java.util.concurrent.CountDownLatch(2);
          var go = new java.util.concurrent.CountDownLatch(1);
          var pool = java.util.concurrent.Executors.newFixedThreadPool(2);
          try {
            var f1 =
                pool.submit(
                    () -> {
                      ready.countDown();
                      try {
                        go.await();
                      } catch (InterruptedException e) {
                        Thread.currentThread().interrupt();
                      }
                      publisher.dispatch(raceClaim);
                    });
            var f2 =
                pool.submit(
                    () -> {
                      ready.countDown();
                      try {
                        go.await();
                      } catch (InterruptedException e) {
                        Thread.currentThread().interrupt();
                      }
                      privacyMail.sendOne();
                    });
            assertTrue(ready.await(5, java.util.concurrent.TimeUnit.SECONDS));
            go.countDown();
            f1.get(15, java.util.concurrent.TimeUnit.SECONDS);
            f2.get(15, java.util.concurrent.TimeUnit.SECONDS);
          } finally {
            pool.shutdownNow();
          }
          assertEquals(
              1,
              digestSender.messages.size() + SENT_MAILS.size(),
              "Combined concurrent sends past 69/70 must be exactly 1");
          assertEquals(
              70,
              db.queryForObject(
                  "SELECT attempts FROM app.email_alert_budget WHERE singleton", Integer.class));

          // Switch off keeps alerts at 10 per UTC day.
          switchOff();
          clock.instant = Instant.parse("2027-01-25T10:00:00Z");
          db.update(
              "UPDATE app.email_alert_budget SET utc_day=?, attempts=9,"
                  + " next_attempt_at='-infinity' WHERE singleton",
              LocalDate.of(2027, 1, 25));
          Person offAlert1 = createUser("cap-off1", true, true);
          Person offAlert2 = createUser("cap-off2", true, true);
          for (Person p : List.of(offAlert1, offAlert2)) {
            db.update(
                "INSERT INTO app.email_alert_preferences(user_id,opted_in_at,next_check_at)"
                    + " VALUES (?,?,?)",
                p.id,
                Timestamp.from(Instant.parse("2027-01-01T00:00:00Z")),
                Timestamp.from(clock.instant().minus(Duration.ofMinutes(2))));
          }
          var tenth = publisher.claim();
          assertNotNull(tenth);
          publisher.dispatch(tenth);
          clock.advance(Duration.ofMinutes(2));
          assertNull(publisher.claim());
        });
  }

  @Test
  void privacyMailClearRefusalPausesAndKeepsPersonWhileUnclearStaysUsedUpAcrossRestart()
      throws Exception {
    withIsolatedActiveUsers(
        () -> {
          switchOn();
          Person owner = createUser("ref-owner", true, true);
          var provider = new RecordedProvider();
          mailDelegate = provider.sender(RecordedProvider.settings());

          Person first = createUser("ref-u0", false, false);
          acceptOnly20261225(first.id);
          startCampaignAsOwner(owner);

          // Every status sendDigest treats as rejected keeps the person and pauses for 1 hour.
          for (int status : List.of(400, 401, 403, 422, 429)) {
            provider.status = status;
            provider.requests.clear();
            privacyMail.sendOne();
            assertEquals(1, provider.requests.size(), "status=" + status);
            assertEquals(
                0,
                db.queryForObject(
                    "SELECT count(*) FROM app.privacy_mail_deliveries WHERE user_id=?",
                    Integer.class,
                    first.id),
                "Rejected status " + status + " must keep person for later");
            assertEquals(
                0,
                ((Number) privacyMail.status().get("sentToday")).intValue(),
                "Rejected status " + status + " must not consume daily budget");
            var restarted = new PrivacyMailCampaign(accounts, settings, environment);
            provider.status = 200;
            provider.requests.clear();
            assertFalse(
                restarted.sendOne(),
                "Rejected status " + status + " must pause sending across restart");
            clock.advance(Duration.ofMinutes(59));
            assertFalse(
                restarted.sendOne(),
                "Rejected status " + status + " must still be paused at 59 minutes");
            clock.advance(Duration.ofMinutes(1));
            assertTrue(
                restarted.sendOne(), "Rejected status " + status + " must resume after 1 hour");
            assertEquals(1, provider.requests.size());
            assertEquals(
                "accepted",
                db.queryForObject(
                    "SELECT outcome FROM app.privacy_mail_deliveries WHERE user_id=?",
                    String.class,
                    first.id));
            // Remove delivery row only inside this test loop to re-test the remaining statuses.
            db.update("DELETE FROM app.privacy_mail_deliveries WHERE user_id=?", first.id);
            db.update(
                "UPDATE app.email_alert_budget SET utc_day='-infinity', attempts=0,"
                    + " privacy_attempts=0, next_attempt_at='-infinity' WHERE singleton");
            db.update(
                "UPDATE app.privacy_mail_campaign SET state='running', paused_until='-infinity'"
                    + " WHERE singleton");
          }

          // Unclear results (409 conflict, 500 server error, timeout) stay used up and are never
          // sent again even after restart and next UTC day.
          db.update(
              "INSERT INTO"
                  + " app.privacy_mail_deliveries(user_id,attempt_id,utc_day,reserved_at,outcome)"
                  + " VALUES (?,?,?,?,'accepted') ON CONFLICT (user_id) DO NOTHING",
              first.id,
              UUID.randomUUID(),
              LocalDate.ofInstant(clock.instant(), ZoneOffset.UTC),
              accounts.now());
          for (String mode : List.of("409", "500", "timeout")) {
            Person u = createUser("unc-" + mode, false, false);
            acceptOnly20261225(u.id);
            if ("timeout".equals(mode)) {
              var client = org.mockito.Mockito.mock(java.net.http.HttpClient.class);
              org.mockito.Mockito.when(
                      client.send(
                          org.mockito.ArgumentMatchers.any(HttpRequest.class),
                          org.mockito.ArgumentMatchers.any(HttpResponse.BodyHandler.class)))
                  .thenThrow(new java.net.http.HttpTimeoutException("simulated timeout"));
              var timeoutSender = new ResendEmailSender(RecordedProvider.settings());
              org.springframework.test.util.ReflectionTestUtils.setField(
                  timeoutSender, "client", client);
              mailDelegate = timeoutSender;
            } else {
              provider.status = Integer.parseInt(mode);
              mailDelegate = provider.sender(RecordedProvider.settings());
            }
            int beforeAttempts =
                db.queryForObject(
                    "SELECT CASE WHEN utc_day=? THEN attempts ELSE 0 END FROM"
                        + " app.email_alert_budget WHERE singleton",
                    Integer.class,
                    LocalDate.ofInstant(clock.instant(), ZoneOffset.UTC));
            privacyMail.sendOne();
            assertEquals(
                "failed",
                db.queryForObject(
                    "SELECT outcome FROM app.privacy_mail_deliveries WHERE user_id=?",
                    String.class,
                    u.id),
                "mode=" + mode);
            assertEquals(
                beforeAttempts + 1,
                db.queryForObject(
                    "SELECT CASE WHEN utc_day=? THEN attempts ELSE 0 END FROM"
                        + " app.email_alert_budget WHERE singleton",
                    Integer.class,
                    LocalDate.ofInstant(clock.instant(), ZoneOffset.UTC)),
                "Unclear mode " + mode + " must stay used up");
            // Restart and advance past 1 hour and into next UTC day: never sent again.
            mailDelegate = provider.sender(RecordedProvider.settings());
            provider.status = 200;
            provider.requests.clear();
            var restarted = new PrivacyMailCampaign(accounts, settings, environment);
            clock.advance(Duration.ofDays(1));
            restarted.sendOne();
            assertEquals(0, provider.requests.size(), "Unclear mode " + mode + " must never retry");
            db.update("UPDATE app.privacy_mail_campaign SET state='running' WHERE singleton");
          }
        });
  }

  @Test
  void secondAcceptanceKeepsDefaultAlertsEvenAfterPriorAlertMails() throws Exception {
    switchOn();
    Person p = createUser("al-reaccept", false, true);
    acceptOnly20261225(p.id);
    assertEquals(
        200, send("POST", "/api/auth/accept", p.token, "{\"accepted\":true}").statusCode());
    assertEquals(
        1,
        db.queryForObject(
            "SELECT count(*) FROM app.email_alert_default_schedule WHERE user_id=?",
            Integer.class,
            p.id));
    // Simulate that the person already received default alert mails.
    db.update(
        "INSERT INTO app.email_alert_deliveries(id,user_id,ist_day,reserved_at,outcome)"
            + " VALUES (?,?,?,?,'accepted')",
        UUID.randomUUID(),
        p.id,
        Jobs.istDay(clock.instant()),
        accounts.now());
    db.update(
        "INSERT INTO jobs.email_delivery_events(account_id,type,provider_message_id,status,at)"
            + " VALUES (?,'digest',NULL,'accepted',?)",
        p.id,
        accounts.now());
    // Accept another new version.
    Consent.reaccept(
        accounts, p.token, Consent.PUBLIC_PROFILES_TERMS, Consent.PUBLIC_PROFILES_PRIVACY);
    emailAlerts.startDefault(p.id);
    var choiceRows =
        db.queryForList(
            "SELECT choice FROM app.email_alert_choices WHERE user_id=?", String.class, p.id);
    assertTrue(
        choiceRows.isEmpty() || !"off".equals(choiceRows.getFirst()),
        "Default-schedule account must not be flipped to off on second acceptance");
    assertEquals(
        1,
        db.queryForObject(
            "SELECT count(*) FROM app.email_alert_default_schedule WHERE user_id=?",
            Integer.class,
            p.id));
    var state = json(send("GET", "/api/account/email-alerts", p.token, null));
    assertTrue(state.path("enabled").asBoolean());
    assertEquals("unset", state.path("choice").asString());

    // Contrast: someone who explicitly turned alerts off stays off on second acceptance.
    Person offUser = createUser("al-reaccept-off", false, true);
    acceptOnly20261225(offUser.id);
    assertEquals(
        200, send("POST", "/api/auth/accept", offUser.token, "{\"accepted\":true}").statusCode());
    assertEquals(
        200,
        send("PUT", "/api/account/email-alerts", offUser.token, "{\"version\":0,\"enabled\":false}")
            .statusCode());
    Consent.reaccept(
        accounts, offUser.token, Consent.PUBLIC_PROFILES_TERMS, Consent.PUBLIC_PROFILES_PRIVACY);
    assertEquals(
        "off",
        db.queryForObject(
            "SELECT choice FROM app.email_alert_choices WHERE user_id=?",
            String.class,
            offUser.id));
  }

  @Test
  void twentyIneligibleCandidatesAtHeadDoNotStarveEligibleUser() throws Exception {
    switchOn();
    var ineligibleIds = new ArrayList<Long>();
    for (int i = 0; i < 20; i++) {
      Person u = createUser("head-" + i, true, true);
      ineligibleIds.add(u.id);
      db.update(
          "INSERT INTO app.email_alert_default_schedule(user_id,opted_in_at,next_check_at)"
              + " VALUES (?,?,?)",
          u.id,
          Timestamp.from(clock.instant().minus(Duration.ofDays(3))),
          Timestamp.from(clock.instant().minus(Duration.ofDays(2))));
    }
    Person eligible = createUser("head-ok", true, true);
    db.update(
        "INSERT INTO app.email_alert_default_schedule(user_id,opted_in_at,next_check_at)"
            + " VALUES (?,?,?)",
        eligible.id,
        Timestamp.from(clock.instant().minus(Duration.ofDays(2))),
        Timestamp.from(clock.instant().minus(Duration.ofDays(1))));
    alertEntitlementRule = id -> id == eligible.id;

    var claim = publisher.claim();
    assertNotNull(claim, "Eligible user behind 20 ineligible users must still be claimed");
    assertEquals(eligible.id, claim.user());
    // Ineligible users examined ahead of eligible must have been moved past now.
    for (long id : ineligibleIds) {
      Timestamp next =
          db.queryForObject(
              "SELECT next_check_at FROM app.email_alert_default_schedule WHERE user_id=?",
              Timestamp.class,
              id);
      assertTrue(
          next.toInstant().isAfter(clock.instant()), "user " + id + " was not moved forward");
    }
  }

  @Test
  void switchOffMatchesMainForConsentCompleteAndStepUpOrder() throws Exception {
    switchOff();
    // Consent.complete must reject an older privacy version than live Consent.PRIVACY.
    Person u = createUser("off-old-priv", false, false);
    UUID flowId = UUID.randomUUID();
    db.update(
        """
        INSERT INTO app.auth_flows(
          id, preauth_hash, kind, stage, email, username, created_at, expires_at,
          accepted_terms, accepted_privacy, accepted_at)
        VALUES (?,?,?,?,?,?,?,?,?,?,?)
        """,
        flowId,
        "pp-hash-" + flowId,
        "signup",
        "verify",
        u.email,
        u.username,
        accounts.now(),
        Timestamp.from(clock.instant().plus(Duration.ofMinutes(10))),
        Consent.TERMS,
        Consent.PRIVACY.minusDays(1),
        accounts.now());
    var err =
        assertThrows(
            ApiError.class,
            () ->
                accounts.transaction(
                    () -> {
                      Consent.complete(accounts, u.id, flowId);
                      return null;
                    }));
    assertEquals(409, err.status);
    assertEquals("acceptance_required", err.code);

    // Exact live version succeeds.
    db.update("UPDATE app.auth_flows SET accepted_privacy=? WHERE id=?", Consent.PRIVACY, flowId);
    accounts.transaction(
        () -> {
          Consent.complete(accounts, u.id, flowId);
          return null;
        });

    // AccountStepUp.email and verify check purpose/method before session when switch is off.
    var emailErr =
        assertThrows(ApiError.class, () -> stepUp.email("bad-token", "bogus", "127.0.0.1"));
    assertEquals(400, emailErr.status);
    assertEquals("invalid_purpose", emailErr.code);

    var verifyPurposeErr =
        assertThrows(
            ApiError.class,
            () -> stepUp.verify("bad-token", "bogus", "email", "123456", "127.0.0.1"));
    assertEquals(400, verifyPurposeErr.status);
    assertEquals("invalid_purpose", verifyPurposeErr.code);

    var verifyMethodErr =
        assertThrows(
            ApiError.class,
            () -> stepUp.verify("bad-token", "delete", "bogus", "123456", "127.0.0.1"));
    assertEquals(400, verifyMethodErr.status);
    assertEquals("invalid_method", verifyMethodErr.code);

    // Switch on still refuses a pending account with 403 consent_required before validation.
    switchOn();
    Person pending = createUser("on-pend-su", false, true);
    acceptOnly20261225(pending.id);
    var onErr =
        assertThrows(ApiError.class, () -> stepUp.email(pending.token, "bogus", "127.0.0.1"));
    assertEquals(403, onErr.status);
    assertEquals("consent_required", onErr.code);
  }

  @Test
  void publicReadSqlWithholdsTextSwitchesAndFileKeyWhenNotVisible() throws Exception {
    switchOn();
    Person visible = createUser("sql-vis", true, true);
    UUID visResume =
        storeResume(visible.id, "%PDF visible".getBytes(), "application/pdf", "stored");
    db.update(
        "INSERT INTO app.profile_visibility(user_id,version,page_public,show_phone,show_email,"
            + "show_city,show_links,show_resume,public_resume_id,updated_at)"
            + " VALUES (?,1,true,true,true,true,true,true,?,?)",
        visible.id,
        visResume,
        accounts.now());

    Person hidden = createUser("sql-hid", true, true);
    UUID hidResume = storeResume(hidden.id, "%PDF hidden".getBytes(), "application/pdf", "stored");
    db.update(
        "INSERT INTO app.profile_visibility(user_id,version,page_public,show_phone,show_email,"
            + "show_city,show_links,show_resume,public_resume_id,updated_at)"
            + " VALUES (?,1,false,true,true,true,true,true,?,?)",
        hidden.id,
        hidResume,
        accounts.now());

    Person pending = createUser("sql-pend", false, true);
    acceptOnly20261225(pending.id);
    UUID pendResume =
        storeResume(pending.id, "%PDF pending".getBytes(), "application/pdf", "stored");
    db.update(
        "INSERT INTO app.profile_visibility(user_id,version,page_public,show_phone,show_email,"
            + "show_city,show_links,show_resume,public_resume_id,updated_at)"
            + " VALUES (?,1,true,true,true,true,true,true,?,?)",
        pending.id,
        pendResume,
        accounts.now());

    Person suspended = createUser("sql-susp", true, true);
    UUID suspResume =
        storeResume(suspended.id, "%PDF suspended".getBytes(), "application/pdf", "stored");
    db.update(
        "INSERT INTO app.profile_visibility(user_id,version,page_public,show_phone,show_email,"
            + "show_city,show_links,show_resume,public_resume_id,updated_at)"
            + " VALUES (?,1,true,true,true,true,true,true,?,?)",
        suspended.id,
        suspResume,
        accounts.now());
    db.update(
        "INSERT INTO jobs.admin_suspensions(account_id,reason,until,suspended_by,suspended_at)"
            + " VALUES (?,?,NULL,?,?)",
        suspended.id,
        "Test suspension",
        suspended.id,
        accounts.now());

    Person adminOnly = createUser("sql-owner", true, true);
    owner(adminOnly.id);
    UUID ownerResume =
        storeResume(adminOnly.id, "%PDF owner".getBytes(), "application/pdf", "stored");
    db.update(
        "INSERT INTO app.profile_visibility(user_id,version,page_public,show_phone,show_email,"
            + "show_city,show_links,show_resume,public_resume_id,updated_at)"
            + " VALUES (?,1,true,true,true,true,true,true,?,?)",
        adminOnly.id,
        ownerResume,
        accounts.now());

    Timestamp now = Timestamp.from(clock.instant());
    String zero = "00000000-0000-0000-0000-000000000000";
    long excluded = accounts.excludedOwner();
    for (String name :
        List.of(
            hidden.username, pending.username, suspended.username, adminOnly.username, "pp-none")) {
      var row =
          db.queryForMap(
              PublicProfiles.PUBLIC_READ_SQL,
              excluded,
              now,
              Consent.PUBLIC_PROFILES_TERMS,
              Consent.PUBLIC_PROFILES_PRIVACY,
              Consent.PUBLIC_PROFILES_TERMS,
              Consent.PUBLIC_PROFILES_PRIVACY,
              name,
              zero);
      assertEquals(false, row.get("visible"), name);
      assertNull(row.get("username"), name);
      assertNull(row.get("full_name"), name);
      assertNull(row.get("document_json"), name + " must not return profile text");
      assertEquals(false, row.get("show_phone"), name);
      assertEquals(false, row.get("show_email"), name);
      assertEquals(false, row.get("show_city"), name);
      assertEquals(false, row.get("show_links"), name);
      assertEquals(false, row.get("show_resume"), name);
      assertNull(row.get("resume_object_key"), name + " must not return resume file key");
      assertNull(row.get("resume_media_type"), name);
    }

    var visRow =
        db.queryForMap(
            PublicProfiles.PUBLIC_READ_SQL,
            excluded,
            now,
            Consent.PUBLIC_PROFILES_TERMS,
            Consent.PUBLIC_PROFILES_PRIVACY,
            Consent.PUBLIC_PROFILES_TERMS,
            Consent.PUBLIC_PROFILES_PRIVACY,
            visible.username,
            zero);
    assertEquals(true, visRow.get("visible"));
    assertNotNull(visRow.get("document_json"));
    assertEquals(true, visRow.get("show_phone"));
    assertEquals(true, visRow.get("show_resume"));
    assertNotNull(visRow.get("resume_object_key"));
  }

  @Test
  void adminOverviewAlertsCountIncludesDefaultsOnceWhenOnAndLegacyWhenOff() throws Exception {
    switchOff();
    Person owner = createUser("ov-owner", true, true);
    owner(owner.id);
    String admin = AdminTestSessions.mint(db, accounts, owner.token);
    var beforeOffRes = send("GET", "/api/admin/overview", owner.token, admin, null, Map.of());
    assertEquals(200, beforeOffRes.statusCode(), beforeOffRes.body());
    long baseOff = json(beforeOffRes).path("accounts").path("alerts").asLong();

    Person explicitOnly = createUser("ov-exp", true, true);
    Person defaultOnly = createUser("ov-def", true, true);
    Person both = createUser("ov-both", true, true);
    Person turnedOff = createUser("ov-off", true, true);
    for (Person p : List.of(explicitOnly, both)) {
      db.update(
          "INSERT INTO app.email_alert_preferences(user_id,opted_in_at,next_check_at)"
              + " VALUES (?,?,?)",
          p.id,
          accounts.now(),
          accounts.now());
    }
    for (Person p : List.of(owner, defaultOnly, both, turnedOff)) {
      db.update(
          "INSERT INTO app.email_alert_default_schedule(user_id,opted_in_at,next_check_at)"
              + " VALUES (?,?,?)",
          p.id,
          accounts.now(),
          accounts.now());
    }
    db.update(
        "INSERT INTO app.email_alert_choices(user_id,version,choice,updated_at)"
            + " VALUES (?,1,'off',?)",
        turnedOff.id,
        accounts.now());

    // Switch off: only explicit preferences counted (explicitOnly + both = 2).
    var afterOffRes = send("GET", "/api/admin/overview", owner.token, admin, null, Map.of());
    assertEquals(200, afterOffRes.statusCode(), afterOffRes.body());
    assertEquals(2, json(afterOffRes).path("accounts").path("alerts").asLong() - baseOff);

    // Switch on: grant owner the updated consent first, then verify explicit + default once per
    // person, excluding owner and choice='off' (= 3).
    switchOn();
    db.update(
        "INSERT INTO app.account_privacy_consent(user_id,terms_version,privacy_version,"
            + "accepted_at,method) VALUES (?,?,?,?,'password') ON CONFLICT DO NOTHING",
        owner.id,
        Consent.PUBLIC_PROFILES_TERMS,
        Consent.PUBLIC_PROFILES_PRIVACY,
        accounts.now());
    var afterOnRes = send("GET", "/api/admin/overview", owner.token, admin, null, Map.of());
    assertEquals(200, afterOnRes.statusCode(), afterOnRes.body());
    assertEquals(3, json(afterOnRes).path("accounts").path("alerts").asLong() - baseOff);
  }

  @Test
  void publicLimiterBoundsPerIpAndTotal() {
    var limiter = new PublicProfiles.Limiter(2, 3);
    long at = 1_800_000_005L;
    limiter.admit("1.1.1.1", at);
    limiter.admit("1.1.1.1", at);
    assertEquals(429, assertThrows(ApiError.class, () -> limiter.admit("1.1.1.1", at)).status);
    limiter.admit("2.2.2.2", at);
    assertEquals(429, assertThrows(ApiError.class, () -> limiter.admit("3.3.3.3", at)).status);
    limiter.admit("1.1.1.1", at + 60);

    // IPv6 counted by /64 prefix; IPv4-mapped IPv6 counted like IPv4.
    var ipLimiter = new PublicProfiles.Limiter(2, 100);
    ipLimiter.admit("2001:db8:0:1::1", at);
    ipLimiter.admit("2001:0db8:0000:0001:ffff:ffff:ffff:ffff", at);
    assertEquals(
        429, assertThrows(ApiError.class, () -> ipLimiter.admit("2001:db8:0:1::42", at)).status);
    ipLimiter.admit("2001:db8:0:2::1", at);

    ipLimiter.admit("192.0.2.1", at);
    ipLimiter.admit("::ffff:192.0.2.1", at);
    assertEquals(
        429,
        assertThrows(ApiError.class, () -> ipLimiter.admit("0:0:0:0:0:ffff:c000:0201", at)).status);
    ipLimiter.admit("192.0.2.2", at);
  }

  private static void crawlerSql(String sql) throws Exception {
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var s = c.createStatement()) {
      s.executeUpdate(sql);
    }
  }

  private void seedStrongJob(int offset) throws Exception {
    long id = JOB_BASE + offset;
    var companies = new HashMap<String, Long>();
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"))) {
      JobSeed.insert(
          c,
          companies,
          JobSeed.job(
              id,
              "Backend Engineer " + offset,
              COMPANY,
              "software_it",
              "Bengaluru",
              "full-time",
              1,
              3,
              clock.instant().minus(Duration.ofSeconds(10)).toString(),
              "https://syntheticpublicprofile.example/jobs/" + id,
              null));
      try (var ps =
          c.prepareStatement(
              """
              UPDATE jobs.jobs SET first_seen_at=?,work_mode='hybrid',subdomains='{backend}',
                seniority='mid',details=?::jsonb WHERE id=?
              """)) {
        ps.setTimestamp(1, Timestamp.from(clock.instant().minus(Duration.ofSeconds(10))));
        ps.setString(
            2,
            Profiles.JSON.writeValueAsString(
                Map.of(
                    "work_mode",
                    Map.of("value", "hybrid", "source", "api", "confidence", "high"),
                    "skills_required",
                    Map.of("value", List.of("Java", "Go", "PostgreSQL", "Docker", "Linux")),
                    "skills_preferred",
                    Map.of("value", List.of()))));
        ps.setLong(3, id);
        ps.executeUpdate();
      }
    }
  }
}
