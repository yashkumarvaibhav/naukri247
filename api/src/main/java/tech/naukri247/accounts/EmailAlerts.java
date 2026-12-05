package tech.naukri247.accounts;

import java.time.LocalDate;
import java.time.ZoneOffset;
import org.springframework.stereotype.Service;

@Service
final class EmailAlerts {
  private final Accounts accounts;
  private final SearchPreferences searches;
  private final Settings settings;

  EmailAlerts(Accounts accounts, SearchPreferences searches, Settings settings) {
    this.accounts = accounts;
    this.searches = searches;
    this.settings = settings;
  }

  record Preference(
      boolean enabled, boolean emailVerified, boolean profileComplete, boolean deliveryEnabled) {}

  Preference settings(String token, Boolean enabled) {
    return accounts.transaction(
        () -> {
          var user = accounts.session(token, true).user();
          long id = user.id();
          boolean verified = eligibleAddress(id) != null;
          boolean complete =
              searches.matchingProfile(id, LocalDate.now(accounts.clock.withZone(ZoneOffset.UTC)))
                  != null;
          if (Boolean.FALSE.equals(enabled)) {
            accounts.db.update("DELETE FROM app.email_alert_preferences WHERE user_id=?", id);
          } else if (Boolean.TRUE.equals(enabled) && verified && complete) {
            accounts.db.update(
                """
                INSERT INTO app.email_alert_preferences (user_id,opted_in_at,next_check_at)
                VALUES (?,?,?) ON CONFLICT (user_id) DO NOTHING
                """,
                id,
                accounts.now(),
                accounts.now());
          }
          boolean subscribed =
              Boolean.TRUE.equals(
                  accounts.db.queryForObject(
                      "SELECT EXISTS (SELECT FROM app.email_alert_preferences WHERE user_id=?)",
                      Boolean.class,
                      id));
          return new Preference(subscribed, verified, complete, settings.emailAlertDelivery);
        });
  }

  String eligibleAddress(long user) {
    return accounts.db.queryForObject(
        """
        SELECT CASE WHEN status='active' AND username IS NOT NULL AND email_verified_at IS NOT NULL
                    THEN nullif(email,'') END
        FROM app.users WHERE id=?
        """,
        String.class,
        user);
  }
}
