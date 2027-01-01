package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import com.nimbusds.jose.util.JSONObjectUtils;
import jakarta.servlet.http.Cookie;
import java.net.URI;
import java.net.URLEncoder;
import java.net.http.*;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.sql.Connection;
import java.time.*;
import java.time.temporal.ChronoUnit;
import java.util.*;
import java.util.concurrent.*;
import java.util.concurrent.atomic.AtomicLong;
import java.util.stream.LongStream;
import org.junit.jupiter.api.*;
import org.junit.jupiter.api.io.TempDir;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.web.server.LocalServerPort;
import org.springframework.dao.DataAccessException;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.test.web.servlet.request.MockMvcRequestBuilders;
import org.springframework.test.web.servlet.setup.MockMvcBuilders;
import org.springframework.transaction.PlatformTransactionManager;
import tools.jackson.databind.json.JsonMapper;

/** CI Postgres with Azure-like roles, seeded by the crawler. */
class JobsIntegrationTest extends JobsIntegrationSupport {
  static final AtomicLong users = new AtomicLong(System.nanoTime() % 1_000_000);

  @LocalServerPort int port;
  @Autowired Accounts a;
  @Autowired Jobs jobs;
  @Autowired JdbcTemplate db;
  @Autowired javax.sql.DataSource dataSource;
  @Autowired PlatformTransactionManager manager;
  @Autowired Settings settings;
  @Autowired MatchingJobs matching;
  @Autowired Tracker tracker;
  @Autowired MatchingJobsRead matchingRead;
  @Autowired org.springframework.beans.factory.ObjectProvider<MatchingJobsRead> reader;
  final HttpClient http = HttpClient.newHttpClient();
  String token;
  long userId;

  @BeforeAll
  static void seed() throws Exception {
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"))) {
      JobSeed.seed(c);
    }
  }

  @Test
  void candidateScanReusesRepeatedArrayValuesAndPreservesPerJobFacts() {
    // Seed jobs include changing skills, an empty location and seven Gurugram rows
    // with different dates and experience. Compare against independent point reads.
    Long[] ids = LongStream.rangeClosed(9014, 9024).boxed().toArray(Long[]::new);
    try {
      for (String mode : List.of("off", "on")) {
        matchingRead.configureReady(mode);
        for (boolean combined : List.of(false, true)) {
          var expected = matchingRead.browseOpenings(ids, combined, combined);
          var where = new MatchingJobsRead.Where(combined);
          where.and("id BETWEEN 9014 AND 9024");
          var rows = new HashMap<Long, MatchingJobsRead.BrowseOpening>();
          var batch =
              matchingRead.candidates(
                  where,
                  ids.length,
                  combined,
                  (job, text) ->
                      assertNull(
                          rows.put(job.id(), new MatchingJobsRead.BrowseOpening(job, text))));
          assertFalse(batch.narrowed());
          assertEquals(ids.length, expected.size());
          assertEquals(ids.length, rows.size());
          for (var row : expected) assertEquals(row, rows.get(row.opening().id()));
          // JobOpening copies each list but retains the decoded, already trimmed strings.
          String city = rows.get(9018L).opening().locations().getFirst();
          assertEquals("Gurugram", city);
          assertSame(city, rows.get(9019L).opening().locations().getFirst(), mode);
        }
      }
    } finally {
      matchingRead.configureReady("off");
    }
  }

  @BeforeEach
  void signIn() {
    clock.reset();
    token = user(true);
  }

  String user(boolean answeredPrompt) {
    String name = "seeker" + users.incrementAndGet();
    var now = java.sql.Timestamp.from(clock.instant());
    db.update(
        "INSERT INTO app.users(email,email_verified_at,username,full_name,created_at,last_login_at,"
            + "profile_prompt_ack_at) VALUES (?,?,?,?,?,?,?)",
        name + "@example.test",
        now,
        name,
        "Job Seeker",
        now,
        now,
        answeredPrompt ? now : null);
    userId = db.queryForObject("SELECT id FROM app.users WHERE username=?", Long.class, name);
    ConsentFixture.accepted(a, userId);
    return a.transaction(() -> a.issueSession(userId)).token();
  }

  HttpResponse<String> get(String path, String session) throws Exception {
    var request = HttpRequest.newBuilder(URI.create("http://127.0.0.1:" + port + path)).GET();
    if (session != null) request.header("Cookie", "__Host-naukri247_session=" + session);
    return http.send(request.build(), HttpResponse.BodyHandlers.ofString());
  }

  Map<String, Object> json(String path) throws Exception {
    var response = get(path, token);
    assertEquals(200, response.statusCode(), path + " " + response.body());
    return JSONObjectUtils.parse(response.body());
  }

  @SuppressWarnings("unchecked")
  static List<Map<String, Object>> jobs(Map<String, Object> page) {
    return (List<Map<String, Object>>) page.get("jobs");
  }

  static List<String> slugs(Map<String, Object> page) {
    return jobs(page).stream().map(job -> (String) job.get("slug")).toList();
  }

  Set<String> found(String query) throws Exception {
    var page = json("/api/jobs?" + query);
    assertTrue(((Number) page.get("total")).intValue() <= Jobs.PAGE || page.get("next") != null);
    return new TreeSet<>(slugs(page));
  }

  static String enc(String value) {
    return URLEncoder.encode(value, StandardCharsets.UTF_8);
  }

  @Test
  void signedOutLockedAndUnansweredSessionsGetNoJobs() throws Exception {
    assertEquals(401, get("/api/jobs", null).statusCode());
    assertEquals(401, get("/api/jobs/9001", "not-a-real-session").statusCode());
    String pending = user(false);
    var prompt = get("/api/jobs", pending);
    assertEquals(409, prompt.statusCode());
    assertFalse(prompt.body().contains("PayPal"));
    db.update("UPDATE app.users SET status='locked' WHERE id=?", userId);
    assertEquals(403, get("/api/jobs/9001", pending).statusCode());
    clock.advance(Duration.ofDays(31));
    assertEquals(401, get("/api/jobs", token).statusCode());
  }

  @Test
  void literalPeriodSurvivesTrackerAndUpgradeOfTheOldCopy(@TempDir Path state) throws Exception {
    Files.setPosixFilePermissions(
        state, java.nio.file.attribute.PosixFilePermissions.fromString("rwx------"));
    var catalog = new OutageCatalog(dataSource, manager, true, state.toString());
    var refresh = Instant.now().truncatedTo(ChronoUnit.SECONDS).minusSeconds(30);
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var sql = c.createStatement()) {
      try {
        sql.execute("DELETE FROM jobs.crawl_runs WHERE notes = 'outage-fixture'");
        putCatalogRefresh(c, refresh, true);
        assertTrue(catalog.refresh());
        var old = catalog.latest();
        // Recreate the strict ten-field file the old API wrote, including its own fence.
        var fence = state.resolve("publication-fence");
        String revision = Files.readAllLines(fence).getFirst();
        Files.writeString(fence, revision + "\n" + old.legacyDigest() + "\n");
        Files.writeString(
            state.resolve(OutageCatalog.FILE),
            old.legacyDigest() + "\n" + new String(old.legacyPayload(), StandardCharsets.UTF_8));
        catalog.cached = null;
        assertArrayEquals(old.legacyPayload(), catalog.latest().payload());

        sql.execute(
            """
            UPDATE jobs.jobs SET date_fact=
              '{"kind":"posted","source":"datePosted","date":"2026-09","precision":"month","approximate":false}'
            WHERE id=9008
            """);
        var detail = json("/api/jobs/9008");
        assertNull(detail.get("postedAt"));
        var fact = (Map<?, ?>) detail.get("publication");
        assertEquals("2026-09", fact.get("value"));
        assertEquals(false, fact.get("approximate"));
        assertEquals(fact, jobs(json("/api/jobs?q=Razorpay")).getFirst().get("publication"));
        tracker.act(token, "9008", Profiles.JSON.readTree("{\"action\":\"save\"}"));
        var entry = tracker.list(token).getFirst();
        var period = new Publication("posted", "datePosted", "2026-09", "month", false);
        assertEquals(period, entry.get("publication"));
        assertEquals(period, tracker.entry(token, (UUID) entry.get("id")).get("publication"));

        assertTrue(catalog.refresh());
        var upgraded = new OutageCatalog(dataSource, manager, true, state.toString()).latest();
        assertEquals(refresh, upgraded.refreshedAt());
        var body = JSONObjectUtils.parse(new String(upgraded.payload(), StandardCharsets.UTF_8));
        assertEquals(24, jobs(body).size());
        var row =
            jobs(body).stream().filter(j -> "9008".equals(j.get("id"))).findFirst().orElseThrow();
        assertEquals(fact, row.get("publication"));
        assertNull(row.get("postedAt"));
        var legacy =
            JSONObjectUtils.parse(new String(upgraded.legacyPayload(), StandardCharsets.UTF_8));
        assertEquals(24, jobs(legacy).size());
        assertTrue(jobs(legacy).stream().noneMatch(j -> j.containsKey("publication")));
        assertFalse(catalog.refresh());
      } finally {
        sql.execute("UPDATE jobs.jobs SET date_fact=NULL WHERE id=9008");
        sql.execute("DELETE FROM jobs.crawl_runs WHERE notes = 'outage-fixture'");
      }
    }
  }

  private static OutageCatalog.Copy concurrentReads(OutageCatalog catalog, LocalDate day)
      throws Exception {
    try (var pool = Executors.newVirtualThreadPerTaskExecutor()) {
      var start = new CountDownLatch(1);
      var reads = new ArrayList<Future<OutageCatalog.Copy>>();
      for (int i = 0; i < 24; i++) {
        reads.add(
            pool.submit(
                () -> {
                  start.await();
                  return catalog.latest(day);
                }));
      }
      start.countDown();
      var first = reads.getFirst().get();
      assertNotNull(first);
      for (var read : reads) assertSame(first, read.get());
      return first;
    }
  }

  @Test
  void cancelledGroupsStillPublishTheList(@TempDir Path state) throws Exception {
    Files.setPosixFilePermissions(
        state, java.nio.file.attribute.PosixFilePermissions.fromString("rwx------"));
    var catalog = new OutageCatalog(dataSource, manager, true, state.toString());
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var sql = c.createStatement()) {
      sql.execute("ALTER VIEW jobs.published_openings RENAME TO saved_openings");
      try {
        sql.execute(
            """
            CREATE VIEW jobs.published_openings AS
            SELECT 9001::bigint AS group_id, ARRAY[9001,9002]::bigint[] AS members
            FROM pg_sleep(15);
            GRANT SELECT ON jobs.published_openings TO naukri247_api
            """);
        putCatalogRefresh(c, Instant.now().minusSeconds(30), true);
        long start = System.nanoTime();
        assertTrue(catalog.refresh());
        long elapsed = TimeUnit.NANOSECONDS.toMillis(System.nanoTime() - start);
        System.out.println("cancelled groups export ms=" + elapsed);
        assertTrue(elapsed >= 3500 && elapsed < 10000);
        var copy = new OutageCatalog(dataSource, manager, true, state.toString()).latest();
        assertTrue(copy.confirmations().containsKey(9001L));
        assertFalse(new String(copy.payload(), StandardCharsets.UTF_8).contains("openingRank"));
      } finally {
        sql.execute("DROP VIEW IF EXISTS jobs.published_openings");
        sql.execute("ALTER VIEW jobs.saved_openings RENAME TO published_openings");
        sql.execute("DELETE FROM jobs.crawl_runs WHERE notes='outage-fixture'");
      }
    }
  }

  @Test
  void oneFilteredCopyPerDayFenceAndExport(@TempDir Path state) throws Exception {
    Files.setPosixFilePermissions(
        state, java.nio.file.attribute.PosixFilePermissions.fromString("rwx------"));
    var catalog = new OutageCatalog(dataSource, manager, true, state.toString());
    var today = LocalDate.now(ZoneId.of("Asia/Kolkata"));
    var fence = state.resolve("publication-fence");
    try (var crawler = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var sql = crawler.createStatement()) {
      try {
        var at = Instant.now().minusSeconds(60);
        putCatalogRefresh(crawler, at, true);
        sql.execute(
            "UPDATE jobs.jobs SET apply_by=(statement_timestamp() AT TIME ZONE"
                + " 'Asia/Kolkata')::date WHERE id=9001");
        assertTrue(catalog.refresh());
        var original = catalog.latest(today);
        var next = concurrentReads(catalog, today.plusDays(1));
        assertFalse(next.confirmations().containsKey(9001L));
        assertSame(original, catalog.cached);
        assertTrue(original.confirmations().containsKey(9001L));
        var later = concurrentReads(catalog, today.plusDays(2));
        assertNotSame(next, later);
        assertSame(original, catalog.cached);
        var oldFence = Files.readString(fence);
        putCatalogRefresh(crawler, at.plusSeconds(30), true);
        assertTrue(catalog.refresh());
        var replacement = concurrentReads(catalog, today.plusDays(2));
        assertNotSame(later, replacement);
        assertNotEquals(later.digest(), replacement.digest());
        var good = Files.readString(fence);
        Files.writeString(fence, oldFence);
        assertNull(catalog.latest(today.plusDays(2)));
        Files.writeString(fence, good);
        assertNotNull(catalog.latest(today.plusDays(2)));
        sql.execute("UPDATE jobs.jobs SET apply_by=NULL WHERE id=9001");
        assertNull(catalog.latest(today.plusDays(2)));
      } finally {
        sql.execute("UPDATE jobs.jobs SET apply_by=NULL WHERE id=9001");
        sql.execute("DELETE FROM jobs.crawl_runs WHERE notes='outage-fixture'");
      }
    }
  }

  @Test
  void closingDayFiltersSavedCopyAndBothCursorDirections(@TempDir Path state) throws Exception {
    Files.setPosixFilePermissions(
        state, java.nio.file.attribute.PosixFilePermissions.fromString("rwx------"));
    var catalog = new OutageCatalog(dataSource, manager, true, state.toString());
    try (var crawler = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var sql = crawler.createStatement()) {
      try {
        putCatalogRefresh(crawler, Instant.now().minusSeconds(30), true);
        sql.execute(
            "UPDATE jobs.jobs SET apply_by=(statement_timestamp() AT TIME ZONE"
                + " 'Asia/Kolkata')::date WHERE id=9001");
        assertTrue(catalog.refresh());
        assertTrue(catalog.containsEligible(9001));
        var tomorrow = LocalDate.now(ZoneId.of("Asia/Kolkata")).plusDays(1);
        OutageCatalog.Copy copy;
        sql.execute("REVOKE SELECT ON jobs.published_hold_revision FROM naukri247_api");
        try {
          var restarted = new OutageCatalog(dataSource, manager, true, state.toString());
          copy = restarted.latest(tomorrow);
        } finally {
          sql.execute("GRANT SELECT ON jobs.published_hold_revision TO naukri247_api");
        }
        assertNotNull(copy);
        assertFalse(copy.confirmations().containsKey(9001L));
        for (byte[] bytes : List.of(copy.payload(), copy.datePayload(), copy.legacyPayload())) {
          var body = JSONObjectUtils.parse(new String(bytes, StandardCharsets.UTF_8));
          assertEquals(23, jobs(body).size());
          assertEquals(23, ((Number) body.get("jobCount")).intValue());
          assertFalse(jobs(body).stream().anyMatch(row -> "9001".equals(row.get("id"))));
        }
        sql.execute("UPDATE jobs.jobs SET apply_by='2001-01-01' WHERE id=9001");
        assertFalse(catalog.containsEligible(9001));
        assertEquals(404, get("/api/jobs/9001", token).statusCode());
        var first = json("/api/jobs");
        assertEquals(23, ((Number) first.get("total")).intValue());
        assertFalse(slugs(first).contains("9001"));
        var second = json("/api/jobs?after=" + first.get("next"));
        assertEquals(3, jobs(second).size());
        assertEquals(slugs(first), slugs(json("/api/jobs?before=" + second.get("prev"))));
      } finally {
        sql.execute("UPDATE jobs.jobs SET apply_by=NULL WHERE id=9001");
        sql.execute("DELETE FROM jobs.crawl_runs WHERE notes='outage-fixture'");
      }
    }
  }

  @Test
  void savedCatalogAdvancesOnlyAfterCompleteQualifyingExports(@TempDir Path state)
      throws Exception {
    Files.setPosixFilePermissions(
        state, java.nio.file.attribute.PosixFilePermissions.fromString("rwx------"));
    var catalog = new OutageCatalog(dataSource, manager, true, state.toString());
    assertEquals(401, get("/api/jobs/outage/catalog", null).statusCode());
    assertEquals(401, get("/api/jobs/outage/catalog", "forged").statusCode());
    assertEquals(409, get("/api/jobs/outage/catalog", user(false)).statusCode());
    String database = System.getenv("NAUKRI247_DATABASE_URL");
    var first = Instant.now().truncatedTo(ChronoUnit.SECONDS).minusSeconds(180);
    var second = first.plusSeconds(60);
    var third = second.plusSeconds(60);
    var path = state.resolve(OutageCatalog.FILE);
    try (var crawler = JobSeed.crawler(database);
        var sql = crawler.createStatement()) {
      sql.execute("DELETE FROM jobs.crawl_runs WHERE notes = 'outage-fixture'");
      putCatalogRefresh(crawler, first, false);
      assertFalse(catalog.refresh());
      assertNull(catalog.latest());
      putCatalogRefresh(crawler, first, true);
      Instant before = Instant.now();
      assertTrue(catalog.refresh());
      var original = catalog.latest();
      assertNotNull(original);
      assertTrue(catalog.containsEligible(9001));
      assertFalse(catalog.containsEligible(99999));
      var body = JSONObjectUtils.parse(new String(original.payload(), StandardCharsets.UTF_8));
      assertEquals(
          Set.of("schemaVersion", "exportedAt", "refreshedAt", "jobCount", "jobs"), body.keySet());
      assertEquals(1, ((Number) body.get("schemaVersion")).intValue());
      assertEquals(first, Instant.parse((String) body.get("refreshedAt")));
      Instant exported = Instant.parse((String) body.get("exportedAt"));
      assertFalse(exported.isBefore(before));
      assertFalse(exported.isAfter(Instant.now()));
      assertEquals(24, ((Number) body.get("jobCount")).intValue());
      var job =
          jobs(body).stream().filter(row -> "9001".equals(row.get("id"))).findFirst().orElseThrow();
      assertEquals(
          Set.of(
              "id",
              "title",
              "company",
              "domains",
              "applyUrl",
              "postedAt",
              "publication",
              "locations",
              "experienceMin",
              "experienceMax",
              "lastCheckedAt"),
          job.keySet());
      assertEquals("Sr Software Engineer", job.get("title"));
      assertEquals("https://example.com/jobs/paypal", job.get("applyUrl"));
      assertEquals(
          2,
          ChronoUnit.DAYS.between(
              Instant.parse((String) job.get("lastCheckedAt"))
                  .atZone(ZoneId.of("Asia/Kolkata"))
                  .toLocalDate(),
              LocalDate.now(ZoneId.of("Asia/Kolkata"))));
      assertFalse(catalog.refresh());
      assertEquals(original.digest(), catalog.latest().digest());
      putCatalogRefresh(crawler, second, true);
      sql.execute("REVOKE SELECT ON jobs.published_jobs FROM naukri247_api");
      try {
        assertThrows(DataAccessException.class, catalog::refresh);
        assertEquals(original.digest(), catalog.latest().digest());
        assertEquals(503, get("/api/jobs", token).statusCode());
        assertEquals(200, get("/api/auth/me", token).statusCode());
      } finally {
        sql.execute("GRANT SELECT ON jobs.published_jobs TO naukri247_api");
      }
      // A bad row at the end of the read must never leave the earlier rows in the visible file.
      sql.execute(
          "UPDATE jobs.job_sources SET last_seen_at=last_seen_at + interval '2 days' WHERE"
              + " job_id=9024");
      try {
        assertThrows(IllegalArgumentException.class, catalog::refresh);
        assertArrayEquals(original.payload(), catalog.latest().payload());
      } finally {
        sql.execute(
            "UPDATE jobs.job_sources SET last_seen_at=last_seen_at - interval '2 days' WHERE"
                + " job_id=9024");
      }
      try (var lockFile =
              java.nio.channels.FileChannel.open(
                  state.resolve("refresh.lock"), java.nio.file.StandardOpenOption.WRITE);
          var lock = lockFile.lock()) {
        assertFalse(catalog.refresh());
        assertEquals(original.digest(), catalog.latest().digest());
      }
      assertTrue(catalog.refresh());
      var newer = catalog.latest();
      assertEquals(second, newer.refreshedAt());
      assertNotEquals(original.digest(), newer.digest());
      sql.execute("DELETE FROM jobs.crawl_runs WHERE notes = 'outage-fixture'");
      putCatalogRefresh(crawler, first, true);
      assertFalse(catalog.refresh());
      assertEquals(newer.digest(), catalog.latest().digest());
      byte[] valid = Files.readAllBytes(path);
      byte[] corrupt = valid.clone();
      corrupt[corrupt.length - 2] ^= 1;
      var changedAt = Files.getLastModifiedTime(path);
      Files.write(path, corrupt);
      Files.setLastModifiedTime(path, changedAt);
      assertNull(catalog.latest());
      Files.writeString(path, "partial");
      assertNull(catalog.latest());
      Files.write(path, valid);
      assertEquals(newer.digest(), catalog.latest().digest());
      putCatalogRefresh(crawler, third, true);
      assertTrue(catalog.refresh());
      assertEquals(third, catalog.latest().refreshedAt());
      assertEquals(
          java.nio.file.attribute.PosixFilePermissions.fromString("rw-------"),
          Files.getPosixFilePermissions(path));
    } finally {
      try (var crawler = JobSeed.crawler(database);
          var sql = crawler.createStatement()) {
        sql.execute("DELETE FROM jobs.crawl_runs WHERE notes = 'outage-fixture'");
      }
    }
  }

  @Test
  void unsureJobKeepsSavedSnapshotButLeavesAlertsAndDetail() throws Exception {
    var save = JsonMapper.builder().build().readTree("{\"action\":\"save\"}");
    var since = OffsetDateTime.parse("2000-01-01T00:00:00Z");
    try (var crawler = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var sql = crawler.createStatement()) {
      assertEquals(
          1,
          matchingRead
              .alertCandidates(new MatchingJobsRead.Where(), since, 9000, 9001, 1, false)
              .size());
      tracker.act(token, "9001", save);
      try {
        sql.execute("UPDATE jobs.jobs SET tech_unsure = true WHERE id = 9001");
        assertTrue(
            matchingRead
                .alertCandidates(new MatchingJobsRead.Where(), since, 9000, 9001, 1, false)
                .isEmpty());
        assertEquals(404, get("/api/jobs/9001", token).statusCode());
        assertEquals(404, get("/api/jobs/9001/preview", null).statusCode());
        var snapshot = tracker.list(token).getFirst();
        assertEquals("9001", snapshot.get("jobId"));
        assertEquals("saved", snapshot.get("status"));
      } finally {
        sql.execute("UPDATE jobs.jobs SET tech_unsure = false WHERE id = 9001");
        db.update("DELETE FROM app.applications WHERE user_id=? AND job_id=9001", userId);
      }
    }
  }

  @Test
  void publicationHoldHidesEverySurfaceUntilACleanExport(@TempDir Path state) throws Exception {
    Files.setPosixFilePermissions(
        state, java.nio.file.attribute.PosixFilePermissions.fromString("rwx------"));
    var catalog = new OutageCatalog(dataSource, manager, true, state.toString());
    String database = System.getenv("NAUKRI247_DATABASE_URL");
    var at = Instant.now().truncatedTo(ChronoUnit.SECONDS).minusSeconds(30);
    long revisionBefore = 0;
    try (var crawler = JobSeed.crawler(database);
        var sql = crawler.createStatement()) {
      sql.execute("DELETE FROM jobs.crawl_runs WHERE notes = 'hold-fixture'");
      revisionBefore = count(sql, "SELECT revision FROM jobs.publication_hold_state");
      try (var insert =
          crawler.prepareStatement(
              """
              INSERT INTO jobs.crawl_runs (started_at, finished_at, catalog_refreshed_at, notes)
              VALUES (?, ?, ?, 'hold-fixture')
              """)) {
        var stamp = java.sql.Timestamp.from(at);
        insert.setTimestamp(1, stamp);
        insert.setTimestamp(2, stamp);
        insert.setTimestamp(3, stamp);
        insert.executeUpdate();
      }
      assertTrue(catalog.refresh());
      assertTrue(catalog.containsEligible(9001));
      byte[] older = Files.readAllBytes(state.resolve(OutageCatalog.FILE));
      sql.execute(
          """
          INSERT INTO jobs.publication_holds (
              job_id, reason, batch_id, before_domains, before_subdomains)
          VALUES (9001, 'synthetic catalog relevance hold', 'synthetic-ci',
                  ARRAY['software_it'], ARRAY['software_general'])
          """);
      sql.execute(
          "UPDATE jobs.publication_hold_state SET revision = revision + 1, changed_at = now()");
      assertNull(catalog.latest());
      assertFalse(catalog.containsEligible(9001));
      Files.write(state.resolve(OutageCatalog.FILE), older);
      Files.setPosixFilePermissions(
          state.resolve(OutageCatalog.FILE),
          java.nio.file.attribute.PosixFilePermissions.fromString("rw-------"));
      assertNull(catalog.latest());
      assertTrue(catalog.refresh());
      var body =
          JSONObjectUtils.parse(new String(catalog.latest().payload(), StandardCharsets.UTF_8));
      assertTrue(jobs(body).stream().noneMatch(row -> "9001".equals(row.get("id"))));
      assertFalse(catalog.containsEligible(9001));
      assertEquals(0L, count(sql, "SELECT count(*) FROM jobs.published_jobs WHERE id=9001"));
      assertEquals(
          0L, count(sql, "SELECT count(*) FROM jobs.published_matching_jobs WHERE id=9001"));
      assertEquals(1L, count(sql, "SELECT count(*) FROM jobs.jobs WHERE id=9001"));
      assertEquals(404, get("/api/jobs/9001", token).statusCode());
      assertEquals(404, get("/api/jobs/9001/preview", null).statusCode());
      assertEquals(
          java.nio.file.attribute.PosixFilePermissions.fromString("rw-------"),
          Files.getPosixFilePermissions(state.resolve("publication-fence")));
    } finally {
      try (var crawler = JobSeed.crawler(database);
          var sql = crawler.createStatement()) {
        sql.execute(
            """
            UPDATE jobs.publication_holds
            SET active = false, released_at = now()
            WHERE job_id = 9001 AND batch_id = 'synthetic-ci' AND active
            """);
        try (var restore =
            crawler.prepareStatement(
                "UPDATE jobs.publication_hold_state SET revision = ?, changed_at = now()")) {
          restore.setLong(1, revisionBefore);
          restore.executeUpdate();
        }
        sql.execute("DELETE FROM jobs.crawl_runs WHERE notes = 'hold-fixture'");
      }
    }
  }

  @Test
  void hiddenTechUsesCurrentFieldsButNeverEntersTheSavedCopy(@TempDir Path state) throws Exception {
    Files.setPosixFilePermissions(
        state, java.nio.file.attribute.PosixFilePermissions.fromString("rwx------"));
    var copy = new OutageCatalog(dataSource, manager, true, state.toString());
    String database = System.getenv("NAUKRI247_DATABASE_URL");
    try (var crawler = JobSeed.crawler(database);
        var sql = crawler.createStatement()) {
      try {
        sql.execute(
            """
            INSERT INTO jobs.crawl_runs (started_at,finished_at,catalog_refreshed_at,notes)
            VALUES (now(),now(),now(),'hidden-tech-fixture');
            UPDATE jobs.jobs SET tech_unsure=true WHERE id=9001;
            INSERT INTO jobs.job_vectors(job_id,model,recipe,text_hash,vector,text_chars)
            SELECT id,'BAAI/bge-small-en-v1.5','r1',jobs.job_text_hash(title,description_hash),
                   decode(repeat('01',384),'hex'),200 FROM jobs.jobs WHERE id=9001;
            INSERT INTO jobs.job_roles(job_id,labels,best,gap,table_version,lead)
            VALUES (9001,'{embedded_firmware}','embedded_firmware',0.1,'test',0.2)
            """);
        assertEquals(23, count(sql, Jobs.STATS_COUNTS_SQL));
        assertTrue(found("q=paypal&field=software_it").isEmpty());
        sql.execute("UPDATE jobs.hidden_tech SET enabled=true");
        assertEquals(24, count(sql, Jobs.STATS_COUNTS_SQL));
        assertEquals(24, count(sql, Jobs.HERO_SNAPSHOT_SQL));
        for (var field : Jobs.DOMAINS)
          assertEquals(Set.of("9001"), found("q=paypal&field=" + field));
        assertTrue(copy.refresh());
        assertFalse(copy.containsEligible(9001));
        assertTrue(copy.containsEligible(9002));
        sql.execute("REVOKE SELECT ON jobs.published_jobs FROM naukri247_api");
        sql.execute("REVOKE SELECT ON jobs.published_hold_revision FROM naukri247_api");
        try {
          var restarted = new OutageCatalog(dataSource, manager, true, state.toString());
          var saved = restarted.latest();
          assertNotNull(saved);
          var body = JSONObjectUtils.parse(new String(saved.payload(), StandardCharsets.UTF_8));
          assertEquals(23, jobs(body).size());
          assertFalse(restarted.containsEligible(9001));
          assertTrue(restarted.containsEligible(9002));
        } finally {
          sql.execute("GRANT SELECT ON jobs.published_jobs TO naukri247_api");
          sql.execute("GRANT SELECT ON jobs.published_hold_revision TO naukri247_api");
        }
        sql.execute("UPDATE jobs.hidden_tech SET enabled=false");
        assertNotNull(copy.latest());
        assertFalse(copy.containsEligible(9001));
      } finally {
        sql.execute(
            """
            UPDATE jobs.hidden_tech SET enabled=false;
            DELETE FROM jobs.job_vectors WHERE job_id=9001;
            UPDATE jobs.jobs SET tech_unsure=false WHERE id=9001;
            DELETE FROM jobs.crawl_runs WHERE notes='hidden-tech-fixture'
            """);
      }
    }
  }

  @Test
  void outageFallbackServesAFenceBoundExportWhenJobsReadsFail(@TempDir Path state)
      throws Exception {
    Files.setPosixFilePermissions(
        state, java.nio.file.attribute.PosixFilePermissions.fromString("rwx------"));
    // Keep the scheduled bean disabled. Only this unscheduled catalog and its
    // restart below know the temporary directory containing refresh.lock.
    var testCatalog = new OutageCatalog(dataSource, manager, true, state.toString());
    var testTracker = new Tracker(a, jobs, testCatalog);
    var controller = new JobsController(jobs, settings, testCatalog, matching);
    var mvc = MockMvcBuilders.standaloneSetup(controller).build();
    String database = System.getenv("NAUKRI247_DATABASE_URL");
    var at = Instant.now().truncatedTo(ChronoUnit.SECONDS).minus(2, ChronoUnit.DAYS);
    long revisionBefore = 0;
    var hide = JsonMapper.builder().build().readTree("{\"action\":\"hide\"}");
    try (var crawler = JobSeed.crawler(database);
        var sql = crawler.createStatement()) {
      sql.execute("DELETE FROM jobs.crawl_runs WHERE notes = 'fallback-fixture'");
      revisionBefore = count(sql, "SELECT revision FROM jobs.publication_hold_state");
      try (var insert =
          crawler.prepareStatement(
              """
              INSERT INTO jobs.crawl_runs (started_at, finished_at, catalog_refreshed_at, notes)
              VALUES (?, ?, ?, 'fallback-fixture')
              """)) {
        var stamp = java.sql.Timestamp.from(at);
        insert.setTimestamp(1, stamp);
        insert.setTimestamp(2, stamp);
        insert.setTimestamp(3, stamp);
        insert.executeUpdate();
      }
      assertTrue(testCatalog.refresh());
      byte[] good = Files.readAllBytes(state.resolve(OutageCatalog.FILE));
      assertTrue(
          new String(testCatalog.latest().payload(), StandardCharsets.UTF_8).contains("\"9001\""));
      sql.execute("REVOKE SELECT ON jobs.published_jobs FROM naukri247_api");
      sql.execute("REVOKE SELECT ON jobs.published_hold_revision FROM naukri247_api");
      try {
        assertNotNull(testCatalog.latest());
        assertTrue(testCatalog.containsEligible(9001));
        var request = MockMvcRequestBuilders.get("/api/jobs/outage/catalog");
        request.cookie(new Cookie("__Host-naukri247_session", token));
        var response = mvc.perform(request).andReturn().getResponse();
        assertEquals(200, response.getStatus(), response.getContentAsString());
        assertArrayEquals(testCatalog.latest().legacyPayload(), response.getContentAsByteArray());
        assertFalse(response.getContentAsString().contains("\"publication\""));
        assertEquals(
            testCatalog.latest().legacyDigest(), response.getHeader("X-Naukri247-Snapshot-SHA256"));
        // The intermediate Worker expected UTC days and rejected unrounded periods.
        var prior = MockMvcRequestBuilders.get("/api/jobs/outage/catalog");
        prior.cookie(new Cookie("__Host-naukri247_session", token));
        prior.header("X-Naukri247-Publication", "1");
        var fallback = mvc.perform(prior).andReturn().getResponse();
        assertEquals(200, fallback.getStatus());
        assertArrayEquals(testCatalog.latest().legacyPayload(), fallback.getContentAsByteArray());
        assertEquals(
            testCatalog.latest().legacyDigest(), fallback.getHeader("X-Naukri247-Snapshot-SHA256"));
        request.header("X-Naukri247-Publication", "2");
        response = mvc.perform(request).andReturn().getResponse();
        assertEquals(
            testCatalog.latest().digest(), response.getHeader("X-Naukri247-Snapshot-SHA256"));
        assertArrayEquals(testCatalog.latest().payload(), response.getContentAsByteArray());
        assertTrue(response.getContentAsString().contains("\"publication\""));
        assertEquals(401, get("/api/jobs/outage/catalog", null).statusCode());
        assertEquals(200, get("/api/auth/me", token).statusCode());
        assertEquals("hidden", testTracker.act(token, "9001", hide).get("visibility"));
      } finally {
        sql.execute("GRANT SELECT ON jobs.published_jobs TO naukri247_api");
        sql.execute("GRANT SELECT ON jobs.published_hold_revision TO naukri247_api");
        db.update("DELETE FROM app.job_actions WHERE user_id=? AND job_id=9001", userId);
      }
      var refreshed =
          count(sql, "SELECT count(*) FROM jobs.crawl_runs WHERE notes = 'fallback-fixture'");
      sql.execute(
          """
          INSERT INTO jobs.publication_holds (
              job_id, reason, batch_id, before_domains, before_subdomains)
          VALUES (9001, 'synthetic catalog relevance hold', 'fallback-ci',
                  ARRAY['software_it'], ARRAY['software_general'])
          """);
      sql.execute(
          "UPDATE jobs.publication_hold_state SET revision = revision + 1, changed_at = now()");
      assertNull(testCatalog.latest());
      assertTrue(testCatalog.refresh());
      assertEquals(
          refreshed,
          count(sql, "SELECT count(*) FROM jobs.crawl_runs WHERE notes = 'fallback-fixture'"));
      assertFalse(
          new String(testCatalog.latest().payload(), StandardCharsets.UTF_8).contains("\"9001\""));
      Files.write(state.resolve(OutageCatalog.FILE), good);
      Files.setPosixFilePermissions(
          state.resolve(OutageCatalog.FILE),
          java.nio.file.attribute.PosixFilePermissions.fromString("rw-------"));
      testCatalog.cached = null;
      assertNull(testCatalog.latest());
      assertFalse(testCatalog.containsEligible(9001));
      var restarted = new OutageCatalog(dataSource, manager, true, state.toString());
      assertNull(restarted.latest());
      Files.writeString(
          state.resolve("publication-fence"), "0\n" + "0123456789abcdef".repeat(4) + "\n");
      testCatalog.cached = null;
      assertNull(testCatalog.latest());
      assertTrue(testCatalog.refresh());
      var pool = Executors.newFixedThreadPool(2);
      try {
        var left = pool.submit(() -> testCatalog.latest());
        var right = pool.submit(() -> testCatalog.latest());
        assertFalse(new String(left.get().payload(), StandardCharsets.UTF_8).contains("\"9001\""));
        assertFalse(new String(right.get().payload(), StandardCharsets.UTF_8).contains("\"9001\""));
      } finally {
        pool.shutdownNow();
      }
      var missing = assertThrows(ApiError.class, () -> testTracker.act(token, "9001", hide));
      assertEquals(404, missing.status);
    } finally {
      try (var crawler = JobSeed.crawler(database);
          var sql = crawler.createStatement()) {
        sql.execute("GRANT SELECT ON jobs.published_jobs TO naukri247_api");
        sql.execute("GRANT SELECT ON jobs.published_hold_revision TO naukri247_api");
        sql.execute(
            """
            UPDATE jobs.publication_holds
            SET active = false, released_at = now()
            WHERE job_id = 9001 AND batch_id = 'fallback-ci' AND active
            """);
        try (var restore =
            crawler.prepareStatement(
                "UPDATE jobs.publication_hold_state SET revision = ?, changed_at = now()")) {
          restore.setLong(1, revisionBefore);
          restore.executeUpdate();
        }
        sql.execute("DELETE FROM jobs.crawl_runs WHERE notes = 'fallback-fixture'");
      }
      db.update("DELETE FROM app.job_actions WHERE user_id=? AND job_id=9001", userId);
    }
  }

  private static long count(java.sql.Statement sql, String query) throws Exception {
    try (var rs = sql.executeQuery(query)) {
      rs.next();
      return rs.getLong(1);
    }
  }

  private static void putCatalogRefresh(Connection connection, Instant at, boolean qualifies)
      throws Exception {
    var finish = java.sql.Timestamp.from(at);
    try (var sql =
        connection.prepareStatement(
            """
            INSERT INTO jobs.crawl_runs (started_at, finished_at, catalog_refreshed_at, notes)
            VALUES (?, ?, ?, 'outage-fixture')
            """)) {
      sql.setTimestamp(1, finish);
      sql.setTimestamp(2, finish);
      sql.setTimestamp(3, qualifies ? finish : null);
      sql.executeUpdate();
    }
  }

  @Test
  void statsAreAggregateTotalsThatMatchTheSeededListWithoutASession() throws Exception {
    jobs.stats = null;
    var response = get("/api/stats", null);
    assertEquals(200, response.statusCode(), response.body());
    var stats = JSONObjectUtils.parse(response.body());
    assertEquals(
        Set.of(
            "jobs", "companies", "internships", "fullTime", "updatedAt", "activityAt", "liveUntil"),
        stats.keySet());
    assertEquals(
        db.queryForObject("SELECT count(*) FROM jobs.published_jobs", Long.class),
        ((Number) stats.get("jobs")).longValue());
    assertEquals(24L, ((Number) stats.get("jobs")).longValue());
    assertEquals(
        db.queryForObject("SELECT count(DISTINCT company) FROM jobs.published_jobs", Long.class),
        ((Number) stats.get("companies")).longValue());
    assertEquals(
        db.queryForObject(
            "SELECT count(*) FROM jobs.published_jobs WHERE job_type='internship'", Long.class),
        ((Number) stats.get("internships")).longValue());
    assertEquals(
        db.queryForObject(
            "SELECT count(*) FROM jobs.published_jobs WHERE job_type='full-time'", Long.class),
        ((Number) stats.get("fullTime")).longValue());
    assertNotNull(
        db.queryForObject(
            "SELECT max(listed_at) FROM jobs.published_jobs", java.sql.Timestamp.class));
    assertNull(stats.get("updatedAt"));
    assertNotNull(stats.get("activityAt"));
    assertNull(stats.get("liveUntil"));
    assertFalse(Jobs.HERO_SNAPSHOT_SQL.contains(";"));
    assertEquals(1, countOf(Jobs.HERO_SNAPSHOT_SQL, "FROM jobs.published_jobs"));
    assertEquals(1, countOf(Jobs.HERO_SNAPSHOT_SQL, "jobs.catalog_activity"));
    assertTrue(Jobs.HERO_SNAPSHOT_SQL.contains("jobs.catalog_status"));
    assertFalse(Jobs.STATS_COUNTS_SQL.toLowerCase(Locale.ROOT).contains("listed_at"));
    assertEquals("SELECT refreshed_at FROM jobs.catalog_status", Jobs.CATALOG_REFRESHED_SQL);
    assertEquals("private, no-store", response.headers().firstValue("Cache-Control").orElse(""));
    // Totals only: no titles or company names, and no crawl diagnostics.
    assertFalse(response.body().contains("PayPal"));
    assertFalse(response.body().contains("Engineer"));
    assertFalse(response.body().contains("crawl"));
  }

  @Test
  void statsUseTheLatestQualifyingCatalogRefreshAndIgnoreNewerActivity() throws Exception {
    jobs.stats = null;
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"))) {
      try (var s = c.createStatement()) {
        s.execute(
            "INSERT INTO jobs.crawl_runs (started_at, finished_at, platform, board, boards_ok,"
                + " boards_not_modified, boards_failed, jobs_new, notes, error,"
                + " catalog_refreshed_at) VALUES ('2026-11-06 03:08:00+00','2026-11-06"
                + " 03:08:00+00','','',130,8,0,12, '02d-fixture','','2026-11-06 03:08:00+00'),"
                + " ('2026-11-09 01:08:00+00','2026-11-09 01:08:00+00','','',49,0,51,40,"
                + " '02d-fixture','',NULL), ('2026-11-08 03:08:00+00','2026-11-08"
                + " 03:08:00+00','greenhouse','',20,0,0,3, '02d-fixture','',NULL), ('2026-11-08"
                + " 04:08:00+00','2026-11-08 04:08:00+00','','secret-board',1,0,0,1,"
                + " '02d-fixture','',NULL), ('2026-11-08 05:08:00+00','2026-11-08"
                + " 05:08:00+00','','',0,0,138,0, '02d-fixture','timeout',NULL), ('2026-11-09"
                + " 03:08:00+00','2026-11-09 03:08:00+00','','',0,0,0,0, '02d-fixture','',NULL),"
                + " ('2026-11-07 08:00:00+00','2026-11-07 08:00:00+00','','',138,0,0,0,"
                + " '02d-fixture','','2026-11-07 08:00:00+00'), ('2026-11-08"
                + " 02:30:00+00','2026-11-08 02:30:00+00','','',0,69,69,0,"
                + " '02d-fixture','','2026-11-08 02:30:00+00')");
      }
    }
    try {
      var response = get("/api/stats", null);
      assertEquals(200, response.statusCode(), response.body());
      var stats = JSONObjectUtils.parse(response.body());
      assertEquals(
          Instant.parse("2026-11-08T02:30:00Z"), Instant.parse((String) stats.get("updatedAt")));
      assertNotEquals(
          db.queryForObject(
                  "SELECT max(listed_at) FROM jobs.published_jobs", java.sql.Timestamp.class)
              .toInstant(),
          Instant.parse((String) stats.get("updatedAt")));
      assertNotEquals(stats.get("updatedAt"), stats.get("activityAt"));
      assertNull(stats.get("liveUntil"));
      for (String leaked :
          List.of("greenhouse", "secret-board", "timeout", "02d-fixture", "crawl_runs", "PayPal"))
        assertFalse(response.body().contains(leaked), leaked);
    } finally {
      try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"))) {
        try (var s = c.createStatement()) {
          s.execute("DELETE FROM jobs.crawl_runs WHERE notes = '02d-fixture'");
        }
      }
      jobs.stats = null;
    }
  }

  @Test
  void statsFollowCommittedCatalogActivityAndDropAnExpiredLease() throws Exception {
    jobs.stats = null;
    long jobId = -1;
    OffsetDateTime original = null;
    UUID run = null;
    try {
      var coverageBefore = JSONObjectUtils.parse(get("/api/coverage", null).body());
      try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
          var q =
              c.prepareStatement(
                  "SELECT id, updated_at FROM jobs.jobs WHERE id IN (SELECT id FROM"
                      + " jobs.published_jobs) ORDER BY id LIMIT 1");
          var found = q.executeQuery()) {
        assertTrue(found.next());
        jobId = found.getLong(1);
        original = found.getObject(2, OffsetDateTime.class);
      }
      var baseline = JSONObjectUtils.parse(get("/api/stats", null).body());
      long published = ((Number) baseline.get("jobs")).longValue();
      try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"))) {
        c.setAutoCommit(false);
        try {
          try (var sql = c.prepareStatement("UPDATE jobs.jobs SET updated_at = ? WHERE id = ?")) {
            sql.setObject(1, OffsetDateTime.parse("2031-01-01T00:00:00Z"));
            sql.setLong(2, jobId);
            sql.executeUpdate();
          }
          c.rollback();
        } finally {
          c.setAutoCommit(true);
        }
      }
      jobs.stats = null;
      var rolled = JSONObjectUtils.parse(get("/api/stats", null).body());
      assertEquals(baseline.get("activityAt"), rolled.get("activityAt"));
      assertEquals(published, ((Number) rolled.get("jobs")).longValue());

      try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
          var sql = c.prepareStatement("UPDATE jobs.jobs SET updated_at = ? WHERE id = ?")) {
        sql.setObject(1, OffsetDateTime.parse("2030-01-02T03:04:05Z"));
        sql.setLong(2, jobId);
        sql.executeUpdate();
      }
      jobs.stats = null;
      var edited = JSONObjectUtils.parse(get("/api/stats", null).body());
      assertEquals("2030-01-02T03:04:05Z", edited.get("activityAt"));
      assertEquals(published, ((Number) edited.get("jobs")).longValue());
      assertEquals(baseline.get("updatedAt"), edited.get("updatedAt"));

      try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
          var sql =
              c.prepareStatement(
                  "INSERT INTO jobs.job_closures (id, closed_at) VALUES (910000099, ?)")) {
        sql.setObject(1, OffsetDateTime.parse("2032-06-01T00:00:00Z"));
        sql.executeUpdate();
      }
      jobs.stats = null;
      var hiddenClosure = JSONObjectUtils.parse(get("/api/stats", null).body());
      assertEquals(edited.get("activityAt"), hiddenClosure.get("activityAt"));
      try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
          var sql =
              c.prepareStatement(
                  "UPDATE jobs.job_closures SET catalog_at = ? WHERE id = 910000099")) {
        sql.setObject(1, OffsetDateTime.parse("2032-06-01T00:00:00Z"));
        sql.executeUpdate();
      }
      jobs.stats = null;
      var closed = JSONObjectUtils.parse(get("/api/stats", null).body());
      assertEquals("2032-06-01T00:00:00Z", closed.get("activityAt"));
      assertEquals(published, ((Number) closed.get("jobs")).longValue());
      var coverageAfter = JSONObjectUtils.parse(get("/api/coverage", null).body());
      assertEquals(coverageBefore.get("updatedAt"), coverageAfter.get("updatedAt"));

      clock.reset();
      Instant until = clock.instant().truncatedTo(ChronoUnit.MILLIS).plusSeconds(5);
      run = UUID.randomUUID();
      try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
          var sql =
              c.prepareStatement(
                  "INSERT INTO jobs.catalog_leases (run_id, expires_at) VALUES (?, ?)")) {
        sql.setObject(1, run);
        sql.setObject(2, until.atOffset(ZoneOffset.UTC));
        sql.executeUpdate();
      }
      jobs.stats = null;
      var live = JSONObjectUtils.parse(get("/api/stats", null).body());
      assertEquals(until, Instant.parse((String) live.get("liveUntil")));
      assertFalse(String.valueOf(live).contains(run.toString()));
      clock.advance(Duration.ofSeconds(10));
      var expired = JSONObjectUtils.parse(get("/api/stats", null).body());
      assertNull(expired.get("liveUntil"));
      assertEquals("2032-06-01T00:00:00Z", expired.get("activityAt"));
      assertEquals(published, ((Number) expired.get("jobs")).longValue());

      try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
          var sql = c.prepareStatement("DELETE FROM jobs.catalog_leases WHERE run_id = ?")) {
        sql.setObject(1, run);
        sql.executeUpdate();
      }
      clock.advance(Duration.ofSeconds(20));
      var idle = JSONObjectUtils.parse(get("/api/stats", null).body());
      assertNull(idle.get("liveUntil"));
      assertEquals(coverageBefore.get("updatedAt"), idle.get("updatedAt"));
    } finally {
      try {
        try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"))) {
          if (original != null) {
            try (var sql = c.prepareStatement("UPDATE jobs.jobs SET updated_at = ? WHERE id = ?")) {
              sql.setObject(1, original);
              sql.setLong(2, jobId);
              sql.executeUpdate();
            }
          }
          try (var sql = c.prepareStatement("DELETE FROM jobs.job_closures WHERE id = 910000099")) {
            sql.executeUpdate();
          }
          if (run != null) {
            try (var sql = c.prepareStatement("DELETE FROM jobs.catalog_leases WHERE run_id = ?")) {
              sql.setObject(1, run);
              sql.executeUpdate();
            }
          }
        }
      } finally {
        jobs.stats = null;
        clock.reset();
      }
    }
  }

  @Test
  void statsStayUsefulWhenCatalogActivityIsMissing() throws Exception {
    jobs.stats = null;
    boolean dropped = false;
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var s = c.createStatement()) {
      s.execute("DROP VIEW jobs.catalog_activity");
      dropped = true;
      jobs.stats = null;
      var response = get("/api/stats", null);
      assertEquals(200, response.statusCode(), response.body());
      var stats = JSONObjectUtils.parse(response.body());
      assertEquals(24L, ((Number) stats.get("jobs")).longValue());
      assertNull(stats.get("activityAt"));
      assertNull(stats.get("liveUntil"));
      assertTrue(stats.containsKey("updatedAt"));
      assertFalse(response.body().contains("catalog_activity"));
    } finally {
      if (dropped) {
        try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
            var s = c.createStatement()) {
          s.execute(
              "CREATE OR REPLACE VIEW jobs.catalog_activity WITH (security_barrier = true) AS"
                  + " SELECT (SELECT max(expires_at) FROM jobs.catalog_leases WHERE expires_at >"
                  + " clock_timestamp()) AS live_until, (SELECT max(stamp) FROM (SELECT"
                  + " max(last_ok_at) AS stamp FROM jobs.boards UNION ALL SELECT max(j.updated_at)"
                  + " FROM jobs.jobs j WHERE EXISTS (SELECT 1 FROM jobs.published_jobs p WHERE"
                  + " p.id = j.id) UNION ALL SELECT max(changed_at) FROM jobs.coverage_roster"
                  + " UNION ALL SELECT max(catalog_at) FROM jobs.job_closures) AS stamps) AS"
                  + " activity_at");
          s.execute("REVOKE ALL ON jobs.catalog_activity FROM PUBLIC");
          s.execute("GRANT SELECT ON jobs.catalog_activity TO naukri247_api");
        }
      }
      jobs.stats = null;
    }
  }

  @Test
  void statsAggregatePublishedJobsOnceAndCoalesceRefreshes() throws Exception {
    jobs.stats = null;
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var s = c.createStatement()) {
      s.execute(
          "INSERT INTO jobs.jobs ("
              + " company_id, title, work_mode, job_type, country_codes, domains,"
              + " description_hash, content_hash)"
              + " SELECT j.company_id, 'plan-fixture-' || gs, 'onsite', 'full-time',"
              + " ARRAY['IN'], ARRAY['software_it'], '\\x11', '\\x12'"
              + " FROM generate_series(1, 300) gs"
              + " CROSS JOIN LATERAL ("
              + " SELECT company_id FROM jobs.jobs"
              + " WHERE id IN (SELECT id FROM jobs.published_jobs)"
              + " LIMIT 1) j");
      s.execute(
          "INSERT INTO jobs.job_sources ("
              + " job_id, board_id, source_job_id, content_hash, last_seen_at)"
              + " SELECT j.id, b.board_id, 'plan-fixture-' || j.id, '\\x13', now()"
              + " FROM jobs.jobs j"
              + " CROSS JOIN LATERAL (SELECT board_id FROM jobs.job_sources LIMIT 1) b"
              + " WHERE j.title LIKE 'plan-fixture-%'");
      JobSeed.analyzePublishedJobs(c);
    }
    try {
      Long published = db.queryForObject("SELECT count(*) FROM jobs.published_jobs", Long.class);
      assertEquals(324L, published);
      var plan =
          db.query(
              "EXPLAIN (ANALYZE, FORMAT TEXT) " + Jobs.HERO_SNAPSHOT_SQL,
              (rs, n) -> rs.getString(1));
      String text = String.join("\n", plan);
      assertTrue(text.contains("Aggregate"), text);
      assertTrue(text.contains("Execution Time"), text);
      Jobs.heroSnapshotReads.set(0);
      jobs.stats = null;
      var start = new CountDownLatch(1);
      var done = new CountDownLatch(8);
      var errors = new ConcurrentLinkedQueue<Throwable>();
      var pool = Executors.newFixedThreadPool(8);
      for (int i = 0; i < 8; i++) {
        pool.submit(
            () -> {
              try {
                start.await();
                jobs.stats();
              } catch (Throwable err) {
                errors.add(err);
              } finally {
                done.countDown();
              }
            });
      }
      start.countDown();
      assertTrue(done.await(15, TimeUnit.SECONDS));
      pool.shutdown();
      assertTrue(errors.isEmpty(), String.valueOf(errors));
      assertEquals(1, Jobs.heroSnapshotReads.get());
      var stats = JSONObjectUtils.parse(get("/api/stats", null).body());
      assertEquals(324L, ((Number) stats.get("jobs")).longValue());
    } finally {
      try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
          var s = c.createStatement()) {
        s.execute("DELETE FROM jobs.jobs WHERE title LIKE 'plan-fixture-%'");
      }
      jobs.stats = null;
      Jobs.heroSnapshotReads.set(0);
    }
  }

  @Test
  void statsKeepTodaysTotalsAndDropYesterdaysAfterAFailedMidnightRefresh() throws Exception {
    Instant morning = Instant.parse("2026-12-07T18:20:00Z");
    clock.instant = morning;
    jobs.stats = null;
    boolean revoked = false;
    try {
      var first = get("/api/stats", null);
      assertEquals(200, first.statusCode(), first.body());
      long jobsToday = ((Number) JSONObjectUtils.parse(first.body()).get("jobs")).longValue();
      assertEquals(24L, jobsToday);
      clock.instant = morning.plusSeconds(20);
      assertEquals(Jobs.istDay(morning), Jobs.istDay(clock.instant));
      try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
          var sql = c.createStatement()) {
        sql.execute("REVOKE SELECT ON jobs.published_jobs FROM naukri247_api");
        sql.execute("REVOKE SELECT ON jobs.catalog_status FROM naukri247_api");
        sql.execute("REVOKE SELECT ON jobs.catalog_activity FROM naukri247_api");
        revoked = true;
      }
      var sameDay = get("/api/stats", null);
      assertEquals(200, sameDay.statusCode(), sameDay.body());
      assertEquals(
          jobsToday, ((Number) JSONObjectUtils.parse(sameDay.body()).get("jobs")).longValue());
      assertEquals(Jobs.istDay(morning), Jobs.istDay(jobs.stats.cachedAt()));
      try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
          var sql = c.createStatement()) {
        sql.execute("GRANT SELECT ON jobs.published_jobs TO naukri247_api");
        sql.execute("GRANT SELECT ON jobs.catalog_status TO naukri247_api");
        sql.execute("GRANT SELECT ON jobs.catalog_activity TO naukri247_api");
        revoked = false;
      }
      Jobs.heroSnapshotReads.set(0);
      assertEquals(200, get("/api/stats", null).statusCode());
      assertEquals(200, get("/api/stats", null).statusCode());
      assertEquals(1, Jobs.heroSnapshotReads.get());
      clock.instant = Instant.parse("2026-12-07T18:30:00Z");
      assertEquals(LocalDate.of(2026, 12, 8), Jobs.istDay(clock.instant));
      try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
          var sql = c.createStatement()) {
        sql.execute("REVOKE SELECT ON jobs.published_jobs FROM naukri247_api");
        sql.execute("REVOKE SELECT ON jobs.catalog_status FROM naukri247_api");
        sql.execute("REVOKE SELECT ON jobs.catalog_activity FROM naukri247_api");
        revoked = true;
      }
      var across = get("/api/stats", null);
      assertEquals(503, across.statusCode(), across.body());
      assertEquals("stats_unavailable", JSONObjectUtils.parse(across.body()).get("code"));
      assertFalse(across.body().contains("\"jobs\""));
      assertEquals(Jobs.istDay(morning), Jobs.istDay(jobs.stats.cachedAt()));
    } finally {
      if (revoked) {
        try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
            var sql = c.createStatement()) {
          sql.execute("GRANT SELECT ON jobs.published_jobs TO naukri247_api");
          sql.execute("GRANT SELECT ON jobs.catalog_status TO naukri247_api");
          sql.execute("GRANT SELECT ON jobs.catalog_activity TO naukri247_api");
        }
      }
      jobs.stats = null;
      Jobs.heroSnapshotReads.set(0);
      clock.reset();
    }
  }

  private static int countOf(String text, String needle) {
    int n = 0;
    for (int at = 0; (at = text.indexOf(needle, at)) >= 0; at += needle.length()) n++;
    return n;
  }

  @Test
  void publicCoverageMatchesPublishedJobsAndIncludesOnlyTheActiveRoster() throws Exception {
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var s = c.createStatement()) {
      s.execute(
          """
          INSERT INTO jobs.crawl_runs (started_at, finished_at, catalog_refreshed_at, notes)
          VALUES ('2026-11-06 03:08:00+00', '2026-11-06 03:08:00+00',
                  '2026-11-06 03:08:00+00', 'coverage-fixture')
          """);
    }
    try {
      var response = get("/api/coverage", null);
      assertEquals(200, response.statusCode(), response.body());
      assertEquals("private, no-store", response.headers().firstValue("Cache-Control").orElse(""));
      var coverage = JSONObjectUtils.parse(response.body());
      assertEquals(
          Set.of(
              "companyCount",
              "activeJobs",
              "fullTime",
              "internships",
              "updatedAt",
              "systems",
              "companies"),
          coverage.keySet());
      assertEquals(7L, ((Number) coverage.get("companyCount")).longValue());
      assertEquals(24L, ((Number) coverage.get("activeJobs")).longValue());
      assertEquals(
          db.queryForObject("SELECT count(*) FROM jobs.published_jobs", Long.class),
          ((Number) coverage.get("activeJobs")).longValue());
      for (var pair : Map.of("full-time", "fullTime", "internship", "internships").entrySet()) {
        assertEquals(
            db.queryForObject(
                "SELECT count(*) FROM jobs.published_jobs WHERE job_type=?",
                Long.class,
                pair.getKey()),
            ((Number) coverage.get(pair.getValue())).longValue());
      }
      assertEquals("2026-11-06T03:08:00Z", coverage.get("updatedAt"));
      var systems = new TreeMap<String, Long>();
      for (Object entry : (List<?>) coverage.get("systems")) {
        var system = (Map<?, ?>) entry;
        assertEquals(Set.of("platform", "boards"), system.keySet());
        systems.put((String) system.get("platform"), ((Number) system.get("boards")).longValue());
      }
      assertEquals(
          Map.of(
              "ashby",
              1L,
              "freshteam",
              1L,
              "greenhouse",
              4L,
              "lever",
              1L,
              "phenom",
              1L,
              "workable",
              1L),
          systems);
      assertEquals(
          List.of(
              Map.of("name", "Atlas Labs", "systems", List.of("greenhouse")),
              Map.of("name", "BlackRock", "systems", List.of("greenhouse")),
              Map.of("name", "Cisco", "systems", List.of("phenom")),
              Map.of("name", "Fresh Co", "systems", List.of("freshteam")),
              Map.of("name", "PayPal", "systems", List.of("greenhouse", "lever")),
              Map.of("name", "Quasar Systems", "systems", List.of("ashby")),
              Map.of("name", "Zenith Devices", "systems", List.of("workable"))),
          coverage.get("companies"));
      var forged = get("/api/coverage", "not-a-real-session");
      assertEquals(200, forged.statusCode());
      assertEquals(coverage, JSONObjectUtils.parse(forged.body()));
      assertEquals(coverage, json("/api/coverage"));
    } finally {
      try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
          var s = c.createStatement()) {
        s.execute("DELETE FROM jobs.crawl_runs WHERE notes = 'coverage-fixture'");
      }
    }
  }

  @Test
  void publicationGrantsAreColumnOnly() throws Exception {
    String verify = Files.readString(Path.of("verify-publication-role.sql"));
    db.execute(verify);
    for (String relation :
        List.of(
            "legacy_source_dates",
            "legacy_job_dates",
            "job_date_basis",
            "creation_day_counts",
            "expired_creation_counts",
            "creation_clusters",
            "publication_undo")) {
      assertEquals(
          false,
          db.queryForObject(
              "SELECT has_any_column_privilege(current_user,?::regclass,'SELECT')",
              Boolean.class,
              "jobs." + relation),
          relation);
    }
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"))) {
      JobSeed.publicationAccess(c, false);
      try {
        assertThrows(DataAccessException.class, () -> db.execute(verify));
        assertEquals(503, get("/api/jobs/9008", token).statusCode());
        assertEquals(200, get("/api/jobs/9008/preview", null).statusCode());
      } finally {
        JobSeed.publicationAccess(c, true);
      }
      db.execute(verify);
    }
  }

  @Test
  void discoveryIsEvidenceEvenWithoutAPosting() throws Exception {
    var detail = json("/api/jobs/9008");
    assertNull(detail.get("postedAt"));
    assertEquals("first_seen", ((Map<?, ?>) detail.get("publication")).get("kind"));
    assertEquals("first_seen_at", ((Map<?, ?>) detail.get("publication")).get("source"));
    assertEquals(
        "legacy.posted_at", ((Map<?, ?>) json("/api/jobs/9015").get("publication")).get("source"));
  }

  @Test
  void newestFirstCursorPagesOfTwentyAndHiddenRows() throws Exception {
    var first = json("/api/jobs");
    assertEquals(24L, ((Number) first.get("total")).longValue());
    assertEquals(20, jobs(first).size());
    assertEquals("9015", slugs(first).getFirst());
    assertEquals(
        List.of("9015", "9016", "9017", "9001", "9002", "9004"), slugs(first).subList(0, 6));
    assertNull(first.get("prev"));
    assertNotNull(first.get("next"));
    var second = json("/api/jobs?after=" + first.get("next"));
    assertEquals(4, jobs(second).size());
    assertNull(second.get("next"));
    assertEquals(24L, ((Number) second.get("total")).longValue());
    var back = json("/api/jobs?before=" + second.get("prev"));
    assertEquals(slugs(first), slugs(back));
    assertNull(back.get("prev"));
    var all = new TreeSet<String>();
    all.addAll(slugs(first));
    all.addAll(slugs(second));
    assertEquals(24, all.size());
    for (long id = 9001; id <= 9024; id++) assertTrue(all.contains(Long.toString(id)));
    var card = jobs(first).getFirst();
    assertEquals(
        Set.of(
            "slug",
            "title",
            "company",
            "domains",
            "locations",
            "experienceMin",
            "experienceMax",
            "jobType",
            "postedAt",
            "publication",
            "fresherFriendly",
            "fresherReason",
            "fresherTier",
            "lastCheckedAt"),
        card.keySet());
    assertEquals("internship", card.get("jobType"));
    assertEquals("2026-11-05T06:00:00Z", card.get("postedAt"));
    assertEquals(List.of("Bengaluru"), card.get("locations"));
    assertEquals(List.of("9011", "9010", "9009", "9008"), slugs(second));
    assertEquals(slugs(first), slugs(json("/api/jobs?after=1793858400000000_9015")));
  }

  @Test
  void fresherFilterUsesTheFlagAndCombinesWithTheOtherFilters() throws Exception {
    assertEquals(401, get("/api/jobs?fresher=1", null).statusCode());
    assertEquals(json("/api/jobs"), json("/api/jobs?fresher=0"));
    assertEquals(Set.of("9015", "9016", "9022"), found("fresher=1"));
    assertEquals(Set.of("9003", "9015", "9016", "9022", "9024"), found("fresher=early"));
    assertEquals("early_career", json("/api/jobs/9024").get("fresherTier"));
    assertEquals(
        Set.of("9015"),
        found("fresher=1&field=software_it&type=internship&q=Bengaluru&ymax=1&unknown=0"));
    assertEquals(Set.of(), found("fresher=1&field=hardware_electronics&type=full-time"));
    var invalid = get("/api/jobs?fresher=" + enc("1 OR true"), token);
    assertEquals(400, invalid.statusCode());
    assertEquals("invalid_fresher", JSONObjectUtils.parse(invalid.body()).get("code"));

    var intern = jobs(json("/api/jobs?fresher=1&q=Acme")).getFirst();
    assertEquals("fresher", intern.get("fresherTier"));
    assertEquals(true, intern.get("fresherFriendly"));
    assertEquals("internship", intern.get("fresherReason"));
    var detail = json("/api/jobs/9015");
    assertEquals(true, detail.get("fresherFriendly"));
    assertEquals("internship", detail.get("fresherReason"));
    var other = json("/api/jobs/9001");
    assertEquals(false, other.get("fresherFriendly"));
    assertNull(other.get("fresherReason"));
  }

  // Correlate the predicates. Each tenth job matches all three, and the same
  // jobs contain both words. Independent selectivity estimates miss this.
  private void seedBrowse(Connection c, int size) throws Exception {
    try (var s = c.createStatement()) {
      s.executeUpdate(
          """
          INSERT INTO jobs.jobs (
            id, company_id, title, domains, country_codes, job_type, work_mode, posted_at,
            first_seen_at, apply_url, description, description_hash, content_hash, fresher_friendly, details)
          OVERRIDING SYSTEM VALUE
          SELECT 300000 + n, company_id,
            CASE WHEN n%10=0 THEN 'Quartz developer ' ELSE 'Board designer ' END || n,
            CASE WHEN n%10=0 THEN domains ELSE ARRAY['hardware_electronics'] END,
            country_codes, CASE WHEN n%10=0 THEN job_type ELSE 'full-time' END, work_mode,
            posted_at - (n%7)*interval '1 day', first_seen_at, apply_url || '/' || n,
            description, description_hash, content_hash, n%10=0, details
          FROM jobs.jobs CROSS JOIN generate_series(1,
          """
              + size
              + ") AS n WHERE id=9015");
      JobSeed.confirmFixtures(c, 300001, 300000 + size);
      JobSeed.analyzePublishedJobs(c);
      db.execute("ANALYZE app.job_actions");
    }
  }

  private static void clearBrowse(Connection c) throws Exception {
    try (var s = c.createStatement()) {
      s.executeUpdate("DELETE FROM jobs.jobs WHERE id BETWEEN 300001 AND 320000");
      s.execute("VACUUM jobs.jobs, jobs.job_sources, jobs.ready_matching");
      JobSeed.analyzePublishedJobs(c);
    }
  }

  @Test
  void selectiveBrowseIncludesCountWithinThreeSeconds() throws Exception {
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"))) {
      try {
        seedBrowse(c, 20000);
        var words = Jobs.query("quartz developer", null, null, null, null, null, null, null, null);
        var filters =
            Jobs.query(
                null, "software_it", null, null, null, "1", List.of("internship"), null, null);
        assertAll(
            () -> checkBrowseTime(words, 2000, 2000), () -> checkBrowseTime(filters, 2001, 2024));
      } finally {
        clearBrowse(c);
      }
    }
  }

  private void checkBrowseTime(Jobs.Query q, int min, int max) {
    var page = assertTimeout(Duration.ofSeconds(3), () -> jobs.list(userId, q), q.toString());
    assertEquals(Jobs.PAGE, page.rows().size());
    assertTrue(page.total() >= min && page.total() <= max, page::toString);
    assertNotNull(page.next());
  }

  @Test
  void browseCountsOneFinalOutcomeAndChangingFilters() throws Exception {
    var plain = new Jobs(a, dataSource, reader);
    var words = Jobs.query("Quartz", "software_it", null, null, null, null, null, null, null);
    var other =
        Jobs.query("revised", null, null, null, null, null, List.of("contract"), null, null);
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var s = c.createStatement()) {
      try {
        seedBrowse(c, 30);
        matchingRead.configureReady("off");
        s.execute("SELECT jobs.prepare_browse()");
        var before = jobs.browseCounts();
        assertEquals(plain.list(userId, words), jobs.list(userId, words));
        s.executeUpdate("UPDATE jobs.jobs SET title='Revised',job_type='contract' WHERE id=300010");
        assertEquals(plain.list(userId, words), jobs.list(userId, words));
        assertEquals(plain.list(userId, other), jobs.list(userId, other));
        assertEquals(1, plain.list(userId, other).total());
        s.execute("DELETE FROM jobs.browse_state");
        assertEquals(plain.list(userId, other), jobs.list(userId, other));
        matchingRead.configureReady("on");
        s.execute("UPDATE jobs.matching_state SET complete=true");
        try (var reads = SqlGate.counter("FROM jobs.published_ready_matching_jobs")) {
          assertEquals(1, jobs.list(userId, other).total());
          assertEquals(1, reads.seen());
        }
        s.execute("REVOKE SELECT ON jobs.published_jobs FROM naukri247_api");
        try {
          assertThrows(DataAccessException.class, () -> jobs.list(userId, other));
        } finally {
          s.execute("GRANT SELECT ON jobs.published_jobs TO naukri247_api");
        }
        var after = jobs.browseCounts();
        assertEquals(3, after.prepared() - before.prepared());
        assertEquals(2, after.regroup() - before.regroup());
        assertEquals(1, after.ready() - before.ready());
        assertEquals(1, after.ordinary() - before.ordinary());
        assertEquals(1, after.errors() - before.errors());
      } finally {
        matchingRead.configureReady("off");
        clearBrowse(c);
      }
    }
  }

  private Jobs.Query preparedPair(Connection c) throws Exception {
    seedBrowse(c, 20);
    try (var s = c.createStatement()) {
      s.executeUpdate("UPDATE jobs.jobs SET title='Quartz 50%_!' WHERE id IN (300010,300020)");
      s.execute("SELECT jobs.prepare_browse()");
    }
    matchingRead.configureReady("off");
    return Jobs.query("Quartz 50%_!", "software_it", null, null, null, null, null, null, null);
  }

  private void outcome(Jobs.BrowseCounts before, boolean prepared, boolean individual) {
    var after = jobs.browseCounts();
    assertEquals(prepared ? 1 : 0, after.prepared() - before.prepared());
    assertEquals(prepared ? 0 : 1, after.ordinary() - before.ordinary());
    assertEquals(before.ready(), after.ready());
    assertEquals(before.errors(), after.errors());
    assertEquals(before.regroup(), after.regroup());
    assertEquals(individual ? 1 : 0, after.individual() - before.individual());
  }

  @Test
  void lockedPreparedProbeKeepsOrdinaryGroups() throws Exception {
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var s = c.createStatement()) {
      try {
        var q = preparedPair(c);
        var expected = jobs.list(userId, q);
        assertEquals(1, expected.total());
        assertEquals(2, expected.openingTotal());
        var before = jobs.browseCounts();
        var tx = new org.springframework.transaction.support.TransactionTemplate(manager);
        tx.setIsolationLevel(Connection.TRANSACTION_REPEATABLE_READ);
        tx.setReadOnly(true);
        c.setAutoCommit(false);
        s.execute("LOCK TABLE jobs.browse_state IN ACCESS EXCLUSIVE MODE");
        tx.executeWithoutResult(
            status -> {
              db.execute("SET LOCAL lock_timeout='100ms'");
              assertEquals(expected, jobs.list(userId, q));
            });
        outcome(before, false, false);
      } finally {
        if (!c.getAutoCommit()) c.rollback();
        c.setAutoCommit(true);
        clearBrowse(c);
      }
    }
  }

  @Test
  void failedOpeningProbeKeepsList() throws Exception {
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"))) {
      try {
        var q = preparedPair(c);
        var before = jobs.browseCounts();
        try (var probe = SqlGate.fail("attrelid=to_regclass('jobs.published_openings')")) {
          assertEquals(2, jobs.list(userId, q).total());
          assertEquals(1, probe.seen());
        }
        outcome(before, true, true);
        assertEquals(1, jobs.list(userId, q).total());
      } finally {
        clearBrowse(c);
      }
    }
  }

  // Let PostgreSQL resolve aliases, nested projections and column references in the actual SQL.
  private List<String> browseDependencies(String sql) {
    var tx = new org.springframework.transaction.support.TransactionTemplate(manager);
    return tx.execute(
        status -> {
          status.setRollbackOnly();
          db.execute("CREATE VIEW app.test_browse_dependencies AS " + sql.replace("?", "NULL"));
          return db.queryForList(
              """
              SELECT DISTINCT c.relname || '.' || coalesce(a.attname,'*') AS dependency
              FROM pg_rewrite r JOIN pg_depend d ON d.objid=r.oid
              JOIN pg_class c ON c.oid=d.refobjid
              LEFT JOIN pg_attribute a ON a.attrelid=c.oid AND a.attnum=d.refobjsubid
              WHERE r.ev_class='app.test_browse_dependencies'::regclass
                AND d.classid='pg_rewrite'::regclass AND d.refclassid='pg_class'::regclass
                AND c.relnamespace='jobs'::regnamespace
                AND c.relname NOT IN ('published_jobs','published_job_dates')
              ORDER BY dependency
              """,
              String.class);
        });
  }

  @Test
  void preparedGateCoversActualPageDependencies() throws Exception {
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"))) {
      try {
        preparedPair(c);
        var q =
            Jobs.query(
                "quartz", "software_it", "0", "3", "1", "early", List.of("internship"), null, null);
        try (var gate = SqlGate.counter("SELECT complete FROM jobs.published_browse_status WHERE");
            var page = SqlGate.counter("FROM jobs.published_browse_order published_jobs")) {
          jobs.list(userId, q);
          assertEquals(1, gate.seen());
          assertEquals(1, page.seen());
          var required = browseDependencies(page.statement());
          assertFalse(required.isEmpty());
          assertEquals(required, browseDependencies(gate.statement()));
        }
      } finally {
        clearBrowse(c);
      }
    }
  }

  private void assertOrdinaryPair(Jobs.Query q, Jobs.ListPage expected, String missing) {
    var before = jobs.browseCounts();
    try (var prepared = SqlGate.counter("FROM jobs.published_browse_order published_jobs");
        var live = SqlGate.counter("AS id FROM jobs.published_openings")) {
      assertEquals(expected, jobs.list(userId, q), missing);
      assertEquals(0, prepared.seen(), missing);
      assertEquals(1, live.seen(), missing);
      outcome(before, false, false);
    }
  }

  @Test
  void eachPreparedRightIsRequiredBeforeReadingThePage() throws Exception {
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var s = c.createStatement()) {
      try {
        var q = preparedPair(c);
        long saved = 600030 - jobs.list(userId, q).rows().getFirst().cursor().id();
        tracker.act(
            token,
            Long.toString(saved),
            JsonMapper.builder().build().readTree("{\"action\":\"save\"}"));
        var expected = jobs.list(userId, q);
        assertEquals(saved, expected.rows().getFirst().cursor().id());
        assertEquals(1, expected.total());
        assertEquals(2, expected.openingTotal());
        matchingRead.configureReady("on");
        s.execute("UPDATE jobs.matching_state SET complete=true");
        var grants =
            db.queryForList(
                """
                SELECT c.relname || '.' || a.attname
                FROM pg_class c JOIN pg_attribute a ON a.attrelid=c.oid
                WHERE c.relnamespace='jobs'::regnamespace AND c.relname ^@ 'published_browse_'
                  AND c.relkind='v' AND a.attnum>0 AND NOT a.attisdropped
                  AND has_column_privilege(current_user,c.oid,a.attnum,'SELECT')
                ORDER BY c.relname,a.attnum
                """,
                String.class);
        assertFalse(grants.isEmpty());
        var views = new TreeSet<String>();
        for (String grant : grants) {
          String view = grant.substring(0, grant.indexOf('.'));
          views.add(view);
          String right = "SELECT(" + grant.substring(grant.indexOf('.') + 1) + ") ON jobs." + view;
          s.execute("REVOKE " + right + " FROM naukri247_api");
          try {
            assertOrdinaryPair(q, expected, grant);
          } finally {
            s.execute("GRANT " + right + " TO naukri247_api");
          }
          var before = jobs.browseCounts();
          assertEquals(expected, jobs.list(userId, q), grant);
          outcome(before, true, false);
        }
        for (String view : views) {
          s.execute("ALTER VIEW jobs." + view + " RENAME TO absent_browse_view");
          try {
            assertOrdinaryPair(q, expected, view);
          } finally {
            s.execute("ALTER VIEW jobs.absent_browse_view RENAME TO " + view);
          }
        }
      } finally {
        matchingRead.configureReady("off");
        db.update(
            "DELETE FROM app.applications WHERE user_id=? AND job_id IN (300010,300020)", userId);
        clearBrowse(c);
      }
    }
  }

  @Test
  void missingRegroupGrantKeepsSavedRepresentative() throws Exception {
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var s = c.createStatement()) {
      try {
        var q = preparedPair(c);
        long saved = 600030 - jobs.list(userId, q).rows().getFirst().cursor().id();
        tracker.act(
            token,
            Long.toString(saved),
            JsonMapper.builder().build().readTree("{\"action\":\"save\"}"));
        var expected = jobs.list(userId, q);
        assertEquals(1, expected.total());
        assertEquals(2, expected.openingTotal());
        assertEquals(saved, expected.rows().getFirst().cursor().id());
        s.execute("REVOKE SELECT(live_regroup) ON jobs.published_browse_status FROM naukri247_api");
        try {
          var before = jobs.browseCounts();
          var grouped = jobs.list(userId, q);
          assertEquals(1, grouped.total());
          assertEquals(expected, grouped);
          outcome(before, false, false);
          before = jobs.browseCounts();
          try (var failed = SqlGate.fail("AS family,unnest(members)")) {
            var page = jobs.list(userId, q);
            assertEquals(2, page.total());
            assertEquals(2, page.openingTotal());
            assertEquals(1, failed.seen());
          }
          outcome(before, false, true);
        } finally {
          s.execute("GRANT SELECT(live_regroup) ON jobs.published_browse_status TO naukri247_api");
        }
        var before = jobs.browseCounts();
        assertEquals(expected, jobs.list(userId, q));
        outcome(before, true, false);
      } finally {
        db.update(
            "DELETE FROM app.applications WHERE user_id=? AND job_id IN (300010,300020)", userId);
        clearBrowse(c);
      }
    }
  }

  @Test
  void failedOpeningReadKeepsSnapshotAndArguments() throws Exception {
    var plain = new Jobs(a, dataSource, reader);
    var query = Jobs.query("Quartz 50%_!", "software_it", null, null, null, null, null, null, null);
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var s = c.createStatement();
        var pool = Executors.newVirtualThreadPerTaskExecutor()) {
      String original;
      try (var rs = s.executeQuery("SELECT pg_get_viewdef('jobs.published_openings'::regclass)")) {
        assertTrue(rs.next());
        original = rs.getString(1);
      }
      try {
        seedBrowse(c, 30);
        s.executeUpdate("UPDATE jobs.jobs SET title='Quartz 500X!' WHERE id=300030");
        for (var service : List.of(plain, jobs)) {
          matchingRead.configureReady(service == plain ? "on" : "off");
          s.execute("SELECT jobs.prepare_browse()");
          s.executeUpdate("UPDATE jobs.jobs SET title='Quartz 50%_!' WHERE id IN (300010,300020)");
          assertEquals(1, service.list(userId, query).total());
          s.execute(
              """
              CREATE OR REPLACE VIEW jobs.published_openings AS
              SELECT 1::bigint AS group_id,ARRAY[1::bigint/(id-id)] AS members
              FROM jobs.jobs WHERE id=300010
              """);
          try (var gate = SqlGate.after("attrelid=to_regclass('jobs.published_openings')");
              var attempts = SqlGate.counter("AS family,unnest(members)")) {
            var before = service.browseCounts();
            var result = pool.submit(() -> service.list(userId, query));
            gate.await(result);
            s.executeUpdate("UPDATE jobs.jobs SET title='Later' WHERE id=300010");
            gate.open();
            var page = result.get();
            assertEquals(2, page.total());
            assertEquals(2, page.openingTotal());
            assertEquals(1, attempts.seen());
            var after = service.browseCounts();
            assertEquals(before.errors(), after.errors());
            assertEquals(before.regroup(), after.regroup());
            assertEquals(1, after.individual() - before.individual());
            assertEquals(service == plain ? 0 : 1, after.prepared() - before.prepared());
          } finally {
            s.execute("CREATE OR REPLACE VIEW jobs.published_openings AS " + original);
          }
          assertEquals(1, service.list(userId, query).openingTotal());
          s.executeUpdate("UPDATE jobs.jobs SET title='Quartz 50%_!' WHERE id=300010");
          assertEquals(1, service.list(userId, query).total());
          assertEquals(2, service.list(userId, query).openingTotal());
          s.executeUpdate("UPDATE jobs.jobs SET title='Reset' WHERE id=300010");
        }
      } finally {
        matchingRead.configureReady("off");
        clearBrowse(c);
      }
    }
  }

  @Test
  void browseRechecksGroupsDuringWritesWithoutRefresh() throws Exception {
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var s = c.createStatement();
        var pool = Executors.newVirtualThreadPerTaskExecutor()) {
      try {
        seedBrowse(c, 30);
        s.executeUpdate("UPDATE jobs.jobs SET title='Quartz pair' WHERE id IN (300010,300020)");
        s.execute("SELECT jobs.prepare_browse()");
        a.openings.clear();
        var q = Jobs.query("quartz", null, null, null, null, null, null, null, null);
        var pair = jobs.list(userId, q);
        assertEquals(2, pair.total());
        assertEquals(3, pair.openingTotal());
        try (var fallback = SqlGate.counter("SELECT unnest(d.ids)")) {
          for (String change :
              List.of(
                  "UPDATE jobs.jobs SET title='Quartz split' WHERE id=300010",
                  "UPDATE jobs.jobs SET title='Quartz pair' WHERE id=300010",
                  "UPDATE jobs.jobs SET country_codes='{US}',remote_scope='',location_unknown=false"
                      + " WHERE id=300010",
                  "DELETE FROM jobs.jobs WHERE id=300020")) {
            var before = jobs.list(userId, q);
            try (var gate = SqlGate.after("SELECT complete FROM jobs.published_browse_status")) {
              var reading = pool.submit(() -> jobs.list(userId, q));
              gate.await(reading);
              assertEquals(1, s.executeUpdate(change));
              gate.open();
              assertEquals(before, reading.get());
            }
            var after = jobs.list(userId, q);
            var current =
                db.queryForList(
                    "SELECT id FROM jobs.published_jobs WHERE title LIKE 'Quartz%'", Long.class);
            int siblings =
                db.queryForObject(
                    "SELECT count(*) FROM jobs.published_openings WHERE 300010=ANY(members)",
                    Integer.class);
            assertEquals(current.size(), after.openingTotal(), change);
            assertEquals(current.size() - siblings, after.total(), change);
          }
          assertEquals(0, fallback.seen());
        }
      } finally {
        clearBrowse(c);
        a.openings.clear();
      }
    }
  }

  @Test
  void compareEveryCommittedWindowWhileChangingTheCatalog() throws Exception {
    // A separate Jobs instance has no prepared-order injection or shared cursor history.
    var reference = new Jobs(a, dataSource, reader);
    var snapshot = new org.springframework.transaction.support.TransactionTemplate(manager);
    snapshot.setReadOnly(true);
    snapshot.setIsolationLevel(Connection.TRANSACTION_REPEATABLE_READ);
    var all = Jobs.query(null, null, null, null, null, null, null, null, null);
    var words =
        Jobs.query(
            "quartz", "software_it", "0", "3", "1", "early", List.of("internship"), null, null);
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var s = c.createStatement();
        var pool = Executors.newVirtualThreadPerTaskExecutor()) {
      try {
        seedBrowse(c, 260);
        s.executeUpdate("UPDATE jobs.jobs SET title='École 50%_!' WHERE id=300040");
        s.executeUpdate("UPDATE jobs.jobs SET title='École 500X!' WHERE id=300050");
        var literal = Jobs.query("ÉCOLE 50%_!", null, null, null, null, null, null, null, null);
        matchingRead.configureReady("off");
        s.execute("SELECT jobs.prepare_browse()");
        assertEquals(reference.list(userId, literal), jobs.list(userId, literal));
        s.executeUpdate("UPDATE jobs.jobs SET title='Revised' WHERE id=300040");
        assertEquals(reference.list(userId, literal), jobs.list(userId, literal));
        tracker.act(token, "300010", Profiles.JSON.readTree("{\"action\":\"hide\"}"));
        tracker.act(token, "300020", Profiles.JSON.readTree("{\"action\":\"save\"}"));
        s.execute("SELECT jobs.prepare_browse()");
        matchingRead.configureReady("off");
        for (String change :
            List.of(
                "UPDATE jobs.jobs SET title='Quartz pair' WHERE id IN (300020,300030)",
                """
                INSERT INTO jobs.jobs(id,company_id,title,country_codes,domains,work_mode,job_type,
                  description,description_hash,content_hash,first_seen_at,posted_at,apply_url)
                OVERRIDING SYSTEM VALUE SELECT 300300,company_id,title,country_codes,domains,
                  work_mode,job_type,description,description_hash,content_hash,now(),now(),apply_url
                FROM jobs.jobs WHERE id=300020
                """,
                "INSERT INTO jobs.job_moderation(job_id,hidden,reason) VALUES (300020,true,'test"
                    + " hide now')",
                "UPDATE jobs.jobs SET posted_at=NULL,first_seen_at=now() WHERE id%3=1 AND"
                    + " id>300000",
                "DELETE FROM jobs.jobs WHERE id IN (300020,300030)",
                "SELECT jobs.prepare_browse()",
                "UPDATE jobs.job_sources SET last_seen_at=now()-interval '30 days' WHERE"
                    + " job_id=300300")) {
          clock.advance(Duration.ofMinutes(1));
          try (var gate = SqlGate.after("SELECT complete FROM jobs.published_browse_status")) {
            var during =
                pool.submit(
                    () ->
                        snapshot.execute(
                            status -> {
                              var page = jobs.list(userId, all);
                              assertEquals(reference.list(userId, all), page);
                              return page;
                            }));
            gate.await(during);
            c.setAutoCommit(false);
            s.execute(change);
            if (change.contains("INSERT INTO jobs.jobs"))
              JobSeed.confirmFixtures(c, 300300, 300300);
            c.commit();
            c.setAutoCommit(true);
            gate.open();
            during.get();
          }
          try (var prepared = SqlGate.counter("FROM jobs.published_browse_order published_jobs")) {
            snapshot.executeWithoutResult(
                status -> {
                  var first = reference.list(userId, all);
                  assertEquals(first, jobs.list(userId, all));
                  assertEquals(reference.list(userId, words), jobs.list(userId, words));
                  var next =
                      Jobs.query(null, null, null, null, null, null, null, first.next(), null);
                  var second = reference.list(userId, next);
                  assertEquals(second, jobs.list(userId, next));
                  var back =
                      Jobs.query(null, null, null, null, null, null, null, null, second.prev());
                  assertEquals(reference.list(userId, back), jobs.list(userId, back));
                });
            assertEquals(4, prepared.seen(), change);
          }
        }
      } finally {
        if (!c.getAutoCommit()) c.rollback();
        c.setAutoCommit(true);
        clearBrowse(c);
      }
    }
  }

  private void compareBrowseProjection(java.sql.Statement s, String step) throws Exception {
    assertEquals(
        1, count(s, "SELECT count(*) FROM jobs.published_browse_status WHERE complete"), step);
    assertEquals(
        0,
        count(
            s,
            """
            SELECT count(*) FROM (%s) k JOIN jobs.published_jobs j USING(id)
            FULL JOIN jobs.published_browse_order b USING(id)
            WHERE (k.id,k.publication_order,k.verified,k.discovered,j.domains,j.company,
                   j.title,j.locations,j.experience_min,j.experience_max,j.fresher_tier,j.job_type,
                   lower(concat_ws(chr(10),j.title,j.company,array_to_string(j.locations,chr(10)))))
              IS DISTINCT FROM
                  (b.id,b.publication_order,b.verified,b.discovered,b.domains,b.company,
                   b.title,b.locations,b.experience_min,b.experience_max,b.fresher_tier,b.job_type,
                   b.search_text)
            """
                .formatted(Publication.BROWSE_KEYS)),
        step);
  }

  private void checkMutationSearch(Jobs ordinary, Jobs.Query q, long total, String step) {
    var expected = ordinary.list(userId, q);
    assertEquals(total, expected.total(), step);
    var before = jobs.browseCounts();
    assertEquals(expected, jobs.list(userId, q), step);
    outcome(before, true, false);
  }

  @Test
  void sameSearchTracksBoardMinimumYearsAndMaximumMonths() throws Exception {
    var ordinary = new Jobs(a, dataSource, reader);
    var q = Jobs.query("quartz", "software_it", "0", "2", "0", "early", null, null, null);
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var s = c.createStatement()) {
      try {
        seedBrowse(c, 10);
        matchingRead.configureReady("off");
        s.execute(
            """
            INSERT INTO jobs.boards(company_id,platform,tenant,site)
            SELECT company_id,'workday','browse-move','careers' FROM jobs.jobs WHERE id=300010;
            UPDATE jobs.job_sources SET last_seen_at=now()-interval '10 days' WHERE job_id=300010;
            UPDATE jobs.jobs SET experience_min=2,experience_max=5,
              details='{"employer_numeric_experience":true,
                        "exp_months_min":{"value":6,"source":"rules","confidence":"high"},
                        "exp_months_max":{"value":6,"source":"rules","confidence":"high"},
                        "fresher_friendly_reason":{"value":"low_experience_minimum","source":"rules",
                                                   "confidence":"high"}}'
            WHERE id=300010
            """);
        s.execute("SELECT jobs.prepare_browse()");
        // A ten-day confirmation qualifies only on Workday. Invalidating the month pair
        // restores the two-year minimum for tiering, outside the early-career filter.
        long total = 0;
        for (String edit :
            List.of(
                """
                UPDATE jobs.job_sources SET board_id=(
                  SELECT id FROM jobs.boards WHERE tenant='browse-move') WHERE job_id=300010
                """,
                "UPDATE jobs.jobs SET experience_min=3 WHERE id=300010",
                "UPDATE jobs.jobs SET experience_min=2 WHERE id=300010",
                """
                UPDATE jobs.jobs SET details=jsonb_set(details,'{exp_months_max,value}','5')
                WHERE id=300010
                """,
                """
                UPDATE jobs.jobs SET details=jsonb_set(details,'{exp_months_max,value}','6')
                WHERE id=300010
                """)) {
          checkMutationSearch(ordinary, q, total, "before " + edit);
          assertEquals(1, s.executeUpdate(edit), edit);
          total = 1 - total;
          compareBrowseProjection(s, "dirty " + edit);
          checkMutationSearch(ordinary, q, total, "dirty " + edit);
          s.execute("SELECT jobs.prepare_browse()");
          compareBrowseProjection(s, "rebuilt " + edit);
          checkMutationSearch(ordinary, q, total, "rebuilt " + edit);
        }
      } finally {
        clearBrowse(c);
        s.executeUpdate("DELETE FROM jobs.boards WHERE tenant='browse-move'");
      }
    }
  }

  @Test
  void preparedOrderTracksEveryPublicationInput() throws Exception {
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var s = c.createStatement()) {
      c.setAutoCommit(false);
      try {
        s.execute(
            "UPDATE jobs.jobs SET posted_at=first_seen_at-interval '1 day',date_fact=NULL WHERE"
                + " id=9001");
        for (String change :
            List.of(
                "DELETE FROM jobs.job_sources WHERE job_id=9002",
                "UPDATE jobs.job_sources SET job_id=9002 WHERE job_id=9001",
                "UPDATE jobs.job_sources SET job_id=9001 WHERE job_id=9002",
                "UPDATE jobs.jobs SET experience_min=2,experience_max=5 WHERE id=9024",
                "UPDATE jobs.jobs SET experience_max=NULL WHERE id=9024",
                """
                UPDATE jobs.jobs SET details=jsonb_set(details,'{exp_months_min,confidence}','"low"')
                WHERE id=9024
                """,
                """
                UPDATE jobs.jobs SET details=jsonb_set(details,'{exp_months_min,confidence}','"high"')
                WHERE id=9024
                """,
                """
                UPDATE jobs.jobs SET details=jsonb_set(details,'{fresher_friendly_reason,value}',
                    '"freshers_can_apply"') WHERE id=9024
                """,
                """
                UPDATE jobs.jobs SET posted_at=NULL,
                  date_fact='{"kind":"posted","source":"datePosted","precision":"month","date":"2025-10"}'
                WHERE id=9001
                """,
                """
                UPDATE jobs.jobs SET date_fact=jsonb_set(date_fact,'{date}','"2025-13"') WHERE id=9001
                """,
                "UPDATE jobs.jobs SET posted_at=first_seen_at-interval '1 day',date_fact=NULL WHERE"
                    + " id=9001",
                "UPDATE jobs.jobs SET first_seen_at=first_seen_at+interval '1 hour' WHERE id=9001",
                "UPDATE jobs.companies SET name=name||' changed' WHERE id=(SELECT company_id FROM"
                    + " jobs.jobs WHERE id=9001)",
                "INSERT INTO jobs.job_moderation(job_id,hidden,reason) VALUES (9001,true,'test"
                    + " change')",
                "UPDATE jobs.job_moderation SET hidden=false WHERE job_id=9001",
                "INSERT INTO jobs.publication_holds(job_id,reason,batch_id) VALUES"
                    + " (9001,'test','test')",
                "DELETE FROM jobs.publication_holds WHERE job_id=9001",
                "INSERT INTO jobs.board_quarantine(board_id,reason) SELECT board_id,'test change'"
                    + " FROM jobs.job_sources WHERE job_id=9001",
                "DELETE FROM jobs.board_quarantine",
                "UPDATE jobs.job_sources SET last_seen_at=now()-interval '10 days' WHERE"
                    + " job_id=9001",
                "UPDATE jobs.boards SET platform='workday' WHERE id IN (SELECT board_id FROM"
                    + " jobs.job_sources WHERE job_id=9001)",
                "DELETE FROM jobs.last_checked_backfill",
                "INSERT INTO jobs.last_checked_backfill DEFAULT VALUES",
                "UPDATE jobs.jobs SET apply_by=current_date-2 WHERE id=9001",
                "UPDATE jobs.jobs SET apply_by=NULL WHERE id=9001",
                "INSERT INTO jobs.legacy_source_dates SELECT id,board_id,source_job_id,now(),'{}'"
                    + " FROM jobs.job_sources WHERE job_id=9001",
                "INSERT INTO jobs.legacy_job_dates SELECT"
                    + " id,company_id,posted_at,'{\"kind\":\"online_since\"}' FROM jobs.jobs WHERE"
                    + " id=9001",
                "UPDATE jobs.jobs SET"
                    + " date_fact='{\"creation\":true,\"kind\":\"posted\",\"source\":\"createdAt\",\"precision\":\"instant\"}'"
                    + " WHERE id=9001",
                "INSERT INTO jobs.expired_creation_counts SELECT company_id,(posted_at AT TIME ZONE"
                    + " 'Asia/Kolkata')::date,4 FROM jobs.jobs WHERE id=9001",
                "UPDATE jobs.jobs SET tech_unsure=true WHERE id=9001",
                "UPDATE jobs.hidden_tech SET enabled=true",
                """
                INSERT INTO jobs.job_vectors(job_id,model,recipe,text_hash,vector,text_chars)
                SELECT id,'BAAI/bge-small-en-v1.5','r1',jobs.job_text_hash(title,description_hash),
                       decode(repeat('01',384),'hex'),200 FROM jobs.jobs WHERE id=9001;
                INSERT INTO jobs.job_roles(job_id,labels,best,gap,table_version,lead)
                VALUES (9001,'{embedded_firmware}','embedded_firmware',0.1,'test',0.2)
                """,
                "DELETE FROM jobs.job_roles WHERE job_id=9001",
                "UPDATE jobs.jobs SET tech_unsure=false WHERE id=9001",
                "UPDATE jobs.browse_state SET built_day=built_day-1",
                "UPDATE jobs.browse_state SET built_day=built_day+1",
                "UPDATE jobs.browse_state SET threshold=threshold+1",
                "UPDATE jobs.browse_state SET row_count=row_count+1",
                "DELETE FROM jobs.browse_order WHERE id=9001",
                "UPDATE jobs.browse_order SET publication_order=0",
                "TRUNCATE jobs.browse_order",
                "DELETE FROM jobs.browse_state",
                "DELETE FROM jobs.jobs WHERE id=9001")) {
          s.execute("SELECT jobs.prepare_browse()");
          compareBrowseProjection(s, "rebuilt before " + change);
          s.execute(change);
          boolean reset =
              change.contains("last_checked_backfill")
                  || change.contains("jobs.hidden_tech")
                  || (change.contains("jobs.browse_") && !change.contains("built_day-1"));
          assertEquals(
              reset ? 0 : 1,
              count(s, "SELECT count(*) FROM jobs.published_browse_status WHERE complete"),
              change);
          if (reset) {
            assertEquals(0, count(s, "SELECT count(*) FROM jobs.published_browse_order"), change);
          } else {
            compareBrowseProjection(s, "dirty after " + change);
          }
        }
      } finally {
        c.rollback();
      }
    }
  }

  @Test
  void preparedReadersKeepTheirSnapshotAcrossCrawlCommit() throws Exception {
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var s = c.createStatement();
        var pool = Executors.newVirtualThreadPerTaskExecutor()) {
      try {
        seedBrowse(c, 50);
        var q = Jobs.query("quartz", null, null, null, null, null, null, null, null);
        var expected = jobs.list(userId, q);
        s.execute("SELECT jobs.prepare_browse()");
        s.execute("ALTER VIEW jobs.published_browse_status RENAME TO absent_status");
        try {
          assertEquals(expected, jobs.list(userId, q));
        } finally {
          s.execute("ALTER VIEW jobs.absent_status RENAME TO published_browse_status");
        }
        s.execute("REVOKE SELECT (title) ON jobs.published_browse_order FROM naukri247_api");
        try {
          assertEquals(expected, jobs.list(userId, q));
        } finally {
          s.execute("GRANT SELECT (title) ON jobs.published_browse_order TO naukri247_api");
        }
        try (var gate = SqlGate.after("SELECT complete FROM jobs.published_browse_status");
            var reads = SqlGate.counter("FROM jobs.published_browse_order published_jobs");
            var fallback = SqlGate.counter("SELECT unnest(d.ids)")) {
          var first = pool.submit(() -> jobs.list(userId, q));
          gate.await(first);
          c.setAutoCommit(false);
          s.executeUpdate("DELETE FROM jobs.jobs WHERE id=300010");
          assertEquals(expected, pool.submit(() -> jobs.list(userId, q)).get());
          c.commit();
          gate.open();
          assertEquals(expected, first.get());
          assertEquals(2, reads.seen());
          assertEquals(0, fallback.seen());
        }
        assertEquals(4, jobs.list(userId, q).total());
        s.execute("SELECT jobs.prepare_browse()");
        s.executeUpdate("DELETE FROM jobs.browse_order WHERE id=300020");
        c.commit();
        assertEquals(4, jobs.list(userId, q).total());
      } finally {
        if (!c.getAutoCommit()) c.rollback();
        c.setAutoCommit(true);
        clearBrowse(c);
      }
    }
  }

  @Test
  void browseMatchesOrderedReferenceAcrossFiltersAndMissingBoundary() throws Exception {
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var s = c.createStatement()) {
      try {
        s.execute("DELETE FROM jobs.browse_state");
        seedBrowse(c, 450);
        tracker.act(token, "9015", Profiles.JSON.readTree("{\"action\":\"hide\"}"));
        var all = Jobs.query(null, null, null, null, null, null, null, null, null);
        for (String mode : List.of("off", "on", "prepared")) {
          if (mode.equals("prepared")) s.execute("SELECT jobs.prepare_browse()");
          matchingRead.configureReady(mode);
          compareBrowse(all, "true");
          compareBrowse(
              Jobs.query("quartz developer", null, null, null, null, null, null, null, null),
              "title LIKE 'Quartz developer %'");
          compareBrowse(
              Jobs.query(
                  null, "software_it", null, null, null, "1", List.of("internship"), null, null),
              "'software_it'=ANY(domains) AND fresher_tier='fresher' AND job_type='internship'");
          compareBrowse(
              Jobs.query(null, null, "0", "2", "0", "early", null, null, null),
              "fresher_tier IS NOT NULL AND (experience_min IS NOT NULL OR experience_max IS NOT"
                  + " NULL) AND coalesce(experience_min,0)<=2 AND coalesce(experience_max,60)>=0"
                  + " AND (experience_min>experience_max) IS NOT TRUE");
          compareBrowse(
              Jobs.query(
                  null,
                  null,
                  null,
                  null,
                  null,
                  null,
                  List.of("full-time", "not-stated"),
                  null,
                  null),
              "job_type NOT IN ('internship','contract','part-time','apprenticeship')");
          compareBrowse(
              Jobs.query("absentword", null, null, null, null, null, null, null, null), "false");
        }
        var boundary = Jobs.Cursor.parse(jobs.list(userId, all).next());
        assertEquals(1, s.executeUpdate("DELETE FROM jobs.jobs WHERE id=" + boundary.id()));
        var remaining = referenceRows("true");
        compareWindow(all, remaining, boundary, Jobs.PAGE - 1, false);
        compareWindow(all, remaining, boundary, Jobs.PAGE - 1, true);
      } finally {
        matchingRead.configureReady("off");
        clearBrowse(c);
      }
    }
  }

  @Test
  void readyBrowseKeepsTheSnapshotAndOrdinaryOnlyRows() throws Exception {
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var s = c.createStatement();
        var pool = Executors.newVirtualThreadPerTaskExecutor()) {
      try {
        s.execute("DELETE FROM jobs.browse_state");
        seedBrowse(c, 450);
        s.executeUpdate("UPDATE jobs.jobs SET apply_by=current_date-2 WHERE id=300010");
        s.executeUpdate(
            "UPDATE jobs.jobs SET experience_min=0,experience_max=1,details='{}' WHERE id=300020");
        var words = Jobs.query("quartz developer", null, null, null, null, null, null, null, null);
        var years = Jobs.query("quartz", null, "0", "1", "0", null, null, null, null);
        matchingRead.configureReady("off");
        var closed = jobs.list(userId, words);
        assertEquals(44, closed.total());
        matchingRead.configureReady("on");
        assertEquals(closed, jobs.list(userId, words));
        s.executeUpdate("UPDATE jobs.jobs SET apply_by=current_date+2 WHERE id=300010");
        matchingRead.configureReady("off");
        var ordinary = jobs.list(userId, words);
        assertEquals(45, ordinary.total());
        var stated = jobs.list(userId, years);
        assertEquals(1, stated.total());
        matchingRead.configureReady("on");
        assertEquals(ordinary, jobs.list(userId, words));
        assertEquals(stated, jobs.list(userId, years));
        // Simulate an open job missing despite a complete flag. Force the per-ID recheck.
        assertEquals(1, s.executeUpdate("DELETE FROM jobs.ready_matching WHERE id=300050"));
        s.executeUpdate("UPDATE jobs.matching_state SET complete=true");
        try (var reads = SqlGate.counter("FROM jobs.published_ready_matching_jobs")) {
          assertEquals(ordinary, jobs.list(userId, words));
          assertEquals(1, reads.seen());
        }
        try (var gate = SqlGate.after("SELECT complete FROM jobs.published_matching_status")) {
          var page = pool.submit(() -> jobs.list(userId, words));
          gate.await(page);
          s.executeUpdate("DELETE FROM jobs.ready_matching WHERE id=300030");
          s.executeUpdate("DELETE FROM jobs.jobs WHERE id=300040");
          gate.open();
          assertEquals(ordinary, page.get());
        }
        try (var reads = SqlGate.counter("FROM jobs.published_ready_matching_jobs")) {
          assertEquals(44, jobs.list(userId, words).total());
          assertEquals(0, reads.seen());
        }
      } finally {
        matchingRead.configureReady("off");
        clearBrowse(c);
        s.execute(
            "DELETE FROM jobs.ready_matching; INSERT INTO jobs.ready_matching SELECT * FROM"
                + " jobs.matching_expected; UPDATE jobs.matching_state SET complete=true");
      }
    }
  }

  @Test
  void groupedBrowseMatchesPlainWindowsWithAndWithoutReadyRows() throws Exception {
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var s = c.createStatement()) {
      try {
        s.execute("DELETE FROM jobs.browse_state");
        seedBrowse(c, 500);
        s.executeUpdate(
            """
            UPDATE jobs.jobs SET title='Quartz developer pair ' || ((id-300010)/20),
              posted_at=NULL WHERE id BETWEEN 300001 AND 300500 AND id%10=0
            """);
        a.openings.clear();
        for (String mode : List.of("off", "on", "prepared")) {
          if (mode.equals("prepared")) s.execute("SELECT jobs.prepare_browse()");
          matchingRead.configureReady(mode);
          for (String field : List.of("", "software_it")) {
            var q =
                Jobs.query(
                    "quartz developer",
                    field.isEmpty() ? null : field,
                    null,
                    null,
                    null,
                    "1",
                    List.of("internship"),
                    null,
                    null);
            var rows = referenceRows("title LIKE 'Quartz developer pair %' AND id%20=10");
            assertEquals(25, rows.size());
            for (var row : rows) row.json().put("openingCount", 2);
            compareWindow(q, rows, null, 0, false);
            compareWindow(q, rows, rows.get(19).cursor(), 20, false);
            compareWindow(q, rows, rows.get(20).cursor(), 20, true);
            compareWindow(q, rows, rows.getLast().cursor(), 25, false);
          }
        }
      } finally {
        matchingRead.configureReady("off");
        clearBrowse(c);
        a.openings.clear();
      }
    }
  }

  private List<Jobs.Row> referenceRows(String predicate) {
    return jobs.read.query(
        "SELECT "
            + Jobs.COLUMNS
            + ",publication_order FROM jobs.published_jobs"
            + Publication.JOIN
            + " WHERE id<>9015 AND "
            + predicate
            + Publication.ORDER,
        (rs, i) -> new Jobs.Row(Jobs.card(rs), Jobs.cursor(rs)));
  }

  private void compareBrowse(Jobs.Query q, String predicate) {
    clock.advance(Duration.ofMinutes(1));
    var rows = referenceRows(predicate);
    compareWindow(q, rows, null, 0, false);
    for (int i : Set.of(0, 19, 20, 41)) {
      if (i >= rows.size()) continue;
      compareWindow(q, rows, rows.get(i).cursor(), i + 1, false);
      compareWindow(q, rows, rows.get(i).cursor(), i, true);
    }
    if (!rows.isEmpty()) compareWindow(q, rows, rows.getLast().cursor(), rows.size(), false);
  }

  private void compareWindow(
      Jobs.Query q, List<Jobs.Row> rows, Jobs.Cursor cursor, int cut, boolean back) {
    var query =
        new Jobs.Query(
            q.terms(),
            q.field(),
            q.min(),
            q.max(),
            q.unknown(),
            q.fresher(),
            q.types(),
            back ? null : cursor,
            back ? cursor : null);
    int start = back ? Math.max(0, cut - Jobs.PAGE) : cut;
    int end = back ? cut : Math.min(rows.size(), cut + Jobs.PAGE);
    var page = rows.subList(start, end);
    String next =
        !page.isEmpty() && (back || end < rows.size()) ? page.getLast().cursor().text() : null;
    String prev = !page.isEmpty() && start > 0 ? page.getFirst().cursor().text() : null;
    long openings =
        rows.stream().mapToLong(row -> (int) row.json().getOrDefault("openingCount", 1)).sum();
    assertEquals(
        new Jobs.ListPage(page, rows.size(), openings, next, prev),
        jobs.list(userId, query),
        query.toString());
  }

  @Test
  void fresherCountAndCursorsCoverTheSameFilteredSet() throws Exception {
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var s = c.createStatement()) {
      try {
        s.executeUpdate(
            """
            INSERT INTO jobs.jobs (
              id, company_id, title, domains, country_codes, job_type, work_mode,
              first_seen_at, apply_url, description, description_hash, content_hash, fresher_friendly, details)
            OVERRIDING SYSTEM VALUE
            SELECT 9100 + n, company_id, 'Cursor fixture ' || n, domains, country_codes, job_type, work_mode,
              first_seen_at, apply_url || '/' || n, description, description_hash, content_hash, n <> 12, details
            FROM jobs.jobs CROSS JOIN generate_series(1, 23) AS n WHERE id = 9015
            """);
        JobSeed.confirmFixtures(c, 9101, 9123);
        s.executeUpdate(
            "UPDATE jobs.jobs SET posted_at='2020-01-02' WHERE id BETWEEN 9115 AND 9123");
        JobSeed.analyzePublishedJobs(c);
        db.execute("ANALYZE app.job_actions");
        String filter = "/api/jobs?fresher=1&type=internship&q=cursor+fixture";
        var first = json(filter);
        assertEquals(22, ((Number) first.get("total")).intValue());
        assertEquals(20, jobs(first).size());
        assertFalse(slugs(first).contains("9112"));
        assertNotNull(first.get("next"));
        assertNull(first.get("prev"));

        var second = json(filter + "&after=" + first.get("next"));
        assertEquals(22, ((Number) second.get("total")).intValue());
        assertEquals(List.of("9102", "9101"), slugs(second));
        assertNull(second.get("next"));
        assertNotNull(second.get("prev"));
        assertEquals(slugs(first), slugs(json(filter + "&before=" + second.get("prev"))));
      } finally {
        s.executeUpdate("DELETE FROM jobs.jobs WHERE id BETWEEN 9101 AND 9123");
      }
    }
  }

  @Test
  void filtersFollowTheSavedListRules() throws Exception {
    assertEquals(Set.of("9015", "9016"), found("type=internship"));
    assertEquals(Set.of("9004", "9014"), found("type=not-stated"));
    assertEquals(Set.of("9003"), found("type=contract"));
    assertEquals(Set.of("9008"), found("type=part-time"));
    assertEquals(Set.of("9003", "9015", "9016"), found("type=internship&type=contract"));
    assertEquals(Set.of("9005", "9006", "9013", "9016"), found("field=hardware_electronics"));
    assertEquals(Set.of("9016"), found("field=hardware_electronics&type=internship"));
    assertEquals(Set.of("9001"), found("q=paypal&field=software_it"));
    assertEquals(Set.of("9017"), found("q=" + enc("remote go")));
    assertEquals(Set.of("9005"), found("q=" + enc("rtl hyderabad")));
    assertEquals(Set.of("9002", "9004", "9006", "9013", "9023"), found("ymin=8&ymax=12"));
    assertEquals(Set.of("9002", "9013", "9023"), found("ymin=8&ymax=12&unknown=0"));
    assertFalse(found("unknown=0").contains("9004"));
    assertEquals(Set.of(), found("q=" + enc("%")));
    assertEquals(Set.of(), found("q=_"));
    assertEquals(Set.of(), found("q=" + enc("<paypal>")));
    for (String bad :
        List.of(
            "type=remote",
            "ymin=61",
            "ymin=5&ymax=2",
            "ymin=1.5",
            "unknown=yes",
            "field=sales",
            "after=bad",
            "after=1_1&before=1_1",
            "q=" + "x".repeat(201))) {
      var response = get("/api/jobs?" + bad, token);
      assertEquals(400, response.statusCode(), bad);
      assertFalse(response.body().contains("PayPal"), bad);
    }
  }

  @Test
  @SuppressWarnings("unchecked")
  void jobPageHasTextDescriptionTypeAndEmployerLink() throws Exception {
    var intern = json("/api/jobs/9015");
    assertEquals("Software Engineering Intern", intern.get("title"));
    assertEquals("Acme Systems", intern.get("company"));
    assertEquals("internship", intern.get("jobType"));
    assertEquals("https://example.com/jobs/acme-intern", intern.get("applyUrl"));
    assertEquals(JobSeed.INTERN_DESCRIPTION, intern.get("description"));
    assertEquals(false, intern.get("descriptionTruncated"));
    assertEquals(List.of("software_it"), intern.get("domains"));
    var paypal = json("/api/jobs/9001");
    assertEquals(true, paypal.get("descriptionTruncated"));
    assertEquals("hybrid", paypal.get("workMode"));
    assertEquals(true, paypal.get("workModeFromDescription"));
    assertTrue(((String) paypal.get("description")).length() <= Jobs.DESCRIPTION_LIMIT);
    assertTrue(((String) paypal.get("description")).startsWith("Role overview\n\nParagraph 1."));
    var unstated = json("/api/jobs/9004");
    assertEquals("not-stated", unstated.get("jobType"));
    assertNull(unstated.get("workMode"));
    assertEquals(false, unstated.get("workModeFromDescription"));
    assertEquals("", unstated.get("description"));
    assertNull(unstated.get("experienceMin"));
    assertNull(unstated.get("experienceMax"));
    assertEquals(5, ((Number) unstated.get("suggestedMin")).intValue());
    assertEquals(7, ((Number) unstated.get("suggestedMax")).intValue());
    assertEquals("Naukri24x7 suggested", unstated.get("suggestedLabel"));
    assertNull(unstated.get("payMin"));
    assertEquals(
        List.of("hardware_electronics", "software_it"), json("/api/jobs/9006").get("domains"));
    for (String missing : List.of("9025", "9026", "99999", "abc", "0", "9001x"))
      assertEquals(404, get("/api/jobs/" + missing, token).statusCode(), missing);
  }

  @Test
  @SuppressWarnings("unchecked")
  void detailProjectsEmployerPayAndKeepsSuggestionsOutOfFilters() throws Exception {
    assertFalse(Jobs.COLUMNS.contains("pay_min"), Jobs.COLUMNS);
    assertFalse(Jobs.COLUMNS.contains("suggested"), Jobs.COLUMNS);
    assertFalse(Jobs.PREVIEW_SQL.toLowerCase(Locale.ROOT).contains("pay_"));
    assertFalse(Jobs.PREVIEW_SQL.toLowerCase(Locale.ROOT).contains("suggested"));
    var card = jobs(json("/api/jobs?q=paypal")).getFirst();
    assertEquals(
        Set.of(
            "slug",
            "title",
            "company",
            "domains",
            "locations",
            "experienceMin",
            "experienceMax",
            "jobType",
            "postedAt",
            "publication",
            "fresherFriendly",
            "fresherReason",
            "fresherTier",
            "lastCheckedAt"),
        card.keySet());
    var paypal = json("/api/jobs/9001");
    assertEquals(
        "private, no-store",
        get("/api/jobs/9001", token).headers().firstValue("Cache-Control").orElse(""));
    assertEquals(4, ((Number) paypal.get("experienceMin")).intValue());
    assertEquals(7, ((Number) paypal.get("experienceMax")).intValue());
    assertEquals(2_400_000, ((Number) paypal.get("payMin")).intValue());
    assertEquals(3_600_000, ((Number) paypal.get("payMax")).intValue());
    assertEquals("INR/year", paypal.get("payUnit"));
    assertEquals("ctc", paypal.get("payBasis"));
    assertNull(paypal.get("stipendMin"));
    assertNull(paypal.get("foreignPay"));
    assertNull(paypal.get("suggestedLabel"));
    var open = json("/api/jobs/9002");
    assertEquals(1_800_000, ((Number) open.get("payMin")).intValue());
    assertNull(open.get("payMax"));
    assertEquals("INR/year", open.get("payUnit"));
    assertNull(open.get("payBasis"));
    for (String id : List.of("9003", "9010")) {
      var hidden = json("/api/jobs/" + id);
      assertNull(hidden.get("payMin"), id);
      assertNull(hidden.get("payMax"), id);
      assertNull(hidden.get("payUnit"), id);
      assertFalse(hidden.toString().contains("9990001"), id);
      assertFalse(hidden.toString().contains("100000"), id);
    }
    var foreign = json("/api/jobs/9006");
    assertNull(foreign.get("payMin"));
    assertNull(foreign.get("payUnit"));
    assertEquals("USD 100000-120000", foreign.get("foreignPay"));
    assertNull(foreign.get("suggestedLabel"));
    var intern = json("/api/jobs/9015");
    assertEquals(0, ((Number) intern.get("experienceMin")).intValue());
    assertEquals(1, ((Number) intern.get("experienceMax")).intValue());
    assertEquals(25_000, ((Number) intern.get("stipendMin")).intValue());
    assertEquals(25_000, ((Number) intern.get("stipendMax")).intValue());
    assertEquals("INR/month", intern.get("stipendUnit"));
    assertNull(intern.get("suggestedLabel"));
    assertNull(intern.get("payMin"));
    assertFalse(found("ymin=5&ymax=7&unknown=0").contains("9004"));
    assertTrue(found("ymin=5&ymax=7").contains("9004"));
    assertTrue(found("ymin=5&ymax=7&unknown=0").contains("9001"));
    for (String id : List.of("9001", "9004", "9015")) {
      var preview = get("/api/jobs/" + id + "/preview", null);
      assertEquals(200, preview.statusCode(), preview.body());
      assertEquals("private, no-store", preview.headers().firstValue("Cache-Control").orElse(""));
      assertEquals(Set.of("title", "company"), JSONObjectUtils.parse(preview.body()).keySet());
      String body = preview.body().toLowerCase(Locale.ROOT);
      for (String leaked :
          List.of("2400000", "naukri24x7", "suggested", "25000", "usd", "ctc", "stipend"))
        assertFalse(body.contains(leaked), id + " " + leaked);
    }
  }

  @Test
  void detailPreservesEmployerExperienceProvenanceAndMonthBounds() throws Exception {
    var legacy = json("/api/jobs/9009");
    assertNull(legacy.get("experienceMin"));
    assertNull(legacy.get("experienceMax"));
    assertNull(legacy.get("suggestedLabel"));
    var cards = json("/api/jobs?q=Safe+Co&ymin=0&ymax=1&unknown=0");
    assertEquals(List.of("9009"), slugs(cards));
    assertEquals(0, ((Number) jobs(cards).getFirst().get("experienceMin")).intValue());
    assertEquals(1, ((Number) jobs(cards).getFirst().get("experienceMax")).intValue());

    var marked = json("/api/jobs/9015");
    assertEquals(0, ((Number) marked.get("experienceMin")).intValue());
    assertEquals(1, ((Number) marked.get("experienceMax")).intValue());
    assertNull(marked.get("suggestedLabel"));
    assertMonthBounds("9021", 0, 0);
    assertMonthBounds("9022", null, 6);
    assertMonthBounds("9023", 18, null);
    assertMonthBounds("9024", 6, 6);
    assertEquals(Set.of("title", "company"), json("/api/jobs/9024/preview").keySet());
  }

  void assertMonthBounds(String id, Integer min, Integer max) throws Exception {
    var detail = json("/api/jobs/" + id);
    Number actualMin = (Number) detail.get("experienceMonthsMin");
    Number actualMax = (Number) detail.get("experienceMonthsMax");
    assertEquals(min, actualMin == null ? null : actualMin.intValue(), id);
    assertEquals(max, actualMax == null ? null : actualMax.intValue(), id);
    assertNull(detail.get("suggestedLabel"), id);
  }

  @Test
  void malformedArchiveFactsDoNotBreakPrivateDetail() throws Exception {
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"))) {
      JobSeed.insert(
          c,
          new HashMap<>(),
          JobSeed.job(
              9101,
              "Archive Fixture Engineer",
              "Delta Labs",
              JobSeed.SW,
              "Pune",
              "full-time",
              null,
              null,
              "2026-11-06T01:00:00Z",
              "https://example.com/jobs/archive-fixture",
              null));
      try {
        for (String bad :
            List.of("\"abc\"", "\"1e9\"", "\"-3\"", "\"\"", "1e99", "-3", "{}", "[]", "null")) {
          assertMalformedBoundsAbsent(c, bad, "7", 3, 7);
          assertMalformedBoundsAbsent(c, "3", bad, 3, 7);
        }
        assertMalformedBoundsAbsent(c, "\"3\"", "7", 3, 7);
        assertMalformedBoundsAbsent(c, "7", "3", 7, 3);
      } finally {
        try (var s = c.createStatement()) {
          s.execute("DELETE FROM jobs.jobs WHERE id = 9101");
        }
      }
    }
  }

  void assertMalformedBoundsAbsent(Connection c, String minValue, String maxValue, int min, int max)
      throws Exception {
    String details =
        """
        {"suggested_experience":{"min_years":%1$s,"max_years":%2$s,"label":"Naukri24x7 suggested","source":"title","confidence":"medium"},
         "salary_min":{"value":%1$s,"source":"rules","confidence":"high"},
         "salary_max":{"value":%2$s,"source":"rules","confidence":"high"},
         "stipend_min":{"value":%1$s,"source":"api","confidence":"high"},
         "stipend_max":{"value":%2$s,"source":"api","confidence":"high"}}
        """
            .formatted(minValue, maxValue);
    JobSeed.fact(c, 9101, min, max, "INR", "year", min, max, details);
    var detail = json("/api/jobs/9101");
    assertEquals("Archive Fixture Engineer", detail.get("title"));
    for (String field :
        List.of(
            "suggestedMin",
            "suggestedMax",
            "suggestedLabel",
            "payMin",
            "payMax",
            "payUnit",
            "payBasis",
            "stipendMin",
            "stipendMax",
            "stipendUnit")) {
      assertNull(detail.get(field), field + " for " + minValue + " to " + maxValue);
    }
  }

  @Test
  void migrationOnlyKeepsLegacyReadsAvailableWithoutAConfirmationDate() throws Exception {
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var s = c.createStatement()) {
      s.executeUpdate("DELETE FROM jobs.last_checked_backfill");
      try {
        var cards = jobs(json("/api/jobs?q=Unchecked+Fixture"));
        assertEquals(1, cards.size());
        assertNull(cards.getFirst().get("lastCheckedAt"));
        assertNull(json("/api/jobs/9027").get("lastCheckedAt"));
        assertEquals(200, get("/api/jobs/9027/preview", null).statusCode());
        jobs.stats = null;
        assertEquals(25, ((Number) json("/api/stats").get("jobs")).intValue());
      } finally {
        s.executeUpdate("INSERT INTO jobs.last_checked_backfill DEFAULT VALUES");
        jobs.stats = null;
      }
    }
  }

  @Test
  void publishedReadsUseTheSourceConfirmationAndRestoreAnUncheckedRole() throws Exception {
    assertEquals(
        2,
        java.time.temporal.ChronoUnit.DAYS.between(
            Jobs.istDay(Instant.parse((String) json("/api/jobs/9001").get("lastCheckedAt"))),
            Jobs.istDay(Instant.now())));
    assertEquals(
        4,
        java.time.temporal.ChronoUnit.DAYS.between(
            Jobs.istDay(Instant.parse((String) json("/api/jobs/9002").get("lastCheckedAt"))),
            Jobs.istDay(Instant.now())));
    assertEquals(
        json("/api/jobs/9002").get("lastCheckedAt"),
        jobs(json("/api/jobs?q=Cisco")).stream()
            .filter(card -> card.get("slug").equals("9002"))
            .findFirst()
            .orElseThrow()
            .get("lastCheckedAt"));
    assertEquals(0, ((Number) json("/api/jobs?q=Unchecked+Fixture").get("total")).intValue());
    assertEquals(404, get("/api/jobs/9027", token).statusCode());
    assertEquals(404, get("/api/jobs/9027/preview", null).statusCode());
    jobs.stats = null;
    assertEquals(24, ((Number) json("/api/stats").get("jobs")).intValue());

    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var s = c.createStatement()) {
      try {
        assertEquals(
            1,
            s.executeUpdate(
                "UPDATE jobs.job_sources SET last_seen_at=statement_timestamp() WHERE"
                    + " job_id=9027"));
        assertEquals(200, get("/api/jobs/9027", token).statusCode());
        assertEquals(200, get("/api/jobs/9027/preview", null).statusCode());
        assertEquals(1, ((Number) json("/api/jobs?q=Unchecked+Fixture").get("total")).intValue());
        jobs.stats = null;
        assertEquals(25, ((Number) json("/api/stats").get("jobs")).intValue());
      } finally {
        s.executeUpdate(
            "UPDATE jobs.job_sources SET last_seen_at=now()-interval '8 days' WHERE job_id=9027");
        jobs.stats = null;
      }
    }
  }

  @Test
  void crawlerChangesShowUpOnTheNextRequest() throws Exception {
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"))) {
      JobSeed.insert(
          c,
          new HashMap<>(),
          JobSeed.job(
              9100,
              "Brand New Backend Engineer",
              "Live Co",
              JobSeed.SW,
              "Pune",
              "full-time",
              1,
              3,
              "2026-11-06T01:00:00Z",
              "https://example.com/jobs/live",
              null));
      assertEquals("9100", slugs(json("/api/jobs")).getFirst());
      assertEquals(200, get("/api/jobs/9100", token).statusCode());
      var preview = get("/api/jobs/9100/preview", null);
      assertEquals(200, preview.statusCode(), preview.body());
      assertEquals(Set.of("title", "company"), JSONObjectUtils.parse(preview.body()).keySet());
      assertEquals(
          "Brand New Backend Engineer", JSONObjectUtils.parse(preview.body()).get("title"));
      assertEquals("Live Co", JSONObjectUtils.parse(preview.body()).get("company"));
      try (var s = c.createStatement()) {
        s.execute("DELETE FROM jobs.jobs WHERE id = 9100");
        s.execute(
            "DELETE FROM jobs.boards WHERE company_id IN (SELECT id FROM jobs.companies WHERE name"
                + " = 'Live Co')");
        s.execute("DELETE FROM jobs.companies WHERE name = 'Live Co'");
      }
      assertEquals("9015", slugs(json("/api/jobs")).getFirst());
      assertEquals(404, get("/api/jobs/9100", token).statusCode());
      var withdrawn = get("/api/jobs/9100/preview", null);
      assertEquals(404, withdrawn.statusCode(), withdrawn.body());
      assertFalse(withdrawn.body().contains("Live Co"));
      assertFalse(withdrawn.body().contains("Brand New"));
    }
  }

  @Test
  void publicPreviewSelectsTitleAndCompanyOnly() throws Exception {
    assertTrue(Jobs.PREVIEW_SQL.contains("jobs.published_jobs"));
    String sql = Jobs.PREVIEW_SQL.toLowerCase(Locale.ROOT);
    for (String forbidden :
        List.of(
            "description",
            "apply",
            "location",
            "salary",
            "domains",
            "experience",
            "job_type",
            "fresher")) assertFalse(sql.contains(forbidden), forbidden);
    var open = get("/api/jobs/9001/preview", null);
    assertEquals(200, open.statusCode(), open.body());
    assertEquals("private, no-store", open.headers().firstValue("Cache-Control").orElse(""));
    var body = JSONObjectUtils.parse(open.body());
    assertEquals(Set.of("title", "company"), body.keySet());
    assertEquals("Sr Software Engineer", body.get("title"));
    assertEquals("PayPal", body.get("company"));
    for (String leaked :
        List.of(
            "Bengaluru",
            "example.com",
            "Role overview",
            "payment systems",
            "description",
            "apply",
            "location",
            "salary"))
      assertFalse(
          open.body().toLowerCase(Locale.ROOT).contains(leaked.toLowerCase(Locale.ROOT)), leaked);
    var signed = JSONObjectUtils.parse(get("/api/jobs/9001/preview", token).body());
    assertEquals(Set.of("title", "company"), signed.keySet());
    var fresher = get("/api/jobs/9015/preview?fresher=1", null);
    assertEquals(200, fresher.statusCode());
    assertEquals(
        Map.of("title", "Software Engineering Intern", "company", "Acme Systems"),
        JSONObjectUtils.parse(fresher.body()));
    assertEquals(401, get("/api/jobs", null).statusCode());
    assertEquals(401, get("/api/jobs/9001", null).statusCode());
    var nested = get("/api/jobs/9001/preview/extra", null);
    assertNotEquals(200, nested.statusCode());
    assertFalse(nested.body().contains("PayPal"));
    for (String missing : List.of("9025", "9026", "99999", "abc", "0", "9001x")) {
      var gone = get("/api/jobs/" + missing + "/preview", null);
      assertEquals(404, gone.statusCode(), missing + " " + gone.body());
      assertEquals(Set.of("code"), JSONObjectUtils.parse(gone.body()).keySet(), missing);
      assertFalse(gone.body().contains("PayPal"), missing);
      assertFalse(gone.body().contains("US Only"), missing);
      assertFalse(gone.body().contains("Sales"), missing);
    }
  }

  @Test
  void publicPreviewRateLimitAnswers429WithRetryAfter() throws Exception {
    clock.instant = Instant.parse("2026-11-06T12:00:05Z");
    int signedInKeys = jobs.windows.size();
    for (int i = 0; i < Jobs.PREVIEW_PER_MINUTE; i++)
      assertEquals(200, get("/api/jobs/9002/preview", null).statusCode(), "call " + i);
    var limited = get("/api/jobs/9002/preview", null);
    assertEquals(429, limited.statusCode());
    assertEquals("55", limited.headers().firstValue("Retry-After").orElse(""));
    assertEquals("too_many_searches", JSONObjectUtils.parse(limited.body()).get("code"));
    assertEquals(Set.of("code", "retryAfter"), JSONObjectUtils.parse(limited.body()).keySet());
    assertFalse(limited.body().contains("Cisco"));
    assertFalse(limited.body().contains("Platform"));
    assertEquals(signedInKeys, jobs.windows.size());
    assertEquals(200, get("/api/jobs/9001", token).statusCode());
    assertEquals(200, get("/api/jobs?q=paypal", token).statusCode());
    assertTrue(jobs.windows.size() > signedInKeys);
    clock.advance(Duration.ofSeconds(61));
    assertEquals(200, get("/api/jobs/9002/preview", null).statusCode());
    var again = JSONObjectUtils.parse(get("/api/jobs/9002/preview", null).body());
    assertEquals(Set.of("title", "company"), again.keySet());
  }

  @Test
  void searchRateLimitAnswers429WithRetryAfter() throws Exception {
    clock.instant = Instant.parse("2026-11-06T10:00:05Z");
    token = user(true);
    for (int i = 0; i < Jobs.LIST_PER_MINUTE; i++)
      assertEquals(200, get("/api/jobs?type=internship", token).statusCode(), "call " + i);
    var limited = get("/api/jobs?type=internship", token);
    assertEquals(429, limited.statusCode());
    assertEquals("55", limited.headers().firstValue("Retry-After").orElse(""));
    assertFalse(limited.body().contains("Intern"));
    assertEquals(200, get("/api/jobs/9015", token).statusCode());
    clock.advance(Duration.ofSeconds(61));
    assertEquals(200, get("/api/jobs?type=internship", token).statusCode());
  }

  @Test
  void apiLoginReadsOnlyTheJobsViewsAndCannotWrite() {
    assertEquals("naukri247_api", db.queryForObject("SELECT current_user", String.class));
    assertEquals(24L, db.queryForObject("SELECT count(*) FROM jobs.published_jobs", Long.class));
    for (String sql :
        List.of(
            "SELECT count(*) FROM jobs.jobs",
            "SELECT count(*) FROM jobs.companies",
            "SELECT count(*) FROM jobs.coverage_roster",
            "SELECT count(*) FROM jobs.job_sources",
            "SELECT last_ok_at FROM jobs.boards",
            "INSERT INTO jobs.catalog_activity (activity_at) VALUES (now())",
            "DELETE FROM jobs.crawl_control_requests",
            "INSERT INTO jobs.crawl_runs (started_at) VALUES (now())",
            "SELECT count(*) FROM jobs.role_probe",
            "SELECT * FROM jobs.job_closures",
            "DELETE FROM jobs.job_closures",
            "INSERT INTO jobs.jobs (title) VALUES ('x')",
            "UPDATE jobs.jobs SET title='x'",
            "DELETE FROM jobs.jobs",
            "INSERT INTO jobs.published_jobs (id) VALUES (1)",
            "UPDATE jobs.published_jobs SET title='x'",
            "DELETE FROM jobs.published_jobs",
            "TRUNCATE jobs.jobs",
            "CREATE TABLE jobs.api_must_not_create (id integer)",
            "CREATE VIEW jobs.api_must_not_create AS SELECT 1")) {
      var error = assertThrows(DataAccessException.class, () -> db.execute(sql), sql);
      var cause = error.getMostSpecificCause();
      assertTrue(cause instanceof java.sql.SQLException, sql);
      assertTrue(
          Set.of("42501", "55000").contains(((java.sql.SQLException) cause).getSQLState()), sql);
    }
    assertEquals(
        List.of(
            "admin_announcements",
            "admin_approvals",
            "admin_audit_events",
            "admin_backup_codes",
            "admin_controls",
            "admin_grants",
            "admin_pilot_invites",
            "admin_sessions",
            "admin_settings",
            "admin_staff_invites",
            "admin_suspensions",
            "apply_link_overrides",
            "board_quarantine",
            "catalog_activity",
            "catalog_admin_boards",
            "catalog_admin_jobs",
            "catalog_admin_sources",
            "catalog_leases",
            "catalog_status",
            "crawl_control_requests",
            "crawl_run_boards",
            "crawl_runs",
            "email_delivery_events",
            "job_moderation",
            "job_reports",
            "judge_answers",
            "judge_requests",
            "privacy_requests",
            "published_coverage_boards",
            "published_hold_revision",
            "published_job_closures",
            "published_job_vector_state",
            "published_job_vectors",
            "published_jobs",
            "published_matching_jobs",
            "published_role_evidence",
            "staged_sources"),
        db.queryForList(
            "SELECT c.relname FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE"
                + " n.nspname='jobs' AND c.relkind IN ('r','p','v','m','f') AND"
                + " has_table_privilege(current_user, c.oid,"
                + " 'SELECT,INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER') ORDER BY 1",
            String.class));
    assertEquals(
        List.of(),
        db.queryForList(
            "SELECT privilege FROM unnest(ARRAY['INSERT','UPDATE','DELETE','TRUNCATE','REFERENCES',"
                + "'TRIGGER']) AS privilege WHERE has_table_privilege(current_user,"
                + " 'jobs.published_jobs', privilege)",
            String.class));
    assertEquals(
        List.of(),
        db.queryForList(
            "SELECT privilege FROM unnest(ARRAY['INSERT','UPDATE','DELETE','TRUNCATE','REFERENCES',"
                + "'TRIGGER']) AS privilege WHERE has_table_privilege(current_user,"
                + " 'jobs.catalog_status', privilege)",
            String.class));
    assertEquals(
        List.of(),
        db.queryForList(
            "SELECT privilege FROM unnest(ARRAY['INSERT','UPDATE','DELETE','TRUNCATE','REFERENCES',"
                + "'TRIGGER']) AS privilege WHERE has_table_privilege(current_user,"
                + " 'jobs.catalog_activity', privilege)",
            String.class));
    for (String table : List.of("jobs.admin_audit_events", "jobs.email_delivery_events"))
      assertEquals(
          List.of(),
          db.queryForList(
              "SELECT privilege FROM unnest(ARRAY['UPDATE','DELETE','TRUNCATE']) AS privilege WHERE"
                  + " has_table_privilege(current_user, '"
                  + table
                  + "', privilege)",
              String.class),
          table);
    assertEquals(
        true,
        db.queryForObject(
            """
            SELECT has_function_privilege(current_user,oid,'EXECUTE')
              AND NOT has_function_privilege(current_user,oid,'EXECUTE WITH GRANT OPTION')
              AND NOT EXISTS (SELECT FROM aclexplode(proacl) WHERE grantee=0)
              AND NOT jobs.careers_page(0,'https://example.test/jobs')
            FROM pg_proc WHERE oid='jobs.careers_page(bigint,text)'::regprocedure
            """,
            Boolean.class));
    assertEquals(
        false,
        db.queryForObject(
            "SELECT has_schema_privilege(current_user, 'jobs', 'CREATE') OR EXISTS (SELECT 1 FROM"
                + " pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname='jobs'"
                + " AND c.relkind='S' AND has_sequence_privilege(current_user, c.oid,"
                + " 'USAGE,SELECT,UPDATE')) OR EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n"
                + " ON n.oid=p.pronamespace WHERE n.nspname='jobs'"
                + " AND p.oid <> 'jobs.careers_page(bigint,text)'::regprocedure"
                + " AND p.oid <> 'jobs.creation_day_threshold()'::regprocedure"
                + " AND p.oid <> 'jobs.prune_job_closures(timestamptz)'::regprocedure"
                + " AND has_function_privilege(current_user, p.oid, 'EXECUTE'))",
            Boolean.class));
  }
}
