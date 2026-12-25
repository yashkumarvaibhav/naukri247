package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.time.Instant;
import java.util.List;
import org.junit.jupiter.api.Test;

class BoundedCatalogTest {
  @Test
  void rowAndByteLimitsKeepTheSameNewestPrefixAndAnExactFitIsComplete() {
    var time = Instant.parse("2026-12-01T00:00:00Z");
    var rows = List.of("पुणे".repeat(80), "दिल्ली".repeat(80), "last");
    var one = OutageCatalog.bounded(rows.iterator(), time, time, 1, 8192);
    var bytes = OutageCatalog.bounded(rows.iterator(), time, time, 3, one.length);
    assertArrayEquals(one, bytes);
    var partial = Profiles.JSON.readTree(bytes);
    assertTrue(partial.path("partial").asBoolean());
    assertEquals(1, partial.path("jobCount").asInt());
    assertEquals(rows.getFirst(), partial.path("jobs").get(0).asText());
    var full = OutageCatalog.bounded(rows.iterator(), time, time, 3, 8192);
    assertArrayEquals(full, OutageCatalog.bounded(rows.iterator(), time, time, 3, full.length));
    assertFalse(Profiles.JSON.readTree(full).has("partial"));
    assertEquals(3, Profiles.JSON.readTree(full).path("jobs").size());
  }
}
