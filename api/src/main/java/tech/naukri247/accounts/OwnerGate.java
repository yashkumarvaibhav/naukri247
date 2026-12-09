package tech.naukri247.accounts;

/** Job-seeker routes the owner account cannot use. The public job preview stays open. */
final class OwnerGate {
  private OwnerGate() {}

  static boolean blocked(String path) {
    if (path == null) return false;
    if (path.equals("/api/account/profile-prompt")) return true;
    if (path.equals("/api/account/email-alerts") || path.startsWith("/api/account/email-alerts/"))
      return true;
    if (path.equals("/api/account/usage-activity")
        || path.startsWith("/api/account/usage-activity/")) return true;
    if (path.equals("/api/profile") || path.startsWith("/api/profile/")) return true;
    if (path.equals("/api/search") || path.startsWith("/api/search/")) return true;
    if (path.equals("/api/matching/jobs") || path.startsWith("/api/matching/jobs/")) return true;
    if (path.equals("/api/tracker") || path.startsWith("/api/tracker/")) return true;
    if (path.equals("/api/jobs")) return true;
    if (!path.startsWith("/api/jobs/")) return false;
    return !path.endsWith("/preview");
  }
}
