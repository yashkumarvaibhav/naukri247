package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.time.Duration;
import java.util.concurrent.*;
import org.junit.jupiter.api.Test;

class ResumeParserTest {
  @Test
  void timeoutDoesNotReleaseUncooperativeWorkOrCreateMoreThreads() throws Exception {
    var started = new CountDownLatch(1);
    var finish = new CountDownLatch(1);
    var parser =
        new ResumeParser(
            new ProfileCatalog(),
            Duration.ofMillis(100),
            bytes -> {
              started.countDown();
              while (finish.getCount() > 0) {
                try {
                  finish.await();
                } catch (InterruptedException ignored) {
                }
              }
              return new ResumeExtraction.Text("application/pdf", "Synthetic");
            });
    try {
      try (var lease = parser.acquire()) {
        assertEquals(
            "resume_timeout",
            assertThrows(ApiError.class, () -> parser.parse(lease, new byte[10])).code);
      }
      assertEquals(0, started.getCount());
      for (int i = 0; i < 20; i++)
        assertEquals("resume_busy", assertThrows(ApiError.class, parser::acquire).code);
      finish.countDown();
      long deadline = System.nanoTime() + TimeUnit.SECONDS.toNanos(2);
      while (parser.slot.availablePermits() == 0 && System.nanoTime() < deadline)
        Thread.onSpinWait();
      assertEquals(1, parser.slot.availablePermits());
      try (var lease = parser.acquire()) {
        assertEquals("application/pdf", parser.parse(lease, new byte[10]).type());
      }
    } finally {
      finish.countDown();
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
