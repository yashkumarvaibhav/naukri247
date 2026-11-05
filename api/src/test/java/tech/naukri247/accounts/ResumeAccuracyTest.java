package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.util.*;
import org.junit.jupiter.api.Test;
import tools.jackson.databind.JsonNode;

class ResumeAccuracyTest {
  final ResumeRules rules = new ResumeRules(new ProfileCatalog());

  JsonNode profile(Map<String, Object> draft) {
    return (JsonNode) draft.get("profile");
  }

  @Test
  void annotatedPdfAndHyperlinkedDocxFillStructuredFieldsWithoutCrossingSections()
      throws Exception {
    for (byte[] bytes :
        new byte[][] {ResumeAccuracyFixtures.linkedPdf(), ResumeAccuracyFixtures.linkedDocx()}) {
      try (var parser = new ParserScope()) {
        var draft = parser.parse(bytes);
        var p = profile(draft);
        assertEquals("River Example", p.at("/basics/name").asText());
        assertEquals("river@example.test", p.at("/basics/contactEmail").asText());
        assertEquals("+91-0000000000", p.at("/basics/phone").asText());
        assertEquals(5, p.at("/basics/links").size());
        assertEquals(
            List.of("LinkedIn", "GitHub", "LeetCode", "Codeforces", "Portfolio"),
            p.at("/basics/links").valueStream().map(n -> n.get("label").asText()).toList());
        for (int i = 0; i < 5; i++)
          assertEquals(
              new ArrayList<>(ResumeAccuracyFixtures.TARGETS.values()).get(i + 2),
              p.at("/basics/links/" + i + "/url").asText());
        assertEquals("Builds fictional search tools.", p.get("summary").asText());
        assertEquals(2, p.get("education").size());
        assertEquals("Sample Institute", p.at("/education/0/institute").asText());
        assertEquals("BTech", p.at("/education/0/degree").asText());
        assertEquals("Computer Science", p.at("/education/0/branch").asText());
        assertEquals("9.52", p.at("/education/0/grade").asText());
        assertTrue(p.at("/education/0/expectedGraduation").asBoolean());
        assertTrue(p.at("/education/0/start").isMissingNode());
        assertTrue(p.at("/education/0/end").isMissingNode());
        assertEquals("Algorithms", p.at("/education/0/coursework/0").asText());
        assertEquals("Networks", p.at("/education/0/coursework/1").asText());
        assertTrue(p.at("/education/0/coursework/2").asText().contains("2025 – Present"));
        assertEquals("Sample College", p.at("/education/1/institute").asText());
        assertEquals("Diploma", p.at("/education/1/degree").asText());
        assertEquals("Electronics", p.at("/education/1/branch").asText());
        assertEquals("2021-07", p.at("/education/1/start").asText());
        assertEquals("2024-06", p.at("/education/1/end").asText());
        assertEquals("88%", p.at("/education/1/grade").asText());
        assertEquals(2, p.get("experience").size());
        assertEquals("Sample Labs", p.at("/experience/0/company").asText());
        assertEquals("Software Engineer", p.at("/experience/0/role").asText());
        assertEquals("contract", p.at("/experience/0/type").asText());
        assertEquals("2026-07", p.at("/experience/0/start").asText());
        assertEquals("2026-08", p.at("/experience/0/end").asText());
        assertEquals("Built a synthetic API.", p.at("/experience/0/bullets/0").asText());
        assertEquals("Sample City", p.at("/experience/0/location").asText());
        assertEquals("remote", p.at("/experience/0/workMode").asText());
        assertEquals("Python", p.at("/experience/0/skills/0/name").asText());
        assertEquals("Sample Studio", p.at("/experience/1/company").asText());
        assertEquals("Developer", p.at("/experience/1/role").asText());
        assertEquals("freelance", p.at("/experience/1/type").asText());
        assertEquals("2026-09", p.at("/experience/1/start").asText());
        assertTrue(p.at("/experience/1/ongoing").asBoolean());
        assertTrue(p.at("/experience/1/end").isMissingNode());
        assertEquals("Maintains a fictional demo.", p.at("/experience/1/bullets/0").asText());
        assertEquals(2, p.get("projects").size());
        for (int i = 0; i < 2; i++) {
          assertEquals(i == 0 ? "Atlas" : "Beacon", p.at("/projects/" + i + "/title").asText());
          assertEquals(
              i == 0 ? "A fictional search index" : "A sample dashboard",
              p.at("/projects/" + i + "/oneLiner").asText());
          assertEquals(i == 0 ? "2023-01" : "2026-07", p.at("/projects/" + i + "/start").asText());
          assertEquals(i == 0 ? "2025-03" : "2026-08", p.at("/projects/" + i + "/end").asText());
          assertEquals(
              "https://github.com/fake-river/" + (i == 0 ? "atlas" : "beacon"),
              p.at("/projects/" + i + "/links/0/url").asText());
          assertEquals(
              i == 0 ? "Python" : "Java", p.at("/projects/" + i + "/skills/0/name").asText());
          assertEquals(
              i == 0 ? "PostgreSQL" : "React", p.at("/projects/" + i + "/skills/1/name").asText());
          assertEquals(
              i == 0 ? "Indexed fictional records." : "Rendered synthetic metrics.",
              p.at("/projects/" + i + "/bullets/0").asText());
        }
        assertEquals(
            List.of("Python", "Java", "PyTorch", "TensorFlow", "Git", "FictionalTool"),
            p.get("skills").valueStream().map(n -> n.get("name").asText()).toList());
        assertTrue(p.at("/skills/5/custom").asBoolean());
        assertEquals(2, p.get("achievements").size());
        assertEquals("Won the fictional coding cup.", p.at("/achievements/0/title").asText());
        assertEquals("Received a sample research award.", p.at("/achievements/1/title").asText());
        assertEquals("Found", ((Map<?, ?>) draft.get("sections")).get("skills"));
        assertEquals("Check this", ((Map<?, ?>) draft.get("sections")).get("experience"));
        assertEquals("Empty", ((Map<?, ?>) draft.get("sections")).get("certifications"));
        assertTrue(draft.get("message").toString().contains("6 of 8"));
      }
    }
  }

  static final class ParserScope implements AutoCloseable {
    final ResumeParser parser = new ResumeParser(new ProfileCatalog());

    Map<String, Object> parse(byte[] bytes) {
      try (var lease = parser.acquire()) {
        return parser.parse(lease, bytes).draft();
      }
    }

    public void close() {
      parser.shutdown();
    }
  }

  @Test
  void plainSingleColumnAndUnchanged04cFixtures() throws Exception {
    for (String text : List.of(ResumeAccuracyFixtures.PLAIN, ResumeRulesTest.SYNTHETIC)) {
      var expected = rules.parse(text);
      for (byte[] bytes :
          new byte[][] {ResumeFixtures.pdf(text, 1, false), ResumeFixtures.docx(text)}) {
        var extracted = rules.parse(ResumeExtraction.read(bytes).text());
        // The original 04c PDF helper intentionally changes the accent in its synthetic summary.
        assertEquals(
            ((tools.jackson.databind.node.ObjectNode) profile(expected).deepCopy())
                .put(
                    "summary",
                    profile(expected).get("summary").asText().replace("résumé", "resume")),
            ((tools.jackson.databind.node.ObjectNode) profile(extracted).deepCopy())
                .put(
                    "summary",
                    profile(extracted).get("summary").asText().replace("résumé", "resume")));
        assertEquals(expected.get("sections"), extracted.get("sections"));
      }
    }
    var p = profile(rules.parse(ResumeAccuracyFixtures.PLAIN));
    assertEquals("Morgan Sample", p.at("/basics/name").asText());
    assertEquals("+91-0000000001", p.at("/basics/phone").asText());
    assertEquals("MSc", p.at("/education/0/degree").asText());
    assertEquals("2023-01", p.at("/education/0/start").asText());
    assertEquals("2025-03", p.at("/education/0/end").asText());
    assertEquals("Signals", p.at("/education/0/coursework/0").asText());
    assertEquals("full_time", p.at("/experience/0/type").asText());
    assertEquals("2025-01", p.at("/experience/0/start").asText());
    assertEquals("2026-10", p.at("/experience/0/end").asText());
    assertEquals("Shipped a fictional board.", p.at("/experience/0/bullets/0").asText());
    assertEquals("Sensor Kit", p.at("/projects/0/title").asText());
    assertEquals("A fictional sensor", p.at("/projects/0/oneLiner").asText());
    assertEquals("2024-07", p.at("/projects/0/start").asText());
    assertEquals("2024-08", p.at("/projects/0/end").asText());
    assertEquals("C", p.at("/projects/0/skills/0/name").asText());
    assertEquals("https://github.com/fake-morgan/sensor", p.at("/projects/0/links/0/url").asText());
    assertEquals(5, p.get("skills").size());
    assertEquals("Fictional hardware prize", p.at("/achievements/0/title").asText());
    assertEquals("Sample safety certificate", p.at("/certifications/0/title").asText());
    assertEquals("Sample signals paper", p.at("/publications/0/title").asText());
  }
}
