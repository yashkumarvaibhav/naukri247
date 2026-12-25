package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.time.LocalDate;
import java.util.List;
import org.junit.jupiter.api.Test;
import org.springframework.mock.env.MockEnvironment;

class RoleLabelsTest {
  private final ProfileCatalog catalog = new ProfileCatalog();
  private final MockEnvironment env = new MockEnvironment();
  private final RoleLabels labels = new RoleLabels(catalog, env);
  private final Matching matching = new Matching(catalog, labels);

  @Test
  void onlyOnEnablesReads() {
    assertFalse(labels.enabled());
    for (String value : List.of("", "true", "1", "off", "ON", "on")) {
      env.setProperty("NAUKRI247_READ_ROLES", value);
      assertEquals(value.equals("on"), new RoleLabels(catalog, env).enabled());
    }
  }

  private Matching.Result match(String target, String... job) {
    var search =
        Matching.SearchQuery.builder()
            .asOf(LocalDate.of(2026, 12, 25))
            .roles(target.isEmpty() ? List.of() : List.of(target))
            .build();
    var opening = Matching.JobOpening.builder().id(1).subdomains(List.of(job)).build();
    return matching.evaluate(null, search, opening);
  }

  @Test
  void onlyFullStackAndItsTwoNeighborsMatchInBothDirections() {
    assertFalse(match("backend", "full_stack").passesFilters());
    labels.use(true);
    for (String side : List.of("backend", "frontend")) {
      assertEquals(500, match(side, "full_stack").components().role());
      assertEquals(500, match("full_stack", side).components().role());
      assertEquals(750, match(side, side, "full_stack").components().role());
      assertEquals(250, match(side, "full_stack", "security").components().role());
    }
    assertEquals(
        "Full stack is close to your Backend role.",
        match("backend", "full_stack").reasons().role());
    assertEquals(
        "Frontend is close to your Full stack role.",
        match("full_stack", "frontend").reasons().role());
    assertEquals(1000, match("", "frontend", "security").components().role());
    assertEquals(1000, match("").components().role());
    assertEquals(500, match("backend").components().role());
    for (var a : catalog.roles) {
      for (var b : catalog.roles) {
        boolean near =
            (a.equals("full_stack") && List.of("backend", "frontend").contains(b))
                || (b.equals("full_stack") && List.of("backend", "frontend").contains(a));
        assertEquals(a.equals(b) || near, match(a, b).passesFilters(), a + "/" + b);
      }
    }
  }
}
