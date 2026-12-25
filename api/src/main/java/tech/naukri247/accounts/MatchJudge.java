package tech.naukri247.accounts;

import jakarta.annotation.PreDestroy;
import java.sql.Timestamp;
import java.time.*;
import java.util.*;
import java.util.concurrent.*;
import org.springframework.core.env.Environment;
import org.springframework.jdbc.core.RowCallbackHandler;
import org.springframework.jdbc.support.SqlArrayValue;
import org.springframework.stereotype.Component;
import org.springframework.transaction.support.TransactionTemplate;

/** The only MA-15 decision. No model or queue writes on the request thread. */
@Component
final class MatchJudge {
  static final String VERSION = "qwen3-8b-awq/facts-1";
  static final int LIMIT = 60;
  private final Accounts a;
  private final ProfileCatalog catalog;
  private final Environment env;
  private final TransactionTemplate write;
  private final ExecutorService writer =
      new ThreadPoolExecutor(
          1,
          1,
          0,
          TimeUnit.SECONDS,
          new ArrayBlockingQueue<>(64),
          Thread.ofPlatform().daemon().name("naukri247-judge").factory(),
          new ThreadPoolExecutor.DiscardPolicy());

  MatchJudge(Accounts a, ProfileCatalog catalog, Environment env) {
    this.a = a;
    this.catalog = catalog;
    this.env = env;
    write = new TransactionTemplate(a.tx.getTransactionManager());
    write.setTimeout(4);
  }

  @PreDestroy
  void close() {
    writer.shutdownNow();
  }

  boolean enabled(long user) {
    return switch (env.getProperty("NAUKRI247_JUDGE", "off")) {
      case "on" -> true;
      case "owner" -> OwnerId.matches(env.getProperty(OwnerId.PROPERTY), user);
      default -> false;
    };
  }

  record Job(long id, long text) {}

  record Need(Job job, int percent) {}

  record Decision(String facts, String fingerprint, Map<Job, Double> grades) {
    static final Decision OFF = new Decision(null, null, Map.of());

    boolean moved(long id, long text, int band) {
      if (band != 0 || this == OFF) return false;
      Double grade = grades.get(new Job(id, text));
      return grade != null && grade + 1e-9 < 2;
    }

    boolean missing(long id, long text) {
      return this != OFF && !grades.containsKey(new Job(id, text));
    }
  }

  Decision load(
      long user, boolean combined, Matching.PreparedSkills skills, Matching.SearchQuery query) {
    if (!combined || !enabled(user)) return Decision.OFF;
    try {
      String facts = JudgeFacts.render(catalog, skills, query);
      String fingerprint = a.crypto.mac("judge:" + query.relocate() + ":" + facts);
      Map<Job, Double> grades = new HashMap<>();
      a.db.query(
          """
          SELECT job_id,text_version,grade FROM app.judge_keys k
          JOIN jobs.judge_answers j USING(token)
          WHERE k.user_id=? AND k.fingerprint=? AND j.judge_version=?
          """,
          (RowCallbackHandler) r -> grades.put(new Job(r.getLong(1), r.getLong(2)), r.getDouble(3)),
          user,
          fingerprint,
          VERSION);
      return new Decision(facts, fingerprint, grades);
    } catch (RuntimeException ignored) {
      return Decision.OFF;
    }
  }

  void submit(long user, long profileVersion, Decision decision, List<Need> needs) {
    if (decision == Decision.OFF) return;
    var top =
        needs.stream()
            .sorted(Comparator.comparingInt(Need::percent).reversed())
            .limit(LIMIT)
            .map(Need::job)
            .toList();
    String facts = decision.facts;
    String fingerprint = decision.fingerprint;
    writer.execute(
        () -> {
          try {
            write.executeWithoutResult(
                status -> refill(user, profileVersion, fingerprint, facts, top));
          } catch (RuntimeException ignored) {
            // A later ranking retries. Never print SQL parameters or facts.
          }
        });
  }

  private void refill(long user, long version, String fingerprint, String facts, List<Job> top) {
    if (!enabled(user)
        || a.db
            .queryForList(
                "SELECT id FROM app.users WHERE id=? AND status='active' FOR UPDATE",
                Long.class,
                user)
            .isEmpty()
        || a.db
            .queryForList(
                "SELECT user_id FROM app.profiles WHERE user_id=? AND version=?",
                Long.class,
                user,
                version)
            .isEmpty()) return;
    a.db.update("DELETE FROM app.judge_keys WHERE user_id=? AND fingerprint<>?", user, fingerprint);
    if (top.isEmpty()) return;
    a.db.update(
        "INSERT INTO app.judge_keys(user_id,fingerprint) VALUES (?,?) ON CONFLICT DO NOTHING",
        user,
        fingerprint);
    var token =
        a.db.queryForObject("SELECT token FROM app.judge_keys WHERE user_id=?", UUID.class, user);
    a.db.update(
        """
        DELETE FROM jobs.judge_requests r WHERE token=? AND
          (judge_version<>? OR NOT EXISTS (SELECT FROM jobs.published_matching_jobs p
          WHERE p.id=r.job_id AND p.text_version=r.text_version))
        """,
        token,
        VERSION);
    // One statement snapshot sees each racing consumption as either a request or an answer.
    a.db.update(
        """
        INSERT INTO jobs.judge_requests(token,job_id,text_version,judge_version,facts)
        SELECT ?,n.id,n.txt,?,? FROM unnest(?::bigint[],?::bigint[]) WITH ORDINALITY n(id,txt,ord)
        JOIN jobs.published_matching_jobs p ON p.id=n.id AND p.text_version=n.txt
        WHERE NOT EXISTS (SELECT FROM jobs.judge_requests r WHERE r.token=? AND r.job_id=n.id)
          AND NOT EXISTS (SELECT FROM jobs.judge_answers j WHERE j.token=? AND j.job_id=n.id
            AND j.text_version=n.txt AND j.judge_version=?)
        ORDER BY n.ord LIMIT (SELECT greatest(0,? - count(token)) FROM jobs.judge_requests WHERE token=?)
        ON CONFLICT DO NOTHING
        """,
        token,
        VERSION,
        facts,
        new SqlArrayValue("bigint", top.stream().map(Job::id).toArray()),
        new SqlArrayValue("bigint", top.stream().map(Job::text).toArray()),
        token,
        token,
        VERSION,
        LIMIT,
        token);
  }

  boolean recent(Instant now) {
    return Boolean.TRUE.equals(
        a.db.queryForObject(
            """
            SELECT last_run > ? AND last_run <= ? FROM jobs.judge_state
            """,
            Boolean.class,
            Timestamp.from(now.minus(Duration.ofDays(1))),
            Timestamp.from(now)));
  }
}
