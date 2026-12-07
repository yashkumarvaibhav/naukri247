package tech.naukri247.accounts;

import jakarta.servlet.http.HttpServletRequest;
import java.util.Map;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

/** Private aggregate read for the configured owner. No account list and no catalog rows. */
@RestController
@RequestMapping("/api/admin")
class AdminController {
  private final AdminOverview admin;

  AdminController(AdminOverview admin) {
    this.admin = admin;
  }

  @GetMapping("/overview")
  ResponseEntity<Map<String, Object>> overview(HttpServletRequest request) {
    boolean usageShape = "2".equals(request.getHeader("X-Naukri247-Overview"));
    var body =
        admin.overview(
            AccountController.session(request), request.getQueryString() != null, usageShape);
    return privateJson(200).body(body);
  }

  @ExceptionHandler(ApiError.class)
  ResponseEntity<Map<String, Object>> expected(ApiError error) {
    return privateJson(error.status).body(Map.of("code", error.code));
  }

  @ExceptionHandler(Exception.class)
  ResponseEntity<Map<String, Object>> unexpected() {
    return privateJson(503).body(Map.of("code", "admin_unavailable"));
  }

  private static ResponseEntity.BodyBuilder privateJson(int status) {
    return ResponseEntity.status(status)
        .header("Cache-Control", "private, no-store")
        .header("Vary", "Cookie, X-Naukri247-Overview")
        .header("Referrer-Policy", "no-referrer");
  }
}
