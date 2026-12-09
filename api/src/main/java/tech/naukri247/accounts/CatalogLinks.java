package tech.naukri247.accounts;

import java.net.URI;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.Set;

/** Apply-link and staged-source hosts. Both URLs must be the employer or that board's ATS host. */
final class CatalogLinks {
  static final Set<String> PLATFORMS =
      Set.of(
          "greenhouse",
          "lever",
          "ashby",
          "smartrecruiters",
          "workday",
          "workable",
          "jsonld",
          "keka",
          "zohorecruit",
          "eightfold",
          "phenom",
          "freshteam",
          "recruitee",
          "teamtailor");
  private static final Set<String> ATS_SUFFIX =
      Set.of(
          "greenhouse.io",
          "lever.co",
          "ashbyhq.com",
          "smartrecruiters.com",
          "myworkdayjobs.com",
          "workable.com",
          "keka.com",
          "zohorecruit.com",
          "zohorecruit.in",
          "recruitee.com",
          "teamtailor.com",
          "freshteam.com",
          "eightfold.ai",
          "phenom.com",
          "phenompeople.com");

  record Staged(
      String company,
      String domain,
      String platform,
      String token,
      String tenant,
      String site,
      String wd,
      String evidenceUrl,
      String url) {}

  private CatalogLinks() {}

  static Staged staged(Map<String, Object> body) {
    String company = text(body.get("company"));
    String platform = text(body.get("platform")).toLowerCase(Locale.ROOT);
    if (company.length() < 1 || company.length() > 200 || company.indexOf('\n') >= 0)
      throw new ApiError(422, "invalid");
    if (!PLATFORMS.contains(platform)) throw new ApiError(422, "invalid");
    URI evidence = https(text(body.get("evidenceUrl")));
    if (evidence == null) throw new ApiError(422, "invalid");
    String domain = text(body.get("domain")).toLowerCase(Locale.ROOT);
    if (domain.isEmpty()) domain = employerHost(evidence);
    if (!hostname(domain) || atsHost(domain)) throw new ApiError(422, "invalid");
    String token = text(body.get("token"));
    String tenant = text(body.get("tenant"));
    String site = text(body.get("site"));
    String wd = text(body.get("wd"));
    String url = text(body.get("url"));
    if (token.isEmpty()) {
      URI board = https(url);
      if (board == null) throw new ApiError(422, "invalid");
      var parsed = identity(platform, board);
      if (parsed == null) throw new ApiError(422, "invalid");
      token = parsed[0];
      tenant = parsed[1];
      site = parsed[2];
      wd = parsed[3];
      url = board.toString();
    } else if (!url.isEmpty() && https(url) == null) throw new ApiError(422, "invalid");
    if (token.length() > 200
        || tenant.length() > 80
        || site.length() > 120
        || wd.length() > 16
        || token.indexOf(' ') >= 0) throw new ApiError(422, "invalid");
    if ("workday".equals(platform) && (tenant.isEmpty() || !wd.matches("wd[0-9]+")))
      throw new ApiError(422, "invalid");
    if (!"workday".equals(platform) && token.isEmpty()) throw new ApiError(422, "invalid");
    String shown = url.isEmpty() ? boardUrl(platform, token, tenant, site, wd) : url;
    if (shown == null || https(shown) == null) shown = evidence.toString();
    return new Staged(
        company, domain, platform, token, tenant, site, wd, evidence.toString(), shown);
  }

  static boolean onEmployerOrBoard(
      String companyDomain, List<Map<String, Object>> sources, String raw) {
    URI uri = https(raw);
    if (uri == null) return false;
    String host = uri.getHost().toLowerCase(Locale.ROOT);
    if (domainMatch(host, companyDomain)) return true;
    String path = uri.getPath() == null ? "" : uri.getPath();
    for (var source : sources) {
      if (boardHost(
          host,
          path,
          text(source.get("platform")),
          text(source.get("token")),
          text(source.get("tenant")),
          text(source.get("site")),
          text(source.get("wd")))) return true;
    }
    return false;
  }

  static String boardUrl(String platform, String token, String tenant, String site, String wd) {
    if (token != null && token.startsWith("https://") && https(token) != null) return token;
    if (token != null && token.contains(".") && !token.contains("/") && !token.contains(":"))
      return "https://" + token.toLowerCase(Locale.ROOT) + "/";
    return switch (platform == null ? "" : platform) {
      case "greenhouse" -> token.isBlank() ? null : "https://boards.greenhouse.io/" + token;
      case "lever" -> token.isBlank() ? null : "https://jobs.lever.co/" + token;
      case "ashby" -> token.isBlank() ? null : "https://jobs.ashbyhq.com/" + token;
      case "smartrecruiters" ->
          token.isBlank() ? null : "https://jobs.smartrecruiters.com/" + token;
      case "workday" -> workdayUrl(tenant, wd, site);
      case "workable" -> token.isBlank() ? null : "https://apply.workable.com/" + token;
      case "keka" -> token.isBlank() ? null : "https://" + token + ".keka.com/careers";
      case "recruitee" -> token.isBlank() ? null : "https://" + token + ".recruitee.com/";
      case "teamtailor" -> token.isBlank() ? null : "https://" + token + ".teamtailor.com/";
      case "eightfold" -> token.isBlank() ? null : "https://" + token + ".eightfold.ai/";
      case "freshteam" -> token.isBlank() ? null : "https://" + token + ".freshteam.com/";
      default -> null;
    };
  }

  private static String workdayUrl(String tenant, String wd, String site) {
    if (tenant == null || wd == null || !wd.matches("wd[0-9]+") || tenant.isBlank()) return null;
    String path = site == null || site.isBlank() ? "" : "/" + site.replaceAll("^/+", "");
    return "https://" + tenant.toLowerCase(Locale.ROOT) + "." + wd + ".myworkdayjobs.com" + path;
  }

  private static String[] identity(String platform, URI uri) {
    String host = uri.getHost().toLowerCase(Locale.ROOT);
    List<String> parts =
        java.util.Arrays.stream(uri.getPath() == null ? new String[0] : uri.getPath().split("/"))
            .filter(part -> !part.isBlank())
            .toList();
    if ("workday".equals(platform)) {
      var match =
          java.util.regex.Pattern.compile("^([^.]+)\\.(wd[0-9]+)\\.myworkdayjobs\\.com$")
              .matcher(host);
      if (!match.matches()) return null;
      return new String[] {"", match.group(1), String.join("/", parts), match.group(2)};
    }
    String token =
        switch (platform) {
          case "greenhouse" ->
              segmentAfter(parts, "boards", host.endsWith("boards-api.greenhouse.io"));
          case "lever" -> first(parts);
          case "ashby" ->
              host.startsWith("api.") ? segmentAfter(parts, "job-board", true) : first(parts);
          case "smartrecruiters" ->
              host.startsWith("api.") ? segmentAfter(parts, "companies", true) : first(parts);
          case "keka" -> stripSuffix(host, ".keka.com");
          case "workable" ->
              "apply.workable.com".equals(host) ? first(parts) : stripSuffix(host, ".workable.com");
          case "recruitee" -> stripSuffix(host, ".recruitee.com");
          case "teamtailor" -> stripSuffix(host, ".teamtailor.com");
          case "eightfold" -> stripSuffix(host, ".eightfold.ai");
          case "freshteam" -> stripSuffix(host, ".freshteam.com");
          case "zohorecruit" -> host;
          case "jsonld", "phenom" -> host;
          default -> "";
        };
    if (token == null || token.isBlank()) return null;
    return new String[] {token, "", "", ""};
  }

  private static String first(List<String> parts) {
    return parts.isEmpty() ? "" : parts.getFirst();
  }

  private static String segmentAfter(List<String> parts, String marker, boolean after) {
    if (!after) return first(parts);
    for (int i = 0; i < parts.size() - 1; i++)
      if (marker.equals(parts.get(i))) return parts.get(i + 1);
    return "";
  }

  private static String stripSuffix(String host, String suffix) {
    return host.endsWith(suffix) ? host.substring(0, host.length() - suffix.length()) : "";
  }

  private static String employerHost(URI evidence) {
    String host = evidence.getHost().toLowerCase(Locale.ROOT);
    return atsHost(host) ? "" : host;
  }

  private static boolean atsHost(String host) {
    for (String suffix : ATS_SUFFIX)
      if (host.equals(suffix) || host.endsWith("." + suffix)) return true;
    return false;
  }

  static URI https(String raw) {
    if (raw == null) return null;
    String text = raw.strip();
    if (text.length() < 12 || text.length() > 2000 || !text.startsWith("https://")) return null;
    if (text.contains("\\") || text.contains(" ") || text.contains("@")) return null;
    URI uri;
    try {
      uri = URI.create(text);
    } catch (Exception e) {
      return null;
    }
    if (!"https".equals(uri.getScheme()) || uri.getHost() == null || uri.getUserInfo() != null)
      return null;
    if (uri.getPort() != -1 && uri.getPort() != 443) return null;
    if (uri.getHost().endsWith(".")) return null;
    return uri;
  }

  private static boolean hostname(String domain) {
    return domain.matches(
        "[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)+");
  }

  private static boolean domainMatch(String host, String domain) {
    if (domain == null) return false;
    String d = domain.toLowerCase(Locale.ROOT);
    if (!hostname(d) || atsHost(d)) return false;
    return host.equals(d) || host.endsWith("." + d);
  }

  private static boolean boardHost(
      String host,
      String path,
      String platform,
      String token,
      String tenant,
      String site,
      String wd) {
    if (token.startsWith("https://")) {
      URI uri = https(token);
      return uri != null && host.equals(uri.getHost().toLowerCase(Locale.ROOT));
    }
    if (token.contains(".") && !token.contains("/") && !token.contains(":"))
      return host.equals(token.toLowerCase(Locale.ROOT));
    return switch (platform) {
      case "greenhouse" ->
          Set.of("boards.greenhouse.io", "job-boards.greenhouse.io", "boards-api.greenhouse.io")
                  .contains(host)
              && segment(path, token);
      case "lever" ->
          ("jobs.lever.co".equals(host) && segment(path, token))
              || ("api.lever.co".equals(host)
                  && path.contains("/postings/" + token)
                  && !token.isEmpty());
      case "ashby" ->
          ("jobs.ashbyhq.com".equals(host) && segment(path, token))
              || ("api.ashbyhq.com".equals(host)
                  && path.contains("/job-board/" + token)
                  && !token.isEmpty());
      case "smartrecruiters" ->
          ("jobs.smartrecruiters.com".equals(host) && segment(path, token))
              || ("api.smartrecruiters.com".equals(host)
                  && path.contains("/companies/" + token)
                  && !token.isEmpty());
      case "workday" ->
          !tenant.isBlank()
              && wd.matches("wd[0-9]+")
              && host.equals(tenant.toLowerCase(Locale.ROOT) + "." + wd + ".myworkdayjobs.com");
      case "workable" ->
          ("apply.workable.com".equals(host) && segment(path, token))
              || host.equals(token.toLowerCase(Locale.ROOT) + ".workable.com");
      case "keka" -> host.equals(token.toLowerCase(Locale.ROOT) + ".keka.com");
      case "zohorecruit" ->
          host.equals(token.toLowerCase(Locale.ROOT) + ".zohorecruit.com")
              || host.equals(token.toLowerCase(Locale.ROOT) + ".zohorecruit.in");
      case "recruitee" -> host.equals(token.toLowerCase(Locale.ROOT) + ".recruitee.com");
      case "teamtailor" -> host.equals(token.toLowerCase(Locale.ROOT) + ".teamtailor.com");
      case "eightfold" -> host.equals(token.toLowerCase(Locale.ROOT) + ".eightfold.ai");
      case "freshteam" -> host.equals(token.toLowerCase(Locale.ROOT) + ".freshteam.com");
      default -> false;
    };
  }

  private static boolean segment(String path, String token) {
    if (token.isBlank()) return false;
    for (String part : path.split("/")) if (part.equals(token)) return true;
    return false;
  }

  private static String text(Object value) {
    return value == null ? "" : value.toString().strip();
  }
}
