package tech.naukri247.accounts;

import java.time.*;
import java.util.*;
import org.springframework.stereotype.Service;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.json.JsonMapper;
import tools.jackson.databind.node.*;

@Service
public class Profiles {
  static final int LIMIT = 262144;
  static final JsonMapper JSON = JsonMapper.builder().build();
  static final Set<String> GROUPS =
      Set.of(
          "languages",
          "frameworks",
          "databases",
          "cloud_devops",
          "ml_ai",
          "tools",
          "concepts",
          "electronics",
          "certifications",
          "other");
  static final Set<String> TYPES = Set.of("full_time", "internship", "contract", "freelance");
  static final Set<String> JOB_TYPES = Set.of("full_time", "internship", "contract", "part_time");
  static final Set<String> MODES = Set.of("remote", "hybrid", "onsite");
  final Accounts a;
  final ProfileCatalog catalog;

  Profiles(Accounts a, ProfileCatalog catalog) {
    this.a = a;
    this.catalog = catalog;
  }

  public static class Invalid extends ApiError {
    final String field;

    Invalid(String field) {
      super(400, "invalid_profile");
      this.field = field;
    }
  }

  static void bad(String path) {
    throw new Invalid(path);
  }

  static ObjectNode object(JsonNode node, String path, String... allowed) {
    if (node == null || !node.isObject()) {
      bad(path);
    }
    Set<String> keys = Set.of(allowed);
    for (var key : node.propertyNames()) if (!keys.contains(key)) bad(path + "." + key);
    return (ObjectNode) node;
  }

  static String text(JsonNode n, String field, int max) {
    JsonNode v = n.get(field);
    if (v == null) return "";
    if (!v.isString()
        || v.asText().length() > max
        || v.asText()
            .codePoints()
            .anyMatch(c -> c == 0 || (Character.isISOControl(c) && c != '\n' && c != '\t')))
      bad(field);
    return v.asText();
  }

  static void texts(JsonNode n, String... fields) {
    for (String f : fields) text(n, f, 160);
  }

  static boolean bool(JsonNode n, String f) {
    var v = n.get(f);
    if (v == null) return false;
    if (!v.isBoolean()) bad(f);
    return v.asBoolean();
  }

  static Double number(JsonNode n, String f, double max) {
    var v = n.get(f);
    if (v == null || v.isNull()) return null;
    if (!v.isNumber() || !Double.isFinite(v.asDouble()) || v.asDouble() < 0 || v.asDouble() > max)
      bad(f);
    return v.asDouble();
  }

  static String choice(JsonNode n, String f, Set<String> choices) {
    String v = text(n, f, 64);
    if (!v.isEmpty() && !choices.contains(v)) bad(f);
    return v;
  }

  static ArrayNode array(JsonNode n, String f, int max) {
    var v = n.get(f);
    if (v == null) return JSON.createArrayNode();
    if (!v.isArray() || v.size() > max) bad(f);
    return (ArrayNode) v;
  }

  static void lines(JsonNode n, String f, int max, int length) {
    for (var v : array(n, f, max))
      if (!v.isString() || v.asText().length() > length || v.asText().contains("\u0000")) bad(f);
  }

  static void choices(JsonNode n, String f, Set<String> options) {
    var seen = new HashSet<String>();
    for (var v : array(n, f, 40))
      if (!v.isString() || !options.contains(v.asText()) || !seen.add(v.asText())) bad(f);
  }

  static void url(JsonNode n, String f) {
    String s = text(n, f, 2048);
    if (s.isEmpty()) return;
    try {
      var uri = new java.net.URI(s);
      if (!Set.of("http", "https").contains(uri.getScheme())
          || uri.getHost() == null
          || uri.getRawUserInfo() != null
          || s.chars().anyMatch(c -> Character.isWhitespace(c) || c == '\\')) bad(f);
    } catch (java.net.URISyntaxException e) {
      bad(f);
    }
  }

  static void links(JsonNode n) {
    for (var link : array(n, "links", 10)) {
      object(link, "links", "label", "url");
      text(link, "label", 80);
      url(link, "url");
    }
  }

  static LocalDate date(JsonNode n, String f, boolean month) {
    String s = text(n, f, 10);
    if (s.isEmpty()) return null;
    try {
      LocalDate d = month ? YearMonth.parse(s).atDay(1) : LocalDate.parse(s);
      if (!s.matches(month ? "[0-9]{4}-[0-9]{2}" : "[0-9]{4}-[0-9]{2}-[0-9]{2}")
          || d.getYear() < 1950
          || d.getYear() > 2100) bad(f);
      return d;
    } catch (java.time.DateTimeException e) {
      bad(f);
      return null;
    }
  }

  static void period(JsonNode n) {
    var start = date(n, "start", true);
    var end = date(n, "end", true);
    if (start != null && end != null && end.isBefore(start)) bad("end");
  }

  private static final List<String> LEVELS = List.of("", "beginner", "intermediate", "advanced");

  ArrayNode skills(JsonNode n, String field) {
    return skills(n, field, false);
  }

  private ArrayNode skills(JsonNode n, String field, boolean stored) {
    var out = JSON.createArrayNode();
    var seen = new HashMap<String, ObjectNode>();
    for (var entry : array(n, field, 200)) {
      var s = object(entry, field, "name", "custom", "group", "level", "years").deepCopy();
      String name = text(s, "name", 100).strip();
      if (name.isEmpty()) bad(field + ".name");
      boolean custom = bool(s, "custom");
      String found = catalog.resolve(name);
      if (found != null) {
        name = found;
        custom = false;
      } else if (stored) {
        // Preserve a retired entry as editable user text on the next save.
        custom = true;
      } else if (!custom) bad(field + ".name");
      choice(s, "group", GROUPS);
      String level = choice(s, "level", Set.of("beginner", "intermediate", "advanced"));
      Double years = number(s, "years", 80);
      s.put("name", name);
      s.put("custom", custom);
      var prior = seen.putIfAbsent(ProfileCatalog.norm(name), s);
      if (prior == null) {
        out.add(s);
      } else if (!custom) {
        if (LEVELS.indexOf(level) > LEVELS.indexOf(text(prior, "level", 64)))
          prior.put("level", level);
        Double oldYears = number(prior, "years", 80);
        if (years != null && (oldYears == null || years > oldYears))
          prior.set("years", s.get("years"));
      }
    }
    return out;
  }

  ObjectNode validate(JsonNode input) {
    var p =
        object(
                input,
                "profile",
                "basics",
                "summary",
                "education",
                "experience",
                "projects",
                "skills",
                "achievements",
                "certifications",
                "publications",
                "availability",
                "preferences",
                "experienceOverride")
            .deepCopy();
    for (var f : List.of("basics", "availability", "preferences"))
      if (!p.has(f)) p.set(f, JSON.createObjectNode());
    for (var f :
        List.of(
            "education",
            "experience",
            "projects",
            "skills",
            "achievements",
            "certifications",
            "publications")) if (!p.has(f)) p.set(f, JSON.createArrayNode());
    var b =
        object(
            p.get("basics"),
            "basics",
            "name",
            "headline",
            "city",
            "contactEmail",
            "phone",
            "links");
    texts(b, "name", "headline", "city");
    text(b, "phone", 40);
    String email = text(b, "contactEmail", 254);
    if (!email.isBlank()) Accounts.email(email);
    links(b);
    text(p, "summary", 5000);
    for (var e : array(p, "education", 30)) {
      object(
          e,
          "education",
          "institute",
          "degree",
          "branch",
          "start",
          "end",
          "expectedGraduation",
          "grade",
          "coursework");
      texts(e, "institute", "degree", "branch", "grade");
      bool(e, "expectedGraduation");
      period(e);
      lines(e, "coursework", 30, 160);
    }
    LocalDate today = LocalDate.now(a.clock).withDayOfMonth(1);
    for (var e : array(p, "experience", 40)) {
      var row =
          object(
              e,
              "experience",
              "company",
              "role",
              "type",
              "start",
              "end",
              "ongoing",
              "location",
              "workMode",
              "skills",
              "bullets");
      texts(e, "company", "role", "location");
      choice(e, "type", TYPES);
      choice(e, "workMode", MODES);
      period(e);
      boolean ongoing = bool(e, "ongoing");
      var start = date(e, "start", true);
      var end = date(e, "end", true);
      if ((ongoing && end != null)
          || (start != null && start.isAfter(today))
          || (end != null && end.isAfter(today))) bad("experience.dates");
      lines(e, "bullets", 30, 1000);
      row.set("skills", skills(e, "skills"));
    }
    for (var e : array(p, "projects", 40)) {
      var row =
          object(
              e,
              "projects",
              "title",
              "oneLiner",
              "role",
              "teamSize",
              "start",
              "end",
              "links",
              "skills",
              "bullets");
      texts(e, "title", "role");
      text(e, "oneLiner", 1000);
      Double team = number(e, "teamSize", 10000);
      if (team != null && (team < 1 || team % 1 != 0)) bad("teamSize");
      period(e);
      links(e);
      lines(e, "bullets", 30, 1000);
      row.set("skills", skills(e, "skills"));
    }
    p.set("skills", skills(p, "skills"));
    for (var e : array(p, "achievements", 40)) {
      object(e, "achievements", "title", "issuer", "date", "description", "link");
      texts(e, "title", "issuer");
      date(e, "date", false);
      text(e, "description", 3000);
      url(e, "link");
    }
    for (var e : array(p, "certifications", 40)) {
      object(
          e,
          "certifications",
          "title",
          "issuer",
          "date",
          "expiry",
          "credentialId",
          "description",
          "link");
      texts(e, "title", "issuer", "credentialId");
      var d = date(e, "date", false);
      var ex = date(e, "expiry", false);
      if (d != null && ex != null && ex.isBefore(d)) bad("expiry");
      text(e, "description", 3000);
      url(e, "link");
    }
    for (var e : array(p, "publications", 40)) {
      object(e, "publications", "title", "publisher", "authors", "date", "description", "link");
      texts(e, "title", "publisher");
      text(e, "authors", 1000);
      date(e, "date", false);
      text(e, "description", 3000);
      url(e, "link");
    }
    var av =
        object(
            p.get("availability"), "availability", "noticeDays", "earliestJoining", "graduation");
    Double days = number(av, "noticeDays", 730);
    if (days != null && days % 1 != 0) bad("noticeDays");
    date(av, "earliestJoining", false);
    date(av, "graduation", false);
    var pref =
        object(
            p.get("preferences"),
            "preferences",
            "roles",
            "jobTypes",
            "workModes",
            "locations",
            "relocate",
            "remoteIndia",
            "salaryMin",
            "salaryMax",
            "stipendMin",
            "companyTypes");
    choices(pref, "roles", catalog.roles);
    choices(pref, "jobTypes", JOB_TYPES);
    choices(pref, "workModes", MODES);
    lines(pref, "locations", 30, 100);
    bool(pref, "relocate");
    bool(pref, "remoteIndia");
    choices(pref, "companyTypes", Set.of("product", "services", "gcc", "startup", "consulting"));
    Double min = number(pref, "salaryMin", 1000000000), max = number(pref, "salaryMax", 1000000000);
    number(pref, "stipendMin", 10000000);
    if (min != null && max != null && min > max) bad("salaryMax");
    number(p, "experienceOverride", 80);
    return p;
  }

  static boolean readyForMatching(JsonNode profile) {
    return array(profile, "skills", 200).size() >= 5;
  }

  static final class SkillsRequired extends ApiError {
    SkillsRequired() {
      super(409, "matching_profile_required");
    }
  }

  Map<String, Object> computed(JsonNode p) {
    return computed(p, LocalDate.now(a.clock));
  }

  Map<String, Object> computed(JsonNode p, LocalDate asOf) {
    var full = new HashSet<Long>();
    var interns = new HashSet<Long>();
    int unknownFull = 0, unknownIntern = 0;
    for (var e : array(p, "experience", 40)) {
      String type = text(e, "type", 64);
      if (!Set.of("full_time", "internship").contains(type)) continue;
      var start = date(e, "start", true);
      var end = bool(e, "ongoing") ? asOf.withDayOfMonth(1) : date(e, "end", true);
      if (start == null || end == null) {
        if (type.equals("full_time")) unknownFull++;
        else unknownIntern++;
        continue;
      }
      Set<Long> bucket = type.equals("full_time") ? full : interns;
      // Inclusive calendar months, capped by validation to [1950, current month].
      for (var d = start; !d.isAfter(end); d = d.plusMonths(1))
        bucket.add(d.getYear() * 12L + d.getMonthValue());
    }
    var b = p.get("basics");
    boolean basics =
        !text(b, "name", 160).isBlank()
            && !text(b, "headline", 160).isBlank()
            && !text(b, "city", 160).isBlank();
    boolean history = false;
    for (var e : array(p, "education", 30))
      history |= !text(e, "institute", 160).isBlank() && !text(e, "degree", 160).isBlank();
    for (var e : array(p, "experience", 40))
      history |=
          !text(e, "company", 160).isBlank()
              && !text(e, "role", 160).isBlank()
              && !text(e, "type", 64).isBlank();
    for (var e : array(p, "projects", 40))
      history |= !text(e, "title", 160).isBlank() && !text(e, "oneLiner", 1000).isBlank();
    var pref = p.get("preferences");
    boolean prefs =
        array(pref, "roles", 40).size() > 0
            && array(pref, "jobTypes", 40).size() > 0
            && array(pref, "workModes", 40).size() > 0
            && (bool(pref, "remoteIndia")
                || java.util.stream.StreamSupport.stream(
                        array(pref, "locations", 30).spliterator(), false)
                    .anyMatch(v -> !v.asText().isBlank()));
    var checks = new LinkedHashMap<String, Boolean>();
    checks.put("basics", basics);
    checks.put("background", history);
    checks.put("skills", readyForMatching(p));
    checks.put("preferences", prefs);
    Double override = number(p, "experienceOverride", 80);
    return Map.ofEntries(
        Map.entry("fullTimeMonths", full.size()),
        Map.entry("internshipMonths", interns.size()),
        Map.entry("fullTimeYears", Math.round(full.size() / 12.0 * 10) / 10.0),
        Map.entry("internshipYears", Math.round(interns.size() / 12.0 * 10) / 10.0),
        Map.entry("unknownFullTimePeriods", unknownFull),
        Map.entry("unknownInternshipPeriods", unknownIntern),
        Map.entry(
            "effectiveYears",
            override == null ? Math.round(full.size() / 12.0 * 10) / 10.0 : override),
        Map.entry("overridden", override != null),
        Map.entry("completion", checks),
        Map.entry(
            "completionPercent",
            checks.values().stream().filter(Boolean::booleanValue).count() * 25),
        Map.entry("complete", !checks.containsValue(false)));
  }

  Map<String, Object> response(long version, JsonNode p, Object updated) {
    var out = new LinkedHashMap<String, Object>();
    out.put("version", version);
    out.put("profile", p);
    out.put("computed", computed(p));
    out.put("updatedAt", updated);
    return out;
  }

  // Normalize only the skill arrays on read. Do not rewrite stored documents
  // or revalidate unrelated fields against today's profile rules.
  ObjectNode storedProfile(JsonNode document) {
    var p = (ObjectNode) document;
    p.set("skills", skills(p, "skills", true));
    for (String section : List.of("experience", "projects")) {
      for (var row : p.path(section)) {
        ((ObjectNode) row).set("skills", skills(row, "skills", true));
      }
    }
    return p;
  }

  Map<String, Object> load(String token) {
    return a.transaction(
        () -> {
          var s = a.session(token, true);
          var rows =
              a.db.queryForList(
                  "SELECT version,document::text,updated_at FROM app.profiles WHERE user_id=?",
                  s.user().id());
          if (rows.isEmpty()) {
            var p = validate(JSON.createObjectNode());
            var name =
                a.db.queryForObject(
                    "SELECT full_name FROM app.users WHERE id=?", String.class, s.user().id());
            ((ObjectNode) p.get("basics")).put("name", name).put("contactEmail", s.user().email());
            return response(0, p, null);
          }
          var r = rows.getFirst();
          return response(
              ((Number) r.get("version")).longValue(),
              storedProfile(JSON.readTree((String) r.get("document"))),
              r.get("updated_at").toString());
        });
  }

  Map<String, Object> save(String token, JsonNode input) {
    return a.transaction(
        () -> {
          var s = a.session(token, true);
          object(input, "request", "version", "profile");
          var v = input.get("version");
          if (v == null
              || !v.isIntegralNumber()
              || !v.canConvertToLong()
              || v.asLong() < 0
              || v.asLong() == Long.MAX_VALUE) bad("version");
          long version = v.asLong();
          var p = validate(input.get("profile"));
          var current =
              a.db.queryForList(
                  "SELECT version FROM app.profiles WHERE user_id=? FOR UPDATE", s.user().id());
          long actual =
              current.isEmpty() ? 0 : ((Number) current.getFirst().get("version")).longValue();
          if (version != actual) throw new ApiError(409, "profile_conflict");
          String json = JSON.writeValueAsString(p);
          // JSONB text adds structural whitespace. Reject its exact stored size before INSERT,
          // so a near-limit valid wire body returns 413 instead of a database constraint error.
          if (json.getBytes(java.nio.charset.StandardCharsets.UTF_8).length > LIMIT
              || a.db.queryForObject("SELECT octet_length(?::jsonb::text)", Integer.class, json)
                  > LIMIT) throw new ApiError(413, "profile_too_large");
          a.db.update(
              "INSERT INTO app.profiles(user_id,version,document,updated_at) VALUES"
                  + " (?,?,?::jsonb,?) ON CONFLICT(user_id) DO UPDATE SET"
                  + " version=EXCLUDED.version,document=EXCLUDED.document,updated_at=EXCLUDED.updated_at",
              s.user().id(),
              version + 1,
              json,
              a.now());
          return response(version + 1, p, a.now().toString());
        });
  }
}
