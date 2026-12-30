package tech.naukri247.accounts;

import jakarta.servlet.http.HttpServletRequest;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.sql.Timestamp;
import java.time.Duration;
import java.util.ArrayList;
import java.util.HexFormat;
import java.util.LinkedHashMap;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Map;
import java.util.UUID;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.stereotype.Component;
import org.springframework.stereotype.Service;
import tools.jackson.databind.json.JsonMapper;

/**
 * Catalog and crawl admin routes over migration 032. Publication reads {@code jobs.published_jobs};
 * staff reads the security-barrier views in {@code ops/api-catalog-grants.sql}.
 */
@Service
class AdminCatalog {
  static final int PAGE = 50;
  private final Accounts accounts;
  private final AdminGuard guard;
  private final AdminAudit audit;
  private final JdbcTemplate db;
  private final JsonMapper json = JsonMapper.builder().build();

  AdminCatalog(Accounts accounts, AdminGuard guard, AdminAudit audit) {
    this.accounts = accounts;
    this.guard = guard;
    this.audit = audit;
    this.db = accounts.db;
  }

  Map<String, Object> jobs(
      HttpServletRequest request,
      String q,
      String company,
      String board,
      String state,
      String cursor) {
    guard.authorize(request, "catalog.read", false, "catalog.jobs.list");
    long after = cursor(cursor);
    var sql =
        new StringBuilder(
            """
            SELECT id, title, company, board_id, board_platform, hidden, quarantined,
                   override_needs_review, publication_reason, publication_roles, publication_lead
            FROM jobs.catalog_admin_jobs WHERE id < ?
            """);
    var args = new ArrayList<Object>();
    args.add(after);
    if (q != null) {
      bound(q, 80);
      sql.append(
          " AND (position(lower(?) in lower(title)) > 0 OR position(lower(?) in lower(company)) >"
              + " 0)");
      args.add(q);
      args.add(q);
    }
    if (company != null) {
      bound(company, 80);
      sql.append(" AND position(lower(?) in lower(company)) > 0");
      args.add(company);
    }
    if (board != null) {
      if (board.matches("[1-9][0-9]{0,17}")) {
        sql.append(" AND board_id = ?");
        args.add(Long.parseLong(board));
      } else {
        bound(board, 40);
        sql.append(" AND board_platform = ?");
        args.add(board);
      }
    }
    sql.append(stateSql(state));
    sql.append(" ORDER BY id DESC LIMIT ").append(PAGE + 1);
    var rows = db.queryForList(sql.toString(), args.toArray());
    return page(rows.stream().limit(PAGE).map(AdminCatalog::jobItem).toList(), rows.size() > PAGE);
  }

  Map<String, Object> job(HttpServletRequest request, String raw) {
    guard.authorize(request, "catalog.read", false, "catalog.jobs.read");
    long id = longId(raw);
    var rows = db.queryForList("SELECT * FROM jobs.catalog_admin_jobs WHERE id=?", id);
    if (rows.isEmpty()) throw new ApiError(422, "invalid");
    var row = rows.getFirst();
    var sources =
        db.queryForList(
            "SELECT * FROM jobs.catalog_admin_sources WHERE job_id=? ORDER BY board_id,"
                + " source_job_id",
            id);
    var reports =
        db.queryForList(
            """
            SELECT r.id, r.job_id, r.reason, r.status, r.note,
                   (SELECT e.summary->>'resolution' FROM jobs.admin_audit_events e
                    WHERE e.action='catalog.report.resolve' AND e.target_id=r.id::text
                      AND e.outcome='ok'
                    ORDER BY e.at DESC LIMIT 1) AS resolution
            FROM jobs.job_reports r WHERE r.job_id=? ORDER BY r.created_at DESC LIMIT 50
            """,
            id);
    var body = jobItem(row);
    body.put("evidence", evidence(sources));
    body.put("moderation", moderation(row));
    body.put("override", override(row));
    body.put(
        "reports",
        reports.stream()
            .map(
                report -> {
                  var item = new LinkedHashMap<String, Object>();
                  item.put("id", report.get("id").toString());
                  item.put("jobId", AdminRows.num(report.get("job_id")));
                  item.put("reason", report.get("reason"));
                  item.put("status", report.get("status"));
                  item.put("note", report.get("note"));
                  item.put("resolution", report.get("resolution"));
                  return item;
                })
            .toList());
    return body;
  }

  void hide(HttpServletRequest request, String raw, Map<String, Object> body) {
    var ctx = guard.authorize(request, "catalog.jobs.hide", false, "catalog.jobs.hide");
    String reason = guard.reason(ctx, body, "catalog.jobs.hide");
    long id = requireJob(ctx, raw, reason, "catalog.jobs.hide");
    writeHidden(id, true, reason, accounts.now());
    audit.ok(ctx, "catalog.jobs.hide", "job", Long.toString(id), reason, Map.of("hidden", true));
  }

  void restore(HttpServletRequest request, String raw, Map<String, Object> body) {
    var ctx = guard.authorize(request, "catalog.jobs.hide", false, "catalog.jobs.restore");
    String reason = guard.reason(ctx, body, "catalog.jobs.restore");
    long id = requireJob(ctx, raw, reason, "catalog.jobs.restore");
    writeHidden(id, false, reason, accounts.now());
    audit.ok(
        ctx, "catalog.jobs.restore", "job", Long.toString(id), reason, Map.of("hidden", false));
  }

  void override(HttpServletRequest request, String raw, Map<String, Object> body) {
    var ctx = guard.authorize(request, "catalog.apply_override", false, "catalog.apply_override");
    String reason = guard.reason(ctx, body, "catalog.apply_override");
    long id = requireJob(ctx, raw, reason, "catalog.apply_override");
    var job = db.queryForList("SELECT * FROM jobs.catalog_admin_jobs WHERE id=?", id).getFirst();
    var sources = sources(id);
    String url = text(body.get("url"));
    String evidence = text(body.get("evidenceUrl"));
    if (!CatalogLinks.onEmployerOrBoard(text(job.get("company_domain")), sources, url)
        || !CatalogLinks.onEmployerOrBoard(text(job.get("company_domain")), sources, evidence))
      failed(ctx, "catalog.apply_override", "job", Long.toString(id), reason);
    String source = text(job.get("source_apply_url"));
    if (source.isEmpty()) source = "-";
    db.update(
        """
        INSERT INTO jobs.apply_link_overrides(
          job_id, url, evidence_url, source_apply_url, needs_review, reason, created_at, updated_at)
        VALUES (?,?,?,?,false,?,?,?)
        ON CONFLICT (job_id) DO UPDATE SET
          url=EXCLUDED.url, evidence_url=EXCLUDED.evidence_url,
          source_apply_url=EXCLUDED.source_apply_url, needs_review=false,
          reason=EXCLUDED.reason, updated_at=EXCLUDED.updated_at
        """,
        id,
        url,
        evidence,
        source,
        reason,
        accounts.now(),
        accounts.now());
    audit.ok(
        ctx,
        "catalog.apply_override",
        "job",
        Long.toString(id),
        reason,
        Map.of("urlHost", hostOf(url), "evidenceHost", hostOf(evidence)));
  }

  void clearOverride(HttpServletRequest request, String raw, Map<String, Object> body) {
    var ctx =
        guard.authorize(request, "catalog.apply_override", false, "catalog.apply_override.delete");
    String reason = guard.reason(ctx, body, "catalog.apply_override.delete");
    long id = requireJob(ctx, raw, reason, "catalog.apply_override.delete");
    int n = db.update("DELETE FROM jobs.apply_link_overrides WHERE job_id=?", id);
    if (n != 1) failed(ctx, "catalog.apply_override.delete", "job", Long.toString(id), reason);
    audit.ok(ctx, "catalog.apply_override.delete", "job", Long.toString(id), reason, Map.of());
  }

  Map<String, Object> boards(HttpServletRequest request, String state, String cursor) {
    guard.authorize(request, "catalog.read", false, "catalog.boards.list");
    long after = cursor(cursor);
    String filter =
        switch (state == null ? "" : state) {
          case "" -> "";
          case "quarantined" -> " AND quarantined";
          case "disabled" -> " AND NOT enabled AND NOT quarantined";
          case "active" -> " AND enabled AND NOT quarantined";
          default -> "invalid";
        };
    if ("invalid".equals(filter)) throw new ApiError(422, "invalid");
    var rows =
        db.queryForList(
            "SELECT * FROM jobs.catalog_admin_boards WHERE id < ?"
                + filter
                + " ORDER BY id DESC LIMIT "
                + (PAGE + 1),
            after);
    return page(
        rows.stream().limit(PAGE).map(AdminCatalog::boardItem).toList(), rows.size() > PAGE);
  }

  Map<String, Object> board(HttpServletRequest request, String raw) {
    guard.authorize(request, "catalog.read", false, "catalog.boards.read");
    long id = longId(raw);
    var rows = db.queryForList("SELECT * FROM jobs.catalog_admin_boards WHERE id=?", id);
    if (rows.isEmpty()) throw new ApiError(422, "invalid");
    var row = rows.getFirst();
    var body = boardItem(row);
    body.put("verification", verification(row));
    var runs =
        db.queryForList(
            """
            SELECT rb.outcome, rb.reason, rb.jobs_new, rb.jobs_updated, rb.jobs_closed,
                   rb.board, r.id AS run_id, r.started_at
            FROM jobs.crawl_run_boards rb
            JOIN jobs.crawl_runs r ON r.id = rb.run_id
            WHERE rb.platform = ?
              AND rb.board IN (?, ?, ?, ?)
            ORDER BY rb.id DESC LIMIT 20
            """,
            text(row.get("platform")),
            text(row.get("token")),
            text(row.get("tenant")),
            text(row.get("tenant")) + "/" + text(row.get("site")),
            text(row.get("token")) + "/" + text(row.get("site")));
    body.put(
        "recentRuns",
        runs.stream()
            .map(
                run -> {
                  var item = new LinkedHashMap<String, Object>();
                  item.put("id", AdminRows.num(run.get("run_id")));
                  item.put("at", stamp(run.get("started_at")));
                  item.put("outcome", run.get("outcome"));
                  item.put("jobsNew", AdminRows.num(run.get("jobs_new")));
                  item.put("jobsUpdated", AdminRows.num(run.get("jobs_updated")));
                  item.put("jobsClosed", AdminRows.num(run.get("jobs_closed")));
                  return item;
                })
            .toList());
    body.put(
        "failures",
        runs.stream()
            .filter(run -> "failed".equals(run.get("outcome")))
            .map(AdminCatalog::failure)
            .toList());
    return body;
  }

  void quarantine(HttpServletRequest request, String raw, Map<String, Object> body) {
    var ctx =
        guard.authorize(request, "catalog.boards.quarantine", false, "catalog.boards.quarantine");
    String reason = guard.reason(ctx, body, "catalog.boards.quarantine");
    long id = requireBoard(ctx, raw, reason, "catalog.boards.quarantine");
    writeQuarantine(id, true, reason, accounts.now());
    audit.ok(
        ctx,
        "catalog.boards.quarantine",
        "board",
        Long.toString(id),
        reason,
        Map.of("active", true));
  }

  void release(HttpServletRequest request, String raw, Map<String, Object> body) {
    var ctx =
        guard.authorize(request, "catalog.boards.quarantine", false, "catalog.boards.release");
    String reason = guard.reason(ctx, body, "catalog.boards.release");
    long id = requireBoard(ctx, raw, reason, "catalog.boards.release");
    writeQuarantine(id, false, reason, accounts.now());
    audit.ok(
        ctx, "catalog.boards.release", "board", Long.toString(id), reason, Map.of("active", false));
  }

  Map<String, Object> reports(HttpServletRequest request, String status, String cursor) {
    guard.authorize(request, "catalog.reports.resolve", false, "catalog.reports.list");
    if (status != null && !status.equals("open") && !status.equals("resolved"))
      throw new ApiError(422, "invalid");
    UUID afterId = null;
    Timestamp afterAt = null;
    if (cursor != null && !cursor.isBlank()) {
      try {
        afterId = UUID.fromString(cursor);
      } catch (Exception e) {
        throw new ApiError(422, "invalid");
      }
      var found = db.queryForList("SELECT created_at FROM jobs.job_reports WHERE id=?", afterId);
      if (found.isEmpty()) throw new ApiError(422, "invalid");
      Object rawAt = found.getFirst().get("created_at");
      afterAt = rawAt instanceof Timestamp ts ? ts : Timestamp.from(AdminRows.instant(rawAt));
    }
    var rows =
        db.queryForList(
            """
            SELECT r.id, r.job_id, r.reason, r.status, r.note, r.created_at,
                   (SELECT e.summary->>'resolution' FROM jobs.admin_audit_events e
                    WHERE e.action='catalog.report.resolve' AND e.target_id=r.id::text
                      AND e.outcome='ok' ORDER BY e.at DESC LIMIT 1) AS resolution
            FROM jobs.job_reports r
            WHERE (?::text IS NULL OR r.status=?)
              AND (?::uuid IS NULL OR (r.created_at, r.id) < (?, ?))
            ORDER BY r.created_at DESC, r.id DESC LIMIT ?
            """,
            status,
            status,
            afterId,
            afterAt,
            afterId,
            PAGE + 1);
    return page(
        rows.stream().limit(PAGE).map(AdminCatalog::reportItem).toList(), rows.size() > PAGE);
  }

  void resolve(HttpServletRequest request, String raw, Map<String, Object> body) {
    var ctx = guard.authorize(request, "catalog.reports.resolve", false, "catalog.report.resolve");
    String reason = guard.reason(ctx, body, "catalog.report.resolve");
    UUID id;
    try {
      id = UUID.fromString(raw);
    } catch (Exception e) {
      failed(ctx, "catalog.report.resolve", "job_report", raw, reason);
      return;
    }
    String resolution = text(body.get("resolution"));
    if (!List.of("hidden", "override_applied", "duplicate_hidden", "dismissed")
        .contains(resolution)) failed(ctx, "catalog.report.resolve", "job_report", raw, reason);
    var rows = db.queryForList("SELECT * FROM jobs.job_reports WHERE id=? FOR UPDATE", id);
    if (rows.isEmpty() || !"open".equals(rows.getFirst().get("status")))
      failed(ctx, "catalog.report.resolve", "job_report", raw, reason);
    long jobId = AdminRows.num(rows.getFirst().get("job_id"));
    if (resolution.equals("hidden") || resolution.equals("duplicate_hidden")) {
      if (db.queryForList("SELECT id FROM jobs.catalog_admin_jobs WHERE id=?", jobId).isEmpty())
        failed(ctx, "catalog.report.resolve", "job_report", raw, reason);
      writeHidden(jobId, true, reason, accounts.now());
    } else if (resolution.equals("override_applied")
        && db.queryForList("SELECT job_id FROM jobs.apply_link_overrides WHERE job_id=?", jobId)
            .isEmpty()) failed(ctx, "catalog.report.resolve", "job_report", raw, reason);
    int n =
        db.update("UPDATE jobs.job_reports SET status='resolved' WHERE id=? AND status='open'", id);
    if (n != 1) failed(ctx, "catalog.report.resolve", "job_report", raw, reason);
    audit.ok(
        ctx,
        "catalog.report.resolve",
        "job_report",
        id.toString(),
        reason,
        Map.of("resolution", resolution, "jobId", jobId));
  }

  Map<String, Object> staged(HttpServletRequest request, String cursor) {
    guard.authorize(request, "catalog.sources.stage", false, "catalog.staged.list");
    long after = cursor(cursor);
    var rows =
        db.queryForList(
            """
            SELECT * FROM jobs.staged_sources WHERE id < ? ORDER BY id DESC LIMIT ?
            """,
            after,
            PAGE + 1);
    return page(
        rows.stream().limit(PAGE).map(AdminCatalog::stagedItem).toList(), rows.size() > PAGE);
  }

  Map<String, Object> stage(HttpServletRequest request, Map<String, Object> body) {
    var ctx = guard.authorize(request, "catalog.sources.stage", false, "catalog.staged.create");
    String reason = guard.reason(ctx, body, "catalog.staged.create");
    CatalogLinks.Staged staged;
    try {
      staged = CatalogLinks.staged(body);
    } catch (ApiError e) {
      failed(ctx, "catalog.staged.create", "staged_source", null, reason);
      return Map.of();
    }
    db.execute("SELECT pg_advisory_xact_lock(832032)");
    if (!db.queryForList(
            """
            SELECT id FROM jobs.staged_sources
            WHERE platform=? AND token=? AND tenant=? AND site=?
            """,
            staged.platform(),
            staged.token(),
            staged.tenant(),
            staged.site())
        .isEmpty()) conflict(ctx, "catalog.staged.create", "staged_source", null, reason);
    long id = insertStaged(staged, reason);
    audit.ok(
        ctx,
        "catalog.staged.create",
        "staged_source",
        Long.toString(id),
        reason,
        Map.of("platform", staged.platform(), "domain", staged.domain()));
    return Map.of("id", id, "status", "staged");
  }

  Map<String, Object> submit(HttpServletRequest request, String raw, Map<String, Object> body) {
    var ctx = guard.authorize(request, "catalog.sources.stage", false, "catalog.staged.submit");
    String reason = guard.reason(ctx, body, "catalog.staged.submit");
    long id = longOrFail(ctx, raw, reason, "catalog.staged.submit", "staged_source");
    var rows =
        db.queryForList(
            "SELECT * FROM jobs.staged_sources WHERE id=? AND status='staged' FOR UPDATE", id);
    if (rows.isEmpty()) failed(ctx, "catalog.staged.submit", "staged_source", raw, reason);
    var row = rows.getFirst();
    var payload = new LinkedHashMap<String, Object>();
    payload.put("stagedSourceId", id);
    payload.put("company", row.get("company"));
    payload.put("domain", row.get("domain"));
    payload.put("platform", row.get("platform"));
    payload.put("token", row.get("token"));
    payload.put("tenant", row.get("tenant"));
    payload.put("site", row.get("site"));
    payload.put("wd", row.get("wd"));
    payload.put("evidenceUrl", row.get("evidence_url"));
    UUID approval = queue(ctx, "board_enrollment", payload);
    db.update(
        "UPDATE jobs.staged_sources SET status='submitted' WHERE id=? AND status='staged'", id);
    audit.ok(
        ctx,
        "catalog.staged.submit",
        "staged_source",
        raw,
        reason,
        Map.of("approvalId", approval.toString()));
    return Map.of("id", id, "approvalId", approval.toString(), "status", "submitted");
  }

  Map<String, Object> bulk(HttpServletRequest request, Map<String, Object> body) {
    var ctx = guard.authorize(request, "catalog.bulk.propose", false, "catalog.bulk.propose");
    String reason = guard.reason(ctx, body, "catalog.bulk.propose");
    String action = text(body.get("action"));
    var targets = targetIds(body.get("targets"));
    if (targets == null || !List.of("hide", "restore", "quarantine", "release").contains(action))
      failed(ctx, "catalog.bulk.propose", "approval", null, reason);
    if (!targetsExist(action, targets))
      failed(ctx, "catalog.bulk.propose", "approval", null, reason);
    var payload = new LinkedHashMap<String, Object>();
    payload.put("action", action);
    payload.put("targets", targets.stream().map(String::valueOf).toList());
    payload.put("reason", reason);
    UUID approval = queue(ctx, "catalog_bulk_change", payload);
    audit.ok(
        ctx,
        "catalog.bulk.propose",
        "approval",
        approval.toString(),
        reason,
        Map.of("action", action, "targets", targets.size()));
    return Map.of("id", approval.toString(), "status", "pending");
  }

  Map<String, Object> crawlStatus(HttpServletRequest request) {
    guard.authorize(request, "crawl.read", false, "crawl.status");
    // One statement keeps lease expiry, saved run and both board counts on the same snapshot.
    var row =
        db.queryForMap(
            """
            WITH latest AS (
              SELECT started_at, finished_at, boards_ok, boards_not_modified, boards_failed
              FROM jobs.crawl_runs ORDER BY id DESC LIMIT 1
            ), active AS (
              SELECT count(*) AS leases FROM jobs.catalog_leases
              WHERE expires_at > statement_timestamp()
            )
            SELECT leases, latest.*, totals.*,
                   (SELECT paused FROM jobs.admin_controls WHERE key='crawl_scheduled') AS paused,
                   (SELECT activity_at FROM jobs.catalog_activity LIMIT 1) AS activity
            FROM active LEFT JOIN latest ON true
            CROSS JOIN LATERAL (
              SELECT count(*) AS total,
                     count(*) FILTER (WHERE last_run_at > latest.finished_at) AS progress
              FROM jobs.catalog_admin_boards WHERE enabled
            ) totals
            """);
    int leases = num(row.get("leases"));
    String finished = stamp(row.get("finished_at"));
    int done =
        num(row.get("boards_ok"))
            + num(row.get("boards_not_modified"))
            + num(row.get("boards_failed"));
    var body = new LinkedHashMap<String, Object>();
    body.put("running", leases > 0);
    body.put("paused", Boolean.TRUE.equals(row.get("paused")));
    body.put("boardsDone", done);
    body.put("boardsTotal", num(row.get("total")));
    body.put("activity", stamp(row.get("activity")));
    body.put("updatedAt", finished == null ? stamp(row.get("started_at")) : finished);
    body.put("lastFinishedAt", finished);
    Integer progress = leases == 1 && finished != null ? num(row.get("progress")) : null;
    body.put("currentBoardsDone", progress);
    return body;
  }

  Map<String, Object> runs(HttpServletRequest request, String cursor) {
    guard.authorize(request, "crawl.read", false, "crawl.runs");
    long after = cursor(cursor);
    var rows =
        db.queryForList(
            "SELECT * FROM jobs.crawl_runs WHERE id < ? ORDER BY id DESC LIMIT ?", after, PAGE + 1);
    return page(runItems(rows.stream().limit(PAGE).toList()), rows.size() > PAGE);
  }

  Map<String, Object> run(HttpServletRequest request, String raw) {
    guard.authorize(request, "crawl.read", false, "crawl.runs.read");
    long id = longId(raw);
    var rows = db.queryForList("SELECT * FROM jobs.crawl_runs WHERE id=?", id);
    if (rows.isEmpty()) throw new ApiError(422, "invalid");
    var body = runItems(rows).getFirst();
    body.put(
        "boards",
        db
            .queryForList(
                """
                SELECT company, platform, board, outcome, reason, jobs_new, jobs_updated, jobs_closed
                FROM jobs.crawl_run_boards WHERE run_id=? ORDER BY id
                """,
                id)
            .stream()
            .map(
                row -> {
                  var item = new LinkedHashMap<String, Object>();
                  item.put("company", row.get("company"));
                  item.put("platform", row.get("platform"));
                  item.put("board", row.get("board"));
                  item.put("outcome", row.get("outcome"));
                  item.put("reason", row.get("reason"));
                  item.put("jobsNew", num(row.get("jobs_new")));
                  item.put("jobsUpdated", num(row.get("jobs_updated")));
                  item.put("jobsClosed", num(row.get("jobs_closed")));
                  return item;
                })
            .toList());
    return body;
  }

  Map<String, Object> requests(HttpServletRequest request) {
    guard.authorize(request, "crawl.read", false, "crawl.requests");
    var rows =
        db.queryForList(
            """
            SELECT * FROM jobs.crawl_control_requests ORDER BY id DESC LIMIT 50
            """);
    return page(rows.stream().map(AdminCatalog::requestItem).toList(), false);
  }

  Map<String, Object> request(HttpServletRequest request, Map<String, Object> body) {
    String type = text(body.get("type"));
    String permission =
        "graceful_stop".equals(type)
            ? "crawl.stop"
            : "retry_board".equals(type) ? "crawl.retry" : "crawl.retry";
    String action = "graceful_stop".equals(type) ? "crawl.stop" : "crawl.retry";
    var ctx = guard.authorize(request, permission, false, action);
    String reason = guard.reason(ctx, body, action);
    if (!type.equals("retry_board") && !type.equals("graceful_stop"))
      failed(ctx, action, "crawl_request", null, reason);
    Long board = null;
    if (type.equals("retry_board")) {
      if (crawlPaused()) conflict(ctx, action, "control", "crawl_scheduled", reason);
      board = positive(body.get("boardId"));
      if (board == null || !retryEligible(board))
        failed(
            ctx,
            action,
            "board",
            body.get("boardId") == null ? null : body.get("boardId").toString(),
            reason);
      Integer used =
          db.queryForObject(
              """
              SELECT count(*) FROM jobs.crawl_control_requests
              WHERE request_type='retry_board' AND board_id=?
                AND (
                  status IN ('queued', 'claimed', 'done')
                  OR (status='failed' AND detail NOT IN ('retry_limit', 'queue_limit', 'not_eligible'))
                )
                AND (COALESCE(claimed_at, finished_at, queued_at) AT TIME ZONE 'Asia/Kolkata')::date
                    = (clock_timestamp() AT TIME ZONE 'Asia/Kolkata')::date
              """,
              Integer.class,
              board);
      if (used != null && used >= 3) limited(ctx, action, "board", Long.toString(board), reason);
    } else if (body.get("boardId") != null && !text(body.get("boardId")).isEmpty())
      failed(ctx, action, "crawl_request", null, reason);
    Integer queued =
        db.queryForObject(
            "SELECT count(*) FROM jobs.crawl_control_requests WHERE status='queued'",
            Integer.class);
    if (queued != null && queued >= 10) limited(ctx, action, "crawl_request", null, reason);
    long id = insertRequest(type, board, reason);
    audit.ok(
        ctx,
        action,
        "crawl_request",
        Long.toString(id),
        reason,
        Map.of("type", type, "boardId", board == null ? "" : board));
    var created = new LinkedHashMap<String, Object>();
    created.put("id", id);
    created.put("type", type);
    created.put("boardId", board);
    created.put("status", "queued");
    return created;
  }

  void cancel(HttpServletRequest request, String raw, Map<String, Object> body) {
    var ctx = guard.authorize(request, "crawl.cancel", false, "crawl.cancel");
    String reason = guard.reason(ctx, body, "crawl.cancel");
    long id = longOrFail(ctx, raw, reason, "crawl.cancel", "crawl_request");
    int n =
        db.update(
            """
            UPDATE jobs.crawl_control_requests
            SET status='cancelled', finished_at=?
            WHERE id=? AND status='queued'
            """,
            accounts.now(),
            id);
    if (n != 1) failed(ctx, "crawl.cancel", "crawl_request", raw, reason);
    audit.ok(ctx, "crawl.cancel", "crawl_request", raw, reason, Map.of("status", "cancelled"));
  }

  void applyApprovedBulk(Map<String, Object> payload, Timestamp now) {
    String action = text(payload.get("action"));
    var targets = targetIds(payload.get("targets"));
    String reason = text(payload.get("reason"));
    if (targets == null
        || reason.length() < 10
        || reason.length() > 500
        || !List.of("hide", "restore", "quarantine", "release").contains(action)
        || !targetsExist(action, targets)) throw new ApiError(409, "conflict");
    for (long id : targets) {
      if (action.equals("hide")) writeHidden(id, true, reason, now);
      else if (action.equals("restore")) writeHidden(id, false, reason, now);
      else writeQuarantine(id, action.equals("quarantine"), reason, now);
    }
  }

  /** Records the approved staged source for the crawler. Enrollment itself is crawler-side. */
  void enrollApproved(Map<String, Object> payload, Timestamp now) {
    Long id = positive(payload.get("stagedSourceId"));
    if (id == null || now == null) throw new ApiError(409, "conflict");
    int n =
        db.update(
            """
            UPDATE jobs.staged_sources SET status='enrolled'
            WHERE id=? AND status='submitted'
              AND company=? AND domain=? AND platform=? AND token=?
              AND tenant=? AND site=? AND wd=? AND evidence_url=?
            """,
            id,
            text(payload.get("company")),
            text(payload.get("domain")),
            text(payload.get("platform")),
            text(payload.get("token")),
            text(payload.get("tenant")),
            text(payload.get("site")),
            text(payload.get("wd")),
            text(payload.get("evidenceUrl")));
    if (n != 1) throw new ApiError(409, "conflict");
  }

  private boolean crawlPaused() {
    return Boolean.TRUE.equals(
        db.queryForObject(
            "SELECT paused FROM jobs.admin_controls WHERE key='crawl_scheduled'", Boolean.class));
  }

  private boolean retryEligible(long boardId) {
    var rows = db.queryForList("SELECT * FROM jobs.catalog_admin_boards WHERE id=?", boardId);
    if (rows.isEmpty()) return false;
    var row = rows.getFirst();
    if (!Boolean.TRUE.equals(row.get("enabled")) || Boolean.TRUE.equals(row.get("quarantined")))
      return false;
    if (text(row.get("platform")).isEmpty()) return false;
    return !Boolean.TRUE.equals(
        db.queryForObject(
            """
            SELECT EXISTS (
              SELECT 1 FROM jobs.staged_sources
              WHERE platform=? AND token=? AND tenant=? AND site=? AND status <> 'enrolled')
            """,
            Boolean.class,
            text(row.get("platform")),
            text(row.get("token")),
            text(row.get("tenant")),
            text(row.get("site"))));
  }

  private long insertRequest(String type, Long board, String reason) {
    db.execute("SELECT pg_advisory_xact_lock(832033)");
    Long id =
        db.queryForObject(
            """
            INSERT INTO jobs.crawl_control_requests(
              id, request_type, status, board_id, reason)
            OVERRIDING SYSTEM VALUE
            SELECT COALESCE(MAX(id), 0) + 1, ?, 'queued', ?, ?
            FROM jobs.crawl_control_requests
            RETURNING id
            """,
            Long.class,
            type,
            board,
            reason);
    if (id == null) throw new ApiError(409, "conflict");
    return id;
  }

  private long insertStaged(CatalogLinks.Staged staged, String reason) {
    db.execute("SELECT pg_advisory_xact_lock(832032)");
    Long id =
        db.queryForObject(
            """
            INSERT INTO jobs.staged_sources(
              id, company, domain, platform, token, tenant, site, wd, evidence_url, reason)
            OVERRIDING SYSTEM VALUE
            SELECT COALESCE(MAX(id), 0) + 1, ?, ?, ?, ?, ?, ?, ?, ?, ?
            FROM jobs.staged_sources
            RETURNING id
            """,
            Long.class,
            staged.company(),
            staged.domain(),
            staged.platform(),
            staged.token(),
            staged.tenant(),
            staged.site(),
            staged.wd(),
            staged.evidenceUrl(),
            reason);
    if (id == null) throw new ApiError(409, "conflict");
    return id;
  }

  private void writeHidden(long jobId, boolean hidden, String reason, Timestamp at) {
    db.update(
        """
        INSERT INTO jobs.job_moderation(job_id, hidden, reason, changed_at)
        VALUES (?,?,?,?)
        ON CONFLICT (job_id) DO UPDATE
          SET hidden=EXCLUDED.hidden, reason=EXCLUDED.reason, changed_at=EXCLUDED.changed_at
        """,
        jobId,
        hidden,
        reason,
        at);
  }

  private void writeQuarantine(long boardId, boolean active, String reason, Timestamp at) {
    if (active) {
      db.update(
          """
          INSERT INTO jobs.board_quarantine(board_id, active, reason, quarantined_at, released_at)
          VALUES (?, true, ?, ?, NULL)
          ON CONFLICT (board_id) DO UPDATE
            SET active=true, reason=EXCLUDED.reason, quarantined_at=EXCLUDED.quarantined_at,
                released_at=NULL
          """,
          boardId,
          reason,
          at);
      return;
    }
    db.update(
        """
        INSERT INTO jobs.board_quarantine(board_id, active, reason, quarantined_at, released_at)
        VALUES (?, false, ?, ?, ?)
        ON CONFLICT (board_id) DO UPDATE
          SET active=false, reason=EXCLUDED.reason, released_at=EXCLUDED.released_at
        """,
        boardId,
        reason,
        at,
        at);
  }

  private boolean targetsExist(String action, List<Long> targets) {
    String table =
        action.equals("hide") || action.equals("restore")
            ? "jobs.catalog_admin_jobs"
            : "jobs.catalog_admin_boards";
    String marks = String.join(",", java.util.Collections.nCopies(targets.size(), "?"));
    Integer found =
        db.queryForObject(
            "SELECT count(*) FROM " + table + " WHERE id IN (" + marks + ")",
            Integer.class,
            targets.toArray());
    return found != null && found == targets.size();
  }

  private List<Map<String, Object>> sources(long jobId) {
    return db.queryForList("SELECT * FROM jobs.catalog_admin_sources WHERE job_id=?", jobId);
  }

  private long requireJob(AdminContext ctx, String raw, String reason, String action) {
    long id = longOrFail(ctx, raw, reason, action, "job");
    if (db.queryForList("SELECT id FROM jobs.catalog_admin_jobs WHERE id=?", id).isEmpty())
      failed(ctx, action, "job", raw, reason);
    return id;
  }

  private long requireBoard(AdminContext ctx, String raw, String reason, String action) {
    long id = longOrFail(ctx, raw, reason, action, "board");
    if (db.queryForList("SELECT id FROM jobs.catalog_admin_boards WHERE id=?", id).isEmpty())
      failed(ctx, action, "board", raw, reason);
    return id;
  }

  private UUID queue(AdminContext ctx, String type, Map<String, Object> payload) {
    String canonical;
    try {
      canonical = json.writeValueAsString(payload);
    } catch (Exception e) {
      throw new ApiError(422, "invalid");
    }
    UUID id = UUID.randomUUID();
    db.update(
        """
        INSERT INTO jobs.admin_approvals(
          id, type, payload, payload_sha256, status, proposed_by, expires_at)
        VALUES (?, ?, CAST(? AS jsonb), ?, 'pending', ?, ?)
        """,
        id,
        type,
        canonical,
        sha256(canonical),
        ctx.accountId(),
        Timestamp.from(accounts.clock.instant().plus(Duration.ofDays(7))));
    return id;
  }

  private List<Map<String, Object>> runItems(List<Map<String, Object>> runs) {
    if (runs.isEmpty()) return List.of();
    String marks = String.join(",", java.util.Collections.nCopies(runs.size(), "?"));
    var failures =
        db.queryForList(
            """
            SELECT rb.run_id, rb.company, rb.platform, rb.board, rb.reason, b.id AS board_id
            FROM jobs.crawl_run_boards rb
            LEFT JOIN jobs.catalog_admin_boards b
              ON b.platform = rb.platform
             AND rb.board IN (b.token, b.tenant, b.tenant || '/' || b.site, b.token || '/' || b.site)
            WHERE rb.outcome='failed' AND rb.run_id IN (
            """
                + marks
                + ")",
            runs.stream().map(row -> row.get("id")).toArray());
    var byRun = new LinkedHashMap<Long, List<Map<String, Object>>>();
    for (var failure : failures) {
      long runId = AdminRows.num(failure.get("run_id"));
      var item = new LinkedHashMap<String, Object>();
      item.put(
          "boardId",
          failure.get("board_id") == null ? null : AdminRows.num(failure.get("board_id")));
      item.put("boardName", text(failure.get("company")) + " " + text(failure.get("board")));
      item.put("reason", failure.get("reason"));
      byRun.computeIfAbsent(runId, key -> new ArrayList<>()).add(item);
    }
    return runs.stream()
        .map(
            row -> {
              Map<String, Object> item = new LinkedHashMap<>();
              long id = AdminRows.num(row.get("id"));
              item.put("id", id);
              item.put("startedAt", stamp(row.get("started_at")));
              item.put("finishedAt", stamp(row.get("finished_at")));
              item.put("status", runStatus(row));
              item.put("boardsOk", num(row.get("boards_ok")) + num(row.get("boards_not_modified")));
              item.put("boardsFailed", num(row.get("boards_failed")));
              var published = new LinkedHashMap<String, Object>();
              published.put("new", num(row.get("jobs_new")));
              published.put("updated", num(row.get("jobs_updated")));
              published.put("closed", num(row.get("jobs_expired")));
              item.put("published", published);
              item.put("failures", byRun.getOrDefault(id, List.of()));
              return item;
            })
        .toList();
  }

  private static String runStatus(Map<String, Object> row) {
    if (row.get("finished_at") == null) return "running";
    if (Boolean.TRUE.equals(row.get("partial"))) return "partial";
    if (!text(row.get("error")).isEmpty()) return "failed";
    return "ok";
  }

  private static Map<String, Object> jobItem(Map<String, Object> row) {
    var item = new LinkedHashMap<String, Object>();
    item.put("id", AdminRows.num(row.get("id")));
    item.put("title", row.get("title"));
    item.put("company", row.get("company"));
    item.put("board", row.get("board_platform"));
    item.put("state", jobState(row));
    item.put("publicationReason", row.get("publication_reason"));
    if ("role_table".equals(row.get("publication_reason"))) {
      item.put("publicationRoles", row.get("publication_roles"));
      item.put("publicationLead", row.get("publication_lead"));
    }
    return item;
  }

  private static String jobState(Map<String, Object> row) {
    if (Boolean.TRUE.equals(row.get("hidden"))) return "hidden";
    if (Boolean.TRUE.equals(row.get("quarantined"))) return "quarantined";
    if ("unpublished".equals(row.get("publication_reason"))) return "unpublished";
    if (Boolean.TRUE.equals(row.get("override_needs_review"))) return "needs_review";
    return "visible";
  }

  private static Map<String, Object> boardItem(Map<String, Object> row) {
    var item = new LinkedHashMap<String, Object>();
    item.put("id", AdminRows.num(row.get("id")));
    String name = text(row.get("token"));
    if (name.isEmpty()) name = text(row.get("tenant"));
    if (name.isEmpty()) name = text(row.get("company"));
    item.put("name", name);
    item.put("company", row.get("company"));
    item.put("platform", row.get("platform"));
    item.put(
        "state",
        Boolean.TRUE.equals(row.get("quarantined"))
            ? "quarantined"
            : Boolean.TRUE.equals(row.get("enabled")) ? "active" : "disabled");
    return item;
  }

  private static List<Map<String, Object>> evidence(List<Map<String, Object>> sources) {
    var items = new ArrayList<Map<String, Object>>();
    var seen = new LinkedHashSet<String>();
    for (var source : sources) {
      addLink(
          items,
          seen,
          "Apply link (" + source.get("platform") + ")",
          text(source.get("apply_url")));
      addLink(
          items,
          seen,
          "Board (" + source.get("platform") + ")",
          CatalogLinks.boardUrl(
              text(source.get("platform")),
              text(source.get("token")),
              text(source.get("tenant")),
              text(source.get("site")),
              text(source.get("wd"))));
      if (items.size() >= 20) break;
    }
    return items;
  }

  private static List<Map<String, Object>> verification(Map<String, Object> row) {
    var items = new ArrayList<Map<String, Object>>();
    addLink(
        items,
        new LinkedHashSet<>(),
        "Board (" + row.get("platform") + ")",
        CatalogLinks.boardUrl(
            text(row.get("platform")),
            text(row.get("token")),
            text(row.get("tenant")),
            text(row.get("site")),
            text(row.get("wd"))));
    return items;
  }

  private static void addLink(
      List<Map<String, Object>> items, LinkedHashSet<String> seen, String label, String url) {
    if (items.size() >= 20 || url == null || CatalogLinks.https(url) == null || !seen.add(url))
      return;
    var item = new LinkedHashMap<String, Object>();
    item.put("label", label);
    item.put("url", url);
    items.add(item);
  }

  private static Map<String, Object> moderation(Map<String, Object> row) {
    if (row.get("moderation_reason") == null && !Boolean.TRUE.equals(row.get("hidden")))
      return null;
    var item = new LinkedHashMap<String, Object>();
    item.put("hidden", Boolean.TRUE.equals(row.get("hidden")));
    item.put("reason", row.get("moderation_reason"));
    item.put("changedAt", stamp(row.get("moderation_at")));
    return item;
  }

  private static Map<String, Object> override(Map<String, Object> row) {
    if (row.get("override_url") == null) return null;
    var item = new LinkedHashMap<String, Object>();
    item.put("url", row.get("override_url"));
    item.put("evidenceUrl", row.get("override_evidence_url"));
    item.put("needsReview", Boolean.TRUE.equals(row.get("override_needs_review")));
    item.put("sourceApplyUrl", row.get("override_source_apply_url"));
    return item;
  }

  private static Map<String, Object> reportItem(Map<String, Object> row) {
    var item = new LinkedHashMap<String, Object>();
    item.put("id", row.get("id").toString());
    item.put("jobId", AdminRows.num(row.get("job_id")));
    item.put("reason", row.get("reason"));
    item.put("status", row.get("status"));
    item.put("note", row.get("note"));
    item.put("resolution", row.get("resolution"));
    return item;
  }

  private static Map<String, Object> stagedItem(Map<String, Object> row) {
    var item = new LinkedHashMap<String, Object>();
    item.put("id", AdminRows.num(row.get("id")));
    item.put("company", row.get("company"));
    item.put("platform", row.get("platform"));
    item.put(
        "url",
        CatalogLinks.boardUrl(
            text(row.get("platform")),
            text(row.get("token")),
            text(row.get("tenant")),
            text(row.get("site")),
            text(row.get("wd"))));
    item.put("evidenceUrl", row.get("evidence_url"));
    item.put("status", row.get("status"));
    return item;
  }

  private static Map<String, Object> requestItem(Map<String, Object> row) {
    var item = new LinkedHashMap<String, Object>();
    item.put("id", AdminRows.num(row.get("id")));
    item.put("type", row.get("request_type"));
    item.put("boardId", row.get("board_id") == null ? null : AdminRows.num(row.get("board_id")));
    item.put("status", row.get("status"));
    item.put("reason", row.get("reason"));
    item.put("at", stamp(row.get("queued_at")));
    return item;
  }

  private static Map<String, Object> failure(Map<String, Object> row) {
    var item = new LinkedHashMap<String, Object>();
    item.put("boardName", row.get("board"));
    item.put("reason", row.get("reason"));
    item.put("outcome", row.get("outcome"));
    return item;
  }

  private static String stateSql(String state) {
    if (state == null) return "";
    return switch (state) {
      case "hidden" -> " AND hidden";
      case "visible" -> " AND publication_reason <> 'unpublished'";
      case "unpublished" ->
          " AND publication_reason = 'unpublished' AND NOT hidden AND NOT quarantined";
      case "quarantined" -> " AND quarantined";
      case "needs_review" -> " AND override_needs_review";
      default -> {
        throw new ApiError(422, "invalid");
      }
    };
  }

  private static List<Long> targetIds(Object raw) {
    if (!(raw instanceof List<?> list) || list.isEmpty() || list.size() > 500) return null;
    var ids = new ArrayList<Long>();
    var seen = new LinkedHashSet<Long>();
    for (Object item : list) {
      Long id = positive(item);
      if (id == null || !seen.add(id)) return null;
      ids.add(id);
    }
    return ids;
  }

  private static Long positive(Object item) {
    if (item instanceof Number number) {
      long value = number.longValue();
      if (number.doubleValue() != value || value <= 0) return null;
      return value;
    }
    String text = item == null ? "" : item.toString().strip();
    if (!text.matches("[1-9][0-9]{0,17}")) return null;
    return Long.parseLong(text);
  }

  private static long cursor(String raw) {
    if (raw == null || raw.isBlank()) return Long.MAX_VALUE;
    if (!raw.matches("[1-9][0-9]{0,17}")) throw new ApiError(422, "invalid");
    return Long.parseLong(raw);
  }

  private static long longId(String raw) {
    if (raw == null || !raw.matches("[1-9][0-9]{0,17}")) throw new ApiError(422, "invalid");
    return Long.parseLong(raw);
  }

  private long longOrFail(AdminContext ctx, String raw, String reason, String action, String type) {
    try {
      return longId(raw);
    } catch (ApiError e) {
      failed(ctx, action, type, raw, reason);
      return 0;
    }
  }

  private static void bound(String value, int max) {
    if (value.length() > max) throw new ApiError(422, "invalid");
  }

  private static int num(Object value) {
    return value == null ? 0 : (int) AdminRows.num(value);
  }

  private static String text(Object value) {
    return value == null ? "" : value.toString().strip();
  }

  private static String stamp(Object value) {
    if (value == null) return null;
    return AdminRows.instant(value).toString();
  }

  private static String hostOf(String url) {
    var uri = CatalogLinks.https(url);
    return uri == null ? "" : uri.getHost();
  }

  private static String sha256(String text) {
    try {
      return HexFormat.of()
          .formatHex(
              MessageDigest.getInstance("SHA-256").digest(text.getBytes(StandardCharsets.UTF_8)));
    } catch (Exception e) {
      throw new IllegalStateException("Digest unavailable");
    }
  }

  private static Map<String, Object> page(List<?> items, boolean more) {
    var body = new LinkedHashMap<String, Object>();
    body.put("items", items);
    body.put("next", more && !items.isEmpty() ? lastId(items.getLast()) : null);
    return body;
  }

  private static String lastId(Object item) {
    if (item instanceof Map<?, ?> map && map.get("id") != null) return map.get("id").toString();
    return null;
  }

  private void failed(AdminContext ctx, String action, String type, String id, String reason) {
    audit.terminal(ctx, action, type, id, reason, Map.of(), "failed");
    throw new ApiError(422, "invalid");
  }

  private void conflict(AdminContext ctx, String action, String type, String id, String reason) {
    audit.terminal(ctx, action, type, id, reason, Map.of(), "failed");
    throw new ApiError(409, "conflict");
  }

  private void limited(AdminContext ctx, String action, String type, String id, String reason) {
    audit.terminal(ctx, action, type, id, reason, Map.of(), "failed");
    throw new ApiError(429, "rate_limited", 60);
  }
}

@Component
class CatalogBulkExecutor implements ApprovalExecutor {
  private final AdminCatalog catalog;

  CatalogBulkExecutor(AdminCatalog catalog) {
    this.catalog = catalog;
  }

  public String type() {
    return "catalog_bulk_change";
  }

  public void execute(Map<String, Object> payload, Timestamp now) {
    catalog.applyApprovedBulk(payload, now);
  }
}

@Component
class BoardEnrollmentExecutor implements ApprovalExecutor {
  private final AdminCatalog catalog;
  private final JdbcTemplate db;

  BoardEnrollmentExecutor(AdminCatalog catalog, JdbcTemplate db) {
    this.catalog = catalog;
    this.db = db;
  }

  public String type() {
    return "board_enrollment";
  }

  public void execute(Map<String, Object> payload, Timestamp now) {
    catalog.enrollApproved(payload, now);
  }

  /**
   * Reject does not enroll. The staged row returns to rejected so the crawler keeps skipping it.
   * {@code EnsureBoard} stays on the crawler; this executor only records the decision.
   */
  void reject(Map<String, Object> payload) {
    Object raw = payload.get("stagedSourceId");
    if (raw == null) return;
    long id;
    try {
      id = raw instanceof Number number ? number.longValue() : Long.parseLong(raw.toString());
    } catch (Exception e) {
      return;
    }
    db.update(
        "UPDATE jobs.staged_sources SET status='rejected' WHERE id=? AND status='submitted'", id);
  }
}
