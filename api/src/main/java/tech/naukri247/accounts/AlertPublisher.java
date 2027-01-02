package tech.naukri247.accounts;

import java.sql.Timestamp;
import java.time.*;
import java.util.ArrayList;
import java.util.Comparator;
import java.util.HashMap;
import java.util.List;
import java.util.UUID;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.core.env.Environment;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.stereotype.Component;
import org.springframework.transaction.support.TransactionSynchronizationManager;
import org.springframework.transaction.support.TransactionTemplate;

@Component
final class AlertPublisher {
  private static final Logger LOG = LoggerFactory.getLogger(AlertPublisher.class);
  private static final ZoneId IST = ZoneId.of("Asia/Kolkata");
  static final int SCAN_LIMIT = 256;
  static final int DIGEST_LIMIT = 20;
  static final int DAILY_ATTEMPTS = 10;
  private static final Duration CLAIM_LEASE = Duration.ofSeconds(25);
  private static final Duration ATTEMPT_SPACING = Duration.ofMinutes(1);
  private static final Duration SEND_START_LIMIT = Duration.ofSeconds(5);
  private static final Duration MIDNIGHT_BUFFER = Duration.ofSeconds(15);

  private final Accounts accounts;
  private final EmailAlerts alerts;
  private final SearchPreferences searches;
  private final MatchingJobsRead read;
  private final Matching matching;
  private final Settings settings;
  private final AlertEmailSender sender;
  private final AdminFlags flags;
  private final Environment environment;
  private final TransactionTemplate handoff;
  private final BrandedMails mails;

  AlertPublisher(
      Accounts accounts,
      EmailAlerts alerts,
      SearchPreferences searches,
      MatchingJobsRead read,
      Matching matching,
      Settings settings,
      AlertEmailSender sender,
      AdminFlags flags,
      Environment environment) {
    this.accounts = accounts;
    this.alerts = alerts;
    this.searches = searches;
    this.read = read;
    this.matching = matching;
    this.settings = settings;
    this.sender = sender;
    this.flags = flags;
    this.environment = environment;
    handoff = new TransactionTemplate(accounts.tx.getTransactionManager());
    handoff.setTimeout(3);
    mails = BrandedMails.of(settings);
  }

  @Scheduled(fixedRateString = "PT15S", initialDelayString = "PT30S")
  void tick() {
    if (!settings.emailAlertDelivery || !flags.digestAllowed()) return;
    try {
      var claim = claim();
      if (claim != null) dispatch(claim);
    } catch (RuntimeException ignored) {
      // Exceptions can contain SQL parameters or transport details.
      LOG.warn("Email alert worker step failed");
    }
  }

  record Claim(long user, UUID consent, UUID id) {}

  private record Window(
      OffsetDateTime optedIn, long seen, Instant leaseUntil, Timestamp judgeUntil) {}

  /**
   * The recipient and content exist only in the worker that committed authorization. The content is
   * the plain body, or the mail while branded mails are on.
   */
  record Attempt(
      Claim claim,
      Instant authorizedAt,
      long after,
      String address,
      String body,
      Mail mail,
      Timestamp judgeUntil) {}

  private record Match(MatchingJobsRead.AlertOpening row, int percent) {}

  private record Scan(long covered, List<Match> matches, boolean pending) {}

  Claim claim() {
    return accounts.transaction(
        () -> {
          if (!flags.digestAllowed()) return null;
          if (!Boolean.TRUE.equals(
              accounts.db.queryForObject(
                  "SELECT pg_try_advisory_xact_lock(247, 907)", Boolean.class))) return null;
          Instant now = accounts.clock.instant();
          if (!canSendNow(now) || !budgetAvailable(now)) return null;
          var due =
              accounts.db.query(
                  """
                  SELECT p.user_id,p.consent_id
                  FROM app.email_alert_preferences p JOIN app.users u ON u.id=p.user_id
                  WHERE p.next_check_at <= ? AND (p.claim_until IS NULL OR p.claim_until <= ?)
                    AND p.user_id <> ?
                    AND NOT EXISTS (
                      SELECT FROM app.email_alert_deliveries d
                      WHERE d.user_id=p.user_id AND d.ist_day=?
                        AND d.outcome IN ('reserved','accepted','uncertain')
                    )
                  ORDER BY p.next_check_at,p.user_id LIMIT 1 FOR UPDATE OF u SKIP LOCKED
                  """,
                  (row, i) ->
                      new Claim(row.getLong(1), row.getObject(2, UUID.class), UUID.randomUUID()),
                  Timestamp.from(now),
                  Timestamp.from(now),
                  accounts.excludedOwner(),
                  Jobs.istDay(now));
          if (due.isEmpty()) return null;
          var claim = due.getFirst();
          int leased =
              accounts.db.update(
                  """
                  UPDATE app.email_alert_preferences SET claim_id=?,claim_until=?
                  WHERE user_id=? AND consent_id=? AND next_check_at<=?
                    AND (claim_until IS NULL OR claim_until<=?)
                  """,
                  claim.id,
                  Timestamp.from(earlier(now.plus(CLAIM_LEASE), dayBoundary(now))),
                  claim.user,
                  claim.consent,
                  Timestamp.from(now),
                  Timestamp.from(now));
          return leased == 1 ? claim : null;
        });
  }

  /**
   * Authorize the request under the same owner lock used by consent and authenticated writes. Only
   * the worker receiving the committed result may call the provider.
   */
  Attempt authorize(Claim claim) {
    return handoff.execute(
        ignored -> {
          if (accounts
              .db
              .queryForList(
                  "SELECT id FROM app.users WHERE id=? FOR UPDATE SKIP LOCKED",
                  Long.class,
                  claim.user)
              .isEmpty()) return null;
          if (OwnerId.matches(environment.getProperty(OwnerId.PROPERTY), claim.user)) {
            accounts.db.update(
                """
                UPDATE app.email_alert_preferences
                SET claim_id=NULL, claim_until=NULL
                WHERE user_id=? AND claim_id=?
                """,
                claim.user,
                claim.id);
            return null;
          }
          Instant now = accounts.clock.instant();
          if (!canSendNow(now)) return null;
          var windows =
              accounts.db.query(
                  """
                  SELECT opted_in_at,seen_through_id,claim_until,judge_until FROM app.email_alert_preferences
                  WHERE user_id=? AND consent_id=? AND claim_id=? AND claim_until>?
                  """,
                  (row, i) ->
                      new Window(
                          row.getObject(1, OffsetDateTime.class),
                          row.getLong(2),
                          row.getObject(3, OffsetDateTime.class).toInstant(),
                          row.getTimestamp(4)),
                  claim.user,
                  claim.consent,
                  claim.id,
                  Timestamp.from(now));
          if (windows.isEmpty()) return null;
          var window = windows.getFirst();
          String address = alerts.eligibleAddress(claim.user);
          var profile = address == null ? null : searches.matchingProfile(claim.user, utcDay(now));
          if (profile == null) {
            schedule(claim.user, window.seen, nextDay(now), null);
            return null;
          }

          long through = Math.max(window.seen, read.alertHighId());
          var scan = scan(claim.user, profile, now, window.optedIn, window.seen, through);
          Instant start = accounts.clock.instant();
          if (!start.isBefore(window.leaseUntil) || !canSendNow(start)) return null;
          if (scan.pending && window.judgeUntil == null && read.judge.recent(start)) {
            var deadline = Timestamp.from(start.plus(Duration.ofHours(2)));
            accounts.db.update(
                """
                UPDATE app.email_alert_preferences SET judge_until=?,next_check_at=?,
                    claim_id=NULL,claim_until=NULL WHERE user_id=?
                """,
                deadline,
                deadline,
                claim.user);
            return null;
          }
          if (scan.matches.isEmpty()) {
            schedule(claim.user, scan.covered, nextDay(start), null);
            return null;
          }

          String body = mails == null ? text(scan.matches) : null;
          Mail mail = mails == null ? null : mail(scan.matches, claim.user);
          if (!charge(start)) {
            accounts.db.update(
                """
                UPDATE app.email_alert_preferences SET next_check_at=?, claim_id=NULL,claim_until=NULL
                WHERE user_id=?
                """,
                Timestamp.from(start.plus(ATTEMPT_SPACING)),
                claim.user);
            return null;
          }
          accounts.db.update(
              """
              INSERT INTO app.email_alert_deliveries (id,user_id,ist_day,reserved_at,outcome)
              VALUES (?,?,?,?,'reserved')
              """,
              claim.id,
              claim.user,
              Jobs.istDay(start),
              Timestamp.from(start));
          // Allow the original attempt to settle before the next day's scan near midnight.
          Instant next = nextDay(start);
          if (next.isBefore(start.plus(ATTEMPT_SPACING))) next = start.plus(ATTEMPT_SPACING);
          schedule(claim.user, scan.covered, next, claim.id);
          return new Attempt(claim, start, window.seen, address, body, mail, window.judgeUntil);
        });
  }

  void dispatch(Claim claim) {
    if (TransactionSynchronizationManager.isActualTransactionActive())
      throw new IllegalStateException("Alert dispatch requires no surrounding transaction");
    var attempt = authorize(claim);
    if (attempt == null) return;
    if (!flags.digestAllowed()) {
      finish(attempt, "cancelled");
      return;
    }

    // The commit has released the owner lock and connection. Opt-out cannot revoke this attempt.
    Instant now = accounts.clock.instant();
    if (now.isBefore(attempt.authorizedAt)
        || !now.isBefore(attempt.authorizedAt.plus(SEND_START_LIMIT))
        || !now.isBefore(dayBoundary(attempt.authorizedAt))
        || !canSendNow(now)) {
      finish(attempt, "cancelled");
      return;
    }
    var result = new AlertEmailSender.Outcome[1];
    EmailContext.run(
        claim.user(),
        "digest",
        () ->
            result[0] =
                attempt.mail == null
                    ? sender.sendDigest(attempt.address, attempt.body, claim.id)
                    : sender.sendDigest(attempt.address, attempt.mail, claim.id));
    finish(
        attempt,
        switch (result[0]) {
          case ACCEPTED -> "accepted";
          case REJECTED -> "rejected";
          case UNCERTAIN -> "uncertain";
        });
  }

  private void finish(Attempt attempt, String outcome) {
    accounts.transaction(
        () -> {
          var claim = attempt.claim;
          var users =
              accounts.db.queryForList(
                  "SELECT id FROM app.users WHERE id=? FOR UPDATE", Long.class, claim.user);
          if (outcome.equals("rejected") || outcome.equals("uncertain")) pauseProvider();
          if (users.isEmpty()
              || accounts.db.update(
                      "UPDATE app.email_alert_deliveries SET outcome=? WHERE id=? AND"
                          + " outcome='reserved'",
                      outcome,
                      claim.id)
                  != 1) return null;
          if (outcome.equals("rejected") || outcome.equals("cancelled")) {
            // Fence late results against a newer consent or a checkpoint established by later work.
            accounts.db.update(
                """
                UPDATE app.email_alert_preferences
                SET seen_through_id=?,next_check_at=?,checkpoint_attempt_id=NULL,judge_until=?,
                    claim_id=NULL,claim_until=NULL
                WHERE user_id=? AND consent_id=? AND checkpoint_attempt_id=?
                """,
                attempt.after,
                accounts.after(outcome.equals("rejected") ? Duration.ofHours(1) : ATTEMPT_SPACING),
                attempt.judgeUntil,
                claim.user,
                claim.consent,
                claim.id);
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
    if (after == through) return new Scan(through, List.of(), false);
    var query = searches.effectiveDefault(user, profile, utcDay(now)).search();
    var person = Matching.ProfileSignals.fromDocument(profile.document());
    var prepared = matching.prepare(person, query.asOf());
    // Memory only. The delivery transaction does not wait for the vectors.
    var points = read.points(prepared, query);
    var rows =
        read.alertCandidates(
            read.filters(user, query, person, points != null && points.combined()),
            optedIn,
            after,
            through,
            SCAN_LIMIT + 1,
            points != null);
    var judge = read.judge.load(user, points != null && points.combined(), prepared, query);
    var needs = new ArrayList<MatchJudge.Need>();
    var strong = new ArrayList<Match>();
    var strongPositions = new HashMap<Long, Integer>();
    var good = new ArrayList<Match>();
    var goodPositions = new HashMap<Long, Integer>();
    var groups = accounts.openings.ranked(accounts.db, user);
    int count = Math.min(rows.size(), SCAN_LIMIT);
    long covered = rows.size() > SCAN_LIMIT ? rows.get(count - 1).opening().id() : through;
    for (int i = 0; i < count; i++) {
      var row = rows.get(i);
      var score =
          matching.scorePrepared(
              prepared,
              query,
              row.opening(),
              JobVectors.Signal.of(points, row.opening().id(), row.text()));
      if (query.minimumMatchPercent() != null && score.score() < query.minimumMatchPercent())
        continue;
      long id = row.opening().id();
      if ("Strong match".equals(score.band())) {
        if (judge.moved(id, row.text(), Matching.bandRank(score.band()))) continue;
        if (judge.missing(id, row.text()))
          needs.add(new MatchJudge.Need(new MatchJudge.Job(id, row.text()), score.score()));
        var position = strongPositions.putIfAbsent(groups.family(id), strong.size());
        if (position != null) {
          if (groups.rank(id) < groups.rank(strong.get(position).row().opening().id()))
            strong.set(position, new Match(row, score.score()));
          continue;
        }
        strong.add(new Match(row, score.score()));
        if (strong.size() == DIGEST_LIMIT) {
          covered = id;
          break;
        }
      } else if ("Good match".equals(score.band())) {
        long family = groups.family(id);
        if (strongPositions.containsKey(family)) continue;
        var position = goodPositions.putIfAbsent(family, good.size());
        if (position != null) {
          if (groups.rank(id) < groups.rank(good.get(position).row().opening().id()))
            good.set(position, new Match(row, score.score()));
          continue;
        }
        good.add(new Match(row, score.score()));
      }
    }
    var matches = new ArrayList<Match>(strong);
    int left = DIGEST_LIMIT - strong.size();
    if (left > 0 && !good.isEmpty()) {
      good.stream()
          .filter(match -> !strongPositions.containsKey(groups.family(match.row().opening().id())))
          .sorted(Comparator.comparingInt(Match::percent).reversed())
          .limit(left)
          .forEach(matches::add);
    }
    read.judge.submit(user, profile.source(), judge, needs, null);
    return new Scan(covered, matches, !needs.isEmpty());
  }

  private void schedule(long user, long through, Instant next, UUID attempt) {
    accounts.db.update(
        """
        UPDATE app.email_alert_preferences SET seen_through_id=?,next_check_at=?,checkpoint_attempt_id=?,judge_until=NULL,
            claim_id=NULL,claim_until=NULL WHERE user_id=?
        """,
        through,
        Timestamp.from(next),
        attempt,
        user);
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
            Timestamp.from(now.plus(ATTEMPT_SPACING)),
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

  private void pauseProvider() {
    accounts.db.update(
        "UPDATE app.email_alert_budget SET next_attempt_at=GREATEST(next_attempt_at,?)",
        accounts.after(Duration.ofHours(1)));
  }

  private static Instant earlier(Instant a, Instant b) {
    return a.isBefore(b) ? a : b;
  }

  private static boolean canSendNow(Instant now) {
    return now.plus(MIDNIGHT_BUFFER).isBefore(dayBoundary(now));
  }

  private static Instant dayBoundary(Instant now) {
    return earlier(nextDay(now), utcDay(now).plusDays(1).atStartOfDay(ZoneOffset.UTC).toInstant());
  }

  private static Instant nextDay(Instant now) {
    return Jobs.istDay(now).plusDays(1).atStartOfDay(IST).toInstant();
  }

  private static LocalDate utcDay(Instant now) {
    return LocalDate.ofInstant(now, ZoneOffset.UTC);
  }

  /** The same matches as the plain digest, best first, with the facts the site shows on a card. */
  private Mail mail(List<Match> matches, long user) {
    return mails.jobAlert(
        matches.stream()
            .sorted(Comparator.comparingInt(Match::percent).reversed())
            .map(
                match -> {
                  var job = match.row.opening();
                  return new BrandedMails.Match(
                      job.id(),
                      match.row.title(),
                      match.row.company(),
                      job.locations(),
                      job.experienceMin(),
                      job.experienceMax(),
                      match.percent,
                      job.fresherTier());
                })
            .toList(),
        alerts.offAddress(user));
  }

  private String text(List<Match> matches) {
    var text = new StringBuilder("New Strong or Good matches from your default search\n\n");
    for (var match : matches) {
      var row = match.row;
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
