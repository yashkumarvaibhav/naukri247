package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.nio.file.Files;
import java.nio.file.Path;
import java.sql.Connection;
import java.sql.ResultSet;
import java.sql.SQLException;
import java.sql.Statement;
import java.time.Instant;
import java.time.OffsetDateTime;
import java.util.Collections;
import java.util.List;
import java.util.Locale;
import java.util.function.Supplier;
import org.springframework.jdbc.core.JdbcTemplate;

/** Replay the captured ordinary command only after the original workloads and gates. */
record CandidateTransferProbe(
    JdbcTemplate db,
    MatchingJobsRead read,
    MatchingJobsRead.Where where,
    String sql,
    long user,
    List<Long> ids) {
  private static final int LIMIT = MatchingJobs.CANDIDATE_CAP + 1;
  static final String SCAN = "FROM jobs.published_matching_jobs) visible";
  private static final String CLOCK = "SELECT statement_timestamp()";

  void measure(Statement fixture, Supplier<MatchingJobs.Page> search) throws Exception {
    var out = new StringBuilder();
    try {
      measureSize(fixture, 2049, out);
      service(search, out);
      // Restore only the synthetic additions. Keep the identical jobs and original sources.
      assertEquals(
          98304,
          fixture.executeUpdate(
              """
              DELETE FROM jobs.job_sources s USING jobs.boards b
              WHERE s.board_id=b.id AND b.token='mixed-'||(s.job_id%2048)
                AND s.job_id BETWEEN 100001 AND 198304
              """));
      assertEquals(
          2048,
          fixture.executeUpdate(
              "DELETE FROM jobs.boards WHERE token=tenant AND token LIKE 'mixed-%'"));
      fixture.execute("VACUUM jobs.job_sources, jobs.boards, jobs.ready_matching");
      JobSeed.analyzePublishedJobs(fixture.getConnection());
      measureSize(fixture, 1, out);
      service(search, out);
    } finally {
      Files.writeString(Path.of("target/surefire-reports/publication-transfer.txt"), out);
    }
  }

  // Partition a single real first page at a time. Do not subtract clocks from other runs.
  private void service(Supplier<MatchingJobs.Page> search, StringBuilder out) {
    for (int sample = 0; sample < 2; sample++) {
      try (var mark = SqlGate.timestamp(CLOCK, false);
          var marked = SqlGate.timestamp(CLOCK, true);
          var query = SqlGate.timestamp(SCAN, false);
          var fetched = SqlGate.timestamp(SCAN, true);
          var seek = SqlGate.timestamp("WITH ORDINALITY AS ranked(id, ord)", false)) {
        long start = System.nanoTime();
        var page = search.get();
        long end = System.nanoTime();
        assertEquals(sql, query.statement());
        assertEquals(ids.size(), page.snapshotCount());
        assertEquals(Jobs.PAGE, page.jobs().size());
        assertFalse(page.narrowed());
        assertNotNull(page.next());
        out.append(
            String.format(
                Locale.ROOT,
                "service_ms total=%.3f before=%.3f clock=%.3f setup=%.3f"
                    + " execute=%.3f through_rank=%.3f page=%.3f%n",
                ms(end - start),
                ms(mark.mark() - start),
                ms(marked.mark() - mark.mark()),
                ms(query.mark() - marked.mark()),
                ms(fetched.mark() - query.mark()),
                ms(seek.mark() - fetched.mark()),
                ms(end - seek.mark())));
      }
    }
  }

  private record Key(long id, Instant posted) {}

  private void measureSize(Statement fixture, int boards, StringBuilder out) throws Exception {
    try (var counts =
        fixture.executeQuery(
            """
            SELECT count(*), (SELECT count(*) FROM jobs.job_sources),
              count(*) FILTER (WHERE company_id=(SELECT company_id FROM jobs.jobs WHERE id=100001))
            FROM jobs.boards
            """)) {
      assertTrue(counts.next());
      assertEquals(boards, counts.getInt(3));
      out.append("boards=")
          .append(counts.getLong(1))
          .append(" sources=")
          .append(counts.getLong(2))
          .append('\n');
    }
    var keys =
        db.query(
            "SELECT id,posting FROM " + Publication.PROJECTION + Publication.ORDER,
            (rs, n) -> new Key(rs.getLong(1), posted(rs)));
    assertEquals(100_000, keys.size());
    assertEquals(ids, keys.stream().map(Key::id).toList());
    for (int round = 1; round <= 3; round++) {
      out.append("round=").append(round).append('\n');
      String clock = actual(keys, out);
      try (var c = db.getDataSource().getConnection()) {
        c.setTransactionIsolation(Connection.TRANSACTION_REPEATABLE_READ);
        c.setReadOnly(true);
        c.setAutoCommit(false);
        try (var s = c.createStatement()) {
          out.append("snapshot clock plan\n");
          try (var plan = s.executeQuery("EXPLAIN (ANALYZE, BUFFERS, TIMING OFF) " + clock)) {
            while (plan.next()) out.append(plan.getString(1)).append('\n');
          }
          s.execute("SET LOCAL enable_nestloop = off");
          s.execute("SET LOCAL enable_mergejoin = off");
          s.execute("SET LOCAL naukri247.broad_candidates = 'on'");
          explain(c, out, "TIMING OFF");
          for (boolean decode : round == 2 ? List.of(true, false) : List.of(false, true)) {
            stream(c, out, keys, decode);
          }
          if (round == 3) {
            explain(c, out, "TIMING ON, SERIALIZE TEXT");
            widths(c, out, keys);
          }
        } finally {
          c.rollback();
        }
      }
    }
  }

  private static Instant posted(ResultSet rows) throws SQLException {
    var value = rows.getObject("posting", OffsetDateTime.class);
    return value == null ? null : value.toInstant();
  }

  // A real scan, including transaction, watermark and Spring callbacks. The execute interval
  // ends when JDBC returns its first block. The tail still includes all later fetches.
  private String actual(List<Key> keys, StringBuilder out) {
    try (var mark = SqlGate.timestamp(CLOCK, false);
        var marked = SqlGate.timestamp(CLOCK, true);
        var query = SqlGate.timestamp(SCAN, false);
        var fetched = SqlGate.timestamp(SCAN, true)) {
      int[] count = {0};
      long start = System.nanoTime();
      var batch =
          read.candidates(
              where,
              LIMIT - 1,
              false,
              (job, text) -> {
                var key = keys.get(count[0]++);
                assertEquals(key.id(), job.id());
                assertEquals(key.posted(), job.postedAt());
              });
      long end = System.nanoTime();
      assertEquals(sql, query.statement());
      assertEquals(Collections.max(ids), batch.seenThrough().highestId());
      assertFalse(batch.narrowed());
      assertEquals(keys.size(), count[0]);
      out.append(
          String.format(
              Locale.ROOT,
              "actual_ms total=%.3f before=%.3f clock=%.3f setup=%.3f execute=%.3f tail=%.3f%n",
              ms(end - start),
              ms(mark.mark() - start),
              ms(marked.mark() - mark.mark()),
              ms(query.mark() - marked.mark()),
              ms(fetched.mark() - query.mark()),
              ms(end - fetched.mark())));
      assertEquals(CLOCK, mark.statement());
      return mark.statement();
    }
  }

  private void explain(Connection c, StringBuilder out, String options) throws Exception {
    out.append("explain ").append(options).append('\n');
    try (var ps = c.prepareStatement("EXPLAIN (ANALYZE, BUFFERS, " + options + ") " + sql)) {
      ps.setLong(1, user);
      ps.setInt(2, LIMIT);
      try (var plan = ps.executeQuery()) {
        while (plan.next()) out.append(plan.getString(1)).append('\n');
      }
    }
  }

  // Bind the real private mapper and a fresh per-scan array cache once, outside the clock.
  // Fail on a signature change rather than timing a second implementation of the decoder.
  private static MethodHandle decoder() throws Exception {
    var lookup = MethodHandles.privateLookupIn(MatchingJobsRead.class, MethodHandles.lookup());
    var cache = lookup.findClass(MatchingJobsRead.class.getName() + "$CandidateArrays");
    var reader = lookup.findClass(MatchingJobsRead.class.getName() + "$ArrayReader");
    var type =
        MethodType.methodType(Matching.JobOpening.class, ResultSet.class, boolean.class, reader);
    var opening = lookup.findStatic(MatchingJobsRead.class, "opening", type);
    try {
      var arrays = lookup.findConstructor(cache, MethodType.methodType(void.class)).invoke();
      return MethodHandles.insertArguments(opening, 1, false, arrays);
    } catch (Throwable failure) {
      throw new AssertionError(failure);
    }
  }

  private void stream(Connection c, StringBuilder out, List<Key> keys, boolean decode)
      throws Exception {
    var mapper = decoder();
    try (var ps = c.prepareStatement(sql)) {
      ps.setLong(1, user);
      ps.setInt(2, LIMIT);
      ps.setFetchSize(1024);
      ps.setQueryTimeout(3);
      long next = 0, mapping = 0;
      int n = 0;
      long start = System.nanoTime();
      try (var rows = ps.executeQuery()) {
        long fetched = System.nanoTime();
        while (true) {
          long before = System.nanoTime();
          boolean more = rows.next();
          long after = System.nanoTime();
          next += after - before;
          if (!more) break;
          var key = keys.get(n++);
          if (decode) {
            Matching.JobOpening job;
            long begin = System.nanoTime();
            try {
              job = (Matching.JobOpening) mapper.invokeExact(rows);
            } catch (Throwable failure) {
              throw new AssertionError(failure);
            }
            mapping += System.nanoTime() - begin;
            assertEquals(key.id(), job.id());
            assertEquals(key.posted(), job.postedAt());
          } else {
            assertEquals(key.id(), rows.getLong(1));
          }
        }
        long end = System.nanoTime();
        assertEquals(keys.size(), n);
        out.append(
            String.format(
                Locale.ROOT,
                "%s_ms total=%.3f execute=%.3f next=%.3f mapper=%.3f rest=%.3f rows=%d%n",
                decode ? "mapped" : "drain",
                ms(end - start),
                ms(fetched - start),
                ms(next),
                ms(mapping),
                ms(end - fetched - next - mapping),
                n));
      }
    }
  }

  private static double ms(long nanos) {
    return nanos / 1e6;
  }

  // Separate pass. No bytea in this projection. Count returned field bytes and DataRow
  // framing (type, length, column count and one length per field, including nulls).
  private void widths(Connection c, StringBuilder out, List<Key> keys) throws Exception {
    try (var ps =
        c.prepareStatement(
            "SELECT count(*), min(w), avg(w), max(w) FROM (SELECT pg_column_size(q) AS w FROM ("
                + sql
                + ") q) sizes")) {
      ps.setLong(1, user);
      ps.setInt(2, LIMIT);
      try (var rows = ps.executeQuery()) {
        assertTrue(rows.next());
        assertEquals(keys.size(), rows.getInt(1));
        out.append(
            String.format(
                Locale.ROOT,
                "record_bytes min=%d mean=%.3f max=%d%n",
                rows.getInt(2),
                rows.getDouble(3),
                rows.getInt(4)));
      }
    }
    try (var ps = c.prepareStatement(sql)) {
      ps.setLong(1, user);
      ps.setInt(2, LIMIT);
      ps.setFetchSize(1024);
      ps.setQueryTimeout(3);
      try (var rows = ps.executeQuery()) {
        int columns = rows.getMetaData().getColumnCount();
        long[] bytes = new long[columns];
        int n = 0, min = Integer.MAX_VALUE, max = 0;
        long total = 0;
        while (rows.next()) {
          var key = keys.get(n++);
          assertEquals(key.id(), rows.getLong(1));
          assertEquals(key.posted(), posted(rows));
          int width = 0;
          for (int i = 0; i < columns; i++) {
            byte[] value = rows.getBytes(i + 1);
            if (value != null) {
              bytes[i] += value.length;
              width += value.length;
            }
          }
          total += width;
          min = Math.min(min, width);
          max = Math.max(max, width);
        }
        assertEquals(keys.size(), n);
        long framed = total + (7L + 4L * columns) * n;
        out.append(
            String.format(
                Locale.ROOT,
                "payload_bytes total=%d min=%d mean=%.3f max=%d data_rows=%d columns=%d%n",
                total,
                min,
                (double) total / n,
                max,
                framed,
                columns));
        for (int i = 0; i < columns; i++) {
          out.append(rows.getMetaData().getColumnLabel(i + 1))
              .append('=')
              .append(bytes[i])
              .append('\n');
        }
      }
    }
  }
}
