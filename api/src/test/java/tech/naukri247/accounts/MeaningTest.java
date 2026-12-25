package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.io.ByteArrayInputStream;
import java.nio.file.*;
import java.time.LocalDate;
import java.util.*;
import java.util.concurrent.atomic.AtomicInteger;
import java.util.function.Consumer;
import java.util.stream.IntStream;
import org.junit.jupiter.api.Test;
import org.springframework.mock.env.MockEnvironment;
import tools.jackson.databind.node.ObjectNode;

class MeaningTest {
  static final Meaning.Rule RULE = new Meaning.Rule(125, 0.73, 15);
  private static final Meaning.Table TABLE = Meaning.Table.read();
  private static final ProfileCatalog CATALOG = new ProfileCatalog();
  private final Matching scorer = new Matching(CATALOG);

  /** A job vector whose cosine to the profile is the given one, up to rounding to bytes. */
  static byte[] jobVector(float[] profile, double cosine) {
    var across = new double[Meaning.SIZE];
    double dot = 0;
    for (int i = 0; i < across.length; i++) {
      across[i] = Math.sin(i * 1.7 + 1);
      dot += across[i] * profile[i];
    }
    double length = 0;
    for (int i = 0; i < across.length; i++) {
      across[i] -= dot * profile[i];
      length += across[i] * across[i];
    }
    var exact = new double[Meaning.SIZE];
    double largest = 0;
    for (int i = 0; i < across.length; i++) {
      exact[i] =
          cosine * profile[i] + Math.sqrt(1 - cosine * cosine) * across[i] / Math.sqrt(length);
      largest = Math.max(largest, Math.abs(exact[i]));
    }
    var bytes = new byte[Meaning.SIZE];
    for (int i = 0; i < bytes.length; i++) bytes[i] = (byte) Math.round(exact[i] * 127 / largest);
    return bytes;
  }

  /** A job vector that gives exactly these points under {@link #RULE}. */
  static byte[] jobVectorFor(float[] profile, int points) {
    return jobVector(profile, RULE.zero() + points / RULE.step());
  }

  @Test
  void isOffUnlessTheSwitchAndAllThreeNumbersAreRight() {
    assertEquals(RULE, Meaning.setting("true", "125", "0.73", "15").rule());
    assertEquals(RULE, Meaning.setting(" true ", " 125.0 ", "0.730", "15").rule());
    for (var wrong :
        List.of(
            Arrays.asList(null, "125", "0.73", "15"),
            Arrays.asList("", "125", "0.73", "15"),
            Arrays.asList("yes", "125", "0.73", "15"),
            Arrays.asList("TRUE", "125", "0.73", "15"),
            Arrays.asList("false", "125", "0.73", "15"),
            Arrays.asList("true", null, "0.73", "15"),
            Arrays.asList("true", "125", null, "15"),
            Arrays.asList("true", "125", "0.73", null),
            Arrays.asList("true", "", "0.73", "15"),
            Arrays.asList("true", "401", "0.73", "15"),
            Arrays.asList("true", "-125", "0.73", "15"),
            Arrays.asList("true", "NaN", "0.73", "15"),
            Arrays.asList("true", "1e2", "0.73", "15"),
            Arrays.asList("true", "125", "1.01", "15"),
            Arrays.asList("true", "125", "0,73", "15"),
            Arrays.asList("true", "125", "0.73", "31"),
            Arrays.asList("true", "125", "0.73", "7.5"),
            Arrays.asList("true", "125", "0.73", "fifteen"))) {
      var setting = Meaning.setting(wrong.get(0), wrong.get(1), wrong.get(2), wrong.get(3));
      assertNull(setting.rule(), wrong.toString());
      assertTrue(setting.off().startsWith("NAUKRI247_MEANING_"), wrong.toString());
    }
  }

  @Test
  void pointsRiseWithTheCosineAndStopAtTheLimit() {
    assertEquals(0, RULE.points(0.73));
    assertEquals(10, RULE.points(0.81));
    assertEquals(-10, RULE.points(0.65));
    assertEquals(15, RULE.points(0.99));
    assertEquals(-15, RULE.points(-1));
  }

  @Test
  void oneBadValueMakesTheWholeTableUnusable() throws Exception {
    byte[] file;
    try (var in = Meaning.class.getResourceAsStream(Meaning.TABLE)) {
      file = in.readAllBytes();
    }
    String zeros = Base64.getEncoder().encodeToString(new byte[Meaning.SIZE]);
    var broken = new LinkedHashMap<String, Consumer<ObjectNode>>();
    broken.put("empty skill vector", t -> ((ObjectNode) t.path("skills")).put("Java", zeros));
    broken.put("short skill vector", t -> ((ObjectNode) t.path("skills")).put("Java", "AAAA"));
    broken.put("no Base64", t -> ((ObjectNode) t.path("skills")).put("Java", "not a vector"));
    broken.put("a number", t -> ((ObjectNode) t.path("skills")).put("Java", 5));
    broken.put("empty bias", t -> t.put("bias", zeros));
    broken.put(
        "role without its second part", t -> ((ObjectNode) t.path("roles")).putArray("backend"));
    broken.put("no skills", t -> t.putObject("skills"));
    broken.put("no roles", t -> t.putObject("roles"));
    broken.put("scale 0", t -> ((ObjectNode) t.path("scales")).put("skill", 0));
    broken.put("scale missing", t -> ((ObjectNode) t.path("scales")).remove("role"));
    broken.put("endless power", t -> ((ObjectNode) t.path("powers")).put("skill", 1.0 / 0));
    broken.put("no quality", t -> t.remove("closeness"));
    broken.put("unknown quality", t -> ((ObjectNode) t.path("closeness")).put("mean", 0.0 / 0));
    broken.put("other size", t -> t.put("size", 768));
    broken.forEach(
        (name, damage) -> {
          var document = (ObjectNode) Profiles.JSON.readTree(file);
          damage.accept(document);
          var in = new ByteArrayInputStream(Profiles.JSON.writeValueAsBytes(document));
          assertThrows(IllegalStateException.class, () -> Meaning.Table.read(in), name);
        });
    for (String text : List.of("", "{", "[]", "null"))
      assertThrows(
          IllegalStateException.class,
          () -> Meaning.Table.read(new ByteArrayInputStream(text.getBytes())),
          text);
    assertEquals(
        TABLE.skills.size(), Meaning.Table.read(new ByteArrayInputStream(file)).skills.size());
  }

  @Test
  void anUnusableTableSwitchesTheFeatureOffOnce() {
    var env =
        new MockEnvironment()
            .withProperty("NAUKRI247_MEANING_MATCH", "true")
            .withProperty("NAUKRI247_MEANING_STEP", "125")
            .withProperty("NAUKRI247_MEANING_ZERO", "0.73")
            .withProperty("NAUKRI247_MEANING_MOST", "15");
    var reads = new AtomicInteger();
    var meaning =
        new Meaning(
            env,
            () -> {
              reads.incrementAndGet();
              throw new IllegalStateException("incomplete meaning table");
            });
    assertEquals(RULE, meaning.rule());
    for (int i = 0; i < 3; i++) assertNull(meaning.table());
    assertNull(meaning.rule());
    assertEquals(1, reads.get());
  }

  /** Fails when skills were added to the catalog without a refit. */
  @Test
  void theTableCoversTheCatalog() {
    var missing =
        CATALOG.canonical.values().stream()
            .filter(name -> !TABLE.skills.containsKey(Matching.canonicalKey(name)))
            .toList();
    assertTrue(
        missing.size() * 100 <= CATALOG.canonical.size(),
        () ->
            missing.size()
                + " catalog skills have no vector. Run crawler/tools/meaning/refit.sh on the server"
                + " and commit the new table. Missing: "
                + missing);
    assertEquals(CATALOG.roles, TABLE.roles.keySet());
  }

  @Test
  void theTableAndTheJobVectorCommandNameTheSameModelAndRecipe() throws Exception {
    String recipe = Files.readString(Path.of("../crawler/tools/meaning/recipe.py"));
    assertTrue(recipe.contains("MODEL = \"" + TABLE.model + "\""));
    assertTrue(recipe.contains("RECIPE = \"" + TABLE.recipe + "\""));
    String command = Files.readString(Path.of("../crawler/internal/meaning/run.go"));
    assertTrue(command.matches("(?s).*Model\\s+= \"" + TABLE.model + "\".*"));
    assertTrue(command.matches("(?s).*Recipe\\s+= \"" + TABLE.recipe + "\".*"));
  }

  /** The refit writes these cases with its own arithmetic in Python. */
  @Test
  void addsUpLikeTheRefitDoes() throws Exception {
    var cases =
        Profiles.JSON.readTree(Files.readString(Path.of("src/test/resources/meaning-parity.json")));
    var numbers = cases.path("rule");
    var rule =
        new Meaning.Rule(
            numbers.path("step").asDouble(),
            numbers.path("zero").asDouble(),
            numbers.path("most").asInt());
    var changes = new ArrayList<JobVectors.Change>();
    for (var job : cases.path("jobs"))
      changes.add(
          new JobVectors.Change(changes.size(), 1, Base64.getDecoder().decode(job.asText()), 1));
    var jobs = JobVectors.Loaded.empty(0).with(changes, JobVectors.MAX_JOBS);
    int compared = 0;
    for (var person : cases.path("profiles")) {
      var skills = new ArrayList<String>();
      person.path("skills").forEach(name -> skills.add(Matching.canonicalKey(name.asText())));
      var roles = new ArrayList<String>();
      person.path("roles").forEach(role -> roles.add(role.asText()));
      float[] vector = TABLE.profile(skills, roles);
      for (int job = 0; job < changes.size(); job++, compared++) {
        double cosine = jobs.cosine(job, 1, vector);
        assertEquals(person.path("cosines").get(job).asDouble(), cosine, 0.0005);
        assertEquals(person.path("points").get(job).asInt(), rule.points(cosine), 1);
      }
    }
    assertEquals(100, compared);
  }

  @Test
  void leavesOutWhatHasNoVectorAndIgnoresTheOrderOfSkills() {
    var skills = keys("Go", "Java", "PostgreSQL", "Kubernetes", "React");
    float[] known = TABLE.profile(skills, List.of("backend"));
    var more = new ArrayList<>(skills.reversed());
    more.add("r:my own framework");
    more.add("k:not in the table");
    assertArrayEquals(known, TABLE.profile(more, List.of("backend", "backend", "no_such_role")));
    assertNotNull(TABLE.profile(skills, List.of()));
    assertNotNull(TABLE.profile(List.of(), List.of("backend")));
    assertNull(TABLE.profile(List.of("r:my own framework"), List.of()));
    assertNull(TABLE.profile(List.of(), List.of("no_such_role")));
    double square = 0;
    for (float value : known) square += value * value;
    assertEquals(1, square, 1e-5);
  }

  private static List<String> keys(String... names) {
    return Arrays.stream(names).map(Matching::canonicalKey).toList();
  }

  @Test
  void bandsAndTheMinimumFollowTheMovedPercentInBothDirections() {
    var search =
        Matching.SearchQuery.builder()
            .asOf(LocalDate.of(2026, 12, 25))
            .roles(List.of("backend"))
            .experience(0, 1)
            .locations(List.of("pune"))
            .workModes(List.of("hybrid"))
            .build();
    var prepared = prepared("Go", "Java", "React", "Kubernetes", "PostgreSQL");
    var strong = opening(1, List.of("Go", "Java", "React")); // 85
    var good = opening(2, List.of("Go", "Java")); // 73
    var fair = opening(3, List.of("Go")); // 62
    var weak = opening(4, List.of("Python", "Rust", "Scala")); // 50
    int[] base =
        IntStream.of(0, 1, 2, 3)
            .map(
                i ->
                    scorer
                        .scorePrepared(prepared, search, List.of(strong, good, fair, weak).get(i))
                        .score())
            .toArray();
    assertArrayEquals(new int[] {85, 73, 62, 50}, base);
    for (var test :
        List.of(
            new Move(strong, -5, 80, "Strong match"),
            new Move(strong, -6, 79, "Good match"),
            new Move(good, 7, 80, "Strong match"),
            new Move(good, 6, 79, "Good match"),
            new Move(good, -13, 60, "Good match"),
            new Move(good, -14, 59, "Possible match"),
            new Move(weak, 10, 60, "Good match"),
            new Move(weak, 9, 59, "Possible match"),
            new Move(weak, -10, 40, "Possible match"),
            new Move(weak, -11, 39, "Show more"))) {
      var moved = scorer.scorePrepared(prepared, search, test.job, test.points);
      assertEquals(test.percent, moved.score());
      assertEquals(test.band, moved.band());
      var plain = scorer.scorePrepared(prepared, search, test.job);
      assertEquals(plain.reasons(), moved.reasons());
      assertEquals(plain, scorer.scorePrepared(prepared, search, test.job, 0));
    }
    assertEquals(100, scorer.scorePrepared(prepared, search, strong, 30).score());
    assertEquals(0, scorer.scorePrepared(prepared, search, weak, -99).score());

    // Unverified years keep the job below Good, however close the text is.
    var unverified =
        Matching.JobOpening.builder()
            .id(5)
            .subdomains(List.of("backend"))
            .locations(List.of("Pune"))
            .workMode("hybrid")
            .skillsRequired(List.of("Go", "Java", "React"))
            .build();
    assertEquals("Possible match", scorer.scorePrepared(prepared, search, unverified, 15).band());

    float[] profile = TABLE.profile(prepared.strength().keySet(), List.of("backend"));
    var vectors = new ArrayList<JobVectors.Change>();
    int[] points = {-6, 8, -3, 10};
    for (int i = 0; i < 4; i++)
      vectors.add(new JobVectors.Change(i + 1, 7, jobVectorFor(profile, points[i]), i + 1));
    var state = JobVectors.Loaded.empty(0).with(vectors, JobVectors.MAX_JOBS);
    var moved = new JobVectors.Points(RULE, profile, state);
    for (int i = 0; i < 4; i++) assertEquals(points[i], moved.of(i + 1, 7));
    assertEquals(0, moved.of(99, 7));
    // 85-6=79, 73+8=81, 62-3=59, 50+10=60. Without points: 85, 73, 62, 50.
    var jobs = List.of(strong, good, fair, weak);
    assertEquals(List.of(1L, 2L, 3L, 4L), ranked(search, null, prepared, jobs, null));
    assertEquals(List.of(2L, 1L, 4L, 3L), ranked(search, null, prepared, jobs, moved));
    assertEquals(List.of(1L, 2L, 3L), ranked(search, 60, prepared, jobs, null));
    assertEquals(List.of(2L, 1L, 4L), ranked(search, 60, prepared, jobs, moved));
  }

  private record Move(Matching.JobOpening job, int points, int percent, String band) {}

  private Matching.PreparedSkills prepared(String... skills) {
    var signals = Arrays.stream(skills).map(s -> new Matching.SkillSignal(s, false)).toList();
    return scorer.prepare(
        new Matching.ProfileSignals(signals, List.of(), List.of(), "", "", "", null),
        LocalDate.of(2026, 12, 25));
  }

  private static Matching.JobOpening opening(long id, List<String> skills) {
    return Matching.JobOpening.builder()
        .id(id)
        .subdomains(List.of("backend"))
        .locations(List.of("Pune"))
        .workMode("hybrid")
        .employerExperience(true)
        .experienceMin(1)
        .experienceMax(1)
        .skillsRequired(skills)
        .build();
  }

  private List<Long> ranked(
      Matching.SearchQuery search,
      Integer minimum,
      Matching.PreparedSkills prepared,
      List<Matching.JobOpening> jobs,
      JobVectors.Points points) {
    var query =
        Matching.SearchQuery.builder()
            .asOf(search.asOf())
            .roles(search.roles())
            .experience(search.experienceMin(), search.experienceMax())
            .locations(search.locations())
            .workModes(search.workModes())
            .minimumMatchPercent(minimum)
            .build();
    var ranking =
        new MatchingJobs.Ranking(
            scorer,
            prepared,
            new MatchingFilters(query, true, MatchingFilters.BEST_MATCH, false),
            points);
    jobs.forEach(job -> ranking.add(job, 7));
    return ranking.sorted().stream().map(MatchingJobs.Ranked::id).toList();
  }
}
