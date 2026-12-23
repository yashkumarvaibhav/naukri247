package tech.naukri247.accounts;

import static tech.naukri247.accounts.ScoringComparison.*;

import java.time.Instant;
import java.time.LocalDate;
import java.util.List;
import tools.jackson.databind.json.JsonMapper;

final class SyntheticSlates {
  private static final ProfileCatalog CATALOG = new ProfileCatalog();
  private static final JsonMapper JSON = JsonMapper.builder().build();
  static final Instant DAY = Instant.parse("2026-12-01T00:00:00Z");
  static final List<String> JAVA = List.of("Java");
  static final List<String> STACK = List.of("Java", "SQL");
  static final List<String> LONG =
      List.of(
          "Java",
          "SQL",
          "Python",
          "Go",
          "Rust",
          "C++",
          "Redis",
          "Kafka",
          "PostgreSQL",
          "MongoDB",
          "Spring Boot",
          "Docker",
          "Kubernetes",
          "Linux",
          "AWS",
          "TypeScript");

  static MatchingFilters filters(String role, double years, String controls) {
    var preferences = JSON.createObjectNode();
    preferences.putArray("roles").add(role);
    preferences.putArray("locations").add("Bengaluru");
    preferences.putArray("workModes").add("hybrid");
    return MatchingFilters.parse(
        JSON.readTree(controls), preferences, years, LocalDate.of(2026, 12, 23), CATALOG);
  }

  static Slate slate(String role, List<String> held, Candidate... candidates) {
    return new Slate(held, filters(role, 0, "{\"showMore\":true}"), List.of(candidates));
  }

  static Matching.JobOpening.Builder opening(long id, String role, List<String> required) {
    return Matching.JobOpening.builder()
        .id(id)
        .subdomains(List.of(role))
        .skillsRequired(required)
        .locations(List.of("Bengaluru"))
        .workMode("hybrid");
  }

  static Candidate verified(Matching.JobOpening.Builder builder, int months) {
    var job = builder.employerExperience(true).experienceMin(months / 12).build();
    return new Candidate(job, DAY, months);
  }

  static Candidate job(long id, String role, List<String> required) {
    return verified(opening(id, role, required), 0);
  }

  static Slate software() {
    return slate(
        "backend",
        STACK,
        job(1, "backend", STACK),
        job(2, "backend", JAVA),
        job(3, "frontend", STACK),
        new Candidate(Matching.JobOpening.builder().id(4).build(), DAY, null),
        job(5, "backend", List.of("Python")));
  }

  static Slate electronics() {
    return slate(
        "design_verification",
        List.of("Java", "UVM"),
        job(1, "design_verification", List.of("SQL", "UVM")),
        job(2, "design_verification", STACK),
        job(3, "design_verification", List.of("UVM")));
  }

  static Slate fresher() {
    return slate(
        "backend",
        STACK,
        job(1, "backend", STACK),
        verified(opening(2, "backend", STACK), 1),
        verified(opening(3, "backend", STACK), 12),
        verified(opening(4, "backend", STACK), 13));
  }

  static Slate switcher() {
    return slate(
        "backend",
        List.of("React", "JavaScript", "Java"),
        job(1, "backend", STACK),
        job(2, "frontend", List.of("React", "JavaScript")),
        job(3, "backend", LONG));
  }
}
