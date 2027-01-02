package tech.naukri247.accounts;

import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;
import java.util.Map;
import tech.naukri247.accounts.MailTemplate.Link;
import tech.naukri247.accounts.MailTemplate.Part;

/** The mails approved in D-208. Each method returns a finished mail and sends nothing. */
final class BrandedMails {
  /** Gmail cuts a mail off at 102 KB. This counts the HTML and the plain text together. */
  static final int MAX_BYTES = 95_000;

  // The longest title, company and place shown. The next step is only used if the mail is too big.
  private static final int[] LENGTHS = {200, 100, 50, 25};
  private static final int PLACES = 3;
  private static final Map<String, String> CODES =
      Map.of(
          "signup",
          "signup-code",
          "reset",
          "recovery-code",
          "step_up_password",
          "confirm-password",
          "step_up_two_step_on",
          "confirm-two-step",
          "step_up_two_step_off",
          "confirm-two-step-off",
          "step_up_recovery",
          "confirm-recovery-codes",
          "step_up_delete",
          "confirm-delete");

  private final String origin;
  private final Map<String, Link> shared;

  BrandedMails(String origin) {
    this.origin = origin;
    shared =
        Map.of(
            "site", new Link(origin), "settings", new Link(origin + "/accounts?next=%2Faccounts"));
  }

  /** Null while the switch is off. The callers then send the texts from before branding. */
  static BrandedMails of(Settings settings) {
    return settings.brandedMails ? new BrandedMails(settings.origin) : null;
  }

  /** A public job as the site shows it, with the percent this person gets. */
  record Match(
      long id,
      String title,
      String company,
      List<String> places,
      Integer yearsMin,
      Integer yearsMax,
      int percent,
      String fresherTier) {
    Match(
        long id,
        String title,
        String company,
        List<String> places,
        Integer yearsMin,
        Integer yearsMax,
        int percent) {
      this(id, title, company, places, yearsMin, yearsMax, percent, null);
    }
  }

  /** The purpose is the one stored with the code. An unknown one is an error, never a guess. */
  Mail code(String purpose, String code) {
    String name = CODES.get(purpose);
    if (name == null) throw new IllegalArgumentException("No mail for this purpose");
    if (!code.matches("[0-9]{6}")) throw new IllegalArgumentException("Not a code");
    return mail(name, Map.of("code", code));
  }

  Mail adminInvite(String token) {
    return mail(
        "admin-invite",
        Map.of("token", token, "invite", new Link(origin + "/admin/invite#" + token)));
  }

  Mail emailConfirmed() {
    return mail("support-email-confirmed", Map.of());
  }

  /** Every match stays in the mail. Only long names get cut, and only if the mail is too big. */
  Mail jobAlert(List<Match> matches, String off) {
    if (matches.isEmpty()) throw new IllegalArgumentException("No matches");
    for (int length : LENGTHS) {
      var mail = jobAlert(matches, new Link(off), length);
      if (bytes(mail) <= MAX_BYTES) return mail;
    }
    throw new IllegalStateException("Job alert is too big");
  }

  private Mail jobAlert(List<Match> matches, Link off, int length) {
    var jobs = new ArrayList<Part>();
    int strong = 0;
    int good = 0;
    for (var match : matches) {
      String band = Matching.band(match.percent);
      if ("Strong match".equals(band)) strong++;
      else if ("Good match".equals(band)) good++;
      else throw new IllegalArgumentException("Unexpected match band");
      jobs.add(
          MailTemplate.part(
              "job",
              Map.of(
                  "edge",
                  "padding:22px 0;" + (jobs.isEmpty() ? "" : "border-top:1px solid #d4d4d8;"),
                  "title",
                  shown(match.title, length, "Untitled role"),
                  "company",
                  shown(match.company, length, "Company not stated"),
                  "place",
                  place(match.places, length),
                  "years",
                  years(Jobs.year(match.yearsMin), Jobs.year(match.yearsMax), match.fresherTier),
                  "percent",
                  Integer.toString(match.percent),
                  "band",
                  band,
                  "job",
                  new Link(origin + "/jobs/" + match.id)),
              Map.of()));
    }
    String count = heading(strong, good);
    String explain = explain(strong, good);
    return MailTemplate.mail(
        "job-alert",
        Map.of(
            "matches",
            count,
            "fit",
            matches.size() == 1 ? "It fits" : "They fit",
            "explain",
            explain,
            "underline",
            "=".repeat(count.length()),
            "jobs",
            Part.join(jobs),
            "off",
            off),
        shared,
        off);
  }

  private static String heading(int strong, int good) {
    String goodLabel = good == 1 ? " new Good match" : " new Good matches";
    if (strong > 0 && good > 0) return strong + " new Strong and " + good + goodLabel;
    if (strong > 0) return strong + (strong == 1 ? " new Strong match" : " new Strong matches");
    return good + goodLabel;
  }

  private static String explain(int strong, int good) {
    if (strong > 0 && good > 0) return "A Strong match is 80% or more, a Good match is 60% to 79%.";
    if (strong > 0) return "A Strong match is 80% or more.";
    return "A Good match is 60% to 79%.";
  }

  private Mail mail(String name, Map<String, ?> values) {
    return MailTemplate.mail(name, values, shared, null);
  }

  static int bytes(Mail mail) {
    return (mail.subject() + mail.html() + mail.text()).getBytes(StandardCharsets.UTF_8).length;
  }

  private static String place(List<String> places, int length) {
    var known =
        places.stream().map(MailTemplate::line).filter(BrandedMails::readable).distinct().toList();
    int more = known.size() - PLACES;
    String shown = String.join(", ", known.subList(0, Math.min(PLACES, known.size())));
    return shown(shown, length, "Location not stated") + (more > 0 ? " and " + more + " more" : "");
  }

  /** The same words as {@code experienceInterval} on the site. */
  static String years(Integer min, Integer max) {
    return years(min, max, null);
  }

  static String years(Integer min, Integer max, String fresherTier) {
    if (min == null && max == null) {
      if ("fresher".equals(fresherTier)) return "Fresher";
      if ("early_career".equals(fresherTier)) return "Early career";
      return "Experience not stated";
    }
    if (min == null) return max == 1 ? "Up to 1 year" : "Up to " + max + " years";
    if (max == null) return min + "+ years";
    if (min > max) return "Experience range unclear";
    if (min.equals(max)) return min == 1 ? "1 year" : min + " years";
    return min + "–" + max + " years";
  }

  private static String shown(String value, int length, String fallback) {
    String line = value == null ? "" : MailTemplate.line(value);
    if (!readable(line)) return fallback;
    if (line.codePointCount(0, line.length()) <= length) return line;
    return line.substring(0, line.offsetByCodePoints(0, length - 1)).strip() + "…";
  }

  /** A name made only of marks or joiners would look like a hole in the mail. */
  private static boolean readable(String line) {
    return line.codePoints().anyMatch(Character::isLetterOrDigit);
  }
}
