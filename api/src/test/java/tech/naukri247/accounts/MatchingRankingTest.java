package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.assertEquals;

import java.time.LocalDate;
import java.util.List;
import org.junit.jupiter.api.Test;

class MatchingRankingTest {
  private final Matching scorer = new Matching(new ProfileCatalog());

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
