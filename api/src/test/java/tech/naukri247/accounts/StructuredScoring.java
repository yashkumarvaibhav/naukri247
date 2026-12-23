package tech.naukri247.accounts;

import java.util.*;

/** Trial points for canonical synthetic facts. No training or frequency updates from the slate. */
final class StructuredScoring {
  private static final List<Set<String>> REFERENCE =
      List.of(
          Set.of("Java", "SQL", "Python"),
          Set.of("Java", "SQL", "Linux"),
          Set.of("Java", "SQL", "Docker"),
          Set.of("Java", "SystemVerilog", "UVM"));

  static double weight(String name) {
    long frequency = REFERENCE.stream().filter(doc -> doc.contains(name)).count();
    return Math.min(2, 1 + StrictMath.log((REFERENCE.size() + 1.0) / (frequency + 1)));
  }

  private static double coverage(Set<String> wanted, Set<String> held) {
    double matched = 0;
    double total = 0;
    for (String name : wanted) {
      double w = weight(name);
      total += w;
      if (held.contains(name)) matched += w;
    }
    return matched / (total + 1);
  }

  record Score(
      int points,
      double skills,
      double role,
      int experience,
      int location,
      Integer gapMonths,
      List<String> uncertainty,
      List<String> unconfirmed) {
    boolean excluded() {
      return gapMonths != null && gapMonths > 12;
    }

    String band() {
      return excluded() ? "Excluded" : Matching.band(points);
    }
  }

  Score score(ScoringComparison.Slate slate, ScoringComparison.Candidate candidate) {
    var search = slate.filters().search();
    var job = candidate.job();
    var unknown = new ArrayList<String>();
    var held = new HashSet<>(slate.skills());
    var required = new TreeSet<>(job.skillsRequired());
    var preferred = new TreeSet<>(job.skillsPreferred());
    preferred.removeAll(required);
    if (held.isEmpty()) unknown.add("profile skills");
    if (required.isEmpty() && preferred.isEmpty()) unknown.add("job skills");
    var unconfirmed = new TreeSet<>(required);
    unconfirmed.addAll(preferred);
    unconfirmed.removeAll(held);

    double core = coverage(required, held);
    double optional = coverage(preferred, held);
    double skills =
        required.isEmpty()
            ? 0.5 * optional
            : preferred.isEmpty() ? core : 0.8 * core + 0.2 * optional;

    var roles = new HashSet<>(job.subdomains());
    boolean knownRole = !roles.isEmpty() && !search.roles().isEmpty();
    if (!knownRole) unknown.add("role");
    long hits = roles.stream().filter(search.roles()::contains).count();
    double role = knownRole ? (double) hits / roles.size() : 0;

    Integer maximum = search.experienceMax();
    Integer minimum = candidate.verifiedMinimumMonths();
    if (maximum == null) unknown.add("search maximum");
    if (minimum == null) unknown.add("verified minimum");
    Integer gap = maximum == null || minimum == null ? null : Math.max(0, minimum - 12 * maximum);
    boolean fit = gap != null && gap == 0;

    int location = 0;
    var cities = search.locations();
    if (cities.isEmpty() || job.locations().isEmpty()) unknown.add("city");
    else if (job.locations().stream().map(ProfileCatalog::norm).anyMatch(cities::contains))
      location += 5;
    if (search.workModes().isEmpty() || job.workMode().isBlank()) unknown.add("work mode");
    else if (search.workModes().contains(job.workMode())) location += 5;

    int experience = fit ? 20 : 0;
    int points = (int) Math.round(35 * skills + 35 * role + experience + location);
    if (gap == null) points = Math.min(points, 59);
    else if (gap > 12) points = 0;
    else if (gap > 0) points = Math.max(0, Math.min(59, points - 20 - gap));
    if (!knownRole) points = Math.min(points, 59);
    else if (hits == 0) points = Math.min(points, 39);
    if (core < 0.5) points = Math.min(points, 79);
    return new Score(
        points,
        skills,
        role,
        experience,
        location,
        gap,
        List.copyOf(unknown),
        List.copyOf(unconfirmed));
  }
}
