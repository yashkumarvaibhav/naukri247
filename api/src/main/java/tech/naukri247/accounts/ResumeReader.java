package tech.naukri247.accounts;

import java.io.*;
import java.util.*;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.json.JsonMapper;

/** One request per JVM. Only the framed response may reach the parent pipe. */
final class ResumeReader {
  static final int MAX_REPLY = 4 * 1024 * 1024;

  record Reply(
      int status,
      String error,
      String type,
      JsonNode profile,
      Map<String, String> sections,
      String message) {}

  @SuppressWarnings("unchecked")
  static Reply read(byte[] bytes) {
    try {
      var text = ResumeExtraction.read(bytes);
      var draft = new ResumeRules(new ProfileCatalog()).parse(text.text());
      return new Reply(
          200,
          null,
          text.type(),
          (JsonNode) draft.get("profile"),
          (Map<String, String>) draft.get("sections"),
          (String) draft.get("message"));
    } catch (ApiError e) {
      return new Reply(e.status, e.code, null, null, null, null);
    }
  }

  static void run() {
    var out = new DataOutputStream(System.out);
    System.setOut(new PrintStream(OutputStream.nullOutputStream()));
    System.setErr(System.out);
    // If the API dies outside normal Spring shutdown, stop even during a CPU loop.
    ProcessHandle.current()
        .parent()
        .orElseThrow()
        .onExit()
        .thenRun(() -> Runtime.getRuntime().halt(1));
    try (var in = new DataInputStream(System.in)) {
      int size = in.readInt();
      if (size < 0 || size > Resumes.LIMIT) return;
      byte[] bytes = new byte[size];
      Reply result;
      try {
        in.readFully(bytes);
        result = read(bytes);
      } finally {
        Arrays.fill(bytes, (byte) 0);
      }
      byte[] reply = JsonMapper.builder().build().writeValueAsBytes(result);
      try {
        if (reply.length > MAX_REPLY) return;
        out.writeInt(reply.length);
        out.write(reply);
        out.flush();
      } finally {
        Arrays.fill(reply, (byte) 0);
      }
    } catch (IOException | RuntimeException ignored) {
      // A missing or incomplete response maps to resume_limit. Never print parser diagnostics.
    }
  }
}
