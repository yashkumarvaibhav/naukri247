package tech.naukri247.accounts;

import java.time.Duration;
import java.util.*;
import org.springframework.stereotype.Service;

@Service
class AccountStepUp {
  static final Duration LIFETIME = Duration.ofMinutes(10);
  static final String TWO_STEP_ON = "two_step_on";
  private static final Set<String> PURPOSES =
      Set.of("password", TWO_STEP_ON, "two_step_off", "recovery", "delete");
  private final Accounts a;
  private final EmailCodes codes;
  private final Totp totp;
  private final AuthLimits limits;

  AccountStepUp(Accounts a, EmailCodes codes, Totp totp, AuthLimits limits) {
    this.a = a;
    this.codes = codes;
    this.totp = totp;
    this.limits = limits;
  }

  Accounts.Result email(String token, String purpose, String ip) {
    boolean pp = PublicProfiles.enabled(a.environment);
    if (!pp) validate(purpose);
    var issued =
        a.transaction(
            () -> {
              var session = a.session(token, true);
              if (pp) {
                if (Consent.pending(a, session.user().id()) && !"delete".equals(purpose))
                  throw new ApiError(403, "consent_required");
                validate(purpose);
              }
              requireMethod(user(session), purpose, true);
              return codes.issue(session.user().email(), "step_up_" + purpose, id(session), ip);
            });
    return codes.send(issued);
  }

  Accounts.Result verify(String token, String purpose, String method, String code, String ip) {
    boolean pp = PublicProfiles.enabled(a.environment);
    if (!pp) {
      validate(purpose);
      if (!"email".equals(method) && !"factor".equals(method))
        throw new ApiError(400, "invalid_method");
    }
    boolean email = "email".equals(method);
    var admission =
        a.transaction(
            () -> {
              var s = a.session(token, true);
              if (pp) {
                if (Consent.pending(a, s.user().id()) && !"delete".equals(purpose))
                  throw new ApiError(403, "consent_required");
                validate(purpose);
                if (!"email".equals(method) && !"factor".equals(method))
                  throw new ApiError(400, "invalid_method");
              }
              requireMethod(user(s), purpose, email);
              if (!email) {
                long retry = limits.factor("user:" + s.user().id(), ip);
                if (retry > 0) return new AuthLimits.Admission(null, retry);
              }
              return admit(s, "step-up:", ip);
            });
    checkAdmission(admission);
    var result =
        a.transaction(
            () -> {
              var current = a.session(token, true);
              var user = user(current);
              // Another session can change two-step between admission and proof consumption.
              requireMethod(user, purpose, email);
              Map<String, Object> failure =
                  email
                      ? codes.consume(
                          current.user().email(), "step_up_" + purpose, id(current), code)
                      : totp.consumeFactor(a, user, code)
                          ? Map.of()
                          : Map.of("code", "invalid_factor");
              if (!failure.isEmpty()) return new Accounts.Result(400, failure, null);
              a.db.update(
                  """
                  INSERT INTO app.account_step_up VALUES (?,?,?)
                  ON CONFLICT (session_id,purpose) DO UPDATE SET expires_at=EXCLUDED.expires_at
                  """,
                  id(current),
                  purpose,
                  a.after(LIFETIME));
              limits.success(admission.id());
              return new Accounts.Result(200, Map.of("ok", true), null);
            });
    return result;
  }

  private void requireMethod(Map<String, Object> user, String purpose, boolean email) {
    if (user.get("totp_secret_enc") == null) return;
    if (email) throw new ApiError(400, "factor_required");
    if (TWO_STEP_ON.equals(purpose)) throw new ApiError(409, "wrong_step");
  }

  AuthLimits.Admission admit(Accounts.Session session, String scope, String ip) {
    // This joins the caller's session transaction and commits before password or proof validation.
    return limits.password(scope + "user:" + session.user().id(), ip);
  }

  static void checkAdmission(AuthLimits.Admission admission) {
    if (admission.retry() > 0) throw new ApiError(429, "rate_limited", admission.retry());
  }

  Map<String, Object> user(Accounts.Session session) {
    return a.db.queryForMap("SELECT * FROM app.users WHERE id=?", session.user().id());
  }

  void require(Accounts.Session session, String purpose) {
    boolean granted =
        Boolean.TRUE.equals(
            a.db.queryForObject(
                """
                SELECT EXISTS(SELECT 1 FROM app.account_step_up
                  WHERE session_id=? AND purpose=? AND expires_at>?)
                """,
                Boolean.class,
                id(session),
                purpose,
                a.now()));
    if (!granted) throw new ApiError(403, "step_up_required");
  }

  void consume(Accounts.Session session, String purpose) {
    if (a.db.update(
            "DELETE FROM app.account_step_up WHERE session_id=? AND purpose=? AND expires_at>?",
            id(session),
            purpose,
            a.now())
        != 1) throw new ApiError(403, "step_up_required");
  }

  void invalidate(Accounts.Session session) {
    a.db.update(
        """
        DELETE FROM app.account_step_up WHERE session_id IN
          (SELECT id FROM app.sessions WHERE user_id=?)
        """,
        session.user().id());
    a.db.update(
        "DELETE FROM app.email_codes WHERE email=? AND purpose LIKE 'step_up_%'",
        session.user().email());
  }

  private void validate(String purpose) {
    if (purpose == null || !PURPOSES.contains(purpose)) throw new ApiError(400, "invalid_purpose");
  }

  static UUID id(Accounts.Session session) {
    return UUID.fromString(session.id());
  }
}
