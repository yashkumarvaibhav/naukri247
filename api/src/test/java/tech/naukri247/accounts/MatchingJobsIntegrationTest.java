package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import com.nimbusds.jose.util.JSONObjectUtils;
import java.net.URI;
import java.net.http.*;
import java.sql.Connection;
import java.sql.Statement;
import java.time.*;
import java.util.*;
import java.util.concurrent.Executors;
import java.util.concurrent.atomic.AtomicLong;
import java.util.concurrent.locks.ReentrantLock;
import java.util.stream.LongStream;
import java.util.stream.Stream;
import org.junit.jupiter.api.*;
import org.junit.jupiter.api.function.Executable;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.web.server.LocalServerPort;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.transaction.support.TransactionSynchronization;
import org.springframework.transaction.support.TransactionSynchronizationManager;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.node.ObjectNode;

class MatchingJobsIntegrationTest extends JobsIntegrationSupport {
  static final String PATH = "/api/matching/jobs";
  static final String SEARCH = "/api/search";
  static final String COMPANY = "Synthetic Matching Company";
  static final String GO =
      """
      {"skills_required":{"value":["golang"]},"seniority":{"value":"senior","confidence":"high"}}
      """;
  static final String STACK =
      """
      {"skills_required":{"value":["golang","Java","React"]},"seniority":{"value":"senior","confidence":"high"}}
      """;
  static final String PYTHON =
      """
      {"skills_preferred":{"value":["Python"]},"seniority":{"value":"senior","confidence":"high"}}
      """;
  static final String SUGGESTION =
      """
      {"suggested_experience":{"min_years":5,"max_years":7,"cohort":"senior",
      "label":"Naukri24x7 suggested","source":"title","confidence":"medium",
      "method":"employer-median nearest-rank middle half","evidence_date":"2026-12-02",
      "evidence_employers":39,"evidence_posts":100}}
      """;
  private static final String SYNTHETIC_JOBS =
      """
      INSERT INTO jobs.jobs
        (id, company_id, title, locations, country_codes, work_mode, job_type,
         posted_at, first_seen_at, description_hash, content_hash, domains, subdomains, seniority, details)
      OVERRIDING SYSTEM VALUE
      SELECT g, company_id, 'Synthetic candidate ' || g,
        CASE WHEN g <= 100003 THEN ARRAY['Pune'] ELSE ARRAY['Mumbai'] END,
        country_codes, work_mode, job_type,
        CASE WHEN g = 100003 THEN now() - interval '5 days' ELSE now() END,
        now(), description_hash, content_hash, domains, subdomains, seniority, details
      FROM jobs.jobs CROSS JOIN generate_series(100002, %d) AS g WHERE id=100001
      """;
  private static final String TWENTY_THOUSAND = SYNTHETIC_JOBS.formatted(120005);

  static final AtomicLong USERS = new AtomicLong();
  static final HttpClient HTTP = HttpClient.newHttpClient();

  @LocalServerPort int port;
  @Autowired Accounts accounts;
  @Autowired Profiles profiles;
  @Autowired ProfileCatalog catalog;
  @Autowired SearchPreferences searches;
  @Autowired Jobs jobs;
  @Autowired MatchingJobsRead matchingRead;
  @Autowired MatchingJobs matchingJobs;
  private static final int FIXTURE_CAP = 20_000;
  @Autowired Matching scorer;
  @Autowired JdbcTemplate db;
  @Autowired Meaning meaning;
  @Autowired JobVectors vectors;
  final Map<String, Long> companies = new HashMap<>();

  // Each test has its own instance. Report every missed budget after all its samples.
  private final List<Executable> budgets = new ArrayList<>();

  @AfterEach
  void verifySearchBudgets() {
    assertAll(budgets);
  }

  @BeforeEach
  void resetClock() {
    accounts.openings.clear();
    clock.reset();
  }

  @AfterEach
  void clearJobs() throws Exception {
    matchingRead.labels.use(false);
    matchingJobs.candidateCap = MatchingJobs.CANDIDATE_CAP;
    meaning.use(null);
    vectors.refresh();
    try (var c = crawler();
        var s = c.createStatement()) {
      s.executeUpdate("DELETE FROM jobs.job_vector_state");
      s.executeUpdate("DELETE FROM jobs.jobs WHERE id BETWEEN 100001 AND 120005");
      s.executeUpdate(
          "DELETE FROM jobs.boards WHERE company_id IN (SELECT id FROM jobs.companies WHERE"
              + " domain='syntheticmatchingcompany.example')");
      s.executeUpdate("DELETE FROM jobs.companies WHERE domain='syntheticmatchingcompany.example'");
    }
  }

  @Autowired Tracker tracker;

  private Jobs.ListPage apprentices(User user, String after) {
    return jobs.list(user.id, Jobs.query(COMPANY, null, null, null, null, null, null, after, null));
  }

  @Test
  void careersPageRequiresSharedTargetAndNoDirectSource() throws Exception {
    var person = user(true);
    try (var c = crawler()) {
      for (int i = 1; i <= 5; i++) job(c, 100000 + i, "Pune", 1, 2, STACK);
    }
    crawlerSql(
        """
        UPDATE jobs.jobs j SET description=b.description,description_hash=b.description_hash
        FROM jobs.jobs b WHERE b.id=100001 AND j.id=100002;
        UPDATE jobs.boards SET platform='careerpage'
        WHERE id IN (SELECT board_id FROM jobs.job_sources WHERE job_id=100001);
        UPDATE jobs.jobs SET apply_url='https://example.ripplehire.com/candidate/#detail/job/5'
        WHERE id=100005;
        UPDATE jobs.job_sources s SET apply_url=j.apply_url,
          apply_url_norm=CASE WHEN j.id=100002 THEN j.apply_url ELSE '' END
        FROM jobs.jobs j WHERE j.id=s.job_id AND j.id IN (100001,100002,100003,100005);
        INSERT INTO jobs.boards(company_id,platform,token)
        SELECT company_id,'ripplehire','example.ripplehire.com' FROM jobs.jobs WHERE id=100005;
        UPDATE jobs.job_sources SET board_id=(SELECT id FROM jobs.boards
          WHERE token='example.ripplehire.com') WHERE job_id=100005;
        INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,content_hash,apply_url,
          apply_url_norm,last_seen_at)
        SELECT 100003,board_id,'additional',content_hash,'https://example.test/direct',
          'example.test/direct',now() FROM jobs.job_sources WHERE job_id=100003
        """);
    var detail = jobs.job(person.id, "100001");
    assertEquals(true, detail.get("careersPage"));
    var links = (List<?>) detail.get("openings");
    assertEquals(2, links.size());
    for (var link : links) {
      var item = (Map<?, ?>) link;
      assertEquals("100001".equals(item.get("id")), item.containsKey("careersPage"));
    }
    for (int i = 2; i <= 5; i++) {
      assertFalse(jobs.job(person.id, "10000" + i).containsKey("careersPage"));
    }
    String function = " FUNCTION jobs.careers_page(bigint,text)";
    crawlerSql("REVOKE EXECUTE ON" + function + " FROM naukri247_api");
    try {
      assertFalse(jobs.job(person.id, "100001").containsKey("careersPage"));
    } finally {
      crawlerSql("GRANT EXECUTE ON" + function + " TO naukri247_api");
    }
    crawlerSql("ALTER" + function + " RENAME TO pending_careers");
    try {
      assertEquals(
          "https://example.test/jobs/100001", jobs.job(person.id, "100001").get("applyUrl"));
    } finally {
      crawlerSql("ALTER FUNCTION jobs.pending_careers(bigint,text) RENAME TO careers_page");
    }
    assertEquals(true, jobs.job(person.id, "100001").get("careersPage"));
  }

  @Test
  void identityAndActionsBelongToRealOpenings() throws Exception {
    var one = user(true);
    var two = user(true);
    save(one, 0, "Go");
    save(two, 0, "Go");
    try (var c = crawler()) {
      for (int i = 1; i <= 8; i++) job(c, 100000 + i, "Pune", 1, 2, STACK);
    }
    crawlerSql(
        """
        UPDATE jobs.jobs j SET description=b.description,description_hash=b.description_hash,
          locations=CASE j.id WHEN 100002 THEN ARRAY['Mumbai','Pune','Pune']
            WHEN 100004 THEN ARRAY['Delhi'] ELSE ARRAY['Pune','Mumbai'] END,
          title=CASE j.id WHEN 100002 THEN 'SYNTHETIC - engineer'
            WHEN 100005 THEN 'Synthetic engineer II' ELSE j.title END
        FROM jobs.jobs b WHERE b.id=100001 AND j.id BETWEEN 100001 AND 100005
        """);
    crawlerSql("UPDATE jobs.jobs SET description='' WHERE id IN (100007,100008)");
    String everywhere = "\"locations\":[],\"remoteIndia\":false";
    // An API-first upgrade still serves every individual row until 051 arrives.
    crawlerSql("ALTER VIEW jobs.published_openings RENAME TO pending_openings");
    try {
      assertEquals(8, apprentices(one, null).total());
      assertFalse(jobs.job(one.id, "100003").containsKey("openings"));
      assertEquals(8, slugs(page(one, search(everywhere, null))).size());
    } finally {
      crawlerSql("ALTER VIEW jobs.pending_openings RENAME TO published_openings");
    }
    clock.advance(Duration.ofMinutes(6));
    assertEquals(6, apprentices(one, "123_99").total());
    assertEquals(8, apprentices(one, null).openingTotal());
    var detail = jobs.job(one.id, "100003");
    assertEquals("https://example.test/jobs/100003", detail.get("applyUrl"));
    assertEquals(3, ((List<?>) detail.get("openings")).size());
    tracker.act(one.token, "100002", Profiles.JSON.readTree("{\"action\":\"save\"}"));
    tracker.act(two.token, "100003", Profiles.JSON.readTree("{\"action\":\"applied\"}"));
    for (var person : List.of(one, two)) {
      String selected = person == one ? "100002" : "100003";
      var card =
          apprentices(person, null).rows().stream()
              .map(Jobs.Row::json)
              .filter(row -> row.containsKey("openingCount"))
              .findFirst()
              .orElseThrow();
      assertEquals(selected, card.get("slug"));
      assertEquals(3, card.get("openingCount"));
      var ranked = page(person, search(everywhere, null));
      assertEquals(6, ((Number) ranked.get("snapshotCount")).intValue());
      assertTrue(slugs(ranked).contains(selected));
    }
    tracker.act(one.token, "100002", Profiles.JSON.readTree("{\"action\":\"hide\"}"));
    assertEquals(7, apprentices(one, null).openingTotal());
    assertEquals(8, apprentices(two, null).openingTotal());
    assertEquals(2, ((List<?>) jobs.job(one.id, "100003").get("openings")).size());
    assertEquals(3, ((List<?>) jobs.job(two.id, "100003").get("openings")).size());
  }

  @Test
  void oneRefreshWhileReadersUseOnlySurvivingMembers() throws Exception {
    var person = user(true);
    try (var c = crawler()) {
      for (int i = 1; i <= 4; i++) job(c, 100000 + i, "Pune", 1, 2, STACK);
    }
    crawlerSql(
        """
        UPDATE jobs.jobs j SET description=b.description,description_hash=b.description_hash
        FROM jobs.jobs b WHERE b.id=100001 AND j.id IN (100002,100003)
        """);
    assertEquals(3, jobs.job(person.id, "100001").get("openingCount"));
    crawlerSql("UPDATE jobs.jobs SET apply_by='2000-01-01' WHERE id=100002");
    assertEquals(2, jobs.job(person.id, "100001").get("openingCount"));
    crawlerSql("UPDATE jobs.jobs SET apply_by=NULL WHERE id=100002");
    assertEquals(3, jobs.job(person.id, "100001").get("openingCount"));
    crawlerSql("DELETE FROM jobs.jobs WHERE id=100002");
    assertEquals(2, jobs.job(person.id, "100001").get("openingCount"));
    crawlerSql(
        """
        UPDATE jobs.jobs j SET description=b.description,description_hash=b.description_hash
        FROM jobs.jobs b WHERE b.id=100001 AND j.id=100004
        """);
    crawlerSql(
        """
        INSERT INTO jobs.crawl_runs(started_at,finished_at,catalog_refreshed_at,notes)
        VALUES(now(),now(),now()+interval '1 day','openings-refresh')
        """);
    try (var executor = Executors.newVirtualThreadPerTaskExecutor();
        var gate = SqlGate.before("FROM jobs.published_openings", 1)) {
      var first = executor.submit(() -> jobs.job(person.id, "100001"));
      gate.await(first);
      assertEquals(2, jobs.job(person.id, "100001").get("openingCount"));
      gate.open();
      assertEquals(3, first.get().get("openingCount"));
      assertEquals(1, apprentices(person, null).total());
      assertEquals(2, gate.seen());
    } finally {
      crawlerSql("DELETE FROM jobs.crawl_runs WHERE notes='openings-refresh'");
    }
    // A real SQL error after the privilege probe must discard the old copy.
    crawlerSql("ALTER VIEW jobs.published_openings RENAME COLUMN members TO unavailable");
    try {
      clock.advance(Duration.ofMinutes(6));
      assertFalse(jobs.job(person.id, "100001").containsKey("openingCount"));
      assertEquals(3, apprentices(person, null).total());
    } finally {
      crawlerSql("ALTER VIEW jobs.published_openings RENAME COLUMN unavailable TO members");
    }
    clock.advance(Duration.ofMinutes(6));
    assertEquals(3, jobs.job(person.id, "100001").get("openingCount"));
  }

  @Test
  void closingAnAlreadySeenCardDoesNotRepeatItsOlderSibling() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler()) {
      for (int i = 1; i <= 23; i++) job(c, 100000 + i, "Pune", 1, 2, STACK);
    }
    crawlerSql(
        """
        UPDATE jobs.jobs a SET description=b.description,description_hash=b.description_hash,
          posted_at=now()-interval '10 minutes'
        FROM jobs.jobs b WHERE a.id=100023 AND b.id=100001
        """);
    crawlerSql("UPDATE jobs.jobs SET posted_at=now()-interval '10 days' WHERE id=100001");
    db.update(
        "INSERT INTO jobs.job_reports(job_id,account_id,reason) VALUES (100023,?,'duplicate')",
        person.id);
    try {
      var first = apprentices(person, null);
      assertEquals(22, first.total());
      assertEquals(100023, first.rows().getFirst().cursor().id());
      assertEquals(2, first.rows().getFirst().json().get("openingCount"));
      var recent = page(person, search("\"postedWithinDays\":1", null));
      assertEquals(List.of("100023"), slugs(recent));
      assertFalse(card(recent, "100023").containsKey("openingCount"));
      crawlerSql("DELETE FROM jobs.jobs WHERE id=100023");
      var next = apprentices(person, first.next());
      assertEquals(2, next.rows().size());
      assertFalse(next.rows().stream().anyMatch(row -> row.cursor().id() == 100001));
      assertEquals(22, apprentices(person, null).total());
    } finally {
      db.update("DELETE FROM jobs.job_reports WHERE account_id=?", person.id);
    }
  }

  @Test
  void pageResumesAfterWholeCardsAndPromotesASurvivor() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler()) {
      for (int i = 1; i <= 24; i++) job(c, 100000 + i, "Pune", 1, 2, STACK);
    }
    crawlerSql(
        """
        UPDATE jobs.jobs j SET description=b.description,description_hash=b.description_hash,
          posted_at=now()-(j.id-100000)*interval '1 day'
        FROM jobs.jobs b WHERE b.id=100021 AND j.id BETWEEN 100021 AND 100023
        """);
    crawlerSql(
        "UPDATE jobs.jobs SET posted_at=now(),first_seen_at=now() WHERE id BETWEEN 100001 AND"
            + " 100020 OR id=100024");
    String filters = "\"sort\":\"newest\"";
    var first = page(person, search(filters, null));
    assertEquals(22, ((Number) first.get("snapshotCount")).intValue());
    assertEquals(20, slugs(first).size());
    var browse = apprentices(person, null);
    assertEquals(22, browse.total());
    assertEquals(2, apprentices(person, browse.next()).rows().size());
    crawlerSql("DELETE FROM jobs.jobs WHERE id=100021");
    var later = page(person, search(filters, (String) first.get("next")));
    assertEquals(List.of("100001", "100022"), slugs(later));
    assertEquals(2, ((Number) card(later, "100022").get("openingCount")).intValue());
    assertNull(later.get("next"));
    assertEquals(22, apprentices(person, null).total());
    assertEquals(23, apprentices(person, null).openingTotal());
  }

  @Test
  void fiveSkillsAloneUnlockRankingBrowseAndSearches() throws Exception {
    var person = user(true);
    var body = Profiles.JSON.createObjectNode().put("version", 0);
    var skills = body.putObject("profile").putArray("skills");
    for (String name : List.of("Go", "React", "Java", "Docker"))
      skills.addObject().put("name", name);
    profiles.save(person.token, body);
    error(post(person, "{}"), 409, "matching_profile_required");
    error(searchCall("GET", "/preferences", person, null, true), 409, "matching_profile_required");

    skills.addObject().put("name", "Python");
    var saved = profiles.save(person.token, body.put("version", 1));
    var computed = (Map<?, ?>) saved.get("computed");
    assertEquals(false, computed.get("complete"));
    assertEquals(25L, computed.get("completionPercent"));
    try (var c = crawler()) {
      job(c, 100001, "Pune", 0, 0, STACK);
    }
    var ranked = page(person, "{}");
    assertTrue(slugs(ranked).contains("100001"));
    assertSameScore(browse(person, "/api/jobs?q=Synthetic+engineer"), ranked, "100001");
    searchData(200, "PUT", "/default", person, "{\"version\":0,\"filters\":{}}");
    searchData(201, "POST", "/saved", person, "{\"name\":\"Any\",\"filters\":{}}");
    assertEquals(1, searchData(200, "GET", "/preferences", person, null).path("saved").size());

    // Explicit clears must override even a conflicting saved preference.
    var preferences = body.putObject("profile");
    preferences.set("skills", skills);
    var excluded = preferences.putObject("preferences");
    excluded.putArray("roles").add("frontend");
    excluded.putArray("jobTypes").add("internship");
    excluded.putArray("locations").add("Delhi");
    excluded.putArray("workModes").add("onsite");
    profiles.save(person.token, body.put("version", 2));
    assertFalse(slugs(page(person, "{}")).contains("100001"));
    for (String key : List.of("roles", "jobTypes", "locations", "workModes", "all")) {
      var filters = Profiles.JSON.createObjectNode();
      filters.putArray("includeCompanies").add(COMPANY);
      filters.putArray("roles").add("backend");
      filters.putArray("jobTypes").add("full_time");
      filters.putArray("locations").add("Pune");
      filters.putArray("workModes").add("hybrid");
      for (String field : List.of("roles", "jobTypes", "locations", "workModes"))
        if (key.equals("all") || key.equals(field)) filters.putArray(field);
      assertEquals(List.of("100001"), slugs(page(person, "{\"filters\":" + filters + "}")), key);
    }
  }

  @Test
  void requiresAnActiveSessionAndReadyProfileAndRejectsUnrecognizedInputs() throws Exception {
    String anon = accounts.newPreauth();
    error(post(PATH, "__Host-naukri247_preauth", anon, "{}"), 401, "signed_out");
    error(post(PATH, "__Host-naukri247_session", null, "{}"), 403, "csrf");
    var pending = user(false);
    error(post(pending, "{}"), 409, "profile_prompt");
    var person = user(true);
    error(post(person, "{}"), 409, "matching_profile_required");
    profiles.save(person.token, Profiles.JSON.readTree("{\"version\":0,\"profile\":{}}"));
    error(post(person, "{}"), 409, "matching_profile_required");
    save(person, 1, "Go");

    for (String input :
        List.of(
            "{\"userId\":" + pending.id + "}",
            "{\"profile\":{\"skills\":[\"Privacy canary\"]}}",
            "{\"filters\":{\"account\":42}}",
            "{\"filters\":{\"roles\":[\"not-a-role\"]}}",
            "{\"filters\":{\"locations\":\"Pune\"}}",
            "{\"filters\":{\"postedWithinDays\":11}}",
            "{\"filters\":{\"sort\":\"oldest\"}}",
            "{\"filters\":{\"sort\":null}}",
            "{\"filters\":{\"sort\":1}}",
            "{\"filters\":{\"fresherLevel\":\"early\"}}",
            "{\"filters\":{\"fresherLevel\":null}}",
            "{\"filters\":{\"useEstimatedExperience\":\"true\"}}",
            "{\"filters\":{\"useEstimatedExperience\":null}}",
            "{\"filters\":{\"experienceMax\":61}}",
            "{\"filters\":{},\"filters\":{}}",
            "{} {}")) {
      error(post(person, input), 400, "invalid_matching_filters");
    }
    error(
        post(PATH + "?userId=1", "__Host-naukri247_session", person.token, "{}"),
        400,
        "invalid_matching_filters");
    error(
        post(person, "{\"filters\":{\"experienceMin\":4,\"experienceMax\":3}}"),
        400,
        "experience_order");
    error(post(person, "{\"cursor\":\"malformed\"}"), 400, "invalid_cursor");
    error(post(person, " ".repeat(8193)), 413, "matching_request_too_large");

    try (var c = crawler();
        var s = c.createStatement()) {
      s.execute("REVOKE SELECT ON jobs.published_matching_jobs FROM naukri247_api");
      try {
        error(post(person, "{}"), 503, "matching_unavailable");
      } finally {
        s.execute("GRANT SELECT ON jobs.published_matching_jobs TO naukri247_api");
      }
    }
    db.update("UPDATE app.users SET status='locked' WHERE id=?", person.id);
    assertEquals(403, post(person, "{}").statusCode());
  }

  @Test
  void savedLevelsReadLegacyFlagsAndKeepExplicitSelections() throws Exception {
    var owner = user(true);
    save(owner, 0, "Go");
    var saved =
        searchData(
            200,
            "PUT",
            "/default",
            owner,
            "{\"version\":0,\"filters\":{\"fresherLevel\":\"early_career\"}}");
    assertEquals("early_career", saved.path("filters").path("fresherLevel").asText());
    db.update(
        "UPDATE app.search_preferences SET filters='{\"fresherFriendly\":true}' WHERE user_id=?",
        owner.id);
    var loaded = searchData(200, "GET", "/preferences", owner, null);
    var filters = loaded.path("defaultSearch").path("filters");
    assertEquals("fresher", filters.path("fresherLevel").asText());
    assertFalse(filters.has("fresherFriendly"));
  }

  @Test
  void searchPreferencesArePrivateVersionedAndIndependentOfTheProfile() throws Exception {
    var owner = user(true);
    var other = user(true);
    save(owner, 0, "Go");
    save(other, 0, "Python");
    var profile =
        db.queryForMap("SELECT version,document::text FROM app.profiles WHERE user_id=?", owner.id);
    var initial = searchData(200, "GET", "/preferences", owner, null);
    assertTrue(initial.path("defaultSearch").isNull());
    assertEquals("pune", initial.path("profileFilters").path("locations").get(0).asText());
    assertEquals(2, initial.path("profileFilters").path("experienceMax").asInt());
    assertEquals("best_match", initial.path("profileFilters").path("sort").asText());

    String defaultBody =
        "{\"version\":0,\"filters\":{\"roles\":[],\"experienceMin\":null,\"experienceMax\":null,\"locations\":[],\"remoteIndia\":false,\"sort\":\"newest\"}}";
    var defaults = searchData(200, "PUT", "/default", owner, defaultBody);
    assertTrue(defaults.path("filters").path("locations").isEmpty());
    assertTrue(defaults.path("filters").path("experienceMax").isNull());
    assertFalse(defaults.path("filters").path("remoteIndia").asBoolean());
    assertEquals("newest", defaults.path("filters").path("sort").asText());
    assertEquals(
        defaults, searchData(200, "GET", "/preferences", owner, null).path("defaultSearch"));
    assertTrue(searchData(200, "GET", "/preferences", other, null).path("defaultSearch").isNull());
    error(searchCall("PUT", "/default", owner, defaultBody, true), 409, "search_conflict");

    var saved =
        searchData(
            201,
            "POST",
            "/saved",
            owner,
            """
            {"name":"  Product work  ","filters":{"mustHaveSkills":["Go","golang"],"sort":"newest"}}
            """);
    assertEquals("Product work", saved.path("name").asText());
    assertEquals(1, saved.path("filters").path("mustHaveSkills").size());
    assertEquals("newest", saved.path("filters").path("sort").asText());
    error(
        searchCall("POST", "/saved", owner, "{\"name\":\"PRODUCT WORK\",\"filters\":{}}", true),
        409,
        "search_name_taken");
    assertTrue(searchData(200, "GET", "/preferences", other, null).path("saved").isEmpty());
    String identity = "\"id\":" + saved.path("id") + ",\"version\":" + saved.path("version");
    error(
        searchCall("DELETE", "/saved", other, "{" + identity + "}", true), 409, "search_conflict");
    var renamed =
        searchData(200, "PUT", "/saved", owner, "{" + identity + ",\"name\":\"Backend roles\"}");
    assertEquals("Backend roles", renamed.path("name").asText());
    assertEquals(saved.path("filters"), renamed.path("filters"));
    error(
        searchCall("DELETE", "/saved", owner, "{" + identity + "}", true), 409, "search_conflict");
    assertEquals(
        204,
        searchCall(
                "DELETE",
                "/saved",
                owner,
                "{\"id\":" + renamed.path("id") + ",\"version\":" + renamed.path("version") + "}",
                true)
            .statusCode());
    var reset =
        searchData(
            200, "DELETE", "/default", owner, "{\"version\":" + defaults.path("version") + "}");
    assertEquals(initial.path("profileFilters"), reset.path("profileFilters"));
    searchData(200, "PUT", "/default", owner, defaultBody);
    error(
        searchCall(
            "DELETE", "/default", owner, "{\"version\":" + defaults.path("version") + "}", true),
        409,
        "search_conflict");
    assertEquals(
        profile,
        db.queryForMap(
            "SELECT version,document::text FROM app.profiles WHERE user_id=?", owner.id));

    searchData(201, "POST", "/saved", owner, "{\"name\":\"Before deletion\",\"filters\":{}}");
    db.update("DELETE FROM app.sessions WHERE user_id=?", owner.id);
    db.update("DELETE FROM app.security_log WHERE user_id=?", owner.id);
    db.update("DELETE FROM app.users WHERE id=?", owner.id);
    assertEquals(
        0,
        db.queryForObject(
            "SELECT count(*) FROM app.search_preferences WHERE user_id=?",
            Integer.class,
            owner.id));
    error(searchCall("GET", "/preferences", owner, null, true), 401, "signed_out");
  }

  @Test
  void searchPreferencesEnforceAdmissionValidationAndConcurrentLimit() throws Exception {
    var owner = user(true);
    error(searchCall("GET", "/preferences", null, null, false), 401, "signed_out");
    error(searchCall("GET", "/preferences", user(false), null, true), 409, "profile_prompt");
    error(searchCall("GET", "/preferences", owner, null, true), 409, "matching_profile_required");
    save(owner, 0, "Go");
    error(searchCall("POST", "/saved", owner, "{}", false), 403, "csrf");
    error(
        searchCall("GET", "/preferences?filters=synthetic", owner, null, true),
        400,
        "invalid_search");
    for (String input :
        List.of("{\"name\":null}", "{\"name\":\"Default search\",\"filters\":{}}")) {
      error(searchCall("POST", "/saved", owner, input, true), 400, "invalid_search_name");
    }
    for (String input :
        List.of("{} {}", "{\"name\":\"A\",\"name\":\"B\",\"filters\":{}}", "{\"userId\":123}")) {
      error(searchCall("POST", "/saved", owner, input, true), 400, "invalid_search");
    }
    error(
        searchCall(
            "POST", "/saved", owner, "{\"name\":\"Example\",\"filters\":{\"bogus\":true}}", true),
        400,
        "invalid_matching_filters");
    error(
        searchCall("PUT", "/default", owner, "{\"version\":0,\"filters\":{\"sort\":false}}", true),
        400,
        "invalid_matching_filters");
    error(
        searchCall("POST", "/saved", owner, " ".repeat(8193), true),
        413,
        "search_request_too_large");
    var large = Profiles.JSON.createObjectNode().put("name", "Large search");
    var filters = large.putObject("filters");
    var includes = filters.putArray("includeCompanies");
    var excludes = filters.putArray("excludeCompanies");
    for (int i = 0; i < 40; i++) includes.add("a".repeat(158) + "%02d".formatted(i));
    for (int i = 0; i < 9; i++) excludes.add("b".repeat(158) + "%02d".formatted(i));
    String submitted = Profiles.JSON.writeValueAsString(large);
    assertTrue(submitted.length() < MatchingJobsController.BODY_LIMIT);
    error(searchCall("POST", "/saved", owner, submitted, true), 413, "search_request_too_large");

    for (int i = 0; i < 4; i++)
      searchData(201, "POST", "/saved", owner, "{\"name\":\"Search " + i + "\",\"filters\":{}}");
    var first =
        HTTP.sendAsync(
            searchRequest(
                "POST", "/saved", owner, "{\"name\":\"Concurrent A\",\"filters\":{}}", true),
            HttpResponse.BodyHandlers.ofString());
    var second =
        HTTP.sendAsync(
            searchRequest(
                "POST", "/saved", owner, "{\"name\":\"Concurrent B\",\"filters\":{}}", true),
            HttpResponse.BodyHandlers.ofString());
    var replies = List.of(first.get(), second.get());
    assertEquals(
        List.of(201, 409), replies.stream().map(HttpResponse::statusCode).sorted().toList());
    error(
        replies.stream().filter(r -> r.statusCode() == 409).findFirst().orElseThrow(),
        409,
        "saved_search_limit");
    assertEquals(5, searchData(200, "GET", "/preferences", owner, null).path("saved").size());
    for (int i = 0; i < 24; i++) searchCall("POST", "/saved", owner, "{}", true);
    var limited = searchCall("POST", "/saved", owner, "{}", true);
    assertEquals(429, limited.statusCode());
    assertTrue(limited.headers().firstValue("Retry-After").isPresent());
  }

  @Test
  void followsProfileYearsAcrossSavedDefaultsAndKeepsLegacyBounds() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    var old =
        searchData(
            200,
            "PUT",
            "/default",
            person,
            """
            {"version":0,"filters":{"experienceMin":null,"experienceMax":2,"locations":["Pune"],"sort":"newest"}}
            """);
    db.update(
        "UPDATE app.search_preferences SET filters=filters-'useEstimatedExperience' WHERE"
            + " user_id=?",
        person.id);
    save(person, 1, "Go", 7);
    var library = searchData(200, "GET", "/preferences", person, null);
    assertEquals(7.0, library.path("profileExperienceYears").asDouble());
    var legacy = library.path("defaultSearch").path("filters");
    assertTrue(legacy.path("experienceMin").isNull());
    assertEquals(2, legacy.path("experienceMax").asInt());
    assertFalse(legacy.has("useEstimatedExperience"));

    var restored =
        searchData(
            200,
            "PUT",
            "/default",
            person,
            """
            {"version":%d,"filters":{"locations":["Pune"],"sort":"newest","useEstimatedExperience":true}}
            """
                .formatted(old.path("version").asLong()));
    var values = restored.path("filters");
    assertFalse(values.has("experienceMin"));
    assertFalse(values.has("experienceMax"));
    assertEquals("pune", values.path("locations").get(0).asText());
    assertEquals("newest", values.path("sort").asText());
    assertTrue(values.path("useEstimatedExperience").asBoolean());
    var named =
        searchData(
                201,
                "POST",
                "/saved",
                person,
                """
                {"name":"Open upper limit","filters":{"experienceMin":5,"useEstimatedExperience":true}}
                """)
            .path("filters");
    assertEquals(5, named.path("experienceMin").asInt());
    assertTrue(named.path("experienceMax").isNull());
    assertTrue(named.path("useEstimatedExperience").asBoolean());

    try (var c = crawler()) {
      job(c, 100001, "Pune", null, null, SUGGESTION);
      job(c, 100002, "Pune", 1, 2, GO);
      job(c, 100003, "Pune", null, null, GO);
    }
    var filters = ((ObjectNode) values).deepCopy();
    filters.putArray("includeCompanies").add(COMPANY);
    String companyQuery = "{\"filters\":" + filters + "}";
    assertEquals(
        Set.of("100001", "100002", "100003"), Set.copyOf(slugs(page(person, companyQuery))));
    save(person, 2, "Go");
    assertEquals(Set.of("100002", "100003"), Set.copyOf(slugs(page(person, companyQuery))));
    var today = LocalDate.ofInstant(clock.instant(), ZoneOffset.UTC);
    var profile = searches.matchingProfile(person.id, today);
    var digest = searches.effectiveDefault(person.id, profile, today).search();
    assertEquals(2, digest.experienceMax());
    assertTrue(digest.useEstimatedExperience());
    var where =
        matchingRead.filters(
            person.id, digest, Matching.ProfileSignals.fromDocument(profile.document()));
    var candidates =
        matchingRead.alertCandidates(
            where, OffsetDateTime.parse("2000-01-01T00:00:00Z"), 100000, 100003, 20, false);
    assertEquals(
        List.of(100002L, 100003L), candidates.stream().map(row -> row.opening().id()).toList());
    var reset =
        searchData(
            200, "DELETE", "/default", person, "{\"version\":" + restored.path("version") + "}");
    assertFalse(reset.path("profileFilters").path("useEstimatedExperience").asBoolean());
    assertEquals(2, reset.path("profileFilters").path("experienceMax").asInt());
    assertEquals(
        named,
        searchData(200, "GET", "/preferences", person, null).path("saved").get(0).path("filters"));
    save(person, 3, "Go", 75);
    var upperBound = searchData(200, "GET", "/preferences", person, null);
    assertEquals(75.0, upperBound.path("profileExperienceYears").asDouble());
    assertEquals(60, upperBound.path("profileFilters").path("experienceMax").asInt());
  }

  @Test
  void acceptsValidCompanyCalibrationAndTreatsBadReceiptsAsUnknown() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    String company =
        SUGGESTION
            .replace(
                "employer-median nearest-rank middle half",
                "company ladder nearest-rank middle half")
            .replace("2026-12-02", "2026-12-04")
            .replace("\"evidence_employers\":39", "\"evidence_employers\":1")
            .replace("\"evidence_posts\":100", "\"evidence_posts\":5");
    try (var c = crawler()) {
      job(c, 100001, "Pune", null, null, company);
      job(c, 100002, "Pune", null, null, company.replace("2026-12-04", "2026-02-30"));
      job(
          c,
          100003,
          "Pune",
          null,
          null,
          company.replace("\"evidence_posts\":5", "\"evidence_posts\":4"));
    }
    String optedIn = "\"useEstimatedExperience\":true,\"hideUnknownExperience\":true,";
    assertTrue(slugs(page(person, search(optedIn + "\"experienceMax\":2", null))).isEmpty());
    var fits = page(person, search(optedIn + "\"experienceMin\":5,\"experienceMax\":7", null));
    assertEquals(List.of("100001"), slugs(fits));
    assertTrue(
        card(fits, "100001").get("reasons").toString().contains("Naukri24x7 suggested 5–7 years"));
  }

  @Test
  void enforcesExperienceProvenanceAndJobSkillEvidenceInSql() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler()) {
      job(c, 100001, "Pune", 0, 1, GO);
      job(
          c,
          100002,
          "Pune",
          0,
          1,
          GO.replaceFirst("\\{", "{\"employer_numeric_experience\":true,"));
      job(c, 100003, "Pune", null, null, SUGGESTION);
      job(c, 100004, "Pune", 5, 7, GO);
      job(c, 100005, "Pune", null, null, "{}");
      job(c, 100006, "Pune", 0, 0, PYTHON);
      job(c, 100007, "Pune", 5, 1, GO);
      job(c, 100008, "Pune", 0, null, GO);
      job(c, 100010, "Pune", null, null, SUGGESTION.replace("2026-12-02", "2026-12-02-extra"));
      job(c, 100009, "Pune", 0, 1, "{\"skills_required\":{\"value\":{\"fake\":true}}}");
    }
    assertEquals(
        Set.of("100002", "100006", "100008"),
        Set.copyOf(
            slugs(
                page(
                    person,
                    search(
                        """
                        "experienceMin":0,"experienceMax":1,"hideUnknownExperience":true
                        """,
                        null)))));
    var unknown = page(person, search("\"experienceMin\":0,\"experienceMax\":1", null));
    assertEquals(
        Set.of("100001", "100002", "100003", "100005", "100006", "100008", "100009", "100010"),
        Set.copyOf(slugs(unknown)));
    assertNull(card(unknown, "100001").get("experienceMin"));
    assertEquals(0, ((Number) card(unknown, "100002").get("experienceMin")).intValue());
    assertTrue(
        card(unknown, "100003")
            .get("reasons")
            .toString()
            .contains("Naukri24x7 suggested 5–7 years"));
    assertTrue(
        card(unknown, "100006").get("reasons").toString().contains("Employer asks for 0 years"));
    assertFalse(card(unknown, "100003").get("reasons").toString().contains("your 0-1"));
    assertFalse(card(unknown, "100003").get("reasons").toString().contains("5 years outside"));
    assertFalse(card(unknown, "100010").get("reasons").toString().contains("Naukri24x7 suggested"));
    assertEquals(
        Set.of("100001", "100002", "100008"),
        Set.copyOf(
            slugs(
                page(
                    person,
                    search(
                        """
                        "experienceMin":0,"experienceMax":1,"mustHaveSkills":["Go", "golang"]
                        """,
                        null)))));
    assertEquals(
        List.of("100006"), slugs(page(person, search("\"mustHaveSkills\":[\"Python\"]", null))));
  }

  @Test
  void optInUsesOnlyCalibratedEstimatesAndEmployerRequirementsTakePriority() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler();
        var s = c.createStatement()) {
      job(c, 100001, "Pune", null, null, SUGGESTION);
      job(c, 100002, "Pune", 2, 2, SUGGESTION);
      job(c, 100003, "Pune", null, null, GO);
      job(
          c,
          100004,
          "Pune",
          null,
          null,
          SUGGESTION.replace("\"evidence_posts\":100", "\"evidence_posts\":123"));
      job(c, 100005, "Pune", 7, null, GO);
      job(c, 100006, "Pune", 8, null, GO);
      job(c, 100007, "Pune", 4, 8, GO);
      job(c, 100008, "Pune", 5, null, GO);
      job(c, 100009, "Pune", 14, 20, GO);
      job(c, 100010, "Pune", 15, null, GO);
      s.executeUpdate(
          "UPDATE jobs.jobs SET fresher_friendly=true WHERE id BETWEEN 100005 AND 100010");
    }
    String two = "\"experienceMin\":2,\"experienceMax\":2";
    String optIn = ",\"useEstimatedExperience\":true";
    String hide = ",\"hideUnknownExperience\":true";
    assertEquals(
        Set.of("100001", "100002", "100003", "100004"),
        Set.copyOf(slugs(page(person, search(two, null)))));
    assertEquals(
        Set.of("100002", "100003", "100004"),
        Set.copyOf(slugs(page(person, search(two + optIn, null)))));
    assertEquals(List.of("100002"), slugs(page(person, search(two + optIn + hide, null))));
    var atSeven =
        page(person, search("\"experienceMin\":7,\"experienceMax\":7" + optIn + hide, null));
    assertTrue(
        card(atSeven, "100001")
            .get("reasons")
            .toString()
            .contains("Naukri24x7 suggested 5–7 years"));
    assertEquals(true, card(atSeven, "100001").get("experienceUnverified"));
    assertFalse(slugs(atSeven).contains("100002"));
    assertFalse(slugs(atSeven).contains("100004"));
    assertEquals(
        Set.of("100001", "100003", "100004"),
        Set.copyOf(
            slugs(
                page(
                    person,
                    search(
                        "\"experienceMin\":0,\"experienceMax\":1,\"fresherFriendly\":true",
                        null)))));
  }

  @Test
  void browseScoresOnlyItsPageUsingCurrentProfileAndSavedDefault() throws Exception {
    var person = user(true);
    save(person, 0, "Go", 15);
    try (var c = crawler()) {
      for (long id = 100001; id <= 100021; id++) job(c, id, "Pune", 1, 1, GO);
      job(c, 100022, "Pune", 7, null, STACK);
      job(c, 100023, "Pune", null, null, SUGGESTION);
    }
    var filters =
        Profiles.JSON
            .readTree(search("\"experienceMin\":0,\"experienceMax\":1", null))
            .path("filters");
    var defaults =
        searchData(200, "PUT", "/default", person, "{\"version\":0,\"filters\":" + filters + "}");
    String browse = "/api/jobs?q=Synthetic+engineer";
    var first = browse(person, browse);
    assertEquals(23, ((Number) first.get("total")).intValue());
    assertEquals(
        LongStream.iterate(100023, id -> id - 1).limit(20).mapToObj(Long::toString).toList(),
        slugs(first));
    for (var job : JobsIntegrationTest.jobs(first)) assertNotNull(job.get("match"));
    String rankedFilters = "{\"filters\":" + defaults.path("filters");
    var ranked = page(person, rankedFilters + "}");
    assertSameScore(first, ranked, "100021");
    assertEquals(62, browseMatch(first, "100021").path("percent").asInt());
    assertNotNull(ranked.get("next"));
    var rankedTail = page(person, rankedFilters + ",\"cursor\":\"" + ranked.get("next") + "\"}");
    assertSameScore(first, rankedTail, "100023");
    assertFalse(slugs(ranked).contains("100022"));
    assertFalse(slugs(rankedTail).contains("100022"));

    var mismatch = browseMatch(first, "100022");
    assertTrue(mismatch.path("percent").asInt() >= 60);
    assertEquals("Possible match", mismatch.path("band").asText());
    assertTrue(mismatch.path("experienceOutsideRange").asBoolean());
    assertFalse(mismatch.path("experienceUnverified").asBoolean());
    assertEquals(
        "Employer asks for 7+ years, outside your search.", mismatch.path("experience").asText());

    var tail = browse(person, browse + "&after=" + first.get("next"));
    assertEquals(List.of("100003", "100002", "100001"), slugs(tail));
    for (var job : JobsIntegrationTest.jobs(tail)) assertNotNull(job.get("match"));
    assertEquals(slugs(first), slugs(browse(person, browse + "&before=" + tail.get("prev"))));
    assertEquals(List.of(), slugs(browse(person, browse + "&type=internship")));
    assertTrue(matchingRead.browseOpenings(new Long[Jobs.PAGE + 1], false).isEmpty());
    assertEquals(
        List.of(100022L),
        matchingRead.browseOpenings(new Long[] {100022L}, false).stream()
            .map(row -> row.opening().id())
            .toList());

    // A working copy for For you does not change the saved default used by Browse.
    assertTrue(
        slugs(page(person, search("\"experienceMin\":7,\"experienceMax\":7", null)))
            .contains("100022"));
    assertEquals(mismatch, browseMatch(browse(person, browse), "100022"));
    save(person, 1, "Python", 7);
    var changed = browse(person, browse);
    assertTrue(browseMatch(changed, "100022").path("experienceOutsideRange").asBoolean());
    assertNotEquals(
        browseMatch(first, "100021").path("percent"),
        browseMatch(changed, "100021").path("percent"));
    assertSameScore(
        changed, page(person, "{\"filters\":" + defaults.path("filters") + "}"), "100021");
  }

  @Test
  void busyBrowseScoringReturnsTheOrdinaryPageBeforeTheOptionalReadFinishes() throws Exception {
    var person = user(true);
    try (var c = crawler()) {
      for (long id = 100001; id <= 100021; id++) job(c, id, "Pune", 1, 1, GO);
    }
    String path = "/api/jobs?q=Synthetic+engineer";
    var plain = browse(person, path);
    assertEquals(Jobs.PAGE, slugs(plain).size());
    assertNotNull(plain.get("next"));
    save(person, 0, "Go");

    // Block only optional saved-default reads. Browse can finish while the transaction stays open.
    try (var lock = Objects.requireNonNull(db.getDataSource()).getConnection();
        var statement = lock.createStatement()) {
      lock.setAutoCommit(false);
      statement.execute("LOCK TABLE app.search_preferences IN ACCESS EXCLUSIVE MODE");
      try {
        long before = System.nanoTime();
        assertEquals(plain, browse(person, path));
        assertTrue(System.nanoTime() - before < Duration.ofMillis(1250).toNanos());
        assertEquals(1, waitingDefaultReads(statement));

        assertEquals(plain, browse(person, path));
        assertEquals(1, waitingDefaultReads(statement));
        var tail = browse(person, path + "&after=" + plain.get("next"));
        assertEquals(List.of("100001"), slugs(tail));
        assertFalse(card(tail, "100001").containsKey("match"));
      } finally {
        lock.rollback();
      }
    }

    // Cancellation may leave JDBC unwinding briefly. A later request can score normally.
    for (int attempt = 0; attempt < 20; attempt++) {
      var recovered = browse(person, path);
      if (card(recovered, "100021").containsKey("match")) {
        assertEquals(slugs(plain), slugs(recovered));
        assertEquals(plain.get("next"), recovered.get("next"));
        return;
      }
      Thread.sleep(Duration.ofMillis(50));
    }
    fail("Browse scoring did not recover after the lock was released");
  }

  private static int waitingDefaultReads(Statement statement) throws Exception {
    try (var rows =
        statement.executeQuery(
            "SELECT count(*) FROM pg_locks WHERE relation='app.search_preferences'::regclass"
                + " AND NOT granted")) {
      rows.next();
      return rows.getInt(1);
    }
  }

  @Test
  void browseScoresFailOpenButSessionAndPublicSurfacesFailClosed() throws Exception {
    var person = user(true);
    try (var c = crawler()) {
      job(c, 100001, "Pune", 1, 1, GO);
    }
    String browse = "/api/jobs?q=Synthetic+engineer";
    var plain = browse(person, browse);
    assertEquals(List.of("100001"), slugs(plain));
    assertFalse(card(plain, "100001").containsKey("match"));
    save(person, 0, "Go");
    assertTrue(card(browse(person, browse), "100001").containsKey("match"));
    try (var c = crawler();
        var s = c.createStatement()) {
      s.execute("REVOKE SELECT ON jobs.published_matching_jobs FROM naukri247_api");
      try {
        assertEquals(plain, browse(person, browse));
        error(post(person, "{}"), 503, "matching_unavailable");
      } finally {
        s.execute("GRANT SELECT ON jobs.published_matching_jobs TO naukri247_api");
      }
    }
    assertEquals(
        Set.of("title", "company"),
        JSONObjectUtils.parse(get(person, "/api/jobs/100001/preview").body()).keySet());
    error(get(null, browse), 401, "signed_out");
    db.update("DELETE FROM app.sessions WHERE user_id=?", person.id);
    error(get(person, browse), 401, "signed_out");
  }

  @Test
  void executiveCompanyReceiptsAgreeInSqlAndScorerWithoutCreatingGlobalBands() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler();
        var s = c.createStatement()) {
      var cohorts = List.of("vp", "avp", "director", "head");
      var titles =
          List.of(
              "VP Engineering",
              "AVP Engineering",
              "Director of Engineering",
              "Head of Engineering");
      for (int i = 0; i < cohorts.size(); i++) {
        job(c, 100001 + i, "Pune", null, null, companyReceipt(cohorts.get(i)));
        job(
            c,
            100005 + i,
            "Pune",
            null,
            null,
            SUGGESTION.replace("\"senior\"", "\"" + cohorts.get(i) + "\""));
        s.executeUpdate(
            "UPDATE jobs.jobs SET title='" + titles.get(i) + "' WHERE id=" + (100001 + i));
      }
      job(c, 100009, "Pune", 1, 1, companyReceipt("vp"));
      job(
          c,
          100010,
          "Pune",
          null,
          null,
          companyReceipt("vp").replace("\"evidence_posts\":5", "\"evidence_posts\":4"));
      job(
          c,
          100011,
          "Pune",
          null,
          null,
          companyReceipt("head").replace("2026-12-02", "2026-02-30"));
      s.executeUpdate(
          """
          UPDATE jobs.jobs SET seniority='director+', details=details ||
            '{"seniority":{"value":"director+","confidence":"high"},"skills_required":{"value":["Go"]}}'
          WHERE id BETWEEN 100001 AND 100011
          """);
    }

    var all =
        Set.of(
            "100001", "100002", "100003", "100004", "100005", "100006", "100007", "100008",
            "100009", "100010", "100011");
    var valid = Set.of("100001", "100002", "100003", "100004");
    var keptAtOne = new HashSet<>(all);
    keptAtOne.removeAll(valid);
    var openings =
        matchingRead
            .browseOpenings(all.stream().map(Long::valueOf).toArray(Long[]::new), false)
            .stream()
            .map(MatchingJobsRead.BrowseOpening::opening)
            .toList();
    assertEquals(all.size(), openings.size());
    var asOf = LocalDate.ofInstant(clock.instant(), ZoneOffset.UTC);
    var profile = searches.matchingProfile(person.id, asOf);
    var signals = Matching.ProfileSignals.fromDocument(profile.document());
    for (var test :
        List.of(
            Map.entry("\"experienceMin\":0,\"experienceMax\":1", all),
            Map.entry(
                "\"experienceMin\":0,\"experienceMax\":1,\"useEstimatedExperience\":true",
                keptAtOne),
            Map.entry(
                "\"experienceMin\":0,\"experienceMax\":1,\"useEstimatedExperience\":true,\"hideUnknownExperience\":true",
                Set.of("100009")),
            Map.entry(
                "\"experienceMin\":6,\"experienceMax\":6,\"useEstimatedExperience\":true,\"hideUnknownExperience\":true",
                valid))) {
      var input = search(test.getKey(), null);
      var ranked = page(person, input);
      var filters = Profiles.JSON.readTree(input).path("filters");
      var query =
          MatchingFilters.parse(
                  filters, profile.document().path("preferences"), profile.years(), asOf, catalog)
              .search();
      var inScorer = new HashSet<String>();
      for (var opening : openings) {
        String id = Long.toString(opening.id());
        var score = scorer.score(signals, query, opening);
        assertEquals(valid.contains(id), score.suggestedExperience() != null, id);
        if (id.equals("100009")) assertTrue(score.experienceVerified());
        boolean matchesExperience =
            scorer.prerequisites(signals, query, opening).stream()
                .noneMatch(
                    check -> check.id().equals("experience") && check.outcome().equals("fail"));
        if (matchesExperience) inScorer.add(id);
        assertTrue(score.reasons().role().contains("Title suggests director+."));
      }
      assertEquals(test.getValue(), inScorer);
      assertEquals(inScorer, Set.copyOf(slugs(ranked)));
    }
    var saved =
        searchData(
            200,
            "PUT",
            "/default",
            person,
            "{\"version\":0,\"filters\":"
                + Profiles.JSON
                    .readTree(
                        search(
                            "\"experienceMin\":6,\"experienceMax\":6,\"useEstimatedExperience\":true",
                            null))
                    .path("filters")
                + "}");
    var ranked = page(person, "{\"filters\":" + saved.path("filters") + "}");
    var browse = browse(person, "/api/jobs?q=Synthetic+Matching+Company");
    for (String id : valid) {
      assertSameScore(browse, ranked, id);
      var evidence = browseMatch(browse, id);
      assertTrue(evidence.path("experienceUnverified").asBoolean());
      assertTrue(evidence.path("experience").asText().startsWith("Naukri24x7 suggested 5–7 years"));
    }
  }

  private static String companyReceipt(String cohort) {
    return SUGGESTION
        .replace("\"senior\"", "\"" + cohort + "\"")
        .replace("employer-median", "company ladder")
        .replace("\"evidence_employers\":39", "\"evidence_employers\":1")
        .replace("\"evidence_posts\":100", "\"evidence_posts\":5");
  }

  private HttpResponse<String> get(User user, String path) throws Exception {
    var request =
        HttpRequest.newBuilder(URI.create("http://127.0.0.1:" + port + path))
            .timeout(Duration.ofSeconds(4));
    if (user != null) request.header("Cookie", "__Host-naukri247_session=" + user.token);
    var response = HTTP.send(request.GET().build(), HttpResponse.BodyHandlers.ofString());
    assertEquals("private, no-store", response.headers().firstValue("Cache-Control").orElseThrow());
    return response;
  }

  private Map<String, Object> browse(User user, String path) throws Exception {
    var result = get(user, path);
    assertEquals(200, result.statusCode(), result.body());
    assertEquals("Cookie", result.headers().firstValue("Vary").orElseThrow());
    return JSONObjectUtils.parse(result.body());
  }

  private static JsonNode browseMatch(Map<String, Object> page, String slug) {
    return Profiles.JSON.valueToTree(card(page, slug).get("match"));
  }

  private static void assertSameScore(
      Map<String, Object> browse, Map<String, Object> ranked, String id) {
    var left = browseMatch(browse, id);
    var right = Profiles.JSON.valueToTree(card(ranked, id));
    assertEquals(right.path("matchPercent"), left.path("percent"), id);
    assertEquals(right.path("band"), left.path("band"), id);
    assertEquals(right.path("cardInformation"), left.path("cardInformation"), id);
    assertEquals(right.path("experienceUnverified"), left.path("experienceUnverified"), id);
    assertEquals(right.path("reasons").path("experience"), left.path("experience"), id);
  }

  @Test
  void appliesRoleWorkModeLocationSalaryAndEducationFiltersBeforeRanking() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler();
        var s = c.createStatement()) {
      for (long id = 100001; id <= 100009; id++)
        job(c, id, id == 100003 ? "Chennai" : "Pune, India", 1, 2, GO);
      s.executeUpdate(
          """
          UPDATE jobs.jobs SET work_mode='hybrid', salary_min=100000, salary_currency='INR',
            salary_period='month', education_level='bachelor''s', min_cgpa=8.1, batch_years='{2026}',
            details=details || '{"work_mode":{"value":"hybrid","source":"api","confidence":"high"},
            "salary_min":{"value":100000,"source":"api","confidence":"high"},
            "education_fields":{"value":["CS"]}}'
          WHERE id BETWEEN 100001 AND 100009
          """);
      s.executeUpdate("UPDATE jobs.jobs SET subdomains='{frontend}' WHERE id=100002");
      s.executeUpdate("UPDATE jobs.jobs SET education_level='phd' WHERE id=100004");
      s.executeUpdate("UPDATE jobs.jobs SET salary_min=1000 WHERE id=100005");
      s.executeUpdate(
          """
          UPDATE jobs.jobs SET work_mode='onsite', details=jsonb_set(details,'{work_mode,value}','"onsite"')
          WHERE id=100006
          """);
      s.executeUpdate("UPDATE jobs.jobs SET batch_years='{2025}' WHERE id=100007");
      s.executeUpdate("UPDATE jobs.jobs SET min_cgpa=9.0 WHERE id=100008");
      s.executeUpdate(
          """
          UPDATE jobs.jobs SET details = jsonb_set(details,'{education_fields,value}','["EE"]')
          WHERE id=100009
          """);
    }
    var result =
        page(
            person,
            search(
                """
                "roles":["backend"],"workModes":["hybrid"],"locations":["Pune"],"remoteIndia":false,
                "minimumSalaryInr":1200000,"hideUnstatedSalary":true,"educationEligibility":true,
                "experienceMin":0,"experienceMax":2
                """,
                null));
    assertEquals(List.of("100001"), slugs(result));
    assertEquals("hybrid", card(result, "100001").get("workMode"));
    assertTrue(card(result, "100001").get("pay").toString().contains("INR/month"));
  }

  @Test
  void isolatesSnapshotsAndKeepsRankingStableWhenJobsArriveAndExpire() throws Exception {
    var alice = user(true);
    var bob = user(true);
    save(alice, 0, "Go");
    save(bob, 0, "Python");
    try (var c = crawler()) {
      for (long id = 100001; id <= 100043; id++)
        job(c, id, "Pune", 1, 2, id <= 100022 ? GO : PYTHON);
    }
    String filters =
        "\"roles\":[\"backend\"],\"locations\":[\"Pune\"],\"experienceMin\":0,\"experienceMax\":2";
    var first = page(alice, search(filters, null));
    assertEquals(
        LongStream.iterate(100022L, id -> id - 1).limit(20).mapToObj(Long::toString).toList(),
        slugs(first));
    assertEquals("Good match", card(first, "100022").get("band"));
    var other = page(bob, search(filters, null));
    assertEquals("100043", slugs(other).getFirst());
    assertEquals("Possible match", card(other, "100043").get("band"));
    assertEquals(false, first.get("newJobsAvailable"));
    String next = (String) first.get("next");
    assertNotNull(next);
    error(post(bob, search(filters, next)), 400, "invalid_cursor");
    error(
        post(alice, search(filters, (next.startsWith("a") ? "b" : "a") + next.substring(1))),
        400,
        "invalid_cursor");
    error(
        post(alice, search(filters + ",\"hideUnknownLocation\":true", next)),
        409,
        "matching_filters_changed");
    error(
        post(alice, search(filters + ",\"useEstimatedExperience\":true", next)),
        409,
        "matching_filters_changed");

    try (var c = crawler();
        var s = c.createStatement()) {
      job(c, 100044, "Pune", 1, 2, GO);
      s.executeUpdate("UPDATE jobs.jobs SET posted_at='2020-01-01' WHERE id=100044");
      s.executeUpdate("UPDATE jobs.jobs SET apply_by='2000-01-01' WHERE id=100002");
      s.executeUpdate("DELETE FROM jobs.jobs WHERE id=100001");
    }
    var second = page(alice, search(filters.replace("[\"Pune\"]", "[\"PUNE\",\"pune\"]"), next));
    assertEquals(false, second.get("newJobsAvailable")); // Old posting discovered today.
    assertEquals(20, slugs(second).size());
    assertEquals("100043", slugs(second).getFirst());
    assertTrue(Collections.disjoint(slugs(first), slugs(second)));
    assertFalse(slugs(second).contains("100044"));
    var third = page(alice, search(filters, (String) second.get("next")));
    assertEquals(List.of("100023"), slugs(third));
    assertNull(third.get("next"));

    save(alice, 1, "Python");
    error(post(alice, search(filters, next)), 409, "matching_profile_changed");
    clock.advance(Duration.ofMinutes(30));
    error(post(bob, search(filters, (String) other.get("next"))), 410, "matching_snapshot_expired");
  }

  @Test
  void keepsUnverifiedHighScoresInThePossibleBandAcrossPages() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler();
        var s = c.createStatement()) {
      job(c, 100001, "Pune", 1, 2, STACK);
      for (long id = 100002; id <= 100023; id++) job(c, id, "Pune", null, null, STACK);
      s.executeUpdate(
          """
          UPDATE jobs.jobs SET title='VP / Senior Principal Engineer', seniority='director+',
            details=jsonb_set(details, '{seniority,value}', '"director+"')
          WHERE id=100002
          """);
    }
    String filters = "\"useEstimatedExperience\":true";
    var first = page(person, search(filters, null));
    assertEquals("100001", slugs(first).getFirst());
    assertEquals("Strong match", card(first, "100001").get("band"));
    assertEquals("Possible match", card(first, "100023").get("band"));
    var second = page(person, search(filters, (String) first.get("next")));
    var mixed = card(second, "100002");
    assertEquals("Possible match", mixed.get("band"));
    assertEquals(card(first, "100023").get("matchPercent"), mixed.get("matchPercent"));
    assertTrue(((Number) mixed.get("matchPercent")).intValue() >= 60);
    assertEquals(true, mixed.get("experienceUnverified"));
    assertTrue(mixed.get("reasons").toString().contains("Experience not stated"));
    assertFalse(mixed.get("reasons").toString().contains("Naukri24x7 suggested"));
  }

  @Test
  void ordersWithinBandsAndBindsEachCursorToItsSort() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler();
        var s = c.createStatement()) {
      for (long id = 100001; id <= 100023; id++) job(c, id, "Pune", 1, 2, STACK);
      job(c, 100024, "Pune", 1, 2, PYTHON);
      s.executeUpdate("UPDATE jobs.jobs SET posted_at='2026-11-05' WHERE id=100001");
      s.executeUpdate(
          "UPDATE jobs.jobs SET posted_at='2026-11-06', locations='{}' WHERE id=100023");
      s.executeUpdate("UPDATE jobs.jobs SET posted_at='2026-11-07' WHERE id=100024");
    }
    String filters = "\"experienceMin\":0,\"experienceMax\":2";
    String bestMatch = filters + ",\"sort\":\"best_match\"";
    String newest = filters + ",\"sort\":\"newest\"";

    var best = page(person, search(filters, null));
    assertEquals(List.of("100001", "100022", "100021"), slugs(best).subList(0, 3));
    String bestCursor = (String) best.get("next");
    assertNotNull(bestCursor);
    error(post(person, search(newest, bestCursor)), 409, "matching_filters_changed");
    var bestTail = page(person, search(bestMatch, bestCursor));
    assertEquals(List.of("100003", "100002", "100023", "100024"), slugs(bestTail));

    var recent = page(person, search(newest, null));
    assertEquals(List.of("100023", "100001", "100022"), slugs(recent).subList(0, 3));
    var lower = card(recent, "100023");
    var higher = card(recent, "100001");
    assertEquals("Strong match", lower.get("band"));
    assertEquals(lower.get("band"), higher.get("band"));
    assertTrue(
        ((Number) lower.get("matchPercent")).intValue()
            < ((Number) higher.get("matchPercent")).intValue());
    String newestCursor = (String) recent.get("next");
    assertNotNull(newestCursor);
    assertNotEquals(bestCursor, newestCursor);
    assertEquals(
        List.of("100004", "100003", "100002", "100024"),
        slugs(page(person, search(newest, newestCursor))));
  }

  @Test
  void publicationReadsDateBasisFromTheVisibilityScan() {
    // Plan just the companion. Hidden-tech picks and creation counts legitimately
    // have their own jobs scans, independent of the job whose dates we publish.
    var plan =
        db.queryForObject(
            "EXPLAIN (VERBOSE, COSTS OFF, FORMAT JSON) " + Publication.RANKING_KEYS, String.class);
    var scans = new ArrayList<String>();
    publicationScans(Profiles.JSON.readTree(plan).get(0).path("Plan"), scans);
    assertEquals(List.of("visibility + dates"), scans);
  }

  private static void publicationScans(JsonNode node, List<String> scans) {
    if (node.has("Relation Name") && "jobs".equals(node.path("Relation Name").asString())) {
      // A bitmap heap scan checks the domain predicate under Recheck Cond.
      boolean visibility =
          Stream.of("Filter", "Recheck Cond", "Index Cond")
              .anyMatch(key -> node.path(key).toString().contains(".domains"));
      boolean dates = node.path("Output").toString().contains(".first_seen_at");
      if (visibility && dates) scans.add("visibility + dates");
      else if (visibility) scans.add("visibility");
      else if (dates) scans.add("dates");
    }
    for (var child : node.path("Plans")) publicationScans(child, scans);
  }

  @Test
  void calendarEvidenceControlsBothReadersAndNotificationWindows() throws Exception {
    var person = user(true);
    try (var c = crawler()) {
      for (int id = 100001; id <= 100014; id++) job(c, id, "Pune", 1, 1, GO);
    }
    // 18:30Z begins December 1 IST. Identical UTC midnight encodings for literal dates
    // must not imply an exact publication time later than consent or discovery.
    crawlerSql(
        """
        UPDATE jobs.jobs SET first_seen_at='2026-11-30 20:00Z',
          posted_at=CASE
            WHEN id=100001 THEN timestamptz '2026-12-01 00:00Z'
            WHEN id=100002 THEN timestamptz '2026-11-30 18:29:59Z'
            WHEN id=100003 THEN timestamptz '2026-11-30 18:30:00Z'
            WHEN id IN (100004,100005) THEN NULL
            WHEN id=100006 THEN timestamptz '2020-01-01 00:00Z'
            WHEN id IN (100007,100008) THEN timestamptz '2026-11-30 21:00Z'
            ELSE timestamptz '2026-11-30 19:00Z' END,
          date_fact=CASE id
            WHEN 100001 THEN '{"kind":"posted","source":"heading","precision":"day","date":"2026-12-01"}'::jsonb
            WHEN 100003 THEN '{"kind":"posted","source":"publishedAt","precision":"instant"}'::jsonb
            WHEN 100004 THEN '{"kind":"posted","source":"datePosted","precision":"month","date":"2026-11"}'::jsonb
            WHEN 100005 THEN '{"kind":"posted","source":"datePosted","precision":"year","date":"2025"}'::jsonb
            WHEN 100007 THEN '{"kind":"posted","source":"publishedAt","precision":"instant"}'::jsonb
            WHEN 100009 THEN '{"kind":"first_seen","source":"legacy.greenhouse.updated_at","precision":"instant"}'::jsonb
            WHEN 100010 THEN '{"kind":"posted","source":"modified","precision":"instant"}'::jsonb
            WHEN 100011 THEN '{"kind":"posted","source":"updated_at","precision":"instant"}'::jsonb
            WHEN 100012 THEN '{"kind":"posted","source":"dateUpdated","precision":"instant"}'::jsonb
            WHEN 100013 THEN '{"kind":"posted","source":"lastEditedAt","precision":"instant"}'::jsonb
            WHEN 100014 THEN '{"kind":"posted","source":"wordpress.modified_gmt","precision":"instant"}'::jsonb
          END
        WHERE id BETWEEN 100001 AND 100014
        """);
    long[] ids = LongStream.rangeClosed(100001, 100014).toArray();
    var priorDay = OffsetDateTime.parse("2026-11-30T18:29:59Z");
    var sameDay = priorDay.plusSeconds(1);
    var copies = new LinkedHashMap<String, Integer>();
    try {
      for (String mode : List.of("off", "on")) {
        matchingRead.configureReady(mode);
        var rows = matchingRead.page(ids, 0, new MatchingJobsRead.Where(), false);
        assertEquals(ids.length, rows.size());
        var days =
            List.of("2026-12-01", "2026-11-30", "2026-12-01", "2026-11", "2025", "2020-01-01");
        for (int i = 0; i < rows.size(); i++) {
          var row = rows.get(i);
          var fact = (Publication) row.card().get("publication");
          assertEquals(i < days.size() ? days.get(i) : "2026-12-01", fact.value());
          assertFalse(fact.approximate());
          if (i >= days.size()) assertEquals("first_seen", fact.kind());
          if (i == 3 || i == 4 || i >= days.size()) {
            assertNull(row.opening().postedAt());
            assertNull(row.card().get("postedAt"));
          }
        }
        for (int daysBack : List.of(1, 3, 7, 30)) {
          var query =
              Matching.SearchQuery.builder()
                  .asOf(LocalDate.of(2026, 12, 1))
                  .postedWithinDays(daysBack)
                  .build();
          var where = matchingRead.filters(person.id, query, Matching.ProfileSignals.empty());
          where.and("id BETWEEN 100001 AND 100014");
          var selected = new ArrayList<Long>();
          matchingRead.candidates(where, 14, false, (job, text) -> selected.add(job.id()));
          assertEquals(List.of(100001L, 100003L, 100002L), selected);
        }
        assertEquals(
            List.of(100001L, 100003L),
            matchingRead
                .alertCandidates(new MatchingJobsRead.Where(), priorDay, 100000, 100014, 14, false)
                .stream()
                .map(row -> row.opening().id())
                .toList());
        assertTrue(
            matchingRead
                .alertCandidates(new MatchingJobsRead.Where(), sameDay, 100000, 100014, 14, false)
                .isEmpty());
        var all = new MatchingJobsRead.Where();
        all.and("id BETWEEN 100001 AND 100014");
        assertFalse(matchingRead.newJobs(all, new MatchingJobsRead.Watermark(sameDay, 100000)));
        assertTrue(matchingRead.newJobs(all, new MatchingJobsRead.Watermark(priorDay, 100000)));
        assertFalse(matchingRead.newJobs(all, new MatchingJobsRead.Watermark(priorDay, 100014)));

        // Compare every opening with the keyed reader, including edits and partial periods.
        var ranked = new ArrayList<Long>();
        String sql;
        try (var gate = SqlGate.counter("JOIN publication_keys")) {
          var batch =
              matchingRead.candidates(
                  all,
                  ids.length,
                  false,
                  (job, text) -> {
                    ranked.add(job.id());
                    assertEquals(rows.get(Math.toIntExact(job.id() - 100001)).opening(), job);
                  });
          assertFalse(batch.narrowed());
          assertEquals(1, gate.seen());
          sql = gate.statement();
        }
        assertEquals(
            List.of(
                100001L, 100003L, 100002L, 100006L, 100014L, 100013L, 100012L, 100011L, 100010L,
                100009L, 100008L, 100007L, 100004L, 100005L),
            ranked);
        copies.put(mode, validationCopies(sql, ids.length + 1));
      }
      assertEquals(Map.of("off", 1, "on", 1), copies, "date checks per candidate projection");
    } finally {
      matchingRead.configureReady("off");
    }
  }

  // PostgreSQL 18 can inline accepted into both keys and each calendar component.
  // Count its distinctive edit predicate in a single output list, not again at parent nodes.
  private int validationCopies(String sql, int limit) {
    return accounts.tx.execute(
        status -> {
          db.execute("SET LOCAL enable_nestloop = off");
          db.execute("SET LOCAL enable_mergejoin = off");
          return db
              .queryForList("EXPLAIN (VERBOSE, COSTS OFF) " + sql, String.class, limit)
              .stream()
              .filter(line -> line.stripLeading().startsWith("Output:"))
              .mapToInt(
                  line ->
                      org.springframework.util.StringUtils.countOccurrencesOf(
                          line, Publication.EDIT_SOURCE))
              .max()
              .orElseThrow();
        });
  }

  @Test
  void publicationBeforeCapsWindowsAndAlertsOnBothProjections() throws Exception {
    var user = user(true);
    save(user, 0, "Go");
    try (var c = crawler()) {
      for (int id = 100001; id <= 100012; id++) job(c, id, "Pune", 1, 1, GO);
    }
    crawlerSql(
        """
        UPDATE jobs.jobs SET first_seen_at='2026-12-20 19:00Z',
          posted_at=CASE WHEN id <= 100004 THEN timestamptz '2026-12-20 00:00Z'
                       - (ARRAY[1,3,7,30])[id::int-100000] * interval '1 day'
                     WHEN id >= 100008 THEN timestamptz '2026-12-20 18:45Z' END,
          date_fact=CASE WHEN id>=100008 THEN
            '{"kind":"posted","creation":true,"source":"lever.createdAt","precision":"instant"}'::jsonb
          WHEN id=100006 THEN
            '{"kind":"posted","source":"relative","precision":"month","date":"2026-12","approximate":true}'::jsonb
          WHEN id=100007 THEN
            '{"kind":"online_since","source":"bound","precision":"year","date":"2025","approximate":true}'::jsonb END
        WHERE id BETWEEN 100001 AND 100012
        """);
    var mark = new MatchingJobsRead.Watermark(OffsetDateTime.parse("2026-12-20T00:00:00Z"), 100000);
    try {
      for (String ready : List.of("off", "on")) {
        matchingRead.configureReady(ready);
        int count = 0;
        for (int days : List.of(1, 3, 7, 30)) {
          var search =
              Matching.SearchQuery.builder()
                  .asOf(LocalDate.of(2026, 12, 20))
                  .postedWithinDays(days)
                  .build();
          var filters = matchingRead.filters(user.id, search, Matching.ProfileSignals.empty());
          filters.and("id BETWEEN 100001 AND 100012");
          var ids = new ArrayList<Long>();
          matchingRead.candidates(
              filters,
              12,
              false,
              (job, text) -> {
                assertNotNull(job.postedAt());
                ids.add(job.id());
              });
          assertEquals(LongStream.rangeClosed(100001, 100000 + ++count).boxed().toList(), ids);
        }
        var all = new MatchingJobsRead.Where();
        all.and("id BETWEEN 100001 AND 100012");
        var ids = new ArrayList<Long>();
        assertTrue(
            matchingRead.candidates(all, 4, false, (job, text) -> ids.add(job.id())).narrowed());
        assertEquals(List.of(100001L, 100002L, 100003L, 100004L), ids);
        assertFalse(matchingRead.newJobs(all, mark));
        assertTrue(
            matchingRead.alertCandidates(all, mark.time(), 100000, 100012, 12, false).isEmpty());
      }
      crawlerSql(
          """
          UPDATE jobs.jobs SET posted_at='2026-12-21 00:00Z',
            date_fact='{"kind":"posted","source":"heading","precision":"day","date":"2026-12-21"}'
          WHERE id=100008
          """);
      var changed = new MatchingJobsRead.Where();
      changed.and("id=100008");
      assertTrue(matchingRead.newJobs(changed, mark));
      assertFalse(
          matchingRead.newJobs(changed, new MatchingJobsRead.Watermark(mark.time(), 100012)));
      assertTrue(
          matchingRead.alertCandidates(changed, mark.time(), 100012, 100012, 1, false).isEmpty());
    } finally {
      matchingRead.configureReady("off");
    }
  }

  @Test
  void ordinaryRankingReadsTheVisibleInputOnce() throws Exception {
    try (var c = crawler()) {
      job(c, 100001, "Pune", 1, 1, GO);
    }
    try (var reads = SqlGate.counter("FROM jobs.published_matching_jobs")) {
      var batch =
          matchingRead.candidates(new MatchingJobsRead.Where(), 1, false, (job, text) -> {});
      assertEquals(100001, batch.seenThrough().highestId());
      assertEquals(1, reads.seen(), "separate highest-ID scan");
      assertEquals(
          1,
          org.springframework.util.StringUtils.countOccurrencesOf(
              reads.statement(), "jobs.published_matching_jobs"));
    }
  }

  @Test
  void missingCompanionCannotLowerTheVisibleMaximum() throws Exception {
    try (var c = crawler()) {
      job(c, 100001, "Pune", 1, 1, GO);
    }
    var where = new MatchingJobsRead.Where();
    where.and("id=100001");
    String sql;
    try (var gate = SqlGate.counter(CandidateTransferProbe.SCAN)) {
      checkWatermark(where, 1, 100001, false, 100001L);
      sql = gate.statement();
    }
    // The installed views agree. Omit just the high key from a replay under the API role.
    String missing =
        sql.replace(Publication.RANKING_KEYS, Publication.RANKING_KEYS + " WHERE id<>100001");
    assertNotEquals(sql, missing);
    var row = db.queryForMap(missing, 2);
    assertEquals(100001L, row.get("id"));
    assertTrue(row.containsKey("highest_id"));
    assertNull(row.get("highest_id"));
  }

  @Test
  void closingDayIsInclusiveInIndia() throws Exception {
    try (var c = crawler()) {
      job(c, 100001, "Pune", 1, 1, GO);
    }
    crawlerSql(
        "UPDATE jobs.jobs SET apply_by=(now() AT TIME ZONE 'Asia/Kolkata')::date WHERE id=100001");
    String ready = "SELECT id FROM jobs.published_ready_matching_jobs WHERE id=100001";
    String sql = "SELECT id FROM jobs.published_matching_jobs WHERE id=100001";
    assertEquals(List.of(100001L), db.queryForList(sql, Long.class));
    assertEquals(List.of(100001L), db.queryForList(ready, Long.class));
    crawlerSql("UPDATE jobs.jobs SET apply_by=apply_by-1 WHERE id=100001");
    assertTrue(db.queryForList(sql, Long.class).isEmpty());
    assertTrue(db.queryForList(ready, Long.class).isEmpty());
    crawlerSql("UPDATE jobs.jobs SET apply_by=apply_by+2 WHERE id=100001");
    assertEquals(List.of(100001L), db.queryForList(sql, Long.class));
    assertEquals(List.of(100001L), db.queryForList(ready, Long.class));
    // A subsequent correction can move the extended deadline earlier again.
    crawlerSql("UPDATE jobs.jobs SET apply_by=apply_by-2 WHERE id=100001");
    assertTrue(db.queryForList(sql, Long.class).isEmpty());
    assertTrue(db.queryForList(ready, Long.class).isEmpty());
    crawlerSql("UPDATE jobs.jobs SET apply_by=NULL WHERE id=100001");
    assertEquals(List.of(100001L), db.queryForList(sql, Long.class));
    assertEquals(List.of(100001L), db.queryForList(ready, Long.class));
  }

  @Test
  void extendingOneDeadlineLeavesOtherJobsClosed() throws Exception {
    try (var c = crawler()) {
      job(c, 100001, "Pune", 1, 1, GO);
      job(c, 100002, "Pune", 1, 1, GO);
    }
    crawlerSql("UPDATE jobs.jobs SET apply_by=DATE '2000-01-01' WHERE id IN (100001,100002)");
    crawlerSql(
        """
        UPDATE jobs.jobs SET apply_by=(now() AT TIME ZONE 'Asia/Kolkata')::date+1
        WHERE id=100002
        """);
    for (String view : List.of("published_matching_jobs", "published_ready_matching_jobs")) {
      String sql = "SELECT id FROM jobs." + view + " WHERE id IN (100001,100002)";
      assertEquals(List.of(100002L), db.queryForList(sql, Long.class));
    }
  }

  @Test
  void watermarkPrecedesFiltersTrackerLookaheadAndCap() throws Exception {
    var person = user(true);
    try (var c = crawler()) {
      for (int id = 100001; id <= 100005; id++) job(c, id, "Pune", 1, 1, GO);
    }
    crawlerSql(
        """
        UPDATE jobs.jobs SET posted_at=now()-(id-100000)*interval '1 day', first_seen_at=now(),
          apply_by=CASE WHEN id=100005 THEN date '2000-01-01' END
        WHERE id BETWEEN 100001 AND 100005
        """);
    db.update("INSERT INTO app.job_actions VALUES (?,100004,'hidden')", person.id);
    try {
      for (String mode : List.of("off", "on")) {
        matchingRead.configureReady(mode);
        var where = new MatchingJobsRead.Where();
        where.and("id >= 100001");
        checkWatermark(where, 1, 100004, true, 100001L);
        where.and(Tracker.visibleJob("id"), person.id);
        checkWatermark(where, 3, 100004, false, 100001L, 100002L, 100003L);
        where.and("id < ?", 100002);
        checkWatermark(where, 1, 100004, false, 100001L);
        where.and("id > ?", 100002);
        checkWatermark(where, 1, 100004, false);
      }
    } finally {
      matchingRead.configureReady("off");
      db.update("DELETE FROM app.job_actions WHERE user_id=?", person.id);
    }
  }

  private void checkWatermark(
      MatchingJobsRead.Where where, int cap, long highest, boolean narrowed, Long... expected) {
    var ids = new ArrayList<Long>();
    var batch = matchingRead.candidates(where, cap, false, (job, text) -> ids.add(job.id()));
    assertEquals(List.of(expected), ids);
    assertEquals(narrowed, batch.narrowed());
    assertEquals(highest, batch.seenThrough().highestId());
    assertNotNull(batch.seenThrough().time());
  }

  @Test
  void emptyVisibleCatalogueHasZeroWatermarkAndNoCallback() throws Exception {
    try {
      crawlerSql(
          """
          INSERT INTO jobs.publication_holds(job_id,reason,batch_id)
          SELECT id,'empty test','empty-watermark' FROM jobs.published_matching_jobs
          """);
      checkWatermark(new MatchingJobsRead.Where(), 1, 0, false);
    } finally {
      crawlerSql("DELETE FROM jobs.publication_holds WHERE batch_id='empty-watermark'");
    }
  }

  @Test
  void arrivalAfterSnapshotIsNewEvenWhenRankingWasEmpty() throws Exception {
    try (var c = crawler()) {
      job(c, 100001, "Pune", 1, 1, GO);
    }
    var where = new MatchingJobsRead.Where();
    where.and("id > 100001");
    var before = db.queryForObject("SELECT statement_timestamp()", OffsetDateTime.class);
    try (var workers = Executors.newSingleThreadExecutor();
        var gate = SqlGate.before("SET LOCAL enable_nestloop", 1)) {
      var work =
          workers.submit(() -> matchingRead.candidates(where, 1, false, (job, text) -> fail()));
      gate.await(work);
      var cut = db.queryForObject("SELECT statement_timestamp()", OffsetDateTime.class);
      try (var c = crawler()) {
        job(c, 100002, "Pune", 1, 1, GO);
      }
      crawlerSql("UPDATE jobs.jobs SET first_seen_at=now(),posted_at=now() WHERE id=100002");
      gate.open();
      var batch = work.get();
      var mark = batch.seenThrough();
      assertFalse(batch.narrowed());
      assertEquals(100001, mark.highestId());
      assertFalse(mark.time().isBefore(before));
      assertFalse(mark.time().isAfter(cut));
      assertTrue(matchingRead.newJobs(where, mark));
      assertFalse(matchingRead.newJobs(where, new MatchingJobsRead.Watermark(mark.time(), 100002)));
      crawlerSql("UPDATE jobs.jobs SET posted_at=now()-interval '1 day' WHERE id=100002");
      assertFalse(matchingRead.newJobs(where, mark));
    }
  }

  @Test
  void ordinaryConfirmationParity() throws Exception {
    try (var c = crawler();
        var s = c.createStatement()) {
      c.setAutoCommit(false);
      try {
        s.executeUpdate("DELETE FROM jobs.last_checked_backfill");
        job(c, 100001, "Pune", 0, 1, STACK);
        s.executeUpdate(SYNTHETIC_JOBS.formatted(100015));
        JobSeed.confirmFixtures(c, 100002, 100015);
        ConfirmationProbe.checkFixtures(s);
        ConfirmationProbe.checkUnprovenWorkdayLink(s);
      } finally {
        c.rollback();
      }
    }
  }

  @Test
  void broadConfirmationExcludesStaleSourcesBeforeCounting() throws Exception {
    try (var c = crawler();
        var s = c.createStatement()) {
      c.setAutoCommit(false);
      try {
        s.executeUpdate("DELETE FROM jobs.last_checked_backfill");
        job(c, 100001, "Pune", 0, 1, STACK);
        job(c, 100002, "Mumbai", 0, 1, STACK);
        assertEquals(
            1,
            s.executeUpdate(
                "UPDATE jobs.job_sources SET last_seen_at=now()-interval '10 days'"
                    + " WHERE job_id=100002"));
        for (boolean present : List.of(false, true)) {
          if (present) s.executeUpdate("INSERT INTO jobs.last_checked_backfill DEFAULT VALUES");
          checkBroadVisibility(s, present);
          var failure = new IllegalStateException("interrupted measurement");
          var thrown =
              assertThrows(
                  IllegalStateException.class,
                  () -> {
                    try (var confirmation = new BroadConfirmation(s)) {
                      confirmation.enable();
                      checkBroadVisibility(s, true);
                      throw failure;
                    }
                  });
          assertSame(failure, thrown);
          assertEquals(0, thrown.getSuppressed().length);
          assertEquals(present, hasBackfill(s));
          checkBroadVisibility(s, present);
        }
      } finally {
        c.rollback();
      }
    }
  }

  private static void checkBroadVisibility(Statement s, boolean confirmed) throws Exception {
    for (String view :
        List.of(
            "published_jobs",
            "published_job_dates",
            "published_matching_jobs",
            "published_ready_matching_jobs")) {
      try (var rows =
          s.executeQuery(
              "SELECT id FROM jobs." + view + " WHERE id IN (100001,100002) ORDER BY id")) {
        var ids = new ArrayList<Long>();
        while (rows.next()) ids.add(rows.getLong(1));
        assertEquals(confirmed ? List.of(100001L) : List.of(100001L, 100002L), ids, view);
      }
    }
    // The marker trigger must reproject an already present job, including its IST deadline.
    try (var row =
        s.executeQuery(
            """
            SELECT r.seen_until, (s.last_seen_at AT TIME ZONE 'Asia/Kolkata')::date + 7
            FROM jobs.ready_matching r JOIN jobs.job_sources s ON s.job_id=r.id
            WHERE r.id=100001
            """)) {
      assertTrue(row.next());
      assertEquals(confirmed ? row.getDate(2) : null, row.getDate(1));
    }
  }

  private static boolean hasBackfill(Statement s) throws Exception {
    try (var row = s.executeQuery("SELECT EXISTS (SELECT FROM jobs.last_checked_backfill)")) {
      assertTrue(row.next());
      return row.getBoolean(1);
    }
  }

  // Register cleanup before the first write. Even a no-op INSERT would fire the statement
  // trigger and rebuild ready_matching, so leave a pre-existing singleton untouched.
  private record BroadConfirmation(Statement s, boolean present) implements AutoCloseable {
    BroadConfirmation(Statement s) throws Exception {
      this(s, hasBackfill(s));
    }

    void enable() throws Exception {
      if (!present)
        assertEquals(1, s.executeUpdate("INSERT INTO jobs.last_checked_backfill DEFAULT VALUES"));
      requireBroadConfirmation(s);
    }

    @Override
    public void close() throws Exception {
      if (!present) assertEquals(1, s.executeUpdate("DELETE FROM jobs.last_checked_backfill"));
      assertEquals(present, hasBackfill(s));
    }
  }

  private static void requireBroadConfirmation(Statement s) throws Exception {
    try (var row =
        s.executeQuery(
            "SELECT (SELECT count(*) FROM jobs.last_checked_backfill), complete"
                + " FROM jobs.published_matching_status")) {
      assertTrue(row.next());
      assertEquals(1, row.getInt(1), "broad search requires last_checked_backfill before count");
      assertTrue(row.getBoolean(2), "ready projection incomplete");
    }
  }

  @Test
  void delayedCandidateQueryMissesTheNormalPageBudget() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    String request = search("\"locations\":[]", null);
    var timing = new SearchTiming(1, 1);
    long start = System.nanoTime();
    page(person, request);
    long control = millisSince(start);
    timing.check("control", control, control, 800, false);
    clock.advance(Duration.ofSeconds(61));
    try (var threads = Executors.newVirtualThreadPerTaskExecutor();
        var gate = SqlGate.before(CandidateTransferProbe.SCAN, 1)) {
      long began = System.nanoTime();
      var work = threads.submit(() -> page(person, request));
      gate.await(work);
      Thread.sleep(810);
      gate.open();
      work.get();
      long delayed = millisSince(began);
      var failure =
          assertThrows(
              AssertionError.class, () -> timing.check("delayed", delayed, delayed, 800, false));
      assertTrue(failure.getMessage().contains("limit_ms=<800.0"));
    }
  }

  // RoomBenchmark's distribution and search, sharing the suite's published seed rows.
  // Fill to the exact count without deleting other fixtures or adding a company filter.
  @Test
  void broadReadyPublicationBudget() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler();
        var s = c.createStatement();
        var confirmation = new BroadConfirmation(s)) {
      confirmation.enable();
      int existing =
          db.queryForObject("SELECT count(*) FROM jobs.published_matching_jobs", Integer.class);
      assertEquals(
          existing,
          db.queryForObject(
              "SELECT count(id) FROM jobs.published_ready_matching_jobs", Integer.class));
      int last = 100_000 - existing;
      try {
        job(c, 100001, "Pune", 0, 1, STACK);
        // The later mixed-board pass changes confirmation sources only. Give
        // each posting independent evidence before measuring either layout.
        assertEquals(
            1,
            s.executeUpdate(
                """
                UPDATE jobs.jobs SET date_fact=jsonb_build_object(
                  'kind','posted','source','jsonld.datePosted','precision','instant',
                  'date',(posted_at AT TIME ZONE 'Asia/Kolkata')::date)
                WHERE id=100001
                """));
        s.executeUpdate(
            """
            INSERT INTO jobs.jobs(id,company_id,title,locations,country_codes,work_mode,job_type,
              posted_at,first_seen_at,date_fact,description_hash,content_hash,domains,subdomains,seniority,
              experience_min,experience_max,details)
            OVERRIDING SYSTEM VALUE
            SELECT 100000+g,company_id,'Synthetic engineer '||g,
              CASE WHEN g%%99=0 THEN ARRAY['Pune'] ELSE ARRAY['Mumbai'] END,
              country_codes,mode,job_type,now()-g%%180 * interval '1 day',
              now(),jsonb_build_object('kind','posted','source','jsonld.datePosted','precision','instant',
                'date',((now()-g%%180 * interval '1 day') AT TIME ZONE 'Asia/Kolkata')::date),
              description_hash,content_hash,
              CASE WHEN g%%101=0 THEN ARRAY['hardware_electronics'] ELSE domains END,
              '{backend}','senior',(g%%50)::smallint,(g%%50+4)::smallint,
              '{"skills_required":{"value":["golang","Java","React"]},"skills_preferred":{"value":["Docker","Python"]},"seniority":{"value":"senior","confidence":"high"}}'::jsonb ||
              jsonb_build_object('work_mode',jsonb_build_object('value',mode,'source','api','confidence','high'))
            FROM jobs.jobs CROSS JOIN generate_series(2,%d) g
            CROSS JOIN LATERAL (SELECT CASE WHEN g%%100=0 THEN 'remote' ELSE 'hybrid' END AS mode) m
            WHERE id=100001
            """
                .formatted(last));
        JobSeed.confirmFixtures(c, 100002, 100000 + last);
        JobSeed.analyzePublishedJobs(c);
        s.execute("ANALYZE jobs.ready_matching");
        db.execute("ANALYZE app.job_actions");
        matchingRead.configureReady("on");
        requireBroadConfirmation(s);
        measureBroadReady(person.id, confirmation, existing);
        measureSameOpenings(person.id, s);
        measureCareersPages(s);
      } finally {
        matchingRead.configureReady("off");
        s.executeUpdate("DELETE FROM jobs.jobs WHERE id BETWEEN 100001 AND 200000");
        s.execute("VACUUM jobs.jobs, jobs.job_sources, jobs.ready_matching");
        JobSeed.analyzePublishedJobs(c);
        s.execute("ANALYZE jobs.ready_matching");
      }
    }
  }

  // Run last so the original broad, mixed-board and transfer controls stay independent.
  private void measureCareersPages(Statement s) throws Exception {
    s.execute(
        """
        INSERT INTO jobs.boards(company_id,platform,token)
        SELECT company_id,'careerpage','https://example.test/jobs' FROM jobs.jobs WHERE id=100001;
        UPDATE jobs.jobs SET apply_url='https://example.test/jobs' WHERE id BETWEEN 100001 AND 100011;
        UPDATE jobs.job_sources SET board_id=(SELECT id FROM jobs.boards
          WHERE platform='careerpage' AND token='https://example.test/jobs'),
          apply_url='https://example.test/jobs',apply_url_norm=''
        WHERE job_id BETWEEN 100001 AND 100011
        """);
    for (int size : List.of(1, 11)) {
      var rows = new ArrayList<Map<String, Object>>();
      for (int i = 1; i <= size; i++) {
        var row = new HashMap<String, Object>();
        row.put("id", Integer.toString(100000 + i));
        row.put("applyUrl", "https://example.test/jobs");
        rows.add(row);
      }
      var times = new ArrayList<Long>();
      for (int i = 0; i < 35; i++) {
        long start = System.nanoTime();
        jobs.markCareersPages(rows);
        if (i >= 5) times.add(System.nanoTime() - start);
        for (var row : rows) assertEquals(true, row.remove("careersPage"));
      }
      Collections.sort(times);
      long median = times.get(times.size() / 2);
      System.out.println("careers page 100000 jobs, links=" + size + ", median ns=" + median);
      assertTrue(median <= 2_000_000, times.toString());
    }
  }

  private void measureSameOpenings(long user, Statement s) throws Exception {
    // 600 triples, 200 pairs, one 500-member group. Distinct, gzip-stored bodies
    // for everything else, including the control job. Build outside the timers.
    s.execute("CREATE TABLE jobs.opening_bodies (id bigint PRIMARY KEY, body bytea, hash bytea)");
    try (var insert =
        s.getConnection().prepareStatement("INSERT INTO jobs.opening_bodies VALUES (?,?,?)")) {
      for (int n = 0; n < 100000; n++) {
        int key = n < 500 ? 0 : n < 2300 ? 1 + (n - 500) / 3 : n < 2700 ? 601 + (n - 2300) / 2 : n;
        StringBuilder text = new StringBuilder("Engineering role " + key);
        var random = new Random(key);
        for (int line = 0; line < 36; line++) {
          text.append("\nBuild and maintain reliable services with the Pune team. Review designs,")
              .append(" test releases and document changes for component ")
              .append(random.nextInt(100000));
        }
        insert.setLong(1, 100001 + n);
        insert.setBytes(2, JobSeed.gzip(text.toString()));
        insert.setBytes(3, JobSeed.sha(text.toString()));
        insert.addBatch();
        if (n % 1000 == 999) insert.executeBatch();
      }
    }
    s.executeUpdate(
        """
        UPDATE jobs.jobs j SET description=b.body,description_hash=b.hash,
          title=CASE WHEN j.id<=102700 THEN 'Repeated apprentice' ELSE title END,
          locations=CASE WHEN j.id<=102700 THEN ARRAY['Pune'] ELSE locations END
        FROM jobs.opening_bodies b WHERE b.id=j.id
        """);
    s.execute("DROP TABLE jobs.opening_bodies");
    JobSeed.analyzePublishedJobs(s.getConnection());
    s.execute("ANALYZE jobs.ready_matching");
    var filters =
        Profiles.JSON.readTree(
            """
            {"experienceMin":null,"experienceMax":null,"locations":[],"roles":[],"jobTypes":[],
             "workModes":[],"remoteIndia":false,"showMore":true}
            """);
    var all = Jobs.query(null, null, null, null, null, null, null, null, null);
    long preparation = System.nanoTime();
    s.execute("SELECT jobs.prepare_browse()");
    System.out.println("prepare 100k ms=" + (System.nanoTime() - preparation) / 1e6);
    assertEquals(
        100_000,
        db.queryForObject("SELECT count(id) FROM jobs.published_browse_order", Integer.class));
    s.executeUpdate(
        "UPDATE jobs.jobs SET first_seen_at=first_seen_at+interval '1 second'"
            + " WHERE id BETWEEN 100001 AND 102000");
    assertEquals(
        100_000,
        db.queryForObject("SELECT count(id) FROM jobs.published_browse_order", Integer.class));
    accounts.openings.clear();
    matchingRead.configureReady("on");
    for (var query :
        List.of(
            all,
            Jobs.query("synthetic engineer", null, null, null, null, null, null, null, null),
            Jobs.query("repeated apprentice", null, null, null, null, null, null, null, null),
            Jobs.query(null, "software_it", "1", "4", "0", null, List.of("full-time"), null, null),
            Jobs.query(null, null, "1", "4", "0", null, null, null, null),
            Jobs.query("missing term", null, null, null, null, null, null, null, null))) {
      long start = System.nanoTime();
      var result = jobs.list(user, query);
      double elapsed = (System.nanoTime() - start) / 1e6;
      System.out.println("fast-list " + query + " total=" + result.total() + " ms=" + elapsed);
      if (query == all) assertEquals(98_101, result.total());
      budgets.add(() -> assertTrue(elapsed < 800, query + " ms=" + elapsed));
    }
    // Leave the 200 pairs in the full benchmark below. Time just the triples and large family.
    String ordered = OpeningIndex.ORDERED;
    assertTrue(ordered.contains("d AS MATERIALIZED (" + Publication.OPENING_KEYS + ")"));
    assertTrue(ordered.contains("FROM m JOIN d ON d.id=m.member_id"));
    assertFalse(ordered.contains("LATERAL"));
    String subset = ordered.replace("u(member_id)", "u(member_id) WHERE member_id<=102300");
    long began = System.nanoTime();
    var ids = db.query(subset, (rs, row) -> rs.getLong(2));
    double millis = (System.nanoTime() - began) / 1e6;
    System.out.println("ordered 2300 members ms=" + millis);
    assertEquals(2300, ids.size());
    assertEquals(2300, new HashSet<>(ids).size());
    budgets.add(() -> assertTrue(millis < 4000, "ordered ms=" + millis));
    var timing = SearchTiming.measure(db, "same-openings");
    for (String mode : List.of("single", "group", "browse", "on", "off")) {
      matchingRead.configureReady(mode.equals("on") ? "on" : "off");
      clock.advance(Duration.ofMinutes(6));
      var times = new ArrayList<Double>();
      String view = mode.equals("browse") ? "published_browse_openings" : "published_openings";
      try (var reads = SqlGate.counter("FROM jobs." + view)) {
        for (int i = 0; i < 5; i++) {
          long start = System.nanoTime();
          switch (mode) {
            case "single" -> assertFalse(jobs.job(user, "103000").containsKey("openings"));
            case "group" -> assertEquals(500, jobs.job(user, "100002").get("openingCount"));
            case "browse" -> {
              var page = jobs.list(user, all);
              assertEquals(98_101, page.total());
              assertEquals(100_000, page.openingTotal());
              assertEquals(Jobs.PAGE, page.rows().size());
            }
            default -> {
              var page = matchingJobs.search(user, filters, null);
              assertEquals(98_101, page.snapshotCount());
              assertEquals(100_000, page.openingTotal());
              assertEquals(Jobs.PAGE, page.jobs().size());
            }
          }
          times.add((System.nanoTime() - start) / 1e6);
          assertEquals(mode.equals("browse") ? i + 1 : 1, reads.seen());
        }
      }
      var sorted = times.stream().skip(1).sorted().toList();
      double median = (sorted.get(1) + sorted.get(2)) / 2.0;
      String name = "same-openings-" + mode;
      System.out.println(name + " refresh_ms=" + times.getFirst() + " warm_median_ms=" + median);
      if (mode.equals("single") || mode.equals("group")) continue;
      if (mode.equals("browse"))
        budgets.add(() -> assertTrue(Collections.max(times) < 1500, times::toString));
      int limit = mode.equals("on") ? 2000 : mode.equals("off") ? 3600 : 3000;
      budgets.add(() -> timing.check(name, times, median, limit, mode.equals("on")));
    }
  }

  private void measureBroadReady(long user, BroadConfirmation confirmation, int existing)
      throws Exception {
    var filters =
        Profiles.JSON.readTree(
            """
            {"experienceMin":null,"experienceMax":null,"locations":[],"roles":[],"jobTypes":[],
             "workModes":[],"remoteIndia":false,"showMore":true}
            """);
    var timing = SearchTiming.measure(db, "ready100k");
    var report = java.nio.file.Path.of("target/surefire-reports/publication-room.txt");
    var result = new StringBuilder();
    result.append(
        db.queryForMap(
            "SELECT version(),current_setting('jit') AS jit,"
                + "current_setting('work_mem') AS work_mem"));
    var times = new ArrayList<Long>();
    MatchingJobs.Page first = null;
    String sql;
    var memory =
        (com.sun.management.ThreadMXBean) java.lang.management.ManagementFactory.getThreadMXBean();
    long allocated = memory.getCurrentThreadAllocatedBytes();
    try (var gate =
        SqlGate.counter("FROM jobs.published_ready_matching_jobs JOIN publication_keys")) {
      for (int i = 0; i < 4; i++) {
        clock.advance(Duration.ofSeconds(61));
        long start = System.nanoTime();
        var page = matchingJobs.search(user, filters, null);
        times.add(millisSince(start));
        assertEquals(i + 1, gate.seen());
        assertEquals(100_000, page.snapshotCount());
        assertFalse(page.narrowed());
        assertNotNull(page.next());
        assertEquals(Jobs.PAGE, page.jobs().size());
        if (first == null) first = page;
        assertEquals(first.jobs(), page.jobs());
      }
      sql = gate.statement();
    }
    var sorted = times.stream().sorted().toList();
    double median = (sorted.get(1) + sorted.get(2)) / 2.0;
    budgets.add(() -> timing.check("ready100k", times, median, 2000, true));
    budgets.add(() -> timing.check("ready100k MA-9", times, median, 3000, false));
    result.append("\nready_ms=").append(times).append(" median_ms=").append(median);
    result
        .append("\ncalling_thread_allocated_bytes_for_four=")
        .append(memory.getCurrentThreadAllocatedBytes() - allocated);
    java.nio.file.Files.writeString(report, result);
    var next = matchingJobs.search(user, filters, first.next());
    assertEquals(100_000, next.snapshotCount());
    assertNotNull(next.next());
    assertEquals(Jobs.PAGE, next.jobs().size());
    var slugs =
        Stream.concat(first.jobs().stream(), next.jobs().stream())
            .map(card -> card.get("slug"))
            .toList();
    assertEquals(2 * Jobs.PAGE, new HashSet<>(slugs).size());
    result.append("\nfirst_two_pages=").append(slugs);
    java.nio.file.Files.writeString(report, result);
    var readyPlan = broadPlans(sql, user);

    var ids = new ArrayList<Long>();
    var where = new MatchingJobsRead.Where();
    where.and(Tracker.visibleJob("id"), user);
    MatchingJobsRead.Batch batch;
    try (var statements = SqlGate.counter("")) {
      long start = System.nanoTime();
      batch =
          matchingRead.candidates(
              where, MatchingJobs.CANDIDATE_CAP, false, (job, text) -> ids.add(job.id()));
      result.append("\nverification_scan_ms=").append(millisSince(start));
      result.append(" statements=").append(statements.seen());
    }
    assertFalse(batch.narrowed());
    assertEquals(100_000, ids.size());
    assertEquals(100_000, new HashSet<>(ids).size());
    var canonical = db.queryForList("SELECT id FROM jobs.published_matching_jobs", Long.class);
    assertEquals(100_000, canonical.size());
    assertTrue(new HashSet<>(ids).containsAll(canonical));
    var ordered =
        db.queryForList("SELECT id FROM " + Publication.PROJECTION + Publication.ORDER, Long.class);
    assertEquals(ids.size(), ordered.size());
    for (int i = 0; i < ids.size(); i++) assertEquals(ordered.get(i), ids.get(i), "position " + i);
    result.append("\n100000 unique candidates, canonical membership and LJ-14 order verified");
    java.nio.file.Files.writeString(report, result);
    // Separate diagnostics only after all ready measurements and verification.
    OrdinaryPlan ordinary;
    try {
      ordinary = checkOrdinaryPublication(user, filters, first, next, where, ids);
    } finally {
      checkKeyedPublication();
    }
    checkBroadSources(confirmation, existing);
    checkConfirmationPlan(readyPlan, 1);
    checkConfirmationPlan(ordinary.lines(), 2);
    compareOrdinaryPlans(confirmation.s(), user, ordinary.sql(), where, ids, filters);
    new CandidateTransferProbe(db, matchingRead, where, ordinary.sql(), user, ids)
        .measure(confirmation.s(), () -> matchingJobs.search(user, filters, null));
  }

  // Keep all original service measurements, page checks and gates ahead of this comparison.
  private void compareOrdinaryPlans(
      Statement s,
      long user,
      String sql,
      MatchingJobsRead.Where where,
      List<Long> ids,
      JsonNode filters)
      throws Exception {
    var out = new StringBuilder();
    var report = java.nio.file.Path.of("target/surefire-reports/publication-comparison.txt");
    var scans = new ArrayList<String>();
    try (var probe = new ConfirmationProbe(s)) {
      for (boolean mixed : List.of(false, true)) {
        if (mixed) ConfirmationProbe.addBoards(s);
        out.append("mixed=").append(mixed).append('\n');
        probe.select(true);
        var expected = ConfirmationProbe.read(s, " ORDER BY id");
        for (boolean old : List.of(true, false)) {
          probe.select(old);
          out.append(old ? "040\n" : "Installed\n");
          accounts.tx.executeWithoutResult(
              status -> {
                db.execute("SET LOCAL enable_nestloop = off");
                db.execute("SET LOCAL enable_mergejoin = off");
                db.execute("SET LOCAL naukri247.broad_candidates = 'on'");
                var plan = explainBroad(out, "Candidates", sql, user, 100001);
                if (!old) {
                  checkConfirmationPlan(plan, 2);
                  var windows = plan.stream().filter(line -> line.contains("WindowAgg")).toList();
                  assertEquals(1, windows.size(), "one visible watermark window");
                  assertTrue(
                      windows.getFirst().matches(".*actual rows=100000([.]0+)? loops=1[)].*"),
                      windows.toString());
                  for (String line : plan) {
                    if ((line.contains("Scan on boards") || line.contains("Sort  ("))
                        && line.matches(".*loops=[0-9]{4,}.*")) {
                      scans.add(line);
                    }
                  }
                }
              });
          for (int i = 0; i < 5; i++) checkSmallPlans(out);
          // The joined range includes independent 048 work. Time it separately.
          explainBroad(
              out,
              "Joined range",
              "SELECT id,last_checked_at,posting FROM jobs.published_jobs"
                  + Publication.JOIN
                  + " WHERE id BETWEEN ? AND ?",
              100001,
              100020);
        }
        assertEquals(100_000, expected.size());
        var c = s.getConnection();
        c.setAutoCommit(false);
        try {
          s.execute("SET LOCAL naukri247.broad_candidates = 'on'");
          var actual = ConfirmationProbe.read(s, " ORDER BY id");
          assertEquals(expected.size(), actual.size());
          for (int i = 0; i < actual.size(); i++) assertEquals(expected.get(i), actual.get(i));
          out.append("equal_stamps=").append(actual.size()).append('\n');
        } finally {
          c.rollback();
          c.setAutoCommit(true);
        }
        var ordered = new ArrayList<Long>();
        try (var setting = SqlGate.counter("SET LOCAL naukri247.broad_candidates")) {
          long start = System.nanoTime();
          var batch =
              matchingRead.candidates(
                  where, MatchingJobs.CANDIDATE_CAP, false, (job, text) -> ordered.add(job.id()));
          out.append("installed_candidate_ms=").append(millisSince(start)).append('\n');
          assertFalse(batch.narrowed());
          assertEquals(1, setting.seen());
        }
        assertEquals(ids, ordered);
        out.append("equal_positions=").append(ids.size()).append('\n');
        if (mixed) {
          var timing = SearchTiming.measure(db, "mixed100k");
          var times = new ArrayList<Long>();
          var pages = new ArrayList<MatchingJobs.Page>();
          var memory =
              (com.sun.management.ThreadMXBean)
                  java.lang.management.ManagementFactory.getThreadMXBean();
          long allocated = memory.getCurrentThreadAllocatedBytes();
          for (int i = 0; i < 4; i++) {
            clock.advance(Duration.ofSeconds(61));
            long start = System.nanoTime();
            var page = matchingJobs.search(user, filters, null);
            times.add(millisSince(start));
            out.append("mixed_service_ms=").append(times.getLast()).append('\n');
            assertEquals(ids.size(), page.snapshotCount());
            assertFalse(page.narrowed());
            assertNotNull(page.next());
            assertEquals(Jobs.PAGE, page.jobs().size());
            pages.add(page);
          }
          out.append("calling_thread_allocated_bytes_for_four=")
              .append(memory.getCurrentThreadAllocatedBytes() - allocated)
              .append('\n');
          var sorted = times.stream().sorted().toList();
          double median = (sorted.get(1) + sorted.get(2)) / 2.0;
          budgets.add(() -> timing.check("mixed100k", times, median, 3600, false));
          checkMixedPages(probe, user, filters, pages);
          out.append("mixed full cards and cursor chains matched 040 + ready x4\n");
        }
        checkSelectorReuse(expected);
        out.append("same backend keyed after commit and rollback\n");
      }
    } finally {
      java.nio.file.Files.writeString(report, out);
    }
    assertTrue(scans.isEmpty(), "per-candidate board scans or sorts " + scans);
  }

  // Follow every installed cursor before a fifth search can evict the oldest snapshot.
  private void checkMixedPages(
      ConfirmationProbe probe, long user, JsonNode filters, List<MatchingJobs.Page> pages)
      throws Exception {
    var chains = pages.stream().map(p -> follow(user, filters, p)).toList();
    // 040 ordinary ranking exceeds the real statement timeout here. Rank with ready
    // on the same mixed fixture and get the public cards (including stamps) through 040.
    probe.select(true);
    matchingRead.configureReady("on");
    try (var gate =
        SqlGate.counter("FROM jobs.published_ready_matching_jobs JOIN publication_keys")) {
      var control = follow(user, filters, matchingJobs.search(user, filters, null));
      assertEquals(1, gate.seen());
      for (var chain : chains) {
        for (int i = 0; i < control.size(); i++) {
          var wanted = control.get(i);
          var actual = chain.get(i);
          assertEquals(wanted.jobs(), actual.jobs());
          assertEquals(wanted.snapshotCount(), actual.snapshotCount());
          assertEquals(wanted.narrowed(), actual.narrowed());
          assertEquals(wanted.hasShowMore(), actual.hasShowMore());
          assertEquals(wanted.newJobsAvailable(), actual.newJobsAvailable());
          assertEquals(wanted.next().split("[.]")[1], actual.next().split("[.]")[1]);
        }
      }
    } finally {
      matchingRead.configureReady("off");
      probe.select(false);
    }
  }

  private List<MatchingJobs.Page> follow(long user, JsonNode filters, MatchingJobs.Page first) {
    var pages = new ArrayList<MatchingJobs.Page>();
    var slugs = new HashSet<Object>();
    var page = first;
    for (int i = 1; i <= 3; i++) {
      assertEquals(first.snapshotAt(), page.snapshotAt());
      assertEquals(100_000, page.snapshotCount());
      assertFalse(page.narrowed());
      assertEquals(Jobs.PAGE, page.jobs().size());
      for (var job : page.jobs()) assertTrue(slugs.add(job.get("slug")));
      assertNotNull(page.next());
      var parts = page.next().split("[.]");
      assertEquals(first.next().split("[.]")[0], parts[0]);
      assertEquals(Integer.toString(i * Jobs.PAGE), parts[1]);
      pages.add(page);
      if (i < 3) page = matchingJobs.search(user, filters, page.next());
    }
    return pages;
  }

  private void checkSelectorReuse(List<ConfirmationProbe.Seen> expected) {
    var keys = expected.stream().filter(r -> r.id() >= 100001 && r.id() <= 100020).toList();
    assertEquals(20, keys.size());
    String state =
        "SELECT pg_backend_pid() AS pid,"
            + " coalesce(current_setting('naukri247.broad_candidates',true),'') AS selector";
    for (boolean abort : List.of(false, true)) {
      var sessions = new ArrayList<Map<String, Object>>();
      var completed = new ArrayList<Integer>();
      var results = new ArrayList<List<ConfirmationProbe.Seen>>();
      var where = new MatchingJobsRead.Where();
      where.and("id=?", 100001);
      var stop = new IllegalStateException("force rollback");
      Runnable scan =
          () ->
              matchingRead.candidates(
                  where,
                  1,
                  false,
                  (job, text) -> {
                    sessions.add(db.queryForMap(state));
                    TransactionSynchronizationManager.registerSynchronization(
                        new TransactionSynchronization() {
                          @Override
                          public void afterCompletion(int status) {
                            // Spring still owns this exact connection until cleanup. The
                            // following SELECT starts a new transaction on that backend.
                            completed.add(status);
                            sessions.add(db.queryForMap(state));
                            String source = "SELECT id,last_checked_at FROM jobs.published_jobs";
                            results.add(shortRead(source + " WHERE id=100001"));
                            results.add(
                                shortRead(
                                    source + " WHERE id BETWEEN 100001 AND 100020 ORDER BY id"));
                            results.add(shortRead(CHANGING_KEYS + " ORDER BY wanted.id"));
                          }
                        });
                    if (abort) throw stop;
                  });
      if (abort) assertSame(stop, assertThrows(IllegalStateException.class, scan::run));
      else scan.run();
      assertEquals(
          List.of(
              abort
                  ? TransactionSynchronization.STATUS_ROLLED_BACK
                  : TransactionSynchronization.STATUS_COMMITTED),
          completed);
      assertEquals(2, sessions.size());
      assertEquals(sessions.getFirst().get("pid"), sessions.getLast().get("pid"));
      assertEquals("on", sessions.getFirst().get("selector"));
      assertEquals("", sessions.getLast().get("selector"));
      assertEquals(List.of(keys.subList(0, 1), keys, keys), results);
    }
  }

  private List<ConfirmationProbe.Seen> shortRead(String sql) {
    return db.query(
        sql, (rs, n) -> new ConfirmationProbe.Seen(rs.getLong(1), rs.getTimestamp(2).toInstant()));
  }

  private static final String CHANGING_KEYS =
      """
      SELECT wanted.id,card.last_checked_at FROM generate_series(100001,100020) wanted(id)
      CROSS JOIN LATERAL (
        SELECT last_checked_at FROM jobs.published_jobs WHERE id=wanted.id LIMIT 1
      ) card
      """;

  private void checkSmallPlans(StringBuilder out) {
    String source = "SELECT id,last_checked_at FROM jobs.published_jobs";
    var plans = new ArrayList<String>();
    plans.addAll(explainBroad(out, "One", source + " WHERE id=?", 100001));
    plans.addAll(explainBroad(out, "Range", source + " WHERE id BETWEEN ? AND ?", 100001, 100020));
    plans.addAll(explainBroad(out, "Changing keys", CHANGING_KEYS));
    for (String line : plans) {
      if (line.contains("HashAggregate") || line.contains("Unique  ("))
        assertTrue(line.contains("never executed"), line);
      if (line.contains("Seq Scan on job_sources") && !line.contains("never executed"))
        assertFalse(line.matches(".*actual rows=[0-9]{4,}.*"), line);
    }
  }

  // Run only after both series. A preflight scan of the filled views would warm the fixture.
  private static void checkBroadSources(BroadConfirmation confirmation, int existing)
      throws Exception {
    var s = confirmation.s();
    requireBroadConfirmation(s);
    try (var row =
        s.executeQuery(
            """
            WITH deadlines AS (
              SELECT src.job_id, max((src.last_seen_at AT TIME ZONE 'Asia/Kolkata')::date
                + CASE WHEN b.platform='workday' THEN 14 ELSE 7 END) AS deadline
              FROM jobs.job_sources src JOIN jobs.boards b ON b.id=src.board_id
              GROUP BY src.job_id
            )
            SELECT (SELECT count(*) FROM jobs.job_sources), count(*), count(DISTINCT p.id),
              count(*) FILTER (WHERE r.seen_until=d.deadline AND
                d.deadline >= (statement_timestamp() AT TIME ZONE 'Asia/Kolkata')::date)
            FROM jobs.published_ready_matching_jobs p JOIN jobs.ready_matching r USING(id)
            LEFT JOIN deadlines d ON d.job_id=p.id
            """)) {
      assertTrue(row.next());
      java.nio.file.Files.writeString(
          java.nio.file.Path.of("target/surefire-reports/publication-confirmation.txt"),
          """
          marker_before=%s marker_active=true existing=%d filled=%d
          sources=%d ready=%d distinct=%d current_source_deadlines=%d
          """
              .formatted(
                  confirmation.present(),
                  existing,
                  100_000 - existing,
                  row.getInt(1),
                  row.getInt(2),
                  row.getInt(3),
                  row.getInt(4)));
      assertEquals(100_000, row.getInt(2), "ready rows");
      assertEquals(100_000, row.getInt(3), "distinct ready IDs");
      assertEquals(100_000, row.getInt(4), "ready deadlines backed by current sources");
    }
  }

  // PostgreSQL 18 text EXPLAIN reports actual rows per loop on the node above its filter.
  // Ignore source scans for quarantine. Both candidates need 048, ordinary also needs 040.
  private static void checkConfirmationPlan(List<String> lines, int expected) {
    var actual = java.util.regex.Pattern.compile("actual rows=([0-9.]+) loops=([0-9]+)");
    double rows = 0;
    int checks = 0;
    int dormant = 0;
    for (String line : lines) {
      var match = actual.matcher(line);
      if (match.find()) {
        rows = Double.parseDouble(match.group(1)) * Long.parseLong(match.group(2));
      } else if (line.contains("(never executed)")) {
        rows = -1;
      }
      if (line.contains(".last_seen_at >=")) {
        // 049 must leave the keyed alternative completely idle. A zero-row scan still fails.
        if (rows == -1) {
          dormant++;
          continue;
        }
        assertTrue(rows >= 100_000, "confirmation did not cover the fixture: " + line);
        checks++;
      }
    }
    assertEquals(expected, checks, "executed source confirmation filters");
    assertEquals(expected == 2 ? 1 : 0, dormant, "unused keyed alternative");
  }

  private record OrdinaryPlan(String sql, List<String> lines) {}

  private OrdinaryPlan checkOrdinaryPublication(
      long user,
      JsonNode filters,
      MatchingJobs.Page first,
      MatchingJobs.Page next,
      MatchingJobsRead.Where where,
      List<Long> readyIds)
      throws Exception {
    matchingRead.configureReady("off");
    var timing = SearchTiming.measure(db, "ordinary100k");
    var times = new ArrayList<Long>();
    var memory =
        (com.sun.management.ThreadMXBean) java.lang.management.ManagementFactory.getThreadMXBean();
    long allocated = memory.getCurrentThreadAllocatedBytes();
    String sql;
    MatchingJobs.Page ordinary = null;
    try (var gate = SqlGate.counter(CandidateTransferProbe.SCAN)) {
      for (int i = 0; i < 4; i++) {
        clock.advance(Duration.ofSeconds(61));
        long start = System.nanoTime();
        ordinary = matchingJobs.search(user, filters, null);
        times.add(millisSince(start));
        assertEquals(i + 1, gate.seen());
        assertEquals(100_000, ordinary.snapshotCount());
        assertFalse(ordinary.narrowed());
        assertNotNull(ordinary.next());
        assertEquals(first.jobs(), ordinary.jobs());
      }
      sql = gate.statement();
    }
    long bytes = memory.getCurrentThreadAllocatedBytes() - allocated;
    var sorted = times.stream().sorted().toList();
    double median = (sorted.get(1) + sorted.get(2)) / 2.0;
    assertEquals(next.jobs(), matchingJobs.search(user, filters, ordinary.next()).jobs());
    var ids = new ArrayList<Long>();
    var batch =
        matchingRead.candidates(
            where, MatchingJobs.CANDIDATE_CAP, false, (job, text) -> ids.add(job.id()));
    assertFalse(batch.narrowed());
    assertEquals(readyIds, ids);
    var plans = new StringBuilder();
    budgets.add(() -> timing.check("ordinary100k", times, median, 3600, false));
    plans.append("ordinary_ms=").append(times).append(" median_ms=").append(median);
    plans.append(" calling_thread_allocated_bytes_for_four=").append(bytes);
    plans.append("\n4 candidate statements, both pages and all 100000 positions match ready\n");
    var candidates = new ArrayList<String>();
    accounts.tx.executeWithoutResult(
        status -> {
          db.execute("SET LOCAL enable_nestloop = off");
          db.execute("SET LOCAL enable_mergejoin = off");
          db.execute("SET LOCAL naukri247.broad_candidates = 'on'");
          candidates.addAll(explainBroad(plans, "Ordinary candidates", sql, user, 100001));
        });
    java.nio.file.Files.writeString(
        java.nio.file.Path.of("target/surefire-reports/publication-ordinary.txt"), plans);
    return new OrdinaryPlan(sql, candidates);
  }

  private void checkKeyedPublication() throws Exception {
    var point = new StringBuilder();
    explainBroad(
        point, "One ID", "SELECT * FROM " + Publication.PROJECTION + " WHERE id=?", 100001);
    explainBroad(
        point,
        "Twenty IDs",
        "SELECT * FROM " + Publication.PROJECTION + " WHERE id BETWEEN ? AND ?",
        100001,
        100020);
    java.nio.file.Files.writeString(
        java.nio.file.Path.of("target/surefire-reports/publication-keyed.txt"), point);
    // Neither keyed lookup should read the entire source table for confirmation.
    assertFalse(point.toString().contains("Seq Scan on job_sources"));
  }

  private List<String> broadPlans(String sql, long user) throws Exception {
    var plans = new StringBuilder();
    var candidates = new ArrayList<String>();
    accounts.tx.executeWithoutResult(
        status -> {
          // The room listed-at plan is diagnostic only. No service request uses this order.
          explainBroad(
              plans,
              "Room control",
              """
              SELECT id,locations,experience_min,experience_max,fresher_tier,subdomains,seniority,
                seniority_confidence,published_work_mode,remote_scope,skills_required,skills_preferred,
                suggested_min,suggested_max,suggested_label,suggested_cohort,suggested_method,
                suggested_evidence_date,suggested_employers,suggested_posts
              FROM jobs.published_ready_matching_jobs WHERE
              """
                  + Tracker.visibleJob("id")
                  + " ORDER BY listed_at DESC,id DESC LIMIT 100001",
              user);
          db.execute("SET LOCAL enable_nestloop = off");
          db.execute("SET LOCAL enable_mergejoin = off");
          candidates.addAll(explainBroad(plans, "Ready candidates", sql, user, 100001));
          explainBroad(plans, "Evidence keys", Publication.RANKING_KEYS);
          explainBroad(
              plans,
              "Companion",
              "SELECT id,effective_posted_at,first_seen_at,date_value,date_source,"
                  + "date_kind,date_precision,date_period,approximate,after_first_seen,creation_cluster,posted_within_eligible,freshness_eligible"
                  + " FROM jobs.published_job_dates");
          // Same statement and fixture. Is the outer join preference hurting source lookups?
          db.execute("SET LOCAL enable_nestloop = on");
          explainBroad(plans, "Ready allowing nested loops", sql, user, 100001);
        });
    java.nio.file.Files.writeString(
        java.nio.file.Path.of("target/surefire-reports/publication-room-plans.txt"), plans);
    return candidates;
  }

  private List<String> explainBroad(StringBuilder plans, String label, String sql, Object... args) {
    plans.append(label).append('\n');
    var lines =
        db.queryForList("EXPLAIN (ANALYZE, BUFFERS, TIMING OFF) " + sql, String.class, args);
    for (String line : lines) plans.append(line).append('\n');
    return lines;
  }

  @Test
  void readyRankingAppliesPublicationOrderBeforeTheFullCap() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler();
        var s = c.createStatement()) {
      try {
        job(c, 100001, "Pune", 0, 1, "{}");
        s.executeUpdate(SYNTHETIC_JOBS.formatted(200005));
        JobSeed.confirmFixtures(c, 100002, 200005);
        // The five highest IDs tie for the newest raw stamp, but are only edits.
        s.executeUpdate(
            """
            UPDATE jobs.jobs SET date_fact='{"kind":"posted","source":"updated_at","precision":"instant"}'
            WHERE id BETWEEN 200001 AND 200005
            """);
        JobSeed.analyzePublishedJobs(c);
        s.execute("ANALYZE jobs.ready_matching");
        matchingRead.configureReady("on");
        String body =
            search(
                """
                "experienceMin":null,"experienceMax":null,"locations":[],"remoteIndia":false,"sort":"newest"
                """,
                null);
        try (var gate =
            SqlGate.counter("FROM jobs.published_ready_matching_jobs JOIN publication_keys")) {
          long start = System.nanoTime();
          var result = page(person, body);
          long elapsed = millisSince(start);
          assertEquals(1, gate.seen());
          assertEquals(true, result.get("narrowed"));
          assertEquals(100_000, ((Number) result.get("snapshotCount")).intValue());
          assertEquals("200000", slugs(result).getFirst());
          assertNotNull(result.get("next"));
          java.nio.file.Files.writeString(
              java.nio.file.Path.of("target/surefire-reports/publication-limit.txt"),
              "eligible=100005 ranked=100000 ready_page_ms=" + elapsed);
        }
      } finally {
        matchingRead.configureReady("off");
        s.executeUpdate("DELETE FROM jobs.jobs WHERE id BETWEEN 100001 AND 200005");
        s.execute("VACUUM jobs.jobs, jobs.job_sources, jobs.ready_matching");
        JobSeed.analyzePublishedJobs(c);
        s.execute("ANALYZE jobs.ready_matching");
      }
    }
  }

  @Test
  void narrowsTheFullTwentyThousandCandidatePathAfterSqlFilters() throws Exception {
    matchingJobs.candidateCap = FIXTURE_CAP;
    assertEquals("off", jobs.read.queryForObject("SHOW jit", String.class));
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler();
        var s = c.createStatement()) {
      job(c, 100001, "Pune", 0, 1, "{}");
      s.executeUpdate(TWENTY_THOUSAND);
      JobSeed.confirmFixtures(c, 100002, 120005);
      s.executeUpdate(
          "UPDATE jobs.jobs SET posted_at=(SELECT posted_at FROM jobs.jobs WHERE id=120005),"
              + " first_seen_at=now() WHERE id=100001");
      JobSeed.analyzePublishedJobs(c);
    }
    // The visibility filter also reads this API-owned table.
    db.execute("ANALYZE app.job_actions");
    long scan = System.nanoTime();
    long count =
        jobs.read.queryForObject(
            "SELECT count(publication_order) FROM " + Publication.PROJECTION, Long.class);
    long scanMs = millisSince(scan);
    assertTrue(count >= 20_005);
    var report = new StringBuilder();
    report.append("rows=").append(count).append(" projection_ms=").append(scanMs);
    var timings = java.nio.file.Path.of("target/surefire-reports/publication-cost.txt");
    java.nio.file.Files.writeString(timings, report);
    try {
      for (String mode : List.of("off", "on")) {
        matchingRead.configureReady(mode);
        int[] rows = {0};
        long before = System.nanoTime();
        var where = new MatchingJobsRead.Where();
        where.and("id BETWEEN 100001 AND 120005");
        var batch = matchingRead.candidates(where, FIXTURE_CAP, false, (job, text) -> rows[0]++);
        report.append(" candidates_").append(mode).append("_ms=").append(millisSince(before));
        assertTrue(batch.narrowed());
        assertEquals(FIXTURE_CAP, rows[0]);
      }
    } finally {
      matchingRead.configureReady("off");
    }
    java.nio.file.Files.writeString(timings, report);
    long[] ranked = LongStream.rangeClosed(100001, 120000).toArray();
    long seek = System.nanoTime();
    var visible = matchingRead.page(ranked, 0, new MatchingJobsRead.Where(), false);
    assertEquals(Jobs.PAGE + 1, visible.size());
    report.append(" seek_ms=").append(millisSince(seek));
    java.nio.file.Files.writeString(timings, report);
    String request =
        search(
            "\"experienceMin\":null,\"experienceMax\":null,\"locations\":[],\"remoteIndia\":false",
            null);
    var timing = SearchTiming.measure(db, "20k");
    long start = System.nanoTime();
    var broad = page(person, request);
    long broadMs = millisSince(start);
    budgets.add(() -> timing.check("ordinary20k", broadMs, broadMs, 800, false));
    report.append(" broad_page_ms=").append(broadMs);
    java.nio.file.Files.writeString(timings, report);
    assertEquals(true, broad.get("narrowed"));
    assertEquals(FIXTURE_CAP, ((Number) broad.get("snapshotCount")).intValue());
    assertEquals("120005", slugs(broad).getFirst());
    assertNotNull(broad.get("next"));
    try {
      matchingRead.configureReady("on");
      start = System.nanoTime();
      var ready = page(person, request);
      long readyMs = millisSince(start);
      budgets.add(() -> timing.check("ready20k", readyMs, readyMs, 800, false));
      report.append(" ready_page_ms=").append(readyMs);
      assertEquals(slugs(broad), slugs(ready));
    } finally {
      matchingRead.configureReady("off");
      java.nio.file.Files.writeString(timings, report);
    }
    var narrow =
        page(
            person,
            search(
                """
                "locations":["Pune"],"remoteIndia":false,"postedWithinDays":1
                """,
                null));
    assertEquals(false, narrow.get("narrowed"));
    assertEquals(Set.of("100001", "100002"), Set.copyOf(slugs(narrow)));
    assertNull(narrow.get("next"));
    long browse = System.nanoTime();
    var all =
        jobs.list(person.id, Jobs.query(null, null, null, null, null, null, null, null, null));
    assertEquals(Jobs.PAGE, all.rows().size());
    report.append(" browse_ms=").append(millisSince(browse));
    java.nio.file.Files.writeString(timings, report);
  }

  @Test
  void processesMinimumMatchAndKeepsLowScoresBehindShowMore() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler();
        var s = c.createStatement()) {
      job(c, 100001, "Pune", 0, 1, PYTHON);
      s.executeUpdate(
          """
          UPDATE jobs.jobs SET locations='{}', subdomains='{}', experience_min=0, experience_max=10
          WHERE id=100001
          """);
    }
    String filter = "\"experienceMin\":0,\"experienceMax\":0";
    var hidden =
        page(person, search(filter, null).replace("\"showMore\":true", "\"showMore\":false"));
    assertEquals(List.of(), slugs(hidden));
    assertEquals(true, hidden.get("hasShowMore"));
    assertEquals("Show more", card(page(person, search(filter, null)), "100001").get("band"));
    assertEquals(
        List.of(), slugs(page(person, search(filter + ",\"minimumMatchPercent\":40", null))));
  }

  @Test
  void nationwideEntriesAgreeInJavaAndSql() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler()) {
      job(c, 100001, "Madurai", 1, 1, GO);
      job(c, 100002, "Pune", 1, 1, GO);
    }
    crawlerSql("UPDATE jobs.jobs SET locations='{}' WHERE id=100002");
    var profile = Matching.ProfileSignals.empty();
    for (String phrase :
        List.of(
            "Anywhere   in INDIA",
            "anywhere india",
            "anywhere",
            "india",
            "all india",
            "all over india",
            "across india",
            "PAN INDIA",
            "any city",
            "any city in india",
            "any location",
            "any location in india",
            "Indiranagar",
            "Indiana",
            "not anywhere in india")) {
      boolean nationwide =
          !Set.of("Indiranagar", "Indiana", "not anywhere in india").contains(phrase);
      for (boolean hide : List.of(false, true)) {
        var query =
            Matching.SearchQuery.builder()
                .locations(List.of(phrase))
                .hideUnknownLocation(hide)
                .build();
        var where = matchingRead.filters(person.id, query, profile);
        assertEquals(nationwide, !where.sql.toString().contains("strpos(actual,wanted)"), phrase);
        if (nationwide && !hide) assertFalse(where.sql.toString().contains("unnest(locations)"));
        var rows =
            matchingRead.alertCandidates(
                where, OffsetDateTime.parse("2000-01-01T00:00:00Z"), 100000, 100002, 20, false);
        var ids = rows.stream().map(row -> row.opening().id()).toList();
        assertEquals(nationwide, ids.contains(100001L), phrase);
        assertEquals(!hide, ids.contains(100002L), phrase);
        for (String city : List.of("Madurai", "")) {
          var job = Matching.JobOpening.builder().locations(List.of(city)).build();
          assertEquals(
              ids.contains(city.isEmpty() ? 100002L : 100001L),
              scorer.evaluate(profile, query, job).passesFilters(),
              phrase);
        }
      }
    }
  }

  @Test
  void nationwideDefaultKeepsCityCreditAcrossPagesAndBrowseOnBothScales() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler()) {
      for (long id = 100001; id <= 100021; id++) {
        job(c, id, id == 100021 ? "Pune" : "Madurai", 1, 1, GO);
      }
    }
    String places =
        "\"locations\":[\"Bengaluru\",\"Pune\",\"Anywhere   in India\"],\"remoteIndia\":false";
    var filters = Profiles.JSON.readTree(search(places, null)).path("filters");
    var saved =
        searchData(200, "PUT", "/default", person, "{\"version\":0,\"filters\":" + filters + "}");
    var locations = saved.path("filters").path("locations");
    assertEquals(3, locations.size());
    assertEquals("anywhere in india", locations.get(0).asText());
    for (boolean combined : List.of(false, true)) {
      if (combined) {
        vectorsFor(100020, 16, 100021, 16);
        turnCombinedOn();
      }
      var first = page(person, search(places, null));
      assertEquals(21, ((Number) first.get("snapshotCount")).intValue());
      assertEquals(20, slugs(first).size());
      var tail = page(person, search(places, (String) first.get("next")));
      assertEquals(List.of("100001"), slugs(tail));
      assertNull(tail.get("next"));
      var pune = card(first, "100021");
      var madurai = card(first, "100020");
      assertEquals(pune.get("matchPercent"), madurai.get("matchPercent"));
      assertTrue(pune.get("reasons").toString().contains("Pune matches your locations."));
      assertTrue(
          madurai.get("reasons").toString().contains("Madurai is in India, as in your search."));
      var all = browse(person, "/api/jobs?q=Synthetic+engineer");
      assertSameScore(all, first, "100020");
      assertSameScore(all, first, "100021");
    }
  }

  @Autowired JudgeSweep sweep;

  @Test
  void judgePrivacyRotationAndVersions() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    db.update(
        """
        UPDATE app.profiles SET document = jsonb_set(document,'{skills}',(document->'skills') ||
          '[{"name":"CustomCanary","custom":true}]'::jsonb) ||
          '{"experience":[{"company":"EmployerCanary","bullets":["FreeTextCanary"]}],
            "basics":{"name":"Private Name","city":"PlaceCanary","headline":"FreeTextCanary",
            "phone":"9876543210","contactEmail":"private@example.test"},
            "projects":[{"title":"ResumeCanary","oneLiner":"https://private.example.test"}]}'::jsonb
        WHERE user_id=?
        """,
        person.id);
    try (var c = crawler()) {
      for (int i = 1; i <= 4; i++) job(c, 100000 + i, "Pune", 1, 1, STACK);
    }
    vectorsFor(100001, 16, 100002, 16);
    turnCombinedOn();
    String filter =
        "\"experienceMin\":0,\"experienceMax\":1,\"locations\":[\"Pune\",\"PlaceCanary\"]";
    String request = search(filter, null);
    var defaults = Profiles.JSON.readTree(request).get("filters");
    searchData(200, "PUT", "/default", person, "{\"version\":0,\"filters\":" + defaults + "}");
    var plain = page(person, request);
    assertEquals(
        0,
        db.queryForObject(
            "SELECT count(*) FROM app.judge_keys WHERE user_id=?", Integer.class, person.id));
    try (var fixture = new JudgeFixture()) {
      fixture.pilot(person.id + 1);
      assertEquals(percents(plain), percents(page(person, request)));
      assertFalse(matchingRead.judge.enabled(person.id));
      fixture.pilot(person.id);
      assertTrue(matchingRead.judge.enabled(person.id));
      assertFalse(accounts.adminOnly(person.id));
      assertEquals(percents(plain), percents(page(person, request)));
      UUID token = JudgeFixture.pending(db, person.id, 4);
      try (var c = crawler();
          var ps =
              c.prepareStatement(
                  "SELECT to_jsonb(r)::text, facts FROM jobs.judge_requests r WHERE token=?")) {
        ps.setObject(1, token);
        try (var rows = ps.executeQuery()) {
          int n = 0;
          while (rows.next()) {
            n++;
            for (String forbidden :
                List.of(
                    "Private",
                    "@example.test",
                    "9876543210",
                    "https://",
                    "EmployerCanary",
                    "School",
                    "FreeTextCanary",
                    "ResumeCanary",
                    "CustomCanary",
                    "PlaceCanary",
                    "matchingseeker",
                    "user_id",
                    "account",
                    "profile")) assertFalse(rows.getString(1).contains(forbidden), forbidden);
            assertEquals(
                "Target roles: Backend\n"
                    + "Skills: Go, Java, Kubernetes, PostgreSQL, React\n"
                    + "Experience searched: 0 to 1 years\n"
                    + "Cities: Pune. Work mode: hybrid. Remote from India: yes.",
                rows.getString(2));
          }
          assertEquals(4, n);
        }
      }
      crawlerSql(
          """
          INSERT INTO jobs.judge_answers
          SELECT token,job_id,text_version,'old',0 FROM jobs.judge_requests WHERE job_id=100003
          UNION ALL SELECT token,job_id,text_version+1,judge_version,0 FROM jobs.judge_requests WHERE job_id=100004
          """);
      JudgeFixture.answer(
          token, "job_id IN (100001,100002)", "CASE WHEN job_id=100001 THEN 1.9999 ELSE 2 END");
      var ranked = page(person, request);
      assertEquals(
          List.of(
              "100002=100 Strong match",
              "100004=87 Strong match",
              "100003=87 Strong match",
              "100001=100 Good match"),
          percents(ranked));
      assertEquals(true, card(ranked, "100001").get("judgeMoved"));
      var all = browse(person, "/api/jobs?q=Synthetic+engineer");
      assertSameScore(all, ranked, "100001");
      assertTrue(browseMatch(all, "100001").path("judgeMoved").asBoolean());
      page(person, search(filter + ",\"relocate\":true", null));
      var rotated = JudgeFixture.pending(db, person.id, 4);
      assertNotEquals(token, rotated);
      assertEquals(percents(ranked), percents(page(person, request)));
      JudgeFixture.answer(rotated, "job_id=100001", "0");
      save(person, 1, "Python");
      assertErased(rotated);
      assertErased(token);
    }
  }

  private UUID useJudgeSearch(User person, int upper) throws Exception {
    long prior =
        db.queryForObject(
            "SELECT coalesce(max(last_used),0) FROM app.judge_keys WHERE user_id=?",
            Long.class,
            person.id);
    var ranked = page(person, search("\"experienceMin\":0,\"experienceMax\":" + upper, null));
    assertEquals(15, slugs(ranked).size());
    long until = System.nanoTime() + Duration.ofSeconds(5).toNanos();
    do {
      var rows =
          db.queryForList(
              "SELECT token FROM app.judge_keys WHERE user_id=? AND last_used>?",
              UUID.class,
              person.id,
              prior);
      if (!rows.isEmpty()) return rows.getFirst();
      Thread.sleep(20);
    } while (System.nanoTime() < until);
    return fail("Missing judge key touch");
  }

  private int queuedFor(User person) {
    return db.queryForObject(
        """
        SELECT count(r.token) FROM app.judge_keys k JOIN jobs.judge_requests r USING(token)
        WHERE k.user_id=?
        """,
        Integer.class,
        person.id);
  }

  @Test
  void fiveSearchesShareOneBudgetAndEvictOnlyLeastRecentlyUsed() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler()) {
      for (int i = 1; i <= 15; i++) job(c, 100000 + i, "Pune", 1, 1, STACK);
    }
    vectorsFor(100001, 16);
    turnCombinedOn();
    try (var fixture = new JudgeFixture()) {
      fixture.pilot(person.id);
      var keys = new ArrayList<UUID>();
      for (int i = 1; i <= 5; i++) keys.add(useJudgeSearch(person, i));
      assertEquals(5, new HashSet<>(keys).size());
      assertEquals(60, queuedFor(person));
      JudgeFixture.answer(keys.get(0), "true", "2");
      JudgeFixture.answer(keys.get(1), "job_id=100001", "1");
      assertEquals(keys.get(4), useJudgeSearch(person, 5));
      assertEquals(59, queuedFor(person));
      // Fully answered A still counts as used. B is now the oldest.
      assertEquals(keys.get(0), useJudgeSearch(person, 1));
      keys.add(useJudgeSearch(person, 6));
      assertErased(keys.get(1));
      assertEquals(60, queuedFor(person));
      assertEquals(
          15,
          db.queryForObject(
              "SELECT count(*) FROM jobs.judge_answers WHERE token=?", Integer.class, keys.get(0)));
      assertEquals(
          5,
          db.queryForObject(
              "SELECT count(*) FROM app.judge_keys WHERE user_id=?", Integer.class, person.id));
      accounts.transaction(
          () ->
              searches.saveDefault(
                  person.id, 0, Profiles.JSON.createObjectNode().put("experienceMax", 3)));
      for (var token : keys) assertErased(token);
    }
  }

  private void assertErased(UUID token) {
    assertEquals(
        0,
        db.queryForObject(
            """
            SELECT (SELECT count(token) FROM app.judge_keys WHERE token=?) +
              (SELECT count(token) FROM jobs.judge_requests WHERE token=?) +
              (SELECT count(token) FROM jobs.judge_answers WHERE token=?)
            """,
            Integer.class,
            token,
            token,
            token));
  }

  @Test
  void drain387InSevenLooksAndEraseOnDeletion() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler()) {
      job(c, 100001, "Pune", 1, 1, STACK);
    }
    crawlerSql(
        """
        INSERT INTO jobs.jobs (id,company_id,title,locations,country_codes,work_mode,job_type,
          posted_at,first_seen_at,description_hash,content_hash,domains,subdomains,seniority,details,experience_min,experience_max)
        OVERRIDING SYSTEM VALUE
        SELECT g,company_id,title,locations,country_codes,work_mode,job_type,posted_at,first_seen_at,
          description_hash,content_hash,domains,subdomains,seniority,details,experience_min,experience_max
        FROM jobs.jobs CROSS JOIN generate_series(100002,100387) g WHERE id=100001
        """);
    try (var c = crawler()) {
      JobSeed.confirmFixtures(c, 100002, 100387);
    }
    vectorsFor(100001, 16);
    turnCombinedOn();
    try (var fixture = new JudgeFixture()) {
      fixture.pilot(person.id);
      crawlerSql(
          "INSERT INTO jobs.crawl_runs(started_at,finished_at,catalog_refreshed_at,notes)"
              + " VALUES(now(),now(),now(),'judge-fixture')");
      sweep.sweep();
      UUID token = JudgeFixture.pending(db, person.id, 60);
      assertEquals(
          1,
          db.queryForObject(
              "SELECT count(token) FROM jobs.judge_requests WHERE token=? AND job_id=100001",
              Integer.class,
              token));
      fixture.on();
      String request = search("\"sort\":\"newest\"", null);
      page(person, request);
      for (int n = 0; n < 387; n += 60) {
        if (n != 0) page(person, request);
        assertEquals(token, JudgeFixture.pending(db, person.id, Math.min(387 - n, 60)));
        JudgeFixture.answer(token, "true", "2");
      }
      assertEquals(
          387,
          db.queryForObject(
              "SELECT count(*) FROM jobs.judge_answers WHERE token=?", Integer.class, token));
      // Delete with both a pending request and committed answers.
      db.update("DELETE FROM jobs.judge_answers WHERE token=? AND job_id=100001", token);
      page(person, request);
      assertEquals(token, JudgeFixture.pending(db, person.id, 1));
      db.update("DELETE FROM app.sessions WHERE user_id=?", person.id);
      db.update("DELETE FROM app.security_log WHERE user_id=?", person.id);
      db.update("DELETE FROM app.users WHERE id=?", person.id);
      assertErased(token);
    } finally {
      crawlerSql("DELETE FROM jobs.crawl_runs WHERE notes='judge-fixture'");
    }
  }

  @Test
  void combinedScoreDrivesCardsOrderBandsMinimumAndBrowse() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler()) {
      for (int i = 1; i <= 5; i++) job(c, 100000 + i, "Pune", 1, 1, STACK);
      job(c, 100006, "Pune", null, null, STACK);
      job(c, 100007, "Pune", 1, 1, PYTHON);
    }
    vectorsFor(100001, 16, 100002, 16, 100003, 16, 100004, 16, 100006, 16, 100007, -16);
    crawlerSql(
        """
        INSERT INTO jobs.job_roles VALUES
          (100001, '{full_stack}', 'full_stack', 0.2, 'v1', 1.2),
          (100002, '{backend}', 'backend', 0.2, 'v1', 4),
          (100003, '{backend}', 'backend', 0.2, 'v1', 0)
        """);
    String years = "\"experienceMin\":0,\"experienceMax\":1";
    var filters = Profiles.JSON.readTree(search(years, null)).path("filters");
    searchData(200, "PUT", "/default", person, "{\"version\":0,\"filters\":" + filters + "}");
    turnCombinedOn();
    var ranked = page(person, search(years, null));
    assertEquals(
        List.of(
            "100004=100 Strong match",
            "100003=100 Strong match",
            "100001=100 Strong match",
            "100005=87 Strong match",
            "100002=82 Strong match",
            "100006=59 Possible match",
            "100007=12 Show more"),
        percents(ranked));
    assertTrue(card(ranked, "100001").get("reasons").toString().contains("Full stack is close"));
    assertTrue(
        card(ranked, "100002")
            .get("reasons")
            .toString()
            .contains("The work looks more senior than your years."));
    assertTrue(
        card(ranked, "100003")
            .get("reasons")
            .toString()
            .contains("The work looks more junior than your years."));
    var all = browse(person, "/api/jobs?q=Synthetic+engineer");
    for (String id : slugs(ranked)) assertSameScore(all, ranked, id);
    var minimum = page(person, search(years + ",\"minimumMatchPercent\":94", null));
    assertEquals(List.of("100004", "100003", "100001"), slugs(minimum));
    var hidden =
        page(person, search(years, null).replace("\"showMore\":true", "\"showMore\":false"));
    assertEquals(true, hidden.get("hasShowMore"));
    assertEquals(slugs(ranked).subList(0, 6), slugs(hidden));
  }

  @Test
  void bestMatchOrdersCappedJobsByFullFitEvenOnLaterPages() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler()) {
      for (int i = 1; i <= 3; i++) job(c, 100000 + i, "Pune", null, null, STACK);
      job(c, 100004, "Pune", 1, 1, STACK);
    }
    vectorsFor(100001, 16, 100002, 16, 100003, 16, 100004, 16);
    // Full marks 104.5 minus 6, 21 and 29. The stated near match earns 107 minus 35.2.
    crawlerSql(
        """
        UPDATE jobs.jobs SET posted_at=posted_at+(id-100001)*interval '1 hour'
        WHERE id BETWEEN 100001 AND 100004;
        INSERT INTO jobs.job_roles VALUES
          (100001, '{backend}', 'backend', 0.2, 'v1', 2.175),
          (100002, '{backend}', 'backend', 0.2, 'v1', 3.1125),
          (100003, '{backend}', 'backend', 0.2, 'v1', 3.6125),
          (100004, '{full_stack}', 'full_stack', 0.2, 'v1', 4)
        """);
    turnCombinedOn();
    String years = "\"experienceMin\":0,\"experienceMax\":1";
    var expected =
        List.of(
            "100004=72 Good match",
            "100001=59 Possible match",
            "100002=59 Possible match",
            "100003=59 Possible match");
    assertEquals(expected, percents(page(person, search(years, null))));
    assertEquals(
        List.of("100004", "100003", "100002", "100001"),
        slugs(page(person, search(years + ",\"sort\":\"newest\"", null))));
    assertEquals(
        List.of("100004"),
        slugs(page(person, search(years + ",\"minimumMatchPercent\":60", null))));
    try (var c = crawler()) {
      for (int i = 5; i <= 24; i++) job(c, 100000 + i, "Pune", 1, 1, STACK);
    }
    var first = page(person, search(years, null));
    assertEquals(Collections.nCopies(20, 87), scores(first));
    assertEquals(expected, percents(page(person, search(years, (String) first.get("next")))));
  }

  @Test
  void combinedNeedsFreshLevelCoverageButStandaloneMeaningDoesNot() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler()) {
      job(c, 100001, "Pune", 1, 1, GO);
      job(c, 100002, "Pune", 1, 1, GO);
    }
    vectorsFor(100001, 16, 100002, 16);
    crawlerSql(
        """
        INSERT INTO jobs.job_roles VALUES
          (100001, '{full_stack}', 'full_stack', 0.2, 'v1', 1.2),
          (100002, '{frontend}', 'frontend', 0.2, 'v1', 1.2)
        """);
    turnMeaningOn();
    assertEquals(List.of(77, 77), scores(page(person, search("\"experienceMax\":1", null))));
    var plain = List.of("100002=62 Good match", "100001=62 Good match");
    meaning.use(ScoringF.RULE);
    vectors.refresh();
    assertEquals(plain, meaningPercents(person)); // No level pass yet.
    crawlerSql(
        """
        UPDATE jobs.job_vector_state SET levels_finished_at=now()-interval '73 hours',
          level_published_jobs=100, jobs_with_level=100
        """);
    vectors.refresh();
    assertEquals(plain, meaningPercents(person));
    crawlerSql("UPDATE jobs.job_vector_state SET levels_finished_at=now(), jobs_with_level=89");
    vectors.refresh();
    assertEquals(plain, meaningPercents(person));
    crawlerSql("UPDATE jobs.job_vector_state SET jobs_with_level=90");
    vectors.refresh();
    var active = List.of("100001=77 Good match");
    assertEquals(active, meaningPercents(person));
    crawlerSql("UPDATE jobs.job_vector_state SET levels_finished_at=now()-interval '4 days'");
    // No request-time state read. Only the background refresh changes availability.
    assertEquals(active, meaningPercents(person));
    vectors.refresh();
    assertEquals(plain, meaningPercents(person));
    crawlerSql("UPDATE jobs.job_vector_state SET levels_finished_at=now()");
    vectors.refresh();
    assertEquals(active, meaningPercents(person));

    var time = new AtomicLong();
    var cache = new JobVectors(jobs, meaning, 3, JobVectors.PAUSE, time::get);
    for (String column : List.of("levels_finished_at", "finished_at")) {
      crawlerSql(
          "UPDATE jobs.job_vector_state SET " + column + "=now()-interval '71 hours 58 minutes'");
      cache.refresh();
      time.addAndGet(Duration.ofMinutes(1).toNanos());
      assertEquals(2, cache.size());
      time.addAndGet(Duration.ofMinutes(1).toNanos());
      assertEquals(0, cache.size());
      crawlerSql("UPDATE jobs.job_vector_state SET " + column + "=now()");
    }
  }

  @Test
  void combinedPagesKeepTheirScaleAcrossSafetyStopAndRecovery() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler()) {
      for (int i = 1; i <= 23; i++) job(c, 100000 + i, "Pune", 1, 1, STACK);
    }
    vectorsFor(
        LongStream.range(0, 46).mapToInt(i -> i % 2 == 0 ? 100001 + (int) i / 2 : 16).toArray());
    crawlerSql(
        """
        INSERT INTO jobs.job_roles
        SELECT job_id, '{full_stack}', 'full_stack', 0.2, 'v1', 1.2
        FROM jobs.job_vectors WHERE job_id BETWEEN 100001 AND 100023
        """);
    String years = "\"experienceMin\":0,\"experienceMax\":1";
    meaning.use(ScoringF.RULE);
    assertEquals(Collections.nCopies(20, 85), scores(page(person, search(years, null))));
    turnCombinedOn();
    var first = page(person, search(years, null));
    assertEquals(Collections.nCopies(20, 100), scores(first));
    crawlerSql("UPDATE jobs.job_vector_state SET jobs_with_vector=8");
    vectors.refresh();
    assertEquals(0, vectors.size());
    crawlerSql("UPDATE jobs.jobs SET title='Edited' WHERE id=100003");
    crawlerSql("UPDATE jobs.job_roles SET job_level=4 WHERE job_id=100002");
    var tail = page(person, search(years, (String) first.get("next")));
    assertEquals(
        List.of("100003=87 Strong match", "100002=72 Good match", "100001=100 Strong match"),
        percents(tail));
    assertFalse(card(tail, "100003").get("reasons").toString().contains("Full stack"));
    assertTrue(card(tail, "100002").get("reasons").toString().contains("more senior"));
    var plain = page(person, search(years, null));
    assertEquals(Collections.nCopies(20, 85), scores(plain));
    crawlerSql("UPDATE jobs.job_vector_state SET jobs_with_vector=10");
    vectors.refresh();
    assertTrue(vectors.size() > 0);
    assertEquals(
        Collections.nCopies(3, 85),
        scores(page(person, search(years, (String) plain.get("next")))));
  }

  @Test
  void rolesControlEligibilityCreditsCardsAndAllJobsWithRuleFallback() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler()) {
      for (int i = 1; i <= 6; i++) job(c, 100000 + i, "Pune", 1, 1, GO);
    }
    vectorsFor(100001, 4, 100002, 4, 100003, 4, 100004, 4, 100005, 4);
    crawlerSql(
        """
        INSERT INTO jobs.job_roles VALUES
          (100001, '{full_stack}', 'full_stack', 0.2, 'v1'),
          (100002, '{backend,full_stack}', 'backend', 0.1, 'v1'),
          (100003, '{design_verification}', 'design_verification', 0.2, 'v1'),
          (100004, '{embedded_firmware}', 'embedded_firmware', 0.2, 'v1'),
          (100005, NULL, 'none', 0.2, 'v1')
        """);
    String years = "\"experienceMin\":0,\"experienceMax\":1";
    var filters = Profiles.JSON.readTree(search(years, null)).path("filters");
    searchData(200, "PUT", "/default", person, "{\"version\":0,\"filters\":" + filters + "}");
    matchingRead.labels.use(true);
    Map<String, Object> ranked;
    try (var scan = SqlGate.counter("JOIN publication_keys")) {
      ranked = page(person, search(years, null));
      assertEquals(1, scan.seen());
      String sql = scan.statement();
      assertEquals(1, org.springframework.util.StringUtils.countOccurrencesOf(sql, "role_labels"));
      assertTrue(sql.contains("effective_roles AS subdomains"));
      assertTrue(sql.contains("effective_roles &&"));
    }
    assertEquals(
        List.of(
            "100006=62 Good match",
            "100005=62 Good match",
            "100002=57 Possible match",
            "100001=52 Possible match"),
        percents(ranked));
    assertEquals(List.of("backend"), card(ranked, "100005").get("subdomains"));
    assertEquals(List.of("backend"), card(ranked, "100006").get("subdomains"));
    assertEquals(List.of("full_stack"), card(ranked, "100001").get("subdomains"));
    assertTrue(
        card(ranked, "100001")
            .get("reasons")
            .toString()
            .contains("Full stack is close to your Backend role."));
    var all = browse(person, "/api/jobs?q=Synthetic+engineer");
    for (String id : slugs(ranked)) assertSameScore(all, ranked, id);
    assertEquals(42, browseMatch(all, "100003").path("percent").asInt());

    String unrestricted = years + ",\"roles\":[],\"field\":";
    var chips = page(person, search(unrestricted + "\"hardware_electronics\"", null));
    assertEquals(List.of("100004", "100003"), slugs(chips));
    assertEquals(List.of(62, 62), scores(chips));
    assertEquals(
        List.of("software_it", "hardware_electronics"), card(chips, "100004").get("domains"));
    assertEquals(List.of("hardware_electronics"), card(chips, "100003").get("domains"));
    var software = page(person, search(unrestricted + "\"software_it\"", null));
    assertEquals(List.of("100006", "100005", "100004", "100002", "100001"), slugs(software));
    var reverse = page(person, search(years + ",\"roles\":[\"full_stack\"]", null));
    assertEquals(List.of("100001", "100002", "100006", "100005"), slugs(reverse));
    assertEquals(List.of(62, 57, 52, 52), scores(reverse));
    turnMeaningOn();
    assertEquals(56, scores(page(person, search(years, null))).getLast());
    crawlerSql("UPDATE jobs.jobs SET title='Edited role' WHERE id=100001");
    var changed = page(person, search(years, null));
    assertEquals(List.of("backend"), card(changed, "100001").get("subdomains"));
    assertEquals(62, ((Number) card(changed, "100001").get("matchPercent")).intValue());
  }

  @Test
  void rolePageLooksPastAnEntireWindowOfDisappearedJobs() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler()) {
      for (int i = 1; i <= 83; i++) job(c, 100000 + i, "Pune", 1, 1, GO);
    }
    matchingRead.labels.use(true);
    String filters = "\"experienceMin\":0,\"experienceMax\":1";
    var first = page(person, search(filters, null));
    assertEquals("100064", slugs(first).getLast());
    crawlerSql("DELETE FROM jobs.jobs WHERE id BETWEEN 100024 AND 100063");
    var middle = page(person, search(filters, (String) first.get("next")));
    assertEquals("100023", slugs(middle).getFirst());
    assertEquals("100004", slugs(middle).getLast());
    var last = page(person, search(filters, (String) middle.get("next")));
    assertEquals(List.of("100003", "100002", "100001"), slugs(last));
    assertNull(last.get("next"));
  }

  @Test
  void laterPagesKeepPositionsAndExplainTheNewRoleScore() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler()) {
      for (int i = 1; i <= 23; i++) job(c, 100000 + i, "Pune", 1, 1, GO);
    }
    vectorsFor(100003, 0);
    matchingRead.labels.use(true);
    String filters = "\"experienceMin\":0,\"experienceMax\":1";
    var first = page(person, search(filters, null));
    crawlerSql("INSERT INTO jobs.job_roles VALUES (100003,'{full_stack}','full_stack',0.2,'v2')");
    var tail = page(person, search(filters, (String) first.get("next")));
    assertEquals(
        List.of("100003=52 Possible match", "100002=62 Good match", "100001=62 Good match"),
        percents(tail));
    assertNotNull(card(tail, "100003").get("reasons"));
  }

  @Test
  void meaningMovesForYouAllJobsAndTheMinimumAlike() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler()) {
      job(c, 100001, "Pune", 1, 1, STACK);
      job(c, 100002, "Pune", 1, 1, STACK.replace(",\"React\"", ""));
      job(c, 100003, "Pune", 1, 1, GO);
      job(c, 100004, "Pune", 1, 1, PYTHON);
    }
    String years = "\"experienceMin\":0,\"experienceMax\":1";
    var filters = Profiles.JSON.readTree(search(years, null)).path("filters");
    searchData(200, "PUT", "/default", person, "{\"version\":0,\"filters\":" + filters + "}");
    String browse = "/api/jobs?q=Synthetic+engineer";
    var plain = page(person, search(years, null));
    assertEquals(
        List.of(
            "100001=85 Strong match",
            "100002=73 Good match",
            "100003=62 Good match",
            "100004=50 Possible match"),
        percents(plain));

    vectorsFor(100001, -6, 100002, 8, 100003, -3, 100004, 10);
    turnMeaningOn();
    var moved = page(person, search(years, null));
    assertEquals(
        List.of(
            "100002=81 Strong match",
            "100001=79 Good match",
            "100004=60 Good match",
            "100003=59 Possible match"),
        percents(moved));
    for (String slug : slugs(moved)) {
      // The reasons describe the same facts as before. Nothing on the card names the new part.
      assertNotNull(card(moved, slug).get("reasons"));
      assertEquals(card(plain, slug).get("reasons"), card(moved, slug).get("reasons"));
      assertEquals(card(plain, slug).keySet(), card(moved, slug).keySet());
    }
    var all = browse(person, browse);
    assertEquals(List.of("100004", "100003", "100002", "100001"), slugs(all));
    for (String slug : slugs(moved)) assertSameScore(all, moved, slug);

    clock.advance(Duration.ofMinutes(2));
    assertEquals(
        List.of("100002", "100001", "100004"),
        slugs(page(person, search(years + ",\"minimumMatchPercent\":60", null))));
    vectorsFor(100004, -11);
    vectors.refresh();
    var brief =
        page(person, search(years, null).replace("\"showMore\":true", "\"showMore\":false"));
    assertEquals(List.of("100002", "100001", "100003"), slugs(brief));
    assertEquals(true, brief.get("hasShowMore"));
  }

  @Test
  void laterPagesKeepThePointsOfTheFirstPage() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    var points = new ArrayList<Integer>();
    try (var c = crawler()) {
      for (int id = 100001; id <= 100024; id++) {
        job(c, id, "Pune", 1, 1, GO);
        points.addAll(List.of(id, id % 2 == 0 ? 4 : -4));
      }
    }
    vectorsFor(points.stream().mapToInt(Integer::intValue).toArray());
    turnMeaningOn();
    String filters = "\"experienceMin\":0,\"experienceMax\":1";
    var first = page(person, search(filters, null));
    assertEquals("100024=66 Good match", percents(first).getFirst());
    assertEquals("100009=58 Possible match", percents(first).getLast());
    vectorsFor(100001, 15);
    try (var c = crawler();
        var s = c.createStatement()) {
      s.executeUpdate("DELETE FROM jobs.job_vectors WHERE job_id=100003");
    }
    vectors.refresh(Duration.ZERO);
    var tail = page(person, search(filters, (String) first.get("next")));
    assertEquals(
        List.of(
            "100007=58 Possible match",
            "100005=58 Possible match",
            "100003=58 Possible match",
            "100001=58 Possible match"),
        percents(tail));
    for (String slug : slugs(tail)) assertNotNull(card(tail, slug).get("reasons"));
  }

  /**
   * A daily reload reads the old vector and is slow. Meanwhile the text changes, one search notices
   * it, and a second search is under way when the reload publishes what it read.
   */
  @Test
  void aSlowReloadCannotBringBackTheVectorOfAnOlderText() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler()) {
      job(c, 100001, "Pune", 1, 1, GO);
    }
    vectorsFor(100001, 10);
    turnMeaningOn();
    var plain = List.of("100001=62 Good match");
    assertEquals(List.of("100001=72 Good match"), meaningPercents(person));

    try (var threads = Executors.newVirtualThreadPerTaskExecutor();
        var reading = SqlGate.before("published_job_vectors WHERE model", 1)) {
      var reload = threads.submit(() -> vectors.refresh(Duration.ZERO));
      reading.await(reload);
      crawlerSql("UPDATE jobs.jobs SET title='Another synthetic engineer' WHERE id=100001");
      var first = meaningPercents(person);
      try (var asked = SqlGate.before("SELECT id,locations,experience_min,experience_max,", 1)) {
        var second = threads.submit(() -> meaningPercents(person));
        asked.await(second);
        reading.open();
        reload.get();
        asked.open();
        assertEquals(plain, second.get(), "the search that ran during the reload");
      }
      assertEquals(plain, first, "the first search after the change");
      assertEquals(plain, meaningPercents(person), "the search after the reload");
    }
    vectors.refresh();
    assertEquals(plain, meaningPercents(person));
  }

  /** Both rankings take the original generation. One spans publication of the replacement. */
  @Test
  void aHalfReadListOfChangesCannotHideANewText() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler()) {
      job(c, 100001, "Pune", 1, 1, GO);
    }
    otherJobs(2_000);
    vectorsFor(100001, 10);
    turnMeaningOn();
    assertEquals(List.of("100001=72 Good match"), meaningPercents(person));
    crawlerSql("UPDATE jobs.jobs SET title='Another synthetic engineer' WHERE id=100001");

    String candidates = "SELECT id,locations,experience_min,experience_max,";
    try (var threads = Executors.newVirtualThreadPerTaskExecutor();
        var firstGate = SqlGate.before(candidates, 1)) {
      var first = threads.submit(() -> meaningPercents(person));
      firstGate.await(first);
      otherVectors();
      vectorsFor(100001, -10);
      try (var secondGate = SqlGate.before(candidates, 1)) {
        var second = threads.submit(() -> meaningPercents(person));
        secondGate.await(second);
        // Both have captured the old generation. Free one connection for the refresh while
        // the first remains blocked. Other Spring contexts share the CI role's six slots.
        secondGate.open();
        var before = second.get();
        vectors.refresh();
        firstGate.open();
        assertEquals(List.of("100001=62 Good match"), first.get());
        assertEquals(List.of("100001=62 Good match"), before);
      }
    }
    assertEquals(List.of("100001=52 Possible match"), meaningPercents(person));
  }

  /** Points belong to a version of the text. The order of the list stays. */
  @Test
  void aNewTextLosesItsPointsOnEveryPage() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    var points = new ArrayList<Integer>();
    try (var c = crawler()) {
      for (int id = 100001; id <= 100024; id++) {
        job(c, id, "Pune", 1, 1, GO);
        points.addAll(List.of(id, id % 2 == 0 ? 4 : -4));
      }
    }
    vectorsFor(points.stream().mapToInt(Integer::intValue).toArray());
    turnMeaningOn();
    String filters = "\"experienceMin\":0,\"experienceMax\":1";
    try (var threads = Executors.newVirtualThreadPerTaskExecutor();
        var reading = SqlGate.before("WITH ORDINALITY AS ranked", 1)) {
      // The text changes after the ranking and before the cards of the first page are read.
      var search = threads.submit(() -> page(person, search(filters, null)));
      reading.await(search);
      crawlerSql("UPDATE jobs.jobs SET title='Another synthetic engineer' WHERE id=100024");
      crawlerSql("UPDATE jobs.jobs SET description_hash=sha256('new') WHERE id=100009");
      reading.open();
      var first = search.get();
      assertEquals(
          List.of("100024=62 Good match", "100022=66 Good match"), percents(first).subList(0, 2));
      assertEquals(
          List.of("100011=58 Possible match", "100009=62 Good match"),
          percents(first).subList(18, 20));
      for (String slug : slugs(first)) assertNotNull(card(first, slug).get("reasons"));

      crawlerSql("UPDATE jobs.jobs SET title='Another synthetic engineer' WHERE id=100007");
      crawlerSql("UPDATE jobs.jobs SET description_hash=sha256('new') WHERE id=100005");
      // Neither a vector for the new text nor another one for the old text changes this list.
      vectorsFor(100005, 15, 100003, 15);
      vectors.refresh();
      var tail = page(person, search(filters, (String) first.get("next")));
      assertEquals(
          List.of(
              "100007=62 Good match",
              "100005=62 Good match",
              "100003=58 Possible match",
              "100001=58 Possible match"),
          percents(tail));
      for (String slug : slugs(tail)) assertNotNull(card(tail, slug).get("reasons"));
    }
  }

  @Test
  void editedJobsUseCurrentFactsEvenWithZeroPointsOrNoVector() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler()) {
      for (int id = 100001; id <= 100023; id++) job(c, id, "Pune", 1, 1, GO);
    }
    // 100002 has a neutral vector, 100001 none, and the negative moves 100003 behind both.
    vectorsFor(100002, 0, 100003, -4);
    turnMeaningOn();
    assertEquals(2, vectors.size());
    String filters = "\"experienceMin\":0,\"experienceMax\":1";
    var first = page(person, search(filters, null));
    assertEquals("100004=62 Good match", percents(first).getLast());
    crawlerSql(
        """
        UPDATE jobs.jobs SET description_hash=sha256('new requirements'),
          details=details || '%s'::jsonb WHERE id BETWEEN 100001 AND 100003
        """
            .formatted(STACK));
    var tail = page(person, search(filters, (String) first.get("next")));
    assertEquals(
        List.of("100002=85 Strong match", "100001=85 Strong match", "100003=85 Strong match"),
        percents(tail));
    for (String slug : slugs(tail)) assertNotNull(card(tail, slug).get("reasons"));
  }

  /** Nobody can read the vectors. All other queries work. */
  @Test
  void aBlockedVectorTableCostsNoSearchItsScores() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler()) {
      job(c, 100001, "Pune", 1, 1, STACK);
      job(c, 100002, "Pune", 1, 1, GO);
    }
    String years = "\"experienceMin\":0,\"experienceMax\":1";
    var filters = Profiles.JSON.readTree(search(years, null)).path("filters");
    searchData(200, "PUT", "/default", person, "{\"version\":0,\"filters\":" + filters + "}");
    String path = "/api/jobs?q=Synthetic+engineer";
    vectorsFor(100001, -10, 100002, 15);
    turnMeaningOn();
    var moved = List.of("100002=77 Good match", "100001=75 Good match");
    var plain = List.of("100001=85 Strong match", "100002=62 Good match");
    assertEquals(moved, meaningPercents(person));
    try (var c = crawler();
        var s = c.createStatement()) {
      c.setAutoCommit(false);
      s.execute("LOCK TABLE jobs.job_vectors, jobs.job_vector_state IN ACCESS EXCLUSIVE MODE");
      long start = System.nanoTime();
      var ranked = page(person, search(years, null));
      long forYou = millisSince(start);
      for (int i = 0; i < 3; i++) {
        var all = browse(person, path);
        for (String slug : slugs(ranked)) assertSameScore(all, ranked, slug);
      }
      assertEquals(moved, percents(ranked));
      assertTrue(forYou < 1_000, "For you took " + forYou + " ms");

      // The background step gives up after its own short limit, and today's scores take over.
      start = System.nanoTime();
      vectors.refresh();
      long refresh = millisSince(start);
      assertTrue(refresh < 4_000, "the background step held a connection for " + refresh + " ms");
      clock.advance(Duration.ofSeconds(61));
      ranked = page(person, search(years, null));
      assertEquals(plain, percents(ranked));
      var all = browse(person, path);
      for (String slug : slugs(ranked)) assertSameScore(all, ranked, slug);
      c.rollback();
    }
    vectors.refresh();
    assertEquals(moved, meaningPercents(person));
  }

  @Test
  void readyRecordedSearchesAndBrowse() throws Exception {
    try (var ready = SqlGate.counter(" FROM jobs.published_ready_matching_jobs")) {
      matchingRead.configureReady("on");
      switchedOffEveryAnswerIsTheOneFromBeforeTheFeature();
      assertTrue(ready.seen() > 0);
    } finally {
      matchingRead.configureReady("off");
    }
  }

  @Test
  void readyJudgeKeepsAllPrivacyAndVersionChecks() throws Exception {
    matchingRead.configureReady("on");
    try {
      judgePrivacyRotationAndVersions();
    } finally {
      matchingRead.configureReady("off");
    }
  }

  @Test
  void readyRankingTracksChangesAndFallsBackWithoutMixingPartialRows() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    var filters =
        search(
            "\"experienceMin\":null,\"experienceMax\":null,\"locations\":[],\"remoteIndia\":false",
            null);
    try (var c = crawler();
        var s = c.createStatement()) {
      job(c, 100001, "Pune", 2, 4, STACK);
      job(c, 100002, "Mumbai", 2, 4, GO);
      List<String> changes =
          List.of(
              "UPDATE jobs.jobs SET title='Different' WHERE id=100001",
              "INSERT INTO jobs.publication_holds(job_id,reason,batch_id) VALUES"
                  + " (100001,'fixture','room')",
              "UPDATE jobs.publication_holds SET active=false,released_at=now() WHERE"
                  + " job_id=100001",
              "UPDATE jobs.jobs SET apply_by='2000-01-01' WHERE id=100001",
              "UPDATE jobs.jobs SET apply_by=NULL WHERE id=100001",
              "UPDATE jobs.job_sources SET last_seen_at=now()-interval '8 days' WHERE"
                  + " job_id=100001",
              "UPDATE jobs.job_sources SET last_seen_at=now() WHERE job_id=100001",
              "DELETE FROM jobs.jobs WHERE id=100002");
      for (String change : changes) {
        s.execute(change);
        clock.advance(Duration.ofSeconds(61));
        matchingRead.configureReady("off");
        var expected =
            withoutTimesAndCursors(
                (ObjectNode) Profiles.JSON.readTree(post(person, filters).body()));
        matchingRead.configureReady("on");
        try (var gate =
            SqlGate.counter("FROM jobs.published_ready_matching_jobs JOIN publication_keys")) {
          assertEquals(
              expected,
              withoutTimesAndCursors(
                  (ObjectNode) Profiles.JSON.readTree(post(person, filters).body())),
              change);
          assertEquals(1, gate.seen(), change);
        }
      }
      job(c, 100002, "Mumbai", 2, 4, GO);
      for (String damage :
          List.of(
              "ALTER VIEW jobs.published_ready_matching_jobs RENAME TO unavailable_matching",
              "DELETE FROM jobs.ready_matching WHERE id=100001",
              "UPDATE jobs.ready_matching SET title='damaged' WHERE id=100001",
              "TRUNCATE jobs.ready_matching")) {
        clock.advance(Duration.ofSeconds(61));
        s.execute(damage);
        try (var old = SqlGate.counter(CandidateTransferProbe.SCAN)) {
          var result = page(person, filters);
          assertEquals(Set.of("100001", "100002"), Set.copyOf(slugs(result)));
          assertEquals("Synthetic engineer", card(result, "100002").get("title"));
          assertEquals("Different", card(result, "100001").get("title"));
          assertEquals(1, old.seen(), damage);
        } finally {
          if (damage.startsWith("ALTER"))
            s.execute(
                "ALTER VIEW jobs.unavailable_matching RENAME TO published_ready_matching_jobs");
          else
            s.execute(
                "DELETE FROM jobs.ready_matching; INSERT INTO jobs.ready_matching SELECT * FROM"
                    + " jobs.matching_expected; UPDATE jobs.matching_state SET complete=true");
        }
      }
    } finally {
      matchingRead.configureReady("off");
    }
  }

  @Test
  void switchedOffEveryAnswerIsTheOneFromBeforeTheFeature() throws Exception {
    fixedJobs();
    vectorsFor(
        LongStream.range(0, 50)
            .mapToInt(i -> i % 2 == 0 ? 100001 + (int) i / 2 : i % 4 == 1 ? 15 : -15)
            .toArray());
    turnMeaningOn();
    meaning.use(null);
    vectors.refresh();
    crawlerSql(
        """
        INSERT INTO jobs.job_roles
        SELECT job_id, '{design_verification}', 'design_verification', 0.2, 'off'
        FROM jobs.job_vectors WHERE job_id BETWEEN 100001 AND 100025
        """);
    try (var reads = SqlGate.counter("role_labels");
        var levels = SqlGate.counter("job_level")) {
      assertAsBeforeMeaning("searches-before-meaning.json", answersForFixedSearches());
      assertEquals(0, reads.seen());
      assertEquals(0, levels.seen());
    }
  }

  private void fixedJobs() throws Exception {
    String[] facts = {GO, STACK, PYTHON, SUGGESTION, "{}"};
    String[] cities = {"Pune", "Mumbai", "Pune", "Bengaluru"};
    try (var c = crawler();
        var s = c.createStatement()) {
      for (int i = 0; i < 25; i++) {
        Integer years = i % 4 == 3 ? null : Integer.valueOf(i % 7);
        Integer most = years == null || i % 5 == 0 ? null : Integer.valueOf(years + i % 3);
        job(c, 100001 + i, cities[i % 4], years, most, facts[i % 5]);
      }
      s.executeUpdate(
          """
          UPDATE jobs.jobs SET posted_at=posted_at - id % 9 * interval '1 day',
            subdomains=CASE WHEN id % 8 = 0 THEN '{frontend}'::text[] ELSE subdomains END
          WHERE id BETWEEN 100001 AND 100025
          """);
    }
  }

  /**
   * Every answer for two people, the fixed jobs and a list of searches, page by page, then All
   * jobs. Left out: cursors and the times of the search and of the last check, which differ in
   * every run.
   */
  private JsonNode answersForFixedSearches() throws Exception {
    String years = "\"experienceMin\":0,\"experienceMax\":3";
    String anywhere =
        "\"experienceMin\":null,\"experienceMax\":null,\"locations\":[],\"remoteIndia\":false";
    var searches =
        List.of(
            search(years, null),
            search(anywhere, null),
            search(anywhere, null).replace("\"showMore\":true", "\"showMore\":false"),
            search(anywhere + ",\"sort\":\"newest\"", null),
            search(anywhere + ",\"minimumMatchPercent\":60", null),
            search(anywhere + ",\"useEstimatedExperience\":true,\"roles\":[\"frontend\"]", null));
    var answers = Profiles.JSON.createArrayNode();
    for (var skill : List.of("Go", "Python")) {
      var person = user(true);
      save(person, 0, skill, skill.equals("Go") ? 2 : 6);
      for (String search : searches) {
        clock.advance(Duration.ofSeconds(61));
        String cursor = "";
        do {
          String body = search.substring(0, search.length() - 1) + cursor + "}";
          var page = (ObjectNode) Profiles.JSON.readTree(post(person, body).body());
          var next = page.path("next");
          cursor = next.isString() ? ",\"cursor\":\"" + next.asText() + "\"" : "";
          answers.add(withoutTimesAndCursors(page));
        } while (!cursor.isEmpty());
      }
      var saved = Profiles.JSON.readTree(searches.get(1)).path("filters");
      searchData(200, "PUT", "/default", person, "{\"version\":0,\"filters\":" + saved + "}");
      String after = "";
      do {
        String path = "/api/jobs?q=Synthetic+engineer" + after;
        var page = (ObjectNode) Profiles.JSON.readTree(get(person, path).body());
        var next = page.path("next");
        after = next.isString() ? "&after=" + next.asText() : "";
        answers.add(withoutTimesAndCursors(page));
      } while (!after.isEmpty());
    }
    return answers;
  }

  private static ObjectNode withoutTimesAndCursors(ObjectNode page) {
    assertTrue(page.path("jobs").isArray(), page.toString());
    for (String varies : List.of("next", "prev", "snapshotAt")) page.remove(varies);
    for (var card : page.path("jobs")) {
      assertTrue(card.path("publication").isObject());
      ((ObjectNode) card).remove("publication"); // The golden predates the additive field.
      ((ObjectNode) card).remove("lastCheckedAt");
      var score = card.path("match").isObject() ? card.path("match") : card;
      if (score.has("experienceUnverified")) {
        assertTrue(score.path("cardInformation").isString());
        ((ObjectNode) score).remove("cardInformation");
      }
    }
    return page;
  }

  @Test
  void switchedOffTheVectorsAreNeitherReadNorNoticed() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler()) {
      job(c, 100001, "Pune", 1, 1, STACK);
      job(c, 100002, "Pune", 1, 1, GO);
    }
    String filters = "\"experienceMin\":0,\"experienceMax\":1";
    var before = JobsIntegrationTest.jobs(page(person, search(filters, null)));
    vectorsFor(100001, -15, 100002, 15);
    try (var c = crawler();
        var s = c.createStatement()) {
      c.setAutoCommit(false);
      // Any read of the new tables would wait for this lock until its own limit of a second.
      s.execute("LOCK TABLE jobs.job_vectors, jobs.job_vector_state IN ACCESS EXCLUSIVE MODE");
      long start = System.nanoTime();
      vectors.refresh();
      var off = JobsIntegrationTest.jobs(page(person, search(filters, null)));
      long took = Duration.ofNanos(System.nanoTime() - start).toMillis();
      c.rollback();
      assertEquals(before, off);
      assertTrue(took < 1_000, "took " + took + " ms");
    }
    assertEquals(0, vectors.size());

    // Switched on, but without a vector for these jobs, nothing changes either.
    try (var c = crawler();
        var s = c.createStatement()) {
      s.executeUpdate("UPDATE jobs.job_vectors SET vector=NULL WHERE job_id > 100000");
    }
    turnMeaningOn();
    assertEquals(before, JobsIntegrationTest.jobs(page(person, search(filters, null))));
  }

  @Test
  void aChangedTextAndEveryFailureGiveTheRuleBasedScore() throws Exception {
    // Hold JobVectors.refreshing so scheduled refreshes wait; this thread stays reentrant.
    var refreshing = JobVectors.class.getDeclaredField("refreshing");
    refreshing.setAccessible(true);
    var lock = (ReentrantLock) refreshing.get(vectors);
    lock.lock();
    try {
      var person = user(true);
      save(person, 0, "Go");
      try (var c = crawler();
          var s = c.createStatement()) {
        job(c, 100001, "Pune", 1, 1, GO);
        job(c, 100002, "Pune", 1, 1, GO);
        vectorsFor(100001, 10, 100002, -10);
        turnMeaningOn();
        var moved = List.of("100001=72 Good match", "100002=52 Possible match");
        var plain = List.of("100002=62 Good match", "100001=62 Good match");
        assertEquals(moved, meaningPercents(person));

        // The very next search after a new title no longer uses the old vector.
        s.executeUpdate("UPDATE jobs.jobs SET title='Another synthetic engineer' WHERE id=100001");
        assertEquals(
            List.of("100001=62 Good match", "100002=52 Possible match"), meaningPercents(person));
        vectorsFor(100001, 10);
        vectors.refresh();
        assertEquals(moved, meaningPercents(person));

        // Another recipe is no use to this API.
        s.executeUpdate(
            "UPDATE jobs.job_vectors SET recipe='other',"
                + " revision=nextval('jobs.job_vector_revision') WHERE job_id=100002");
        vectors.refresh();
        assertEquals(
            List.of("100001=72 Good match", "100002=62 Good match"), meaningPercents(person));
        vectorsFor(100002, -10);
        vectors.refresh();
        assertEquals(moved, meaningPercents(person));

        // The view cannot be read: the search itself still works, and so does All jobs.
        s.execute("REVOKE SELECT ON jobs.published_job_vectors FROM naukri247_api");
        try {
          assertEquals(moved, meaningPercents(person), "searches do not read the view");
          vectors.refresh();
          assertEquals(plain, meaningPercents(person));
          assertTrue(
              card(browse(person, "/api/jobs?q=synthetic+engineer"), "100001")
                  .containsKey("match"));
        } finally {
          s.execute("GRANT SELECT ON jobs.published_job_vectors TO naukri247_api");
        }
        vectors.refresh();
        assertEquals(moved, meaningPercents(person));

        // The safety stop, read by the background step and not by searches.
        for (String state :
            List.of(
                "finished_at=now() - interval '73 hours'",
                "published_jobs=100, jobs_with_vector=89",
                "recipe='other'",
                "published_jobs=0, jobs_with_vector=0")) {
          s.executeUpdate("UPDATE jobs.job_vector_state SET " + state);
          assertEquals(moved, meaningPercents(person), "not read yet: " + state);
          vectors.refresh();
          assertEquals(plain, meaningPercents(person), state);
          turnMeaningOn();
          assertEquals(moved, meaningPercents(person));
        }
        s.executeUpdate("UPDATE jobs.job_vector_state SET published_jobs=100, jobs_with_vector=90");
        vectors.refresh();
        assertEquals(moved, meaningPercents(person));
        s.executeUpdate("DELETE FROM jobs.job_vector_state");
        vectors.refresh();
        assertEquals(plain, meaningPercents(person));
        turnMeaningOn();
        s.execute("REVOKE SELECT ON jobs.published_job_vector_state FROM naukri247_api");
        try {
          vectors.refresh();
          assertEquals(plain, meaningPercents(person));
        } finally {
          s.execute("GRANT SELECT ON jobs.published_job_vector_state TO naukri247_api");
        }
        vectors.refresh();
        assertEquals(moved, meaningPercents(person));
      }
    } finally {
      lock.unlock();
    }
  }

  @Test
  void deletedAndHiddenJobsLeaveTheMemoryWithTheDailyReload() throws Exception {
    try (var c = crawler();
        var s = c.createStatement()) {
      for (long id = 100001; id <= 100005; id++) job(c, id, "Pune", 1, 1, GO);
      vectorsFor(100001, 1, 100002, 2, 100003, 3, 100004, 4, 100005, 5);
      turnMeaningOn();
      assertEquals(5, vectors.size());
      s.executeUpdate("DELETE FROM jobs.jobs WHERE id=100001");
      s.executeUpdate("UPDATE jobs.jobs SET tech_unsure=true WHERE id=100002");
      vectors.refresh();
      assertEquals(5, vectors.size());
      vectors.refresh(Duration.ZERO);
      assertEquals(3, vectors.size());
    }
  }

  @Test
  void aFullReloadAcceptsALowerMaximumAfterDeletion() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler()) {
      job(c, 100001, "Pune", 1, 1, GO);
      job(c, 100002, "Pune", 1, 1, GO);
    }
    vectorsFor(100001, 10, 100002, -10);
    turnMeaningOn();
    assertEquals(2, vectors.size());
    crawlerSql(
        """
        DELETE FROM jobs.jobs WHERE id=(
          SELECT job_id FROM jobs.job_vectors ORDER BY revision DESC LIMIT 1)
        """);
    vectors.refresh(Duration.ZERO);
    assertEquals(1, vectors.size());
    assertEquals(List.of("100001=72 Good match"), meaningPercents(person));
  }

  @Test
  void aHiddenJobNeverComesBackWithTheVectorOfItsOldText() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler()) {
      for (long id = 100001; id <= 100003; id++) job(c, id, "Pune", 1, 1, GO);
    }
    vectorsFor(100001, 10, 100002, -10, 100003, 5);
    turnMeaningOn();
    crawlerSql("UPDATE jobs.jobs SET tech_unsure=true WHERE id IN (100001, 100002)");
    assertEquals(List.of("100003=67 Good match"), meaningPercents(person));
    crawlerSql("UPDATE jobs.jobs SET title='Another synthetic engineer' WHERE id=100001");
    vectors.refresh();
    assertEquals(2, vectors.size(), "the text of one hidden job changed");
    crawlerSql("UPDATE jobs.jobs SET tech_unsure=false WHERE id IN (100001, 100002)");
    var back = List.of("100003=67 Good match", "100001=62 Good match", "100002=52 Possible match");
    assertEquals(back, meaningPercents(person));
    vectors.refresh(Duration.ZERO);
    assertEquals(back, meaningPercents(person));
  }

  @Test
  void aStalledRefreshCannotExtendEitherDeadline() throws Exception {
    try (var c = crawler()) {
      job(c, 100001, "Pune", 1, 1, GO);
    }
    vectorsFor(100001, 10);
    turnMeaningOn();
    var time = new AtomicLong(Long.MAX_VALUE - Duration.ofMinutes(2).toNanos());
    var cache = new JobVectors(jobs, meaning, 3, JobVectors.PAUSE, time::get);
    var skills = scorer.prepare(Matching.ProfileSignals.empty(), LocalDate.now());
    var roles = List.of("backend");
    int original;
    try (var connection = db.getDataSource().getConnection()) {
      original = connection.getNetworkTimeout();
    }
    cache.refresh();
    try (var threads = Executors.newVirtualThreadPerTaskExecutor();
        var gate = SqlGate.before("published_job_vectors WHERE revision >", 1)) {
      var refresh = threads.submit(() -> cache.refresh());
      gate.await(refresh);
      assertEquals(JobVectors.NETWORK_TIMEOUT_MS, gate.networkTimeout());
      time.addAndGet(Duration.ofMinutes(10).toNanos() - 1);
      assertNotNull(cache.points(skills, roles));
      time.incrementAndGet();
      assertNull(cache.points(skills, roles));
      assertFalse(refresh.isDone());
      gate.open();
      refresh.get();
      assertEquals(original, gate.timeoutBeforeReturn());
      assertNotNull(cache.points(skills, roles));
    }

    // Only two minutes of the crawler's 72 hours remain. Even a successful slow load
    // must not restart that clock when it publishes.
    crawlerSql("UPDATE jobs.job_vector_state SET finished_at=now()-interval '71 hours 58 minutes'");
    cache.refresh();
    try (var threads = Executors.newVirtualThreadPerTaskExecutor();
        var gate = SqlGate.before("published_job_vectors WHERE model", 1)) {
      var refresh = threads.submit(() -> cache.refresh(Duration.ZERO));
      gate.await(refresh);
      time.addAndGet(Duration.ofMinutes(1).toNanos());
      assertNotNull(cache.points(skills, roles));
      time.addAndGet(Duration.ofMinutes(1).toNanos());
      assertNull(cache.points(skills, roles));
      gate.open();
      refresh.get();
      assertNull(cache.points(skills, roles));
      assertEquals(original, gate.timeoutBeforeReturn());
    }
    crawlerSql("UPDATE jobs.job_vector_state SET finished_at=now()");
    cache.refresh();
    assertNotNull(cache.points(skills, roles));
  }

  /** The background step is the only reader, so only it can lose its connection. */
  @Test
  void aLoadThatBreaksHalfWayIsNeverUsed() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler()) {
      job(c, 100001, "Pune", 1, 1, GO);
    }
    otherJobs(2_000);
    vectorsFor(100001, 10);
    otherVectors();
    turnMeaningOn();
    assertEquals(List.of("100001=72 Good match"), meaningPercents(person));
    try (var threads = Executors.newVirtualThreadPerTaskExecutor();
        var started = SqlGate.after("published_job_vectors WHERE model")) {
      var reload = threads.submit(() -> vectors.refresh(Duration.ZERO));
      started.await(reload);
      // The first 500 of 2,001 rows are here.
      int reader =
          db.queryForObject(
              "SELECT pid FROM pg_stat_activity WHERE pid <> pg_backend_pid()"
                  + " AND query LIKE '%published_job_vectors WHERE model%'",
              Integer.class);
      assertTrue(db.queryForObject("SELECT pg_terminate_backend(?)", Boolean.class, reader));
      started.open();
      reload.get();
    }
    assertEquals(0, vectors.size());
    assertEquals(List.of("100001=62 Good match"), meaningPercents(person));
    vectors.refresh();
    assertEquals(List.of("100001=72 Good match"), meaningPercents(person));
  }

  @Test
  void tooManyJobsPauseTheFeatureInsteadOfLoadingAgainAndAgain() throws Exception {
    try (var c = crawler()) {
      for (long id = 100001; id <= 100004; id++) job(c, id, "Pune", 1, 1, GO);
    }
    vectorsFor(100001, 1, 100002, 2, 100003, 3);
    turnMeaningOn();
    var small = new JobVectors(jobs, meaning, 3, JobVectors.PAUSE);
    var eager = new JobVectors(jobs, meaning, 3, Duration.ZERO);
    small.refresh();
    eager.refresh();
    assertEquals(3, small.size());
    assertEquals(3, eager.size());
    vectorsFor(100004, 4);
    try (var loads = SqlGate.counter("published_job_vectors WHERE model")) {
      small.refresh();
      assertEquals(0, small.size());
      assertEquals(1, loads.seen(), "one full load finds out whether it is really too many");
      for (int i = 0; i < 5; i++) small.refresh();
      assertEquals(0, small.size());
      assertEquals(1, loads.seen(), "no further load during the pause");
    }
    eager.refresh();
    assertEquals(0, eager.size());
    crawlerSql("DELETE FROM jobs.jobs WHERE id=100001");
    eager.refresh();
    assertEquals(3, eager.size(), "after the pause it works again");
  }

  /** Memory and time with 20,000 jobs. The numbers go to the report. */
  @Test
  void meaningStaysWithinItsLimitsForTwentyThousandJobs() throws Exception {
    matchingJobs.candidateCap = FIXTURE_CAP;
    try {
      measureTwentyThousandJobs();
    } finally {
      // Later tests must not plan their queries for 20,000 jobs that are gone.
      try (var c = crawler();
          var s = c.createStatement()) {
        s.executeUpdate("DELETE FROM jobs.jobs WHERE id BETWEEN 100001 AND 120005");
        s.execute("VACUUM jobs.jobs, jobs.job_sources, jobs.job_vectors");
        JobSeed.analyzePublishedJobs(c);
      }
    }
  }

  private void measureTwentyThousandJobs() throws Exception {
    loadTwentyThousandJobs();
    try (var c = crawler();
        var s = c.createStatement()) {
      long start = System.nanoTime();
      s.executeUpdate(
          """
          INSERT INTO jobs.job_vectors (job_id, model, recipe, text_hash, vector)
          SELECT id, 'BAAI/bge-small-en-v1.5', 'r1', jobs.job_text_hash(title, description_hash),
                 decode(repeat(md5(id::text), 24), 'hex')
          FROM jobs.jobs WHERE id BETWEEN 100001 AND 120000
          """);
      report("20,000 vectors written in one statement: %d ms", millisSince(start));
      JobSeed.analyzePublishedJobs(c);
    }
    db.execute("ANALYZE app.job_actions");
    for (int rows : new int[] {9_000, 20_000}) {
      long best = Long.MAX_VALUE;
      for (int i = 0; i < 3; i++) {
        long start = System.nanoTime();
        int[] bytes = {0};
        db.query(
            "SELECT job_id, revision, vector FROM jobs.published_job_vectors ORDER BY revision"
                + " LIMIT ?",
            rs -> {
              bytes[0] += rs.getBytes(3).length;
            },
            rows);
        assertEquals(rows * Meaning.SIZE, bytes[0]);
        best = Math.min(best, millisSince(start));
      }
      report("read %,d vectors from PostgreSQL: %d ms", rows, best);
    }

    // Off since the last test, so neither the table nor any vector is in memory yet.
    long plainLists = heapWithFullLists(false, false);
    long before = JobVectorsTest.used();
    long start = System.nanoTime();
    assertEquals(Meaning.SIZE, meaning.table().skills.values().iterator().next().length);
    report(
        "profile table: %d ms, held %.1f MB",
        millisSince(start), (JobVectorsTest.used() - before) / 1e6);
    start = System.nanoTime();
    turnMeaningOn();
    long load = millisSince(start);
    assertEquals(20_000, vectors.size());
    long held = JobVectorsTest.used() - before;
    report("20,000 vectors loaded in %d ms, held with the table: %.1f MB", load, held / 1e6);
    assertTrue(held <= 15_000_000, "held " + held);

    measureWorstMemory(before, plainLists);
    // More changes than the step takes one by one: a full load.
    report("background step after 5,000 new vectors: %d ms", replaceVectors(0, 5_000));

    // Alternate, so a slow phase of the machine hits both sides. The fastest runs are compared.
    String filters =
        "\"experienceMin\":null,\"experienceMax\":null,\"locations\":[],\"remoteIndia\":false";
    var off = new ArrayList<Long>();
    var on = new ArrayList<Long>();
    var person = user(true);
    save(person, 0, "Go");
    var rule = meaning.rule();
    int[] percent = new int[2];
    var timing = SearchTiming.measure(db, "meaning");
    for (int round = 0; round < 12; round++) {
      clock.advance(Duration.ofSeconds(61));
      boolean active = round % 2 == 1;
      meaning.use(active ? rule : null);
      // A scheduled refresh can clear the cache during an off round. Start every timed
      // search with the same completed background step as after a real settings restart.
      vectors.refresh();
      assertEquals(active ? 20_000 : 0, vectors.size());
      start = System.nanoTime();
      var found = page(person, search(filters, null));
      (active ? on : off).add(millisSince(start));
      assertEquals(FIXTURE_CAP, ((Number) found.get("snapshotCount")).intValue());
      // These made-up vectors are far from every profile, so each job loses the most points. Only
      // the five newest jobs have no vector and come first. That shows that no run with the feature
      // on fell back to the plain score.
      var scores = scores(found);
      if (round < 2) percent[round] = scores.getLast();
      assertEquals(Collections.nCopies(5, percent[0]), scores.subList(0, 5), "round " + round);
      assertEquals(
          Collections.nCopies(15, percent[round % 2]), scores.subList(5, 20), "round " + round);
    }
    assertEquals(percent[0] - rule.most(), percent[1]);
    meaning.use(rule);

    // Searches while the background step replaces and tidies up what they read.
    var during = new ArrayList<Long>();
    try (var threads = Executors.newVirtualThreadPerTaskExecutor()) {
      for (int round = 0; round < 6; round++) {
        clock.advance(Duration.ofSeconds(61));
        long began = System.nanoTime();
        var search = threads.submit(() -> page(person, search(filters, null)));
        int from = round * 1_900;
        while (!search.isDone()) replaceVectors(from, 1_900);
        during.add(millisSince(began));
        assertEquals(Collections.nCopies(15, percent[1]), scores(search.get()).subList(5, 20));
      }
    }
    report("For you during such background steps, ms: %s", during);
    long after = JobVectorsTest.used() - before;
    report("held after all of this: %.1f MB", after / 1e6);
    assertTrue(after < 25_000_000, "held " + after);
    Collections.sort(off);
    Collections.sort(on);
    report("For you with 20,000 jobs, ms: off %s, on %s", off, on);
    long extra = on.getFirst() - off.getFirst();
    budgets.add(() -> timing.check("meaning", List.of(off, on), extra, 100, false));
    measureRolePages(person, filters);
    measureCombinedPages(person);
  }

  private void measureRolePages(User person, String filters) throws Exception {
    meaning.use(null);
    vectors.refresh();
    // Include all five newest jobs in the role pass so every timed page proves
    // which score was used. Both settings rank exactly the same candidates.
    vectorsFor(120001, 0, 120002, 0, 120003, 0, 120004, 0, 120005, 0);
    crawlerSql(
        """
        INSERT INTO jobs.job_roles
        SELECT job_id, '{full_stack}', 'full_stack', 0.2, 'timing'
        FROM jobs.job_vectors WHERE job_id BETWEEN 100001 AND 120005
        """);
    crawlerSql("ANALYZE jobs.job_roles");
    var off = new ArrayList<Long>();
    var on = new ArrayList<Long>();
    int plain = 0;
    var timing = SearchTiming.measure(db, "roles");
    for (int round = 0; round < 14; round++) {
      clock.advance(Duration.ofSeconds(61));
      boolean active = round % 2 == 1;
      matchingRead.labels.use(active);
      long start = System.nanoTime();
      var found = page(person, search(filters, null));
      long took = millisSince(start);
      if (round >= 2) (active ? on : off).add(took);
      assertEquals(FIXTURE_CAP, ((Number) found.get("snapshotCount")).intValue());
      if (round == 0) plain = scores(found).getFirst();
      assertEquals(Collections.nCopies(20, active ? plain - 10 : plain), scores(found));
    }
    long extra = Collections.min(on) - Collections.min(off);
    System.out.println("ROLE LABELS For you 20000 ms off " + off + " on " + on + " extra " + extra);
    budgets.add(() -> timing.check("roles", List.of(off, on), extra, 25, true));
  }

  private void measureCombinedPages(User person) throws Exception {
    matchingRead.labels.use(false);
    crawlerSql(
        """
        UPDATE jobs.jobs SET experience_min=1, experience_max=1,
          details=details || '{"skills_required":{"value":["golang","Java","React"]}}'::jsonb
        WHERE id BETWEEN 100001 AND 120005
        """);
    crawlerSql("UPDATE jobs.job_roles SET job_level=2.4 WHERE job_id BETWEEN 100001 AND 120005");
    recordLevels();
    try (var c = crawler()) {
      JobSeed.analyzePublishedJobs(c);
    }
    crawlerSql("ANALYZE jobs.job_roles");
    String filters =
        "\"experienceMin\":0,\"experienceMax\":1,\"locations\":[],\"remoteIndia\":false";
    var off = new ArrayList<Long>();
    var on = new ArrayList<Long>();
    var timing = SearchTiming.measure(db, "combined");
    for (int round = 0; round < 14; round++) {
      clock.advance(Duration.ofSeconds(61));
      boolean active = round % 2 == 1;
      meaning.use(active ? ScoringF.RULE : null);
      vectors.refresh();
      assertEquals(active ? 20_005 : 0, vectors.size());
      long start = System.nanoTime();
      var found = page(person, search(filters, null));
      long took = millisSince(start);
      if (round >= 2) (active ? on : off).add(took);
      assertEquals(FIXTURE_CAP, ((Number) found.get("snapshotCount")).intValue());
      // Five aligned vectors, then saturated negative meaning. Every job is near and
      // 1.2 levels above the search, costing 9.6 points in addition to the shift.
      var scores = scores(found);
      assertEquals(Collections.nCopies(15, active ? 37 : 85), scores.subList(5, 20));
      for (int score : scores.subList(0, 5))
        assertTrue(active ? Math.abs(score - 67) <= 1 : score == 85);
    }
    budgets.add(() -> timing.checkCombined(off, on));
    assertAll(() -> measureJudgePages(person, filters), RankingParityTest::measureRankingLoop);
  }

  /** Keep MA-14 active for both arms. Page 16 crosses the 300 remaining Strong jobs. */
  private void measureJudgePages(User person, String filters) throws Exception {
    // Align exactly the 400 newest synthetic jobs and restore the benchmark labels
    // invalidated by replacing their embeddings. All setup is outside the clocks.
    int[] pairs = new int[800];
    for (int i = 0; i < 400; i++) {
      pairs[2 * i] = 120005 - i;
      pairs[2 * i + 1] = 16;
    }
    vectorsFor(pairs);
    crawlerSql(
        """
        INSERT INTO jobs.job_roles(job_id,labels,best,gap,table_version,job_level)
        SELECT job_id,'{full_stack}','full_stack',0.2,'timing',2.4
        FROM jobs.job_vectors WHERE job_id BETWEEN 119606 AND 120005
        ON CONFLICT DO NOTHING
        """);
    vectors.refresh(Duration.ZERO);
    String firstRequest = search(filters, null);
    try (var fixture = new JudgeFixture()) {
      clock.advance(Duration.ofSeconds(61));
      page(person, firstRequest);
      var key = JudgeFixture.pending(db, person.id, 60);
      crawlerSql(
          """
          INSERT INTO jobs.judge_answers
          SELECT '%s',id,text_version,'%s', CASE WHEN id>119905 THEN 1 ELSE 2 END
          FROM jobs.published_matching_jobs WHERE id BETWEEN 119606 AND 120005
          """
              .formatted(key, MatchJudge.VERSION));
      db.update("DELETE FROM jobs.judge_requests WHERE token=?", key);
      assertEquals(
          400,
          db.queryForObject(
              "SELECT count(*) FROM jobs.judge_answers WHERE token=?", Integer.class, key));
      assertEquals(
          100,
          db.queryForObject(
              "SELECT count(*) FROM jobs.judge_answers WHERE token=? AND grade<?",
              Integer.class,
              key,
              MatchJudge.LINE));
      var firstOff = new ArrayList<Long>();
      var firstOn = new ArrayList<Long>();
      var laterOff = new ArrayList<Long>();
      var laterOn = new ArrayList<Long>();
      var timing = SearchTiming.measure(db, "judge");
      for (int round = 0; round < 14; round++) {
        clock.advance(Duration.ofSeconds(61));
        boolean active = round % 2 == 1;
        System.setProperty("NAUKRI247_JUDGE", active ? "on" : "off");
        long start = System.nanoTime();
        var found = page(person, firstRequest);
        long first = millisSince(start);
        assertEquals(20000, ((Number) found.get("snapshotCount")).intValue());
        assertEquals(active ? "119905" : "120005", slugs(found).getFirst());
        var firstScores = scores(found);
        assertTrue(firstScores.getFirst() >= 80);
        for (int number = 2; number < 16; number++) {
          found = page(person, search(filters, (String) found.get("next")));
        }
        var request = search(filters, (String) found.get("next"));
        start = System.nanoTime();
        var later = page(person, request);
        long took = millisSince(start);
        assertEquals(firstScores, scores(later));
        assertEquals(active ? "120005" : "119705", slugs(later).getFirst());
        for (var job : JobsIntegrationTest.jobs(later)) {
          assertEquals(active ? "Good match" : "Strong match", job.get("band"));
          assertEquals(active, Boolean.TRUE.equals(job.get("judgeMoved")));
        }
        if (round >= 2) {
          (active ? firstOn : firstOff).add(first);
          (active ? laterOn : laterOff).add(took);
        }
      }
      long extraFirst = Collections.min(firstOn) - Collections.min(firstOff);
      long extraLater = Collections.min(laterOn) - Collections.min(laterOff);
      report("JUDGE 20000/400/100 page 1 ms off %s on %s extra %d", firstOff, firstOn, extraFirst);
      report("JUDGE 20000/400/100 page 16 ms off %s on %s extra %d", laterOff, laterOn, extraLater);
      budgets.add(() -> timing.check("judge1", List.of(firstOff, firstOn), extraFirst, 20, true));
      budgets.add(() -> timing.check("judge16", List.of(laterOff, laterOn), extraLater, 20, true));
    }
  }

  /** Compare full lists with full lists. Each user owns one independent maximum-size snapshot. */
  private static long heapWithFullLists(boolean enabled, boolean combined) {
    var lists = new MatchingJobs.Snapshots();
    var now = Instant.now();
    int count = FIXTURE_CAP;
    for (int user = 1; user <= MatchingJobs.MAX_SNAPSHOTS; user++) {
      lists.put(
          "list" + user,
          new MatchingJobs.Snapshot(
              user,
              1,
              "synthetic",
              LocalDate.ofInstant(now, ZoneOffset.UTC),
              new MatchingJobsRead.Watermark(now.atOffset(ZoneOffset.UTC), 42),
              now,
              new long[count],
              combined ? null : new byte[count],
              combined ? null : new byte[count],
              enabled ? new byte[combined ? 3 * count : count] : null,
              enabled ? new long[count] : null,
              false,
              false),
          now);
    }
    long heap = JobVectorsTest.used();
    java.lang.ref.Reference.reachabilityFence(lists);
    return heap;
  }

  private void measureWorstMemory(long before, long plainLists) throws Exception {
    // Reach the last occupied place before compaction at 1.5 * 20,000 + BLOCK.
    var changes = new ArrayList<Long>();
    for (int round = 0; round < 5; round++) changes.add(replaceVectors(round * 1_900, 1_900));
    replaceVectors(9_500, 500 + JobVectors.Loaded.BLOCK);
    var stalled =
        vectors.points(
            scorer.prepare(Matching.ProfileSignals.empty(), LocalDate.now()), List.of("backend"));
    assertNotNull(stalled);
    long worn = JobVectorsTest.used() - before;
    assertTrue(worn <= 15_000_000, "before compaction " + worn);
    try (var threads = Executors.newVirtualThreadPerTaskExecutor();
        var gate = SqlGate.beforeCommit("published_job_vectors WHERE model")) {
      var reload = threads.submit(() -> vectors.refresh(Duration.ZERO));
      gate.await(reload);
      long peak = heapWithFullLists(true, false) - plainLists;
      long combined = heapWithFullLists(true, true) - plainLists;
      java.lang.ref.Reference.reachabilityFence(stalled);
      gate.open();
      reload.get();
      assertEquals(20_000, vectors.size());
      report("background step after 1,900 new vectors, ms: %s", changes);
      report(
          "held after 11,024 replacements: %.2f MB, with reload and 64 full lists: %.2f MB",
          worn / 1e6, peak / 1e6);
      report("scoring 2 with reload and 64 full lists: %.2f MB", combined / 1e6);
      assertTrue(combined <= 35_000_000, "scoring 2 heap delta " + combined);
      assertTrue(peak <= 35_000_000, "combined heap delta " + peak);
    }
  }

  private static List<Integer> scores(Map<String, Object> page) {
    return JobsIntegrationTest.jobs(page).stream()
        .map(job -> ((Number) job.get("matchPercent")).intValue())
        .toList();
  }

  /** New vectors for some of the 20,000 jobs. Returns the milliseconds of the background step. */
  private long replaceVectors(int from, int count) throws Exception {
    crawlerSql(
        "UPDATE jobs.job_vectors SET revision=nextval('jobs.job_vector_revision'),"
            + " vector=decode(repeat(md5((job_id + revision)::text), 24), 'hex') WHERE job_id"
            + " BETWEEN %d AND %d".formatted(100001 + from, 100000 + from + count));
    long start = System.nanoTime();
    vectors.refresh();
    long took = millisSince(start);
    assertEquals(20_000, vectors.size());
    return took;
  }

  private void loadTwentyThousandJobs() throws Exception {
    try (var c = crawler();
        var s = c.createStatement()) {
      job(c, 100001, "Pune", 0, 1, "{}");
      s.executeUpdate(TWENTY_THOUSAND);
      JobSeed.confirmFixtures(c, 100002, 120005);
      s.executeUpdate(
          "UPDATE jobs.jobs SET posted_at=(SELECT posted_at FROM jobs.jobs WHERE id=120005),"
              + " first_seen_at=now() WHERE id=100001");
    }
  }

  private static long millisSince(long start) {
    return Duration.ofNanos(System.nanoTime() - start).toMillis();
  }

  private static void report(String format, Object... values) {
    System.out.println("MEANING " + format.formatted(values));
  }

  /** Fresh percentages for the two test jobs, outside the limit of new searches per minute. */
  private List<String> meaningPercents(User user) throws Exception {
    clock.advance(Duration.ofSeconds(61));
    return percents(page(user, search("\"experienceMin\":0,\"experienceMax\":1", null)));
  }

  private static List<String> percents(Map<String, Object> page) {
    return JobsIntegrationTest.jobs(page).stream()
        .map(job -> job.get("slug") + "=" + job.get("matchPercent") + " " + job.get("band"))
        .toList();
  }

  private static void recordLevels() throws Exception {
    crawlerSql(
        """
        UPDATE jobs.job_vector_state SET levels_finished_at=now(),
          level_published_jobs=published_jobs, jobs_with_level=published_jobs
        """);
  }

  private void turnCombinedOn() throws Exception {
    turnMeaningOn();
    recordLevels();
    meaning.use(ScoringF.RULE);
    vectors.refresh();
  }

  /** The feature as the running API sees it after a finished vector run. */
  private void turnMeaningOn() throws Exception {
    try (var c = crawler();
        var s = c.createStatement()) {
      s.executeUpdate(
          """
          INSERT INTO jobs.job_vector_state
            (model, recipe, finished_at, published_jobs, jobs_with_vector)
          VALUES ('BAAI/bge-small-en-v1.5', 'r1', now(), 10, 10)
          ON CONFLICT (singleton) DO UPDATE SET model=EXCLUDED.model, recipe=EXCLUDED.recipe,
            finished_at=EXCLUDED.finished_at, published_jobs=10, jobs_with_vector=10
          """);
    }
    meaning.use(MeaningTest.RULE);
    vectors.refresh();
  }

  /** Pairs of job ID and points. Each job gets a vector that earns the saved test profile them. */
  private void vectorsFor(int... jobsAndPoints) throws Exception {
    var skills =
        Stream.of("Go", "Java", "React", "Kubernetes", "PostgreSQL")
            .map(Matching::canonicalKey)
            .toList();
    float[] profile = meaning.table().profile(skills, List.of("backend"));
    try (var c = crawler();
        var ps =
            c.prepareStatement(
                """
                INSERT INTO jobs.job_vectors (job_id, model, recipe, text_hash, vector)
                SELECT id, 'BAAI/bge-small-en-v1.5', 'r1',
                       jobs.job_text_hash(title, description_hash), ?
                FROM jobs.jobs WHERE id=?
                ON CONFLICT (job_id) DO UPDATE SET recipe=EXCLUDED.recipe, vector=EXCLUDED.vector,
                  text_hash=EXCLUDED.text_hash, revision=nextval('jobs.job_vector_revision')
                """)) {
      for (int i = 0; i < jobsAndPoints.length; i += 2) {
        ps.setBytes(1, MeaningTest.jobVectorFor(profile, jobsAndPoints[i + 1]));
        ps.setLong(2, jobsAndPoints[i]);
        assertEquals(1, ps.executeUpdate());
      }
    }
  }

  private static void crawlerSql(String sql) throws Exception {
    try (var c = crawler();
        var s = c.createStatement()) {
      s.executeUpdate(sql);
    }
  }

  /** Copies of job 100001 from 100002 on. The site does not show them, the vector table does. */
  private static void otherJobs(int count) throws Exception {
    crawlerSql(
        """
        INSERT INTO jobs.jobs
          (id, company_id, title, locations, country_codes, work_mode, job_type, posted_at,
           first_seen_at, description_hash, content_hash, domains, subdomains, tech_unsure)
        OVERRIDING SYSTEM VALUE
        SELECT g, company_id, 'Hidden engineer ' || g, locations, country_codes, work_mode, job_type,
          posted_at, first_seen_at, description_hash, content_hash, domains, subdomains, true
        FROM jobs.jobs CROSS JOIN generate_series(100002, 100001 + %d) AS g WHERE id=100001
        """
            .formatted(count));
  }

  /** One new vector for each of {@link #otherJobs}, in one statement. */
  private static void otherVectors() throws Exception {
    crawlerSql(
        """
        INSERT INTO jobs.job_vectors (job_id, model, recipe, text_hash, vector)
        SELECT id, 'BAAI/bge-small-en-v1.5', 'r1', jobs.job_text_hash(title, description_hash),
               decode(repeat(md5(id::text), 24), 'hex')
        FROM jobs.jobs WHERE id > 100001 AND tech_unsure
        ON CONFLICT (job_id) DO UPDATE SET vector=EXCLUDED.vector,
          revision=nextval('jobs.job_vector_revision')
        """);
  }

  private record User(long id, String token) {}

  private User user(boolean acknowledged) {
    String name = "matchingseeker" + USERS.incrementAndGet();
    long id =
        db.queryForObject(
            """
            INSERT INTO app.users(email,email_verified_at,username,full_name,created_at,last_login_at,
                profile_prompt_ack_at) VALUES (?,now(),?,'Private Synthetic Name',now(),now(),?)
            RETURNING id
            """,
            Long.class,
            name + "@example.test",
            name,
            acknowledged ? accounts.now() : null);
    ConsentFixture.accepted(accounts, id);
    return new User(id, accounts.transaction(() -> accounts.issueSession(id)).token());
  }

  private void save(User user, long version, String skill) {
    save(user, version, skill, 2);
  }

  private void save(User user, long version, String skill, int years) {
    var document =
        Profiles.JSON.readTree(
            """
            {"version":%d,"profile":{
              "basics":{"name":"Private Synthetic Name","headline":"Private headline","city":"Private city"},
              "education":[{"institute":"Private School","degree":"Bachelor's","branch":"Computer Science","grade":"8.2"}],
              "availability":{"graduation":"2026-06-01"},
              "skills":[{"name":"%s"},{"name":"Java"},{"name":"React"},{"name":"Kubernetes"},{"name":"PostgreSQL"}],
              "preferences":{"roles":["backend"],"jobTypes":["full_time"],"workModes":["hybrid"],
              "locations":["Pune"],"remoteIndia":true},"experienceOverride":%d}}
            """
                .formatted(version, skill, years));
    var saved = profiles.save(user.token, document);
    assertEquals(true, ((Map<?, ?>) saved.get("computed")).get("complete"));
  }

  private static Connection crawler() throws Exception {
    return JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
  }

  private void job(Connection c, long id, String city, Integer min, Integer max, String details)
      throws Exception {
    JobSeed.insert(
        c,
        companies,
        JobSeed.job(
            id,
            "Synthetic engineer",
            COMPANY,
            "software_it",
            city,
            "full-time",
            min,
            max,
            "2026-11-04T00:00:00Z",
            "https://example.test/jobs/" + id,
            "Synthetic requirements for " + id));
    try (var ps =
        c.prepareStatement(
            """
            UPDATE jobs.jobs SET work_mode='hybrid', subdomains='{backend}', seniority='senior',
              details=?::jsonb || '{"work_mode":{"value":"hybrid","source":"api","confidence":"high"}}'
            WHERE id=?
            """)) {
      ps.setString(1, details);
      ps.setLong(2, id);
      ps.executeUpdate();
    }
  }

  private static String search(String filters, String cursor) {
    return "{\"filters\":{\"includeCompanies\":[\""
        + COMPANY
        + "\"],\"showMore\":true,"
        + filters
        + "}"
        + (cursor == null ? "" : ",\"cursor\":\"" + cursor + "\"")
        + "}";
  }

  private HttpResponse<String> post(User user, String body) throws Exception {
    return post(PATH, "__Host-naukri247_session", user.token, body);
  }

  private HttpRequest searchRequest(
      String method, String route, User user, String body, boolean csrf) {
    var request =
        HttpRequest.newBuilder(URI.create("http://127.0.0.1:" + port + SEARCH + route))
            .header("Origin", "https://naukri247.test")
            .header("Content-Type", "application/json")
            .method(
                method,
                body == null
                    ? HttpRequest.BodyPublishers.noBody()
                    : HttpRequest.BodyPublishers.ofString(body));
    if (user != null) {
      request.header("Cookie", "__Host-naukri247_session=" + user.token);
      if (csrf) request.header("X-CSRF-Token", accounts.csrf(user.token));
    }
    return request.build();
  }

  private HttpResponse<String> searchCall(
      String method, String route, User user, String body, boolean csrf) throws Exception {
    var result =
        HTTP.send(
            searchRequest(method, route, user, body, csrf), HttpResponse.BodyHandlers.ofString());
    assertEquals("private, no-store", result.headers().firstValue("Cache-Control").orElseThrow());
    return result;
  }

  private tools.jackson.databind.JsonNode searchData(
      int status, String method, String route, User user, String body) throws Exception {
    var result = searchCall(method, route, user, body, true);
    assertEquals(status, result.statusCode(), result.body());
    assertFalse(result.body().contains("Private Synthetic Name"));
    return Profiles.JSON.readTree(result.body());
  }

  private HttpResponse<String> post(String path, String cookie, String token, String body)
      throws Exception {
    var request =
        HttpRequest.newBuilder(URI.create("http://127.0.0.1:" + port + path))
            .header("Origin", "https://naukri247.test")
            .header("Content-Type", "application/json")
            .POST(HttpRequest.BodyPublishers.ofString(body));
    if (token != null)
      request.header("Cookie", cookie + "=" + token).header("X-CSRF-Token", accounts.csrf(token));
    var response = HTTP.send(request.build(), HttpResponse.BodyHandlers.ofString());
    assertEquals("private, no-store", response.headers().firstValue("Cache-Control").orElseThrow());
    for (String privateValue :
        List.of(
            "Private Synthetic Name",
            "Private headline",
            "Private city",
            "Private School",
            "@example.test",
            "Privacy canary",
            "\"profileVersion\"",
            "\"userId\"")) assertFalse(response.body().contains(privateValue), privateValue);
    return response;
  }

  private static void error(HttpResponse<String> response, int status, String code)
      throws Exception {
    assertEquals(status, response.statusCode(), response.body());
    assertEquals(Map.of("code", code), JSONObjectUtils.parse(response.body()));
  }

  private Map<String, Object> page(User user, String request) throws Exception {
    var response = post(user, request);
    assertEquals(200, response.statusCode(), response.body());
    return JSONObjectUtils.parse(response.body());
  }

  private static List<String> slugs(Map<String, Object> page) {
    return JobsIntegrationTest.slugs(page);
  }

  private static Map<String, Object> card(Map<String, Object> page, String slug) {
    return JobsIntegrationTest.jobs(page).stream()
        .filter(job -> slug.equals(job.get("slug")))
        .findFirst()
        .orElseThrow();
  }
}
