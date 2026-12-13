package tech.naukri247.accounts;

import jakarta.servlet.http.*;
import java.util.*;
import org.springframework.http.*;
import org.springframework.web.bind.annotation.*;

@RestController
@RequestMapping("/api")
public class AccountController {
  final Accounts accounts;
  final AuthFlows flows;
  final GoogleLogin google;
  final Settings settings;
  final AccountSettings securitySettings;
  final AccountStepUp stepUp;

  AccountController(
      Accounts accounts,
      AuthFlows flows,
      GoogleLogin google,
      Settings settings,
      AccountSettings securitySettings,
      AccountStepUp stepUp) {
    this.accounts = accounts;
    this.flows = flows;
    this.google = google;
    this.settings = settings;
    this.securitySettings = securitySettings;
    this.stepUp = stepUp;
  }

  static String session(HttpServletRequest req) {
    return Security.cookie(req, "__Host-naukri247_session");
  }

  static String preauth(HttpServletRequest req) {
    return Security.cookie(req, "__Host-naukri247_preauth");
  }

  static void cookie(HttpServletResponse res, String name, String value, long seconds) {
    res.addHeader(
        "Set-Cookie",
        ResponseCookie.from(name, value)
            .path("/")
            .secure(true)
            .httpOnly(true)
            .sameSite("Lax")
            .maxAge(seconds)
            .build()
            .toString());
  }

  static void refresh(HttpServletRequest req, HttpServletResponse res) {
    cookie(res, "__Host-naukri247_session", session(req), Accounts.SESSION_LIFE.toSeconds());
  }

  void clearExisting(HttpServletRequest req, HttpServletResponse res) {
    if (session(req) != null) {
      accounts.logout(session(req));
      cookie(res, "__Host-naukri247_session", "", 0);
    }
  }

  String ip(HttpServletRequest req) {
    if (!settings.gatewayKey.isBlank()
        && Crypto.equal(settings.gatewayKey, req.getHeader("X-Naukri247-Gateway"))) {
      String candidate = req.getHeader("X-Naukri247-Client-IP");
      if (candidate != null && candidate.length() <= 45 && candidate.matches("[0-9a-fA-F:.]+"))
        return candidate;
    }
    return req.getRemoteAddr();
  }

  @GetMapping("/auth/bootstrap")
  Map<String, Object> bootstrap(HttpServletRequest req, HttpServletResponse res) {
    if (session(req) != null) {
      try {
        var me = accounts.me(session(req));
        refresh(req, res);
        return me;
      } catch (ApiError e) {
        cookie(res, "__Host-naukri247_session", "", 0);
      }
    }
    String token = preauth(req);
    if (!accounts.preauth(token)) {
      token = accounts.newPreauth();
      cookie(res, "__Host-naukri247_preauth", token, 1800);
    }
    var state = new LinkedHashMap<>(flows.state(token));
    state.put("csrf", accounts.csrf(token));
    return state;
  }

  @GetMapping("/auth/me")
  Map<String, Object> me(HttpServletRequest req, HttpServletResponse res) {
    var me = accounts.me(session(req));
    refresh(req, res);
    return me;
  }

  ResponseEntity<?> result(Accounts.Result result, HttpServletResponse res) {
    if (result.session() != null)
      cookie(
          res,
          "__Host-naukri247_session",
          result.session().token(),
          Accounts.SESSION_LIFE.toSeconds());
    var builder = ResponseEntity.status(result.status());
    if (result.body().containsKey("retryAfter"))
      builder.header("Retry-After", result.body().get("retryAfter").toString());
    return builder.body(result.body());
  }

  Accounts.Result preauthCsrf(Accounts.Result result, HttpServletRequest req) {
    if (result.session() != null) return result;
    var body = new LinkedHashMap<>(result.body());
    body.put("csrf", accounts.csrf(preauth(req)));
    return new Accounts.Result(result.status(), body, null);
  }

  record Reserve(String username) {}

  record Credentials(
      String flowId,
      String fullName,
      String email,
      String password,
      String confirmation,
      Object accepted) {}

  record Flow(String flowId, String invite) {}

  record Code(String flowId, String code) {}

  record Finish(String flowId, boolean saved, String invite) {}

  record GoogleOnboard(String flowId, String username, String fullName, Object accepted) {}

  record Password(String identifier, String password) {}

  record ResetStart(String email) {}

  record ResetFinish(String flowId, String password, String confirmation) {}

  @GetMapping("/auth/username")
  Map<String, Object> availability(@RequestParam String name, HttpServletRequest req) {
    return flows.availability(preauth(req), name);
  }

  @PostMapping("/auth/signup/username")
  Map<String, Object> reserve(
      @RequestBody Reserve body, HttpServletRequest req, HttpServletResponse res) {
    var bodyState = new LinkedHashMap<>(flows.reserve(preauth(req), body.username, ip(req)));
    clearExisting(req, res);
    bodyState.put("csrf", accounts.csrf(preauth(req)));
    return bodyState;
  }

  @PostMapping("/auth/signup/credentials")
  ResponseEntity<?> credentials(
      @RequestBody Credentials body, HttpServletRequest req, HttpServletResponse res) {
    Consent.require(body.accepted);
    return result(
        flows.credentials(
            preauth(req),
            body.flowId,
            body.fullName,
            body.email,
            body.password,
            body.confirmation,
            ip(req)),
        res);
  }

  @PostMapping("/auth/flow/resend")
  ResponseEntity<?> resend(
      @RequestBody Flow body, HttpServletRequest req, HttpServletResponse res) {
    return result(flows.resend(preauth(req), body.flowId, ip(req)), res);
  }

  @PostMapping("/auth/flow/verify")
  ResponseEntity<?> verify(
      @RequestBody Code body, HttpServletRequest req, HttpServletResponse res) {
    return result(flows.verify(preauth(req), body.flowId, body.code), res);
  }

  @PostMapping("/auth/flow/cancel")
  Map<String, Object> cancel(@RequestBody Flow body, HttpServletRequest req) {
    return flows.cancel(preauth(req), body.flowId);
  }

  @PostMapping("/auth/signup/back")
  Map<String, Object> back(@RequestBody Flow body, HttpServletRequest req) {
    return flows.back(preauth(req), body.flowId);
  }

  @PostMapping("/auth/signup/totp/setup")
  Map<String, Object> setup(@RequestBody Flow body, HttpServletRequest req) {
    return flows.setup(preauth(req), body.flowId);
  }

  @PostMapping("/auth/signup/totp/confirm")
  ResponseEntity<?> confirm(
      @RequestBody Code body, HttpServletRequest req, HttpServletResponse res) {
    return result(flows.confirmSetup(preauth(req), body.flowId, body.code, ip(req)), res);
  }

  @PostMapping("/auth/signup/totp/recovery")
  Map<String, Object> regenerate(@RequestBody Flow body, HttpServletRequest req) {
    return flows.regenerateRecovery(preauth(req), body.flowId);
  }

  @PostMapping("/auth/signup/totp/finish")
  ResponseEntity<?> finish(
      @RequestBody Finish body, HttpServletRequest req, HttpServletResponse res) {
    return result(
        flows.finishSignup(preauth(req), body.flowId, body.saved, false, body.invite), res);
  }

  @PostMapping("/auth/signup/totp/skip")
  ResponseEntity<?> skip(@RequestBody Flow body, HttpServletRequest req, HttpServletResponse res) {
    return result(flows.finishSignup(preauth(req), body.flowId, false, true, body.invite), res);
  }

  @PostMapping("/auth/password")
  ResponseEntity<?> password(
      @RequestBody Password body, HttpServletRequest req, HttpServletResponse res) {
    var outcome = flows.password(preauth(req), body.identifier, body.password, ip(req));
    if (outcome.status() == 200) {
      clearExisting(req, res);
      outcome = preauthCsrf(outcome, req);
    }
    return result(outcome, res);
  }

  @PostMapping("/auth/factor")
  ResponseEntity<?> factor(
      @RequestBody Code body, HttpServletRequest req, HttpServletResponse res) {
    return result(flows.factor(preauth(req), body.flowId, body.code, ip(req)), res);
  }

  @PostMapping("/auth/login/complete")
  ResponseEntity<?> loginComplete(
      @RequestBody Flow body, HttpServletRequest req, HttpServletResponse res) {
    return result(flows.completeLogin(preauth(req), body.flowId), res);
  }

  @PostMapping("/auth/reset/start")
  ResponseEntity<?> reset(
      @RequestBody ResetStart body, HttpServletRequest req, HttpServletResponse res) {
    var outcome = flows.startReset(preauth(req), body.email, ip(req));
    clearExisting(req, res);
    return result(preauthCsrf(outcome, req), res);
  }

  @PostMapping("/auth/reset/finish")
  Map<String, Object> finishReset(@RequestBody ResetFinish body, HttpServletRequest req) {
    return flows.finishReset(preauth(req), body.flowId, body.password, body.confirmation);
  }

  @PostMapping("/auth/google/start")
  Map<String, String> start(HttpServletRequest req, HttpServletResponse res) {
    String url = google.start(preauth(req));
    clearExisting(req, res);
    return Map.of("url", url);
  }

  @GetMapping("/auth/google/callback")
  ResponseEntity<?> callback(
      @RequestParam(required = false) String state,
      @RequestParam(required = false) String code,
      HttpServletRequest req,
      HttpServletResponse res) {
    try {
      var result = google.callback(preauth(req), state, code);
      if (result.session() != null) {
        cookie(
            res,
            "__Host-naukri247_session",
            result.session().token(),
            Accounts.SESSION_LIFE.toSeconds());
        return ResponseEntity.status(303).header("Location", "/signin").build();
      }
      return ResponseEntity.status(303).header("Location", "/signup").build();
    } catch (ApiError e) {
      return ResponseEntity.status(303)
          .header(
              "Location",
              "/signin?notice="
                  + (e.code.equals("google_email_unverified") ? e.code : "google_failed"))
          .build();
    }
  }

  @PostMapping("/auth/google/onboard")
  Map<String, Object> googleOnboard(@RequestBody GoogleOnboard body, HttpServletRequest req) {
    Consent.require(body.accepted);
    return flows.googleOnboard(preauth(req), body.flowId, body.username, body.fullName, ip(req));
  }

  @PostMapping("/account/profile-prompt")
  Map<String, Object> acknowledge(HttpServletRequest req, HttpServletResponse res) {
    var result = flows.acknowledge(session(req));
    refresh(req, res);
    return result;
  }

  @GetMapping("/account/sessions")
  Map<String, Object> sessions(HttpServletRequest req, HttpServletResponse res) {
    var value = accounts.sessions(session(req));
    refresh(req, res);
    return Map.of("sessions", value);
  }

  @DeleteMapping("/account/sessions/{id}")
  Map<String, Object> revoke(
      @PathVariable String id, HttpServletRequest req, HttpServletResponse res) {
    if (accounts.revoke(session(req), id)) cookie(res, "__Host-naukri247_session", "", 0);
    else refresh(req, res);
    return Map.of("ok", true);
  }

  record StepUpEmail(String purpose) {}

  record StepUpProof(String purpose, String method, String code) {}

  record SettingsPassword(String currentPassword, String password, String confirmation) {}

  record SettingsTotp(String code) {}

  record SaveRecovery(boolean saved) {}

  record DeleteAccount(String username) {}

  @PostMapping("/account/step-up/email")
  ResponseEntity<?> sendStepUp(
      @RequestBody StepUpEmail body, HttpServletRequest req, HttpServletResponse res) {
    var outcome = stepUp.email(session(req), body.purpose, ip(req));
    refresh(req, res);
    return result(outcome, res);
  }

  @PostMapping("/account/step-up/verify")
  ResponseEntity<?> verifyStepUp(
      @RequestBody StepUpProof body, HttpServletRequest req, HttpServletResponse res) {
    var outcome = stepUp.verify(session(req), body.purpose, body.method, body.code, ip(req));
    refresh(req, res);
    return result(outcome, res);
  }

  @PostMapping("/account/password")
  Map<String, Object> settingsPassword(
      @RequestBody SettingsPassword body, HttpServletRequest req, HttpServletResponse res) {
    securitySettings.password(
        session(req), body.currentPassword, body.password, body.confirmation, ip(req));
    refresh(req, res);
    return Map.of("ok", true);
  }

  @PostMapping("/account/totp/setup")
  Map<String, Object> settingsTotpSetup(HttpServletRequest req, HttpServletResponse res) {
    var outcome = securitySettings.beginTotp(session(req));
    refresh(req, res);
    return outcome;
  }

  @PostMapping("/account/totp/confirm")
  Map<String, Object> settingsTotpConfirm(
      @RequestBody SettingsTotp body, HttpServletRequest req, HttpServletResponse res) {
    var outcome = securitySettings.confirmTotp(session(req), body.code, ip(req));
    refresh(req, res);
    return outcome;
  }

  @PostMapping("/account/totp/finish")
  Map<String, Object> settingsTotpFinish(
      @RequestBody SaveRecovery body, HttpServletRequest req, HttpServletResponse res) {
    securitySettings.finishTotp(session(req), body.saved);
    refresh(req, res);
    return Map.of("ok", true);
  }

  @PostMapping("/account/totp/disable")
  Map<String, Object> settingsTotpDisable(HttpServletRequest req, HttpServletResponse res) {
    var outcome = securitySettings.recovery(session(req), true);
    refresh(req, res);
    return outcome;
  }

  @PostMapping("/account/totp/recovery")
  Map<String, Object> settingsTotpRecovery(HttpServletRequest req, HttpServletResponse res) {
    var outcome = securitySettings.recovery(session(req), false);
    refresh(req, res);
    return outcome;
  }

  @PostMapping("/account/sessions/revoke-others")
  Map<String, Object> signOutOtherSessions(HttpServletRequest req, HttpServletResponse res) {
    securitySettings.signOutOthers(session(req));
    refresh(req, res);
    return Map.of("ok", true);
  }

  @DeleteMapping("/account")
  Map<String, Object> deleteAccount(
      @RequestBody DeleteAccount body, HttpServletRequest req, HttpServletResponse res) {
    securitySettings.delete(session(req), body.username, ip(req));
    cookie(res, "__Host-naukri247_session", "", 0);
    cookie(res, "__Host-naukri247_preauth", "", 0);
    return Map.of("ok", true);
  }

  record Acceptance(Object accepted) {}

  @PostMapping("/auth/accept")
  Map<String, Object> accept(@RequestBody Acceptance body, HttpServletRequest req) {
    Consent.require(body.accepted);
    Consent.reaccept(accounts, session(req));
    return Map.of("ok", true);
  }

  @PostMapping("/auth/signout")
  Map<String, Object> logout(HttpServletRequest req, HttpServletResponse res) {
    accounts.logout(session(req));
    cookie(res, "__Host-naukri247_session", "", 0);
    return Map.of("ok", true);
  }

  @ExceptionHandler(ApiError.class)
  ResponseEntity<?> expected(ApiError e) {
    if (e.retryAfter > 0)
      return ResponseEntity.status(e.status)
          .header("Retry-After", Long.toString(e.retryAfter))
          .body(Map.of("code", e.code, "retryAfter", e.retryAfter));
    return ResponseEntity.status(e.status).body(Map.of("code", e.code));
  }

  @ExceptionHandler(Exception.class)
  ResponseEntity<?> unexpected(Exception e) {
    return ResponseEntity.status(503).body(Map.of("code", "unavailable"));
  }
}
