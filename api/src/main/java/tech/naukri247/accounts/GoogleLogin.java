package tech.naukri247.accounts;

import com.nimbusds.jose.util.JSONObjectUtils;
import java.net.URI;
import java.net.URLEncoder;
import java.net.http.*;
import java.nio.charset.StandardCharsets;
import java.time.*;
import java.util.*;
import org.springframework.security.oauth2.core.*;
import org.springframework.security.oauth2.jose.jws.SignatureAlgorithm;
import org.springframework.security.oauth2.jwt.*;
import org.springframework.stereotype.Service;

@Service
public class GoogleLogin {
  private final Settings settings;
  private final Accounts accounts;
  private final Crypto crypto;
  private final AuthFlows flows;
  private final JwtDecoder decoder;
  private final HttpClient http =
      HttpClient.newBuilder()
          .connectTimeout(Duration.ofSeconds(5))
          .followRedirects(HttpClient.Redirect.NEVER)
          .build();

  GoogleLogin(Settings settings, Accounts accounts, Crypto crypto, AuthFlows flows) {
    this.settings = settings;
    this.accounts = accounts;
    this.crypto = crypto;
    this.flows = flows;
    NimbusJwtDecoder nimbus =
        NimbusJwtDecoder.withJwkSetUri(settings.jwks)
            .jwsAlgorithm(SignatureAlgorithm.RS256)
            .build();
    Set<String> issuers =
        settings.issuer.equals("https://accounts.google.com")
            ? Set.of("https://accounts.google.com", "accounts.google.com")
            : Set.of(settings.issuer);
    nimbus.setJwtValidator(
        new DelegatingOAuth2TokenValidator<>(
            JwtValidators.createDefault(),
            jwt -> {
              boolean valid =
                  issuers.contains(jwt.getClaimAsString("iss"))
                      && jwt.getAudience().size() == 1
                      && jwt.getAudience().contains(settings.clientId)
                      && jwt.getExpiresAt() != null
                      && jwt.getIssuedAt() != null
                      && !jwt.getIssuedAt().isAfter(accounts.clock.instant().plusSeconds(60))
                      && jwt.getExpiresAt().isAfter(accounts.clock.instant())
                      && (jwt.getClaimAsString("azp") == null
                          || settings.clientId.equals(jwt.getClaimAsString("azp")));
              return valid
                  ? OAuth2TokenValidatorResult.success()
                  : OAuth2TokenValidatorResult.failure(new OAuth2Error("invalid_token"));
            }));
    decoder = nimbus;
  }

  static String encode(String text) {
    return URLEncoder.encode(text, StandardCharsets.UTF_8);
  }

  static String form(Map<String, String> fields) {
    return fields.entrySet().stream()
        .map(e -> encode(e.getKey()) + "=" + encode(e.getValue()))
        .collect(java.util.stream.Collectors.joining("&"));
  }

  String start(String preauth) {
    if (settings.clientId.isBlank() || settings.clientSecret.isBlank())
      throw new ApiError(503, "google_unavailable");
    if (!accounts.preauth(preauth)) throw new ApiError(403, "csrf");
    String state = crypto.token(), nonce = crypto.token(), verifier = crypto.token();
    accounts.db.update(
        "INSERT INTO app.google_flows VALUES (?,?,?,?,?)",
        Crypto.hash(state),
        Crypto.hash(preauth),
        Crypto.hash(nonce),
        verifier,
        accounts.after(Duration.ofMinutes(10)));
    return settings.authorize
        + "?"
        + form(
            Map.of(
                "client_id",
                settings.clientId,
                "redirect_uri",
                settings.callback(),
                "response_type",
                "code",
                "scope",
                "openid email profile",
                "state",
                state,
                "nonce",
                nonce,
                "code_challenge",
                Crypto.hash(verifier),
                "code_challenge_method",
                "S256"));
  }

  Accounts.Result callback(String preauth, String state, String code) {
    if (preauth == null
        || state == null
        || !state.matches("[A-Za-z0-9_-]{43}")
        || code == null
        || code.length() > 2048) throw new ApiError(400, "google_failed");
    // DELETE ... RETURNING commits consumption before network work. Every failure and concurrent
    // callback burns the flow.
    var flows =
        accounts.transaction(
            () ->
                accounts.db.queryForList(
                    "DELETE FROM app.google_flows WHERE state_hash=? AND preauth_hash=? AND"
                        + " expires_at>? RETURNING *",
                    Crypto.hash(state),
                    Crypto.hash(preauth),
                    accounts.now()));
    if (flows.isEmpty()) throw new ApiError(400, "google_failed");
    var flow = flows.getFirst();
    try {
      var request =
          HttpRequest.newBuilder(URI.create(settings.token))
              .timeout(Duration.ofSeconds(10))
              .header("Content-Type", "application/x-www-form-urlencoded")
              .POST(
                  HttpRequest.BodyPublishers.ofString(
                      form(
                          Map.of(
                              "code",
                              code,
                              "client_id",
                              settings.clientId,
                              "client_secret",
                              settings.clientSecret,
                              "redirect_uri",
                              settings.callback(),
                              "grant_type",
                              "authorization_code",
                              "code_verifier",
                              (String) flow.get("verifier")))))
              .build();
      var response = http.send(request, HttpResponse.BodyHandlers.ofString());
      if (response.statusCode() != 200 || response.body().length() > 32768)
        throw new ApiError(400, "google_failed");
      var body = JSONObjectUtils.parse(response.body());
      Jwt jwt = decoder.decode((String) body.get("id_token"));
      if (!Boolean.TRUE.equals(jwt.getClaims().get("email_verified")))
        throw new ApiError(400, "google_email_unverified");
      if (!Crypto.equal(
          (String) flow.get("nonce_hash"), Crypto.hash(jwt.getClaimAsString("nonce"))))
        throw new ApiError(400, "google_failed");
      String sub = jwt.getSubject();
      if (sub == null || sub.isBlank() || sub.length() > 255)
        throw new ApiError(400, "google_failed");
      String email = Accounts.email(jwt.getClaimAsString("email"));
      return this.flows.google(preauth, email, sub, jwt.getClaimAsString("name"));
    } catch (ApiError e) {
      throw e;
    } catch (Exception e) {
      throw new ApiError(400, "google_failed");
    }
  }
}
