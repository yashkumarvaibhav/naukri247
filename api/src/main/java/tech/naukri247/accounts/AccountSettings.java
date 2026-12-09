package tech.naukri247.accounts;

import java.util.*;
import org.springframework.core.env.Environment;
import org.springframework.dao.PessimisticLockingFailureException;
import org.springframework.stereotype.Service;

@Service
class AccountSettings {
  private final Accounts a;
  private final AccountStepUp stepUp;
  private final Passwords passwords;
  private final Totp totp;
  private final AuthLimits limits;
  private final UsageActivity usage;
  private final Environment environment;

  AccountSettings(
      Accounts a,
      AccountStepUp stepUp,
      Passwords passwords,
      Totp totp,
      AuthLimits limits,
      UsageActivity usage,
      Environment environment) {
    this.a = a;
    this.stepUp = stepUp;
    this.passwords = passwords;
    this.totp = totp;
    this.limits = limits;
    this.usage = usage;
    this.environment = environment;
  }

  void password(String token, String current, String next, String confirmation, String ip) {
    var admission =
        a.transaction(
            () -> {
              var s = a.session(token, true);
              stepUp.require(s, "password");
              passwords.validate(next, confirmation);
              return stepUp.admit(s, "", ip);
            });
    AccountStepUp.checkAdmission(admission);
    a.transaction(
        () -> {
          var s = a.session(token, true);
          stepUp.require(s, "password");
          String hash = (String) stepUp.user(s).get("password_hash");
          if (hash == null) {
            if (s.user().googleSub() == null) throw new ApiError(409, "wrong_step");
          } else if (!passwords.matches(current, hash)) {
            throw new ApiError(400, "current_password_invalid");
          }
          a.db.update(
              "UPDATE app.users SET password_hash=?,auth_version=auth_version+1 WHERE id=?",
              passwords.hash(next),
              s.user().id());
          stepUp.invalidate(s);
          revokeOthers(s);
          limits.success(admission.id());
          a.log(s.user().id(), "password_updated");
          return null;
        });
  }

  Map<String, Object> beginTotp(String token) {
    return a.transaction(
        () -> {
          var s = a.session(token, true);
          stepUp.require(s, AccountStepUp.TWO_STEP_ON);
          if (stepUp.user(s).get("totp_secret_enc") != null) throw new ApiError(409, "wrong_step");
          UUID id = AccountStepUp.id(s);
          String secret = totp.secret();
          a.db.update("DELETE FROM app.account_totp_setup WHERE session_id=?", id);
          a.db.update(
              "INSERT INTO app.account_totp_setup VALUES (?,?,NULL,?)",
              id,
              totp.encrypt(secret, "settings:" + id),
              a.after(AccountStepUp.LIFETIME));
          return totp.setupView(s.user().email(), secret);
        });
  }

  Map<String, Object> confirmTotp(String token, String code, String ip) {
    long retry =
        a.transaction(
            () -> {
              var s = a.session(token, true);
              setup(s, false);
              return limits.factor("user:" + s.user().id(), ip);
            });
    if (retry > 0) throw new ApiError(429, "rate_limited", retry);
    return a.transaction(
        () -> {
          var s = a.session(token, true);
          var setup = setup(s, false);
          UUID id = AccountStepUp.id(s);
          long step =
              totp.verify(
                  totp.decrypt((String) setup.get("secret_enc"), "settings:" + id),
                  code,
                  a.clock.instant(),
                  -1);
          if (step < 0) throw new ApiError(400, "invalid_factor");
          a.db.update(
              "UPDATE app.account_totp_setup SET confirmed_step=? WHERE session_id=?", step, id);
          return Map.of(
              "recoveryCodes",
              totp.recoveryCodes(
                  a.crypto,
                  hash ->
                      a.db.update("INSERT INTO app.account_totp_recovery VALUES (?,?)", id, hash)));
        });
  }

  private Map<String, Object> setup(Accounts.Session s, boolean confirmed) {
    stepUp.require(s, AccountStepUp.TWO_STEP_ON);
    var rows =
        a.db.queryForList(
            """
            SELECT secret_enc,confirmed_step FROM app.account_totp_setup
            WHERE session_id=? AND expires_at>?
            """,
            AccountStepUp.id(s),
            a.now());
    if (rows.isEmpty()) throw new ApiError(409, "setup_expired");
    var row = rows.getFirst();
    if ((row.get("confirmed_step") != null) != confirmed
        || stepUp.user(s).get("totp_secret_enc") != null) throw new ApiError(409, "wrong_step");
    return row;
  }

  void finishTotp(String token, boolean saved) {
    a.transaction(
        () -> {
          var s = a.session(token, true);
          var setup = setup(s, true);
          if (!saved) throw new ApiError(400, "recovery_not_saved");
          stepUp.consume(s, AccountStepUp.TWO_STEP_ON);
          UUID id = AccountStepUp.id(s);
          long owner = s.user().id();
          String secret = totp.decrypt((String) setup.get("secret_enc"), "settings:" + id);
          a.db.update(
              """
              UPDATE app.users SET totp_secret_enc=?,totp_enabled_at=?,last_totp_step=?,
                auth_version=auth_version+1 WHERE id=?
              """,
              totp.encrypt(secret, "user:" + owner),
              a.now(),
              setup.get("confirmed_step"),
              owner);
          a.db.update(
              """
              INSERT INTO app.recovery_codes
                SELECT ?,code_hash FROM app.account_totp_recovery WHERE session_id=?
              """,
              owner,
              id);
          a.db.update(
              """
              DELETE FROM app.account_totp_setup WHERE session_id IN (SELECT id FROM app.sessions WHERE user_id=?)
              """,
              owner);
          stepUp.invalidate(s);
          a.log(owner, "two_step_enabled");
          return null;
        });
  }

  Map<String, Object> recovery(String token, boolean disable) {
    return a.transaction(
        () -> {
          var s = a.session(token, true);
          long owner = s.user().id();
          if (stepUp.user(s).get("totp_secret_enc") == null) throw new ApiError(409, "wrong_step");
          stepUp.consume(s, disable ? "two_step_off" : "recovery");
          stepUp.invalidate(s);
          a.db.update("DELETE FROM app.recovery_codes WHERE user_id=?", owner);
          if (disable) {
            a.db.update(
                """
                UPDATE app.users SET totp_secret_enc=NULL,totp_enabled_at=NULL,last_totp_step=-1,
                  auth_version=auth_version+1 WHERE id=?
                """,
                owner);
            a.log(owner, "two_step_disabled");
            return Map.of("ok", true);
          }
          a.db.update("UPDATE app.users SET auth_version=auth_version+1 WHERE id=?", owner);
          a.log(owner, "recovery_codes_replaced");
          return Map.of(
              "recoveryCodes",
              totp.recoveryCodes(
                  a.crypto,
                  hash -> a.db.update("INSERT INTO app.recovery_codes VALUES (?,?)", owner, hash)));
        });
  }

  void signOutOthers(String token) {
    a.transaction(
        () -> {
          var s = a.session(token, true);
          revokeOthers(s);
          a.log(s.user().id(), "other_sessions_revoked");
          return null;
        });
  }

  private void revokeOthers(Accounts.Session s) {
    a.db.update(
        """
        DELETE FROM app.email_codes WHERE purpose LIKE 'step_up_%' AND flow_id IN
          (SELECT id FROM app.sessions WHERE user_id=? AND id<>?)
        """,
        s.user().id(), AccountStepUp.id(s));
    AdminGuard.revokeAccountExcept(a.db, s.user().id(), UUID.fromString(s.id()));
    a.db.update(
        "DELETE FROM app.sessions WHERE user_id=? AND id<>?", s.user().id(), AccountStepUp.id(s));
  }

  private AuthLimits.Admission admitChange(String token, String purpose, String scope, String ip) {
    var admission =
        a.transaction(
            () -> {
              var s = a.session(token, true);
              stepUp.require(s, purpose);
              return stepUp.admit(s, scope, ip);
            });
    AccountStepUp.checkAdmission(admission);
    return admission;
  }

  void delete(String token, String username, String ip) {
    Long id = a.sessionUserId(token);
    if (id != null && OwnerId.matches(environment.getProperty(OwnerId.PROPERTY), id))
      throw new ApiError(403, "owner_account");
    var admission = admitChange(token, "delete", "delete:", ip);
    // Restricted auth flows also lock their rows while validating. A serialization failure
    // rolls back both account removal and grant consumption, so a single retry is safe.
    try {
      erase(token, username, admission);
    } catch (PessimisticLockingFailureException e) {
      erase(token, username, admission);
    }
  }

  private void erase(String token, String username, AuthLimits.Admission admission) {
    a.transaction(
        () -> {
          var s = a.session(token, true);
          stepUp.require(s, "delete");
          if (!s.user().username().equals(username))
            throw new ApiError(400, "username_confirmation");
          stepUp.consume(s, "delete");
          limits.success(admission.id());
          eraseAccount(s.user().id());
          return null;
        });
  }

  /** Shared deletion path for self-service delete and an approved privacy erasure. */
  void eraseAccount(long id) {
    if (OwnerId.matches(environment.getProperty(OwnerId.PROPERTY), id))
      throw new ApiError(403, "owner_account");
    var row = a.db.queryForMap("SELECT * FROM app.users WHERE id=? FOR UPDATE", id);
    var u = a.user(row);
    a.db.update(
        """
        INSERT INTO app.resume_delete_queue(object_key,requested_at,next_attempt_at)
          SELECT object_key,?,CASE WHEN state='pending' THEN CAST(? AS timestamptz) ELSE CAST(? AS timestamptz) END
            FROM app.resume_uploads WHERE user_id=?
          ON CONFLICT (object_key) DO NOTHING
        """,
        a.now(),
        a.after(java.time.Duration.ofMinutes(1)),
        a.now(),
        u.id());
    a.db.update(
        """
        DELETE FROM app.preauth WHERE token_hash IN
          (SELECT preauth_hash FROM app.auth_flows WHERE user_id=? OR email=? OR google_sub=?)
        """,
        u.id(),
        u.email(),
        u.googleSub());
    a.db.update(
        """
        DELETE FROM app.google_flows WHERE preauth_hash IN
          (SELECT preauth_hash FROM app.auth_flows WHERE user_id=? OR email=? OR google_sub=?)
        """,
        u.id(),
        u.email(),
        u.googleSub());
    a.db.update(
        "DELETE FROM app.auth_flows WHERE user_id=? OR email=? OR google_sub=?",
        u.id(),
        u.email(),
        u.googleSub());
    a.db.update("DELETE FROM app.email_codes WHERE email=?", u.email());
    a.db.update("DELETE FROM app.recovery_codes WHERE user_id=?", u.id());
    a.db.update("DELETE FROM app.security_log WHERE user_id=?", u.id());
    AdminGuard.revokeAccount(a.db, u.id());
    a.db.update("DELETE FROM app.sessions WHERE user_id=?", u.id());
    a.db.update("DELETE FROM jobs.admin_grants WHERE account_id=?", u.id());
    a.db.update("DELETE FROM jobs.admin_backup_codes WHERE account_id=?", u.id());
    a.db.update("DELETE FROM jobs.admin_suspensions WHERE account_id=?", u.id());
    a.db.update("DELETE FROM jobs.admin_staff_invites WHERE email=?", u.email());
    a.db.update(
        "DELETE FROM jobs.admin_pilot_invites WHERE used_by=? OR email=?", u.id(), u.email());
    // Delivery rows store no address. The API login can insert that log, not update or delete it.
    a.db.update("DELETE FROM jobs.job_reports WHERE account_id=?", u.id());
    limits.forget(u);
    usage.deleteAccount(u.id());
    a.db.update("DELETE FROM app.users WHERE id=?", u.id());
  }

  /** Hash of the account export. The bytes never leave this method. */
  ExportReceipt exportAccount(long id) {
    a.db.queryForObject("SELECT id FROM app.users WHERE id=? FOR UPDATE", Long.class, id);
    var bundle = new LinkedHashMap<String, Object>();
    bundle.put(
        "user",
        a.db.queryForMap(
            "SELECT id, email, username, full_name, created_at FROM app.users WHERE id=?", id));
    bundle.put(
        "profile",
        a.db.queryForList(
            "SELECT version, document::text AS document, updated_at FROM app.profiles WHERE"
                + " user_id=?",
            id));
    bundle.put(
        "searches",
        a.db.queryForList(
            "SELECT id::text AS id, name, filters::text AS filters FROM app.search_preferences"
                + " WHERE user_id=?",
            id));
    bundle.put(
        "applications",
        a.db.queryForList(
            "SELECT id::text AS id, status, title, company, notes FROM app.applications WHERE"
                + " user_id=?",
            id));
    bundle.put(
        "resumes",
        a.db.queryForList(
            "SELECT id::text AS id, object_key, media_type, size_bytes FROM app.resume_uploads"
                + " WHERE user_id=?",
            id));
    String text;
    try {
      text = tools.jackson.databind.json.JsonMapper.builder().build().writeValueAsString(bundle);
    } catch (Exception e) {
      throw new ApiError(422, "invalid");
    }
    try {
      String sha =
          java.util.HexFormat.of()
              .formatHex(
                  java.security.MessageDigest.getInstance("SHA-256")
                      .digest(text.getBytes(java.nio.charset.StandardCharsets.UTF_8)));
      return new ExportReceipt(sha, text.getBytes(java.nio.charset.StandardCharsets.UTF_8).length);
    } catch (Exception e) {
      throw new IllegalStateException("Digest unavailable");
    }
  }

  record ExportReceipt(String sha256, int bytes) {}
}
