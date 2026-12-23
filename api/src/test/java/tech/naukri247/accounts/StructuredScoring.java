package tech.naukri247.accounts;

import java.util.*;

/** Trial points for canonical synthetic facts. No training or frequency updates from the slate. */
final class StructuredScoring {
  private static final double GOOD_REQUIRED = 0.25;
  private static final double STRONG_REQUIRED = 0.50;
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
      double requiredCoverage,
      int uncappedPoints,
      double skills,
      double role,
      int experience,
      int location,
      Integer gapMonths,
      boolean experienceFit,
      List<String> notApplied,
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
    var unused = new ArrayList<String>();
    int active = 100;
    if (maximum == null) {
      unused.add("search maximum");
      active -= 20;
    }
    if (minimum == null) unknown.add("verified minimum");
    Integer gap = maximum == null || minimum == null ? null : Math.max(0, minimum - 12 * maximum);
    boolean fit = minimum != null && (maximum == null || gap == 0);

    boolean wantsRemote = search.remoteIndia() || search.workModes().contains("remote");
    int location = 0;
    if (search.locations().isEmpty() && !wantsRemote) {
      unused.add("city");
      active -= 5;
    } else {
      location = place(search, job, wantsRemote, unknown);
    }
    String mode = Matching.mode(job.workMode());
    if (search.workModes().isEmpty()) {
      unused.add("work mode");
      active -= 5;
    } else if (mode.isEmpty()) unknown.add("work mode");
    else if (search.workModes().contains(mode)) location += 5;

    // Establish the same opening's no-stretch score before applying the grace curve once.
    int experience = gap == null ? 0 : 20;
    double earned = 35 * skills + 35 * role + experience + location;
    int uncappedPoints = (int) Math.round(100 * earned / active);
    int points = uncappedPoints;
    if (!knownRole || minimum == null || core < GOOD_REQUIRED) points = Math.min(points, 59);
    if (knownRole && hits == 0) points = Math.min(points, 39);
    if (core < STRONG_REQUIRED) points = Math.min(points, 79);
    if (gap != null && gap > 0) {
      points = gap > 12 ? 0 : Math.max(0, Math.min(59, points - 29) - (gap - 1));
    }
    return new Score(
        points,
        core,
        uncappedPoints,
        skills,
        role,
        fit ? experience : 0,
        location,
        gap,
        fit,
        List.copyOf(unused),
        List.copyOf(unknown),
        List.copyOf(unconfirmed));
  }

  // Mirror Matching.locationPart for known places. Unknown active facts get no half credit.
  private static int place(
      Matching.SearchQuery search,
      Matching.JobOpening job,
      boolean wantsRemote,
      List<String> unknown) {
    if (wantsRemote && Matching.mode(job.workMode()).equals("remote")) {
      String scope = job.remoteScope().strip().toLowerCase(Locale.ROOT);
      if (Set.of("india", "apac", "worldwide").contains(scope)) return 5;
    }
    boolean stated = false;
    for (String raw : job.locations()) {
      String city = ProfileCatalog.norm(raw);
      if (city.isEmpty()) continue;
      stated = true;
      for (String target : search.locations()) {
        if (city.equals(target)) return 5;
        if (city.length() >= 3
            && target.length() >= 3
            && (city.contains(target) || target.contains(city))) return 5;
      }
    }
    if (!stated) unknown.add("city");
    return stated && search.relocate() ? 3 : 0;
  }
}
