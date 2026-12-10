package tech.naukri247.accounts;

import java.util.LinkedHashSet;
import java.util.List;
import java.util.Set;

/** Fixed admin roles. The database stores grants only. */
final class AdminPermissions {
  static final List<String> ROLES = List.of("support", "privacy", "catalog", "crawl_ops");

  static final Set<String> SUPPORT =
      Set.of(
          "accounts.lookup",
          "accounts.verification.resend",
          "accounts.sessions.revoke",
          "accounts.suspend",
          "invites.pilot",
          "privacy.record",
          "announcements.draft");
  static final Set<String> PRIVACY = Set.of("privacy.fulfil");
  static final Set<String> CATALOG =
      Set.of(
          "catalog.read",
          "catalog.jobs.hide",
          "catalog.apply_override",
          "catalog.reports.resolve",
          "catalog.boards.quarantine",
          "catalog.sources.stage",
          "catalog.bulk.propose");
  static final Set<String> CRAWL =
      Set.of("crawl.read", "crawl.retry", "crawl.cancel", "crawl.stop");
  static final Set<String> OWNER_ONLY =
      Set.of(
          "staff.manage",
          "audit.read",
          "approvals.decide",
          "controls.write",
          "settings.write",
          "privacy.approve",
          "announcements.approve",
          "dashboard.read",
          "admin_sessions.manage",
          "profiles.read");

  private AdminPermissions() {}

  static Set<String> of(String role) {
    return switch (role) {
      case "support" -> SUPPORT;
      case "privacy" -> PRIVACY;
      case "catalog" -> CATALOG;
      case "crawl_ops" -> CRAWL;
      default -> Set.of();
    };
  }

  static Set<String> owner() {
    var all = new LinkedHashSet<String>();
    all.addAll(SUPPORT);
    all.addAll(PRIVACY);
    all.addAll(CATALOG);
    all.addAll(CRAWL);
    all.addAll(OWNER_ONLY);
    return Set.copyOf(all);
  }

  static List<String> normalize(Object raw) {
    if (!(raw instanceof List<?> list) || list.isEmpty()) throw new ApiError(422, "invalid");
    var roles = new LinkedHashSet<String>();
    for (Object item : list) {
      String role = item == null ? "" : item.toString();
      if (!ROLES.contains(role)) throw new ApiError(422, "invalid");
      roles.add(role);
    }
    return List.copyOf(roles);
  }

  /** `ya***@g***.com` for `yash@gmail.com`. */
  static String maskEmail(String email) {
    int at = email.indexOf('@');
    if (at <= 0 || at == email.length() - 1) return "***@***.invalid";
    String local = email.substring(0, at);
    String domain = email.substring(at + 1);
    int dot = domain.indexOf('.');
    String host = dot < 0 ? domain : domain.substring(0, dot);
    String rest = dot < 0 ? "" : domain.substring(dot);
    return local.substring(0, Math.min(2, local.length()))
        + "***@"
        + host.substring(0, Math.min(1, host.length()))
        + "***"
        + rest;
  }
}
