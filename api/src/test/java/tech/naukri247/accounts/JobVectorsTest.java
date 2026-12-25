package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.lang.management.ManagementFactory;
import java.util.*;
import java.util.stream.LongStream;
import org.junit.jupiter.api.Test;

class JobVectorsTest {
  private static final int MANY = JobVectors.MAX_JOBS;
  private static final float[] PROFILE = profile();

  private static float[] profile() {
    var unit = new float[Meaning.SIZE];
    Arrays.fill(unit, (float) (1 / Math.sqrt(Meaning.SIZE)));
    return unit;
  }

  /** Every job has text version 1 unless a test says otherwise. */
  private static JobVectors.Change change(long job, long revision, double cosine) {
    return new JobVectors.Change(job, 1, MeaningTest.jobVector(PROFILE, cosine), revision);
  }

  private static JobVectors.Change gone(long job, long revision) {
    return new JobVectors.Change(job, 1, null, revision);
  }

  /** Cheap vectors for tests with many jobs. */
  private static List<JobVectors.Change> plain(long first, int count, long revision) {
    return LongStream.range(first, first + count)
        .mapToObj(
            job -> {
              var vector = new byte[Meaning.SIZE];
              Arrays.fill(vector, (byte) (1 + (job + revision) % 100));
              return new JobVectors.Change(job, 1, vector, revision);
            })
        .toList();
  }

  private static JobVectors.Loaded loaded(int jobs) {
    var state = JobVectors.Loaded.empty(0);
    for (int first = 0; first < jobs; first += 1_000)
      state = state.with(plain(first, Math.min(1_000, jobs - first), 1), MANY);
    return state;
  }

  @Test
  void changesReplaceAndRemoveJobsWithoutTouchingOlderStates() {
    var first =
        JobVectors.Loaded.empty(3)
            .with(List.of(change(20, 4, 0.8), change(10, 5, 0.6), change(30, 6, 0.4)), MANY);
    assertEquals(6, first.revision);
    assertEquals(3, first.size());
    assertEquals(0.6, first.cosine(10, 1, PROFILE), 0.002);
    assertTrue(Double.isNaN(first.cosine(11, 1, PROFILE)));

    var second =
        first.with(
            List.of(
                change(10, 7, 0.9),
                gone(20, 8),
                change(5, 9, 0.5),
                gone(77, 10),
                new JobVectors.Change(30, 1, new byte[10], 11),
                change(40, 12, 0.7)),
            MANY);
    assertEquals(12, second.revision);
    assertEquals(3, second.size());
    assertEquals(0.9, second.cosine(10, 1, PROFILE), 0.002);
    assertEquals(0.5, second.cosine(5, 1, PROFILE), 0.002);
    assertEquals(0.7, second.cosine(40, 1, PROFILE), 0.002);
    for (long gone : new long[] {20, 30, 77})
      assertTrue(Double.isNaN(second.cosine(gone, 1, PROFILE)));

    // A search that started with the first state still sees it unchanged.
    assertEquals(0.6, first.cosine(10, 1, PROFILE), 0.002);
    assertEquals(0.8, first.cosine(20, 1, PROFILE), 0.002);
    assertEquals(0.4, first.cosine(30, 1, PROFILE), 0.002);

    // The last change of one job counts, and no change gives the same state.
    var third = second.with(List.of(change(10, 13, 0.1), change(10, 14, 0.2)), MANY);
    assertEquals(0.2, third.cosine(10, 1, PROFILE), 0.002);
    assertEquals(3, third.size());
    assertSame(third, third.with(List.of(), MANY));
  }

  @Test
  void aVectorCountsOnlyForTheTextItWasMadeFrom() {
    var vector = MeaningTest.jobVector(PROFILE, 0.81);
    var state =
        JobVectors.Loaded.empty(0).with(List.of(new JobVectors.Change(1, 500, vector, 1)), MANY);
    var points = new JobVectors.Points(MeaningTest.RULE, PROFILE, state);
    assertEquals(10, points.of(1, 500));
    assertEquals(0, points.of(1, 501));
    assertEquals(0, points.of(1, 0));
    assertEquals(0, points.of(2, 500));
  }

  @Test
  void noStateHoldsMoreJobsOrPlacesThanTheLimit() {
    var state = loaded(MANY - 100);
    assertNull(state.with(plain(100_000, 2_000, 2), MANY), "above limit");
    assertNull(state.with(plain(100_000, 101, 2), MANY), "one above limit");
    assertEquals(MANY, state.with(plain(100_000, 100, 2), MANY).size());

    // The same jobs with new vectors are fine for any number of rounds.
    for (int round = 0; round < 30; round++) {
      state = state.with(plain(round * 1_000, 2_000, 3 + round), MANY);
      assertEquals(MANY - 100, state.size());
      assertTrue(state.used() <= MANY, "places " + state.used());
    }
    var small = loaded(2_500);
    for (int round = 0; round < 30; round++) {
      small = small.with(plain(0, 2_500, 3 + round), MANY);
      assertTrue(small.used() <= 2_500 + 1_250 + JobVectors.Loaded.BLOCK, "used " + small.used());
    }
    // Every job kept its own newest vector when the places were tidied up.
    assertEquals(2_500, small.size());
    for (long job : new long[] {0, 1, 1_023, 1_024, 2_499}) {
      var expected = JobVectors.Loaded.empty(0).with(plain(job, 1, 32), MANY);
      assertEquals(expected.cosine(job, 1, PROFILE), small.cosine(job, 1, PROFILE), 1e-6);
    }
  }

  /** One changed row must not cost a copy of the vectors or a tree with 20,000 boxed numbers. */
  @Test
  void oneChangedRowIsCheap() {
    var state = loaded(20_000);
    var change = List.of(change(777, 2, 0.5));
    state.with(change, MANY);
    var threads = (com.sun.management.ThreadMXBean) ManagementFactory.getThreadMXBean();
    long before = threads.getCurrentThreadAllocatedBytes();
    long start = System.nanoTime();
    var next = state.with(change, MANY);
    long took = System.nanoTime() - start;
    long allocated = threads.getCurrentThreadAllocatedBytes() - before;
    assertEquals(0.5, next.cosine(777, 1, PROFILE), 0.002);
    System.out.printf(
        "MEANING one changed row among 20,000: %.2f ms, %,d KB allocated%n",
        took / 1e6, allocated / 1_000);
    assertTrue(allocated < 2_000_000, "allocated " + allocated);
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
                        return new JobVectors.Change(job, job * 7, vector, job + 1);
                      })
                  .toList(),
              MANY);
    }
    long held = used() - before;
    assertEquals(20_000, state.size());
    var points = new JobVectors.Points(MeaningTest.RULE, PROFILE, state);
    long best = Long.MAX_VALUE;
    int sum = 0;
    for (int round = 0; round < 20; round++) {
      long start = System.nanoTime();
      for (long job = 0; job < 20_000; job++) sum += points.of(job, job * 7);
      best = Math.min(best, System.nanoTime() - start);
    }
    System.out.printf(
        "MEANING 20,000 vectors in memory: %.1f MB, all points once: %.1f ms (%d)%n",
        held / 1e6, best / 1e6, sum);
    assertNotEquals(0, sum);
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
