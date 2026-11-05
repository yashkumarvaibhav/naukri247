package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.io.*;
import java.util.zip.*;
import org.junit.jupiter.api.Test;

class ResumeExtractionTest {
  static void code(String expected, org.junit.jupiter.api.function.Executable action) {
    assertEquals(expected, assertThrows(ApiError.class, action).code);
  }

  @Test
  void generatedPdfAndDocxUseTextLayersAndContentSignatures() throws Exception {
    for (byte[] bytes :
        new byte[][] {
          ResumeFixtures.pdf(ResumeRulesTest.SYNTHETIC, 1, false),
          ResumeFixtures.docx(ResumeRulesTest.SYNTHETIC)
        }) {
      var result = ResumeExtraction.read(bytes);
      assertTrue(result.text().contains("Example Institute"));
      assertTrue(result.text().contains("ImaginaryTool"));
    }
    code("resume_wrong_type", () -> ResumeExtraction.read("pretend.pdf".getBytes()));
    code("resume_wrong_type", () -> ResumeExtraction.read(new byte[0]));
    code("resume_too_large", () -> ResumeExtraction.read(new byte[2097153]));
  }

  @Test
  void passwordsScansBrokenPdfsAndPageLimits() throws Exception {
    code("resume_password", () -> ResumeExtraction.read(ResumeFixtures.pdf("Synthetic", 1, true)));
    code("resume_scanned", () -> ResumeExtraction.read(ResumeFixtures.scannedPdf()));
    code("resume_invalid", () -> ResumeExtraction.read("%PDF-1.7\ninvalid".getBytes()));
    code("resume_limit", () -> ResumeExtraction.read(ResumeFixtures.pdf("Synthetic", 21, false)));
  }

  @Test
  void bombsAndTextLimits() throws Exception {
    code(
        "resume_limit",
        () -> ResumeExtraction.read(ResumeFixtures.zip("word/document.xml", "X".repeat(9000000))));
    code(
        "resume_limit",
        () -> ResumeExtraction.read(ResumeFixtures.docx("Synthetic ".repeat(15000))));
    var writer = new ResumeExtraction.BoundedWriter();
    writer.write("X".repeat(ResumeExtraction.TEXT_LIMIT));
    code("resume_limit", () -> writer.write("X"));
  }

  @Test
  void macrosEntitiesArbitraryZipAndManyEntriesAreRejected() throws Exception {
    code(
        "resume_wrong_type",
        () -> ResumeExtraction.read(ResumeFixtures.zip("word/vbaProject.bin", "synthetic")));
    code(
        "resume_wrong_type",
        () -> ResumeExtraction.read(ResumeFixtures.zip("[Content_Types].xml", "macroEnabled")));
    code(
        "resume_wrong_type",
        () ->
            ResumeExtraction.read(
                ResumeFixtures.zip(
                    "word/document.xml",
                    "<!DOCTYPE root [<!ENTITY x SYSTEM 'https://example.test/never'>]>")));
    code(
        "resume_wrong_type",
        () -> ResumeExtraction.read(ResumeFixtures.zip("anything", "not docx")));
    var out = new ByteArrayOutputStream();
    try (var zip = new ZipOutputStream(out)) {
      for (int i = 0; i < 129; i++) {
        zip.putNextEntry(new ZipEntry("part" + i));
        zip.write(1);
        zip.closeEntry();
      }
    }
    code("resume_limit", () -> ResumeExtraction.read(out.toByteArray()));
  }

  @Test
  void pdfDeflateBombIsStoppedBeforePdfboxAllocatesItsDefaultDecodedBuffer() throws Exception {
    try (var doc = new org.apache.pdfbox.pdmodel.PDDocument();
        var out = new ByteArrayOutputStream()) {
      var page = new org.apache.pdfbox.pdmodel.PDPage();
      doc.addPage(page);
      var stream = new org.apache.pdfbox.pdmodel.common.PDStream(doc);
      try (var content = stream.createOutputStream(org.apache.pdfbox.cos.COSName.FLATE_DECODE)) {
        content.write(" ".repeat(9000000).getBytes(java.nio.charset.StandardCharsets.US_ASCII));
      }
      page.setContents(stream);
      doc.save(out);
      assertTrue(out.size() < 100000);
      code("resume_limit", () -> ResumeExtraction.read(out.toByteArray()));
    }
  }

  @Test
  void xmlNodeDepthAndAttributeBudgetsApplyBeforePoiObjectConstruction() throws Exception {
    code(
        "resume_limit",
        () ->
            ResumeExtraction.read(
                ResumeFixtures.zip(
                    "word/document.xml", "<root>" + "<node/>".repeat(21000) + "</root>")));
    code(
        "resume_limit",
        () ->
            ResumeExtraction.read(
                ResumeFixtures.zip("word/document.xml", "<a>".repeat(41) + "</a>".repeat(41))));
    code(
        "resume_limit",
        () ->
            ResumeExtraction.read(
                ResumeFixtures.zip("word/document.xml", "<a x='" + "v".repeat(5000) + "'/>")));
  }

  @Test
  void inlineDocxPageBreaksAreCappedWithoutTrustingPageCountMetadata() throws Exception {
    try (var doc = new org.apache.poi.xwpf.usermodel.XWPFDocument();
        var out = new ByteArrayOutputStream()) {
      var run = doc.createParagraph().createRun();
      run.setText("Synthetic many-page document");
      for (int i = 0; i < 20; i++) run.addBreak(org.apache.poi.xwpf.usermodel.BreakType.PAGE);
      doc.write(out);
      code("resume_limit", () -> ResumeExtraction.read(out.toByteArray()));
    }
  }

}
