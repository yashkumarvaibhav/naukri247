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
    var live =
        new Matching(new ProfileCatalog())
            .score(slate.profile(), slate.filters().search(), sparse.job());
    assertEquals(new Matching.Components(500, 500, 500, 500), live.components());
    var trial = scoring.score(slate, sparse);
    assertEquals(0, trial.points());
    assertEquals(
        List.of("job skills", "role", "verified minimum", "city", "work mode"),
        trial.uncertainty());
    assertEquals(
        List.of("Python"), scoring.score(slate, slate.candidates().getLast()).unconfirmed());
  }

  @Test
  void rarerVerificationSkillBreaksEqualLiveCoverageWithoutLearningFromCandidates() {
    var slate = electronics();
    paired(slate, List.of(3L, 2L, 1L), List.of(3L, 1L, 2L));
    assertEquals(1, StructuredScoring.weight("Java"));
    assertTrue(StructuredScoring.weight("UVM") > StructuredScoring.weight("SQL"));
    assertEquals(2, StructuredScoring.weight("VHDL"));
    var first = slate.candidates().getFirst();
    assertEquals(
        scoring.score(slate, first),
        scoring.score(new Slate(slate.skills(), slate.filters(), List.of(first)), first));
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
    assertEquals(10, scores.getFirst().location());
    assertEquals(
        List.of(89, 59, 48, 0), scores.stream().map(StructuredScoring.Score::points).toList());
    assertEquals(
        List.of(0, 1, 12, 13), scores.stream().map(StructuredScoring.Score::gapMonths).toList());
    assertEquals(
        List.of("Strong match", "Possible match", "Possible match", "Excluded"),
        scores.stream().map(StructuredScoring.Score::band).toList());
    assertEquals(
        "verified stretch over 12 months", comparison.rank(slate, STRUCTURED_V2).omitted().get(4L));
  }

  @Test
  void uncertaintyCapsHighInferredAndLegacyScoresWithoutAStretchCutoff() {
    var inferred = Matching.SuggestedExperience.calibrated().getLast();
    assertTrue(inferred.minYears() > 1);
    var a = new Candidate(opening(1, "backend", STACK).suggestion(inferred).build(), DAY, null);
    var b = new Candidate(opening(2, "backend", STACK).build(), DAY, null);
    var legacy =
        new Candidate(
            opening(3, "backend", STACK).employerExperience(true).experienceMin(10).build(),
            DAY,
            null);
    var slate = slate("backend", STACK, a, b, legacy);
    paired(slate, List.of(3L, 2L, 1L), List.of(3L, 2L, 1L));
    for (var c : slate.candidates()) {
      var score = scoring.score(slate, c);
      assertFalse(score.excluded());
      assertEquals(0, score.experience());
      assertEquals("Possible match", score.band());
      assertEquals(List.of("verified minimum"), score.uncertainty());
    }
  }

  @Test
  void effectiveUpperBoundCanFollowProfileBeOverriddenOrStayOpen() {
    var c = verified(opening(1, "backend", STACK), 37);
    var following = new Slate(STACK, filters("backend", 1.1, "{}"), List.of(c));
    assertEquals(13, scoring.score(following, c).gapMonths());
    assertTrue(comparison.rank(following, STRUCTURED_V2).rows().isEmpty());
    var custom = new Slate(STACK, filters("backend", 1.1, "{\"experienceMax\":3}"), List.of(c));
    assertEquals(1, scoring.score(custom, c).gapMonths());
    paired(custom, List.of(1L), List.of(1L));
    var open = new Slate(STACK, filters("backend", 1.1, "{\"experienceMin\":0}"), List.of(c));
    var score = scoring.score(open, c);
    assertNull(score.gapMonths());
    assertEquals(List.of("search maximum"), score.notApplied());
    assertTrue(score.experienceFit());
    assertEquals("Strong match", score.band());
    assertFalse(score.excluded());
  }

  @Test
  void requiredWinsAcrossListsAndOptionalEvidenceAloneCannotReachStrong() {
    var a = verified(opening(1, "backend", JAVA).skillsPreferred(List.of("SQL")), 0);
    var b =
        verified(
            opening(2, "backend", List.of("Java", "Java"))
                .skillsPreferred(List.of("SQL", "SQL", "Java")),
            0);
    var c = verified(opening(3, "backend", List.of("SQL")).skillsPreferred(JAVA), 0);
    var d = verified(opening(4, "backend", List.of()).skillsPreferred(JAVA), 0);
    var slate = slate("backend", JAVA, a, b, c, d);
    paired(slate, List.of(4L, 2L, 1L, 3L), List.of(2L, 1L, 4L, 3L));
    assertEquals(scoring.score(slate, a), scoring.score(slate, b));
    assertEquals(0.4, scoring.score(slate, a).skills(), 1e-10);
    assertEquals(0.1, scoring.score(slate, c).skills(), 1e-10);
    assertEquals("Possible match", scoring.score(slate, d).band());
    assertEquals("Good match", scoring.score(slate, a).band());
    assertEquals(0, scoring.score(slate("backend", List.of(), a), a).skills());
  }

  @Test
  void tiesUsePostedThenFirstSeenFallbackAndHigherIdRegardlessOfPermutation() {
    var a = verified(opening(7, "backend", JAVA).postedAt(DAY), 0);
    var b = verified(opening(6, "backend", JAVA).postedAt(DAY), 0);
    var c = new Candidate(job(1, "backend", JAVA).job(), DAY.plusSeconds(1), 0);
    var d = new Candidate(job(9, "backend", STACK).job(), DAY.plusSeconds(2), 0);
    var forward = slate("backend", JAVA, a, b, c, d);
    var reverse = slate("backend", JAVA, d, c, b, a);
    var expected = List.of(1L, 7L, 6L, 9L);
    paired(forward, expected, expected);
    paired(reverse, expected, expected);
  }

  @Test
  void bandBeatsHigherUnverifiedPointsAndBothOrdersRespectVisibilityControls() {
    var known = job(1, "backend", STACK);
    var missing = new Candidate(opening(2, "backend", JAVA).build(), DAY, null);
    var mismatch = job(3, "frontend", List.of("Python"));
    var slate = slate("backend", JAVA, known, missing, mismatch);
    paired(slate, List.of(1L, 2L, 3L), List.of(1L, 2L, 3L));
    var limited =
        new Slate(JAVA, filters("backend", 0, "{\"minimumMatchPercent\":60}"), slate.candidates());
    assertEquals(List.of(1L, 2L), comparison.rank(limited, BEST_MATCH).ids());
    assertEquals(List.of(1L), comparison.rank(limited, STRUCTURED_V2).ids());
    var defaults = new Slate(JAVA, filters("backend", 0, "{}"), slate.candidates());
    for (var order : Order.values()) {
      assertEquals(List.of(1L, 2L), comparison.rank(defaults, order).ids());
    }
  }

  @Test
  void compareFiveAndFourteenRequiredSkillsWithTheSameFiveHeld() {
    var held = LONG.subList(0, 5);
    var median = job(1, "backend", held);
    var longer = job(2, "backend", LONG.subList(0, 14));
    var slate = slate("backend", held, median, longer);
    paired(slate, List.of(1L, 2L), List.of(1L, 2L));
    assertEquals("Strong match", scoring.score(slate, median).band());
    assertEquals("Good match", scoring.score(slate, longer).band());
  }

  @Test
  void cappedTiesPreferRequiredCoverageThenUncappedPointsThenTimeAndId() {
    var all = new Candidate(opening(1, "backend", STACK).build(), DAY, null);
    var some = job(2, "backend", LONG.subList(0, 5));
    var missing = List.of("Python");
    var preferred = verified(opening(3, "backend", missing).skillsPreferred(STACK), 0);
    var newer = verified(opening(4, "backend", missing).postedAt(DAY.plusSeconds(1)), 0);
    var a = job(5, "backend", missing);
    var b = job(6, "backend", missing);
    var slate = slate("backend", STACK, a, newer, some, all, preferred, b);
    var result = comparison.rank(slate, STRUCTURED_V2);
    assertEquals(6, result.rows().size());
    for (var row : result.rows()) assertEquals(new Row(row.id(), 59, "Possible match"), row);
    assertEquals(List.of(1L, 2L, 3L, 4L, 6L, 5L), result.ids());
  }

  @Test
  void stretchTiesUseBothEvidenceKeysButCannotPassHigherFinalPoints() {
    var held = LONG.subList(0, 5);
    var higher = job(1, "backend", List.of("Java", "Redis"));
    var full = verified(opening(2, "backend", held), 1);
    var away = verified(opening(3, "backend", held).locations(List.of("Pune")), 1);
    var shorter = verified(opening(4, "backend", STACK), 1);
    var slate = slate("backend", held, shorter, full, higher, away);
    var result = comparison.rank(slate, STRUCTURED_V2);
    assertEquals(List.of(74, 59, 59, 59), result.rows().stream().map(Row::points).toList());
    assertEquals(List.of(1L, 2L, 3L, 4L), result.ids());
    assertEquals(96, scoring.score(slate, full).uncappedPoints());
    assertEquals(91, scoring.score(slate, away).uncappedPoints());
    assertEquals(89, scoring.score(slate, shorter).uncappedPoints());
  }
}
