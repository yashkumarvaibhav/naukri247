package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.util.List;
import org.junit.jupiter.api.Test;
import tools.jackson.databind.json.JsonMapper;

class PublicationCalendarTest {
  private static final JsonMapper JSON = JsonMapper.builder().build();
  private static final String BEFORE = "2026-11-30T18:29:59Z";
  private static final String AFTER = "2026-11-30T18:30:00Z";

  private static void check(String precision, String value, boolean rounded, String posted) {
    var evidence = new Publication("posted", "datePosted", value, precision, rounded);
    OutageCatalog.validatePublication(JSON.valueToTree(evidence), JSON.valueToTree(posted));
  }

  @Test
  void literalAndRelativePeriodsNeverSupplyAnInstant() {
    for (boolean approximate : List.of(true, false)) {
      check("year", "2026", approximate, null);
      check("month", "2026-11", approximate, null);
      assertThrows(RuntimeException.class, () -> check("year", "2026", approximate, BEFORE));
      assertThrows(RuntimeException.class, () -> check("month", "2026-11", approximate, BEFORE));
      for (String bad : List.of("2026-13", "0000-01", "2026-1", "2026-11-01", "+10000-01"))
        assertThrows(RuntimeException.class, () -> check("month", bad, approximate, null));
      for (String bad : List.of("0", "0000", "+10000", "26", "2026-11"))
        assertThrows(RuntimeException.class, () -> check("year", bad, approximate, null));
    }
    check("week", "2026-11-30", true, null);
    assertThrows(RuntimeException.class, () -> check("week", "2026-11-30", false, BEFORE));
    assertThrows(RuntimeException.class, () -> check("unknown", "2026-11-30", true, null));
    assertThrows(RuntimeException.class, () -> check("instant", "2026-11-30", true, null));
    assertThrows(RuntimeException.class, () -> check("day", "2026-02-29", true, null));
  }

  @Test
  void instantAndLegacyCrossIndiaMidnightButWrittenDaysDoNotShift() {
    for (String precision : List.of("instant", "unknown", "day")) {
      check(precision, "2026-11-30", false, BEFORE);
      assertThrows(RuntimeException.class, () -> check(precision, "2026-12-01", false, BEFORE));
      boolean literal = precision.equals("day");
      check(precision, literal ? "2026-11-30" : "2026-12-01", false, AFTER);
      String wrong = literal ? "2026-12-01" : "2026-11-30";
      assertThrows(RuntimeException.class, () -> check(precision, wrong, false, AFTER));
      assertThrows(RuntimeException.class, () -> check(precision, "2026-11-30", false, null));
    }
  }
}
