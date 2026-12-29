package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.time.Instant;
import java.util.*;
import org.junit.jupiter.api.Test;

class RankingParityTest {
  private static final long TEXT = 0x12345678abcdef01L;
  private static final Matching.PreparedSkills SKILLS =
      new Matching.PreparedSkills(
          Map.of(Matching.canonicalKey("Go"), 700, Matching.canonicalKey("Java"), 850));

  private static float[] profile() {
    var profile = new float[Meaning.SIZE];
    Arrays.fill(profile, (float) (1 / Math.sqrt(Meaning.SIZE)));
    return profile;
  }

  // Freeze the original scalar operation order, including float division.
  private static double cosine(float[] profile, byte[] vector) {
    float dot = 0;
    long square = 0;
    for (int i = 0; i < vector.length; i++) {
      dot += profile[i] * vector[i];
      square += vector[i] * vector[i];
    }
    return dot / (float) Math.sqrt(square);
  }

  @Test
  void rankingMatchesFreshCardsAcrossModesVersionsAndLevelBoundaries() {
    var scorer = new Matching(new ProfileCatalog());
    var profile = profile();
    var vector = MeaningTest.jobVector(profile, 0.7643);
    var changes = new ArrayList<JobVectors.Change>();
    var jobs = new ArrayList<Matching.JobOpening>();
    var suggestion = Matching.SuggestedExperience.calibrated().getFirst();
    for (Double level : new Double[] {null, 0.0, 1.61, 1.62, 2.4, 3.0, 4.0}) {
      for (int i = 0; i < 12; i++) {
        long id = jobs.size() + 1;
        if (i != 1) changes.add(new JobVectors.Change(id, TEXT, vector, id));
        jobs.add(
            Matching.JobOpening.builder()
                .id(id)
                .postedAt(Instant.ofEpochSecond(100 - id))
                .skillsRequired(List.of("golang", "Java", "React"))
                .subdomains(List.of("full_stack"))
                .jobLevel(level)
                .experienceMin(i < 4 ? 1 : 3)
                .experienceMax(i < 5 ? 3 : 2)
                .employerExperience(i < 6)
                .suggestion(i == 7 ? suggestion : null)
                .locations(i < 9 ? List.of("Delhi") : List.of())
                .workMode(i < 10 ? "hybrid" : "remote")
                .remoteScope(i == 11 ? "india" : "")
                .build());
      }
    }
    var loaded = JobVectors.Loaded.empty(0).with(changes, jobs.size());
    double expectedCosine = cosine(profile, vector);
    for (Integer years : new Integer[] {null, 0, 1, 2, 3, 4, 5, 6, 8, 9}) {
      for (String sort : List.of("newest", "best_match")) {
        var query =
            Matching.SearchQuery.builder()
                .roles(years == null ? List.of() : List.of("backend"))
                .experience(null, years)
                .locations(List.of("Delhi"))
                .workModes(List.of("remote"))
                .minimumMatchPercent(sort.equals("newest") ? null : 60)
                .build();
        var inputs = new MatchingFilters(query, true, sort, false);
        for (var rule : new Meaning.Rule[] {null, MeaningTest.RULE, ScoringF.RULE}) {
          var points = rule == null ? null : new JobVectors.Points(rule, profile, loaded);
          var ranking = new MatchingJobs.Ranking(scorer, SKILLS, inputs, points);
          var expected = new ArrayList<MatchingJobs.Ranked>();
          var stream = scorer.new RankingScorer(SKILLS, query);
          for (var job : jobs) {
            long id = job.id();
            long text = id % 12 == 3 ? TEXT ^ (1L << 48) : TEXT;
            boolean current = id % 12 != 2 && text == TEXT;
            double value = current ? expectedCosine : Double.NaN;
            assertEquals(value, loaded.cosine(id, text, profile));
            var signal =
                rule == ScoringF.RULE
                    ? new JobVectors.Signal(0, true, value)
                    : new JobVectors.Signal(
                        current && rule != null ? rule.points(value) : 0, false, Double.NaN);
            var card = scorer.scorePrepared(SKILLS, query, job, signal);
            assertEquals(card, stream.score(job, signal));
            ranking.add(job, text);
            if (query.minimumMatchPercent() == null || card.score() >= query.minimumMatchPercent())
              expected.add(
                  new MatchingJobs.Ranked(
                      id, (byte) card.rankPercent(), Matching.bandRank(card.band()), signal, text));
          }
          var order = Comparator.comparingInt(MatchingJobs.Ranked::band);
          if (sort.equals("best_match"))
            order =
                order.thenComparing(Comparator.comparingInt(MatchingJobs.Ranked::score).reversed());
          expected.sort(order);
          assertEquals(expected, ranking.sorted());
        }
      }
    }
  }

  // After the original page and judge clocks only. No SQL, sorting or card reads in the clock.
  static void measureRankingLoop() {
    var profile = profile();
    var random = new Random(247);
    var jobs = new ArrayList<Matching.JobOpening>();
    var changes = new ArrayList<JobVectors.Change>();
    for (int id = 1; id <= 20_000; id++) {
      var vector = new byte[Meaning.SIZE];
      random.nextBytes(vector);
      changes.add(new JobVectors.Change(id, TEXT, vector, id));
      jobs.add(
          Matching.JobOpening.builder()
              .id(id)
              .skillsRequired(List.of("golang", "Java", "React"))
              .subdomains(List.of("full_stack"))
              .experienceMin(1)
              .experienceMax(1)
              .employerExperience(true)
              .jobLevel(2.4)
              .build());
    }
    var loaded = JobVectors.Loaded.empty(0).with(changes, jobs.size());
    var points = new JobVectors.Points(ScoringF.RULE, profile, loaded);
    var query = Matching.SearchQuery.builder().roles(List.of("backend")).experience(0, 1).build();
    var filters = new MatchingFilters(query, true, "best_match", false);
    var scorer = new Matching(new ProfileCatalog());
    var memory =
        (com.sun.management.ThreadMXBean) java.lang.management.ManagementFactory.getThreadMXBean();
    for (int round = 0; round < 14; round++) {
      boolean on = round % 2 == 1;
      var ranking = new MatchingJobs.Ranking(scorer, SKILLS, filters, on ? points : null);
      long before = memory.getCurrentThreadAllocatedBytes();
      long start = System.nanoTime();
      for (var job : jobs) ranking.add(job, TEXT);
      long elapsed = System.nanoTime() - start;
      long bytes = memory.getCurrentThreadAllocatedBytes() - before;
      var rows = ranking.sorted();
      assertEquals(jobs.size(), rows.size());
      assertEquals(on, rows.getFirst().signal().combined());
      System.out.printf(
          Locale.ROOT,
          "RANK LOOP round=%d on=%s ms=%.3f bytes=%d%n",
          round,
          on,
          elapsed / 1e6,
          bytes);
    }
  }
}
