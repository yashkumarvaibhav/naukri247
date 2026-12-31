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
  final Map<Long, long[]> reports = new java.util.concurrent.ConcurrentHashMap<>();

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
  Map<String, Object> job(
      HttpServletRequest req,
      @PathVariable String slug,
      @RequestParam(defaultValue = "0") String openingOffset) {
    if (!openingOffset.matches("[0-9]{1,8}")) throw new ApiError(400, "invalid_cursor");
    return jobs.job(
        jobs.user(AccountController.session(req)), slug, Integer.parseInt(openingOffset));
  }

  @GetMapping("/outage/catalog")
  ResponseEntity<byte[]> outageCatalog(HttpServletRequest req) {
    long user = jobs.user(AccountController.session(req));
    jobs.admit("outage:" + user, Jobs.LIST_PER_MINUTE);
    var copy = outageCatalog.latest();
    if (copy == null) throw new ApiError(503, "jobs_unavailable");
    // Only the second reader understands IST instants and unrounded publication periods.
    boolean dates = "2".equals(req.getHeader("X-Naukri247-Publication"));
    boolean groups = dates && "1".equals(req.getHeader("X-Naukri247-Openings"));
    return ResponseEntity.ok()
        .contentType(MediaType.APPLICATION_JSON)
        .header("Cache-Control", "private, no-store, no-transform")
        .header(
            "X-Naukri247-Snapshot-SHA256",
            groups ? copy.digest() : dates ? copy.dateDigest() : copy.legacyDigest())
        .header("Vary", "Cookie, X-Naukri247-Publication, X-Naukri247-Openings")
        .body(groups ? copy.payload() : dates ? copy.datePayload() : copy.legacyPayload());
  }

  /**
   * A signed-in report. The body is a reason and an optional note. Nothing from the posting is
   * read.
   */
  @PostMapping("/{slug}/report")
  Map<String, Object> report(
      HttpServletRequest req, @PathVariable String slug, @RequestBody Map<String, Object> body) {
    long user =
        jobs.a.transaction(() -> jobs.a.session(AccountController.session(req), true).user().id());
    admitReport(user);
    if (!slug.matches("[1-9][0-9]{0,17}")) throw new ApiError(422, "invalid");
    long jobId = Long.parseLong(slug);
    String reason = body.get("reason") == null ? "" : body.get("reason").toString();
    if (!Set.of("scam", "duplicate", "broken_link", "other").contains(reason))
      throw new ApiError(422, "invalid");
    String note = body.get("note") == null ? null : body.get("note").toString();
    if (note != null && note.length() > 500) throw new ApiError(422, "invalid");
    var found = jobs.a.db.queryForList("SELECT id FROM jobs.published_jobs WHERE id=?", jobId);
    if (found.isEmpty()) throw new ApiError(404, "not_found");
    var id = UUID.randomUUID();
    jobs.a.db.update(
        """
        INSERT INTO jobs.job_reports(id, job_id, account_id, reason, note, created_at)
        VALUES (?,?,?,?,?,?)
        """,
        id,
        jobId,
        user,
        reason,
        note == null || note.isBlank() ? null : note,
        jobs.a.now());
    return Map.of("id", id.toString(), "status", "received");
  }

  private void admitReport(long user) {
    long now = jobs.a.clock.instant().getEpochSecond();
    long minute = Math.floorDiv(now, 60);
    long[] window =
        reports.compute(
            user,
            (key, old) ->
                old == null || old[0] != minute
                    ? new long[] {minute, 1}
                    : new long[] {minute, old[1] + 1});
    if (window[1] > 10) throw new ApiError(429, "rate_limited", 60 - Math.floorMod(now, 60));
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
