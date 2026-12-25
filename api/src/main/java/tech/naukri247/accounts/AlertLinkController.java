package tech.naukri247.accounts;

import jakarta.servlet.http.HttpServletRequest;
import java.util.Map;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

/**
 * Job alerts on or off with the key from a mail, without a session (AL-5). Only the Worker calls
 * this, for its page and for the one-click request of a mail provider. The key arrives in the body
 * and is never logged.
 */
@RestController
final class AlertLinkController {
  static final String PATH = "/api/alerts/link";
  private final EmailAlerts alerts;

  AlertLinkController(EmailAlerts alerts) {
    this.alerts = alerts;
  }

  /** Every unusable key gets the same answer, whatever is wrong with it. */
  @PostMapping(PATH)
  ResponseEntity<?> change(HttpServletRequest request) {
    if (request.getQueryString() != null) throw invalid();
    var body = MatchingJobsController.input(request, "invalid_request", "invalid_request");
    if (body == null
        || !body.isObject()
        || body.size() != 2
        || !body.path("key").isString()
        || !body.path("enabled").isBoolean()) throw invalid();
    return switch (alerts.change(body.path("key").asString(), body.path("enabled").asBoolean())) {
      case ON -> ResponseEntity.ok(Map.of("enabled", true));
      case OFF -> ResponseEntity.ok(Map.of("enabled", false));
      case SETTINGS -> ResponseEntity.status(409).body(Map.of("code", "settings_required"));
      case INVALID -> ResponseEntity.status(404).body(Map.of("code", "invalid_link"));
    };
  }

  private static ApiError invalid() {
    return new ApiError(400, "invalid_request");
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
