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
}
