package tech.naukri247.accounts;

import java.net.URI;
import java.time.LocalDate;
import java.time.ZoneId;
import java.util.*;
import java.util.function.LongFunction;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.stereotype.Service;
import tools.jackson.databind.JsonNode;

@Service
final class Tracker {
  static String visibleJob(String idColumn) {
    return "NOT EXISTS (SELECT 1 FROM app.job_actions action WHERE action.user_id=? AND"
        + " action.job_id="
        + idColumn
        + ")";
  }

  private static final Set<String> STATUSES =
      Set.of(
          "saved",
          "applied",
          "assessment",
          "interview",
          "offer",
          "rejected",
          "withdrawn",
          "no_reply");
  private static final Set<String> ACTIONS =
      Set.of("save", "applied", "hide", "not_interested", "show");
  private static final Set<String> REFERRALS = Set.of("asked", "referred", "declined");
  private static final ZoneId INDIA = ZoneId.of("Asia/Kolkata");
  private static final LocalDate EARLIEST_DATE = LocalDate.of(2000, 1, 1);
  private static final String DISPLAY_DAY =
      """
      COALESCE(CASE WHEN step.status='applied' THEN COALESCE(entry.applied_on, applied.recorded_on)
                    ELSE step.happened_on END, (step.changed_at AT TIME ZONE 'UTC')::date)
      """;
  private static final String APPLICATIONS =
      """
      FROM app.applications entry
      LEFT JOIN LATERAL (
        SELECT (changed_at AT TIME ZONE 'UTC')::date AS recorded_on
        FROM app.application_status_history
        WHERE application_id=entry.id AND status='applied' ORDER BY version DESC LIMIT 1
      ) applied ON true
      """;
  private static final String ACTIVE =
      " FROM app.applications entry LEFT JOIN jobs.published_job_closures closure"
          + " ON closure.id=entry.job_id WHERE (closure.kept_until IS NULL OR closure.kept_until>?)"
          + " AND entry.user_id=?";
  private static final String SUMMARY =
      """
      SELECT entry.id, CAST(entry.job_id AS text) AS "jobId", status, title, company,
             COALESCE(NULLIF(entry.location,''),
               (SELECT COALESCE(NULLIF(array_to_string(j.locations, ', '), ''),j.place_line)
                FROM jobs.published_jobs j WHERE j.id=entry.job_id LIMIT 1),'') AS location,
             to_char(COALESCE(entry.applied_on, applied.recorded_on), 'YYYY-MM-DD') AS "appliedOn",
             next_step AS "nextStep", to_char(next_step_on, 'YYYY-MM-DD') AS "nextStepOn",
             to_char(closure.closed_at AT TIME ZONE 'UTC', 'YYYY-MM-DD') AS "closedOn",
             to_char(closure.kept_until AT TIME ZONE 'UTC', 'YYYY-MM-DD') AS "keptUntil",
             CASE WHEN entry.status='applied' AND NOT entry.no_reply_dismissed THEN
               COALESCE((SELECT max(%s) FROM app.application_status_history step
                         WHERE step.application_id=entry.id) <= ?, false)
             ELSE false END AS "suggestNoReply"
      """
              .formatted(DISPLAY_DAY)
          + ","
          + Publication.COLUMNS
          + " ";
  private static final String ACTIVE_DETAILS =
      APPLICATIONS
          + " LEFT JOIN "
          + Publication.PROJECTION
          + " ON dates.id=entry.job_id"
          + " LEFT JOIN jobs.published_job_closures closure ON closure.id=entry.job_id"
          + " WHERE (closure.kept_until IS NULL OR closure.kept_until>?) AND entry.user_id=?";
  private static final String DETAILS =
      """
      ,version, job_link AS "jobLink", description, applied_at_url AS "appliedAtUrl",
       referral_person AS "referralPerson", referral_contact AS "referralContact",
       referral_status AS "referralStatus", notes, resume_version AS "resumeVersion",
       to_char(applied.recorded_on, 'YYYY-MM-DD') AS "recordedAppliedOn"
      """;

  private final Accounts accounts;
  private final Jobs jobs;
  private final OutageCatalog outageCatalog;
  private final JdbcTemplate db;

  Tracker(Accounts accounts, Jobs jobs, OutageCatalog outageCatalog) {
    this.accounts = accounts;
    this.jobs = jobs;
    this.outageCatalog = outageCatalog;
    db = accounts.db;
  }

  private <T> T withUser(String session, LongFunction<T> work) {
    return accounts.transaction(() -> work.apply(accounts.session(session, true).user().id()));
  }

  Map<String, Object> session(String token) {
    return accounts.transaction(
        () -> {
          var session = accounts.session(token, true);
          return Map.of("sessionId", session.id(), "csrf", accounts.csrf(session.token()));
        });
  }

  // Left join retains closed applications. Do not substitute the status or application date.
  private static final org.springframework.jdbc.core.RowMapper<Map<String, Object>> ENTRY =
      (rs, index) -> {
        var row = new org.springframework.jdbc.core.ColumnMapRowMapper().mapRow(rs, index);
        for (String name : Publication.COLUMNS.split(",")) row.remove(name);
        row.put("publication", Publication.read(rs));
        return row;
      };

  List<Map<String, Object>> list(String session) {
    return withUser(
        session,
        user ->
            db.query(
                SUMMARY + ACTIVE_DETAILS + " ORDER BY updated_at DESC, entry.id",
                ENTRY,
                today(INDIA).minusDays(30),
                accounts.now(),
                user));
  }

  Map<String, List<String>> savedChoices(String session) {
    return withUser(
        session,
        user ->
            Map.of(
                "hidden",
                    db.queryForList(
                        "SELECT job_id::text FROM app.job_actions WHERE user_id=?",
                        String.class,
                        user),
                "tracked",
                    db.queryForList(
                        "SELECT job_id::text FROM app.applications WHERE user_id=?",
                        String.class,
                        user)));
  }

  List<String> suppressed(String session) {
    return withUser(
        session,
        user ->
            db.queryForList(
                "SELECT CAST(job_id AS text) FROM app.job_actions WHERE user_id=?",
                String.class,
                user));
  }

  Map<String, Object> entry(String session, UUID id) {
    return withUser(session, user -> detail(user, id));
  }

  private Map<String, Object> detail(long user, UUID id) {
    var row = new LinkedHashMap<>(owned(user, id, false));
    row.remove("recordedAppliedOn");
    row.put(
        "timeline",
        db.queryForList(
            """
            SELECT step.version, step.status, to_char(%s, 'YYYY-MM-DD') AS "date",
                   to_char(step.changed_at AT TIME ZONE 'UTC', 'YYYY-MM-DD') AS "changedOn"
            %s JOIN app.application_status_history step ON step.application_id=entry.id
            WHERE entry.id=? ORDER BY %s DESC, step.version DESC
            """
                .formatted(DISPLAY_DAY, APPLICATIONS, DISPLAY_DAY),
            id));
    return row;
  }

  private Map<String, Object> owned(long user, UUID id, boolean lock) {
    var rows =
        db.query(
            SUMMARY
                + DETAILS
                + ACTIVE_DETAILS
                + " AND entry.id=?"
                + (lock ? " FOR UPDATE OF entry" : " FOR SHARE OF entry"),
            ENTRY,
            today(INDIA).minusDays(30),
            accounts.now(),
            user,
            id);
    if (rows.isEmpty()) throw new ApiError(404, "not_found");
    return rows.getFirst();
  }

  Map<String, Object> update(String session, UUID id, JsonNode body) {
    return withUser(
        session,
        user -> {
          var old = owned(user, id, true);
          int version = checkedVersion(old, body);
          String status = choice(body, "status", STATUSES, true);
          boolean statusChanged = !status.equals(old.get("status"));
          LocalDate dateLimit = today(clientZone(body));
          String previousApplied = (String) old.get("appliedOn");
          LocalDate appliedOn =
              body.has("appliedOn") ? date(body, "appliedOn") : parseDate(previousApplied);
          LocalDate statusOn = statusDate(body, "statusOn", dateLimit);
          if (statusChanged && status.equals("applied")) {
            if (statusOn == null && body.has("appliedOn")) {
              checkDate(appliedOn, "appliedOn", dateLimit);
              statusOn = appliedOn;
            }
            appliedOn = statusOn == null ? today(INDIA) : statusOn;
          }
          LocalDate displayedApplied =
              appliedOn == null ? parseDate((String) old.get("recordedAppliedOn")) : appliedOn;
          boolean appliedChanged = !Objects.equals(parseDate(previousApplied), displayedApplied);
          if (appliedChanged && !(statusChanged && status.equals("applied"))) {
            checkDate(appliedOn, "appliedOn", dateLimit);
          }
          db.update(
              """
              UPDATE app.applications SET status=?, version=?, applied_on=?, applied_at_url=?,
                referral_person=?, referral_contact=?, referral_status=?, notes=?, next_step=?,
                next_step_on=?, resume_version=?, updated_at=?,
                no_reply_dismissed=CASE WHEN ? THEN false ELSE no_reply_dismissed END
                WHERE user_id=? AND id=?
              """,
              status,
              version + 1,
              appliedOn,
              link(body, "appliedAtUrl"),
              field(body, "referralPerson", 120),
              field(body, "referralContact", 254),
              choice(body, "referralStatus", REFERRALS, false),
              field(body, "notes", 4000),
              field(body, "nextStep", 240),
              date(body, "nextStepOn"),
              field(body, "resumeVersion", 120),
              accounts.now(),
              statusChanged || appliedChanged,
              user,
              id);
          if (body.has("appliedOn") || (statusChanged && status.equals("applied"))) {
            setAppliedSteps(id, appliedOn);
          }
          if (statusChanged) {
            LocalDate happenedOn = "applied".equals(status) ? appliedOn : statusOn;
            recordStatus(id, version + 1, status, happenedOn == null ? today(INDIA) : happenedOn);
          }
          return detail(user, id);
        });
  }

  private static int checkedVersion(Map<String, Object> entry, JsonNode body) {
    var version = body.path("version");
    if (!version.isIntegralNumber() || !version.canConvertToInt()) throw invalid("version");
    int current = (int) entry.get("version");
    if (version.intValue() != current) throw new ApiError(409, "tracker_changed");
    return current;
  }

  Map<String, Object> correctDate(String session, UUID id, int stepVersion, JsonNode body) {
    return withUser(
        session,
        user -> {
          var old = owned(user, id, true);
          int version = checkedVersion(old, body);
          var steps =
              db.queryForList(
                  """
                  SELECT step.status, to_char(%s, 'YYYY-MM-DD') AS "date"
                  %s JOIN app.application_status_history step ON step.application_id=entry.id
                  WHERE entry.id=? AND step.version=?
                  """
                      .formatted(DISPLAY_DAY, APPLICATIONS),
                  id,
                  stepVersion);
          if (steps.isEmpty()) throw new ApiError(404, "not_found");
          LocalDate date = statusDate(body, "statusOn", today(clientZone(body)));
          if (date == null) throw invalid("statusOn");
          var step = steps.getFirst();
          if (date.toString().equals(step.get("date"))) return detail(user, id);
          if ("applied".equals(step.get("status"))) {
            db.update("UPDATE app.applications SET applied_on=? WHERE id=?", date, id);
            setAppliedSteps(id, date);
          } else {
            db.update(
                "UPDATE app.application_status_history SET happened_on=?"
                    + " WHERE application_id=? AND version=?",
                date,
                id,
                stepVersion);
          }
          db.update(
              "UPDATE app.applications SET version=?, updated_at=?, no_reply_dismissed=false WHERE"
                  + " id=?",
              version + 1,
              accounts.now(),
              id);
          return detail(user, id);
        });
  }

  Map<String, Object> dismissNoReply(String session, UUID id, JsonNode body) {
    return withUser(
        session,
        user -> {
          var old = owned(user, id, true);
          int version = checkedVersion(old, body);
          if (Boolean.TRUE.equals(old.get("suggestNoReply"))) {
            db.update(
                "UPDATE app.applications SET no_reply_dismissed=true, version=?, updated_at=? WHERE"
                    + " id=?",
                version + 1,
                accounts.now(),
                id);
          }
          return detail(user, id);
        });
  }

  void delete(String session, UUID id) {
    withUser(
        session,
        user -> {
          owned(user, id, true);
          db.update("DELETE FROM app.applications WHERE user_id=? AND id=?", user, id);
          return null;
        });
  }

  Map<String, Object> jobState(String session, String slug) {
    long job = jobId(slug);
    return withUser(session, user -> state(user, job));
  }

  private Map<String, Object> state(long user, long job) {
    var entries =
        db.queryForList(
            "SELECT entry.id, status" + ACTIVE + " AND entry.job_id=?", accounts.now(), user, job);
    var visibility =
        db.queryForList(
            "SELECT visibility FROM app.job_actions WHERE user_id=? AND job_id=?",
            String.class,
            user,
            job);
    var out = new LinkedHashMap<String, Object>();
    out.put("visibility", visibility.isEmpty() ? "visible" : visibility.getFirst());
    out.put("entry", entries.isEmpty() ? null : entries.getFirst());
    return out;
  }

  Map<String, Object> act(String session, String slug, JsonNode body) {
    long job = jobId(slug);
    return withUser(
        session,
        user -> {
          String action = choice(body, "action", ACTIONS, true);
          switch (action) {
            case "save", "applied" -> {
              LocalDate date = statusDate(body, "statusOn", today(clientZone(body)));
              start(user, job, action, date == null ? today(INDIA) : date);
            }
            case "show" ->
                db.update("DELETE FROM app.job_actions WHERE user_id=? AND job_id=?", user, job);
            default -> {
              // An eligible private catalog row also establishes a job for account-local
              // visibility.
              if (!outageCatalog.containsEligible(job)
                  && !Boolean.TRUE.equals(
                      jobs.read.queryForObject(
                          "SELECT EXISTS (SELECT FROM jobs.published_jobs WHERE id=?)",
                          Boolean.class,
                          job))) throw new ApiError(404, "not_found");
              db.update(
                  """
                  INSERT INTO app.job_actions (user_id,job_id,visibility) VALUES (?,?,?)
                  ON CONFLICT (user_id,job_id) DO UPDATE SET visibility=excluded.visibility
                  """,
                  user,
                  job,
                  action.equals("hide") ? "hidden" : "not_interested");
            }
          }
          return state(user, job);
        });
  }

  private void start(long user, long job, String action, LocalDate date) {
    String status = action.equals("save") ? "saved" : "applied";
    var prior =
        db.queryForList(
            "SELECT entry.id, status, version, to_char(applied_on, 'YYYY-MM-DD') AS \"appliedOn\""
                + ACTIVE
                + " AND entry.job_id=? FOR UPDATE OF entry",
            accounts.now(),
            user,
            job);
    if (!prior.isEmpty()) {
      var row = prior.getFirst();
      if (status.equals("applied") && row.get("status").equals("saved")) {
        UUID id = (UUID) row.get("id");
        int version = (int) row.get("version") + 1;
        LocalDate appliedOn =
            row.get("appliedOn") == null ? date : parseDate((String) row.get("appliedOn"));
        db.update(
            "UPDATE app.applications SET status=?,version=?,applied_on=?,"
                + "updated_at=?,no_reply_dismissed=false WHERE user_id=? AND id=?",
            status,
            version,
            appliedOn,
            accounts.now(),
            user,
            id);
        setAppliedSteps(id, appliedOn);
        recordStatus(id, version, status, appliedOn);
      }
      return;
    }
    UUID id = UUID.randomUUID();
    var postings =
        jobs.read.query(
            "SELECT title,company,locations,place_line,apply_url,description FROM"
                + " jobs.published_jobs WHERE id=?",
            (rs, i) ->
                new Snapshot(
                    Jobs.clip(rs.getString("title"), 300, "Untitled role"),
                    Jobs.clip(rs.getString("company"), 200, "Company not stated"),
                    Jobs.clip(
                        String.join(", ", Jobs.locations(rs.getArray("locations"))),
                        480,
                        Objects.toString(rs.getString("place_line"), "")),
                    Objects.toString(httpLink(rs.getString("apply_url")), ""),
                    Jobs.clip(Jobs.description(rs.getBytes("description")).value(), 1000, "")),
            job);
    if (postings.isEmpty()) throw new ApiError(404, "not_found");
    var post = postings.getFirst();
    db.update(
        """
        INSERT INTO app.applications
          (id,user_id,job_id,status,title,company,location,job_link,description,applied_on,updated_at)
          VALUES (?,?,?,?,?,?,?,?,?,?,?)
        """,
        id,
        user,
        job,
        status,
        post.title(),
        post.company(),
        post.location(),
        post.link(),
        post.description(),
        status.equals("applied") ? date : null,
        accounts.now());
    recordStatus(id, 1, status, date);
  }

  private record Snapshot(
      String title, String company, String location, String link, String description) {}

  private void recordStatus(UUID id, int version, String status, LocalDate date) {
    db.update(
        "INSERT INTO app.application_status_history"
            + " (application_id, version, status, changed_at, happened_on) VALUES (?,?,?,?,?)",
        id,
        version,
        status,
        accounts.now(),
        date);
  }

  private void setAppliedSteps(UUID id, LocalDate date) {
    db.update(
        "UPDATE app.application_status_history SET happened_on=?"
            + " WHERE application_id=? AND status='applied' AND happened_on IS DISTINCT FROM ?",
        date,
        id,
        date);
  }

  @Scheduled(initialDelayString = "PT2M", fixedDelayString = "PT10M")
  public void clean() {
    try {
      var now = accounts.now();
      accounts.transaction(
          () -> {
            db.update(
                "DELETE FROM app.applications entry USING jobs.published_job_closures closure"
                    + " WHERE entry.job_id=closure.id AND closure.kept_until<=?",
                now);
            db.update(
                "DELETE FROM app.job_actions action USING jobs.published_job_closures closure"
                    + " WHERE action.job_id=closure.id");
            // Keep closure evidence until the app deletion and marker prune can commit together.
            db.queryForObject("SELECT jobs.prune_job_closures(?)", Long.class, now);
            return null;
          });
    } catch (org.springframework.dao.DataAccessException e) {
      // Keep private rows and SQL out of logs; the next scheduled run retries.
    }
  }

  private static long jobId(String slug) {
    if (!slug.matches("[1-9][0-9]{0,17}")) throw new ApiError(404, "not_found");
    return Long.parseLong(slug);
  }

  private static ApiError invalid(String name) {
    return new ApiError(400, "invalid_" + name);
  }

  private static String field(JsonNode body, String name, int limit) {
    JsonNode node = body.get(name);
    if (node == null || node.isNull()) return null;
    if (!node.isTextual()) throw invalid(name);
    String text = node.asString();
    if (text.length() > limit
        || text.chars().anyMatch(c -> c < 32 && c != '\r' && c != '\n' && c != '\t'))
      throw invalid(name);
    text = text.strip();
    return text.isEmpty() ? null : text;
  }

  private static String choice(JsonNode body, String name, Set<String> allowed, boolean required) {
    String value = field(body, name, 32);
    if (value == null ? required : !allowed.contains(value)) throw invalid(name);
    return value;
  }

  private static LocalDate date(JsonNode body, String name) {
    String value = field(body, name, 10);
    if (value == null) return null;
    try {
      if (value.matches("[1-9][0-9]{3}-[0-9]{2}-[0-9]{2}")) return LocalDate.parse(value);
    } catch (java.time.DateTimeException e) {
      throw invalid(name);
    }
    throw invalid(name);
  }

  private static LocalDate parseDate(String value) {
    return value == null ? null : LocalDate.parse(value);
  }

  private LocalDate today(ZoneId zone) {
    return LocalDate.ofInstant(accounts.clock.instant(), zone);
  }

  private static ZoneId clientZone(JsonNode body) {
    String zone = field(body, "timeZone", 64);
    if (zone == null) return INDIA;
    if (!ZoneId.getAvailableZoneIds().contains(zone)) throw invalid("timeZone");
    return ZoneId.of(zone);
  }

  private static LocalDate statusDate(JsonNode body, String name, LocalDate limit) {
    LocalDate date = date(body, name);
    checkDate(date, name, limit);
    return date;
  }

  private static void checkDate(LocalDate date, String name, LocalDate limit) {
    if (date != null && (date.isBefore(EARLIEST_DATE) || date.isAfter(limit))) throw invalid(name);
  }

  private static String link(JsonNode body, String name) {
    String raw = field(body, name, 2000);
    String link = httpLink(raw);
    if (raw != null && link == null) throw invalid(name);
    return link;
  }

  private static String httpLink(String raw) {
    if (raw == null || raw.length() > 2000) return null;
    try {
      URI uri = URI.create(raw);
      String scheme = uri.getScheme();
      if (uri.getHost() != null
          && uri.getRawUserInfo() == null
          && ("https".equalsIgnoreCase(scheme) || "http".equalsIgnoreCase(scheme))) return raw;
    } catch (IllegalArgumentException e) {
      return null;
    }
    return null;
  }
}
