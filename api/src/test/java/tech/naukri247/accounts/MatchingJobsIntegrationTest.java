package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import com.nimbusds.jose.util.JSONObjectUtils;
import java.net.URI;
import java.net.http.*;
import java.sql.Connection;
import java.sql.Statement;
import java.time.*;
import java.util.*;
import java.util.concurrent.atomic.AtomicLong;
import java.util.stream.LongStream;
import org.junit.jupiter.api.*;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.web.server.LocalServerPort;
import org.springframework.jdbc.core.JdbcTemplate;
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
  static final AtomicLong USERS = new AtomicLong();
  static final HttpClient HTTP = HttpClient.newHttpClient();

  @LocalServerPort int port;
  @Autowired Accounts accounts;
  @Autowired Profiles profiles;
  @Autowired ProfileCatalog catalog;
  @Autowired SearchPreferences searches;
  @Autowired MatchingJobsRead matchingRead;
  @Autowired Matching scorer;
  @Autowired JdbcTemplate db;
  final Map<String, Long> companies = new HashMap<>();

  @BeforeEach
  void resetClock() {
    clock.reset();
  }

  @AfterEach
  void clearJobs() throws Exception {
    try (var c = crawler();
        var s = c.createStatement()) {
      s.executeUpdate("DELETE FROM jobs.jobs WHERE id BETWEEN 100001 AND 120005");
      s.executeUpdate(
          "DELETE FROM jobs.boards WHERE company_id IN (SELECT id FROM jobs.companies WHERE"
              + " domain='syntheticmatchingcompany.example')");
      s.executeUpdate("DELETE FROM jobs.companies WHERE domain='syntheticmatchingcompany.example'");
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
            where, OffsetDateTime.parse("2000-01-01T00:00:00Z"), 100000, 100003, 20);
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
    assertTrue(matchingRead.browseOpenings(new Long[Jobs.PAGE + 1]).isEmpty());
    assertEquals(
        List.of(100022L),
        matchingRead.browseOpenings(new Long[] {100022L}).stream()
            .map(Matching.JobOpening::id)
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
        matchingRead.browseOpenings(all.stream().map(Long::valueOf).toArray(Long[]::new));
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
    assertEquals(true, second.get("newJobsAvailable"));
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
  void narrowsTheFullTwentyThousandCandidatePathAfterSqlFilters() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler();
        var s = c.createStatement()) {
      job(c, 100001, "Pune", 0, 1, "{}");
      s.executeUpdate(
          """
          INSERT INTO jobs.jobs
            (id, company_id, title, locations, country_codes, work_mode, job_type,
             posted_at, first_seen_at, description_hash, content_hash, domains, subdomains, seniority, details)
          OVERRIDING SYSTEM VALUE
          SELECT g, company_id, 'Synthetic candidate ' || g,
            CASE WHEN g <= 100003 THEN ARRAY['Pune'] ELSE ARRAY['Mumbai'] END,
            country_codes, work_mode, job_type,
            CASE WHEN g = 100003 THEN now() - interval '5 days' ELSE now() END,
            first_seen_at, description_hash, content_hash, domains, subdomains, seniority, details
          FROM jobs.jobs CROSS JOIN generate_series(100002, 120005) AS g WHERE id=100001
          """);
      JobSeed.confirmFixtures(c, 100002, 120005);
      s.executeUpdate(
          "UPDATE jobs.jobs SET posted_at=(SELECT posted_at FROM jobs.jobs WHERE id=120005) WHERE"
              + " id=100001");
    }
    long start = System.nanoTime();
    var broad =
        page(
            person,
            search(
                "\"experienceMin\":null,\"experienceMax\":null,\"locations\":[],\"remoteIndia\":false",
                null));
    System.out.println(
        "20k broad page ms: " + Duration.ofNanos(System.nanoTime() - start).toMillis());
    assertEquals(true, broad.get("narrowed"));
    assertEquals(MatchingJobs.CANDIDATE_CAP, ((Number) broad.get("snapshotCount")).intValue());
    assertEquals("120005", slugs(broad).getFirst());
    assertNotNull(broad.get("next"));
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

  /** Temporary probe: prints the plans of the broad 20,000-job query in several database states. */
  @Test
  void aaaExplainsTheFullCandidateQuery() throws Exception {
    var person = user(true);
    save(person, 0, "Go");
    try (var c = crawler();
        var s = c.createStatement()) {
      job(c, 100001, "Pune", 0, 1, "{}");
      s.executeUpdate(
          """
          INSERT INTO jobs.jobs
            (id, company_id, title, locations, country_codes, work_mode, job_type,
             posted_at, first_seen_at, description_hash, content_hash, domains, subdomains, seniority, details)
          OVERRIDING SYSTEM VALUE
          SELECT g, company_id, 'Synthetic candidate ' || g,
            CASE WHEN g <= 100003 THEN ARRAY['Pune'] ELSE ARRAY['Mumbai'] END,
            country_codes, work_mode, job_type,
            CASE WHEN g = 100003 THEN now() - interval '5 days' ELSE now() END,
            first_seen_at, description_hash, content_hash, domains, subdomains, seniority, details
          FROM jobs.jobs CROSS JOIN generate_series(100002, 120005) AS g WHERE id=100001
          """);
      JobSeed.confirmFixtures(c, 100002, 120005);
    }
    String url = System.getenv("NAUKRI247_DATABASE_URL");
    try (var c =
            java.sql.DriverManager.getConnection(
                url,
                System.getenv("NAUKRI247_DATABASE_USER"),
                System.getenv("NAUKRI247_DATABASE_PASSWORD"));
        var owner = crawler();
        var s = owner.createStatement()) {
      var api =
          new JdbcTemplate(
              new org.springframework.jdbc.datasource.SingleConnectionDataSource(c, true));
      for (String setting :
          List.of("server_version", "jit", "jit_above_cost", "work_mem", "random_page_cost"))
        say(setting + "=" + api.queryForObject("SHOW " + setting, String.class));
      say("jit available=" + api.queryForObject("SELECT pg_jit_available()", Boolean.class));
      explain(api, person.id, "1 as the test finds it");
      explain(api, person.id, "1b same again");
      for (String table : List.of("jobs", "job_sources", "companies", "boards")) {
        s.execute("ALTER TABLE jobs." + table + " SET (autovacuum_enabled=false)");
        s.execute("SELECT pg_clear_relation_stats('jobs','" + table + "')");
        s.execute(
            "SELECT count(pg_clear_attribute_stats('jobs','"
                + table
                + "',attname,false)) FROM pg_attribute WHERE attrelid='jobs."
                + table
                + "'::regclass AND attnum>0 AND NOT attisdropped");
      }
      explain(api, person.id, "2 no statistics at all");
      s.execute("ANALYZE jobs.jobs, jobs.job_sources");
      explain(api, person.id, "3 the two main tables analyzed");
      s.execute("ANALYZE jobs.jobs, jobs.job_sources, jobs.companies, jobs.boards");
      explain(api, person.id, "4 all four tables analyzed");
      api.execute("SET jit=off");
      explain(api, person.id, "5 all four analyzed, jit off");
      s.execute("SELECT pg_clear_relation_stats('jobs','jobs')");
      s.execute("SELECT pg_clear_relation_stats('jobs','job_sources')");
      explain(api, person.id, "6 row counts cleared, jit off");
      for (String table : List.of("jobs", "job_sources", "companies", "boards"))
        s.execute("ALTER TABLE jobs." + table + " RESET (autovacuum_enabled)");
      s.execute("ANALYZE jobs.jobs, jobs.job_sources, jobs.companies, jobs.boards");
    }
    fail("plan probe finished");
  }

  private static void say(String line) {
    System.out.println("PLAN " + line);
  }

  private void explain(JdbcTemplate api, long user, String state) {
    say("######## " + state);
    api.query(
        "SELECT c.relname,c.reltuples::bigint,c.relpages,s.last_analyze,s.last_autoanalyze FROM"
            + " pg_class c JOIN pg_stat_all_tables s ON s.relid=c.oid WHERE c.oid IN"
            + " (SELECT oid FROM pg_class WHERE relname IN ('jobs','job_sources','companies',"
            + "'boards') AND relkind='r')",
        rs -> {
          say(
              rs.getString(1)
                  + " rows="
                  + rs.getLong(2)
                  + " pages="
                  + rs.getLong(3)
                  + " analyze="
                  + rs.getString(4)
                  + " auto="
                  + rs.getString(5));
        });
    var query =
        MatchingFilters.parse(
                Profiles.JSON.readTree(
                    "{\"includeCompanies\":[\""
                        + COMPANY
                        + "\"],\"showMore\":true,\"experienceMin\":null,\"experienceMax\":null,"
                        + "\"locations\":[],\"remoteIndia\":false}"),
                Profiles.JSON.readTree(
                    "{\"roles\":[\"backend\"],\"jobTypes\":[\"full_time\"],\"workModes\":[\"hybrid\"]}"),
                2,
                LocalDate.ofInstant(clock.instant(), ZoneOffset.UTC),
                catalog)
            .search();
    var where = matchingRead.filters(user, query, Matching.ProfileSignals.empty());
    var args = new ArrayList<>(where.args);
    args.add(20001);
    String sql =
        "SELECT id,locations,experience_min,experience_max,fresher_tier,subdomains,seniority,"
            + "seniority_confidence,published_work_mode,remote_scope,skills_required,"
            + "skills_preferred,suggested_min,suggested_max,suggested_label,suggested_cohort,"
            + "suggested_method,suggested_evidence_date,suggested_employers,suggested_posts"
            + " FROM jobs.published_matching_jobs"
            + where.sql
            + " ORDER BY listed_at DESC, id DESC LIMIT ?";
    long start = System.nanoTime();
    api.query("EXPLAIN (ANALYZE, BUFFERS) " + sql, rs -> { say(rs.getString(1)); }, args.toArray());
    say("explain ms " + Duration.ofNanos(System.nanoTime() - start).toMillis());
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
            null));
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
