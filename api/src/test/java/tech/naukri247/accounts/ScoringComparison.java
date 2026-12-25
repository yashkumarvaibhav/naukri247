package tech.naukri247.accounts;

import java.time.Instant;
import java.util.*;

/** Synthetic, pre-filtered slates only. No application flag, clock, SQL or saved state. */
final class ScoringComparison {
  enum Order {
    BEST_MATCH,
    STRUCTURED_V2
  }

  record Candidate(Matching.JobOpening job, Instant firstSeen, Integer verifiedMinimumMonths) {
    Candidate {
      Objects.requireNonNull(firstSeen);
      if (verifiedMinimumMonths != null
          && (verifiedMinimumMonths < 0 || !job.employerExperience())) {
        throw new IllegalArgumentException("Expected a verified employer minimum");
      }
    }

    Instant listedAt() {
      return Objects.requireNonNullElse(job.postedAt(), firstSeen);
    }
  }

  record Slate(List<String> skills, MatchingFilters filters, List<Candidate> candidates) {
    Slate {
      skills = List.copyOf(skills);
      candidates = List.copyOf(candidates);
      if (!MatchingFilters.BEST_MATCH.equals(filters.sort())
          || candidates.size() > MatchingJobs.CANDIDATE_CAP
          || candidates.stream().map(c -> c.job().id()).distinct().count() != candidates.size()) {
        throw new IllegalArgumentException("Expected a bounded Best match slate with unique IDs");
      }
    }

    Matching.ProfileSignals profile() {
      var uses =
          skills.stream()
              .map(name -> new Matching.SkillUse(name, false, null, true, false))
              .toList();
      return new Matching.ProfileSignals(List.of(), uses, List.of(), "", "", "", null);
    }
  }

  record Row(long id, int points, String band) {}

  record Ranking(List<Row> rows, Map<Long, String> omitted) {
    List<Long> ids() {
      return rows.stream().map(Row::id).toList();
    }
  }

  private final ProfileCatalog catalog = new ProfileCatalog();
  private final Matching matching = new Matching(catalog);
  private final StructuredScoring scoring = new StructuredScoring();

  Ranking rank(Slate slate, Order order) {
    checkNames(slate.skills());
    for (var c : slate.candidates()) {
      checkNames(c.job().skillsRequired());
      checkNames(c.job().skillsPreferred());
      if (!catalog.roles.containsAll(c.job().subdomains())) throw new IllegalArgumentException();
    }
    var listed =
        slate.candidates().stream()
            .sorted(
                Comparator.comparing(Candidate::listedAt)
                    .thenComparingLong(c -> c.job().id())
                    .reversed())
            .toList();
    return switch (order) {
      case BEST_MATCH -> baseline(slate, listed);
      case STRUCTURED_V2 -> proposed(slate, listed);
    };
  }

  private void checkNames(List<String> names) {
    for (String name : names) {
      if (!name.equals(catalog.canonical.get(ProfileCatalog.norm(name)))) {
        throw new IllegalArgumentException("Expected canonical skill " + name);
      }
    }
  }

  private Ranking baseline(Slate slate, List<Candidate> listed) {
    var filters = slate.filters();
    var prepared = matching.prepare(slate.profile(), filters.search().asOf());
    var ranking = new MatchingJobs.Ranking(matching, prepared, filters, null);
    listed.forEach(c -> ranking.add(c.job(), 0));
    var rows =
        ranking.sorted().stream()
            .map(r -> new Row(r.id(), r.score(), Matching.bandAt(r.band())))
            .toList();
    var omitted = new TreeMap<Long, String>();
    for (var c : listed) omitted.put(c.job().id(), "minimum match or Show more");
    for (var row : rows) omitted.remove(row.id());
    return new Ranking(rows, omitted);
  }

  private Ranking proposed(Slate slate, List<Candidate> listed) {
    record TrialRow(Row row, double requiredCoverage, int uncappedPoints) {}

    var rows = new ArrayList<TrialRow>();
    var omitted = new TreeMap<Long, String>();
    var minimum = slate.filters().search().minimumMatchPercent();
    for (var c : listed) {
      var score = scoring.score(slate, c);
      long id = c.job().id();
      if (score.excluded()) omitted.put(id, "verified stretch over 12 months");
      else if (minimum != null && score.points() < minimum) omitted.put(id, "minimum match");
      else if (!slate.filters().showMore() && score.band().equals("Show more"))
        omitted.put(id, "Show more");
      else {
        var row = new Row(id, score.points(), score.band());
        rows.add(new TrialRow(row, score.requiredCoverage(), score.uncappedPoints()));
      }
    }
    // Stable sort retains listed time and ID descending when all three keys tie.
    rows.sort(
        Comparator.comparingInt((TrialRow r) -> r.row().points())
            .thenComparingDouble(TrialRow::requiredCoverage)
            .thenComparingInt(TrialRow::uncappedPoints)
            .reversed());
    return new Ranking(rows.stream().map(TrialRow::row).toList(), omitted);
  }
}
