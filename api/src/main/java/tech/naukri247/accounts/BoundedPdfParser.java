package tech.naukri247.accounts;

import java.io.*;
import java.util.*;
import org.apache.pdfbox.cos.*;
import org.apache.pdfbox.filter.*;
import org.apache.pdfbox.io.*;
import org.apache.pdfbox.pdfparser.PDFParser;

/**
 * PDFBox's default read-side filter buffers are unbounded; scratch limits alone do not cap them.
 */
final class BoundedPdfParser extends PDFParser {
  final ScratchFile cache;
  long decodedBytes;
  int objects;
  boolean exceeded;

  ApiError limit() {
    exceeded = true;
    return new ApiError(422, "resume_limit");
  }

  void check() {
    if (exceeded) throw limit();
  }

  BoundedPdfParser(RandomAccessRead source, ScratchFile cache) throws IOException {
    super(source, "", null, null, () -> cache);
    this.cache = cache;
  }

  @Override
  protected COSStream parseCOSStream(COSDictionary dictionary) throws IOException {
    if (++objects > 512) throw limit();
    return new BoundedStream(super.parseCOSStream(dictionary));
  }

  final class BoundedStream extends COSStream {
    final COSStream original;
    COSStream decoded;

    BoundedStream(COSStream original) {
      super(cache);
      this.original = original;
      original.forEach(this::setItem);
      removeItem(COSName.FILTER);
      removeItem(COSName.DECODE_PARMS);
    }

    @Override
    public InputStream createRawInputStream() throws IOException {
      return createInputStream();
    }

    @Override
    public synchronized RandomAccessRead createView() throws IOException {
      try (var ignored = createInputStream()) {}
      return decoded.createView();
    }

    @Override
    public synchronized COSInputStream createInputStream() throws IOException {
      return createInputStream(DecodeOptions.DEFAULT);
    }

    @Override
    public synchronized COSInputStream createInputStream(DecodeOptions options) throws IOException {
      if (decoded == null) {
        var names = new ArrayList<COSName>();
        var filters = original.getDictionaryObject(COSName.FILTER);
        if (filters instanceof COSName name) names.add(name);
        else if (filters instanceof COSArray list) {
          for (var value : list) {
            if (!(value instanceof COSName name)) throw limit();
            names.add(name);
          }
        } else if (filters != null) throw limit();
        if (names.size() > 4) throw limit();
        var parms = original.getDictionaryObject(COSName.DECODE_PARMS);
        if (parms instanceof COSDictionary d) params(d);
        else if (parms instanceof COSArray array) {
          for (var item : array)
            if (item instanceof COSDictionary d) params(d);
            else if (!(item instanceof COSNull)) throw limit();
        } else if (parms != null && !(parms instanceof COSNull)) throw limit();
        byte[] data;
        try (var in = original.createRawInputStream()) {
          data = in.readNBytes(ResumeExtraction.ENTRY_LIMIT + 1);
        }
        if (data.length > ResumeExtraction.ENTRY_LIMIT) throw limit();
        for (int i = 0; i < names.size(); i++) {
          String name = names.get(i).getName();
          // Image codecs are never needed for text extraction. They are not invoked even if a
          // malicious file references an image stream as a font/content stream.
          if (!Set.of(
                  "FlateDecode",
                  "Fl",
                  "LZWDecode",
                  "LZW",
                  "ASCII85Decode",
                  "A85",
                  "ASCIIHexDecode",
                  "AHx",
                  "RunLengthDecode",
                  "RL")
              .contains(name)) throw limit();
          var out = new BoundedOutput();
          FilterFactory.INSTANCE
              .getFilter(names.get(i))
              .decode(new ByteArrayInputStream(data), out, original, i, options);
          data = out.toByteArray();
        }
        setInt(COSName.LENGTH, data.length);
        decoded = new COSStream(cache);
        try (var out = decoded.createRawOutputStream()) {
          out.write(data);
        }
        Arrays.fill(data, (byte) 0);
      }
      return decoded.createInputStream();
    }

    @Override
    public void close() throws IOException {
      if (decoded != null) decoded.close();
      original.close();
      super.close();
    }
  }

  void params(COSDictionary params) {
    for (var key : params.keySet()) {
      if (!Set.of("Predictor", "Colors", "Columns", "BitsPerComponent", "EarlyChange")
          .contains(key.getName())) throw limit();
      var value = params.getDictionaryObject(key);
      if (!(value instanceof COSNumber n) || n.longValue() < 0 || n.longValue() > 4096)
        throw limit();
    }
    if (params.getInt(COSName.COLORS, 1) > 4 || params.getInt(COSName.BITS_PER_COMPONENT, 8) > 16)
      throw limit();
  }

  final class BoundedOutput extends ByteArrayOutputStream {
    void admit(int count) {
      if (Thread.currentThread().isInterrupted()
          || size() + count > ResumeExtraction.ENTRY_LIMIT
          || (decodedBytes += count) > ResumeExtraction.EXPANDED_LIMIT) throw limit();
    }

    @Override
    public synchronized void write(int b) {
      admit(1);
      super.write(b);
    }

    @Override
    public synchronized void write(byte[] bytes, int offset, int length) {
      admit(length);
      super.write(bytes, offset, length);
    }
  }
}
