package tech.naukri247.accounts;

import jakarta.servlet.http.HttpServletRequest;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.sql.Timestamp;
import java.time.Duration;
import java.time.Instant;
import java.time.LocalDate;
import java.util.HexFormat;
import java.util.LinkedHashMap;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Map;
import java.util.UUID;
import org.springframework.stereotype.Component;
import org.springframework.stereotype.Service;
import tools.jackson.databind.json.JsonMapper;

/** Owner controls and support actions. Catalog executors are registered beside this class. */
@Service
class AdminSuite {
  private final Accounts accounts;
  private final AdminGuard guard;
  private final AdminAudit audit;
  private final AdminFlags flags;
  private final AccountSettings settings;
  private final EmailSender sender;
  private final Settings config;
  private final Map<String, ApprovalExecutor> executors;
  private final JsonMapper json = JsonMapper.builder().build();

  AdminSuite(
      Accounts accounts,
      AdminGuard guard,
      AdminAudit audit,
      AdminFlags flags,
      AccountSettings settings,
      EmailSender sender,
      Settings config,
      List<ApprovalExecutor> executors) {
    this.accounts = accounts;
    this.guard = guard;
    this.audit = audit;
    this.flags = flags;
    this.settings = settings;
    this.sender = sender;
    this.config = config;
    var map = new LinkedHashMap<String, ApprovalExecutor>();
    for (var executor : executors) map.put(executor.type(), executor);
    this.executors = Map.copyOf(map);
  }

  Map<String, Object> summary(HttpServletRequest request) {
    var ctx = guard.authorize(request, null, false, "admin.summary");
    if (!ctx.owner && ctx.permissions.isEmpty()) guard.deny(ctx, "admin.summary", "role", "any");
    var body = new LinkedHashMap<String, Object>();
    if (ctx.allowed("approvals.decide")) {
      Integer waiting =
          accounts.db.queryForObject(
              "SELECT count(*) FROM jobs.admin_approvals WHERE status='pending' AND expires_at > ?",
              Integer.class,
              accounts.now());
      body.put("approvalsWaiting", waiting == null ? 0 : waiting);
    }
    if (ctx.allowed("catalog.reports.resolve")) {
      Integer reports =
          accounts.db.queryForObject(
              "SELECT count(*) FROM jobs.job_reports WHERE status='open'", Integer.class);
      body.put("openReports", reports == null ? 0 : reports);
    }
    if (ctx.allowed("privacy.record")
        || ctx.allowed("privacy.fulfil")
        || ctx.allowed("privacy.approve")) {
      Integer privacy =
          accounts.db.queryForObject(
              "SELECT count(*) FROM jobs.privacy_requests WHERE status IN ('received', 'approved')",
              Integer.class);
      body.put("openPrivacyRequests", privacy == null ? 0 : privacy);
    }
    if (ctx.allowed("crawl.read") || ctx.allowed("dashboard.read")) {
      var runs =
          accounts.db.queryForList(
              """
              SELECT started_at, finished_at, boards_ok, boards_not_modified, boards_failed
              FROM jobs.crawl_runs ORDER BY id DESC LIMIT 1
              """);
      long failed = 0;
      long total = 0;
      String endedAt = null;
      if (!runs.isEmpty()) {
        var run = runs.getFirst();
        failed = AdminRows.num(run.get("boards_failed"));
        total =
            AdminRows.num(run.get("boards_ok"))
                + AdminRows.num(run.get("boards_not_modified"))
                + failed;
        if (run.get("finished_at") != null)
          endedAt = AdminRows.instant(run.get("finished_at")).toString();
      }
      body.put("lastRunFailedBoards", failed);
      body.put("lastRunTotalBoards", total);
      body.put("lastRunEndedAt", endedAt);
      body.put("crawlScheduleIst", config.crawlScheduleIst);
    } else if (ctx.allowed("controls.write") && !config.crawlScheduleIst.isEmpty()) {
      body.put("crawlScheduleIst", config.crawlScheduleIst);
    }
    return body;
  }

  Map<String, Object> staff(HttpServletRequest request) {
    guard.authorize(request, "staff.manage", false, "staff.list");
    var items =
        accounts.db.queryForList(
            """
            SELECT g.account_id, g.roles, g.granted_at, u.email
            FROM jobs.admin_grants g JOIN app.users u ON u.id = g.account_id
            ORDER BY g.granted_at DESC
            """);
    return page(
        items.stream()
            .map(
                row -> {
                  var item = new LinkedHashMap<String, Object>();
                  item.put("accountId", AdminRows.num(row.get("account_id")));
                  item.put("email", AdminPermissions.maskEmail((String) row.get("email")));
                  item.put("roles", AdminRows.texts(row.get("roles")));
                  item.put("grantedAt", AdminRows.instant(row.get("granted_at")).toString());
                  return item;
                })
            .toList());
  }

  Map<String, Object> invite(HttpServletRequest request, Map<String, Object> body) {
    var ctx = guard.authorize(request, "staff.manage", true, "staff.invite");
    String reason = guard.reason(ctx, body, "staff.invite");
    String email = Accounts.email(body.get("email") == null ? null : body.get("email").toString());
    var roles = AdminPermissions.normalize(body.get("roles"));
    var user =
        accounts.db.queryForList(
            "SELECT id, email_verified_at FROM app.users WHERE email=?", email);
    if (user.isEmpty() || user.getFirst().get("email_verified_at") == null)
      failed(ctx, "staff.invite", "account", null, reason);
    if (guard.owner(AdminRows.num(user.getFirst().get("id"))))
      guard.deny(ctx, "staff.invite", "account", user.getFirst().get("id").toString());
    long accountId = AdminRows.num(user.getFirst().get("id"));
    Integer pending =
        accounts.db.queryForObject(
            """
            SELECT count(*) FROM jobs.admin_staff_invites
            WHERE email=? AND accepted_at IS NULL AND cancelled_at IS NULL AND expires_at>?
            """,
            Integer.class,
            email,
            accounts.now());
    if (pending != null && pending > 0)
      failed(ctx, "staff.invite", "account", Long.toString(accountId), reason);
    String token = accounts.crypto.token();
    UUID id = UUID.randomUUID();
    Instant expires = accounts.clock.instant().plus(Duration.ofDays(7));
    accounts.db.update(
        """
        INSERT INTO jobs.admin_staff_invites(id, token_hash, email, roles, invited_by, expires_at)
        VALUES (?,?,?,string_to_array(?, ','),?,?)
        """,
        id,
        Crypto.hash(token),
        email,
        String.join(",", roles),
        ctx.accountId(),
        Timestamp.from(expires));
    sendStaffInvite(accountId, email, token);
    audit.ok(
        ctx,
        "staff.invite",
        "staff_invite",
        id.toString(),
        reason,
        Map.of("accountId", accountId, "roles", roles, "email", AdminPermissions.maskEmail(email)));
    return Map.of("id", id.toString(), "expiresAt", expires.toString(), "token", token);
  }

  void cancelInvite(HttpServletRequest request, String id, Map<String, Object> body) {
    var ctx = guard.authorize(request, "staff.manage", false, "staff.invite.cancel");
    String reason = guard.reason(ctx, body, "staff.invite.cancel");
    UUID inviteId = parseId(id);
    int n =
        accounts.db.update(
            """
            UPDATE jobs.admin_staff_invites SET cancelled_at=?
            WHERE id=? AND accepted_at IS NULL AND cancelled_at IS NULL
            """,
            accounts.now(),
            inviteId);
    if (n != 1) failed(ctx, "staff.invite.cancel", "staff_invite", id, reason);
    audit.ok(ctx, "staff.invite.cancel", "staff_invite", id, reason, Map.of());
  }

  Map<String, Object> acceptInvite(HttpServletRequest request, Map<String, Object> body) {
    if (!"1".equals(request.getHeader("X-Naukri247-Admin"))) throw new ApiError(403, "csrf");
    var session = accounts.session(Security.cookie(request, "__Host-naukri247_session"), true);
    var ctx =
        new AdminContext(
            session,
            null,
            guard.owner(session.user().id()),
            List.of(),
            java.util.Set.of(),
            true,
            null,
            null,
            null,
            UUID.randomUUID().toString());
    String token = body == null || body.get("token") == null ? "" : body.get("token").toString();
    Boolean twoStep =
        accounts.db.queryForObject(
            "SELECT totp_enabled_at IS NOT NULL FROM app.users WHERE id=?",
            Boolean.class,
            session.user().id());
    if (!Boolean.TRUE.equals(twoStep)) {
      audit.terminal(
          ctx,
          "staff.invite.accept",
          "account",
          Long.toString(session.user().id()),
          null,
          Map.of(),
          "failed");
      throw new ApiError(403, "forbidden");
    }
    var rows =
        accounts.db.queryForList(
            "SELECT * FROM jobs.admin_staff_invites WHERE token_hash=? FOR UPDATE",
            Crypto.hash(token));
    if (rows.isEmpty()) {
      audit.terminal(ctx, "staff.invite.accept", "staff_invite", null, null, Map.of(), "failed");
      throw new ApiError(422, "invalid");
    }
    var row = rows.getFirst();
    if (row.get("accepted_at") != null
        || row.get("cancelled_at") != null
        || !AdminRows.instant(row.get("expires_at")).isAfter(accounts.clock.instant())
        || !session.user().email().equals(row.get("email"))) {
      audit.terminal(
          ctx,
          "staff.invite.accept",
          "staff_invite",
          row.get("id").toString(),
          null,
          Map.of(),
          "failed");
      throw new ApiError(422, "invalid");
    }
    var roles = new LinkedHashSet<>(AdminRows.texts(row.get("roles")));
    var existing =
        accounts.db.queryForList(
            "SELECT roles FROM jobs.admin_grants WHERE account_id=?", session.user().id());
    if (!existing.isEmpty()) roles.addAll(AdminRows.texts(existing.getFirst().get("roles")));
    accounts.db.update(
        """
        INSERT INTO jobs.admin_grants(account_id, roles, granted_by, granted_at)
        VALUES (?, string_to_array(?, ','), ?, ?)
        ON CONFLICT (account_id) DO UPDATE
          SET roles = EXCLUDED.roles, granted_by = EXCLUDED.granted_by, granted_at = EXCLUDED.granted_at
        """,
        session.user().id(),
        String.join(",", roles),
        AdminRows.num(row.get("invited_by")),
        accounts.now());
    accounts.db.update(
        "UPDATE jobs.admin_staff_invites SET accepted_at=?, accepted_by=? WHERE id=?",
        accounts.now(),
        session.user().id(),
        row.get("id"));
    AdminGuard.revokeAccount(accounts.db, session.user().id());
    audit.ok(
        ctx,
        "staff.invite.accept",
        "account",
        Long.toString(session.user().id()),
        null,
        Map.of("roles", List.copyOf(roles)));
    return Map.of("accountId", session.user().id(), "roles", List.copyOf(roles));
  }

  void setRoles(HttpServletRequest request, long accountId, Map<String, Object> body) {
    var ctx = guard.authorize(request, "staff.manage", true, "staff.roles");
    String reason = guard.reason(ctx, body, "staff.roles");
    if (accountId == ctx.accountId() || guard.owner(accountId))
      guard.deny(ctx, "staff.roles", "account", Long.toString(accountId));
    var roles = AdminPermissions.normalize(body.get("roles"));
    int n =
        accounts.db.update(
            """
            UPDATE jobs.admin_grants SET roles=string_to_array(?, ','), granted_by=?, granted_at=?
            WHERE account_id=?
            """,
            String.join(",", roles),
            ctx.accountId(),
            accounts.now(),
            accountId);
    if (n != 1) failed(ctx, "staff.roles", "account", Long.toString(accountId), reason);
    AdminGuard.revokeAccount(accounts.db, accountId);
    audit.ok(
        ctx, "staff.roles", "account", Long.toString(accountId), reason, Map.of("roles", roles));
  }

  void removeStaff(HttpServletRequest request, long accountId, Map<String, Object> body) {
    var ctx = guard.authorize(request, "staff.manage", true, "staff.remove");
    String reason = guard.reason(ctx, body, "staff.remove");
    if (accountId == ctx.accountId() || guard.owner(accountId))
      guard.deny(ctx, "staff.remove", "account", Long.toString(accountId));
    int n = accounts.db.update("DELETE FROM jobs.admin_grants WHERE account_id=?", accountId);
    if (n != 1) failed(ctx, "staff.remove", "account", Long.toString(accountId), reason);
    AdminGuard.revokeAccount(accounts.db, accountId);
    audit.ok(ctx, "staff.remove", "account", Long.toString(accountId), reason, Map.of());
  }

  Map<String, Object> approvals(HttpServletRequest request, String status) {
    var ctx = guard.authorize(request, null, false, "approvals.list");
    expireApprovals();
    boolean decide = ctx.allowed("approvals.decide");
    var rows =
        decide
            ? accounts.db.queryForList(
                """
                SELECT * FROM jobs.admin_approvals
                WHERE (?::text IS NULL OR status=?)
                ORDER BY proposed_at DESC LIMIT 50
                """,
                blank(status),
                blank(status))
            : accounts.db.queryForList(
                """
                SELECT * FROM jobs.admin_approvals
                WHERE proposed_by=? AND (?::text IS NULL OR status=?)
                ORDER BY proposed_at DESC LIMIT 50
                """,
                ctx.accountId(),
                blank(status),
                blank(status));
    return page(rows.stream().map(AdminSuite::approvalView).toList());
  }

  Map<String, Object> approval(HttpServletRequest request, String id) {
    var ctx = guard.authorize(request, null, false, "approvals.read");
    expireApprovals();
    var row = oneApproval(id);
    if (!ctx.allowed("approvals.decide")
        && AdminRows.num(row.get("proposed_by")) != ctx.accountId())
      guard.deny(ctx, "approvals.read", "approval", id);
    return approvalView(row);
  }

  void decide(HttpServletRequest request, String id, boolean approve, Map<String, Object> body) {
    var ctx =
        guard.authorize(
            request, "approvals.decide", true, approve ? "approvals.approve" : "approvals.reject");
    String action = approve ? "approvals.approve" : "approvals.reject";
    String reason = guard.reason(ctx, body, action);
    var row = oneApproval(id);
    if (!"pending".equals(row.get("status"))) failed(ctx, action, "approval", id, reason);
    if (!AdminRows.instant(row.get("expires_at")).isAfter(accounts.clock.instant())) {
      accounts.db.update(
          "UPDATE jobs.admin_approvals SET status='expired' WHERE id=? AND status='pending'",
          AdminRows.uuid(row.get("id")));
      failed(ctx, action, "approval", id, reason);
    }
    if (!approve) {
      accounts.db.update(
          """
          UPDATE jobs.admin_approvals
          SET status='rejected', decided_by=?, decided_at=?, decision_reason=?
          WHERE id=? AND status='pending'
          """,
          ctx.accountId(),
          accounts.now(),
          reason,
          AdminRows.uuid(row.get("id")));
      if ("privacy_request".equals(row.get("type"))) rejectPrivacy(row);
      if ("announcement".equals(row.get("type"))) rejectAnnouncement(row);
      if ("board_enrollment".equals(row.get("type"))) {
        var enrollment = executors.get("board_enrollment");
        if (enrollment instanceof BoardEnrollmentExecutor board)
          board.reject(readPayload(row.get("payload")));
      }
      audit.ok(ctx, action, "approval", id, reason, Map.of("type", row.get("type")));
      return;
    }
    var executor = executors.get(row.get("type").toString());
    if (executor == null) {
      audit.terminal(
          ctx, action, "approval", id, reason, Map.of("type", row.get("type")), "failed");
      throw new ApiError(409, "conflict");
    }
    try {
      executor.execute(readPayload(row.get("payload")), accounts.now());
    } catch (ApiError e) {
      audit.terminal(
          ctx, action, "approval", id, reason, Map.of("type", row.get("type")), "failed");
      throw e;
    }
    int n =
        accounts.db.update(
            """
            UPDATE jobs.admin_approvals
            SET status='approved', decided_by=?, decided_at=?, decision_reason=?
            WHERE id=? AND status='pending'
            """,
            ctx.accountId(),
            accounts.now(),
            reason,
            AdminRows.uuid(row.get("id")));
    if (n != 1) failed(ctx, action, "approval", id, reason);
    audit.ok(
        ctx,
        action,
        "approval",
        id,
        reason,
        Map.of("type", row.get("type"), "sha256", row.get("payload_sha256")));
  }

  Map<String, Object> controls(HttpServletRequest request) {
    guard.authorize(request, "controls.write", false, "controls.read");
    return page(
        accounts.db.queryForList("SELECT * FROM jobs.admin_controls ORDER BY key").stream()
            .map(AdminSuite::controlView)
            .toList());
  }

  void setControl(HttpServletRequest request, String key, Map<String, Object> body) {
    var ctx = guard.authorize(request, "controls.write", true, "controls.write");
    String reason = guard.reason(ctx, body, "controls.write");
    if (!key.equals("crawl_scheduled") && !key.equals("digest_scheduled"))
      failed(ctx, "controls.write", "control", key, reason);
    if (!(body.get("paused") instanceof Boolean))
      failed(ctx, "controls.write", "control", key, reason);
    boolean paused = (Boolean) body.get("paused");
    int n =
        accounts.db.update(
            """
            UPDATE jobs.admin_controls SET paused=?, reason=?, changed_by=?, changed_at=? WHERE key=?
            """,
            paused,
            reason,
            ctx.accountId(),
            accounts.now(),
            key);
    if (n != 1) failed(ctx, "controls.write", "control", key, reason);
    audit.ok(ctx, "controls.write", "control", key, reason, Map.of("paused", paused));
  }

  Map<String, Object> settingsList(HttpServletRequest request) {
    guard.authorize(request, "settings.write", false, "settings.read");
    var stored = new LinkedHashMap<String, Object>();
    for (var row : accounts.db.queryForList("SELECT key, value FROM jobs.admin_settings"))
      stored.put((String) row.get("key"), AdminFlags.bool(row.get("value"), false));
    var items = new java.util.ArrayList<Map<String, Object>>();
    for (String key : AdminFlags.KEYS) {
      var item = new LinkedHashMap<String, Object>();
      item.put("key", key);
      item.put("value", stored.containsKey(key) ? stored.get(key) : AdminFlags.defaults().get(key));
      items.add(item);
    }
    return page(items);
  }

  void setSetting(HttpServletRequest request, String key, Map<String, Object> body) {
    var ctx = guard.authorize(request, "settings.write", true, "settings.write");
    String reason = guard.reason(ctx, body, "settings.write");
    if (!AdminFlags.known(key) || !(body.get("value") instanceof Boolean))
      failed(ctx, "settings.write", "setting", key, reason);
    boolean value = (Boolean) body.get("value");
    accounts.db.update(
        """
        INSERT INTO jobs.admin_settings(key, value, reason, changed_by, changed_at)
        VALUES (?, CAST(? AS jsonb), ?, ?, ?)
        ON CONFLICT (key) DO UPDATE
          SET value = EXCLUDED.value, reason = EXCLUDED.reason,
              changed_by = EXCLUDED.changed_by, changed_at = EXCLUDED.changed_at
        """,
        key,
        value ? "true" : "false",
        reason,
        ctx.accountId(),
        accounts.now());
    audit.ok(ctx, "settings.write", "setting", key, reason, Map.of("value", value));
  }

  Map<String, Object> announcements(HttpServletRequest request) {
    var ctx = guard.authorize(request, null, false, "announcements.list");
    if (!ctx.allowed("announcements.draft") && !ctx.allowed("announcements.approve"))
      guard.deny(ctx, "announcements.list", "announcement", null);
    return page(
        accounts
            .db
            .queryForList(
                "SELECT * FROM jobs.admin_announcements ORDER BY created_at DESC LIMIT 50")
            .stream()
            .map(AdminSuite::announcementView)
            .toList());
  }

  Map<String, Object> draftAnnouncement(HttpServletRequest request, Map<String, Object> body) {
    var ctx = guard.authorize(request, "announcements.draft", false, "announcements.draft");
    String reason = guard.reason(ctx, body, "announcements.draft");
    Announcement draft = announcement(body);
    UUID id = UUID.randomUUID();
    accounts.db.update(
        """
        INSERT INTO jobs.admin_announcements(id, body, link_path, starts_at, ends_at, status, created_by)
        VALUES (?,?,?,?,?,'draft',?)
        """,
        id,
        draft.body,
        draft.link,
        draft.starts,
        draft.ends,
        ctx.accountId());
    audit.ok(ctx, "announcements.draft", "announcement", id.toString(), reason, Map.of());
    return Map.of("id", id.toString(), "status", "draft");
  }

  void submitAnnouncement(HttpServletRequest request, String id, Map<String, Object> body) {
    var ctx = guard.authorize(request, "announcements.draft", false, "announcements.submit");
    String reason = guard.reason(ctx, body, "announcements.submit");
    var row = oneAnnouncement(id);
    if (!"draft".equals(row.get("status")))
      failed(ctx, "announcements.submit", "announcement", id, reason);
    var payload = new LinkedHashMap<String, Object>();
    payload.put("announcementId", id);
    payload.put("body", row.get("body"));
    payload.put("linkPath", row.get("link_path"));
    payload.put(
        "startsAt",
        row.get("starts_at") == null ? null : AdminRows.instant(row.get("starts_at")).toString());
    payload.put(
        "endsAt",
        row.get("ends_at") == null ? null : AdminRows.instant(row.get("ends_at")).toString());
    UUID approvalId = queue(ctx, "announcement", payload, reason);
    accounts.db.update(
        "UPDATE jobs.admin_announcements SET status='pending', approval_id=? WHERE id=? AND"
            + " status='draft'",
        approvalId,
        AdminRows.uuid(row.get("id")));
    audit.ok(
        ctx,
        "announcements.submit",
        "announcement",
        id,
        reason,
        Map.of("approvalId", approvalId.toString()));
  }

  void endAnnouncement(HttpServletRequest request, String id, Map<String, Object> body) {
    var ctx = guard.authorize(request, "announcements.approve", true, "announcements.end");
    String reason = guard.reason(ctx, body, "announcements.end");
    int n =
        accounts.db.update(
            """
            UPDATE jobs.admin_announcements SET status='ended', ended_at=?
            WHERE id=? AND status='published'
            """,
            accounts.now(),
            parseId(id));
    if (n != 1) failed(ctx, "announcements.end", "announcement", id, reason);
    audit.ok(ctx, "announcements.end", "announcement", id, reason, Map.of());
  }

  Map<String, Object> activeAnnouncement() {
    var body = new LinkedHashMap<String, Object>();
    body.put("announcement", null);
    if (!flags.announcementsEnabled()) return body;
    var rows =
        accounts.db.queryForList(
            """
            SELECT id, body, link_path FROM jobs.admin_announcements
            WHERE status='published'
              AND (starts_at IS NULL OR starts_at<=?)
              AND (ends_at IS NULL OR ends_at>?)
            ORDER BY published_at DESC NULLS LAST
            LIMIT 1
            """,
            accounts.now(),
            accounts.now());
    if (rows.isEmpty()) return body;
    var row = rows.getFirst();
    var item = new LinkedHashMap<String, Object>();
    item.put("id", row.get("id").toString());
    item.put("text", row.get("body"));
    item.put("link", row.get("link_path"));
    body.put("announcement", item);
    return body;
  }

  Map<String, Object> lookup(HttpServletRequest request, String email, String id) {
    var ctx = guard.authorize(request, "accounts.lookup", false, "accounts.lookup");
    if ((email == null) == (id == null)) failed(ctx, "accounts.lookup", "account", null, null);
    Map<String, Object> user =
        email != null ? findEmail(ctx, Accounts.email(email)) : findId(ctx, accountId(id, ctx));
    guard.protect(ctx, AdminRows.num(user.get("id")), "accounts.lookup");
    audit.ok(
        ctx,
        "accounts.lookup",
        "account",
        user.get("id").toString(),
        null,
        Map.of("email", AdminPermissions.maskEmail((String) user.get("email"))));
    return accountView(user);
  }

  Map<String, Object> emailEvents(HttpServletRequest request, long accountId) {
    var ctx = guard.authorize(request, "accounts.lookup", false, "accounts.email_events");
    guard.protect(ctx, accountId, "accounts.email_events");
    var items =
        accounts
            .db
            .queryForList(
                """
                SELECT id, type, provider_message_id, status, at
                FROM jobs.email_delivery_events WHERE account_id=?
                ORDER BY at DESC LIMIT 20
                """,
                accountId)
            .stream()
            .map(
                row -> {
                  var item = new LinkedHashMap<String, Object>();
                  item.put("id", row.get("id").toString());
                  item.put("type", row.get("type"));
                  item.put("providerMessageId", row.get("provider_message_id"));
                  item.put("status", row.get("status"));
                  item.put("at", AdminRows.instant(row.get("at")).toString());
                  return item;
                })
            .toList();
    return page(items);
  }

  void resendVerification(HttpServletRequest request, long accountId, Map<String, Object> body) {
    var ctx =
        guard.authorize(
            request, "accounts.verification.resend", false, "accounts.verification.resend");
    String reason = guard.reason(ctx, body, "accounts.verification.resend");
    guard.protect(ctx, accountId, "accounts.verification.resend");
    var user = requireUser(accountId);
    try {
      EmailContext.run(
          accountId,
          "verification",
          () ->
              sender.sendText(
                  (String) user.get("email"),
                  "Your naukri247 email",
                  "Your naukri247 account email is confirmed. If you did not ask for this, you can"
                      + " ignore it."));
    } catch (RuntimeException e) {
      audit.terminal(
          ctx,
          "accounts.verification.resend",
          "account",
          Long.toString(accountId),
          reason,
          Map.of(),
          "failed");
      throw new ApiError(503, "email_unavailable");
    }
    audit.ok(
        ctx, "accounts.verification.resend", "account", Long.toString(accountId), reason, Map.of());
  }

  void revokeSessions(HttpServletRequest request, long accountId, Map<String, Object> body) {
    var ctx =
        guard.authorize(request, "accounts.sessions.revoke", false, "accounts.sessions.revoke");
    String reason = guard.reason(ctx, body, "accounts.sessions.revoke");
    guard.protect(ctx, accountId, "accounts.sessions.revoke");
    requireUser(accountId);
    accounts.db.update("DELETE FROM app.sessions WHERE user_id=?", accountId);
    AdminGuard.revokeAccount(accounts.db, accountId);
    audit.ok(
        ctx, "accounts.sessions.revoke", "account", Long.toString(accountId), reason, Map.of());
  }

  void suspend(HttpServletRequest request, long accountId, Map<String, Object> body) {
    var ctx = guard.authorize(request, "accounts.suspend", false, "accounts.suspend");
    String reason = guard.reason(ctx, body, "accounts.suspend");
    guard.protect(ctx, accountId, "accounts.suspend");
    if (guard.owner(accountId))
      guard.deny(ctx, "accounts.suspend", "account", Long.toString(accountId));
    requireUser(accountId);
    Instant until = body.get("until") == null ? null : parseTime(body.get("until").toString());
    accounts.db.update(
        """
        INSERT INTO jobs.admin_suspensions(account_id, reason, until, suspended_by, suspended_at, restored_at, restored_by)
        VALUES (?,?,?,?,?,NULL,NULL)
        ON CONFLICT (account_id) DO UPDATE
          SET reason=EXCLUDED.reason, until=EXCLUDED.until, suspended_by=EXCLUDED.suspended_by,
              suspended_at=EXCLUDED.suspended_at, restored_at=NULL, restored_by=NULL
        """,
        accountId,
        reason,
        until == null ? null : Timestamp.from(until),
        ctx.accountId(),
        accounts.now());
    accounts.db.update("DELETE FROM app.sessions WHERE user_id=?", accountId);
    AdminGuard.revokeAccount(accounts.db, accountId);
    audit.ok(
        ctx,
        "accounts.suspend",
        "account",
        Long.toString(accountId),
        reason,
        Map.of("until", until == null ? "" : until.toString()));
  }

  void restore(HttpServletRequest request, long accountId, Map<String, Object> body) {
    var ctx = guard.authorize(request, "accounts.suspend", false, "accounts.restore");
    String reason = guard.reason(ctx, body, "accounts.restore");
    guard.protect(ctx, accountId, "accounts.restore");
    int n =
        accounts.db.update(
            """
            UPDATE jobs.admin_suspensions SET restored_at=?, restored_by=?
            WHERE account_id=? AND restored_at IS NULL
            """,
            accounts.now(),
            ctx.accountId(),
            accountId);
    if (n != 1) failed(ctx, "accounts.restore", "account", Long.toString(accountId), reason);
    audit.ok(ctx, "accounts.restore", "account", Long.toString(accountId), reason, Map.of());
  }

  Map<String, Object> invites(HttpServletRequest request) {
    guard.authorize(request, "invites.pilot", false, "invites.list");
    return page(
        accounts
            .db
            .queryForList(
                "SELECT * FROM jobs.admin_pilot_invites ORDER BY created_at DESC LIMIT 50")
            .stream()
            .map(
                row -> {
                  var item = new LinkedHashMap<String, Object>();
                  item.put("id", row.get("id").toString());
                  item.put(
                      "email",
                      row.get("email") == null
                          ? null
                          : AdminPermissions.maskEmail((String) row.get("email")));
                  item.put("expiresAt", AdminRows.instant(row.get("expires_at")).toString());
                  item.put("used", row.get("used_at") != null);
                  item.put("revoked", row.get("revoked_at") != null);
                  return item;
                })
            .toList());
  }

  Map<String, Object> createInvite(HttpServletRequest request, Map<String, Object> body) {
    var ctx = guard.authorize(request, "invites.pilot", false, "invites.create");
    String reason = guard.reason(ctx, body, "invites.create");
    int days;
    try {
      days =
          body.get("expiresInDays") instanceof Number n
              ? n.intValue()
              : Integer.parseInt(body.get("expiresInDays").toString());
    } catch (Exception e) {
      failed(ctx, "invites.create", "pilot_invite", null, reason);
      throw new ApiError(422, "invalid");
    }
    if (days < 1 || days > 7) failed(ctx, "invites.create", "pilot_invite", null, reason);
    String email = null;
    if (body.get("email") != null && !body.get("email").toString().isBlank())
      email = Accounts.email(body.get("email").toString());
    String token = accounts.crypto.token();
    UUID id = UUID.randomUUID();
    Instant expires = accounts.clock.instant().plus(Duration.ofDays(days));
    accounts.db.update(
        """
        INSERT INTO jobs.admin_pilot_invites(id, token_hash, email, expires_at, created_by)
        VALUES (?,?,?,?,?)
        """,
        id,
        Crypto.hash(token),
        email,
        Timestamp.from(expires),
        ctx.accountId());
    audit.ok(
        ctx,
        "invites.create",
        "pilot_invite",
        id.toString(),
        reason,
        Map.of("email", email == null ? "" : AdminPermissions.maskEmail(email), "days", days));
    return Map.of("id", id.toString(), "expiresAt", expires.toString(), "token", token);
  }

  void revokeInvite(HttpServletRequest request, String id, Map<String, Object> body) {
    var ctx = guard.authorize(request, "invites.pilot", false, "invites.revoke");
    String reason = guard.reason(ctx, body, "invites.revoke");
    int n =
        accounts.db.update(
            """
            UPDATE jobs.admin_pilot_invites SET revoked_at=?
            WHERE id=? AND used_at IS NULL AND revoked_at IS NULL
            """,
            accounts.now(),
            parseId(id));
    if (n != 1) failed(ctx, "invites.revoke", "pilot_invite", id, reason);
    audit.ok(ctx, "invites.revoke", "pilot_invite", id, reason, Map.of());
  }

  Map<String, Object> privacy(HttpServletRequest request) {
    var ctx = guard.authorize(request, null, false, "privacy.list");
    if (!ctx.allowed("privacy.record")
        && !ctx.allowed("privacy.fulfil")
        && !ctx.allowed("privacy.approve"))
      guard.deny(ctx, "privacy.list", "privacy_request", null);
    return page(
        accounts
            .db
            .queryForList("SELECT * FROM jobs.privacy_requests ORDER BY recorded_at DESC LIMIT 50")
            .stream()
            .map(AdminSuite::privacyView)
            .toList());
  }

  Map<String, Object> recordPrivacy(HttpServletRequest request, Map<String, Object> body) {
    var ctx = guard.authorize(request, "privacy.record", false, "privacy.record");
    String reason = guard.reason(ctx, body, "privacy.record");
    long accountId = accountId(body.get("accountId"), ctx);
    guard.protect(ctx, accountId, "privacy.record");
    requireUser(accountId);
    String type = body.get("type") == null ? "" : body.get("type").toString();
    if (!List.of("export", "erasure", "correction", "other").contains(type))
      failed(ctx, "privacy.record", "account", Long.toString(accountId), reason);
    String channel = body.get("channel") == null ? "" : body.get("channel").toString().strip();
    if (channel.length() < 1 || channel.length() > 40)
      failed(ctx, "privacy.record", "account", Long.toString(accountId), reason);
    String note = body.get("note") == null ? null : body.get("note").toString();
    if (note != null && note.length() > 500)
      failed(ctx, "privacy.record", "account", Long.toString(accountId), reason);
    UUID id = UUID.randomUUID();
    accounts.db.update(
        """
        INSERT INTO jobs.privacy_requests(id, account_id, type, channel, note, status, recorded_by)
        VALUES (?,?,?,?,?,'received',?)
        """,
        id,
        accountId,
        type,
        channel,
        note,
        ctx.accountId());
    UUID approvalId = null;
    if (type.equals("export") || type.equals("erasure")) {
      var payload = new LinkedHashMap<String, Object>();
      payload.put("privacyRequestId", id.toString());
      payload.put("accountId", accountId);
      payload.put("requestType", type);
      approvalId = queue(ctx, "privacy_request", payload, reason);
      accounts.db.update(
          "UPDATE jobs.privacy_requests SET approval_id=? WHERE id=?", approvalId, id);
    }
    audit.ok(
        ctx,
        "privacy.record",
        "privacy_request",
        id.toString(),
        reason,
        Map.of("accountId", accountId, "type", type));
    var result = new LinkedHashMap<String, Object>();
    result.put("id", id.toString());
    result.put("status", "received");
    result.put("approvalId", approvalId == null ? null : approvalId.toString());
    return result;
  }

  void fulfil(HttpServletRequest request, String id, Map<String, Object> body) {
    var ctx = guard.authorize(request, "privacy.fulfil", true, "privacy.fulfil");
    String reason = guard.reason(ctx, body, "privacy.fulfil");
    var rows =
        accounts.db.queryForList(
            "SELECT * FROM jobs.privacy_requests WHERE id=? FOR UPDATE", parseId(id));
    if (rows.isEmpty()) failed(ctx, "privacy.fulfil", "privacy_request", id, reason);
    var row = rows.getFirst();
    long accountId = AdminRows.num(row.get("account_id"));
    guard.protect(ctx, accountId, "privacy.fulfil");
    String type = row.get("type").toString();
    boolean approval = type.equals("export") || type.equals("erasure");
    if (approval && !"approved".equals(row.get("status")))
      failed(ctx, "privacy.fulfil", "privacy_request", id, reason);
    if (!approval && !"received".equals(row.get("status")))
      failed(ctx, "privacy.fulfil", "privacy_request", id, reason);
    int n =
        accounts.db.update(
            """
            UPDATE jobs.privacy_requests
            SET status='fulfilled', fulfilled_by=?, fulfilled_at=?
            WHERE id=? AND status IN ('approved','received')
            """,
            ctx.accountId(),
            accounts.now(),
            parseId(id));
    if (n != 1) failed(ctx, "privacy.fulfil", "privacy_request", id, reason);
    var summary = new LinkedHashMap<String, Object>();
    summary.put("accountId", accountId);
    summary.put("type", type);
    if (type.equals("export")) {
      var receipt = settings.exportAccount(accountId);
      summary.put("sha256", receipt.sha256());
      summary.put("bytes", receipt.bytes());
    } else if (type.equals("erasure")) settings.eraseAccount(accountId);
    audit.ok(ctx, "privacy.fulfil", "privacy_request", id, reason, summary);
  }

  private UUID queue(AdminContext ctx, String type, Map<String, Object> payload, String reason) {
    String canonical;
    try {
      canonical = json.writeValueAsString(payload);
    } catch (Exception e) {
      throw new ApiError(422, "invalid");
    }
    String hash = sha256(canonical);
    UUID id = UUID.randomUUID();
    accounts.db.update(
        """
        INSERT INTO jobs.admin_approvals(id, type, payload, payload_sha256, status, proposed_by, expires_at)
        VALUES (?, ?, CAST(? AS jsonb), ?, 'pending', ?, ?)
        """,
        id,
        type,
        canonical,
        hash,
        ctx.accountId(),
        Timestamp.from(accounts.clock.instant().plus(Duration.ofDays(7))));
    return id;
  }

  private void expireApprovals() {
    accounts.db.update(
        """
        UPDATE jobs.admin_approvals SET status='expired'
        WHERE status='pending' AND expires_at<=?
        """,
        accounts.now());
  }

  private Map<String, Object> oneApproval(String id) {
    var rows =
        accounts.db.queryForList("SELECT * FROM jobs.admin_approvals WHERE id=?", parseId(id));
    if (rows.isEmpty()) throw new ApiError(422, "invalid");
    return rows.getFirst();
  }

  private Map<String, Object> oneAnnouncement(String id) {
    var rows =
        accounts.db.queryForList("SELECT * FROM jobs.admin_announcements WHERE id=?", parseId(id));
    if (rows.isEmpty()) throw new ApiError(422, "invalid");
    return rows.getFirst();
  }

  private void rejectPrivacy(Map<String, Object> approval) {
    var payload = readPayload(approval.get("payload"));
    accounts.db.update(
        """
        UPDATE jobs.privacy_requests SET status='rejected'
        WHERE id=?::uuid AND status='received'
        """,
        payload.get("privacyRequestId").toString());
  }

  private void rejectAnnouncement(Map<String, Object> approval) {
    var payload = readPayload(approval.get("payload"));
    accounts.db.update(
        """
        UPDATE jobs.admin_announcements SET status='draft', approval_id=NULL
        WHERE id=?::uuid AND status='pending'
        """,
        payload.get("announcementId").toString());
  }

  @SuppressWarnings("unchecked")
  private Map<String, Object> readPayload(Object value) {
    try {
      return json.readValue(value.toString(), Map.class);
    } catch (Exception e) {
      throw new ApiError(409, "conflict");
    }
  }

  private void sendStaffInvite(long accountId, String email, String token) {
    String text =
        "You are invited to help run naukri247. Open "
            + config.origin
            + "/admin and accept invite "
            + token
            + ". This invite expires in 7 days. Turn on two-step first.";
    try {
      EmailContext.run(
          accountId, "staff_invite", () -> sender.sendText(email, "naukri247 admin invite", text));
    } catch (RuntimeException e) {
      throw new ApiError(503, "email_unavailable");
    }
  }

  private Map<String, Object> findEmail(AdminContext ctx, String email) {
    var rows = accounts.db.queryForList("SELECT * FROM app.users WHERE email=?", email);
    if (rows.isEmpty()) {
      audit.terminal(ctx, "accounts.lookup", "account", null, null, Map.of(), "failed");
      throw new ApiError(404, "not_found");
    }
    return rows.getFirst();
  }

  private Map<String, Object> findId(AdminContext ctx, long id) {
    var rows = accounts.db.queryForList("SELECT * FROM app.users WHERE id=?", id);
    if (rows.isEmpty()) {
      audit.terminal(
          ctx, "accounts.lookup", "account", Long.toString(id), null, Map.of(), "failed");
      throw new ApiError(404, "not_found");
    }
    return rows.getFirst();
  }

  private Map<String, Object> requireUser(long id) {
    var rows = accounts.db.queryForList("SELECT * FROM app.users WHERE id=?", id);
    if (rows.isEmpty()) throw new ApiError(422, "invalid");
    return rows.getFirst();
  }

  private long accountId(Object raw, AdminContext ctx) {
    String text;
    if (raw instanceof Number n && n.doubleValue() == n.longValue() && n.longValue() > 0)
      text = Long.toString(n.longValue());
    else text = raw == null ? "" : raw.toString().strip();
    Long parsed = OwnerId.parse(text);
    if (parsed == null) {
      if (ctx != null)
        audit.terminal(ctx, "accounts.lookup", "account", null, null, Map.of(), "failed");
      throw new ApiError(422, "invalid");
    }
    return parsed;
  }

  private Map<String, Object> accountView(Map<String, Object> user) {
    long id = AdminRows.num(user.get("id"));
    int sessions =
        accounts.db.queryForObject(
            "SELECT count(*) FROM app.sessions WHERE user_id=? AND expires_at>?",
            Integer.class,
            id,
            accounts.now());
    var suspension =
        accounts.db.queryForList(
            """
            SELECT until FROM jobs.admin_suspensions
            WHERE account_id=? AND restored_at IS NULL AND (until IS NULL OR until>?)
            """,
            id,
            accounts.now());
    String email = (String) user.get("email");
    var invite =
        accounts.db.queryForList(
            """
            SELECT used_at, revoked_at, expires_at FROM jobs.admin_pilot_invites
            WHERE email=? ORDER BY created_at DESC LIMIT 1
            """,
            email);
    String pilot = "none";
    if (!invite.isEmpty()) {
      var row = invite.getFirst();
      if (row.get("used_at") != null) pilot = "used";
      else if (row.get("revoked_at") != null) pilot = "revoked";
      else if (AdminRows.instant(row.get("expires_at")).isAfter(accounts.clock.instant()))
        pilot = "open";
      else pilot = "expired";
    }
    var body = new LinkedHashMap<String, Object>();
    body.put("accountId", id);
    body.put("email", AdminPermissions.maskEmail(email));
    body.put("created", day(user.get("created_at")));
    body.put("verified", user.get("email_verified_at") != null);
    body.put("twoStep", user.get("totp_enabled_at") != null);
    body.put("lastSignIn", day(user.get("last_login_at")));
    body.put("activeSessions", sessions);
    var suspensionBody = new LinkedHashMap<String, Object>();
    suspensionBody.put("active", !suspension.isEmpty());
    suspensionBody.put(
        "until",
        suspension.isEmpty() || suspension.getFirst().get("until") == null
            ? null
            : AdminRows.instant(suspension.getFirst().get("until")).toString());
    body.put("suspension", suspensionBody);
    body.put("pilotInvite", pilot);
    return body;
  }

  private static String day(Object value) {
    if (value == null) return null;
    return LocalDate.ofInstant(AdminRows.instant(value), AdminGuard.IST).toString();
  }

  private Announcement announcement(Map<String, Object> body) {
    String text = body.get("text") == null ? "" : body.get("text").toString().strip();
    if (text.isEmpty() && body.get("body") != null) text = body.get("body").toString().strip();
    if (text.length() < 1 || text.length() > 280) throw new ApiError(422, "invalid");
    String link = link(body.get("link") != null ? body.get("link") : body.get("linkPath"));
    Timestamp starts =
        body.get("startsAt") == null
            ? null
            : Timestamp.from(parseTime(body.get("startsAt").toString()));
    Timestamp ends =
        body.get("endsAt") == null
            ? null
            : Timestamp.from(parseTime(body.get("endsAt").toString()));
    if (starts != null && ends != null && !ends.after(starts)) throw new ApiError(422, "invalid");
    return new Announcement(text, link, starts, ends);
  }

  private static String link(Object raw) {
    if (raw == null || raw.toString().isBlank()) return null;
    String path = raw.toString();
    if (path.length() > 200
        || !path.startsWith("/")
        || path.startsWith("//")
        || path.contains("://")
        || path.contains("\\")) throw new ApiError(422, "invalid");
    return path;
  }

  private Instant parseTime(String raw) {
    try {
      return Instant.parse(raw);
    } catch (Exception e) {
      throw new ApiError(422, "invalid");
    }
  }

  private void failed(AdminContext ctx, String action, String type, String id, String reason) {
    audit.terminal(ctx, action, type, id, reason, Map.of(), "failed");
    throw new ApiError(422, "invalid");
  }

  private static UUID parseId(String id) {
    try {
      return UUID.fromString(id);
    } catch (Exception e) {
      throw new ApiError(422, "invalid");
    }
  }

  private static String blank(String value) {
    return value == null || value.isBlank() ? null : value;
  }

  private static String sha256(String text) {
    try {
      return HexFormat.of()
          .formatHex(
              MessageDigest.getInstance("SHA-256").digest(text.getBytes(StandardCharsets.UTF_8)));
    } catch (Exception e) {
      throw new IllegalStateException("Digest unavailable");
    }
  }

  private static Map<String, Object> page(List<?> items) {
    var body = new LinkedHashMap<String, Object>();
    body.put("items", items);
    body.put("next", null);
    return body;
  }

  private static Map<String, Object> approvalView(Map<String, Object> row) {
    var body = new LinkedHashMap<String, Object>();
    body.put("id", row.get("id").toString());
    body.put("type", row.get("type"));
    body.put("status", row.get("status"));
    body.put("payloadSha256", row.get("payload_sha256"));
    body.put("proposedBy", AdminRows.num(row.get("proposed_by")));
    body.put("proposedAt", AdminRows.instant(row.get("proposed_at")).toString());
    body.put("expiresAt", AdminRows.instant(row.get("expires_at")).toString());
    body.put(
        "decidedBy", row.get("decided_by") == null ? null : AdminRows.num(row.get("decided_by")));
    return body;
  }

  private static Map<String, Object> controlView(Map<String, Object> row) {
    var body = new LinkedHashMap<String, Object>();
    body.put("key", row.get("key"));
    body.put("paused", row.get("paused"));
    body.put("reason", row.get("reason"));
    body.put(
        "changedBy", row.get("changed_by") == null ? null : AdminRows.num(row.get("changed_by")));
    body.put("changedAt", AdminRows.instant(row.get("changed_at")).toString());
    return body;
  }

  private static Map<String, Object> announcementView(Map<String, Object> row) {
    var body = new LinkedHashMap<String, Object>();
    body.put("id", row.get("id").toString());
    body.put("text", row.get("body"));
    body.put("link", row.get("link_path"));
    body.put("status", row.get("status"));
    body.put(
        "startsAt",
        row.get("starts_at") == null ? null : AdminRows.instant(row.get("starts_at")).toString());
    body.put(
        "endsAt",
        row.get("ends_at") == null ? null : AdminRows.instant(row.get("ends_at")).toString());
    return body;
  }

  private static Map<String, Object> privacyView(Map<String, Object> row) {
    var body = new LinkedHashMap<String, Object>();
    body.put("id", row.get("id").toString());
    body.put("accountId", AdminRows.num(row.get("account_id")));
    body.put("type", row.get("type"));
    body.put("channel", row.get("channel"));
    body.put("status", row.get("status"));
    body.put("recordedAt", AdminRows.instant(row.get("recorded_at")).toString());
    return body;
  }

  private record Announcement(String body, String link, Timestamp starts, Timestamp ends) {}
}

interface ApprovalExecutor {
  String type();

  void execute(Map<String, Object> payload, Timestamp now);
}

@Component
class PrivacyRequestExecutor implements ApprovalExecutor {
  private final org.springframework.jdbc.core.JdbcTemplate db;

  PrivacyRequestExecutor(org.springframework.jdbc.core.JdbcTemplate db) {
    this.db = db;
  }

  public String type() {
    return "privacy_request";
  }

  public void execute(Map<String, Object> payload, Timestamp now) {
    int n =
        db.update(
            """
            UPDATE jobs.privacy_requests SET status='approved'
            WHERE id=?::uuid AND type=? AND status='received'
            """,
            payload.get("privacyRequestId").toString(),
            payload.get("requestType").toString());
    if (n != 1) throw new ApiError(409, "conflict");
  }
}

@Component
class AnnouncementApprovalExecutor implements ApprovalExecutor {
  private final org.springframework.jdbc.core.JdbcTemplate db;

  AnnouncementApprovalExecutor(org.springframework.jdbc.core.JdbcTemplate db) {
    this.db = db;
  }

  public String type() {
    return "announcement";
  }

  public void execute(Map<String, Object> payload, Timestamp now) {
    int n =
        db.update(
            """
            UPDATE jobs.admin_announcements
            SET status='published', published_at=?
            WHERE id=?::uuid AND status='pending' AND body=?
              AND link_path IS NOT DISTINCT FROM ?
            """,
            now,
            payload.get("announcementId").toString(),
            payload.get("body").toString(),
            payload.get("linkPath"));
    if (n != 1) throw new ApiError(409, "conflict");
  }
}

/** Signup consumes a pilot invite only while the feature flag is on. */
@Component
class PilotInvites {
  private final org.springframework.jdbc.core.JdbcTemplate db;
  private final java.time.Clock clock;
  private final AdminFlags flags;

  PilotInvites(
      org.springframework.jdbc.core.JdbcTemplate db, java.time.Clock clock, AdminFlags flags) {
    this.db = db;
    this.clock = clock;
    this.flags = flags;
  }

  UUID hold(String email, String token) {
    if (!flags.pilotInviteOnly()) return null;
    if (token == null || token.isBlank()) throw new ApiError(403, "invite_required");
    var rows =
        db.queryForList(
            "SELECT * FROM jobs.admin_pilot_invites WHERE token_hash=? FOR UPDATE",
            Crypto.hash(token));
    if (rows.isEmpty()) throw new ApiError(403, "invite_required");
    var row = rows.getFirst();
    if (row.get("used_at") != null || row.get("revoked_at") != null)
      throw new ApiError(403, "invite_required");
    if (!AdminRows.instant(row.get("expires_at")).isAfter(clock.instant()))
      throw new ApiError(403, "invite_required");
    if (row.get("email") != null && !email.equals(row.get("email")))
      throw new ApiError(403, "invite_required");
    int n =
        db.update(
            """
            UPDATE jobs.admin_pilot_invites SET used_at=?
            WHERE id=? AND used_at IS NULL AND revoked_at IS NULL
            """,
            Timestamp.from(clock.instant()),
            row.get("id"));
    if (n != 1) throw new ApiError(403, "invite_required");
    return AdminRows.uuid(row.get("id"));
  }

  void attach(UUID id, long userId) {
    if (id == null) return;
    db.update("UPDATE jobs.admin_pilot_invites SET used_by=? WHERE id=?", userId, id);
  }
}
