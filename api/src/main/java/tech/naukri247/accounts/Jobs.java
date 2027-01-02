package tech.naukri247.accounts;

import java.io.ByteArrayInputStream;
import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.sql.Array;
import java.sql.ResultSet;
import java.sql.SQLException;
import java.time.*;
import java.util.*;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.atomic.AtomicInteger;
import java.util.regex.Pattern;
import java.util.zip.GZIPInputStream;
import javax.sql.DataSource;
import org.springframework.beans.factory.ObjectProvider;
import org.springframework.dao.DataAccessException;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.jdbc.support.SqlArrayValue;
import org.springframework.stereotype.Service;
import org.springframework.transaction.TransactionDefinition;
import org.springframework.transaction.support.TransactionTemplate;

/**
 * Read-only jobs for signed-in users (D-068). Public reads use jobs.published_jobs,
 * jobs.catalog_status, jobs.catalog_activity, and jobs.published_matching_jobs. Staff catalog reads
 * use the separate catalog_admin views. This class does not read the underlying tables.
 */
@Service
public class Jobs {
  static final int PAGE = 20, LIST_PER_MINUTE = 60, DETAIL_PER_MINUTE = 120;
  static final int PREVIEW_PER_MINUTE = 60;

  /** Public preview (D-064): title and company from the published view, nothing else. */
  static final String PREVIEW_SQL = "SELECT title, company FROM jobs.published_jobs WHERE id=?";

  /** Landing totals. The age of the catalog is not a column of this view. */
  static final String STATS_COUNTS_SQL =
      "SELECT count(*), count(DISTINCT company),"
          + " count(*) FILTER (WHERE job_type='internship'),"
          + " count(*) FILTER (WHERE job_type='full-time')"
          + " FROM jobs.published_jobs";

  /** Migration 013: one timestamp, or null when no qualifying catalog pass is stored. */
  static final String CATALOG_REFRESHED_SQL = "SELECT refreshed_at FROM jobs.catalog_status";

  /**
   * One statement, so the hero counts, the qualifying sweep, and catalog activity share a snapshot.
   * The four counts are one aggregate over published jobs. live_until is already limited to an
   * unexpired lease. activity_at is independent of that sweep.
   */
  static final String HERO_SNAPSHOT_SQL =
      "SELECT c.jobs, c.companies, c.internships, c.full_time,"
          + " (SELECT refreshed_at FROM jobs.catalog_status),"
          + " a.activity_at, a.live_until"
          + " FROM ("
          + "SELECT count(*) AS jobs, count(DISTINCT company) AS companies,"
          + " count(*) FILTER (WHERE job_type='internship') AS internships,"
          + " count(*) FILTER (WHERE job_type='full-time') AS full_time"
          + " FROM jobs.published_jobs) c"
          + " CROSS JOIN jobs.catalog_activity a";

  static final int DESCRIPTION_LIMIT = 20_000;
  static final List<String> TYPES =
      List.of("full-time", "internship", "contract", "part-time", "apprenticeship");
  static final String NOT_STATED = "not-stated";
  static final List<String> DOMAINS = List.of("software_it", "hardware_electronics");
  static final String CARD_COLUMNS =
      "id,title,company,domains,locations,place_line,experience_min,experience_max,job_type,fresher_friendly,"
          + Publication.COLUMNS;
  static final String COLUMNS = CARD_COLUMNS + ",fresher_reason,last_checked_at,fresher_tier";

  /**
   * Detail-only projection from migrations 011 and 012. List and preview queries do not select
   * these. Suggested years are not a hard experience filter.
   */
  static final String FACT_COLUMNS =
      "pay_min,pay_max,pay_unit,pay_basis,stipend_min,stipend_max,stipend_unit,foreign_pay,suggested_min,suggested_max,suggested_label,"
          + "employer_numeric_experience,experience_months_min,experience_months_max,published_work_mode,work_mode_from_description";

  static final int MONEY_LIMIT = 1_000_000_000;
  static final Pattern FOREIGN_PAY = Pattern.compile("[A-Z]{3} \\d{4,12}(-\\d{4,12})?");

  final Accounts a;
  final JdbcTemplate read;
  final Map<String, long[]> windows = new ConcurrentHashMap<>();
  final PreviewLimiter previewLimits = new PreviewLimiter();

  /**
   * Public preview windows only. Signed-in list and detail reads use {@link #windows}. At most
   * {@link #CLIENTS} keys are stored. Each admit scans at most that many slots, then applies the
   * per-client cap and the overall minute budget.
   */
  static final class PreviewLimiter {
    static final int CLIENTS = 256;
    static final int TOTAL = 1_024;

    private long minute = Long.MIN_VALUE;
    private int total;
    private final String[] keys = new String[CLIENTS];
    private final int[] counts = new int[CLIENTS];

    void admit(String client, long epochSecond) {
      long nowMinute = Math.floorDiv(epochSecond, 60);
      int retry = 60 - Math.floorMod(epochSecond, 60);
      synchronized (this) {
        if (minute != nowMinute) {
          minute = nowMinute;
          total = 0;
          Arrays.fill(keys, null);
          Arrays.fill(counts, 0);
        }
        if (total >= TOTAL) throw limited(retry);
        int slot = find(client);
        if (slot < 0) throw limited(retry);
        if (keys[slot] == null) {
          keys[slot] = client;
          counts[slot] = 0;
        }
        if (counts[slot] >= PREVIEW_PER_MINUTE) throw limited(retry);
        counts[slot]++;
        total++;
      }
    }

    /** First empty or matching slot in the probe. -1 when every slot is another client. */
    private int find(String client) {
      int home = Math.floorMod(client.hashCode(), CLIENTS);
      for (int n = 0; n < CLIENTS; n++) {
        int i = home + n;
        if (i >= CLIENTS) i -= CLIENTS;
        if (keys[i] == null || keys[i].equals(client)) return i;
      }
      return -1;
    }

    int stored() {
      synchronized (this) {
        int n = 0;
        for (String key : keys) if (key != null) n++;
        return n;
      }
    }

    private static ApiError limited(int retry) {
      return new ApiError(429, "too_many_searches", retry);
    }
  }

  private final TransactionTemplate browse;
  private final TransactionTemplate optionalBrowse;

  @org.springframework.beans.factory.annotation.Value("${NAUKRI247_PREPARED_ORDER:on}")
  private String preparedOrder;

  private final ObjectProvider<MatchingJobsRead> matching;

  Jobs(Accounts a, DataSource dataSource, ObjectProvider<MatchingJobsRead> matching) {
    this.matching = matching;
    browse = new TransactionTemplate(a.tx.getTransactionManager());
    optionalBrowse = new TransactionTemplate(a.tx.getTransactionManager());
    optionalBrowse.setPropagationBehavior(TransactionDefinition.PROPAGATION_NESTED);
    browse.setReadOnly(true);
    browse.setIsolationLevel(TransactionDefinition.ISOLATION_REPEATABLE_READ);
    this.a = a;
    this.read = new JdbcTemplate(dataSource);
    read.setQueryTimeout(3);
  }

  /**
   * Aggregate totals for the landing page (D-069). updatedAt is the last qualifying catalog
   * refresh. activityAt is the newest committed catalog change. liveUntil is the latest lease
   * expiry still in the future at read time. Null means that signal is unknown.
   */
  record Stats(
      long jobs,
      long companies,
      long internships,
      long fullTime,
      Instant updatedAt,
      Instant activityAt,
      Instant liveUntil,
      Instant cachedAt) {}

  static LocalDate istDay(Instant at) {
    return LocalDate.ofInstant(at, ZoneId.of("Asia/Kolkata"));
  }

  /** Short enough that a visible homepage sees a lease start or finish within about a minute. */
  static final Duration STATS_TTL = Duration.ofSeconds(15);

  volatile Stats stats;

  /** Concurrent cache misses share one refresh. */
  private final Object statsRefresh = new Object();

  static final AtomicInteger heroSnapshotReads = new AtomicInteger();

  Map<String, Object> stats() {
    Stats current = stats;
    Instant now = a.clock.instant();
    if (needsStatsRefresh(current, now)) {
      synchronized (statsRefresh) {
        current = stats;
        now = a.clock.instant();
        if (needsStatsRefresh(current, now)) {
          heroSnapshotReads.incrementAndGet();
          try {
            current = heroSnapshot(now);
            stats = current;
          } catch (RuntimeException e) {
            if (missingCatalogActivity(e)) {
              try {
                current = legacySnapshot(now);
                stats = current;
              } catch (RuntimeException again) {
                if (!sameDayStats(current, now)) throw again;
              }
            } else if (!sameDayStats(current, now)) {
              // Yesterday's totals are not a fresh response after midnight.
              throw e;
            }
          }
        }
      }
    }
    return statsJson(current, now);
  }

  private static boolean needsStatsRefresh(Stats current, Instant now) {
    if (current == null || !istDay(current.cachedAt()).equals(istDay(now))) return true;
    return current.cachedAt().plus(STATS_TTL).isBefore(now);
  }

  /** A failed refresh may repeat today's totals. A previous IST day's snapshot may not. */
  private static boolean sameDayStats(Stats current, Instant now) {
    return current != null && istDay(current.cachedAt()).equals(istDay(now));
  }

  private Stats heroSnapshot(Instant now) {
    return read.queryForObject(
        HERO_SNAPSHOT_SQL,
        (rs, n) ->
            new Stats(
                rs.getLong(1),
                rs.getLong(2),
                rs.getLong(3),
                rs.getLong(4),
                instant(rs, 5),
                instant(rs, 6),
                instant(rs, 7),
                now));
  }

  /** Databases that have not applied migration 028 still serve counts and the qualifying sweep. */
  private Stats legacySnapshot(Instant now) {
    var counts =
        read.queryForObject(
            STATS_COUNTS_SQL,
            (rs, n) ->
                new Stats(
                    rs.getLong(1),
                    rs.getLong(2),
                    rs.getLong(3),
                    rs.getLong(4),
                    null,
                    null,
                    null,
                    now));
    // query() keeps a SQL NULL. queryForObject treats a null mapping as no row.
    var refreshed =
        read.query(
            CATALOG_REFRESHED_SQL,
            (rs, n) -> {
              var at = rs.getObject(1, OffsetDateTime.class);
              return at == null ? null : at.toInstant();
            });
    return new Stats(
        counts.jobs(),
        counts.companies(),
        counts.internships(),
        counts.fullTime(),
        refreshed.isEmpty() ? null : refreshed.getFirst(),
        null,
        null,
        now);
  }

  private static Instant instant(ResultSet rs, int column) throws SQLException {
    var at = rs.getObject(column, OffsetDateTime.class);
    return at == null ? null : at.toInstant();
  }

  /**
   * A cached payload must not keep the badge on after the lease timestamp. The check uses the
   * request clock, not the age of the cache entry.
   */
  private static Map<String, Object> statsJson(Stats current, Instant now) {
    Instant live = current.liveUntil();
    if (live != null && !live.isAfter(now)) live = null;
    var out = new LinkedHashMap<String, Object>();
    out.put("jobs", current.jobs());
    out.put("companies", current.companies());
    out.put("internships", current.internships());
    out.put("fullTime", current.fullTime());
    out.put("updatedAt", current.updatedAt() == null ? null : current.updatedAt().toString());
    out.put("activityAt", current.activityAt() == null ? null : current.activityAt().toString());
    out.put("liveUntil", live == null ? null : live.toString());
    return out;
  }

  private static boolean missingCatalogActivity(Throwable err) {
    for (Throwable cause = err; cause != null; cause = cause.getCause()) {
      if (cause instanceof SQLException sql) {
        String state = sql.getSQLState();
        String message = sql.getMessage() == null ? "" : sql.getMessage();
        if ("42P01".equals(state) && message.contains("catalog_activity")) return true;
        if ("42703".equals(state) && message.contains("catalog_activity")) return true;
      }
    }
    return false;
  }

  record Cursor(long order, long id) {
    static Cursor parse(String raw) {
      if (raw == null) return null;
      if (!raw.matches("-?[0-9]{1,17}_[0-9]{1,18}")) throw new ApiError(400, "invalid_cursor");
      String[] parts = raw.split("_");
      long key = Long.parseLong(parts[0]);
      // Old listed-time boundaries cannot be translated after reclassification. Restart.
      return key < Publication.VERSION ? null : new Cursor(key, Long.parseLong(parts[1]));
    }

    String text() {
      return order + "_" + id;
    }
  }

  record Query(
      List<String> terms,
      String field,
      Integer min,
      Integer max,
      boolean unknown,
      String fresher,
      List<String> types,
      Cursor after,
      Cursor before) {}

  record Row(Map<String, Object> json, Cursor cursor) {}

  record Text(String value, boolean truncated) {}

  /** A complete, active session whose first-sign-in profile prompt was answered. */
  long user(String raw) {
    return a.transaction(
        () -> {
          long id = a.session(raw, true).user().id();
          Boolean answered =
              a.db.queryForObject(
                  "SELECT profile_prompt_ack_at IS NOT NULL FROM app.users WHERE id=?",
                  Boolean.class,
                  id);
          if (!Boolean.TRUE.equals(answered)) throw new ApiError(409, "profile_prompt");
          return id;
        });
  }

  /** A simple per-user fixed one-minute window. In memory: one API process serves the site. */
  void admit(String key, int limit) {
    long now = a.clock.instant().getEpochSecond(), minute = Math.floorDiv(now, 60);
    if (windows.size() > 20_000) windows.values().removeIf(w -> w[0] != minute);
    long[] window =
        windows.compute(
            key,
            (k, old) ->
                old == null || old[0] != minute
                    ? new long[] {minute, 1}
                    : new long[] {minute, old[1] + 1});
    if (window[1] > limit)
      throw new ApiError(429, "too_many_searches", 60 - Math.floorMod(now, 60));
  }

  static Integer years(String raw) {
    if (raw == null || raw.isEmpty()) return null;
    if (!raw.matches("0|[1-9][0-9]?") || Integer.parseInt(raw) > 60)
      throw new ApiError(400, "invalid_experience");
    return Integer.parseInt(raw);
  }

  static Query query(
      String q,
      String field,
      String ymin,
      String ymax,
      String unknown,
      String fresher,
      List<String> types,
      String after,
      String before) {
    String text = q == null ? "" : q.strip();
    if (text.length() > 200) throw new ApiError(400, "invalid_text");
    List<String> terms =
        text.isEmpty()
            ? List.of()
            : Arrays.stream(text.toLowerCase(Locale.ROOT).split("\\s+")).limit(8).toList();
    String domain = field == null || field.isEmpty() || field.equals("all") ? null : field;
    if (domain != null && !DOMAINS.contains(domain)) throw new ApiError(400, "invalid_field");
    Integer min = years(ymin), max = years(ymax);
    if (min != null && max != null && min > max) throw new ApiError(400, "experience_order");
    if (unknown != null && !unknown.equals("0") && !unknown.equals("1"))
      throw new ApiError(400, "invalid_unknown");
    if (fresher != null && !Set.of("0", "1", "early").contains(fresher))
      throw new ApiError(400, "invalid_fresher");
    List<String> wanted = types == null ? List.of() : List.copyOf(new LinkedHashSet<>(types));
    if (wanted.size() > 6
        || wanted.stream().anyMatch(t -> !TYPES.contains(t) && !t.equals(NOT_STATED)))
      throw new ApiError(400, "invalid_type");
    if (after != null && before != null) throw new ApiError(400, "invalid_cursor");
    return new Query(
        terms,
        domain,
        min,
        max,
        !"0".equals(unknown),
        fresher,
        wanted,
        Cursor.parse(after),
        Cursor.parse(before));
  }

  record ListPage(List<Row> rows, long total, long openingTotal, String next, String prev) {
    Map<String, Object> response() {
      var out = new LinkedHashMap<String, Object>();
      out.put("jobs", rows.stream().map(Row::json).toList());
      out.put("total", total);
      if (total != openingTotal) out.put("openingTotal", openingTotal);
      out.put("next", next);
      out.put("prev", prev);
      return out;
    }
  }

  // A surviving sibling may sort after an already issued boundary if the card closes.
  // Keep the wire cursor unchanged. Bind a bounded, short-lived hint to that account,
  // filter and direction. Old links and evicted hints still use the original keyset.
  private record History(Instant until, long[] ids) {}

  private final SequencedMap<String, History> continuations = new LinkedHashMap<>();

  private synchronized Set<Long> history(String key) {
    var seen = new LinkedHashSet<Long>();
    History previous = continuations.get(key);
    if (previous != null && previous.until.isAfter(a.clock.instant()))
      for (long id : previous.ids) seen.add(id);
    return seen;
  }

  private synchronized void remember(String key, Set<Long> seen) {
    continuations.remove(key);
    if (seen.isEmpty() || seen.size() > 10000) return;
    if (continuations.size() >= 128) continuations.pollFirstEntry();
    continuations.put(
        key,
        new History(
            a.clock.instant().plus(MatchingJobs.TTL),
            seen.stream().mapToLong(Long::longValue).toArray()));
  }

  private enum OrderPath {
    PREPARED,
    READY,
    ORDINARY
  }

  private record BrowseResult(ListPage page, OrderPath path, boolean regroup, boolean individual) {}

  record BrowseCounts(
      long prepared, long ready, long ordinary, long errors, long regroup, long individual) {}

  private final UUID browseInstance = UUID.randomUUID();
  private long preparedLists, readyLists, ordinaryLists, failedLists, regroups, individualLists;

  synchronized BrowseCounts browseCounts() {
    return new BrowseCounts(
        preparedLists, readyLists, ordinaryLists, failedLists, regroups, individualLists);
  }

  private synchronized void recordBrowse(BrowseResult result) {
    if (result == null) {
      failedLists++;
      return;
    }
    switch (result.path()) {
      case PREPARED -> preparedLists++;
      case READY -> readyLists++;
      case ORDINARY -> ordinaryLists++;
    }
    if (result.regroup()) regroups++;
    if (result.individual()) individualLists++;
  }

  @org.springframework.scheduling.annotation.Scheduled(fixedDelayString = "PT1M")
  void logBrowseCounts() {
    var counts = browseCounts();
    org.slf4j.LoggerFactory.getLogger(Jobs.class)
        .info(
            "browse_counts instance={} prepared={} ready={} ordinary={} errors={} regroup={}"
                + " individual={}",
            browseInstance,
            counts.prepared(),
            counts.ready(),
            counts.ordinary(),
            counts.errors(),
            counts.regroup(),
            counts.individual());
  }

  ListPage list(long user, Query q) {
    admit("list:" + user, LIST_PER_MINUTE);
    BrowseResult result = null;
    try {
      result = browse.execute(status -> listSnapshot(user, q));
      return result.page();
    } finally {
      recordBrowse(result);
    }
  }

  // Recheck missing ready IDs against open jobs only. Matching also
  // normalizes ambiguous or out-of-range years to NULL. Recheck only those exceptions
  // through the public card view. A failed predicate is distinct from an absent ID.
  private static String matches(boolean ready, Query q, String where, List<Object> args) {
    // With no catalog predicates the date companion already has every browse ID,
    // so only the account exclusion remains.
    if (where.equals(" WHERE " + Tracker.visibleJob("published_jobs.id")))
      return "SELECT * FROM keys published_jobs" + where;
    if (!ready)
      return "WITH filtered AS MATERIALIZED (SELECT id FROM jobs.published_jobs"
          + where
          + ") SELECT k.* FROM keys k JOIN filtered USING (id)";
    boolean years = q.min() != null || q.max() != null || !q.unknown();
    args.addAll(new ArrayList<>(args));
    return """
    SELECT k.* FROM keys k LEFT JOIN (
      SELECT id, (%s) IS TRUE AS keep%s
      FROM jobs.published_ready_matching_jobs published_jobs OFFSET 0
    ) r USING(id)
    WHERE CASE WHEN r.id IS NULL%s THEN EXISTS (
      SELECT FROM (SELECT * FROM jobs.published_jobs WHERE id=k.id LIMIT 1) published_jobs%s
    ) ELSE r.keep END
    """
        .formatted(
            where.substring(" WHERE ".length()),
            years ? ", experience_min IS NULL OR experience_max IS NULL AS uncertain" : "",
            years ? " OR r.uncertain" : "",
            where);
  }

  private static final String TERM =
      "concat_ws(chr(10),title,company,array_to_string(locations,chr(10))) ILIKE ? ESCAPE '!'";

  // PostgreSQL resolves and checks every referenced column even in a zero-row projection.
  // Keep the complete 056 dependency list here, independent of the user's active filters.
  private static final String PREPARED_GATE =
      """
      SELECT complete FROM jobs.published_browse_status WHERE live_regroup IS NOT NULL
        AND NOT EXISTS (
          SELECT id,title,company,locations,domains,experience_min,experience_max,fresher_tier,
                 job_type,publication_order,verified,discovered,search_text,group_id,members
          FROM jobs.published_browse_order CROSS JOIN jobs.published_browse_openings
          WHERE false
        )
      """;

  private BrowseResult listSnapshot(long user, Query q) {
    // The public barriers and point lookups create a large expression tree. Avoid
    // compiling it for a single page. The setting expires with this transaction.
    read.execute("SET LOCAL jit = off");
    var where = new StringBuilder(" WHERE ").append(Tracker.visibleJob("published_jobs.id"));
    var args = new ArrayList<Object>();
    args.add(user);
    for (String term : q.terms()) {
      where.append(" AND ").append(TERM);
      args.add("%" + term.replace("!", "!!").replace("%", "!%").replace("_", "!_") + "%");
    }
    if (q.field() != null) {
      where.append(" AND domains @> ARRAY[?::text]");
      args.add(q.field());
    }
    String unknown = "(experience_min IS NULL AND experience_max IS NULL)";
    if (q.min() != null || q.max() != null) {
      // Same rule as the saved list: stated years overlap the range; open ends stay open.
      where.append(
          " AND (("
              + unknown
              + " AND ?) OR (NOT "
              + unknown
              + " AND NOT (experience_min IS NOT NULL AND experience_max IS NOT NULL AND"
              + " experience_min > experience_max) AND COALESCE(experience_min,-32768) <= ? AND ?"
              + " <= COALESCE(experience_max,32767)))");
      args.add(q.unknown());
      args.add(q.max() == null ? 32767 : q.max());
      args.add(q.min() == null ? -32768 : q.min());
    } else if (!q.unknown()) where.append(" AND NOT ").append(unknown);
    if ("1".equals(q.fresher())) where.append(" AND fresher_tier = 'fresher'");
    if ("early".equals(q.fresher())) where.append(" AND fresher_tier IS NOT NULL");
    if (!q.types().isEmpty()) {
      var parts = new ArrayList<String>();
      var known = q.types().stream().filter(TYPES::contains).toList();
      if (!known.isEmpty()) {
        parts.add("job_type IN (" + String.join(",", Collections.nCopies(known.size(), "?")) + ")");
        args.addAll(known);
      }
      if (q.types().contains(NOT_STATED))
        parts.add(
            "job_type NOT IN ('full-time','internship','contract','part-time','apprenticeship')");
      where.append(" AND (").append(String.join(" OR ", parts)).append(")");
    }
    // The catalog and hold stamps can stay unchanged across a group split.
    // Read 051 inside the page statement, including on the fallback path.
    boolean groups =
        Boolean.TRUE.equals(
            browseProbe(
                """
                SELECT count(*)=2 FROM pg_attribute
                WHERE attrelid=to_regclass('jobs.published_openings')
                  AND attname IN ('members','group_id') AND NOT attisdropped
                  AND has_column_privilege(current_user,attrelid,attnum,'SELECT')
                """));
    String scope = a.crypto.mac("browse:" + where + ":" + Profiles.JSON.writeValueAsString(args));
    var seen =
        history(
            scope
                + ":"
                + (q.before() != null
                    ? "before:" + q.before().text()
                    : "after:" + (q.after() == null ? "" : q.after().text())));
    // A failed gate skips ready as well. A healthy but incomplete build retains MA-6.
    Boolean complete = "on".equals(preparedOrder) ? browseProbe(PREPARED_GATE) : Boolean.FALSE;
    if (Boolean.TRUE.equals(complete)) {
      try {
        var page =
            optionalBrowse.execute(
                status ->
                    readPage(
                        user, q, where.toString(), args, groups, scope, seen, OrderPath.PREPARED));
        if (page != null) return page;
      } catch (org.springframework.jdbc.BadSqlGrammarException
          | org.springframework.dao.PermissionDeniedDataAccessException unavailable) {
        // A lost prepared relation or grant must fall back with live membership.
      }
    }
    boolean ready =
        Boolean.FALSE.equals(complete)
            && !where.toString().equals(" WHERE " + Tracker.visibleJob("published_jobs.id"))
            && matching.getObject().readyForScan();
    return readPage(
        user,
        q,
        where.toString(),
        args,
        groups,
        scope,
        seen,
        ready ? OrderPath.READY : OrderPath.ORDINARY);
  }

  private Boolean browseProbe(String sql) {
    try {
      return optionalBrowse.execute(status -> read.queryForObject(sql, Boolean.class));
    } catch (DataAccessException unavailable) {
      // Distinguish a failed probe from a successful negative answer in the same snapshot.
      return null;
    }
  }

  private BrowseResult readPage(
      long user,
      Query q,
      String where,
      List<Object> args,
      boolean groups,
      String scope,
      Set<Long> seen,
      OrderPath path) {
    if (groups) {
      try {
        return optionalBrowse.execute(
            status -> browsePage(user, q, where, new ArrayList<>(args), true, scope, seen, path));
      } catch (DataAccessException groupRead) {
        if (path == OrderPath.PREPARED
            && (groupRead instanceof org.springframework.jdbc.BadSqlGrammarException
                || groupRead
                    instanceof org.springframework.dao.PermissionDeniedDataAccessException))
          throw groupRead;
        // PostgreSQL has rolled back the failed statement to its savepoint.
        // Retry once without membership. A failure of the list itself still escapes.
      }
    }
    return browsePage(user, q, where, new ArrayList<>(args), false, scope, seen, path);
  }

  private BrowseResult browsePage(
      long user,
      Query q,
      String where,
      List<Object> args,
      boolean groups,
      String scope,
      Set<Long> seen,
      OrderPath path) {
    boolean prepared = path == OrderPath.PREPARED;
    // The prepared branch has a private argument list. Bind literal substrings
    // after the user ID, leaving the escaped patterns intact for fallback.
    if (prepared) {
      for (int i = 0; i < q.terms().size(); i++) args.set(i + 1, q.terms().get(i));
    }
    String matches =
        prepared
            ? "SELECT id,publication_order,verified,discovered FROM jobs.published_browse_order"
                + " published_jobs"
                + where.replace(
                    TERM,
                    "strpos(coalesce(search_text,lower(concat_ws(chr(10),title,company,"
                        + "array_to_string(locations,chr(10))))),(SELECT lower(?)))>0")
            : matches(path == OrderPath.READY, q, where, args);
    args.add(user);
    String membership =
        groups
            ? "SELECT group_id AS family,unnest(members) AS id FROM jobs."
                + (prepared ? "published_browse_openings" : "published_openings")
            : "SELECT NULL::bigint AS family,NULL::bigint AS id WHERE false";
    args.add(OpeningGroups.ids(seen));
    String keyset = "", order = Publication.ORDER;
    Cursor cursor = q.after() != null ? q.after() : q.before();
    if (cursor != null) {
      keyset = " AND (publication_order,id) " + (q.after() != null ? "<" : ">") + " (?::bigint,?)";
      args.add(cursor.order());
      args.add(cursor.id());
      if (q.before() != null) order = " ORDER BY publication_order ASC, id ASC";
    }

    // A selective filter can make the planner rescan the entire date view per match.
    // Compute keys independently, then use equality on both views only for the window.
    // Anchor on the count so even an exhausted cursor returns the unpaged total.
    String cards =
        """
        CROSS JOIN LATERAL (
          SELECT title,company,domains,locations,place_line,experience_min,experience_max,job_type,
                 fresher_friendly,fresher_reason,last_checked_at,fresher_tier
          FROM jobs.published_jobs WHERE id=page.id LIMIT 1
        ) job
        CROSS JOIN LATERAL (
          SELECT %s FROM %s WHERE id=page.id LIMIT 1
        ) evidence
        """
            .formatted(Publication.COLUMNS, Publication.PROJECTION);
    String sql =
        """
        WITH %s matches AS MATERIALIZED (
          %s
        ), families AS MATERIALIZED (
          SELECT array_agg(id ORDER BY EXISTS (
            SELECT FROM app.applications a WHERE a.user_id=? AND a.job_id=m.id
          ) DESC,verified DESC NULLS LAST,discovered DESC,id) AS members
          FROM matches m JOIN (%s) g USING(id)
          GROUP BY family HAVING count(*)>1
        ), omitted AS MATERIALIZED (
          SELECT unnest(members[2:]) AS id FROM families
        ), page AS MATERIALIZED (
          SELECT id,publication_order FROM matches
          WHERE id NOT IN (SELECT id FROM omitted)
            AND id NOT IN (SELECT unnest(?::bigint[]))%s%s LIMIT %d
        )
        SELECT total,excluded,page.*,members,job.*,evidence.*%s
        FROM (SELECT count(*) AS total,(SELECT count(*) FROM omitted) AS excluded FROM matches) counts
        LEFT JOIN (
          page LEFT JOIN families ON members[1]=page.id
          %s
        ) ON true%s%s
        """
            .formatted(
                prepared ? "" : "keys AS MATERIALIZED (" + Publication.BROWSE_KEYS + "),",
                matches,
                membership,
                keyset,
                order,
                PAGE + 1,
                prepared && groups
                    ? ",(SELECT live_regroup FROM jobs.published_browse_status) AS live_regroup"
                    : "",
                cards,
                prepared ? " WHERE (SELECT complete FROM jobs.published_browse_status)" : "",
                order);
    return read.query(
        sql,
        rs -> {
          var rows = new ArrayList<Row>();
          var siblings = new HashMap<Long, List<Long>>();
          // Even an empty page has a counts row. Recheck availability in the page statement.
          if (!rs.next()) return null;
          boolean regroup = prepared && groups && rs.getBoolean("live_regroup");
          long total, excluded;
          do {
            total = rs.getLong("total");
            excluded = rs.getLong("excluded");
            if (rs.getObject("id") == null) continue;
            rows.add(new Row(card(rs), cursor(rs)));
            Array members = rs.getArray("members");
            if (members != null)
              siblings.put(rs.getLong("id"), List.of((Long[]) members.getArray()));
          } while (rs.next());
          return new BrowseResult(
              listPage(q, rows, total, excluded, siblings, scope, seen), path, regroup, !groups);
        },
        args.toArray());
  }

  private ListPage listPage(
      Query q,
      List<Row> rows,
      long openings,
      long excluded,
      Map<Long, List<Long>> groups,
      String scope,
      Set<Long> seen) {
    boolean more = rows.size() > PAGE;
    if (more) rows = new ArrayList<>(rows.subList(0, PAGE));
    if (q.before() != null) Collections.reverse(rows);
    String next = null, prev = null;
    if (!rows.isEmpty()) {
      if (q.before() != null) {
        next = rows.getLast().cursor().text();
        prev = more ? rows.getFirst().cursor().text() : null;
      } else {
        next = more ? rows.getLast().cursor().text() : null;
        prev = q.after() != null ? rows.getFirst().cursor().text() : null;
      }
    }
    for (var row : rows) {
      var members = groups.getOrDefault(row.cursor.id, List.of());
      if (members.size() > 1) {
        row.json.put("openingCount", members.size());
        seen.addAll(members);
      }
    }
    if (q.before() == null && next != null) remember(scope + ":after:" + next, seen);
    if (q.before() != null && prev != null) remember(scope + ":before:" + prev, seen);
    return new ListPage(rows, openings - excluded, openings, next, prev);
  }

  /**
   * Signed-out single-job preview (D-064). No session. The statement reads only title and company;
   * a non-numeric slug still queries id 0 so a broken read is a 503, not a 404.
   */
  Map<String, Object> preview(String slug, String client) {
    String key = client == null ? "" : client.strip();
    if (key.isEmpty()) key = "unknown";
    if (key.length() > 80) key = key.substring(0, 80);
    previewLimits.admit(key, a.clock.instant().getEpochSecond());
    long id = slug != null && slug.matches("[1-9][0-9]{0,17}") ? Long.parseLong(slug) : 0L;
    var rows =
        read.query(
            PREVIEW_SQL,
            (rs, i) -> {
              var out = new LinkedHashMap<String, Object>();
              out.put("title", clip(rs.getString("title"), 300, "Untitled role"));
              out.put("company", clip(rs.getString("company"), 200, "Company not stated"));
              return out;
            },
            id);
    if (rows.isEmpty()) throw new ApiError(404, "not_found");
    return rows.getFirst();
  }

  Map<String, Object> job(long user, String slug) {
    return job(user, slug, 0);
  }

  Map<String, Object> job(long user, String slug, int offset) {
    admit("detail:" + user, DETAIL_PER_MINUTE);
    // Always ask the view (id 0 never exists), so "not found" also proves the jobs read works.
    long id = slug != null && slug.matches("[1-9][0-9]{0,17}") ? Long.parseLong(slug) : 0L;
    var rows =
        read.query(
            "SELECT "
                + COLUMNS
                + ",apply_url,description,"
                + FACT_COLUMNS
                + " FROM jobs.published_jobs"
                + Publication.JOIN
                + " WHERE id=?",
            (rs, i) -> {
              var out = card(rs);
              String apply = rs.getString("apply_url");
              out.put("applyUrl", apply != null && apply.length() <= 2000 ? apply : "");
              Text text = description(rs.getBytes("description"));
              out.put("description", text.value());
              out.put("descriptionTruncated", text.truncated());
              facts(rs, out);
              return out;
            },
            id);
    if (rows.isEmpty()) throw new ApiError(404, "not_found");
    var job = rows.getFirst();
    var groups =
        a.openings.load(
            read, null, id, " WHERE " + Tracker.visibleJob("published_jobs.id"), List.of(user));
    var members = groups.members(id);
    var destinations = new ArrayList<Map<String, Object>>();
    destinations.add(job);
    if (members.size() > 1 && offset < members.size()) {
      var batch = members.subList(offset, Math.min(offset + 10, members.size()));
      var links =
          read.query(
              "SELECT item.* FROM unnest(?::bigint[]) WITH ORDINALITY m(member_id,ord)"
                  + " CROSS JOIN LATERAL (SELECT id,apply_url,"
                  + Publication.COLUMNS
                  + " FROM jobs.published_jobs"
                  + Publication.JOIN
                  + " WHERE id=m.member_id LIMIT 1) item ORDER BY m.ord",
              (rs, i) -> {
                var item = new LinkedHashMap<String, Object>();
                item.put("id", Long.toString(rs.getLong("id")));
                String url = rs.getString("apply_url");
                item.put("applyUrl", url != null && url.length() <= 2000 ? url : "");
                item.put("publication", Publication.read(rs));
                var posted = rs.getObject("posting", OffsetDateTime.class);
                item.put("postedAt", posted == null ? null : posted.toInstant().toString());
                return item;
              },
              OpeningGroups.ids(batch));
      if (offset == 0) job.put("openingIds", members.stream().map(String::valueOf).toList());
      job.put("openingCount", members.size());
      job.put("openings", links);
      destinations.addAll(links);
    }
    markCareersPages(destinations);
    return job;
  }

  // One indexed lookup per returned ID in a single round trip. Match the published
  // URL too, since a crawl or an admin override can change it between statements.
  void markCareersPages(List<Map<String, Object>> rows) {
    var urls = new LinkedHashMap<Long, String>();
    for (var row : rows) {
      var url = (String) row.get("applyUrl");
      if (!url.isEmpty()) urls.put(detailId(row), url);
    }
    if (urls.isEmpty()) return;
    List<Long> matches;
    try {
      matches =
          read.queryForList(
              """
              SELECT id FROM unnest(?::bigint[],?::text[]) m(id,url)
              WHERE jobs.careers_page(id,url)
              """,
              Long.class,
              OpeningGroups.ids(urls.keySet()),
              new SqlArrayValue("text", urls.values().toArray()));
    } catch (DataAccessException unavailable) {
      // Optional during rollout or rollback. Never use a partial result.
      return;
    }
    for (var row : rows) {
      long id = detailId(row);
      if (matches.contains(id) && row.get("applyUrl").equals(urls.get(id))) {
        row.put("careersPage", true);
      }
    }
  }

  private static long detailId(Map<String, Object> row) {
    return Long.parseLong((String) row.getOrDefault("id", row.get("slug")));
  }

  static Cursor cursor(ResultSet rs) throws SQLException {
    return new Cursor(rs.getLong("publication_order"), rs.getLong("id"));
  }

  static Map<String, Object> card(ResultSet rs) throws SQLException {
    var out = new LinkedHashMap<String, Object>();
    out.put("slug", Long.toString(rs.getLong("id")));
    out.put("title", clip(rs.getString("title"), 300, "Untitled role"));
    out.put("company", clip(rs.getString("company"), 200, "Company not stated"));
    out.put("domains", domains(rs.getArray("domains")));
    out.put("locations", locations(rs.getArray("locations")));
    if (rs.getString("place_line") != null) out.put("placeLine", rs.getString("place_line"));
    out.put("experienceMin", year(rs.getObject("experience_min", Integer.class)));
    out.put("experienceMax", year(rs.getObject("experience_max", Integer.class)));
    String type = rs.getString("job_type");
    out.put("jobType", TYPES.contains(type) ? type : NOT_STATED);
    out.put("publication", Publication.read(rs));
    var posted = rs.getObject("posting", OffsetDateTime.class);
    out.put("postedAt", posted == null ? null : posted.toInstant().toString());
    var checked = rs.getObject("last_checked_at", OffsetDateTime.class);
    out.put("lastCheckedAt", checked == null ? null : checked.toInstant().toString());
    out.put("fresherFriendly", rs.getBoolean("fresher_friendly"));
    out.put("fresherTier", rs.getString("fresher_tier"));
    out.put("fresherReason", rs.getString("fresher_reason"));
    return out;
  }

  static Integer year(Integer value) {
    return value == null || value < 0 || value > 60 ? null : value;
  }

  static Integer month(Integer value) {
    return value == null || value < 0 || value > 720 ? null : value;
  }

  static Integer money(Integer value) {
    return value == null || value < 0 || value > MONEY_LIMIT ? null : value;
  }

  /** Private detail facts. Employer numbers and ambiguous legacy years suppress the suggestion. */
  static void facts(ResultSet rs, Map<String, Object> out) throws SQLException {
    String workMode = rs.getString("published_work_mode");
    out.put("workMode", workMode);
    out.put(
        "workModeFromDescription", workMode != null && rs.getBoolean("work_mode_from_description"));
    Integer monthsMin = month(rs.getObject("experience_months_min", Integer.class));
    Integer monthsMax = month(rs.getObject("experience_months_max", Integer.class));
    if (monthsMin != null && monthsMax != null && monthsMin > monthsMax) {
      monthsMin = null;
      monthsMax = null;
    }
    boolean employerNumber = rs.getBoolean("employer_numeric_experience");
    Object yearsMin = out.get("experienceMin");
    Object yearsMax = out.get("experienceMax");
    boolean stated =
        employerNumber
            || yearsMin != null
            || yearsMax != null
            || monthsMin != null
            || monthsMax != null;
    if (!employerNumber
        && Integer.valueOf(0).equals(yearsMin)
        && Integer.valueOf(1).equals(yearsMax)) {
      out.put("experienceMin", null);
      out.put("experienceMax", null);
    }
    out.put("experienceMonthsMin", monthsMin);
    out.put("experienceMonthsMax", monthsMax);
    Integer payMin = money(rs.getObject("pay_min", Integer.class));
    Integer payMax = money(rs.getObject("pay_max", Integer.class));
    if (payMin != null && payMax != null && payMin > payMax) {
      payMin = null;
      payMax = null;
    }
    String unit = rs.getString("pay_unit");
    if ((!"INR/year".equals(unit) && !"INR/month".equals(unit))
        || (payMin == null && payMax == null)) {
      unit = null;
      payMin = null;
      payMax = null;
    }
    String basis = rs.getString("pay_basis");
    if (unit == null || (!"ctc".equals(basis) && !"fixed".equals(basis))) basis = null;
    Integer stipendMin = money(rs.getObject("stipend_min", Integer.class));
    Integer stipendMax = money(rs.getObject("stipend_max", Integer.class));
    if (stipendMin != null && stipendMax != null && stipendMin > stipendMax) {
      stipendMin = null;
      stipendMax = null;
    }
    String stipendUnit = rs.getString("stipend_unit");
    if (!"INR/month".equals(stipendUnit) || (stipendMin == null && stipendMax == null)) {
      stipendUnit = null;
      stipendMin = null;
      stipendMax = null;
    }
    String foreign = rs.getString("foreign_pay");
    if (foreign == null || !FOREIGN_PAY.matcher(foreign).matches()) foreign = null;
    Integer suggestedMin = year(rs.getObject("suggested_min", Integer.class));
    Integer suggestedMax = year(rs.getObject("suggested_max", Integer.class));
    String suggestedLabel = rs.getString("suggested_label");
    String tier = rs.getString("fresher_tier");
    boolean marked = "fresher".equals(tier) || "early_career".equals(tier);
    if (stated
        || marked
        || suggestedMin == null
        || suggestedMax == null
        || suggestedMin > suggestedMax
        || !"Naukri24x7 suggested".equals(suggestedLabel)) {
      suggestedMin = null;
      suggestedMax = null;
      suggestedLabel = null;
    }
    out.put("payMin", payMin);
    out.put("payMax", payMax);
    out.put("payUnit", unit);
    out.put("payBasis", basis);
    out.put("stipendMin", stipendMin);
    out.put("stipendMax", stipendMax);
    out.put("stipendUnit", stipendUnit);
    out.put("foreignPay", foreign);
    out.put("suggestedMin", suggestedMin);
    out.put("suggestedMax", suggestedMax);
    out.put("suggestedLabel", suggestedLabel);
  }

  static String clip(String raw, int limit, String fallback) {
    String value = raw == null ? "" : raw.replaceAll("\\p{Cntrl}", " ").strip();
    if (value.length() > limit) {
      int end = Character.isHighSurrogate(value.charAt(limit - 1)) ? limit - 1 : limit;
      value = value.substring(0, end).strip();
    }
    return value.isEmpty() ? fallback : value;
  }

  static List<String> domains(Array array) throws SQLException {
    if (array == null) return List.of();
    return Arrays.stream((String[]) array.getArray()).filter(DOMAINS::contains).distinct().toList();
  }

  static List<String> locations(Array array) throws SQLException {
    if (array == null) return List.of();
    return Arrays.stream((String[]) array.getArray())
        .map(place -> clip(place, 120, ""))
        .filter(place -> !place.isEmpty())
        .distinct()
        .limit(20)
        .toList();
  }

  /** The crawler stores gzip-compressed plain text (CR-7). Never HTML; the Worker escapes it. */
  static Text description(byte[] gz) {
    if (gz == null || gz.length == 0) return new Text("", false);
    String text;
    try (var in = new GZIPInputStream(new ByteArrayInputStream(gz))) {
      text = new String(in.readNBytes(400_000), StandardCharsets.UTF_8);
    } catch (IOException e) {
      return new Text("", false);
    }
    text =
        text.replace("\r\n", "\n")
            .replace('\r', '\n')
            .replaceAll("[\\p{Cntrl}&&[^\\n\\t]]", "")
            .replaceAll("[ \\t]+\\n", "\n")
            .replaceAll("\\n{3,}", "\n\n")
            .strip();
    if (text.length() <= DESCRIPTION_LIMIT) return new Text(text, false);
    int end =
        Character.isHighSurrogate(text.charAt(DESCRIPTION_LIMIT - 1))
            ? DESCRIPTION_LIMIT - 1
            : DESCRIPTION_LIMIT;
    return new Text(text.substring(0, end).strip(), true);
  }
}
