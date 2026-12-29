package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.util.ArrayList;
import java.util.Locale;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.jdbc.core.RowCallbackHandler;
import org.springframework.test.util.ReflectionTestUtils;
import org.springframework.transaction.support.TransactionTemplate;

/** Time the diagnostic reader's callback with the production SQL, decoder and fetch size. */
final class ScoreQueryClock extends JdbcTemplate {
  private long query, first, callbacks, entered, decode, score;
  private int rows;
  private String statement;
  private final TransactionTemplate snapshot;

  ScoreQueryClock(MatchingJobsRead diagnostic) {
    var original = (JdbcTemplate) ReflectionTestUtils.getField(diagnostic, "read");
    assertNotNull(original);
    snapshot = (TransactionTemplate) ReflectionTestUtils.getField(diagnostic, "snapshotRead");
    setDataSource(original.getDataSource());
    setFetchSize(original.getFetchSize());
    setQueryTimeout(original.getQueryTimeout());
    ReflectionTestUtils.setField(diagnostic, "read", this);
  }

  @Override
  public void query(String sql, RowCallbackHandler handler, Object... args) {
    assertTrue(sql.contains("JOIN publication_keys"));
    statement = sql;
    rows = 0;
    callbacks = decode = score = 0;
    long start = System.nanoTime();
    super.query(
        sql,
        (RowCallbackHandler)
            rs -> {
              entered = System.nanoTime();
              if (rows++ == 0) first = entered - start;
              handler.processRow(rs);
              callbacks += System.nanoTime() - entered;
            },
        args);
    query = System.nanoTime() - start;
  }

  void add(MatchingJobs.Ranking ranking, Matching.JobOpening opening, long text) {
    long decoded = System.nanoTime();
    ranking.add(opening, text);
    score += System.nanoTime() - decoded;
    decode += decoded - entered;
  }

  void report(int round, int limit, long scan, long sort, long page, long rescore) {
    assertEquals(limit + 1, rows);
    long fetch = query - first - callbacks;
    long other = scan - query + callbacks - decode - score;
    System.out.printf(
        Locale.ROOT,
        "SCORE COST round=%d on=%b ms scan=%.3f first=%.3f fetch=%.3f decode=%.3f"
            + " score=%.3f other=%.3f sort=%.3f page=%.3f rescore=%.3f%n",
        round,
        round % 2 == 1,
        scan / 1e6,
        first / 1e6,
        fetch / 1e6,
        decode / 1e6,
        score / 1e6,
        other / 1e6,
        sort / 1e6,
        page / 1e6,
        rescore / 1e6);
  }

  // Separate execution. PostgreSQL includes text output conversion but sends no candidate rows.
  // Report only aggregate plan facts, never the statement, predicate values or bound arguments.
  void explain(int round, MatchingJobsRead.Where filters, int limit) {
    var args = new ArrayList<>(filters.args);
    args.add(limit + 1);
    var lines =
        snapshot.execute(
            status -> {
              execute("SET LOCAL enable_nestloop = off");
              execute("SET LOCAL enable_mergejoin = off");
              return queryForList(
                  "EXPLAIN (ANALYZE, BUFFERS, TIMING OFF, SERIALIZE TEXT) " + statement,
                  String.class,
                  args.toArray());
            });
    assertTrue(lines.stream().anyMatch(line -> line.startsWith("Execution Time:")));
    var metrics =
        lines.stream()
            .map(String::strip)
            .filter(
                line ->
                    line.startsWith("Execution Time:")
                        || line.startsWith("Planning Time:")
                        || line.startsWith("Serialization:")
                        || line.startsWith("Sort Method:"))
            .toList();
    System.out.printf(
        "SCORE PLAN round=%d on=%b rolesScan=%b %s%n",
        round,
        filters.combined,
        lines.stream().anyMatch(line -> line.contains(" on job_roles ")),
        metrics);
  }
}
