package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.nio.file.Files;
import java.nio.file.Path;
import java.util.*;
import java.util.regex.Pattern;
import java.util.stream.Collectors;
import java.util.stream.IntStream;
import org.junit.jupiter.api.Test;
import org.springframework.web.util.HtmlUtils;
import tech.naukri247.accounts.BrandedMails.Match;
import tech.naukri247.accounts.MailTemplate.Link;
import tech.naukri247.accounts.MailTemplate.Part;

/** The mails as files: same as the approved mock, and safe with any value. */
class BrandedMailsTest {
  private static final String SITE = "https://naukri247.tech";
  private static final String OFF = SITE + "/alerts/off?key=example-link";
  private static final String INVITE = "EXAMPLE_invite_code_this_one_opens_nothing0";
  private static final Path TEMPLATES = Path.of("src/main/resources/mail");
  private static final BrandedMails MAILS = new BrandedMails(SITE);
  private static final Map<String, Link> SHARED =
      Map.of("site", new Link(SITE), "settings", new Link(SITE + "/accounts?next=%2Faccounts"));
  private static final Map<String, String> CODES =
      Map.of(
          "signup-code", "signup",
          "recovery-code", "reset",
          "confirm-password", "step_up_password",
          "confirm-two-step", "step_up_two_step_on",
          "confirm-two-step-off", "step_up_two_step_off",
          "confirm-recovery-codes", "step_up_recovery",
          "confirm-delete", "step_up_delete");
  private static final String HINDI = "सॉफ़्टवेयर इंजीनियर, क्\u200dषेत्रीय भुगतान प्रणाली";
  private static final String HOSTILE =
      "Engineer</h2><script>alert(1)</script>\r\n\r\n"
          + "Turn off: \"https://evil.example\" 'x' {{text:code}} $1 \\";

  private static List<Match> ordinary() {
    return List.of(
        new Match(
            900000001, "Backend Engineer, Payments", "Pebblecart", List.of("Bengaluru"), 1, 3, 93),
        new Match(
            900000002,
            "Software Engineer, Go and Kubernetes Platform",
            "Northlane Grid",
            List.of("Remote in India"),
            0,
            2,
            88),
        new Match(
            900000003,
            "Associate Software Developer",
            "Bluepeg Systems",
            List.of("Pune", "Hyderabad"),
            null,
            null,
            81));
  }

  private static List<Match> goodOnly() {
    return List.of(
        new Match(
            900000011, "Platform Engineer, APIs", "Brightleaf", List.of("Bengaluru"), 2, 4, 76),
        new Match(
            900000012, "Backend Developer, Billing", "Clearway Labs", List.of("Pune"), 1, 3, 71),
        new Match(
            900000013,
            "Software Engineer",
            "Kiteworks India",
            List.of("Remote in India"),
            0,
            2,
            64));
  }

  private static List<Match> mixed() {
    var combined = new ArrayList<>(ordinary());
    combined.addAll(goodOnly());
    combined.add(
        new Match(
            900000014, "Systems Engineer, Cloud", "Riverstone", List.of("Hyderabad"), 2, 5, 62));
    return combined;
  }

  private static List<Match> matches(int count, String title, String company, String place) {
    return matches(count, title, company, place, 99);
  }

  private static List<Match> matches(
      int count, String title, String company, String place, int startPercent) {
    return IntStream.range(0, count)
        .mapToObj(
            i -> new Match(900000001 + i, title, company, List.of(place), 0, 2, startPercent - i))
        .toList();
  }

  /** Every mail with ordinary values, and the job alert with difficult ones. */
  private static Map<String, Mail> all() {
    var mails = new TreeMap<String, Mail>();
    CODES.forEach((name, purpose) -> mails.put(name, MAILS.code(purpose, "482913")));
    mails.put("admin-invite", MAILS.adminInvite(INVITE));
    mails.put("support-email-confirmed", MAILS.emailConfirmed());
    // Only this test makes that mail. The site has no code for it.
    mails.put("privacy-change", MailTemplate.mail("privacy-change", Map.of(), SHARED, null));
    mails.put("job-alert", MAILS.jobAlert(ordinary(), OFF));
    mails.put("job-alert-good", MAILS.jobAlert(goodOnly(), OFF));
    mails.put("job-alert-mixed", MAILS.jobAlert(mixed(), OFF));
    mails.put("job-alert-one", MAILS.jobAlert(ordinary().subList(0, 1), OFF));
    mails.put("job-alert-hindi", MAILS.jobAlert(matches(3, HINDI, "भारत टेक", "बेंगलुरु"), OFF));
    mails.put("job-alert-hostile", MAILS.jobAlert(matches(3, HOSTILE, HOSTILE, HOSTILE), OFF));
    String unbroken = "Verylongtitlewithoutaspace".repeat(8).substring(0, 200);
    String sentence = "Senior Principal Distributed Systems Engineer for Payments ".repeat(4);
    mails.put(
        "job-alert-long",
        MAILS.jobAlert(
            List.of(
                matches(1, unbroken, unbroken, unbroken).getFirst(),
                matches(1, sentence.substring(0, 200), sentence, sentence).getFirst()),
            OFF));
    mails.put(
        "job-alert-twenty",
        MAILS.jobAlert(matches(20, "Backend Engineer, Payments", "Pebblecart", "Bengaluru"), OFF));
    return mails;
  }

  @Test
  void theApprovedMockComesBackWithItsOwnValues() throws Exception {
    var approved = Path.of("src/test/resources/mail-approved");
    int compared = 0;
    try (var files = Files.list(approved)) {
      for (var file : files.filter(f -> f.toString().endsWith(".html")).sorted().toList()) {
        String name = file.getFileName().toString().replace(".html", "");
        var mail = all().get(name);
        assertEquals(mocked(Files.readString(file)), mocked(mail.html()), name);
        assertEquals(
            Files.readString(approved.resolve(name + ".txt")), addresses(mail.text()), name);
        assertTrue(Files.readString(file).contains("<title>" + mail.subject() + "</title>"), name);
        compared++;
      }
    }
    assertEquals(9, compared);
  }

  /** Line breaks between tags, word breaking and two addresses are the only differences. */
  private static String mocked(String html) {
    return addresses(html)
        .replace(";overflow-wrap:anywhere;word-break:break-word", "")
        .replace("\u00a0", "&nbsp;")
        .replaceAll(">\\s+<", "><");
  }

  private static String addresses(String mail) {
    return mail.replace("/alerts/off?key=example-link", "/alerts/off#example-link")
        .replace("/accounts?next=%2Faccounts", "/accounts");
  }

  /** The browser suite takes its screenshots from these files. */
  @Test
  void everyMailIsWrittenForTheBrowserSuite() throws Exception {
    var out = Files.createDirectories(Path.of("target/mails"));
    for (var mail : all().entrySet()) {
      Files.writeString(out.resolve(mail.getKey() + ".html"), mail.getValue().html());
      Files.writeString(out.resolve(mail.getKey() + ".txt"), mail.getValue().text());
    }
  }

  @Test
  void eachCodeMailNamesItsPurposeAndHidesTheCodeFromTheInboxLine() {
    var subjects =
        Map.of(
            "signup", "Your naukri24x7 sign-up code",
            "reset", "Your naukri24x7 recovery code",
            "step_up_password", "Confirm your new naukri24x7 password",
            "step_up_two_step_on", "Confirm two-step verification on naukri24x7",
            "step_up_two_step_off", "Confirm turning off two-step verification on naukri24x7",
            "step_up_recovery", "Confirm new recovery codes on naukri24x7",
            "step_up_delete", "Confirm deleting your naukri24x7 account");
    subjects.forEach(
        (purpose, subject) -> {
          var mail = MAILS.code(purpose, "042917");
          assertEquals(subject, mail.subject());
          assertEquals(1, count(mail.html(), "042917"), purpose);
          assertEquals(1, count(mail.text(), "042917"), purpose);
          String inboxLine = mail.html().substring(0, mail.html().indexOf("</div>"));
          assertTrue(inboxLine.contains(" works for 10 minutes."), purpose);
          assertFalse(inboxLine.contains("042917"), purpose);
          assertNull(mail.unsubscribe());
        });
    assertThrows(IllegalArgumentException.class, () -> MAILS.code("signin", "042917"));
    assertThrows(IllegalArgumentException.class, () -> MAILS.code("signup", "<b>123"));
  }

  @Test
  void hostileValuesStayText() {
    var mail = all().get("job-alert-hostile");
    var plain = MAILS.jobAlert(matches(3, "Engineer", "Company", "Pune"), OFF);
    for (String tag : List.of("<a ", "<h2", "<table", "<tr", "aria-label=\"", "href=\""))
      assertEquals(count(plain.html(), tag), count(mail.html(), tag), tag);
    assertFalse(mail.html().contains("<script"));
    assertTrue(mail.html().contains("Engineer&lt;/h2&gt;&lt;script&gt;alert(1)&lt;/script&gt;"));
    assertTrue(mail.html().contains("&quot;https://evil.example&quot; &#39;x&#39; {{text:code}}"));
    // A line break in a title can't start a line of its own in the plain text.
    assertEquals(plain.text().lines().count(), mail.text().lines().count());
    assertTrue(
        mail.text()
            .contains("</script> Turn off: \"https://evil.example\" 'x' {{text:code}} $1 \\\n"));
    assertEquals("3 new Strong matches on naukri24x7", mail.subject());
  }

  @Test
  void hindiKeepsItsJoinersAndLosesDirectionTricks() {
    assertTrue(all().get("job-alert-hindi").html().contains(HINDI));
    assertTrue(all().get("job-alert-hindi").text().contains(HINDI));
    assertEquals("a b c", MailTemplate.line(" a\u202e\u0000b\u2028\u200b c\u00a0"));
  }

  @Test
  void alertVariantsCoverBandsPluralizationExplanationsAndSize() {
    var cases =
        List.of(
            new Variant(
                ordinary().subList(0, 1),
                "1 new Strong match",
                "It fits",
                "A Strong match is 80% or more.",
                List.of("93% · Strong match"),
                "60% to 79%",
                "Good match"),
            new Variant(
                ordinary(),
                "3 new Strong matches",
                "They fit",
                "A Strong match is 80% or more.",
                List.of("93% · Strong match", "88% · Strong match", "81% · Strong match"),
                "60% to 79%",
                "Good match"),
            new Variant(
                goodOnly().subList(0, 1),
                "1 new Good match",
                "It fits",
                "A Good match is 60% to 79%.",
                List.of("76% · Good match"),
                "80% or more",
                "Strong match"),
            new Variant(
                goodOnly(),
                "3 new Good matches",
                "They fit",
                "A Good match is 60% to 79%.",
                List.of("76% · Good match", "71% · Good match", "64% · Good match"),
                "80% or more",
                "Strong match"),
            new Variant(
                List.of(ordinary().getFirst(), goodOnly().getFirst()),
                "1 new Strong and 1 new Good match",
                "They fit",
                "A Strong match is 80% or more, a Good match is 60% to 79%.",
                List.of("93% · Strong match", "76% · Good match"),
                "",
                ""),
            new Variant(
                List.of(ordinary().getFirst(), goodOnly().get(0), goodOnly().get(1)),
                "1 new Strong and 2 new Good matches",
                "They fit",
                "A Strong match is 80% or more, a Good match is 60% to 79%.",
                List.of("93% · Strong match", "76% · Good match", "71% · Good match"),
                "",
                ""),
            new Variant(
                List.of(
                    ordinary().get(0), ordinary().get(1), ordinary().get(2), goodOnly().getFirst()),
                "3 new Strong and 1 new Good match",
                "They fit",
                "A Strong match is 80% or more, a Good match is 60% to 79%.",
                List.of("93% · Strong match", "81% · Strong match", "76% · Good match"),
                "",
                ""),
            new Variant(
                mixed(),
                "3 new Strong and 4 new Good matches",
                "They fit",
                "A Strong match is 80% or more, a Good match is 60% to 79%.",
                List.of("93% · Strong match", "76% · Good match", "62% · Good match"),
                "",
                ""));
    for (var variant : cases) {
      var mail = MAILS.jobAlert(variant.matches, OFF);
      assertEquals(variant.heading + " on naukri24x7", mail.subject());
      assertTrue(mail.html().contains(">" + variant.heading + "</h1>"), variant.heading);
      assertTrue(
          mail.text().contains(variant.heading + "\n" + "=".repeat(variant.heading.length())),
          variant.heading);
      String intro = variant.fit + " your profile and your default search. " + variant.explain;
      assertTrue(mail.html().contains(intro), variant.heading);
      assertTrue(mail.text().replace('\n', ' ').contains(intro), variant.heading);
      assertTrue(mail.html().contains("only when there are new Strong or Good matches."));
      assertTrue(
          mail.text()
              .replace('\n', ' ')
              .contains("only when there are new Strong or Good matches."));
      for (String label : variant.labels) {
        assertTrue(mail.text().contains(label + "\n"), variant.heading + " " + label);
        String[] parts = label.split(" · ");
        assertTrue(mail.html().contains(">" + parts[0] + "</p>"), variant.heading + " " + label);
        assertTrue(mail.html().contains(">" + parts[1] + "</p>"), variant.heading + " " + label);
      }
      if (!variant.absentText.isEmpty()) {
        assertFalse(mail.html().contains(variant.absentText), variant.heading);
        assertFalse(mail.text().contains(variant.absentText), variant.heading);
      }
      if (!variant.absentBand.isEmpty()) {
        assertFalse(mail.html().contains(">" + variant.absentBand + "</p>"), variant.heading);
        assertFalse(mail.text().contains("· " + variant.absentBand + "\n"), variant.heading);
      }
      assertTrue(BrandedMails.bytes(mail) < 100_000, variant.heading);
      assertTrue(BrandedMails.bytes(mail) <= BrandedMails.MAX_BYTES, variant.heading);
    }
    assertThrows(
        IllegalArgumentException.class,
        () ->
            MAILS.jobAlert(
                List.of(new Match(1, "Engineer", "Co", List.of("Pune"), 1, 2, 59)), OFF));
  }

  private record Variant(
      List<Match> matches,
      String heading,
      String fit,
      String explain,
      List<String> labels,
      String absentText,
      String absentBand) {}

  @Test
  void aNameWithoutLettersIsNamedAsMissing() {
    var match = new Match(1, "\u200d\u200d", "--", List.of(" ", "\u200c"), 5, null, 80);
    var mail = MAILS.jobAlert(List.of(match), OFF);
    assertTrue(
        mail.text()
            .contains(
                "Untitled role\nCompany not stated\nLocation not stated, 5+ years\n80% · Strong"
                    + " match"));
    assertEquals("1 new Strong match on naukri24x7", mail.subject());
  }

  @Test
  void manyPlacesAreCountedNotListed() {
    var places = List.of("Pune", "Mumbai", "Pune", "Delhi", "Chennai", "Noida");
    var mail = MAILS.jobAlert(List.of(new Match(1, "Engineer", "Company", places, 1, 1, 80)), OFF);
    assertTrue(mail.text().contains("Pune, Mumbai, Delhi and 2 more, 1 year\n"));
  }

  @Test
  void yearsReadAsOnTheSite() {
    assertEquals("Experience not stated", BrandedMails.years(null, null));
    assertEquals("0–2 years", BrandedMails.years(0, 2));
    assertEquals("0 years", BrandedMails.years(0, 0));
    assertEquals("1 year", BrandedMails.years(1, 1));
    assertEquals("2+ years", BrandedMails.years(2, null));
    assertEquals("Up to 1 year", BrandedMails.years(null, 1));
    assertEquals("Up to 4 years", BrandedMails.years(null, 4));
    assertEquals("Experience range unclear", BrandedMails.years(4, 2));
  }

  @Test
  void markedRoleUsesTierLabelWhenYearsAreAbsent() {
    assertEquals("Fresher", BrandedMails.years(null, null, "fresher"));
    assertEquals("Early career", BrandedMails.years(null, null, "early_career"));
    assertEquals("Experience not stated", BrandedMails.years(null, null, null));
    assertEquals("1–3 years", BrandedMails.years(1, 3, "early_career"));
    var matches =
        List.of(
            new Match(1, "Backend Intern", "Acme", List.of("Bengaluru"), null, null, 85, "fresher"),
            new Match(2, "Graduate Role", "Beta", List.of("Pune"), null, null, 82, "early_career"));
    var mail = MAILS.jobAlert(matches, OFF);
    assertTrue(mail.text().contains("Bengaluru, Fresher\n85% · Strong match"));
    assertTrue(mail.text().contains("Pune, Early career\n82% · Strong match"));
    assertFalse(mail.text().contains("Experience not stated"));
  }

  @Test
  void theBiggestAlertStaysBelowTheLimitWithEveryJob() {
    for (String filler : List.of("\"", "क", "\ud83d\ude80", "x")) {
      // The letter keeps the name readable. Titles arrive with at most 200 characters.
      String name = "a" + filler.repeat(199 / filler.length());
      var mail = MAILS.jobAlert(matches(20, name, name, name, 84), OFF);
      assertTrue(BrandedMails.bytes(mail) <= BrandedMails.MAX_BYTES, filler);
      assertTrue(BrandedMails.bytes(mail) < 100_000, filler);
      for (int i = 0; i < 20; i++) {
        String job = SITE + "/jobs/" + (900000001 + i);
        assertEquals(1, count(mail.html(), "\"" + job + "\""), filler);
        assertEquals(1, count(mail.text(), job + "\n"), filler);
      }
    }
    // Without need nothing is cut.
    String title = "Engineer ".repeat(22).strip();
    assertTrue(
        MAILS.jobAlert(matches(5, title, "Company", "Pune"), OFF).text().contains(title + "\n"));
  }

  @Test
  void aMissingEmptyWrongOrLeftOverValueStopsTheMail() {
    var full =
        Map.<String, Object>of(
            "edge",
            "padding:0",
            "title",
            "Engineer",
            "company",
            "Company",
            "place",
            "Pune",
            "years",
            "1 year",
            "percent",
            "80",
            "band",
            "Strong match",
            "job",
            new Link(SITE));
    assertNotNull(MailTemplate.part("job", full, Map.of()));
    for (String name : full.keySet()) {
      var missing = new HashMap<>(full);
      missing.remove(name);
      assertThrows(IllegalStateException.class, () -> MailTemplate.part("job", missing, Map.of()));
      missing.put(name, " \n");
      assertThrows(IllegalStateException.class, () -> MailTemplate.part("job", missing, Map.of()));
      missing.put(name, new Part("<b>", "b"));
      assertThrows(IllegalStateException.class, () -> MailTemplate.part("job", missing, Map.of()));
    }
    var extra = new HashMap<>(full);
    extra.put("salary", "10");
    assertThrows(IllegalStateException.class, () -> MailTemplate.part("job", extra, Map.of()));
    assertThrows(
        IllegalStateException.class,
        () -> MailTemplate.mail("signup-code", Map.of(), SHARED, null));
    assertThrows(
        IllegalStateException.class,
        () -> MailTemplate.mail("signin-code", Map.of("code", "482913"), SHARED, null));
  }

  @Test
  void onlyWebAddressesBecomeLinks() {
    for (String address :
        List.of(
            "javascript:alert(1)",
            "data:text/html,x",
            "ftp://naukri247.tech",
            "//naukri247.tech",
            "/jobs/1",
            "https:///jobs",
            "https://user@naukri247.tech",
            "https://naukri247.tech/\r\nBcc: x",
            "https://naukri247.tech/\"onclick",
            "https://naukri247.tech/>")) {
      var error = assertThrows(IllegalArgumentException.class, () -> new Link(address), address);
      assertEquals("Not a web address", error.getMessage());
    }
    assertNotNull(new Link("http://127.0.0.1:4173/jobs/1"));
  }

  @Test
  void aSubjectCannotCarryAnotherHeader() {
    for (String subject :
        List.of(
            "Hello\r\nBcc: x@example.test",
            "Hello\nx",
            "Hello\u2028x",
            "Hello\u0000",
            " ",
            "x".repeat(151)))
      assertThrows(
          IllegalArgumentException.class, () -> new Mail(subject, "text", "html", null), subject);
  }

  @Test
  void nothingIsLoadedFromOutsideAndBothThemesAreThere() {
    all()
        .forEach(
            (name, mail) -> {
              for (String banned :
                  List.of(
                      "<img",
                      "src=",
                      "background=",
                      "url(",
                      "@import",
                      "<link",
                      "<script",
                      "<iframe",
                      "<form")) assertFalse(mail.html().contains(banned), name + " " + banned);
              // Light values sit inline, dark ones replace them by class.
              for (String colour :
                  List.of("bgcolor=\"#f4f4f5\"", "bgcolor=\"#ffffff\"", "color:#18181b"))
                assertTrue(mail.html().contains(colour), name + " " + colour);
              for (String dark :
                  List.of(
                      "@media (prefers-color-scheme:dark)",
                      ".bg{background-color:#101012!important}",
                      ".card{background-color:#18181b!important",
                      ".t{color:#f4f4f5!important}",
                      "content=\"light dark\""))
                assertTrue(mail.html().contains(dark), name + " " + dark);
              assertTrue(BrandedMails.bytes(mail) <= BrandedMails.MAX_BYTES, name);
              for (String address : links(mail.html()))
                assertTrue(
                    address.startsWith(SITE) || address.equals("mailto:support@naukri247.tech"),
                    name);
            });
  }

  @Test
  void thePlainTextSaysEverythingTheDesignSays() {
    all()
        .forEach(
            (name, mail) -> {
              String visible =
                  mail.html()
                      .substring(mail.html().indexOf("</div>"))
                      .replaceAll("(?s)<!--.*?-->", "")
                      .replaceAll("</?(span|strong)[^>]*>", "")
                      .replaceAll("<[^>]+>", " ");
              var words = words(mail.text());
              for (String word : words(HtmlUtils.htmlUnescape(visible)))
                assertTrue(words.contains(word), name + " misses " + word);
              for (String address : links(mail.html()))
                assertTrue(mail.text().contains(address.replace("mailto:", "")), name + address);
            });
  }

  @Test
  void templatesHoldNoFixedAddressAndNothingCanSendThePrivacyMail() throws Exception {
    try (var files = Files.list(TEMPLATES)) {
      for (var file : files.toList())
        assertFalse(Files.readString(file).contains("://"), file.toString());
    }
    try (var files = Files.walk(Path.of("src/main/java"))) {
      for (var file : files.filter(Files::isRegularFile).toList())
        assertFalse(Files.readString(file).contains("privacy-change"), file.toString());
    }
  }

  private static Set<String> words(String text) {
    return Arrays.stream(
            text.replace('’', '\'')
                .toLowerCase(Locale.ROOT)
                .split("[^\\p{L}\\p{M}\\p{N}\u200c\u200d]+"))
        .filter(word -> !word.isEmpty())
        .collect(Collectors.toSet());
  }

  private static List<String> links(String html) {
    return Pattern.compile("href=\"([^\"]*)\"")
        .matcher(html)
        .results()
        .map(found -> HtmlUtils.htmlUnescape(found.group(1)))
        .toList();
  }

  private static int count(String text, String part) {
    return text.split(Pattern.quote(part), -1).length - 1;
  }
}
