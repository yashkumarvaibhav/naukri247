package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.nio.charset.StandardCharsets;
import java.time.Duration;
import java.time.Instant;
import java.util.Base64;
import java.util.HashSet;
import org.junit.jupiter.api.Test;

/** The key in a job alert's link: unreadable, unchangeable and good for 60 days. */
class AlertLinksTest {
  private static final long ACCOUNT = 1234567890123L;
  private final AccountIntegrationTest.TestClock clock = new AccountIntegrationTest.TestClock();
  private final AlertLinks links = links("synthetic-test-pepper-0000000000000000");

  private AlertLinks links(String pepper) {
    return new AlertLinks(
        new Crypto(RecordedProvider.settings("NAUKRI247_AUTH_PEPPER", pepper)), clock);
  }

  @Test
  void aLinkWorksForSixtyDaysAndNotLonger() {
    clock.instant = Instant.parse("2026-12-25T06:00:00Z");
    String link = links.create(ACCOUNT);
    assertEquals(ACCOUNT, links.read(link));
    assertEquals(ACCOUNT, links.read(link), "a second use");
    clock.advance(Duration.ofDays(60).minusSeconds(1));
    assertEquals(ACCOUNT, links.read(link));
    clock.advance(Duration.ofSeconds(1));
    assertNull(links.read(link));
  }

  @Test
  void everyChangedCharacterAndEveryForeignKeyIsRefused() {
    String link = links.create(ACCOUNT);
    for (int i = 0; i < link.length(); i++) {
      char other = link.charAt(i) == 'A' ? 'B' : 'A';
      assertNull(links.read(link.substring(0, i) + other + link.substring(i + 1)), "at " + i);
    }
    assertNull(links("another-test-pepper-000000000000000000").read(link));
    for (String bad :
        new String[] {
          null,
          "",
          "A".repeat(60),
          link + "A",
          link.substring(1),
          link + "=",
          " " + link,
          "1234567890123"
        }) assertNull(links.read(bad));
  }

  @Test
  void aLinkSaysNothingAboutThePerson() {
    var seen = new HashSet<String>();
    for (int i = 0; i < 100; i++) {
      String link = links.create(ACCOUNT);
      assertTrue(link.matches("[A-Za-z0-9_-]{60}"));
      assertTrue(seen.add(link), "the same person gets a new link each time");
      String raw = new String(Base64.getUrlDecoder().decode(link), StandardCharsets.ISO_8859_1);
      assertFalse(link.contains(Long.toString(ACCOUNT)));
      assertFalse(raw.contains(Long.toString(ACCOUNT)));
      assertFalse(
          raw.contains(
              new String(
                  java.nio.ByteBuffer.allocate(8).putLong(ACCOUNT).array(),
                  StandardCharsets.ISO_8859_1)));
    }
  }
}
