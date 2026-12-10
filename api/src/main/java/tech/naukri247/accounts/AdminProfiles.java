package tech.naukri247.accounts;

import jakarta.servlet.http.HttpServletRequest;
import java.nio.charset.StandardCharsets;
import java.sql.Timestamp;
import java.time.Instant;
import java.time.LocalDate;
import java.util.ArrayList;
import java.util.Base64;
import java.util.LinkedHashMap;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;
import org.springframework.stereotype.Service;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.json.JsonMapper;

/** Owner-only read access to saved user profiles after setting enablement and reason logging. */
@Service
class AdminProfiles {
  static final int PAGE = 25;
  static final List<String> SECTIONS =
      List.of(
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
          "preferences");
  private static final Set<String> REASONS = Set.of("support", "safety", "matching");

  private final Accounts accounts;
  private final AdminGuard guard;
  private final AdminAudit audit;
  private final AdminFlags flags;
  private final JsonMapper json = JsonMapper.builder().build();

  AdminProfiles(Accounts accounts, AdminGuard guard, AdminAudit audit, AdminFlags flags) {
    this.accounts = accounts;
    this.guard = guard;
    this.audit = audit;
    this.flags = flags;
  }

  Map<String, Object> list(HttpServletRequest request, String q, String cursor) {
    var ctx = guard.authorize(request, "profiles.read", false, "profiles.list");
    requireEnabled(ctx, "profiles.list");
    String search = parseSearch(ctx, q);
    Cursor after = decodeCursor(ctx, cursor);

    var sql =
        new StringBuilder(
            """
            SELECT u.id, u.username, u.full_name, u.email, u.created_at, u.email_verified_at,
                   p.document::text AS document_json
            FROM app.users u
            LEFT JOIN app.profiles p ON p.user_id = u.id
            WHERE u.id <> ?
              AND NOT EXISTS (SELECT 1 FROM jobs.admin_grants g WHERE g.account_id = u.id)
              AND NOT EXISTS (SELECT 1 FROM app.usage_intake_canary c WHERE c.user_id = u.id)
            """);
    var args = new ArrayList<Object>();
    args.add(accounts.excludedOwner());
    if (search != null) {
      sql.append(
          """
           AND (position(lower(?) in lower(u.username)) > 0
            OR position(lower(?) in lower(COALESCE(u.full_name, ''))) > 0
            OR position(lower(?) in lower(COALESCE(p.document->'basics'->>'name', ''))) > 0
            OR EXISTS (
              SELECT 1
              FROM jsonb_array_elements(
                CASE WHEN jsonb_typeof(p.document->'skills') = 'array'
                     THEN p.document->'skills'
                     ELSE '[]'::jsonb END
              ) sk
              WHERE position(lower(?) in lower(COALESCE(sk->>'name', ''))) > 0
            ))
          """);
      args.add(search);
      args.add(search);
      args.add(search);
      args.add(search);
    }
    if (after != null) {
      sql.append(" AND (u.created_at, u.id) < (?::timestamptz, ?::bigint)");
      args.add(Timestamp.from(after.at()));
      args.add(after.id());
    }
    sql.append(" ORDER BY u.created_at DESC, u.id DESC LIMIT ").append(PAGE + 1);

    var rows = accounts.db.queryForList(sql.toString(), args.toArray());
    boolean more = rows.size() > PAGE;
    if (more) rows = rows.subList(0, PAGE);

    var items = new ArrayList<Map<String, Object>>(rows.size());
    for (var row : rows) items.add(listItem(row));

    String next = null;
    if (more && !rows.isEmpty()) {
      var last = rows.getLast();
      next = encodeCursor(AdminRows.instant(last.get("created_at")), AdminRows.num(last.get("id")));
    }

    var summary = new LinkedHashMap<String, Object>();
    summary.put("qLength", search == null ? 0 : search.length());
    summary.put("pageSize", items.size());
    if (after != null) summary.put("paged", true);
    audit.ok(ctx, "profiles.list", "profile", null, null, summary);

    var body = new LinkedHashMap<String, Object>();
    body.put("items", items);
    body.put("next", next);
    return body;
  }

  Map<String, Object> detail(HttpServletRequest request, long accountId, String reason) {
    var ctx = guard.authorize(request, "profiles.read", false, "profiles.view");
    requireEnabled(ctx, "profiles.view");
    String validatedReason = parseReason(ctx, accountId, reason);
    String targetId = Long.toString(accountId);
    if (accountId <= 0) {
      audit.terminal(
          ctx, "profiles.view", "account", targetId, validatedReason, Map.of(), "failed");
      throw new ApiError(404, "not_found");
    }
    if (guard.owner(accountId) || isStaff(accountId)) {
      audit.terminal(
          ctx, "profiles.view", "account", targetId, validatedReason, Map.of(), "denied");
      throw new ApiError(403, "forbidden");
    }
    var users =
        accounts.db.queryForList(
            """
            SELECT id, email, email_verified_at, username, full_name, created_at
            FROM app.users
            WHERE id=?
              AND NOT EXISTS (
                SELECT 1 FROM app.usage_intake_canary c WHERE c.user_id = app.users.id
              )
            """,
            accountId);
    if (users.isEmpty()) {
      audit.terminal(
          ctx, "profiles.view", "account", targetId, validatedReason, Map.of(), "failed");
      throw new ApiError(404, "not_found");
    }

    var user = users.getFirst();
    var profiles =
        accounts.db.queryForList(
            "SELECT document::text AS document_json, updated_at FROM app.profiles WHERE user_id=?",
            accountId);
    var profileRow = profiles.isEmpty() ? null : profiles.getFirst();
    JsonNode doc = profileRow == null ? null : parseDoc(profileRow.get("document_json"));
    String updatedDay = profileRow == null ? null : day(profileRow.get("updated_at"));
    Map<String, Boolean> states = sectionStates(doc);
    int filled = filledCount(states);

    var sectionUpdatedDays = new LinkedHashMap<String, String>();
    for (String section : SECTIONS) {
      sectionUpdatedDays.put(
          section, Boolean.TRUE.equals(states.get(section)) ? updatedDay : null);
    }

    String accountEmail = str(user.get("email"));
    String fullName = str(user.get("full_name"));
    var contact = new LinkedHashMap<String, Object>();
    contact.put("email", accountEmail);
    contact.put("contactEmail", doc == null ? "" : text(doc.get("basics"), "contactEmail"));
    contact.put("phone", doc == null ? "" : text(doc.get("basics"), "phone"));

    var body = new LinkedHashMap<String, Object>();
    body.put("accountId", AdminRows.num(user.get("id")));
    body.put("username", str(user.get("username")));
    body.put("name", preferredName(doc, fullName));
    body.put("accountName", fullName);
    body.put("created", day(user.get("created_at")));
    body.put("verified", user.get("email_verified_at") != null);
    body.put("contact", contact);
    body.put("completeness", Map.of("filled", filled, "total", SECTIONS.size()));
    body.put("hasProfile", profileRow != null);
    body.put("updatedDay", updatedDay);
    body.put("sectionUpdatedDays", sectionUpdatedDays);
    body.put("profile", whitelistedProfile(doc));

    audit.ok(
        ctx,
        "profiles.view",
        "account",
        targetId,
        validatedReason,
        Map.of("hasProfile", profileRow != null, "sectionsFilled", filled));
    return body;
  }

  private void requireEnabled(AdminContext ctx, String action) {
    if (!flags.ownerProfileViewEnabled()) {
      audit.terminal(
          ctx,
          action,
          "setting",
          "owner_profile_view",
          null,
          Map.of("code", "profile_view_off"),
          "denied");
      throw new ApiError(409, "profile_view_off");
    }
  }

  private boolean isStaff(long accountId) {
    return Boolean.TRUE.equals(
        accounts.db.queryForObject(
            "SELECT EXISTS(SELECT 1 FROM jobs.admin_grants WHERE account_id=?)",
            Boolean.class,
            accountId));
  }

  private String parseSearch(AdminContext ctx, String q) {
    if (q == null) return null;
    String s = q.strip();
    if (s.isEmpty()) return null;
    if (s.length() < 2 || s.length() > 100 || hasControlChars(s)) {
      audit.terminal(
          ctx, "profiles.list", "profile", null, null, Map.of("qLength", s.length()), "failed");
      throw new ApiError(422, "invalid");
    }
    return s;
  }

  private String parseReason(AdminContext ctx, long accountId, String raw) {
    String targetId = Long.toString(accountId);
    if (raw == null) {
      audit.terminal(ctx, "profiles.view", "account", targetId, null, Map.of(), "failed");
      throw new ApiError(422, "invalid");
    }
    String s = raw.strip();
    if (REASONS.contains(s)) return s;
    if (s.startsWith("other:")) {
      String detail = s.substring("other:".length()).strip();
      if (detail.length() >= 10 && detail.length() <= 200 && !hasControlChars(detail)) {
        return "other:" + detail;
      }
    }
    audit.terminal(ctx, "profiles.view", "account", targetId, null, Map.of(), "failed");
    throw new ApiError(422, "invalid");
  }

  private Cursor decodeCursor(AdminContext ctx, String raw) {
    if (raw == null || raw.isBlank()) return null;
    try {
      String decoded =
          new String(Base64.getUrlDecoder().decode(raw.strip()), StandardCharsets.UTF_8);
      int split = decoded.indexOf('|');
      if (split <= 0 || split == decoded.length() - 1) throw new IllegalArgumentException();
      Instant at = Instant.parse(decoded.substring(0, split));
      long id = Long.parseLong(decoded.substring(split + 1));
      if (id <= 0) throw new IllegalArgumentException();
      return new Cursor(at, id);
    } catch (Exception e) {
      audit.terminal(ctx, "profiles.list", "profile", null, null, Map.of(), "failed");
      throw new ApiError(422, "invalid");
    }
  }

  private static String encodeCursor(Instant at, long id) {
    return Base64.getUrlEncoder()
        .withoutPadding()
        .encodeToString((at.toString() + "|" + id).getBytes(StandardCharsets.UTF_8));
  }

  private Map<String, Object> listItem(Map<String, Object> row) {
    JsonNode doc = parseDoc(row.get("document_json"));
    Map<String, Boolean> states = sectionStates(doc);
    var item = new LinkedHashMap<String, Object>();
    item.put("accountId", AdminRows.num(row.get("id")));
    item.put("username", str(row.get("username")));
    item.put("firstName", firstName(preferredName(doc, str(row.get("full_name")))));
    item.put("email", AdminPermissions.maskEmail(str(row.get("email"))));
    item.put("created", day(row.get("created_at")));
    item.put("verified", row.get("email_verified_at") != null);
    item.put("completeness", Map.of("filled", filledCount(states), "total", SECTIONS.size()));
    item.put("skills", topSkillNames(doc, 5));
    return item;
  }

  private JsonNode parseDoc(Object value) {
    if (value == null) return null;
    String raw = value.toString();
    if (raw.isBlank()) return null;
    try {
      JsonNode node = json.readTree(raw);
      return node != null && node.isObject() ? node : null;
    } catch (Exception e) {
      return null;
    }
  }

  private static Map<String, Boolean> sectionStates(JsonNode doc) {
    var states = new LinkedHashMap<String, Boolean>();
    if (doc == null || !doc.isObject()) {
      for (String section : SECTIONS) states.put(section, false);
      return states;
    }
    JsonNode basics = doc.get("basics");
    boolean hasBasics =
        !text(basics, "name").isEmpty()
            || !text(basics, "headline").isEmpty()
            || !text(basics, "city").isEmpty()
            || !text(basics, "contactEmail").isEmpty()
            || !text(basics, "phone").isEmpty()
            || hasArray(basics == null ? null : basics.get("links"));
    states.put("basics", hasBasics);
    states.put("summary", !text(doc, "summary").isEmpty());
    states.put("education", hasArray(doc.get("education")));
    states.put("experience", hasArray(doc.get("experience")));
    states.put("projects", hasArray(doc.get("projects")));
    states.put("skills", hasArray(doc.get("skills")));
    states.put("achievements", hasArray(doc.get("achievements")));
    states.put("certifications", hasArray(doc.get("certifications")));
    states.put("publications", hasArray(doc.get("publications")));
    JsonNode availability = doc.get("availability");
    boolean hasAvailability =
        number(availability, "noticeDays") != null
            || !text(availability, "earliestJoining").isEmpty()
            || !text(availability, "graduation").isEmpty();
    states.put("availability", hasAvailability);
    JsonNode pref = doc.get("preferences");
    boolean hasPreferences =
        hasArray(pref == null ? null : pref.get("roles"))
            || hasArray(pref == null ? null : pref.get("jobTypes"))
            || hasArray(pref == null ? null : pref.get("workModes"))
            || hasArray(pref == null ? null : pref.get("locations"))
            || hasArray(pref == null ? null : pref.get("companyTypes"))
            || bool(pref, "relocate")
            || bool(pref, "remoteIndia")
            || number(pref, "salaryMin") != null
            || number(pref, "salaryMax") != null
            || number(pref, "stipendMin") != null;
    states.put("preferences", hasPreferences);
    return states;
  }

  private static int filledCount(Map<String, Boolean> states) {
    int count = 0;
    for (Boolean value : states.values()) if (Boolean.TRUE.equals(value)) count++;
    return count;
  }

  private static List<String> topSkillNames(JsonNode doc, int limit) {
    if (doc == null) return List.of();
    JsonNode arr = doc.get("skills");
    if (arr == null || !arr.isArray()) return List.of();
    var out = new ArrayList<String>(Math.min(limit, arr.size()));
    var seen = new LinkedHashSet<String>();
    for (JsonNode entry : arr) {
      String name = text(entry, "name");
      if (!name.isEmpty() && seen.add(name)) {
        out.add(name);
        if (out.size() >= limit) break;
      }
    }
    return out;
  }

  private static Map<String, Object> whitelistedProfile(JsonNode doc) {
    var out = new LinkedHashMap<String, Object>();
    JsonNode basicsNode = doc == null ? null : doc.get("basics");
    var basics = new LinkedHashMap<String, Object>();
    basics.put("name", text(basicsNode, "name"));
    basics.put("headline", text(basicsNode, "headline"));
    basics.put("city", text(basicsNode, "city"));
    basics.put("contactEmail", text(basicsNode, "contactEmail"));
    basics.put("phone", text(basicsNode, "phone"));
    basics.put("links", readLinks(basicsNode));
    out.put("basics", basics);
    out.put("summary", doc == null ? "" : text(doc, "summary"));
    out.put("education", readEducation(doc));
    out.put("experience", readExperience(doc));
    out.put("projects", readProjects(doc));
    out.put("skills", readSkills(doc));
    out.put("achievements", readAchievements(doc));
    out.put("certifications", readCertifications(doc));
    out.put("publications", readPublications(doc));
    out.put("availability", readAvailability(doc == null ? null : doc.get("availability")));
    out.put("preferences", readPreferences(doc == null ? null : doc.get("preferences")));
    out.put("experienceOverride", number(doc, "experienceOverride"));
    return out;
  }

  private static List<Map<String, Object>> readLinks(JsonNode parent) {
    var out = new ArrayList<Map<String, Object>>();
    if (parent == null || parent.get("links") == null || !parent.get("links").isArray()) return out;
    for (JsonNode node : parent.get("links")) {
      if (!node.isObject()) continue;
      var item = new LinkedHashMap<String, Object>();
      item.put("label", text(node, "label"));
      item.put("url", text(node, "url"));
      out.add(item);
    }
    return out;
  }

  private static List<Map<String, Object>> readSkills(JsonNode parent) {
    var out = new ArrayList<Map<String, Object>>();
    if (parent == null || parent.get("skills") == null || !parent.get("skills").isArray()) {
      return out;
    }
    for (JsonNode node : parent.get("skills")) {
      if (!node.isObject()) continue;
      var item = new LinkedHashMap<String, Object>();
      item.put("name", text(node, "name"));
      item.put("custom", bool(node, "custom"));
      item.put("group", text(node, "group"));
      item.put("level", text(node, "level"));
      item.put("years", number(node, "years"));
      out.add(item);
    }
    return out;
  }

  private static List<Map<String, Object>> readEducation(JsonNode doc) {
    var out = new ArrayList<Map<String, Object>>();
    if (doc == null || doc.get("education") == null || !doc.get("education").isArray()) return out;
    for (JsonNode node : doc.get("education")) {
      if (!node.isObject()) continue;
      var item = new LinkedHashMap<String, Object>();
      item.put("institute", text(node, "institute"));
      item.put("degree", text(node, "degree"));
      item.put("branch", text(node, "branch"));
      item.put("start", text(node, "start"));
      item.put("end", text(node, "end"));
      item.put("expectedGraduation", bool(node, "expectedGraduation"));
      item.put("grade", text(node, "grade"));
      item.put("coursework", stringList(node.get("coursework")));
      out.add(item);
    }
    return out;
  }

  private static List<Map<String, Object>> readExperience(JsonNode doc) {
    var out = new ArrayList<Map<String, Object>>();
    if (doc == null || doc.get("experience") == null || !doc.get("experience").isArray()) {
      return out;
    }
    for (JsonNode node : doc.get("experience")) {
      if (!node.isObject()) continue;
      var item = new LinkedHashMap<String, Object>();
      item.put("company", text(node, "company"));
      item.put("role", text(node, "role"));
      item.put("type", text(node, "type"));
      item.put("start", text(node, "start"));
      item.put("end", text(node, "end"));
      item.put("ongoing", bool(node, "ongoing"));
      item.put("location", text(node, "location"));
      item.put("workMode", text(node, "workMode"));
      item.put("skills", readSkills(node));
      item.put("bullets", stringList(node.get("bullets")));
      out.add(item);
    }
    return out;
  }

  private static List<Map<String, Object>> readProjects(JsonNode doc) {
    var out = new ArrayList<Map<String, Object>>();
    if (doc == null || doc.get("projects") == null || !doc.get("projects").isArray()) return out;
    for (JsonNode node : doc.get("projects")) {
      if (!node.isObject()) continue;
      var item = new LinkedHashMap<String, Object>();
      item.put("title", text(node, "title"));
      item.put("oneLiner", text(node, "oneLiner"));
      item.put("role", text(node, "role"));
      item.put("teamSize", number(node, "teamSize"));
      item.put("start", text(node, "start"));
      item.put("end", text(node, "end"));
      item.put("links", readLinks(node));
      item.put("skills", readSkills(node));
      item.put("bullets", stringList(node.get("bullets")));
      out.add(item);
    }
    return out;
  }

  private static List<Map<String, Object>> readAchievements(JsonNode doc) {
    var out = new ArrayList<Map<String, Object>>();
    if (doc == null || doc.get("achievements") == null || !doc.get("achievements").isArray()) {
      return out;
    }
    for (JsonNode node : doc.get("achievements")) {
      if (!node.isObject()) continue;
      var item = new LinkedHashMap<String, Object>();
      item.put("title", text(node, "title"));
      item.put("issuer", text(node, "issuer"));
      item.put("date", text(node, "date"));
      item.put("description", text(node, "description"));
      item.put("link", text(node, "link"));
      out.add(item);
    }
    return out;
  }

  private static List<Map<String, Object>> readCertifications(JsonNode doc) {
    var out = new ArrayList<Map<String, Object>>();
    if (doc == null
        || doc.get("certifications") == null
        || !doc.get("certifications").isArray()) return out;
    for (JsonNode node : doc.get("certifications")) {
      if (!node.isObject()) continue;
      var item = new LinkedHashMap<String, Object>();
      item.put("title", text(node, "title"));
      item.put("issuer", text(node, "issuer"));
      item.put("date", text(node, "date"));
      item.put("expiry", text(node, "expiry"));
      item.put("credentialId", text(node, "credentialId"));
      item.put("description", text(node, "description"));
      item.put("link", text(node, "link"));
      out.add(item);
    }
    return out;
  }

  private static List<Map<String, Object>> readPublications(JsonNode doc) {
    var out = new ArrayList<Map<String, Object>>();
    if (doc == null || doc.get("publications") == null || !doc.get("publications").isArray()) {
      return out;
    }
    for (JsonNode node : doc.get("publications")) {
      if (!node.isObject()) continue;
      var item = new LinkedHashMap<String, Object>();
      item.put("title", text(node, "title"));
      item.put("publisher", text(node, "publisher"));
      item.put("authors", text(node, "authors"));
      item.put("date", text(node, "date"));
      item.put("description", text(node, "description"));
      item.put("link", text(node, "link"));
      out.add(item);
    }
    return out;
  }

  private static Map<String, Object> readAvailability(JsonNode node) {
    var out = new LinkedHashMap<String, Object>();
    out.put("noticeDays", number(node, "noticeDays"));
    out.put("earliestJoining", text(node, "earliestJoining"));
    out.put("graduation", text(node, "graduation"));
    return out;
  }

  private static Map<String, Object> readPreferences(JsonNode node) {
    var out = new LinkedHashMap<String, Object>();
    out.put("roles", stringList(node == null ? null : node.get("roles")));
    out.put("jobTypes", stringList(node == null ? null : node.get("jobTypes")));
    out.put("workModes", stringList(node == null ? null : node.get("workModes")));
    out.put("locations", stringList(node == null ? null : node.get("locations")));
    out.put("relocate", bool(node, "relocate"));
    out.put("remoteIndia", bool(node, "remoteIndia"));
    out.put("salaryMin", number(node, "salaryMin"));
    out.put("salaryMax", number(node, "salaryMax"));
    out.put("stipendMin", number(node, "stipendMin"));
    out.put("companyTypes", stringList(node == null ? null : node.get("companyTypes")));
    return out;
  }

  private static List<String> stringList(JsonNode node) {
    var out = new ArrayList<String>();
    if (node == null || !node.isArray()) return out;
    for (JsonNode entry : node) {
      if (entry != null && entry.isString()) {
        String s = entry.asText().strip();
        if (!s.isEmpty()) out.add(s);
      }
    }
    return out;
  }

  private static String preferredName(JsonNode doc, String fallback) {
    if (doc != null) {
      String profileName = text(doc.get("basics"), "name");
      if (!profileName.isEmpty()) return profileName;
    }
    return fallback == null ? "" : fallback.strip();
  }

  private static String firstName(String name) {
    if (name == null || name.isBlank()) return "";
    String[] parts = name.strip().split("\\s+", 2);
    return parts[0];
  }

  private static boolean hasArray(JsonNode node) {
    return node != null && node.isArray() && !node.isEmpty();
  }

  private static String text(JsonNode node, String field) {
    if (node == null || !node.isObject()) return "";
    JsonNode v = node.get(field);
    return v != null && v.isString() ? v.asText().strip() : "";
  }

  private static boolean bool(JsonNode node, String field) {
    if (node == null || !node.isObject()) return false;
    JsonNode v = node.get(field);
    return v != null && v.isBoolean() && v.asBoolean();
  }

  private static Double number(JsonNode node, String field) {
    if (node == null || !node.isObject()) return null;
    JsonNode v = node.get(field);
    if (v == null || !v.isNumber() || !Double.isFinite(v.asDouble())) return null;
    return v.asDouble();
  }

  private static String str(Object value) {
    return value == null ? "" : value.toString().strip();
  }

  private static String day(Object value) {
    if (value == null) return null;
    return LocalDate.ofInstant(AdminRows.instant(value), AdminGuard.IST).toString();
  }

  private static boolean hasControlChars(String text) {
    return text.codePoints().anyMatch(c -> c == 0 || Character.isISOControl(c));
  }

  private record Cursor(Instant at, long id) {}
}
