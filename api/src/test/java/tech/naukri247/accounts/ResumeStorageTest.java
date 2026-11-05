package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import com.sun.net.httpserver.HttpServer;
import java.net.*;
import java.util.*;
import java.util.concurrent.ConcurrentHashMap;
import org.junit.jupiter.api.Test;
import org.springframework.mock.env.MockEnvironment;

class ResumeStorageTest {
  @Test
  void noneIsDefaultIncludingProduction() {
    var env = new MockEnvironment();
    env.setActiveProfiles("production");
    var storage = new ResumeStorageConfig().resumeStorage(env);
    assertFalse(storage.enabled());
    assertThrows(ApiError.class, () -> storage.put("key", new byte[] {1}, "application/pdf"));
  }

  @Test
  void s3UsesSignedPrivateRandomKeysAndSupportsDelete() throws Exception {
    var objects = new ConcurrentHashMap<String, byte[]>();
    var requests = new ArrayList<String>();
    var server = HttpServer.create(new InetSocketAddress("127.0.0.1", 0), 0);
    server.createContext(
        "/",
        exchange -> {
          synchronized (requests) {
            requests.add(exchange.getRequestMethod());
          }
          assertTrue(
              exchange
                  .getRequestHeaders()
                  .getFirst("Authorization")
                  .startsWith("AWS4-HMAC-SHA256"));
          assertNull(exchange.getRequestHeaders().getFirst("x-amz-acl"));
          if (exchange.getRequestMethod().equals("PUT")) {
            objects.put(
                exchange.getRequestURI().getPath(), exchange.getRequestBody().readAllBytes());
            exchange.sendResponseHeaders(200, -1);
          } else {
            objects.remove(exchange.getRequestURI().getPath());
            exchange.sendResponseHeaders(204, -1);
          }
          exchange.close();
        });
    server.start();
    try {
      var env =
          new MockEnvironment()
              .withProperty("NAUKRI247_RESUME_STORAGE", "s3")
              .withProperty(
                  "NAUKRI247_RESUME_S3_ENDPOINT",
                  "http://127.0.0.1:" + server.getAddress().getPort())
              .withProperty("NAUKRI247_RESUME_S3_BUCKET", "private-ci")
              .withProperty("NAUKRI247_RESUME_S3_ACCESS_KEY", "synthetic-ci-access")
              .withProperty("NAUKRI247_RESUME_S3_SECRET_KEY", "synthetic-ci-secret");
      try (var storage = (ResumeStorageConfig.S3) new ResumeStorageConfig().resumeStorage(env)) {
        String key = "resumes/1/" + UUID.randomUUID();
        assertTrue(storage.enabled());
        storage.put(key, new byte[] {1, 2, 3}, "application/pdf");
        assertEquals(1, objects.size());
        assertArrayEquals(new byte[] {1, 2, 3}, objects.get("/private-ci/" + key));
        storage.delete(key);
        assertTrue(objects.isEmpty());
        assertEquals(List.of("PUT", "DELETE"), requests);
      }
    } finally {
      server.stop(0);
    }
  }

  @Test
  void productionRefusesPlaintextStorageAndUnknownMode() {
    var env = new MockEnvironment().withProperty("NAUKRI247_RESUME_STORAGE", "mystery");
    assertThrows(IllegalStateException.class, () -> new ResumeStorageConfig().resumeStorage(env));
    env.withProperty("NAUKRI247_RESUME_STORAGE", "s3")
        .withProperty("NAUKRI247_RESUME_S3_ENDPOINT", "http://127.0.0.1:1234");
    env.setActiveProfiles("production");
    assertThrows(IllegalStateException.class, () -> new ResumeStorageConfig().resumeStorage(env));
  }
}
