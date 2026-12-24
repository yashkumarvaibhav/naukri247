package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;
import static tech.naukri247.accounts.ScoringComparison.*;
import static tech.naukri247.accounts.ScoringComparison.Order.*;
import static tech.naukri247.accounts.SyntheticSlates.*;

import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.*;
import org.junit.jupiter.api.Test;

class BlindPoolTest {
  private final ScoringComparison comparison = new ScoringComparison();

  @Test
  void poolIsReproducibleBlindAndIncludesBothUniqueContributions() {
    var pool = new BlindPool(comparison, software(), 3, 17);
    var slate = software();
    var reversed = new Slate(slate.skills(), slate.filters(), slate.candidates().reversed());
    assertEquals(pool.ballot(), new BlindPool(comparison, reversed, 3, 17).ballot());
    assertEquals(5, pool.ballot().lines().count());
    assertTrue(pool.ballot().contains("frontend"));
    assertTrue(pool.ballot().contains("Python"));
    assertFalse(
        pool.ballot().matches("(?is).*(best_match|structured|score|points|band|rank|\\bid\\b).*"));
    assertTrue(pool.ballot().lines().skip(1).allMatch(line -> line.endsWith("\t")));
    for (String field : List.of("requiredCoverage", "uncappedPoints")) {
      assertFalse(pool.ballot().contains(field));
      assertTrue(pool.key().contains(field));
    }
    assertTrue(pool.key().contains("BEST_MATCH"));
    assertTrue(pool.key().contains("STRUCTURED_V2"));
    assertTrue(new BlindPool(comparison, fresher(), 3, 17).key().contains("verified stretch"));
  }

  @Test
  void toyDiscountAndPrecisionUseOnePooledIdealAndRejectBadGrades() {
    var pool = new BlindPool(comparison, software(), 2, 17);
    var grades = pool.toyGrades(Map.of(1L, 1, 2L, 3));
    var live = pool.evaluate(BEST_MATCH, grades);
    double discount = StrictMath.log(2) / StrictMath.log(3);
    assertEquals((1 + 7 * discount) / (7 + discount), live.ndcg(), 1e-12);
    assertEquals(0.5, live.precision());
    assertEquals(live.ndcg(), pool.evaluate(STRUCTURED_V2, grades).ndcg(), 1e-12);
    assertThrows(IllegalArgumentException.class, () -> pool.evaluate(BEST_MATCH, Map.of()));
    grades.put("item-2", 4);
    assertThrows(IllegalArgumentException.class, () -> pool.evaluate(BEST_MATCH, grades));
    grades.replaceAll((token, grade) -> 0);
    assertEquals(0, pool.evaluate(BEST_MATCH, grades).ndcg());
  }

  @Test
  void exportSyntheticComparisonToExistingSurefireArtifact() throws IOException {
    export("software", software(), Map.of(1L, 3, 2L, 2, 3L, 1, 5L, 0));
    export("electronics", electronics(), Map.of(1L, 1, 2L, 2, 3L, 3));
    export("fresher", fresher(), Map.of(1L, 3, 2L, 2, 3L, 1, 4L, 0));
    export("switcher", switcher(), Map.of(1L, 2, 2L, 3, 3L, 0));
  }

  private void export(String name, Slate slate, Map<Long, Integer> toy) throws IOException {
    var pool = new BlindPool(comparison, slate, 3, 20261223L);
    var grades = pool.toyGrades(toy);
    var path = Path.of("target", "surefire-reports", "comparison");
    Files.createDirectories(path.resolve("blind"));
    Files.createDirectories(path.resolve("analysis"));
    Files.writeString(path.resolve("blind/" + name + ".tsv"), pool.ballot());
    Files.writeString(path.resolve("analysis/" + name + "-key.tsv"), pool.key());
    var demo = new StringBuilder("Toy grades only at k=3\n").append(grades).append('\n');
    for (var order : Order.values()) {
      demo.append(order).append(' ').append(pool.evaluate(order, grades)).append('\n');
    }
    Files.writeString(path.resolve("analysis/" + name + "-toy.txt"), demo);
  }
}
