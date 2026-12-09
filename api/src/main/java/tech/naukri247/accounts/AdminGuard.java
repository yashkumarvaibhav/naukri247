package tech.naukri247.accounts;

import jakarta.servlet.http.HttpServletRequest;
import java.sql.Timestamp;
import java.time.Duration;
import java.time.Instant;
import java.time.ZoneId;
import java.util.LinkedHashMap;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.UUID;
import org.springframework.core.env.Environment;
import org.springframework.stereotype.Component;

/**
 * The one guard for admin endpoints: separate session, TOTP step-up, CSRF header, permissions and
 * the support-target boundary. Migration 031 grants the audit insert and the crawler's pause read.
 * The role script runs earlier and only notices those tables in the catalog.
 */
@Component
class AdminGuard {
  static final String COOKIE = "__Host-n247_admin";
  static final Duration IDLE = Duration.ofMinutes(15);
  static final Duration ABSOLUTE = Duration.ofHours(8);
  static final Duration STEP_UP = Duration.ofMinutes(5);
  static final ZoneId IST = ZoneId.of("Asia/Kolkata");

  final Accounts accounts;
  private final Totp totp;
  private final AuthLimits limits;
  private final AdminAudit audit;
  private final Environment environment;

  AdminGuard(
      Accounts accounts, Totp totp, AuthLimits limits, AdminAudit audit, Environment environment) {
    this.accounts = accounts;
    this.totp = totp;
    this.limits = limits;
    this.audit = audit;
    this.environment = environment;
  }

  static void revokeAccount(org.springframework.jdbc.core.JdbcTemplate db, long accountId) {
    db.update("DELETE FROM jobs.admin_sessions WHERE account_id=?", accountId);
  }

  static void revokeRegular(org.springframework.jdbc.core.JdbcTemplate db, UUID sessionId) {
    db.update("DELETE FROM jobs.admin_sessions WHERE regular_session_id=?", sessionId);
  }

  static void revokeAccountExcept(
      org.springframework.jdbc.core.JdbcTemplate db, long accountId, UUID keep) {
    db.update(
        "DELETE FROM jobs.admin_sessions WHERE account_id=? AND regular_session_id<>?",
        accountId,
        keep);
  }

  Map<String, Object> describe(HttpServletRequest request) {
    var session = accounts.session(Security.cookie(request, "__Host-naukri247_session"), true);
    var admin = find(session, Security.cookie(request, COOKIE), false);
    return view(context(request, session, admin), false);
  }

  /** Opens admin mode. Backup codes are returned only on the owner's first unlock. */
  Opened unlock(HttpServletRequest request, String code, String ip) {
    var session = accounts.session(Security.cookie(request, "__Host-naukri247_session"), true);
    header(request, "admin.session.open", session);
    long retry = limits.adminUnlockRetry(session.user().id());
    if (retry > 0) {
      audit.terminal(
          bare(request, session),
          "admin.session.open",
          "account",
          Long.toString(session.user().id()),
          null,
          Map.of(),
          "denied");
      throw new ApiError(429, "rate_limited", retry);
    }
    var opened =
        accounts.transaction(
            () -> {
              var user =
                  accounts.db.queryForMap(
                      "SELECT * FROM app.users WHERE id=? FOR UPDATE", session.user().id());
              if (user.get("totp_enabled_at") == null) return null;
              boolean authenticator = totp.consumeAuthenticator(accounts, user, code);
              boolean backup =
                  !authenticator
                      && owner(session.user().id())
                      && consumeBackup(session.user().id(), code);
              if (!authenticator && !backup) return Opened.none();
              limits.adminUnlockSuccess(session.user().id());
              revokeRegular(accounts.db, UUID.fromString(session.id()));
              String token = accounts.crypto.token();
              UUID id = UUID.randomUUID();
              Instant now = accounts.clock.instant();
              Instant stepUpUntil = authenticator ? now.plus(STEP_UP) : null;
              String deviceLabel = coarseDevice(request.getHeader("User-Agent"));
              accounts.db.update(
                  """
                  INSERT INTO jobs.admin_sessions(
                    id, token_hash, account_id, regular_session_id, created_at, last_seen_at,
                    idle_expires_at, expires_at, step_up_until, device_label)
                  VALUES (?,?,?,?,?,?,?,?,?,?)
                  """,
                  id,
                  Crypto.hash(token),
                  session.user().id(),
                  UUID.fromString(session.id()),
                  accounts.now(),
                  accounts.now(),
                  Timestamp.from(now.plus(IDLE)),
                  Timestamp.from(now.plus(ABSOLUTE)),
                  stepUpUntil == null ? null : Timestamp.from(stepUpUntil),
                  deviceLabel);
              List<String> backupCodes = null;
              if (owner(session.user().id())
                  && accounts.db.queryForObject(
                          "SELECT count(*) FROM jobs.admin_backup_codes WHERE account_id=?",
                          Integer.class,
                          session.user().id())
                      == 0) backupCodes = issueBackup(session.user().id());
              var ctx = context(request, session, fresh(id, session.user().id(), now, stepUpUntil));
              audit.ok(
                  ctx,
                  "admin.session.open",
                  "admin_session",
                  id.toString(),
                  null,
                  Map.of("backupIssued", backupCodes != null));
              var body = view(ctx, false);
              if (backupCodes != null) body.put("backupCodes", backupCodes);
              return new Opened(token, body);
            });
    if (opened == null) {
      fail(request, session, "admin.session.open", "account", Long.toString(session.user().id()));
      throw new ApiError(403, "forbidden");
    }
    if (opened.token() == null) {
      limits.adminUnlockFail(session.user().id(), ip);
      fail(request, session, "admin.session.open", "account", Long.toString(session.user().id()));
      throw new ApiError(422, "invalid");
    }
    return opened;
  }

  Map<String, Object> stepUp(HttpServletRequest request, String code) {
    var ctx = authorize(request, null, false, "admin.step_up");
    var user =
        accounts.db.queryForMap("SELECT * FROM app.users WHERE id=? FOR UPDATE", ctx.accountId());
    if (!totp.consumeAuthenticator(accounts, user, code)) {
      fail(request, ctx.session, "admin.step_up", "admin_session", ctx.adminSessionId.toString());
      throw new ApiError(422, "invalid");
    }
    Instant until = accounts.clock.instant().plus(STEP_UP);
    accounts.db.update(
        "UPDATE jobs.admin_sessions SET step_up_until=? WHERE id=?",
        Timestamp.from(until),
        ctx.adminSessionId);
    audit.ok(ctx, "admin.step_up", "admin_session", ctx.adminSessionId.toString(), null, Map.of());
    return Map.of("stepUpUntil", until.toString());
  }

  void close(HttpServletRequest request) {
    var ctx = authorize(request, null, false, "admin.session.close");
    accounts.db.update(
        "UPDATE jobs.admin_sessions SET revoked_at=? WHERE id=? AND revoked_at IS NULL",
        accounts.now(),
        ctx.adminSessionId);
    audit.ok(
        ctx, "admin.session.close", "admin_session", ctx.adminSessionId.toString(), null, Map.of());
  }

  List<Map<String, Object>> sessions(HttpServletRequest request) {
    var ctx = authorize(request, "admin_sessions.manage", false, "admin.sessions.list");
    List<Map<String, Object>> items =
        accounts
            .db
            .queryForList(
                """
                SELECT id, account_id, created_at, last_seen_at, idle_expires_at, expires_at,
                       device_label
                FROM jobs.admin_sessions
                WHERE revoked_at IS NULL AND expires_at>? AND idle_expires_at>?
                ORDER BY created_at DESC
                """,
                accounts.now(),
                accounts.now())
            .stream()
            .map(
                row -> {
                  Map<String, Object> item = new LinkedHashMap<>();
                  item.put("id", row.get("id").toString());
                  item.put("accountId", AdminRows.num(row.get("account_id")));
                  item.put("createdAt", AdminRows.instant(row.get("created_at")).toString());
                  item.put("lastSeenAt", AdminRows.instant(row.get("last_seen_at")).toString());
                  item.put(
                      "idleExpiresAt", AdminRows.instant(row.get("idle_expires_at")).toString());
                  item.put("expiresAt", AdminRows.instant(row.get("expires_at")).toString());
                  item.put("current", ctx.adminSessionId.equals(AdminRows.uuid(row.get("id"))));
                  item.put("device", row.get("device_label"));
                  return item;
                })
            .toList();
    return items;
  }

  void revokeListed(HttpServletRequest request, String id, Map<String, Object> body) {
    var ctx = authorize(request, "admin_sessions.manage", false, "admin.sessions.revoke");
    String reason = reason(ctx, body, "admin.sessions.revoke");
    UUID sessionId;
    try {
      sessionId = UUID.fromString(id);
    } catch (Exception e) {
      audit.terminal(
          ctx, "admin.sessions.revoke", "admin_session", null, reason, Map.of(), "failed");
      throw new ApiError(422, "invalid");
    }
    int updated =
        accounts.db.update(
            "UPDATE jobs.admin_sessions SET revoked_at=? WHERE id=? AND revoked_at IS NULL",
            accounts.now(),
            sessionId);
    if (updated != 1) {
      audit.terminal(ctx, "admin.sessions.revoke", "admin_session", id, reason, Map.of(), "failed");
      throw new ApiError(422, "invalid");
    }
    audit.ok(ctx, "admin.sessions.revoke", "admin_session", id, reason, Map.of());
  }

  List<String> regenerateBackup(HttpServletRequest request) {
    var ctx = authorize(request, null, true, "admin.backup_codes");
    if (!ctx.owner) deny(ctx, "admin.backup_codes", "account", Long.toString(ctx.accountId()));
    var codes = issueBackup(ctx.accountId());
    audit.ok(
        ctx,
        "admin.backup_codes",
        "account",
        Long.toString(ctx.accountId()),
        null,
        Map.of("count", codes.size()));
    return codes;
  }

  /**
   * Requires an open admin session. {@code permission} null allows any open session. Step-up is the
   * five-minute TOTP window. Writes also require {@code X-Naukri247-Admin: 1}.
   */
  AdminContext authorize(
      HttpServletRequest request, String permission, boolean stepUp, String action) {
    var session = accounts.session(Security.cookie(request, "__Host-naukri247_session"), true);
    var row = find(session, Security.cookie(request, COOKIE), true);
    if (row == null) {
      audit.terminal(
          bare(request, session),
          action,
          "account",
          Long.toString(session.user().id()),
          null,
          Map.of(),
          "denied");
      throw new ApiError(401, "admin_mode_required");
    }
    var ctx = context(request, session, row);
    if (permission != null && !ctx.allowed(permission)) deny(ctx, action, "permission", permission);
    if (stepUp) {
      Instant until = ctx.stepUpUntil;
      if (until == null || !until.isAfter(accounts.clock.instant())) {
        audit.terminal(ctx, action, "permission", permission, null, Map.of(), "denied");
        throw new ApiError(428, "step_up_required");
      }
    }
    if (!"GET".equals(request.getMethod()) && !"HEAD".equals(request.getMethod()))
      header(request, action, ctx);
    return ctx;
  }

  String reason(AdminContext ctx, Map<String, Object> body, String action) {
    String text =
        body == null || body.get("reason") == null ? "" : body.get("reason").toString().strip();
    if (text.length() < 10 || text.length() > 500) {
      audit.terminal(ctx, action, null, null, null, Map.of(), "failed");
      throw new ApiError(422, "invalid");
    }
    return text;
  }

  /** Support actions cannot target staff or the owner. The owner is not bound by this. */
  void protect(AdminContext ctx, long target, String action) {
    if (ctx.owner || target == ctx.accountId()) {
      if (!ctx.owner && target == ctx.accountId())
        deny(ctx, action, "account", Long.toString(target));
      if (ctx.owner) return;
    }
    boolean ownerTarget = OwnerId.matches(environment.getProperty(OwnerId.PROPERTY), target);
    boolean staff =
        Boolean.TRUE.equals(
            accounts.db.queryForObject(
                "SELECT EXISTS(SELECT 1 FROM jobs.admin_grants WHERE account_id=?)",
                Boolean.class,
                target));
    if (ownerTarget || staff) deny(ctx, action, "account", Long.toString(target));
  }

  void deny(AdminContext ctx, String action, String targetType, String targetId) {
    audit.terminal(ctx, action, targetType, targetId, null, Map.of(), "denied");
    throw new ApiError(403, "forbidden");
  }

  boolean owner(long accountId) {
    return OwnerId.matches(environment.getProperty(OwnerId.PROPERTY), accountId);
  }

  private void header(HttpServletRequest request, String action, Accounts.Session session) {
    header(request, action, bare(request, session));
  }

  private void header(HttpServletRequest request, String action, AdminContext ctx) {
    if (!"1".equals(request.getHeader("X-Naukri247-Admin"))) {
      audit.terminal(ctx, action, null, null, null, Map.of(), "denied");
      throw new ApiError(403, "csrf");
    }
  }

  private void fail(
      HttpServletRequest request, Accounts.Session session, String action, String type, String id) {
    audit.terminal(bare(request, session), action, type, id, null, Map.of(), "failed");
  }

  private List<String> issueBackup(long accountId) {
    accounts.db.update("DELETE FROM jobs.admin_backup_codes WHERE account_id=?", accountId);
    var codes = new java.util.ArrayList<String>();
    for (int i = 0; i < 10; i++) {
      String code = accounts.crypto.token().substring(0, 20);
      accounts.db.update(
          "INSERT INTO jobs.admin_backup_codes(account_id, code_hash, created_at) VALUES (?,?,?)",
          accountId,
          accounts.crypto.mac("admin-backup:" + code),
          accounts.now());
      codes.add(code);
    }
    return List.copyOf(codes);
  }

  private boolean consumeBackup(long accountId, String code) {
    if (code == null || code.length() > 100) return false;
    return accounts.db.update(
            """
            UPDATE jobs.admin_backup_codes SET used_at=?
            WHERE account_id=? AND code_hash=? AND used_at IS NULL
            """,
            accounts.now(),
            accountId,
            accounts.crypto.mac("admin-backup:" + code.strip()))
        == 1;
  }

  private Map<String, Object> find(Accounts.Session session, String raw, boolean slide) {
    if (raw == null || !raw.matches("[A-Za-z0-9_-]{43}")) return null;
    var rows =
        accounts.db.queryForList(
            "SELECT * FROM jobs.admin_sessions WHERE token_hash=? AND revoked_at IS NULL FOR"
                + " UPDATE",
            Crypto.hash(raw));
    if (rows.isEmpty()) return null;
    var row = rows.getFirst();
    if (!AdminRows.uuid(row.get("regular_session_id")).equals(UUID.fromString(session.id())))
      return null;
    if (AdminRows.num(row.get("account_id")) != session.user().id()) return null;
    Instant now = accounts.clock.instant();
    if (!AdminRows.instant(row.get("expires_at")).isAfter(now)
        || !AdminRows.instant(row.get("idle_expires_at")).isAfter(now)) return null;
    Integer live =
        accounts.db.queryForObject(
            "SELECT count(*) FROM app.sessions WHERE id=? AND expires_at>?",
            Integer.class,
            UUID.fromString(session.id()),
            accounts.now());
    if (live == null || live == 0) return null;
    if (!slide) return row;
    Instant idle = now.plus(IDLE);
    accounts.db.update(
        "UPDATE jobs.admin_sessions SET last_seen_at=?, idle_expires_at=? WHERE id=?",
        accounts.now(),
        Timestamp.from(idle),
        row.get("id"));
    row.put("idle_expires_at", Timestamp.from(idle));
    row.put("last_seen_at", accounts.now());
    return row;
  }

  private Map<String, Object> fresh(UUID id, long accountId, Instant now, Instant stepUp) {
    var row = new LinkedHashMap<String, Object>();
    row.put("id", id);
    row.put("account_id", accountId);
    row.put("idle_expires_at", Timestamp.from(now.plus(IDLE)));
    row.put("expires_at", Timestamp.from(now.plus(ABSOLUTE)));
    row.put("step_up_until", stepUp == null ? null : Timestamp.from(stepUp));
    return row;
  }

  private AdminContext context(
      HttpServletRequest request, Accounts.Session session, Map<String, Object> admin) {
    boolean owner = owner(session.user().id());
    List<String> roles = roles(session.user().id(), owner);
    var permissions = new LinkedHashSet<String>();
    if (owner) permissions.addAll(AdminPermissions.owner());
    else for (String role : roles) permissions.addAll(AdminPermissions.of(role));
    boolean twoStep =
        Boolean.TRUE.equals(
            accounts.db.queryForObject(
                "SELECT totp_enabled_at IS NOT NULL FROM app.users WHERE id=?",
                Boolean.class,
                session.user().id()));
    return new AdminContext(
        session,
        admin == null ? null : AdminRows.uuid(admin.get("id")),
        owner,
        roles,
        Set.copyOf(permissions),
        twoStep,
        admin == null ? null : AdminRows.instant(admin.get("idle_expires_at")),
        admin == null ? null : AdminRows.instant(admin.get("expires_at")),
        admin == null || admin.get("step_up_until") == null
            ? null
            : AdminRows.instant(admin.get("step_up_until")),
        requestId(request));
  }

  private List<String> roles(long accountId, boolean owner) {
    if (owner) return List.of("owner");
    var rows =
        accounts.db.queryForList(
            "SELECT roles FROM jobs.admin_grants WHERE account_id=?", accountId);
    if (rows.isEmpty()) return List.of();
    return AdminRows.texts(rows.getFirst().get("roles"));
  }

  private AdminContext bare(HttpServletRequest request, Accounts.Session session) {
    return context(request, session, null);
  }

  private Map<String, Object> view(AdminContext ctx, boolean ignored) {
    var body = new LinkedHashMap<String, Object>();
    body.put("mode", ctx.adminSessionId == null ? "locked" : "open");
    body.put("owner", ctx.owner);
    body.put("roles", ctx.roles);
    body.put("permissions", ctx.permissions.stream().sorted().toList());
    body.put("twoStepOn", ctx.twoStep);
    body.put("idleExpiresAt", ctx.idleExpiresAt == null ? null : ctx.idleExpiresAt.toString());
    body.put("expiresAt", ctx.expiresAt == null ? null : ctx.expiresAt.toString());
    body.put("stepUpUntil", ctx.stepUpUntil == null ? null : ctx.stepUpUntil.toString());
    return body;
  }

  static String coarseDevice(String userAgent) {
    if (userAgent == null || userAgent.isBlank()) return null;
    String ua = userAgent;
    String browser;
    if (ua.contains("Edg/") || ua.contains("Edge/")) browser = "Edge";
    else if (ua.contains("OPR/") || ua.contains("Opera")) browser = "Opera";
    else if (ua.contains("Firefox/")) browser = "Firefox";
    else if (ua.contains("Chrome/") || ua.contains("Chromium/") || ua.contains("CriOS/"))
      browser = "Chrome";
    else if (ua.contains("Safari/")) browser = "Safari";
    else browser = "Browser";

    String os;
    if (ua.contains("Android")) os = "Android";
    else if (ua.contains("iPhone") || ua.contains("iPad") || ua.contains("iPod")) os = "iOS";
    else if (ua.contains("Windows")) os = "Windows";
    else if (ua.contains("Mac OS X") || ua.contains("Macintosh")) os = "macOS";
    else if (ua.contains("Linux") || ua.contains("CrOS") || ua.contains("Ubuntu")) os = "Linux";
    else os = "Unknown";

    return browser + " · " + os;
  }

  private static String requestId(HttpServletRequest request) {
    String supplied = request.getHeader("X-Request-Id");
    if (supplied != null && supplied.matches("[A-Za-z0-9._-]{1,80}")) return supplied;
    return UUID.randomUUID().toString();
  }

  record Opened(String token, Map<String, Object> body) {
    static Opened none() {
      return new Opened(null, null);
    }
  }
}

final class AdminContext {
  final Accounts.Session session;
  final UUID adminSessionId;
  final boolean owner;
  final List<String> roles;
  final Set<String> permissions;
  final boolean twoStep;
  final Instant idleExpiresAt;
  final Instant expiresAt;
  final Instant stepUpUntil;
  final String requestId;

  AdminContext(
      Accounts.Session session,
      UUID adminSessionId,
      boolean owner,
      List<String> roles,
      Set<String> permissions,
      boolean twoStep,
      Instant idleExpiresAt,
      Instant expiresAt,
      Instant stepUpUntil,
      String requestId) {
    this.session = session;
    this.adminSessionId = adminSessionId;
    this.owner = owner;
    this.roles = roles;
    this.permissions = permissions;
    this.twoStep = twoStep;
    this.idleExpiresAt = idleExpiresAt;
    this.expiresAt = expiresAt;
    this.stepUpUntil = stepUpUntil;
    this.requestId = requestId;
  }

  long accountId() {
    return session.user().id();
  }

  boolean allowed(String permission) {
    return permissions.contains(permission);
  }
}
