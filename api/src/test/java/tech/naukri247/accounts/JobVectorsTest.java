package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.util.*;
import java.util.stream.LongStream;
import org.junit.jupiter.api.Test;

class JobVectorsTest {
  private static final float[] PROFILE = profile();

  private static float[] profile() {
    var unit = new float[Meaning.SIZE];
    Arrays.fill(unit, (float) (1 / Math.sqrt(Meaning.SIZE)));
    return unit;
  }

  private static JobVectors.Change change(long job, long revision, double cosine) {
    return new JobVectors.Change(job, revision, MeaningTest.jobVector(PROFILE, cosine));
  }

  @Test
  void changesReplaceAndRemoveJobsWithoutTouchingOlderStates() {
    var first =
        JobVectors.Loaded.empty(3)
            .with(List.of(change(20, 4, 0.8), change(10, 5, 0.6), change(30, 6, 0.4)));
    assertEquals(6, first.revision);
    assertEquals(3, first.size());
    assertEquals(0.6, first.cosine(10, PROFILE), 0.002);
    assertTrue(Double.isNaN(first.cosine(11, PROFILE)));

    var second =
        first.with(
            List.of(
                change(10, 7, 0.9),
                new JobVectors.Change(20, 8, null),
                change(5, 9, 0.5),
                new JobVectors.Change(77, 10, null),
                new JobVectors.Change(30, 11, new byte[10])));
    assertEquals(11, second.revision);
    assertEquals(2, second.size());
    assertEquals(0.9, second.cosine(10, PROFILE), 0.002);
    assertEquals(0.5, second.cosine(5, PROFILE), 0.002);
    for (long gone : new long[] {20, 30, 77})
      assertTrue(Double.isNaN(second.cosine(gone, PROFILE)));

    // A search that started with the first state still sees it unchanged.
    assertEquals(0.6, first.cosine(10, PROFILE), 0.002);
    assertEquals(0.8, first.cosine(20, PROFILE), 0.002);
    assertEquals(0.4, first.cosine(30, PROFILE), 0.002);

    // The last change of one job in a page counts.
    var third = second.with(List.of(change(10, 12, 0.1), change(10, 13, 0.2)));
    assertEquals(0.2, third.cosine(10, PROFILE), 0.002);
    assertEquals(2, third.size());
  }

  /**
   * Two searches read changes at the same time. The one with the older view of the database must
   * not bring back a vector that the other one has already replaced or removed.
   */
  @Test
  void aSlowerSearchCannotBringBackAnOlderVector() {
    var start = JobVectors.Loaded.empty(10).with(List.of(change(1, 11, 0.3), change(2, 12, 0.3)));
    var fast =
        start.after(List.of(new JobVectors.Change(1, 15, null), change(2, 16, 0.9)));
    var slow = fast.after(List.of(change(1, 13, 0.5), change(2, 14, 0.5)));
    assertSame(fast, slow);
    assertTrue(Double.isNaN(slow.cosine(1, PROFILE)));
    assertEquals(0.9, slow.cosine(2, PROFILE), 0.002);

    // Only the part that is really new counts.
    var mixed = fast.after(List.of(change(2, 16, 0.1), change(3, 17, 0.7)));
    assertEquals(17, mixed.revision);
    assertEquals(0.9, mixed.cosine(2, PROFILE), 0.002);
    assertEquals(0.7, mixed.cosine(3, PROFILE), 0.002);
  }

  @Test
  void replacedPlacesAskForAFreshLoadSoMemoryCannotGrowWithoutEnd() {
    var state = JobVectors.Loaded.empty(0);
    long revision = 0;
    for (int round = 0; round < 3; round++) {
      var changes = new ArrayList<JobVectors.Change>();
      for (long job = 0; job < 2_500; job++)
        changes.add(change(job, ++revision, 0.1 * (round + 1)));
      state = state.with(changes);
      assertEquals(2_500, state.size());
      assertEquals(round > 0, state.wasteful(), "round " + round);
    }
    assertEquals(0.3, state.cosine(2_499, PROFILE), 0.002);
    assertEquals(0.3, state.cosine(0, PROFILE), 0.002);
  }

  /** 20,000 jobs: the memory they hold and the time to score them once. */
  @Test
  void twentyThousandVectorsStaySmallAndFast() {
    long before = used();
    var state = JobVectors.Loaded.empty(0);
    var random = new Random(4);
    for (int part = 0; part < 20; part++) {
      long first = part * 1_000L;
      state =
          state.with(
              LongStream.range(first, first + 1_000)
                  .mapToObj(
                      job -> {
                        var vector = new byte[Meaning.SIZE];
                        random.nextBytes(vector);
                        return new JobVectors.Change(job, job + 1, vector);
                      })
                  .toList());
    }
    long held = used() - before;
    assertEquals(20_000, state.size());
    var points = new JobVectors.Points(MeaningTest.RULE, PROFILE, state);
    long best = Long.MAX_VALUE;
    int sum = 0;
    for (int round = 0; round < 20; round++) {
      long start = System.nanoTime();
      for (long job = 0; job < 20_000; job++) sum += points.of(job);
      best = Math.min(best, System.nanoTime() - start);
    }
    System.out.printf(
        "MEANING 20,000 vectors in memory: %.1f MB, all points once: %.1f ms (%d)%n",
        held / 1e6, best / 1e6, sum);
    assertTrue(held < 12_000_000, "held " + held);
    assertTrue(best < 50_000_000, "took " + best);
  }

  static long used() {
    var runtime = Runtime.getRuntime();
    long used = Long.MAX_VALUE;
    for (int i = 0; i < 4; i++) {
      System.gc();
      used = Math.min(used, runtime.totalMemory() - runtime.freeMemory());
    }
    return used;
  }
}
