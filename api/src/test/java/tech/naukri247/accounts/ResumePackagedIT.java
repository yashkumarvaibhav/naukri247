package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.io.IOException;
import java.nio.file.*;
import java.util.*;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.atomic.AtomicLong;
import org.junit.jupiter.api.Test;

/** Runs after Spring Boot repackage, using the same stdin/stdout protocol as the service. */
class ResumePackagedIT {
  static class Packaged extends ResumeParser {
    final AtomicLong peak = new AtomicLong();
    Thread sampler;

    Packaged() {
      super(() -> List.of("-jar", System.getProperty("resume.jar"), "--resume-reader"));
    }

    @Override
    synchronized Process start() throws IOException {
      var process = super.start();
      var status = Path.of("/proc", Long.toString(process.pid()), "status");
      sampler =
          Thread.startVirtualThread(
              () -> {
                while (process.isAlive()) {
                  try {
                    for (String line : Files.readAllLines(status)) {
                      if (line.startsWith("VmHWM:"))
                        peak.accumulateAndGet(Long.parseLong(line.split("\\s+")[1]), Math::max);
                    }
                    Thread.sleep(5);
                  } catch (IOException | InterruptedException gone) {
                    return;
                  }
                }
              });
      return process;
    }
  }

  @Test
  void identicalDraftsWithinStartupBudget() throws Exception {
    var files = new ArrayList<byte[]>();
    files.add(ResumeAccuracyFixtures.linkedPdf());
    files.add(ResumeAccuracyFixtures.linkedDocx());
    for (var text : List.of(ResumeAccuracyFixtures.PLAIN, ResumeRulesTest.SYNTHETIC)) {
      files.add(ResumeFixtures.pdf(text, 1, false));
      files.add(ResumeFixtures.docx(text));
    }
    var rules = new ResumeRules(new ProfileCatalog());
    var parser = new Packaged();
    for (byte[] file : files) {
      long start = System.nanoTime();
      var text = ResumeExtraction.read(file);
      var expected = rules.parse(text.text());
      long baseline = System.nanoTime() - start;
      try (var lease = parser.acquire()) {
        parser.peak.set(0);
        start = System.nanoTime();
        var actual = parser.parse(lease, file);
        long elapsed = System.nanoTime() - start;
        parser.sampler.join();
        System.out.printf(
            "resume-worker baseline_ms=%d packaged_ms=%d extra_ms=%d peak_kib=%d%n",
            baseline / 1000000,
            elapsed / 1000000,
            (elapsed - baseline) / 1000000,
            parser.peak.get());
        assertTrue(parser.peak.get() > 0);
        assertEquals(text.type(), actual.type());
        assertTrue(expected.equals(actual.draft()), "Full draft differs");
        assertTrue(elapsed - baseline <= TimeUnit.MILLISECONDS.toNanos(1500));
      }
    }
  }

  @Test
  void documentErrorsSurviveTransport() throws Exception {
    var parser = new Packaged();
    for (var item :
        Map.of(
                "resume_invalid", "%PDF-invalid".getBytes(),
                "resume_password", ResumeFixtures.pdf("Synthetic", 1, true),
                "resume_scanned", ResumeFixtures.scannedPdf(),
                "resume_limit", ResumeFixtures.pdf("Synthetic", 21, false),
                "resume_wrong_type", new byte[0])
            .entrySet()) {
      try (var lease = parser.acquire()) {
        var error = assertThrows(ApiError.class, () -> parser.parse(lease, item.getValue()));
        assertEquals(item.getKey(), error.code);
        assertEquals(item.getKey().equals("resume_wrong_type") ? 415 : 422, error.status);
        parser.sampler.join();
      }
    }
  }
}
