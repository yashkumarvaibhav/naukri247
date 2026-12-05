package tech.naukri247.accounts;

import jakarta.servlet.http.HttpServletRequest;
import java.util.Map;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

@RestController
@RequestMapping("/api/account/email-alerts")
final class EmailAlertsController {
  private final EmailAlerts alerts;

  EmailAlertsController(EmailAlerts alerts) {
    this.alerts = alerts;
  }

  @GetMapping
  EmailAlerts.Preference load(HttpServletRequest request) {
    if (request.getQueryString() != null) throw invalid();
    return alerts.settings(AccountController.session(request), null);
  }

  @PutMapping
  ResponseEntity<EmailAlerts.Preference> save(HttpServletRequest request) {
    if (request.getQueryString() != null) throw invalid();
    var body = MatchingJobsController.input(request, "invalid_alerts", "alerts_request_too_large");
    if (body == null || !body.isObject() || body.size() != 1 || !body.path("enabled").isBoolean())
      throw invalid();
    boolean enabled = body.path("enabled").asBoolean();
    var preference = alerts.settings(AccountController.session(request), enabled);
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
