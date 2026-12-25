package tech.naukri247.accounts;

import java.sql.SQLException;
import java.time.Duration;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.Comparator;
import java.util.List;
import java.util.concurrent.locks.ReentrantLock;
import java.util.function.LongSupplier;
import javax.sql.DataSource;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.jdbc.core.ResultSetExtractor;
import org.springframework.jdbc.core.RowCallbackHandler;
import org.springframework.jdbc.datasource.DataSourceTransactionManager;
import org.springframework.jdbc.datasource.SingleConnectionDataSource;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.stereotype.Component;
import org.springframework.transaction.TransactionDefinition;
import org.springframework.transaction.support.TransactionTemplate;

/**
 * Job vectors in memory, one signed byte per number.
 *
 * <p>Only {@link #refresh} reads them, in the background once a minute: all of them after the start
 * and once a day, in between those with a higher revision. It builds the next state on the side
 * from one database snapshot and publishes it when it is complete. Searches take the published
 * state as it is. They never read or wait for the vector table.
 *
 * <p>A vector counts only for the text it was made from. Every job row brings the version of its
 * current text along, so a job whose text changed cannot meet its old vector, however old the
 * published state is. Whatever is missing or fails means today's score.
 */
@Component
final class JobVectors {
  static final int MAX_JOBS = 100_000;

  /** More changes than this, for example after the first fill, are read as a full load. */
  static final int MAX_CHANGES = 2_000;

  static final Duration RELOAD = Duration.ofDays(1);

  /** After a state with too many jobs. Loading all of them again every minute would be a waste. */
  static final Duration PAUSE = Duration.ofHours(6);

  static final int NETWORK_TIMEOUT_MS = 65_000;
  static final Duration MAX_AGE = Duration.ofMinutes(10);

  private static final Logger LOG = LoggerFactory.getLogger(JobVectors.class);

  /** The safety stop: the last finished run is at most 3 days old and covers 90% of the jobs. */
  private static final String COVERAGE_SQL =
      "SELECT floor(extract(epoch FROM %s + interval '72 hours' - now()) * 1000000) FROM"
          + " jobs.published_job_vector_state WHERE model=? AND recipe=? AND published_jobs > 0 AND"
          + " jobs_with_vector::bigint * 10 >= published_jobs::bigint * 9";

  static final String USABLE_SQL = COVERAGE_SQL.formatted("finished_at");

  // PostgreSQL LEAST ignores nulls. Both passes must actually have completed.
  private static final String COMBINED_SQL =
      COVERAGE_SQL.formatted("least(finished_at, levels_finished_at)")
          + " AND finished_at IS NOT NULL AND levels_finished_at IS NOT NULL"
          + " AND level_published_jobs > 0"
          + " AND jobs_with_level::bigint * 10 >= level_published_jobs::bigint * 9";

  /** Searches select this column while the feature is on. Without it they must not start to. */
  private static final String TEXT_VERSION_SQL =
      "SELECT text_version FROM jobs.published_matching_jobs LIMIT 0";

  private static final String CHANGES_SQL =
      "SELECT job_id, text_version, CASE WHEN model=? AND recipe=? THEN vector END, revision"
          + " FROM jobs.published_job_vectors WHERE revision > ? ORDER BY revision LIMIT ?";
  private static final String HIGHEST_SQL =
      "SELECT COALESCE(max(revision), 0) FROM jobs.published_job_vectors";
  // The view has no vector for hidden jobs, so they leave the memory with this read.
  private static final String ALL_SQL =
      "SELECT job_id, text_version, vector"
          + " FROM jobs.published_job_vectors WHERE model=? AND recipe=?";

  private final Meaning meaning;
  private final int limit;
  private final Duration pause;
  private final DataSource source;
  private final LongSupplier nanos;
  private final ReentrantLock refreshing = new ReentrantLock();

  // These belong to the thread that holds the lock.
  private Loaded latest;
  private long loadedAt;
  private Long retryAt;
  private boolean covered;

  /** What searches use. Null means today's score for everyone. */
  private volatile Published published;

  private record Published(Loaded state, long deadline) {}

  private Loaded current() {
    var value = published;
    return value != null && nanos.getAsLong() - value.deadline < 0 ? value.state : null;
  }

  @Autowired
  JobVectors(Jobs jobs, Meaning meaning) {
    this(jobs, meaning, MAX_JOBS, PAUSE);
  }

  JobVectors(Jobs jobs, Meaning meaning, int limit, Duration pause) {
    this(jobs, meaning, limit, pause, System::nanoTime);
  }

  JobVectors(Jobs jobs, Meaning meaning, int limit, Duration pause, LongSupplier nanos) {
    this.meaning = meaning;
    this.limit = limit;
    this.pause = pause;
    source = jobs.read.getDataSource();
    this.nanos = nanos;
  }

  /** The old adjustment is integral. MA-14 needs the original cosine, even on later pages. */
  record Signal(int points, boolean combined, double cosine) {
    static final Signal PLAIN = new Signal(0, false, Double.NaN);

    static Signal of(Points points, long job, long text) {
      if (points == null) return PLAIN;
      if (points.combined())
        return new Signal(0, true, points.jobs.cosine(job, text, points.profile));
      return new Signal(points.of(job, text), false, Double.NaN);
    }
  }

  /** Points for the jobs of one search. */
  static final class Points {
    private final Meaning.Rule rule;
    private final float[] profile;
    private final Loaded jobs;

    Points(Meaning.Rule rule, float[] profile, Loaded jobs) {
      this.rule = rule;
      this.profile = profile;
      this.jobs = jobs;
    }

    boolean combined() {
      return rule.combined();
    }

    /** 0 for a job without a vector for this version of its text. */
    int of(long job, long text) {
      double cosine = jobs.cosine(job, text, profile);
      return Double.isNaN(cosine) ? 0 : rule.points(cosine);
    }
  }

  /**
   * Null means today's score for the whole search: switched off, paused or not loaded yet. Reads
   * memory only.
   */
  Points points(Matching.PreparedSkills skills, List<String> roles) {
    var rule = meaning.rule();
    var state = current();
    if (rule == null || state == null) return null;
    float[] profile = meaning.table().profile(skills.strength().keySet(), roles);
    return profile == null ? null : new Points(rule, profile, state);
  }

  @Scheduled(initialDelayString = "PT5S", fixedDelayString = "PT1M")
  void refresh() {
    refresh(RELOAD);
  }

  /** One at a time. The only place that changes what searches use. */
  void refresh(Duration reloadAfter) {
    refreshing.lock();
    try {
      var table = meaning.rule() == null ? null : meaning.table();
      if (table == null) {
        latest = null;
        published = null;
        retryAt = null;
        return;
      }
      long start = nanos.getAsLong();
      if (retryAt != null && start - retryAt < 0) return;
      retryAt = null;
      var base = start - loadedAt >= reloadAfter.toNanos() ? null : latest;
      publish(load(table, base), start);
    } catch (SQLException | RuntimeException e) {
      // Exceptions can contain SQL parameters.
      published = null;
      LOG.warn("Job vectors could not be read, trying again in a minute");
    } finally {
      refreshing.unlock();
    }
  }

  /** Bound network waits through commit or rollback, then restore the pool's original timeout. */
  private Next load(Meaning.Table table, Loaded base) throws SQLException {
    try (var connection = source.getConnection()) {
      int original = connection.getNetworkTimeout();
      connection.setNetworkTimeout(Runnable::run, NETWORK_TIMEOUT_MS);
      try {
        // Both Spring helpers must use this exact connection. Only the outer scope returns it.
        var scoped = new SingleConnectionDataSource(connection, true);
        var read = new JdbcTemplate(scoped);
        read.setQueryTimeout(60);
        read.setFetchSize(500);
        var snapshot = new TransactionTemplate(new DataSourceTransactionManager(scoped));
        snapshot.setReadOnly(true);
        snapshot.setIsolationLevel(TransactionDefinition.ISOLATION_REPEATABLE_READ);
        return snapshot.execute(status -> next(read, table, base));
      } finally {
        if (!connection.isClosed()) connection.setNetworkTimeout(Runnable::run, original);
      }
    }
  }

  /** A covered run without a state means the catalog exceeded the size limit. */
  private record Next(boolean covered, boolean all, Loaded state, long remainingMicros) {}

  private Next next(JdbcTemplate read, Meaning.Table table, Loaded base) {
    read.execute("SET LOCAL lock_timeout = '2s'");
    boolean combined = meaning.rule().combined();
    String coverage = combined ? COMBINED_SQL : USABLE_SQL;
    long left =
        read.query(coverage, (rs, i) -> rs.getLong(1), table.model, table.recipe).stream()
            .findFirst()
            .orElse(0L);
    if (left <= 0) return new Next(false, false, null, 0);
    read.query(
        combined
            ? "SELECT text_version,role_labels,job_level FROM jobs.published_matching_jobs LIMIT 0"
            : TEXT_VERSION_SQL,
        (RowCallbackHandler) rs -> {});
    if (base != null) {
      var changes =
          read.query(
              CHANGES_SQL,
              (rs, i) -> new Change(rs.getLong(1), rs.getLong(2), rs.getBytes(3), rs.getLong(4)),
              table.model,
              table.recipe,
              base.revision,
              MAX_CHANGES + 1);
      var state = changes.size() > MAX_CHANGES ? null : base.with(changes, limit);
      if (state != null) return new Next(true, false, state, left);
    }
    return new Next(true, true, everything(read, table), left);
  }

  private Loaded everything(JdbcTemplate read, Meaning.Table table) {
    long revision = read.queryForObject(HIGHEST_SQL, Long.class);
    return read.query(
        ALL_SQL,
        (ResultSetExtractor<Loaded>)
            rs -> {
              var state = Loaded.empty(revision);
              // Small parts, so the memory never holds all rows twice.
              var part = new ArrayList<Change>(Loaded.BLOCK);
              while (rs.next()) {
                byte[] vector = rs.getBytes(3);
                if (vector == null) continue;
                part.add(new Change(rs.getLong(1), rs.getLong(2), vector, revision));
                if (part.size() < Loaded.BLOCK) continue;
                state = state.with(part, limit);
                if (state == null) return null;
                part.clear();
              }
              return state.with(part, limit);
            },
        table.model,
        table.recipe);
  }

  private void publish(Next next, long start) {
    if (next.covered != covered) LOG.info("Job vectors cover enough jobs: {}", next.covered);
    covered = next.covered;
    if (!covered) {
      published = null;
      return;
    }
    if (next.state == null) {
      latest = null;
      published = null;
      retryAt = nanos.getAsLong() + pause.toNanos();
      LOG.warn("More than {} job vectors, match by meaning pauses for {}", limit, pause);
      return;
    }
    // A full snapshot is authoritative. Deleting the highest revision lowers max(revision).
    latest = next.state;
    // Anchor PostgreSQL's remaining lifetime before the transaction. A slow read cannot extend it.
    long now = nanos.getAsLong();
    long remaining = next.remainingMicros * 1_000L - (now - start);
    published = new Published(latest, now + Math.min(remaining, MAX_AGE.toNanos()));
    if (!next.all) return;
    loadedAt = start;
    LOG.info(
        "Loaded {} job vectors in {} ms",
        latest.size(),
        Duration.ofNanos(nanos.getAsLong() - start).toMillis());
  }

  /** Number of jobs that searches can use. */
  int size() {
    var state = current();
    return state == null ? 0 : state.size();
  }

  /** Without a vector the job is removed. */
  record Change(long job, long text, byte[] vector, long revision) {}

  /**
   * One fixed state. The next one shares the filled blocks and only writes places that this one
   * does not look at. Only {@link #refresh} makes states, one after the other.
   */
  static final class Loaded {
    static final int BLOCK = 1_024;
    final long revision;
    // Sorted by job.
    private final long[] jobs;
    private final long[] texts;
    private final int[] places;
    private final byte[][] vectors;
    private final float[][] lengths;
    private final int used;

    private Loaded(
        long revision,
        long[] jobs,
        long[] texts,
        int[] places,
        byte[][] vectors,
        float[][] lengths,
        int used) {
      this.revision = revision;
      this.jobs = jobs;
      this.texts = texts;
      this.places = places;
      this.vectors = vectors;
      this.lengths = lengths;
      this.used = used;
    }

    static Loaded empty(long revision) {
      return new Loaded(
          revision, new long[0], new long[0], new int[0], new byte[0][], new float[0][], 0);
    }

    int size() {
      return jobs.length;
    }

    /** Places for vectors, including those that were replaced or removed since. */
    int used() {
      return used;
    }

    /**
     * The state after these changes, or null when it would have more than {@code limit} jobs.
     * Changes come in the order of their revisions.
     */
    Loaded with(List<Change> changes, int limit) {
      if (changes.isEmpty()) return this;
      // The sort is stable, so the last change of a job stays the last one.
      var sorted = new ArrayList<>(changes);
      sorted.sort(Comparator.comparingLong(Change::job));
      int most = jobs.length + sorted.size();
      var next =
          new Loaded(
              sorted.stream().mapToLong(Change::revision).reduce(revision, Math::max),
              new long[most],
              new long[most],
              new int[most],
              Arrays.copyOf(vectors, blocks(used + sorted.size())),
              Arrays.copyOf(lengths, blocks(used + sorted.size())),
              0);
      int size = 0, from = 0, place = used;
      for (int i = 0; i < sorted.size(); i++) {
        var change = sorted.get(i);
        if (i + 1 < sorted.size() && sorted.get(i + 1).job == change.job) continue;
        int at = Arrays.binarySearch(jobs, from, jobs.length, change.job);
        int to = at < 0 ? -at - 1 : at;
        copy(from, to, next, size);
        size += to - from;
        from = at < 0 ? to : to + 1;
        double length = change.vector == null ? 0 : length(change.vector);
        if (length == 0) continue;
        next.put(change.vector, 0, (float) length, place);
        next.jobs[size] = change.job;
        next.texts[size] = change.text;
        next.places[size++] = place++;
      }
      copy(from, jobs.length, next, size);
      size += jobs.length - from;
      if (size > limit) return null;
      var state = next.cut(size, place);
      return place > Math.min(limit, size + size / 2 + BLOCK) ? state.compact() : state;
    }

    private void copy(int from, int to, Loaded target, int at) {
      System.arraycopy(jobs, from, target.jobs, at, to - from);
      System.arraycopy(texts, from, target.texts, at, to - from);
      System.arraycopy(places, from, target.places, at, to - from);
    }

    private Loaded cut(int size, int used) {
      return new Loaded(
          revision,
          Arrays.copyOf(jobs, size),
          Arrays.copyOf(texts, size),
          Arrays.copyOf(places, size),
          vectors,
          lengths,
          used);
    }

    /** The same jobs in new blocks, without the places of replaced vectors. */
    private Loaded compact() {
      var next =
          new Loaded(
              revision,
              jobs,
              texts,
              new int[jobs.length],
              new byte[blocks(jobs.length)][],
              new float[blocks(jobs.length)][],
              jobs.length);
      for (int i = 0; i < jobs.length; i++) {
        int old = places[i];
        next.put(
            vectors[old / BLOCK],
            (old % BLOCK) * Meaning.SIZE,
            lengths[old / BLOCK][old % BLOCK],
            i);
        next.places[i] = i;
      }
      return next;
    }

    private void put(byte[] from, int start, float length, int place) {
      int block = place / BLOCK, row = place % BLOCK;
      if (vectors[block] == null) {
        vectors[block] = new byte[BLOCK * Meaning.SIZE];
        lengths[block] = new float[BLOCK];
      }
      System.arraycopy(from, start, vectors[block], row * Meaning.SIZE, Meaning.SIZE);
      lengths[block][row] = length;
    }

    private static int blocks(int places) {
      return (places + BLOCK - 1) / BLOCK;
    }

    private static double length(byte[] vector) {
      if (vector.length != Meaning.SIZE) return 0;
      long square = 0;
      for (byte value : vector) square += value * value;
      return Math.sqrt(square);
    }

    /** NaN without a vector for this version of the text. {@code profile} has length 1. */
    double cosine(long job, long text, float[] profile) {
      int at = Arrays.binarySearch(jobs, job);
      if (at < 0 || texts[at] != text) return Double.NaN;
      int place = places[at];
      byte[] block = vectors[place / BLOCK];
      int start = (place % BLOCK) * Meaning.SIZE;
      float dot = 0;
      for (int i = 0; i < Meaning.SIZE; i++) dot += profile[i] * block[start + i];
      return dot / lengths[place / BLOCK][place % BLOCK];
    }
  }
}
