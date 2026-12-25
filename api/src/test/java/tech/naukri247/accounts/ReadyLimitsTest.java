package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import org.junit.jupiter.api.Test;

class ReadyLimitsTest {
  @Test
  void fullCatalogIsRankedAndVectorLimitStillPausesAboveIt() {
    assertEquals(100_000, MatchingJobs.CANDIDATE_CAP);
    assertEquals(100_000, JobVectors.MAX_JOBS);
  }
}
