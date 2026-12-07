package tech.naukri247.accounts;

import jakarta.servlet.http.HttpServletRequest;
import java.util.Locale;
import java.util.Map;
import java.util.Objects;
import org.springframework.dao.DataAccessException;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.PutMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

/** Account opt-in and the one-day Jobs open. The day and the account come from the server. */
@RestController
@RequestMapping("/api/account/usage-activity")
class UsageActivityController {
  private static final String[] PURPOSE_HEADERS = {"Purpose", "Sec-Purpose", "X-Purpose", "X-Moz"};

  private final UsageActivity usage;

  UsageActivityController(UsageActivity usage) {
    this.usage = usage;
  }

  @GetMapping
  ResponseEntity<UsageActivity.Preference> load(HttpServletRequest request) {
    if (request.getQueryString() != null) throw invalid();
    return privateJson(200).body(usage.load(AccountController.session(request)));
  }

  @PutMapping
  ResponseEntity<UsageActivity.Preference> save(HttpServletRequest request) {
    if (request.getQueryString() != null) throw invalid();
    var body = MatchingJobsController.input(request, "invalid_usage", "usage_request_too_large");
    if (body == null || !body.isObject() || body.size() != 1 || !body.path("enabled").isBoolean())
      throw invalid();
    return privateJson(200)
        .body(usage.save(AccountController.session(request), body.path("enabled").asBoolean()));
  }

  /**
   * A real Jobs open. Prefetch and prerender are ignored. A database failure is an empty success so
   * the Jobs page does not surface it. The client also ignores this response.
   */
  @PostMapping
  ResponseEntity<Void> record(HttpServletRequest request) {
    if (request.getQueryString() != null) throw invalid();
    if (speculative(request)) return noContent();
    var body = MatchingJobsController.input(request, "invalid_usage", "usage_request_too_large");
    if (body == null || !body.isObject() || body.size() != 0) throw invalid();
    try {
      usage.record(AccountController.session(request), request.getHeader(UsageActivity.PROBE));
    } catch (DataAccessException e) {
      usage.noteIntakeFailure();
      return noContent();
    }
    return noContent();
  }

  static boolean speculative(HttpServletRequest request) {
    var purpose = new StringBuilder();
    for (String name : PURPOSE_HEADERS) {
      purpose.append(' ').append(Objects.toString(request.getHeader(name), ""));
    }
    String value = purpose.toString().toLowerCase(Locale.ROOT);
    return value.contains("prefetch") || value.contains("prerender");
  }

  @ExceptionHandler(ApiError.class)
  ResponseEntity<Map<String, Object>> expected(ApiError error) {
    return privateJson(error.status).body(Map.of("code", error.code));
  }

  @ExceptionHandler(Exception.class)
  ResponseEntity<Map<String, Object>> unexpected() {
    return privateJson(503).body(Map.of("code", "usage_unavailable"));
  }

  private static ResponseEntity<Void> noContent() {
    return privateJson(204).build();
  }

  private static ResponseEntity.BodyBuilder privateJson(int status) {
    return ResponseEntity.status(status)
        .header("Cache-Control", "private, no-store")
        .header("Vary", "Cookie")
        .header("Referrer-Policy", "no-referrer");
  }

  private static ApiError invalid() {
    return new ApiError(400, "invalid_usage");
  }
}
