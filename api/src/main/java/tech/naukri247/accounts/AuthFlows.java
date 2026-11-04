package tech.naukri247.accounts;

import java.sql.Timestamp;
import java.time.Duration;
import java.util.*;
import org.springframework.stereotype.Service;

@Service
public class AuthFlows {
  final Accounts a;
  final EmailCodes codes;
  final Passwords passwords;
  final Totp totp;
  final AuthLimits limits;

  AuthFlows(Accounts a, EmailCodes codes, Passwords passwords, Totp totp, AuthLimits limits) {
    this.a = a;
    this.codes = codes;
    this.passwords = passwords;
    this.totp = totp;
    this.limits = limits;
  }

  UUID uuid(String text) {
    try {
      return UUID.fromString(text);
    } catch (Exception e) {
      throw new ApiError(400, "invalid_flow");
    }
  }

  void guard(String preauth) {
    if (!a.preauth(preauth)) throw new ApiError(403, "csrf");
    a.lock("flow:" + Crypto.hash(preauth));
  }

  Map<String, Object> flow(String preauth, String id) {
    guard(preauth);
    var rows =
        a.db.queryForList(
            "SELECT * FROM app.auth_flows WHERE id=? AND preauth_hash=? AND expires_at>? FOR"
                + " UPDATE",
            uuid(id),
            Crypto.hash(preauth),
            a.now());
    if (rows.isEmpty()) throw new ApiError(409, "flow_expired");
    return rows.getFirst();
  }

  void stage(Map<String, Object> flow, String kind, String... stages) {
    if (!kind.equals(flow.get("kind")) || !Arrays.asList(stages).contains(flow.get("stage")))
      throw new ApiError(409, "wrong_step");
  }

  void onboarding(Map<String, Object> flow, String... stages) {
    if (!Set.of("signup", "google").contains(flow.get("kind"))
        || !Arrays.asList(stages).contains(flow.get("stage")))
      throw new ApiError(409, "wrong_step");
  }

  Map<String, Object> snapshot(Map<String, Object> flow) {
    var view = new LinkedHashMap<String, Object>();
    view.put("authenticated", false);
    view.put("flowId", flow.get("id").toString());
    for (String key : List.of("kind", "stage", "username", "full_name", "email"))
      view.put(key.equals("full_name") ? "fullName" : key, flow.get(key));
    view.put("expiresAt", flow.get("expires_at").toString());
    if ("verify".equals(flow.get("stage"))) {
      var latest =
          a.db.queryForObject(
              "SELECT MAX(requested_at) FROM app.code_requests WHERE email=?",
              Timestamp.class,
              flow.get("email"));
      view.put(
          "retryAfter", latest == null ? 0 : a.secondsUntil(latest.toInstant().plusSeconds(60)));
    }
    if ("google".equals(flow.get("kind")))
      view.put(
          "suggestions",
          suggestions(
              ((String) flow.get("email")).split("@")[0], (String) flow.get("preauth_hash")));
    return view;
  }

  Map<String, Object> state(String preauth) {
    if (!a.preauth(preauth)) return Map.of("authenticated", false);
    var rows =
        a.db.queryForList(
            "SELECT * FROM app.auth_flows WHERE preauth_hash=? AND expires_at>?",
            Crypto.hash(preauth),
            a.now());
    return rows.isEmpty() ? Map.of("authenticated", false) : snapshot(rows.getFirst());
  }

  Map<String, Object> create(String preauth, String kind, String stage, Duration lifetime) {
    a.db.update("DELETE FROM app.auth_flows WHERE preauth_hash=?", Crypto.hash(preauth));
    UUID id = UUID.randomUUID();
    a.db.update(
        "INSERT INTO app.auth_flows(id,preauth_hash,kind,stage,created_at,expires_at) VALUES"
            + " (?,?,?,?,?,?)",
        id,
        Crypto.hash(preauth),
        kind,
        stage,
        a.now(),
        a.after(lifetime));
    return a.db.queryForMap("SELECT * FROM app.auth_flows WHERE id=?", id);
  }

  boolean available(String username, String preauth) {
    return availableHash(username, Crypto.hash(preauth));
  }

  boolean availableHash(String username, String preHash) {
    return a.validUsername(username)
        && !Boolean.TRUE.equals(
            a.db.queryForObject(
                "SELECT EXISTS(SELECT 1 FROM app.users WHERE username=?) OR EXISTS(SELECT 1 FROM"
                    + " app.username_claims c JOIN app.auth_flows f ON f.id=c.flow_id WHERE"
                    + " c.username=? AND c.expires_at>? AND f.preauth_hash<>?)",
                Boolean.class,
                username,
                username,
                a.now(),
                preHash));
  }

  List<String> suggestions(String seed, String preHash) {
    var list = new ArrayList<String>();
    for (String candidate : a.suggestions(seed))
      if (availableHash(candidate, preHash)) list.add(candidate);
    while (list.size() < 3) {
      String candidate = "member-" + a.crypto.token().substring(0, 10).toLowerCase(Locale.ROOT);
      if (availableHash(candidate, preHash) && !list.contains(candidate)) list.add(candidate);
    }
    return list;
  }

  Map<String, Object> availability(String preauth, String username) {
    if (!a.preauth(preauth)) throw new ApiError(403, "csrf");
    return Map.of(
        "available",
        available(username, preauth),
        "suggestions",
        suggestions(username == null ? "member" : username, Crypto.hash(preauth)));
  }

  void claim(Map<String, Object> flow, String username, String preauth, String ip) {
    if (!a.validUsername(username)) throw new ApiError(400, "invalid_username");
    a.lock("username:" + username);
    limits.claim(ip);
    a.db.update(
        "DELETE FROM app.username_claims WHERE username=? AND expires_at<=?", username, a.now());
    if (!available(username, preauth)) throw new ApiError(409, "username_taken");
    a.db.update("DELETE FROM app.username_claims WHERE flow_id=?", flow.get("id"));
    a.db.update(
        "INSERT INTO app.username_claims VALUES (?,?,?)",
        username,
        flow.get("id"),
        flow.get("expires_at"));
    a.db.update("UPDATE app.auth_flows SET username=? WHERE id=?", username, flow.get("id"));
    flow.put("username", username);
  }

  Map<String, Object> reserve(String preauth, String username, String ip) {
    return a.transaction(
        () -> {
          guard(preauth);
          var existing =
              a.db.queryForList(
                  "SELECT * FROM app.auth_flows WHERE preauth_hash=? AND expires_at>? FOR UPDATE",
                  Crypto.hash(preauth),
                  a.now());
          Map<String, Object> flow;
          if (!existing.isEmpty()) {
            flow = existing.getFirst();
            stage(flow, "signup", "credentials");
            // Invalidate stale tabs without extending the original reservation lifetime.
            UUID replacement = UUID.randomUUID();
            a.db.update("DELETE FROM app.username_claims WHERE flow_id=?", flow.get("id"));
            a.db.update(
                "UPDATE app.auth_flows SET id=?,username=NULL,password_hash=NULL WHERE id=?",
                replacement,
                flow.get("id"));
            flow.put("id", replacement);
            flow.put("username", null);
          } else flow = create(preauth, "signup", "credentials", Duration.ofMinutes(30));
          claim(flow, username, preauth, ip);
          return snapshot(flow);
        });
  }

  static String fullName(String raw) {
    if (raw == null) throw new ApiError(400, "invalid_full_name");
    String value = raw.strip();
    if (value.length() < 2
        || value.length() > 120
        || value.chars().anyMatch(Character::isISOControl))
      throw new ApiError(400, "invalid_full_name");
    return value;
  }

  Accounts.Result credentials(
      String preauth,
      String id,
      String fullName,
      String email,
      String password,
      String confirm,
      String ip) {
    passwords.validate(password, confirm);
    String normalized = Accounts.email(email), name = fullName(fullName);
    // Commit admission before Argon2. Back/resubmit must not bypass the pending-signup budget.
    a.transaction(
        () -> {
          var pending = flow(preauth, id);
          stage(pending, "signup", "credentials");
          limits.claim(ip);
          return null;
        });
    a.transaction(
        () -> {
          var flow = flow(preauth, id);
          stage(flow, "signup", "credentials");
          String hash = passwords.hash(password);
          a.db.update(
              "UPDATE app.auth_flows SET full_name=?,email=?,password_hash=?,stage='verify' WHERE"
                  + " id=?",
              name,
              normalized,
              hash,
              flow.get("id"));
          return null;
        });
    return withState(codes.request(preauth, uuid(id), ip), preauth);
  }

  Accounts.Result withState(Accounts.Result result, String preauth) {
    var body = new LinkedHashMap<>(state(preauth));
    body.putAll(result.body());
    return new Accounts.Result(result.status(), body, result.session());
  }

  Accounts.Result resend(String preauth, String id, String ip) {
    return withState(codes.request(preauth, uuid(id), ip), preauth);
  }

  Map<String, Object> back(String preauth, String id) {
    return a.transaction(
        () -> {
          var flow = flow(preauth, id);
          stage(flow, "signup", "verify");
          a.db.update("DELETE FROM app.email_codes WHERE flow_id=?", flow.get("id"));
          a.db.update(
              "UPDATE app.auth_flows SET stage='credentials',password_hash=NULL WHERE id=?",
              flow.get("id"));
          flow.put("stage", "credentials");
          return snapshot(flow);
        });
  }

  Map<String, Object> cancel(String preauth, String id) {
    return a.transaction(
        () -> {
          var flow = flow(preauth, id);
          a.db.update("DELETE FROM app.email_codes WHERE flow_id=?", flow.get("id"));
          a.db.update("DELETE FROM app.auth_flows WHERE id=?", flow.get("id"));
          return Map.of("authenticated", false);
        });
  }

  Accounts.Result verify(String preauth, String id, String code) {
    return a.transaction(
        () -> {
          var flow = flow(preauth, id);
          if (!Set.of("signup", "reset").contains(flow.get("kind"))
              || !"verify".equals(flow.get("stage"))) throw new ApiError(409, "wrong_step");
          var failure = codes.consume(flow, code);
          if (!failure.isEmpty()) return new Accounts.Result(400, failure, null);
          String stage = "totp";
          if ("reset".equals(flow.get("kind"))) {
            var user = resetUser(flow);
            stage =
                user != null && user.get("totp_secret_enc") != null
                    ? "reset_factor"
                    : "reset_password";
          }
          a.db.update("UPDATE app.auth_flows SET stage=? WHERE id=?", stage, flow.get("id"));
          flow.put("stage", stage);
          return new Accounts.Result(200, snapshot(flow), null);
        });
  }

  Map<String, Object> setup(String preauth, String id) {
    return a.transaction(
        () -> {
          var flow = flow(preauth, id);
          onboarding(flow, "totp");
          String secret = totp.secret();
          a.db.update(
              "UPDATE app.auth_flows SET totp_secret_enc=?,attempts=0 WHERE id=?",
              totp.encrypt(secret, "flow:" + flow.get("id")),
              flow.get("id"));
          var body = new LinkedHashMap<>(snapshot(flow));
          body.put("secret", secret);
          body.put("qr", totp.qr((String) flow.get("email"), secret));
          return body;
        });
  }

  Accounts.Result factorAdmission(String preauth, String id, String ip, String... stages) {
    var initial =
        a.transaction(
            () -> {
              var flow = flow(preauth, id);
              if (!Arrays.asList(stages).contains(flow.get("stage")))
                throw new ApiError(409, "wrong_step");
              return flow;
            });
    String identity =
        initial.get("user_id") != null
            ? "user:" + initial.get("user_id")
            : "email:" + initial.get("email");
    long retry = limits.factor(identity, ip);
    if (retry > 0)
      return new Accounts.Result(429, Map.of("code", "rate_limited", "retryAfter", retry), null);
    return a.transaction(
        () -> {
          var flow = flow(preauth, id);
          if (!Arrays.asList(stages).contains(flow.get("stage")))
            throw new ApiError(409, "wrong_step");
          int attempts = ((Number) flow.get("attempts")).intValue();
          if (attempts >= 5)
            return new Accounts.Result(
                429, Map.of("code", "rate_limited", "retryAfter", 600), null);
          a.db.update("UPDATE app.auth_flows SET attempts=attempts+1 WHERE id=?", flow.get("id"));
          return new Accounts.Result(200, Map.of(), null);
        });
  }

  List<String> recovery(Map<String, Object> flow) {
    var raw = new ArrayList<String>();
    a.db.update("DELETE FROM app.pending_recovery_codes WHERE flow_id=?", flow.get("id"));
    for (int i = 0; i < 10; i++) {
      String value = a.crypto.token().substring(0, 20);
      raw.add(value);
      a.db.update(
          "INSERT INTO app.pending_recovery_codes VALUES (?,?)",
          flow.get("id"),
          a.crypto.mac("recovery:" + value));
    }
    return raw;
  }

  Accounts.Result confirmSetup(String preauth, String id, String code, String ip) {
    var admission = factorAdmission(preauth, id, ip, "totp");
    if (admission.status() != 200) return admission;
    return a.transaction(
        () -> {
          var flow = flow(preauth, id);
          onboarding(flow, "totp");
          String encrypted = (String) flow.get("totp_secret_enc");
          if (encrypted == null) throw new ApiError(409, "wrong_step");
          long step =
              totp.verify(
                  totp.decrypt(encrypted, "flow:" + flow.get("id")), code, a.clock.instant(), -1);
          if (step < 0) return new Accounts.Result(400, Map.of("code", "invalid_factor"), null);
          a.db.update(
              "UPDATE app.auth_flows SET stage='recovery',confirmed_step=? WHERE id=?",
              step,
              flow.get("id"));
          flow.put("stage", "recovery");
          var body = new LinkedHashMap<>(snapshot(flow));
          body.put("recoveryCodes", recovery(flow));
          return new Accounts.Result(200, body, null);
        });
  }

  Map<String, Object> regenerateRecovery(String preauth, String id) {
    return a.transaction(
        () -> {
          var flow = flow(preauth, id);
          onboarding(flow, "recovery");
          var body = new LinkedHashMap<>(snapshot(flow));
          body.put("recoveryCodes", recovery(flow));
          return body;
        });
  }

  Accounts.Result finishSignup(String preauth, String id, boolean saved, boolean skip) {
    return a.transaction(
        () -> {
          var flow = flow(preauth, id);
          onboarding(flow, skip ? "totp" : "recovery");
          if (!skip && !saved) throw new ApiError(400, "recovery_not_saved");
          String email = (String) flow.get("email"),
              username = (String) flow.get("username"),
              sub = (String) flow.get("google_sub");
          a.lock("email:" + email, "username:" + username, "google:" + Objects.toString(sub, ""));
          if ("google".equals(flow.get("kind"))) {
            var linked = linkExistingGoogle(email, sub);
            if (linked != null) {
              a.db.update("DELETE FROM app.auth_flows WHERE id=?", flow.get("id"));
              return new Accounts.Result(200, a.view(linked), linked);
            }
          }
          boolean claimed =
              Boolean.TRUE.equals(
                  a.db.queryForObject(
                      "SELECT EXISTS(SELECT 1 FROM app.username_claims WHERE username=? AND"
                          + " flow_id=? AND expires_at>?)",
                      Boolean.class,
                      username,
                      flow.get("id"),
                      a.now()));
          if (!claimed) throw new ApiError(409, "claim_expired");
          if (Boolean.TRUE.equals(
              a.db.queryForObject(
                  "SELECT EXISTS(SELECT 1 FROM app.users WHERE email=? OR username=? OR (?::text IS"
                      + " NOT NULL AND google_sub=?))",
                  Boolean.class,
                  email,
                  username,
                  sub,
                  sub))) throw new ApiError(409, "signup_unavailable");
          long userId =
              a.db.queryForObject(
                  "INSERT INTO"
                      + " app.users(email,email_verified_at,username,full_name,password_hash,google_sub,created_at,last_login_at)"
                      + " VALUES (?,?,?,?,?,?,?,?) RETURNING id",
                  Long.class,
                  email,
                  a.now(),
                  username,
                  flow.get("full_name"),
                  flow.get("password_hash"),
                  sub,
                  a.now(),
                  a.now());
          if (!skip) {
            String secret =
                totp.decrypt((String) flow.get("totp_secret_enc"), "flow:" + flow.get("id"));
            a.db.update(
                "UPDATE app.users SET totp_secret_enc=?,totp_enabled_at=?,last_totp_step=? WHERE"
                    + " id=?",
                totp.encrypt(secret, "user:" + userId),
                a.now(),
                flow.get("confirmed_step"),
                userId);
            a.db.update(
                "INSERT INTO app.recovery_codes SELECT ?,code_hash FROM app.pending_recovery_codes"
                    + " WHERE flow_id=?",
                userId,
                flow.get("id"));
          }
          a.db.update("DELETE FROM app.auth_flows WHERE id=?", flow.get("id"));
          var session = a.issueSession(userId);
          return new Accounts.Result(200, a.view(session), session);
        });
  }

  Accounts.Session linkExistingGoogle(String email, String sub) {
    var rows =
        a.db.queryForList("SELECT * FROM app.users WHERE email=? OR google_sub=?", email, sub);
    if (rows.isEmpty()) return null;
    if (rows.size() != 1) throw new ApiError(409, "identity_conflict");
    var row = rows.getFirst();
    if (!email.equals(row.get("email"))
        || (row.get("google_sub") != null && !sub.equals(row.get("google_sub"))))
      throw new ApiError(409, "identity_conflict");
    long id = ((Number) row.get("id")).longValue();
    a.lockedUser(id);
    a.db.update("UPDATE app.users SET google_sub=? WHERE id=?", sub, id);
    return a.issueSession(id);
  }

  Accounts.Result google(String preauth, String email, String sub, String name) {
    return a.transaction(
        () -> {
          guard(preauth);
          a.lock("email:" + email, "google:" + sub);
          var linked = linkExistingGoogle(email, sub);
          if (linked != null) {
            a.db.update("DELETE FROM app.auth_flows WHERE preauth_hash=?", Crypto.hash(preauth));
            return new Accounts.Result(200, a.view(linked), linked);
          }
          var flow = create(preauth, "google", "google_username", Duration.ofMinutes(30));
          String full = null;
          try {
            full = fullName(name);
          } catch (ApiError ignored) {
          }
          a.db.update(
              "UPDATE app.auth_flows SET email=?,google_sub=?,full_name=? WHERE id=?",
              email,
              sub,
              full,
              flow.get("id"));
          flow.put("email", email);
          flow.put("google_sub", sub);
          flow.put("full_name", full);
          return new Accounts.Result(200, snapshot(flow), null);
        });
  }

  Map<String, Object> googleOnboard(
      String preauth, String id, String username, String name, String ip) {
    return a.transaction(
        () -> {
          var flow = flow(preauth, id);
          stage(flow, "google", "google_username");
          String full =
              fullName(name == null || name.isBlank() ? (String) flow.get("full_name") : name);
          claim(flow, username, preauth, ip);
          a.db.update(
              "UPDATE app.auth_flows SET full_name=?,stage='totp' WHERE id=?",
              full,
              flow.get("id"));
          flow.put("full_name", full);
          flow.put("stage", "totp");
          return snapshot(flow);
        });
  }

  Accounts.Result password(String preauth, String identifier, String password, String ip) {
    if (!a.preauth(preauth)) throw new ApiError(403, "csrf");
    String input = Objects.toString(identifier, "").strip().toLowerCase(Locale.ROOT);
    if (input.length() > 254) input = "invalid";
    var rows =
        a.db.queryForList("SELECT * FROM app.users WHERE email=? OR username=?", input, input);
    Map<String, Object> found = rows.isEmpty() ? null : rows.getFirst();
    String identity = found == null ? "input:" + input : "user:" + found.get("id");
    var admission = limits.password(identity, ip);
    if (admission.retry() > 0)
      return new Accounts.Result(
          429, Map.of("code", "rate_limited", "retryAfter", admission.retry()), null);
    boolean matches =
        passwords.matches(password, found == null ? null : (String) found.get("password_hash"));
    if (!matches) return new Accounts.Result(400, Map.of("code", "password_invalid"), null);
    var result =
        a.transaction(
            () -> {
              guard(preauth);
              long id = ((Number) found.get("id")).longValue();
              var current = a.db.queryForMap("SELECT * FROM app.users WHERE id=? FOR UPDATE", id);
              if (!"active".equals(current.get("status"))
                  || !Objects.equals(found.get("password_hash"), current.get("password_hash"))
                  || !Objects.equals(found.get("auth_version"), current.get("auth_version")))
                return new Accounts.Result(400, Map.of("code", "password_invalid"), null);
              if (current.get("totp_secret_enc") != null) {
                var flow = create(preauth, "login", "login_factor", Duration.ofMinutes(10));
                a.db.update(
                    "UPDATE app.auth_flows SET user_id=?,auth_version=?,email=? WHERE id=?",
                    id,
                    current.get("auth_version"),
                    current.get("email"),
                    flow.get("id"));
                flow.put("user_id", id);
                flow.put("email", current.get("email"));
                return new Accounts.Result(200, snapshot(flow), null);
              }
              a.db.update("DELETE FROM app.auth_flows WHERE preauth_hash=?", Crypto.hash(preauth));
              var session = a.issueSession(id);
              return new Accounts.Result(200, a.view(session), session);
            });
    if (result.status() == 200) limits.success(admission.id());
    return result;
  }

  Map<String, Object> resetUser(Map<String, Object> flow) {
    if (flow.get("user_id") == null) return null;
    var row =
        a.db.queryForMap("SELECT * FROM app.users WHERE id=? FOR UPDATE", flow.get("user_id"));
    if (!"active".equals(row.get("status"))
        || !Objects.equals(row.get("auth_version"), flow.get("auth_version"))) return null;
    return row;
  }

  Accounts.Result factor(String preauth, String id, String input, String ip) {
    var admission = factorAdmission(preauth, id, ip, "login_factor", "reset_factor");
    if (admission.status() != 200) return admission;
    var result =
        a.transaction(
            () -> {
              var flow = flow(preauth, id);
              if (!Set.of("login_factor", "reset_factor").contains(flow.get("stage")))
                throw new ApiError(409, "wrong_step");
              var user = resetUser(flow);
              if (user == null)
                return new Accounts.Result(400, Map.of("code", "invalid_factor"), null);
              long userId = ((Number) user.get("id")).longValue();
              boolean valid = false;
              String encrypted = (String) user.get("totp_secret_enc");
              if (encrypted != null) {
                long step =
                    totp.verify(
                        totp.decrypt(encrypted, "user:" + userId),
                        input,
                        a.clock.instant(),
                        ((Number) user.get("last_totp_step")).longValue());
                if (step >= 0) {
                  a.db.update("UPDATE app.users SET last_totp_step=? WHERE id=?", step, userId);
                  valid = true;
                }
              }
              if (!valid && input != null && input.length() <= 100)
                valid =
                    a.db.update(
                            "DELETE FROM app.recovery_codes WHERE user_id=? AND code_hash=?",
                            userId,
                            a.crypto.mac("recovery:" + input.strip()))
                        == 1;
              if (!valid) return new Accounts.Result(400, Map.of("code", "invalid_factor"), null);
              String next = "login".equals(flow.get("kind")) ? "login_ready" : "reset_password";
              a.db.update("UPDATE app.auth_flows SET stage=? WHERE id=?", next, flow.get("id"));
              flow.put("stage", next);
              return new Accounts.Result(200, snapshot(flow), null);
            });
    if (result.status() == 200 && "login_ready".equals(result.body().get("stage")))
      return completeLogin(preauth, id);
    return result;
  }

  Accounts.Result completeLogin(String preauth, String id) {
    return a.transaction(
        () -> {
          var flow = flow(preauth, id);
          stage(flow, "login", "login_ready");
          var user = resetUser(flow);
          if (user == null) throw new ApiError(409, "flow_expired");
          var session = a.issueSession(((Number) user.get("id")).longValue());
          a.db.update("DELETE FROM app.auth_flows WHERE id=?", flow.get("id"));
          return new Accounts.Result(200, a.view(session), session);
        });
  }

  Accounts.Result startReset(String preauth, String email, String ip) {
    String normalized = Accounts.email(email);
    UUID id =
        a.transaction(
            () -> {
              guard(preauth);
              var flow = create(preauth, "reset", "verify", Duration.ofMinutes(30));
              var users =
                  a.db.queryForList(
                      "SELECT id,auth_version FROM app.users WHERE email=?", normalized);
              Object user = null, version = null;
              if (!users.isEmpty()) {
                user = users.getFirst().get("id");
                version = users.getFirst().get("auth_version");
              }
              a.db.update(
                  "UPDATE app.auth_flows SET email=?,user_id=?,auth_version=? WHERE id=?",
                  normalized,
                  user,
                  version,
                  flow.get("id"));
              return (UUID) flow.get("id");
            });
    return withState(codes.request(preauth, id, ip), preauth);
  }

  Map<String, Object> finishReset(String preauth, String id, String password, String confirmation) {
    passwords.validate(password, confirmation);
    return a.transaction(
        () -> {
          var flow = flow(preauth, id);
          stage(flow, "reset", "reset_password");
          var user = resetUser(flow);
          if (user == null) throw new ApiError(400, "reset_invalid");
          String hash = passwords.hash(password);
          long userId = ((Number) user.get("id")).longValue();
          a.db.update(
              "UPDATE app.users SET password_hash=?,auth_version=auth_version+1 WHERE id=?",
              hash,
              userId);
          a.db.update("DELETE FROM app.sessions WHERE user_id=?", userId);
          a.db.update("DELETE FROM app.auth_flows WHERE id=?", flow.get("id"));
          a.log(userId, "password_reset");
          return Map.of("ok", true, "signin", true);
        });
  }

  Map<String, Object> acknowledge(String raw) {
    return a.transaction(
        () -> {
          var session = a.session(raw, true);
          a.db.update(
              "UPDATE app.users SET profile_prompt_ack_at=COALESCE(profile_prompt_ack_at,?) WHERE"
                  + " id=?",
              a.now(),
              session.user().id());
          return Map.of("ok", true);
        });
  }
}
