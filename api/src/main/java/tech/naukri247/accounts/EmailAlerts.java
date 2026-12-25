package tech.naukri247.accounts;

import java.time.LocalDate;
import java.time.ZoneOffset;
import org.springframework.stereotype.Service;

@Service
final class EmailAlerts {
  private final Accounts accounts;
  private final SearchPreferences searches;
  private final Settings settings;
  private final AlertLinks links;

  EmailAlerts(Accounts accounts, SearchPreferences searches, Settings settings) {
    this.accounts = accounts;
    this.searches = searches;
    this.settings = settings;
    links = new AlertLinks(accounts.crypto, accounts.clock);
  }

  record Preference(
      boolean enabled, boolean emailVerified, boolean profileComplete, boolean deliveryEnabled) {}

  Preference settings(String token, Boolean enabled) {
    return accounts.transaction(
        () -> {
          var user = accounts.session(token, true).user();
          long id = user.id();
          boolean verified = eligibleAddress(id) != null;
          boolean complete = profileComplete(id);
          if (Boolean.FALSE.equals(enabled)) optOut(id);
          else if (Boolean.TRUE.equals(enabled) && verified && complete) optIn(id);
          boolean subscribed =
              Boolean.TRUE.equals(
                  accounts.db.queryForObject(
                      "SELECT EXISTS (SELECT FROM app.email_alert_preferences WHERE user_id=?)",
                      Boolean.class,
                      id));
          return new Preference(subscribed, verified, complete, settings.emailAlertDelivery);
        });
  }

  /** The address in the mail that turns alerts off, for its link and its one-click header. */
  String offAddress(long user) {
    return settings.origin + "/alerts/off?key=" + links.create(user);
  }

  enum Change {
    ON,
    OFF,
    /** The person has to sign in first, for example to complete the profile. */
    SETTINGS,
    INVALID
  }

  /**
   * The same switch as in Account settings, for the holder of a mail link. Turning off always
   * works. Turning on needs everything that Account settings asks for.
   */
  Change change(String key, boolean enabled) {
    Long id = links.read(key);
    if (id == null) return Change.INVALID;
    return accounts.transaction(
        () -> {
          // The owner lock also held by Account settings and the publisher.
          if (accounts
              .db
              .queryForList("SELECT id FROM app.users WHERE id=? FOR UPDATE", Long.class, id)
              .isEmpty()) return Change.INVALID;
          if (!enabled) {
            optOut(id);
            return Change.OFF;
          }
          if (accounts.suspended(id)
              || accounts.adminOnly(id)
              || Consent.pending(accounts, id)
              || eligibleAddress(id) == null
              || !profileComplete(id)) return Change.SETTINGS;
          optIn(id);
          return Change.ON;
        });
  }

  private boolean profileComplete(long user) {
    return searches.matchingProfile(user, LocalDate.now(accounts.clock.withZone(ZoneOffset.UTC)))
        != null;
  }

  private void optIn(long user) {
    accounts.db.update(
        """
        INSERT INTO app.email_alert_preferences (user_id,opted_in_at,next_check_at)
        VALUES (?,?,?) ON CONFLICT (user_id) DO NOTHING
        """,
        user,
        accounts.now(),
        accounts.now());
  }

  private void optOut(long user) {
    accounts.db.update("DELETE FROM app.email_alert_preferences WHERE user_id=?", user);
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
