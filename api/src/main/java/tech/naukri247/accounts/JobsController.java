package tech.naukri247.accounts;

import jakarta.servlet.http.HttpServletRequest;
import java.util.*;
import org.springframework.http.MediaType;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

/** Signed-in job reads, plus the gateway-only title and company preview (D-064). */
@RestController
@RequestMapping("/api/jobs")
public class JobsController {
  final Jobs jobs;
  final Settings settings;
  final OutageCatalog outageCatalog;
  final MatchingJobs matching;

  JobsController(Jobs jobs, Settings settings, OutageCatalog outageCatalog, MatchingJobs matching) {
    this.jobs = jobs;
    this.settings = settings;
    this.outageCatalog = outageCatalog;
    this.matching = matching;
  }

  /**
   * No session. The client address is trusted only with the gateway key (same rule as accounts).
   */
  @GetMapping("/{slug}/preview")
  Map<String, Object> preview(HttpServletRequest req, @PathVariable String slug) {
    return jobs.preview(slug, client(req));
  }

  String client(HttpServletRequest req) {
    if (!settings.gatewayKey.isBlank()
        && Crypto.equal(settings.gatewayKey, req.getHeader("X-Naukri247-Gateway"))) {
      String candidate = req.getHeader("X-Naukri247-Client-IP");
      if (candidate != null && candidate.length() <= 45 && candidate.matches("[0-9a-fA-F:.]+"))
        return candidate;
    }
    String remote = req.getRemoteAddr();
    return remote == null || remote.isBlank() ? "unknown" : remote;
  }

  @GetMapping
  ResponseEntity<Map<String, Object>> list(
      HttpServletRequest req,
      @RequestParam(required = false) String q,
      @RequestParam(required = false) String field,
      @RequestParam(required = false) String ymin,
      @RequestParam(required = false) String ymax,
      @RequestParam(required = false) String unknown,
      @RequestParam(required = false) String fresher,
      @RequestParam(name = "type", required = false) List<String> type,
      @RequestParam(required = false) String after,
      @RequestParam(required = false) String before) {
    long user = jobs.user(AccountController.session(req));
    var page =
        jobs.list(user, Jobs.query(q, field, ymin, ymax, unknown, fresher, type, after, before));
    var ids = page.rows().stream().map(row -> row.cursor().id()).toArray(Long[]::new);
    var matches = matching.browseMatches(user, ids);
    for (var row : page.rows()) {
      var match = matches.get(row.cursor().id());
      if (match != null) row.json().put("match", match);
    }
    return ResponseEntity.ok().varyBy("Cookie").body(page.response());
  }

  @GetMapping("/{slug}")
  Map<String, Object> job(HttpServletRequest req, @PathVariable String slug) {
    return jobs.job(jobs.user(AccountController.session(req)), slug);
  }

  @GetMapping("/outage/catalog")
  ResponseEntity<byte[]> outageCatalog(HttpServletRequest req) {
    long user = jobs.user(AccountController.session(req));
    jobs.admit("outage:" + user, Jobs.LIST_PER_MINUTE);
    var copy = outageCatalog.latest();
    if (copy == null) throw new ApiError(503, "jobs_unavailable");
    return ResponseEntity.ok()
        .contentType(MediaType.APPLICATION_JSON)
        .header("Cache-Control", "private, no-store, no-transform")
        .header("X-Naukri247-Snapshot-SHA256", copy.digest())
        .header("Vary", "Cookie")
        .body(copy.payload());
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
