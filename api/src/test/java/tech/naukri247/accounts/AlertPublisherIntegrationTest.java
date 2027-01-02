package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.net.URI;
import java.net.http.*;
import java.sql.Timestamp;
import java.time.*;
import java.util.*;
import java.util.concurrent.*;
import java.util.stream.IntStream;
import org.junit.jupiter.api.*;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.web.server.LocalServerPort;
import org.springframework.core.env.Environment;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.transaction.support.TransactionSynchronizationManager;
import tools.jackson.databind.JsonNode;

class AlertPublisherIntegrationTest extends JobsIntegrationSupport {
  private static final String ORIGIN = "https://naukri247.test";
  private static final String PATH = "/api/account/email-alerts";
  private static final String COMPANY = "Synthetic Alert Company";
  private static final long BASE = 150000;
  private static final String ON = "{\"enabled\":true}";
  private static final String OFF = "{\"enabled\":false}";
  private static final HttpClient HTTP = HttpClient.newHttpClient();
  private static final List<String> REQUIRED = names("Required", 9);
  private static final List<String> KNOWN_PREFERRED = names("Preferred", 2);
  private static final List<String> STRONG =
      List.of("Required0", "Required1", "Required2", "Unmatched0", "Unmatched1");
  private static final List<String> GOOD_75 =
      List.of("Required0", "Required1", "Unmatched0", "Unmatched1");
  private static final List<String> GOOD_70 = List.of("Required0", "Unmatched0", "Unmatched1");
  private static final List<String> GOOD_60 =
      List.of("Required0", "Unmatched0", "Unmatched1", "Unmatched2", "Unmatched3");
  private static final List<String> POSSIBLE_50 = List.of("Unmatched0", "Unmatched1", "Unmatched2");

  @LocalServerPort int port;
  @Autowired Accounts accounts;
  @Autowired EmailAlerts alerts;
  @Autowired Profiles profiles;
  @Autowired SearchPreferences searches;
  @Autowired MatchingJobs matchingJobs;
  @Autowired MatchingJobsRead read;
  @Autowired Matching matching;
  @Autowired Settings settings;
  @Autowired AlertPublisher publisher;
  @Autowired Environment environment;
  @Autowired FakeDigestSender mail;
  @Autowired JdbcTemplate db;
  @Autowired Meaning meaning;
  @Autowired JobVectors vectors;
  final Map<String, Long> companies = new HashMap<>();

  @BeforeEach
  void reset() {
    accounts.openings.clear();
    clock.instant = Instant.parse("2026-12-07T18:20:00Z"); // 23:50 IST
    resetBudget();
    mail.messages.clear();
    mail.next = AlertEmailSender.Outcome.ACCEPTED;
    mail.delay = null;
  }

  @AfterEach
  void clean() throws Exception {
    read.labels.use(false);
    db.update(
        "DELETE FROM app.security_log WHERE user_id IN (SELECT id FROM app.users WHERE username"
            + " LIKE 'alert-ci-%')");
    db.update(
        "DELETE FROM app.sessions WHERE user_id IN (SELECT id FROM app.users WHERE username LIKE"
            + " 'alert-ci-%')");
    db.update("DELETE FROM app.users WHERE username LIKE 'alert-ci-%'");
    resetBudget();
    clock.reset();
    crawlerSql("DELETE FROM jobs.jobs WHERE id BETWEEN 150000 AND 150299");
    crawlerSql(
        "DELETE FROM jobs.boards WHERE company_id IN (SELECT id FROM jobs.companies WHERE"
            + " domain='syntheticalertcompany.example')");
    crawlerSql("DELETE FROM jobs.companies WHERE domain='syntheticalertcompany.example'");
  }

  @Test
  void oneDigestLinkCoversAllQualifyingCopies() throws Exception {
    var user = user("copies", true);
    optIn(user);
    clock.advance(Duration.ofMinutes(11));
    for (int i = 1; i <= 3; i++) job(i, "Bengaluru", clock.instant(), STRONG, List.of());
    crawlerSql(
        """
        UPDATE jobs.jobs a SET title=b.title,description=b.description,description_hash=b.description_hash
        FROM jobs.jobs b WHERE a.id=150002 AND b.id=150001
        """);
    dispatch(publisher);
    assertEquals(List.of(BASE + 1, BASE + 3), mail.ids(0));
    assertEquals(BASE + 3, checkpoint(user));
  }

  @Test
  void settingsArePrivateOffByDefaultAndOptOutSurvivesLostEligibility() throws Exception {
    var owner = user("owner", false);
    var other = user("other", true);
    for (var relation :
        List.of("email_alert_preferences", "email_alert_deliveries", "email_alert_budget")) {
      assertFalse(
          db.queryForObject(
              "SELECT has_table_privilege('naukri247_crawler', ?, 'SELECT,INSERT,UPDATE,DELETE')",
              Boolean.class,
              "app." + relation));
    }
    assertResponse(call(null, "GET", PATH, null, ORIGIN, false), 401);
    var initial = assertResponse(call(owner, "GET", PATH, null, ORIGIN, true), 200);
    assertEquals(
        Profiles.JSON.readTree(
            """
            {"enabled":false,"emailVerified":true,"profileComplete":false,"deliveryEnabled":false}
            """),
        initial);
    assertResponse(call(owner, "PUT", PATH, ON, ORIGIN, true), 409);
    assertResponse(call(other, "PUT", PATH, ON, "https://wrong.example", true), 403);
    assertResponse(call(other, "PUT", PATH, ON, ORIGIN, false), 403);
    assertResponse(call(other, "PUT", PATH + "?user=" + owner.id, ON, ORIGIN, true), 400);
    assertResponse(
        call(other, "PUT", PATH, "{\"enabled\":true,\"userId\":" + owner.id + "}", ORIGIN, true),
        400);
    assertTrue(
        assertResponse(call(other, "PUT", PATH, ON, ORIGIN, true), 200)
            .path("enabled")
            .asBoolean());
    assertFalse(
        assertResponse(call(owner, "GET", PATH, null, ORIGIN, true), 200)
            .path("enabled")
            .asBoolean());

    db.update("DELETE FROM app.profiles WHERE user_id=?", other.id);
    var paused = assertResponse(call(other, "GET", PATH, null, ORIGIN, true), 200);
    assertTrue(paused.path("enabled").asBoolean());
    assertFalse(paused.path("profileComplete").asBoolean());
    assertFalse(
        assertResponse(call(other, "PUT", PATH, OFF, ORIGIN, true), 200)
            .path("enabled")
            .asBoolean());
    db.update("UPDATE app.users SET status='locked' WHERE id=?", other.id);
    assertResponse(call(other, "GET", PATH, null, ORIGIN, true), 403);
    assertResponse(call(other, "PUT", PATH, ON, ORIGIN, true), 403);
  }

  @Test
  void defaultSearchBandVisibilityFreshnessAndProfileResetShareTheMatchingContract()
      throws Exception {
    var user = user("matching", true);
    job(0, "Pune", clock.instant().minusSeconds(5), STRONG, List.of());
    crawlerSql("UPDATE jobs.jobs SET posted_at=NULL WHERE id=150000");
    optIn(user);
    var saved =
        accounts.transaction(
            () ->
                searches.saveDefault(
                    user.id,
                    0,
                    filters(
                        """
                        {"locations":["Pune"],"includeCompanies":["Synthetic Alert Company"],"minimumMatchPercent":78}
                        """)));
    clock.advance(Duration.ofMinutes(1));
    // Seven matched weight units out of twelve keep this just below Strong.
    job(
        1,
        "Pune",
        clock.instant(),
        List.of("Required0", "Required1", "Unmatched0"),
        List.of("Preferred0", "Unmatched1", "Unmatched2"));
    job(2, "Pune", clock.instant(), STRONG, List.of());
    job(3, "Pune", clock.instant(), STRONG, List.of());
    job(4, "Pune", clock.instant(), STRONG, List.of());
    job(5, "Pune", clock.instant(), STRONG, List.of());
    job(6, "Pune", clock.instant(), STRONG, List.of());
    job(7, "Bengaluru", clock.instant(), STRONG, List.of());
    crawlerSql(
        "UPDATE jobs.jobs SET posted_at='2026-12-07T18:21:00Z', updated_at=now() WHERE id=150000");
    assertEquals(
        List.of(BASE + 1),
        read
            .alertCandidates(
                new MatchingJobsRead.Where(),
                clock.instant().minusSeconds(60).atOffset(ZoneOffset.UTC),
                BASE - 1,
                BASE + 1,
                10,
                false)
            .stream()
            .map(candidate -> candidate.opening().id())
            .toList());
    crawlerSql("UPDATE jobs.jobs SET apply_by=DATE '2000-01-01' WHERE id=150005");
    crawlerSql("UPDATE jobs.jobs SET country_codes='{US}' WHERE id=150006");
    db.update(
        "INSERT INTO app.job_actions VALUES (?,?,'hidden'),(?,?,'not_interested')",
        user.id,
        BASE + 3,
        user.id,
        BASE + 4);
    var page = matchingJobs.search(user.id, saved.filters(), null);
    assertEquals(79, score(page, 1));
    assertEquals(80, score(page, 2));

    publisher.tick();
    assertTrue(mail.messages.isEmpty(), "normal scheduler defaults off");
    dispatch(publisher);
    assertEquals(List.of(BASE + 2, BASE + 1), mail.ids(0));
    var sent = mail.messages.getFirst();
    assertEquals(user.email(), sent.address);
    assertTrue(sent.text.startsWith("New Strong or Good matches from your default search\n\n"));
    assertTrue(sent.text.contains("Synthetic role 2 at " + COMPANY));
    assertTrue(sent.text.contains("Synthetic role 1 at " + COMPANY));
    assertTrue(sent.text.contains(ORIGIN + "/accounts?next=%2Faccounts"));
    assertFalse(sent.text.contains("Private synthetic profile"));
    assertFalse(sent.text.contains(user.email()));
    assertFalse(sent.text.contains("https://example.test"));
    assertEquals("accepted", outcome(user));

    clock.advance(Duration.ofMinutes(10)); // midnight IST, still the same UTC date
    accounts.transaction(() -> searches.resetDefault(user.id, saved.version()));
    job(8, "Pune", clock.instant(), STRONG, List.of());
    job(9, "Bengaluru", clock.instant(), STRONG, List.of());
    dispatch(publisher);
    assertEquals(List.of(BASE + 9), mail.ids(1));
    assertEquals(2, mail.messages.size());
    assertNull(publisher.claim());

    clock.advance(Duration.ofDays(1));
    accounts.transaction(
        () -> searches.saveDefault(user.id, 0, filters("{\"minimumMatchPercent\":81}")));
    job(10, "Bengaluru", clock.instant(), STRONG, List.of());
    assertNull(publisher.authorize(assertNotNullClaim(publisher))); // Saved score floor is 81.
    assertEquals(2, mail.messages.size());
  }

  @Test
  void nextIndiaDayQualifiesButOldAndReclassifiedJobsCannotReopenTheDigest() throws Exception {
    var user = user("calendar", true);
    optIn(user); // 23:50 IST on December 7
    clock.advance(Duration.ofMinutes(11));
    for (int i = 1; i <= 3; i++) job(i, "Bengaluru", clock.instant(), STRONG, List.of());
    crawlerSql(
        """
        UPDATE jobs.jobs SET
          posted_at=CASE id WHEN 150001 THEN timestamptz '2026-12-08 00:00Z'
                            WHEN 150002 THEN timestamptz '2020-01-01 00:00Z' END,
          date_fact=CASE id
            WHEN 150001 THEN '{"kind":"posted","precision":"day","source":"heading","date":"2026-12-08"}'::jsonb
            WHEN 150003 THEN '{"kind":"posted","precision":"month","source":"datePosted","date":"2026-12"}'::jsonb
          END
        WHERE id BETWEEN 150001 AND 150003
        """);
    dispatch(publisher);
    assertEquals(List.of(BASE + 1), mail.ids(0));
    assertEquals(BASE + 3, checkpoint(user));

    // A stronger date arrives on the discovery day after this ID was covered.
    crawlerSql(
        """
        UPDATE jobs.jobs SET posted_at='2026-11-30 00:00Z',
          date_fact='{"kind":"posted","precision":"day","source":"heading","date":"2026-11-30"}'
        WHERE id=150002
        """);
    crawlerSql(
        """
        UPDATE jobs.jobs SET posted_at='2026-12-08 00:00Z',
          date_fact='{"kind":"posted","precision":"day","source":"heading","date":"2026-12-08"}'
        WHERE id=150003
        """);
    clock.advance(Duration.ofDays(1));
    job(4, "Bengaluru", clock.instant(), STRONG, List.of());
    dispatch(publisher);
    assertEquals(List.of(BASE + 4), mail.ids(1));
    assertEquals(BASE + 4, checkpoint(user));
  }

  @Test
  void aResolvedJobAboveTheAlertCheckpointIsNotNew() throws Exception {
    var user = user("recovered", true);
    optIn(user);
    clock.advance(Duration.ofMinutes(1));
    job(1, "Bengaluru", clock.instant(), STRONG, List.of());
    job(2, "Bengaluru", clock.instant(), STRONG, List.of());
    vector(2, 0);
    crawlerSql("UPDATE jobs.jobs SET tech_unsure=true WHERE id=150002");
    crawlerSql("UPDATE jobs.job_vectors SET text_chars=200 WHERE job_id=150002");
    crawlerSql(
        """
        INSERT INTO jobs.job_roles(job_id,labels,best,gap,table_version,lead)
        VALUES (150002,'{backend}','backend',0.2,'fixture',0.2)
        """);
    try {
      crawlerSql("UPDATE jobs.hidden_tech SET enabled=true");
      assertEquals(BASE + 2, read.alertHighId());
      dispatch(publisher);
      assertEquals(List.of(BASE + 1), mail.ids(0));
      assertEquals(BASE + 2, checkpoint(user));
    } finally {
      crawlerSql("UPDATE jobs.hidden_tech SET enabled=false");
    }
  }

  @Test
  void digestsFilterAndScoreTheSameRolesAsForYou() throws Exception {
    var user = user("roles", true);
    optIn(user);
    clock.advance(Duration.ofMinutes(1));
    for (int i = 1; i <= 3; i++) {
      job(i, "Bengaluru", clock.instant(), i == 1 ? STRONG : REQUIRED.subList(0, 3), List.of());
      vector(i, 0);
    }
    crawlerSql("UPDATE jobs.jobs SET subdomains='{frontend}' WHERE id=150002");
    crawlerSql(
        """
        INSERT INTO jobs.job_roles VALUES
          (150001, '{full_stack}', 'full_stack', 0.2, 'v1'),
          (150002, '{full_stack}', 'full_stack', 0.2, 'v1'),
          (150003, '{frontend}', 'frontend', 0.2, 'v1')
        """);
    read.labels.use(true);
    var page =
        matchingJobs.search(
            user.id, filters("{\"includeCompanies\":[\"Synthetic Alert Company\"]}"), null);
    assertEquals(2, page.jobs().size());
    assertEquals(70, score(page, 1));
    assertTrue(((Number) score(page, 2)).intValue() >= 80);
    dispatch(publisher);
    assertEquals(List.of(BASE + 2, BASE + 1), mail.ids(0));
  }

  @Test
  void fiveSkillsAloneCanReceiveADigest() throws Exception {
    var user = user("skills", false);
    var body = Profiles.JSON.createObjectNode().put("version", 0);
    var skills = body.putObject("profile").putArray("skills");
    for (String name : STRONG) skills.addObject().put("name", name).put("custom", true);
    profiles.save(user.token, body);
    optIn(user);
    clock.advance(Duration.ofMinutes(1));
    job(1, "Madurai", clock.instant(), STRONG, List.of());
    // A bare 0–1 range is ambiguous in the published view. State zero explicitly.
    crawlerSql("UPDATE jobs.jobs SET experience_min=0,experience_max=0 WHERE id=150001");
    var page = matchingJobs.search(user.id, filters("{}"), null);
    assertEquals(85, score(page, 1));
    dispatch(publisher);
    assertEquals(List.of(BASE + 1), mail.ids(0));
  }

  @Test
  void nationwideDefaultIncludesMaduraiInTheDigest() throws Exception {
    var user = user("nationwide", true);
    optIn(user);
    accounts.transaction(
        () ->
            searches.saveDefault(
                user.id,
                0,
                filters(
                    """
                    {"locations":["Bengaluru","Pune","Anywhere in India"],"minimumMatchPercent":78}
                    """)));
    clock.advance(Duration.ofMinutes(1));
    job(1, "Madurai", clock.instant(), STRONG, List.of());
    dispatch(publisher);
    assertEquals(List.of(BASE + 1), mail.ids(0));
  }

  @Test
  void judgeWaitsOnceThenOmitsMovedAndSendsUnanswered() throws Exception {
    var user = user("judged", false);
    complete(user, false);
    optIn(user);
    clock.advance(Duration.ofMinutes(1));
    for (int i = 1; i <= 2; i++) {
      job(i, "Bengaluru", clock.instant(), STRONG, List.of());
      vector(i, 16);
    }
    crawlerSql(
        """
        INSERT INTO jobs.job_vector_state
          (model,recipe,finished_at,published_jobs,jobs_with_vector,
           levels_finished_at,level_published_jobs,jobs_with_level)
        VALUES ('BAAI/bge-small-en-v1.5','r1',now(),2,2,now(),2,2)
        """);
    try (var fixture = new JudgeFixture()) {
      meaning.use(ScoringF.RULE);
      vectors.refresh();
      crawlerSql("UPDATE jobs.judge_state SET last_run='" + clock.instant() + "'");
      assertFalse(read.judge.recent(clock.instant().plus(Duration.ofHours(24))));
      dispatch(publisher);
      assertTrue(mail.messages.isEmpty());
      assertEquals(0, budgetAttempts());
      var token = JudgeFixture.pending(db, user.id, 2);
      JudgeFixture.answer(token, "job_id=150001", "1");
      clock.advance(Duration.ofMinutes(119));
      assertNull(publisher.claim());
      clock.advance(Duration.ofMinutes(1));
      dispatch(publisher);
      assertEquals(List.of(BASE + 2), mail.ids(0));
      assertEquals(1, budgetAttempts());
    } finally {
      crawlerSql("UPDATE jobs.judge_state SET last_run=NULL");
      switchMeaningOff();
    }
  }

  @Test
  void combinedDigestUsesTheSameCutoffAsForYouAndBrowse() throws Exception {
    var user = user("combined", false);
    complete(user, false);
    optIn(user);
    clock.advance(Duration.ofMinutes(1));
    for (int i = 1; i <= 2; i++) {
      job(i, "Bengaluru", clock.instant(), STRONG, List.of());
      vector(i, 16);
    }
    crawlerSql(
        """
        INSERT INTO jobs.job_roles VALUES
          (150001, '{full_stack}', 'full_stack', 0.2, 'v1', 3.6),
          (150002, '{full_stack}', 'full_stack', 0.2, 'v1', 2.5)
        """);
    crawlerSql(
        """
        INSERT INTO jobs.job_vector_state
          (model, recipe, finished_at, published_jobs, jobs_with_vector,
           levels_finished_at, level_published_jobs, jobs_with_level)
        VALUES ('BAAI/bge-small-en-v1.5', 'r1', now(), 2, 2, now(), 2, 2)
        """);
    try {
      meaning.use(ScoringF.RULE);
      vectors.refresh();
      var page =
          matchingJobs.search(
              user.id, filters("{\"includeCompanies\":[\"Synthetic Alert Company\"]}"), null);
      assertEquals(89, score(page, 1));
      assertEquals(83, score(page, 2));
      var browse = matchingJobs.browseMatches(user.id, new Long[] {BASE + 1, BASE + 2});
      for (int i = 1; i <= 2; i++) assertEquals(score(page, i), browse.get(BASE + i).percent());
      accounts.transaction(
          () -> searches.saveDefault(user.id, 0, filters("{\"minimumMatchPercent\":89}")));
      dispatch(publisher);
      assertEquals(List.of(BASE + 1), mail.ids(0));
    } finally {
      switchMeaningOff();
    }
  }

  @Test
  void digestsUseTheMovedPercent() throws Exception {
    var user = twoJobsWithVectors();
    try {
      meaning.use(MeaningTest.RULE);
      vectors.refresh();
      var page =
          matchingJobs.search(
              user.id, filters("{\"includeCompanies\":[\"Synthetic Alert Company\"]}"), null);
      assertEquals(80, score(page, 1));
      assertEquals(79, score(page, 2));
      dispatch(publisher);
      assertEquals(List.of(BASE + 1, BASE + 2), mail.ids(0));
    } finally {
      switchMeaningOff();
    }
  }

  @Test
  void aBlockedVectorTableNeitherDelaysNorChangesTheDigest() throws Exception {
    var user = twoJobsWithVectors();
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var s = c.createStatement()) {
      meaning.use(MeaningTest.RULE);
      vectors.refresh();
      c.setAutoCommit(false);
      s.execute("LOCK TABLE jobs.job_vectors, jobs.job_vector_state IN ACCESS EXCLUSIVE MODE");
      long start = System.nanoTime();
      dispatch(publisher);
      long took = Duration.ofNanos(System.nanoTime() - start).toMillis();
      c.rollback();
      assertEquals(List.of(BASE + 1, BASE + 2), mail.ids(0));
      assertEquals("accepted", outcome(user));
      assertEquals(BASE + 2, checkpoint(user));
      assertTrue(took < 1_000, "took " + took + " ms");
    } finally {
      switchMeaningOff();
    }
  }

  /** 79 and 80 by the rules alone, so only the second job is Strong. The vectors swap them. */
  private User twoJobsWithVectors() throws Exception {
    var user = user("meaning", true);
    optIn(user);
    clock.advance(Duration.ofMinutes(1));
    job(
        1,
        "Bengaluru",
        clock.instant(),
        List.of("Required0", "Required1", "Unmatched0"),
        List.of("Preferred0", "Unmatched1", "Unmatched2"));
    job(2, "Bengaluru", clock.instant(), STRONG, List.of());
    vector(1, 1);
    vector(2, -1);
    crawlerSql(
        """
        INSERT INTO jobs.job_vector_state
          (model, recipe, finished_at, published_jobs, jobs_with_vector)
        VALUES ('BAAI/bge-small-en-v1.5', 'r1', now(), 10, 10)
        """);
    return user;
  }

  /** This profile has custom skills only. Its vector comes from the target role. */
  private void vector(int number, int points) throws Exception {
    float[] profile = meaning.table().profile(List.of(), List.of("backend"));
    crawlerSql(
        """
        INSERT INTO jobs.job_vectors (job_id, model, recipe, text_hash, vector)
        SELECT id, 'BAAI/bge-small-en-v1.5', 'r1', jobs.job_text_hash(title, description_hash),
               decode('%s', 'hex') FROM jobs.jobs WHERE id=%d
        """
            .formatted(
                HexFormat.of().formatHex(MeaningTest.jobVectorFor(profile, points)),
                BASE + number));
  }

  private void switchMeaningOff() throws Exception {
    meaning.use(null);
    vectors.refresh();
    crawlerSql("DELETE FROM jobs.job_vector_state");
  }

  @Test
  void readyRecordedDigests() throws Exception {
    try (var ready = SqlGate.counter(" FROM jobs.published_ready_matching_jobs")) {
      read.configureReady("on");
      switchedOffTheDigestsAreTheOnesFromBeforeTheFeature();
      assertTrue(ready.seen() > 0);
    } finally {
      read.configureReady("off");
    }
  }

  @Test
  void readyJudgeDigest() throws Exception {
    read.configureReady("on");
    try {
      judgeWaitsOnceThenOmitsMovedAndSendsUnanswered();
    } finally {
      read.configureReady("off");
    }
  }

  @Test
  void switchedOffTheDigestsAreTheOnesFromBeforeTheFeature() throws Exception {
    try (var reads = SqlGate.counter("role_labels");
        var levels = SqlGate.counter("job_level")) {
      assertAsBeforeMeaning("digests-before-meaning.json", answersForFixedDigests());
      assertEquals(0, reads.seen());
      assertEquals(0, levels.seen());
    }
  }

  /** The mails and checkpoints of three days, the last two with a minimum match. */
  private JsonNode answersForFixedDigests() throws Exception {
    var user = user("recorded", true);
    optIn(user);
    clock.advance(Duration.ofMinutes(1));
    for (int i = 1; i <= 12; i++)
      job(
          i,
          i % 5 == 0 ? "Pune" : "Bengaluru",
          clock.instant(),
          i % 4 == 0
              ? List.of("Required0", "Unmatched0", "Unmatched1")
              : List.of("Required0", "Required1", i % 2 == 0 ? "Required2" : "Unmatched0"),
          i % 3 == 0 ? List.of("Preferred0", "Unmatched1") : List.of("Unmatched" + i));
    for (int i = 1; i <= 12; i++) vector(i, i % 2 == 0 ? 15 : -15);
    crawlerSql(
        """
        INSERT INTO jobs.job_roles
        SELECT job_id, '{frontend}', 'frontend', 0.2, 'off'
        FROM jobs.job_vectors WHERE job_id BETWEEN 150001 AND 150012
        """);
    var answers = Profiles.JSON.createArrayNode();
    dispatch(publisher);
    answers.addObject().put("mails", mail.messages.size()).put("seen", checkpoint(user));
    long version = 0;
    int number = 13;
    for (int minimum : new int[] {78, 81}) {
      String search = "{\"minimumMatchPercent\":" + minimum + "}";
      long known = version;
      version =
          accounts
              .transaction(() -> searches.saveDefault(user.id, known, filters(search)))
              .version();
      clock.advance(Duration.ofDays(1));
      job(number++, "Bengaluru", clock.instant(), REQUIRED.subList(0, 5), KNOWN_PREFERRED);
      job(number++, "Bengaluru", clock.instant(), STRONG, List.of());
      dispatch(publisher);
      answers.addObject().put("mails", mail.messages.size()).put("seen", checkpoint(user));
    }
    for (var sent : mail.messages) answers.add(sent.text);
    return answers;
  }

  @Test
  void legacyUnboundedSearchesPreserveEmployerBandsAndSendStrongAndGoodJobs() throws Exception {
    var user = user("unbounded", true);
    String legacy =
        """
        {"experienceMin":null,"experienceMax":null,"includeCompanies":["Synthetic Alert Company"]}
        """;
    db.update(
        """
        INSERT INTO app.search_preferences (user_id,name,filters)
        VALUES (?,NULL,?::jsonb),(?,'Any experience',?::jsonb)
        """,
        user.id,
        legacy,
        user.id,
        legacy);
    var saved = searches.load(user.id);
    optIn(user);
    clock.advance(Duration.ofMinutes(1));
    job(1, "Bengaluru", clock.instant(), REQUIRED, names("Preferred", 23));
    job(2, "Bengaluru", clock.instant(), STRONG, List.of());
    job(3, "Bengaluru", clock.instant(), REQUIRED, names("Preferred", 23));
    crawlerSql("UPDATE jobs.jobs SET experience_min=NULL,experience_max=NULL WHERE id=150003");

    var page = matchingJobs.search(user.id, saved.defaultSearch().filters(), null);
    assertEquals(
        page.jobs(), matchingJobs.search(user.id, saved.saved().getFirst().filters(), null).jobs());
    assertEquals(
        List.of("150001", "150002", "150003"),
        page.jobs().stream().map(row -> row.get("slug")).toList());
    assertEquals(
        List.of("Strong match", "Good match", "Possible match"),
        page.jobs().stream().map(row -> row.get("band")).toList());
    assertEquals(
        List.of(false, false, true),
        page.jobs().stream().map(row -> row.get("experienceUnverified")).toList());
    assertEquals(90, score(page, 1));
    assertEquals(70, score(page, 2));
    assertEquals(90, score(page, 3));
    var reason = (Matching.Reasons) page.jobs().getFirst().get("reasons");
    assertEquals(
        "Employer asks for 4–6 years. Experience range not in this search.", reason.experience());
    var bounded =
        matchingJobs.search(
            user.id,
            filters(legacy.replace("\"experienceMax\":null", "\"experienceMax\":2")),
            null);
    assertEquals(List.of("150003"), bounded.jobs().stream().map(row -> row.get("slug")).toList());

    dispatch(publisher);
    assertEquals(1, mail.messages.size());
    assertEquals(List.of(BASE + 1, BASE + 2), mail.ids(0));
    assertEquals("accepted", outcome(user));
  }

  @Test
  void strongTakePriorityAndDroppedGoodMatchesDoNotCarryOver() throws Exception {
    var user = user("priority", true);
    optIn(user);
    clock.advance(Duration.ofMinutes(1));
    jobs(1, 15, "Bengaluru", clock.instant(), GOOD_60, List.of());
    jobs(16, 30, "Bengaluru", clock.instant(), GOOD_75, List.of());
    jobs(31, 35, "Bengaluru", clock.instant(), STRONG, List.of());
    var expected = new ArrayList<Long>();
    for (int i = 31; i <= 35; i++) expected.add(BASE + i);
    for (int i = 16; i <= 30; i++) expected.add(BASE + i);
    dispatch(publisher);
    assertEquals(expected, mail.ids(0));
    assertEquals(BASE + 35, checkpoint(user));

    clock.advance(Duration.ofDays(1));
    job(36, "Bengaluru", clock.instant(), GOOD_60, List.of());
    dispatch(publisher);
    assertEquals(List.of(BASE + 36), mail.ids(1));
    assertEquals(BASE + 36, checkpoint(user));
  }

  @Test
  void noStrongOrGoodMatchSendsNoMail() throws Exception {
    var user = user("none", true);
    optIn(user);
    clock.advance(Duration.ofMinutes(1));
    job(1, "Bengaluru", clock.instant(), POSSIBLE_50, List.of());
    job(2, "Bengaluru", clock.instant(), POSSIBLE_50, List.of());
    assertNull(publisher.authorize(assertNotNullClaim(publisher)));
    assertTrue(mail.messages.isEmpty());
    assertEquals(BASE + 2, checkpoint(user));
  }

  @Test
  void goodOnlySendsWithoutWaitingAndOmitsMovedStrong() throws Exception {
    var goodOnly = user("good-judge", false);
    complete(goodOnly, false);
    optIn(goodOnly);
    clock.advance(Duration.ofMinutes(1));
    job(1, "Bengaluru", clock.instant(), STRONG, List.of());
    vector(1, 0);
    crawlerSql(
        """
        INSERT INTO jobs.job_vector_state
          (model,recipe,finished_at,published_jobs,jobs_with_vector,
           levels_finished_at,level_published_jobs,jobs_with_level)
        VALUES ('BAAI/bge-small-en-v1.5','r1',now(),3,3,now(),3,3)
        """);
    try (var fixture = new JudgeFixture()) {
      meaning.use(ScoringF.RULE);
      vectors.refresh();
      crawlerSql("UPDATE jobs.judge_state SET last_run='" + clock.instant() + "'");
      var page =
          matchingJobs.search(
              goodOnly.id, filters("{\"includeCompanies\":[\"Synthetic Alert Company\"]}"), null);
      assertEquals(69, score(page, 1));
      dispatch(publisher);
      assertEquals(List.of(BASE + 1), mail.ids(0));
      assertEquals(1, budgetAttempts());
      alerts.settings(goodOnly.token, false);

      var moved = user("moved-strong", false);
      complete(moved, false);
      optIn(moved);
      clock.advance(Duration.ofMinutes(1));
      job(2, "Bengaluru", clock.instant(), STRONG, List.of());
      vector(2, 16);
      job(3, "Bengaluru", clock.instant(), STRONG, List.of());
      vector(3, 0);
      vectors.refresh();
      dispatch(publisher);
      assertEquals(1, mail.messages.size());
      var token = JudgeFixture.pending(db, moved.id, 1);
      JudgeFixture.answer(token, "job_id=150002", "1");
      clock.advance(Duration.ofMinutes(120));
      dispatch(publisher);
      assertEquals(List.of(BASE + 3), mail.ids(1));
      assertEquals(2, budgetAttempts());
    } finally {
      crawlerSql("UPDATE jobs.judge_state SET last_run=NULL");
      switchMeaningOff();
    }
  }

  @Test
  void groupWithStrongAndGoodKeepsStrong() throws Exception {
    var user = user("mixed-group", true);
    optIn(user);
    clock.advance(Duration.ofMinutes(1));
    job(1, "Bengaluru", clock.instant(), GOOD_75, List.of());
    job(2, "Bengaluru", clock.instant(), STRONG, List.of());
    job(3, "Bengaluru", clock.instant(), STRONG, List.of());
    job(4, "Bengaluru", clock.instant(), GOOD_75, List.of());
    crawlerSql(
        """
        UPDATE jobs.jobs a SET title=b.title,description=b.description,description_hash=b.description_hash
        FROM jobs.jobs b WHERE (a.id=150002 AND b.id=150001) OR (a.id=150004 AND b.id=150003)
        """);
    dispatch(publisher);
    assertEquals(List.of(BASE + 2, BASE + 3), mail.ids(0));
    assertEquals(BASE + 4, checkpoint(user));
  }

  @Test
  void scanLimitCapsEachDayWithoutCarryingDroppedGoodMatches() throws Exception {
    assertTrue(300 > AlertPublisher.SCAN_LIMIT);
    var user = user("scan-cap", true);
    optIn(user);
    clock.advance(Duration.ofMinutes(1));
    jobs(0, 235, "Bengaluru", clock.instant(), GOOD_60, List.of());
    jobs(236, 254, "Bengaluru", clock.instant(), GOOD_70, List.of("Preferred0"));
    job(255, "Bengaluru", clock.instant(), STRONG, List.of());
    jobs(256, 299, "Bengaluru", clock.instant(), GOOD_75, List.of());
    var day1 = new ArrayList<Long>();
    day1.add(BASE + 255);
    for (int i = 236; i <= 254; i++) day1.add(BASE + i);
    dispatch(publisher);
    assertEquals(day1, mail.ids(0));
    assertEquals(BASE + 255, checkpoint(user));

    clock.advance(Duration.ofDays(1));
    var day2 = new ArrayList<Long>();
    for (int i = 256; i < 256 + AlertPublisher.DIGEST_LIMIT; i++) day2.add(BASE + i);
    dispatch(publisher);
    assertEquals(day2, mail.ids(1));
    assertEquals(BASE + 299, checkpoint(user));

    clock.advance(Duration.ofDays(1));
    assertNull(publisher.authorize(assertNotNullClaim(publisher)));
    assertEquals(2, mail.messages.size());
  }

  private void jobs(
      int from,
      int to,
      String location,
      Instant firstSeen,
      List<String> required,
      List<String> preferred)
      throws Exception {
    String details =
        Profiles.JSON.writeValueAsString(
            Map.of(
                "skills_required",
                Map.of("value", required),
                "skills_preferred",
                Map.of("value", preferred)));
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var ps =
            c.prepareStatement(
                """
                UPDATE jobs.jobs SET first_seen_at=?,work_mode='hybrid',subdomains='{backend}',seniority='senior',
                  details=?::jsonb || '{"work_mode":{"value":"hybrid","source":"api","confidence":"high"},
                                        "seniority":{"value":"senior","confidence":"high"}}'::jsonb WHERE id=?
                """)) {
      for (int number = from; number <= to; number++) {
        long id = BASE + number;
        JobSeed.insert(
            c,
            companies,
            JobSeed.job(
                id,
                "Synthetic role " + number,
                COMPANY,
                "software_it",
                location,
                "full-time",
                4,
                6,
                firstSeen.toString(),
                "https://example.test/" + id,
                null));
        ps.setTimestamp(1, Timestamp.from(firstSeen));
        ps.setString(2, details);
        ps.setLong(3, id);
        ps.executeUpdate();
      }
    }
  }

  @Test
  void changesToConsentEligibilityAndVisibilityPreventDispatch() throws Exception {
    var user = user("recheck", true);
    optIn(user);
    clock.advance(Duration.ofMinutes(1));
    job(1, "Bengaluru", clock.instant(), STRONG, List.of());
    var optedOut = assertNotNullClaim(publisher);
    alerts.settings(user.token, false);
    publisher.dispatch(optedOut);
    assertEquals(0, deliveryCount(user));

    optIn(user);
    clock.advance(Duration.ofMinutes(1));
    job(2, "Bengaluru", clock.instant(), STRONG, List.of());
    var locked = assertNotNullClaim(publisher);
    db.update("UPDATE app.users SET status='locked' WHERE id=?", user.id);
    publisher.dispatch(locked);
    assertEquals(0, deliveryCount(user));
    assertTrue(mail.messages.isEmpty());

    clock.advance(Duration.ofDays(1));
    db.update("UPDATE app.users SET status='active' WHERE id=?", user.id);
    var incomplete = assertNotNullClaim(publisher);
    db.update("DELETE FROM app.profiles WHERE user_id=?", user.id);
    publisher.dispatch(incomplete);
    assertEquals(0, deliveryCount(user));

    clock.advance(Duration.ofDays(1));
    complete(user);
    var hidden = assertNotNullClaim(publisher);
    db.update("INSERT INTO app.job_actions VALUES (?,?,'hidden')", user.id, BASE + 2);
    publisher.dispatch(hidden);
    assertEquals(0, deliveryCount(user));
    assertTrue(mail.messages.isEmpty());
  }

  @Test
  void dispatcherReadsTheCurrentVerifiedAddressUnderTheOwnerLock() throws Exception {
    var user = user("address", true);
    optIn(user);
    clock.advance(Duration.ofMinutes(1));
    job(1, "Bengaluru", clock.instant(), STRONG, List.of());
    var missing = assertNotNullClaim(publisher);
    fixtureEmail(user, "");
    assertFalse(alerts.settings(user.token, null).emailVerified());
    publisher.dispatch(missing);
    assertTrue(mail.messages.isEmpty());
    assertEquals(0, deliveryCount(user));

    clock.advance(Duration.ofDays(1));
    fixtureEmail(user, user.email);
    var claim = assertNotNullClaim(publisher);
    fixtureEmail(user, "changed-address@example.test");
    publisher.dispatch(claim);
    assertEquals("changed-address@example.test", mail.messages.getFirst().address);
  }

  private void fixtureEmail(User user, String address) {
    // The current schema protects identity changes. Simulate an account prerequisite transition.
    accounts.transaction(
        () -> {
          db.execute("ALTER TABLE app.users DISABLE TRIGGER immutable_identity");
          db.update(
              "UPDATE app.users SET email=?,email_verified_at=? WHERE id=?",
              address,
              accounts.now(),
              user.id);
          db.execute("ALTER TABLE app.users ENABLE TRIGGER immutable_identity");
          return null;
        });
  }

  @Test
  void overlappingWorkersAndRestartNeverReplayAnUncertainOrAuthorizedPrefix() throws Exception {
    var user = user("restart", true);
    optIn(user);
    clock.advance(Duration.ofMinutes(1));
    job(1, "Bengaluru", clock.instant(), STRONG, List.of());
    var restarted = anotherWorker();
    AlertPublisher.Claim claim;
    try (var pool = Executors.newFixedThreadPool(2)) {
      var ready = new CountDownLatch(1);
      var first =
          pool.submit(
              () -> {
                ready.await();
                return publisher.claim();
              });
      var second =
          pool.submit(
              () -> {
                ready.await();
                return restarted.claim();
              });
      ready.countDown();
      var a = first.get(10, TimeUnit.SECONDS);
      var b = second.get(10, TimeUnit.SECONDS);
      assertNotEquals(a == null, b == null);
      claim = a != null ? a : b;
    }
    mail.next = AlertEmailSender.Outcome.UNCERTAIN;
    publisher.dispatch(claim);
    restarted.dispatch(claim);
    assertEquals("uncertain", outcome(user));
    assertEquals(List.of(BASE + 1), mail.ids(0));

    clock.advance(Duration.ofDays(1));
    job(2, "Bengaluru", clock.instant(), STRONG, List.of());
    var abandoned = assertNotNullClaim(restarted);
    assertNotEquals(claim.id(), abandoned.id());
    assertNotNull(restarted.authorize(abandoned)); // Process stops after the durable handoff.
    assertEquals("reserved", outcome(user));
    assertNull(anotherWorker().claim());
    clock.advance(Duration.ofDays(1));
    anotherWorker().dispatch(abandoned);
    job(3, "Bengaluru", clock.instant(), STRONG, List.of());
    mail.next = AlertEmailSender.Outcome.ACCEPTED;
    dispatch(restarted);
    assertEquals(List.of(BASE + 3), mail.ids(1));
    assertEquals(2, mail.messages.size());
  }

  @Test
  void expiredLeaseRecoversSameDayAndOnlyOneWorkerCanDispatchIt() throws Exception {
    var user = user("same-day", true);
    optIn(user);
    clock.advance(Duration.ofMinutes(1));
    job(1, "Bengaluru", clock.instant(), STRONG, List.of());
    var abandoned = assertNotNullClaim(publisher);
    var restarted = anotherWorker();
    assertNull(restarted.claim());
    assertEquals(0, deliveryCount(user));
    assertEquals(0, budgetAttempts());
    assertEquals(0, checkpoint(user));

    clock.advance(Duration.ofSeconds(26));
    var recovered = assertNotNullClaim(restarted);
    assertNotEquals(abandoned.id(), recovered.id());
    publisher.dispatch(abandoned);
    assertTrue(mail.messages.isEmpty());
    try (var pool = Executors.newFixedThreadPool(2)) {
      var start = new CountDownLatch(1);
      var first =
          pool.submit(
              () -> {
                start.await();
                publisher.dispatch(recovered);
                return null;
              });
      var second =
          pool.submit(
              () -> {
                start.await();
                restarted.dispatch(recovered);
                return null;
              });
      start.countDown();
      first.get(10, TimeUnit.SECONDS);
      second.get(10, TimeUnit.SECONDS);
    }
    assertEquals(1, deliveryCount(user));
    assertEquals(1, budgetAttempts());
    assertEquals(1, mail.messages.size());
    assertEquals(List.of(BASE + 1), mail.ids(0));
    assertEquals("accepted", outcome(user));
  }

  @Test
  void leaseEndsAtIstRolloverAndTheSameUnsentWindowCanDispatch() throws Exception {
    var user = user("rollover", true);
    optIn(user);
    clock.instant = Instant.parse("2026-12-07T18:29:40Z");
    job(1, "Bengaluru", clock.instant(), STRONG, List.of());
    var claimedBeforeMidnight = assertNotNullClaim(publisher);
    clock.advance(Duration.ofSeconds(20));
    assertNull(publisher.authorize(claimedBeforeMidnight));
    dispatch(anotherWorker());
    assertEquals(List.of(BASE + 1), mail.ids(0));
    assertEquals(LocalDate.of(2026, 12, 8), Jobs.istDay(clock.instant()));
    assertEquals(
        "2026-12-08",
        db.queryForObject(
            "SELECT ist_day::text FROM app.email_alert_deliveries WHERE user_id=?",
            String.class,
            user.id));
    assertEquals(1, budgetAttempts());
  }

  @Test
  void blockedProviderLeavesAccountAndJobsReadableAndOptOutStopsNewHandOffs() throws Exception {
    var user = user("slow", true);
    optIn(user);
    clock.advance(Duration.ofMinutes(1));
    job(1, "Bengaluru", clock.instant(), STRONG, List.of());
    var claimed = assertNotNullClaim(publisher);
    var gate = new FakeDigestSender.Gate();
    mail.delay = gate;
    try (var executor = Executors.newSingleThreadExecutor()) {
      var delivery = executor.submit(() -> publisher.dispatch(claimed));
      try {
        assertTrue(gate.entered.await(5, TimeUnit.SECONDS));
        assertEquals("reserved", outcome(user));
        assertEquals(BASE + 1, checkpoint(user));
        assertResponse(call(user, "GET", "/api/auth/me", null, ORIGIN, false), 200);
        assertResponse(call(user, "GET", "/api/jobs", null, ORIGIN, false), 200);
        assertFalse(
            assertResponse(call(user, "PUT", PATH, OFF, ORIGIN, true), 200)
                .path("enabled")
                .asBoolean());
        clock.advance(Duration.ofDays(1));
        job(2, "Bengaluru", clock.instant(), STRONG, List.of());
        assertNull(anotherWorker().claim());
        assertNull(anotherWorker().authorize(claimed));
        assertFalse(delivery.isDone());
      } finally {
        gate.release.countDown();
      }
      delivery.get(5, TimeUnit.SECONDS);
    }
    assertEquals(1, mail.messages.size());
    assertEquals("accepted", outcome(user));
    assertEquals(1, deliveryCount(user));
    assertFalse(alerts.settings(user.token, null).enabled());
  }

  @Test
  void lateRejectionCannotRewindALaterCheckpoint() throws Exception {
    var user = user("late", true);
    optIn(user);
    clock.advance(Duration.ofMinutes(1));
    job(1, "Bengaluru", clock.instant(), STRONG, List.of());
    var first = assertNotNullClaim(publisher);
    var gate = new FakeDigestSender.Gate();
    mail.delay = gate;
    mail.next = AlertEmailSender.Outcome.REJECTED;
    var laterMail = new FakeDigestSender();
    try (var executor = Executors.newSingleThreadExecutor()) {
      var delivery = executor.submit(() -> publisher.dispatch(first));
      try {
        assertTrue(gate.entered.await(5, TimeUnit.SECONDS));
        clock.advance(Duration.ofDays(1));
        job(2, "Bengaluru", clock.instant(), STRONG, List.of());
        dispatch(
            new AlertPublisher(
                accounts,
                alerts,
                searches,
                read,
                matching,
                settings,
                laterMail,
                new AdminFlags(db),
                environment));
        assertEquals(List.of(BASE + 2), laterMail.ids(0));
      } finally {
        gate.release.countDown();
      }
      delivery.get(5, TimeUnit.SECONDS);
    }
    assertEquals(
        "rejected",
        db.queryForObject(
            "SELECT outcome FROM app.email_alert_deliveries WHERE id=?", String.class, first.id()));
    assertEquals(BASE + 2, checkpoint(user));
  }

  @Test
  void legacyReservationWithoutALeaseKeepsItsDailyGuardAndCheckpoint() throws Exception {
    var user = user("legacy", true);
    optIn(user);
    clock.advance(Duration.ofMinutes(1));
    job(1, "Bengaluru", clock.instant(), STRONG, List.of());
    // V009 could already have called the provider after writing this reservation and prefix.
    db.update(
        "UPDATE app.email_alert_preferences SET seen_through_id=? WHERE user_id=?",
        BASE + 1,
        user.id);
    db.update(
        "INSERT INTO app.email_alert_deliveries VALUES (?,?,?,?,'reserved')",
        UUID.randomUUID(),
        user.id,
        Jobs.istDay(clock.instant()),
        accounts.now());
    assertNull(publisher.claim());

    clock.advance(Duration.ofDays(1));
    job(2, "Bengaluru", clock.instant(), STRONG, List.of());
    dispatch(publisher);
    assertEquals(List.of(BASE + 2), mail.ids(0));
    assertEquals(2, deliveryCount(user));
  }

  @Test
  void providerRejectionRestoresWorkAndDayLimitUsesIST() throws Exception {
    clock.instant = Instant.parse("2026-12-07T16:00:00Z");
    var user = user("rejection", true);
    optIn(user);
    clock.advance(Duration.ofMinutes(1));
    job(1, "Bengaluru", clock.instant(), STRONG, List.of());
    mail.next = AlertEmailSender.Outcome.REJECTED;
    dispatch(publisher);
    assertEquals("rejected", outcome(user));
    assertNull(anotherWorker().claim());
    clock.advance(Duration.ofHours(1));
    mail.next = AlertEmailSender.Outcome.ACCEPTED;
    dispatch(anotherWorker());
    assertEquals(List.of(BASE + 1), mail.ids(1));
    assertNotEquals(mail.messages.get(0).attempt, mail.messages.get(1).attempt);
    clock.advance(Duration.ofHours(1));
    job(2, "Bengaluru", clock.instant(), STRONG, List.of());
    assertNull(publisher.claim());
    clock.instant = Instant.parse("2026-12-07T18:30:00Z");
    dispatch(publisher);
    assertEquals(List.of(BASE + 2), mail.ids(2));
    assertEquals(
        3, db.queryForObject("SELECT attempts FROM app.email_alert_budget", Integer.class));
  }

  @Test
  void quotaExhaustionAndDigestOverflowDeferInsteadOfDroppingWork() throws Exception {
    var user = user("budget", true);
    optIn(user);
    clock.advance(Duration.ofMinutes(1));
    for (int i = 0; i <= AlertPublisher.DIGEST_LIMIT; i++)
      job(i, "Bengaluru", clock.instant(), STRONG, List.of());
    db.update(
        "UPDATE app.email_alert_budget SET utc_day=?,attempts=?",
        LocalDate.of(2026, 12, 7),
        AlertPublisher.DAILY_ATTEMPTS);
    assertNull(publisher.claim());
    assertEquals(
        0L,
        db.queryForObject(
            "SELECT seen_through_id FROM app.email_alert_preferences WHERE user_id=?",
            Long.class,
            user.id));
    clock.instant = Instant.parse("2026-12-08T00:00:00Z");
    dispatch(publisher);
    assertEquals(AlertPublisher.DIGEST_LIMIT, mail.ids(0).size());
    clock.advance(Duration.ofDays(1));
    dispatch(publisher);
    assertEquals(List.of(BASE + AlertPublisher.DIGEST_LIMIT), mail.ids(1));
  }

  private record User(long id, String token, String email) {}

  private User user(String suffix, boolean ready) {
    String name = "alert-ci-" + suffix, email = name + "@example.test";
    long id =
        db.queryForObject(
            """
            INSERT INTO app.users(email,email_verified_at,username,full_name,created_at,last_login_at,profile_prompt_ack_at)
            VALUES (?,now(),?,'Private synthetic profile',now(),now(),now()) RETURNING id
            """,
            Long.class,
            email,
            name);
    ConsentFixture.accepted(accounts, id);
    var user = new User(id, accounts.transaction(() -> accounts.issueSession(id)).token(), email);
    if (ready) complete(user);
    return user;
  }

  private void complete(User user) {
    complete(user, true);
  }

  private void complete(User user, boolean recentUse) {
    var p = Profiles.JSON.createObjectNode();
    p.putObject("basics")
        .put("name", "Private synthetic profile")
        .put("headline", "Engineer")
        .put("city", "Bengaluru");
    p.put("experienceOverride", 10);
    var pref = p.putObject("preferences");
    pref.putArray("roles").add("backend");
    pref.putArray("jobTypes").add("full_time");
    pref.putArray("workModes").add("hybrid");
    pref.putArray("locations").add("Bengaluru");
    var skills = p.putArray("skills");
    var use =
        p.putArray("projects")
            .addObject()
            .put("title", "Fixture project")
            .put("oneLiner", "Fixture experience")
            .put("start", "2026-09")
            .put("end", "2026-10")
            .putArray("skills");
    for (var list : List.of(REQUIRED, KNOWN_PREFERRED))
      for (String name : list) {
        skills.addObject().put("name", name).put("custom", true);
        if (recentUse) use.addObject().put("name", name).put("custom", true);
      }
    var saved =
        profiles.save(
            user.token, Profiles.JSON.createObjectNode().put("version", 0).set("profile", p));
    assertEquals(true, ((Map<?, ?>) saved.get("computed")).get("complete"));
  }

  private void optIn(User user) {
    assertTrue(alerts.settings(user.token, true).enabled());
  }

  private AlertPublisher anotherWorker() {
    return new AlertPublisher(
        accounts,
        alerts,
        searches,
        read,
        matching,
        settings,
        mail,
        new AdminFlags(db),
        environment);
  }

  private static AlertPublisher.Claim assertNotNullClaim(AlertPublisher worker) {
    var claim = worker.claim();
    assertNotNull(claim);
    return claim;
  }

  private static void dispatch(AlertPublisher worker) {
    worker.dispatch(assertNotNullClaim(worker));
  }

  private int deliveryCount(User user) {
    return db.queryForObject(
        "SELECT count(*) FROM app.email_alert_deliveries WHERE user_id=?", Integer.class, user.id);
  }

  private int budgetAttempts() {
    return db.queryForObject("SELECT attempts FROM app.email_alert_budget", Integer.class);
  }

  private long checkpoint(User user) {
    return db.queryForObject(
        "SELECT seen_through_id FROM app.email_alert_preferences WHERE user_id=?",
        Long.class,
        user.id);
  }

  private String outcome(User user) {
    return db.queryForObject(
        "SELECT outcome FROM app.email_alert_deliveries WHERE user_id=? ORDER BY reserved_at DESC"
            + " LIMIT 1",
        String.class,
        user.id);
  }

  private void resetBudget() {
    db.update(
        "UPDATE app.email_alert_budget SET"
            + " utc_day='-infinity',attempts=0,next_attempt_at='-infinity'");
  }

  private void job(
      int number, String location, Instant firstSeen, List<String> required, List<String> preferred)
      throws Exception {
    long id = BASE + number;
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"))) {
      JobSeed.insert(
          c,
          companies,
          JobSeed.job(
              id,
              "Synthetic role " + number,
              COMPANY,
              "software_it",
              location,
              "full-time",
              4,
              6,
              firstSeen.toString(),
              "https://example.test/" + id,
              null));
      try (var ps =
          c.prepareStatement(
              """
              UPDATE jobs.jobs SET first_seen_at=?,work_mode='hybrid',subdomains='{backend}',seniority='senior',
                details=?::jsonb || '{"work_mode":{"value":"hybrid","source":"api","confidence":"high"},
                                      "seniority":{"value":"senior","confidence":"high"}}'::jsonb WHERE id=?
              """)) {
        ps.setTimestamp(1, Timestamp.from(firstSeen));
        ps.setString(
            2,
            Profiles.JSON.writeValueAsString(
                Map.of(
                    "skills_required",
                    Map.of("value", required),
                    "skills_preferred",
                    Map.of("value", preferred))));
        ps.setLong(3, id);
        ps.executeUpdate();
      }
    }
  }

  private static void crawlerSql(String sql) throws Exception {
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var s = c.createStatement()) {
      s.executeUpdate(sql);
    }
  }

  private static Object score(MatchingJobs.Page page, int number) {
    return page.jobs().stream()
        .filter(card -> Long.toString(BASE + number).equals(card.get("slug")))
        .findFirst()
        .orElseThrow()
        .get("matchPercent");
  }

  private static List<String> names(String prefix, int count) {
    return IntStream.range(0, count).mapToObj(i -> prefix + i).toList();
  }

  private static JsonNode filters(String raw) {
    return Profiles.JSON.readTree(raw);
  }

  private HttpResponse<String> call(
      User user, String method, String path, String body, String origin, boolean csrf)
      throws Exception {
    var request =
        HttpRequest.newBuilder(URI.create("http://127.0.0.1:" + port + path))
            .timeout(Duration.ofSeconds(3))
            .header("Origin", origin)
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
    return HTTP.send(request.build(), HttpResponse.BodyHandlers.ofString());
  }

  private static JsonNode assertResponse(HttpResponse<String> response, int expected) {
    assertEquals(expected, response.statusCode(), response.body());
    assertEquals("private, no-store", response.headers().firstValue("cache-control").orElseThrow());
    return Profiles.JSON.readTree(response.body());
  }

  static final class FakeDigestSender implements AlertEmailSender {
    record Message(String address, String text, UUID attempt) {}

    final List<Message> messages = new CopyOnWriteArrayList<>();
    volatile Outcome next = Outcome.ACCEPTED;
    volatile Gate delay;

    static final class Gate {
      final CountDownLatch entered = new CountDownLatch(1);
      final CountDownLatch release = new CountDownLatch(1);
    }

    @Override
    public Outcome sendDigest(String address, String text, UUID attempt) {
      assertFalse(TransactionSynchronizationManager.isActualTransactionActive());
      assertTrue(address.endsWith("@example.test"));
      assertFalse(text.contains(address));
      messages.add(new Message(address, text, attempt));
      var result = next;
      var gate = delay;
      if (gate != null) {
        gate.entered.countDown();
        try {
          assertTrue(
              gate.release.await(15, TimeUnit.SECONDS), "Timed out waiting to release fake sender");
        } catch (InterruptedException e) {
          Thread.currentThread().interrupt();
          throw new AssertionError("Interrupted fake sender", e);
        }
      }
      EmailDeliveryLog.observe(result == Outcome.ACCEPTED ? "accepted" : "failed", null);
      return result;
    }

    List<Long> ids(int index) {
      return messages
          .get(index)
          .text
          .lines()
          .filter(line -> line.startsWith(ORIGIN + "/jobs/"))
          .map(line -> Long.parseLong(line.substring((ORIGIN + "/jobs/").length())))
          .toList();
    }
  }
}
