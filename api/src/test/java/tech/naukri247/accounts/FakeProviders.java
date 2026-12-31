package tech.naukri247.accounts;

import com.nimbusds.jose.*;
import com.nimbusds.jose.crypto.RSASSASigner;
import com.nimbusds.jose.jwk.*;
import com.nimbusds.jose.jwk.gen.RSAKeyGenerator;
import com.nimbusds.jose.util.JSONObjectUtils;
import com.nimbusds.jwt.*;
import com.sun.net.httpserver.*;
import java.io.IOException;
import java.net.*;
import java.nio.charset.StandardCharsets;
import java.time.*;
import java.util.*;
import java.util.concurrent.*;
import java.util.concurrent.atomic.*;

/** Test bytecode only: generated signing keys, recording mail and a real HTTP OIDC provider. */
public class FakeProviders implements AutoCloseable {
  final HttpServer server;
  final RSAKey key;
  final Map<String, Map<String, String>> authorizations = new ConcurrentHashMap<>();
  final Map<String, String> mail = new ConcurrentHashMap<>();
  final AtomicBoolean failMail = new AtomicBoolean();
  final AtomicInteger exchanges = new AtomicInteger();
  final AtomicReference<CountDownLatch> jobsWait = new AtomicReference<>();
  volatile java.util.function.BiConsumer<String, String> statusChange = (email, status) -> {};
  volatile String readJit;
  volatile String seedStatistics;
  volatile Runnable isolate;
  volatile java.util.function.Consumer<String> openings;
  volatile boolean savedOpenings;
  volatile java.util.function.Supplier<String> ownerSession;
  volatile java.util.function.Consumer<Boolean> catalogFreshness = populated -> {};
  volatile java.util.function.LongConsumer advance = seconds -> {};
  volatile java.util.function.LongSupplier epoch = () -> java.time.Instant.now().getEpochSecond();
  volatile java.util.function.Consumer<Boolean> usageCollection = enabled -> {};
  volatile java.util.function.Function<String, Map<String, Object>> usageRoute;
  volatile java.util.function.Supplier<Map<String, Object>> usageCanary;
  volatile java.util.function.Supplier<Map<String, Object>> usageCounts;
  volatile java.util.function.Function<String, Map<String, Object>> adminGallerySeed;
  volatile java.util.function.UnaryOperator<String> alertLink;
  volatile String name;
  volatile String email = "google@example.test", sub = "google-stable-sub", mode = "valid";

  FakeProviders(int port) {
    try {
      key = new RSAKeyGenerator(2048).keyID(UUID.randomUUID().toString()).generate();
      server = HttpServer.create(new InetSocketAddress("127.0.0.1", port), 0);
      server.createContext("/jwks", e -> reply(e, 200, new JWKSet(key.toPublicJWK()).toString()));
      server.createContext(
          "/authorize",
          e -> {
            var q = params(e.getRequestURI().getRawQuery());
            String code = UUID.randomUUID().toString();
            if (!"S256".equals(q.get("code_challenge_method"))
                || !"code".equals(q.get("response_type"))
                || !"openid email profile".equals(q.get("scope"))) {
              reply(e, 400, "{}");
              return;
            }
            q.put("email", email);
            if (name != null) q.put("name", name);
            q.put("sub", sub);
            q.put("mode", mode);
            authorizations.put(code, q);
            e.getResponseHeaders()
                .add(
                    "Location",
                    q.get("redirect_uri") + "?state=" + q.get("state") + "&code=" + code);
            e.sendResponseHeaders(302, -1);
            e.close();
          });
      server.createContext(
          "/token",
          e -> {
            try {
              var p = params(new String(e.getRequestBody().readAllBytes(), StandardCharsets.UTF_8));
              var q = authorizations.remove(p.get("code"));
              exchanges.incrementAndGet();
              if (q == null
                  || !Crypto.equal(
                      Crypto.hash(p.getOrDefault("code_verifier", "")), q.get("code_challenge"))
                  || !Objects.equals(q.get("redirect_uri"), p.get("redirect_uri"))
                  || !"ci-client".equals(p.get("client_id"))
                  || !"ci-only-generated-config".equals(p.get("client_secret"))) {
                reply(e, 400, "{}");
                return;
              }
              String mode = q.get("mode");
              Instant now = Instant.now();
              var claims =
                  new JWTClaimsSet.Builder()
                      .issuer(
                          mode.equals("issuer")
                              ? "https://wrong.invalid"
                              : mode.equals("google_https")
                                  ? "https://accounts.google.com"
                                  : mode.equals("google_bare") ? "accounts.google.com" : origin())
                      .audience(mode.equals("audience") ? "wrong-client" : "ci-client")
                      .subject(q.get("sub"))
                      .issueTime(Date.from(now))
                      .expirationTime(
                          Date.from(
                              mode.equals("expired")
                                  ? now.minusSeconds(3600)
                                  : now.plusSeconds(300)))
                      .claim("name", q.get("name"))
                      .claim("email", q.get("email"))
                      .claim("email_verified", !mode.equals("unverified"))
                      .claim("nonce", mode.equals("nonce") ? "wrong" : q.get("nonce"));
              if (mode.equals("noexpiry")) claims.expirationTime(null);
              var jwt =
                  new SignedJWT(
                      new JWSHeader.Builder(JWSAlgorithm.RS256).keyID(key.getKeyID()).build(),
                      claims.build());
              RSAKey signing =
                  mode.equals("signature")
                      ? new RSAKeyGenerator(2048).keyID(key.getKeyID()).generate()
                      : key;
              jwt.sign(new RSASSASigner(signing));
              String token =
                  mode.equals("unsigned")
                      ? new PlainJWT(claims.build()).serialize()
                      : jwt.serialize();
              reply(
                  e,
                  200,
                  JSONObjectUtils.toJSONString(
                      Map.of("id_token", token, "access_token", "never-persist-this-test-value")));
            } catch (Exception ex) {
              reply(e, 400, "{}");
            }
          });
      // Runner-side fixture interface only; never included in the production application JAR.
      server.createContext(
          "/mail",
          e -> {
            String value = mail.get(params(e.getRequestURI().getRawQuery()).get("email"));
            reply(
                e,
                value == null ? 404 : 200,
                JSONObjectUtils.toJSONString(Map.of("code", value == null ? "" : value)));
          });
      server.createContext(
          "/status",
          e -> {
            var p = params(e.getRequestURI().getRawQuery());
            String status = p.get("status");
            if (!Set.of("active", "locked", "deleting").contains(status)) {
              reply(e, 400, "{}");
              return;
            }
            statusChange.accept(p.get("email"), status);
            reply(e, 200, "{}");
          });
      server.createContext(
          "/alert-link",
          e -> {
            String email = params(e.getRequestURI().getRawQuery()).get("email");
            reply(e, 200, JSONObjectUtils.toJSONString(Map.of("url", alertLink.apply(email))));
          });
      server.createContext(
          "/ready",
          e -> {
            e.getResponseHeaders().set("Connection", "close");
            if (readJit != null) e.getResponseHeaders().set("X-Test-Read-Jit", readJit);
            if (seedStatistics != null)
              e.getResponseHeaders().set("X-Test-Analyzed-Tables", seedStatistics);
            reply(e, isolate == null ? 503 : 200, "{}");
          });
      server.createContext(
          "/isolate",
          e -> {
            e.getResponseHeaders().set("Connection", "close");
            var reset = isolate;
            if (reset == null) {
              reply(e, 503, "{\"code\":\"fixture_not_ready\"}");
              return;
            }
            try {
              reset.run();
            } catch (RuntimeException ex) {
              System.getLogger(FakeProviders.class.getName())
                  .log(System.Logger.Level.ERROR, "Connected fixture reset failed", ex);
              reply(e, 500, "{\"code\":\"fixture_reset_failed\"}");
              return;
            }
            reply(e, 200, "{}");
          });
      server.createContext(
          "/owner-session",
          e -> {
            e.getResponseHeaders().set("Connection", "close");
            var supply = ownerSession;
            if (!"GET".equals(e.getRequestMethod()) || supply == null) {
              reply(e, 404, "{\"code\":\"fixture_not_ready\"}");
              return;
            }
            try {
              String token = supply.get();
              if (token == null || token.isBlank()) {
                reply(e, 500, "{\"code\":\"fixture_failed\"}");
                return;
              }
              reply(e, 200, JSONObjectUtils.toJSONString(Map.of("token", token)));
            } catch (RuntimeException ex) {
              reply(e, 500, "{\"code\":\"fixture_failed\"}");
            }
          });
      server.createContext(
          "/same-openings",
          e -> {
            try {
              openings.accept(params(e.getRequestURI().getRawQuery()).get("state"));
              reply(e, 200, "{}");
            } catch (RuntimeException ex) {
              reply(e, 500, "{}");
            }
          });
      server.createContext(
          "/owner-catalog-freshness",
          e -> {
            e.getResponseHeaders().set("Connection", "close");
            if (!"GET".equals(e.getRequestMethod())) {
              reply(e, 405, "{\"code\":\"fixture_not_ready\"}");
              return;
            }
            String state = params(e.getRequestURI().getRawQuery()).get("state");
            if (!"populated".equals(state) && !"unavailable".equals(state)) {
              reply(e, 400, "{\"code\":\"fixture_not_ready\"}");
              return;
            }
            try {
              catalogFreshness.accept("populated".equals(state));
              reply(e, 200, "{}");
            } catch (RuntimeException ex) {
              reply(e, 500, "{\"code\":\"fixture_failed\"}");
            }
          });
      server.createContext(
          "/usage-collection",
          e -> {
            e.getResponseHeaders().set("Connection", "close");
            if (!"GET".equals(e.getRequestMethod())) {
              reply(e, 405, "{\"code\":\"fixture_not_ready\"}");
              return;
            }
            String enabled = params(e.getRequestURI().getRawQuery()).get("enabled");
            if (!"true".equals(enabled) && !"false".equals(enabled)) {
              reply(e, 400, "{\"code\":\"fixture_not_ready\"}");
              return;
            }
            try {
              usageCollection.accept("true".equals(enabled));
              reply(e, 200, "{}");
            } catch (RuntimeException ex) {
              reply(e, 500, "{\"code\":\"fixture_failed\"}");
            }
          });
      server.createContext(
          "/usage-canary",
          e -> {
            e.getResponseHeaders().set("Connection", "close");
            var supply = usageCanary;
            if (!"GET".equals(e.getRequestMethod()) || supply == null) {
              reply(e, 404, "{\"code\":\"fixture_not_ready\"}");
              return;
            }
            try {
              reply(e, 200, JSONObjectUtils.toJSONString(supply.get()));
            } catch (RuntimeException ex) {
              reply(e, 500, "{\"code\":\"fixture_failed\"}");
            }
          });
      server.createContext(
          "/usage-counts",
          e -> {
            e.getResponseHeaders().set("Connection", "close");
            var supply = usageCounts;
            if (!"GET".equals(e.getRequestMethod()) || supply == null) {
              reply(e, 404, "{\"code\":\"fixture_not_ready\"}");
              return;
            }
            try {
              reply(e, 200, JSONObjectUtils.toJSONString(supply.get()));
            } catch (RuntimeException ex) {
              reply(e, 500, "{\"code\":\"fixture_failed\"}");
            }
          });
      server.createContext(
          "/usage-route",
          e -> {
            e.getResponseHeaders().set("Connection", "close");
            var check = usageRoute;
            if (!"GET".equals(e.getRequestMethod()) || check == null) {
              reply(e, 404, "{\"code\":\"fixture_not_ready\"}");
              return;
            }
            String origin = params(e.getRequestURI().getRawQuery()).get("origin");
            if (origin == null || origin.isBlank()) {
              reply(e, 400, "{\"code\":\"fixture_not_ready\"}");
              return;
            }
            try {
              reply(e, 200, JSONObjectUtils.toJSONString(check.apply(origin)));
            } catch (RuntimeException ex) {
              reply(e, 500, "{\"code\":\"fixture_failed\"}");
            }
          });
      server.createContext(
          "/hold-jobs",
          e -> {
            if (!"POST".equals(e.getRequestMethod())) {
              reply(e, 405, "{}");
              return;
            }
            var params = params(e.getRequestURI().getRawQuery());
            var previous =
                jobsWait.getAndSet("1".equals(params.get("hold")) ? new CountDownLatch(1) : null);
            if (previous != null) previous.countDown();
            reply(e, 200, "{}");
          });
      server.createContext(
          "/advance",
          e -> {
            advance.accept(
                Long.parseLong(
                    params(e.getRequestURI().getRawQuery()).getOrDefault("seconds", "0")));
            reply(e, 200, "{}");
          });
      server.createContext(
          "/clock",
          e -> reply(e, 200, JSONObjectUtils.toJSONString(Map.of("epoch", epoch.getAsLong()))));
      server.createContext(
          "/configure",
          e -> {
            var p = params(e.getRequestURI().getRawQuery());
            email = p.getOrDefault("email", "google@example.test");
            sub = p.getOrDefault("sub", "google-stable-sub");
            mode = p.getOrDefault("mode", "valid");
            name = p.get("name");
            reply(e, 200, "{}");
          });
      server.createContext(
          "/admin-gallery-seed",
          e -> {
            e.getResponseHeaders().set("Connection", "close");
            var seed = adminGallerySeed;
            if (!"GET".equals(e.getRequestMethod()) || seed == null) {
              reply(e, 404, "{\"code\":\"fixture_not_ready\"}");
              return;
            }
            String galleryMode =
                params(e.getRequestURI().getRawQuery()).getOrDefault("mode", "populated");
            try {
              reply(e, 200, JSONObjectUtils.toJSONString(seed.apply(galleryMode)));
            } catch (RuntimeException ex) {
              reply(e, 500, "{\"code\":\"fixture_failed\"}");
            }
          });
      server.setExecutor(Executors.newVirtualThreadPerTaskExecutor());
      server.start();
    } catch (Exception e) {
      throw new IllegalStateException(e);
    }
  }

  String origin() {
    return "http://127.0.0.1:" + server.getAddress().getPort();
  }

  void send(String email, String code) {
    if (failMail.get()) throw new IllegalStateException("Simulated send failure");
    mail.put(email, code);
  }

  static Map<String, String> params(String raw) {
    var map = new HashMap<String, String>();
    if (raw != null)
      for (String pair : raw.split("&")) {
        var p = pair.split("=", 2);
        map.put(
            URLDecoder.decode(p[0], StandardCharsets.UTF_8),
            p.length == 2 ? URLDecoder.decode(p[1], StandardCharsets.UTF_8) : "");
      }
    return map;
  }

  static void reply(HttpExchange e, int status, String body) throws IOException {
    byte[] b = body.getBytes(StandardCharsets.UTF_8);
    e.getResponseHeaders().add("Content-Type", "application/json");
    e.sendResponseHeaders(status, b.length);
    e.getResponseBody().write(b);
    e.close();
  }

  public void close() {
    server.stop(0);
  }
}
