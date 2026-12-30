package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import com.nimbusds.jose.util.JSONObjectUtils;
import jakarta.servlet.http.Cookie;
import java.net.URI;
import java.net.http.*;
import java.sql.Timestamp;
import java.time.*;
import java.util.*;
import org.junit.jupiter.api.*;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.web.server.LocalServerPort;
import org.springframework.core.env.ConfigurableEnvironment;
import org.springframework.core.env.MapPropertySource;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.mock.web.MockHttpServletRequest;

/**
 * Admin suite against Postgres. Each admin route is checked for the owner, every staff role and an
 * account with no grant.
 */
class AdminSuiteIntegrationTest extends JobsIntegrationSupport {
  static final String MARKER = "n247marker9f3c";
  static final String REASON = "matrix coverage reason";

  @LocalServerPort int port;
  @Autowired Accounts accounts;
  @Autowired JdbcTemplate db;
  @Autowired ConfigurableEnvironment environment;
  @Autowired AdminGuard guard;
  @Autowired AdminSuite suite;
  @Autowired AdminFlags flags;
  @Autowired AdminCatalog catalog;
  @Autowired AuthFlows flows;
  @Autowired AlertPublisher publisher;
  @Autowired UsageActivity usage;
  @Autowired Totp totp;
  final Map<String, Object> ownerProperties = new HashMap<>();
  final HttpClient http =
      HttpClient.newBuilder().followRedirects(HttpClient.Redirect.NEVER).build();
  final Map<String, Actor> actors = new LinkedHashMap<>();
  long targetId;
  UUID approvalId;

  @BeforeEach
  void prepare() {
    if (environment.getPropertySources().get("admin-suite-test") == null)
      environment
          .getPropertySources()
          .addFirst(new MapPropertySource("admin-suite-test", ownerProperties));
    ownerProperties.clear();
    cleanup();
    targetId = user("target");
    ConsentFixture.accepted(accounts, targetId);
    plant(targetId);
    long owner = user("owner");
    own(owner);
    actors.put("owner", actor("owner", owner, null));
    for (String role : List.of("support", "privacy", "catalog"))
      actors.put(role, actor(role, user(role), role));
    actors.put("crawl_ops", actor("crawl_ops", user("crawlops"), "crawl_ops"));
    actors.put("none", actor("none", user("none"), null));
    ConsentFixture.accepted(accounts, user("invitee"));
    approvalId = UUID.randomUUID();
    db.update(
        """
        INSERT INTO jobs.admin_approvals(id, type, payload, payload_sha256, status, proposed_by, expires_at)
        VALUES (?, 'catalog_bulk_change', CAST(? AS jsonb), ?, 'pending', ?, ?)
        """,
        approvalId,
        "{\"action\":\"hide\"}",
        "abc",
        owner,
        Timestamp.from(clock.instant().plus(Duration.ofDays(7))));
  }

  @AfterEach
  void restore() {
    try {
      cleanup();
    } finally {
      ownerProperties.clear();
      System.clearProperty(OwnerId.PROPERTY);
      clock.reset();
    }
  }

  private Map<String, Object> crawlStatus() throws Exception {
    var ops = actors.get("crawl_ops");
    var response = send("GET", "/api/admin/crawl/status", ops.session, null, ops.admin);
    assertEquals(200, response.statusCode(), response.body());
    return JSONObjectUtils.parse(response.body());
  }

  @Test
  void liveBoardsUseOnlyEnabledReadsAfterTheSavedTrial() throws Exception {
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var s = c.createStatement()) {
      try {
        s.execute(
            """
            INSERT INTO jobs.companies(name, domain, india_based)
            VALUES ('Progress Fixture', 'progress.example', true);
            INSERT INTO jobs.crawl_runs(started_at, finished_at, boards_ok, boards_failed, notes)
            VALUES (now()-interval '1 minute', now(), 4, 1, 'progress-fixture');
            INSERT INTO jobs.boards(company_id, platform, token, enabled, last_run_at)
            SELECT id, 'greenhouse', 'progress-' || n, n <= 3000, now()
            FROM jobs.companies CROSS JOIN generate_series(1,3001) n
            WHERE domain='progress.example';
            INSERT INTO jobs.catalog_leases VALUES
              ('00000000-0000-0000-0000-000000000101', now()+interval '5 minutes'),
              ('00000000-0000-0000-0000-000000000102', now()-interval '1 minute')
            """);
        var start = crawlStatus();
        assertEquals(true, start.get("running"));
        assertEquals(5, ((Number) start.get("boardsDone")).intValue());
        assertNotNull(start.get("lastFinishedAt"));
        assertEquals(start.get("updatedAt"), start.get("lastFinishedAt"));
        assertTrue(((Number) start.get("boardsTotal")).intValue() >= 3000);
        assertEquals(0, ((Number) start.get("currentBoardsDone")).intValue());
        s.execute(
            """
            UPDATE jobs.boards SET last_run_at=now()
            WHERE token IN ('progress-1','progress-2','progress-3001')
            """);
        assertEquals(2, ((Number) crawlStatus().get("currentBoardsDone")).intValue());
        s.execute(
            """
            UPDATE jobs.catalog_leases SET expires_at=now()+interval '5 minutes'
            WHERE run_id='00000000-0000-0000-0000-000000000102'
            """);
        var overlap = crawlStatus();
        assertEquals(true, overlap.get("running"));
        assertNull(overlap.get("currentBoardsDone"));
        s.execute(
            """
            UPDATE jobs.catalog_leases SET expires_at=now()-interval '1 second'
            WHERE run_id IN
              ('00000000-0000-0000-0000-000000000101','00000000-0000-0000-0000-000000000102')
            """);
        var expired = crawlStatus();
        assertEquals(false, expired.get("running"));
        assertNull(expired.get("currentBoardsDone"));
        assertEquals(5, ((Number) expired.get("boardsDone")).intValue());
      } finally {
        s.execute(
            """
            DELETE FROM jobs.catalog_leases WHERE run_id IN
              ('00000000-0000-0000-0000-000000000101','00000000-0000-0000-0000-000000000102');
            DELETE FROM jobs.boards WHERE company_id IN
              (SELECT id FROM jobs.companies WHERE domain='progress.example');
            DELETE FROM jobs.companies WHERE domain='progress.example';
            DELETE FROM jobs.crawl_runs WHERE notes='progress-fixture'
            """);
      }
      var idle = crawlStatus();
      assertEquals(false, idle.get("running"));
      assertNull(idle.get("currentBoardsDone"));
    }
  }

  @Test
  void permissionMatrixCoversEveryAdminRoute() throws Exception {
    var signedOut = send("GET", "/api/admin/staff", null, null);
    assertEquals(401, signedOut.statusCode());
    assertEquals("signed_out", code(signedOut));

    var noMode = send("GET", "/api/admin/overview", actors.get("owner").session, null);
    assertEquals(401, noMode.statusCode());
    assertEquals("admin_mode_required", code(noMode));

    long missing = 9_000_000_000L;
    String json = "{\"reason\":\"" + REASON + "\"}";
    var probes =
        List.of(
            new Probe("session", "GET", "/api/admin/session", null, all()),
            new Probe("open", "POST", "/api/admin/session", "{\"code\":\"000000\"}", all()),
            new Probe("step", "POST", "/api/admin/session/step-up", "{\"code\":\"000000\"}", all()),
            new Probe("sessions", "GET", "/api/admin/sessions", null, owner()),
            new Probe(
                "revoke-admin",
                "DELETE",
                "/api/admin/sessions/" + UUID.randomUUID(),
                json,
                owner()),
            new Probe("backup", "POST", "/api/admin/backup-codes", "{}", owner()),
            new Probe("overview", "GET", "/api/admin/overview", null, owner()),
            new Probe(
                "summary",
                "GET",
                "/api/admin/summary",
                null,
                Set.of("owner", "support", "privacy", "catalog", "crawl_ops")),
            new Probe("staff", "GET", "/api/admin/staff", null, owner()),
            new Probe(
                "invite",
                "POST",
                "/api/admin/staff/invites",
                "{\"email\":\"suite-invitee@example.test\",\"roles\":[\"catalog\"],\"reason\":\""
                    + REASON
                    + "\"}",
                owner()),
            new Probe(
                "cancel-invite",
                "DELETE",
                "/api/admin/staff/invites/" + UUID.randomUUID(),
                json,
                owner()),
            new Probe(
                "accept",
                "POST",
                "/api/admin/staff/invites/accept",
                "{\"token\":\"missing-token\"}",
                all()),
            new Probe(
                "roles",
                "PUT",
                "/api/admin/staff/" + missing + "/roles",
                "{\"roles\":[\"support\"],\"reason\":\"" + REASON + "\"}",
                owner()),
            new Probe("remove", "DELETE", "/api/admin/staff/" + missing, json, owner()),
            new Probe("audit", "GET", "/api/admin/audit", null, owner()),
            new Probe("export", "GET", "/api/admin/audit/export.csv", null, owner()),
            new Probe("approvals", "GET", "/api/admin/approvals", null, all()),
            new Probe("approval", "GET", "/api/admin/approvals/" + approvalId, null, owner()),
            new Probe(
                "approve",
                "POST",
                "/api/admin/approvals/" + approvalId + "/approve",
                json,
                owner()),
            new Probe("controls", "GET", "/api/admin/controls", null, owner()),
            new Probe(
                "control",
                "PUT",
                "/api/admin/controls/digest_scheduled",
                "{\"paused\":false,\"reason\":\"" + REASON + "\"}",
                owner()),
            new Probe("settings", "GET", "/api/admin/settings", null, owner()),
            new Probe(
                "setting",
                "PUT",
                "/api/admin/settings/digest.enabled",
                "{\"value\":true,\"reason\":\"" + REASON + "\"}",
                owner()),
            new Probe(
                "announcements",
                "GET",
                "/api/admin/announcements",
                null,
                Set.of("owner", "support")),
            new Probe(
                "draft",
                "POST",
                "/api/admin/announcements",
                "{\"text\":\"Suite notice\",\"reason\":\"" + REASON + "\"}",
                Set.of("owner", "support")),
            new Probe(
                "submit",
                "POST",
                "/api/admin/announcements/" + UUID.randomUUID() + "/submit",
                json,
                Set.of("owner", "support")),
            new Probe(
                "end",
                "POST",
                "/api/admin/announcements/" + UUID.randomUUID() + "/end",
                json,
                owner()),
            new Probe(
                "lookup",
                "GET",
                "/api/admin/accounts/lookup?email=suite-target@example.test",
                null,
                Set.of("owner", "support")),
            new Probe(
                "events",
                "GET",
                "/api/admin/accounts/" + targetId + "/email-events",
                null,
                Set.of("owner", "support")),
            new Probe(
                "resend",
                "POST",
                "/api/admin/accounts/" + targetId + "/verification/resend",
                json,
                Set.of("owner", "support")),
            new Probe(
                "revoke",
                "POST",
                "/api/admin/accounts/" + targetId + "/sessions/revoke",
                json,
                Set.of("owner", "support")),
            new Probe(
                "suspend",
                "POST",
                "/api/admin/accounts/" + targetId + "/suspend",
                json,
                Set.of("owner", "support")),
            new Probe(
                "restore",
                "POST",
                "/api/admin/accounts/" + targetId + "/restore",
                json,
                Set.of("owner", "support")),
            new Probe("invites", "GET", "/api/admin/invites", null, Set.of("owner", "support")),
            new Probe(
                "pilot",
                "POST",
                "/api/admin/invites",
                "{\"expiresInDays\":7,\"reason\":\"" + REASON + "\"}",
                Set.of("owner", "support")),
            new Probe(
                "revoke-pilot",
                "DELETE",
                "/api/admin/invites/" + UUID.randomUUID(),
                json,
                Set.of("owner", "support")),
            new Probe(
                "privacy",
                "GET",
                "/api/admin/privacy-requests",
                null,
                Set.of("owner", "support", "privacy")),
            new Probe(
                "record",
                "POST",
                "/api/admin/privacy-requests",
                "{\"accountId\":"
                    + targetId
                    + ",\"type\":\"other\",\"channel\":\"email\",\"note\":\"a note\",\"reason\":\""
                    + REASON
                    + "\"}",
                Set.of("owner", "support")),
            new Probe(
                "fulfil",
                "POST",
                "/api/admin/privacy-requests/" + UUID.randomUUID() + "/fulfil",
                json,
                Set.of("owner", "privacy")),
            new Probe("catalog-jobs", "GET", "/api/admin/catalog/jobs", null, catalog()),
            new Probe("catalog-job", "GET", "/api/admin/catalog/jobs/9000000001", null, catalog()),
            new Probe("hide", "POST", "/api/admin/catalog/jobs/9000000001/hide", json, catalog()),
            new Probe(
                "restore-job",
                "POST",
                "/api/admin/catalog/jobs/9000000001/restore",
                json,
                catalog()),
            new Probe(
                "override",
                "PUT",
                "/api/admin/catalog/jobs/9000000001/apply-override",
                "{\"url\":\"https://evil.example/apply\",\"evidenceUrl\":\"https://evil.example/evidence\",\"reason\":\""
                    + REASON
                    + "\"}",
                catalog()),
            new Probe(
                "clear-override",
                "DELETE",
                "/api/admin/catalog/jobs/9000000001/apply-override",
                json,
                catalog()),
            new Probe("boards", "GET", "/api/admin/catalog/boards", null, catalog()),
            new Probe("board", "GET", "/api/admin/catalog/boards/9000000001", null, catalog()),
            new Probe(
                "quarantine",
                "POST",
                "/api/admin/catalog/boards/9000000001/quarantine",
                json,
                catalog()),
            new Probe(
                "release-board",
                "POST",
                "/api/admin/catalog/boards/9000000001/release",
                json,
                catalog()),
            new Probe("reports", "GET", "/api/admin/catalog/reports", null, catalog()),
            new Probe(
                "resolve",
                "POST",
                "/api/admin/catalog/reports/" + UUID.randomUUID() + "/resolve",
                "{\"resolution\":\"dismissed\",\"reason\":\"" + REASON + "\"}",
                catalog()),
            new Probe("staged", "GET", "/api/admin/catalog/staged-sources", null, catalog()),
            new Probe(
                "stage",
                "POST",
                "/api/admin/catalog/staged-sources",
                "{\"reason\":\"" + REASON + "\"}",
                catalog()),
            new Probe(
                "submit-staged",
                "POST",
                "/api/admin/catalog/staged-sources/9000000001/submit",
                json,
                catalog()),
            new Probe(
                "bulk",
                "POST",
                "/api/admin/catalog/bulk",
                "{\"action\":\"hide\",\"targets\":[],\"reason\":\"" + REASON + "\"}",
                catalog()),
            new Probe("crawl-status", "GET", "/api/admin/crawl/status", null, crawlOps()),
            new Probe("runs", "GET", "/api/admin/crawl/runs", null, crawlOps()),
            new Probe("run", "GET", "/api/admin/crawl/runs/9000000001", null, crawlOps()),
            new Probe("crawl-requests", "GET", "/api/admin/crawl/requests", null, crawlOps()),
            new Probe(
                "retry",
                "POST",
                "/api/admin/crawl/requests",
                "{\"type\":\"retry_board\",\"boardId\":\"9000000001\",\"reason\":\""
                    + REASON
                    + "\"}",
                crawlOps()),
            new Probe(
                "cancel-crawl",
                "POST",
                "/api/admin/crawl/requests/9000000001/cancel",
                json,
                crawlOps()),
            new Probe("profiles", "GET", "/api/admin/profiles", null, owner()),
            new Probe(
                "profile-detail",
                "GET",
                "/api/admin/profiles/" + targetId + "?reason=support",
                null,
                owner()));
    for (var probe : probes)
      for (var actor : actors.values()) {
        var response = send(probe.method, probe.path, actor.session, probe.json, actor.admin);
        if (probe.allowed.contains(actor.role))
          assertTrue(
              Set.of(200, 204, 400, 409, 422).contains(response.statusCode()),
              probe.name + " " + actor.role + " " + response.statusCode() + " " + response.body());
        else {
          assertEquals(
              403, response.statusCode(), probe.name + " " + actor.role + " " + response.body());
          assertEquals("forbidden", code(response), probe.name + " " + actor.role);
        }
      }

    var owner = actors.get("owner");
    var self =
        send(
            "PUT",
            "/api/admin/staff/" + owner.id + "/roles",
            owner.session,
            "{\"roles\":[\"support\"],\"reason\":\"" + REASON + "\"}",
            owner.admin);
    assertEquals(403, self.statusCode());
    assertEquals("forbidden", code(self));
    var support = actors.get("support");
    var staffTarget =
        send(
            "POST",
            "/api/admin/accounts/" + owner.id + "/suspend",
            support.session,
            "{\"reason\":\"" + REASON + "\"}",
            support.admin);
    assertEquals(403, staffTarget.statusCode());
    assertEquals("forbidden", code(staffTarget));

    var closed =
        send(
            "DELETE",
            "/api/admin/session",
            actors.get("none").session,
            "{}",
            actors.get("none").admin);
    assertEquals(200, closed.statusCode(), closed.body());
    var after =
        send("GET", "/api/admin/staff", actors.get("none").session, null, actors.get("none").admin);
    assertEquals(401, after.statusCode());
    assertEquals("admin_mode_required", code(after));
  }

  @Test
  void auditRollsBackWithTheChangeAndKeepsDenials() {
    var owner = actors.get("owner");
    String reason = "rollback this settings write now";
    var request = adminRequest("PUT", "/api/admin/settings/announcements.enabled", owner);
    assertThrows(
        RuntimeException.class,
        () ->
            accounts.transaction(
                () -> {
                  suite.setSetting(
                      request, "announcements.enabled", Map.of("value", false, "reason", reason));
                  throw new RuntimeException("rollback");
                }));
    assertEquals(
        0,
        db.queryForObject(
            "SELECT count(*) FROM jobs.admin_settings WHERE key='announcements.enabled'",
            Integer.class));
    assertEquals(
        0,
        db.queryForObject(
            "SELECT count(*) FROM jobs.admin_audit_events WHERE reason=? AND outcome='ok'",
            Integer.class,
            reason));

    var denied = adminRequest("GET", "/api/admin/staff", owner);
    denied.setCookies(new Cookie("__Host-naukri247_session", owner.session));
    assertThrows(
        ApiError.class,
        () ->
            accounts.transaction(
                () -> {
                  guard.authorize(denied, "staff.manage", false, "staff.list.rollback-probe");
                  return null;
                }));
    assertEquals(
        1,
        db.queryForObject(
            """
            SELECT count(*) FROM jobs.admin_audit_events
            WHERE actor_account_id=? AND action='staff.list.rollback-probe' AND outcome='denied'
            """,
            Integer.class,
            owner.id));
  }

  @Test
  void timeoutsStepUpLockoutCascadeAndSuspension() throws Exception {
    var owner = actors.get("owner");
    db.update(
        "UPDATE jobs.admin_sessions SET idle_expires_at=? WHERE token_hash=?",
        Timestamp.from(clock.instant().minusSeconds(5)),
        Crypto.hash(owner.admin));
    var idle = send("GET", "/api/admin/staff", owner.session, null, owner.admin);
    assertEquals(401, idle.statusCode());
    assertEquals("admin_mode_required", code(idle));

    String fresh = AdminTestSessions.mint(db, accounts, owner.session);
    db.update(
        "UPDATE jobs.admin_sessions SET expires_at=? WHERE token_hash=?",
        Timestamp.from(clock.instant().minusSeconds(5)),
        Crypto.hash(fresh));
    var absolute = send("GET", "/api/admin/staff", owner.session, null, fresh);
    assertEquals(401, absolute.statusCode());
    assertEquals("admin_mode_required", code(absolute));

    String stepped = AdminTestSessions.mint(db, accounts, owner.session);
    db.update(
        "UPDATE jobs.admin_sessions SET step_up_until=NULL WHERE token_hash=?",
        Crypto.hash(stepped));
    var needs =
        send(
            "PUT",
            "/api/admin/settings/digest.enabled",
            owner.session,
            "{\"value\":true,\"reason\":\"" + REASON + "\"}",
            stepped);
    assertEquals(428, needs.statusCode());
    assertEquals("step_up_required", code(needs));
    db.update(
        "UPDATE jobs.admin_sessions SET step_up_until=? WHERE token_hash=?",
        Timestamp.from(clock.instant().plus(Duration.ofMinutes(5))),
        Crypto.hash(stepped));
    var steppedOk =
        send(
            "PUT",
            "/api/admin/settings/digest.enabled",
            owner.session,
            "{\"value\":true,\"reason\":\"" + REASON + "\"}",
            stepped);
    assertEquals(204, steppedOk.statusCode(), steppedOk.body());

    db.update("UPDATE app.users SET totp_enabled_at=? WHERE id=?", accounts.now(), targetId);
    var target = accounts.transaction(() -> accounts.issueSession(targetId));
    for (int i = 0; i < 5; i++) {
      var bad = send("POST", "/api/admin/session", target.token(), "{\"code\":\"000000\"}", null);
      assertEquals(422, bad.statusCode(), bad.body());
    }
    var locked = send("POST", "/api/admin/session", target.token(), "{\"code\":\"000000\"}", null);
    assertEquals(429, locked.statusCode(), locked.body());
    assertEquals("rate_limited", code(locked));

    var member = accounts.transaction(() -> accounts.issueSession(actors.get("none").id));
    String admin = AdminTestSessions.mint(db, accounts, member.token());
    accounts.logout(member.token());
    assertEquals(
        0,
        db.queryForObject(
            "SELECT count(*) FROM jobs.admin_sessions WHERE token_hash=?",
            Integer.class,
            Crypto.hash(admin)));

    send(
        "POST",
        "/api/admin/accounts/" + targetId + "/suspend",
        owner.session,
        "{\"reason\":\"" + REASON + "\"}",
        stepped);
    var blocked =
        assertThrows(
            ApiError.class, () -> accounts.transaction(() -> accounts.issueSession(targetId)));
    assertEquals(403, blocked.status);
    assertEquals("account_unavailable", blocked.code);
    String raw = accounts.crypto.token();
    db.update(
        """
        INSERT INTO app.sessions(token_hash,id,user_id,created_at,last_seen_at,expires_at)
        VALUES (?,?::uuid,?,?,?,?)
        """,
        Crypto.hash(raw),
        UUID.randomUUID(),
        targetId,
        accounts.now(),
        accounts.now(),
        Timestamp.from(clock.instant().plus(Duration.ofDays(1))));
    var still =
        assertThrows(ApiError.class, () -> accounts.transaction(() -> accounts.session(raw, true)));
    assertEquals("account_unavailable", still.code);
    send(
        "POST",
        "/api/admin/accounts/" + targetId + "/restore",
        owner.session,
        "{\"reason\":\"" + REASON + "\"}",
        stepped);
    assertDoesNotThrow(() -> accounts.transaction(() -> accounts.issueSession(targetId)));
  }

  @Test
  void maskingAndResponsesOmitPersonalFields() throws Exception {
    var owner = actors.get("owner");
    var lookup =
        send("GET", "/api/admin/accounts/lookup?id=" + targetId, owner.session, null, owner.admin);
    assertEquals(200, lookup.statusCode(), lookup.body());
    assertEquals(
        AdminPermissions.maskEmail("suite-target@example.test"),
        JSONObjectUtils.parse(lookup.body()).get("email"));
    assertFalse(lookup.body().contains("suite-target@example.test"));
    var bodies = new ArrayList<String>();
    bodies.add(lookup.body());
    bodies.add(send("GET", "/api/admin/staff", owner.session, null, owner.admin).body());
    bodies.add(send("GET", "/api/admin/audit", owner.session, null, owner.admin).body());
    bodies.add(send("GET", "/api/admin/audit/export.csv", owner.session, null, owner.admin).body());
    bodies.add(send("GET", "/api/admin/overview", owner.session, null, owner.admin).body());
    bodies.add(send("GET", "/api/admin/privacy-requests", owner.session, null, owner.admin).body());
    bodies.add(
        send(
                "GET",
                "/api/admin/accounts/" + targetId + "/email-events",
                owner.session,
                null,
                owner.admin)
            .body());
    for (String body : bodies) {
      assertFalse(body.contains(MARKER), body);
      for (String key :
          List.of(
              "\"document\"",
              "\"filters\"",
              "\"notes\"",
              "\"object_key\"",
              "\"objectKey\"",
              "\"resume\"",
              "\"savedSearch\"",
              "\"matchScore\"",
              "\"tracker\"")) assertFalse(body.contains(key), key + " " + body);
    }
  }

  @Test
  void announcementAndPrivacyUseTheRegisteredExecutors() throws Exception {
    var owner = actors.get("owner");
    var support = actors.get("support");
    var privacy = actors.get("privacy");
    var drafted =
        send(
            "POST",
            "/api/admin/announcements",
            support.session,
            "{\"text\":\"Hello from naukri247\",\"link\":\"/jobs\",\"reason\":\"" + REASON + "\"}",
            support.admin);
    assertEquals(200, drafted.statusCode(), drafted.body());
    String announcement = (String) JSONObjectUtils.parse(drafted.body()).get("id");
    assertEquals(
        204,
        send(
                "POST",
                "/api/admin/announcements/" + announcement + "/submit",
                support.session,
                "{\"reason\":\"" + REASON + "\"}",
                support.admin)
            .statusCode());
    String approval =
        db.queryForObject(
            "SELECT approval_id::text FROM jobs.admin_announcements WHERE id=?::uuid",
            String.class,
            announcement);
    assertEquals(
        204,
        send(
                "POST",
                "/api/admin/approvals/" + approval + "/approve",
                owner.session,
                "{\"reason\":\"" + REASON + "\"}",
                owner.admin)
            .statusCode());
    var active = send("GET", "/api/announcements/active", null, null);
    assertEquals(200, active.statusCode(), active.body());
    assertTrue(active.body().contains("Hello from naukri247"));
    assertFalse(active.body().contains(MARKER));

    var recorded =
        send(
            "POST",
            "/api/admin/privacy-requests",
            support.session,
            "{\"accountId\":"
                + targetId
                + ",\"type\":\"export\",\"channel\":\"email\",\"reason\":\""
                + REASON
                + "\"}",
            support.admin);
    assertEquals(200, recorded.statusCode(), recorded.body());
    String request = (String) JSONObjectUtils.parse(recorded.body()).get("id");
    String privacyApproval = (String) JSONObjectUtils.parse(recorded.body()).get("approvalId");
    assertEquals(
        204,
        send(
                "POST",
                "/api/admin/approvals/" + privacyApproval + "/approve",
                owner.session,
                "{\"reason\":\"" + REASON + "\"}",
                owner.admin)
            .statusCode());
    var fulfilled =
        send(
            "POST",
            "/api/admin/privacy-requests/" + request + "/fulfil",
            privacy.session,
            "{\"reason\":\"" + REASON + "\"}",
            privacy.admin);
    assertEquals(204, fulfilled.statusCode(), fulfilled.body());
    assertEquals(
        1, db.queryForObject("SELECT count(*) FROM app.users WHERE id=?", Integer.class, targetId));
    String summary =
        db.queryForObject(
            """
            SELECT summary::text FROM jobs.admin_audit_events
            WHERE action='privacy.fulfil' AND target_id=? AND outcome='ok'
            """,
            String.class,
            request);
    assertFalse(summary.contains(MARKER));
    assertTrue(summary.contains("sha256"));
  }

  @Test
  void summaryFiltersCountsByPermissionAndSessionStoresCoarseDevice() throws Exception {
    var owner = actors.get("owner");
    var catalog = actors.get("catalog");
    var privacy = actors.get("privacy");
    var crawlOps = actors.get("crawl_ops");

    var ownerSummary =
        JSONObjectUtils.parse(
            send("GET", "/api/admin/summary", owner.session, null, owner.admin).body());
    assertTrue(ownerSummary.containsKey("approvalsWaiting"));
    assertTrue(ownerSummary.containsKey("openReports"));
    assertTrue(ownerSummary.containsKey("openPrivacyRequests"));
    assertTrue(ownerSummary.containsKey("lastRunFailedBoards"));
    assertTrue(ownerSummary.containsKey("lastRunTotalBoards"));
    assertTrue(ownerSummary.containsKey("crawlScheduleIst"));

    var catalogSummary =
        JSONObjectUtils.parse(
            send("GET", "/api/admin/summary", catalog.session, null, catalog.admin).body());
    assertTrue(catalogSummary.containsKey("openReports"));
    assertFalse(catalogSummary.containsKey("approvalsWaiting"));
    assertFalse(catalogSummary.containsKey("openPrivacyRequests"));
    assertFalse(catalogSummary.containsKey("lastRunFailedBoards"));

    var privacySummary =
        JSONObjectUtils.parse(
            send("GET", "/api/admin/summary", privacy.session, null, privacy.admin).body());
    assertTrue(privacySummary.containsKey("openPrivacyRequests"));
    assertFalse(privacySummary.containsKey("approvalsWaiting"));
    assertFalse(privacySummary.containsKey("openReports"));

    var crawlSummary =
        JSONObjectUtils.parse(
            send("GET", "/api/admin/summary", crawlOps.session, null, crawlOps.admin).body());
    assertTrue(crawlSummary.containsKey("lastRunFailedBoards"));
    assertFalse(crawlSummary.containsKey("approvalsWaiting"));

    assertEquals(
        "Chrome · Linux",
        AdminGuard.coarseDevice(
            "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 Chrome/131.0.0.0 Safari/537.36"));
    assertEquals(
        "Safari · macOS",
        AdminGuard.coarseDevice(
            "Mozilla/5.0 (Macintosh; Intel Mac OS X 14_0) AppleWebKit/605.1.15"
                + " Version/17.0 Safari/605.1.15"));
    assertEquals(
        List.of("05:30", "13:30", "21:30"), Settings.crawlSchedule("21:30, 5:30, bad, 13:30"));

    String secret = totp.secret();
    db.update(
        "UPDATE app.users SET totp_secret_enc=?, totp_enabled_at=?, last_totp_step=-1 WHERE id=?",
        totp.encrypt(secret, "user:" + owner.id),
        accounts.now(),
        owner.id);
    String otp = Totp.code(secret, clock.instant().getEpochSecond() / 30);
    var request =
        HttpRequest.newBuilder(URI.create("http://127.0.0.1:" + port + "/api/admin/session"))
            .header("Cookie", "__Host-naukri247_session=" + owner.session)
            .header("Origin", "https://naukri247.test")
            .header("Content-Type", "application/json")
            .header("X-CSRF-Token", accounts.csrf(owner.session))
            .header("X-Naukri247-Admin", "1")
            .header("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) Chrome/131.0.0.0 Safari/537.36")
            .POST(HttpRequest.BodyPublishers.ofString("{\"code\":\"" + otp + "\"}"))
            .build();
    var unlocked = http.send(request, HttpResponse.BodyHandlers.ofString());
    assertEquals(200, unlocked.statusCode(), unlocked.body());
    String token =
        unlocked.headers().firstValue("Set-Cookie").orElse("").split(";")[0].split("=", 2)[1];
    var listed =
        JSONObjectUtils.parse(
            send("GET", "/api/admin/sessions", owner.session, null, token).body());
    var items = (List<?>) listed.get("items");
    assertTrue(
        items.stream().anyMatch(item -> "Chrome · Linux".equals(((Map<?, ?>) item).get("device"))));
  }

  @Test
  void approvalViewsIncludeSummaryChangesReasonAndMaskedEmails() throws Exception {
    var owner = actors.get("owner");
    var catalog = actors.get("catalog");
    var support = actors.get("support");
    long privTarget = user("privtarget");

    deleteApprovalFixture();
    try {
      try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"))) {
        var companies = new HashMap<String, Long>();
        for (int i = 1; i <= 22; i++) {
          JobSeed.insert(
              c,
              companies,
              new JobSeed.Job(
                  88100L + i,
                  "Nimbus Role " + i,
                  "Nimbus Staffing",
                  new String[] {"software_it"},
                  new String[] {"Bengaluru"},
                  new String[] {"IN"},
                  "",
                  "full-time",
                  null,
                  null,
                  "2026-12-01T00:00:00Z",
                  "https://example.test/apply/" + i,
                  "Fixture job " + i));
        }
      }

      var targetIds = new ArrayList<String>();
      for (int i = 1; i <= 22; i++) targetIds.add("\"" + (88100 + i) + "\"");
      var bulkRes =
          send(
              "POST",
              "/api/admin/catalog/bulk",
              catalog.session,
              "{\"action\":\"hide\",\"targets\":["
                  + String.join(",", targetIds)
                  + "],\"reason\":\"Hide 22 roles after nimbus.contact@example.test review\"}",
              catalog.admin);
      assertEquals(200, bulkRes.statusCode(), bulkRes.body());
      String bulkId = JSONObjectUtils.parse(bulkRes.body()).get("id").toString();

      var bulkDetailRes =
          send("GET", "/api/admin/approvals/" + bulkId, owner.session, null, owner.admin);
      assertEquals(200, bulkDetailRes.statusCode(), bulkDetailRes.body());
      assertFalse(bulkDetailRes.body().contains("nimbus.contact@example.test"));
      assertFalse(bulkDetailRes.body().contains("suite-catalog@example.test"));
      var bulkDetail = JSONObjectUtils.parse(bulkDetailRes.body());
      assertFalse(bulkDetail.containsKey("payload"));
      assertEquals(
          AdminPermissions.maskEmail("suite-catalog@example.test"),
          bulkDetail.get("proposedByEmail"));
      assertEquals("Hide 22 jobs from Nimbus Staffing", bulkDetail.get("summary"));
      assertEquals(
          "Hide 22 roles after "
              + AdminPermissions.maskEmail("nimbus.contact@example.test")
              + " review",
          bulkDetail.get("reason"));
      var bulkChanges = (List<?>) bulkDetail.get("changes");
      assertEquals(21, bulkChanges.size());
      var firstChange = (Map<?, ?>) bulkChanges.getFirst();
      assertEquals("Nimbus Role 1 · Nimbus Staffing", firstChange.get("what"));
      assertEquals("Live → Hidden", firstChange.get("effect"));
      var overflowChange = (Map<?, ?>) bulkChanges.get(20);
      assertEquals("2 more jobs", overflowChange.get("what"));
      assertEquals("→ Hidden", overflowChange.get("effect"));

      var stagedRes =
          send(
              "POST",
              "/api/admin/catalog/staged-sources",
              catalog.session,
              "{\"company\":\"Approval Preview"
                  + " Co\",\"platform\":\"ashby\","
                  + "\"url\":\"https://jobs.ashbyhq.com/approvalpreview\","
                  + "\"evidenceUrl\":\"https://approvalpreview.example/jobs\",\"reason\":\""
                  + REASON
                  + "\"}",
              catalog.admin);
      assertEquals(200, stagedRes.statusCode(), stagedRes.body());
      long stagedId = ((Number) JSONObjectUtils.parse(stagedRes.body()).get("id")).longValue();
      var submitStageRes =
          send(
              "POST",
              "/api/admin/catalog/staged-sources/" + stagedId + "/submit",
              catalog.session,
              "{\"reason\":\"Verified India hiring page on approvalpreview.example\"}",
              catalog.admin);
      assertEquals(200, submitStageRes.statusCode(), submitStageRes.body());
      String enrollId = JSONObjectUtils.parse(submitStageRes.body()).get("approvalId").toString();

      var enrollDetailRes =
          send("GET", "/api/admin/approvals/" + enrollId, owner.session, null, owner.admin);
      assertEquals(200, enrollDetailRes.statusCode(), enrollDetailRes.body());
      var enrollDetail = JSONObjectUtils.parse(enrollDetailRes.body());
      assertFalse(enrollDetail.containsKey("payload"));
      assertEquals("Enrol Approval Preview Co (Ashby)", enrollDetail.get("summary"));
      assertEquals(
          "Verified India hiring page on approvalpreview.example", enrollDetail.get("reason"));
      var enrollChanges = (List<?>) enrollDetail.get("changes");
      assertTrue(
          enrollChanges.stream()
              .anyMatch(
                  row ->
                      "Approval Preview Co · Ashby".equals(((Map<?, ?>) row).get("what"))
                          && "Staged (submitted) → Active board"
                              .equals(((Map<?, ?>) row).get("effect"))));
      assertTrue(
          enrollChanges.stream()
              .anyMatch(
                  row ->
                      "Board URL".equals(((Map<?, ?>) row).get("what"))
                          && "https://jobs.ashbyhq.com/approvalpreview"
                              .equals(((Map<?, ?>) row).get("effect"))));

      var privacyRes =
          send(
              "POST",
              "/api/admin/privacy-requests",
              support.session,
              "{\"accountId\":"
                  + privTarget
                  + ",\"type\":\"export\",\"channel\":\"Support email\","
                  + "\"note\":\"Reply via suite-privtarget@example.test\","
                  + "\"reason\":\"Verified suite-privtarget@example.test by email\"}",
              support.admin);
      assertEquals(200, privacyRes.statusCode(), privacyRes.body());
      String privApprovalId = JSONObjectUtils.parse(privacyRes.body()).get("approvalId").toString();

      var privDetailRes =
          send("GET", "/api/admin/approvals/" + privApprovalId, owner.session, null, owner.admin);
      assertEquals(200, privDetailRes.statusCode(), privDetailRes.body());
      assertFalse(privDetailRes.body().contains("suite-privtarget@example.test"));
      assertFalse(privDetailRes.body().contains("suite-support@example.test"));
      var privDetail = JSONObjectUtils.parse(privDetailRes.body());
      assertFalse(privDetail.containsKey("payload"));
      String maskedTarget = AdminPermissions.maskEmail("suite-privtarget@example.test");
      assertEquals(
          "Data export for " + maskedTarget + " (Account #" + privTarget + ")",
          privDetail.get("summary"));
      assertEquals("Verified " + maskedTarget + " by email", privDetail.get("reason"));
      var privChanges = (List<?>) privDetail.get("changes");
      assertTrue(
          privChanges.stream()
              .anyMatch(
                  row ->
                      "Data export status".equals(((Map<?, ?>) row).get("what"))
                          && "Received → Approved".equals(((Map<?, ?>) row).get("effect"))));
      String expectedNote = "Reply via " + maskedTarget;
      assertTrue(
          privChanges.stream()
              .anyMatch(
                  row ->
                      "Request note".equals(((Map<?, ?>) row).get("what"))
                          && expectedNote.equals(((Map<?, ?>) row).get("effect"))));

      var draftRes =
          send(
              "POST",
              "/api/admin/announcements",
              support.session,
              "{\"text\":\"Scheduled maintenance Friday 23:00 IST\",\"link\":\"/coverage\","
                  + "\"reason\":\""
                  + REASON
                  + "\"}",
              support.admin);
      assertEquals(200, draftRes.statusCode(), draftRes.body());
      String annId = JSONObjectUtils.parse(draftRes.body()).get("id").toString();
      var submitAnnRes =
          send(
              "POST",
              "/api/admin/announcements/" + annId + "/submit",
              support.session,
              "{\"reason\":\"Approved maintenance window notice\"}",
              support.admin);
      assertEquals(204, submitAnnRes.statusCode(), submitAnnRes.body());
      String annApprovalId =
          db.queryForObject(
              "SELECT approval_id::text FROM jobs.admin_announcements WHERE id=?::uuid",
              String.class,
              annId);

      var listRes =
          send("GET", "/api/admin/approvals?status=pending", owner.session, null, owner.admin);
      assertEquals(200, listRes.statusCode(), listRes.body());
      var listItems = (List<?>) JSONObjectUtils.parse(listRes.body()).get("items");
      var annDetail =
          listItems.stream()
              .map(item -> (Map<?, ?>) item)
              .filter(item -> annApprovalId.equals(item.get("id")))
              .findFirst()
              .orElseThrow();
      assertFalse(annDetail.containsKey("payload"));
      assertEquals(
          "Publish announcement: \"Scheduled maintenance Friday 23:00 IST\"",
          annDetail.get("summary"));
      assertEquals("Approved maintenance window notice", annDetail.get("reason"));
      var annChanges = (List<?>) annDetail.get("changes");
      assertTrue(
          annChanges.stream()
              .anyMatch(
                  row ->
                      "Announcement banner".equals(((Map<?, ?>) row).get("what"))
                          && "Pending → Published".equals(((Map<?, ?>) row).get("effect"))));
      assertTrue(
          annChanges.stream()
              .anyMatch(
                  row ->
                      "Link path".equals(((Map<?, ?>) row).get("what"))
                          && "/coverage".equals(((Map<?, ?>) row).get("effect"))));
    } finally {
      deleteApprovalFixture();
    }
  }

  @Test
  void approvalsListBatchesPreviewsAndMarksPendingNoOpTargets() throws Exception {
    var owner = actors.get("owner");
    var catalog = actors.get("catalog");
    var support = actors.get("support");
    long privUserA = user("privlist-a");
    long privUserB = user("privlist-b");

    deleteApprovalFixture();
    try {
      long boardActiveId;
      long boardQuarantinedId;
      try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"))) {
        var companies = new HashMap<String, Long>();
        for (int i = 1; i <= 23; i++) {
          JobSeed.insert(
              c,
              companies,
              new JobSeed.Job(
                  88100L + i,
                  "Nimbus Role " + i,
                  "Nimbus Staffing",
                  new String[] {"software_it"},
                  new String[] {"Bengaluru"},
                  new String[] {"IN"},
                  "",
                  "full-time",
                  null,
                  null,
                  "2026-12-01T00:00:00Z",
                  "https://example.test/apply/" + i,
                  "Fixture job " + i));
        }
        try (var ps =
            c.prepareStatement(
                "INSERT INTO jobs.boards (company_id, platform, token)"
                    + " VALUES (?, 'greenhouse', ?) RETURNING id")) {
          long nimbusCompanyId = companies.get("Nimbus Staffing");
          ps.setLong(1, nimbusCompanyId);
          ps.setString(2, "nimbus-active-ci");
          try (var rs = ps.executeQuery()) {
            rs.next();
            boardActiveId = rs.getLong(1);
          }
          ps.setLong(1, nimbusCompanyId);
          ps.setString(2, "nimbus-quar-ci");
          try (var rs = ps.executeQuery()) {
            rs.next();
            boardQuarantinedId = rs.getLong(1);
          }
        }
      }

      // Hide 88102..88122 so bulk hide sees 1 live + 21 already hidden (>20 truncation).
      for (long jid = 88102; jid <= 88122; jid++) {
        var hideOne =
            send(
                "POST",
                "/api/admin/catalog/jobs/" + jid + "/hide",
                catalog.session,
                "{\"reason\":\"" + REASON + "\"}",
                catalog.admin);
        assertEquals(204, hideOne.statusCode(), hideOne.body());
      }
      var quarOne =
          send(
              "POST",
              "/api/admin/catalog/boards/" + boardQuarantinedId + "/quarantine",
              catalog.session,
              "{\"reason\":\"" + REASON + "\"}",
              catalog.admin);
      assertEquals(204, quarOne.statusCode(), quarOne.body());

      // 1. Approved bulk hide of 88123 (after approval it is hidden, but non-pending must keep
      // Live -> Hidden and "Hide 1 job").
      var approvedHideRes =
          send(
              "POST",
              "/api/admin/catalog/bulk",
              catalog.session,
              "{\"action\":\"hide\",\"targets\":[\"88123\"],\"reason\":\"Hide closing role\"}",
              catalog.admin);
      assertEquals(200, approvedHideRes.statusCode(), approvedHideRes.body());
      String approvedBulkId = JSONObjectUtils.parse(approvedHideRes.body()).get("id").toString();
      assertEquals(
          204,
          send(
                  "POST",
                  "/api/admin/approvals/" + approvedBulkId + "/approve",
                  owner.session,
                  "{\"reason\":\"" + REASON + "\"}",
                  owner.admin)
              .statusCode());

      // 2. Pending bulk hide: 88101 (live) + 88102..88122 (already hidden).
      var mixedIds = new ArrayList<String>();
      for (int i = 1; i <= 22; i++) mixedIds.add("\"" + (88100 + i) + "\"");
      var bulkMixedRes =
          send(
              "POST",
              "/api/admin/catalog/bulk",
              catalog.session,
              "{\"action\":\"hide\",\"targets\":["
                  + String.join(",", mixedIds)
                  + "],\"reason\":\"Clean up old roles\"}",
              catalog.admin);
      assertEquals(200, bulkMixedRes.statusCode(), bulkMixedRes.body());
      String bulkMixedId = JSONObjectUtils.parse(bulkMixedRes.body()).get("id").toString();

      // 3. Pending bulk restore with only live target 88101 (all no-op).
      var bulkRestoreNoOpRes =
          send(
              "POST",
              "/api/admin/catalog/bulk",
              catalog.session,
              "{\"action\":\"restore\",\"targets\":[\"88101\"],\"reason\":\"Restore live role\"}",
              catalog.admin);
      assertEquals(200, bulkRestoreNoOpRes.statusCode(), bulkRestoreNoOpRes.body());
      String bulkRestoreNoOpId =
          JSONObjectUtils.parse(bulkRestoreNoOpRes.body()).get("id").toString();

      // 4. Pending bulk quarantine (1 active + 1 already quarantined) & release (1 active).
      var bulkQuarRes =
          send(
              "POST",
              "/api/admin/catalog/bulk",
              catalog.session,
              "{\"action\":\"quarantine\",\"targets\":[\""
                  + boardActiveId
                  + "\",\""
                  + boardQuarantinedId
                  + "\"],\"reason\":\"Check board status\"}",
              catalog.admin);
      assertEquals(200, bulkQuarRes.statusCode(), bulkQuarRes.body());
      String bulkQuarId = JSONObjectUtils.parse(bulkQuarRes.body()).get("id").toString();

      var bulkReleaseRes =
          send(
              "POST",
              "/api/admin/catalog/bulk",
              catalog.session,
              "{\"action\":\"release\",\"targets\":[\""
                  + boardActiveId
                  + "\"],\"reason\":\"Release active board\"}",
              catalog.admin);
      assertEquals(200, bulkReleaseRes.statusCode(), bulkReleaseRes.body());
      String bulkReleaseId = JSONObjectUtils.parse(bulkReleaseRes.body()).get("id").toString();

      // 5. Two board enrollments.
      var enrollIds = new ArrayList<String>();
      for (int i = 1; i <= 2; i++) {
        var st =
            send(
                "POST",
                "/api/admin/catalog/staged-sources",
                catalog.session,
                "{\"company\":\"Approval Preview Co "
                    + i
                    + "\",\"platform\":\"lever\",\"url\":\"https://jobs.lever.co/apco"
                    + i
                    + "\",\"evidenceUrl\":\"https://apco"
                    + i
                    + ".example/jobs\",\"reason\":\""
                    + REASON
                    + "\"}",
                catalog.admin);
        assertEquals(200, st.statusCode(), st.body());
        long sid = ((Number) JSONObjectUtils.parse(st.body()).get("id")).longValue();
        var sub =
            send(
                "POST",
                "/api/admin/catalog/staged-sources/" + sid + "/submit",
                catalog.session,
                "{\"reason\":\"Submitted staged board " + i + "\"}",
                catalog.admin);
        assertEquals(200, sub.statusCode(), sub.body());
        enrollIds.add(JSONObjectUtils.parse(sub.body()).get("approvalId").toString());
      }

      // 6. Two privacy requests.
      var privA =
          send(
              "POST",
              "/api/admin/privacy-requests",
              support.session,
              "{\"accountId\":"
                  + privUserA
                  + ",\"type\":\"export\",\"channel\":\"Email\",\"note\":\"Contact"
                  + " suite-privlist-a@example.test\",\"reason\":\"Verified user A\"}",
              support.admin);
      assertEquals(200, privA.statusCode(), privA.body());
      String privApprovalA = JSONObjectUtils.parse(privA.body()).get("approvalId").toString();

      var privB =
          send(
              "POST",
              "/api/admin/privacy-requests",
              support.session,
              "{\"accountId\":"
                  + privUserB
                  + ",\"type\":\"erasure\",\"channel\":\"In-app\",\"note\":\"Delete"
                  + " account\",\"reason\":\"Verified user B\"}",
              support.admin);
      assertEquals(200, privB.statusCode(), privB.body());
      String privApprovalB = JSONObjectUtils.parse(privB.body()).get("approvalId").toString();

      // 7. Two announcements.
      var annApprovalIds = new ArrayList<String>();
      for (int i = 1; i <= 2; i++) {
        var dr =
            send(
                "POST",
                "/api/admin/announcements",
                support.session,
                "{\"text\":\"Maintenance window "
                    + i
                    + "\",\"link\":\"/coverage\",\"reason\":\""
                    + REASON
                    + "\"}",
                support.admin);
        assertEquals(200, dr.statusCode(), dr.body());
        String aid = JSONObjectUtils.parse(dr.body()).get("id").toString();
        var sub =
            send(
                "POST",
                "/api/admin/announcements/" + aid + "/submit",
                support.session,
                "{\"reason\":\"Notice " + i + " ready for review\"}",
                support.admin);
        assertEquals(204, sub.statusCode(), sub.body());
        annApprovalIds.add(
            db.queryForObject(
                "SELECT approval_id::text FROM jobs.admin_announcements WHERE id=?::uuid",
                String.class,
                aid));
      }

      var listRes = send("GET", "/api/admin/approvals", owner.session, null, owner.admin);
      assertEquals(200, listRes.statusCode(), listRes.body());
      assertFalse(listRes.body().contains("suite-privlist-a@example.test"));
      assertFalse(listRes.body().contains("suite-privlist-b@example.test"));
      assertFalse(listRes.body().contains("suite-catalog@example.test"));
      assertFalse(listRes.body().contains("suite-support@example.test"));
      var items = (List<?>) JSONObjectUtils.parse(listRes.body()).get("items");
      var byId = new LinkedHashMap<String, Map<?, ?>>();
      for (Object item : items) {
        var map = (Map<?, ?>) item;
        assertFalse(map.containsKey("payload"));
        byId.put(map.get("id").toString(), map);
      }

      // Pending mixed bulk hide: 1 real change + 21 already hidden.
      var mixed = byId.get(bulkMixedId);
      assertNotNull(mixed);
      assertEquals("Hide 1 job from Nimbus Staffing (21 already hidden)", mixed.get("summary"));
      assertEquals("Clean up old roles", mixed.get("reason"));
      var mixedChanges = (List<?>) mixed.get("changes");
      assertEquals(21, mixedChanges.size());
      assertEquals("Live → Hidden", ((Map<?, ?>) mixedChanges.get(0)).get("effect"));
      assertEquals("Already hidden · no change", ((Map<?, ?>) mixedChanges.get(1)).get("effect"));
      assertEquals("Already hidden · no change", ((Map<?, ?>) mixedChanges.get(20)).get("effect"));

      // Approved bulk hide must NOT treat already-hidden target as no-op.
      var approvedItem = byId.get(approvedBulkId);
      assertNotNull(approvedItem);
      assertEquals("Hide 1 job from Nimbus Staffing", approvedItem.get("summary"));
      var approvedChanges = (List<?>) approvedItem.get("changes");
      assertEquals("Live → Hidden", ((Map<?, ?>) approvedChanges.getFirst()).get("effect"));

      // Restore/quarantine/release no-ops while pending.
      assertEquals("No change · 1 job already live", byId.get(bulkRestoreNoOpId).get("summary"));
      assertEquals(
          "Already live · no change",
          ((Map<?, ?>) ((List<?>) byId.get(bulkRestoreNoOpId).get("changes")).getFirst())
              .get("effect"));

      assertEquals(
          "Quarantine 1 board from Nimbus Staffing (1 already quarantined)",
          byId.get(bulkQuarId).get("summary"));
      var quarChanges = (List<?>) byId.get(bulkQuarId).get("changes");
      assertEquals("Active → Quarantined", ((Map<?, ?>) quarChanges.get(0)).get("effect"));
      assertEquals(
          "Already quarantined · no change", ((Map<?, ?>) quarChanges.get(1)).get("effect"));

      assertEquals("No change · 1 board already active", byId.get(bulkReleaseId).get("summary"));
      assertEquals(
          "Already active · no change",
          ((Map<?, ?>) ((List<?>) byId.get(bulkReleaseId).get("changes")).getFirst())
              .get("effect"));

      // Enrollments, privacy requests, and announcements in the same batched page match single
      // GET.
      for (int i = 0; i < 2; i++) {
        assertEquals(
            "Enrol Approval Preview Co " + (i + 1) + " (Lever)",
            byId.get(enrollIds.get(i)).get("summary"));
        assertEquals("Submitted staged board " + (i + 1), byId.get(enrollIds.get(i)).get("reason"));
        assertEquals(
            "Publish announcement: \"Maintenance window " + (i + 1) + "\"",
            byId.get(annApprovalIds.get(i)).get("summary"));
        assertEquals(
            "Notice " + (i + 1) + " ready for review",
            byId.get(annApprovalIds.get(i)).get("reason"));
      }
      assertEquals("Verified user A", byId.get(privApprovalA).get("reason"));
      assertEquals("Verified user B", byId.get(privApprovalB).get("reason"));
      assertTrue(byId.get(privApprovalA).get("summary").toString().startsWith("Data export for "));
      assertTrue(
          byId.get(privApprovalB).get("summary").toString().startsWith("Account erasure for "));

      // Exact list vs detail parity across a sample of each type.
      for (String checkId :
          List.of(bulkMixedId, enrollIds.get(0), privApprovalA, annApprovalIds.get(1))) {
        var singleRes =
            send("GET", "/api/admin/approvals/" + checkId, owner.session, null, owner.admin);
        assertEquals(200, singleRes.statusCode(), singleRes.body());
        var single = JSONObjectUtils.parse(singleRes.body());
        assertEquals(byId.get(checkId).get("summary"), single.get("summary"));
        assertEquals(byId.get(checkId).get("changes"), single.get("changes"));
        assertEquals(byId.get(checkId).get("reason"), single.get("reason"));
        assertEquals(byId.get(checkId).get("proposedByEmail"), single.get("proposedByEmail"));
      }
    } finally {
      deleteApprovalFixture();
    }
  }

  @Test
  void crawlRunSummaryAndListAgreeWhenPerBoardRowsAreMissing() throws Exception {
    var owner = actors.get("owner");
    long runId = 0;
    try {
      try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
          var ps =
              c.prepareStatement(
                  """
                  INSERT INTO jobs.crawl_runs(
                    started_at, finished_at, boards_ok, boards_not_modified, boards_failed,
                    jobs_new, jobs_updated, jobs_expired, partial, notes)
                  VALUES (now() - interval '28 minutes', now(), 1000, 62, 1, 123, 192, 67, false,
                          'pre-release-k-suite-test')
                  RETURNING id
                  """);
          var rs = ps.executeQuery()) {
        rs.next();
        runId = rs.getLong(1);
      }

      var summaryRes = send("GET", "/api/admin/summary", owner.session, null, owner.admin);
      assertEquals(200, summaryRes.statusCode(), summaryRes.body());
      var summary = JSONObjectUtils.parse(summaryRes.body());
      assertEquals(1L, ((Number) summary.get("lastRunFailedBoards")).longValue());
      assertEquals(1063L, ((Number) summary.get("lastRunTotalBoards")).longValue());

      var runsRes = send("GET", "/api/admin/crawl/runs", owner.session, null, owner.admin);
      assertEquals(200, runsRes.statusCode(), runsRes.body());
      var runs = (List<?>) JSONObjectUtils.parse(runsRes.body()).get("items");
      long expectedId = runId;
      var found =
          runs.stream()
              .map(r -> (Map<?, ?>) r)
              .filter(r -> ((Number) r.get("id")).longValue() == expectedId)
              .findFirst()
              .orElseThrow();
      assertEquals(1062L, ((Number) found.get("boardsOk")).longValue());
      assertEquals(1L, ((Number) found.get("boardsFailed")).longValue());
      assertTrue(((List<?>) found.get("failures")).isEmpty());

      var detailRes =
          send("GET", "/api/admin/crawl/runs/" + runId, owner.session, null, owner.admin);
      assertEquals(200, detailRes.statusCode(), detailRes.body());
      var detail = JSONObjectUtils.parse(detailRes.body());
      assertEquals(1062L, ((Number) detail.get("boardsOk")).longValue());
      assertEquals(1L, ((Number) detail.get("boardsFailed")).longValue());
      assertTrue(((List<?>) detail.get("boards")).isEmpty());
    } finally {
      if (runId > 0 && System.getenv("NAUKRI247_CI_CRAWLER_PASSWORD") != null) {
        try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
            var st = c.createStatement()) {
          st.execute("DELETE FROM jobs.crawl_runs WHERE id=" + runId);
        }
      }
    }
  }

  private void deleteApprovalFixture() {
    if (System.getenv("NAUKRI247_CI_CRAWLER_PASSWORD") == null) return;
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var s = c.createStatement()) {
      s.execute("DELETE FROM jobs.staged_sources WHERE company LIKE 'Approval Preview Co%'");
      s.execute("DELETE FROM jobs.job_moderation WHERE job_id BETWEEN 88101 AND 88123");
      s.execute("DELETE FROM jobs.job_sources WHERE job_id BETWEEN 88101 AND 88123");
      s.execute("DELETE FROM jobs.jobs WHERE id BETWEEN 88101 AND 88123");
      s.execute(
          """
          DELETE FROM jobs.board_quarantine WHERE board_id IN
            (SELECT id FROM jobs.boards WHERE company_id IN
              (SELECT id FROM jobs.companies WHERE domain='nimbusstaffing.example'))
          """);
      s.execute(
          """
          DELETE FROM jobs.boards WHERE company_id IN
            (SELECT id FROM jobs.companies WHERE domain='nimbusstaffing.example')
          """);
      s.execute("DELETE FROM jobs.companies WHERE domain='nimbusstaffing.example'");
    } catch (Exception ignored) {
      // Fixture rows are absent when cleanup runs cleanly.
    }
  }

  @Test
  void pilotGateDigestPauseAndActivityFlag() throws Exception {
    setting("pilot.invite_only_signup", "true");
    String preauth = accounts.transaction(() -> accounts.newPreauth());
    UUID flow = flow(preauth, "pilotuser1", "pilot-one@example.test");
    Consent.stage(accounts, flow);
    var denied =
        assertThrows(
            ApiError.class, () -> flows.finishSignup(preauth, flow.toString(), false, true, null));
    assertEquals(403, denied.status);
    assertEquals("invite_required", denied.code);
    String invite = accounts.crypto.token();
    db.update(
        """
        INSERT INTO jobs.admin_pilot_invites(token_hash, email, expires_at, created_by)
        VALUES (?,?,?,?)
        """,
        Crypto.hash(invite),
        "pilot-one@example.test",
        Timestamp.from(clock.instant().plus(Duration.ofDays(2))),
        actors.get("owner").id);
    var joined = flows.finishSignup(preauth, flow.toString(), false, true, invite);
    assertEquals(200, joined.status());
    setting("pilot.invite_only_signup", "false");

    db.update("UPDATE jobs.admin_controls SET paused=true WHERE key='digest_scheduled'");
    assertFalse(flags.digestAllowed());
    publisher.tick();
    db.update("UPDATE jobs.admin_controls SET paused=false WHERE key='digest_scheduled'");
    assertTrue(flags.digestAllowed());

    setting("jobs_activity.enabled", "false");
    environment.getSystemProperties().put(UsageActivity.PROPERTY, "true");
    assertTrue(usage.enabled());
    assertFalse(flags.enabled("jobs_activity.enabled", true));
    int before =
        db.queryForObject(
            "SELECT count(*) FROM app.usage_activity_days WHERE user_id=?",
            Integer.class,
            targetId);
    usage.record(accounts.transaction(() -> accounts.issueSession(targetId)).token());
    assertEquals(
        before,
        db.queryForObject(
            "SELECT count(*) FROM app.usage_activity_days WHERE user_id=?",
            Integer.class,
            targetId));
    environment.getSystemProperties().remove(UsageActivity.PROPERTY);
  }

  @Test
  void signedInJobReportIsRateLimited() throws Exception {
    long job = publishedJob();
    String preauth = accounts.transaction(() -> accounts.newPreauth());
    var missing =
        http.send(
            HttpRequest.newBuilder(
                    URI.create("http://127.0.0.1:" + port + "/api/jobs/" + job + "/report"))
                .header("Cookie", "__Host-naukri247_preauth=" + preauth)
                .header("X-CSRF-Token", accounts.csrf(preauth))
                .header("Origin", "https://naukri247.test")
                .header("Content-Type", "application/json")
                .POST(HttpRequest.BodyPublishers.ofString("{\"reason\":\"scam\"}"))
                .build(),
            HttpResponse.BodyHandlers.ofString());
    assertEquals(401, missing.statusCode(), missing.body());
    assertEquals("signed_out", code(missing));
    long invitee =
        db.queryForObject(
            "SELECT id FROM app.users WHERE email=?", Long.class, "suite-invitee@example.test");
    var other = accounts.transaction(() -> accounts.issueSession(invitee));
    var hidden = send("POST", "/api/jobs/999999999/report", other.token(), "{\"reason\":\"scam\"}");
    assertEquals(404, hidden.statusCode(), hidden.body());
    var session = accounts.transaction(() -> accounts.issueSession(targetId));
    for (int i = 0; i < 10; i++) {
      var ok =
          send(
              "POST",
              "/api/jobs/" + job + "/report",
              session.token(),
              "{\"reason\":\"other\",\"note\":\"looks wrong\"}");
      assertEquals(200, ok.statusCode(), ok.body());
      assertEquals("received", JSONObjectUtils.parse(ok.body()).get("status"));
      assertFalse(ok.body().contains(MARKER));
    }
    var limited =
        send("POST", "/api/jobs/" + job + "/report", session.token(), "{\"reason\":\"scam\"}");
    assertEquals(429, limited.statusCode(), limited.body());
    assertEquals("rate_limited", code(limited));
  }

  @Test
  void catalogAndCrawlWritesFollowPublicationAndApproval() throws Exception {
    long job = opsJob();
    var catalogUser = actors.get("catalog");
    var owner = actors.get("owner");
    db.update(
        "UPDATE app.users SET profile_prompt_ack_at=? WHERE id=?", accounts.now(), catalogUser.id);
    var before = send("GET", "/api/jobs/" + job, catalogUser.session, null);
    assertEquals(200, before.statusCode(), before.body());
    assertEquals(
        "https://example.test/apply", JSONObjectUtils.parse(before.body()).get("applyUrl"));

    String rollbackReason = "rollback this hide before it publishes";
    assertThrows(
        RuntimeException.class,
        () ->
            accounts.transaction(
                () -> {
                  catalog.hide(
                      adminRequest("POST", "/api/admin/catalog/jobs/" + job + "/hide", catalogUser),
                      Long.toString(job),
                      Map.of("reason", rollbackReason));
                  throw new RuntimeException("rollback");
                }));
    assertEquals(
        0,
        db.queryForObject(
            "SELECT count(*) FROM jobs.job_moderation WHERE job_id=?", Integer.class, job));
    assertEquals(200, send("GET", "/api/jobs/" + job, catalogUser.session, null).statusCode());

    String domain = "https://opsapifixture.example/jobs/" + job;
    var bad =
        send(
            "PUT",
            "/api/admin/catalog/jobs/" + job + "/apply-override",
            catalogUser.session,
            "{\"url\":\"https://evil.example/apply\",\"evidenceUrl\":\""
                + domain
                + "\",\"reason\":\""
                + REASON
                + "\"}",
            catalogUser.admin);
    assertEquals(422, bad.statusCode(), bad.body());
    var override =
        send(
            "PUT",
            "/api/admin/catalog/jobs/" + job + "/apply-override",
            catalogUser.session,
            "{\"url\":\""
                + domain
                + "\",\"evidenceUrl\":\""
                + domain
                + "\",\"reason\":\""
                + REASON
                + "\"}",
            catalogUser.admin);
    assertEquals(204, override.statusCode(), override.body());
    var overridden = send("GET", "/api/jobs/" + job, catalogUser.session, null);
    assertEquals(200, overridden.statusCode(), overridden.body());
    assertEquals(domain, JSONObjectUtils.parse(overridden.body()).get("applyUrl"));

    var hide =
        send(
            "POST",
            "/api/admin/catalog/jobs/" + job + "/hide",
            catalogUser.session,
            "{\"reason\":\"" + REASON + "\"}",
            catalogUser.admin);
    assertEquals(204, hide.statusCode(), hide.body());
    var hidden = send("GET", "/api/jobs/" + job, catalogUser.session, null);
    assertEquals(404, hidden.statusCode(), hidden.body());
    assertEquals("not_found", code(hidden));

    var restore =
        send(
            "POST",
            "/api/admin/catalog/jobs/" + job + "/restore",
            catalogUser.session,
            "{\"reason\":\"" + REASON + "\"}",
            catalogUser.admin);
    assertEquals(204, restore.statusCode(), restore.body());
    assertEquals(200, send("GET", "/api/jobs/" + job, catalogUser.session, null).statusCode());

    long board =
        db.queryForObject(
            "SELECT id FROM jobs.catalog_admin_boards WHERE company=? AND platform='greenhouse'",
            Long.class,
            "Ops Api Fixture");
    var quarantine =
        send(
            "POST",
            "/api/admin/catalog/boards/" + board + "/quarantine",
            catalogUser.session,
            "{\"reason\":\"" + REASON + "\"}",
            catalogUser.admin);
    assertEquals(204, quarantine.statusCode(), quarantine.body());
    var withheld = send("GET", "/api/jobs/" + job, catalogUser.session, null);
    assertEquals(404, withheld.statusCode(), withheld.body());
    var release =
        send(
            "POST",
            "/api/admin/catalog/boards/" + board + "/release",
            catalogUser.session,
            "{\"reason\":\"" + REASON + "\"}",
            catalogUser.admin);
    assertEquals(204, release.statusCode(), release.body());
    assertEquals(200, send("GET", "/api/jobs/" + job, catalogUser.session, null).statusCode());

    var proposed =
        send(
            "POST",
            "/api/admin/catalog/bulk",
            catalogUser.session,
            "{\"action\":\"hide\",\"targets\":[\"" + job + "\"],\"reason\":\"" + REASON + "\"}",
            catalogUser.admin);
    assertEquals(200, proposed.statusCode(), proposed.body());
    String approval = JSONObjectUtils.parse(proposed.body()).get("id").toString();
    assertEquals(200, send("GET", "/api/jobs/" + job, catalogUser.session, null).statusCode());
    var early =
        send(
            "POST",
            "/api/admin/approvals/" + approval + "/approve",
            catalogUser.session,
            "{\"reason\":\"" + REASON + "\"}",
            catalogUser.admin);
    assertEquals(403, early.statusCode(), early.body());
    assertEquals(200, send("GET", "/api/jobs/" + job, catalogUser.session, null).statusCode());
    var approved =
        send(
            "POST",
            "/api/admin/approvals/" + approval + "/approve",
            owner.session,
            "{\"reason\":\"" + REASON + "\"}",
            owner.admin);
    assertEquals(204, approved.statusCode(), approved.body());
    assertEquals(404, send("GET", "/api/jobs/" + job, catalogUser.session, null).statusCode());
    assertEquals(
        true,
        db.queryForObject(
            "SELECT hidden FROM jobs.job_moderation WHERE job_id=?", Boolean.class, job));

    var staged =
        send(
            "POST",
            "/api/admin/catalog/staged-sources",
            catalogUser.session,
            "{\"company\":\"Ops Api"
                + " Staged\",\"platform\":\"ashby\",\"url\":\"https://jobs.ashbyhq.com/opsapistaged\",\"evidenceUrl\":\"https://opsapistaged.example/jobs\",\"reason\":\""
                + REASON
                + "\"}",
            catalogUser.admin);
    assertEquals(200, staged.statusCode(), staged.body());
    long stagedId = ((Number) JSONObjectUtils.parse(staged.body()).get("id")).longValue();
    var submitted =
        send(
            "POST",
            "/api/admin/catalog/staged-sources/" + stagedId + "/submit",
            catalogUser.session,
            "{\"reason\":\"" + REASON + "\"}",
            catalogUser.admin);
    assertEquals(200, submitted.statusCode(), submitted.body());
    assertEquals(
        "submitted",
        db.queryForObject(
            "SELECT status FROM jobs.staged_sources WHERE id=?", String.class, stagedId));
    assertEquals(
        0,
        db.queryForObject(
            "SELECT count(*) FROM jobs.catalog_admin_boards WHERE token='opsapistaged'",
            Integer.class));
    String enrollment = JSONObjectUtils.parse(submitted.body()).get("approvalId").toString();
    var enrollEarly =
        send(
            "POST",
            "/api/admin/approvals/" + enrollment + "/approve",
            catalogUser.session,
            "{\"reason\":\"" + REASON + "\"}",
            catalogUser.admin);
    assertEquals(403, enrollEarly.statusCode(), enrollEarly.body());
    assertEquals(
        "submitted",
        db.queryForObject(
            "SELECT status FROM jobs.staged_sources WHERE id=?", String.class, stagedId));
    var enrolled =
        send(
            "POST",
            "/api/admin/approvals/" + enrollment + "/approve",
            owner.session,
            "{\"reason\":\"" + REASON + "\"}",
            owner.admin);
    assertEquals(204, enrolled.statusCode(), enrolled.body());
    assertEquals(
        "enrolled",
        db.queryForObject(
            "SELECT status FROM jobs.staged_sources WHERE id=?", String.class, stagedId));
    assertEquals(
        0,
        db.queryForObject(
            "SELECT count(*) FROM jobs.catalog_admin_boards WHERE token='opsapistaged'",
            Integer.class));

    var pause =
        send(
            "PUT",
            "/api/admin/controls/crawl_scheduled",
            owner.session,
            "{\"paused\":true,\"reason\":\"" + REASON + "\"}",
            owner.admin);
    assertEquals(204, pause.statusCode(), pause.body());
    var pausedRetry =
        send(
            "POST",
            "/api/admin/crawl/requests",
            actors.get("crawl_ops").session,
            "{\"type\":\"retry_board\",\"boardId\":\""
                + board
                + "\",\"reason\":\""
                + REASON
                + "\"}",
            actors.get("crawl_ops").admin);
    assertEquals(409, pausedRetry.statusCode(), pausedRetry.body());
    send(
        "PUT",
        "/api/admin/controls/crawl_scheduled",
        owner.session,
        "{\"paused\":false,\"reason\":\"" + REASON + "\"}",
        owner.admin);
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var s = c.createStatement()) {
      for (int i = 0; i < 3; i++)
        s.execute(
            "INSERT INTO jobs.crawl_control_requests(request_type, status, board_id, reason)"
                + " VALUES ('retry_board', 'done', "
                + board
                + ", 'counted retry for the day')");
    }
    var limited =
        send(
            "POST",
            "/api/admin/crawl/requests",
            actors.get("crawl_ops").session,
            "{\"type\":\"retry_board\",\"boardId\":\""
                + board
                + "\",\"reason\":\""
                + REASON
                + "\"}",
            actors.get("crawl_ops").admin);
    assertEquals(429, limited.statusCode(), limited.body());
    assertEquals("rate_limited", code(limited));
  }

  @Test
  void ownerProfileViewEnforcesSwitchMaskingReasonBoundaryAndAudit() throws Exception {
    var owner = actors.get("owner");
    var support = actors.get("support");
    String enableReason = "enable owner profile view for support checks";

    @SuppressWarnings("unchecked")
    var settingsBefore =
        (List<Map<String, Object>>)
            JSONObjectUtils.parse(
                    send("GET", "/api/admin/settings", owner.session, null, owner.admin).body())
                .get("items");
    assertTrue(
        settingsBefore.stream()
            .anyMatch(
                item ->
                    "owner_profile_view".equals(item.get("key"))
                        && Boolean.FALSE.equals(item.get("value"))),
        settingsBefore.toString());

    @SuppressWarnings("unchecked")
    var ownerSession =
        (List<Object>)
            JSONObjectUtils.parse(
                    send("GET", "/api/admin/session", owner.session, null, owner.admin).body())
                .get("permissions");
    assertTrue(ownerSession.contains("profiles.read"));
    @SuppressWarnings("unchecked")
    var supportSession =
        (List<Object>)
            JSONObjectUtils.parse(
                    send("GET", "/api/admin/session", support.session, null, support.admin).body())
                .get("permissions");
    assertFalse(supportSession.contains("profiles.read"));

    var offList = send("GET", "/api/admin/profiles", owner.session, null, owner.admin);
    assertEquals(409, offList.statusCode(), offList.body());
    assertEquals("profile_view_off", code(offList));

    var offDetail =
        send(
            "GET",
            "/api/admin/profiles/" + targetId + "?reason=support",
            owner.session,
            null,
            owner.admin);
    assertEquals(409, offDetail.statusCode(), offDetail.body());
    assertEquals("profile_view_off", code(offDetail));

    var offStaff = send("GET", "/api/admin/profiles", support.session, null, support.admin);
    assertEquals(403, offStaff.statusCode(), offStaff.body());
    assertEquals("forbidden", code(offStaff));
    assertTrue(
        countAudit("profiles.list", support.id, "denied") >= 1,
        "expected denied audit row for staff list attempt");

    String unstepped = AdminTestSessions.mint(db, accounts, owner.session);
    db.update(
        "UPDATE jobs.admin_sessions SET step_up_until=NULL WHERE token_hash=?",
        Crypto.hash(unstepped));
    var needsStepUp =
        send(
            "PUT",
            "/api/admin/settings/owner_profile_view",
            owner.session,
            "{\"value\":true,\"reason\":\"" + enableReason + "\"}",
            unstepped);
    assertEquals(428, needsStepUp.statusCode(), needsStepUp.body());
    assertEquals("step_up_required", code(needsStepUp));

    var shortReason =
        send(
            "PUT",
            "/api/admin/settings/owner_profile_view",
            owner.session,
            "{\"value\":true,\"reason\":\"short\"}",
            owner.admin);
    assertEquals(422, shortReason.statusCode(), shortReason.body());

    var enabled =
        send(
            "PUT",
            "/api/admin/settings/owner_profile_view",
            owner.session,
            "{\"value\":true,\"reason\":\"" + enableReason + "\"}",
            owner.admin);
    assertEquals(204, enabled.statusCode(), enabled.body());

    var onStaffList = send("GET", "/api/admin/profiles", support.session, null, support.admin);
    assertEquals(403, onStaffList.statusCode(), onStaffList.body());
    assertEquals("forbidden", code(onStaffList));
    var onStaffDetail =
        send(
            "GET",
            "/api/admin/profiles/" + targetId + "?reason=support",
            support.session,
            null,
            support.admin);
    assertEquals(403, onStaffDetail.statusCode(), onStaffDetail.body());
    assertEquals("forbidden", code(onStaffDetail));
    assertTrue(
        countAudit("profiles.view", support.id, "denied") >= 1,
        "expected denied audit row for staff detail attempt");

    Instant base = clock.instant();
    long richId = userAt("rich.kapoor", "Rohan Kapoor", base.plusSeconds(120));
    db.update(
        """
        INSERT INTO app.search_preferences(user_id, name, filters)
        VALUES (?, ?, CAST(? AS jsonb))
        """,
        richId,
        "marked-rich",
        "{\"q\":\"" + MARKER + "\"}");
    db.update(
        """
        INSERT INTO app.applications(
          id, user_id, job_id, status, title, company, location, job_link, description, notes, updated_at)
        VALUES (?, ?, 1, 'saved', ?, 'Co', 'Bengaluru', 'https://example.test/j', ?, ?, ?)
        """,
        UUID.randomUUID(),
        richId,
        MARKER,
        MARKER,
        MARKER,
        accounts.now());
    db.update(
        """
        INSERT INTO app.resume_uploads(
          id, user_id, object_key, media_type, size_bytes, profile_version, created_at, state)
        VALUES (?, ?, ?, 'application/pdf', 12, 1, ?, 'stored')
        """,
        UUID.randomUUID(),
        richId,
        "resume/" + richId + "/" + MARKER,
        accounts.now());
    db.update(
        "INSERT INTO app.job_actions(user_id, job_id, visibility) VALUES (?, 1, 'hidden')", richId);
    db.update(
        "UPDATE app.users SET totp_enabled_at=?, totp_secret_enc=? WHERE id=?",
        accounts.now(),
        "enc-secret-value",
        richId);
    var richSession = accounts.transaction(() -> accounts.issueSession(richId));
    assertNotNull(richSession);
    String richDoc =
        """
        {
          "basics": {
            "name": "Rohan Kapoor",
            "headline": "Backend Systems Engineer",
            "city": "Bengaluru",
            "contactEmail": "rohan.contact@example.test",
            "phone": "+91-9876543210",
            "links": [{"label": "GitHub", "url": "https://github.com/rohan"}]
          },
          "summary": "Builds low-latency services in Java and Go.",
          "education": [{
            "institute": "IIIT Delhi",
            "degree": "B.Tech",
            "branch": "CSE",
            "start": "2020-08",
            "end": "2024-05",
            "expectedGraduation": false,
            "grade": "9.1 CGPA",
            "coursework": ["Distributed Systems", "Databases"]
          }],
          "experience": [{
            "company": "Acme Cloud",
            "role": "Software Engineer",
            "type": "full_time",
            "start": "2024-06",
            "ongoing": true,
            "location": "Bengaluru",
            "workMode": "hybrid",
            "skills": [{"name": "Java", "custom": false, "group": "languages", "level": "advanced", "years": 2}],
            "bullets": ["Reduced p99 API latency by 40%"]
          }],
          "projects": [{
            "title": "Naukri Search Indexer",
            "oneLiner": "Full-text job pipeline",
            "role": "Author",
            "teamSize": 2,
            "start": "2024-01",
            "end": "2024-04",
            "links": [{"label": "Repo", "url": "https://github.com/rohan/indexer"}],
            "skills": [{"name": "Go", "custom": false, "group": "languages", "level": "intermediate", "years": 1}],
            "bullets": ["Processed 50k postings/day"]
          }],
          "skills": [
            {"name": "Java", "custom": false, "group": "languages", "level": "advanced", "years": 3},
            {"name": "Go", "custom": false, "group": "languages", "level": "intermediate", "years": 2},
            {"name": "PostgreSQL", "custom": false, "group": "databases", "level": "advanced", "years": 3},
            {"name": "TypeScript", "custom": false, "group": "languages", "level": "intermediate", "years": 2},
            {"name": "Docker", "custom": false, "group": "cloud_devops", "level": "intermediate", "years": 2},
            {"name": "Kubernetes", "custom": false, "group": "cloud_devops", "level": "beginner", "years": 1},
            {"name": "Redis", "custom": false, "group": "databases", "level": "intermediate", "years": 2}
          ],
          "achievements": [{"title": "ICPC Regionalist", "issuer": "ICPC", "date": "2023-12", "description": "Top 10 team", "link": "https://icpc.global"}],
          "certifications": [{"title": "CKAD", "issuer": "CNCF", "date": "2025-01", "expiry": "2028-01", "credentialId": "LF-12345", "description": "Kubernetes Dev", "link": "https://cncf.io"}],
          "publications": [{"title": "Async Queues", "publisher": "SysConf", "authors": "Rohan Kapoor", "date": "2024-09", "description": "Paper on queue fairness", "link": "https://example.test/paper"}],
          "availability": {"noticeDays": 30, "earliestJoining": "2026-12-20", "graduation": "2024-05"},
          "preferences": {
            "roles": ["backend", "systems"],
            "jobTypes": ["full_time"],
            "workModes": ["remote", "hybrid"],
            "locations": ["Bengaluru", "Pune"],
            "relocate": true,
            "remoteIndia": true,
            "salaryMin": 1800000,
            "salaryMax": 2800000,
            "companyTypes": ["product", "startup"]
          },
          "experienceOverride": 2.5
        }
        """;
    db.update(
        """
        INSERT INTO app.profiles(user_id, version, document, updated_at)
        VALUES (?, 2, CAST(? AS jsonb), ?)
        ON CONFLICT (user_id) DO UPDATE
          SET version=EXCLUDED.version, document=EXCLUDED.document, updated_at=EXCLUDED.updated_at
        """,
        richId,
        richDoc,
        Timestamp.from(base));

    for (int i = 1; i <= 26; i++) {
      userAt("pv-" + String.format("%02d", i), "Pilot Member " + i, base.plusSeconds(i));
    }

    var shortQuery = send("GET", "/api/admin/profiles?q=a", owner.session, null, owner.admin);
    assertEquals(422, shortQuery.statusCode(), shortQuery.body());

    var page1Res = send("GET", "/api/admin/profiles", owner.session, null, owner.admin);
    assertEquals(200, page1Res.statusCode(), page1Res.body());
    assertFalse(
        page1Res.body().contains("suite-rich.kapoor@example.test"),
        "list leaked raw email: " + page1Res.body());
    assertFalse(page1Res.body().contains(MARKER));
    var page1 = JSONObjectUtils.parse(page1Res.body());
    @SuppressWarnings("unchecked")
    var items1 = (List<Map<String, Object>>) page1.get("items");
    assertEquals(25, items1.size());
    assertEquals(richId, ((Number) items1.getFirst().get("accountId")).longValue());
    assertEquals("suite.rich.kapoor", items1.getFirst().get("username"));
    assertEquals("Rohan", items1.getFirst().get("firstName"));
    assertEquals(
        AdminPermissions.maskEmail("suite-rich.kapoor@example.test"),
        items1.getFirst().get("email"));
    assertEquals(Boolean.TRUE, items1.getFirst().get("verified"));
    @SuppressWarnings("unchecked")
    var comp1 = (Map<String, Object>) items1.getFirst().get("completeness");
    assertEquals(11L, ((Number) comp1.get("filled")).longValue());
    assertEquals(11L, ((Number) comp1.get("total")).longValue());
    @SuppressWarnings("unchecked")
    var topSkills = (List<String>) items1.getFirst().get("skills");
    assertEquals(5, topSkills.size());

    String nextCursor = (String) page1.get("next");
    assertNotNull(nextCursor);

    var listedIds = new HashSet<Long>();
    for (var row : items1) listedIds.add(((Number) row.get("accountId")).longValue());
    String cursor = nextCursor;
    int pages = 1;
    while (cursor != null && pages < 20) {
      var pageRes =
          send(
              "GET",
              "/api/admin/profiles?cursor="
                  + java.net.URLEncoder.encode(cursor, java.nio.charset.StandardCharsets.UTF_8),
              owner.session,
              null,
              owner.admin);
      assertEquals(200, pageRes.statusCode(), pageRes.body());
      var nextPage = JSONObjectUtils.parse(pageRes.body());
      @SuppressWarnings("unchecked")
      var rows = (List<Map<String, Object>>) nextPage.get("items");
      assertFalse(rows.isEmpty());
      for (var row : rows) {
        assertTrue(
            listedIds.add(((Number) row.get("accountId")).longValue()),
            "duplicate account across pages: " + row);
      }
      cursor = (String) nextPage.get("next");
      pages++;
    }
    assertTrue(pages >= 2);
    assertTrue(listedIds.contains(richId));
    assertTrue(listedIds.contains(targetId));
    assertFalse(listedIds.contains(owner.id), "owner must not be listed");
    assertFalse(listedIds.contains(support.id), "support staff must not be listed");
    assertFalse(listedIds.contains(actors.get("catalog").id), "catalog staff must not be listed");

    var bySkill =
        JSONObjectUtils.parse(
            send("GET", "/api/admin/profiles?q=kUbErNeTeS", owner.session, null, owner.admin)
                .body());
    @SuppressWarnings("unchecked")
    var skillItems = (List<Map<String, Object>>) bySkill.get("items");
    assertTrue(
        skillItems.stream().anyMatch(row -> ((Number) row.get("accountId")).longValue() == richId),
        skillItems.toString());

    var byName =
        JSONObjectUtils.parse(
            send("GET", "/api/admin/profiles?q=Kapoor", owner.session, null, owner.admin).body());
    @SuppressWarnings("unchecked")
    var nameItems = (List<Map<String, Object>>) byName.get("items");
    assertEquals(1, nameItems.size());
    assertEquals(richId, ((Number) nameItems.getFirst().get("accountId")).longValue());

    var byUsername =
        JSONObjectUtils.parse(
            send("GET", "/api/admin/profiles?q=RICH.KAPOOR", owner.session, null, owner.admin)
                .body());
    @SuppressWarnings("unchecked")
    var usernameItems = (List<Map<String, Object>>) byUsername.get("items");
    assertEquals(1, usernameItems.size());
    assertEquals(richId, ((Number) usernameItems.getFirst().get("accountId")).longValue());

    var emailQuery =
        send(
            "GET",
            "/api/admin/profiles?q=suite-rich.kapoor@example.test",
            owner.session,
            null,
            owner.admin);
    assertEquals(200, emailQuery.statusCode(), emailQuery.body());
    var listAudits =
        db.queryForList(
            """
            SELECT summary::text FROM jobs.admin_audit_events
            WHERE action='profiles.list' AND outcome='ok' AND actor_account_id=?
            """,
            owner.id);
    assertTrue(listAudits.size() >= 5);
    for (var auditRow : listAudits) {
      String summary = auditRow.get("summary").toString();
      assertTrue(summary.contains("\"qLength\""), summary);
      assertTrue(summary.contains("\"pageSize\""), summary);
      assertFalse(summary.contains("suite-rich.kapoor@example.test"), summary);
    }

    assertEquals(
        422,
        send("GET", "/api/admin/profiles/" + richId, owner.session, null, owner.admin)
            .statusCode());
    assertEquals(
        422,
        send(
                "GET",
                "/api/admin/profiles/" + richId + "?reason=curious",
                owner.session,
                null,
                owner.admin)
            .statusCode());
    assertEquals(
        422,
        send(
                "GET",
                "/api/admin/profiles/" + richId + "?reason=other:too%20short",
                owner.session,
                null,
                owner.admin)
            .statusCode());
    assertEquals(
        422,
        send(
                "GET",
                "/api/admin/profiles/" + richId + "?reason=other:" + "x".repeat(201),
                owner.session,
                null,
                owner.admin)
            .statusCode());

    assertEquals(
        403,
        send(
                "GET",
                "/api/admin/profiles/" + owner.id + "?reason=support",
                owner.session,
                null,
                owner.admin)
            .statusCode());
    assertEquals(
        403,
        send(
                "GET",
                "/api/admin/profiles/" + support.id + "?reason=support",
                owner.session,
                null,
                owner.admin)
            .statusCode());

    String customReason = "other:Investigating duplicate applications";
    var detailRes =
        send(
            "GET",
            "/api/admin/profiles/"
                + richId
                + "?reason="
                + java.net.URLEncoder.encode(customReason, java.nio.charset.StandardCharsets.UTF_8),
            owner.session,
            null,
            owner.admin);
    assertEquals(200, detailRes.statusCode(), detailRes.body());
    String detailBody = detailRes.body();
    assertFalse(detailBody.contains(MARKER), detailBody);
    for (String forbidden :
        List.of(
            "\"document\"",
            "\"filters\"",
            "\"notes\"",
            "\"object_key\"",
            "\"objectKey\"",
            "\"resume\"",
            "\"savedSearch\"",
            "\"matchScore\"",
            "\"tracker\"",
            "\"activeSessions\"",
            "\"twoStep\"",
            "\"totp\"",
            "\"recoveryCodes\"",
            "\"passwordHash\"",
            "enc-secret-value")) {
      assertFalse(detailBody.contains(forbidden), forbidden + " leaked in " + detailBody);
    }

    var detail = JSONObjectUtils.parse(detailBody);
    assertEquals(richId, ((Number) detail.get("accountId")).longValue());
    assertEquals("suite.rich.kapoor", detail.get("username"));
    @SuppressWarnings("unchecked")
    var contact = (Map<String, Object>) detail.get("contact");
    assertEquals("suite-rich.kapoor@example.test", contact.get("email"));
    assertEquals("rohan.contact@example.test", contact.get("contactEmail"));
    assertEquals("+91-9876543210", contact.get("phone"));
    @SuppressWarnings("unchecked")
    var sectionDays = (Map<String, Object>) detail.get("sectionUpdatedDays");
    assertNotNull(sectionDays.get("education"));
    assertNotNull(sectionDays.get("preferences"));

    var targetDetail =
        send(
            "GET",
            "/api/admin/profiles/" + targetId + "?reason=safety",
            owner.session,
            null,
            owner.admin);
    assertEquals(200, targetDetail.statusCode(), targetDetail.body());
    assertFalse(targetDetail.body().contains(MARKER), targetDetail.body());

    var viewAudits =
        db.queryForList(
            """
            SELECT target_type, target_id, reason FROM jobs.admin_audit_events
            WHERE action='profiles.view' AND outcome='ok' AND actor_account_id=? AND target_id=?
            ORDER BY at DESC
            """,
            owner.id,
            Long.toString(richId));
    assertEquals(1, viewAudits.size());
    assertEquals("account", viewAudits.getFirst().get("target_type"));
    assertEquals(customReason, viewAudits.getFirst().get("reason"));

    var disabled =
        send(
            "PUT",
            "/api/admin/settings/owner_profile_view",
            owner.session,
            "{\"value\":false,\"reason\":\"turn owner profile view back off now\"}",
            owner.admin);
    assertEquals(204, disabled.statusCode(), disabled.body());
    assertEquals(
        409, send("GET", "/api/admin/profiles", owner.session, null, owner.admin).statusCode());
  }

  private long userAt(String slug, String fullName, Instant createdAt) {
    String email = "suite-" + slug + "@example.test";
    db.update(
        """
        INSERT INTO app.users(
          email, email_verified_at, username, full_name, created_at, last_login_at, status)
        VALUES (?,?,?,?,?,?, 'active')
        """,
        email,
        Timestamp.from(createdAt),
        "suite." + slug,
        fullName,
        Timestamp.from(createdAt),
        Timestamp.from(createdAt));
    return db.queryForObject("SELECT id FROM app.users WHERE email=?", Long.class, email);
  }

  private int countAudit(String action, long actorId, String outcome) {
    Integer n =
        db.queryForObject(
            """
            SELECT count(*) FROM jobs.admin_audit_events
            WHERE action=? AND actor_account_id=? AND outcome=?
            """,
            Integer.class,
            action,
            actorId,
            outcome);
    return n == null ? 0 : n;
  }

  private long opsJob() throws Exception {
    deleteOpsFixture();
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"))) {
      JobSeed.insert(
          c,
          new HashMap<>(),
          new JobSeed.Job(
              88021,
              "ops api fixture",
              "Ops Api Fixture",
              new String[] {"software_it"},
              new String[] {"Bengaluru"},
              new String[] {"IN"},
              "",
              "full-time",
              null,
              null,
              "2026-12-01T00:00:00Z",
              "https://example.test/apply",
              "A public role."));
    }
    var ids = db.queryForList("SELECT id FROM jobs.published_jobs WHERE id=88021", Long.class);
    assertFalse(ids.isEmpty(), "ops fixture was not published");
    return 88021L;
  }

  private void deleteOpsFixture() {
    if (System.getenv("NAUKRI247_CI_CRAWLER_PASSWORD") == null) return;
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var s = c.createStatement()) {
      s.execute(
          "DELETE FROM jobs.staged_sources WHERE company IN ('Ops Api Staged', 'Ops Api Fixture')");
      s.execute("DELETE FROM jobs.job_sources WHERE job_id=88021");
      s.execute("DELETE FROM jobs.jobs WHERE id=88021");
      s.execute(
          """
          DELETE FROM jobs.boards WHERE company_id IN
            (SELECT id FROM jobs.companies WHERE domain IN ('opsapifixture.example', 'opsapistaged.example'))
          """);
      s.execute(
          "DELETE FROM jobs.companies WHERE domain IN ('opsapifixture.example',"
              + " 'opsapistaged.example')");
    } catch (Exception ignored) {
      // The fixture is absent on a database that has not seeded it.
    }
  }

  private void deleteFixtureJob() {
    if (System.getenv("NAUKRI247_CI_CRAWLER_PASSWORD") == null) return;
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var s = c.createStatement()) {
      s.execute("DELETE FROM jobs.job_sources WHERE job_id=88011");
      s.execute("DELETE FROM jobs.jobs WHERE id=88011");
      s.execute(
          """
          DELETE FROM jobs.boards WHERE token LIKE 'ci-%' AND company_id IN
            (SELECT id FROM jobs.companies WHERE domain='adminreportco.example')
          """);
      s.execute("DELETE FROM jobs.companies WHERE domain='adminreportco.example'");
    } catch (Exception ignored) {
      // The fixture is absent on a database that has not seeded it.
    }
  }

  private long publishedJob() throws Exception {
    deleteFixtureJob();
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"))) {
      JobSeed.insert(
          c,
          new HashMap<>(),
          new JobSeed.Job(
              88011,
              "admin report fixture",
              "Admin Report Co",
              new String[] {"software_it"},
              new String[] {"Bengaluru"},
              new String[] {"IN"},
              "",
              "full-time",
              null,
              null,
              "2026-12-01T00:00:00Z",
              "https://example.test/apply",
              "A public role."));
    }
    var ids = db.queryForList("SELECT id FROM jobs.published_jobs WHERE id=88011", Long.class);
    assertFalse(ids.isEmpty(), "seeded job was not published");
    return ids.getFirst();
  }

  private UUID flow(String preauth, String username, String email) {
    UUID id = UUID.randomUUID();
    var expiry = Timestamp.from(clock.instant().plus(Duration.ofMinutes(20)));
    db.update(
        """
        INSERT INTO app.auth_flows(
          id, preauth_hash, kind, stage, username, full_name, email, created_at, expires_at)
        VALUES (?,?, 'signup', 'totp', ?, 'Pilot User', ?, ?, ?)
        """,
        id,
        Crypto.hash(preauth),
        username,
        email,
        accounts.now(),
        expiry);
    db.update(
        "INSERT INTO app.username_claims(username, flow_id, expires_at) VALUES (?,?,?)",
        username,
        id,
        expiry);
    return id;
  }

  private void setting(String key, String json) {
    db.update(
        """
        INSERT INTO jobs.admin_settings(key, value) VALUES (?, CAST(? AS jsonb))
        ON CONFLICT (key) DO UPDATE SET value=EXCLUDED.value
        """,
        key,
        json);
  }

  private void plant(long id) {
    db.update(
        """
        INSERT INTO app.profiles(user_id, version, document, updated_at)
        VALUES (?, 1, CAST(? AS jsonb), ?)
        """,
        id,
        "{\"kind\":\"" + MARKER + "\"}",
        accounts.now());
    db.update(
        """
        INSERT INTO app.search_preferences(user_id, name, filters)
        VALUES (?, ?, CAST(? AS jsonb))
        """,
        id,
        "marked",
        "{\"q\":\"" + MARKER + "\"}");
    db.update(
        """
        INSERT INTO app.applications(
          id, user_id, job_id, status, title, company, location, job_link, description, notes, updated_at)
        VALUES (?, ?, 1, 'saved', ?, 'Co', 'Bengaluru', 'https://example.test/j', ?, ?, ?)
        """,
        UUID.randomUUID(),
        id,
        MARKER,
        MARKER,
        MARKER,
        accounts.now());
    db.update(
        """
        INSERT INTO app.resume_uploads(
          id, user_id, object_key, media_type, size_bytes, profile_version, created_at, state)
        VALUES (?, ?, ?, 'application/pdf', 12, 1, ?, 'stored')
        """,
        UUID.randomUUID(),
        id,
        "resume/" + MARKER,
        accounts.now());
    db.update(
        "INSERT INTO app.job_actions(user_id, job_id, visibility) VALUES (?, 1, 'hidden')", id);
  }

  private Actor actor(String role, long id, String grant) {
    if (grant != null)
      db.update(
          """
          INSERT INTO jobs.admin_grants(account_id, roles, granted_by, granted_at)
          VALUES (?, string_to_array(?, ','), ?, ?)
          """,
          id,
          grant,
          actors.get("owner").id,
          accounts.now());
    db.update("UPDATE app.users SET totp_enabled_at=? WHERE id=?", accounts.now(), id);
    ConsentFixture.accepted(accounts, id);
    var session = accounts.transaction(() -> accounts.issueSession(id));
    return new Actor(
        role, id, session.token(), AdminTestSessions.mint(db, accounts, session.token()));
  }

  private long user(String slug) {
    db.update(
        """
        INSERT INTO app.users(
          email, email_verified_at, username, full_name, created_at, last_login_at, status)
        VALUES (?,?,?,?,?,?, 'active')
        """,
        "suite-" + slug + "@example.test",
        accounts.now(),
        "suite." + slug,
        "Suite " + slug,
        accounts.now(),
        accounts.now());
    return db.queryForObject(
        "SELECT id FROM app.users WHERE email=?", Long.class, "suite-" + slug + "@example.test");
  }

  private void own(long id) {
    ownerProperties.put(OwnerId.PROPERTY, Long.toString(id));
    System.setProperty(OwnerId.PROPERTY, Long.toString(id));
    environment.getPropertySources().remove("admin-suite-test");
    environment
        .getPropertySources()
        .addFirst(new MapPropertySource("admin-suite-test", ownerProperties));
  }

  private void cleanup() {
    db.update("UPDATE jobs.admin_controls SET paused=false");
    deleteFixtureJob();
    environment.getSystemProperties().remove(UsageActivity.PROPERTY);
    db.update(
        """
        DELETE FROM jobs.admin_settings
        WHERE key IN (
          'pilot.invite_only_signup',
          'jobs_activity.enabled',
          'announcements.enabled',
          'digest.enabled',
          'owner_profile_view')
        """);
    db.update(
        "DELETE FROM jobs.admin_approvals WHERE proposed_by IN (SELECT id FROM app.users WHERE"
            + " email LIKE 'suite-%@example.test')");
    db.update(
        "DELETE FROM jobs.admin_announcements WHERE created_by IN (SELECT id FROM app.users WHERE"
            + " email LIKE 'suite-%@example.test')");
    db.update(
        "DELETE FROM jobs.privacy_requests WHERE account_id IN (SELECT id FROM app.users WHERE"
            + " email LIKE 'suite-%@example.test') OR recorded_by IN (SELECT id FROM app.users"
            + " WHERE email LIKE 'suite-%@example.test')");
    db.update(
        "DELETE FROM jobs.admin_grants WHERE account_id IN (SELECT id FROM app.users WHERE email"
            + " LIKE 'suite-%@example.test')");
    db.update(
        "DELETE FROM jobs.admin_sessions WHERE account_id IN (SELECT id FROM app.users WHERE email"
            + " LIKE 'suite-%@example.test')");
    db.update("DELETE FROM jobs.admin_staff_invites WHERE email LIKE 'suite-%@example.test'");
    db.update(
        "DELETE FROM jobs.admin_pilot_invites WHERE email LIKE 'suite-%@example.test' OR email LIKE"
            + " 'pilot-%@example.test'");
    db.update(
        "DELETE FROM jobs.admin_suspensions WHERE account_id IN (SELECT id FROM app.users WHERE"
            + " email LIKE 'suite-%@example.test')");
    db.update(
        "DELETE FROM jobs.admin_backup_codes WHERE account_id IN (SELECT id FROM app.users WHERE"
            + " email LIKE 'suite-%@example.test')");
    db.update(
        "DELETE FROM jobs.job_reports WHERE account_id IN (SELECT id FROM app.users WHERE email"
            + " LIKE 'suite-%@example.test')");
    deleteOpsFixture();
    db.update(
        "DELETE FROM app.auth_flows WHERE email LIKE 'pilot-%@example.test' OR email LIKE"
            + " 'suite-%@example.test'");
    db.update(
        """
        DELETE FROM app.sessions WHERE user_id IN
          (SELECT id FROM app.users WHERE email LIKE 'suite-%@example.test' OR email LIKE 'pilot-%@example.test')
        """);
    db.update(
        """
        DELETE FROM app.recovery_codes WHERE user_id IN
          (SELECT id FROM app.users WHERE email LIKE 'suite-%@example.test' OR email LIKE 'pilot-%@example.test')
        """);
    db.update(
        """
        DELETE FROM app.security_log WHERE user_id IN
          (SELECT id FROM app.users WHERE email LIKE 'suite-%@example.test' OR email LIKE 'pilot-%@example.test')
        """);
    db.update(
        """
        DELETE FROM app.profiles WHERE user_id IN
          (SELECT id FROM app.users WHERE email LIKE 'suite-%@example.test' OR email LIKE 'pilot-%@example.test')
        """);
    db.update(
        "DELETE FROM app.users WHERE email LIKE 'suite-%@example.test' OR email LIKE"
            + " 'pilot-%@example.test'");
  }

  private MockHttpServletRequest adminRequest(String method, String path, Actor actor) {
    var request = new MockHttpServletRequest(method, path);
    request.setCookies(
        new Cookie("__Host-naukri247_session", actor.session),
        new Cookie(AdminGuard.COOKIE, actor.admin));
    request.addHeader("X-Naukri247-Admin", "1");
    return request;
  }

  private HttpResponse<String> send(String method, String path, String session, String json)
      throws Exception {
    return send(method, path, session, json, null);
  }

  private HttpResponse<String> send(
      String method, String path, String session, String json, String admin) throws Exception {
    var builder = HttpRequest.newBuilder(URI.create("http://127.0.0.1:" + port + path));
    if (session != null) {
      String cookie = "__Host-naukri247_session=" + session;
      if (admin != null) cookie += "; " + AdminGuard.COOKIE + "=" + admin;
      builder.header("Cookie", cookie);
      if (json != null) builder.header("X-CSRF-Token", accounts.csrf(session));
    }
    if (json != null) {
      builder.header("Origin", "https://naukri247.test");
      builder.header("Content-Type", "application/json");
      builder.header("X-Naukri247-Admin", "1");
      builder.method(method, HttpRequest.BodyPublishers.ofString(json));
    } else if (method.equals("GET")) builder.GET();
    else builder.method(method, HttpRequest.BodyPublishers.noBody());
    return http.send(builder.build(), HttpResponse.BodyHandlers.ofString());
  }

  private static String code(HttpResponse<String> response) throws Exception {
    return (String) JSONObjectUtils.parse(response.body()).get("code");
  }

  private static Set<String> all() {
    return Set.of("owner", "support", "privacy", "catalog", "crawl_ops", "none");
  }

  private static Set<String> owner() {
    return Set.of("owner");
  }

  private static Set<String> catalog() {
    return Set.of("owner", "catalog");
  }

  private static Set<String> crawlOps() {
    return Set.of("owner", "crawl_ops");
  }

  record Actor(String role, long id, String session, String admin) {}

  record Probe(String name, String method, String path, String json, Set<String> allowed) {}
}
