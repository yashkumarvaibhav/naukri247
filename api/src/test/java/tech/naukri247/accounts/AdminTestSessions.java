package tech.naukri247.accounts;

import java.sql.Timestamp;
import java.time.Duration;
import org.springframework.jdbc.core.JdbcTemplate;

/** Opens an admin session for a regular session token. Tests send the cookie themselves. */
final class AdminTestSessions {
  private AdminTestSessions() {}

  static String mint(JdbcTemplate db, Accounts accounts, String sessionToken) {
    var row =
        db.queryForMap(
            "SELECT id, user_id FROM app.sessions WHERE token_hash=?", Crypto.hash(sessionToken));
    String token = accounts.crypto.token();
    var now = accounts.now();
    var until = Timestamp.from(accounts.clock.instant().plus(Duration.ofDays(400)));
    db.update(
        """
        INSERT INTO jobs.admin_sessions(
          token_hash, account_id, regular_session_id, created_at, last_seen_at,
          idle_expires_at, expires_at, step_up_until)
        VALUES (?,?,?,?,?,?,?,?)
        """,
        Crypto.hash(token),
        ((Number) row.get("user_id")).longValue(),
        row.get("id"),
        now,
        now,
        until,
        until,
        until);
    return token;
  }
}
