package tech.naukri247.accounts;

import jakarta.annotation.PreDestroy;
import java.sql.Timestamp;
import java.time.*;
import java.util.*;
import java.util.concurrent.*;
import org.springframework.core.env.Environment;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.jdbc.core.RowCallbackHandler;
import org.springframework.jdbc.support.SqlArrayValue;
import org.springframework.stereotype.Component;
import org.springframework.transaction.support.TransactionTemplate;

/** The only MA-15 decision. No model or queue writes on the request thread. */
@Component
final class MatchJudge {
  static final String VERSION = "qwen3-8b-awq/facts-1";
  static final double LINE = 2.0;
  static final int LIMIT = 60;
  static final int MAX_KEYS = 5;
  private final Accounts a;
  private final ProfileCatalog catalog;
  private final Environment env;
  private final JdbcTemplate answers;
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
    answers = new JdbcTemplate(Objects.requireNonNull(a.db.getDataSource()));
    answers.setQueryTimeout(1);
    write = new TransactionTemplate(a.tx.getTransactionManager());
    write.setTimeout(4);
  }

  @PreDestroy
  void close() {
    writer.shutdownNow();
  }

  boolean allAccounts() {
    return "on".equals(env.getProperty("NAUKRI247_JUDGE"));
  }

  Set<Long> pilots() {
    if (!"pilot".equals(env.getProperty("NAUKRI247_JUDGE"))) return Set.of();
    return parsePilots(env.getProperty("NAUKRI247_JUDGE_ACCOUNTS", ""));
  }

  // Validate the entire setting before admitting anyone. Never log its value.
  static Set<Long> parsePilots(String raw) {
    var ids = new HashSet<Long>();
    try {
      for (String part : raw.split(",", -1)) {
        if (!part.matches("[1-9][0-9]{0,18}")) return Set.of();
        ids.add(Long.parseLong(part));
      }
    } catch (NumberFormatException ignored) {
      return Set.of();
    }
    return Set.copyOf(ids);
  }

  boolean enabled(long user) {
    return allAccounts() || pilots().contains(user);
  }

  // Read the preference revision alongside the profile, before scoring. A delayed
  // writer must never recreate requests erased by a default reset.
  static final String DEFAULT_VERSION =
      "(SELECT COALESCE(max(s.version),0) FROM app.search_preferences s WHERE s.user_id=p.user_id"
          + " AND s.name IS NULL)";

  record Source(long profile, long preference) {}

  record Job(long id, long text) {}

  record Need(Job job, int percent) {}

  record Decision(String facts, String fingerprint, Map<Job, Double> grades) {
    static final Decision OFF = new Decision(null, null, Map.of());

    boolean moved(long id, long text, int band) {
      if (band != 0 || this == OFF) return false;
      Double grade = grades.get(new Job(id, text));
      return grade != null && grade + 1e-9 < LINE;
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
      answers.query(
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

  void submit(long user, Source source, Decision decision, List<Need> needs, Timestamp refresh) {
    if (decision == Decision.OFF) return;
    var top =
        needs.stream()
            .sorted(Comparator.comparingInt(Need::percent).reversed())
            .limit(LIMIT)
            .map(Need::job)
            .toList();
    String facts = decision.facts;
    String fingerprint = decision.fingerprint;
    if (refresh != null) {
      // Already on the dedicated sweep thread. Apply backpressure here, never on HTTP.
      write.executeWithoutResult(status -> refill(user, source, fingerprint, facts, top, refresh));
      return;
    }
    writer.execute(
        () -> {
          try {
            write.executeWithoutResult(
                status -> refill(user, source, fingerprint, facts, top, null));
          } catch (RuntimeException ignored) {
            // A later ranking retries. Never print SQL parameters or facts.
          }
        });
  }

  private void refill(
      long user,
      Source source,
      String fingerprint,
      String facts,
      List<Job> top,
      Timestamp refresh) {
    if (!enabled(user)
        || a.db
            .queryForList(
                "SELECT id FROM app.users WHERE id=? AND status='active' FOR UPDATE",
                Long.class,
                user)
            .isEmpty()
        || a.db
            .queryForList(
                "SELECT user_id FROM app.profiles p WHERE user_id=? AND version=? AND "
                    + DEFAULT_VERSION
                    + "=?",
                Long.class,
                user,
                source.profile,
                source.preference)
            .isEmpty()) return;
    if (refresh != null
        && a.db.update(
                """
                INSERT INTO app.judge_refresh(user_id,refreshed_at) VALUES(?,?)
                ON CONFLICT(user_id) DO UPDATE SET refreshed_at=excluded.refreshed_at
                WHERE app.judge_refresh.refreshed_at<excluded.refreshed_at
                """,
                user,
                refresh)
            == 0) return;
    // The account lock serializes touches, eviction and the shared queue budget.
    // A read can refresh an existing key without allocating an empty one.
    if (top.isEmpty()) {
      a.db.update(
          "UPDATE app.judge_keys SET last_used=DEFAULT WHERE user_id=? AND fingerprint=?",
          user,
          fingerprint);
      return;
    }
    var token =
        a.db.queryForObject(
            """
            INSERT INTO app.judge_keys(user_id,fingerprint) VALUES (?,?)
            ON CONFLICT(user_id,fingerprint) DO UPDATE SET last_used=excluded.last_used
            RETURNING token
            """,
            UUID.class,
            user,
            fingerprint);
    a.db.update(
        """
        DELETE FROM app.judge_keys WHERE token IN (
          SELECT token FROM app.judge_keys WHERE user_id=? ORDER BY last_used DESC OFFSET ?)
        """,
        user,
        MAX_KEYS);
    a.db.update(
        """
        DELETE FROM jobs.judge_requests r USING app.judge_keys k
        WHERE k.user_id=? AND k.token=r.token AND
          (r.judge_version<>? OR NOT EXISTS (SELECT FROM jobs.published_matching_jobs p
          WHERE p.id=r.job_id AND p.text_version=r.text_version))
        """,
        user,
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
        ORDER BY n.ord LIMIT (SELECT greatest(0,? - count(r.token))
          FROM app.judge_keys k JOIN jobs.judge_requests r USING(token) WHERE k.user_id=?)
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
        user);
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
