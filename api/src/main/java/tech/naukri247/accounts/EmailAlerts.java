package tech.naukri247.accounts;

import java.time.LocalDate;
import java.time.ZoneOffset;
import java.util.LinkedHashMap;
import java.util.Map;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.stereotype.Service;

@Service
final class EmailAlerts {
  private final Accounts accounts;
  private final SearchPreferences searches;
  private final Settings settings;
  private final AlertLinks links;
  private final AlertEntitlement entitlement;

  @Autowired
  EmailAlerts(
      Accounts accounts,
      SearchPreferences searches,
      Settings settings,
      AlertEntitlement entitlement) {
    this.accounts = accounts;
    this.searches = searches;
    this.settings = settings;
    this.entitlement = entitlement;
    links = new AlertLinks(accounts.crypto, accounts.clock);
  }

  EmailAlerts(Accounts accounts, SearchPreferences searches, Settings settings) {
    this(accounts, searches, settings, new AlertEntitlement());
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
          if (Boolean.FALSE.equals(enabled)) {
            optOut(id);
            recordChoiceUnchecked(id, "off");
          } else if (Boolean.TRUE.equals(enabled) && verified && complete) {
            optIn(id);
            recordChoiceUnchecked(id, "on");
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

  /** Versioned 3-state settings view used when NAUKRI247_PUBLIC_PROFILES=on. */
  Map<String, Object> settingsVersioned(String token, Long expectedVersion, Boolean enabled) {
    return accounts.transaction(
        () -> {
          long id = accounts.session(token, true).user().id();
          boolean verified = eligibleAddress(id) != null;
          boolean complete = profileComplete(id);
          boolean allowed = entitlement.mayReceiveAlert(id);
          var current = currentChoice(id, enabled != null);
          if (enabled != null) {
            if (expectedVersion == null || expectedVersion.longValue() != current.version)
              throw new ApiError(409, "alerts_conflict");
            if (Boolean.FALSE.equals(enabled)) {
              optOut(id);
              saveChoice(id, current.version + 1, "off");
              current = new ChoiceRow("off", current.version + 1);
            } else if (verified && complete && allowed) {
              optIn(id);
              saveChoice(id, current.version + 1, "on");
              current = new ChoiceRow("on", current.version + 1);
            }
          }
          boolean effective = effectiveEnabled(id, current.choice);
          var out = new LinkedHashMap<String, Object>();
          out.put("enabled", effective);
          out.put("choice", current.choice);
          out.put("version", current.version);
          out.put("allowed", allowed);
          out.put("emailVerified", verified);
          out.put("profileComplete", complete);
          out.put("deliveryEnabled", settings.emailAlertDelivery);
          return out;
        });
  }

  private record ChoiceRow(String choice, long version) {}

  private ChoiceRow currentChoice(long userId, boolean lock) {
    var rows =
        accounts.db.queryForList(
            "SELECT choice, version FROM app.email_alert_choices WHERE user_id=?"
                + (lock ? " FOR UPDATE" : ""),
            userId);
    if (rows.isEmpty()) return new ChoiceRow("unset", 0L);
    return new ChoiceRow(
        rows.getFirst().get("choice").toString(),
        ((Number) rows.getFirst().get("version")).longValue());
  }

  private boolean effectiveEnabled(long userId, String choice) {
    boolean explicit =
        Boolean.TRUE.equals(
            accounts.db.queryForObject(
                "SELECT EXISTS (SELECT FROM app.email_alert_preferences WHERE user_id=?)",
                Boolean.class,
                userId));
    if ("off".equals(choice)) return false;
    if ("on".equals(choice)) return explicit;
    if (explicit) return true;
    return Boolean.TRUE.equals(
        accounts.db.queryForObject(
            "SELECT EXISTS (SELECT FROM app.email_alert_default_schedule WHERE user_id=?)",
            Boolean.class,
            userId));
  }

  private void saveChoice(long userId, long version, String choice) {
    accounts.db.update(
        """
        INSERT INTO app.email_alert_choices(user_id, version, choice, updated_at)
        VALUES (?,?,?,?)
        ON CONFLICT (user_id) DO UPDATE SET
          version=EXCLUDED.version, choice=EXCLUDED.choice, updated_at=EXCLUDED.updated_at
        """,
        userId,
        version,
        choice,
        accounts.now());
  }

  private void recordChoiceUnchecked(long userId, String choice) {
    accounts.db.update(
        """
        INSERT INTO app.email_alert_choices(user_id, version, choice, updated_at)
        VALUES (?,1,?,?)
        ON CONFLICT (user_id) DO UPDATE SET
          version=app.email_alert_choices.version+1,
          choice=EXCLUDED.choice,
          updated_at=EXCLUDED.updated_at
        """,
        userId,
        choice,
        accounts.now());
  }

  /** Instance wrapper for tests and callers. */
  void startDefault(long userId) {
    accounts.transaction(
        () -> {
          startDefaultInTx(accounts, userId);
          return null;
        });
  }

  /**
   * Starts default alerts for an eligible account inside the caller's transaction (when
   * NAUKRI247_PUBLIC_PROFILES=on). Keeps explicit 'off' choices and accounts with prior alert
   * delivery history off.
   */
  static void startDefaultInTx(Accounts accounts, long userId) {
    if (!PublicProfiles.enabled(accounts.environment)) return;
    if (accounts.adminOnly(userId) || accounts.suspended(userId)) return;
    if (Boolean.TRUE.equals(
        accounts.db.queryForObject(
            "SELECT EXISTS (SELECT 1 FROM app.email_alert_preferences WHERE user_id=?)",
            Boolean.class,
            userId))) return;
    var choices =
        accounts.db.queryForList(
            "SELECT choice FROM app.email_alert_choices WHERE user_id=? FOR UPDATE",
            String.class,
            userId);
    if (!choices.isEmpty() && !"unset".equals(choices.getFirst())) return;
    // Someone already on the default schedule without an 'off' choice of their own keeps it even
    // after receiving alert mails.
    if (Boolean.TRUE.equals(
        accounts.db.queryForObject(
            "SELECT EXISTS (SELECT 1 FROM app.email_alert_default_schedule WHERE user_id=?)",
            Boolean.class,
            userId))) return;
    if (hasPriorAlertHistory(accounts, userId)) {
      accounts.db.update(
          """
          INSERT INTO app.email_alert_choices(user_id, version, choice, updated_at)
          VALUES (?,1,'off',?)
          ON CONFLICT (user_id) DO UPDATE SET
            version=app.email_alert_choices.version+1, choice='off', updated_at=EXCLUDED.updated_at
          """,
          userId,
          accounts.now());
      return;
    }
    accounts.db.update(
        """
        INSERT INTO app.email_alert_default_schedule(user_id, opted_in_at, next_check_at)
        VALUES (?,?,?) ON CONFLICT (user_id) DO NOTHING
        """,
        userId,
        accounts.now(),
        accounts.now());
  }

  private static boolean hasPriorAlertHistory(Accounts accounts, long userId) {
    if (Boolean.TRUE.equals(
        accounts.db.queryForObject(
            "SELECT EXISTS (SELECT 1 FROM app.email_alert_deliveries WHERE user_id=?)",
            Boolean.class,
            userId))) return true;
    try {
      return Boolean.TRUE.equals(
          accounts.db.queryForObject(
              "SELECT EXISTS (SELECT 1 FROM jobs.email_delivery_events"
                  + " WHERE account_id=? AND type='digest')",
              Boolean.class,
              userId));
    } catch (org.springframework.jdbc.BadSqlGrammarException e) {
      return false;
    }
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
            recordChoiceUnchecked(id, "off");
            return Change.OFF;
          }
          if (accounts.suspended(id)
              || accounts.adminOnly(id)
              || Consent.pending(accounts, id)
              || eligibleAddress(id) == null
              || !profileComplete(id)
              || (PublicProfiles.enabled(accounts.environment) && !entitlement.mayReceiveAlert(id)))
            return Change.SETTINGS;
          optIn(id);
          recordChoiceUnchecked(id, "on");
          return Change.ON;
        });
  }

  private boolean profileComplete(long user) {
    return searches.matchingProfile(user, LocalDate.now(accounts.clock.withZone(ZoneOffset.UTC)))
        != null;
  }

  private void optIn(long user) {
    var carried =
        accounts.db.queryForList(
            "SELECT seen_through_id, last_sent_at FROM app.email_alert_default_schedule WHERE"
                + " user_id=? FOR UPDATE",
            user);
    long seenThrough = 0L;
    Object lastSent = null;
    if (!carried.isEmpty()) {
      seenThrough = ((Number) carried.getFirst().get("seen_through_id")).longValue();
      lastSent = carried.getFirst().get("last_sent_at");
    }
    accounts.db.update(
        """
        INSERT INTO app.email_alert_preferences
          (user_id, opted_in_at, next_check_at, seen_through_id, last_sent_at)
        VALUES (?,?,?,?,CAST(? AS timestamptz)) ON CONFLICT (user_id) DO NOTHING
        """,
        user,
        accounts.now(),
        accounts.now(),
        seenThrough,
        lastSent);
    accounts.db.update("DELETE FROM app.email_alert_default_schedule WHERE user_id=?", user);
  }

  private void optOut(long user) {
    accounts.db.update("DELETE FROM app.email_alert_preferences WHERE user_id=?", user);
    accounts.db.update("DELETE FROM app.email_alert_default_schedule WHERE user_id=?", user);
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
