package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.time.Duration;
import java.util.concurrent.*;
import org.junit.jupiter.api.Test;

class ResumeParserTest {
  static void spin() {
    for (;;) Thread.onSpinWait();
  }

  @Test
  void fiveEndlessReadsCannotBlockTheNextUpload() throws Exception {
    var parser = new ResumeParser(new ProfileCatalog(), Duration.ofSeconds(5), bytes -> {
      if (bytes.length == 1) spin();
      return ResumeExtraction.read(bytes);
    });
    try {
      for (int i = 0; i < 5; i++) {
        try (var lease = parser.acquire()) {
          assertEquals("resume_timeout",
              assertThrows(ApiError.class, () -> parser.parse(lease, new byte[1])).code);
        }
        assertEquals(1, parser.slot.availablePermits());
      }
      assertTimeout(Duration.ofSeconds(10), () -> {
        try (var lease = parser.acquire()) {
          assertEquals(ResumeExtraction.DOCX,
              parser.parse(lease, ResumeFixtures.docx(ResumeRulesTest.SYNTHETIC)).type());
        }
      });
    } finally {
      parser.shutdown();
    }
  }

  @Test
  void admissionBeforeAllocationAndExceptionsReleaseExactlyOnce() {
    var parser =
        new ResumeParser(
            new ProfileCatalog(),
            Duration.ofSeconds(1),
            bytes -> {
              throw new ApiError(422, "resume_invalid");
            });
    try {
      try (var lease = parser.acquire()) {
        assertEquals("resume_busy", assertThrows(ApiError.class, parser::acquire).code);
        assertEquals(
            "resume_invalid",
            assertThrows(ApiError.class, () -> parser.parse(lease, new byte[1])).code);
      }
      assertEquals(1, parser.slot.availablePermits());
      var lease = parser.acquire();
      lease.close();
      lease.close();
      assertEquals(1, parser.slot.availablePermits());
    } finally {
      parser.shutdown();
    }
  }

  @Test
  void realParserReturnsDraftWithoutPersistence() throws Exception {
    var parser = new ResumeParser(new ProfileCatalog());
    try (var lease = parser.acquire()) {
      var result = parser.parse(lease, ResumeFixtures.docx(ResumeRulesTest.SYNTHETIC));
      assertTrue(result.draft().containsKey("profile"));
      assertEquals(ResumeExtraction.DOCX, result.type());
    } finally {
      parser.shutdown();
    }
  }
}
