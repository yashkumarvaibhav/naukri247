package tech.naukri247.accounts;

import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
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

  @GetMapping
  List<Map<String, Object>> list(HttpServletRequest req, HttpServletResponse res) {
    var result = tracker.list(AccountController.session(req));
    AccountController.refresh(req, res);
    return result;
  }

  @GetMapping("/suppressed")
  List<String> suppressed(HttpServletRequest req, HttpServletResponse res) {
    var result = tracker.suppressed(AccountController.session(req));
    AccountController.refresh(req, res);
    return result;
  }

  @GetMapping("/{id}")
  Map<String, Object> entry(
      HttpServletRequest req, HttpServletResponse res, @PathVariable String id) {
    var result = tracker.entry(AccountController.session(req), entryId(id));
    AccountController.refresh(req, res);
    return result;
  }

  @PutMapping("/{id}")
  Map<String, Object> update(
      HttpServletRequest req, HttpServletResponse res, @PathVariable String id) throws IOException {
    var result = tracker.update(AccountController.session(req), entryId(id), body(req));
    AccountController.refresh(req, res);
    return result;
  }

  @DeleteMapping("/{id}")
  Map<String, Object> delete(
      HttpServletRequest req, HttpServletResponse res, @PathVariable String id) {
    tracker.delete(AccountController.session(req), entryId(id));
    AccountController.refresh(req, res);
    return Map.of("deleted", true);
  }

  @GetMapping("/jobs/{slug}")
  Map<String, Object> state(
      HttpServletRequest req, HttpServletResponse res, @PathVariable String slug) {
    var result = tracker.jobState(AccountController.session(req), slug);
    AccountController.refresh(req, res);
    return result;
  }

  @PutMapping("/jobs/{slug}")
  Map<String, Object> act(
      HttpServletRequest req, HttpServletResponse res, @PathVariable String slug)
      throws IOException {
    var result = tracker.act(AccountController.session(req), slug, body(req));
    AccountController.refresh(req, res);
    return result;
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
