package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.nio.file.*;
import java.time.LocalDate;
import java.util.*;
import org.junit.jupiter.api.Test;
import tools.jackson.databind.JsonNode;

class JudgeFactsTest {
  @Test
  void pilotConfigurationIsAllOrNothing() {
    assertEquals(
        Set.of(1L, 23L, Long.MAX_VALUE), MatchJudge.parsePilots("1,23,23," + Long.MAX_VALUE));
    for (String raw :
        List.of(
            "",
            " ",
            ",",
            "1,",
            ",1",
            "1,,2",
            "1, 2",
            "1,02",
            "1,+2",
            "1,0",
            "1,-2",
            "1,2x",
            "1,9223372036854775808")) {
      assertTrue(MatchJudge.parsePilots(raw).isEmpty());
    }
  }

  @Test
  void versionAgreesWithThePinnedModel() throws Exception {
    var script = Files.readString(Path.of("../crawler/tools/judge/model.py"));
    assertTrue(script.contains("VERSION = \"" + MatchJudge.VERSION + "\""));
  }

  @Test
  void fortyPrompts() throws Exception {
    var catalog = new ProfileCatalog();
    var cases =
        Profiles.JSON
            .readTree(Files.readString(Path.of("../crawler/tools/judge/parity.json")))
            .get("examples");
    assertEquals(40, cases.size());
    for (var row : cases) {
      var p = row.get("person");
      var skills = new HashMap<String, Integer>();
      for (String name : list(p.get("skills"))) skills.put(Matching.canonicalKey(name), 700);
      skills.put("r:CustomCanary", 1000);
      var query =
          Matching.SearchQuery.builder()
              .asOf(LocalDate.EPOCH)
              .roles(list(p.get("target_roles")))
              .experience(number(p.get("exp_min")), number(p.get("exp_max")))
              .locations(list(p.get("cities")))
              .workModes(list(p.get("work_modes")))
              .remoteIndia(p.get("open_to_remote").asBoolean())
              .build();
      assertEquals(
          row.get("facts").asText(),
          JudgeFacts.render(catalog, new Matching.PreparedSkills(skills), query));
    }
  }

  private static Integer number(JsonNode n) {
    return n.isNull() ? null : n.asInt();
  }

  private static List<String> list(JsonNode n) {
    var values = new ArrayList<String>();
    for (var value : n) values.add(value.asText());
    return values;
  }

  @Test
  void onlyStrongBelowTheLine() {
    for (double grade : List.of(0d, 1.9999, 2 - 1e-10, 2d, 3d)) {
      var d = new MatchJudge.Decision("", "", Map.of(new MatchJudge.Job(1, 2), grade));
      assertEquals(grade < 1.999999999, d.moved(1, 2, 0));
      for (int band = 1; band < 4; band++) assertFalse(d.moved(1, 2, band));
      assertFalse(d.moved(1, 3, 0));
      assertFalse(d.moved(2, 2, 0));
    }
  }
}
