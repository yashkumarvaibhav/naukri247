package tech.naukri247.accounts;

import java.time.Instant;
import java.time.LocalDate;
import java.time.YearMonth;
import java.time.ZoneOffset;
import java.time.format.DateTimeParseException;
import java.util.ArrayList;
import java.util.Collections;
import java.util.Comparator;
import java.util.HashMap;
import java.util.HashSet;
import java.util.LinkedHashMap;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.Objects;
import java.util.Set;
import java.util.regex.Pattern;
import java.util.stream.Stream;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.stereotype.Component;
import tools.jackson.databind.JsonNode;

/**
 * Rule-based match for one opening. There is no database read, HTTP route, or stored personal data.
 * {@link #evaluate} is the entry point for a private search: hard filters first, then the score.
 * {@link #score} is only the percentage and can be called after the same filters have already been
 * applied.
 *
 * <p>Weights are skills {@value #SKILLS}, role {@value #ROLE}, experience {@value #EXPERIENCE}, and
 * location/work mode {@value #LOCATION}. Each part is a per-mille of its weight. An empty skill
 * profile earns half credit. Otherwise an empty job list earns 150, and listed skills use a total
 * weight bounded between three and six required skills. Freshness is outside the percentage. {@link
 * #compare} orders a band by posted time, then id.
 *
 * <p>Employer years count only when {@code employerExperience} is set. A numeric estimate is used
 * only when those years are absent and {@code details.suggested_experience} validates as the
 * crawler's calibrated fact. A search can opt into using that estimate in the experience filter.
 * Role fit uses search target overlap, with full credit for an unrestricted search and half for
 * unstated job roles when targets are selected. Title seniority is descriptive.
 */
@Component
public class Matching {
  public static final int SKILLS = 50;
  public static final int ROLE = 20;
  public static final int EXPERIENCE = 20;
  public static final int LOCATION = 10;
  public static final int REQUIRED_SKILL = 3;
  public static final int PREFERRED_SKILL = 1;

  static final int LISTED = 700;
  static final int USED = 850;
  static final int RECENT = 1000;
  static final int HALF = 500;
  private static final int NO_JOB_SKILLS = 150;
  static final int RECENT_MONTHS = 24;
  static final int FALLOFF_YEARS = 5;
  static final int SKILL_CAP = 200;

  private final ProfileCatalog catalog;
  private final Map<String, String> roleNames;

  private final RoleLabels labels;

  public Matching(ProfileCatalog catalog) {
    this(catalog, null);
  }

  @Autowired
  Matching(ProfileCatalog catalog, RoleLabels labels) {
    this.labels = labels;
    this.catalog = catalog;
    var names = new LinkedHashMap<String, String>();
    for (var role : catalog.document.get("roles")) {
      names.put(role.get("id").asText(), role.get("name").asText());
    }
    roleNames = Collections.unmodifiableMap(names);
  }

  private boolean readRoles() {
    return labels != null && labels.enabled();
  }

  /** Hard filters only. The minimum-match check is applied in {@link #evaluate} after scoring. */
  public List<Prerequisite> prerequisites(
      ProfileSignals profile, SearchQuery search, JobOpening opening) {
    if (opening == null) {
      return List.of(fail("opening", "Opening is missing."));
    }
    ProfileSignals person = profile == null ? ProfileSignals.empty() : profile;
    SearchQuery query = search == null ? SearchQuery.off(null) : search;
    var checks = new ArrayList<Prerequisite>();
    checks.add(fieldCheck(query, opening));
    checks.add(roleCheck(query, opening));
    checks.add(experienceCheck(query, opening));
    checks.add(jobTypeCheck(query, opening));
    checks.add(workModeCheck(query, opening));
    checks.add(locationCheck(query, opening));
    checks.add(mustHaveCheck(query, opening));
    if (!query.educationEligibility()) {
      checks.add(na("education", "Education filter is off."));
    } else {
      checks.add(levelCheck(person, opening));
      checks.add(fieldOfStudyCheck(person, opening));
      checks.add(batchCheck(person, opening));
      checks.add(cgpaCheck(person, opening));
      checks.add(percentCheck(person, opening));
    }
    checks.add(includeCheck(query, opening));
    checks.add(excludeCheck(query, opening));
    checks.add(postedCheck(query, opening));
    checks.add(salaryCheck(query, opening));
    return List.copyOf(checks);
  }

  /**
   * Skill strengths for one profile at one search date. Safe to reuse across openings. It does not
   * include education or the search.
   */
  public PreparedSkills prepare(ProfileSignals profile, LocalDate asOf) {
    ProfileSignals person = profile == null ? ProfileSignals.empty() : profile;
    return new PreparedSkills(index(person, asOf).strength());
  }

  /**
   * Percentage, band, and reasons. Does not apply hard filters and does not read posted time,
   * salary, education, companies, or the fresher-friendly flag.
   */
  public Scored score(ProfileSignals profile, SearchQuery search, JobOpening opening) {
    SearchQuery query = search == null ? SearchQuery.off(null) : search;
    return scorePrepared(prepare(profile, query.asOf()), query, opening);
  }

  /**
   * Same percentage as {@link #score(ProfileSignals, SearchQuery, JobOpening)} for skills prepared
   * once. A separate name keeps {@code score(null, …)} meaning an empty profile.
   */
  public Scored scorePrepared(PreparedSkills prepared, SearchQuery search, JobOpening opening) {
    return scorePrepared(prepared, search, opening, 0);
  }

  /**
   * The same score moved by {@code points} for matching by meaning ({@link JobVectors}). Bands and
   * every later check use the moved percentage. 0 points give the rule-based score unchanged.
   */
  Scored scorePrepared(
      PreparedSkills prepared, SearchQuery search, JobOpening opening, int points) {
    return scorePrepared(
        prepared, search, opening, new JobVectors.Signal(points, false, Double.NaN));
  }

  Scored scorePrepared(
      PreparedSkills prepared, SearchQuery search, JobOpening opening, JobVectors.Signal signal) {
    return new RankingScorer(prepared, search).score(opening, signal);
  }

  private record SkillInputs(
      List<String> skillsRequired, List<String> skillsPreferred, boolean combined) {}

  private record RoleInputs(
      List<String> subdomains, String seniority, String seniorityConfidence, boolean near) {}

  record RankScore(
      int score, int rankPercent, String band, Components components, String levelReason) {}

  // One stream, one immutable profile and search. Reuse individual components only for
  // adjacent equal inputs. Never reuse a job's vector, level deduction or final score.
  final class RankingScorer {
    private final Indexed index;
    private final SearchQuery query;
    private SkillInputs lastSkills;
    private SkillPart skills;
    private RoleInputs lastRoles;
    private RolePart roles;
    private JobOpening previous;
    private ExpPart experience;
    private LocPart location;

    RankingScorer(PreparedSkills prepared, SearchQuery search) {
      index = new Indexed(prepared == null ? Map.of() : prepared.strength());
      query = search == null ? SearchQuery.off(null) : search;
    }

    Scored score(JobOpening opening, JobVectors.Signal signal) {
      JobOpening job = opening == null ? JobOpening.empty() : opening;
      var result = rank(job, signal);
      String line = experience.line;
      if (!result.levelReason.isEmpty()) line += "\n" + result.levelReason;
      return new Scored(
          result.score,
          result.rankPercent,
          result.band,
          result.components,
          new Evidence(skills.evidence, roles.evidence, experience.evidence, location.evidence),
          new Reasons(skills.matched, skills.missing, line, location.line, roles.line),
          experience.provenance,
          experience.stated,
          experience.suggested);
    }

    // Ranking needs both percentages and the band, but only cards need assembled reasons.
    RankScore rank(JobOpening job, JobVectors.Signal signal) {
      var skillInputs =
          new SkillInputs(job.skillsRequired(), job.skillsPreferred(), signal.combined());
      if (!skillInputs.equals(lastSkills)) {
        skills = skillPart(index, skillInputs);
        lastSkills = skillInputs;
      }
      var labels =
          new RoleInputs(
              job.subdomains(),
              job.seniority(),
              job.seniorityConfidence(),
              signal.combined() || readRoles());
      if (!labels.equals(lastRoles)) {
        roles = rolePart(query, labels);
        lastRoles = labels;
      }
      if (previous == null
          || previous.employerExperience() != job.employerExperience()
          || !Objects.equals(previous.experienceMin(), job.experienceMin())
          || !Objects.equals(previous.experienceMax(), job.experienceMax())
          || !Objects.equals(previous.fresherTier(), job.fresherTier())
          || !Objects.equals(previous.suggestion(), job.suggestion())) {
        experience = experiencePart(query, job);
      }
      if (previous == null
          || !previous.locations().equals(job.locations())
          || previous.locationUnknown() != job.locationUnknown()
          || !previous.workMode().equals(job.workMode())
          || !previous.remoteScope().equals(job.remoteScope())) {
        location = locationPart(query, job);
      }
      previous = job;
      var parts = new Components(skills.milli, roles.milli, experience.milli, location.milli);
      boolean stated = "employer".equals(experience.provenance);
      if (signal.combined()) {
        var years = query.experienceMax() == null ? query.experienceMin() : query.experienceMax();
        var marks =
            ScoringF.marks(parts, signal.cosine(), !query.roles().isEmpty(), job.jobLevel(), years);
        int shown = marks.shown(stated);
        return new RankScore(shown, marks.percent(), band(shown), parts, marks.reason());
      }
      int percent = Math.max(0, Math.min(100, percentage(parts) + signal.points()));
      return new RankScore(
          percent, percent, band(stated ? percent : Math.min(percent, 59)), parts, "");
    }
  }

  /** Filters, then the score when they pass, then the minimum-match filter. */
  public Result evaluate(ProfileSignals profile, SearchQuery search, JobOpening opening) {
    SearchQuery query = search == null ? SearchQuery.off(null) : search;
    return evaluate(profile, prepare(profile, query.asOf()), query, opening);
  }

  /**
   * Same evaluation with skill strengths prepared once. Education filters still read {@code
   * profile}.
   */
  public Result evaluate(
      ProfileSignals profile, PreparedSkills prepared, SearchQuery search, JobOpening opening) {
    var checks = new ArrayList<>(prerequisites(profile, search, opening));
    boolean passes = checks.stream().noneMatch(check -> check.outcome().equals("fail"));
    if (!passes || opening == null) {
      return new Result(
          opening == null ? 0 : opening.id(),
          false,
          false,
          false,
          null,
          null,
          null,
          null,
          null,
          null,
          null,
          null,
          List.copyOf(checks),
          opening == null ? null : opening.postedAt());
    }
    Scored scored = scorePrepared(prepared, search, opening);
    SearchQuery query = search == null ? SearchQuery.off(null) : search;
    Prerequisite minimum = minimumCheck(query, scored.score());
    checks.add(minimum);
    boolean meets = !minimum.outcome().equals("fail");
    return new Result(
        opening.id(),
        true,
        meets,
        meets,
        scored.score(),
        scored.band(),
        scored.components(),
        scored.evidence(),
        scored.reasons(),
        scored.experienceProvenance(),
        scored.statedExperience(),
        scored.suggestedExperience(),
        List.copyOf(checks),
        opening.postedAt());
  }

  /** Rounds per-mille parts with the fixed weights. Half rounds away from zero. */
  public static int percentage(Components components) {
    long total =
        (long) components.skills() * SKILLS
            + (long) components.role() * ROLE
            + (long) components.experience() * EXPERIENCE
            + (long) components.location() * LOCATION;
    long rounded = (total + 500) / 1000;
    return (int) Math.max(0, Math.min(100, rounded));
  }

  public static String band(int score) {
    int bounded = Math.max(0, Math.min(100, score));
    if (bounded >= 80) return "Strong match";
    if (bounded >= 60) return "Good match";
    if (bounded >= 40) return "Possible match";
    return "Show more";
  }

  /** Band, then newer {@code postedAt} first (missing time last), then higher id. Not a rescore. */
  public static int compare(Result left, Result right) {
    int bandOrder = Integer.compare(bandRank(left.band()), bandRank(right.band()));
    if (bandOrder != 0) return bandOrder;
    int timeOrder = compareTime(left.postedAt(), right.postedAt());
    if (timeOrder != 0) return timeOrder;
    return Long.compare(right.openingId(), left.openingId());
  }

  public record SkillSignal(String name, boolean custom) {
    public SkillSignal {
      name = name == null ? "" : name.strip();
    }
  }

  public record SkillUse(
      String name, boolean custom, LocalDate end, boolean ongoing, boolean endKnown) {
    public SkillUse {
      name = name == null ? "" : name.strip();
    }
  }

  public record ProfileSignals(
      List<SkillSignal> skills,
      List<SkillUse> projects,
      List<SkillUse> experience,
      String degree,
      String branch,
      String grade,
      Integer graduationYear) {
    public ProfileSignals {
      skills = cleanUses(skills);
      projects = cleanUses(projects);
      experience = cleanUses(experience);
      degree = degree == null ? "" : degree.strip();
      branch = branch == null ? "" : branch.strip();
      grade = grade == null ? "" : grade.strip();
    }

    public static ProfileSignals empty() {
      return new ProfileSignals(List.of(), List.of(), List.of(), "", "", "", null);
    }

    /**
     * Reads a saved profile document. Search preferences and the experience override are not read.
     */
    public static ProfileSignals fromDocument(JsonNode document) {
      if (document == null || !document.isObject()) return empty();
      var skills = new ArrayList<SkillSignal>();
      var projects = new ArrayList<SkillUse>();
      var experience = new ArrayList<SkillUse>();
      collectSkills(document.get("skills"), skills);
      collectUses(document.get("projects"), projects, false);
      collectUses(document.get("experience"), experience, true);
      String degree = "";
      String branch = "";
      String grade = "";
      int best = -1;
      JsonNode education = document.get("education");
      if (education != null && education.isArray()) {
        for (JsonNode entry : education) {
          if (entry == null || !entry.isObject()) continue;
          String nextDegree = text(entry, "degree");
          Integer rank = levelRank(nextDegree);
          int value = rank == null ? 0 : rank;
          if (value > best) {
            best = value;
            degree = nextDegree;
            branch = text(entry, "branch");
            grade = text(entry, "grade");
          }
        }
      }
      Integer graduation = yearOf(text(document.get("availability"), "graduation"));
      if (graduation == null && education != null && education.isArray()) {
        for (JsonNode entry : education) {
          if (entry != null && entry.isObject() && bool(entry, "expectedGraduation")) {
            graduation = yearOf(text(entry, "end"));
            if (graduation != null) break;
          }
        }
      }
      return new ProfileSignals(skills, projects, experience, degree, branch, grade, graduation);
    }
  }

  public record SearchQuery(
      String field,
      List<String> roles,
      Integer experienceMin,
      Integer experienceMax,
      String fresherLevel,
      boolean hideUnknownExperience,
      boolean useEstimatedExperience,
      List<String> jobTypes,
      List<String> workModes,
      List<String> locations,
      boolean relocate,
      boolean remoteIndia,
      boolean hideUnknownLocation,
      List<String> mustHaveSkills,
      Integer minimumMatchPercent,
      boolean educationEligibility,
      List<String> includeCompanies,
      List<String> excludeCompanies,
      Integer postedWithinDays,
      Integer minimumSalaryInr,
      boolean hideUnstatedSalary,
      LocalDate asOf) {
    public SearchQuery {
      field = blankToNull(field);
      roles = clean(roles);
      jobTypes = clean(jobTypes);
      workModes = clean(workModes);
      locations = clean(locations);
      mustHaveSkills = clean(mustHaveSkills);
      includeCompanies = clean(includeCompanies);
      excludeCompanies = clean(excludeCompanies);
    }

    public static SearchQuery off(LocalDate asOf) {
      return builder().asOf(asOf).build();
    }

    /**
     * Copies target roles, job types, work modes, locations, relocate, and remote India. The
     * experience range stays empty until the caller sets one.
     */
    public static SearchQuery fromPreferences(JsonNode preferences, LocalDate asOf) {
      if (preferences == null || !preferences.isObject()) return off(asOf);
      return builder()
          .roles(strings(preferences.get("roles")))
          .jobTypes(strings(preferences.get("jobTypes")))
          .workModes(strings(preferences.get("workModes")))
          .locations(strings(preferences.get("locations")))
          .relocate(bool(preferences, "relocate"))
          .remoteIndia(bool(preferences, "remoteIndia"))
          .asOf(asOf)
          .build();
    }

    public static Builder builder() {
      return new Builder();
    }

    public static final class Builder {
      private String field;
      private List<String> roles = List.of();
      private Integer experienceMin;
      private Integer experienceMax;
      private String fresherLevel;
      private boolean hideUnknownExperience;
      private boolean useEstimatedExperience;
      private List<String> jobTypes = List.of();
      private List<String> workModes = List.of();
      private List<String> locations = List.of();
      private boolean relocate;
      private boolean remoteIndia;
      private boolean hideUnknownLocation;
      private List<String> mustHaveSkills = List.of();
      private Integer minimumMatchPercent;
      private boolean educationEligibility;
      private List<String> includeCompanies = List.of();
      private List<String> excludeCompanies = List.of();
      private Integer postedWithinDays;
      private Integer minimumSalaryInr;
      private boolean hideUnstatedSalary;
      private LocalDate asOf;

      public Builder field(String value) {
        field = value;
        return this;
      }

      public Builder roles(List<String> value) {
        roles = value;
        return this;
      }

      public Builder experience(Integer min, Integer max) {
        experienceMin = min;
        experienceMax = max;
        return this;
      }

      public Builder fresherFriendly(boolean value) {
        return fresherLevel(value ? "fresher" : null);
      }

      public Builder fresherLevel(String value) {
        fresherLevel = value;
        return this;
      }

      public Builder hideUnknownExperience(boolean value) {
        hideUnknownExperience = value;
        return this;
      }

      public Builder useEstimatedExperience(boolean value) {
        useEstimatedExperience = value;
        return this;
      }

      public Builder jobTypes(List<String> value) {
        jobTypes = value;
        return this;
      }

      public Builder workModes(List<String> value) {
        workModes = value;
        return this;
      }

      public Builder locations(List<String> value) {
        locations = value;
        return this;
      }

      public Builder relocate(boolean value) {
        relocate = value;
        return this;
      }

      public Builder remoteIndia(boolean value) {
        remoteIndia = value;
        return this;
      }

      public Builder hideUnknownLocation(boolean value) {
        hideUnknownLocation = value;
        return this;
      }

      public Builder mustHaveSkills(List<String> value) {
        mustHaveSkills = value;
        return this;
      }

      public Builder minimumMatchPercent(Integer value) {
        minimumMatchPercent = value;
        return this;
      }

      public Builder educationEligibility(boolean value) {
        educationEligibility = value;
        return this;
      }

      public Builder includeCompanies(List<String> value) {
        includeCompanies = value;
        return this;
      }

      public Builder excludeCompanies(List<String> value) {
        excludeCompanies = value;
        return this;
      }

      public Builder postedWithinDays(Integer value) {
        postedWithinDays = value;
        return this;
      }

      public Builder minimumSalaryInr(Integer value) {
        minimumSalaryInr = value;
        return this;
      }

      public Builder hideUnstatedSalary(boolean value) {
        hideUnstatedSalary = value;
        return this;
      }

      public Builder asOf(LocalDate value) {
        asOf = value;
        return this;
      }

      public SearchQuery build() {
        return new SearchQuery(
            field,
            roles,
            experienceMin,
            experienceMax,
            fresherLevel,
            hideUnknownExperience,
            useEstimatedExperience,
            jobTypes,
            workModes,
            locations,
            relocate,
            remoteIndia,
            hideUnknownLocation,
            mustHaveSkills,
            minimumMatchPercent,
            educationEligibility,
            includeCompanies,
            excludeCompanies,
            postedWithinDays,
            minimumSalaryInr,
            hideUnstatedSalary,
            asOf);
      }
    }
  }

  public record JobOpening(
      long id,
      String title,
      String company,
      List<String> domains,
      List<String> subdomains,
      String seniority,
      String seniorityConfidence,
      Integer experienceMin,
      Integer experienceMax,
      boolean employerExperience,
      String fresherTier,
      String jobType,
      String workMode,
      List<String> locations,
      boolean locationUnknown,
      String remoteScope,
      List<String> skillsRequired,
      List<String> skillsPreferred,
      String educationLevel,
      boolean equivalentExperience,
      List<String> educationFields,
      String minCgpa,
      String minPercent,
      List<Integer> batchYears,
      Integer salaryMinInr,
      Instant postedAt,
      SuggestedExperience suggestion,
      Double jobLevel) {
    public JobOpening {
      title = title == null ? "" : title.strip();
      company = company == null ? "" : company.strip();
      domains = clean(domains);
      subdomains = clean(subdomains);
      seniority = seniority == null ? "" : seniority.strip();
      seniorityConfidence = seniorityConfidence == null ? "" : seniorityConfidence.strip();
      jobType = jobType == null ? "" : jobType.strip();
      workMode = workMode == null ? "" : workMode.strip();
      locations = clean(locations);
      remoteScope = remoteScope == null ? "" : remoteScope.strip();
      skillsRequired = clean(skillsRequired);
      skillsPreferred = clean(skillsPreferred);
      educationLevel = educationLevel == null ? "" : educationLevel.strip();
      educationFields = clean(educationFields);
      minCgpa = minCgpa == null ? "" : minCgpa.strip();
      minPercent = minPercent == null ? "" : minPercent.strip();
      batchYears = cleanInts(batchYears);
    }

    public static JobOpening empty() {
      return builder().build();
    }

    public static Builder builder() {
      return new Builder();
    }

    /**
     * Columns supply identity, place, job type, and posted time. A column year, or {@code exp_min}
     * / {@code exp_max} when both columns are empty, is employer-stated, including zero, one-sided,
     * and a real 0–1. Stored rows do not record whether an old 0–1 was that real range or the
     * retired synthetic guess: both were written as source {@code rules} and confidence {@code
     * high}, and {@code FromTitle} was not stored. This adapter cannot tell them apart, so it keeps
     * the number. A typed caller that knows a row is the old guess builds the opening with {@code
     * employerExperience} false and without those years.
     *
     * <p>A numeric estimate is copied only from a valid {@code suggested_experience} object, and
     * only when no employer year is present. Title text is not parsed.
     */
    public static JobOpening fromStored(
        long id,
        String title,
        String company,
        List<String> domains,
        List<String> subdomains,
        List<String> locations,
        boolean locationUnknown,
        String workMode,
        String remoteScope,
        String jobType,
        Integer experienceMin,
        Integer experienceMax,
        boolean fresherFriendly,
        Instant postedAt,
        Integer salaryMinInr,
        JsonNode details) {
      Integer min = experienceMin;
      Integer max = experienceMax;
      if (min == null && max == null) {
        min = intFact(details, "exp_min");
        max = intFact(details, "exp_max");
      }
      Integer salary = salaryMinInr != null ? salaryMinInr : intFact(details, "salary_min");
      boolean employer = min != null || max != null;
      return new JobOpening(
          id,
          title,
          company,
          domains,
          subdomains,
          strFact(details, "seniority"),
          confidence(details, "seniority"),
          min,
          max,
          employer,
          fresherFriendly || boolFact(details, "fresher_friendly") ? "fresher" : null,
          jobType,
          workMode,
          locations,
          locationUnknown,
          remoteScope,
          strs(details, "skills_required"),
          strs(details, "skills_preferred"),
          strFact(details, "education_level"),
          boolFact(details, "equivalent_experience"),
          strs(details, "education_fields"),
          strFact(details, "min_cgpa"),
          strFact(details, "min_percent"),
          readBatchYears(details),
          salary,
          postedAt,
          employer ? null : readSuggestion(details),
          null);
    }

    public static final class Builder {
      private long id;
      private String title = "";
      private String company = "";
      private List<String> domains = List.of();
      private List<String> subdomains = List.of();
      private String seniority = "";
      private String seniorityConfidence = "";
      private Integer experienceMin;
      private Integer experienceMax;
      private boolean employerExperience;
      private String fresherTier;
      private String jobType = "";
      private String workMode = "";
      private List<String> locations = List.of();
      private boolean locationUnknown;
      private String remoteScope = "";
      private List<String> skillsRequired = List.of();
      private List<String> skillsPreferred = List.of();
      private String educationLevel = "";
      private boolean equivalentExperience;
      private List<String> educationFields = List.of();
      private String minCgpa = "";
      private String minPercent = "";
      private List<Integer> batchYears = List.of();
      private Integer salaryMinInr;
      private Instant postedAt;
      private SuggestedExperience suggestion;

      public Builder id(long value) {
        id = value;
        return this;
      }

      public Builder title(String value) {
        title = value;
        return this;
      }

      public Builder company(String value) {
        company = value;
        return this;
      }

      public Builder domains(List<String> value) {
        domains = value;
        return this;
      }

      public Builder subdomains(List<String> value) {
        subdomains = value;
        return this;
      }

      public Builder seniority(String value) {
        seniority = value;
        return this;
      }

      public Builder seniorityConfidence(String value) {
        seniorityConfidence = value;
        return this;
      }

      public Builder experienceMin(Integer value) {
        experienceMin = value;
        return this;
      }

      public Builder experienceMax(Integer value) {
        experienceMax = value;
        return this;
      }

      public Builder employerExperience(boolean value) {
        employerExperience = value;
        return this;
      }

      public Builder fresherFriendly(boolean value) {
        return fresherTier(value ? "fresher" : null);
      }

      public Builder fresherTier(String value) {
        fresherTier = value;
        return this;
      }

      public Builder jobType(String value) {
        jobType = value;
        return this;
      }

      public Builder workMode(String value) {
        workMode = value;
        return this;
      }

      public Builder locations(List<String> value) {
        locations = value;
        return this;
      }

      public Builder locationUnknown(boolean value) {
        locationUnknown = value;
        return this;
      }

      public Builder remoteScope(String value) {
        remoteScope = value;
        return this;
      }

      public Builder skillsRequired(List<String> value) {
        skillsRequired = value;
        return this;
      }

      public Builder skillsPreferred(List<String> value) {
        skillsPreferred = value;
        return this;
      }

      public Builder educationLevel(String value) {
        educationLevel = value;
        return this;
      }

      public Builder equivalentExperience(boolean value) {
        equivalentExperience = value;
        return this;
      }

      public Builder educationFields(List<String> value) {
        educationFields = value;
        return this;
      }

      public Builder minCgpa(String value) {
        minCgpa = value;
        return this;
      }

      public Builder minPercent(String value) {
        minPercent = value;
        return this;
      }

      public Builder batchYears(List<Integer> value) {
        batchYears = value;
        return this;
      }

      public Builder salaryMinInr(Integer value) {
        salaryMinInr = value;
        return this;
      }

      public Builder postedAt(Instant value) {
        postedAt = value;
        return this;
      }

      public Builder suggestion(SuggestedExperience value) {
        suggestion = value;
        return this;
      }

      private Double jobLevel;

      Builder jobLevel(Double value) {
        jobLevel = value;
        return this;
      }

      public JobOpening build() {
        return new JobOpening(
            id,
            title,
            company,
            domains,
            subdomains,
            seniority,
            seniorityConfidence,
            experienceMin,
            experienceMax,
            employerExperience,
            fresherTier,
            jobType,
            workMode,
            locations,
            locationUnknown,
            remoteScope,
            skillsRequired,
            skillsPreferred,
            educationLevel,
            equivalentExperience,
            educationFields,
            minCgpa,
            minPercent,
            batchYears,
            salaryMinInr,
            postedAt,
            suggestion,
            jobLevel);
      }
    }
  }

  public record YearRange(Integer min, Integer max) {}

  /** Skill strengths resolved once. Reuse it when scoring many openings for one profile. */
  public record PreparedSkills(Map<String, Integer> strength) {
    public PreparedSkills {
      strength = strength == null ? Map.of() : Map.copyOf(strength);
    }
  }

  /**
   * Calibrated title-cohort years from {@code details.suggested_experience}. {@link #accepted()} is
   * the crawler receipt: label, source, confidence, method, evidence, and band.
   */
  public record SuggestedExperience(
      int minYears,
      int maxYears,
      String cohort,
      String label,
      String source,
      String confidence,
      String method,
      String evidenceDate,
      int evidenceEmployers,
      int evidencePosts) {
    public static final String LABEL = "Naukri24x7 suggested";
    static final String SOURCE = "title";
    static final String CONFIDENCE = "medium";
    static final String METHOD = "employer-median nearest-rank middle half";
    static final String EVIDENCE_DATE = "2026-12-02";
    static final String COMPANY_METHOD = "company ladder nearest-rank middle half";
    static final int COMPANY_MIN_POSTS = 5;
    static final String DATE_PATTERN = "[0-9]{4}-[0-9]{2}-[0-9]{2}";
    private static final Pattern ISO_DATE = Pattern.compile(DATE_PATTERN);
    static final List<String> TITLE_COHORTS =
        List.of(
            "intern", "entry", "mid", "senior", "lead/staff", "principal", "manager", "director+");
    static final List<String> COMPANY_COHORTS =
        Stream.concat(TITLE_COHORTS.stream(), Stream.of("vp", "avp", "director", "head")).toList();

    private record Band(int min, int max, int employers, int posts) {}

    private static final Map<String, Band> BANDS =
        Map.of(
            "senior", new Band(5, 7, 39, 100),
            "lead/staff", new Band(6, 9, 33, 101),
            "principal", new Band(10, 14, 29, 97));

    static List<SuggestedExperience> calibrated() {
      return BANDS.entrySet().stream()
          .sorted(Map.Entry.comparingByKey())
          .map(
              entry ->
                  new SuggestedExperience(
                      entry.getValue().min,
                      entry.getValue().max,
                      entry.getKey(),
                      LABEL,
                      SOURCE,
                      CONFIDENCE,
                      METHOD,
                      EVIDENCE_DATE,
                      entry.getValue().employers,
                      entry.getValue().posts))
          .toList();
    }

    public boolean accepted() {
      if (cohort == null
          || !LABEL.equals(label)
          || !SOURCE.equals(source)
          || !CONFIDENCE.equals(confidence)) {
        return false;
      }
      if (COMPANY_METHOD.equals(method)) {
        return minYears >= 0
            && minYears <= maxYears
            && maxYears <= 60
            && COMPANY_COHORTS.contains(cohort)
            && evidenceEmployers == 1
            && evidencePosts >= COMPANY_MIN_POSTS
            && evidenceDate != null
            && ISO_DATE.matcher(evidenceDate).matches()
            && !evidenceDate.startsWith("0000-")
            && parseDate(evidenceDate) != null;
      }
      Band band = BANDS.get(cohort);
      return band != null
          && minYears == band.min
          && maxYears == band.max
          && METHOD.equals(method)
          && EVIDENCE_DATE.equals(evidenceDate)
          && evidenceEmployers == band.employers
          && evidencePosts == band.posts;
    }
  }

  public record Components(int skills, int role, int experience, int location) {}

  /** {@code missing} is absent evidence. {@code known} was compared with the search. */
  public record Evidence(String skills, String roles, String experience, String location) {}

  public record Reasons(
      List<String> matchedSkills,
      List<String> missingSkills,
      String experience,
      String location,
      String role) {}

  public record Scored(
      int score,
      int rankPercent,
      String band,
      Components components,
      Evidence evidence,
      Reasons reasons,
      String experienceProvenance,
      YearRange statedExperience,
      SuggestedExperience suggestedExperience) {
    boolean experienceVerified() {
      return "employer".equals(experienceProvenance);
    }

    boolean experienceOutsideRange(SearchQuery search) {
      return experienceVerified()
          && statedExperience != null
          && bounds(search)
          && !overlaps(statedExperience, search);
    }
  }

  public record Prerequisite(String id, String outcome, String detail) {}

  public record Result(
      long openingId,
      boolean passesFilters,
      boolean passesMinimum,
      boolean shown,
      Integer score,
      String band,
      Components components,
      Evidence evidence,
      Reasons reasons,
      String experienceProvenance,
      YearRange statedExperience,
      SuggestedExperience suggestedExperience,
      List<Prerequisite> prerequisites,
      Instant postedAt) {}

  private Prerequisite fieldCheck(SearchQuery search, JobOpening opening) {
    String field = search.field();
    if (field == null || field.equals("all") || field.equals("both")) {
      return na("field", "Field filter is off.");
    }
    if (!field.equals("software_it") && !field.equals("hardware_electronics")) {
      return fail("field", "Field isn't recognised.");
    }
    var fields =
        readRoles() ? labels.fields(opening.subdomains(), opening.domains()) : opening.domains();
    if (fields.isEmpty()) return unknown("field", "Field not stated.");
    if (fields.contains(field)) return pass("field", "Field matches your search.");
    return fail("field", "Field is outside your search.");
  }

  private Prerequisite roleCheck(SearchQuery search, JobOpening opening) {
    List<String> wanted = knownRoles(search.roles());
    if (wanted.isEmpty()) return na("roles", "Role filter is off.");
    List<String> got = knownRoles(opening.subdomains());
    if (got.isEmpty()) return unknown("roles", "Job roles not stated.");
    for (String role : got) if (wanted.contains(role)) return pass("roles", "A role matches.");
    if (readRoles()) {
      for (String role : got)
        if (RoleLabels.nearTarget(role, wanted) != null) return pass("roles", "A role is close.");
    }
    return fail("roles", "No overlap with your roles.");
  }

  private Prerequisite experienceCheck(SearchQuery search, JobOpening opening) {
    if (reversed(search)) return fail("experience_order", "Experience range is reversed.");
    boolean bounded = bounds(search);
    if (!bounded && !search.hideUnknownExperience()) {
      return na("experience", "Experience filter is off.");
    }
    boolean corrupt =
        opening.employerExperience()
            && opening.experienceMin() != null
            && opening.experienceMax() != null
            && opening.experienceMin() > opening.experienceMax();
    if (corrupt) return fail("experience", "Experience range isn't usable.");
    YearRange stated = statedRange(opening);
    if (stated != null) {
      if (!bounded) return pass("experience", "Employer-stated experience is present.");
      if (overlaps(stated, search))
        return pass("experience", "Employer-stated experience overlaps your search.");
      return fail(
          "experience",
          "Employer asks for " + years(stated) + ", outside your " + searchYears(search) + ".");
    }
    String mark = markedRole(opening);
    if (mark != null) {
      if (!bounded || overlaps(MARKED_YEARS, search)) return pass("experience", mark + ".");
      return fail("experience", mark + ", outside your " + searchYears(search) + ".");
    }
    SuggestedExperience estimate =
        search.useEstimatedExperience() ? usableSuggestion(opening) : null;
    if (estimate != null) {
      YearRange range = new YearRange(estimate.minYears(), estimate.maxYears());
      String label = estimate.label() + " " + years(range);
      if (!bounded || overlaps(range, search)) return pass("experience", label + ".");
      return fail("experience", label + ", outside your " + searchYears(search) + ".");
    }
    if (search.hideUnknownExperience()) return fail("experience", "Experience not stated.");
    return unknown("experience", "Experience not stated.");
  }

  private Prerequisite jobTypeCheck(SearchQuery search, JobOpening opening) {
    List<String> wanted = normalizeTypes(search.jobTypes());
    if (wanted.isEmpty()) return na("job_type", "Job type filter is off.");
    String actual = jobType(opening.jobType());
    if (actual.isEmpty()) return unknown("job_type", "Job type not stated.");
    if (wanted.contains(actual)) return pass("job_type", "Job type matches.");
    return fail("job_type", "Job type is " + actual + ".");
  }

  private Prerequisite workModeCheck(SearchQuery search, JobOpening opening) {
    List<String> wanted = normalizeModes(search.workModes());
    if (wanted.isEmpty()) return na("work_mode", "Work mode filter is off.");
    String actual = mode(opening.workMode());
    if (actual.isEmpty()) return unknown("work_mode", "Work mode not stated.");
    if (wanted.contains(actual)) return pass("work_mode", "Work mode matches.");
    return fail("work_mode", "Work mode is " + actual + ".");
  }

  private Prerequisite locationCheck(SearchQuery search, JobOpening opening) {
    boolean remote = remoteOpen(opening);
    boolean cities = hasCity(opening.locations());
    boolean remoteFit = remote && wantsRemote(search);
    boolean unknown = !cities && !remoteFit;
    if (search.hideUnknownLocation() && unknown) {
      return fail("location", "Location not stated.");
    }
    boolean wantsPlace = !search.locations().isEmpty() || search.remoteIndia();
    if (!wantsPlace) {
      if (search.hideUnknownLocation()) return pass("location", "Location is stated.");
      return na("location", "Location filter is off.");
    }
    if ((cities && anywhereInIndia(search.locations()))
        || cityMatch(search.locations(), opening.locations())
        || (search.remoteIndia() && remote)) {
      return pass("location", "Location matches your search.");
    }
    if (unknown) return unknown("location", "Location not stated.");
    return fail("location", "Outside your locations.");
  }

  private Prerequisite mustHaveCheck(SearchQuery search, JobOpening opening) {
    if (search.mustHaveSkills().isEmpty()) return na("must_have", "Must-have skills are off.");
    var wanted = new LinkedHashMap<String, String>();
    for (String skill : search.mustHaveSkills()) {
      String key = skillKey(skill);
      if (key != null) wanted.putIfAbsent(key, skillName(skill));
    }
    if (wanted.isEmpty()) return na("must_have", "Must-have skills are off.");
    var listed = new HashSet<String>();
    for (String skill : opening.skillsRequired()) {
      String key = skillKey(skill);
      if (key != null) listed.add(key);
    }
    for (String skill : opening.skillsPreferred()) {
      String key = skillKey(skill);
      if (key != null) listed.add(key);
    }
    if (listed.isEmpty()) return unknown("must_have", "Job skills not stated.");
    for (var skill : wanted.entrySet()) {
      if (!listed.contains(skill.getKey())) {
        return fail("must_have", "Job doesn't list " + skill.getValue() + ".");
      }
    }
    return pass("must_have", "Job lists the must-have skills.");
  }

  private Prerequisite levelCheck(ProfileSignals profile, JobOpening opening) {
    if (opening.educationLevel().isBlank())
      return na("education_level", "Degree level not stated.");
    if (opening.equivalentExperience()) {
      return pass("education_level", "Equivalent experience is accepted.");
    }
    Integer need = levelRank(opening.educationLevel());
    if (need == null) return na("education_level", "Degree level isn't recognised.");
    Integer have = levelRank(profile.degree());
    if (have == null) return unknown("education_level", "Degree not stated.");
    if (have >= need) return pass("education_level", "Degree meets the stated level.");
    return fail("education_level", "Degree is below the stated level.");
  }

  private Prerequisite fieldOfStudyCheck(ProfileSignals profile, JobOpening opening) {
    var wanted = new LinkedHashSet<String>();
    for (String field : opening.educationFields()) {
      String canon = canonField(field);
      if (!canon.isEmpty()) wanted.add(canon);
    }
    if (wanted.isEmpty()) return na("education_fields", "Fields of study not stated.");
    if (wanted.contains("any degree")) return pass("education_fields", "Any degree is accepted.");
    Set<String> have = fieldsOf(profile.branch());
    if (have.isEmpty()) return unknown("education_fields", "Branch not stated.");
    if (wanted.contains("any engineering") && engineeringFamily(have)) {
      return pass("education_fields", "Branch meets the stated fields.");
    }
    for (String field : have)
      if (wanted.contains(field))
        return pass("education_fields", "Branch meets the stated fields.");
    return fail("education_fields", "Branch is outside the stated fields.");
  }

  private Prerequisite batchCheck(ProfileSignals profile, JobOpening opening) {
    if (opening.batchYears().isEmpty()) return na("batch_years", "Batch years not stated.");
    if (profile.graduationYear() == null)
      return unknown("batch_years", "Graduation year not stated.");
    if (opening.batchYears().contains(profile.graduationYear())) {
      return pass("batch_years", "Graduation year is in the stated batches.");
    }
    return fail("batch_years", "Graduation year is outside the stated batches.");
  }

  private Prerequisite cgpaCheck(ProfileSignals profile, JobOpening opening) {
    Double minimum = leadingNumber(opening.minCgpa());
    if (minimum == null) return na("cgpa", "CGPA minimum not stated.");
    if (profile.grade().isBlank()) return unknown("cgpa", "Grade not stated.");
    if (percentGrade(profile.grade())) return unknown("cgpa", "Grade is a percentage, not a CGPA.");
    Double grade = leadingNumber(profile.grade());
    if (grade == null) return unknown("cgpa", "Grade isn't a number.");
    if (grade + 0.001 < minimum) return fail("cgpa", "CGPA is below the stated minimum.");
    return pass("cgpa", "CGPA meets the stated minimum.");
  }

  private Prerequisite percentCheck(ProfileSignals profile, JobOpening opening) {
    Double minimum = leadingNumber(opening.minPercent());
    if (minimum == null) return na("percent", "Percentage minimum not stated.");
    if (profile.grade().isBlank()) return unknown("percent", "Grade not stated.");
    if (!percentGrade(profile.grade())) return unknown("percent", "Grade is not a percentage.");
    Double grade = leadingNumber(profile.grade());
    if (grade == null) return unknown("percent", "Grade isn't a number.");
    if (grade + 0.001 < minimum) return fail("percent", "Percentage is below the stated minimum.");
    return pass("percent", "Percentage meets the stated minimum.");
  }

  private Prerequisite includeCheck(SearchQuery search, JobOpening opening) {
    if (search.includeCompanies().isEmpty())
      return na("company_include", "Company include list is off.");
    if (opening.company().isBlank()) return fail("company_include", "Company not stated.");
    for (String company : search.includeCompanies()) {
      if (sameCompany(company, opening.company()))
        return pass("company_include", "Company is included.");
    }
    return fail("company_include", "Company is not in the include list.");
  }

  private Prerequisite excludeCheck(SearchQuery search, JobOpening opening) {
    if (search.excludeCompanies().isEmpty())
      return na("company_exclude", "Company exclude list is off.");
    if (opening.company().isBlank()) return unknown("company_exclude", "Company not stated.");
    for (String company : search.excludeCompanies()) {
      if (sameCompany(company, opening.company()))
        return fail("company_exclude", "Company is excluded.");
    }
    return pass("company_exclude", "Company is not excluded.");
  }

  private Prerequisite postedCheck(SearchQuery search, JobOpening opening) {
    if (search.postedWithinDays() == null || search.postedWithinDays() < 0) {
      return na("posted_within", "Posted-within filter is off.");
    }
    if (search.asOf() == null) return fail("posted_within", "Search date is missing.");
    if (opening.postedAt() == null) return fail("posted_within", "Posted time not stated.");
    if (opening.postedAt().isBefore(postedStart(search))
        || !opening.postedAt().isBefore(postedEnd(search))) {
      return fail("posted_within", "Posted time is outside the window.");
    }
    return pass("posted_within", "Posted time is inside the window.");
  }

  // Share the existing inclusive UTC cutoff with the pre-cap SQL filter.
  static Instant postedStart(SearchQuery search) {
    return search
        .asOf()
        .minusDays(search.postedWithinDays())
        .atStartOfDay(ZoneOffset.UTC)
        .toInstant();
  }

  static Instant postedEnd(SearchQuery search) {
    return search.asOf().plusDays(1).atStartOfDay(ZoneOffset.UTC).toInstant();
  }

  private Prerequisite salaryCheck(SearchQuery search, JobOpening opening) {
    if (search.minimumSalaryInr() == null && !search.hideUnstatedSalary()) {
      return na("salary", "Salary filter is off.");
    }
    if (opening.salaryMinInr() == null) {
      if (search.hideUnstatedSalary()) return fail("salary", "Salary not stated.");
      return unknown("salary", "Salary not stated.");
    }
    if (search.minimumSalaryInr() != null && opening.salaryMinInr() < search.minimumSalaryInr()) {
      return fail("salary", "Salary is below your minimum.");
    }
    return pass("salary", "Salary meets your minimum.");
  }

  private Prerequisite minimumCheck(SearchQuery search, int score) {
    if (search.minimumMatchPercent() == null) return na("minimum_match", "Minimum match is off.");
    int bar = Math.max(0, Math.min(100, search.minimumMatchPercent()));
    if (score >= bar) return pass("minimum_match", "Match meets " + bar + "%.");
    return fail("minimum_match", "Match is " + score + "%, below " + bar + "%.");
  }

  private static final SkillPart EMPTY_PROFILE =
      new SkillPart(HALF, "missing", List.of(), List.of());
  private static final SkillPart EMPTY_JOB =
      new SkillPart(NO_JOB_SKILLS, "missing", List.of(), List.of());

  private SkillPart skillPart(Indexed index, SkillInputs opening) {
    boolean emptyProfile = index.strength.isEmpty();
    if (opening.skillsRequired().isEmpty() && opening.skillsPreferred().isEmpty()) {
      return emptyProfile ? EMPTY_PROFILE : EMPTY_JOB;
    }
    var wanted = new LinkedHashMap<String, Wanted>();
    addSkills(wanted, opening.skillsRequired(), true);
    addSkills(wanted, opening.skillsPreferred(), false);
    if (wanted.isEmpty()) return emptyProfile ? EMPTY_PROFILE : EMPTY_JOB;
    long weighted = 0;
    long total = 0;
    var hits = new ArrayList<Hit>();
    var misses = new ArrayList<Hit>();
    for (Wanted skill : wanted.values()) {
      total += skill.weight;
      Integer strength = index.strength.get(skill.key);
      if (strength == null) misses.add(new Hit(skill.name, skill.required, 0));
      else {
        // MA-14 gives full credit while MA-4 still orders hits by actual strength.
        weighted += (long) skill.weight * (opening.combined() ? 1000 : strength);
        hits.add(new Hit(skill.name, skill.required, strength));
      }
    }
    hits.sort(
        Comparator.comparing(Hit::required)
            .reversed()
            .thenComparing(Comparator.comparingInt(Hit::strength).reversed())
            .thenComparing(Hit::name, String.CASE_INSENSITIVE_ORDER));
    misses.sort(
        Comparator.comparing(Hit::required)
            .reversed()
            .thenComparing(Hit::name, String.CASE_INSENSITIVE_ORDER));
    // Keep the same missing-skill reasons even when the profile supplies no evidence.
    if (emptyProfile) return new SkillPart(HALF, "missing", List.of(), names(misses, 2));
    long denominator = Math.clamp(total, 3L * REQUIRED_SKILL, 6L * REQUIRED_SKILL);
    int marks = (int) Math.min(1000, weighted / denominator);
    return new SkillPart(marks, "known", names(hits, 3), names(misses, 2));
  }

  private RolePart rolePart(SearchQuery search, RoleInputs opening) {
    List<String> wanted = knownRoles(search.roles());
    List<String> got = knownRoles(opening.subdomains());
    String base;
    int overlap;
    String evidence;
    if (wanted.isEmpty()) {
      base = got.isEmpty() ? "Roles not stated." : "No target roles in this search.";
      overlap = 1000;
      evidence = "missing";
    } else if (got.isEmpty()) {
      base = "Job roles not stated.";
      overlap = HALF;
      evidence = "missing";
    } else {
      var matched = new ArrayList<String>();
      var selected = new HashSet<>(wanted);
      int close = 0;
      String nearReason = null;
      for (String role : got) {
        if (selected.contains(role)) {
          matched.add(roleNames.get(role));
        } else if (opening.near()) {
          String target = RoleLabels.nearTarget(role, selected);
          if (target == null) continue;
          close++;
          if (nearReason == null)
            nearReason =
                roleNames.get(role) + " is close to your " + roleNames.get(target) + " role.";
        }
      }
      overlap = (matched.size() * 1000 + close * HALF) / got.size();
      evidence = "known";
      if (matched.isEmpty()) base = nearReason == null ? "No overlap with your roles." : nearReason;
      else if (matched.size() == 1) base = matched.get(0) + " matches your roles.";
      else if (matched.size() == 2)
        base = matched.get(0) + " and " + matched.get(1) + " match your roles.";
      else {
        base =
            matched.get(0)
                + ", "
                + matched.get(1)
                + " and "
                + (matched.size() - 2)
                + " more match your roles.";
      }
    }
    String level = seniorityKey(opening.seniority());
    boolean titled = "high".equalsIgnoreCase(opening.seniorityConfidence()) && !level.isEmpty();
    String extra = titled ? " Title suggests " + seniorityLabel(level) + "." : "";
    return new RolePart(overlap, evidence, base + extra);
  }

  private ExpPart experiencePart(SearchQuery search, JobOpening opening) {
    YearRange stated = statedRange(opening);
    SuggestedExperience suggested = usableSuggestion(opening);
    boolean corrupt =
        opening.employerExperience()
            && opening.experienceMin() != null
            && opening.experienceMax() != null
            && opening.experienceMin() > opening.experienceMax();
    if (reversed(search) || corrupt) {
      return new ExpPart(
          HALF, "missing", "Experience range isn't usable.", "missing", stated, null);
    }
    if (stated != null) {
      if (!bounds(search)) {
        return new ExpPart(
            HALF,
            "known",
            "Employer asks for " + years(stated) + ". Experience range not in this search.",
            "employer",
            stated,
            null);
      }
      Fit fit = fit(stated, search);
      return new ExpPart(
          fit.milli,
          "known",
          experienceLine("Employer asks for ", ", ", stated, search, fit),
          "employer",
          stated,
          null);
    }
    String mark = markedRole(opening);
    if (mark != null) {
      if (!bounds(search)) {
        return new ExpPart(HALF, "known", mark + ".", "employer", MARKED_YEARS, null);
      }
      Fit fit = fit(MARKED_YEARS, search);
      String line = fit.gap == 0 ? mark + "." : mark + ", " + outsideTail(search, fit);
      return new ExpPart(fit.milli, "known", line, "employer", MARKED_YEARS, null);
    }
    if (suggested != null) {
      YearRange range = new YearRange(suggested.minYears(), suggested.maxYears());
      if (!bounds(search)) {
        return new ExpPart(
            HALF,
            "missing",
            suggested.label() + " " + years(range) + ". Experience range not in this search.",
            "inferred",
            null,
            suggested);
      }
      Fit fit = fit(range, search);
      return new ExpPart(
          fit.milli,
          "known",
          experienceLine(suggested.label() + " ", ", ", range, search, fit),
          "inferred",
          null,
          suggested);
    }
    return new ExpPart(HALF, "missing", "Experience not stated.", "missing", null, null);
  }

  private LocPart locationPart(SearchQuery search, JobOpening opening) {
    String actual = mode(opening.workMode());
    List<String> wanted = normalizeModes(search.workModes());
    String modeLine = modeSentence(actual, wanted);
    boolean anyPlace = search.locations().isEmpty() && !wantsRemote(search);
    boolean remote = remoteOpen(opening) && wantsRemote(search);
    boolean cities = hasCity(opening.locations());
    boolean missing = !cities && !remote;
    // Keep the original unknown-location score when both preferences are active.
    if (missing && !anyPlace && !wanted.isEmpty()) {
      return new LocPart(HALF, "missing", "Location not stated. " + modeLine);
    }
    int placeScore;
    String place;
    if (anyPlace) {
      placeScore = 1000;
      place = "You chose no city, so any place fits.";
    } else if (missing) {
      placeScore = HALF;
      place = "Location not stated.";
    } else if (cityMatch(search.locations(), opening.locations())) {
      placeScore = 1000;
      place = matchedCity(search.locations(), opening.locations()) + " matches your locations.";
    } else if (cities && anywhereInIndia(search.locations())) {
      placeScore = 1000;
      place = displayCity(opening) + " is in India, as in your search.";
    } else if (remote) {
      placeScore = 1000;
      place = "Remote, open to India.";
    } else if (search.locations().isEmpty() && !search.remoteIndia()) {
      placeScore = HALF;
      place = "Location preference not set.";
    } else if (search.relocate()) {
      placeScore = 600;
      place = displayCity(opening) + " is outside your locations; you're open to relocate.";
    } else {
      placeScore = 0;
      place = displayCity(opening) + " is outside your locations.";
    }
    int modeScore =
        wanted.isEmpty() || wanted.contains(actual) ? 1000 : actual.isEmpty() ? HALF : 0;
    return new LocPart(
        (placeScore + modeScore) / 2, missing ? "missing" : "known", place + " " + modeLine);
  }

  private Indexed index(ProfileSignals profile, LocalDate asOf) {
    var strength = new HashMap<String, Integer>();
    for (SkillSignal skill : profile.skills()) possess(strength, skill.name(), LISTED);
    for (SkillUse use : profile.projects()) possess(strength, use.name(), useStrength(use, asOf));
    for (SkillUse use : profile.experience()) possess(strength, use.name(), useStrength(use, asOf));
    return new Indexed(strength);
  }

  private void possess(Map<String, Integer> strength, String name, int value) {
    String key = skillKey(name);
    if (key != null) strength.merge(key, value, Math::max);
  }

  private void addSkills(Map<String, Wanted> into, List<String> names, boolean required) {
    int seen = 0;
    for (String raw : names) {
      if (raw == null || raw.isBlank()) continue;
      if (seen++ == SKILL_CAP) break;
      String key = skillKey(raw);
      if (key == null) continue;
      Wanted prior = into.get(key);
      if (prior == null) {
        into.put(
            key,
            new Wanted(key, skillName(raw), required, required ? REQUIRED_SKILL : PREFERRED_SKILL));
      } else if (required && !prior.required) {
        into.put(key, new Wanted(key, prior.name, true, REQUIRED_SKILL));
      }
    }
  }

  /**
   * Key of a canonical catalog name in {@link PreparedSkills}. Custom skills have another prefix.
   */
  static String canonicalKey(String canonical) {
    return "k:" + ProfileCatalog.norm(canonical);
  }

  private String skillKey(String name) {
    if (name == null || name.isBlank()) return null;
    String resolved = catalog.resolve(name);
    if (resolved != null) return canonicalKey(resolved);
    String raw = ProfileCatalog.norm(name);
    return raw.isEmpty() ? null : "r:" + raw;
  }

  private String skillName(String name) {
    if (name == null || name.isBlank()) return "";
    String resolved = catalog.resolve(name);
    return resolved == null ? name.strip() : resolved;
  }

  private List<String> knownRoles(List<String> roles) {
    var out = new ArrayList<String>();
    var seen = new HashSet<String>();
    for (String role : roles) {
      if (role == null) continue;
      String id = role.strip();
      if (catalog.roles.contains(id) && seen.add(id)) out.add(id);
    }
    return out;
  }

  private static int useStrength(SkillUse use, LocalDate asOf) {
    if (asOf != null && use.ongoing()) return RECENT;
    if (asOf != null
        && use.endKnown()
        && use.end() != null
        && !use.end().isBefore(asOf.minusMonths(RECENT_MONTHS))) return RECENT;
    return USED;
  }

  private static Fit fit(YearRange range, SearchQuery search) {
    Integer representative = representative(range.min(), range.max());
    if (representative == null) return new Fit(HALF, -1);
    int gap = 0;
    if (search.experienceMax() != null && representative > search.experienceMax()) {
      gap = representative - search.experienceMax();
    } else if (search.experienceMin() != null && representative < search.experienceMin()) {
      gap = search.experienceMin() - representative;
    }
    int milli = gap >= FALLOFF_YEARS ? 0 : (FALLOFF_YEARS - gap) * (1000 / FALLOFF_YEARS);
    return new Fit(milli, gap);
  }

  static Integer representative(Integer min, Integer max) {
    if (min != null && max != null) {
      if (min > max) return null;
      return Math.floorDiv(min + max, 2);
    }
    if (min != null) return min;
    if (max != null) return max;
    return null;
  }

  private static boolean overlaps(YearRange range, SearchQuery search) {
    return overlaps(range.min(), range.max(), search.experienceMin(), search.experienceMax());
  }

  private static boolean overlaps(
      Integer leftMin, Integer leftMax, Integer rightMin, Integer rightMax) {
    if (leftMin != null && leftMax != null && leftMin > leftMax) return false;
    if (rightMin != null && rightMax != null && rightMin > rightMax) return false;
    int left = leftMin == null ? Integer.MIN_VALUE : leftMin;
    int leftEnd = leftMax == null ? Integer.MAX_VALUE : leftMax;
    int right = rightMin == null ? Integer.MIN_VALUE : rightMin;
    int rightEnd = rightMax == null ? Integer.MAX_VALUE : rightMax;
    return left <= rightEnd && right <= leftEnd;
  }

  private static YearRange statedRange(JobOpening opening) {
    if (!opening.employerExperience()) return null;
    if (representative(opening.experienceMin(), opening.experienceMax()) == null) return null;
    return new YearRange(opening.experienceMin(), opening.experienceMax());
  }

  static String cardInformation(JobOpening job, Scored score) {
    boolean noSkills = job.skillsRequired().isEmpty() && job.skillsPreferred().isEmpty();
    if (score.experienceVerified()) return noSkills ? "no_skills" : "complete";
    if (explicitEmployer(job)) return "unclear_years";
    return noSkills ? "no_years_or_skills" : "no_years";
  }

  private static final YearRange MARKED_YEARS = new YearRange(0, 1);

  /** Employer-derived level mark when the post gives no numeric years. */
  private static String markedRole(JobOpening opening) {
    if (explicitEmployer(opening)) return null;
    return switch (opening.fresherTier() == null ? "" : opening.fresherTier()) {
      case "fresher" -> "Fresher role";
      case "early_career" -> "Early career role";
      default -> null;
    };
  }

  private static boolean explicitEmployer(JobOpening opening) {
    return opening.employerExperience()
        && (opening.experienceMin() != null || opening.experienceMax() != null);
  }

  private static SuggestedExperience usableSuggestion(JobOpening opening) {
    if (explicitEmployer(opening)) return null;
    SuggestedExperience fact = opening.suggestion();
    return fact != null && fact.accepted() ? fact : null;
  }

  private static String seniorityKey(String raw) {
    if (raw == null) return "";
    String key = raw.strip().toLowerCase(Locale.ROOT);
    return SuggestedExperience.TITLE_COHORTS.contains(key) ? key : "";
  }

  private static String seniorityLabel(String key) {
    return switch (key) {
      case "mid" -> "mid-level";
      case "lead/staff" -> "lead";
      case "intern", "entry", "senior", "principal", "manager", "director+" -> key;
      default -> key;
    };
  }

  private static boolean reversed(SearchQuery search) {
    return search.experienceMin() != null
        && search.experienceMax() != null
        && search.experienceMin() > search.experienceMax();
  }

  private static boolean bounds(SearchQuery search) {
    return !reversed(search) && (search.experienceMin() != null || search.experienceMax() != null);
  }

  private static String experienceLine(
      String prefix, String suffix, YearRange range, SearchQuery search, Fit fit) {
    String tail =
        fit.gap == 0 ? "inside your " + searchYears(search) + "." : outsideTail(search, fit);
    return prefix + years(range) + suffix + tail;
  }

  private static String outsideTail(SearchQuery search, Fit fit) {
    return (fit.gap == 1 ? "1 year outside your " : fit.gap + " years outside your ")
        + searchYears(search)
        + ".";
  }

  private static String years(YearRange range) {
    if (range.min() != null && range.max() != null) {
      if (range.min().equals(range.max()))
        return range.min() == 1 ? "1 year" : range.min() + " years";
      return range.min() + "–" + range.max() + " years";
    }
    if (range.min() != null) return range.min() + "+ years";
    if (range.max() != null) return "up to " + range.max() + " years";
    return "years";
  }

  static String searchYears(SearchQuery search) {
    if (search.experienceMin() != null && search.experienceMax() != null) {
      return search.experienceMin() + "-" + search.experienceMax() + " year search";
    }
    if (search.experienceMin() != null) return search.experienceMin() + "+ year search";
    if (search.experienceMax() != null) return "up to " + search.experienceMax() + " year search";
    return "search";
  }

  private static boolean wantsRemote(SearchQuery search) {
    return search.remoteIndia() || containsMode(search.workModes(), "remote");
  }

  private static boolean remoteOpen(JobOpening opening) {
    return "remote".equals(mode(opening.workMode())) && indiaScope(opening.remoteScope());
  }

  private static boolean indiaScope(String scope) {
    if (scope == null) return false;
    return switch (scope.strip().toLowerCase(Locale.ROOT)) {
      case "india", "apac", "worldwide" -> true;
      default -> false;
    };
  }

  private static final Set<String> INDIA_WIDE =
      Set.of(
          "anywhere in india",
          "anywhere india",
          "anywhere",
          "india",
          "all india",
          "all over india",
          "across india",
          "pan india",
          "any city",
          "any city in india",
          "any location",
          "any location in india");

  static boolean anywhereInIndia(List<String> locations) {
    for (String location : locations) {
      if (INDIA_WIDE.contains(ProfileCatalog.norm(location))) return true;
    }
    return false;
  }

  private static boolean hasCity(List<String> locations) {
    for (String location : locations) {
      if (location != null && !ProfileCatalog.norm(location).isEmpty()) return true;
    }
    return false;
  }

  private static boolean cityMatch(List<String> wanted, List<String> stated) {
    for (String city : wanted) {
      String left = ProfileCatalog.norm(city);
      if (left.isEmpty() || INDIA_WIDE.contains(left)) continue;
      for (String location : stated) {
        String right = ProfileCatalog.norm(location);
        if (right.isEmpty()) continue;
        if (right.equals(left)) return true;
        if (left.length() >= 3
            && right.length() >= 3
            && (right.contains(left) || left.contains(right))) {
          return true;
        }
      }
    }
    return false;
  }

  private static String matchedCity(List<String> wanted, List<String> stated) {
    for (String location : stated) {
      if (cityMatch(wanted, List.of(location))) return clip(location);
    }
    return displayCity(stated);
  }

  private static String displayCity(JobOpening opening) {
    return displayCity(opening.locations());
  }

  private static String displayCity(List<String> locations) {
    for (String location : locations)
      if (location != null && !location.isBlank()) return clip(location);
    return "The stated location";
  }

  private static String clip(String value) {
    String trimmed = value.strip();
    return trimmed.length() <= 60 ? trimmed : trimmed.substring(0, 60);
  }

  private static String modeSentence(String actual, List<String> wanted) {
    if (actual.isEmpty()) return "Work mode not stated.";
    if (wanted.isEmpty() || wanted.contains(actual)) return "Work mode is " + actual + ".";
    return "Work mode is " + actual + ", outside your preferences.";
  }

  static String mode(String raw) {
    if (raw == null) return "";
    return switch (raw.strip().toLowerCase(Locale.ROOT)) {
      case "remote", "hybrid", "onsite" -> raw.strip().toLowerCase(Locale.ROOT);
      default -> "";
    };
  }

  static String jobType(String raw) {
    if (raw == null) return "";
    String value = raw.strip().toLowerCase(Locale.ROOT).replace('-', '_').replace(' ', '_');
    return switch (value) {
      case "full_time", "fulltime" -> "full_time";
      case "part_time", "parttime" -> "part_time";
      case "internship", "contract", "apprenticeship" -> value;
      default -> "";
    };
  }

  private static List<String> normalizeTypes(List<String> values) {
    var out = new ArrayList<String>();
    var seen = new HashSet<String>();
    for (String value : values) {
      String type = jobType(value);
      if (!type.isEmpty() && seen.add(type)) out.add(type);
    }
    return out;
  }

  private static List<String> normalizeModes(List<String> values) {
    var out = new ArrayList<String>();
    var seen = new HashSet<String>();
    for (String value : values) {
      String workMode = mode(value);
      if (!workMode.isEmpty() && seen.add(workMode)) out.add(workMode);
    }
    return out;
  }

  private static boolean containsMode(List<String> values, String expected) {
    return normalizeModes(values).contains(expected);
  }

  static Integer levelRank(String raw) {
    if (raw == null || raw.isBlank()) return null;
    String text = ProfileCatalog.norm(raw);
    if (text.contains("phd")
        || text.contains("ph.d")
        || phrase(text, "ph d")
        || phrase(text, "doctorate")
        || phrase(text, "doctoral")) return 4;
    if (text.contains("master")
        || text.contains("m.tech")
        || text.contains("mtech")
        || text.contains("m.sc")
        || text.contains("msc")
        || phrase(text, "m sc")
        || phrase(text, "m tech")
        || phrase(text, "mba")
        || phrase(text, "mca")) return 3;
    if (text.contains("bachelor")
        || text.contains("b.tech")
        || text.contains("btech")
        || text.contains("b.sc")
        || text.contains("bsc")
        || text.contains("b.e")
        || phrase(text, "b e")) return 2;
    if (text.contains("diploma")) return 1;
    return null;
  }

  static Set<String> fieldsOf(String branch) {
    if (branch == null || branch.isBlank()) return Set.of();
    String text = ProfileCatalog.norm(branch);
    var out = new LinkedHashSet<String>();
    if (phrase(text, "computer science") || phrase(text, "cse") || phrase(text, "cs"))
      out.add("cs");
    if (phrase(text, "information technology") || phrase(text, "it")) out.add("it");
    if (phrase(text, "electronics") || phrase(text, "ece")) out.add("ece");
    if (phrase(text, "electrical") || phrase(text, "ee")) out.add("ee");
    if (phrase(text, "mca")) out.add("mca");
    if (phrase(text, "engineering")) out.add("any engineering");
    return out;
  }

  static boolean engineeringFamily(Set<String> fields) {
    return fields.contains("cs")
        || fields.contains("it")
        || fields.contains("ece")
        || fields.contains("ee")
        || fields.contains("mca")
        || fields.contains("any engineering");
  }

  private static String canonField(String raw) {
    String text = ProfileCatalog.norm(raw == null ? "" : raw);
    if (text.isEmpty()) return "";
    if (phrase(text, "any degree") || text.equals("any")) return "any degree";
    if (phrase(text, "any engineering") || text.equals("engineering")) return "any engineering";
    if (text.equals("cs") || phrase(text, "computer science")) return "cs";
    if (text.equals("it") || phrase(text, "information technology")) return "it";
    if (text.equals("ece") || text.equals("electronics")) return "ece";
    if (text.equals("ee") || text.equals("electrical")) return "ee";
    if (text.equals("mca")) return "mca";
    return "";
  }

  private static boolean phrase(String normalized, String token) {
    return (" " + normalized + " ").contains(" " + token + " ");
  }

  static boolean percentGrade(String grade) {
    String text = grade.toLowerCase(Locale.ROOT);
    return text.contains("%") || text.contains("percent");
  }

  static Double leadingNumber(String raw) {
    if (raw == null) return null;
    String text = raw.strip();
    int start = 0;
    while (start < text.length() && !Character.isDigit(text.charAt(start))) start++;
    if (start >= text.length()) return null;
    int end = start;
    boolean dot = false;
    while (end < text.length()) {
      char character = text.charAt(end);
      if (Character.isDigit(character)) end++;
      else if (character == '.' && !dot) {
        dot = true;
        end++;
      } else break;
    }
    try {
      return Double.valueOf(text.substring(start, end));
    } catch (NumberFormatException e) {
      return null;
    }
  }

  private static boolean sameCompany(String left, String right) {
    return left.strip().toLowerCase(Locale.ROOT).equals(right.strip().toLowerCase(Locale.ROOT));
  }

  static int bandRank(String band) {
    return switch (band == null ? "" : band) {
      case "Strong match" -> 0;
      case "Good match" -> 1;
      case "Possible match" -> 2;
      case "Show more" -> 3;
      default -> 4;
    };
  }

  static String bandAt(int rank) {
    return switch (rank) {
      case 0 -> "Strong match";
      case 1 -> "Good match";
      case 2 -> "Possible match";
      default -> "Show more";
    };
  }

  private static int compareTime(Instant left, Instant right) {
    if (left == null && right == null) return 0;
    if (left == null) return 1;
    if (right == null) return -1;
    return right.compareTo(left);
  }

  private static List<String> names(List<Hit> hits, int limit) {
    var out = new ArrayList<String>();
    for (int i = 0; i < hits.size() && out.size() < limit; i++) out.add(hits.get(i).name);
    return List.copyOf(out);
  }

  private static Prerequisite pass(String id, String detail) {
    return new Prerequisite(id, "pass", detail);
  }

  private static Prerequisite fail(String id, String detail) {
    return new Prerequisite(id, "fail", detail);
  }

  private static Prerequisite na(String id, String detail) {
    return new Prerequisite(id, "not_applicable", detail);
  }

  private static Prerequisite unknown(String id, String detail) {
    return new Prerequisite(id, "unknown", detail);
  }

  private static List<String> clean(List<String> values) {
    if (values == null || values.isEmpty()) return List.of();
    var out = new ArrayList<String>();
    for (String value : values) if (value != null && !value.isBlank()) out.add(value.strip());
    return List.copyOf(out);
  }

  private static List<Integer> cleanInts(List<Integer> values) {
    if (values == null || values.isEmpty()) return List.of();
    var out = new ArrayList<Integer>();
    for (Integer value : values) if (value != null) out.add(value);
    return List.copyOf(out);
  }

  private static <T> List<T> cleanUses(List<T> values) {
    if (values == null || values.isEmpty()) return List.of();
    var out = new ArrayList<T>();
    for (T value : values) if (value != null) out.add(value);
    return List.copyOf(out);
  }

  private static String blankToNull(String value) {
    if (value == null || value.isBlank()) return null;
    return value.strip();
  }

  private static void collectSkills(JsonNode skills, List<SkillSignal> into) {
    if (skills == null || !skills.isArray()) return;
    for (JsonNode skill : skills) {
      if (skill == null || !skill.isObject()) continue;
      String name = text(skill, "name");
      if (!name.isEmpty()) into.add(new SkillSignal(name, bool(skill, "custom")));
    }
  }

  private static void collectUses(JsonNode rows, List<SkillUse> into, boolean experience) {
    if (rows == null || !rows.isArray()) return;
    for (JsonNode row : rows) {
      if (row == null || !row.isObject()) continue;
      LocalDate end = parseDate(text(row, "end"));
      boolean ongoing = experience && bool(row, "ongoing");
      JsonNode skills = row.get("skills");
      if (skills == null || !skills.isArray()) continue;
      for (JsonNode skill : skills) {
        if (skill == null || !skill.isObject()) continue;
        String name = text(skill, "name");
        if (name.isEmpty()) continue;
        into.add(new SkillUse(name, bool(skill, "custom"), end, ongoing, end != null || ongoing));
      }
    }
  }

  private static String text(JsonNode node, String field) {
    if (node == null || !node.isObject()) return "";
    JsonNode value = node.get(field);
    if (value == null || !value.isString()) return "";
    return value.asText().strip();
  }

  private static boolean bool(JsonNode node, String field) {
    if (node == null || !node.isObject()) return false;
    JsonNode value = node.get(field);
    return value != null && value.isBoolean() && value.asBoolean();
  }

  private static List<String> strings(JsonNode node) {
    if (node == null || !node.isArray()) return List.of();
    var out = new ArrayList<String>();
    for (JsonNode value : node) if (value != null && value.isString()) out.add(value.asText());
    return List.copyOf(out);
  }

  private static LocalDate parseDate(String raw) {
    if (raw == null || raw.isBlank()) return null;
    try {
      if (raw.matches("\\d{4}-\\d{2}")) return YearMonth.parse(raw).atDay(1);
      if (raw.matches("\\d{4}-\\d{2}-\\d{2}")) return LocalDate.parse(raw);
    } catch (DateTimeParseException e) {
      return null;
    }
    return null;
  }

  private static Integer yearOf(String raw) {
    LocalDate date = parseDate(raw);
    return date == null ? null : date.getYear();
  }

  private static JsonNode fact(JsonNode details, String field) {
    if (details == null || !details.isObject()) return null;
    JsonNode node = details.get(field);
    if (node == null || !node.isObject()) return null;
    return node;
  }

  private static String strFact(JsonNode details, String field) {
    JsonNode node = fact(details, field);
    if (node == null) return "";
    JsonNode value = node.get("value");
    return value != null && value.isString() ? value.asText() : "";
  }

  private static String confidence(JsonNode details, String field) {
    JsonNode node = fact(details, field);
    if (node == null) return "";
    JsonNode value = node.get("confidence");
    return value != null && value.isString() ? value.asText() : "";
  }

  private static Integer intFact(JsonNode details, String field) {
    JsonNode node = fact(details, field);
    if (node == null) return null;
    JsonNode value = node.get("value");
    if (value == null || !value.isNumber()) return null;
    return (int) value.asDouble();
  }

  private static boolean boolFact(JsonNode details, String field) {
    JsonNode node = fact(details, field);
    if (node == null) return false;
    JsonNode value = node.get("value");
    return value != null && value.isBoolean() && value.asBoolean();
  }

  private static List<String> strs(JsonNode details, String field) {
    JsonNode node = fact(details, field);
    if (node == null) return List.of();
    JsonNode value = node.get("value");
    if (value == null || !value.isArray()) return List.of();
    var out = new ArrayList<String>();
    for (JsonNode item : value) if (item != null && item.isString()) out.add(item.asText());
    return List.copyOf(out);
  }

  static SuggestedExperience readSuggestion(JsonNode details) {
    if (details == null || !details.isObject()) return null;
    JsonNode node = details.get("suggested_experience");
    if (node == null || !node.isObject()) return null;
    Integer min = integral(node.get("min_years"));
    Integer max = integral(node.get("max_years"));
    Integer employers = integral(node.get("evidence_employers"));
    Integer posts = integral(node.get("evidence_posts"));
    if (min == null || max == null || employers == null || posts == null) return null;
    var parsed =
        new SuggestedExperience(
            min,
            max,
            text(node, "cohort"),
            text(node, "label"),
            text(node, "source"),
            text(node, "confidence"),
            text(node, "method"),
            text(node, "evidence_date"),
            employers,
            posts);
    return parsed.accepted() ? parsed : null;
  }

  private static Integer integral(JsonNode node) {
    if (node == null || !node.isNumber()) return null;
    double number = node.asDouble();
    if (!Double.isFinite(number) || number != Math.rint(number)) return null;
    if (number < Integer.MIN_VALUE || number > Integer.MAX_VALUE) return null;
    return (int) number;
  }

  private static List<Integer> readBatchYears(JsonNode details) {
    JsonNode node = fact(details, "batch_years");
    if (node == null) return List.of();
    JsonNode value = node.get("value");
    if (value == null || !value.isArray()) return List.of();
    var out = new ArrayList<Integer>();
    for (JsonNode item : value) {
      if (item == null) continue;
      if (item.isNumber()) out.add((int) item.asDouble());
      else if (item.isString()) {
        try {
          out.add(Integer.valueOf(item.asText().strip()));
        } catch (NumberFormatException e) {
          // Ignore a batch token that is not a year.
        }
      }
    }
    return List.copyOf(out);
  }

  private record Wanted(String key, String name, boolean required, int weight) {}

  private record Hit(String name, boolean required, int strength) {}

  private record Indexed(Map<String, Integer> strength) {}

  private record Fit(int milli, int gap) {}

  private record SkillPart(
      int milli, String evidence, List<String> matched, List<String> missing) {}

  private record RolePart(int milli, String evidence, String line) {}

  private record ExpPart(
      int milli,
      String evidence,
      String line,
      String provenance,
      YearRange stated,
      SuggestedExperience suggested) {}

  private record LocPart(int milli, String evidence, String line) {}
}
