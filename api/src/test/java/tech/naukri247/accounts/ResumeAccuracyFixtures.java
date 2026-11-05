package tech.naukri247.accounts;

import java.io.*;
import java.util.*;
import org.apache.pdfbox.pdmodel.*;
import org.apache.pdfbox.pdmodel.common.PDRectangle;
import org.apache.pdfbox.pdmodel.font.*;
import org.apache.pdfbox.pdmodel.interactive.action.PDActionURI;
import org.apache.pdfbox.pdmodel.interactive.annotation.PDAnnotationLink;
import org.apache.poi.xwpf.usermodel.*;

/** Fictional people and reserved example.test domains. All binaries are generated only in CI. */
final class ResumeAccuracyFixtures {
  static final String BODY =
      """
      SUMMARY
      Builds fictional search tools.
      EDUCATION
      Sample Institute — BTech (Computer Science)
      2025 – Present | CGPA: 9.52
      Coursework: Algorithms, Networks
      Sample College | Diploma | Electronics
      Jul 2021 – Jun 2024
      Grade: 88%
      SKILLS
      Languages\tPython, Java
      LLM & ML\tPyTorch, TensorFlow
      Tools\tGit, FictionalTool
      PROJECTS
      Atlas — A fictional search index
      Jan 2023 – Mar 2025
      GitHub: github.com/fake-river/atlas | Stack: Python, PostgreSQL
      - Indexed fictional records.
      Beacon — A sample dashboard
      Jul 2026 – Aug 2026
      Stack: Java, React
      - Rendered synthetic metrics.
      CONTRACT WORK
      Sample Labs | Software Engineer — Contract (previously Intern)
      Jul 2026 – Aug 2026
      Location: Sample City
      Work mode: remote
      Tech: Python, Git
      - Built a synthetic API.
      Sample Studio | Developer — Freelance
      Sep 2026 – Present
      - Maintains a fictional demo.
      AWARDS AND ACHIEVEMENTS
      - Won the fictional coding cup.
      - Received a sample research award.
      """;

  static final Map<String, String> TARGETS = new LinkedHashMap<>();

  static {
    TARGETS.put("Email", "mailto:river@example.test");
    TARGETS.put("Phone", "tel:+91-0000000000");
    TARGETS.put("LinkedIn", "https://www.linkedin.com/in/fake-river");
    TARGETS.put("GitHub", "https://github.com/fake-river");
    TARGETS.put("LeetCode", "https://leetcode.com/u/fake-river");
    TARGETS.put("Codeforces", "https://codeforces.com/profile/fake-river");
    TARGETS.put("Portfolio", "https://river.example.test");
  }

  static byte[] linkedPdf() throws Exception {
    try (var doc = new PDDocument();
        var out = new ByteArrayOutputStream()) {
      var page = new PDPage();
      doc.addPage(page);
      var font = new PDType1Font(Standard14Fonts.FontName.HELVETICA);
      try (var stream = new PDPageContentStream(doc, page)) {
        draw(stream, font, "River Example", 40, 765);
        float x = 40;
        for (var link : TARGETS.entrySet()) {
          String label =
              switch (link.getKey()) {
                case "Phone" -> "+91-0000000000";
                case "Email" -> "river@example.test";
                default -> link.getKey();
              };
          draw(stream, font, label, x, 751);
          float width = font.getStringWidth(label) / 1000 * 9;
          annotation(page, link.getValue(), x, 749, width, 11);
          x += width + 12;
        }
        float y = 735;
        for (String line : BODY.split("\n")) {
          if (line.contains("\t")) {
            var cells = line.split("\t");
            draw(stream, font, cells[0], 40, y);
            draw(stream, font, cells[1], 170, y);
          } else draw(stream, font, line, 40, y);
          if (line.startsWith("Beacon —")) {
            // The visible project title is linked; the repository URL is absent from the text
            // layer.
            annotation(page, "https://github.com/fake-river/beacon", 40, y - 2, 30, 11);
          }
          y -= 14;
        }
      }
      doc.save(out);
      return out.toByteArray();
    }
  }

  static void annotation(PDPage page, String url, float x, float y, float w, float h)
      throws IOException {
    var link = new PDAnnotationLink();
    link.setRectangle(new PDRectangle(x, y, w, h));
    var action = new PDActionURI();
    action.setURI(url);
    link.setAction(action);
    page.getAnnotations().add(link);
  }

  static void draw(PDPageContentStream stream, PDFont font, String text, float x, float y)
      throws IOException {
    stream.beginText();
    stream.setFont(font, 9);
    stream.newLineAtOffset(x, y);
    stream.showText(text);
    stream.endText();
  }

  static byte[] linkedDocx() throws Exception {
    try (var doc = new XWPFDocument();
        var out = new ByteArrayOutputStream()) {
      doc.createParagraph().createRun().setText("River Example");
      var contact = doc.createParagraph();
      for (var link : TARGETS.entrySet()) {
        contact.createHyperlinkRun(link.getValue()).setText(link.getKey());
        contact.createRun().setText(" | ");
      }
      for (String line :
          BODY.replace("CONTRACT WORK", "Contract & Freelance Work:")
              .replace("AWARDS AND ACHIEVEMENTS", "Achievements & Awards")
              .split("\n")) {
        if (line.contains("\t")) {
          var table = doc.createTable(1, 2);
          var cells = line.split("\t");
          table.getRow(0).getCell(0).setText(cells[0]);
          table.getRow(0).getCell(1).setText(cells[1]);
        } else if (line.startsWith("Beacon —")) {
          var p = doc.createParagraph();
          p.createHyperlinkRun("https://github.com/fake-river/beacon").setText("Beacon");
          p.createRun().setText(" — A sample dashboard");
        } else doc.createParagraph().createRun().setText(line);
      }
      doc.write(out);
      return out.toByteArray();
    }
  }

  static final String PLAIN =
      """
      Morgan Sample
      +91-0000000001 | morgan@example.test
      https://github.com/fake-morgan | https://morgan.example.test
      About:
      Fictional embedded engineer.
      Academic Background
      Demo University | MSc | Electronics | Jan 2023 - Mar 2025
      Grade: 8.7
      Coursework: Signals; Circuits
      Professional Experience
      Demo Devices | Firmware Engineer | Full-time | Jan 2025 - Oct 2026
      - Shipped a fictional board.
      Academic Projects
      Sensor Kit | A fictional sensor | Jul 2024 - Aug 2024
      Technologies: C, Python
      https://github.com/fake-morgan/sensor
      - Measured synthetic signals.
      Technical Skills
      C; Python; Git; Linux; FictionalHDL
      Honors
      - Fictional hardware prize
      Certificates
      Sample safety certificate | Demo issuer
      Research Publications
      Sample signals paper | Demo journal
      """;
}
