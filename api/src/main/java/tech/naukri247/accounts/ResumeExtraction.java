package tech.naukri247.accounts;

import java.io.*;
import java.nio.charset.StandardCharsets;
import java.util.*;
import java.util.zip.*;
import org.apache.pdfbox.io.*;
import org.apache.pdfbox.pdmodel.encryption.InvalidPasswordException;
import org.apache.pdfbox.text.PDFTextStripper;
import org.apache.poi.openxml4j.util.ZipSecureFile;
import org.apache.poi.xwpf.usermodel.*;

/** No rendering, external fetches, OCR, filenames or temporary files. */
final class ResumeExtraction {
  static final int TEXT_LIMIT = 131072, PAGES = 20, ENTRY_LIMIT = 2097152, EXPANDED_LIMIT = 8388608;
  static final String DOCX =
      "application/vnd.openxmlformats-officedocument.wordprocessingml.document";

  static {
    ZipSecureFile.setMinInflateRatio(.01);
    ZipSecureFile.setMaxEntrySize(ENTRY_LIMIT);
    ZipSecureFile.setMaxTextSize(TEXT_LIMIT);
    ZipSecureFile.setMaxFileCount(128);
    org.apache.poi.util.IOUtils.setByteArrayMaxOverride(EXPANDED_LIMIT);
    System.setProperty("jdk.xml.entityExpansionLimit", "1000");
    System.setProperty("jdk.xml.totalEntitySizeLimit", "65536");
  }

  record Text(String type, String text) {}

  static Text read(byte[] bytes) {
    if (bytes.length > 2097152) throw new ApiError(413, "resume_too_large");
    if (bytes.length >= 5 && new String(bytes, 0, 5, StandardCharsets.US_ASCII).equals("%PDF-"))
      return new Text("application/pdf", pdf(bytes));
    if (bytes.length >= 4 && bytes[0] == 'P' && bytes[1] == 'K' && bytes[2] == 3 && bytes[3] == 4)
      return new Text(DOCX, docx(bytes));
    throw new ApiError(415, "resume_wrong_type");
  }

  static String pdf(byte[] bytes) {
    BoundedPdfParser parser = null;
    try (var source = new CheckedRead(bytes);
        var cache = new ScratchFile(MemoryUsageSetting.setupMainMemoryOnly(EXPANDED_LIMIT))) {
      parser = new BoundedPdfParser(source, cache);
      try (var doc = parser.parse()) {
        parser.check();
        if (doc.isEncrypted()) throw new ApiError(422, "resume_password");
        if (doc.getNumberOfPages() > PAGES) throw new ApiError(422, "resume_limit");
        var stripper = new LinkedPdfText();
        stripper.setSortByPosition(true);
        stripper.setEndPage(PAGES);
        var writer = new BoundedWriter();
        stripper.writeText(doc, writer);
        parser.check();
        if (writer.text.toString().isBlank()) throw new ApiError(422, "resume_scanned");
        return writer.text.toString();
      }
    } catch (InvalidPasswordException e) {
      throw new ApiError(422, "resume_password");
    } catch (ApiError e) {
      throw e;
    } catch (Exception e) {
      if (parser != null) parser.check();
      throw new ApiError(422, "resume_invalid");
    }
  }

  static String docx(byte[] bytes) {
    preflight(bytes);
    try (var doc = new XWPFDocument(new ByteArrayInputStream(bytes))) {
      var writer = new BoundedWriter();
      int pages = 1, paras = 0;
      if (doc.getProperties().getExtendedProperties().getUnderlyingProperties().getPages() > PAGES)
        throw new ApiError(422, "resume_limit");
      for (var body : doc.getBodyElements()) {
        if (body instanceof XWPFParagraph p) {
          paragraph(p, writer);
          writer.write("\n");
          if (p.isPageBreak()) pages++;
          paras++;
        } else if (body instanceof XWPFTable table) {
          for (var row : table.getRows()) {
            for (var cell : row.getTableCells()) {
              for (var p : cell.getParagraphs()) {
                paragraph(p, writer);
                writer.write("\t");
                paras++;
              }
            }
            writer.write("\n");
          }
        }
        if (pages > PAGES || paras > 2000) throw new ApiError(422, "resume_limit");
      }
      if (writer.text.toString().isBlank()) throw new ApiError(422, "resume_invalid");
      return writer.text.toString();
    } catch (ApiError e) {
      throw e;
    } catch (Exception e) {
      throw new ApiError(422, "resume_invalid");
    }
  }

  // Targets are emitted beside their source line, so a project link stays in its block.
  // The same writer budget covers visible text and hidden targets. Never dereference a target.
  static void target(Writer writer, String label, String target) throws IOException {
    if (target == null || target.length() > 2048 || target.matches("(?s).*\\s.*")) return;
    if (!target.matches("(?i)^(https?://|mailto:|tel:).+")) return;
    writer.write("\n" + label.replaceAll("[\\r\\n\\t<>]", " ") + " <" + target + ">\n");
  }

  static void paragraph(XWPFParagraph p, Writer writer) throws IOException {
    writer.write(p.getText());
    for (var run : p.getIRuns())
      if (run instanceof XWPFHyperlinkRun link) {
        var hyperlink = link.getHyperlink(p.getDocument());
        if (hyperlink != null) target(writer, link.text(), hyperlink.getURL());
      }
  }

  static final class LinkedPdfText extends PDFTextStripper {
    final Map<org.apache.pdfbox.pdmodel.interactive.annotation.PDAnnotationLink, StringBuilder>
        anchors = new LinkedHashMap<>();
    int annotations, linkWork;
    float lastEnd = Float.NaN, lastY = Float.NaN;

    @Override
    protected void startPage(org.apache.pdfbox.pdmodel.PDPage page) throws IOException {
      anchors.clear();
      for (var a : page.getAnnotations()) {
        if (++annotations > 512) throw new ApiError(422, "resume_limit");
        if (a instanceof org.apache.pdfbox.pdmodel.interactive.annotation.PDAnnotationLink link
            && link.getAction() instanceof org.apache.pdfbox.pdmodel.interactive.action.PDActionURI)
          anchors.put(link, new StringBuilder());
      }
      super.startPage(page);
    }

    @Override
    protected void writeString(String text, List<org.apache.pdfbox.text.TextPosition> positions)
        throws IOException {
      // PDFBox writes one word at a time; retain geometric gaps across those calls.
      if (!positions.isEmpty()) {
        var first = positions.getFirst();
        if (Math.abs(first.getYDirAdj() - lastY) < 2 && first.getXDirAdj() - lastEnd > 24)
          output.write("\t");
        var last = positions.getLast();
        lastEnd = last.getXDirAdj() + last.getWidthDirAdj();
        lastY = last.getYDirAdj();
      }
      super.writeString(text, positions);
      for (var entry : anchors.entrySet()) {
        var r = entry.getKey().getRectangle();
        if (r == null) continue;
        var matched = new StringBuilder();
        for (var t : positions) {
          if (Thread.currentThread().isInterrupted() || ++linkWork > 2000000)
            throw new ApiError(422, "resume_limit");
          // Text matrices use the page's native coordinates, as do annotation rectangles.
          float x = t.getTextMatrix().getTranslateX(), y = t.getTextMatrix().getTranslateY();
          if (x >= r.getLowerLeftX() - 1
              && x <= r.getUpperRightX() + 1
              && y >= r.getLowerLeftY() - 2
              && y <= r.getUpperRightY() + 2) matched.append(t.getUnicode());
        }
        if (!matched.isEmpty() && entry.getValue().length() < 160) {
          if (!entry.getValue().isEmpty()) entry.getValue().append(' ');
          entry.getValue().append(matched);
        }
      }
    }

    void flushTargets() throws IOException {
      lastEnd = lastY = Float.NaN;
      for (var entry : anchors.entrySet())
        if (!entry.getValue().isEmpty()) {
          var uri =
              (org.apache.pdfbox.pdmodel.interactive.action.PDActionURI) entry.getKey().getAction();
          target(output, entry.getValue().toString(), uri.getURI());
          entry.getValue().setLength(0);
        }
    }

    @Override
    protected void writeLineSeparator() throws IOException {
      super.writeLineSeparator();
      flushTargets();
    }

    @Override
    protected void writeParagraphEnd() throws IOException {
      flushTargets();
      super.writeParagraphEnd();
    }

    @Override
    protected void writePageEnd() throws IOException {
      flushTargets();
      super.writePageEnd();
    }
  }

  static void preflight(byte[] bytes) {
    int[] xmlNodes = {0, 0};
    int count = 0, total = 0;
    boolean main = false, content = false;
    Set<String> names = new HashSet<>();
    try (var zip = new ZipInputStream(new ByteArrayInputStream(bytes))) {
      ZipEntry entry;
      while ((entry = zip.getNextEntry()) != null) {
        if (++count > 128) throw new ApiError(422, "resume_limit");
        String name = entry.getName();
        if (!names.add(name) || name.contains("..") || name.startsWith("/") || name.contains("\\"))
          throw new ApiError(415, "resume_wrong_type");
        if (name.toLowerCase(Locale.ROOT).contains("vba") || name.startsWith("word/embeddings/"))
          throw new ApiError(415, "resume_wrong_type");
        byte[] data = zip.readNBytes(ENTRY_LIMIT + 1);
        total += data.length;
        if (data.length > ENTRY_LIMIT || total > EXPANDED_LIMIT)
          throw new ApiError(422, "resume_limit");
        long compressed = entry.getCompressedSize();
        if (data.length > 100000 && compressed > 0 && data.length > compressed * 100)
          throw new ApiError(422, "resume_limit");
        if (name.endsWith(".xml") || name.endsWith(".rels")) {
          // UTF-16 and entities are unnecessary for our supported DOCX subset. Reject before POI.
          if (data.length >= 2
              && ((data[0] == (byte) 0xff && data[1] == (byte) 0xfe)
                  || (data[0] == (byte) 0xfe && data[1] == (byte) 0xff)))
            throw new ApiError(415, "resume_wrong_type");
          String xml = new String(data, StandardCharsets.UTF_8);
          if (xml.indexOf('\0') >= 0 || xml.contains("<!DOCTYPE") || xml.contains("<!ENTITY"))
            throw new ApiError(415, "resume_wrong_type");
          if (xml.contains("macroEnabled")
              || xml.contains("vbaProject")
              || xml.contains("altChunk")) throw new ApiError(415, "resume_wrong_type");
          xmlBudget(data, xmlNodes);
          if (name.equals("[Content_Types].xml"))
            content =
                xml.contains(
                    "application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml");
          if (name.equals("word/document.xml")) main = true;
        }
      }
    } catch (ApiError e) {
      throw e;
    } catch (Exception e) {
      throw new ApiError(415, "resume_wrong_type");
    }
    if (!main || !content) throw new ApiError(415, "resume_wrong_type");
  }

  static void xmlBudget(byte[] bytes, int[] nodes) throws Exception {
    var factory = javax.xml.parsers.SAXParserFactory.newDefaultInstance();
    factory.setNamespaceAware(true);
    factory.setFeature(javax.xml.XMLConstants.FEATURE_SECURE_PROCESSING, true);
    factory.setFeature("http://apache.org/xml/features/disallow-doctype-decl", true);
    factory.setFeature("http://xml.org/sax/features/external-general-entities", false);
    factory.setFeature("http://xml.org/sax/features/external-parameter-entities", false);
    var parser = factory.newSAXParser();
    parser.setProperty(javax.xml.XMLConstants.ACCESS_EXTERNAL_DTD, "");
    parser.setProperty(javax.xml.XMLConstants.ACCESS_EXTERNAL_SCHEMA, "");
    parser.parse(
        new ByteArrayInputStream(bytes),
        new org.xml.sax.helpers.DefaultHandler() {
          int depth, characters;

          @Override
          public void startElement(
              String uri, String local, String name, org.xml.sax.Attributes attributes) {
            if (Thread.currentThread().isInterrupted()
                || ++nodes[0] > 20000
                || ++depth > 40
                || attributes.getLength() > 64) throw new ApiError(422, "resume_limit");
            boolean word =
                uri.endsWith("/wordprocessingml/2006/main")
                    || uri.equals("http://purl.oclc.org/ooxml/wordprocessingml/main");
            if (word
                && (local.equals("lastRenderedPageBreak")
                    || local.equals("br") && "page".equals(attributes.getValue(uri, "type")))) {
              if (++nodes[1] >= PAGES) throw new ApiError(422, "resume_limit");
            }
            for (int i = 0; i < attributes.getLength(); i++)
              if (attributes.getValue(i).length() > 4096) throw new ApiError(422, "resume_limit");
          }

          @Override
          public void endElement(String uri, String local, String name) {
            depth--;
          }

          @Override
          public void characters(char[] chars, int start, int length) {
            characters += length;
            if (Thread.currentThread().isInterrupted() || characters > TEXT_LIMIT)
              throw new ApiError(422, "resume_limit");
          }
        });
  }

  static final class CheckedRead extends RandomAccessReadBuffer {
    long work;
    int calls;

    CheckedRead(byte[] bytes) {
      super(bytes);
    }

    void check(int length) throws IOException {
      work += Math.max(1, length);
      if (Thread.currentThread().isInterrupted() || ++calls > 1000000 || work > 67108864)
        throw new IOException("Resume read budget exhausted");
    }

    @Override
    public int read() throws IOException {
      check(1);
      return super.read();
    }

    @Override
    public int read(byte[] b, int offset, int length) throws IOException {
      check(length);
      return super.read(b, offset, length);
    }

    @Override
    public void seek(long position) throws IOException {
      check(1);
      super.seek(position);
    }
  }

  static final class BoundedWriter extends Writer {
    final StringBuilder text = new StringBuilder();

    public void write(char[] chars, int offset, int length) {
      if (Thread.currentThread().isInterrupted() || text.length() + length > TEXT_LIMIT)
        throw new ApiError(422, "resume_limit");
      text.append(chars, offset, length);
    }

    public void flush() {}

    public void close() {}
  }
}
