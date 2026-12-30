package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import org.junit.jupiter.api.Test;

class SearchTimingTest {
  @Test
  void scalesOnlyOnSlowerMachines() {
    assertEquals(1, new SearchTiming(80, 100).factor());
    assertEquals(1, new SearchTiming(100, 100).factor());
    assertEquals(1.25, new SearchTiming(125, 100).factor());
    assertEquals(1.5, new SearchTiming(150, 100).factor());
  }

  @Test
  void rejectsUnusableMachines() {
    var error = assertThrows(AssertionError.class, () -> new SearchTiming(151, 100).factor());
    assertTrue(error.getMessage().contains("machine is too slow to judge"));
  }
}
