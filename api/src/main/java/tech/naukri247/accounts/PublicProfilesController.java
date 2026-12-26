package tech.naukri247.accounts;

import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import java.util.Map;
import org.springframework.http.HttpHeaders;
import org.springframework.http.MediaType;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

/**
 * Unauthenticated public profile and resume endpoints (no listing, no search), plus signed-in
 * visibility settings under /api/profile/visibility.
 */
@RestController
final class PublicProfilesController {
  private final PublicProfiles publicProfiles;
  private final Settings settings;

  PublicProfilesController(PublicProfiles publicProfiles, Settings settings) {
    this.publicProfiles = publicProfiles;
    this.settings = settings;
  }

  private String clientIp(HttpServletRequest req) {
    if (!settings.gatewayKey.isBlank()
        && Crypto.equal(settings.gatewayKey, req.getHeader("X-Naukri247-Gateway"))) {
      String candidate = req.getHeader("X-Naukri247-Client-IP");
      if (candidate != null && candidate.length() <= 45 && candidate.matches("[0-9a-fA-F:.]+"))
        return candidate;
    }
    String remote = req.getRemoteAddr();
    return remote == null || remote.isBlank() ? "unknown" : remote;
  }

  @GetMapping("/api/public/profiles/{username}")
  ResponseEntity<Map<String, Object>> profile(
      HttpServletRequest req, @PathVariable String username) {
    var body = publicProfiles.readProfile(username, clientIp(req));
    return ResponseEntity.ok()
        .header(HttpHeaders.CACHE_CONTROL, "no-store")
        .header("X-Content-Type-Options", "nosniff")
        .header("Referrer-Policy", "no-referrer")
        .contentType(MediaType.APPLICATION_JSON)
        .body(body);
  }

  @GetMapping("/api/public/profiles/{username}/resume")
  ResponseEntity<byte[]> resume(HttpServletRequest req, @PathVariable String username) {
    var file = publicProfiles.readResume(username, clientIp(req));
    return ResponseEntity.ok()
        .header(HttpHeaders.CACHE_CONTROL, "no-store")
        .header("X-Content-Type-Options", "nosniff")
        .header("Referrer-Policy", "no-referrer")
        .header(HttpHeaders.CONTENT_DISPOSITION, "attachment; filename=\"" + file.filename() + "\"")
        .contentType(MediaType.parseMediaType(file.mediaType()))
        .body(file.bytes());
  }

  @GetMapping("/api/profile/visibility")
  ResponseEntity<Map<String, Object>> loadVisibility(
      HttpServletRequest req, HttpServletResponse res) {
    if (req.getQueryString() != null) throw new ApiError(400, "invalid_visibility");
    var body = publicProfiles.loadVisibility(AccountController.session(req));
    AccountController.refresh(req, res);
    return ResponseEntity.ok()
        .header(HttpHeaders.CACHE_CONTROL, "private, no-store")
        .header(HttpHeaders.VARY, "Cookie")
        .header("Referrer-Policy", "no-referrer")
        .body(body);
  }

  @PutMapping("/api/profile/visibility")
  ResponseEntity<Map<String, Object>> saveVisibility(
      HttpServletRequest req, HttpServletResponse res) {
    if (req.getQueryString() != null) throw new ApiError(400, "invalid_visibility");
    var body = MatchingJobsController.input(req, "invalid_visibility", "invalid_visibility");
    var out = publicProfiles.saveVisibility(AccountController.session(req), body);
    AccountController.refresh(req, res);
    return ResponseEntity.ok()
        .header(HttpHeaders.CACHE_CONTROL, "private, no-store")
        .header(HttpHeaders.VARY, "Cookie")
        .header("Referrer-Policy", "no-referrer")
        .body(out);
  }

  @ExceptionHandler(ApiError.class)
  ResponseEntity<Map<String, Object>> expected(ApiError e, HttpServletRequest req) {
    boolean publicRoute = req.getRequestURI().startsWith("/api/public/profiles/");
    var builder =
        ResponseEntity.status(e.status)
            .header(HttpHeaders.CACHE_CONTROL, publicRoute ? "no-store" : "private, no-store")
            .header("X-Content-Type-Options", "nosniff")
            .header("Referrer-Policy", "no-referrer");
    if (e.retryAfter > 0) {
      builder.header(HttpHeaders.RETRY_AFTER, Long.toString(e.retryAfter));
      return builder.body(Map.of("code", e.code, "retryAfter", e.retryAfter));
    }
    return builder.body(Map.of("code", e.code));
  }

  @ExceptionHandler(Exception.class)
  ResponseEntity<Map<String, Object>> unexpected(HttpServletRequest req) {
    boolean publicRoute = req.getRequestURI().startsWith("/api/public/profiles/");
    return ResponseEntity.status(503)
        .header(HttpHeaders.CACHE_CONTROL, publicRoute ? "no-store" : "private, no-store")
        .header("X-Content-Type-Options", "nosniff")
        .header("Referrer-Policy", "no-referrer")
        .body(Map.of("code", "unavailable"));
  }
}
