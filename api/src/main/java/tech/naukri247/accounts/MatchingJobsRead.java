package tech.naukri247.accounts;

import java.sql.ResultSet;
import java.sql.SQLException;
import java.time.OffsetDateTime;
import java.time.ZoneOffset;
import java.util.*;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.jdbc.core.ResultSetExtractor;
import org.springframework.jdbc.support.SqlArrayValue;
import org.springframework.stereotype.Component;
import org.springframework.transaction.TransactionDefinition;
import org.springframework.transaction.support.TransactionTemplate;

/** Reads only the crawler's published views. The scorer receives typed matching facts. */
@Component
final class MatchingJobsRead {
  private static final String VIEW = "jobs.published_matching_jobs";
  private static final String READY = "jobs.published_ready_matching_jobs";
  private static final String COMPLETE = "SELECT complete FROM jobs.published_matching_status";

  @org.springframework.beans.factory.annotation.Value("${NAUKRI247_READY_MATCHING:off}")
  void configureReady(String value) {
    ready = "on".equals(value);
  }

  private volatile boolean ready;

  // Probe without referencing a missing relation, even inside an alert transaction.
  // Keep the original grant a prerequisite on both paths.
  private boolean installed() {
    return ready
        && Boolean.TRUE.equals(
            read.queryForObject(
                """
                SELECT has_table_privilege(current_user,'jobs.published_matching_jobs','SELECT')
                  AND has_any_column_privilege(current_user,to_regclass('jobs.published_ready_matching_jobs'),'SELECT')
                  AND has_any_column_privilege(current_user,to_regclass('jobs.published_matching_status'),'SELECT')
                  AND to_regclass('jobs.ready_matching') IS NOT NULL
                """,
                Boolean.class));
  }

  // A large scan uses one repeatable-read snapshot for the choice, watermark and rows.
  private String rankingView() {
    return readyForScan() ? READY : VIEW;
  }

  boolean readyForScan() {
    return installed() && Boolean.TRUE.equals(read.queryForObject(COMPLETE, Boolean.class));
  }

  // Short reads may be part of an existing READ COMMITTED transaction. Make
  // the choice in the same statement. The ready view itself requires complete.
  private String currentView() {
    if (!installed()) return VIEW;
    return "(SELECT * FROM "
        + READY
        + " UNION ALL SELECT * FROM "
        + VIEW
        + " WHERE NOT ("
        + COMPLETE
        + "))";
  }

  private static final String SCORER_FACTS =
      "fresher_tier,subdomains,seniority,seniority_confidence,published_work_mode,remote_scope,"
          + "skills_required,skills_preferred,"
          + "suggested_min,suggested_max,suggested_label,suggested_cohort,suggested_method,"
          + "suggested_evidence_date,suggested_employers,suggested_posts";
  private static final List<Matching.SuggestedExperience> CALIBRATED =
      Matching.SuggestedExperience.calibrated();
  // Mirror ProfileCatalog.norm for public job strings. Always parameterize user input.
  private static final String NORMALIZE =
      "btrim(regexp_replace(lower(%s), '[^[:alnum:]+#./]+', ' ', 'g'))";
  private static final String CITY = NORMALIZE.formatted("city");
  private final JdbcTemplate read;
  private final TransactionTemplate snapshotRead;
  private final JobVectors vectors;
  private static final String EFFECTIVE = "COALESCE(role_labels,subdomains)";
  private static final String ROLE_FACTS =
      SCORER_FACTS.replace("subdomains", EFFECTIVE + " AS subdomains");
  final RoleLabels labels;
  private final List<String> roles;
  private final Map<String, List<String>> skillAliases = new HashMap<>();

  final MatchJudge judge;

  MatchingJobsRead(
      Jobs jobs, ProfileCatalog catalog, JobVectors vectors, RoleLabels labels, MatchJudge judge) {
    this.judge = judge;
    this.labels = labels;
    this.vectors = vectors;
    read = new JdbcTemplate(Objects.requireNonNull(jobs.read.getDataSource()));
    read.setQueryTimeout(jobs.read.getQueryTimeout());
    read.setFetchSize(1024);
    snapshotRead = new TransactionTemplate(jobs.a.tx.getTransactionManager());
    snapshotRead.setReadOnly(true);
    snapshotRead.setIsolationLevel(TransactionDefinition.ISOLATION_REPEATABLE_READ);
    roles = catalog.roles.stream().sorted().toList();
    for (String alias : catalog.aliases.keySet()) {
      String canonical = ProfileCatalog.norm(catalog.resolve(alias));
      skillAliases.computeIfAbsent(canonical, k -> new ArrayList<>(List.of(canonical))).add(alias);
    }
  }

  record Watermark(OffsetDateTime time, long highestId) {}

  record Batch(Watermark seenThrough, boolean narrowed) {}

  /**
   * See {@link JobVectors#points}. Null means that every job keeps its rule-based score. Otherwise
   * ask the reads below for the text versions, because points count only for the same text.
   */
  JobVectors.Points points(Matching.PreparedSkills prepared, Matching.SearchQuery query) {
    return vectors.points(prepared, query.roles());
  }

  /** {@code text} is the version of the job's current text, or 0 when nobody asked for it. */
  interface Candidate {
    void accept(Matching.JobOpening opening, long text);
  }

  private String facts(boolean texts, boolean combined) {
    if (combined) return ROLE_FACTS + ",text_version,job_level";
    String columns = labels.enabled() ? ROLE_FACTS : SCORER_FACTS;
    return texts ? columns + ",text_version" : columns;
  }

  private static long text(ResultSet rs, boolean texts) throws SQLException {
    return texts ? rs.getLong("text_version") : 0;
  }

  /** Consistent database cut and streaming fetch inside one read-only transaction. */
  Batch candidates(Where filters, int cap, boolean texts, Candidate score) {
    return snapshotRead.execute(
        status -> {
          boolean ordinary = VIEW.equals(rankingView());
          // Keep the original database clock and establish the snapshot before scan setup.
          Watermark start =
              ordinary
                  ? new Watermark(
                      read.queryForObject("SELECT statement_timestamp()", OffsetDateTime.class), 0)
                  : read.queryForObject(
                      "SELECT statement_timestamp(), COALESCE((SELECT id FROM "
                          + READY
                          + " ORDER BY id DESC LIMIT 1), 0)",
                      (rs, index) ->
                          new Watermark(rs.getObject(1, OffsetDateTime.class), rs.getLong(2)));
          var args = new ArrayList<>(filters.args);
          args.add(cap + 1);
          // Two barrier views can otherwise produce a quadratic nested loop. Scope the
          // planner preference to this read-only scan, leaving page and point reads alone.
          read.execute("SET LOCAL enable_nestloop = off");
          // A merge here sorts both inputs by ID, then sorts the wide rows again
          // by evidence. Prefer a hash join on the narrow keys for this scan.
          read.execute("SET LOCAL enable_mergejoin = off");
          // 049 groups qualifying sources only for this scan. In 048 this is inert.
          if (ordinary) read.execute("SET LOCAL naukri247.broad_candidates = 'on'");
          String columns =
              "SELECT id,locations,experience_min,experience_max,posting,"
                  + facts(texts, filters.combined);
          String candidates =
              ordinary
                  ? ordinaryCandidates(columns, filters)
                  : columns
                      + " FROM "
                      + READY
                      + " JOIN publication_keys USING (id)"
                      + filters.sql
                      + Publication.ORDER;
          return read.query(
              "WITH publication_keys AS MATERIALIZED ("
                  + Publication.RANKING_KEYS
                  + ") "
                  + candidates
                  + " LIMIT ?",
              (ResultSetExtractor<Batch>)
                  rs -> {
                    var arrays = new CandidateArrays();
                    int count = 0;
                    long highest = start.highestId();
                    while (rs.next()) {
                      if (ordinary) {
                        highest = rs.getLong("highest_id");
                        if (rs.wasNull()) {
                          // An unmatched maximum carries only its own ID as the watermark.
                          highest = rs.getLong("id");
                          continue;
                        }
                      }
                      if (count++ < cap)
                        score.accept(opening(rs, filters.combined, arrays), text(rs, texts));
                    }
                    return new Batch(new Watermark(start.time(), highest), count > cap);
                  },
              args.toArray());
        });
  }

  // Window over the entire visible input before the companion or any personal restriction.
  // Keep the maximum row even when it lacks a date row or fails a predicate. Sort that
  // metadata-only row last so it never displaces a candidate or the one-row lookahead.
  // The nullable high ID doubles as the marker, avoiding a second field on every row.
  private static String ordinaryCandidates(String columns, Where filters) {
    String input = VIEW;
    String predicate = filters.predicate();
    if (columns.contains(EFFECTIVE)) {
      // Keep one role array through the full watermark window. OFFSET 0 prevents
      // PostgreSQL from inlining the fallback into each filter and the scorer facts.
      input = "(SELECT *," + EFFECTIVE + " AS effective_roles FROM " + VIEW + " OFFSET 0) labeled";
      columns = columns.replace(EFFECTIVE, "effective_roles");
      predicate = predicate.replace(EFFECTIVE, "effective_roles");
    }
    return columns
        + ",CASE WHEN evidence.key_id IS NOT NULL THEN highest_id END AS highest_id"
        + " FROM (SELECT *,max(id) OVER () AS highest_id FROM "
        + input
        + ") visible LEFT JOIN publication_keys AS evidence(key_id,posting,publication_order)"
        + " ON evidence.key_id=id AND ("
        + predicate
        + ") WHERE evidence.key_id IS NOT NULL OR id=highest_id"
        + " ORDER BY (evidence.key_id IS NULL), publication_order DESC, id DESC";
  }

  boolean newJobs(Where filters, Watermark seenThrough) {
    var args = new ArrayList<>(filters.args);
    Collections.addAll(args, seenThrough.time(), seenThrough.time(), seenThrough.time());
    args.add(seenThrough.highestId());
    return Boolean.TRUE.equals(
        read.queryForObject(
            "SELECT EXISTS (SELECT 1 FROM "
                + currentView()
                + Publication.JOIN
                + filters.sql
                + " AND NOT resolved_tech AND "
                + Publication.NEW_POST
                + " AND id > ?)",
            Boolean.class,
            args.toArray()));
  }

  long alertHighId() {
    // Canonical inserts allocate IDs under the crawler's serialized job-writes lock.
    // An insert that commits after this read will have a higher ID.
    return read.queryForObject(
        "SELECT COALESCE((SELECT id FROM " + currentView() + " ORDER BY id DESC LIMIT 1), 0)",
        Long.class);
  }

  record AlertOpening(Matching.JobOpening opening, long text, String title, String company) {}

  record BrowseOpening(Matching.JobOpening opening, long text) {}

  // Constrain each barrier view independently. The planner cannot always push
  // the ranked ID restriction across the joins, especially with a lateral seek.
  private static final String PAGE_DATES =
      "WITH page_dates AS MATERIALIZED (SELECT id,"
          + Publication.COLUMNS
          + " FROM "
          + Publication.PROJECTION
          + " WHERE id = ANY (?::bigint[])) ";

  // ANY can restrict the basis without restricting the visibility join inside
  // 048. For a bounded window, equality reaches both sides of that join.
  // Keep the set scan above for a long seek through withdrawn jobs.
  private static final String WINDOW_DATES =
      "WITH page_dates AS MATERIALIZED (SELECT evidence.*"
          + " FROM unnest(?::bigint[]) AS wanted(job_id)"
          + " CROSS JOIN LATERAL (SELECT id,"
          + Publication.COLUMNS
          + " FROM "
          + Publication.PROJECTION
          + " WHERE id=wanted.job_id LIMIT 1) AS evidence) ";

  List<BrowseOpening> browseOpenings(Long[] ids, boolean texts) {
    return browseOpenings(ids, texts, false);
  }

  List<BrowseOpening> browseOpenings(Long[] ids, boolean texts, boolean combined) {
    if (ids.length == 0 || ids.length > Jobs.PAGE) return List.of();
    return read.query(
        WINDOW_DATES
            + "SELECT id,locations,experience_min,experience_max,posting,"
            + facts(texts, combined)
            + " FROM "
            + currentView()
            + " JOIN page_dates USING (id) WHERE id = ANY (?::bigint[])",
        (rs, i) -> new BrowseOpening(opening(rs, combined), text(rs, texts)),
        new SqlArrayValue("bigint", (Object[]) ids),
        new SqlArrayValue("bigint", (Object[]) ids));
  }

  List<AlertOpening> alertCandidates(
      Where filters,
      OffsetDateTime optedIn,
      long afterId,
      long throughId,
      int limit,
      boolean texts) {
    // An old unsure job can have a higher ID than every previously visible job.
    filters.and(
        "NOT resolved_tech AND id > ? AND id <= ? AND " + Publication.NEW_POST,
        afterId,
        throughId,
        optedIn,
        optedIn,
        optedIn);
    var args = new ArrayList<>(filters.args);
    args.add(limit);
    return read.query(
        "SELECT id, posting, left(title,200) AS title, left(company,160) AS company,"
            + " locations,experience_min,experience_max,"
            + facts(texts, filters.combined)
            + " FROM "
            + currentView()
            + Publication.JOIN
            + filters.sql
            + " ORDER BY id LIMIT ?",
        (rs, i) ->
            new AlertOpening(
                opening(rs, filters.combined),
                text(rs, texts),
                rs.getString("title"),
                rs.getString("company")),
        args.toArray());
  }

  /**
   * Seek within the immutable ranked ID list. Only surviving public jobs are returned, including
   * one lookahead to establish whether there is a next page, even if many IDs have disappeared.
   */
  List<LiveRow> page(long[] ids, int start, Where filters, boolean texts) {
    return page(ids, start, filters, texts, new BitSet());
  }

  List<LiveRow> page(long[] ids, int start, Where filters, boolean texts, BitSet siblings) {
    if (start == ids.length) return List.of();
    // The role join and filters already ran for the whole ranking. Recheck a small
    // window by primary key for the cards, including a lookahead. If too many jobs
    // disappeared, use the original full seek in one statement for a consistent page.
    int boundary = start;
    for (int i = 0; i < 2 * Jobs.PAGE && boundary < ids.length; i++)
      boundary = siblings.nextClearBit(boundary + 1);
    int window = boundary - start;
    if (ids.length - start > window) {
      var nearby = seek(ids, start, window, filters, texts, siblings);
      if (nearby.size() > Jobs.PAGE) return nearby;
    }
    return seek(ids, start, ids.length - start, filters, texts, siblings);
  }

  private List<LiveRow> seek(
      long[] ids, int start, int count, Where filters, boolean texts, BitSet siblings) {
    Long[] remaining = new Long[count];
    for (int i = 0; i < count; i++) remaining[i] = ids[start + i];
    int firstSibling = siblings.nextSetBit(start);
    boolean grouped = firstSibling >= 0 && firstSibling < start + count;
    String view = currentView();
    String source =
        count < ids.length - start
            ? "LATERAL (SELECT * FROM " + view + " WHERE id = ranked.id LIMIT 1)"
            : view;
    var args = new ArrayList<Object>();
    args.add(new SqlArrayValue("bigint", (Object[]) remaining));
    args.add(new SqlArrayValue("bigint", (Object[]) remaining));
    String input = " FROM unnest(?::bigint[]) WITH ORDINALITY AS ranked(id, ord)";
    if (grouped) {
      Integer[] cards = new Integer[count];
      int card = 0;
      for (int i = 0; i < count; i++) {
        if (!siblings.get(start + i)) card++;
        cards[i] = card;
      }
      args.add(new SqlArrayValue("integer", (Object[]) cards));
      input = " FROM unnest(?::bigint[],?::integer[]) WITH ORDINALITY AS ranked(id,card_no,ord)";
    }
    args.addAll(filters.args);
    args.add(Jobs.PAGE + 1);
    return read.query(
        (count <= 2 * Jobs.PAGE ? WINDOW_DATES : PAGE_DATES)
            + (grouped
                ? "SELECT * FROM (SELECT DISTINCT ON (ranked.card_no) ranked.card_no,"
                    + "count(*) OVER (PARTITION BY ranked.card_no) AS opening_count,"
                : "SELECT ")
            + Jobs.CARD_COLUMNS
            + ",published.fresher_reason,published.last_checked_at"
            + ","
            + facts(texts, filters.combined)
            + ",pay_min,pay_max,pay_unit,pay_basis,"
            + "stipend_min,stipend_max,stipend_unit,ranked.ord"
            + input
            + " JOIN "
            + source
            + " AS p USING (id) JOIN page_dates USING (id)"
            + " CROSS JOIN LATERAL (SELECT fresher_reason,last_checked_at,place_line"
            + " FROM jobs.published_jobs WHERE id=p.id LIMIT 1) AS published"
            + filters.sql
            + (grouped
                ? " ORDER BY ranked.card_no,ranked.ord) surviving ORDER BY card_no LIMIT ?"
                : " ORDER BY ranked.ord LIMIT ?"),
        (rs, n) -> {
          var card = Jobs.card(rs);
          if (grouped && rs.getInt("opening_count") > 1)
            card.put("openingCount", rs.getInt("opening_count"));
          return new LiveRow(
              start + rs.getInt("ord") - 1,
              card,
              opening(rs, filters.combined),
              text(rs, texts),
              pay(rs, "pay"),
              pay(rs, "stipend"));
        },
        args.toArray());
  }

  record LiveRow(
      int position,
      Map<String, Object> card,
      Matching.JobOpening opening,
      long text,
      Pay pay,
      Pay stipend) {}

  record Pay(Integer min, Integer max, String unit, String basis) {}

  private static Pay pay(ResultSet rs, String prefix) throws SQLException {
    String unit = rs.getString(prefix + "_unit");
    return unit == null
        ? null
        : new Pay(
            rs.getObject(prefix + "_min", Integer.class),
            rs.getObject(prefix + "_max", Integer.class),
            unit,
            prefix.equals("pay") ? rs.getString("pay_basis") : null);
  }

  private static Matching.JobOpening opening(ResultSet rs, boolean combined) throws SQLException {
    return opening(rs, combined, MatchingJobsRead::strings);
  }

  @FunctionalInterface
  private interface ArrayReader {
    List<String> read(ResultSet rs, String column) throws SQLException;
  }

  // One previous value per text[] column, scoped to this candidate result set.
  // Compare the complete PostgreSQL representation (including quotes and escapes).
  // Let JDBC decode every change. JobOpening copies the lists during normalization.
  private static final class CandidateArrays implements ArrayReader {
    private record Decoded(String encoded, List<String> values) {}

    private final Map<String, Decoded> previous = new HashMap<>();

    @Override
    public List<String> read(ResultSet rs, String column) throws SQLException {
      String encoded = rs.getString(column);
      if (encoded == null) {
        previous.remove(column);
        return List.of();
      }
      var last = previous.get(column);
      if (last != null && encoded.equals(last.encoded())) return last.values();
      var values = strings(rs, column);
      previous.put(column, new Decoded(encoded, values));
      return values;
    }
  }

  private static Matching.JobOpening opening(ResultSet rs, boolean combined, ArrayReader arrays)
      throws SQLException {
    Integer min = rs.getObject("experience_min", Integer.class);
    Integer max = rs.getObject("experience_max", Integer.class);
    var posted = rs.getObject("posting", OffsetDateTime.class);
    return Matching.JobOpening.builder()
        .postedAt(posted == null ? null : posted.toInstant())
        .id(rs.getLong("id"))
        .jobLevel(combined ? rs.getObject("job_level", Double.class) : null)
        .fresherTier(rs.getString("fresher_tier"))
        .subdomains(arrays.read(rs, "subdomains"))
        .seniority(rs.getString("seniority"))
        .seniorityConfidence(rs.getString("seniority_confidence"))
        .experienceMin(min)
        .experienceMax(max)
        .employerExperience(min != null || max != null)
        .workMode(rs.getString("published_work_mode"))
        .locations(arrays.read(rs, "locations"))
        .remoteScope(rs.getString("remote_scope"))
        .skillsRequired(arrays.read(rs, "skills_required"))
        .skillsPreferred(arrays.read(rs, "skills_preferred"))
        .suggestion(suggestion(rs))
        .build();
  }

  private static List<String> strings(ResultSet rs, String column) throws SQLException {
    var array = rs.getArray(column);
    if (array == null) return List.of();
    try {
      return Arrays.asList((String[]) array.getArray());
    } finally {
      array.free();
    }
  }

  private static Matching.SuggestedExperience suggestion(ResultSet rs) throws SQLException {
    Integer min = rs.getObject("suggested_min", Integer.class);
    if (min == null) return null;
    return new Matching.SuggestedExperience(
        min,
        rs.getInt("suggested_max"),
        Objects.toString(rs.getString("suggested_cohort"), ""),
        rs.getString("suggested_label"),
        Matching.SuggestedExperience.SOURCE,
        Matching.SuggestedExperience.CONFIDENCE,
        rs.getString("suggested_method"),
        rs.getString("suggested_evidence_date"),
        rs.getInt("suggested_employers"),
        rs.getInt("suggested_posts"));
  }

  static final class Where {
    final boolean combined;

    Where() {
      this(false);
    }

    Where(boolean combined) {
      this.combined = combined;
    }

    private static final String WHERE = " WHERE ";
    final StringBuilder sql = new StringBuilder(WHERE + "true");
    final List<Object> args = new ArrayList<>();

    String predicate() {
      return sql.substring(WHERE.length());
    }

    void and(String condition, Object... values) {
      sql.append(" AND ").append(condition);
      Collections.addAll(args, values);
    }
  }

  Where filters(long user, Matching.SearchQuery query, Matching.ProfileSignals profile) {
    return filters(user, query, profile, false);
  }

  Where filters(
      long user, Matching.SearchQuery query, Matching.ProfileSignals profile, boolean combined) {
    var where = new Where(combined);
    where.and(Tracker.visibleJob("id"), user);
    if (combined || labels.enabled()) {
      if (query.field() != null)
        where.and(
            "("
                + EFFECTIVE
                + " && ?::text[] OR (NOT ("
                + EFFECTIVE
                + " && ?::text[]) AND domains @> ARRAY[?::text]))",
            array(labels.inField(query.field())),
            array(roles),
            query.field());
      if (!query.roles().isEmpty())
        where.and(
            "(" + EFFECTIVE + " && ?::text[] OR NOT (" + EFFECTIVE + " && ?::text[]))",
            array(RoleLabels.includingNear(query.roles())),
            array(roles));
    } else {
      if (query.field() != null) where.and("domains @> ARRAY[?::text]", query.field());
      if (!query.roles().isEmpty())
        where.and(
            "(NOT (subdomains && ?::text[]) OR subdomains && ?::text[])",
            array(roles),
            array(query.roles()));
    }
    if (!query.jobTypes().isEmpty()) {
      var types = query.jobTypes().stream().map(type -> type.replace('_', '-')).toList();
      where.and(
          "(job_type <> ALL (?::text[]) OR job_type = ANY (?::text[]))",
          array(Jobs.TYPES),
          array(types));
    }
    if (!query.workModes().isEmpty())
      where.and(
          "(published_work_mode IS NULL OR published_work_mode = ANY (?::text[]))",
          array(query.workModes()));
    experience(where, query);
    location(where, query);

    for (String name : query.mustHaveSkills())
      where.and(
          "EXISTS (SELECT FROM unnest(skills_required || skills_preferred) AS skill"
              + " WHERE "
              + NORMALIZE.formatted("skill")
              + " = ANY (?::text[]))",
          array(skillAliases.getOrDefault(name, List.of(name))));

    if (!query.includeCompanies().isEmpty())
      where.and("lower(btrim(company)) = ANY (?::text[])", array(query.includeCompanies()));
    if (!query.excludeCompanies().isEmpty())
      where.and("lower(btrim(company)) <> ALL (?::text[])", array(query.excludeCompanies()));
    if (query.postedWithinDays() != null)
      where.and(
          "posting >= ? AND posting < ?",
          Matching.postedStart(query).atOffset(ZoneOffset.UTC),
          Matching.postedEnd(query).atOffset(ZoneOffset.UTC));
    if (query.minimumSalaryInr() != null)
      where.and(
          query.hideUnstatedSalary()
              ? "salary_min_inr >= ?"
              : "(salary_min_inr IS NULL OR salary_min_inr >= ?)",
          query.minimumSalaryInr());
    else if (query.hideUnstatedSalary()) where.and("salary_min_inr IS NOT NULL");
    if (query.educationEligibility()) education(where, profile);
    return where;
  }

  private static void experience(Where where, Matching.SearchQuery query) {
    boolean bounded = query.experienceMin() != null || query.experienceMax() != null;
    if (!bounded && !query.hideUnknownExperience()) return;
    where.and(
        "(experience_min IS NULL OR experience_max IS NULL OR experience_min <= experience_max)");
    String stated = "(experience_min IS NOT NULL OR experience_max IS NOT NULL)";
    var args = new ArrayList<>();
    var eligibility = new StringBuilder("CASE WHEN ").append(stated).append(" THEN ");
    if (bounded) {
      eligibility.append("COALESCE(experience_min, 0) <= ? AND COALESCE(experience_max, 60) >= ?");
      experienceBounds(args, query);
    } else eligibility.append("TRUE");
    if (query.useEstimatedExperience()) {
      // The published view checks source, confidence, bounded numeric years and employer absence.
      // Validate the remaining fields of each calibration receipt.
      eligibility
          .append(
              " WHEN suggested_label = ? AND ((suggested_method = ? AND suggested_evidence_date ="
                  + " ?")
          .append(
              " AND (suggested_cohort,suggested_min,suggested_max,suggested_employers,suggested_posts)")
          .append(" IN (")
          .append(String.join(",", Collections.nCopies(CALIBRATED.size(), "(?,?,?,?,?)")))
          .append(")) OR (suggested_method = ? AND suggested_cohort = ANY (?::text[])")
          .append(" AND suggested_employers = 1 AND suggested_posts >= ?")
          .append(" AND suggested_evidence_date ~ ?")
          .append(" AND pg_input_is_valid(suggested_evidence_date, 'date'))) THEN ");
      Collections.addAll(
          args,
          Matching.SuggestedExperience.LABEL,
          Matching.SuggestedExperience.METHOD,
          Matching.SuggestedExperience.EVIDENCE_DATE);
      for (var band : CALIBRATED)
        Collections.addAll(
            args,
            band.cohort(),
            band.minYears(),
            band.maxYears(),
            band.evidenceEmployers(),
            band.evidencePosts());
      Collections.addAll(
          args,
          Matching.SuggestedExperience.COMPANY_METHOD,
          array(Matching.SuggestedExperience.COMPANY_COHORTS),
          Matching.SuggestedExperience.COMPANY_MIN_POSTS,
          "^" + Matching.SuggestedExperience.DATE_PATTERN + "$");
      if (bounded) {
        eligibility.append("suggested_min <= ? AND suggested_max >= ?");
        experienceBounds(args, query);
      } else eligibility.append("TRUE");
    }
    eligibility.append(" ELSE ");
    if (!query.hideUnknownExperience()) eligibility.append("TRUE");
    else if (bounded && "early_career".equals(query.fresherLevel()))
      eligibility.append("fresher_tier IS NOT NULL");
    else if (bounded && "fresher".equals(query.fresherLevel()))
      eligibility.append("fresher_tier = 'fresher'");
    else eligibility.append("FALSE");
    where.and("(" + eligibility + " END)", args.toArray());
  }

  private static void experienceBounds(List<Object> args, Matching.SearchQuery query) {
    args.add(Objects.requireNonNullElse(query.experienceMax(), 60));
    args.add(Objects.requireNonNullElse(query.experienceMin(), 0));
  }

  private static void location(Where where, Matching.SearchQuery query) {
    boolean placeFilter = !query.locations().isEmpty() || query.remoteIndia();
    if (!placeFilter && !query.hideUnknownLocation()) return;
    String remote =
        "(published_work_mode IS NOT DISTINCT FROM 'remote'"
            + " AND remote_scope IN ('india','apac','worldwide'))";
    String known = "EXISTS (SELECT FROM unnest(locations) AS city WHERE " + CITY + " <> '')";
    boolean nationwide = Matching.anywhereInIndia(query.locations());
    if (nationwide && !query.remoteIndia() && query.workModes().contains("remote")) {
      // Remote mode alone does not opt into cityless India-open jobs.
      if (query.hideUnknownLocation()) where.and(known);
      else where.and("NOT (" + remote + " AND NOT " + known + ")");
      return;
    }
    if (query.remoteIndia() || query.workModes().contains("remote"))
      known = "(" + known + " OR " + remote + ")";
    if (query.hideUnknownLocation()) where.and(known);
    if (!placeFilter || nationwide) return;
    var matches = new ArrayList<String>();
    var args = new ArrayList<Object>();
    if (!query.locations().isEmpty()) {
      matches.add(
          "EXISTS (SELECT FROM unnest(locations) AS city"
              + " CROSS JOIN unnest(?::text[]) AS wanted"
              + " CROSS JOIN LATERAL (SELECT "
              + CITY
              + " AS actual) n"
              + " WHERE actual = wanted OR (length(actual) >= 3 AND length(wanted) >= 3"
              + " AND (strpos(actual,wanted) > 0 OR strpos(wanted,actual) > 0)))");
      args.add(array(query.locations()));
    }
    if (query.remoteIndia()) matches.add(remote);
    if (!query.hideUnknownLocation()) matches.add("NOT " + known);
    where.and("(" + String.join(" OR ", matches) + ")", args.toArray());
  }

  private static void education(Where where, Matching.ProfileSignals profile) {
    Integer rank = Matching.levelRank(profile.degree());
    if (rank != null)
      where.and("(education_rank IS NULL OR equivalent_experience OR education_rank <= ?)", rank);
    var fields = new LinkedHashSet<>(Matching.fieldsOf(profile.branch()));
    if (!fields.isEmpty()) {
      if (Matching.engineeringFamily(fields)) fields.add("any engineering");
      fields.add("any degree");
      where.and(
          "(cardinality(education_fields) = 0 OR education_fields && ?::text[])", array(fields));
    }
    if (profile.graduationYear() != null)
      where.and(
          "(cardinality(batch_years) = 0 OR ? = ANY (batch_years))", profile.graduationYear());
    Double grade = Matching.leadingNumber(profile.grade());
    if (grade != null && Double.isFinite(grade)) {
      String column = Matching.percentGrade(profile.grade()) ? "min_percent" : "min_cgpa";
      where.and("(" + column + " IS NULL OR " + column + " <= ?)", grade + 0.001);
    }
  }

  private static SqlArrayValue array(Collection<String> values) {
    return new SqlArrayValue("text", values.toArray());
  }
}
