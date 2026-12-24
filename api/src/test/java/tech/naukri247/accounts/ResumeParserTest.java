package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.io.IOException;
import java.time.Duration;
import java.util.List;
import java.util.concurrent.*;
import java.util.concurrent.atomic.AtomicInteger;
import org.junit.jupiter.api.Test;

class ResumeParserTest {
  public static class Loop {
    public static void main(String[] args) {
      if (!System.getenv().isEmpty()) throw new AssertionError();
      for (; ; ) Thread.onSpinWait();
    }
  }

  static class LoopParser extends ResumeParser {
    final BlockingQueue<Process> children = new LinkedBlockingQueue<>();

    LoopParser(AtomicInteger loops) {
      super(
          () ->
              loops.getAndDecrement() > 0
                  ? List.of("-cp", System.getProperty("java.class.path"), Loop.class.getName())
                  : entryPoint());
    }

    @Override
    synchronized Process start() throws IOException {
      var child = super.start();
      children.add(child);
      return child;
    }
  }

  @Test
  void fiveEndlessReadsCannotBlockTheNextUpload() throws Exception {
    var parser = new LoopParser(new AtomicInteger(5));
    try {
      for (int i = 0; i < 5; i++) {
        try (var lease = parser.acquire()) {
          assertEquals(
              "resume_timeout",
              assertThrows(ApiError.class, () -> parser.parse(lease, "%PDF-broken".getBytes()))
                  .code);
        }
        assertFalse(parser.children.remove().isAlive());
        assertEquals(1, parser.slot.availablePermits());
      }
      assertTimeout(
          Duration.ofSeconds(10),
          () -> {
            try (var lease = parser.acquire()) {
              assertEquals(
                  ResumeExtraction.DOCX,
                  parser.parse(lease, ResumeFixtures.docx(ResumeRulesTest.SYNTHETIC)).type());
            }
          });
    } finally {
      parser.shutdown();
    }
  }

  @Test
  void cancellationAndShutdownReapEvenWithBlockedInput() throws Exception {
    for (boolean shutdown : List.of(false, true)) {
      var parser = new LoopParser(new AtomicInteger(1));
      var request =
          new FutureTask<>(
              () -> {
                try (var lease = parser.acquire()) {
                  return assertThrows(
                      ApiError.class, () -> parser.parse(lease, new byte[Resumes.LIMIT]));
                }
              });
      var thread = Thread.startVirtualThread(request);
      try {
        Process child = parser.children.poll(2, TimeUnit.SECONDS);
        assertNotNull(child);
        if (shutdown) parser.shutdown();
        else thread.interrupt();
        var error = request.get(2, TimeUnit.SECONDS);
        if (!shutdown) assertEquals("resume_unavailable", error.code);
        assertFalse(child.isAlive());
        assertEquals(1, parser.slot.availablePermits());
      } finally {
        parser.shutdown();
      }
    }
  }

  @Test
  void admissionBeforeAllocationAndExceptionsReleaseExactlyOnce() {
    var parser = new ResumeParser(new ProfileCatalog());
    try {
      try (var lease = parser.acquire()) {
        assertEquals("resume_busy", assertThrows(ApiError.class, parser::acquire).code);
        assertEquals(
            "resume_invalid",
            assertThrows(ApiError.class, () -> parser.parse(lease, "%PDF-broken".getBytes())).code);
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
