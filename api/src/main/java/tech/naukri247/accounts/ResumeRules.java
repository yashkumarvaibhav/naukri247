package tech.naukri247.accounts;

import java.time.YearMonth;
import java.time.format.DateTimeFormatter;
import java.util.*;
import java.util.regex.*;
import tools.jackson.databind.node.*;

/** Conservative rules: partial entries stay editable, uncertain facts are never invented. */
final class ResumeRules {
  static final List<String> SECTIONS =
      List.of(
          "summary",
          "education",
          "experience",
          "projects",
          "skills",
          "achievements",
          "certifications",
          "publications");
  static final Map<String, String> HEADINGS =
      Map.ofEntries(
          Map.entry("summary", "summary"),
          Map.entry("profile", "summary"),
          Map.entry("objective", "summary"),
          Map.entry("professional summary", "summary"),
          Map.entry("education", "education"),
          Map.entry("academic background", "education"),
          Map.entry("experience", "experience"),
          Map.entry("work experience", "experience"),
          Map.entry("employment", "experience"),
          Map.entry("internships", "experience"),
          Map.entry("projects", "projects"),
          Map.entry("personal projects", "projects"),
          Map.entry("skills", "skills"),
          Map.entry("technical skills", "skills"),
          Map.entry("technologies", "skills"),
          Map.entry("achievements", "achievements"),
          Map.entry("awards", "achievements"),
          Map.entry("certifications", "certifications"),
          Map.entry("certificates", "certifications"),
          Map.entry("publications", "publications"),
          Map.entry("research publications", "publications"),
          Map.entry("preferences", "preferences"),
          Map.entry("work preferences", "preferences"),
          Map.entry("contact", "basics"),
          Map.entry("links", "basics"),
          Map.entry("availability", "availability"));
  static final Pattern EMAIL =
      Pattern.compile("[A-Za-z0-9.!#$%&'*+/=?^_`{|}~-]+@[A-Za-z0-9.-]+\\.[A-Za-z]{2,}");
  static final Pattern URL = Pattern.compile("https?://[^\\s<>|]+", Pattern.CASE_INSENSITIVE);
  static final Pattern MONTH =
      Pattern.compile(
          "(?i)\\b(?:((?:19|20)\\d{2})[-/](0?[1-9]|1[0-2])|((?:Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec)[a-z]*)["
              + " .,/]+((?:19|20)\\d{2}))\\b");
  static final Map<String, String> GROUPS =
      Map.ofEntries(
          Map.entry("language", "languages"),
          Map.entry("framework", "frameworks"),
          Map.entry("database", "databases"),
          Map.entry("cloud", "cloud_devops"),
          Map.entry("data", "ml_ai"),
          Map.entry("ml", "ml_ai"),
          Map.entry("hardware", "electronics"),
          Map.entry("chips_electronics", "electronics"),
          Map.entry("certification", "certifications"),
          Map.entry("concept", "concepts"),
          Map.entry("tool", "tools"),
          Map.entry("tools", "tools"),
          Map.entry("security", "tools"));
  final Map<String, String> skillGroups = new HashMap<>();
  final ProfileCatalog catalog;

  ResumeRules(ProfileCatalog catalog) {
    this.catalog = catalog;
    for (var s : catalog.document.get("skills"))
      skillGroups.put(
          s.get("Name").asText(), GROUPS.getOrDefault(s.get("Category").asText(), "other"));
  }

  Map<String, Object> parse(String raw) {
    String text = raw.replace('\u00a0', ' ').replaceAll("[\\p{Cntrl}&&[^\\n\\t]]", "");
    var blocks = new LinkedHashMap<String, StringBuilder>();
    blocks.put("basics", new StringBuilder());
    String section = "basics";
    int headings = 0;
    for (String line : text.split("\\R")) {
      String clean = line.strip();
      String key = clean.toLowerCase(Locale.ROOT).replaceAll("[:：]$", "");
      if (HEADINGS.containsKey(key)) {
        section = HEADINGS.get(key);
        headings++;
        blocks.computeIfAbsent(section, _ -> new StringBuilder());
      } else blocks.computeIfAbsent(section, _ -> new StringBuilder()).append(clean).append('\n');
    }
    var p = Profiles.JSON.createObjectNode();
    var basics = p.putObject("basics");
    String contact = block(blocks, "basics");
    var lines = contact.lines().filter(s -> !s.isBlank()).toList();
    if (!lines.isEmpty()
        && !EMAIL.matcher(lines.getFirst()).find()
        && !URL.matcher(lines.getFirst()).find()) basics.put("name", cut(lines.getFirst(), 160));
    var email = EMAIL.matcher(contact);
    if (email.find()) basics.put("contactEmail", email.group());
    var phone =
        Pattern.compile(
                "(?m)(?:Phone|Mobile|Tel)\\s*:\\s*([+0-9 ()-]{7,40})", Pattern.CASE_INSENSITIVE)
            .matcher(contact);
    if (phone.find()) basics.put("phone", phone.group(1).strip());
    labeled(contact, basics, "city", "City");
    labeled(contact, basics, "headline", "Headline");
    basics.set("links", links(contact));
    p.put("summary", cut(block(blocks, "summary").strip(), 5000));
    for (String key :
        List.of(
            "education",
            "experience",
            "projects",
            "achievements",
            "certifications",
            "publications")) {
      var out = p.putArray(key);
      String body = block(blocks, key).strip();
      if (body.isEmpty()) continue;
      // Blank paragraphs or a new non-bullet line with a pipe begin an entry.
      var entries = new ArrayList<StringBuilder>();
      for (String line : body.split("\\R")) {
        if (line.isBlank()) {
          if (!entries.isEmpty() && !entries.getLast().isEmpty()) entries.add(new StringBuilder());
          continue;
        }
        if (entries.isEmpty()) entries.add(new StringBuilder());
        if (line.contains("|") && !line.matches("^[-•*].*") && !entries.getLast().isEmpty())
          entries.add(new StringBuilder());
        entries.getLast().append(line).append('\n');
      }
      for (var entry : entries) {
        String value = entry.toString().strip();
        if (value.isBlank() || out.size() >= (key.equals("education") ? 30 : 40)) continue;
        var row = out.addObject();
        var parts = value.lines().findFirst().orElse("").split("\\s*\\|\\s*");
        switch (key) {
          case "education" -> {
            row.put("institute", cut(parts[0], 160));
            if (parts.length > 1) row.put("degree", cut(parts[1], 160));
            if (parts.length > 2 && !MONTH.matcher(parts[2]).find())
              row.put("branch", cut(parts[2], 160));
            labeled(value, row, "grade", "Grade|CGPA|Percentage");
            if (value.toLowerCase(Locale.ROOT).contains("expected"))
              row.put("expectedGraduation", true);
            period(value, row, false);
            var courses = Pattern.compile("(?im)^Coursework:\\s*(.+)$").matcher(value);
            if (courses.find()) {
              var c = row.putArray("coursework");
              for (String item : courses.group(1).split("[,;]"))
                if (c.size() < 30) c.add(cut(item.strip(), 160));
            }
          }
          case "experience" -> {
            row.put("company", cut(parts[0], 160));
            if (parts.length > 1) row.put("role", cut(parts[1], 160));
            String lower = value.toLowerCase(Locale.ROOT);
            row.put(
                "type",
                lower.contains("intern")
                    ? "internship"
                    : lower.contains("freelance")
                        ? "freelance"
                        : lower.contains("contract")
                            ? "contract"
                            : lower.contains("full-time") || lower.contains("full time")
                                ? "full_time"
                                : "");
            period(value, row, true);
            labeled(value, row, "location", "Location");
            var wm = Pattern.compile("(?im)^Work mode: *(remote|hybrid|onsite) *$").matcher(value);
            if (wm.find()) row.put("workMode", wm.group(1).toLowerCase(Locale.ROOT));
            row.set("skills", tech(value));
            row.set("bullets", bullets(value));
          }
          case "projects" -> {
            row.put("title", cut(parts[0], 160));
            if (parts.length > 1) row.put("oneLiner", cut(parts[1], 1000));
            else
              row.put(
                  "oneLiner",
                  cut(
                      value
                          .lines()
                          .skip(1)
                          .filter(s -> !s.startsWith("Tech:"))
                          .findFirst()
                          .orElse(""),
                      1000));
            labeled(value, row, "role", "Role");
            row.set("skills", tech(value));
            row.set("links", links(value));
            row.set("bullets", bullets(value));
            period(value, row, false);
            var team = Pattern.compile("(?i)Team size:\\s*(\\d{1,4})").matcher(value);
            if (team.find() && Integer.parseInt(team.group(1)) > 0)
              row.put("teamSize", Integer.parseInt(team.group(1)));
          }
          default -> {
            row.put("title", cut(parts[0], 160));
            if (parts.length > 1)
              row.put(key.equals("publications") ? "publisher" : "issuer", cut(parts[1], 160));
            row.put(
                "description",
                cut(value.lines().skip(1).reduce("", (a, b) -> a + "\n" + b).strip(), 3000));
            var u = URL.matcher(value);
            if (u.find()) row.put("link", u.group());
            labeled(
                value,
                row,
                key.equals("publications") ? "authors" : "issuer",
                key.equals("publications") ? "Authors" : "Issuer");
            if (key.equals("certifications")) {
              labeled(value, row, "credentialId", "Credential ID");
              day(value, row, "expiry", "Expires|Expiry");
            }
            day(value, row, "date", "Date|Issued|Published");
          }
        }
      }
    }
    p.set("skills", skills(block(blocks, "skills")));
    var availability = p.putObject("availability");
    var notice =
        Pattern.compile("(?i)notice(?: period)?:?\\s*(\\d{1,3})\\s*days")
            .matcher(block(blocks, "availability"));
    if (notice.find() && Integer.parseInt(notice.group(1)) <= 730)
      availability.put("noticeDays", Integer.parseInt(notice.group(1)));
    day(block(blocks, "availability"), availability, "earliestJoining", "Earliest joining");
    day(block(blocks, "availability"), availability, "graduation", "Graduation");
    var pref = p.putObject("preferences");
    String wanted = block(blocks, "preferences");
    if (wanted.toLowerCase(Locale.ROOT).contains("remote india")) pref.put("remoteIndia", true);
    var roleLines = Pattern.compile("(?im)^Target roles: *(.+)$").matcher(wanted);
    if (roleLines.find()) {
      var roles = pref.putArray("roles");
      for (String role : roleLines.group(1).split("[,;]"))
        for (var r : catalog.document.get("roles"))
          if (r.get("id").asText().equals(role.strip())
              || r.get("name").asText().equalsIgnoreCase(role.strip())) {
            if (roles.size() < 31) roles.add(r.get("id").asText());
            break;
          }
    }

    var states = new LinkedHashMap<String, String>();
    int found = 0;
    for (String key : SECTIONS) {
      var v = p.get(key);
      boolean present = v.isArray() ? !v.isEmpty() : !v.asText().isBlank();
      if (present) found++;
      states.put(
          key,
          present
              ? (key.equals("skills") || key.equals("summary") ? "Found" : "Check this")
              : "Empty");
    }
    String message =
        headings == 0
            ? "We read the file but couldn't find clear sections. We've filled what we could —"
                  + " please check the empty parts."
            : "We filled " + found + " of 8 sections. The ones marked Empty need your help.";
    return Map.of("profile", p, "sections", states, "message", message);
  }

  static String block(Map<String, StringBuilder> b, String k) {
    return b.getOrDefault(k, new StringBuilder()).toString();
  }

  static String cut(String s, int n) {
    return s.length() > n ? s.substring(0, n) : s;
  }

  static void labeled(String value, ObjectNode out, String key, String labels) {
    var m = Pattern.compile("(?im)^(?:" + labels + "):\\s*(.+)$").matcher(value);
    if (m.find()) out.put(key, cut(m.group(1).strip(), 160));
  }

  static ArrayNode links(String value) {
    var out = Profiles.JSON.createArrayNode();
    var seen = new HashSet<String>();
    var m = URL.matcher(value);
    while (m.find() && out.size() < 10) {
      String url = m.group().replaceAll("[.,;)]$", "");
      try {
        var u = java.net.URI.create(url);
        if (u.getHost() != null && u.getUserInfo() == null && seen.add(url))
          out.addObject().put("label", u.getHost()).put("url", cut(url, 2048));
      } catch (IllegalArgumentException ignored) {
      }
    }
    return out;
  }

  static ArrayNode bullets(String value) {
    var out = Profiles.JSON.createArrayNode();
    value
        .lines()
        .filter(s -> s.matches("^[-•*]\\s+.*"))
        .limit(30)
        .forEach(s -> out.add(cut(s.replaceFirst("^[-•*]\\s+", ""), 1000)));
    return out;
  }

  static void day(String value, ObjectNode row, String key, String labels) {
    var m =
        Pattern.compile("(?im)^(?:" + labels + "): *((?:19|20)[0-9]{2}-[0-9]{2}-[0-9]{2}) *$")
            .matcher(value);
    if (m.find())
      try {
        java.time.LocalDate.parse(m.group(1));
        row.put(key, m.group(1));
      } catch (java.time.DateTimeException ignored) {
      }
  }

  static void period(String value, ObjectNode row, boolean ongoing) {
    var m = MONTH.matcher(value);
    var months = new ArrayList<String>();
    while (m.find() && months.size() < 2) {
      try {
        String date =
            m.group(1) != null
                ? String.format(Locale.ROOT, "%s-%02d", m.group(1), Integer.parseInt(m.group(2)))
                : YearMonth.parse(
                        m.group(3).substring(0, 3) + " " + m.group(4),
                        DateTimeFormatter.ofPattern("MMM uuuu", Locale.ENGLISH))
                    .toString();
        months.add(date);
      } catch (Exception ignored) {
      }
    }
    boolean current =
        ongoing && Pattern.compile("(?i)\\b(present|current|ongoing)\\b").matcher(value).find();
    if (!months.isEmpty()) row.put("start", months.getFirst());
    if (months.size() > 1 && !current && months.get(1).compareTo(months.getFirst()) >= 0)
      row.put("end", months.get(1));
    if (current) row.put("ongoing", true);
  }

  ArrayNode tech(String text) {
    var m = Pattern.compile("(?im)^(?:Tech|Stack|Skills|Technologies):\\s*(.+)$").matcher(text);
    return skills(m.find() ? m.group(1) : "");
  }

  ArrayNode skills(String text) {
    var out = Profiles.JSON.createArrayNode();
    var seen = new HashSet<String>();
    for (String token : text.split("[,;\\n•|]")) {
      String name = token.strip().replaceFirst("^[^:]{1,40}:\\s*", "");
      if (name.isEmpty() || name.length() > 100) continue;
      String known = catalog.resolve(name);
      if (!seen.add(ProfileCatalog.norm(known == null ? name : known))) continue;
      if (out.size() >= 200) break;
      out.addObject()
          .put("name", known == null ? name : known)
          .put("custom", known == null)
          .put("group", known == null ? "other" : skillGroups.getOrDefault(known, "other"));
    }
    return out;
  }
}
