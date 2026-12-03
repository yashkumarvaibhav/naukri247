package tech.naukri247.accounts;

import java.net.URI;
import java.net.http.*;
import java.time.Duration;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.core.env.Environment;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.stereotype.Component;

@Component
class ResumeDeletionQueue {
  private static final Logger LOG = LoggerFactory.getLogger(ResumeDeletionQueue.class);
  private static final String ALERT = "naukri247: private resume deletion exceeded 24 hours";
  private final Accounts a;
  private final ResumeStorage storage;
  private final URI ntfy;
  private final HttpClient http =
      HttpClient.newBuilder().connectTimeout(Duration.ofSeconds(3)).build();

  ResumeDeletionQueue(Accounts a, ResumeStorage storage, Environment env) {
    this.a = a;
    this.storage = storage;
    String publisher = env.getProperty("NAUKRI247_NTFY_URL", "");
    URI endpoint;
    try {
      endpoint = publisher.isBlank() ? null : URI.create(publisher);
    } catch (IllegalArgumentException e) {
      throw new IllegalStateException("Invalid cleanup alert endpoint");
    }
    if (endpoint != null
        && (endpoint.getHost() == null
            || endpoint.getUserInfo() != null
            || !"https".equals(endpoint.getScheme())))
      throw new IllegalStateException("Invalid cleanup alert endpoint");
    ntfy = endpoint;
  }

  @Scheduled(fixedDelayString = "PT15S", initialDelayString = "PT15S")
  public void retry() {
    // The lease commits before network I/O. After a crash, a different worker can retry.
    var due =
        a.db.queryForList(
            """
            WITH due AS (
              SELECT object_key FROM app.resume_delete_queue WHERE next_attempt_at<=?
              ORDER BY next_attempt_at LIMIT 10 FOR UPDATE SKIP LOCKED
            )
            UPDATE app.resume_delete_queue q SET next_attempt_at=?
              FROM due WHERE q.object_key=due.object_key RETURNING q.object_key
            """,
            String.class,
            a.now(),
            a.after(Duration.ofMinutes(5)));
    for (String key : due) {
      try {
        storage.delete(key);
      } catch (ApiError e) {
        continue;
      }
      a.db.update("DELETE FROM app.resume_delete_queue WHERE object_key=?", key);
    }
  }

  @Scheduled(fixedDelayString = "PT1M", initialDelayString = "PT30S")
  public void alert() {
    var deadline = a.after(Duration.ofDays(-1));
    a.transaction(
        () -> {
          var overdue =
              a.db.queryForList(
                  """
                  SELECT object_key FROM app.resume_delete_queue
                  WHERE requested_at<=? AND alerted_at IS NULL FOR UPDATE SKIP LOCKED
                  """,
                  String.class,
                  deadline);
          if (overdue.isEmpty()) return null;
          LOG.error(ALERT);
          if (ntfy != null && !publish()) return null;
          // No identity, object key, endpoint, or failure body is sent to the alert destination.
          for (String key : overdue)
            a.db.update(
                "UPDATE app.resume_delete_queue SET alerted_at=? WHERE object_key=?", a.now(), key);
          return null;
        });
  }

  private boolean publish() {
    try {
      var response =
          http.send(
              HttpRequest.newBuilder(ntfy)
                  .timeout(Duration.ofSeconds(5))
                  .header("Priority", "high")
                  .POST(HttpRequest.BodyPublishers.ofString(ALERT))
                  .build(),
              HttpResponse.BodyHandlers.discarding());
      return response.statusCode() >= 200 && response.statusCode() < 300;
    } catch (InterruptedException e) {
      Thread.currentThread().interrupt();
      return false;
    } catch (Exception e) {
      return false;
    }
  }
}
