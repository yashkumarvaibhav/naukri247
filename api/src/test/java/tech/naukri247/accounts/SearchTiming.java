package tech.naukri247.accounts;

import java.util.ArrayList;
import org.springframework.jdbc.core.JdbcTemplate;

record SearchTiming(double measured, double normal) {
  double factor() {
    return Math.clamp(measured / normal, 1, 1.5);
  }

  void check(String name, Object samples, double actual, int base, boolean inclusive) {
    double limit = base * factor();
    String message =
        "%s raw_ms=%s actual_ms=%s reference_ms=%s normal_ms=%s factor=%s limit_ms=%s%s"
            .formatted(
                name, samples, actual, measured, normal, factor(), inclusive ? "<=" : "<", limit);
    System.out.println(message);
    if (measured > normal * 1.5)
      throw new AssertionError("machine is too slow to judge: " + message);
    if (!(inclusive ? actual <= limit : actual < limit)) throw new AssertionError(message);
  }

  private static volatile long checksum;

  private static long javaWork() {
    long value = 17;
    for (int i = 0; i < 12_000_000; i++) {
      value = Long.rotateLeft(value * 31 + i, 13) ^ value;
    }
    return value;
  }

  static SearchTiming measure(JdbcTemplate db, String group) {
    var java = new ArrayList<Double>();
    var sql = new ArrayList<Double>();
    var totals = new ArrayList<Double>();
    for (int i = -2; i < 5; i++) {
      long start = System.nanoTime();
      checksum = javaWork();
      long split = System.nanoTime();
      long sum =
          db.queryForObject(
              "SELECT sum(i::bigint * i) FROM pg_catalog.generate_series(1, 200000) AS i",
              Long.class);
      long end = System.nanoTime();
      if (sum != 2_666_686_666_700_000L) throw new AssertionError(sum);
      if (i >= 0) {
        java.add((split - start) / 1e6);
        sql.add((end - split) / 1e6);
        totals.add((end - start) / 1e6);
      }
    }
    double median = totals.stream().sorted().toList().get(2);
    System.out.printf(
        "reference %s java_ms=%s sql_ms=%s totals_ms=%s median_ms=%s%n",
        group, java, sql, totals, median);
    // Calibration only. Keep every original limit until three runs are available.
    return new SearchTiming(median, median);
  }
}
