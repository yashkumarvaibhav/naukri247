package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.time.*;
import org.junit.jupiter.api.Test;

class ReadyLimitsTest {
  @Test
  void fullCatalogFitsBothLimits() {
    assertEquals(100_000, MatchingJobs.CANDIDATE_CAP);
    assertEquals(100_000, JobVectors.MAX_JOBS);
  }

  @Test
  void largeListsShareTheSameEntryBudgetAsSmallOnes() {
    var now = Instant.now();
    var cache = new MatchingJobs.Snapshots();
    int rows = MatchingJobs.CANDIDATE_CAP;
    int full = MatchingJobs.Snapshots.MAX_ENTRIES / rows;
    for (int i = 0; i <= full; i++) {
      var snapshot =
          new MatchingJobs.Snapshot(
              i,
              1,
              "test",
              LocalDate.now(),
              new MatchingJobsRead.Watermark(now.atOffset(ZoneOffset.UTC), 1),
              now,
              new long[rows],
              new byte[rows],
              new byte[rows],
              null,
              null,
              false,
              false);
      cache.put("key" + i, snapshot, now);
    }
    assertEquals(410, assertThrows(ApiError.class, () -> cache.get("key0", now)).status);
    for (int i = 1; i <= full; i++) assertEquals(rows, cache.get("key" + i, now).ids().length);
  }
}
