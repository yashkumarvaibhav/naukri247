package tech.naukri247.accounts;

import java.net.URI;
import java.util.ArrayList;
import java.util.Collections;
import java.util.LinkedHashSet;
import java.util.List;
import org.springframework.core.env.Environment;
import org.springframework.stereotype.Component;

@Component
public class Settings {
  final String origin, pepper, gatewayKey, clientId, clientSecret, issuer, authorize, token, jwks;
  final String resendKey, from, totpKey;
  final boolean production, emailAlertDelivery, brandedMails;
  final List<String> crawlScheduleIst;

  public Settings(Environment env) {
    production = env.matchesProfiles("production");
    origin = env.getProperty("NAUKRI247_PUBLIC_ORIGIN", "https://naukri247.tech");
    pepper = env.getRequiredProperty("NAUKRI247_AUTH_PEPPER");
    if (pepper.length() < 32)
      throw new IllegalStateException("Authentication pepper must be at least 32 characters");
    URI uri = URI.create(origin);
    if (uri.getHost() == null
        || !origin.equals(uri.getScheme() + "://" + uri.getAuthority())
        || !("https".equals(uri.getScheme())
            || ("http".equals(uri.getScheme()) && "127.0.0.1".equals(uri.getHost()))))
      throw new IllegalStateException("Invalid public origin");
    gatewayKey = env.getProperty("NAUKRI247_GATEWAY_KEY", "");
    if (production && gatewayKey.length() < 32)
      throw new IllegalStateException("Production gateway key must be at least 32 characters");
    if (production) {
      String databaseUrl = env.getRequiredProperty("NAUKRI247_DATABASE_URL");
      String query = URI.create(databaseUrl.replaceFirst("^jdbc:", "")).getQuery();
      if (query != null
          && java.util.Arrays.stream(query.split("&"))
              .anyMatch(
                  value ->
                      value.startsWith("sslfactory=") || value.startsWith("sslhostnameverifier=")))
        throw new IllegalStateException(
            "Production TLS factory and hostname verifier cannot be overridden in the URL");
      var sslModes =
          java.util.Arrays.stream((query == null ? "" : query).split("&"))
              .filter(value -> value.startsWith("sslmode="))
              .toList();
      if (sslModes.size() != 1 || !"sslmode=verify-full".equals(sslModes.getFirst()))
        throw new IllegalStateException(
            "Production database requires verify-full with the JRE trust store");
    }
    clientId = env.getProperty("NAUKRI247_GOOGLE_CLIENT_ID", "");
    clientSecret = env.getProperty("NAUKRI247_GOOGLE_CLIENT_SECRET", "");
    issuer = env.getProperty("NAUKRI247_GOOGLE_ISSUER", "https://accounts.google.com");
    authorize =
        env.getProperty(
            "NAUKRI247_GOOGLE_AUTHORIZE", "https://accounts.google.com/o/oauth2/v2/auth");
    token = env.getProperty("NAUKRI247_GOOGLE_TOKEN", "https://oauth2.googleapis.com/token");
    jwks = env.getProperty("NAUKRI247_GOOGLE_JWKS", "https://www.googleapis.com/oauth2/v3/certs");
    for (String endpoint : new String[] {issuer, authorize, token, jwks}) {
      URI e = URI.create(endpoint);
      if (e.getHost() == null
          || !("https".equals(e.getScheme())
              || ("http".equals(e.getScheme()) && "127.0.0.1".equals(e.getHost()))))
        throw new IllegalStateException("OIDC endpoints require HTTPS (or CI loopback)");
    }
    totpKey = env.getRequiredProperty("NAUKRI247_TOTP_KEY");
    try {
      if (java.util.Base64.getDecoder().decode(totpKey).length != 32)
        throw new IllegalArgumentException();
    } catch (Exception e) {
      throw new IllegalStateException("TOTP encryption key must be base64-encoded 32 random bytes");
    }
    resendKey = env.getProperty("NAUKRI247_RESEND_KEY", "");
    from = env.getProperty("NAUKRI247_EMAIL_FROM", "no-reply@naukri247.tech");
    emailAlertDelivery =
        env.getProperty("NAUKRI247_EMAIL_ALERT_DELIVERY", Boolean.class, false)
            && !resendKey.isBlank();
    brandedMails = "on".equalsIgnoreCase(env.getProperty("NAUKRI247_BRANDED_MAILS", "").strip());
    crawlScheduleIst = crawlSchedule(env.getProperty("NAUKRI247_CRAWL_SCHEDULE_IST", ""));
  }

  static List<String> crawlSchedule(String raw) {
    if (raw == null || raw.isBlank()) return List.of();
    var seen = new LinkedHashSet<String>();
    for (String part : raw.split(",")) {
      String trimmed = part.strip();
      var matcher = java.util.regex.Pattern.compile("^(\\d{1,2}):([0-5]\\d)$").matcher(trimmed);
      if (!matcher.matches()) continue;
      int hour = Integer.parseInt(matcher.group(1));
      int minute = Integer.parseInt(matcher.group(2));
      if (hour < 0 || hour > 23) continue;
      seen.add(String.format("%02d:%02d", hour, minute));
    }
    var sorted = new ArrayList<>(seen);
    Collections.sort(sorted);
    return List.copyOf(sorted);
  }

  String callback() {
    return origin + "/api/auth/google/callback";
  }
}
