package tech.naukri247.accounts;

import java.sql.Date;
import java.time.Instant;
import java.time.LocalDate;
import java.time.OffsetDateTime;
import java.time.ZoneId;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import org.springframework.core.env.Environment;
import org.springframework.dao.DataAccessException;
import org.springframework.stereotype.Service;
import org.springframework.transaction.TransactionDefinition;
import org.springframework.transaction.support.TransactionTemplate;

/**
 * Aggregate owner dashboard (AD-1). Counts are current account rows and the published catalog only.
 *
 * <p>Windows are inclusive IST calendar dates. Seven days is today and the previous six dates.
 * Thirty days is today and the previous twenty-nine dates. A timestamp uses its {@code
 * Asia/Kolkata} date. New verified accounts use {@code email_verified_at}. Sign-in activity is the
 * number of current accounts whose {@code last_login_at} falls in the window. It is the latest
 * recorded sign-in, not a session count. Pending sign-up rows are not accounts. Locked and deleting
 * rows stay until deletion removes the user row. Deletion removes that account from the current
 * total, every signup day and sign-in activity. There is no tombstone in these aggregates. Reading
 * the dashboard extends the session's last-seen time and does not change {@code last_login_at}.
 *
 * <p>The verified total, both sign-in windows and the 30 signup days are one repeatable-read
 * snapshot. A deletion that commits while that snapshot is open stays in every account figure or in
 * none of them. Catalog reads stay outside that snapshot, so a failed job read does not discard the
 * account figures or the other catalog fields.
 *
 * <p>Published job counts and catalog freshness use the same relations as {@code GET /api/stats}.
 * Tracked companies and boards by hiring system use {@code jobs.published_coverage_boards}, the
 * same relation as {@code GET /api/coverage}. The board total is the sum of those board counts.
 */
@Service
class AdminOverview {
  static final ZoneId IST = ZoneId.of("Asia/Kolkata");

  private static final String SIGNUPS =
      """
      SELECT day::date AS day, count(u.id) AS signups
      FROM generate_series(?::date, ?::date, interval '1 day') AS day
      LEFT JOIN app.users AS u
        ON (timezone('Asia/Kolkata', u.email_verified_at))::date = day::date
       AND NOT EXISTS (SELECT 1 FROM app.usage_intake_canary c WHERE c.user_id = u.id)
       AND u.id <> ?
      GROUP BY day
      ORDER BY day
      """;

  private static final String SIGN_INS =
      """
      SELECT count(*) FILTER (
               WHERE (timezone('Asia/Kolkata', u.last_login_at))::date BETWEEN ?::date AND ?::date
             ),
             count(*) FILTER (
               WHERE (timezone('Asia/Kolkata', u.last_login_at))::date BETWEEN ?::date AND ?::date
             ),
             count(*)
      FROM app.users AS u
      WHERE NOT EXISTS (SELECT 1 FROM app.usage_intake_canary c WHERE c.user_id = u.id)
      """;

  private static final String BOARDS =
      """
      SELECT domain, platform, boards
      FROM jobs.published_coverage_boards
      """;

  /**
   * Test seam. A committed delete here sits between the signup read and the sign-in read, inside
   * the one snapshot. Production leaves it null.
   */
  static volatile Runnable betweenAccountReads;

  private final Accounts accounts;
  private final Environment environment;
  private final UsageActivity usage;

  AdminOverview(Accounts accounts, Environment environment, UsageActivity usage) {
    this.accounts = accounts;
    this.environment = environment;
    this.usage = usage;
  }

  Map<String, Object> overview(String token, boolean query, boolean usageShape) {
    // Authorize in its own transaction. A later catalog read can fail without aborting the others.
    Instant now =
        accounts.transaction(
            () -> {
              var session = accounts.session(token, true);
              if (!OwnerId.matches(environment.getProperty(OwnerId.PROPERTY), session.user().id()))
                throw new ApiError(403, "forbidden");
              // A query cannot grant access. Reject it only after the session is the owner.
              if (query) throw new ApiError(400, "invalid_request");
              return accounts.clock.instant();
            });
    return body(now, usageShape);
  }

  private Map<String, Object> body(Instant now, boolean usageShape) {
    LocalDate today = LocalDate.ofInstant(now, IST);
    LocalDate start30 = today.minusDays(29);
    LocalDate start7 = today.minusDays(6);
    var accountsBody = accountSnapshot(today, start30, start7);
    var body = new LinkedHashMap<String, Object>();
    body.put("generatedAt", now.toString());
    body.put("timezone", "Asia/Kolkata");
    body.put(
        "windows",
        Map.of(
            "days7",
            Map.of("start", start7.toString(), "end", today.toString()),
            "days30",
            Map.of("start", start30.toString(), "end", today.toString())));
    body.put("accounts", accountsBody);
    body.put("catalog", catalog());
    // The previous Worker rejects an unknown key. Include the section only when this Worker asks.
    if (usageShape) body.put("usageActivity", UsageActivity.orNull(usage, now));
    return body;
  }

  /** Signup days, sign-in activity and the verified total, from one repeatable-read snapshot. */
  private Map<String, Object> accountSnapshot(
      LocalDate today, LocalDate start30, LocalDate start7) {
    var manager = accounts.tx.getTransactionManager();
    if (manager == null) throw new ApiError(503, "admin_unavailable");
    var snapshot = new TransactionTemplate(manager);
    snapshot.setIsolationLevel(TransactionDefinition.ISOLATION_REPEATABLE_READ);
    snapshot.setReadOnly(true);
    var accountsBody =
        snapshot.execute(
            status -> {
              long owner = accounts.excludedOwner();
              var days =
                  accounts.db.query(
                      SIGNUPS,
                      (rs, n) -> Map.entry(rs.getObject(1, LocalDate.class), rs.getLong(2)),
                      Date.valueOf(start30),
                      Date.valueOf(today),
                      owner);
              if (days.size() != 30) throw new ApiError(503, "admin_unavailable");
              long new30 = 0;
              long new7 = 0;
              var signups = new ArrayList<Map<String, Object>>();
              for (int i = 0; i < days.size(); i++) {
                var day = days.get(i);
                if (day.getKey() == null || !day.getKey().equals(start30.plusDays(i)))
                  throw new ApiError(503, "admin_unavailable");
                long count = day.getValue();
                new30 += count;
                if (i >= 23) new7 += count;
                var row = new LinkedHashMap<String, Object>();
                row.put("date", day.getKey().toString());
                row.put("count", count);
                signups.add(row);
              }
              var pause = betweenAccountReads;
              if (pause != null) pause.run();
              var activity =
                  accounts.db.queryForObject(
                      SIGN_INS,
                      (rs, n) -> new long[] {rs.getLong(1), rs.getLong(2), rs.getLong(3)},
                      Date.valueOf(start7),
                      Date.valueOf(today),
                      Date.valueOf(start30),
                      Date.valueOf(today));
              if (activity == null) throw new ApiError(503, "admin_unavailable");
              String alertsSql =
                  PublicProfiles.enabled(environment)
                      ? """
                        SELECT count(*) FROM (
                          SELECT a.user_id FROM app.email_alert_preferences a
                          WHERE NOT EXISTS (
                            SELECT 1 FROM app.email_alert_choices ch
                            WHERE ch.user_id = a.user_id AND ch.choice = 'off')
                          UNION
                          SELECT d.user_id FROM app.email_alert_default_schedule d
                          WHERE NOT EXISTS (
                            SELECT 1 FROM app.email_alert_choices ch
                            WHERE ch.user_id = d.user_id AND ch.choice IN ('off', 'on'))
                        ) al
                        WHERE al.user_id <> ?
                          AND NOT EXISTS (
                            SELECT 1 FROM app.usage_intake_canary c WHERE c.user_id = al.user_id)
                        """
                      : """
                        SELECT count(*) FROM app.email_alert_preferences a
                        WHERE a.user_id <> ?
                          AND NOT EXISTS (
                            SELECT 1 FROM app.usage_intake_canary c WHERE c.user_id = a.user_id)
                        """;
              var seeker =
                  accounts.db.queryForObject(
                      "SELECT"
                          + " (SELECT count(*) FROM app.profiles p"
                          + "   WHERE p.user_id <> ?"
                          + "     AND NOT EXISTS ("
                          + "       SELECT 1 FROM app.usage_intake_canary c"
                          + "       WHERE c.user_id = p.user_id)),"
                          + " ("
                          + alertsSql
                          + ")",
                      (rs, n) -> new long[] {rs.getLong(1), rs.getLong(2)},
                      owner,
                      owner);
              if (seeker == null) throw new ApiError(503, "admin_unavailable");
              var read = new LinkedHashMap<String, Object>();
              read.put("verified", activity[2]);
              read.put("newVerified", Map.of("days7", new7, "days30", new30));
              read.put("signInActivity", Map.of("days7", activity[0], "days30", activity[1]));
              read.put("signupsByDay", signups);
              read.put("profiles", seeker[0]);
              read.put("alerts", seeker[1]);
              return read;
            });
    if (accountsBody == null) throw new ApiError(503, "admin_unavailable");
    return accountsBody;
  }

  /**
   * Null when the job, freshness and coverage reads all fail. A failed read leaves its fields null.
   */
  private Map<String, Object> catalog() {
    Long jobs = null;
    Long companies = null;
    Long fullTime = null;
    Long internships = null;
    boolean jobsRead = false;
    try {
      var counts =
          accounts.db.queryForObject(
              Jobs.STATS_COUNTS_SQL,
              (rs, n) -> new long[] {rs.getLong(1), rs.getLong(2), rs.getLong(3), rs.getLong(4)});
      if (counts != null && counts[3] + counts[2] <= counts[0]) {
        jobs = counts[0];
        companies = counts[1];
        internships = counts[2];
        fullTime = counts[3];
        jobsRead = true;
      }
    } catch (DataAccessException e) {
      jobsRead = false;
    }
    String updatedAt = null;
    boolean freshnessRead = false;
    try {
      var refreshed =
          accounts.db.query(
              Jobs.CATALOG_REFRESHED_SQL,
              (rs, n) -> {
                var at = rs.getObject(1, OffsetDateTime.class);
                return at == null ? null : at.toInstant().toString();
              });
      updatedAt = refreshed.isEmpty() ? null : refreshed.getFirst();
      freshnessRead = true;
    } catch (DataAccessException e) {
      freshnessRead = false;
    }
    Long tracked = null;
    Long boards = null;
    List<Map<String, Object>> systems = null;
    boolean coverageRead = false;
    try {
      var rows = accounts.db.queryForList(BOARDS);
      coverageRead = true;
      if (!rows.isEmpty()) {
        var totals = new java.util.TreeMap<String, Long>();
        var domains = new java.util.HashSet<String>();
        boolean readable = true;
        for (var row : rows) {
          String domain = (String) row.get("domain");
          if (domain == null) continue;
          String platform = (String) row.get("platform");
          Object rawBoards = row.get("boards");
          if (platform == null
              || !platform.matches("[a-z][a-z0-9-]{0,39}")
              || !(rawBoards instanceof Number number)
              || number.longValue() < 1) {
            readable = false;
            break;
          }
          domains.add(domain);
          totals.merge(platform, number.longValue(), Long::sum);
        }
        if (readable && totals.size() <= 40) {
          tracked = (long) domains.size();
          long sum = 0;
          systems = new ArrayList<>();
          for (var entry : totals.entrySet()) {
            sum += entry.getValue();
            var item = new LinkedHashMap<String, Object>();
            item.put("platform", entry.getKey());
            item.put("boards", entry.getValue());
            systems.add(item);
          }
          boards = sum;
        }
      }
    } catch (DataAccessException e) {
      coverageRead = false;
    }
    if (!jobsRead && !freshnessRead && !coverageRead) return null;
    var catalog = new LinkedHashMap<String, Object>();
    catalog.put("jobs", jobs);
    catalog.put("companies", companies);
    catalog.put("trackedCompanies", tracked);
    catalog.put("fullTime", fullTime);
    catalog.put("internships", internships);
    catalog.put("updatedAt", freshnessRead ? updatedAt : null);
    catalog.put("boards", boards);
    catalog.put("systems", systems);
    return catalog;
  }
}
