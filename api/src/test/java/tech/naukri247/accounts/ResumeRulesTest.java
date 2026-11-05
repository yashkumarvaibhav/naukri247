package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import org.junit.jupiter.api.Test;
import tools.jackson.databind.JsonNode;

class ResumeRulesTest {
  static final String SYNTHETIC =
      """
      Synthetic Candidate
      Headline: Software engineer
      City: Example City
      candidate@example.test
      Phone: +91 00000 00000
      https://example.test/portfolio
      Summary
      Synthetic résumé for CI only.
      Education
      Example Institute | BTech | Computing | Jan 2020 - Dec 2023
      CGPA: 8.5
      Coursework: Systems, Networks
      Experience
      Example Company | Developer internship | Jan 2024 - Jun 2024
      Location: Example City
      Tech: python3, PostgreSQL
      - Built a synthetic demo.
      Projects
      Fixture engine | A pretend project | Jan 2023 - Dec 2023
      Tech: Java, ImaginaryTool
      Role: Author
      Team size: 1
      - Tested synthetic inputs.
      Skills
      python3, Java, PostgreSQL, ImaginaryTool
      Achievements
      Example award | Example issuer
      A synthetic award.
      Certifications
      Example certificate | Example issuer
      A synthetic certificate.
      Publications
      Example paper | Example publisher
      A synthetic paper.
      Availability
      Notice: 30 days
      """;

  @Test
  void mapsEverySectionWithoutInventingFactsAndResolvesSharedAliases() {
    var result = new ResumeRules(new ProfileCatalog()).parse(SYNTHETIC);
    var p = (JsonNode) result.get("profile");
    assertEquals("Synthetic Candidate", p.at("/basics/name").asText());
    assertEquals("Example City", p.at("/basics/city").asText());
    assertEquals("candidate@example.test", p.at("/basics/contactEmail").asText());
    assertEquals("2020-01", p.at("/education/0/start").asText());
    assertEquals("2023-12", p.at("/education/0/end").asText());
    assertEquals("BTech", p.at("/education/0/degree").asText());
    assertEquals("internship", p.at("/experience/0/type").asText());
    assertEquals("2024-06", p.at("/experience/0/end").asText());
    assertEquals("Python", p.at("/skills/0/name").asText());
    assertFalse(p.at("/skills/0/custom").asBoolean());
    assertTrue(p.at("/skills/3/custom").asBoolean());
    assertEquals("Fixture engine", p.at("/projects/0/title").asText());
    assertEquals(1, p.at("/projects/0/teamSize").asInt());
    assertEquals(30, p.at("/availability/noticeDays").asInt());
    assertEquals(
        8,
        ((java.util.Map<?, ?>) result.get("sections"))
            .values().stream().filter(s -> !s.equals("Empty")).count());
    assertTrue(result.get("message").toString().contains("8 of 8"));
  }

  @Test
  void unknownSectionsAndSparseTextRemainReviewable() {
    var result =
        new ResumeRules(new ProfileCatalog()).parse("Synthetic Person\nUnstructured content");
    assertEquals(
        "We read the file but couldn't find clear sections. We've filled what we could — please"
            + " check the empty parts.",
        result.get("message"));
    assertEquals("Empty", ((java.util.Map<?, ?>) result.get("sections")).get("skills"));
  }

  @Test
  void overlappingDatesAndSkillsAreNotGuessed() {
    var rules = new ResumeRules(new ProfileCatalog());
    var p =
        (JsonNode)
            rules
                .parse(
                    "Experience\n"
                        + "Example Company | Developer\n"
                        + "Projects\n"
                        + "Example title\n"
                        + "Skills\n"
                        + "python3, Python, Imaginary\n")
                .get("profile");
    assertEquals("", p.at("/experience/0/type").asText());
    assertTrue(p.at("/experience/0/start").isMissingNode());
    assertEquals(2, p.get("skills").size());
  }
}
