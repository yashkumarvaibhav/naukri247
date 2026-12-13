package tech.naukri247.accounts;

import java.time.LocalDate;
import java.util.*;
import java.util.function.UnaryOperator;
import java.util.stream.StreamSupport;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.node.ObjectNode;

/** Validates and canonicalizes the private search inputs before SQL or cursor binding. */
record MatchingFilters(
    Matching.SearchQuery search, boolean showMore, String sort, boolean followsProfileYears) {
  static final String BEST_MATCH = "best_match";
  private static final String NEWEST = "newest";
  private static final Set<String> FIELDS =
      Set.of(
          "field",
          "roles",
          "experienceMin",
          "experienceMax",
          "fresherFriendly",
          "fresherLevel",
          "hideUnknownExperience",
          "useEstimatedExperience",
          "jobTypes",
          "workModes",
          "locations",
          "relocate",
          "remoteIndia",
          "hideUnknownLocation",
          "mustHaveSkills",
          "minimumMatchPercent",
          "educationEligibility",
          "includeCompanies",
          "excludeCompanies",
          "postedWithinDays",
          "minimumSalaryInr",
          "hideUnstatedSalary",
          "showMore",
          "sort");

  static MatchingFilters parse(
      JsonNode filters,
      JsonNode preferences,
      double years,
      LocalDate asOf,
      ProfileCatalog catalog) {
    requireFields(filters, FIELDS);
    String sort = filters.has("sort") ? filters.path("sort").asText() : BEST_MATCH;
    if (!BEST_MATCH.equals(sort) && !NEWEST.equals(sort)) throw invalid();
    var field = filters.path("field");
    String domain = field.isMissingNode() ? "all" : string(field, 32).toLowerCase(Locale.ROOT);
    if (!Jobs.DOMAINS.contains(domain) && !Set.of("", "all", "both").contains(domain))
      throw invalid();
    if (!Jobs.DOMAINS.contains(domain)) domain = null;

    boolean explicitYears = filters.has("experienceMin") || filters.has("experienceMax");
    Integer min = explicitYears ? number(filters, "experienceMin", 60) : Integer.valueOf(0);
    Integer max =
        explicitYears
            ? number(filters, "experienceMax", 60)
            : Integer.valueOf((int) Math.min(60, Math.ceil(years)));
    if (min != null && max != null && min > max) throw new ApiError(400, "experience_order");
    Integer days = number(filters, "postedWithinDays", 30);
    if (days != null && !Set.of(1, 3, 7, 30).contains(days)) throw invalid();

    String level = flag(filters, "fresherFriendly", false) ? "fresher" : null;
    if (filters.has("fresherLevel")) {
      level = filters.path("fresherLevel").asText();
      if (!Set.of("fresher", "early_career").contains(level)) throw invalid();
    }
    var search =
        Matching.SearchQuery.builder()
            .field(domain)
            .roles(
                preference(
                    filters, preferences, "roles", id -> catalog.roles.contains(id) ? id : ""))
            .experience(min, max)
            .fresherLevel(level)
            .hideUnknownExperience(flag(filters, "hideUnknownExperience", false))
            .useEstimatedExperience(flag(filters, "useEstimatedExperience", false))
            .jobTypes(preference(filters, preferences, "jobTypes", Matching::jobType))
            .workModes(preference(filters, preferences, "workModes", Matching::mode))
            .locations(preference(filters, preferences, "locations", ProfileCatalog::norm))
            .relocate(flag(filters, "relocate", preferences.path("relocate").asBoolean(false)))
            .remoteIndia(
                flag(filters, "remoteIndia", preferences.path("remoteIndia").asBoolean(false)))
            .hideUnknownLocation(flag(filters, "hideUnknownLocation", false))
            .mustHaveSkills(
                list(
                    filters.path("mustHaveSkills"),
                    name -> {
                      String canonical = catalog.resolve(name);
                      return ProfileCatalog.norm(canonical == null ? name : canonical);
                    }))
            .minimumMatchPercent(number(filters, "minimumMatchPercent", 100))
            .educationEligibility(flag(filters, "educationEligibility", false))
            .includeCompanies(
                list(filters.path("includeCompanies"), value -> value.toLowerCase(Locale.ROOT)))
            .excludeCompanies(
                list(filters.path("excludeCompanies"), value -> value.toLowerCase(Locale.ROOT)))
            .postedWithinDays(days)
            .minimumSalaryInr(number(filters, "minimumSalaryInr", Jobs.MONEY_LIMIT))
            .hideUnstatedSalary(flag(filters, "hideUnstatedSalary", false))
            .asOf(asOf)
            .build();
    return new MatchingFilters(search, flag(filters, "showMore", false), sort, !explicitYears);
  }

  static void requireFields(JsonNode object, Set<String> allowed) {
    if (object == null || !object.isObject()) throw invalid();
    for (String name : object.propertyNames()) if (!allowed.contains(name)) throw invalid();
  }

  /** The effective controls, including the current profile-derived range when applicable. */
  ObjectNode document() {
    ObjectNode out = Profiles.JSON.valueToTree(search);
    out.remove("asOf");
    if (search.fresherLevel() == null) out.remove("fresherLevel");
    if (search.field() == null) out.remove("field");
    return out.put("showMore", showMore).put("sort", sort);
  }

  ObjectNode savedDocument() {
    ObjectNode out = document();
    if (followsProfileYears) out.remove(List.of("experienceMin", "experienceMax"));
    return out;
  }

  private static List<String> preference(
      JsonNode filters, JsonNode preferences, String name, UnaryOperator<String> normalize) {
    if (filters.has(name)) return list(filters.path(name), normalize);
    return StreamSupport.stream(preferences.path(name).spliterator(), false)
        .map(item -> normalize.apply(item.asText().strip()))
        .filter(item -> !item.isEmpty())
        .distinct()
        .sorted()
        .toList();
  }

  private static List<String> list(JsonNode value, UnaryOperator<String> normalize) {
    if (value.isMissingNode()) return List.of();
    if (!value.isArray() || value.size() > 40) throw invalid();
    var normalized = new TreeSet<String>();
    for (var item : value) {
      String name = normalize.apply(string(item, 160));
      if (name.isEmpty()) throw invalid();
      normalized.add(name);
    }
    return List.copyOf(normalized);
  }

  static String string(JsonNode value, int max) {
    if (!value.isString()) throw invalid();
    String text = value.asText();
    if (text.length() > max || text.codePoints().anyMatch(Character::isISOControl)) throw invalid();
    return text.strip();
  }

  private static boolean flag(JsonNode filters, String name, boolean fallback) {
    var value = filters.path(name);
    if (value.isMissingNode()) return fallback;
    if (!value.isBoolean()) throw invalid();
    return value.asBoolean();
  }

  private static Integer number(JsonNode filters, String name, int max) {
    var value = filters.path(name);
    if (value.isMissingNode() || value.isNull()) return null;
    if (!value.isIntegralNumber() || !value.canConvertToInt()) throw invalid();
    int number = value.asInt();
    if (number < 0 || number > max) throw invalid();
    return number;
  }

  private static ApiError invalid() {
    return new ApiError(400, "invalid_matching_filters");
  }
}
