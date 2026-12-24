package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.io.BufferedReader;
import java.io.IOException;
import java.io.InputStreamReader;
import java.nio.charset.StandardCharsets;
import java.time.LocalDate;
import java.util.ArrayList;
import java.util.List;
import java.util.Map;
import org.junit.jupiter.api.Test;
import tools.jackson.databind.json.JsonMapper;

class SkillMarksTest {
  private final Matching matching = new Matching(new ProfileCatalog());
  private final LocalDate day = LocalDate.of(2026, 12, 24);

  private record Example(
      int n,
      Map<String, Integer> profile,
      List<String> required,
      List<String> preferred,
      int skills,
      int percent_others_full,
      int percent_others_half,
      String why) {}

  @Test
  void skillCases() throws IOException {
    var json = JsonMapper.builder().build();
    var search = Matching.SearchQuery.builder().asOf(day).build();
    try (var stream = getClass().getResourceAsStream("/skill-cases.jsonl")) {
      assertNotNull(stream);
      var reader = new BufferedReader(new InputStreamReader(stream, StandardCharsets.UTF_8));
      var cases = reader.lines().map(line -> json.readValue(line, Example.class)).toList();
      assertEquals(260, cases.size());
      assertAll(cases.stream().map(example -> () -> check(example, search)));
    }
  }

  private void check(Example row, Matching.SearchQuery search) {
    var listed = new ArrayList<Matching.SkillSignal>();
    var used = new ArrayList<Matching.SkillUse>();
    row.profile.forEach(
        (name, strength) -> {
          switch (strength) {
            case 700 -> listed.add(new Matching.SkillSignal(name, true));
            case 850 -> used.add(new Matching.SkillUse(name, true, day.minusYears(3), false, true));
            case 1000 -> used.add(new Matching.SkillUse(name, true, day, false, true));
            default -> fail("Unexpected strength " + strength);
          }
        });
    var profile = new Matching.ProfileSignals(listed, used, List.of(), "", "", "", null);
    var job =
        Matching.JobOpening.builder()
            .skillsRequired(row.required)
            .skillsPreferred(row.preferred)
            .build();
    var result = matching.scorePrepared(matching.prepare(profile, day), search, job);
    int skills = result.components().skills();
    boolean missing = row.profile.isEmpty() || (row.required.isEmpty() && row.preferred.isEmpty());
    assertAll(
        "Case " + row.n,
        () -> assertEquals(missing ? "missing" : "known", result.evidence().skills()),
        () -> assertEquals(row.skills, skills),
        () -> assertEquals(row.percent_others_full, total(skills, 1000)),
        () -> assertEquals(row.percent_others_half, total(skills, 500)));
  }

  private int total(int skills, int other) {
    return Matching.percentage(new Matching.Components(skills, other, other, other));
  }

  @Test
  void rolePreferenceAndJobEvidenceAreIndependent() {
    var backend = List.of("backend");
    checkRole(List.of(), List.of(), 1000, "missing", "Roles not stated.");
    checkRole(List.of(), backend, 1000, "missing", "No target roles in this search.");
    checkRole(backend, List.of(), 500, "missing", "Job roles not stated.");
    checkRole(backend, backend, 1000, "known", "matches your roles.");
  }

  private void checkRole(
      List<String> wanted, List<String> stated, int marks, String evidence, String reason) {
    var search = Matching.SearchQuery.builder().roles(wanted).build();
    var job = Matching.JobOpening.builder().subdomains(stated).build();
    var result = matching.score(Matching.ProfileSignals.empty(), search, job);
    assertEquals(marks, result.components().role());
    assertEquals(evidence, result.evidence().roles());
    assertTrue(result.reasons().role().endsWith(reason));
  }
}
