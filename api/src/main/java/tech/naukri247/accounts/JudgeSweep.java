package tech.naukri247.accounts;

import jakarta.annotation.PreDestroy;
import java.sql.Timestamp;
import java.time.*;
import java.util.concurrent.*;
import java.util.concurrent.atomic.AtomicBoolean;
import org.springframework.core.env.Environment;
import org.springframework.jdbc.support.SqlArrayValue;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.stereotype.Component;

/** One account at a time, outside both HTTP and the scheduler thread. */
@Component
final class JudgeSweep {
  private final Accounts a;
  private final MatchingJobsRead read;
  private final SearchPreferences searches;
  private final Matching scorer;
  private final Environment env;
  private final ExecutorService worker =
      Executors.newSingleThreadExecutor(
          Thread.ofPlatform().daemon().name("naukri247-judge-sweep").factory());
  private final AtomicBoolean running = new AtomicBoolean();
  private Timestamp completed;

  JudgeSweep(
      Accounts a,
      MatchingJobsRead read,
      SearchPreferences searches,
      Matching scorer,
      Environment env) {
    this.a = a;
    this.read = read;
    this.searches = searches;
    this.scorer = scorer;
    this.env = env;
  }

  @PreDestroy
  void stop() {
    worker.shutdownNow();
  }

  @Scheduled(initialDelayString = "PT1M", fixedDelayString = "PT1M")
  void tick() {
    if (!ScoringF.requested(env) || !running.compareAndSet(false, true)) return;
    worker.execute(
        () -> {
          try {
            sweep();
          } catch (RuntimeException ignored) {
            /* Retry next minute without logging any values. */
          } finally {
            running.set(false);
          }
        });
  }

  java.util.List<Long> candidates(
      long after,
      boolean all,
      java.util.Collection<Long> pilots,
      Timestamp cutoff,
      Timestamp stamp) {
    return a.db.queryForList(
        """
        SELECT u.id FROM app.users u JOIN app.profiles p ON p.user_id=u.id
        WHERE u.status='active' AND u.id>? AND (? OR u.id=ANY(?))
          AND (u.last_login_at>=? OR EXISTS(SELECT FROM app.sessions s WHERE s.user_id=u.id AND s.last_seen_at>=?)
            OR EXISTS(SELECT FROM app.email_alert_preferences e WHERE e.user_id=u.id))
        AND NOT EXISTS(SELECT FROM app.judge_refresh j WHERE j.user_id=u.id AND j.refreshed_at>=?)
        ORDER BY u.id LIMIT 32
        """,
        Long.class,
        after,
        all,
        new SqlArrayValue("bigint", pilots.toArray()),
        cutoff,
        cutoff,
        stamp);
  }

  void sweep() {
    boolean all = read.judge.allAccounts();
    var pilots = read.judge.pilots();
    if (!all && pilots.isEmpty()) return;
    Timestamp stamp = a.db.queryForObject(Jobs.CATALOG_REFRESHED_SQL, Timestamp.class);
    if (stamp == null || stamp.equals(completed)) return;
    long after = 0;
    boolean retry = false;
    Timestamp cutoff = Timestamp.from(a.clock.instant().minus(Duration.ofDays(30)));
    while (!Thread.currentThread().isInterrupted()) {
      var people = candidates(after, all, pilots, cutoff, stamp);
      if (people.isEmpty()) {
        if (!retry) completed = stamp;
        return;
      }
      for (long user : people) {
        if (Thread.currentThread().isInterrupted()) return;
        after = user;
        if (!read.judge.enabled(user)) continue;
        try {
          var today = LocalDate.ofInstant(a.clock.instant(), ZoneOffset.UTC);
          var profile = searches.matchingProfile(user, today);
          if (profile == null) continue;
          var inputs = searches.effectiveDefault(user, profile, today);
          var query = inputs.search();
          var person = Matching.ProfileSignals.fromDocument(profile.document());
          var skills = scorer.prepare(person, today);
          var points = read.points(skills, query);
          if (points == null || !points.combined()) continue;
          var decision = read.judge.load(user, true, skills, query);
          var ranking = new MatchingJobs.Ranking(scorer, skills, inputs, points);
          read.candidates(
              read.filters(user, query, person, true),
              MatchingJobs.CANDIDATE_CAP,
              true,
              ranking::add);
          ranking.review(read.judge, user, profile.source(), decision, stamp);
        } catch (RuntimeException ignored) {
          retry = true;
        }
      }
    }
  }
}
