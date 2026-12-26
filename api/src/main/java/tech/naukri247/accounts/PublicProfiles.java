package tech.naukri247.accounts;

import java.net.URI;
import java.sql.Timestamp;
import java.util.*;
import org.springframework.core.env.Environment;
import org.springframework.stereotype.Service;
import tools.jackson.databind.JsonNode;

@Service
class PublicProfiles {
  static final String PROPERTY = "NAUKRI247_PUBLIC_PROFILES";
  static final int PROFILE_PER_MINUTE = 30;
  static final int PROFILE_TOTAL = 300;
  static final int RESUME_PER_MINUTE = 10;
  static final int RESUME_TOTAL = 100;
  private static final String ZERO_UUID = "00000000-0000-0000-0000-000000000000";
  private static final String PDF = "application/pdf";
  private static final String DOCX =
      "application/vnd.openxmlformats-officedocument.wordprocessingml.document";

  // Single uniform query executed for every public profile and resume request so unknown,
  // hidden, pending, suspended, deleted, admin-only, and no-profile lookups do identical DB work.
  // The database decides visibility and returns profile text, contact switches, and resume file
  // key only when the page may be shown.
  static final String PUBLIC_READ_SQL =
      """
      WITH account AS (
        SELECT
          u.id,
          u.username,
          u.full_name,
          COALESCE(v.show_phone, false) AS show_phone,
          COALESCE(v.show_email, false) AS show_email,
          COALESCE(v.show_city, false) AS show_city,
          COALESCE(v.show_links, false) AS show_links,
          COALESCE(v.show_resume, false) AS show_resume,
          v.public_resume_id,
          (
            u.id IS NOT NULL
            AND u.status = 'active'
            AND u.id <> ?
            AND COALESCE(v.page_public, true)
            AND NOT EXISTS (
              SELECT 1 FROM jobs.admin_suspensions s
              WHERE s.account_id = COALESCE(u.id, 0)
                AND s.restored_at IS NULL
                AND (s."until" IS NULL OR s."until" > ?)
            )
            AND (
              EXISTS (
                SELECT 1 FROM app.account_consent c
                WHERE c.user_id = COALESCE(u.id, 0)
                  AND c.terms_version >= ? AND c.privacy_version >= ?
              )
              OR EXISTS (
                SELECT 1 FROM app.account_privacy_consent pc
                WHERE pc.user_id = COALESCE(u.id, 0)
                  AND pc.terms_version >= ? AND pc.privacy_version >= ?
              )
            )
          ) AS visible
        FROM (SELECT ?::text AS lookup_username) q
        LEFT JOIN app.users u ON u.username = q.lookup_username
        LEFT JOIN app.profile_visibility v ON v.user_id = COALESCE(u.id, 0)
      )
      SELECT
        a.visible,
        CASE WHEN a.visible THEN a.username END AS username,
        CASE WHEN a.visible THEN a.full_name END AS full_name,
        CASE WHEN a.visible THEN p.document::text END AS document_json,
        CASE WHEN a.visible THEN a.show_phone ELSE false END AS show_phone,
        CASE WHEN a.visible THEN a.show_email ELSE false END AS show_email,
        CASE WHEN a.visible THEN a.show_city ELSE false END AS show_city,
        CASE WHEN a.visible THEN a.show_links ELSE false END AS show_links,
        CASE WHEN a.visible THEN a.show_resume ELSE false END AS show_resume,
        CASE WHEN a.visible AND a.show_resume THEN r.object_key END AS resume_object_key,
        CASE WHEN a.visible AND a.show_resume THEN r.media_type END AS resume_media_type
      FROM account a
      LEFT JOIN app.profiles p
        ON a.visible AND p.user_id = COALESCE(a.id, 0)
      LEFT JOIN app.resume_uploads r
        ON a.visible AND a.show_resume
       AND r.id = COALESCE(a.public_resume_id, CAST(? AS uuid))
       AND r.user_id = COALESCE(a.id, 0)
       AND r.state = 'stored'
      """;

  private static final Set<String> VISIBILITY_KEYS =
      Set.of(
          "version",
          "pagePublic",
          "showPhone",
          "showEmail",
          "showCity",
          "showLinks",
          "showResume",
          "resumeId");

  final Accounts a;
  final ResumeStorage storage;
  final Environment env;
  final Limiter profileLimiter = new Limiter(PROFILE_PER_MINUTE, PROFILE_TOTAL);
  final Limiter resumeLimiter = new Limiter(RESUME_PER_MINUTE, RESUME_TOTAL);

  PublicProfiles(Accounts a, ResumeStorage storage, Environment env) {
    this.a = a;
    this.storage = storage;
    this.env = env;
  }

  static boolean enabled(Environment env) {
    return env != null && "on".equalsIgnoreCase(env.getProperty(PROPERTY, "").strip());
  }

  record ResumeFile(byte[] bytes, String mediaType, String filename) {}

  /**
   * Bounded fixed-minute per-client + total rate limiter (same approach as Jobs.PreviewLimiter).
   */
  static final class Limiter {
    static final int CLIENTS = 256;
    private final int perClient;
    private final int totalLimit;
    private long minute = Long.MIN_VALUE;
    private int total;
    private final String[] keys = new String[CLIENTS];
    private final int[] counts = new int[CLIENTS];

    Limiter(int perClient, int totalLimit) {
      this.perClient = perClient;
      this.totalLimit = totalLimit;
    }

    void admit(String client, long epochSecond) {
      String key = normalizeClient(client);
      long nowMinute = Math.floorDiv(epochSecond, 60);
      int retry = (int) (60 - Math.floorMod(epochSecond, 60));
      synchronized (this) {
        if (minute != nowMinute) {
          minute = nowMinute;
          total = 0;
          Arrays.fill(keys, null);
          Arrays.fill(counts, 0);
        }
        if (total >= totalLimit) throw new ApiError(429, "rate_limited", retry);
        int slot = find(key);
        if (slot < 0) throw new ApiError(429, "rate_limited", retry);
        if (keys[slot] == null) {
          keys[slot] = key;
          counts[slot] = 0;
        }
        if (counts[slot] >= perClient) throw new ApiError(429, "rate_limited", retry);
        counts[slot]++;
        total++;
      }
    }

    /**
     * Groups IPv6 addresses by their first 64 bits, keeps IPv4 exact, and maps IPv4-mapped IPv6
     * (::ffff:a.b.c.d) onto its IPv4 address without performing any DNS lookup.
     */
    static String normalizeClient(String client) {
      String raw = client == null ? "" : client.strip();
      if (raw.isEmpty()) return "unknown";
      int zone = raw.indexOf('%');
      String candidate = zone >= 0 ? raw.substring(0, zone) : raw;
      byte[] v4 = parseIpv4(candidate);
      if (v4 != null) return formatIpv4(v4, 0);
      if (candidate.indexOf(':') >= 0) {
        byte[] v6 = parseIpv6(candidate);
        if (v6 != null) {
          if (isIpv4Mapped(v6)) return formatIpv4(v6, 12);
          int g0 = ((v6[0] & 0xff) << 8) | (v6[1] & 0xff);
          int g1 = ((v6[2] & 0xff) << 8) | (v6[3] & 0xff);
          int g2 = ((v6[4] & 0xff) << 8) | (v6[5] & 0xff);
          int g3 = ((v6[6] & 0xff) << 8) | (v6[7] & 0xff);
          return String.format(Locale.ROOT, "%x:%x:%x:%x::/64", g0, g1, g2, g3);
        }
      }
      return raw.length() > 80 ? raw.substring(0, 80) : raw;
    }

    private static boolean isIpv4Mapped(byte[] v6) {
      for (int i = 0; i < 10; i++) if (v6[i] != 0) return false;
      return (v6[10] & 0xff) == 0xff && (v6[11] & 0xff) == 0xff;
    }

    private static String formatIpv4(byte[] bytes, int offset) {
      return (bytes[offset] & 0xff)
          + "."
          + (bytes[offset + 1] & 0xff)
          + "."
          + (bytes[offset + 2] & 0xff)
          + "."
          + (bytes[offset + 3] & 0xff);
    }

    private static byte[] parseIpv4(String s) {
      String[] parts = s.split("\\.", -1);
      if (parts.length != 4) return null;
      byte[] out = new byte[4];
      for (int i = 0; i < 4; i++) {
        String p = parts[i];
        if (p.isEmpty() || p.length() > 3) return null;
        int val = 0;
        for (int j = 0; j < p.length(); j++) {
          char c = p.charAt(j);
          if (c < '0' || c > '9') return null;
          val = val * 10 + (c - '0');
        }
        if (val > 255) return null;
        out[i] = (byte) val;
      }
      return out;
    }

    private static byte[] parseIpv6(String s) {
      if (s.length() < 2 || s.length() > 45) return null;
      int doubleColon = s.indexOf("::");
      if (doubleColon >= 0 && s.indexOf("::", doubleColon + 1) >= 0) return null;
      int[] head = new int[8];
      int[] tail = new int[8];
      int headLen = 0;
      int tailLen = 0;
      if (doubleColon >= 0) {
        String left = s.substring(0, doubleColon);
        String right = s.substring(doubleColon + 2);
        if (!left.isEmpty()) {
          headLen = parseHextets(left, head, 8);
          if (headLen < 0) return null;
        }
        if (!right.isEmpty()) {
          tailLen = parseHextets(right, tail, 8);
          if (tailLen < 0) return null;
        }
        if (headLen + tailLen >= 8) return null;
      } else {
        headLen = parseHextets(s, head, 8);
        if (headLen != 8) return null;
      }
      byte[] out = new byte[16];
      for (int i = 0; i < headLen; i++) {
        out[i * 2] = (byte) ((head[i] >>> 8) & 0xff);
        out[i * 2 + 1] = (byte) (head[i] & 0xff);
      }
      int tailStart = 8 - tailLen;
      for (int i = 0; i < tailLen; i++) {
        out[(tailStart + i) * 2] = (byte) ((tail[i] >>> 8) & 0xff);
        out[(tailStart + i) * 2 + 1] = (byte) (tail[i] & 0xff);
      }
      return out;
    }

    private static int parseHextets(String part, int[] dest, int max) {
      String[] tokens = part.split(":", -1);
      int count = 0;
      for (int i = 0; i < tokens.length; i++) {
        String t = tokens[i];
        if (t.isEmpty()) return -1;
        if (t.indexOf('.') >= 0) {
          if (i != tokens.length - 1 || count + 2 > max) return -1;
          byte[] v4 = parseIpv4(t);
          if (v4 == null) return -1;
          dest[count++] = ((v4[0] & 0xff) << 8) | (v4[1] & 0xff);
          dest[count++] = ((v4[2] & 0xff) << 8) | (v4[3] & 0xff);
        } else {
          if (t.length() > 4 || count >= max) return -1;
          int val = 0;
          for (int j = 0; j < t.length(); j++) {
            int digit = Character.digit(t.charAt(j), 16);
            if (digit < 0) return -1;
            val = (val << 4) | digit;
          }
          dest[count++] = val;
        }
      }
      return count;
    }

    private int find(String client) {
      int home = Math.floorMod(client.hashCode(), CLIENTS);
      for (int n = 0; n < CLIENTS; n++) {
        int i = home + n;
        if (i >= CLIENTS) i -= CLIENTS;
        if (keys[i] == null || keys[i].equals(client)) return i;
      }
      return -1;
    }
  }

  Map<String, Object> readProfile(String username, String clientIp) {
    if (!enabled(env)) throw new ApiError(404, "not_found");
    profileLimiter.admit(clientIp, a.clock.instant().getEpochSecond());
    var row = fetchRow(username);
    if (!isVisible(row)) throw new ApiError(404, "not_found");
    JsonNode doc = parseDoc((String) row.get("document_json"));
    if (doc == null) throw new ApiError(404, "not_found");
    return buildPublicView(row, doc, storage.enabled());
  }

  ResumeFile readResume(String username, String clientIp) {
    if (!enabled(env)) throw new ApiError(404, "not_found");
    resumeLimiter.admit(clientIp, a.clock.instant().getEpochSecond());
    var row = fetchRow(username);
    if (!isVisible(row)
        || !Boolean.TRUE.equals(row.get("show_resume"))
        || row.get("resume_object_key") == null
        || !storage.enabled()) {
      throw new ApiError(404, "not_found");
    }
    String mediaType = (String) row.get("resume_media_type");
    String filename;
    if (PDF.equals(mediaType)) filename = "resume.pdf";
    else if (DOCX.equals(mediaType)) filename = "resume.docx";
    else throw new ApiError(404, "not_found");
    byte[] bytes = storage.get((String) row.get("resume_object_key"));
    if (bytes == null) throw new ApiError(404, "not_found");
    return new ResumeFile(bytes, mediaType, filename);
  }

  private Map<String, Object> fetchRow(String username) {
    String lookup = normalizeLookup(username);
    Timestamp now = Timestamp.from(a.clock.instant());
    var terms = Consent.PUBLIC_PROFILES_TERMS;
    var privacy = Consent.PUBLIC_PROFILES_PRIVACY;
    return a.db.queryForMap(
        PUBLIC_READ_SQL,
        a.excludedOwner(),
        now,
        terms,
        privacy,
        terms,
        privacy,
        lookup,
        ZERO_UUID);
  }

  private boolean isVisible(Map<String, Object> row) {
    return Boolean.TRUE.equals(row.get("visible")) && row.get("document_json") != null;
  }

  private static String normalizeLookup(String raw) {
    if (raw == null) return "";
    String s = raw.strip().toLowerCase(Locale.ROOT);
    if (!s.matches("[a-z0-9._-]{3,30}") || Accounts.RESERVED.contains(s)) return "";
    return s;
  }

  Map<String, Object> loadVisibility(String token) {
    if (!enabled(env)) throw new ApiError(404, "not_found");
    return a.transaction(
        () -> {
          long id = a.session(token, true).user().id();
          return visibilityView(id, false);
        });
  }

  Map<String, Object> saveVisibility(String token, JsonNode body) {
    if (!enabled(env)) throw new ApiError(404, "not_found");
    if (body == null || !body.isObject() || !VISIBILITY_KEYS.equals(body.propertyNames()))
      throw new ApiError(400, "invalid_visibility");
    var versionNode = body.get("version");
    if (versionNode == null
        || !versionNode.isIntegralNumber()
        || !versionNode.canConvertToLong()
        || versionNode.asLong() < 0
        || versionNode.asLong() == Long.MAX_VALUE) throw new ApiError(400, "invalid_visibility");
    long version = versionNode.asLong();
    boolean pagePublic = reqBool(body, "pagePublic");
    boolean showPhone = reqBool(body, "showPhone");
    boolean showEmail = reqBool(body, "showEmail");
    boolean showCity = reqBool(body, "showCity");
    boolean showLinks = reqBool(body, "showLinks");
    boolean showResume = reqBool(body, "showResume");
    UUID resumeId = parseOptionalUuid(body.get("resumeId"));
    if (showResume && resumeId == null) throw new ApiError(400, "invalid_visibility");
    if (!showResume) resumeId = null;
    if (showResume && !storage.enabled()) throw new ApiError(409, "resume_storage_disabled");
    final UUID chosenResume = resumeId;
    return a.transaction(
        () -> {
          long id = a.session(token, true).user().id();
          var current =
              a.db.queryForList(
                  "SELECT version FROM app.profile_visibility WHERE user_id=? FOR UPDATE", id);
          long actual =
              current.isEmpty() ? 0 : ((Number) current.getFirst().get("version")).longValue();
          if (version != actual) throw new ApiError(409, "visibility_conflict");
          if (showResume) {
            boolean ownsStored =
                Boolean.TRUE.equals(
                    a.db.queryForObject(
                        "SELECT EXISTS (SELECT 1 FROM app.resume_uploads WHERE id=? AND user_id=?"
                            + " AND state='stored')",
                        Boolean.class,
                        chosenResume,
                        id));
            if (!ownsStored) throw new ApiError(404, "resume_not_found");
          }
          a.db.update(
              """
              INSERT INTO app.profile_visibility(
                user_id, version, page_public, show_phone, show_email, show_city, show_links,
                show_resume, public_resume_id, updated_at)
              VALUES (?,?,?,?,?,?,?,?,?,?)
              ON CONFLICT (user_id) DO UPDATE SET
                version=EXCLUDED.version,
                page_public=EXCLUDED.page_public,
                show_phone=EXCLUDED.show_phone,
                show_email=EXCLUDED.show_email,
                show_city=EXCLUDED.show_city,
                show_links=EXCLUDED.show_links,
                show_resume=EXCLUDED.show_resume,
                public_resume_id=EXCLUDED.public_resume_id,
                updated_at=EXCLUDED.updated_at
              """,
              id,
              version + 1,
              pagePublic,
              showPhone,
              showEmail,
              showCity,
              showLinks,
              showResume,
              chosenResume,
              a.now());
          return visibilityView(id, false);
        });
  }

  private Map<String, Object> visibilityView(long userId, boolean lock) {
    var rows =
        a.db.queryForList(
            "SELECT"
                + " version,page_public,show_phone,show_email,show_city,show_links,show_resume,public_resume_id"
                + " FROM app.profile_visibility WHERE user_id=?"
                + (lock ? " FOR UPDATE" : ""),
            userId);
    var out = new LinkedHashMap<String, Object>();
    if (rows.isEmpty()) {
      out.put("version", 0L);
      out.put("pagePublic", true);
      out.put("showPhone", false);
      out.put("showEmail", false);
      out.put("showCity", false);
      out.put("showLinks", false);
      out.put("showResume", false);
      out.put("resumeId", null);
      return out;
    }
    var r = rows.getFirst();
    out.put("version", ((Number) r.get("version")).longValue());
    out.put("pagePublic", Boolean.TRUE.equals(r.get("page_public")));
    out.put("showPhone", Boolean.TRUE.equals(r.get("show_phone")));
    out.put("showEmail", Boolean.TRUE.equals(r.get("show_email")));
    out.put("showCity", Boolean.TRUE.equals(r.get("show_city")));
    out.put("showLinks", Boolean.TRUE.equals(r.get("show_links")));
    out.put("showResume", Boolean.TRUE.equals(r.get("show_resume")));
    out.put(
        "resumeId",
        r.get("public_resume_id") == null ? null : r.get("public_resume_id").toString());
    return out;
  }

  // Strictly builds the response from a fixed allowlist of fields, never mutating the stored doc.
  private static Map<String, Object> buildPublicView(
      Map<String, Object> row, JsonNode doc, boolean storageEnabled) {
    JsonNode basics = doc.get("basics");
    String name = text(basics, "name");
    if (name.isEmpty())
      name = row.get("full_name") == null ? "" : row.get("full_name").toString().strip();
    var out = new LinkedHashMap<String, Object>();
    out.put("name", name);
    out.put("username", row.get("username").toString());
    out.put("headline", text(basics, "headline"));
    out.put("summary", text(doc, "summary"));
    out.put("education", readEducation(doc));
    out.put("work", readWork(doc));
    out.put("projects", readProjects(doc));
    out.put("skills", readSkills(doc));
    out.put("achievements", readAchievements(doc));
    out.put("certifications", readCertifications(doc));
    out.put("publications", readPublications(doc));

    // Conditional fields: omitted completely when switched off or empty.
    if (Boolean.TRUE.equals(row.get("show_phone"))) {
      String phone = text(basics, "phone");
      if (!phone.isEmpty()) out.put("phone", phone);
    }
    if (Boolean.TRUE.equals(row.get("show_email"))) {
      // Strictly basics.contactEmail; never fall back to account login email app.users.email.
      String contactEmail = text(basics, "contactEmail");
      if (!contactEmail.isEmpty()) out.put("email", contactEmail);
    }
    if (Boolean.TRUE.equals(row.get("show_city"))) {
      String city = text(basics, "city");
      if (!city.isEmpty()) out.put("city", city);
    }
    if (Boolean.TRUE.equals(row.get("show_links"))) {
      var links = readLinks(basics);
      if (!links.isEmpty()) out.put("links", links);
    }
    if (Boolean.TRUE.equals(row.get("show_resume"))
        && row.get("resume_object_key") != null
        && storageEnabled) {
      out.put("hasResume", true);
    }
    return out;
  }

  private static List<Map<String, Object>> readEducation(JsonNode doc) {
    var out = new ArrayList<Map<String, Object>>();
    JsonNode arr = doc.get("education");
    if (arr == null || !arr.isArray()) return out;
    for (JsonNode n : arr) {
      if (!n.isObject()) continue;
      var item = new LinkedHashMap<String, Object>();
      item.put("institute", text(n, "institute"));
      item.put("degree", text(n, "degree"));
      item.put("branch", text(n, "branch"));
      item.put("start", text(n, "start"));
      item.put("end", text(n, "end"));
      item.put("expectedGraduation", bool(n, "expectedGraduation"));
      item.put("grade", text(n, "grade"));
      item.put("coursework", stringList(n.get("coursework")));
      out.add(item);
    }
    return out;
  }

  private static List<Map<String, Object>> readWork(JsonNode doc) {
    var out = new ArrayList<Map<String, Object>>();
    JsonNode arr = doc.get("experience");
    if (arr == null || !arr.isArray()) return out;
    for (JsonNode n : arr) {
      if (!n.isObject()) continue;
      var item = new LinkedHashMap<String, Object>();
      item.put("company", text(n, "company"));
      item.put("role", text(n, "role"));
      item.put("type", text(n, "type"));
      item.put("start", text(n, "start"));
      item.put("end", text(n, "end"));
      item.put("ongoing", bool(n, "ongoing"));
      item.put("location", text(n, "location"));
      item.put("workMode", text(n, "workMode"));
      item.put("skills", readSkills(n));
      item.put("bullets", stringList(n.get("bullets")));
      out.add(item);
    }
    return out;
  }

  private static List<Map<String, Object>> readProjects(JsonNode doc) {
    var out = new ArrayList<Map<String, Object>>();
    JsonNode arr = doc.get("projects");
    if (arr == null || !arr.isArray()) return out;
    for (JsonNode n : arr) {
      if (!n.isObject()) continue;
      var item = new LinkedHashMap<String, Object>();
      item.put("title", text(n, "title"));
      item.put("oneLiner", text(n, "oneLiner"));
      item.put("role", text(n, "role"));
      item.put("teamSize", number(n, "teamSize"));
      item.put("start", text(n, "start"));
      item.put("end", text(n, "end"));
      item.put("links", readLinks(n));
      item.put("skills", readSkills(n));
      item.put("bullets", stringList(n.get("bullets")));
      out.add(item);
    }
    return out;
  }

  private static List<Map<String, Object>> readSkills(JsonNode parent) {
    var out = new ArrayList<Map<String, Object>>();
    JsonNode arr = parent == null ? null : parent.get("skills");
    if (arr == null || !arr.isArray()) return out;
    for (JsonNode n : arr) {
      if (!n.isObject()) continue;
      String name = text(n, "name");
      if (name.isEmpty()) continue;
      var item = new LinkedHashMap<String, Object>();
      item.put("name", name);
      item.put("group", text(n, "group"));
      item.put("level", text(n, "level"));
      item.put("years", number(n, "years"));
      out.add(item);
    }
    return out;
  }

  private static List<Map<String, Object>> readAchievements(JsonNode doc) {
    var out = new ArrayList<Map<String, Object>>();
    JsonNode arr = doc.get("achievements");
    if (arr == null || !arr.isArray()) return out;
    for (JsonNode n : arr) {
      if (!n.isObject()) continue;
      var item = new LinkedHashMap<String, Object>();
      item.put("title", text(n, "title"));
      item.put("issuer", text(n, "issuer"));
      item.put("date", text(n, "date"));
      item.put("description", text(n, "description"));
      String link = safeHttpUrl(text(n, "link"));
      if (link != null) item.put("link", link);
      out.add(item);
    }
    return out;
  }

  private static List<Map<String, Object>> readCertifications(JsonNode doc) {
    var out = new ArrayList<Map<String, Object>>();
    JsonNode arr = doc.get("certifications");
    if (arr == null || !arr.isArray()) return out;
    for (JsonNode n : arr) {
      if (!n.isObject()) continue;
      var item = new LinkedHashMap<String, Object>();
      item.put("title", text(n, "title"));
      item.put("issuer", text(n, "issuer"));
      item.put("date", text(n, "date"));
      item.put("expiry", text(n, "expiry"));
      item.put("credentialId", text(n, "credentialId"));
      item.put("description", text(n, "description"));
      String link = safeHttpUrl(text(n, "link"));
      if (link != null) item.put("link", link);
      out.add(item);
    }
    return out;
  }

  private static List<Map<String, Object>> readPublications(JsonNode doc) {
    var out = new ArrayList<Map<String, Object>>();
    JsonNode arr = doc.get("publications");
    if (arr == null || !arr.isArray()) return out;
    for (JsonNode n : arr) {
      if (!n.isObject()) continue;
      var item = new LinkedHashMap<String, Object>();
      item.put("title", text(n, "title"));
      item.put("publisher", text(n, "publisher"));
      item.put("authors", text(n, "authors"));
      item.put("date", text(n, "date"));
      item.put("description", text(n, "description"));
      String link = safeHttpUrl(text(n, "link"));
      if (link != null) item.put("link", link);
      out.add(item);
    }
    return out;
  }

  private static List<Map<String, Object>> readLinks(JsonNode parent) {
    var out = new ArrayList<Map<String, Object>>();
    JsonNode arr = parent == null ? null : parent.get("links");
    if (arr == null || !arr.isArray()) return out;
    for (JsonNode n : arr) {
      if (!n.isObject()) continue;
      String safe = safeHttpUrl(text(n, "url"));
      if (safe == null) continue;
      var item = new LinkedHashMap<String, Object>();
      item.put("label", text(n, "label"));
      item.put("url", safe);
      out.add(item);
    }
    return out;
  }

  static String safeHttpUrl(String raw) {
    if (raw == null || raw.isEmpty() || raw.length() > 2048) return null;
    if (raw.codePoints()
        .anyMatch(c -> Character.isWhitespace(c) || Character.isISOControl(c) || c == '\\'))
      return null;
    try {
      URI uri = new URI(raw);
      String scheme = uri.getScheme();
      if (scheme == null) return null;
      String lower = scheme.toLowerCase(Locale.ROOT);
      if (!("http".equals(lower) || "https".equals(lower))) return null;
      if (uri.getHost() == null || uri.getRawUserInfo() != null) return null;
      return raw;
    } catch (Exception e) {
      return null;
    }
  }

  private static JsonNode parseDoc(String raw) {
    if (raw == null || raw.isBlank()) return null;
    try {
      JsonNode node = Profiles.JSON.readTree(raw);
      return node != null && node.isObject() ? node : null;
    } catch (Exception e) {
      return null;
    }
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

  private static boolean reqBool(JsonNode body, String key) {
    JsonNode v = body.get(key);
    if (v == null || !v.isBoolean()) throw new ApiError(400, "invalid_visibility");
    return v.asBoolean();
  }

  private static UUID parseOptionalUuid(JsonNode node) {
    if (node == null || node.isNull()) return null;
    if (!node.isString() || node.asText().length() != 36)
      throw new ApiError(400, "invalid_visibility");
    try {
      return UUID.fromString(node.asText());
    } catch (IllegalArgumentException e) {
      throw new ApiError(400, "invalid_visibility");
    }
  }
}
