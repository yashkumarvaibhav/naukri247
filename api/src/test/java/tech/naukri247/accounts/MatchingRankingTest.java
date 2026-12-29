package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.assertEquals;

import java.time.LocalDate;
import java.util.List;
import java.util.Map;
import org.junit.jupiter.api.Test;

class MatchingRankingTest {
  private final Matching scorer = new Matching(new ProfileCatalog());

  @Test
  void adjacentEqualSkillsNeedOneEvaluationButOtherFactsStillChangeTheScore() {
    class CountingCatalog extends ProfileCatalog {
      int resolutions;

      @Override
      String resolve(String value) {
        resolutions++;
        return super.resolve(value);
      }
    }
    var catalog = new CountingCatalog();
    var matching = new Matching(catalog);
    var query = Matching.SearchQuery.builder().roles(List.of("backend")).build();
    var inputs = new MatchingFilters(query, true, "newest", false);
    var skills = new Matching.PreparedSkills(Map.of(Matching.canonicalKey("Kubernetes"), 1000));
    var ranking = new MatchingJobs.Ranking(matching, skills, inputs, null);
    var jobs =
        List.of(
            Matching.JobOpening.builder()
                .id(1)
                .skillsRequired(List.of("k8s"))
                .subdomains(List.of("backend"))
                .build(),
            Matching.JobOpening.builder()
                .id(2)
                .skillsRequired(List.of("k8s"))
                .subdomains(List.of("frontend"))
                .build(),
            Matching.JobOpening.builder().id(3).skillsPreferred(List.of("k8s")).build(),
            Matching.JobOpening.builder().id(4).skillsPreferred(List.of("Java")).build(),
            Matching.JobOpening.builder().id(5).skillsRequired(List.of("k8s")).build());
    ranking.add(jobs.getFirst(), 0);
    int first = catalog.resolutions;
    ranking.add(jobs.get(1), 0);
    int second = catalog.resolutions;
    for (var job : jobs.subList(2, jobs.size())) ranking.add(job, 0);
    var rows = ranking.sorted();
    assertEquals(jobs.size(), rows.size());
    for (var row : rows) {
      var job = jobs.get((int) row.id() - 1);
      var expected = scorer.scorePrepared(skills, query, job);
      assertEquals(expected.rankPercent(), row.score());
      assertEquals(Matching.bandRank(expected.band()), row.band());
    }
    assertEquals(first, second, "repeated catalog work for identical skill lists");
  }

  @Test
  void bestMatchBreaksBandTiesByScoreAndRetainsInputOrderForEqualScores() {
    assertEquals(List.of(2L, 1L, 4L, 3L, 5L), ids("best_match", true, null));
    assertEquals(List.of(3L, 2L, 1L, 4L, 5L), ids("newest", true, null));
    assertEquals(List.of(2L, 1L, 4L, 3L), ids("best_match", false, null));
    assertEquals(List.of(2L, 1L, 4L), ids("best_match", true, 50));
  }

  @Test
  void rankingKeepsBothHalvesOfTheTextVersion() {
    var query = Matching.SearchQuery.builder().asOf(LocalDate.of(2026, 12, 1)).build();
    var inputs = new MatchingFilters(query, true, "best_match", false);
    var ranking =
        new MatchingJobs.Ranking(scorer, scorer.prepare(null, query.asOf()), inputs, null);
    long version = 0x12345678abcdef01L;
    ranking.add(Matching.JobOpening.builder().id(1).build(), version);
    assertEquals(version, ranking.sorted().getFirst().text());
  }

  private List<Long> ids(String sort, boolean more, Integer minimum) {
    var search =
        Matching.SearchQuery.builder()
            .asOf(LocalDate.of(2026, 12, 1))
            .roles(List.of("backend"))
            .experience(0, 1)
            .minimumMatchPercent(minimum)
            .build();
    var inputs = new MatchingFilters(search, more, sort, false);
    var ranking =
        new MatchingJobs.Ranking(scorer, scorer.prepare(null, search.asOf()), inputs, null);
    // In SQL order: 40, 50, 50, 50 and 30. An empty profile gets half even on job 4.
    ranking.add(Matching.JobOpening.builder().id(3).subdomains(List.of("frontend")).build(), 0);
    ranking.add(Matching.JobOpening.builder().id(2).build(), 0);
    ranking.add(Matching.JobOpening.builder().id(1).build(), 0);
    ranking.add(Matching.JobOpening.builder().id(4).skillsRequired(List.of("Java")).build(), 0);
    ranking.add(
        Matching.JobOpening.builder()
            .id(5)
            .subdomains(List.of("frontend"))
            .employerExperience(true)
            .experienceMin(10)
            .build(),
        0);
    return ranking.sorted().stream().map(MatchingJobs.Ranked::id).toList();
  }
}
