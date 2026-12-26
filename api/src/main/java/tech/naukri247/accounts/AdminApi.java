package tech.naukri247.accounts;

import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import java.time.Instant;
import java.util.Map;
import java.util.function.Supplier;
import org.springframework.http.HttpHeaders;
import org.springframework.http.ResponseCookie;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.DeleteMapping;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.PutMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;

/** Admin suite HTTP API. Every route goes through {@link AdminGuard}. */
@RestController
@RequestMapping("/api/admin")
class AdminApi {
  private final Accounts accounts;
  private final AdminGuard guard;
  private final AdminSuite suite;
  private final AdminAudit audit;
  private final AdminCatalog catalog;
  private final AdminProfiles profiles;
  private final PrivacyMailCampaign privacyMail;

  AdminApi(
      Accounts accounts,
      AdminGuard guard,
      AdminSuite suite,
      AdminAudit audit,
      AdminCatalog catalog,
      AdminProfiles profiles,
      PrivacyMailCampaign privacyMail) {
    this.accounts = accounts;
    this.guard = guard;
    this.suite = suite;
    this.audit = audit;
    this.catalog = catalog;
    this.profiles = profiles;
    this.privacyMail = privacyMail;
  }

  @GetMapping("/session")
  Map<String, Object> session(HttpServletRequest request) {
    return tx(() -> guard.describe(request));
  }

  @PostMapping("/session")
  ResponseEntity<Map<String, Object>> open(
      HttpServletRequest request,
      HttpServletResponse response,
      @RequestBody Map<String, Object> body) {
    var opened =
        guard.unlock(
            request, body.get("code") == null ? null : body.get("code").toString(), ip(request));
    cookie(response, opened.token(), AdminGuard.ABSOLUTE.toSeconds());
    return json(opened.body());
  }

  @PostMapping("/session/step-up")
  Map<String, Object> stepUp(HttpServletRequest request, @RequestBody Map<String, Object> body) {
    return tx(
        () -> guard.stepUp(request, body.get("code") == null ? null : body.get("code").toString()));
  }

  @DeleteMapping("/session")
  ResponseEntity<Map<String, Object>> close(
      HttpServletRequest request, HttpServletResponse response) {
    tx(
        () -> {
          guard.close(request);
          return null;
        });
    cookie(response, "", 0);
    return json(Map.of("mode", "locked"));
  }

  @GetMapping("/sessions")
  Map<String, Object> sessions(HttpServletRequest request) {
    var items = tx(() -> guard.sessions(request));
    var body = new java.util.LinkedHashMap<String, Object>();
    body.put("items", items);
    body.put("next", null);
    return body;
  }

  @DeleteMapping("/sessions/{id}")
  ResponseEntity<Void> revokeSession(
      HttpServletRequest request, @PathVariable String id, @RequestBody Map<String, Object> body) {
    tx(
        () -> {
          guard.revokeListed(request, id, body);
          return null;
        });
    return ResponseEntity.noContent().build();
  }

  @PostMapping("/backup-codes")
  Map<String, Object> backup(HttpServletRequest request) {
    return tx(() -> Map.of("backupCodes", guard.regenerateBackup(request)));
  }

  @GetMapping("/summary")
  Map<String, Object> summary(HttpServletRequest request) {
    return tx(() -> suite.summary(request));
  }

  @GetMapping("/staff")
  Map<String, Object> staff(HttpServletRequest request) {
    return tx(() -> suite.staff(request));
  }

  @PostMapping("/staff/invites")
  Map<String, Object> invite(HttpServletRequest request, @RequestBody Map<String, Object> body) {
    return tx(() -> suite.invite(request, body));
  }

  @DeleteMapping("/staff/invites/{id}")
  ResponseEntity<Void> cancelInvite(
      HttpServletRequest request, @PathVariable String id, @RequestBody Map<String, Object> body) {
    tx(
        () -> {
          suite.cancelInvite(request, id, body);
          return null;
        });
    return ResponseEntity.noContent().build();
  }

  @PostMapping("/staff/invites/accept")
  Map<String, Object> accept(HttpServletRequest request, @RequestBody Map<String, Object> body) {
    return tx(() -> suite.acceptInvite(request, body));
  }

  @PutMapping("/staff/{accountId}/roles")
  ResponseEntity<Void> roles(
      HttpServletRequest request,
      @PathVariable long accountId,
      @RequestBody Map<String, Object> body) {
    tx(
        () -> {
          suite.setRoles(request, accountId, body);
          return null;
        });
    return ResponseEntity.noContent().build();
  }

  @DeleteMapping("/staff/{accountId}")
  ResponseEntity<Void> remove(
      HttpServletRequest request,
      @PathVariable long accountId,
      @RequestBody Map<String, Object> body) {
    tx(
        () -> {
          suite.removeStaff(request, accountId, body);
          return null;
        });
    return ResponseEntity.noContent().build();
  }

  @GetMapping("/audit")
  Map<String, Object> audit(
      HttpServletRequest request,
      @RequestParam(required = false) String actor,
      @RequestParam(required = false) String action,
      @RequestParam(required = false) String target,
      @RequestParam(required = false) String from,
      @RequestParam(required = false) String to,
      @RequestParam(required = false) String cursor) {
    return tx(
        () -> {
          guard.authorize(request, "audit.read", false, "audit.read");
          return this.audit.page(
              actorId(actor), blank(action), blank(target), time(from), time(to), cursor);
        });
  }

  @GetMapping("/audit/export.csv")
  ResponseEntity<String> export(
      HttpServletRequest request,
      @RequestParam(required = false) String actor,
      @RequestParam(required = false) String action,
      @RequestParam(required = false) String target,
      @RequestParam(required = false) String from,
      @RequestParam(required = false) String to) {
    String csv =
        tx(
            () -> {
              guard.authorize(request, "audit.read", true, "audit.export");
              return this.audit.csv(
                  actorId(actor), blank(action), blank(target), time(from), time(to));
            });
    return ResponseEntity.ok()
        .header(HttpHeaders.CONTENT_TYPE, "text/csv; charset=utf-8")
        .header(HttpHeaders.CACHE_CONTROL, "private, no-store")
        .body(csv);
  }

  @GetMapping("/approvals")
  Map<String, Object> approvals(
      HttpServletRequest request, @RequestParam(required = false) String status) {
    return tx(() -> suite.approvals(request, status));
  }

  @GetMapping("/approvals/{id}")
  Map<String, Object> approval(HttpServletRequest request, @PathVariable String id) {
    return tx(() -> suite.approval(request, id));
  }

  @PostMapping("/approvals/{id}/approve")
  ResponseEntity<Void> approve(
      HttpServletRequest request, @PathVariable String id, @RequestBody Map<String, Object> body) {
    tx(
        () -> {
          suite.decide(request, id, true, body);
          return null;
        });
    return ResponseEntity.noContent().build();
  }

  @PostMapping("/approvals/{id}/reject")
  ResponseEntity<Void> reject(
      HttpServletRequest request, @PathVariable String id, @RequestBody Map<String, Object> body) {
    tx(
        () -> {
          suite.decide(request, id, false, body);
          return null;
        });
    return ResponseEntity.noContent().build();
  }

  @GetMapping("/controls")
  Map<String, Object> controls(HttpServletRequest request) {
    return tx(() -> suite.controls(request));
  }

  @PutMapping("/controls/{key}")
  ResponseEntity<Void> control(
      HttpServletRequest request, @PathVariable String key, @RequestBody Map<String, Object> body) {
    tx(
        () -> {
          suite.setControl(request, key, body);
          return null;
        });
    return ResponseEntity.noContent().build();
  }

  @GetMapping("/settings")
  Map<String, Object> settings(HttpServletRequest request) {
    return tx(() -> suite.settingsList(request));
  }

  @PutMapping("/settings/{key:.+}")
  ResponseEntity<Void> setting(
      HttpServletRequest request, @PathVariable String key, @RequestBody Map<String, Object> body) {
    tx(
        () -> {
          suite.setSetting(request, key, body);
          return null;
        });
    return ResponseEntity.noContent().build();
  }

  @GetMapping("/announcements")
  Map<String, Object> announcements(HttpServletRequest request) {
    return tx(() -> suite.announcements(request));
  }

  @PostMapping("/announcements")
  Map<String, Object> draft(HttpServletRequest request, @RequestBody Map<String, Object> body) {
    return tx(() -> suite.draftAnnouncement(request, body));
  }

  @PostMapping("/announcements/{id}/submit")
  ResponseEntity<Void> submit(
      HttpServletRequest request, @PathVariable String id, @RequestBody Map<String, Object> body) {
    tx(
        () -> {
          suite.submitAnnouncement(request, id, body);
          return null;
        });
    return ResponseEntity.noContent().build();
  }

  @PostMapping("/announcements/{id}/end")
  ResponseEntity<Void> end(
      HttpServletRequest request, @PathVariable String id, @RequestBody Map<String, Object> body) {
    tx(
        () -> {
          suite.endAnnouncement(request, id, body);
          return null;
        });
    return ResponseEntity.noContent().build();
  }

  @GetMapping("/accounts/lookup")
  Map<String, Object> lookup(
      HttpServletRequest request,
      @RequestParam(required = false) String email,
      @RequestParam(required = false) String id) {
    return tx(() -> suite.lookup(request, blank(email), blank(id)));
  }

  @GetMapping("/accounts/{accountId}/email-events")
  Map<String, Object> emailEvents(HttpServletRequest request, @PathVariable long accountId) {
    return tx(() -> suite.emailEvents(request, accountId));
  }

  @PostMapping("/accounts/{accountId}/verification/resend")
  ResponseEntity<Void> resend(
      HttpServletRequest request,
      @PathVariable long accountId,
      @RequestBody Map<String, Object> body) {
    tx(
        () -> {
          suite.resendVerification(request, accountId, body);
          return null;
        });
    return ResponseEntity.noContent().build();
  }

  @PostMapping("/accounts/{accountId}/sessions/revoke")
  ResponseEntity<Void> revokeOrdinary(
      HttpServletRequest request,
      @PathVariable long accountId,
      @RequestBody Map<String, Object> body) {
    tx(
        () -> {
          suite.revokeSessions(request, accountId, body);
          return null;
        });
    return ResponseEntity.noContent().build();
  }

  @PostMapping("/accounts/{accountId}/suspend")
  ResponseEntity<Void> suspend(
      HttpServletRequest request,
      @PathVariable long accountId,
      @RequestBody Map<String, Object> body) {
    tx(
        () -> {
          suite.suspend(request, accountId, body);
          return null;
        });
    return ResponseEntity.noContent().build();
  }

  @PostMapping("/accounts/{accountId}/restore")
  ResponseEntity<Void> restore(
      HttpServletRequest request,
      @PathVariable long accountId,
      @RequestBody Map<String, Object> body) {
    tx(
        () -> {
          suite.restore(request, accountId, body);
          return null;
        });
    return ResponseEntity.noContent().build();
  }

  @GetMapping("/invites")
  Map<String, Object> invites(HttpServletRequest request) {
    return tx(() -> suite.invites(request));
  }

  @PostMapping("/invites")
  Map<String, Object> createInvite(
      HttpServletRequest request, @RequestBody Map<String, Object> body) {
    return tx(() -> suite.createInvite(request, body));
  }

  @DeleteMapping("/invites/{id}")
  ResponseEntity<Void> revokeInvite(
      HttpServletRequest request, @PathVariable String id, @RequestBody Map<String, Object> body) {
    tx(
        () -> {
          suite.revokeInvite(request, id, body);
          return null;
        });
    return ResponseEntity.noContent().build();
  }

  @GetMapping("/privacy-requests")
  Map<String, Object> privacy(HttpServletRequest request) {
    return tx(() -> suite.privacy(request));
  }

  @PostMapping("/privacy-requests")
  Map<String, Object> recordPrivacy(
      HttpServletRequest request, @RequestBody Map<String, Object> body) {
    return tx(() -> suite.recordPrivacy(request, body));
  }

  @PostMapping("/privacy-requests/{id}/fulfil")
  ResponseEntity<Void> fulfil(
      HttpServletRequest request, @PathVariable String id, @RequestBody Map<String, Object> body) {
    tx(
        () -> {
          suite.fulfil(request, id, body);
          return null;
        });
    return ResponseEntity.noContent().build();
  }

  @GetMapping("/catalog/jobs")
  Map<String, Object> catalogJobs(
      HttpServletRequest request,
      @RequestParam(required = false) String q,
      @RequestParam(required = false) String company,
      @RequestParam(required = false) String board,
      @RequestParam(required = false) String state,
      @RequestParam(required = false) String cursor) {
    return tx(
        () -> catalog.jobs(request, blank(q), blank(company), blank(board), blank(state), cursor));
  }

  @GetMapping("/catalog/jobs/{id}")
  Map<String, Object> catalogJob(HttpServletRequest request, @PathVariable String id) {
    return tx(() -> catalog.job(request, id));
  }

  @PostMapping("/catalog/jobs/{id}/hide")
  ResponseEntity<Void> hide(
      HttpServletRequest request, @PathVariable String id, @RequestBody Map<String, Object> body) {
    tx(
        () -> {
          catalog.hide(request, id, body);
          return null;
        });
    return ResponseEntity.noContent().build();
  }

  @PostMapping("/catalog/jobs/{id}/restore")
  ResponseEntity<Void> restoreJob(
      HttpServletRequest request, @PathVariable String id, @RequestBody Map<String, Object> body) {
    tx(
        () -> {
          catalog.restore(request, id, body);
          return null;
        });
    return ResponseEntity.noContent().build();
  }

  @PutMapping("/catalog/jobs/{id}/apply-override")
  ResponseEntity<Void> override(
      HttpServletRequest request, @PathVariable String id, @RequestBody Map<String, Object> body) {
    tx(
        () -> {
          catalog.override(request, id, body);
          return null;
        });
    return ResponseEntity.noContent().build();
  }

  @DeleteMapping("/catalog/jobs/{id}/apply-override")
  ResponseEntity<Void> clearOverride(
      HttpServletRequest request, @PathVariable String id, @RequestBody Map<String, Object> body) {
    tx(
        () -> {
          catalog.clearOverride(request, id, body);
          return null;
        });
    return ResponseEntity.noContent().build();
  }

  @GetMapping("/catalog/boards")
  Map<String, Object> boards(
      HttpServletRequest request,
      @RequestParam(required = false) String state,
      @RequestParam(required = false) String cursor) {
    return tx(() -> catalog.boards(request, blank(state), cursor));
  }

  @GetMapping("/catalog/boards/{id}")
  Map<String, Object> board(HttpServletRequest request, @PathVariable String id) {
    return tx(() -> catalog.board(request, id));
  }

  @PostMapping("/catalog/boards/{id}/quarantine")
  ResponseEntity<Void> quarantine(
      HttpServletRequest request, @PathVariable String id, @RequestBody Map<String, Object> body) {
    tx(
        () -> {
          catalog.quarantine(request, id, body);
          return null;
        });
    return ResponseEntity.noContent().build();
  }

  @PostMapping("/catalog/boards/{id}/release")
  ResponseEntity<Void> releaseBoard(
      HttpServletRequest request, @PathVariable String id, @RequestBody Map<String, Object> body) {
    tx(
        () -> {
          catalog.release(request, id, body);
          return null;
        });
    return ResponseEntity.noContent().build();
  }

  @GetMapping("/catalog/reports")
  Map<String, Object> reports(
      HttpServletRequest request,
      @RequestParam(required = false) String status,
      @RequestParam(required = false) String cursor) {
    return tx(() -> catalog.reports(request, blank(status), cursor));
  }

  @PostMapping("/catalog/reports/{id}/resolve")
  ResponseEntity<Void> resolveReport(
      HttpServletRequest request, @PathVariable String id, @RequestBody Map<String, Object> body) {
    tx(
        () -> {
          catalog.resolve(request, id, body);
          return null;
        });
    return ResponseEntity.noContent().build();
  }

  @GetMapping("/catalog/staged-sources")
  Map<String, Object> staged(
      HttpServletRequest request, @RequestParam(required = false) String cursor) {
    return tx(() -> catalog.staged(request, cursor));
  }

  @PostMapping("/catalog/staged-sources")
  Map<String, Object> stage(HttpServletRequest request, @RequestBody Map<String, Object> body) {
    return tx(() -> catalog.stage(request, body));
  }

  @PostMapping("/catalog/staged-sources/{id}/submit")
  Map<String, Object> submitStaged(
      HttpServletRequest request, @PathVariable String id, @RequestBody Map<String, Object> body) {
    return tx(() -> catalog.submit(request, id, body));
  }

  @PostMapping("/catalog/bulk")
  Map<String, Object> bulk(HttpServletRequest request, @RequestBody Map<String, Object> body) {
    return tx(() -> catalog.bulk(request, body));
  }

  @GetMapping("/crawl/status")
  Map<String, Object> crawlStatus(HttpServletRequest request) {
    return tx(() -> catalog.crawlStatus(request));
  }

  @GetMapping("/crawl/runs")
  Map<String, Object> runs(
      HttpServletRequest request, @RequestParam(required = false) String cursor) {
    return tx(() -> catalog.runs(request, cursor));
  }

  @GetMapping("/crawl/runs/{id}")
  Map<String, Object> run(HttpServletRequest request, @PathVariable String id) {
    return tx(() -> catalog.run(request, id));
  }

  @GetMapping("/crawl/requests")
  Map<String, Object> crawlRequests(HttpServletRequest request) {
    return tx(() -> catalog.requests(request));
  }

  @PostMapping("/crawl/requests")
  Map<String, Object> crawlRequest(
      HttpServletRequest request, @RequestBody Map<String, Object> body) {
    return tx(() -> catalog.request(request, body));
  }

  @PostMapping("/crawl/requests/{id}/cancel")
  ResponseEntity<Void> cancelRequest(
      HttpServletRequest request, @PathVariable String id, @RequestBody Map<String, Object> body) {
    tx(
        () -> {
          catalog.cancel(request, id, body);
          return null;
        });
    return ResponseEntity.noContent().build();
  }

  @GetMapping("/profiles")
  ResponseEntity<Map<String, Object>> profiles(
      HttpServletRequest request,
      @RequestParam(required = false) String q,
      @RequestParam(required = false) String cursor) {
    return json(tx(() -> profiles.list(request, blank(q), blank(cursor))));
  }

  @GetMapping("/profiles/{accountId}")
  ResponseEntity<Map<String, Object>> profile(
      HttpServletRequest request,
      @PathVariable long accountId,
      @RequestParam(required = false) String reason) {
    return json(tx(() -> profiles.detail(request, accountId, blank(reason))));
  }

  @GetMapping("/privacy-mail")
  ResponseEntity<Map<String, Object>> privacyMailStatus(HttpServletRequest request) {
    return json(
        tx(
            () -> {
              var ctx = guard.authorize(request, "privacy.approve", false, "privacy_mail.status");
              if (!ctx.owner) guard.deny(ctx, "privacy_mail.status", "privacy_mail", "campaign");
              return privacyMail.status();
            }));
  }

  @PostMapping("/privacy-mail/start")
  ResponseEntity<Map<String, Object>> privacyMailStart(
      HttpServletRequest request, @RequestBody Map<String, Object> body) {
    return json(
        tx(
            () -> {
              var ctx = guard.authorize(request, "privacy.approve", true, "privacy_mail.start");
              if (!ctx.owner) guard.deny(ctx, "privacy_mail.start", "privacy_mail", "campaign");
              String reason = guard.reason(ctx, body, "privacy_mail.start");
              var out = privacyMail.start();
              audit.ok(
                  ctx,
                  "privacy_mail.start",
                  "privacy_mail",
                  "campaign",
                  reason,
                  Map.of("eligibleCount", out.get("eligibleCount")));
              return out;
            }));
  }

  @PostMapping("/privacy-mail/stop")
  ResponseEntity<Map<String, Object>> privacyMailStop(
      HttpServletRequest request, @RequestBody Map<String, Object> body) {
    return json(
        tx(
            () -> {
              var ctx = guard.authorize(request, "privacy.approve", true, "privacy_mail.stop");
              if (!ctx.owner) guard.deny(ctx, "privacy_mail.stop", "privacy_mail", "campaign");
              String reason = guard.reason(ctx, body, "privacy_mail.stop");
              var out = privacyMail.stop();
              audit.ok(ctx, "privacy_mail.stop", "privacy_mail", "campaign", reason, Map.of());
              return out;
            }));
  }

  @PostMapping("/privacy-mail/resume")
  ResponseEntity<Map<String, Object>> privacyMailResume(
      HttpServletRequest request, @RequestBody Map<String, Object> body) {
    return json(
        tx(
            () -> {
              var ctx = guard.authorize(request, "privacy.approve", true, "privacy_mail.resume");
              if (!ctx.owner) guard.deny(ctx, "privacy_mail.resume", "privacy_mail", "campaign");
              String reason = guard.reason(ctx, body, "privacy_mail.resume");
              var out = privacyMail.resume();
              audit.ok(
                  ctx,
                  "privacy_mail.resume",
                  "privacy_mail",
                  "campaign",
                  reason,
                  Map.of("eligibleCount", out.get("eligibleCount")));
              return out;
            }));
  }

  private <T> T tx(Supplier<T> work) {
    return accounts.transaction(work);
  }

  private static ResponseEntity<Map<String, Object>> json(Map<String, Object> body) {
    return ResponseEntity.ok()
        .header(HttpHeaders.CACHE_CONTROL, "private, no-store")
        .header(HttpHeaders.VARY, "Cookie")
        .header("Referrer-Policy", "no-referrer")
        .body(body);
  }

  private static void cookie(HttpServletResponse response, String value, long seconds) {
    response.addHeader(
        HttpHeaders.SET_COOKIE,
        ResponseCookie.from(AdminGuard.COOKIE, value)
            .httpOnly(true)
            .secure(true)
            .sameSite("Strict")
            .path("/")
            .maxAge(seconds)
            .build()
            .toString());
  }

  private static String ip(HttpServletRequest request) {
    String remote = request.getRemoteAddr();
    return remote == null || remote.isBlank() ? "unknown" : remote;
  }

  private static String blank(String value) {
    return value == null || value.isBlank() ? null : value;
  }

  private static Long actorId(String raw) {
    if (raw == null || raw.isBlank()) return null;
    Long id = OwnerId.parse(raw);
    if (id == null) throw new ApiError(422, "invalid");
    return id;
  }

  private static Instant time(String raw) {
    if (raw == null || raw.isBlank()) return null;
    try {
      return Instant.parse(raw);
    } catch (Exception e) {
      throw new ApiError(422, "invalid");
    }
  }
}

@RestController
class AnnouncementController {
  private final AdminSuite suite;

  AnnouncementController(AdminSuite suite) {
    this.suite = suite;
  }

  @GetMapping("/api/announcements/active")
  Map<String, Object> active() {
    return suite.activeAnnouncement();
  }
}

@org.springframework.web.bind.annotation.RestControllerAdvice(
    assignableTypes = {AdminController.class, AdminApi.class})
class AdminErrors {
  @org.springframework.web.bind.annotation.ExceptionHandler(ApiError.class)
  ResponseEntity<Map<String, Object>> expected(ApiError error) {
    var builder =
        ResponseEntity.status(error.status)
            .header(HttpHeaders.CACHE_CONTROL, "private, no-store")
            .header(HttpHeaders.VARY, "Cookie")
            .header("Referrer-Policy", "no-referrer");
    if (error.retryAfter > 0)
      builder.header(HttpHeaders.RETRY_AFTER, Long.toString(error.retryAfter));
    if (error.retryAfter > 0)
      return builder.body(Map.of("code", error.code, "retryAfter", error.retryAfter));
    return builder.body(Map.of("code", error.code));
  }

  @org.springframework.web.bind.annotation.ExceptionHandler(Exception.class)
  ResponseEntity<Map<String, Object>> unexpected() {
    return ResponseEntity.status(503)
        .header(HttpHeaders.CACHE_CONTROL, "private, no-store")
        .header("Referrer-Policy", "no-referrer")
        .body(Map.of("code", "admin_unavailable"));
  }
}
