package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import org.junit.jupiter.api.Test;
import org.springframework.mock.env.MockEnvironment;

class ScoringFTest {
  @Test
  void recipeMatchesEverySuppliedMark() throws Exception {
    try (var input = getClass().getResourceAsStream("/marks-parity.json")) {
      var cases = Profiles.JSON.readTree(input);
      assertEquals(120, cases.size());
      for (var c : cases) {
        var parts =
            new Matching.Components(
                c.get("skills").asInt(),
                c.get("role").asInt(),
                c.get("years").asInt(),
                c.get("place").asInt());
        var marks =
            ScoringF.marks(
                parts,
                c.get("cosine").isNull() ? Double.NaN : c.get("cosine").asDouble(),
                c.get("has_roles").asBoolean(),
                c.get("job_level").isNull() ? null : c.get("job_level").asDouble(),
                c.get("person_years").isNull() ? null : c.get("person_years").asInt());
        assertEquals(c.get("percent").asInt(), marks.percent(), c::toString);
        assertEquals(
            c.get("shown").asInt(), marks.shown(c.get("years_stated").asBoolean()), c::toString);
      }
    }
  }

  @Test
  void modeTwoOwnsBothSwitchesEvenWhenTheProfileTableFails() {
    var env =
        new MockEnvironment()
            .withProperty("NAUKRI247_MEANING_MATCH", "true")
            .withProperty("NAUKRI247_MEANING_STEP", "0")
            .withProperty("NAUKRI247_MEANING_ZERO", "0")
            .withProperty("NAUKRI247_MEANING_MOST", "0")
            .withProperty("NAUKRI247_READ_ROLES", "on");
    assertFalse(new Meaning(env).rule().combined());
    assertTrue(new RoleLabels(new ProfileCatalog(), env).enabled());
    env.withProperty("NAUKRI247_SCORING", "2");
    var meaning =
        new Meaning(
            env,
            () -> {
              throw new IllegalStateException("missing table");
            });
    assertEquals(ScoringF.RULE, meaning.rule());
    assertFalse(new RoleLabels(new ProfileCatalog(), env).enabled());
    assertNull(meaning.table());
    assertNull(meaning.rule());
  }

  @Test
  void missingPartsAndPenaltiesUseTheSameScale() {
    var full = new Matching.Components(1000, 1000, 1000, 1000);
    assertEquals(87, ScoringF.marks(full, Double.NaN, true, null, 0).percent());
    assertEquals(87, ScoringF.marks(full, 0.73, true, 4.0, null).percent());
    assertEquals(59, ScoringF.marks(full, 1, true, null, null).shown(false));
    assertEquals(100, ScoringF.marks(full, 0.73, false, null, null).percent());
    assertEquals("", ScoringF.marks(full, 0.73, true, 1.61, 0).reason());
    assertEquals(
        "The work looks more senior than your years.",
        ScoringF.marks(full, 0.73, true, 1.62, 0).reason());
    assertEquals(
        "The work looks more junior than your years.",
        ScoringF.marks(full, 0.73, true, 0.0, 10).reason());
  }

  @Test
  void pagingPreservesFractionalMeaningAndMissingVectors() {
    float[] values = {Float.NaN, -1, 0, 0.5f, Math.nextUp(0.5f), 0.6132f, 0.73f, 0.8401f, 1};
    var packed = new byte[values.length * 3];
    for (int i = 0; i < values.length; i++) ScoringF.store(packed, i, values[i]);
    var parts = new Matching.Components(700, 500, 1000, 1000);
    for (int i = 0; i < values.length; i++) {
      double restored = ScoringF.restore(packed, i);
      if (!(values[i] < 0.5)) assertEquals((double) values[i], restored);
      for (boolean roles : new boolean[] {true, false}) {
        assertEquals(
            ScoringF.marks(parts, values[i], roles, 2.35, 1),
            ScoringF.marks(parts, restored, roles, 2.35, 1));
      }
    }
  }

  @Test
  void unrestrictedRolesAndOneSidedYearsReachTheScorer() {
    var scorer = new Matching(new ProfileCatalog());
    var job =
        Matching.JobOpening.builder()
            .employerExperience(true)
            .experienceMin(9)
            .jobLevel(0.0)
            .build();
    var signal = new JobVectors.Signal(0, true, 0.73);
    var unbounded = Matching.SearchQuery.builder().build();
    var score = scorer.scorePrepared(null, unbounded, job, signal);
    assertEquals(1000, score.components().role());
    assertEquals(64, score.score());
    assertFalse(score.reasons().experience().contains("The work looks"));
    var minimum = Matching.SearchQuery.builder().experience(9, null).build();
    var maximum = Matching.SearchQuery.builder().experience(0, 9).build();
    var lower = scorer.scorePrepared(null, minimum, job, signal);
    var upper = scorer.scorePrepared(null, maximum, job, signal);
    assertEquals(40, lower.score());
    assertEquals(lower.score(), upper.score());
    assertTrue(
        lower.reasons().experience().contains("The work looks more junior than your years."));
  }
}
