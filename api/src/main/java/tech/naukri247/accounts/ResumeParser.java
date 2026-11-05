package tech.naukri247.accounts;

import jakarta.annotation.PreDestroy;
import java.time.Duration;
import java.util.*;
import java.util.concurrent.*;
import java.util.concurrent.atomic.*;
import java.util.function.Function;
import org.springframework.stereotype.Service;

/** One in-process parse; timed-out work keeps admission until it actually exits. */
@Service
class ResumeParser {
  final Semaphore slot = new Semaphore(1);
  final ExecutorService executor =
      Executors.newSingleThreadExecutor(
          r -> {
            var t = new Thread(r, "naukri247-resume-parser");
            t.setDaemon(true);
            return t;
          });
  final Duration timeout;
  final Function<byte[], ResumeExtraction.Text> extract;
  final ResumeRules rules;

  @org.springframework.beans.factory.annotation.Autowired
  ResumeParser(ProfileCatalog catalog) {
    this(catalog, Duration.ofSeconds(5), ResumeExtraction::read);
  }

  ResumeParser(
      ProfileCatalog catalog, Duration timeout, Function<byte[], ResumeExtraction.Text> extract) {
    rules = new ResumeRules(catalog);
    this.timeout = timeout;
    this.extract = extract;
  }

  record Parsed(String type, Map<String, Object> draft) {}

  final class Lease implements AutoCloseable {
    final AtomicBoolean closed = new AtomicBoolean(),
        done = new AtomicBoolean(),
        released = new AtomicBoolean();
    boolean submitted;

    void release() {
      if (closed.get() && (!submitted || done.get()) && released.compareAndSet(false, true))
        slot.release();
    }

    public void close() {
      closed.set(true);
      release();
    }
  }

  Lease acquire() {
    if (!slot.tryAcquire()) throw new ApiError(503, "resume_busy", 2);
    return new Lease();
  }

  Parsed parse(Lease lease, byte[] bytes) {
    if (lease.closed.get() || lease.submitted)
      throw new IllegalStateException("Closed parser admission");
    byte[] owned = bytes.clone();
    lease.submitted = true;
    var task =
        new FutureTask<Parsed>(
            () -> {
              try {
                var text = extract.apply(owned);
                return new Parsed(text.type(), rules.parse(text.text()));
              } finally {
                Arrays.fill(owned, (byte) 0);
                lease.done.set(true);
                lease.release();
              }
            });
    executor.execute(task);
    try {
      return task.get(timeout.toMillis(), TimeUnit.MILLISECONDS);
    } catch (TimeoutException e) {
      task.cancel(true);
      throw new ApiError(422, "resume_timeout");
    } catch (InterruptedException e) {
      task.cancel(true);
      Thread.currentThread().interrupt();
      throw new ApiError(503, "resume_unavailable");
    } catch (ExecutionException e) {
      if (e.getCause() instanceof ApiError expected) throw expected;
      throw new ApiError(422, "resume_limit");
    }
  }

  @PreDestroy
  void shutdown() {
    executor.shutdownNow();
  }
}
