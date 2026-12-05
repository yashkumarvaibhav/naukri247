package tech.naukri247.accounts;

import java.sql.Timestamp;
import java.time.*;
import java.util.ArrayList;
import java.util.List;
import java.util.UUID;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.stereotype.Component;

@Component
final class AlertPublisher {
  private static final Logger LOG = LoggerFactory.getLogger(AlertPublisher.class);
  private static final ZoneId IST = ZoneId.of("Asia/Kolkata");
  static final int SCAN_LIMIT = 256;
  static final int DIGEST_LIMIT = 20;
  static final int DAILY_ATTEMPTS = 10;
  private static final Duration DISPATCH_LIMIT = Duration.ofSeconds(25);
  private static final Duration MIDNIGHT_BUFFER = Duration.ofSeconds(15);

  private final Accounts accounts;
  private final EmailAlerts alerts;
  private final SearchPreferences searches;
  private final MatchingJobsRead read;
  private final Matching matching;
  private final Settings settings;
  private final AlertEmailSender sender;

  AlertPublisher(
      Accounts accounts,
      EmailAlerts alerts,
      SearchPreferences searches,
      MatchingJobsRead read,
      Matching matching,
      Settings settings,
      AlertEmailSender sender) {
    this.accounts = accounts;
    this.alerts = alerts;
    this.searches = searches;
    this.read = read;
    this.matching = matching;
    this.settings = settings;
    this.sender = sender;
  }

  @Scheduled(fixedRateString = "PT15S", initialDelayString = "PT30S")
  void tick() {
    if (!settings.emailAlertDelivery) return;
    try {
      var claim = claim();
      if (claim != null) dispatch(claim);
    } catch (RuntimeException ignored) {
      // Exceptions can contain SQL parameters or transport details.
      LOG.warn("Email alert worker step failed");
    }
  }

  private record Subscription(long user, UUID consent, OffsetDateTime optedIn, long seen) {}

  record Claim(
      long user, UUID consent, UUID attempt, Instant reservedAt, long after, long through) {}

  private record Scan(long covered, List<MatchingJobsRead.AlertOpening> matches) {}

  /** Persist both the daily send guard and the covered prefix before any provider call. */
  Claim claim() {
    return accounts.transaction(
        () -> {
          if (!Boolean.TRUE.equals(
              accounts.db.queryForObject(
                  "SELECT pg_try_advisory_xact_lock(247, 907)", Boolean.class))) return null;
          Instant now = accounts.clock.instant();
          if (!canSendNow(now) || !budgetAvailable(now)) return null;
          var due =
              accounts.db.query(
                  """
                  SELECT p.user_id,p.consent_id,p.opted_in_at,p.seen_through_id
                  FROM app.email_alert_preferences p JOIN app.users u ON u.id=p.user_id
                  WHERE p.next_check_at <= ?
                    AND NOT EXISTS (
                      SELECT FROM app.email_alert_deliveries d
                      WHERE d.user_id=p.user_id AND d.ist_day=?
                        AND d.outcome IN ('reserved','accepted','uncertain')
                    )
                  ORDER BY p.next_check_at,p.user_id LIMIT 1 FOR UPDATE OF u SKIP LOCKED
                  """,
                  (row, i) ->
                      new Subscription(
                          row.getLong(1), row.getObject(2, UUID.class),
                          row.getObject(3, OffsetDateTime.class), row.getLong(4)),
                  Timestamp.from(now),
                  Jobs.istDay(now));
          if (due.isEmpty()) return null;
          var sub = due.getFirst();
          var profile =
              alerts.eligibleAddress(sub.user) == null
                  ? null
                  : searches.matchingProfile(sub.user, utcDay(now));
          if (profile == null) {
            // Leave the cursor intact while an account is paused.
            schedule(sub.user, sub.seen, nextDay(now));
            return null;
          }

          long through = Math.max(sub.seen, read.alertHighId());
          var scan = scan(sub.user, profile, now, sub.optedIn, sub.seen, through);
          if (scan.matches.isEmpty()) {
            schedule(sub.user, scan.covered, nextDay(now));
            return null;
          }

          // Charge even a cancelled/uncertain reservation. The independent counter survives
          // erasure.
          Instant reservedAt = accounts.clock.instant();
          if (!Jobs.istDay(now).equals(Jobs.istDay(reservedAt))
              || !canSendNow(reservedAt)
              || !charge(reservedAt)) {
            schedule(sub.user, sub.seen, now.plusSeconds(60));
            return null;
          }
          UUID attempt = UUID.randomUUID();
          accounts.db.update(
              """
              INSERT INTO app.email_alert_deliveries (id,user_id,ist_day,reserved_at,outcome)
              VALUES (?,?,?,?,'reserved')
              """,
              attempt,
              sub.user,
              Jobs.istDay(reservedAt),
              Timestamp.from(reservedAt));
          schedule(sub.user, scan.covered, nextDay(reservedAt));
          return new Claim(sub.user, sub.consent, attempt, reservedAt, sub.seen, scan.covered);
        });
  }

  /** Serialize dispatch with changes to identity, consent, profile, searches and visibility. */
  void dispatch(Claim claim) {
    accounts.transaction(
        () -> {
          accounts.db.execute("SET LOCAL lock_timeout='2s'");
          var users =
              accounts.db.queryForList(
                  "SELECT id FROM app.users WHERE id=? FOR UPDATE", Long.class, claim.user);
          Instant now = accounts.clock.instant();
          if (users.isEmpty() || !Jobs.istDay(now).equals(Jobs.istDay(claim.reservedAt)))
            return null;
          String outcome =
              accounts.db.queryForObject(
                  "SELECT outcome FROM app.email_alert_deliveries WHERE id=?",
                  String.class,
                  claim.attempt);
          if (!"reserved".equals(outcome)) return null;
          var optIns =
              accounts.db.query(
                  """
                  SELECT opted_in_at FROM app.email_alert_preferences
                  WHERE user_id=? AND consent_id=? AND seen_through_id=?
                  """,
                  (row, i) -> row.getObject(1, OffsetDateTime.class),
                  claim.user,
                  claim.consent,
                  claim.through);
          if (optIns.isEmpty()) {
            outcome(claim, "cancelled");
            return null;
          }
          if (!fresh(claim, now)) {
            schedule(claim.user, claim.after, now.plusSeconds(60));
            outcome(claim, "cancelled");
            return null;
          }
          String address = alerts.eligibleAddress(claim.user);
          var profile = searches.matchingProfile(claim.user, utcDay(now));
          if (address == null || profile == null) {
            schedule(claim.user, claim.after, nextDay(now));
            outcome(claim, "cancelled");
            return null;
          }
          var scan = scan(claim.user, profile, now, optIns.getFirst(), claim.after, claim.through);
          if (scan.matches.isEmpty()) {
            schedule(claim.user, scan.covered, nextDay(now));
            outcome(claim, "cancelled");
            return null;
          }
          Instant start = accounts.clock.instant();
          if (!fresh(claim, start)) {
            schedule(claim.user, claim.after, start.plusSeconds(60));
            outcome(claim, "cancelled");
            return null;
          }

          var sent = sender.sendDigest(address, text(scan.matches), claim.attempt);
          switch (sent) {
            case ACCEPTED -> {
              outcome(claim, "accepted");
              schedule(claim.user, scan.covered, nextDay(start));
            }
            case REJECTED -> {
              outcome(claim, "rejected");
              schedule(claim.user, claim.after, pauseProvider());
            }
            case UNCERTAIN -> {
              // The provider may have accepted the message. Cover the prefix we tried to send.
              outcome(claim, "uncertain");
              schedule(claim.user, scan.covered, nextDay(start));
              pauseProvider();
            }
          }
          return null;
        });
  }

  private Scan scan(
      long user,
      SearchPreferences.MatchingProfile profile,
      Instant now,
      OffsetDateTime optedIn,
      long after,
      long through) {
    if (after == through) return new Scan(through, List.of());
    var query = searches.effectiveDefault(user, profile, utcDay(now)).search();
    var person = Matching.ProfileSignals.fromDocument(profile.document());
    var prepared = matching.prepare(person, query.asOf());
    var rows =
        read.alertCandidates(
            read.filters(user, query, person), optedIn, after, through, SCAN_LIMIT + 1);
    var matches = new ArrayList<MatchingJobsRead.AlertOpening>();
    int count = Math.min(rows.size(), SCAN_LIMIT);
    for (int i = 0; i < count; i++) {
      var row = rows.get(i);
      var score = matching.scorePrepared(prepared, query, row.opening());
      if ("Strong match".equals(score.band())
          && (query.minimumMatchPercent() == null
              || score.score() >= query.minimumMatchPercent())) {
        matches.add(row);
        if (matches.size() == DIGEST_LIMIT) return new Scan(row.opening().id(), matches);
      }
    }
    return new Scan(
        rows.size() > SCAN_LIMIT ? rows.get(count - 1).opening().id() : through, matches);
  }

  private void schedule(long user, long through, Instant next) {
    accounts.db.update(
        "UPDATE app.email_alert_preferences SET seen_through_id=?,next_check_at=? WHERE user_id=?",
        through,
        Timestamp.from(next),
        user);
  }

  private void outcome(Claim claim, String value) {
    accounts.db.update(
        "UPDATE app.email_alert_deliveries SET outcome=? WHERE id=?", value, claim.attempt);
  }

  private boolean charge(Instant now) {
    LocalDate utc = utcDay(now);
    return accounts.db.update(
            """
            UPDATE app.email_alert_budget
            SET attempts=CASE WHEN utc_day=? THEN attempts+1 ELSE 1 END,
                utc_day=?,next_attempt_at=?
            WHERE next_attempt_at<=? AND (utc_day<? OR (utc_day=? AND attempts<?))
            """,
            utc,
            utc,
            Timestamp.from(now.plusSeconds(60)),
            Timestamp.from(now),
            utc,
            utc,
            DAILY_ATTEMPTS)
        == 1;
  }

  private boolean budgetAvailable(Instant now) {
    LocalDate utc = utcDay(now);
    return Boolean.TRUE.equals(
        accounts.db.queryForObject(
            """
            SELECT next_attempt_at<=? AND (utc_day<? OR (utc_day=? AND attempts<?))
            FROM app.email_alert_budget
            """,
            Boolean.class,
            Timestamp.from(now),
            utc,
            utc,
            DAILY_ATTEMPTS));
  }

  private Instant pauseProvider() {
    Instant next = accounts.clock.instant().plus(Duration.ofHours(1));
    accounts.db.update(
        "UPDATE app.email_alert_budget SET next_attempt_at=GREATEST(next_attempt_at,?)",
        Timestamp.from(next));
    return next;
  }

  private static boolean fresh(Claim claim, Instant now) {
    return !now.isBefore(claim.reservedAt)
        && now.isBefore(claim.reservedAt.plus(DISPATCH_LIMIT))
        && Jobs.istDay(now).equals(Jobs.istDay(claim.reservedAt))
        && utcDay(now).equals(utcDay(claim.reservedAt))
        && canSendNow(now);
  }

  private static boolean canSendNow(Instant now) {
    var endUtc = utcDay(now).plusDays(1).atStartOfDay(ZoneOffset.UTC).toInstant();
    return now.plus(MIDNIGHT_BUFFER).isBefore(nextDay(now))
        && now.plus(MIDNIGHT_BUFFER).isBefore(endUtc);
  }

  private static Instant nextDay(Instant now) {
    return Jobs.istDay(now).plusDays(1).atStartOfDay(IST).toInstant();
  }

  private static LocalDate utcDay(Instant now) {
    return LocalDate.ofInstant(now, ZoneOffset.UTC);
  }

  private String text(List<MatchingJobsRead.AlertOpening> matches) {
    var text = new StringBuilder("New Strong matches from your default search\n\n");
    for (var row : matches) {
      text.append(singleLine(row.title()))
          .append(" at ")
          .append(singleLine(row.company()))
          .append('\n')
          .append(settings.origin)
          .append("/jobs/")
          .append(row.opening().id())
          .append("\n\n");
    }
    return text.append("Manage or turn off Email alerts in Account settings\n")
        .append(settings.origin)
        .append("/accounts?next=%2Faccounts\n")
        .toString();
  }

  private static String singleLine(String publicText) {
    return publicText.replaceAll("[\\p{C}\\p{Z}]+", " ").strip();
  }
}
