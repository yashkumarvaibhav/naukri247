package tech.naukri247.accounts;

import java.util.ArrayList;
import java.util.Collections;
import java.util.List;
import org.springframework.jdbc.core.JdbcTemplate;

record SearchTiming(double measured, double normal) {
  // Median of three Actions run medians. See docs/reports/posting-dates-candidate.md.
  private static final double NORMAL_MS = 43.969765;

  double combinedLimit(long fastestOff) {
    return Math.max(40 * factor(), fastestOff * 0.12);
  }

  double factor() {
    return Math.clamp(measured / normal, 1, 1.5);
  }

  void check(String name, Object samples, double actual, int base, boolean inclusive) {
    checkLimit(name, samples, actual, base * factor(), inclusive);
  }

  void checkCombined(List<Long> off, List<Long> on) {
    long fastestOff = Collections.min(off);
    long extra = Collections.min(on) - fastestOff;
    checkLimit("combined", List.of(off, on), extra, combinedLimit(fastestOff), true);
  }

  private void checkLimit(
      String name, Object samples, double actual, double limit, boolean inclusive) {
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
    return new SearchTiming(median, NORMAL_MS);
  }
}
