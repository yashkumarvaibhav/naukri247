package tech.naukri247.accounts;

import java.net.URI;
import java.time.LocalDate;
import java.time.ZoneOffset;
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
  private static final String ACTIVE =
      " FROM app.applications entry LEFT JOIN jobs.published_job_closures closure"
          + " ON closure.id=entry.job_id WHERE (closure.kept_until IS NULL OR closure.kept_until>?)"
          + " AND entry.user_id=?";
  private static final String SUMMARY =
      """
      SELECT entry.id, CAST(entry.job_id AS text) AS "jobId", status, title, company, location,
             to_char(applied_on, 'YYYY-MM-DD') AS "appliedOn", next_step AS "nextStep", to_char(next_step_on, 'YYYY-MM-DD') AS "nextStepOn",
             to_char(closure.closed_at AT TIME ZONE 'UTC', 'YYYY-MM-DD') AS "closedOn",
             to_char(closure.kept_until AT TIME ZONE 'UTC', 'YYYY-MM-DD') AS "keptUntil"
      """;
  private static final String DETAILS =
      """
      ,version, job_link AS "jobLink", description, applied_at_url AS "appliedAtUrl",
       referral_person AS "referralPerson", referral_contact AS "referralContact",
       referral_status AS "referralStatus", notes, resume_version AS "resumeVersion"
      """;

  private final Accounts accounts;
  private final Jobs jobs;
  private final JdbcTemplate db;

  Tracker(Accounts accounts, Jobs jobs) {
    this.accounts = accounts;
    this.jobs = jobs;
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

  List<Map<String, Object>> list(String session) {
    return withUser(
        session,
        user ->
            db.queryForList(
                SUMMARY + ACTIVE + " ORDER BY updated_at DESC, entry.id", accounts.now(), user));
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
    row.put(
        "timeline",
        db.queryForList(
            """
            SELECT status, to_char(changed_at AT TIME ZONE 'UTC', 'YYYY-MM-DD') AS "changedOn"
              FROM app.application_status_history WHERE application_id=? ORDER BY version
            """,
            id));
    return row;
  }

  private Map<String, Object> owned(long user, UUID id, boolean lock) {
    var rows =
        db.queryForList(
            SUMMARY + DETAILS + ACTIVE + " AND entry.id=?" + (lock ? " FOR UPDATE OF entry" : ""),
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
          String status = choice(body, "status", STATUSES, true);
          if (!body.path("version").isIntegralNumber() || !body.path("version").canConvertToInt())
            throw invalid("version");
          int version = (int) old.get("version");
          if (body.path("version").intValue() != version)
            throw new ApiError(409, "tracker_changed");
          db.update(
              """
              UPDATE app.applications SET status=?, version=?, applied_on=?, applied_at_url=?,
                referral_person=?, referral_contact=?, referral_status=?, notes=?, next_step=?,
                next_step_on=?, resume_version=?, updated_at=? WHERE user_id=? AND id=?
              """,
              status,
              version + 1,
              date(body, "appliedOn"),
              link(body, "appliedAtUrl"),
              field(body, "referralPerson", 120),
              field(body, "referralContact", 254),
              choice(body, "referralStatus", REFERRALS, false),
              field(body, "notes", 4000),
              field(body, "nextStep", 240),
              date(body, "nextStepOn"),
              field(body, "resumeVersion", 120),
              accounts.now(),
              user,
              id);
          if (!status.equals(old.get("status"))) recordStatus(id, version + 1, status);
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
            case "save", "applied" -> start(user, job, action);
            case "show" ->
                db.update("DELETE FROM app.job_actions WHERE user_id=? AND job_id=?", user, job);
            default -> {
              if (!Boolean.TRUE.equals(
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

  private void start(long user, long job, String action) {
    String status = action.equals("save") ? "saved" : "applied";
    LocalDate today = LocalDate.ofInstant(accounts.clock.instant(), ZoneOffset.UTC);
    var prior =
        db.queryForList(
            "SELECT entry.id, status, version" + ACTIVE + " AND entry.job_id=? FOR UPDATE OF entry",
            accounts.now(),
            user,
            job);
    if (!prior.isEmpty()) {
      var row = prior.getFirst();
      if (status.equals("applied") && row.get("status").equals("saved")) {
        UUID id = (UUID) row.get("id");
        int version = (int) row.get("version") + 1;
        db.update(
            "UPDATE app.applications SET status=?,version=?,applied_on=COALESCE(applied_on,?),"
                + "updated_at=? WHERE user_id=? AND id=?",
            status,
            version,
            today,
            accounts.now(),
            user,
            id);
        recordStatus(id, version, status);
      }
      return;
    }
    UUID id = UUID.randomUUID();
    var postings =
        jobs.read.query(
            "SELECT title,company,locations,apply_url,description FROM jobs.published_jobs WHERE"
                + " id=?",
            (rs, i) ->
                new Snapshot(
                    Jobs.clip(rs.getString("title"), 300, "Untitled role"),
                    Jobs.clip(rs.getString("company"), 200, "Company not stated"),
                    Jobs.clip(String.join(", ", Jobs.locations(rs.getArray("locations"))), 480, ""),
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
        status.equals("applied") ? today : null,
        accounts.now());
    recordStatus(id, 1, status);
  }

  private record Snapshot(
      String title, String company, String location, String link, String description) {}

  private void recordStatus(UUID id, int version, String status) {
    db.update(
        "INSERT INTO app.application_status_history VALUES (?,?,?,?)",
        id,
        version,
        status,
        accounts.now());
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
