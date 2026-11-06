package tech.naukri247.accounts;

import jakarta.servlet.http.HttpServletRequest;
import java.util.*;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

/** Signed-in, read-only job list and job page data for the Worker (D-068). */
@RestController
@RequestMapping("/api/jobs")
public class JobsController {
  final Jobs jobs;

  JobsController(Jobs jobs) {
    this.jobs = jobs;
  }

  @GetMapping
  Map<String, Object> list(
      HttpServletRequest req,
      @RequestParam(required = false) String q,
      @RequestParam(required = false) String field,
      @RequestParam(required = false) String ymin,
      @RequestParam(required = false) String ymax,
      @RequestParam(required = false) String unknown,
      @RequestParam(name = "type", required = false) List<String> type,
      @RequestParam(required = false) String after,
      @RequestParam(required = false) String before) {
    long user = jobs.user(AccountController.session(req));
    return jobs.list(user, Jobs.query(q, field, ymin, ymax, unknown, type, after, before));
  }

  @GetMapping("/{slug}")
  Map<String, Object> job(HttpServletRequest req, @PathVariable String slug) {
    return jobs.job(jobs.user(AccountController.session(req)), slug);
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
    // No query text, user or SQL in logs or responses; the Worker shows the saved list instead.
    return ResponseEntity.status(503).body(Map.of("code", "jobs_unavailable"));
  }
}
