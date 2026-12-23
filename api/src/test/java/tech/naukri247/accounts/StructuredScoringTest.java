package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;
import static tech.naukri247.accounts.ScoringComparison.*;
import static tech.naukri247.accounts.SyntheticSlates.*;

import java.util.List;
import org.junit.jupiter.api.Test;

class StructuredScoringTest {
  private final StructuredScoring trial = new StructuredScoring();

  private StructuredScoring.Score score(Candidate row, String controls) {
    var slate = new Slate(STACK, filters("backend", 0, controls), List.of(row));
    return trial.score(slate, row);
  }

  @Test
  void goodNeedsRequiredSkillSupport() {
    var python = job(1, "backend", List.of("Python"));
    var empty = job(2, "backend", List.of());
    var switcher = switcher();
    assertEquals(
        List.of(59, 59, 59),
        List.of(
            score(python, "{}").points(),
            score(empty, "{}").points(),
            trial.score(switcher, switcher.candidates().getLast()).points()));
    for (int count : List.of(5, 14)) {
      var required = LONG.subList(0, count);
      var row = job(count, "backend", required);
      assertEquals(59, trial.score(slate("backend", JAVA, row), row).points());
      assertEquals("Strong match", trial.score(slate("backend", required, row), row).band());
    }
  }

  @Test
  void unsetPreferencesDoNotCountAsMissingEvidence() {
    var row = job(1, "backend", STACK);
    var open = score(row, "{\"experienceMin\":0}");
    var none = score(row, "{\"locations\":[],\"workModes\":[],\"experienceMin\":0}");
    assertEquals(List.of(86, 84), List.of(open.points(), none.points()));
    assertTrue(none.uncertainty().isEmpty());
  }

  @Test
  void remoteIndiaAndRelocationCountTowardPlace() {
    var remote =
        verified(
            opening(1, "backend", STACK)
                .locations(List.of())
                .workMode("remote")
                .remoteScope("india"),
            0);
    var away = verified(opening(2, "backend", STACK).locations(List.of("Pune")), 0);
    assertEquals(
        List.of(89, 87),
        List.of(
            score(remote, "{\"workModes\":[\"remote\"]}").points(),
            score(away, "{\"relocate\":true}").points()));
  }

  @Test
  void strongJobStaysVisibleThroughoutTheVerifiedGracePeriod() {
    var slate = fresher();
    assertEquals(
        List.of(89, 59, 48, 0),
        slate.candidates().stream().map(c -> trial.score(slate, c).points()).toList());
    int previous = score(job(1, "backend", STACK), "{}").points();
    for (int gap = 1; gap <= 12; gap++) {
      var stretched = score(verified(opening(1, "backend", STACK), gap), "{}");
      assertEquals("Possible match", stretched.band());
      assertTrue(stretched.points() < previous);
      previous = stretched.points();
    }
    assertTrue(score(verified(opening(1, "backend", STACK), 13), "{}").excluded());
  }

  @Test
  void goodThresholdIsInclusiveAndPreferredMatchesCannotSubstitute() {
    var exact = job(1, "backend", List.of("Java", "Go"));
    var below =
        verified(
            opening(2, "backend", List.of("Java", "Go", "Rust")).skillsPreferred(List.of("SQL")),
            0);
    assertEquals(0.25, score(exact, "{}").skills());
    assertEquals("Good match", score(exact, "{}").band());
    assertEquals("Possible match", score(below, "{}").band());
  }

  @Test
  void unusedWeightIsDistinctFromMissingJobFacts() {
    var row = job(1, "backend", STACK);
    var city = score(row, "{\"locations\":[]}");
    var mode = score(row, "{\"workModes\":[]}");
    assertEquals(List.of("city"), city.notApplied());
    assertEquals(List.of("work mode"), mode.notApplied());
    assertEquals(89, city.points());
    assertEquals(89, mode.points());
    var blank = verified(opening(2, "backend", STACK).locations(List.of()).workMode(""), 0);
    var active = score(blank, "{\"relocate\":true}");
    assertEquals(List.of("city", "work mode"), active.uncertainty());
    assertEquals(0, active.location());
    assertEquals(79, active.points());
    var open = new Candidate(opening(3, "backend", STACK).build(), DAY, null);
    var unknown = score(open, "{\"experienceMin\":0}");
    assertEquals(List.of("search maximum"), unknown.notApplied());
    assertEquals(List.of("verified minimum"), unknown.uncertainty());
    assertFalse(unknown.experienceFit());
    assertEquals(59, unknown.points());
  }

  @Test
  void onlyWantedIndiaEligibleRemoteJobsEarnPlaceCreditWithoutACity() {
    for (String scope : List.of("India", "APAC", "worldwide", "US", "")) {
      var row =
          verified(
              opening(1, "backend", STACK)
                  .locations(List.of())
                  .workMode("remote")
                  .remoteScope(scope),
              0);
      boolean eligible = !scope.equals("US") && !scope.isEmpty();
      assertEquals(0, score(row, "{}").location());
      assertEquals(eligible ? 5 : 0, score(row, "{\"remoteIndia\":true}").location());
      assertEquals(eligible ? 10 : 5, score(row, "{\"workModes\":[\"remote\"]}").location());
    }
  }

  @Test
  void defaultVisibilityKeepsStrongStretchButCanDropWeakStretch() {
    var strong = verified(opening(1, "backend", STACK), 12);
    var weak = verified(opening(2, "backend", List.of("Python")), 12);
    var far = verified(opening(3, "backend", STACK), 13);
    var slate = new Slate(STACK, filters("backend", 0, "{}"), List.of(strong, weak, far));
    var ranked = new ScoringComparison().rank(slate, Order.STRUCTURED_V2);
    assertEquals(List.of(1L), ranked.ids());
    assertEquals("Show more", ranked.omitted().get(2L));
    assertEquals("verified stretch over 12 months", ranked.omitted().get(3L));
  }

  @Test
  void lowestStrongScoreReachesExactlyFortyAtTwelveMonthsBeyondCustomMaximum() {
    var preferred = List.of("SQL", "Go", "Rust");
    String controls = "{\"experienceMax\":2}";
    for (int gap = 0; gap <= 13; gap++) {
      var job = opening(1, "backend", JAVA).skillsPreferred(preferred);
      var result = score(verified(job, 24 + gap), controls);
      assertEquals(gap, result.gapMonths());
      if (gap == 0) assertEquals(80, result.points());
      else if (gap <= 12) assertEquals(52 - gap, result.points());
      else assertTrue(result.excluded());
    }
  }
}
