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
          Map.entry("about", "summary"),
          Map.entry("about me", "summary"),
          Map.entry("professional summary", "summary"),
          Map.entry("education", "education"),
          Map.entry("academic background", "education"),
          Map.entry("experience", "experience"),
          Map.entry("work experience", "experience"),
          Map.entry("employment", "experience"),
          Map.entry("professional experience", "experience"),
          Map.entry("contract work", "experience"),
          Map.entry("contract and freelance work", "experience"),
          Map.entry("freelance", "experience"),
          Map.entry("work history", "experience"),
          Map.entry("internships", "experience"),
          Map.entry("projects", "projects"),
          Map.entry("personal projects", "projects"),
          Map.entry("academic projects", "projects"),
          Map.entry("key projects", "projects"),
          Map.entry("skills", "skills"),
          Map.entry("technical skills", "skills"),
          Map.entry("technologies", "skills"),
          Map.entry("achievements", "achievements"),
          Map.entry("awards", "achievements"),
          Map.entry("awards and achievements", "achievements"),
          Map.entry("achievements and awards", "achievements"),
          Map.entry("honors", "achievements"),
          Map.entry("honours", "achievements"),
          Map.entry("accomplishments", "achievements"),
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
  static final Pattern URL =
      Pattern.compile(
          "(?<![\\w:/])(?:https?://|(?:www\\.|github\\.com/|gitlab\\.com/|linkedin\\.com/|leetcode\\.com/|codeforces\\.com/))[^\\s<>|]+",
          Pattern.CASE_INSENSITIVE);
  static final Pattern BULLET = Pattern.compile("^[-•*▪]\\s+.*");
  static final Pattern YEAR_RANGE =
      Pattern.compile(
          "(?i)\\b(?:19|20)\\d{2}\\s*[-–—]\\s*(?:(?:19|20)\\d{2}|present|current|ongoing)\\b");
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
      String key = heading(clean);
      if (HEADINGS.containsKey(key)) {
        section = HEADINGS.get(key);
        headings++;
        blocks.computeIfAbsent(section, _ -> new StringBuilder());
      } else {
        // Unknown heading-like boundaries stop the previous section, rather than contaminating it.
        // In skills, uppercase category labels are data, never section guesses.
        if (headings > 0 && !section.equals("skills") && unknownHeading(clean))
          section = "unmapped";
        blocks.computeIfAbsent(section, _ -> new StringBuilder()).append(clean).append('\n');
      }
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
    else {
      var number =
          Pattern.compile("(?<![\\w])\\+\\d{1,3}[- ()]*\\d(?:[- ()]*\\d){7,12}(?!\\d)")
              .matcher(contact);
      if (number.find()) basics.put("phone", cut(number.group().strip(), 40));
    }
    var mailto = Pattern.compile("(?i)mailto:([^?<>\\s]+)").matcher(contact);
    if (mailto.find() && EMAIL.matcher(mailto.group(1)).matches())
      basics.put("contactEmail", mailto.group(1));
    var tel = Pattern.compile("(?i)tel:(\\+?[0-9() -]{7,40})").matcher(contact);
    if (tel.find()) basics.put("phone", tel.group(1).strip());
    labeled(contact, basics, "city", "City");
    labeled(contact, basics, "headline", "Headline");
    basics.set("links", links(contact));
    String unmapped = block(blocks, "unmapped").strip();
    if (headings == 0 && lines.size() > 1)
      unmapped = String.join("\n", lines.subList(1, lines.size()));
    p.put(
        "summary",
        cut(
                block(blocks, "summary").strip()
                    + (unmapped.isBlank() ? "" : "\nCheck this — unclassified text:\n" + unmapped),
                5000)
            .strip());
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
      var entries = entries(body, key);
      for (var entry : entries) {
        String value = entry.toString().strip();
        if (value.isBlank() || out.size() >= (key.equals("education") ? 30 : 40)) continue;
        var row = out.addObject();
        String first = value.lines().findFirst().orElse("").replaceFirst("^[-•*▪]\\s+", "");
        var parts = first.split("\\s*\\|\\s*|\\s+[—–]\\s+|\\s+-\\s+", 4);
        switch (key) {
          case "education" -> {
            row.put("institute", cut(parts[0], 160));
            if (parts.length > 1) row.put("degree", cut(parts[1], 160));
            if (parts.length > 2 && !dateLine(parts[2])) row.put("branch", cut(parts[2], 160));
            if (parts.length > 1) {
              var degree = Pattern.compile("^(.+?)\\s*\\(([^)]+)\\)$").matcher(parts[1]);
              if (degree.matches()) {
                row.put("degree", cut(degree.group(1).strip(), 160));
                row.put("branch", cut(degree.group(2).strip(), 160));
              }
            }
            var grade =
                Pattern.compile("(?i)(?:Grade|CGPA|GPA|Percentage):\\s*([^|\\n]+)").matcher(value);
            if (grade.find()) row.put("grade", cut(grade.group(1).strip(), 160));
            if (Pattern.compile("(?i)\\b(expected|present|current|ongoing)\\b")
                .matcher(value)
                .find()) row.put("expectedGraduation", true);
            period(value, row, false);
            var courses = Pattern.compile("(?im)^Coursework:\\s*(.+)$").matcher(value);
            if (courses.find()) {
              var c = row.putArray("coursework");
              for (String item : courses.group(1).split("[,;]"))
                if (c.size() < 30) c.add(cut(item.strip(), 160));
            }
            var coursesOut =
                row.has("coursework")
                    ? (ArrayNode) row.get("coursework")
                    : row.putArray("coursework");
            if (YEAR_RANGE.matcher(first).find() && !MONTH.matcher(first).find())
              coursesOut.add(cut("Check this: " + first, 160));
            for (String line : value.lines().skip(1).toList()) {
              if ((YEAR_RANGE.matcher(line).find() && !MONTH.matcher(line).find())
                  || (!metadata(line) && !line.isBlank()))
                if (coursesOut.size() < 30) coursesOut.add(cut("Check this: " + line, 160));
            }
          }
          case "experience" -> {
            row.put("company", cut(parts[0], 160));
            if (parts.length > 1) row.put("role", cut(parts[1], 160));
            // Only the header states the current type; "previously Intern" in history is not it.
            String header =
                String.join(" | ", Arrays.copyOfRange(parts, 1, parts.length))
                    .replaceAll("(?i)\\([^)]*previously[^)]*\\)", "");
            var type =
                Pattern.compile("(?i)\\b(contract|freelance|internship|intern|full[- ]time)\\b")
                    .matcher(header);
            String kind = "";
            if (type.find())
              kind =
                  switch (type.group().toLowerCase(Locale.ROOT)) {
                    case "intern", "internship" -> "internship";
                    case "full-time", "full time" -> "full_time";
                    default -> type.group().toLowerCase(Locale.ROOT);
                  };
            row.put("type", kind);
            period(value, row, true);
            labeled(value, row, "location", "Location");
            var wm = Pattern.compile("(?im)^Work mode: *(remote|hybrid|onsite) *$").matcher(value);
            if (wm.find()) row.put("workMode", wm.group(1).toLowerCase(Locale.ROOT));
            row.set("skills", tech(value));
            var notes = details(value);
            if (first.toLowerCase(Locale.ROOT).contains("previously") && notes.size() < 30)
              notes.add(cut("Check this: " + first, 1000));
            row.set("bullets", notes);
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
                          .filter(s -> !metadata(s) && !BULLET.matcher(s).matches())
                          .findFirst()
                          .orElse(""),
                      1000));
            labeled(value, row, "role", "Role");
            row.set("skills", tech(value));
            row.set("links", links(value));
            row.set("bullets", details(value));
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
            var urls = links(value);
            if (!urls.isEmpty()) row.put("link", urls.get(0).get("url").asText());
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
              ? ((key.equals("skills") || key.equals("summary")) && unmapped.isBlank()
                  ? "Found"
                  : "Check this")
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

  static String heading(String line) {
    return line.toLowerCase(Locale.ROOT)
        .replace("&", " and ")
        .replaceAll("[\\p{Punct}：—–•]", " ")
        .replaceAll("\\s+", " ")
        .strip();
  }

  static boolean unknownHeading(String line) {
    if (Set.of(
            "volunteering",
            "volunteer experience",
            "references",
            "interests",
            "hobbies",
            "leadership",
            "positions of responsibility",
            "extracurricular activities")
        .contains(heading(line))) return true;
    return line.length() >= 4
        && line.length() <= 60
        && line.matches("[\\p{L} &/]+:?")
        && line.equals(line.toUpperCase(Locale.ROOT));
  }

  static boolean dateLine(String line) {
    String start = line.replaceFirst("(?i)^(?:Expected|Dates?|Duration):?\\s*", "");
    return MONTH.matcher(start).lookingAt() || YEAR_RANGE.matcher(start).lookingAt();
  }

  static boolean metadata(String line) {
    return dateLine(line)
        || URL.matcher(line).find()
        || line.matches(
            "(?i)^(?:Tech|Stack|Skills|Technologies|Coursework|Grade|CGPA|GPA|Percentage|Location|Work"
                + " mode|Role|Team size|Date|Issuer|Authors|Credential"
                + " ID|Issued|Published|Expires|Expiry):.*");
  }

  static List<StringBuilder> entries(String body, String section) {
    var out = new ArrayList<StringBuilder>();
    var lines = body.lines().toList();
    boolean blank = false;
    for (int i = 0; i < lines.size(); i++) {
      String line = lines.get(i);
      if (line.isBlank()) {
        blank = true;
        continue;
      }
      boolean bullet = BULLET.matcher(line).matches();
      boolean itemList =
          section.equals("achievements")
              || section.equals("certifications")
              || section.equals("publications");
      boolean header =
          !bullet
              && !metadata(line)
              && (line.contains("|")
                  || line.matches(".*\\s[—–]\\s.*")
                  || i + 1 < lines.size() && dateLine(lines.get(i + 1))
                  || blank);
      if (out.isEmpty() || (!out.getLast().isEmpty() && (itemList && bullet || header)))
        out.add(new StringBuilder());
      out.getLast().append(line).append('\n');
      blank = false;
    }
    return out;
  }

  static ArrayNode links(String value) {
    var out = Profiles.JSON.createArrayNode();
    var seen = new HashSet<String>();
    for (String line : value.split("\\R")) {
      var m = URL.matcher(line);
      while (m.find() && out.size() < 10) {
        String url = m.group().replaceAll("[.,;)]$", "");
        if (!url.matches("(?i)^https?://.*")) url = "https://" + url;
        try {
          var u = java.net.URI.create(url);
          if (u.getHost() == null
              || u.getUserInfo() != null
              || url.contains("\\")
              || url.matches("(?s).*\\s.*")
              || url.length() > 2048
              || !seen.add(url)) continue;
          String host = u.getHost().toLowerCase(Locale.ROOT).replaceFirst("^www\\.", "");
          String visible = line.substring(0, m.start()).replaceAll("[<>:|]", " ").strip();
          String label =
              switch (host) {
                case "linkedin.com" -> "LinkedIn";
                case "github.com" -> "GitHub";
                case "gitlab.com" -> "GitLab";
                case "leetcode.com" -> "LeetCode";
                case "codeforces.com" -> "Codeforces";
                case "kaggle.com" -> "Kaggle";
                case "codingninjas.com" -> "Code360";
                case "naukri.com" ->
                    u.getPath().equals("/code360") || u.getPath().startsWith("/code360/")
                        ? "Code360"
                        : cut(visible.isBlank() ? host : visible, 80);
                case "hackerrank.com" -> "HackerRank";
                default -> "Portfolio";
              };
          if (label.equals("Portfolio")
              && !visible.isBlank()
              && u.getPath() != null
              && !u.getPath().isBlank()
              && !u.getPath().equals("/")
              && !visible.equalsIgnoreCase("portfolio")
              && !visible.equalsIgnoreCase("website")) label = cut(visible, 80);
          out.addObject().put("label", label).put("url", url);
        } catch (IllegalArgumentException ignored) {
        }
      }
    }
    return out;
  }

  static ArrayNode details(String value) {
    var out = Profiles.JSON.createArrayNode();
    for (String line : value.lines().skip(1).toList()) {
      if (line.isBlank()) continue;
      if (metadata(line)
          && !BULLET.matcher(line).matches()
          && !(YEAR_RANGE.matcher(line).find() && !MONTH.matcher(line).find())) continue;
      if (out.size() < 30) out.add(cut(line.replaceFirst("^[-•*▪]\\s+", ""), 1000));
    }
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
    String dated =
        String.join("\n", value.lines().filter(s -> !BULLET.matcher(s).matches()).toList());
    var m = MONTH.matcher(dated);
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
        ongoing && Pattern.compile("(?i)\\b(present|current|ongoing)\\b").matcher(dated).find();
    if (!months.isEmpty()) row.put("start", months.getFirst());
    if (months.size() > 1 && !current && months.get(1).compareTo(months.getFirst()) >= 0)
      row.put("end", months.get(1));
    if (current) row.put("ongoing", true);
  }

  ArrayNode tech(String text) {
    var m =
        Pattern.compile("(?im)(?:^|\\|)\\s*(?:Tech|Stack|Skills|Technologies):\\s*([^|\\n]+)")
            .matcher(text);
    return skills(m.find() ? m.group(1) : "");
  }

  // A slash may belong to the name itself (PL/SQL, CI/CD). Keep custom
  // entries intact unless the pieces are recognized list items.
  private List<String> skillItems(String text) {
    var items = new ArrayList<String>();
    for (String token : text.split("[,;\\n•|\\t]")) {
      if (token.contains("/") && catalog.resolve(token) == null) {
        var parts = token.split("/", -1);
        var names = new ArrayList<String>();
        for (int i = 0; i < parts.length; i++) {
          String name = parts[i].strip();
          if (i + 1 < parts.length) {
            String pair = name + "/" + parts[i + 1].strip();
            if (catalog.resolve(pair) != null) {
              name = pair;
              i++;
            }
          }
          if (catalog.resolve(name) == null) {
            names.clear();
            break;
          }
          names.add(name);
        }
        if (!names.isEmpty()) {
          items.addAll(names);
          continue;
        }
      }
      items.add(token);
    }
    return items;
  }

  ArrayNode skills(String text) {
    var out = Profiles.JSON.createArrayNode();
    var seen = new HashSet<String>();
    // Remove category cells before tokenizing values (PDF spacing and DOCX tab cells).
    text =
        text.replaceAll("(?m)^[^:\\n\\t]{1,40}:\\s*", "")
            .replaceAll("(?m)^[^\\n\\t]{1,40}\\t+", "")
            .replaceAll("(?m)^[^\\n]{1,40} {2,}", "");
    // Expand a catalog service group while preserving free-form parenthetical notes.
    text =
        Pattern.compile("([^,;()\\n]{1,100})\\(([^()\\n]+)\\)")
            .matcher(text)
            .replaceAll(
                m -> {
                  String group = m.group(1);
                  var parts = m.group(2).split(",");
                  if (catalog.resolve(group) != null
                      && parts.length > 1
                      && Arrays.stream(parts).allMatch(part -> catalog.resolve(part) != null))
                    return Matcher.quoteReplacement(group + "," + m.group(2));
                  return Matcher.quoteReplacement(m.group());
                });
    for (String token : skillItems(text)) {
      String name = token.strip();
      if (name.matches(
          "(?i)^(?:LLM\\s*(?:&|and)\\s*ML|languages|frameworks|databases|tools|cloud|technical"
              + " skills):?$")) continue;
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
