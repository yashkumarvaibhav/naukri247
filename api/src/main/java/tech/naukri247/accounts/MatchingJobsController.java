package tech.naukri247.accounts;

import jakarta.servlet.http.HttpServletRequest;
import java.util.Map;
import java.util.Set;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;
import tools.jackson.databind.DeserializationFeature;
import tools.jackson.databind.JsonNode;

@RestController
@RequestMapping("/api/matching/jobs")
final class MatchingJobsController {
  static final int BODY_LIMIT = 8192;
  private final Jobs jobs;
  private final MatchingJobs matching;

  MatchingJobsController(Jobs jobs, MatchingJobs matching) {
    this.jobs = jobs;
    this.matching = matching;
  }

  /** Read-only POST keeps search inputs and cursors out of URLs. The normal CSRF gate applies. */
  @PostMapping
  MatchingJobs.Page search(HttpServletRequest request) {
    long user = jobs.user(AccountController.session(request));
    if (request.getQueryString() != null) throw new ApiError(400, "invalid_matching_filters");
    JsonNode body = input(request, "invalid_matching_filters", "matching_request_too_large");
    MatchingFilters.requireFields(body, Set.of("filters", "cursor"));
    var filters = body.has("filters") ? body.path("filters") : Profiles.JSON.createObjectNode();
    var cursorNode = body.path("cursor");
    String cursor = null;
    if (!cursorNode.isMissingNode()) {
      if (!cursorNode.isString() || cursorNode.asText().length() > 100)
        throw new ApiError(400, "invalid_cursor");
      cursor = cursorNode.asText();
    }
    return matching.search(user, filters, cursor);
  }

  static JsonNode input(HttpServletRequest request, String invalid, String tooLarge) {
    try {
      byte[] bytes = request.getInputStream().readNBytes(BODY_LIMIT + 1);
      if (bytes.length > BODY_LIMIT) throw new ApiError(413, tooLarge);
      return Profiles.JSON
          .reader()
          .with(DeserializationFeature.FAIL_ON_TRAILING_TOKENS)
          .with(DeserializationFeature.FAIL_ON_READING_DUP_TREE_KEY)
          .readTree(bytes);
    } catch (ApiError e) {
      throw e;
    } catch (Exception e) {
      throw new ApiError(400, invalid);
    }
  }

  @ExceptionHandler(ApiError.class)
  ResponseEntity<?> expected(ApiError e) {
    if (e.retryAfter > 0)
      return ResponseEntity.status(e.status)
          .header("Retry-After", Long.toString(e.retryAfter))
          .body(Map.of("code", e.code, "retryAfter", e.retryAfter));
    var reply = ResponseEntity.status(e.status);
    if (e instanceof Profiles.SkillsRequired) reply.header("X-Matching-Needs-Skills", "1");
    return reply.body(Map.of("code", e.code));
  }

  @ExceptionHandler(Exception.class)
  ResponseEntity<?> unavailable() {
    return ResponseEntity.status(503).body(Map.of("code", "matching_unavailable"));
  }
}
