package tech.naukri247.accounts;

import java.io.IOException;
import java.net.URI;
import java.nio.charset.StandardCharsets;
import java.util.HashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.concurrent.ConcurrentHashMap;
import java.util.regex.Matcher;
import java.util.regex.Pattern;
import java.util.stream.Collectors;
import org.springframework.web.util.HtmlUtils;

/**
 * Mails as files in {@code resources/mail}, each as HTML and as plain text. A placeholder names its
 * kind: {@code text} is escaped, {@code link} is a checked web address and {@code part} is the
 * output of another template. A value that is missing, empty, left over or of another kind stops the
 * mail.
 */
final class MailTemplate {
  private static final Pattern PLACE = Pattern.compile("\\{\\{(text|link|part):([a-z]+)}}");
  // Line breaks, control and direction characters. The two joiners stay, Hindi needs them.
  private static final Pattern GAP = Pattern.compile("[\\p{C}\\p{Z}&&[^\\u200C\\u200D]]+");
  private static final Map<String, String> FILES = new ConcurrentHashMap<>();

  /** Finished output of another template. The only value that is not escaped. */
  record Part(String html, String text) {
    static Part join(List<Part> parts) {
      return new Part(
          parts.stream().map(Part::html).collect(Collectors.joining("\n")),
          parts.stream().map(Part::text).collect(Collectors.joining("\n\n")));
    }
  }

  /** A web address. The message of a refused one never repeats it, it can hold a key. */
  record Link(String address) {
    Link {
      URI uri;
      try {
        uri = URI.create(address);
      } catch (IllegalArgumentException e) {
        throw new IllegalArgumentException("Not a web address");
      }
      if (!("https".equals(uri.getScheme()) || "http".equals(uri.getScheme()))
          || uri.getHost() == null
          || uri.getUserInfo() != null) throw new IllegalArgumentException("Not a web address");
    }
  }

  private final Map<String, ?> values;
  private final Map<String, Link> shared;
  private final Set<String> used = new HashSet<>();

  private MailTemplate(Map<String, ?> values, Map<String, Link> shared) {
    this.values = values;
    this.shared = shared;
  }

  /** A piece of a mail, from {@code name.html} and {@code name.txt}. */
  static Part part(String name, Map<String, ?> values, Map<String, Link> shared) {
    var template = new MailTemplate(values, shared);
    var part =
        new Part(
            template.fill(file(name + ".html"), true), template.fill(file(name + ".txt"), false));
    template.finish();
    return part;
  }

  /**
   * A whole mail inside the shared frame. The HTML file starts with its Subject and Preview lines.
   * Both files end with the lines below the card. Shared links may stay unused, values may not.
   */
  static Mail mail(String name, Map<String, ?> values, Map<String, Link> shared, Link unsubscribe) {
    var html = split(file(name + ".html"), "\n<!-- footer -->\n");
    var text = split(file(name + ".txt"), "\n--\n");
    var page = split(html[0], "\n\n");
    var head = split(page[0], "\nPreview: ");
    if (!head[0].startsWith("Subject: "))
      throw new IllegalStateException("Mail without a subject: " + name);

    var template = new MailTemplate(values, shared);
    String subject = template.fill(head[0].substring("Subject: ".length()), false);
    var body = new Part(template.fill(page[1], true), template.fill(text[0], false));
    var footer = new Part(template.fill(html[1], true), template.fill(text[1], false));
    template.finish();
    var frame =
        part(
            "frame",
            Map.of("subject", subject, "preview", head[1], "body", body, "footer", footer),
            shared);
    return new Mail(subject, frame.text() + "\n", frame.html() + "\n", unsubscribe);
  }

  /** One line without control characters, for everything that comes from outside. */
  static String line(String value) {
    return GAP.matcher(value).replaceAll(" ").strip();
  }

  private String fill(String template, boolean html) {
    // Checked on the template, because a job title may contain braces.
    if (PLACE.matcher(template).replaceAll("").contains("{{"))
      throw new IllegalStateException("Unknown placeholder in a mail");
    var out = new StringBuilder(template.length() * 2);
    var place = PLACE.matcher(template);
    while (place.find())
      place.appendReplacement(
          out, Matcher.quoteReplacement(value(place.group(1), place.group(2), html)));
    return place.appendTail(out).toString();
  }

  private String value(String kind, String name, boolean html) {
    Object value = shared.get(name);
    if (value == null) {
      value = values.get(name);
      used.add(name);
    }
    if (kind.equals("text") && value instanceof String text && !line(text).isEmpty())
      return html ? HtmlUtils.htmlEscape(line(text), "UTF-8") : ascii(line(text));
    if (kind.equals("link") && value instanceof Link link)
      return html ? HtmlUtils.htmlEscape(link.address(), "UTF-8") : link.address();
    if (kind.equals("part") && value instanceof Part part) return html ? part.html() : part.text();
    throw new IllegalStateException("Missing mail value: " + name);
  }

  private void finish() {
    if (!used.equals(values.keySet()))
      throw new IllegalStateException("Mail values without a place: " + values.keySet());
  }

  /** The plain text uses typewriter quotes and dashes, like its templates. */
  private static String ascii(String value) {
    return value.replace('’', '\'').replace('“', '"').replace('”', '"').replace('–', '-');
  }

  private static String[] split(String file, String mark) {
    var pieces = file.split(Pattern.quote(mark), 2);
    if (pieces.length != 2) throw new IllegalStateException("Incomplete mail template");
    return pieces;
  }

  private static String file(String name) {
    return FILES.computeIfAbsent(
        name,
        key -> {
          try (var in = MailTemplate.class.getResourceAsStream("/mail/" + key)) {
            if (in == null) throw new IllegalStateException("No mail template " + key);
            return new String(in.readAllBytes(), StandardCharsets.UTF_8).stripTrailing();
          } catch (IOException e) {
            throw new IllegalStateException("No mail template " + key);
          }
        });
  }
}
