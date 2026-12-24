package tech.naukri247.accounts;

import java.time.Duration;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;
import java.util.TreeMap;
import java.util.concurrent.locks.ReentrantLock;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.dao.DataAccessException;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.jdbc.core.RowCallbackHandler;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.stereotype.Component;
import org.springframework.transaction.TransactionDefinition;
import org.springframework.transaction.TransactionException;
import org.springframework.transaction.support.TransactionTemplate;

/**
 * Job vectors in memory, one signed byte per number. All of them are read in the background after
 * the start and once a day. In between, every search asks only for higher revisions, so a job whose
 * text changed never meets its old vector. Whatever is missing or fails means today's score.
 */
@Component
final class JobVectors {
  static final int MAX_JOBS = 40_000;
  static final int PAGE = 2_000;
  static final Duration RELOAD = Duration.ofDays(1);
  private static final int PAGES_PER_SEARCH = 3;
  private static final Logger LOG = LoggerFactory.getLogger(JobVectors.class);

  /** The safety stop: the last finished run is at most 3 days old and covers 90% of the jobs. */
  static final String USABLE_SQL =
      "SELECT finished_at > now() - interval '3 days' AND published_jobs > 0"
          + " AND jobs_with_vector::bigint * 10 >= published_jobs::bigint * 9"
          + " FROM jobs.published_job_vector_state WHERE model=? AND recipe=?";

  private static final String CHANGES_SQL =
      "SELECT job_id, revision, CASE WHEN model=? AND recipe=? THEN vector END"
          + " FROM jobs.published_job_vectors WHERE revision > ? ORDER BY revision LIMIT ?";
  private static final String HIGHEST_SQL =
      "SELECT COALESCE(max(revision), 0) FROM jobs.published_job_vectors";
  // Only jobs the site shows. Deleted and hidden ones leave the memory with this read.
  private static final String ALL_SQL =
      "SELECT job_id, vector FROM jobs.published_job_vectors WHERE model=? AND recipe=?"
          + " AND vector IS NOT NULL AND job_id IN (SELECT id FROM jobs.published_matching_jobs)"
          + " LIMIT ?";

  private final Meaning meaning;
  private final JdbcTemplate read;
  private final JdbcTemplate slowRead;
  private final TransactionTemplate savepoint;
  private final TransactionTemplate consistentRead;
  private final ReentrantLock refreshing = new ReentrantLock();
  private volatile Loaded loaded;
  private volatile boolean usable;
  private volatile long loadedAt;
  private volatile long warnedAt = System.nanoTime() - Duration.ofHours(1).toNanos();

  JobVectors(Jobs jobs, Meaning meaning) {
    this.meaning = meaning;
    var source = jobs.read.getDataSource();
    read = new JdbcTemplate(source);
    read.setQueryTimeout(1);
    slowRead = new JdbcTemplate(source);
    slowRead.setQueryTimeout(60);
    slowRead.setFetchSize(500);
    var manager = jobs.a.tx.getTransactionManager();
    savepoint = new TransactionTemplate(manager);
    savepoint.setPropagationBehavior(TransactionDefinition.PROPAGATION_NESTED);
    consistentRead = new TransactionTemplate(manager);
    consistentRead.setReadOnly(true);
    consistentRead.setIsolationLevel(TransactionDefinition.ISOLATION_REPEATABLE_READ);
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

    /** 0 for a job without a vector. */
    int of(long job) {
      double cosine = jobs.cosine(job, profile);
      return Double.isNaN(cosine) ? 0 : rule.points(cosine);
    }
  }

  /**
   * Null means today's score for the whole search: switched off, paused, not loaded yet, or the
   * read failed. Call it in the transaction that reads the jobs, before a repeatable read or after
   * an ordinary one, so the vectors are never older than the job texts. A failure rolls back to a
   * savepoint and leaves that transaction usable.
   */
  Points points(Matching.PreparedSkills skills, List<String> roles) {
    var rule = meaning.rule();
    if (rule == null || !usable) return null;
    float[] profile = meaning.table().profile(skills.strength().keySet(), roles);
    if (profile == null) return null;
    try {
      for (int page = 0; page < PAGES_PER_SEARCH; page++)
        if (savepoint.execute(status -> catchUp(read)))
          return loaded instanceof Loaded now ? new Points(rule, profile, now) : null;
    } catch (DataAccessException | TransactionException e) {
      warn("Job vector changes could not be read");
    }
    return null;
  }

  /** Reads one page of changes. True when that was the last one. */
  private boolean catchUp(JdbcTemplate db) {
    var base = loaded;
    if (base == null) return true;
    var changes =
        db.query(
            CHANGES_SQL,
            (rs, i) -> new Change(rs.getLong(1), rs.getLong(2), rs.getBytes(3)),
            meaning.table().model,
            meaning.table().recipe,
            base.revision,
            PAGE);
    if (changes.isEmpty()) return true;
    synchronized (this) {
      // A daily reload may have replaced the base with an older state. Then ask again from there.
      if (loaded == null || loaded.revision < base.revision) return false;
      loaded = loaded.after(changes);
    }
    return changes.size() < PAGE;
  }

  @Scheduled(initialDelayString = "PT5S", fixedDelayString = "PT1M")
  void refresh() {
    refresh(RELOAD);
  }

  /** The only place that reads the state of the last run, so at most once a minute. */
  void refresh(Duration reloadAfter) {
    if (meaning.rule() == null) {
      usable = false;
      loaded = null;
      return;
    }
    if (!refreshing.tryLock()) return;
    try {
      var table = meaning.table();
      boolean covered =
          read.query(USABLE_SQL, (rs, i) -> rs.getBoolean(1), table.model, table.recipe)
              .contains(true);
      if (covered != usable) LOG.info("Job vectors cover enough jobs: {}", covered);
      var now = loaded;
      if (covered
          && (now == null
              || now.wasteful()
              || System.nanoTime() - loadedAt >= reloadAfter.toNanos())) load(table);
      else if (covered) while (!savepoint.execute(status -> catchUp(slowRead))) Thread.onSpinWait();
      usable = covered && loaded != null;
    } catch (DataAccessException | TransactionException e) {
      usable = false;
      warn("Job vectors could not be loaded, trying again in a minute");
    } finally {
      refreshing.unlock();
    }
  }

  private void load(Meaning.Table table) {
    long start = System.nanoTime();
    var next =
        consistentRead.execute(
            status -> {
              long revision = slowRead.queryForObject(HIGHEST_SQL, Long.class);
              var state = new Loaded[] {Loaded.empty(revision)};
              // Small parts, so the memory never holds all rows twice.
              var part = new ArrayList<Change>();
              slowRead.query(
                  ALL_SQL,
                  (RowCallbackHandler)
                      rs -> {
                        part.add(new Change(rs.getLong(1), revision, rs.getBytes(2)));
                        if (part.size() < Loaded.BLOCK) return;
                        state[0] = state[0].with(part);
                        part.clear();
                      },
                  table.model,
                  table.recipe,
                  MAX_JOBS + 1);
              var all = state[0].with(part);
              return all.size() > MAX_JOBS ? null : all;
            });
    synchronized (this) {
      loaded = next;
    }
    loadedAt = System.nanoTime();
    if (next == null) warn("More than " + MAX_JOBS + " job vectors, match by meaning stays off");
    else
      LOG.info(
          "Loaded {} job vectors in {} ms",
          next.size(),
          Duration.ofNanos(System.nanoTime() - start).toMillis());
  }

  /** Number of jobs in memory. */
  int size() {
    var now = loaded;
    return now == null ? 0 : now.size();
  }

  private void warn(String message) {
    // One line per minute at most. Exceptions can contain SQL parameters.
    long now = System.nanoTime();
    if (now - warnedAt < Duration.ofMinutes(1).toNanos()) return;
    warnedAt = now;
    LOG.warn(message);
  }

  /** A null vector removes the job. */
  record Change(long job, long revision, byte[] vector) {}

  /**
   * Fixed state for readers. A newer state shares the filled blocks and only writes places that no
   * older state looks at.
   */
  static final class Loaded {
    private static final int BLOCK = 1_024;
    final long revision;
    private final long[] jobs;
    private final int[] places;
    private final byte[][] vectors;
    private final float[][] lengths;
    private final int used;

    private Loaded(
        long revision, long[] jobs, int[] places, byte[][] vectors, float[][] lengths, int used) {
      this.revision = revision;
      this.jobs = jobs;
      this.places = places;
      this.vectors = vectors;
      this.lengths = lengths;
      this.used = used;
    }

    static Loaded empty(long revision) {
      return new Loaded(revision, new long[0], new int[0], new byte[0][], new float[0][], 0);
    }

    int size() {
      return jobs.length;
    }

    /** Replaced vectors keep their old place until the next full load. */
    boolean wasteful() {
      return used > jobs.length + jobs.length / 2 + BLOCK;
    }

    /**
     * Adds what is newer than this state. Revisions appear in commit order, so everything up to
     * {@link #revision} is already in here. A slower search may still bring such older changes.
     */
    Loaded after(List<Change> changes) {
      var newer = changes.stream().filter(change -> change.revision > revision).toList();
      return newer.isEmpty() ? this : with(newer);
    }

    /** Callers take turns. Changes come in the order of their revisions. */
    Loaded with(List<Change> changes) {
      var place = new TreeMap<Long, Integer>();
      int next = used;
      long highest = revision;
      int blocks = (used + changes.size() + BLOCK - 1) / BLOCK;
      var nextVectors = Arrays.copyOf(vectors, Math.max(blocks, vectors.length));
      var nextLengths = Arrays.copyOf(lengths, nextVectors.length);
      for (var change : changes) {
        highest = Math.max(highest, change.revision);
        double length = change.vector == null ? 0 : length(change.vector);
        if (length == 0) {
          place.put(change.job, -1);
          continue;
        }
        int block = next / BLOCK;
        if (nextVectors[block] == null) {
          nextVectors[block] = new byte[BLOCK * Meaning.SIZE];
          nextLengths[block] = new float[BLOCK];
        }
        System.arraycopy(
            change.vector, 0, nextVectors[block], (next % BLOCK) * Meaning.SIZE, Meaning.SIZE);
        nextLengths[block][next % BLOCK] = (float) length;
        place.put(change.job, next++);
      }
      for (int i = 0; i < jobs.length; i++) place.putIfAbsent(jobs[i], places[i]);
      place.values().removeIf(value -> value < 0);
      var nextJobs = new long[place.size()];
      var nextPlaces = new int[place.size()];
      int i = 0;
      for (var entry : place.entrySet()) {
        nextJobs[i] = entry.getKey();
        nextPlaces[i++] = entry.getValue();
      }
      return new Loaded(highest, nextJobs, nextPlaces, nextVectors, nextLengths, next);
    }

    private static double length(byte[] vector) {
      if (vector.length != Meaning.SIZE) return 0;
      long square = 0;
      for (byte value : vector) square += value * value;
      return Math.sqrt(square);
    }

    /** NaN for a job without a vector. {@code profile} has length 1. */
    double cosine(long job, float[] profile) {
      int at = Arrays.binarySearch(jobs, job);
      if (at < 0) return Double.NaN;
      int place = places[at];
      byte[] block = vectors[place / BLOCK];
      int start = (place % BLOCK) * Meaning.SIZE;
      float dot = 0;
      for (int i = 0; i < Meaning.SIZE; i++) dot += profile[i] * block[start + i];
      return dot / lengths[place / BLOCK][place % BLOCK];
    }
  }
}
