package tech.naukri247.accounts;

import jakarta.servlet.http.HttpServletRequest;
import java.util.Map;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

/** Private aggregate read for the configured owner. No account list and no catalog rows. */
@RestController
@RequestMapping("/api/admin")
class AdminController {
  private final AdminOverview admin;
  private final AdminGuard guard;
  private final Accounts accounts;

  AdminController(AdminOverview admin, AdminGuard guard, Accounts accounts) {
    this.admin = admin;
    this.guard = guard;
    this.accounts = accounts;
  }

  @GetMapping("/overview")
  ResponseEntity<Map<String, Object>> overview(HttpServletRequest request) {
    accounts.transaction(
        () -> {
          guard.authorize(request, "dashboard.read", false, "dashboard.read");
          return null;
        });
    boolean usageShape = "2".equals(request.getHeader("X-Naukri247-Overview"));
    var body =
        admin.overview(
            AccountController.session(request), request.getQueryString() != null, usageShape);
    return privateJson(200).body(body);
  }

  private static ResponseEntity.BodyBuilder privateJson(int status) {
    return ResponseEntity.status(status)
        .header("Cache-Control", "private, no-store")
        .header("Vary", "Cookie, X-Naukri247-Overview")
        .header("Referrer-Policy", "no-referrer");
  }
}
