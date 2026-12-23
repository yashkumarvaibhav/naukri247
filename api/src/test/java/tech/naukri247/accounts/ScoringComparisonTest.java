package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;
import static tech.naukri247.accounts.ScoringComparison.*;
import static tech.naukri247.accounts.ScoringComparison.Order.*;
import static tech.naukri247.accounts.SyntheticSlates.*;

import java.util.List;
import org.junit.jupiter.api.Test;

class ScoringComparisonTest {
  private final ScoringComparison comparison = new ScoringComparison();
  private final StructuredScoring scoring = new StructuredScoring();

  private void paired(Slate slate, List<Long> live, List<Long> trial) {
    var baseline = comparison.rank(slate, BEST_MATCH);
    assertEquals(live, baseline.ids());
    assertEquals(trial, comparison.rank(slate, STRUCTURED_V2).ids());
    var scorer = new Matching(new ProfileCatalog());
    for (var c : slate.candidates()) {
      var score = scorer.score(slate.profile(), slate.filters().search(), c.job());
      assertTrue(baseline.rows().contains(new Row(c.job().id(), score.score(), score.band())));
    }
  }

  @Test
  void sparseRowGetsHalfOnAllFourLiveComponentsAndNoTrialCredit() {
    var slate = software();
    paired(slate, List.of(2L, 1L, 3L, 5L, 4L), List.of(1L, 2L, 5L, 3L, 4L));
    var sparse = slate.candidates().get(3);
    var live = new Matching(new ProfileCatalog()).score(slate.profile(), slate.filters().search(), sparse.job());
    assertEquals(new Matching.Components(500, 500, 500, 500), live.components());
    var trial = scoring.score(slate, sparse);
    assertEquals(0, trial.points());
    assertEquals(List.of("job skills", "role", "verified minimum", "city", "work mode"), trial.uncertainty());
    assertEquals(List.of("Python"), scoring.score(slate, slate.candidates().getLast()).unconfirmed());
  }

  @Test
  void rarerVerificationSkillBreaksEqualLiveCoverageWithoutLearningFromCandidates() {
    var slate = electronics();
    paired(slate, List.of(3L, 2L, 1L), List.of(3L, 1L, 2L));
    assertEquals(1, StructuredScoring.weight("Java"));
    assertTrue(StructuredScoring.weight("UVM") > StructuredScoring.weight("SQL"));
    assertEquals(2, StructuredScoring.weight("VHDL"));
    var first = slate.candidates().getFirst();
    assertEquals(scoring.score(slate, first), scoring.score(new Slate(slate.skills(), slate.filters(), List.of(first)), first));
  }

  @Test
  void switcherTargetsBackendEvenWhenPriorStackIsACompleteFrontendMatch() {
    var slate = switcher();
    paired(slate, List.of(2L, 1L, 3L), List.of(1L, 3L, 2L));
    assertEquals(39, scoring.score(slate, slate.candidates().get(1)).points());
    assertTrue(scoring.score(slate, slate.candidates().getLast()).skills() < 0.05);
  }

  @Test
  void fresherUsesExactMonthsDespiteSharedYearBuckets() {
    var slate = fresher();
    paired(slate, List.of(2L, 1L, 4L, 3L), List.of(1L, 2L, 3L));
    var scores = slate.candidates().stream().map(c -> scoring.score(slate, c)).toList();
    assertEquals(List.of(0, 1, 12, 13), scores.stream().map(StructuredScoring.Score::gapMonths).toList());
    assertEquals(List.of("Strong match", "Possible match", "Show more", "Excluded"), scores.stream().map(StructuredScoring.Score::band).toList());
    assertEquals("verified stretch over 12 months", comparison.rank(slate, STRUCTURED_V2).omitted().get(4L));
  }
}
