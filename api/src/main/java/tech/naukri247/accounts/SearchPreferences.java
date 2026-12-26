package tech.naukri247.accounts;

import java.nio.charset.StandardCharsets;
import java.time.LocalDate;
import java.time.ZoneOffset;
import java.util.List;
import java.util.UUID;
import org.springframework.jdbc.core.RowMapper;
import org.springframework.stereotype.Service;
import tools.jackson.databind.JsonNode;

@Service
final class SearchPreferences {
  static final int LIMIT = 5;
  // Leave space in matching requests for the filters envelope and its continuation cursor.
  private static final int FILTER_LIMIT = MatchingJobsController.BODY_LIMIT - 192;
  private static final String COLUMNS = "id, name, version, filters::text";
  private static final RowMapper<Saved> RECORD =
      (row, i) ->
          new Saved(
              row.getObject(1, UUID.class),
              row.getString(2),
              row.getLong(3),
              readFilters(row.getString(4)));

  private static JsonNode readFilters(String json) {
    var filters = (tools.jackson.databind.node.ObjectNode) Profiles.JSON.readTree(json);
    if (filters.path("fresherFriendly").asBoolean(false) && !filters.has("fresherLevel"))
      filters.put("fresherLevel", "fresher");
    filters.remove("fresherFriendly");
    return filters;
  }

  private final Accounts accounts;
  private final Profiles profiles;
  private final ProfileCatalog catalog;

  SearchPreferences(Accounts accounts, Profiles profiles, ProfileCatalog catalog) {
    this.accounts = accounts;
    this.profiles = profiles;
    this.catalog = catalog;
  }

  record Saved(UUID id, String name, long version, JsonNode filters) {}

  record ProfileDefaults(JsonNode profileFilters, double profileExperienceYears) {}

  record Library(
      JsonNode profileFilters,
      double profileExperienceYears,
      Saved defaultSearch,
      List<Saved> saved,
      JsonNode roles) {}

  Library load(long user) {
    var defaults = profileDefaults(user);
    var rows =
        accounts.db.query(
            "SELECT "
                + COLUMNS
                + " FROM app.search_preferences WHERE user_id=? ORDER BY lower(name)",
            RECORD,
            user);
    return new Library(
        defaults.profileFilters(),
        defaults.profileExperienceYears(),
        rows.stream().filter(row -> row.name == null).findFirst().orElse(null),
        rows.stream().filter(row -> row.name != null).toList(),
        catalog.document.path("roles"));
  }

  Saved saveDefault(long user, long version, JsonNode filters) {
    var current = defaultSearch(user);
    checkVersion(current, version);
    var normalized = normalize(user, filters);
    if (current == null) return insert(user, null, normalized);
    return update(user, current.id, null, normalized);
  }

  ProfileDefaults resetDefault(long user, long version) {
    var current = defaultSearch(user);
    checkVersion(current, version);
    var defaults = profileDefaults(user);
    if (current != null) delete(user, current.id);
    return defaults;
  }

  Saved create(long user, String name, JsonNode filters) {
    checkName(user, null, name);
    int count =
        accounts.db.queryForObject(
            "SELECT count(*) FROM app.search_preferences WHERE user_id=? AND name IS NOT NULL",
            Integer.class,
            user);
    if (count >= LIMIT) throw new ApiError(409, "saved_search_limit");
    return insert(user, name, normalize(user, filters));
  }

  Saved saveNamed(long user, UUID id, long version, String name, JsonNode filters) {
    var current = named(user, id);
    checkVersion(current, version);
    if (name != null) checkName(user, id, name);
    return update(
        user,
        id,
        name == null ? current.name : name,
        filters == null ? current.filters : normalize(user, filters));
  }

  void deleteNamed(long user, UUID id, long version) {
    checkVersion(named(user, id), version);
    delete(user, id);
  }

  private JsonNode normalize(long user, JsonNode filters) {
    var today = LocalDate.ofInstant(accounts.clock.instant(), ZoneOffset.UTC);
    return parse(filters, requireProfile(user, today), today).savedDocument();
  }

  private ProfileDefaults profileDefaults(long user) {
    var today = LocalDate.ofInstant(accounts.clock.instant(), ZoneOffset.UTC);
    var profile = requireProfile(user, today);
    return new ProfileDefaults(
        parse(Profiles.JSON.createObjectNode(), profile, today).document(), profile.years);
  }

  private MatchingProfile requireProfile(long user, LocalDate today) {
    var profile = loadProfile(user, today, true);
    if (profile == null) throw new ApiError(409, "matching_profile_required");
    return profile;
  }

  record MatchingProfile(JsonNode document, double years, MatchJudge.Source source) {}

  MatchingProfile matchingProfile(long user, LocalDate today) {
    return loadProfile(user, today, false);
  }

  private MatchingProfile loadProfile(long user, LocalDate today, boolean required) {
    record SavedProfile(JsonNode doc, MatchJudge.Source source) {}
    var docs =
        accounts.db.query(
            "SELECT document::text,version,"
                + MatchJudge.DEFAULT_VERSION
                + " FROM app.profiles p WHERE user_id=?",
            (rs, i) ->
                new SavedProfile(
                    Profiles.JSON.readTree(rs.getString(1)),
                    new MatchJudge.Source(rs.getLong(2), rs.getLong(3))),
            user);
    if (docs.isEmpty()) return null;
    var profile = docs.getFirst().doc();
    if (!Profiles.readyForMatching(profile)) {
      if (required) throw new Profiles.SkillsRequired();
      return null;
    }
    var computed = profiles.computed(profile, today);
    return new MatchingProfile(
        profile, ((Number) computed.get("effectiveYears")).doubleValue(), docs.getFirst().source());
  }

  MatchingFilters effectiveDefault(long user, MatchingProfile profile, LocalDate today) {
    var saved = defaultSearch(user);
    return parse(saved == null ? Profiles.JSON.createObjectNode() : saved.filters, profile, today);
  }

  private MatchingFilters parse(JsonNode filters, MatchingProfile profile, LocalDate today) {
    return MatchingFilters.parse(
        filters, profile.document.path("preferences"), profile.years, today, catalog);
  }

  private Saved defaultSearch(long user) {
    var records =
        accounts.db.query(
            "SELECT " + COLUMNS + " FROM app.search_preferences WHERE user_id=? AND name IS NULL",
            RECORD,
            user);
    return records.isEmpty() ? null : records.getFirst();
  }

  private Saved named(long user, UUID id) {
    var records =
        accounts.db.query(
            "SELECT "
                + COLUMNS
                + " FROM app.search_preferences WHERE user_id=? AND id=? AND name IS NOT NULL",
            RECORD,
            user,
            id);
    if (records.isEmpty()) throw new ApiError(409, "search_conflict");
    return records.getFirst();
  }

  private static void checkVersion(Saved item, long version) {
    if (version != (item == null ? 0 : item.version)) throw new ApiError(409, "search_conflict");
  }

  private void checkName(long user, UUID id, String name) {
    var matches =
        accounts.db.queryForList(
            "SELECT id FROM app.search_preferences WHERE user_id=? AND lower(name)=lower(?)",
            UUID.class,
            user,
            name);
    if (matches.stream().anyMatch(existing -> !existing.equals(id)))
      throw new ApiError(409, "search_name_taken");
  }

  private Saved insert(long user, String name, JsonNode filters) {
    return accounts.db.queryForObject(
        "INSERT INTO app.search_preferences (user_id, name, filters) VALUES (?, ?, ?::jsonb)"
            + " RETURNING "
            + COLUMNS,
        RECORD,
        user,
        name,
        storedFilters(filters));
  }

  private Saved update(long user, UUID id, String name, JsonNode filters) {
    return accounts.db.queryForObject(
        "UPDATE app.search_preferences SET name=?, filters=?::jsonb, version=DEFAULT WHERE"
            + " user_id=? AND id=? RETURNING "
            + COLUMNS,
        RECORD,
        name,
        storedFilters(filters),
        user,
        id);
  }

  private static String storedFilters(JsonNode filters) {
    String json = Profiles.JSON.writeValueAsString(filters);
    if (json.getBytes(StandardCharsets.UTF_8).length > FILTER_LIMIT)
      throw new ApiError(413, "search_request_too_large");
    return json;
  }

  private void delete(long user, UUID id) {
    accounts.db.update("DELETE FROM app.search_preferences WHERE user_id=? AND id=?", user, id);
  }
}
