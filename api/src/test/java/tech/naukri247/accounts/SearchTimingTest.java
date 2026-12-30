package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import org.junit.jupiter.api.Test;

class SearchTimingTest {
  @Test
  void combinedUsesTheLargerAllowanceAndScalesOnlyTheFixedPart() {
    var timing = new SearchTiming(125, 100);
    assertEquals(50, timing.combinedLimit(400));
    assertEquals(60, timing.combinedLimit(500));
    assertEquals(61.8, timing.combinedLimit(515), 1e-9);
  }

  @Test
  void scalesOnlyOnSlowerMachines() {
    assertEquals(1, new SearchTiming(80, 100).factor());
    assertEquals(1, new SearchTiming(100, 100).factor());
    assertEquals(1.25, new SearchTiming(125, 100).factor());
    assertEquals(1.5, new SearchTiming(150, 100).factor());
  }

  @Test
  void rejectsUnusableMachines() {
    var timing = new SearchTiming(151, 100);
    assertEquals(1.5, timing.factor());
    var error = assertThrows(AssertionError.class, () -> timing.check("ready", 1, 1, 1500, true));
    assertTrue(error.getMessage().contains("machine is too slow to judge"));
  }

  @Test
  void preservesStrictAndInclusiveBoundariesWithoutRounding() {
    var timing = new SearchTiming(125, 100);
    timing.check("roles", 31, 31, 25, true);
    assertThrows(AssertionError.class, () -> timing.check("roles", 32, 32, 25, true));
    timing.check("judge", 25, 25, 20, true);
    assertThrows(AssertionError.class, () -> timing.check("meaning", 125, 125, 100, false));
    assertThrows(AssertionError.class, () -> timing.check("ordinary", 3750, 3750, 3000, false));
  }
}
