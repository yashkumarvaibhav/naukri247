package tech.naukri247.accounts;

import static tech.naukri247.accounts.ScoringComparison.*;
import static tech.naukri247.accounts.ScoringComparison.Order.*;

import java.util.*;

/** One query per pool. Ranker-neutral tokens are assigned after shuffling the sorted union. */
final class BlindPool {
  private final Slate slate;
  private final int k;
  private final Map<Order, Ranking> rankings = new EnumMap<>(Order.class);
  private final Map<Long, String> tokens = new LinkedHashMap<>();

  BlindPool(ScoringComparison comparison, Slate slate, int k, long seed) {
    if (k < 1) throw new IllegalArgumentException("Positive cutoff required");
    this.slate = slate;
    this.k = k;
    var union = new TreeSet<Long>();
    for (var order : Order.values()) {
      var result = comparison.rank(slate, order);
      rankings.put(order, result);
      union.addAll(result.ids().stream().limit(k).toList());
    }
    var shuffled = new ArrayList<>(union);
    Collections.shuffle(shuffled, new Random(seed));
    for (long id : shuffled) tokens.put(id, "item-" + (tokens.size() + 1));
  }

  private static String line(Object... fields) {
    var row = new StringJoiner("\t", "", "\n");
    for (Object field : fields) row.add(Objects.toString(field, "unknown"));
    return row.toString();
  }

  String ballot() {
    var out = new StringBuilder();
    out.append(
        line(
            "token",
            "target",
            "project skills",
            "search max months",
            "wanted city",
            "wanted mode",
            "job roles",
            "required",
            "preferred",
            "verified min months",
            "city",
            "mode",
            "listed UTC",
            "grade"));
    var q = slate.filters().search();
    for (var entry : tokens.entrySet()) {
      var c =
          slate.candidates().stream()
              .filter(x -> x.job().id() == entry.getKey())
              .findFirst()
              .orElseThrow();
      var job = c.job();
      out.append(
          line(
              entry.getValue(),
              q.roles(),
              slate.skills(),
              q.experienceMax() == null ? null : q.experienceMax() * 12,
              q.locations(),
              q.workModes(),
              job.subdomains(),
              job.skillsRequired(),
              job.skillsPreferred(),
              c.verifiedMinimumMonths(),
              job.locations(),
              job.workMode(),
              c.listedAt(),
              ""));
    }
    return out.toString();
  }

  String key() {
    var out = new StringBuilder();
    out.append(line("id", "token", "order", "rank", "points", "band", "omission", "v2 evidence"));
    var scoring = new StructuredScoring();
    for (var order : Order.values()) {
      var result = rankings.get(order);
      for (var c : slate.candidates()) {
        long id = c.job().id();
        int index = result.ids().indexOf(id);
        var row = index < 0 ? null : result.rows().get(index);
        out.append(
            line(
                id,
                tokens.getOrDefault(id, ""),
                order,
                index < 0 ? "" : index + 1,
                row == null ? "" : row.points(),
                row == null ? "" : row.band(),
                result.omitted().getOrDefault(id, ""),
                order == STRUCTURED_V2 ? scoring.score(slate, c) : ""));
      }
    }
    return out.toString();
  }

  Map<String, Integer> toyGrades(Map<Long, Integer> byId) {
    var grades = new LinkedHashMap<String, Integer>();
    tokens.forEach((id, token) -> grades.put(token, byId.get(id)));
    return grades;
  }

  record Metrics(double precision, double ndcg) {}

  Metrics evaluate(Order order, Map<String, Integer> grades) {
    if (!grades.keySet().equals(new HashSet<>(tokens.values()))
        || grades.values().stream().anyMatch(g -> g == null || g < 0 || g > 3)) {
      throw new IllegalArgumentException("Grade each pooled token from 0 through 3");
    }
    var actual =
        rankings.get(order).ids().stream().limit(k).map(tokens::get).map(grades::get).toList();
    double ideal =
        dcg(grades.values().stream().sorted(Comparator.reverseOrder()).limit(k).toList());
    double precision = (double) actual.stream().filter(g -> g >= 2).count() / k;
    return new Metrics(precision, ideal == 0 ? 0 : dcg(actual) / ideal);
  }

  private static double dcg(List<Integer> grades) {
    double total = 0;
    for (int i = 0; i < grades.size(); i++) {
      total += ((1 << grades.get(i)) - 1) * StrictMath.log(2) / StrictMath.log(i + 2);
    }
    return total;
  }
}
