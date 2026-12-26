package tech.naukri247.accounts;

import java.sql.Timestamp;
import java.time.Instant;
import java.time.LocalDate;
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
 * starts or sends by itself. At most 40 mails per IST day and at most once per account across
 * restarts, stops, and failures after reservation.
 */
@Component
final class PrivacyMailCampaign {
  private static final Logger LOG = LoggerFactory.getLogger(PrivacyMailCampaign.class);
  static final int DAILY_LIMIT = 40;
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

  private record Reservation(long userId, UUID attemptId, LocalDate istDay, String email) {}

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
          LocalDate today = Jobs.istDay(now);
          var terms = Consent.PUBLIC_PROFILES_TERMS;
          var privacy = Consent.PUBLIC_PROFILES_PRIVACY;
          var row =
              accounts.db.queryForMap(
                  "SELECT state, started_at, stopped_at, updated_at,"
                      + " CASE WHEN ist_day = ? THEN sent_today ELSE 0 END AS sent_today_actual"
                      + " FROM app.privacy_mail_campaign WHERE singleton",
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
          int sentToday = ((Number) row.get("sent_today_actual")).intValue();
          var out = new LinkedHashMap<String, Object>();
          out.put("enabled", PublicProfiles.enabled(env));
          out.put("state", row.get("state").toString());
          out.put("eligibleCount", eligible);
          out.put("sentTotal", ((Number) totals.get("total")).longValue());
          out.put("acceptedTotal", ((Number) totals.get("accepted")).longValue());
          out.put("failedTotal", ((Number) totals.get("failed")).longValue());
          out.put("reservedTotal", ((Number) totals.get("reserved")).longValue());
          out.put("sentToday", sentToday);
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
    String outcome = "failed";
    try {
      EmailContext.run(
          reserved.userId,
          "privacy_change",
          () ->
              accounts.sender.sendMail(
                  reserved.email, mail, "privacy-change/" + reserved.attemptId));
      outcome = "accepted";
    } catch (RuntimeException ignored) {
      // Keep the delivery row permanently as failed so this account is never mailed twice.
      outcome = "failed";
    }
    final String finalOutcome = outcome;
    accounts.transaction(
        () -> {
          accounts.db.update(
              "UPDATE app.privacy_mail_deliveries SET outcome=? WHERE user_id=? AND attempt_id=?"
                  + " AND outcome='reserved'",
              finalOutcome,
              reserved.userId,
              reserved.attemptId);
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
          LocalDate today = Jobs.istDay(now);
          var campaign =
              accounts.db.queryForMap(
                  "SELECT state, CASE WHEN ist_day = ? THEN sent_today ELSE 0 END AS"
                      + " sent_today_actual FROM app.privacy_mail_campaign WHERE singleton FOR"
                      + " UPDATE",
                  today);
          if (!"running".equals(campaign.get("state").toString())) return null;
          int sentToday = ((Number) campaign.get("sent_today_actual")).intValue();
          if (sentToday >= DAILY_LIMIT) return null;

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
          long userId = ((Number) next.getFirst().get("id")).longValue();
          String email = next.getFirst().get("email").toString();
          UUID attemptId = UUID.randomUUID();
          accounts.db.update(
              """
              INSERT INTO app.privacy_mail_deliveries(user_id, attempt_id, ist_day, reserved_at, outcome)
              VALUES (?,?,?,?,'reserved')
              """,
              userId,
              attemptId,
              today,
              accounts.now());
          accounts.db.update(
              """
              UPDATE app.privacy_mail_campaign
              SET ist_day=?, sent_today=?, updated_at=?
              WHERE singleton
              """,
              today,
              sentToday + 1,
              accounts.now());
          return new Reservation(userId, attemptId, today, email);
        });
  }

  private boolean stillRunning() {
    if (!PublicProfiles.enabled(env)) return false;
    return Boolean.TRUE.equals(
        accounts.db.queryForObject(
            "SELECT state = 'running' FROM app.privacy_mail_campaign WHERE singleton",
            Boolean.class));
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
            accounts.db.update(
                """
                UPDATE app.privacy_mail_campaign
                SET sent_today=GREATEST(0, sent_today-1), updated_at=?
                WHERE singleton AND ist_day=?
                """,
                accounts.now(),
                reserved.istDay);
          }
          return null;
        });
  }

  private static String iso(Object value) {
    if (value == null) return null;
    if (value instanceof Timestamp ts) return ts.toInstant().toString();
    return AdminRows.instant(value).toString();
  }
}
