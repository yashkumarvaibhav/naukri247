package tech.naukri247.accounts;

import jakarta.servlet.http.HttpServletRequest;
import java.io.IOException;
import java.util.List;
import java.util.Map;
import java.util.UUID;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;
import tools.jackson.core.StreamReadConstraints;
import tools.jackson.core.StreamReadFeature;
import tools.jackson.core.json.JsonFactory;
import tools.jackson.databind.DeserializationFeature;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.json.JsonMapper;

@RestController
@RequestMapping("/api/tracker")
final class TrackerController {
  static final int LIMIT = 49152;
  private static final JsonMapper JSON =
      JsonMapper.builder(
              JsonFactory.builder()
                  .enable(StreamReadFeature.STRICT_DUPLICATE_DETECTION)
                  .streamReadConstraints(
                      StreamReadConstraints.builder()
                          .maxNestingDepth(4)
                          .maxStringLength(5000)
                          .build())
                  .build())
          .enable(DeserializationFeature.FAIL_ON_TRAILING_TOKENS)
          .build();

  private final Tracker tracker;

  TrackerController(Tracker tracker) {
    this.tracker = tracker;
  }

  // Background tracker responses must never reissue a session cookie after sign-out
  // or account switching. Document navigation handles normal browser cookie renewal.
  @GetMapping("/session")
  Map<String, Object> session(HttpServletRequest req) {
    return tracker.session(AccountController.session(req));
  }

  @GetMapping
  List<Map<String, Object>> list(HttpServletRequest req) {
    return tracker.list(AccountController.session(req));
  }

  @GetMapping("/suppressed")
  Object suppressed(HttpServletRequest req) {
    if ("1".equals(req.getHeader("X-Naukri247-Openings")))
      return tracker.savedChoices(AccountController.session(req));
    return tracker.suppressed(AccountController.session(req));
  }

  @GetMapping("/{id}")
  Map<String, Object> entry(HttpServletRequest req, @PathVariable String id) {
    return tracker.entry(AccountController.session(req), entryId(id));
  }

  @PutMapping("/{id}")
  Map<String, Object> update(HttpServletRequest req, @PathVariable String id) throws IOException {
    return tracker.update(AccountController.session(req), entryId(id), body(req));
  }

  @PutMapping("/{id}/timeline/{version}")
  Map<String, Object> correctDate(
      HttpServletRequest req, @PathVariable String id, @PathVariable String version)
      throws IOException {
    int step;
    try {
      step = Integer.parseInt(version);
    } catch (NumberFormatException e) {
      throw new ApiError(404, "not_found");
    }
    if (step < 1 || !Integer.toString(step).equals(version)) throw new ApiError(404, "not_found");
    return tracker.correctDate(AccountController.session(req), entryId(id), step, body(req));
  }

  @PutMapping("/{id}/no-reply-dismissal")
  Map<String, Object> dismissNoReply(HttpServletRequest req, @PathVariable String id)
      throws IOException {
    return tracker.dismissNoReply(AccountController.session(req), entryId(id), body(req));
  }

  @DeleteMapping("/{id}")
  Map<String, Object> delete(HttpServletRequest req, @PathVariable String id) {
    tracker.delete(AccountController.session(req), entryId(id));
    return Map.of("deleted", true);
  }

  @GetMapping("/jobs/{slug}")
  Map<String, Object> state(HttpServletRequest req, @PathVariable String slug) {
    return tracker.jobState(AccountController.session(req), slug);
  }

  @PutMapping("/jobs/{slug}")
  Map<String, Object> act(HttpServletRequest req, @PathVariable String slug) throws IOException {
    return tracker.act(AccountController.session(req), slug, body(req));
  }

  private static UUID entryId(String raw) {
    try {
      UUID id = UUID.fromString(raw);
      if (id.toString().equals(raw)) return id;
    } catch (IllegalArgumentException e) {
      // Use the same response as for an unowned or missing entry.
    }
    throw new ApiError(404, "not_found");
  }

  private static JsonNode body(HttpServletRequest request) throws IOException {
    byte[] bytes = request.getInputStream().readNBytes(LIMIT + 1);
    if (bytes.length > LIMIT) throw new ApiError(413, "tracker_too_large");
    try {
      JsonNode value = JSON.readTree(bytes);
      if (value != null && value.isObject()) return value;
    } catch (RuntimeException e) {
      // An invalid body may contain private fields. Keep parser context out of logs and replies.
    }
    throw new ApiError(400, "invalid_tracker_json");
  }

  @ExceptionHandler(ApiError.class)
  ResponseEntity<?> expected(ApiError e) {
    return ResponseEntity.status(e.status).body(Map.of("code", e.code));
  }

  @ExceptionHandler(Exception.class)
  ResponseEntity<?> unavailable() {
    return ResponseEntity.status(503).body(Map.of("code", "tracker_unavailable"));
  }
}
