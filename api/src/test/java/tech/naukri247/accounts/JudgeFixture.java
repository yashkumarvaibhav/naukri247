package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.time.*;
import java.util.UUID;
import org.springframework.jdbc.core.JdbcTemplate;

final class JudgeFixture implements AutoCloseable {
  private final String prior = System.getProperty("NAUKRI247_JUDGE");
  private final String owner = System.getProperty(OwnerId.PROPERTY);

  JudgeFixture() {
    System.setProperty("NAUKRI247_JUDGE", "on");
  }

  void on() {
    System.clearProperty(OwnerId.PROPERTY);
    System.setProperty("NAUKRI247_JUDGE", "on");
  }

  void owner(long id) {
    System.setProperty(OwnerId.PROPERTY, Long.toString(id));
    System.setProperty("NAUKRI247_JUDGE", "owner");
  }

  private void restore(String name, String previous) {
    if (previous == null) System.clearProperty(name);
    else System.setProperty(name, previous);
  }

  public void close() {
    restore("NAUKRI247_JUDGE", prior);
    restore(OwnerId.PROPERTY, owner);
  }

  static UUID pending(JdbcTemplate db, long user, int count) throws Exception {
    long until = System.nanoTime() + Duration.ofSeconds(5).toNanos();
    do {
      var tokens =
          db.queryForList(
              """
              SELECT k.token FROM app.judge_keys k JOIN jobs.judge_requests r USING(token)
              WHERE k.user_id=? GROUP BY k.token HAVING count(r.token)=?
              """,
              UUID.class,
              user,
              count);
      if (!tokens.isEmpty()) return tokens.getFirst();
      Thread.sleep(25);
    } while (System.nanoTime() < until);
    return fail("Expected " + count + " pending requests");
  }

  static void answer(UUID key, String where, String grade) throws Exception {
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
        var s = c.createStatement()) {
      assertTrue(
          s.executeUpdate(
                  """
                  WITH taken AS (DELETE FROM jobs.judge_requests WHERE token='%s' AND %s
                    RETURNING token,job_id,text_version,judge_version)
                  INSERT INTO jobs.judge_answers SELECT *,%s FROM taken
                  """
                      .formatted(key, where, grade))
              > 0);
    }
  }
}
