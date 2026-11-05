package tech.naukri247.accounts;

import java.io.*;
import java.nio.file.*;
import java.util.zip.*;
import org.apache.pdfbox.pdmodel.*;
import org.apache.pdfbox.pdmodel.encryption.*;
import org.apache.pdfbox.pdmodel.font.*;
import org.apache.poi.xwpf.usermodel.*;

/** Synthetic fixtures only; generated in Actions, never on the personal laptop. */
public final class ResumeFixtures {
  static byte[] pdf(String text, int pages, boolean locked) throws Exception {
    try (var doc = new PDDocument();
        var out = new ByteArrayOutputStream()) {
      String[] lines = text.split("\\n");
      int at = 0;
      for (int i = 0; i < pages; i++) {
        var page = new PDPage();
        doc.addPage(page);
        if (i == 0)
          try (var stream = new PDPageContentStream(doc, page)) {
            stream.beginText();
            stream.setFont(new PDType1Font(Standard14Fonts.FontName.HELVETICA), 10);
            stream.newLineAtOffset(40, 750);
            stream.setLeading(14);
            while (at < lines.length) {
              stream.showText(lines[at++].replace("résumé", "resume"));
              stream.newLine();
            }
            stream.endText();
          }
      }
      if (locked) {
        var policy =
            new StandardProtectionPolicy(
                "synthetic-owner", "synthetic-password", new AccessPermission());
        policy.setEncryptionKeyLength(128);
        doc.protect(policy);
      }
      doc.save(out);
      return out.toByteArray();
    }
  }

  static byte[] scannedPdf() throws Exception {
    try (var doc = new PDDocument();
        var out = new ByteArrayOutputStream()) {
      var page = new PDPage();
      doc.addPage(page);
      var image =
          org.apache.pdfbox.pdmodel.graphics.image.LosslessFactory.createFromImage(
              doc,
              new java.awt.image.BufferedImage(32, 32, java.awt.image.BufferedImage.TYPE_INT_RGB));
      try (var content = new PDPageContentStream(doc, page)) {
        content.drawImage(image, 40, 40);
      }
      doc.save(out);
      return out.toByteArray();
    }
  }

  static byte[] docx(String text) throws Exception {
    try (var doc = new XWPFDocument();
        var out = new ByteArrayOutputStream()) {
      for (String line : text.split("\\n")) doc.createParagraph().createRun().setText(line);
      doc.write(out);
      return out.toByteArray();
    }
  }

  static byte[] zip(String name, String text) throws Exception {
    try (var out = new ByteArrayOutputStream();
        var zip = new ZipOutputStream(out)) {
      zip.putNextEntry(new ZipEntry(name));
      zip.write(text.getBytes(java.nio.charset.StandardCharsets.UTF_8));
      zip.closeEntry();
      zip.finish();
      return out.toByteArray();
    }
  }

  public static void main(String[] args) throws Exception {
    var dir = Path.of(args[0]);
    Files.createDirectories(dir);
    Files.write(dir.resolve("synthetic.pdf"), pdf(ResumeRulesTest.SYNTHETIC, 1, false));
    Files.write(dir.resolve("synthetic.docx"), docx(ResumeRulesTest.SYNTHETIC));
    Files.write(dir.resolve("password.pdf"), pdf("Synthetic locked", 1, true));
    Files.write(dir.resolve("scanned.pdf"), scannedPdf());
    Files.write(dir.resolve("many-pages.pdf"), pdf("Synthetic", 21, false));
    Files.write(dir.resolve("huge.pdf"), new byte[2097153]);
    Files.write(
        dir.resolve("wrong.pdf"), "This is a synthetic plain text file, not a PDF".getBytes());
    Files.write(dir.resolve("broken.pdf"), "%PDF-1.7\ninvalid".getBytes());
    Files.write(dir.resolve("zip-bomb.docx"), zip("word/document.xml", "X".repeat(9000000)));
    Files.write(
        dir.resolve("partial.pdf"),
        pdf(ResumeRulesTest.SYNTHETIC.split("Achievements")[0], 1, false));
    Files.write(
        dir.resolve("unknown.pdf"), pdf("Synthetic Candidate\nUnstructured data", 1, false));
  }
}
