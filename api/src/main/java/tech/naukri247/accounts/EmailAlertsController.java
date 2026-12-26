package tech.naukri247.accounts;

import jakarta.servlet.http.HttpServletRequest;
import java.util.Map;
import java.util.Set;
import org.springframework.core.env.Environment;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

@RestController
@RequestMapping("/api/account/email-alerts")
final class EmailAlertsController {
  private static final Set<String> VERSIONED_KEYS = Set.of("version", "enabled");
  private final EmailAlerts alerts;
  private final Environment env;

  EmailAlertsController(EmailAlerts alerts, Environment env) {
    this.alerts = alerts;
    this.env = env;
  }

  @GetMapping
  Object load(HttpServletRequest request) {
    if (request.getQueryString() != null) throw invalid();
    String token = AccountController.session(request);
    if (PublicProfiles.enabled(env)) return alerts.settingsVersioned(token, null, null);
    return alerts.settings(token, null);
  }

  @PutMapping
  ResponseEntity<?> save(HttpServletRequest request) {
    if (request.getQueryString() != null) throw invalid();
    var body = MatchingJobsController.input(request, "invalid_alerts", "alerts_request_too_large");
    String token = AccountController.session(request);
    if (PublicProfiles.enabled(env)) {
      if (body == null
          || !body.isObject()
          || !VERSIONED_KEYS.equals(body.propertyNames())
          || !body.path("enabled").isBoolean()) throw invalid();
      var versionNode = body.get("version");
      if (versionNode == null
          || !versionNode.isIntegralNumber()
          || !versionNode.canConvertToLong()
          || versionNode.asLong() < 0
          || versionNode.asLong() == Long.MAX_VALUE) throw invalid();
      boolean enabled = body.path("enabled").asBoolean();
      var out = alerts.settingsVersioned(token, versionNode.asLong(), enabled);
      boolean conflict =
          enabled
              && (!Boolean.TRUE.equals(out.get("emailVerified"))
                  || !Boolean.TRUE.equals(out.get("profileComplete"))
                  || !Boolean.TRUE.equals(out.get("allowed")));
      return ResponseEntity.status(conflict ? 409 : 200).body(out);
    }
    if (body == null || !body.isObject() || body.size() != 1 || !body.path("enabled").isBoolean())
      throw invalid();
    boolean enabled = body.path("enabled").asBoolean();
    var preference = alerts.settings(token, enabled);
    return ResponseEntity.status(
            enabled && (!preference.emailVerified() || !preference.profileComplete()) ? 409 : 200)
        .body(preference);
  }

  private static ApiError invalid() {
    return new ApiError(400, "invalid_alerts");
  }

  @ExceptionHandler(ApiError.class)
  ResponseEntity<?> expected(ApiError e) {
    return ResponseEntity.status(e.status).body(Map.of("code", e.code));
  }

  @ExceptionHandler(Exception.class)
  ResponseEntity<?> unavailable() {
    return ResponseEntity.status(503).body(Map.of("code", "alerts_unavailable"));
  }
}
