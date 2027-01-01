package tech.naukri247.accounts;

import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.security.MessageDigest;
import java.sql.*;
import java.time.OffsetDateTime;
import java.util.*;
import java.util.zip.GZIPOutputStream;

/**
 * CI only: seeds jobs as the crawler login (the API login cannot write jobs). The first 14 mirror
 * web/fixtures/preview-snapshot.json with numeric ids; 9015-9024 add internships, a remote job and
 * enough rows for two pages; 9025-9026 must stay hidden (not India, not tech).
 */
public final class JobSeed {
  // Match production on every new connection, including pool replacements.
  static final String POOL_INIT = "spring.datasource.hikari.connection-init-sql";
  static final String JIT_OFF = "SET jit = off";

  static final String INTERN_DESCRIPTION =
      "About the internship\n\nYou will build tools with our platform team.\nMentors review every"
          + " change.\n\n<script>alert('x')</script> <b>Not bold</b> & more";

  record Job(
      long id,
      String title,
      String company,
      String[] domains,
      String[] locations,
      String[] countries,
      String scope,
      String type,
      Integer min,
      Integer max,
      String posted,
      String apply,
      String description) {}

  static final String SW = "software_it", HW = "hardware_electronics";

  static List<Job> jobs() {
    var list = new ArrayList<Job>();
    list.add(
        job(
            9001,
            "Sr Software Engineer",
            "PayPal",
            SW,
            "Bengaluru",
            "full-time",
            4,
            7,
            "2026-11-03T02:38:08.440745Z",
            "https://example.com/jobs/paypal",
            longText()));
    list.add(
        job(
            9002,
            "Platform Engineer",
            "Cisco",
            SW,
            "Bengaluru",
            "full-time",
            7,
            null,
            "2026-11-03T02:35:25.108009Z",
            "https://example.com/jobs/cisco",
            null));
    list.add(
        job(
            9003,
            "Junior Tester",
            "Fresh Co",
            SW,
            "Hyderabad",
            "contract",
            null,
            2,
            "2026-11-02T00:00:00Z",
            "https://example.com/jobs/junior",
            null));
    list.add(
        job(
            9004,
            "AI Scientist",
            "BlackRock",
            SW,
            "Mumbai",
            "unknown",
            null,
            null,
            "2026-11-03T02:34:00Z",
            "https://example.com/jobs/blackrock",
            ""));
    list.add(
        new Job(
            9005,
            "RTL Design Engineer",
            "Intel",
            new String[] {HW},
            new String[] {"Bengaluru", "Hyderabad"},
            new String[] {"IN"},
            "",
            "full-time",
            2,
            5,
            "2026-11-01T00:00:00Z",
            "https://example.com/jobs/intel",
            null));
    list.add(
        new Job(
            9006,
            "Firmware Engineer",
            "Pure Storage",
            new String[] {HW, SW},
            new String[] {"Bengaluru"},
            new String[] {"IN"},
            "",
            "full-time",
            null,
            null,
            "2026-11-01T08:54:00Z",
            "https://example.com/jobs/pure",
            null));
    list.add(
        new Job(
            9007,
            "Site Reliability Engineer",
            "PhonePe",
            new String[] {SW},
            new String[] {},
            new String[] {"IN"},
            "india",
            "full-time",
            3,
            5,
            "2026-11-02T12:00:00Z",
            "https://example.com/a/zz-token-only-in-url",
            null));
    list.add(
        job(
            9008,
            "Data Analyst",
            "Razorpay",
            SW,
            "Pune",
            "part-time",
            1,
            3,
            null,
            "https://example.com/jobs/razorpay",
            null));
    list.add(
        job(
            9009,
            "Designer <b>bold</b>",
            "Safe Co",
            SW,
            "Delhi NCR",
            "full-time",
            0,
            1,
            "2026-10-01T00:00:00Z",
            "https://example.com/jobs/safe",
            null));
    list.add(
        job(
            9010,
            "Broken Link Role",
            "Odd Co",
            SW,
            "Chennai",
            "full-time",
            1,
            2,
            "2026-10-02T00:00:00Z",
            "javascript:alert(1)",
            null));
    list.add(
        job(
            9011,
            "Http Link Role",
            "Odd Co",
            SW,
            "Chennai",
            "full-time",
            1,
            2,
            "2026-10-02T00:00:00Z",
            "http://example.com/jobs/1",
            null));
    list.add(
        job(
            9012,
            "Userinfo Link Role",
            "Odd Co",
            SW,
            "Chennai",
            "full-time",
            1,
            2,
            "2026-10-02T00:00:00Z",
            "https://user:pass@example.com/job",
            null));
    list.add(
        job(
            9013,
            "PCB Layout Engineer",
            "Texas Instruments",
            HW,
            "Bengaluru",
            "full-time",
            7,
            null,
            "2026-10-03T00:00:00Z",
            "https://example.com/jobs/ti",
            null));
    list.add(
        job(
            9014,
            "Unclear Range Role",
            "Odd Co",
            SW,
            "Pune",
            "unknown",
            8,
            3,
            "2026-10-04T00:00:00Z",
            "https://example.com/jobs/unclear",
            null));
    list.add(
        job(
            9015,
            "Software Engineering Intern",
            "Acme Systems",
            SW,
            "Bengaluru",
            "internship",
            0,
            1,
            "2026-11-05T06:00:00Z",
            "https://example.com/jobs/acme-intern",
            INTERN_DESCRIPTION));
    list.add(
        job(
            9016,
            "Hardware Verification Intern",
            "Nimbus Chips",
            HW,
            "Hyderabad",
            "internship",
            0,
            0,
            "2026-11-04T09:00:00Z",
            "https://example.com/jobs/nimbus-intern",
            null));
    list.add(
        new Job(
            9017,
            "Remote Go Developer",
            "Delta Labs",
            new String[] {SW},
            new String[] {},
            new String[] {},
            "worldwide",
            "full-time",
            2,
            4,
            "2026-11-04T08:00:00Z",
            "https://example.com/jobs/delta-go",
            null));
    for (int i = 1; i <= 7; i++)
      list.add(
          job(
              9017 + i,
              "Cloud Engineer " + i,
              "Delta Labs",
              SW,
              "Gurugram",
              "full-time",
              i <= 3 ? 2 : i == 6 ? 1 : 0,
              i == 6 ? null : i <= 3 ? 6 : 1,
              "2026-10-1" + i + "T00:00:00Z",
              "https://example.com/jobs/delta-cloud-" + i,
              null));
    list.add(
        new Job(
            9025,
            "US Only Engineer",
            "Delta Labs",
            new String[] {SW},
            new String[] {"Austin"},
            new String[] {"US"},
            "",
            "full-time",
            2,
            4,
            "2026-11-05T07:00:00Z",
            "https://example.com/jobs/us-only",
            null));
    list.add(
        new Job(
            9026,
            "Sales Executive",
            "Acme Systems",
            new String[] {},
            new String[] {"Pune"},
            new String[] {"IN"},
            "",
            "full-time",
            2,
            4,
            "2026-11-05T07:00:00Z",
            "https://example.com/jobs/sales",
            null));
    return list;
  }

  static Job job(
      long id,
      String title,
      String company,
      String domain,
      String city,
      String type,
      Integer min,
      Integer max,
      String posted,
      String apply,
      String description) {
    return new Job(
        id,
        title,
        company,
        new String[] {domain},
        new String[] {city},
        new String[] {"IN"},
        "",
        type,
        min,
        max,
        posted,
        apply,
        description);
  }

  static String longText() {
    var text = new StringBuilder("Role overview");
    for (int i = 1; text.length() < 25_000; i++)
      text.append("\n\nParagraph ").append(i).append(". We build payment systems for India.");
    return text.toString();
  }

  static byte[] gzip(String text) throws IOException {
    var out = new ByteArrayOutputStream();
    try (var zip = new GZIPOutputStream(out)) {
      zip.write(text.getBytes(StandardCharsets.UTF_8));
    }
    return out.toByteArray();
  }

  static byte[] sha(String text) throws Exception {
    return MessageDigest.getInstance("SHA-256").digest(text.getBytes(StandardCharsets.UTF_8));
  }

  static Connection crawler(String url) throws SQLException {
    String password = System.getenv("NAUKRI247_CI_CRAWLER_PASSWORD");
    if (password == null) throw new IllegalStateException("Set NAUKRI247_CI_CRAWLER_PASSWORD");
    var properties = new Properties();
    properties.setProperty("user", "naukri247_crawler");
    properties.setProperty("password", password);
    properties.setProperty("options", "-c jit=off");
    return DriverManager.getConnection(url, properties);
  }

  static void publicationAccess(Connection c, boolean grant) throws SQLException {
    String action = grant ? "GRANT " : "REVOKE ";
    String recipient = grant ? " TO naukri247_api" : " FROM naukri247_api";
    String function = action + "EXECUTE ON FUNCTION jobs.creation_day_threshold()" + recipient;
    try (var s = c.createStatement()) {
      if (grant) s.execute(function);
      s.execute(
          action
              + """
              SELECT (id,date_kind,date_source,date_value,date_precision,approximate,first_seen_at,
                after_first_seen,creation_cluster,effective_posted_at,posted_within_eligible,
                freshness_eligible,newness_eligible,date_period) ON jobs.published_job_dates
              """
              + recipient);
      if (!grant) s.execute(function);
    }
  }

  static Map<String, Object> seed(Connection c) throws Exception {
    var confirmations = new TreeMap<String, Object>();
    try (var s = c.createStatement()) {
      s.execute("TRUNCATE jobs.companies RESTART IDENTITY CASCADE");
    }
    var companies = new HashMap<String, Long>();
    for (Job job : jobs()) insert(c, companies, job);
    insert(
        c,
        companies,
        job(
            9027,
            "Unchecked Fixture Engineer",
            "Unchecked Fixture Company",
            SW,
            "Bengaluru",
            "full-time",
            1,
            3,
            "2026-11-03T02:38:08Z",
            "https://example.com/jobs/unchecked",
            "Unchecked fixture description"));
    try (var statement = c.createStatement()) {
      statement.execute(
          """
          UPDATE jobs.job_sources
          SET last_seen_at = (((now() AT TIME ZONE 'Asia/Kolkata')::date -
              CASE job_id WHEN 9001 THEN 2 WHEN 9002 THEN 4 ELSE 8 END)::timestamp
              AT TIME ZONE 'Asia/Kolkata')
          WHERE job_id IN (9001, 9002, 9027)
          RETURNING job_id, last_seen_at, now()
          """);
      try (var rows = statement.getResultSet()) {
        while (rows.next()) {
          confirmations.put(rows.getString(1), rows.getTimestamp(2).toInstant().toString());
          confirmations.put("setup", rows.getTimestamp(3).toInstant().toString());
        }
      }
      statement.executeUpdate(
          "INSERT INTO jobs.last_checked_backfill DEFAULT VALUES ON CONFLICT DO NOTHING");
    }
    applyFacts(c);
    try (var statement = c.createStatement()) {
      statement.executeUpdate(
          """
          INSERT INTO jobs.boards (company_id, platform, tenant, site)
          SELECT id, 'workday', 'paused-fixture', 'Careers'
          FROM jobs.companies WHERE name = 'Unchecked Fixture Company'
          """);
      statement.executeUpdate(
          """
          INSERT INTO jobs.coverage_roster (boards) VALUES ('[
            {"domain":"atlas.example","company":"Atlas Labs","platform":"greenhouse"},
            {"domain":"blackrock.example","company":"BlackRock","platform":"greenhouse"},
            {"domain":"cisco.example","company":"Cisco","platform":"phenom"},
            {"domain":"freshco.example","company":"Fresh Co","platform":"freshteam"},
            {"domain":"paypal.example","company":"PayPal","platform":"greenhouse"},
            {"domain":"paypal.example","company":"PayPal","platform":"greenhouse"},
            {"domain":"paypal.example","company":"PayPal","platform":"lever"},
            {"domain":"quasar.example","company":"Quasar Systems","platform":"ashby"},
            {"domain":"zenith.example","company":"Zenith Devices","platform":"workable"}
          ]'::jsonb)
          ON CONFLICT (singleton) DO UPDATE SET boards = EXCLUDED.boards
          """);
    }
    return confirmations;
  }

  /** 03f pay, suggestions, and numeric experience archives alongside the seeded filter years. */
  static void applyFacts(Connection c) throws SQLException {
    fact(
        c,
        9001,
        2_400_000,
        3_600_000,
        "INR",
        "year",
        null,
        null,
        "{\"salary_min\":{\"value\":2400000,\"source\":\"rules\",\"confidence\":\"high\"},"
            + "\"salary_max\":{\"value\":3600000,\"source\":\"rules\",\"confidence\":\"high\"},"
            + "\"pay_basis\":{\"value\":\"ctc\",\"source\":\"rules\",\"confidence\":\"high\"}}");
    fact(
        c,
        9002,
        1_800_000,
        null,
        "INR",
        "year",
        null,
        null,
        "{\"salary_min\":{\"value\":1800000,\"source\":\"api\",\"confidence\":\"medium\"}}");
    fact(
        c,
        9003,
        100_000,
        200_000,
        "INR",
        "year",
        null,
        null,
        "{\"salary_min\":{\"value\":100000,\"source\":\"rules\",\"confidence\":\"high\"},"
            + "\"salary_max\":{\"value\":100000,\"source\":\"rules\",\"confidence\":\"high\"}}");
    fact(
        c,
        9004,
        null,
        null,
        "",
        "",
        null,
        null,
        "{\"suggested_experience\":{\"min_years\":5,\"max_years\":7,\"cohort\":\"senior\",\"label\":\"Naukri24x7"
            + " suggested\",\"source\":\"title\",\"confidence\":\"medium\"}}");
    fact(
        c,
        9006,
        null,
        null,
        "",
        "",
        null,
        null,
        "{\"foreign_pay_range\":{\"value\":\"USD"
            + " 100000-120000\",\"source\":\"rules\",\"confidence\":\"high\"}}");
    fact(c, 9010, 9_990_001, 9_990_002, "", "", null, null, "{}");
    fact(
        c,
        9009,
        null,
        null,
        "",
        "",
        null,
        null,
        """
        {"exp_min":{"value":0,"source":"rules","confidence":"high"},
         "exp_max":{"value":1,"source":"rules","confidence":"high"},
         "suggested_experience":{"min_years":5,"max_years":7,"label":"Naukri24x7 suggested","source":"title","confidence":"medium"}}
        """);
    fact(
        c,
        9015,
        null,
        null,
        "",
        "",
        25_000,
        25_000,
        "{\"employer_numeric_experience\":true,"
            + "\"stipend_min\":{\"value\":25000,\"source\":\"rules\",\"confidence\":\"high\"},"
            + "\"stipend_max\":{\"value\":25000,\"source\":\"rules\",\"confidence\":\"high\"},"
            + "\"suggested_experience\":{\"min_years\":5,\"max_years\":7,\"label\":\"Naukri24x7"
            + " suggested\",\"source\":\"title\",\"confidence\":\"medium\"}}");
    monthFacts(c, 9021, true, 0, 0);
    monthFacts(c, 9022, true, null, 6);
    monthFacts(c, 9023, false, 18, 18); // Older archive included both bounds for 18+ months.
    monthFacts(c, 9024, true, 6, 6);
    try (var statement = c.createStatement()) {
      statement.executeUpdate(
          """
          UPDATE jobs.jobs
             SET work_mode = 'hybrid',
                 details = details || '{"work_mode":{"value":"hybrid","source":"rules","confidence":"high"}}'::jsonb
           WHERE id = 9001
          """);
      statement.executeUpdate("UPDATE jobs.jobs SET work_mode = 'onsite' WHERE id = 9004");
      statement.executeUpdate(
          """
          UPDATE jobs.jobs AS j
             SET fresher_friendly = true,
                 details = details || jsonb_build_object(
                   'fresher_friendly_reason',
                   jsonb_build_object('value', f.reason, 'source', f.source, 'confidence', 'high'))
            FROM (VALUES (9003, 'early_career_title', 'title'),
                         (9015, 'internship', 'title'),
                         (9016, 'internship', 'title'),
                         (9022, 'entry_level_eligibility', 'rules'),
                         (9024, 'low_experience_minimum', 'rules')) AS f(id, reason, source)
           WHERE j.id = f.id
          """);
      statement.executeUpdate(
          """
          UPDATE jobs.jobs
             SET subdomains = '{backend}',
                 details = details || '{"skills_required":{"value":["Go","PostgreSQL","Docker"]},
                   "skills_preferred":{"value":["Kafka","gRPC"]}}'::jsonb
           WHERE id = 9015
          """);
      statement.executeUpdate(
          """
          UPDATE jobs.jobs
             SET subdomains = '{backend}',
                 details = jsonb_set(details, '{suggested_experience}',
                   details->'suggested_experience' || '{"method":"employer-median nearest-rank middle half",
                   "evidence_date":"2026-12-02","evidence_employers":39,"evidence_posts":100}')
                 || '{"skills_required":{"value":["Go"]}}'::jsonb
           WHERE id = 9004
          """);
      // Keep a second For you page with unverified jobs, plus known misses for Show more.
      statement.executeUpdate(
          """
          UPDATE jobs.jobs
             SET details = details || '{"skills_required":{"value":["Python","Docker"]}}'::jsonb
           WHERE id IN (9006, 9009, 9014)
          """);
      statement.executeUpdate(
          """
          UPDATE jobs.jobs
             SET details = details || '{"skills_required":{"value":["Kotlin","Kafka"]}}'::jsonb
           WHERE id IN (9002, 9024)
          """);
    }
    analyzePublishedJobs(c);
  }

  // Refresh the base tables of published_matching_jobs as their crawler owner after bulk loads.
  static void analyzePublishedJobs(Connection crawler) throws SQLException {
    try (var statement = crawler.createStatement()) {
      statement.execute(
          "ANALYZE jobs.jobs, jobs.companies, jobs.apply_link_overrides, jobs.job_moderation,"
              + " jobs.job_sources, jobs.board_quarantine, jobs.boards, jobs.last_checked_backfill,"
              + " jobs.publication_holds, jobs.job_vectors");
    }
  }

  private static void monthFacts(Connection c, long id, boolean marked, Integer min, Integer max)
      throws SQLException {
    String shape = ",\"exp_months_%s\":{\"value\":%s,\"source\":\"rules\",\"confidence\":\"high\"}";
    String details =
        "{\"employer_numeric_experience\":"
            + marked
            + (min == null ? "" : shape.formatted("min", min))
            + (max == null ? "" : shape.formatted("max", max))
            + "}";
    fact(c, id, null, null, "", "", null, null, details);
  }

  static void fact(
      Connection c,
      long id,
      Integer salaryMin,
      Integer salaryMax,
      String currency,
      String period,
      Integer stipendMin,
      Integer stipendMax,
      String details)
      throws SQLException {
    try (var ps =
        c.prepareStatement(
            "UPDATE jobs.jobs SET salary_min=?, salary_max=?, salary_currency=?, salary_period=?,"
                + " stipend_min=?, stipend_max=?, details=?::jsonb WHERE id=?")) {
      ps.setObject(1, salaryMin);
      ps.setObject(2, salaryMax);
      ps.setString(3, currency);
      ps.setString(4, period);
      ps.setObject(5, stipendMin);
      ps.setObject(6, stipendMax);
      ps.setString(7, details);
      ps.setLong(8, id);
      if (ps.executeUpdate() != 1) throw new SQLException("job " + id + " was not seeded");
    }
  }

  static void insert(Connection c, Map<String, Long> companies, Job job) throws Exception {
    Long company = companies.get(job.company());
    if (company == null) {
      try (var ps =
          c.prepareStatement(
              "INSERT INTO jobs.companies (name, domain, india_based) VALUES (?,?,true)"
                  + " ON CONFLICT (domain) DO UPDATE SET name = EXCLUDED.name RETURNING id")) {
        ps.setString(1, job.company());
        ps.setString(
            2, job.company().toLowerCase(Locale.ROOT).replaceAll("[^a-z0-9]", "") + ".example");
        try (var rs = ps.executeQuery()) {
          rs.next();
          company = rs.getLong(1);
        }
      }
      companies.put(job.company(), company);
    }
    String text =
        job.description() == null ? "Role summary for " + job.title() + "." : job.description();
    try (var ps =
        c.prepareStatement(
            "INSERT INTO jobs.jobs (id, company_id, title, locations, country_codes, work_mode,"
                + " remote_scope, location_unknown, job_type, experience_min, experience_max,"
                + " posted_at, first_seen_at, apply_url, description, description_hash,"
                + " content_hash, domains) OVERRIDING SYSTEM VALUE VALUES"
                + " (?,?,?,?,?,?,?,false,?,?,?,?,?,?,?,?,?,?)")) {
      ps.setLong(1, job.id());
      ps.setLong(2, company);
      ps.setString(3, job.title());
      ps.setArray(4, c.createArrayOf("text", job.locations()));
      ps.setArray(5, c.createArrayOf("text", job.countries()));
      ps.setString(6, job.scope().isEmpty() ? "onsite" : "remote");
      ps.setString(7, job.scope());
      ps.setString(8, job.type());
      ps.setObject(9, job.min(), Types.SMALLINT);
      ps.setObject(10, job.max(), Types.SMALLINT);
      ps.setObject(
          11,
          job.posted() == null ? null : OffsetDateTime.parse(job.posted()),
          Types.TIMESTAMP_WITH_TIMEZONE);
      ps.setObject(
          12,
          job.posted() == null
              ? OffsetDateTime.parse("2026-10-20T00:00:00Z")
              : OffsetDateTime.now(),
          Types.TIMESTAMP_WITH_TIMEZONE);
      ps.setString(13, job.apply());
      ps.setBytes(14, text.isEmpty() ? new byte[0] : gzip(text));
      ps.setBytes(15, sha(text));
      ps.setBytes(16, sha(job.title()));
      ps.setArray(17, c.createArrayOf("text", job.domains()));
      ps.executeUpdate();
    }
    confirmFixtures(c, job.id(), job.id());
  }

  static void confirmFixtures(Connection c, long first, long last) throws SQLException {
    try (var ps =
        c.prepareStatement(
            """
            INSERT INTO jobs.boards (company_id, platform, token)
            SELECT DISTINCT company_id, 'greenhouse', 'ci-' || company_id
            FROM jobs.jobs WHERE id BETWEEN ? AND ?
            ON CONFLICT (platform, token, tenant, site) DO NOTHING
            """)) {
      ps.setLong(1, first);
      ps.setLong(2, last);
      ps.executeUpdate();
    }
    try (var ps =
        c.prepareStatement(
            """
            INSERT INTO jobs.job_sources (job_id, board_id, source_job_id, content_hash, last_seen_at)
            SELECT j.id, b.id, j.id::text, j.content_hash, statement_timestamp()
            FROM jobs.jobs j JOIN jobs.boards b ON b.token = 'ci-' || j.company_id
            WHERE j.id BETWEEN ? AND ?
            ON CONFLICT (board_id, source_job_id) DO NOTHING
            """)) {
      ps.setLong(1, first);
      ps.setLong(2, last);
      ps.executeUpdate();
    }
  }

  /** java ... JobSeed jdbc:postgresql://127.0.0.1:5432/naukri247_browser */
  public static void main(String[] args) throws Exception {
    try (var c = crawler(args[0])) {
      publicationAccess(c, true);
      var confirmations = seed(c);
      try (var sql = c.createStatement()) {
        sql.execute("UPDATE jobs.jobs SET place_line='Remote, India' WHERE id=9007");
      }
      // Both CI invocations run from test-classes, with different working directories.
      var classes = JobSeed.class.getProtectionDomain().getCodeSource().getLocation();
      Files.writeString(
          Path.of(classes.toURI()).resolveSibling("confirmation-seed.json"),
          com.nimbusds.jose.util.JSONObjectUtils.toJSONString(confirmations));
      // Connected Worker tests use these same rows live and after a real catalog export.
      // Keep the 24 visible IDs and existing cursor boundary intact.
      try (var sql = c.createStatement()) {
        sql.execute(
            """
            UPDATE jobs.jobs SET
              posted_at=CASE id
                WHEN 9001 THEN timestamptz '2026-11-03 18:29:59Z'
                WHEN 9017 THEN timestamptz '2026-11-03 18:30:00Z'
              END,
              date_fact=CASE id
                WHEN 9001 THEN '{"kind":"posted","source":"publishedAt","precision":"instant","approximate":false}'::jsonb
                WHEN 9008 THEN '{"kind":"posted","source":"datePosted","precision":"year","date":"2025","approximate":false}'::jsonb
                WHEN 9009 THEN '{"kind":"posted","source":"datePosted","precision":"month","date":"2026-10","approximate":false}'::jsonb
              END
            WHERE id IN (9001,9008,9009,9017)
            """);
      }
    }
    System.out.println("seeded " + jobs().size() + " CI jobs");
  }

  private JobSeed() {}
}
