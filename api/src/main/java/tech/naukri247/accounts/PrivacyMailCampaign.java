package tech.naukri247.accounts;

import java.sql.Timestamp;
import java.time.Duration;
import java.time.Instant;
import java.time.LocalDate;
import java.time.ZoneOffset;
import java.util.LinkedHashMap;
import java.util.Map;
import java.util.UUID;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.core.env.Environment;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.stereotype.Component;
import org.springframework.transaction.support.TransactionSynchronizationManager;

/**
 * Owner-triggered, resumable privacy-notice mail campaign for existing pending accounts. Never
 * starts or sends by itself. At most 40 privacy mails per UTC day inside the shared 70/UTC day
 * limit with job alerts (app.email_alert_budget), and at most once per account across restarts,
 * stops, and unclear provider outcomes.
 */
@Component
final class PrivacyMailCampaign {
  private static final Logger LOG = LoggerFactory.getLogger(PrivacyMailCampaign.class);
  static final int DAILY_LIMIT = 40;
  private static final Duration REJECT_PAUSE = Duration.ofHours(1);
  private static final int ADVISORY_LOCK_ID = 908;

  private final Accounts accounts;
  private final Settings settings;
  private final Environment env;
  private final BrandedMails mails;

  PrivacyMailCampaign(Accounts accounts, Settings settings, Environment env) {
    this.accounts = accounts;
    this.settings = settings;
    this.env = env;
    this.mails = new BrandedMails(settings.origin);
  }

  private record Reservation(long userId, UUID attemptId, LocalDate utcDay, String email) {}

  @Scheduled(fixedRateString = "PT15S", initialDelayString = "PT30S")
  void tick() {
    if (!PublicProfiles.enabled(env)) return;
    try {
      sendOne();
    } catch (RuntimeException ignored) {
      // Never log recipient addresses or provider payloads.
      LOG.warn("Privacy mail campaign step failed");
    }
  }

  Map<String, Object> status() {
    return accounts.transaction(
        () -> {
          Instant now = accounts.clock.instant();
          Timestamp ts = Timestamp.from(now);
          LocalDate today = utcDay(now);
          var terms = Consent.PUBLIC_PROFILES_TERMS;
          var privacy = Consent.PUBLIC_PROFILES_PRIVACY;
          var row =
              accounts.db.queryForMap(
                  "SELECT state, started_at, stopped_at, updated_at"
                      + " FROM app.privacy_mail_campaign WHERE singleton");
          int sentToday =
              accounts.db.queryForObject(
                  "SELECT CASE WHEN utc_day = ? THEN privacy_attempts ELSE 0 END"
                      + " FROM app.email_alert_budget WHERE singleton",
                  Integer.class,
                  today);
          long eligible =
              accounts.db.queryForObject(
                  """
                  SELECT count(*)
                  FROM app.users u
                  WHERE u.status = 'active'
                    AND u.email_verified_at IS NOT NULL
                    AND u.username IS NOT NULL
                    AND nullif(u.email, '') IS NOT NULL
                    AND NOT EXISTS (SELECT 1 FROM app.usage_intake_canary c WHERE c.user_id = u.id)
                    AND NOT EXISTS (
                      SELECT 1 FROM jobs.admin_suspensions s
                      WHERE s.account_id = u.id AND s.restored_at IS NULL
                        AND (s."until" IS NULL OR s."until" > ?)
                    )
                    AND NOT EXISTS (
                      SELECT 1 FROM app.account_consent ac
                      WHERE ac.user_id = u.id AND ac.terms_version >= ? AND ac.privacy_version >= ?
                    )
                    AND NOT EXISTS (
                      SELECT 1 FROM app.account_privacy_consent apc
                      WHERE apc.user_id = u.id AND apc.terms_version >= ? AND apc.privacy_version >= ?
                    )
                    AND NOT EXISTS (
                      SELECT 1 FROM app.privacy_mail_deliveries d WHERE d.user_id = u.id
                    )
                  """,
                  Long.class,
                  ts,
                  terms,
                  privacy,
                  terms,
                  privacy);
          var totals =
              accounts.db.queryForMap(
                  """
                  SELECT
                    count(*) AS total,
                    count(*) FILTER (WHERE outcome = 'accepted') AS accepted,
                    count(*) FILTER (WHERE outcome = 'failed') AS failed,
                    count(*) FILTER (WHERE outcome = 'reserved') AS reserved
                  FROM app.privacy_mail_deliveries
                  """);
          int sentTodayValue = sentToday;
          var out = new LinkedHashMap<String, Object>();
          out.put("enabled", PublicProfiles.enabled(env));
          out.put("state", row.get("state").toString());
          out.put("eligibleCount", eligible);
          out.put("sentTotal", ((Number) totals.get("total")).longValue());
          out.put("acceptedTotal", ((Number) totals.get("accepted")).longValue());
          out.put("failedTotal", ((Number) totals.get("failed")).longValue());
          out.put("reservedTotal", ((Number) totals.get("reserved")).longValue());
          out.put("sentToday", sentTodayValue);
          out.put("dailyLimit", DAILY_LIMIT);
          out.put("startedAt", iso(row.get("started_at")));
          out.put("stoppedAt", iso(row.get("stopped_at")));
          out.put("updatedAt", iso(row.get("updated_at")));
          return out;
        });
  }

  Map<String, Object> start() {
    if (!PublicProfiles.enabled(env)) throw new ApiError(409, "public_profiles_off");
    return accounts.transaction(
        () -> {
          var row =
              accounts.db.queryForMap(
                  "SELECT state FROM app.privacy_mail_campaign WHERE singleton FOR UPDATE");
          String state = row.get("state").toString();
          if ("running".equals(state)) throw new ApiError(409, "already_running");
          if ("stopped".equals(state)) throw new ApiError(409, "invalid_state");
          var now = accounts.now();
          accounts.db.update(
              """
              UPDATE app.privacy_mail_campaign
              SET state='running', started_at=COALESCE(started_at, ?), stopped_at=NULL,
                  updated_at=?, privacy_version=?, terms_version=?
              WHERE singleton
              """,
              now,
              now,
              Consent.PUBLIC_PROFILES_PRIVACY,
              Consent.PUBLIC_PROFILES_TERMS);
          return status();
        });
  }

  Map<String, Object> stop() {
    return accounts.transaction(
        () -> {
          var row =
              accounts.db.queryForMap(
                  "SELECT state FROM app.privacy_mail_campaign WHERE singleton FOR UPDATE");
          if (!"running".equals(row.get("state").toString()))
            throw new ApiError(409, "invalid_state");
          var now = accounts.now();
          accounts.db.update(
              "UPDATE app.privacy_mail_campaign SET state='stopped', stopped_at=?, updated_at=?"
                  + " WHERE singleton",
              now,
              now);
          return status();
        });
  }

  Map<String, Object> resume() {
    if (!PublicProfiles.enabled(env)) throw new ApiError(409, "public_profiles_off");
    return accounts.transaction(
        () -> {
          var row =
              accounts.db.queryForMap(
                  "SELECT state FROM app.privacy_mail_campaign WHERE singleton FOR UPDATE");
          if (!"stopped".equals(row.get("state").toString()))
            throw new ApiError(409, "invalid_state");
          var now = accounts.now();
          accounts.db.update(
              "UPDATE app.privacy_mail_campaign SET state='running', stopped_at=NULL, updated_at=?"
                  + " WHERE singleton",
              now);
          return status();
        });
  }

  boolean sendOne() {
    if (TransactionSynchronizationManager.isActualTransactionActive())
      throw new IllegalStateException("Privacy mail send requires no surrounding transaction");
    if (!PublicProfiles.enabled(env)) return false;
    var reserved = reserve();
    if (reserved == null) return false;
    if (!stillRunning()) {
      releaseBeforeSend(reserved);
      return false;
    }
    Mail mail = mails.privacyChange();
    var outcome = new AlertEmailSender.Outcome[] {AlertEmailSender.Outcome.UNCERTAIN};
    try {
      // jobs.email_delivery_events only permits verification, sign_in_code, digest, staff_invite,
      // and other; use 'other' so privacy mail is never misclassified as prior digest history.
      EmailContext.run(
          reserved.userId,
          "other",
          () ->
              outcome[0] =
                  accounts.sender.sendMailWithOutcome(
                      reserved.email, mail, "privacy-change/" + reserved.attemptId));
    } catch (RuntimeException ignored) {
      // Treat unexpected errors after entering the send path as uncertain (never send twice).
      outcome[0] = AlertEmailSender.Outcome.UNCERTAIN;
    }
    AlertEmailSender.Outcome finalOutcome =
        outcome[0] == null ? AlertEmailSender.Outcome.UNCERTAIN : outcome[0];
    accounts.transaction(
        () -> {
          if (finalOutcome == AlertEmailSender.Outcome.REJECTED) {
            // Provider clearly refused: nobody got a mail, keep the person for later and pause 1h.
            int removed =
                accounts.db.update(
                    "DELETE FROM app.privacy_mail_deliveries"
                        + " WHERE user_id=? AND attempt_id=? AND outcome='reserved'",
                    reserved.userId,
                    reserved.attemptId);
            if (removed == 1) refundBudget(reserved.utcDay);
            var until = accounts.after(REJECT_PAUSE);
            accounts.db.update(
                "UPDATE app.privacy_mail_campaign"
                    + " SET paused_until=GREATEST(paused_until, ?), updated_at=?"
                    + " WHERE singleton",
                until,
                accounts.now());
            accounts.db.update(
                "UPDATE app.email_alert_budget"
                    + " SET next_attempt_at=GREATEST(next_attempt_at, ?)"
                    + " WHERE singleton",
                until);
          } else {
            String stored =
                finalOutcome == AlertEmailSender.Outcome.ACCEPTED ? "accepted" : "failed";
            accounts.db.update(
                "UPDATE app.privacy_mail_deliveries SET outcome=?"
                    + " WHERE user_id=? AND attempt_id=? AND outcome='reserved'",
                stored,
                reserved.userId,
                reserved.attemptId);
          }
          return null;
        });
    return true;
  }

  private Reservation reserve() {
    return accounts.transaction(
        () -> {
          if (!PublicProfiles.enabled(env)) return null;
          if (!Boolean.TRUE.equals(
              accounts.db.queryForObject(
                  "SELECT pg_try_advisory_xact_lock(247, ?)", Boolean.class, ADVISORY_LOCK_ID)))
            return null;
          Instant now = accounts.clock.instant();
          Timestamp ts = Timestamp.from(now);
          LocalDate today = utcDay(now);
          var campaign =
              accounts.db.queryForMap(
                  "SELECT state, paused_until <= ? AS unpaused"
                      + " FROM app.privacy_mail_campaign WHERE singleton FOR UPDATE",
                  ts);
          if (!"running".equals(campaign.get("state").toString())) return null;
          if (!Boolean.TRUE.equals(campaign.get("unpaused"))) return null;
          if (!budgetAvailable(today)) return null;

          var terms = Consent.PUBLIC_PROFILES_TERMS;
          var privacy = Consent.PUBLIC_PROFILES_PRIVACY;
          var next =
              accounts.db.queryForList(
                  """
                  SELECT u.id, u.email
                  FROM app.users u
                  WHERE u.status = 'active'
                    AND u.email_verified_at IS NOT NULL
                    AND u.username IS NOT NULL
                    AND nullif(u.email, '') IS NOT NULL
                    AND NOT EXISTS (SELECT 1 FROM app.usage_intake_canary c WHERE c.user_id = u.id)
                    AND NOT EXISTS (
                      SELECT 1 FROM jobs.admin_suspensions s
                      WHERE s.account_id = u.id AND s.restored_at IS NULL
                        AND (s."until" IS NULL OR s."until" > ?)
                    )
                    AND NOT EXISTS (
                      SELECT 1 FROM app.account_consent ac
                      WHERE ac.user_id = u.id AND ac.terms_version >= ? AND ac.privacy_version >= ?
                    )
                    AND NOT EXISTS (
                      SELECT 1 FROM app.account_privacy_consent apc
                      WHERE apc.user_id = u.id AND apc.terms_version >= ? AND apc.privacy_version >= ?
                    )
                    AND NOT EXISTS (
                      SELECT 1 FROM app.privacy_mail_deliveries d WHERE d.user_id = u.id
                    )
                  ORDER BY u.id
                  LIMIT 1
                  FOR UPDATE OF u SKIP LOCKED
                  """,
                  ts,
                  terms,
                  privacy,
                  terms,
                  privacy);
          if (next.isEmpty()) {
            accounts.db.update(
                "UPDATE app.privacy_mail_campaign SET state='done', updated_at=? WHERE singleton",
                accounts.now());
            return null;
          }
          if (!chargeBudget(today)) return null;
          long userId = ((Number) next.getFirst().get("id")).longValue();
          String email = next.getFirst().get("email").toString();
          UUID attemptId = UUID.randomUUID();
          accounts.db.update(
              """
              INSERT INTO app.privacy_mail_deliveries(user_id, attempt_id, utc_day, reserved_at, outcome)
              VALUES (?,?,?,?,'reserved')
              """,
              userId,
              attemptId,
              today,
              accounts.now());
          accounts.db.update(
              "UPDATE app.privacy_mail_campaign SET updated_at=? WHERE singleton", accounts.now());
          return new Reservation(userId, attemptId, today, email);
        });
  }

  private boolean budgetAvailable(LocalDate utc) {
    return Boolean.TRUE.equals(
        accounts.db.queryForObject(
            """
            SELECT utc_day < ? OR (utc_day = ? AND attempts < ? AND privacy_attempts < ?)
            FROM app.email_alert_budget
            WHERE singleton
            """,
            Boolean.class,
            utc,
            utc,
            AlertPublisher.PUBLIC_PROFILES_DAILY_ATTEMPTS,
            DAILY_LIMIT));
  }

  private boolean chargeBudget(LocalDate utc) {
    return accounts.db.update(
            """
            UPDATE app.email_alert_budget
            SET attempts = CASE WHEN utc_day = ? THEN attempts + 1 ELSE 1 END,
                privacy_attempts = CASE WHEN utc_day = ? THEN privacy_attempts + 1 ELSE 1 END,
                utc_day = ?
            WHERE singleton
              AND (utc_day < ? OR (utc_day = ? AND attempts < ? AND privacy_attempts < ?))
            """,
            utc,
            utc,
            utc,
            utc,
            utc,
            AlertPublisher.PUBLIC_PROFILES_DAILY_ATTEMPTS,
            DAILY_LIMIT)
        == 1;
  }

  private void refundBudget(LocalDate utc) {
    accounts.db.update(
        """
        UPDATE app.email_alert_budget
        SET attempts = CASE WHEN utc_day = ? AND privacy_attempts > 0
                            THEN GREATEST(0, attempts - 1) ELSE attempts END,
            privacy_attempts = CASE WHEN utc_day = ? AND privacy_attempts > 0
                                    THEN privacy_attempts - 1 ELSE privacy_attempts END
        WHERE singleton
        """,
        utc,
        utc);
  }

  private boolean stillRunning() {
    if (!PublicProfiles.enabled(env)) return false;
    return Boolean.TRUE.equals(
        accounts.db.queryForObject(
            "SELECT state = 'running' AND paused_until <= ? FROM app.privacy_mail_campaign"
                + " WHERE singleton",
            Boolean.class,
            accounts.now()));
  }

  private void releaseBeforeSend(Reservation reserved) {
    accounts.transaction(
        () -> {
          int removed =
              accounts.db.update(
                  "DELETE FROM app.privacy_mail_deliveries"
                      + " WHERE user_id=? AND attempt_id=? AND outcome='reserved'",
                  reserved.userId,
                  reserved.attemptId);
          if (removed == 1) {
            refundBudget(reserved.utcDay);
            accounts.db.update(
                "UPDATE app.privacy_mail_campaign SET updated_at=? WHERE singleton",
                accounts.now());
          }
          return null;
        });
  }

  private static LocalDate utcDay(Instant now) {
    return LocalDate.ofInstant(now, ZoneOffset.UTC);
  }

  private static String iso(Object value) {
    if (value == null) return null;
    if (value instanceof Timestamp ts) return ts.toInstant().toString();
    return AdminRows.instant(value).toString();
  }
}
