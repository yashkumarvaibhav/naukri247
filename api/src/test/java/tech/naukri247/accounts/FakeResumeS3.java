package tech.naukri247.accounts;

import com.sun.net.httpserver.HttpServer;
import java.net.*;
import java.util.concurrent.ConcurrentHashMap;
import org.springframework.mock.env.MockEnvironment;

/** Loopback fake uses the real S3 client and never stores files on disk. */
final class FakeResumeS3 implements AutoCloseable {
  volatile boolean failPut = false, failDelete = false;
  volatile java.util.concurrent.CountDownLatch putStarted, continuePut;
  final HttpServer server;
  final ConcurrentHashMap<String, byte[]> objects = new ConcurrentHashMap<>();

  FakeResumeS3() {
    try {
      server = HttpServer.create(new InetSocketAddress("127.0.0.1", 0), 0);
      server.createContext(
          "/",
          e -> {
            if (e.getRequestHeaders().getFirst("Authorization") == null) {
              e.sendResponseHeaders(403, -1);
              e.close();
              return;
            }
            String key = e.getRequestURI().getPath();
            if (e.getRequestMethod().equals("PUT")) {
              if (failPut) {
                e.sendResponseHeaders(503, -1);
                e.close();
                return;
              }
              if (putStarted != null) {
                putStarted.countDown();
                try {
                  if (!continuePut.await(2, java.util.concurrent.TimeUnit.SECONDS)) {
                    e.sendResponseHeaders(503, -1);
                    e.close();
                    return;
                  }
                } catch (InterruptedException interrupted) {
                  Thread.currentThread().interrupt();
                  e.close();
                  return;
                }
              }
              objects.put(key, e.getRequestBody().readNBytes(2097153));
              e.sendResponseHeaders(200, -1);
            } else if (e.getRequestMethod().equals("GET")) {
              byte[] body = objects.get(key);
              if (body == null) {
                e.sendResponseHeaders(404, -1);
              } else {
                e.sendResponseHeaders(200, body.length);
                e.getResponseBody().write(body);
              }
            } else if (e.getRequestMethod().equals("DELETE")) {
              if (failDelete) e.sendResponseHeaders(503, -1);
              else {
                objects.remove(key);
                e.sendResponseHeaders(204, -1);
              }
            } else e.sendResponseHeaders(405, -1);
            e.close();
          });
      server.start();
    } catch (java.io.IOException e) {
      throw new IllegalStateException(e);
    }
  }

  ResumeStorage storage() {
    return new ResumeStorageConfig()
        .resumeStorage(
            new MockEnvironment()
                .withProperty("NAUKRI247_RESUME_STORAGE", "s3")
                .withProperty(
                    "NAUKRI247_RESUME_S3_ENDPOINT",
                    "http://127.0.0.1:" + server.getAddress().getPort())
                .withProperty("NAUKRI247_RESUME_S3_BUCKET", "synthetic-private")
                .withProperty("NAUKRI247_RESUME_S3_ACCESS_KEY", "ci-only-access")
                .withProperty("NAUKRI247_RESUME_S3_SECRET_KEY", "ci-only-secret"));
  }

  public void close() {
    server.stop(0);
    objects.clear();
  }
}
