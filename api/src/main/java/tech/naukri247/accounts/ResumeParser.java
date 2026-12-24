package tech.naukri247.accounts;

import jakarta.annotation.PreDestroy;
import java.io.*;
import java.nio.file.Path;
import java.util.*;
import java.util.concurrent.*;
import java.util.function.Supplier;
import org.springframework.stereotype.Service;
import tools.jackson.databind.json.JsonMapper;

@Service
class ResumeParser {
  final Semaphore slot = new Semaphore(1);
  private final Supplier<List<String>> launch;
  private Process active;
  private boolean stopped;

  @org.springframework.beans.factory.annotation.Autowired
  ResumeParser(ProfileCatalog catalog) {
    this(ResumeParser::entryPoint);
  }

  ResumeParser(Supplier<List<String>> launch) {
    this.launch = launch;
  }

  static List<String> entryPoint() {
    String path = System.getProperty("java.class.path");
    if (Application.class.getResource("Application.class").getProtocol().equals("jar"))
      return List.of("-jar", path, "--resume-reader");
    return List.of("-cp", path, Application.class.getName(), "--resume-reader");
  }

  record Parsed(String type, Map<String, Object> draft) {}

  final class Lease implements AutoCloseable {
    private boolean closed, submitted;

    public synchronized void close() {
      if (!closed) slot.release();
      closed = true;
    }
  }

  Lease acquire() {
    if (!slot.tryAcquire()) throw new ApiError(503, "resume_busy", 2);
    return new Lease();
  }

  synchronized Process start() throws IOException {
    if (stopped) throw new ApiError(503, "resume_unavailable");
    var command =
        new ArrayList<>(
            List.of(
                Path.of(System.getProperty("java.home"), "bin", "java").toString(),
                "-Xmx96m",
                "-XX:MaxMetaspaceSize=64m",
                "-XX:MaxDirectMemorySize=16m",
                "-XX:ReservedCodeCacheSize=24m",
                "-XX:+UseSerialGC",
                "-XX:ActiveProcessorCount=1",
                "-XX:TieredStopAtLevel=1",
                "-XX:-UsePerfData",
                "-XX:-CreateCoredumpOnCrash",
                "-XX:ErrorFile=/dev/null",
                "-Djava.awt.headless=true",
                "-Duser.home=/dev/null",
                "-Djava.io.tmpdir=/"));
    command.addAll(launch.get());
    var builder = new ProcessBuilder(command).redirectError(ProcessBuilder.Redirect.DISCARD);
    builder.environment().clear();
    return active = builder.start();
  }

  private static Parsed exchange(Process child, byte[] bytes) throws IOException {
    try (var out = new DataOutputStream(child.getOutputStream())) {
      out.writeInt(bytes.length);
      out.write(bytes);
    }
    try (var in = new DataInputStream(child.getInputStream())) {
      int length = in.readInt();
      if (length < 1 || length > ResumeReader.MAX_REPLY) throw new IOException();
      byte[] data = new byte[length];
      try {
        in.readFully(data);
        var reply = JsonMapper.builder().build().readValue(data, ResumeReader.Reply.class);
        if (reply.error() != null) throw new ApiError(reply.status(), reply.error());
        return new Parsed(
            reply.type(),
            Map.of(
                "profile",
                reply.profile(),
                "sections",
                reply.sections(),
                "message",
                reply.message()));
      } finally {
        Arrays.fill(data, (byte) 0);
      }
    }
  }

  Parsed parse(Lease lease, byte[] bytes) {
    synchronized (lease) {
      if (lease.closed || lease.submitted)
        throw new IllegalStateException("Closed parser admission");
      lease.submitted = true;
      if (bytes.length > Resumes.LIMIT) throw new ApiError(413, "resume_too_large");
      long deadline = System.nanoTime() + TimeUnit.SECONDS.toNanos(5);
      try {
        var child = start();
        Thread io = null;
        try {
          var result = new FutureTask<>(() -> exchange(child, bytes));
          io = Thread.startVirtualThread(result);
          return result.get(deadline - System.nanoTime(), TimeUnit.NANOSECONDS);
        } finally {
          reap(child, io);
        }
      } catch (TimeoutException e) {
        throw new ApiError(422, "resume_timeout");
      } catch (InterruptedException e) {
        Thread.currentThread().interrupt();
        throw new ApiError(503, "resume_unavailable");
      } catch (IOException e) {
        throw new ApiError(503, "resume_unavailable");
      } catch (ExecutionException e) {
        if (e.getCause() instanceof ApiError expected) throw expected;
        throw new ApiError(422, "resume_limit");
      }
    }
  }

  // Kill before joining: either pipe may be blocked. Keep admission until both are gone.
  private synchronized void reap(Process child, Thread io) {
    child.destroyForcibly();
    boolean interrupted = false;
    for (; ; ) {
      try {
        child.waitFor();
        if (io != null) io.join();
        break;
      } catch (InterruptedException e) {
        interrupted = true;
      }
    }
    active = null;
    if (interrupted) Thread.currentThread().interrupt();
  }

  @PreDestroy
  synchronized void shutdown() {
    stopped = true;
    if (active != null) reap(active, null);
  }
}
