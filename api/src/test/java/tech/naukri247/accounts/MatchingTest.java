package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.time.Instant;
import java.time.LocalDate;
import java.util.ArrayList;
import java.util.List;
import org.junit.jupiter.api.BeforeAll;
import org.junit.jupiter.api.Test;
import org.springframework.stereotype.Component;
import org.springframework.web.bind.annotation.RestController;
import tools.jackson.databind.json.JsonMapper;

class MatchingTest {
  static final LocalDate DAY = LocalDate.of(2026, 12, 2);
  static final JsonMapper JSON = JsonMapper.builder().build();
  static Matching matching;

  @BeforeAll
  static void loadCatalog() {
    matching = new Matching(new ProfileCatalog());
  }

  @Test
  void cardInformationUsesTheOpeningEvenWithAnEmptyProfile() {
    var preferred = job().skillsPreferred(List.of("Go")).build();
    var required = job().skillsRequired(List.of("Go")).build();
    var stated = job().employerExperience(true).experienceMin(1).build();
    var unclear = job().employerExperience(true).experienceMin(5).experienceMax(2).build();
    var complete = job().employerExperience(true).experienceMin(1).skillsPreferred(List.of("Go"));
    for (boolean combined : List.of(false, true)) {
      var signal = new JobVectors.Signal(0, combined, Double.NaN);
      var cases =
          java.util.Map.of(
              preferred,
              "no_years",
              required,
              "no_years",
              stated,
              "no_skills",
              unclear,
              "unclear_years",
              complete.build(),
              "complete",
              job().build(),
              "no_years_or_skills");
      cases.forEach(
          (opening, expected) -> {
            var score = matching.scorePrepared(null, fitSearch(), opening, signal);
            assertEquals(expected, Matching.cardInformation(opening, score));
          });
    }
  }

  @Test
  void mergedNamesMatchWithoutFamilyOrImplicationCredit() {
    var legacy = fitJob(List.of("AWS Redshift", "Redshift"), List.of("AWS Redshift")).build();
    var same = score(recent("Redshift"), fitSearch(), legacy);
    assertEquals(333, same.components().skills());
    assertEquals(List.of("Redshift"), same.reasons().matchedSkills());
    var related =
        fitJob(List.of("Spring", "Java", "AWS", "Kubernetes", "Docker"), List.of()).build();
    var only = score(recent("Spring Boot", "EKS"), fitSearch(), related);
    assertEquals(0, only.components().skills());
    assertTrue(only.reasons().matchedSkills().isEmpty());
  }

  @Test
  void weightsAndBandCutsAreFixed() {
    assertEquals(100, Matching.SKILLS + Matching.ROLE + Matching.EXPERIENCE + Matching.LOCATION);
    assertEquals(3, Matching.REQUIRED_SKILL);
    assertEquals(1, Matching.PREFERRED_SKILL);
    assertEquals(100, Matching.percentage(parts(1000, 1000, 1000, 1000)));
    assertEquals(80, Matching.percentage(parts(600, 1000, 1000, 1000)));
    assertEquals(79, Matching.percentage(parts(580, 1000, 1000, 1000)));
    assertEquals(60, Matching.percentage(parts(1000, 500, 0, 0)));
    assertEquals(59, Matching.percentage(parts(980, 500, 0, 0)));
    assertEquals(50, Matching.percentage(parts(500, 500, 500, 500)));
    assertEquals(40, Matching.percentage(parts(800, 0, 0, 0)));
    assertEquals(39, Matching.percentage(parts(780, 0, 0, 0)));
    assertEquals(0, Matching.percentage(parts(0, 0, 0, 0)));
    assertEquals("Strong match", Matching.band(80));
    assertEquals("Good match", Matching.band(79));
    assertEquals("Good match", Matching.band(60));
    assertEquals("Possible match", Matching.band(59));
    assertEquals("Possible match", Matching.band(40));
    assertEquals("Show more", Matching.band(39));
  }

  @Test
  void bandEdgesComeFromTheScore() {
    var perfect =
        score(
            recent("Java", "SQL", "Go"),
            fitSearch(),
            fitJob(List.of("Java", "SQL", "Go"), List.of()).build());
    assertScore(perfect, 100, "Strong match", 1000, 1000, 1000, 1000);

    var strongEdge =
        score(
            custom("Matchskill", 3),
            fitSearch(),
            fitJob(names("Matchskill", 5), List.of()).build());
    assertScore(strongEdge, 80, "Strong match", 600, 1000, 1000, 1000);

    var goodEdge =
        score(
            profile(names("Matchskill", 2), names("Prefskill", 1)),
            fitSearch(),
            fitJob(names("Matchskill", 3), names("Prefskill", 3)).build());
    assertScore(goodEdge, 79, "Good match", 583, 1000, 1000, 1000);

    var goodFloor = score(custom("Matchskill", 4), missSearch(), missJob(names("Matchskill", 5)));
    assertScore(goodFloor, 60, "Good match", 800, 1000, 0, 0);

    var possibleEdge =
        score(
            profile(names("Matchskill", 2), names("Prefskill", 1)),
            missSearch(),
            missJob(names("Matchskill", 2), names("Prefskill", 3)));
    assertScore(possibleEdge, 59, "Possible match", 777, 1000, 0, 0);

    var possibleFloor =
        score(custom("Matchskill", 4), zeroSearch(), zeroJob(names("Matchskill", 5)));
    assertScore(possibleFloor, 40, "Possible match", 800, 0, 0, 0);

    var hidden =
        score(
            profile(names("Matchskill", 2), names("Prefskill", 1)),
            zeroSearch(),
            zeroJob(names("Matchskill", 2), names("Prefskill", 3)));
    assertScore(hidden, 39, "Show more", 777, 0, 0, 0);

    var none = score(recent("Java"), zeroSearch(), zeroJob(List.of("Matchskill0")));
    assertScore(none, 0, "Show more", 0, 0, 0, 0);

    var neutral = matching.score(null, null, null);
    assertScore(neutral, 65, "Possible match", 500, 1000, 500, 1000);
    assertEquals("missing", neutral.evidence().skills());
    assertEquals("missing", neutral.evidence().experience());
    assertEquals("missing", neutral.evidence().location());
    assertTrue(neutral.reasons().matchedSkills().isEmpty());
    assertTrue(neutral.reasons().missingSkills().isEmpty());
    assertEquals("Experience not stated.", neutral.reasons().experience());
    assertEquals(
        "You chose no city, so any place fits. Work mode not stated.",
        neutral.reasons().location());
    assertEquals("Roles not stated.", neutral.reasons().role());
  }

  @Test
  void evaluateKeepsEdgesThatPassAndDropsHardMisses() {
    var shown =
        matching.evaluate(
            recent("Java", "SQL", "Go"),
            fitSearch(),
            fitJob(List.of("Java", "SQL", "Go"), List.of()).build());
    assertTrue(shown.shown());
    assertEquals(100, shown.score());
    assertEquals("Strong match", shown.band());
    assertEquals("employer", shown.experienceProvenance());
    assertEquals(
        "Employer asks for 4–6 years, inside your 0-10 year search.", shown.reasons().experience());
    assertEquals(
        "Bengaluru matches your locations. Work mode is remote.", shown.reasons().location());
    assertEquals("Backend matches your roles. Title suggests senior.", shown.reasons().role());
    assertEquals(List.of("Go", "Java", "SQL"), shown.reasons().matchedSkills());
    assertEquals(new Matching.YearRange(4, 6), shown.statedExperience());
    assertNull(shown.suggestedExperience());

    var filtered =
        matching.evaluate(custom("Matchskill", 4), zeroSearch(), zeroJob(names("Matchskill", 5)));
    assertFalse(filtered.passesFilters());
    assertNull(filtered.score());
    assertNull(filtered.band());
    assertEquals(
        40,
        matching
            .score(custom("Matchskill", 4), zeroSearch(), zeroJob(names("Matchskill", 5)))
            .score());
  }

  @Test
  void requiredSkillsOutweighPreferredAndAliasesCollapse() {
    var person = recent("Java");
    var search = query().build();
    var required =
        score(
            person,
            search,
            job().skillsRequired(List.of("Java")).skillsPreferred(List.of("Python")).build());
    var preferred =
        score(
            person,
            search,
            job().skillsRequired(List.of("Python")).skillsPreferred(List.of("Java")).build());
    assertEquals(333, required.components().skills());
    assertEquals(111, preferred.components().skills());
    assertTrue(required.score() > preferred.score());

    var repeated = recent("js", "javascript", "ecmascript");
    var once = recent("js");
    var mixed =
        job()
            .skillsRequired(List.of("js", "javascript", "ecmascript"))
            .skillsPreferred(List.of("Python"))
            .build();
    assertEquals(
        matching.score(repeated, search, mixed).components().skills(),
        matching.score(once, search, mixed).components().skills());
    assertEquals(333, matching.score(once, search, mixed).components().skills());

    var kubernetes =
        score(
            recent("k8s"),
            search,
            job().skillsRequired(List.of("k8s", "Kubernetes", "KUBERNETES")).build());
    assertEquals(333, kubernetes.components().skills());
    assertEquals(List.of("Kubernetes"), kubernetes.reasons().matchedSkills());

    var go =
        score(
            recent("go", "golang"), search, job().skillsRequired(List.of("go", "golang")).build());
    assertEquals(List.of("Go"), go.reasons().matchedSkills());
    assertEquals(
        go.components().skills(),
        matching
            .score(recent("golang"), search, job().skillsRequired(List.of("Go")).build())
            .components()
            .skills());
  }

  @Test
  void reasonsAreCompactAndKnownMissesAreNotInvented() {
    var person =
        new Matching.ProfileSignals(
            List.of(
                signal("Java"),
                signal("PostgreSQL"),
                signal("Python"),
                signal("Kubernetes"),
                signal("Docker")),
            List.of(),
            List.of(
                use("Java", DAY, true),
                use("PostgreSQL", LocalDate.of(2020, 1, 1), true),
                use("Kubernetes", DAY, true),
                use("Docker", DAY, true)),
            "",
            "",
            "",
            null);
    var opening =
        job()
            .skillsRequired(List.of("Java", "PostgreSQL", "Python", "React", "TypeScript"))
            .skillsPreferred(List.of("Kubernetes", "Docker", "Ansible", "Terraform"))
            .build();
    var scored = matching.score(person, query().build(), opening);
    assertEquals(List.of("Java", "PostgreSQL", "Python"), scored.reasons().matchedSkills());
    assertEquals(List.of("React", "TypeScript"), scored.reasons().missingSkills());
    assertEquals("known", scored.evidence().skills());

    var empty = matching.score(Matching.ProfileSignals.empty(), query().build(), opening);
    assertEquals(500, empty.components().skills());
    assertEquals("missing", empty.evidence().skills());
    assertEquals(List.of("Java", "PostgreSQL"), empty.reasons().missingSkills());

    var unstated = matching.score(person, query().build(), job().build());
    assertTrue(unstated.reasons().matchedSkills().isEmpty());
    assertTrue(unstated.reasons().missingSkills().isEmpty());
    assertEquals("missing", unstated.evidence().skills());
    assertEquals(150, unstated.components().skills());
  }

  @Test
  void combinedGivesFullCreditForHeldSkillsButKeepsReasonOrder() {
    var job = fitJob(List.of("Java", "Python"), List.of("Go")).build();
    var search = fitSearch();
    var used = recent("Java", "Python", "Go");
    var listed = new Matching.ProfileSignals(used.skills(), List.of(), List.of(), "", "", "", null);
    var mixed =
        new Matching.ProfileSignals(
            used.skills(),
            List.of(use("Python", DAY.minusYears(3), true)),
            List.of(),
            "",
            "",
            "",
            null);
    var combined = new JobVectors.Signal(0, true, Double.NaN);
    var full = matching.scorePrepared(matching.prepare(used, DAY), search, job, combined);
    assertEquals(777, full.components().skills()); // (3 + 3 + 1) / 9
    for (var profile : List.of(listed, mixed)) {
      var score = matching.scorePrepared(matching.prepare(profile, DAY), search, job, combined);
      assertEquals(full.components().skills(), score.components().skills());
      assertEquals(full.score(), score.score());
    }
    var reasons = matching.scorePrepared(matching.prepare(mixed, DAY), search, job, combined);
    assertEquals(List.of("Python", "Java", "Go"), reasons.reasons().matchedSkills());
    assertEquals(544, score(listed, search, job).components().skills());
    assertTrue(score(listed, search, job).score() < score(used, search, job).score());
  }

  @Test
  void recentUseOutranksListedAndStaleUse() {
    var search = query().build();
    var opening = job().skillsRequired(List.of("Python")).build();
    int recent = matching.score(recent("Python"), search, opening).components().skills();
    int boundary =
        matching
            .score(
                new Matching.ProfileSignals(
                    List.of(signal("Python")),
                    List.of(),
                    List.of(use("Python", DAY.minusMonths(24), true)),
                    "",
                    "",
                    "",
                    null),
                search,
                opening)
            .components()
            .skills();
    int stale =
        matching
            .score(
                new Matching.ProfileSignals(
                    List.of(signal("Python")),
                    List.of(),
                    List.of(use("Python", DAY.minusMonths(24).minusDays(1), true)),
                    "",
                    "",
                    "",
                    null),
                search,
                opening)
            .components()
            .skills();
    int listed =
        matching
            .score(
                new Matching.ProfileSignals(
                    List.of(signal("Python")), List.of(), List.of(), "", "", "", null),
                search,
                opening)
            .components()
            .skills();
    int unknownRecency =
        matching
            .score(
                new Matching.ProfileSignals(
                    List.of(signal("Python")),
                    List.of(),
                    List.of(new Matching.SkillUse("Python", false, null, false, false)),
                    "",
                    "",
                    "",
                    null),
                search,
                opening)
            .components()
            .skills();
    int projectOnly =
        matching
            .score(
                new Matching.ProfileSignals(
                    List.of(), List.of(use("Python", DAY, true)), List.of(), "", "", "", null),
                search,
                opening)
            .components()
            .skills();
    int ongoing =
        matching
            .score(
                new Matching.ProfileSignals(
                    List.of(),
                    List.of(),
                    List.of(
                        new Matching.SkillUse(
                            "Python", false, LocalDate.of(2010, 1, 1), true, true)),
                    "",
                    "",
                    "",
                    null),
                search,
                opening)
            .components()
            .skills();
    assertEquals(333, recent);
    assertEquals(333, boundary);
    assertEquals(333, projectOnly);
    assertEquals(333, ongoing);
    assertEquals(283, stale);
    assertEquals(283, unknownRecency);
    assertEquals(233, listed);
    assertTrue(recent > stale && stale > listed);
  }

  @Test
  void unrestrictedPlaceAndModeEarnFullCreditInBothScorers() {
    var prepared = matching.prepare(recent("Java"), DAY);
    var city = List.of("Pune");
    var hybrid = List.of("hybrid");
    for (boolean combined : List.of(false, true)) {
      var signal = new JobVectors.Signal(0, combined, Double.NaN);
      for (boolean stated : List.of(false, true)) {
        var opening = stated ? job().locations(city).workMode("hybrid").build() : job().build();
        var any = matching.scorePrepared(prepared, query().build(), opening, signal);
        assertEquals(1000, any.components().location());
        assertTrue(any.reasons().location().startsWith("You chose no city, so any place fits."));
        var byMode = query().workModes(hybrid).build();
        var byCity = query().locations(city).build();
        for (var search : List.of(byMode, byCity)) {
          var result = matching.scorePrepared(prepared, search, opening, signal);
          assertEquals(stated ? 1000 : 750, result.components().location());
        }
        var both = query().locations(city).workModes(hybrid).build();
        var chosen = matching.scorePrepared(prepared, both, opening, signal);
        assertEquals(stated ? 1000 : 500, chosen.components().location());
        var remote = query().workModes(List.of("remote")).build();
        var restricted = matching.scorePrepared(prepared, remote, opening, signal);
        assertEquals(stated ? 250 : 500, restricted.components().location());
      }
    }
  }

  @Test
  void unknownLocationIsHalfAndUnknownModeBeatsAKnownMiss() {
    var search = query().locations(List.of("Bengaluru")).workModes(List.of("remote")).build();
    var remote = score(Matching.ProfileSignals.empty(), search, job().workMode("remote").build());
    var onsite = score(Matching.ProfileSignals.empty(), search, job().workMode("onsite").build());
    assertEquals(500, remote.components().location());
    assertEquals(500, onsite.components().location());
    assertEquals(remote.score(), onsite.score());
    assertEquals("missing", remote.evidence().location());
    assertEquals("Location not stated. Work mode is remote.", remote.reasons().location());
    assertEquals(
        "Location not stated. Work mode is onsite, outside your preferences.",
        onsite.reasons().location());

    var knownBlank =
        score(
            Matching.ProfileSignals.empty(),
            search,
            job().locations(List.of("Bengaluru")).workMode("").build());
    var knownMiss =
        score(
            Matching.ProfileSignals.empty(),
            search,
            job().locations(List.of("Bengaluru")).workMode("onsite").build());
    assertEquals(750, knownBlank.components().location());
    assertEquals(500, knownMiss.components().location());
    assertTrue(knownBlank.components().location() > knownMiss.components().location());
    assertTrue(knownBlank.reasons().location().contains("Work mode not stated."));
    assertTrue(knownMiss.reasons().location().contains("outside your preferences"));
  }

  @Test
  void rangeUsesARepresentativeAndTheFilterUsesOverlap() {
    assertEquals(1000, experience("3-5", 0, 6));
    assertEquals(1000, experience("2-3", 0, 2));
    assertEquals(1000, experience("4-6", 0, 5));
    assertEquals(800, experience("6-6", 0, 5));
    assertEquals(0, experience("8+", 0, 2));
    assertEquals(1000, experience("up to 1", 0, 2));
    assertEquals(800, experience("3", 4, null));
    assertEquals(1000, experience("4", 4, null));
    assertEquals(0, experience("0-20", 2, 3));

    var wide = fitOpening(0, 20);
    var search = query().experience(2, 3).build();
    var evaluated = matching.evaluate(Matching.ProfileSignals.empty(), search, wide);
    assertTrue(evaluated.passesFilters());
    assertEquals(0, evaluated.components().experience());
    assertEquals(
        "Employer asks for 0–20 years, 7 years outside your 2-3 year search.",
        evaluated.reasons().experience());

    var outside =
        matching.evaluate(
            Matching.ProfileSignals.empty(), query().experience(0, 5).build(), fitOpening(6, 6));
    assertFalse(outside.passesFilters());
    assertNull(outside.score());
    assertEquals(800, experience("6-6", 0, 5));
  }

  @Test
  void inferredYearsStayDistinctFromEmployerYears() {
    var search = query().experience(0, 2).build();
    var fact = suggestion("senior");
    var title = job().seniority("senior").seniorityConfidence("high").suggestion(fact).build();
    var employer =
        job()
            .seniority("senior")
            .seniorityConfidence("high")
            .employerExperience(true)
            .experienceMin(5)
            .experienceMax(7)
            .suggestion(fact)
            .build();
    var scored = matching.score(Matching.ProfileSignals.empty(), search, title);
    assertEquals("inferred", scored.experienceProvenance());
    assertNull(scored.statedExperience());
    assertEquals(fact, scored.suggestedExperience());
    assertEquals(5, scored.suggestedExperience().minYears());
    assertEquals(7, scored.suggestedExperience().maxYears());
    assertEquals(Matching.SuggestedExperience.LABEL, scored.suggestedExperience().label());
    assertEquals(200, scored.components().experience());
    assertEquals(
        "Naukri24x7 suggested 5–7 years, 4 years outside your 0-2 year search.",
        scored.reasons().experience());
    assertFalse(scored.reasons().experience().contains("Employer"));

    var evaluated = matching.evaluate(Matching.ProfileSignals.empty(), search, title);
    assertEquals("unknown", check(evaluated, "experience").outcome());
    assertTrue(evaluated.passesFilters());
    assertEquals(scored.score(), evaluated.score());
    assertFalse(check(evaluated, "experience").detail().contains("Naukri24x7"));

    var hidden =
        matching.evaluate(
            Matching.ProfileSignals.empty(),
            query().experience(0, 2).hideUnknownExperience(true).build(),
            title);
    assertEquals("fail", check(hidden, "experience").outcome());
    assertEquals("Experience not stated.", check(hidden, "experience").detail());
    assertNull(hidden.score());

    var stated = matching.evaluate(Matching.ProfileSignals.empty(), search, employer);
    assertEquals("fail", check(stated, "experience").outcome());
    assertNull(stated.score());
    assertTrue(check(stated, "experience").detail().contains("Employer asks for 5–7 years"));
    assertFalse(check(stated, "experience").detail().contains("Naukri24x7"));
    var statedScore = matching.score(Matching.ProfileSignals.empty(), search, employer);
    assertNull(statedScore.suggestedExperience());
    assertEquals("employer", statedScore.experienceProvenance());
    assertFalse(statedScore.reasons().experience().contains("Naukri24x7"));

    var open =
        matching.score(Matching.ProfileSignals.empty(), query().experience(0, 10).build(), title);
    assertEquals("inferred", open.experienceProvenance());
    assertEquals(1000, open.components().role());
    assertTrue(open.reasons().role().contains("Title suggests senior."));
    assertFalse(open.reasons().role().contains("counted under experience"));

    var noFact = job().seniority("director+").seniorityConfidence("high").build();
    var director = matching.score(Matching.ProfileSignals.empty(), search, noFact);
    assertNull(director.suggestedExperience());
    assertEquals("Experience not stated.", director.reasons().experience());
    assertTrue(director.reasons().role().contains("Title suggests director+."));
    assertEquals(
        "unknown",
        check(matching.evaluate(Matching.ProfileSignals.empty(), search, noFact), "experience")
            .outcome());
  }

  @Test
  void titleSuggestionIsNotEmployerEvidence() {
    var search = query().experience(0, 2).build();
    var unlabeled = job().employerExperience(false).experienceMin(5).experienceMax(7).build();
    var scored = matching.score(Matching.ProfileSignals.empty(), search, unlabeled);
    assertEquals("Experience not stated.", scored.reasons().experience());
    assertNull(scored.statedExperience());
    assertEquals(
        "unknown",
        check(matching.evaluate(Matching.ProfileSignals.empty(), search, unlabeled), "experience")
            .outcome());

    var medium = job().seniority("senior").seniorityConfidence("medium").build();
    var mediumScore = matching.score(Matching.ProfileSignals.empty(), search, medium);
    assertNull(mediumScore.suggestedExperience());
    assertEquals("missing", mediumScore.experienceProvenance());

    var corrupt = job().employerExperience(true).experienceMin(8).experienceMax(3).build();
    assertEquals(
        "Experience range isn't usable.",
        matching.score(Matching.ProfileSignals.empty(), search, corrupt).reasons().experience());
    assertEquals(
        "fail",
        check(matching.evaluate(Matching.ProfileSignals.empty(), search, corrupt), "experience")
            .outcome());

    var reversed =
        matching.evaluate(
            Matching.ProfileSignals.empty(), query().experience(5, 1).build(), job().build());
    assertEquals("experience_order", check(reversed, "experience_order").id());
    assertNull(reversed.score());
  }

  @Test
  void fresherFlagCannotOverrideEmployerYears() {
    var opening =
        job()
            .employerExperience(true)
            .experienceMin(5)
            .experienceMax(7)
            .fresherFriendly(true)
            .build();
    var blocked =
        matching.evaluate(
            Matching.ProfileSignals.empty(), query().experience(0, 2).build(), opening);
    assertFalse(blocked.passesFilters());
    var stillBlocked =
        matching.evaluate(
            Matching.ProfileSignals.empty(),
            query().experience(0, 2).fresherFriendly(true).build(),
            opening);
    assertFalse(stillBlocked.passesFilters());
    assertTrue(check(stillBlocked, "experience").detail().contains("Employer asks for 5–7 years"));

    var intern =
        job()
            .seniority("intern")
            .seniorityConfidence("high")
            .suggestion(suggestion("senior"))
            .build();
    var titled =
        matching.evaluate(
            Matching.ProfileSignals.empty(),
            query().experience(5, 8).fresherFriendly(true).build(),
            intern);
    assertEquals("unknown", check(titled, "experience").outcome());
    assertTrue(titled.passesFilters());
    assertFalse(check(titled, "experience").detail().contains("Naukri24x7"));
    var junior = job().fresherTier("early_career").build();
    for (String level : List.of("fresher", "early_career")) {
      var result =
          matching.evaluate(
              Matching.ProfileSignals.empty(),
              query().experience(0, 1).hideUnknownExperience(true).fresherLevel(level).build(),
              junior);
      assertTrue(result.passesFilters());
      assertEquals("Early career role.", check(result, "experience").detail());
    }
    var unknownFresher =
        matching.evaluate(
            Matching.ProfileSignals.empty(),
            query().experience(2, 2).hideUnknownExperience(true).fresherFriendly(true).build(),
            job().fresherFriendly(true).build());
    assertFalse(unknownFresher.passesFilters());
    assertEquals(
        "Fresher role, outside your 2-2 year search.",
        check(unknownFresher, "experience").detail());
  }

  @Test
  void markedRoleWithoutYearsCountsAsZeroToOneOnly() {
    var profile = recent("Java", "SQL", "Go");
    var marks = new ArrayList<String>();
    marks.add(null);
    marks.add("fresher");
    marks.add("early_career");
    var yearsCases = List.of("none", "inside", "outside", "reversed");
    var searches =
        List.of(new int[] {-1, -1}, new int[] {0, 0}, new int[] {0, 1}, new int[] {3, 6});
    var calibrated = suggestion("senior");
    for (String mark : marks) {
      for (String yearsCase : yearsCases) {
        for (boolean hasSuggestion : List.of(false, true)) {
          for (int[] bounds : searches) {
            for (boolean hasSkills : List.of(true, false)) {
              Integer searchMin = bounds[0] < 0 ? null : bounds[0];
              Integer searchMax = bounds[1] < 0 ? null : bounds[1];
              var search =
                  query()
                      .roles(List.of("backend"))
                      .locations(List.of("Bengaluru"))
                      .workModes(List.of("remote"))
                      .experience(searchMin, searchMax)
                      .build();
              var openingBuilder =
                  job()
                      .subdomains(List.of("backend"))
                      .locations(List.of("Bengaluru"))
                      .workMode("remote")
                      .skillsRequired(hasSkills ? List.of("Java", "SQL", "Go") : List.of())
                      .fresherTier(mark)
                      .suggestion(hasSuggestion ? calibrated : null);
              switch (yearsCase) {
                case "inside" ->
                    openingBuilder.employerExperience(true).experienceMin(0).experienceMax(1);
                case "outside" ->
                    openingBuilder.employerExperience(true).experienceMin(4).experienceMax(6);
                case "reversed" ->
                    openingBuilder.employerExperience(true).experienceMin(5).experienceMax(2);
                default -> openingBuilder.employerExperience(false);
              }
              var opening = openingBuilder.build();
              var actual = matching.score(profile, search, opening);
              var check = check(matching.evaluate(profile, search, opening), "experience");
              var info = Matching.cardInformation(opening, actual);
              boolean shouldChange = mark != null && "none".equals(yearsCase);
              String key =
                  mark
                      + "/"
                      + yearsCase
                      + "/"
                      + hasSuggestion
                      + "/"
                      + searchMin
                      + "-"
                      + searchMax
                      + "/"
                      + hasSkills;
              if (!shouldChange) {
                int expectedMilli = expectedOldExperienceMilli(opening, search);
                String expectedProvenance = expectedOldProvenance(opening);
                String expectedEvidence = expectedOldEvidence(opening, search);
                String expectedLine = expectedOldLine(opening, search);
                String expectedCheck = expectedOldCheck(opening, search);
                String expectedInfo = expectedOldInfo(opening, expectedProvenance);
                int expectedScore =
                    Matching.percentage(parts(hasSkills ? 1000 : 150, 1000, expectedMilli, 1000));
                String expectedBand =
                    Matching.band(
                        "employer".equals(expectedProvenance)
                            ? expectedScore
                            : Math.min(expectedScore, 59));
                assertEquals(expectedScore, actual.score(), key);
                assertEquals(expectedBand, actual.band(), key);
                assertEquals(expectedMilli, actual.components().experience(), key);
                assertEquals(expectedProvenance, actual.experienceProvenance(), key);
                assertEquals(expectedEvidence, actual.evidence().experience(), key);
                assertEquals(expectedLine, actual.reasons().experience(), key);
                assertEquals(expectedCheck, check.outcome() + ":" + check.detail(), key);
                assertEquals(expectedInfo, info, key);
              } else {
                String label = "fresher".equals(mark) ? "Fresher role" : "Early career role";
                boolean outside = searchMin != null && searchMin == 3;
                int expectedMilli = searchMin == null ? 500 : outside ? 400 : 1000;
                int expectedScore =
                    Matching.percentage(parts(hasSkills ? 1000 : 150, 1000, expectedMilli, 1000));
                String expectedLine =
                    outside ? label + ", 3 years outside your 3-6 year search." : label + ".";
                String expectedCheck =
                    outside
                        ? "fail:" + label + ", outside your 3-6 year search."
                        : searchMin == null
                            ? "not_applicable:Experience filter is off."
                            : "pass:" + label + ".";
                assertEquals(expectedScore, actual.score(), key);
                assertEquals(Matching.band(expectedScore), actual.band(), key);
                assertEquals(expectedMilli, actual.components().experience(), key);
                assertEquals("employer", actual.experienceProvenance(), key);
                assertEquals("known", actual.evidence().experience(), key);
                assertTrue(actual.experienceVerified(), key);
                assertNull(actual.suggestedExperience(), key);
                assertEquals(outside, actual.experienceOutsideRange(search), key);
                assertEquals(expectedLine, actual.reasons().experience(), key);
                assertFalse(actual.reasons().experience().contains("Employer asks for"), key);
                assertFalse(actual.reasons().experience().contains("0–1"), key);
                assertFalse(actual.reasons().experience().contains("Naukri24x7 suggested"), key);
                assertEquals(expectedCheck, check.outcome() + ":" + check.detail(), key);
                assertEquals(hasSkills ? "complete" : "no_skills", info, key);
              }
            }
          }
        }
      }
    }
  }

  @Test
  void rankingScorerDoesNotReuseExperienceAcrossFresherTiers() {
    var search = query().experience(0, 1).build();
    var prepared = matching.prepare(recent("Java", "SQL", "Go"), DAY);
    var scorer = matching.new RankingScorer(prepared, search);
    var base = job().skillsRequired(List.of("Java", "SQL", "Go"));
    var sequence =
        List.of(
            base.fresherTier(null).build(),
            base.fresherTier("fresher").build(),
            base.fresherTier("early_career").build(),
            base.fresherTier(null).build());
    for (var opening : sequence) {
      var expected = matching.scorePrepared(prepared, search, opening);
      var actual = scorer.score(opening, new JobVectors.Signal(0, false, Double.NaN));
      assertEquals(expected.components().experience(), actual.components().experience());
      assertEquals(expected.experienceProvenance(), actual.experienceProvenance());
      assertEquals(expected.reasons().experience(), actual.reasons().experience());
    }
  }

  private static boolean oldCorrupt(Matching.JobOpening opening) {
    return opening.employerExperience()
        && opening.experienceMin() != null
        && opening.experienceMax() != null
        && opening.experienceMin() > opening.experienceMax();
  }

  private static boolean oldStated(Matching.JobOpening opening) {
    return opening.employerExperience()
        && !oldCorrupt(opening)
        && (opening.experienceMin() != null || opening.experienceMax() != null);
  }

  private static Matching.SuggestedExperience oldSuggested(Matching.JobOpening opening) {
    if (opening.employerExperience()
        && (opening.experienceMin() != null || opening.experienceMax() != null)) return null;
    var fact = opening.suggestion();
    return fact != null && fact.accepted() ? fact : null;
  }

  private static int oldFitMilli(int min, int max, Matching.SearchQuery search) {
    int rep = Math.floorDiv(min + max, 2);
    int gap = 0;
    if (search.experienceMax() != null && rep > search.experienceMax())
      gap = rep - search.experienceMax();
    else if (search.experienceMin() != null && rep < search.experienceMin())
      gap = search.experienceMin() - rep;
    return gap >= 5 ? 0 : (5 - gap) * 200;
  }

  private static String oldRangeText(int min, int max) {
    return min == max ? (min == 1 ? "1 year" : min + " years") : min + "–" + max + " years";
  }

  private static int expectedOldExperienceMilli(
      Matching.JobOpening opening, Matching.SearchQuery search) {
    if (oldCorrupt(opening) || (search.experienceMin() == null && search.experienceMax() == null))
      return 500;
    if (oldStated(opening))
      return oldFitMilli(opening.experienceMin(), opening.experienceMax(), search);
    var fact = oldSuggested(opening);
    if (fact != null) return oldFitMilli(fact.minYears(), fact.maxYears(), search);
    return 500;
  }

  private static String expectedOldProvenance(Matching.JobOpening opening) {
    if (oldCorrupt(opening)) return "missing";
    if (oldStated(opening)) return "employer";
    return oldSuggested(opening) != null ? "inferred" : "missing";
  }

  private static String expectedOldEvidence(
      Matching.JobOpening opening, Matching.SearchQuery search) {
    if (oldCorrupt(opening)) return "missing";
    if (oldStated(opening)) return "known";
    if (oldSuggested(opening) != null)
      return search.experienceMin() == null && search.experienceMax() == null ? "missing" : "known";
    return "missing";
  }

  private static String expectedOldLine(Matching.JobOpening opening, Matching.SearchQuery search) {
    if (oldCorrupt(opening)) return "Experience range isn't usable.";
    boolean bounded = search.experienceMin() != null || search.experienceMax() != null;
    if (oldStated(opening)) {
      String range = oldRangeText(opening.experienceMin(), opening.experienceMax());
      if (!bounded) return "Employer asks for " + range + ". Experience range not in this search.";
      int rep = Math.floorDiv(opening.experienceMin() + opening.experienceMax(), 2);
      int gap =
          rep > search.experienceMax()
              ? rep - search.experienceMax()
              : rep < search.experienceMin() ? search.experienceMin() - rep : 0;
      String tail =
          gap == 0
              ? "inside your " + Matching.searchYears(search) + "."
              : (gap == 1 ? "1 year outside your " : gap + " years outside your ")
                  + Matching.searchYears(search)
                  + ".";
      return "Employer asks for " + range + ", " + tail;
    }
    var fact = oldSuggested(opening);
    if (fact != null) {
      String range = oldRangeText(fact.minYears(), fact.maxYears());
      if (!bounded) return fact.label() + " " + range + ". Experience range not in this search.";
      int rep = Math.floorDiv(fact.minYears() + fact.maxYears(), 2);
      int gap =
          rep > search.experienceMax()
              ? rep - search.experienceMax()
              : rep < search.experienceMin() ? search.experienceMin() - rep : 0;
      String tail =
          gap == 0
              ? "inside your " + Matching.searchYears(search) + "."
              : (gap == 1 ? "1 year outside your " : gap + " years outside your ")
                  + Matching.searchYears(search)
                  + ".";
      return fact.label() + " " + range + ", " + tail;
    }
    return "Experience not stated.";
  }

  private static String expectedOldCheck(Matching.JobOpening opening, Matching.SearchQuery search) {
    boolean bounded = search.experienceMin() != null || search.experienceMax() != null;
    if (!bounded) return "not_applicable:Experience filter is off.";
    if (oldCorrupt(opening)) return "fail:Experience range isn't usable.";
    if (oldStated(opening)) {
      boolean overlap =
          opening.experienceMin() <= search.experienceMax()
              && search.experienceMin() <= opening.experienceMax();
      return overlap
          ? "pass:Employer-stated experience overlaps your search."
          : "fail:Employer asks for "
              + oldRangeText(opening.experienceMin(), opening.experienceMax())
              + ", outside your "
              + Matching.searchYears(search)
              + ".";
    }
    return "unknown:Experience not stated.";
  }

  private static String expectedOldInfo(Matching.JobOpening opening, String provenance) {
    boolean noSkills = opening.skillsRequired().isEmpty() && opening.skillsPreferred().isEmpty();
    if ("employer".equals(provenance)) return noSkills ? "no_skills" : "complete";
    if (opening.employerExperience()
        && (opening.experienceMin() != null || opening.experienceMax() != null)) {
      return "unclear_years";
    }
    return noSkills ? "no_years_or_skills" : "no_years";
  }

  @Test
  void seniorTitlesAloneDoNotEarnFitOrInventExperience() {
    var search =
        query()
            .experience(0, 2)
            .roles(List.of("backend"))
            .locations(List.of("Bengaluru"))
            .workModes(List.of("remote"))
            .build();
    var profile = recent("Java", "SQL", "Go");
    var known =
        matching.score(
            profile,
            search,
            fitJob(List.of("Java", "SQL", "Go"), List.of())
                .experienceMin(1)
                .experienceMax(2)
                .build());
    assertEquals(100, known.score());
    assertEquals("Strong match", known.band());
    for (String title :
        List.of(
            "Engineer",
            "VP / Senior Principal Engineer",
            "VP of Engineering",
            "AVP, Platform Engineering",
            "Director of Engineering",
            "Head of Engineering")) {
      var opening =
          job()
              .title(title)
              .subdomains(List.of("backend"))
              .seniority(title.equals("Engineer") ? "" : "director+")
              .seniorityConfidence(title.equals("Engineer") ? "" : "high")
              .locations(List.of("Bengaluru"))
              .workMode("remote")
              .skillsRequired(List.of("Java", "SQL", "Go"))
              .build();
      var score = matching.score(profile, search, opening);
      assertEquals(90, score.score(), title);
      assertEquals("Possible match", score.band(), title);
      assertFalse(score.experienceVerified(), title);
      assertNull(score.statedExperience(), title);
      assertNull(score.suggestedExperience(), title);
      assertEquals("Experience not stated.", score.reasons().experience(), title);
    }
  }

  @Test
  void unboundedExperienceStaysNeutralAndKeepsItsProvenance() {
    var search =
        query()
            .experience(null, null)
            .roles(List.of("backend"))
            .locations(List.of("Bengaluru"))
            .workModes(List.of("remote"))
            .build();
    var job = fitJob(List.of("Java", "SQL", "Go"), List.of());
    var person = recent("Java", "SQL", "Go");
    var stated = matching.score(person, search, job.build());
    assertScore(stated, 90, "Strong match", 1000, 1000, 500, 1000);
    assertTrue(stated.experienceVerified());
    assertEquals("known", stated.evidence().experience());
    assertEquals("employer", stated.experienceProvenance());
    assertEquals(new Matching.YearRange(4, 6), stated.statedExperience());
    assertEquals(
        "Employer asks for 4–6 years. Experience range not in this search.",
        stated.reasons().experience());

    job.experienceMin(null).experienceMax(null).employerExperience(false);
    var missing = matching.score(person, search, job.build());
    assertScore(missing, 90, "Possible match", 1000, 1000, 500, 1000);
    assertFalse(missing.experienceVerified());
    assertEquals("missing", missing.experienceProvenance());
    assertEquals("Experience not stated.", missing.reasons().experience());

    var inferred = matching.score(person, search, job.suggestion(suggestion("senior")).build());
    assertScore(inferred, 90, "Possible match", 1000, 1000, 500, 1000);
    assertFalse(inferred.experienceVerified());
    assertEquals("inferred", inferred.experienceProvenance());
    assertEquals(
        "Naukri24x7 suggested 5–7 years. Experience range not in this search.",
        inferred.reasons().experience());
  }

  @Test
  void estimateOptInUsesOverlapAndKeepsEmployerEvidenceFirst() {
    var estimate = job().suggestion(suggestion("senior")).build();
    var two = query().experience(2, 2).useEstimatedExperience(true).build();
    var seven =
        query().experience(7, 7).useEstimatedExperience(true).hideUnknownExperience(true).build();
    assertFalse(matching.evaluate(null, two, estimate).passesFilters());
    assertTrue(matching.evaluate(null, seven, estimate).passesFilters());
    assertTrue(matching.evaluate(null, two, job().build()).passesFilters());
    assertFalse(matching.evaluate(null, seven, job().build()).passesFilters());
    var employer =
        job()
            .experienceMin(1)
            .experienceMax(2)
            .employerExperience(true)
            .suggestion(suggestion("senior"))
            .build();
    assertTrue(matching.evaluate(null, two, employer).passesFilters());
    assertFalse(matching.evaluate(null, seven, employer).passesFilters());
    assertNull(matching.score(null, two, employer).suggestedExperience());
  }

  @Test
  void freshnessOrdersABandAndIsNotPartOfTheScore() {
    var older =
        fitJob(List.of("Java", "SQL", "Go"), List.of())
            .postedAt(Instant.parse("2026-11-01T00:00:00Z"))
            .id(3);
    var newer =
        fitJob(List.of("Java", "SQL", "Go"), List.of())
            .postedAt(Instant.parse("2026-12-01T00:00:00Z"))
            .id(4);
    assertEquals(
        matching.score(recent("Java", "SQL", "Go"), fitSearch(), older.build()),
        matching.score(
            recent("Java", "SQL", "Go"), fitSearch(), newer.title("Other title").build()));

    var strong = matching.evaluate(recent("Java", "SQL", "Go"), fitSearch(), older.build());
    var good =
        matching.evaluate(
            profile(names("Matchskill", 2), names("Prefskill", 1)),
            fitSearch(),
            newer
                .skillsRequired(names("Matchskill", 3))
                .skillsPreferred(names("Prefskill", 3))
                .build());
    assertEquals(100, strong.score());
    assertEquals(79, good.score());
    assertTrue(Matching.compare(strong, good) < 0);

    var lower =
        matching.evaluate(
            new Matching.ProfileSignals(
                List.of(signal("Java"), signal("SQL"), signal("Go")),
                List.of(),
                List.of(),
                "",
                "",
                "",
                null),
            fitSearch(),
            job()
                .skillsRequired(List.of("Java", "SQL", "Go"))
                .employerExperience(true)
                .experienceMin(1)
                .experienceMax(2)
                .postedAt(Instant.parse("2026-12-02T00:00:00Z"))
                .id(8)
                .build());
    var higher = good;
    assertEquals(70, lower.score());
    assertEquals("Good match", lower.band());
    assertEquals(higher.band(), lower.band());
    assertTrue(Matching.compare(lower, higher) < 0);

    var sameTimeLowId =
        matching.evaluate(
            Matching.ProfileSignals.empty(),
            query().build(),
            job().postedAt(Instant.parse("2026-12-01T00:00:00Z")).id(3).build());
    var sameTimeHighId =
        matching.evaluate(
            Matching.ProfileSignals.empty(),
            query().build(),
            job().postedAt(Instant.parse("2026-12-01T00:00:00Z")).id(9).build());
    assertTrue(Matching.compare(sameTimeHighId, sameTimeLowId) < 0);
    var undated =
        matching.evaluate(Matching.ProfileSignals.empty(), query().build(), job().id(9).build());
    assertTrue(Matching.compare(sameTimeHighId, undated) < 0);

    var window = query().postedWithinDays(7).build();
    var kept =
        matching.evaluate(
            Matching.ProfileSignals.empty(),
            window,
            job().postedAt(Instant.parse("2026-12-01T00:00:00Z")).build());
    var dropped =
        matching.evaluate(
            Matching.ProfileSignals.empty(),
            window,
            job().id(2).postedAt(Instant.parse("2026-11-01T00:00:00Z")).build());
    assertEquals(65, kept.score());
    assertNull(dropped.score());
    assertEquals(
        matching.score(null, window, keptOpening(kept)),
        matching.score(null, query().build(), keptOpening(kept)));
  }

  @Test
  void allPostingWindowsKeepTheUtcSearchCutoffAndIgnoreDisplayOnlyEvidence() {
    var profile = Matching.ProfileSignals.empty();
    var plain = query().build();
    for (int days : List.of(1, 3, 7, 30)) {
      var window = query().postedWithinDays(days).build();
      var start = DAY.minusDays(days).atStartOfDay(java.time.ZoneOffset.UTC).toInstant();
      var end = DAY.plusDays(1).atStartOfDay(java.time.ZoneOffset.UTC).toInstant();
      for (var inside : List.of(start, end.minusNanos(1))) {
        var opening = job().postedAt(inside).build();
        assertEquals(
            matching.evaluate(profile, plain, opening).score(),
            matching.evaluate(profile, window, opening).score());
      }
      for (var outside : List.of(start.minusNanos(1), end))
        assertNull(matching.evaluate(profile, window, job().postedAt(outside).build()).score());
      assertNull(matching.evaluate(profile, window, job().build()).score());
    }
  }

  @Test
  void minimumMatchHidesWithoutChangingThePercentage() {
    var opening = Matching.JobOpening.empty();
    var shown = matching.evaluate(null, query().build(), opening);
    var edge = matching.evaluate(null, query().minimumMatchPercent(65).build(), opening);
    var hidden = matching.evaluate(null, query().minimumMatchPercent(66).build(), opening);
    assertEquals(65, shown.score());
    assertTrue(edge.shown());
    assertEquals(65, hidden.score());
    assertEquals("Possible match", hidden.band());
    assertFalse(hidden.shown());
    assertFalse(hidden.passesMinimum());
    assertTrue(hidden.passesFilters());
  }

  @Test
  void nationwideKeepsNamedCityPriorityAndRemoteRules() {
    var person = Matching.ProfileSignals.empty();
    var places = List.of("ANYWHERE IN INDIA", "Pune");
    var search = query().locations(places).workModes(List.of("remote")).build();
    var mixed = job().locations(List.of("Madurai", "Pune")).workMode("remote").build();
    var result = score(person, search, mixed);
    assertEquals(1000, result.components().location());
    assertEquals("Pune matches your locations. Work mode is remote.", result.reasons().location());
    var onsite = job().locations(List.of("Madurai")).workMode("onsite").build();
    assertFalse(matching.evaluate(person, search, onsite).passesFilters());
    var remote = job().workMode("remote").remoteScope("india").build();
    assertFalse(matching.evaluate(person, search, remote).passesFilters());
    var optedIn = query().locations(places).remoteIndia(true).hideUnknownLocation(true).build();
    assertTrue(matching.evaluate(person, optedIn, remote).passesFilters());
    assertTrue(score(person, optedIn, remote).reasons().location().startsWith("Remote, open"));
    assertEquals(500, score(person, search, job().build()).components().location());
  }

  @Test
  void filtersDistinguishMissingEvidenceFromAKnownMiss() {
    var person = recent("Kubernetes", "Java");
    var bengaluru = query().locations(List.of("Bengaluru")).build();
    var unknownPlace = matching.evaluate(person, bengaluru, job().locationUnknown(true).build());
    assertEquals("unknown", check(unknownPlace, "location").outcome());
    assertNotNull(unknownPlace.score());
    var hidden =
        matching.evaluate(
            person,
            query().locations(List.of("Bengaluru")).hideUnknownLocation(true).build(),
            job().build());
    assertEquals("fail", check(hidden, "location").outcome());
    assertEquals("Location not stated.", check(hidden, "location").detail());
    assertNull(hidden.score());
    var elsewhere = matching.evaluate(person, bengaluru, job().locations(List.of("Pune")).build());
    assertEquals("fail", check(elsewhere, "location").outcome());
    assertEquals("Outside your locations.", check(elsewhere, "location").detail());
    var relocate =
        matching.evaluate(
            person,
            query().locations(List.of("Bengaluru")).relocate(true).build(),
            job().locations(List.of("Pune")).build());
    assertFalse(relocate.passesFilters());

    var remote =
        matching.evaluate(
            person,
            query().remoteIndia(true).build(),
            job().workMode("remote").remoteScope("india").build());
    assertEquals("pass", check(remote, "location").outcome());
    var unproven =
        matching.evaluate(
            person,
            query().remoteIndia(true).build(),
            job().workMode("remote").remoteScope("").build());
    assertEquals("unknown", check(unproven, "location").outcome());

    assertEquals(
        "fail",
        check(
                matching.evaluate(
                    person,
                    query().field("software_it").build(),
                    job().domains(List.of("hardware_electronics")).build()),
                "field")
            .outcome());
    assertEquals(
        "unknown",
        check(
                matching.evaluate(person, query().field("software_it").build(), job().build()),
                "field")
            .outcome());
    assertNull(matching.evaluate(person, query().field("nope").build(), job().build()).score());
    assertEquals(
        "not_applicable",
        check(
                matching.evaluate(
                    person,
                    query().roles(List.of("not_a_role")).build(),
                    job().subdomains(List.of("backend")).build()),
                "roles")
            .outcome());
    assertNull(
        matching
            .evaluate(
                person,
                query().roles(List.of("backend")).build(),
                job().subdomains(List.of("frontend")).build())
            .score());
    assertNotNull(
        matching
            .evaluate(person, query().roles(List.of("backend")).build(), job().build())
            .score());

    assertEquals(
        "fail",
        check(
                matching.evaluate(
                    person,
                    query().jobTypes(List.of("full_time")).build(),
                    job().jobType("internship").build()),
                "job_type")
            .outcome());
    assertEquals(
        "unknown",
        check(
                matching.evaluate(
                    person, query().jobTypes(List.of("internship")).build(), job().build()),
                "job_type")
            .outcome());
    assertEquals(
        "pass",
        check(
                matching.evaluate(
                    person,
                    query().jobTypes(List.of("full_time")).build(),
                    job().jobType("full-time").build()),
                "job_type")
            .outcome());
    assertEquals(
        "fail",
        check(
                matching.evaluate(
                    person,
                    query().jobTypes(List.of("internship")).build(),
                    job().jobType("apprenticeship").build()),
                "job_type")
            .outcome());
    assertEquals(
        "unknown",
        check(
                matching.evaluate(
                    person, query().workModes(List.of("remote")).build(), job().build()),
                "work_mode")
            .outcome());
    assertEquals(
        "fail",
        check(
                matching.evaluate(
                    person,
                    query().workModes(List.of("remote")).build(),
                    job().workMode("onsite").build()),
                "work_mode")
            .outcome());

    var mustHave = query().mustHaveSkills(List.of("js", "javascript")).build();
    var listsIt =
        matching.evaluate(
            Matching.ProfileSignals.empty(),
            mustHave,
            job().skillsRequired(List.of("JavaScript")).build());
    var listsOther =
        matching.evaluate(
            Matching.ProfileSignals.empty(),
            mustHave,
            job().id(2).skillsPreferred(List.of("Python")).build());
    var listsNone = matching.evaluate(recent("JavaScript"), mustHave, job().id(3).build());
    assertEquals("pass", check(listsIt, "must_have").outcome());
    assertTrue(listsIt.passesFilters());
    assertEquals("fail", check(listsOther, "must_have").outcome());
    assertEquals("Job doesn't list JavaScript.", check(listsOther, "must_have").detail());
    assertNull(listsOther.score());
    assertEquals("unknown", check(listsNone, "must_have").outcome());
    assertNotNull(listsNone.score());
    assertNotEquals(listsIt.passesFilters(), listsOther.passesFilters());

    assertNull(
        matching
            .evaluate(person, query().excludeCompanies(List.of("example")).build(), job().build())
            .score());
    assertNotNull(
        matching
            .evaluate(
                person,
                query().excludeCompanies(List.of("example")).build(),
                job().company("").build())
            .score());
    assertNull(
        matching
            .evaluate(person, query().includeCompanies(List.of("Other")).build(), job().build())
            .score());
    assertNull(
        matching
            .evaluate(
                person,
                query().minimumSalaryInr(200000).build(),
                job().salaryMinInr(100000).build())
            .score());
    assertNotNull(
        matching.evaluate(person, query().minimumSalaryInr(200000).build(), job().build()).score());
    assertNull(
        matching.evaluate(person, query().hideUnstatedSalary(true).build(), job().build()).score());
  }

  @Test
  void educationAndBatchStayExplicit() {
    var person =
        new Matching.ProfileSignals(
            List.of(), List.of(), List.of(), "B.Tech", "Computer Science", "7.1 CGPA", 2026);
    var base = query().educationEligibility(true).build();
    assertNull(matching.evaluate(person, base, job().educationLevel("master's").build()).score());
    var equivalent =
        matching.evaluate(
            person, base, job().educationLevel("master's").equivalentExperience(true).build());
    assertEquals("pass", check(equivalent, "education_level").outcome());
    assertNotNull(equivalent.score());
    var unstated =
        matching.evaluate(
            Matching.ProfileSignals.empty(), base, job().educationLevel("master's").build());
    assertEquals("unknown", check(unstated, "education_level").outcome());
    assertNotNull(unstated.score());
    assertNull(matching.evaluate(person, base, job().batchYears(List.of(2024)).build()).score());
    assertNotNull(
        matching.evaluate(person, base, job().educationLevel("bachelor's").build()).score());
    assertNull(matching.evaluate(person, base, job().minCgpa("8").build()).score());
    var percentGrade =
        new Matching.ProfileSignals(List.of(), List.of(), List.of(), "B.Tech", "CS", "80%", 2026);
    var unit = matching.evaluate(percentGrade, base, job().minCgpa("8").build());
    assertEquals("unknown", check(unit, "cgpa").outcome());
    assertNotNull(unit.score());
    assertEquals(
        "pass",
        check(matching.evaluate(percentGrade, base, job().minPercent("70").build()), "percent")
            .outcome());
    assertNull(
        matching.evaluate(person, base, job().educationFields(List.of("ECE")).build()).score());
    assertEquals(
        "pass",
        check(
                matching.evaluate(
                    person, base, job().educationFields(List.of("any degree")).build()),
                "education_fields")
            .outcome());
    var off = matching.evaluate(person, query().build(), job().educationLevel("master's").build());
    assertEquals("not_applicable", check(off, "education").outcome());
    assertNotNull(off.score());
    assertEquals(
        matching.score(person, query().build(), job().build()).score(),
        matching.score(person, query().build(), job().educationLevel("PhD").build()).score());
  }

  @Test
  void documentsUseTheCatalogAndIgnoreUnusedProfileFields() throws Exception {
    var advanced =
        Matching.ProfileSignals.fromDocument(
            JSON.readTree(
                "{\"skills\":[{\"name\":\"k8s\",\"custom\":false,\"level\":\"advanced\",\"years\":9}]}"));
    var beginner =
        Matching.ProfileSignals.fromDocument(
            JSON.readTree(
                "{\"skills\":[{\"name\":\"k8s\",\"custom\":false,\"level\":\"beginner\",\"years\":1}]}"));
    var opening = job().skillsRequired(List.of("Kubernetes")).build();
    assertEquals(
        matching.score(advanced, query().build(), opening),
        matching.score(beginner, query().build(), opening));
    assertEquals(
        List.of("Kubernetes"),
        matching.score(advanced, query().build(), opening).reasons().matchedSkills());
    assertEquals(233, matching.score(advanced, query().build(), opening).components().skills());

    var document =
        Matching.ProfileSignals.fromDocument(
            JSON.readTree(
                "{\"skills\":[{\"name\":\"k8s\"}],\"experience\":[{\"skills\":[{\"name\":\"postgres\"}],\"end\":\"2026-11\"}],\"education\":[{\"degree\":\"B.Tech\",\"branch\":\"Computer"
                    + " Science\",\"grade\":\"8.5 CGPA\"}],"
                    + "\"availability\":{\"graduation\":\"2026-06-01\"},\"preferences\":{\"roles\":[\"frontend\"]}}"));
    assertEquals(2026, document.graduationYear());
    var eligible =
        job()
            .skillsRequired(List.of("PostgreSQL"))
            .educationLevel("bachelor's")
            .educationFields(List.of("CS"))
            .batchYears(List.of(2026))
            .minCgpa("8")
            .build();
    var result = matching.evaluate(document, query().educationEligibility(true).build(), eligible);
    assertTrue(result.shown());
    assertEquals(List.of("PostgreSQL"), result.reasons().matchedSkills());
    assertEquals(333, result.components().skills());
    assertEquals("Roles not stated.", result.reasons().role());

    var preferences =
        Matching.SearchQuery.fromPreferences(
            JSON.readTree(
                "{\"roles\":[\"backend\",\"not_a_role\"],\"jobTypes\":[\"full_time\"],\"workModes\":[\"remote\"],"
                    + "\"locations\":[\"Bengaluru\"],\"relocate\":true,\"remoteIndia\":true}"),
            DAY);
    assertNull(preferences.experienceMin());
    var matched =
        matching.evaluate(
            document,
            preferences,
            job()
                .subdomains(List.of("backend"))
                .jobType("full-time")
                .workMode("remote")
                .remoteScope("apac")
                .locations(List.of("Bengaluru, Karnataka"))
                .build());
    assertTrue(matched.passesFilters());
    assertTrue(matched.reasons().role().startsWith("Backend matches"));

    var stored =
        Matching.JobOpening.fromStored(
            7,
            "Backend Engineer",
            "Example",
            List.of("software_it"),
            List.of("embedded_firmware"),
            List.of("Bengaluru"),
            false,
            "hybrid",
            "india",
            "full-time",
            null,
            null,
            false,
            Instant.parse("2026-12-01T00:00:00Z"),
            null,
            JSON.readTree(
                "{\"seniority\":{\"value\":\"senior\",\"confidence\":\"high\"},\"skills_required\":{\"value\":[\"js\",\"k8s\",\"k8s\"]},\"exp_min\":{\"value\":4}}"));
    assertTrue(stored.employerExperience());
    assertEquals(4, stored.experienceMin());
    assertNull(stored.experienceMax());
    var scored =
        matching.score(
            recent("js", "k8s"),
            query().experience(0, 10).roles(List.of("embedded_firmware")).build(),
            stored);
    assertEquals("employer", scored.experienceProvenance());
    assertNull(scored.suggestedExperience());
    assertEquals(List.of("JavaScript", "Kubernetes"), scored.reasons().matchedSkills());
    assertTrue(scored.reasons().role().startsWith("Embedded / firmware matches"));

    var yearsOnly =
        Matching.JobOpening.fromStored(
            8,
            "Engineer",
            "Example",
            List.of(),
            List.of(),
            List.of(),
            true,
            "",
            "",
            "",
            null,
            null,
            false,
            null,
            null,
            JSON.readTree("{\"seniority\":{\"value\":\"senior\",\"confidence\":\"medium\"}}"));
    assertFalse(yearsOnly.employerExperience());
    assertNull(matching.score(null, query().build(), yearsOnly).suggestedExperience());
  }

  @Test
  void incompleteInputsDoNotThrowAndTheScoreIsDeterministic() {
    assertDoesNotThrow(() -> matching.score(null, null, null));
    assertDoesNotThrow(() -> new Matching.ProfileSignals(null, null, null, null, null, null, null));
    assertDoesNotThrow(() -> job().skillsRequired(null).locations(null).build());
    var missing = matching.evaluate(null, null, null);
    assertNull(missing.score());
    assertEquals("fail", check(missing, "opening").outcome());
    var person = recent("Java");
    var search = fitSearch();
    var opening = fitJob(List.of("Java"), List.of()).build();
    assertEquals(matching.score(person, search, opening), matching.score(person, search, opening));
    assertEquals(
        matching.evaluate(person, search, opening), matching.evaluate(person, search, opening));
  }

  @Test
  void suggestionFactIsValidatedAndEmployerYearsSuppressIt() {
    assertEquals(suggestion("senior"), suggestion("senior"));
    assertEquals(6, suggestion("lead/staff").minYears());
    assertEquals(9, suggestion("lead/staff").maxYears());
    assertEquals(10, suggestion("principal").minYears());
    assertEquals(14, suggestion("principal").maxYears());
    assertNull(
        suggestionJson(
            "{\"suggested_experience\":{\"min_years\":5,\"max_years\":8,\"cohort\":\"senior\",\"label\":\"Naukri24x7"
                + " suggested\",\"source\":\"title\",\"confidence\":\"medium\",\"method\":\"employer-median"
                + " nearest-rank middle"
                + " half\",\"evidence_date\":\"2026-12-02\",\"evidence_employers\":39,\"evidence_posts\":100}}"));
    assertNull(
        suggestionJson(
            "{\"suggested_experience\":{\"min_years\":5,\"max_years\":7,\"cohort\":\"senior\",\"label\":\"suggested\",\"source\":\"title\",\"confidence\":\"medium\",\"method\":\"employer-median"
                + " nearest-rank middle"
                + " half\",\"evidence_date\":\"2026-12-02\",\"evidence_employers\":39,\"evidence_posts\":100}}"));
    assertNull(
        suggestionJson(
            "{\"suggested_experience\":{\"min_years\":5.5,\"max_years\":7,\"cohort\":\"senior\",\"label\":\"Naukri24x7"
                + " suggested\",\"source\":\"title\",\"confidence\":\"medium\",\"method\":\"employer-median"
                + " nearest-rank middle"
                + " half\",\"evidence_date\":\"2026-12-02\",\"evidence_employers\":39,\"evidence_posts\":100}}"));
    assertNull(suggestionJson("{}"));
    assertNull(Matching.readSuggestion(null));

    var legacy =
        Matching.JobOpening.fromStored(
            9,
            "Senior Engineer",
            "Example",
            List.of(),
            List.of(),
            List.of(),
            false,
            "",
            "",
            "",
            0,
            1,
            false,
            null,
            null,
            suggestionDetails("senior"));
    assertTrue(legacy.employerExperience());
    assertNull(legacy.suggestion());
    assertEquals(
        "employer",
        matching.score(null, query().experience(0, 2).build(), legacy).experienceProvenance());

    var oneSided =
        Matching.JobOpening.fromStored(
            10,
            "Engineer",
            "Example",
            List.of(),
            List.of(),
            List.of(),
            false,
            "",
            "",
            "",
            4,
            null,
            false,
            null,
            null,
            suggestionDetails("senior"));
    assertTrue(oneSided.employerExperience());
    assertNull(oneSided.suggestion());

    var zero =
        job()
            .employerExperience(true)
            .experienceMin(0)
            .experienceMax(0)
            .suggestion(suggestion("senior"))
            .build();
    assertNull(matching.score(null, query().experience(0, 1).build(), zero).suggestedExperience());
    assertEquals(
        "employer",
        matching.score(null, query().experience(0, 1).build(), zero).experienceProvenance());

    var onlySuggested =
        Matching.JobOpening.fromStored(
            11,
            "Senior Engineer",
            "Example",
            List.of(),
            List.of(),
            List.of(),
            false,
            "",
            "",
            "",
            null,
            null,
            false,
            null,
            null,
            suggestionDetails("senior"));
    assertFalse(onlySuggested.employerExperience());
    assertEquals(suggestion("senior"), onlySuggested.suggestion());
    var unbound = matching.score(null, query().build(), onlySuggested);
    assertEquals(500, unbound.components().experience());
    assertTrue(unbound.reasons().experience().startsWith("Naukri24x7 suggested 5–7 years."));
  }

  @Test
  void preparedSkillsCanScoreTwoListings() {
    var person = recent("Java", "Python");
    var prepared = matching.prepare(person, DAY);
    assertEquals(prepared, matching.prepare(person, DAY));
    var java = job().skillsRequired(List.of("Java")).build();
    var go = job().id(2).skillsRequired(List.of("Go")).build();
    var search = query().build();
    assertEquals(
        matching.score(person, search, java), matching.scorePrepared(prepared, search, java));
    assertEquals(333, matching.scorePrepared(prepared, search, java).components().skills());
    assertEquals(0, matching.scorePrepared(prepared, search, go).components().skills());
  }

  @Test
  void scoringTypeIsNotARoute() {
    assertTrue(Matching.class.isAnnotationPresent(Component.class));
    assertFalse(Matching.class.isAnnotationPresent(RestController.class));
    for (var method : Matching.class.getDeclaredMethods()) {
      for (var annotation : method.getAnnotations()) {
        assertFalse(annotation.annotationType().getSimpleName().endsWith("Mapping"));
      }
    }
  }

  private static Matching.Scored score(
      Matching.ProfileSignals profile, Matching.SearchQuery search, Matching.JobOpening opening) {
    var scored = matching.score(profile, search, opening);
    assertEquals(scored.score(), Matching.percentage(scored.components()));
    return scored;
  }

  private static void assertScore(
      Matching.Scored scored,
      int percentage,
      String band,
      int skills,
      int role,
      int experience,
      int location) {
    assertEquals(percentage, scored.score());
    assertEquals(band, scored.band());
    assertEquals(new Matching.Components(skills, role, experience, location), scored.components());
  }

  private static Matching.Components parts(int skills, int role, int experience, int location) {
    return new Matching.Components(skills, role, experience, location);
  }

  private static Matching.SearchQuery.Builder query() {
    return Matching.SearchQuery.builder().asOf(DAY);
  }

  private static Matching.JobOpening.Builder job() {
    return Matching.JobOpening.builder().id(1).title("Engineer").company("Example");
  }

  private static Matching.SearchQuery fitSearch() {
    return query()
        .roles(List.of("backend"))
        .experience(0, 10)
        .locations(List.of("Bengaluru"))
        .workModes(List.of("remote"))
        .build();
  }

  private static Matching.JobOpening.Builder fitJob(List<String> required, List<String> preferred) {
    return job()
        .subdomains(List.of("backend"))
        .seniority("senior")
        .seniorityConfidence("high")
        .employerExperience(true)
        .experienceMin(4)
        .experienceMax(6)
        .locations(List.of("Bengaluru"))
        .workMode("remote")
        .skillsRequired(required)
        .skillsPreferred(preferred);
  }

  private static Matching.SearchQuery missSearch() {
    return query()
        .experience(0, 1)
        .locations(List.of("Bengaluru"))
        .workModes(List.of("remote"))
        .build();
  }

  private static Matching.JobOpening missJob(List<String> required) {
    return missJob(required, List.of());
  }

  private static Matching.JobOpening missJob(List<String> required, List<String> preferred) {
    return job()
        .employerExperience(true)
        .experienceMin(20)
        .experienceMax(20)
        .locations(List.of("Pune"))
        .workMode("onsite")
        .skillsRequired(required)
        .skillsPreferred(preferred)
        .build();
  }

  private static Matching.SearchQuery zeroSearch() {
    return query()
        .roles(List.of("backend"))
        .experience(0, 1)
        .locations(List.of("Bengaluru"))
        .workModes(List.of("remote"))
        .build();
  }

  private static Matching.JobOpening zeroJob(List<String> required) {
    return zeroJob(required, List.of());
  }

  private static Matching.JobOpening zeroJob(List<String> required, List<String> preferred) {
    return job()
        .subdomains(List.of("frontend"))
        .employerExperience(true)
        .experienceMin(20)
        .experienceMax(20)
        .locations(List.of("Pune"))
        .workMode("onsite")
        .skillsRequired(required)
        .skillsPreferred(preferred)
        .build();
  }

  private static int experience(String jobYears, Integer searchMin, Integer searchMax) {
    Integer min;
    Integer max;
    if (jobYears.endsWith("+")) {
      min = Integer.valueOf(jobYears.substring(0, jobYears.length() - 1));
      max = null;
    } else if (jobYears.startsWith("up to ")) {
      min = null;
      max = Integer.valueOf(jobYears.substring("up to ".length()));
    } else if (jobYears.contains("-")) {
      var ends = jobYears.split("-");
      min = Integer.valueOf(ends[0]);
      max = Integer.valueOf(ends[1]);
    } else {
      min = Integer.valueOf(jobYears);
      max = min;
    }
    return matching
        .score(
            Matching.ProfileSignals.empty(),
            query().experience(searchMin, searchMax).build(),
            fitOpening(min, max))
        .components()
        .experience();
  }

  private static Matching.JobOpening fitOpening(Integer min, Integer max) {
    return job().employerExperience(true).experienceMin(min).experienceMax(max).build();
  }

  private static Matching.ProfileSignals recent(String... names) {
    var skills = new ArrayList<Matching.SkillSignal>();
    var uses = new ArrayList<Matching.SkillUse>();
    for (String name : names) {
      skills.add(signal(name));
      uses.add(use(name, DAY, true));
    }
    return new Matching.ProfileSignals(skills, List.of(), uses, "", "", "", null);
  }

  private static Matching.ProfileSignals custom(String prefix, int count) {
    return profile(names(prefix, count), List.of());
  }

  private static Matching.ProfileSignals profile(List<String> required, List<String> preferred) {
    var skills = new ArrayList<Matching.SkillSignal>();
    var uses = new ArrayList<Matching.SkillUse>();
    for (String name : required) {
      skills.add(new Matching.SkillSignal(name, true));
      uses.add(new Matching.SkillUse(name, true, DAY, false, true));
    }
    for (String name : preferred) {
      skills.add(new Matching.SkillSignal(name, true));
      uses.add(new Matching.SkillUse(name, true, DAY, false, true));
    }
    return new Matching.ProfileSignals(skills, List.of(), uses, "", "", "", null);
  }

  private static List<String> names(String prefix, int count) {
    var out = new ArrayList<String>();
    for (int i = 0; i < count; i++) out.add(prefix + i);
    return out;
  }

  private static Matching.SkillSignal signal(String name) {
    return new Matching.SkillSignal(name, false);
  }

  private static Matching.SkillUse use(String name, LocalDate end, boolean endKnown) {
    return new Matching.SkillUse(name, false, end, false, endKnown);
  }

  private static Matching.SuggestedExperience suggestion(String cohort) {
    String years =
        switch (cohort) {
          case "senior" ->
              "\"min_years\":5,\"max_years\":7,\"cohort\":\"senior\",\"evidence_employers\":39,\"evidence_posts\":100";
          case "lead/staff" ->
              "\"min_years\":6,\"max_years\":9,\"cohort\":\"lead/staff\",\"evidence_employers\":33,\"evidence_posts\":101";
          case "principal" ->
              "\"min_years\":10,\"max_years\":14,\"cohort\":\"principal\",\"evidence_employers\":29,\"evidence_posts\":97";
          default -> throw new IllegalArgumentException(cohort);
        };
    return suggestionJson(
        "{\"suggested_experience\":{"
            + years
            + ",\"label\":\"Naukri24x7"
            + " suggested\",\"source\":\"title\",\"confidence\":\"medium\",\"method\":\"employer-median"
            + " nearest-rank middle half\",\"evidence_date\":\"2026-12-02\"}}");
  }

  private static Matching.SuggestedExperience suggestionJson(String json) {
    return Matching.readSuggestion(JSON.readTree(json));
  }

  private static tools.jackson.databind.JsonNode suggestionDetails(String cohort) {
    suggestion(cohort);
    return JSON.readTree(
        "{\"suggested_experience\":"
            + switch (cohort) {
              case "senior" ->
                  "{\"min_years\":5,\"max_years\":7,\"cohort\":\"senior\",\"evidence_employers\":39,\"evidence_posts\":100,\"label\":\"Naukri24x7"
                      + " suggested\",\"source\":\"title\",\"confidence\":\"medium\",\"method\":\"employer-median"
                      + " nearest-rank middle half\",\"evidence_date\":\"2026-12-02\"}";
              default -> throw new IllegalArgumentException(cohort);
            }
            + "}");
  }

  private static Matching.Prerequisite check(Matching.Result result, String id) {
    return result.prerequisites().stream()
        .filter(item -> item.id().equals(id))
        .findFirst()
        .orElseThrow();
  }

  private static Matching.JobOpening keptOpening(Matching.Result result) {
    return job().id(result.openingId()).postedAt(result.postedAt()).build();
  }
}
