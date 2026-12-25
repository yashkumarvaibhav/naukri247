package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.time.*;
import org.junit.jupiter.api.Test;

class MatchingSnapshotsTest {
  private final MatchingJobs.Snapshots snapshots = new MatchingJobs.Snapshots();
  private final Instant now = Instant.parse("2026-12-02T00:00:00Z");

  @Test
  void evictsOldestAccountSnapshotWithoutReplacingAnotherAccountsSnapshot() {
    put("other", 2);
    for (int i = 0; i <= MatchingJobs.SNAPSHOTS_PER_USER; i++) put("owner" + i, 1);

    expired("owner0", now);
    assertEquals(1, snapshots.get("owner1", now).user());
    assertEquals(2, snapshots.get("other", now).user());
  }

  @Test
  void enforcesGlobalBoundAndExpiresAtTheOriginalDeadline() {
    for (int i = 0; i <= MatchingJobs.MAX_SNAPSHOTS; i++) put("search" + i, i);

    expired("search0", now);
    assertEquals(1, snapshots.get("search1", now.plus(MatchingJobs.TTL).minusSeconds(1)).user());
    expired("search1", now.plus(MatchingJobs.TTL));
  }

  private void put(String key, long user) {
    snapshots.put(
        key,
        new MatchingJobs.Snapshot(
            user,
            1,
            "synthetic",
            LocalDate.ofInstant(now, ZoneOffset.UTC),
            new MatchingJobsRead.Watermark(now.atOffset(ZoneOffset.UTC), 42),
            now,
            new long[] {42},
            new byte[] {75},
            new byte[] {1},
            null,
            null,
            false,
            false),
        now);
  }

  private void expired(String key, Instant at) {
    var failure = assertThrows(ApiError.class, () -> snapshots.get(key, at));
    assertEquals(410, failure.status);
    assertEquals("matching_snapshot_expired", failure.code);
  }
}
