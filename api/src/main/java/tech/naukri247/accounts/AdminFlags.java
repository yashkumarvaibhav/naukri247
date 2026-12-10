package tech.naukri247.accounts;

import java.util.List;
import java.util.Map;
import org.springframework.jdbc.BadSqlGrammarException;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.stereotype.Component;

/** Allowlisted feature flags and the shared pause row. A missing table is the safe default. */
@Component
class AdminFlags {
  static final List<String> KEYS =
      List.of(
          "jobs_activity.enabled",
          "digest.enabled",
          "pilot.invite_only_signup",
          "announcements.enabled",
          "owner_profile_view");

  private final JdbcTemplate db;

  AdminFlags(JdbcTemplate db) {
    this.db = db;
  }

  boolean enabled(String key, boolean fallback) {
    try {
      var rows = db.queryForList("SELECT value FROM jobs.admin_settings WHERE key=?", key);
      if (rows.isEmpty()) return fallback;
      return bool(rows.getFirst().get("value"), fallback);
    } catch (BadSqlGrammarException e) {
      return fallback;
    }
  }

  boolean paused(String key) {
    try {
      var rows = db.queryForList("SELECT paused FROM jobs.admin_controls WHERE key=?", key);
      if (rows.isEmpty()) return false;
      return Boolean.TRUE.equals(rows.getFirst().get("paused"));
    } catch (BadSqlGrammarException e) {
      return false;
    }
  }

  boolean digestAllowed() {
    return enabled("digest.enabled", true) && !paused("digest_scheduled");
  }

  boolean pilotInviteOnly() {
    return enabled("pilot.invite_only_signup", false);
  }

  boolean announcementsEnabled() {
    return enabled("announcements.enabled", true);
  }

  boolean ownerProfileViewEnabled() {
    return enabled("owner_profile_view", false);
  }

  static boolean bool(Object value, boolean fallback) {
    if (value instanceof Boolean flag) return flag;
    if (value == null) return fallback;
    String text = value.toString().strip();
    if (text.equals("true")) return true;
    if (text.equals("false")) return false;
    return fallback;
  }

  static boolean known(String key) {
    return KEYS.contains(key);
  }

  static Map<String, Boolean> defaults() {
    return Map.of(
        "jobs_activity.enabled",
        true,
        "digest.enabled",
        true,
        "pilot.invite_only_signup",
        false,
        "announcements.enabled",
        true,
        "owner_profile_view",
        false);
  }
}
