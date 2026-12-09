package tech.naukri247.accounts;

import java.sql.Timestamp;
import java.time.Duration;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.stereotype.Component;

@Component
public class AuthCleanup {
  final Accounts accounts;
  private final UsageActivity usage;

  AuthCleanup(Accounts accounts, UsageActivity usage) {
    this.accounts = accounts;
    this.usage = usage;
  }

  @Scheduled(fixedDelayString = "PT10M", initialDelayString = "PT1M")
  public void clean() {
    var db = accounts.db;
    db.update("DELETE FROM app.preauth WHERE expires_at<=?", accounts.now());
    db.update("DELETE FROM app.google_flows WHERE expires_at<=?", accounts.now());
    db.update("DELETE FROM app.account_step_up WHERE expires_at<=?", accounts.now());
    db.update("DELETE FROM app.account_totp_setup WHERE expires_at<=?", accounts.now());
    db.update("DELETE FROM app.sessions WHERE expires_at<=?", accounts.now());
    db.update(
        """
        DELETE FROM jobs.admin_sessions
        WHERE expires_at<=? OR idle_expires_at<=?
           OR NOT EXISTS (SELECT 1 FROM app.sessions s WHERE s.id = regular_session_id)
        """,
        accounts.now(),
        accounts.now());
    db.update("DELETE FROM app.auth_flows WHERE expires_at<=?", accounts.now());
    db.update(
        "DELETE FROM app.email_codes WHERE expires_at<=?",
        Timestamp.from(accounts.clock.instant().minus(Duration.ofDays(1))));
    // Keep twice the rate window; cleanup never refunds a request in the rolling hour.
    db.update(
        "DELETE FROM app.code_requests WHERE requested_at<=?",
        Timestamp.from(accounts.clock.instant().minus(Duration.ofHours(2))));
    Timestamp old = Timestamp.from(accounts.clock.instant().minus(Duration.ofHours(2)));
    db.update("DELETE FROM app.password_attempts WHERE attempted_at<=?", old);
    db.update("DELETE FROM app.factor_attempts WHERE attempted_at<=?", old);
    db.update("DELETE FROM app.claim_attempts WHERE attempted_at<=?", old);
    db.update("DELETE FROM app.erased_account_ip_attempts WHERE attempted_at<=?", old);
    db.update(
        "DELETE FROM app.security_log WHERE created_at<=?",
        Timestamp.from(accounts.clock.instant().minus(Duration.ofDays(90))));
    db.update(
        "DELETE FROM app.email_alert_deliveries WHERE reserved_at<=?",
        Timestamp.from(accounts.clock.instant().minus(Duration.ofDays(30))));
    usage.expire();
  }
}
