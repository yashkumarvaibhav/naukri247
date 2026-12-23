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
}
