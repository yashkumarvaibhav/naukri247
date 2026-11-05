package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.util.*;
import org.junit.jupiter.api.Test;
import tools.jackson.databind.JsonNode;

class ResumeBoundaryTest {
  final ResumeRules rules = new ResumeRules(new ProfileCatalog());
  JsonNode profile(String text) { return (JsonNode) rules.parse(text).get("profile"); }

  @Test
  void headingAliasesAreCasePunctuationAndConjunctionTolerant() {
    for (String heading : List.of("WORK EXPERIENCE", "Professional experience:", "Employment", "Internships", "Contract Work", "Contract & Freelance Work", "Freelance", "Work History")) {
      var p = profile("Example Person\nProjects\nDemo | Example project\n" + heading + "\nDemo Co | Engineer — Contract\nJul 2026 – Aug 2026\n- Worked.\n");
      assertEquals(1, p.get("projects").size(), heading);
      assertEquals("Demo Co", p.at("/experience/0/company").asText(), heading);
    }
    for (String heading : List.of("Awards", "Awards and Achievements", "ACHIEVEMENTS & AWARDS:", "Honors", "Accomplishments"))
      assertEquals(2, profile("Example Person\n" + heading + "\n- First award\n- Second award").get("achievements").size(), heading);
    for (String heading : List.of("Personal Projects", "Academic projects", "Key Projects:"))
      assertEquals("Demo", profile("Example Person\n" + heading + "\nDemo — Example").at("/projects/0/title").asText());
    for (String heading : List.of("Profile", "Objective", "About"))
      assertEquals("Example text.", profile("Example Person\n" + heading + "\nExample text.").get("summary").asText());
  }

  @Test
  void unknownSectionsAndAmbiguousEntriesPreserveTextForReview() {
    var result = rules.parse("Example Person\nProjects\nAn unclear title\nA useful description\nVolunteering\nUnpaid community teaching\nSkills\nLLM & ML\nPython, PyTorch\n");
    var p = (JsonNode) result.get("profile");
    assertEquals(1, p.get("projects").size());
    assertEquals("A useful description", p.at("/projects/0/oneLiner").asText());
    assertFalse(p.get("projects").toString().contains("community"));
    assertTrue(p.get("summary").asText().contains("Unpaid community teaching"));
    assertEquals("Check this", ((Map<?, ?>) result.get("sections")).get("summary"));
    assertEquals("Check this", ((Map<?, ?>) result.get("sections")).get("projects"));
    assertEquals(2, p.get("skills").size());
    assertTrue(p.at("/projects/0/start").isMissingNode());
    assertEquals(0, p.get("experience").size());
  }

  @Test
  void inlineDateHeadersAndDateOrUrlBulletsDoNotCreateSpuriousEntries() {
    var p = profile("Example Person\nExperience\nOne Co | Engineer | Contract | Jan 2023 - Mar 2025\n- Presented in Apr 2024 at https://example.test/talk\nTwo Co | Developer | Full-time | Jul 2025 - Oct 2026\n- Built a demo.\nProjects\nOne | Description\n2025 – Present\n- Maintains an example.\n");
    assertEquals(2, p.get("experience").size());
    assertEquals("2025-03", p.at("/experience/0/end").asText());
    assertTrue(p.at("/experience/0/bullets/0").asText().contains("https://example.test/talk"));
    assertEquals("2026-10", p.at("/experience/1/end").asText());
    assertTrue(p.at("/projects/0/start").isMissingNode());
    assertTrue(p.at("/projects/0/bullets/0").asText().contains("2025 – Present"));
  }

  @Test
  void companyNamesAndHistoricalBulletsDoNotDetermineEmploymentType() {
    var p = profile("Example Person\nWork History\nIntern Labs | Engineer\n- Reviewed contract code in Jan 2024.\n");
    assertEquals("", p.at("/experience/0/type").asText());
    assertTrue(p.at("/experience/0/start").isMissingNode());
    assertEquals("Reviewed contract code in Jan 2024.", p.at("/experience/0/bullets/0").asText());
  }

  @Test
  void safeLinksAreDeduplicatedBoundedAndLabeled() {
    var links = ResumeRules.links("LinkedIn <https://www.linkedin.com/in/fake>\nhttps://www.linkedin.com/in/fake\n" +
        "Practice <https://leetcode.com/u/fake>\nCode360 <https://www.naukri.com/code360/profile/fake>\n" +
        "Model <https://kaggle.com/fake>\nHome <https://fake.example.test>\nWriting <https://medium.com/@fake>\n" +
        "javascript:https://evil.example.test\nfile://https://evil.example.test\nhttps://user:pass@evil.example.test\n" +
        "javascript:alert(1)\nmailto:fake@example.test\ntel:+91-0000000000\n");
    assertEquals(6, links.size());
    assertEquals(List.of("LinkedIn", "LeetCode", "Code360", "Kaggle", "Portfolio", "Writing"), links.valueStream().map(n -> n.get("label").asText()).toList());
    assertEquals(10, ResumeRules.links(java.util.stream.IntStream.range(0, 15).mapToObj(i -> "https://example.test/" + i).reduce("", (a,b) -> a + "\n" + b)).size());
  }

  @Test
  void linkTargetsUseTheExistingTextAndAnnotationBudgets() throws Exception {
    var writer = new ResumeExtraction.BoundedWriter();
    for (String unsafe : List.of("javascript:alert(1)", "file:///tmp/resume", "data:text/plain,no", "https://example.test/a b")) ResumeExtraction.target(writer, "Label", unsafe);
    assertEquals("", writer.text.toString());
    writer.write("X".repeat(ResumeExtraction.TEXT_LIMIT - 2));
    ResumeExtractionTest.code("resume_limit", () -> ResumeExtraction.target(writer, "Label", "https://example.test"));
    try (var doc = new org.apache.pdfbox.pdmodel.PDDocument(); var out = new java.io.ByteArrayOutputStream()) {
      var page = new org.apache.pdfbox.pdmodel.PDPage();
      doc.addPage(page);
      try (var stream = new org.apache.pdfbox.pdmodel.PDPageContentStream(doc, page)) {
        ResumeAccuracyFixtures.draw(stream, new org.apache.pdfbox.pdmodel.font.PDType1Font(org.apache.pdfbox.pdmodel.font.Standard14Fonts.FontName.HELVETICA), "Example", 40, 740);
      }
      for (int i = 0; i < 513; i++) ResumeAccuracyFixtures.annotation(page, "https://example.test/" + i, 40, 738, 40, 12);
      doc.save(out);
      ResumeExtractionTest.code("resume_limit", () -> ResumeExtraction.read(out.toByteArray()));
    }
  }
}
