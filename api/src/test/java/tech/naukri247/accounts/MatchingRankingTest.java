package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.assertEquals;

import java.time.LocalDate;
import java.util.List;
import org.junit.jupiter.api.Test;

class MatchingRankingTest {
  private final Matching scorer = new Matching(new ProfileCatalog());

  @Test
  void bestMatchBreaksBandTiesByScoreAndRetainsInputOrderForEqualScores() {
    assertEquals(List.of(2L, 1L, 3L, 4L), ids("best_match", true, null));
    assertEquals(List.of(3L, 2L, 1L, 4L), ids("newest", true, null));
    assertEquals(List.of(2L, 1L, 3L), ids("best_match", false, null));
    assertEquals(List.of(2L, 1L), ids("best_match", true, 50));
  }

  private List<Long> ids(String sort, boolean more, Integer minimum) {
    var search =
        Matching.SearchQuery.builder()
            .asOf(LocalDate.of(2026, 12, 1))
            .roles(List.of("backend"))
            .minimumMatchPercent(minimum)
            .build();
    var inputs = new MatchingFilters(search, more, sort, false);
    var ranking = new MatchingJobs.Ranking(scorer, scorer.prepare(null, search.asOf()), inputs);
    // All unverified. In SQL order the scores are 40, 50, 50 and 25.
    ranking.add(Matching.JobOpening.builder().id(3).subdomains(List.of("frontend")).build());
    ranking.add(Matching.JobOpening.builder().id(2).build());
    ranking.add(Matching.JobOpening.builder().id(1).build());
    ranking.add(Matching.JobOpening.builder().id(4).skillsRequired(List.of("Java")).build());
    return ranking.sorted().stream().map(MatchingJobs.Ranked::id).toList();
  }
}
