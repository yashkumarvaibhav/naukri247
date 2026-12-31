package tech.naukri247.accounts;

import java.sql.Timestamp;
import java.time.*;
import java.util.*;
import java.util.function.Supplier;
import org.springframework.core.env.Environment;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.stereotype.Service;
import org.springframework.transaction.support.TransactionTemplate;

@Service
public class Accounts {
  static final Duration SESSION_LIFE = Duration.ofDays(30);
  static final Set<String> RESERVED =
      Set.of(
          "admin",
          "administrator",
          "api",
          "auth",
          "accounts",
          "support",
          "help",
          "root",
          "naukri247",
          "naukri24x7",
          "www",
          "mail",
          "security",
          "null",
          "undefined",
          "jobs",
          "about",
          "login",
          "signup",
          "signin",
          "settings",
          "system",
          "u",
          "me",
          "terms",
          "privacy",
          "moderator",
          "staff",
          "contact",
          "abuse",
          "postmaster",
          "billing",
          "team",
          "oauth",
          "callback");
  final OpeningIndex openings;
  final JdbcTemplate db;
  final TransactionTemplate tx;
  final Clock clock;
  final Crypto crypto;
  final EmailSender sender;
  final Environment environment;

  Accounts(
      JdbcTemplate db,
      TransactionTemplate tx,
      Clock clock,
      Crypto crypto,
      EmailSender sender,
      Environment environment) {
    openings = new OpeningIndex(clock, tx.getTransactionManager());
    this.db = db;
    this.tx = tx;
    this.clock = clock;
    this.crypto = crypto;
    this.sender = sender;
    this.environment = environment;
  }

  /**
   * Configured owner id, or {@code 0} when the setting is missing or not canonical. No account uses
   * 0.
   */
  long excludedOwner() {
    Long owner = OwnerId.parse(environment.getProperty(OwnerId.PROPERTY));
    return owner == null ? 0L : owner;
  }

  boolean adminOnly(long accountId) {
    return OwnerId.matches(environment.getProperty(OwnerId.PROPERTY), accountId);
  }

  /**
   * Account id for a live session token, without extending the session. An unusable token is null
   * so the route can answer signed-out itself.
   */
  Long sessionUserId(String raw) {
    if (raw == null || !raw.matches("[A-Za-z0-9_-]{43}")) return null;
    var rows =
        db.query(
            "SELECT user_id FROM app.sessions WHERE token_hash=? AND expires_at>?",
            (rs, n) -> rs.getLong(1),
            Crypto.hash(raw),
            now());
    return rows.isEmpty() ? null : rows.getFirst();
  }

  <T> T transaction(Supplier<T> work) {
    return tx.execute(_ -> work.get());
  }

  Timestamp now() {
    return Timestamp.from(clock.instant().truncatedTo(java.time.temporal.ChronoUnit.MICROS));
  }

  Timestamp after(Duration duration) {
    return Timestamp.from(
        clock.instant().plus(duration).truncatedTo(java.time.temporal.ChronoUnit.MICROS));
  }

  void lock(String... keys) {
    // Deterministic ordering across email, IP and identity locks. Hash collisions only serialize
    // work.
    Arrays.stream(keys)
        .map(
            k ->
                java.nio.ByteBuffer.wrap(java.util.Base64.getUrlDecoder().decode(Crypto.hash(k)))
                    .getLong())
        .distinct()
        .sorted()
        .forEach(key -> db.queryForList("SELECT pg_advisory_xact_lock(?)", key));
  }

  static String email(String input) {
    if (input == null) throw new ApiError(400, "invalid_email");
    String value = input.strip().toLowerCase(Locale.ROOT);
    if (value.length() > 254
        || !value.matches(
            "[a-z0-9.!#$%&'*+/=?^_`{|}~-]+@[a-z0-9](?:[a-z0-9.-]*[a-z0-9])?\\.[a-z]{2,63}"))
      throw new ApiError(400, "invalid_email");
    return value;
  }

  String csrf(String token) {
    return crypto.mac("csrf:" + token);
  }

  String newPreauth() {
    String token = crypto.token();
    db.update(
        "INSERT INTO app.preauth VALUES (?,?)", Crypto.hash(token), after(Duration.ofMinutes(30)));
    return token;
  }

  boolean preauth(String raw) {
    return raw != null
        && raw.matches("[A-Za-z0-9_-]{43}")
        && Boolean.TRUE.equals(
            db.queryForObject(
                "SELECT EXISTS(SELECT 1 FROM app.preauth WHERE token_hash=? AND expires_at>?)",
                Boolean.class,
                Crypto.hash(raw),
                now()));
  }

  void csrfCheck(String session, String preauth, String supplied) {
    String bound = session != null ? session : preauth;
    if (bound == null
        || !Crypto.equal(csrf(bound), supplied)
        || (session == null && !preauth(preauth))) throw new ApiError(403, "csrf");
    // Session existence/status/expiry is checked transactionally by each protected operation.
  }

  record User(long id, String email, String username, String googleSub, String status) {}

  record Session(User user, String id, String token) {}

  User user(Map<String, Object> row) {
    return new User(
        ((Number) row.get("id")).longValue(),
        (String) row.get("email"),
        (String) row.get("username"),
        (String) row.get("google_sub"),
        (String) row.get("status"));
  }

  User lockedUser(long id) {
    var rows = db.queryForList("SELECT * FROM app.users WHERE id=? FOR UPDATE", id);
    if (rows.isEmpty()) throw new ApiError(401, "signed_out");
    User user = user(rows.getFirst());
    if (!user.status.equals("active") || suspended(user.id))
      throw new ApiError(403, "account_unavailable");
    return user;
  }

  boolean suspended(long id) {
    try {
      return Boolean.TRUE.equals(
          db.queryForObject(
              """
              SELECT EXISTS (
                SELECT 1 FROM jobs.admin_suspensions
                WHERE account_id=? AND restored_at IS NULL
                  AND ("until" IS NULL OR "until" > ?)
              )
              """,
              Boolean.class,
              id,
              now()));
    } catch (org.springframework.jdbc.BadSqlGrammarException e) {
      return false;
    }
  }

  Session session(String raw, boolean complete) {
    if (raw == null || !raw.matches("[A-Za-z0-9_-]{43}")) throw new ApiError(401, "signed_out");
    var owner =
        db.queryForList("SELECT user_id FROM app.sessions WHERE token_hash=?", Crypto.hash(raw));
    if (owner.isEmpty()) throw new ApiError(401, "signed_out");
    User user = lockedUser(((Number) owner.getFirst().get("user_id")).longValue());
    var rows =
        db.queryForList(
            "SELECT id FROM app.sessions WHERE token_hash=? AND expires_at>? FOR UPDATE",
            Crypto.hash(raw),
            now());
    if (rows.isEmpty()) throw new ApiError(401, "signed_out");
    if (complete && user.username == null) throw new ApiError(409, "username_required");
    db.update(
        "UPDATE app.sessions SET last_seen_at=?,expires_at=? WHERE token_hash=?",
        now(),
        after(SESSION_LIFE),
        Crypto.hash(raw));
    return new Session(user, rows.getFirst().get("id").toString(), raw);
  }

  Map<String, Object> view(Session session) {
    var data = new LinkedHashMap<String, Object>();
    data.put("authenticated", true);
    data.put("acceptanceRequired", Consent.pending(this, session.user.id));
    data.put("email", session.user.email);
    data.put("username", session.user.username);
    data.put("googleLinked", session.user.googleSub != null);
    data.put("onboarding", session.user.username == null);
    data.put("csrf", csrf(session.token));
    data.put("sessionId", session.id);
    var extra =
        db.queryForMap(
            "SELECT full_name,totp_enabled_at,profile_prompt_ack_at,password_hash IS NOT NULL AS"
                + " has_password FROM app.users WHERE id=?",
            session.user.id);
    data.put("fullName", extra.get("full_name"));
    data.put("totpEnabled", extra.get("totp_enabled_at") != null);
    data.put("hasPassword", extra.get("has_password"));
    boolean adminOnly = adminOnly(session.user.id);
    data.put("adminOnly", adminOnly);
    data.put("profilePrompt", !adminOnly && extra.get("profile_prompt_ack_at") == null);
    return data;
  }

  Map<String, Object> me(String raw) {
    return transaction(() -> view(session(raw, false)));
  }

  void log(long id, String event) {
    db.update(
        "INSERT INTO app.security_log(user_id,event,created_at) VALUES (?,?,?)", id, event, now());
  }

  Session issueSession(long id) {
    User user = lockedUser(id);
    if (user.username == null) throw new ApiError(409, "username_required");
    db.update("UPDATE app.users SET last_login_at=? WHERE id=?", now(), id);
    String token = crypto.token(), sessionId = UUID.randomUUID().toString();
    db.update(
        "INSERT INTO app.sessions VALUES (?,?::uuid,?,?,?,?)",
        Crypto.hash(token),
        sessionId,
        id,
        now(),
        now(),
        after(SESSION_LIFE));
    log(id, "signin");
    return new Session(user, sessionId, token);
  }

  long secondsUntil(Instant boundary) {
    return Math.max(0, (Duration.between(clock.instant(), boundary).toMillis() + 999) / 1000);
  }

  record Result(int status, Map<String, Object> body, Session session) {}

  boolean validUsername(String name) {
    return name != null && name.matches("[a-z0-9._-]{3,30}") && !RESERVED.contains(name);
  }

  List<String> suggestions(String seed) {
    String base = seed.toLowerCase(Locale.ROOT).replaceAll("[^a-z0-9._-]", "");
    if (base.length() < 3 || RESERVED.contains(base)) base = "member";
    base = base.substring(0, Math.min(23, base.length()));
    var list = new ArrayList<String>();
    for (int i = 0; i < 100 && list.size() < 3; i++) {
      String candidate = base + (i == 0 ? "" : Integer.toString(i));
      if (!Boolean.TRUE.equals(
          db.queryForObject(
              "SELECT EXISTS(SELECT 1 FROM app.users WHERE username=?)", Boolean.class, candidate)))
        list.add(candidate);
    }
    while (list.size() < 3) {
      String candidate = base + "-" + crypto.token().substring(0, 6).toLowerCase(Locale.ROOT);
      if (!Boolean.TRUE.equals(
              db.queryForObject(
                  "SELECT EXISTS(SELECT 1 FROM app.users WHERE username=?)",
                  Boolean.class,
                  candidate))
          && !list.contains(candidate)) list.add(candidate);
    }
    return list;
  }

  List<Map<String, Object>> sessions(String raw) {
    return transaction(
        () -> {
          Session s = session(raw, true);
          return db
              .queryForList(
                  "SELECT id,created_at,last_seen_at,expires_at FROM app.sessions WHERE user_id=?"
                      + " AND expires_at>? ORDER BY created_at",
                  s.user.id,
                  now())
              .stream()
              .map(
                  row ->
                      Map.<String, Object>of(
                          "id",
                          row.get("id").toString(),
                          "current",
                          s.id.equals(row.get("id").toString()),
                          "createdAt",
                          row.get("created_at").toString(),
                          "lastSeenAt",
                          ((Timestamp) row.get("last_seen_at")).toInstant().toString(),
                          "expiresAt",
                          row.get("expires_at").toString()))
              .toList();
        });
  }

  boolean revoke(String raw, String id) {
    UUID sessionId;
    try {
      sessionId = UUID.fromString(id);
    } catch (Exception e) {
      throw new ApiError(400, "invalid_session");
    }
    return transaction(
        () -> {
          Session s = session(raw, true);
          AdminGuard.revokeRegular(db, sessionId);
          db.update("DELETE FROM app.sessions WHERE id=? AND user_id=?", sessionId, s.user.id);
          log(s.user.id, "session_revoked");
          return s.id.equals(id);
        });
  }

  void logout(String raw) {
    if (raw == null || !raw.matches("[A-Za-z0-9_-]{43}")) return;
    transaction(
        () -> {
          var rows =
              db.queryForList(
                  "SELECT id, user_id FROM app.sessions WHERE token_hash=?", Crypto.hash(raw));
          if (rows.isEmpty()) return null;
          long id = ((Number) rows.getFirst().get("user_id")).longValue();
          db.queryForList("SELECT id FROM app.users WHERE id=? FOR UPDATE", id);
          AdminGuard.revokeRegular(db, (UUID) rows.getFirst().get("id"));
          // Signing out is safe even when the identity is locked, deleting or expired.
          if (db.update(
                  "DELETE FROM app.sessions WHERE token_hash=? AND user_id=?", Crypto.hash(raw), id)
              > 0) log(id, "signout");
          return null;
        });
  }
}
