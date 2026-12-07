package tech.naukri247.accounts;

import jakarta.servlet.Filter;
import jakarta.servlet.http.HttpServletRequest;
import java.util.Map;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.locks.ReentrantReadWriteLock;
import org.springframework.boot.SpringApplication;
import org.springframework.boot.web.servlet.FilterRegistrationBean;
import org.springframework.context.annotation.*;
import org.springframework.core.Ordered;

/**
 * Launched only by the CI browser job using target/test-classes; no fake providers in production.
 */
public class CiServer {
  static class Fixtures {
    @Bean(destroyMethod = "close")
    FakeResumeS3 fakeResumeS3() {
      return new FakeResumeS3();
    }

    @Bean
    @Primary
    ResumeStorage ciResumeStorage(FakeResumeS3 s3) {
      return s3.storage();
    }

    @Bean
    @Primary
    java.time.Clock ciClock() {
      return CLOCK;
    }

    @Bean
    FilterRegistrationBean<Filter> connectedRequests() {
      Filter filter =
          (request, response, chain) -> {
            var lock = REQUESTS.readLock();
            lock.lock();
            try {
              if (request instanceof HttpServletRequest http
                  && "/api/jobs".equals(http.getRequestURI())) {
                var wait = PROVIDERS.jobsWait.get();
                if (wait != null) {
                  try {
                    wait.await(3, TimeUnit.SECONDS);
                  } catch (InterruptedException interrupted) {
                    Thread.currentThread().interrupt();
                  }
                }
              }
              chain.doFilter(request, response);
            } finally {
              lock.unlock();
            }
          };
      var registration = new FilterRegistrationBean<>(filter);
      registration.setOrder(Ordered.HIGHEST_PRECEDENCE);
      return registration;
    }

    @Bean
    @Primary
    EmailSender recordingSender() {
      return PROVIDERS::send;
    }

    @Bean
    @Primary
    AlertEmailSender digestSender() {
      return new AlertPublisherIntegrationTest.FakeDigestSender();
    }
  }

  static final class AdjustableClock extends java.time.Clock {
    final java.util.concurrent.atomic.AtomicLong offset =
        new java.util.concurrent.atomic.AtomicLong();

    public java.time.Instant instant() {
      return java.time.Instant.now().plusSeconds(offset.get());
    }

    public java.time.ZoneId getZone() {
      return java.time.ZoneOffset.UTC;
    }

    public java.time.Clock withZone(java.time.ZoneId zone) {
      return this;
    }
  }

  private static java.util.Map<String, Object> usageSnapshot(
      org.springframework.jdbc.core.JdbcTemplate db, UsageActivity usage) {
    var body = new java.util.LinkedHashMap<String, Object>();
    body.put("enabled", usage.enabled());
    body.put(
        "beats",
        db.queryForObject("SELECT count(*)::int FROM app.usage_collection_beats", Integer.class));
    body.put(
        "canaryDays",
        db.queryForObject(
            """
            SELECT count(*)::int FROM app.usage_activity_days d
            JOIN app.usage_intake_canary c ON c.user_id = d.user_id
            """,
            Integer.class));
    body.put(
        "counted",
        db.queryForObject(
            """
            SELECT count(*)::int FROM app.usage_activity_days d
            WHERE NOT EXISTS (
              SELECT 1 FROM app.usage_intake_canary c WHERE c.user_id = d.user_id)
            """,
            Integer.class));
    return body;
  }

  // Drain in-flight servlet requests before TRUNCATE takes exclusive locks on the app tables.
  private static final ReentrantReadWriteLock REQUESTS = new ReentrantReadWriteLock(true);
  static final AdjustableClock CLOCK = new AdjustableClock();
  static final FakeProviders PROVIDERS = new FakeProviders(8799);

  public static void main(String[] args) {
    var app = new SpringApplication(Application.class, Fixtures.class);
    app.setDefaultProperties(
        Map.ofEntries(
            Map.entry("server.port", "8788"),
            Map.entry("NAUKRI247_PUBLIC_ORIGIN", "http://127.0.0.1:4173"),
            Map.entry(
                "NAUKRI247_AUTH_PEPPER",
                java.util.UUID.randomUUID().toString() + java.util.UUID.randomUUID()),
            Map.entry(
                "NAUKRI247_TOTP_KEY",
                java.util.Base64.getEncoder()
                    .encodeToString(new java.security.SecureRandom().generateSeed(32))),
            Map.entry("NAUKRI247_GOOGLE_CLIENT_ID", "ci-client"),
            Map.entry("NAUKRI247_GOOGLE_CLIENT_SECRET", "ci-only-generated-config"),
            Map.entry("NAUKRI247_GOOGLE_ISSUER", PROVIDERS.origin()),
            Map.entry("NAUKRI247_GOOGLE_AUTHORIZE", PROVIDERS.origin() + "/authorize"),
            Map.entry("NAUKRI247_GOOGLE_TOKEN", PROVIDERS.origin() + "/token"),
            Map.entry("NAUKRI247_GOOGLE_JWKS", PROVIDERS.origin() + "/jwks"),
            Map.entry("NAUKRI247_OWNER_ACCOUNT_ID", Long.toString(SyntheticOwner.ID))));
    var context = app.run(args);
    PROVIDERS.statusChange =
        (email, status) ->
            context
                .getBean(org.springframework.jdbc.core.JdbcTemplate.class)
                .update("UPDATE app.users SET status=? WHERE email=?", status, email);
    PROVIDERS.ownerSession =
        () -> {
          var accounts = context.getBean(Accounts.class);
          var db = context.getBean(org.springframework.jdbc.core.JdbcTemplate.class);
          return accounts.transaction(
              () -> {
                var now = accounts.now();
                if (db.queryForList("SELECT id FROM app.users WHERE id=?", SyntheticOwner.ID)
                    .isEmpty()) {
                  db.update(
                      """
                      INSERT INTO app.users(
                        id,email,email_verified_at,username,full_name,created_at,last_login_at,
                        profile_prompt_ack_at)
                      OVERRIDING SYSTEM VALUE VALUES (?,?,?,?,?,?,?,?)
                      """,
                      SyntheticOwner.ID,
                      "owner-ci@example.test",
                      now,
                      "owner.ci",
                      "CI Owner",
                      now,
                      now,
                      now);
                }
                var zone = java.time.ZoneId.of("Asia/Kolkata");
                var today = java.time.LocalDate.now(zone);
                db.update("DELETE FROM app.users WHERE email LIKE 'dashboard-day-%@example.test'");
                for (int offset : new int[] {0, 1, 3, 8, 15, 22}) {
                  var at =
                      java.sql.Timestamp.from(
                          today.minusDays(offset).atTime(12, 0).atZone(zone).toInstant());
                  db.update(
                      """
                      INSERT INTO app.users(
                        email,email_verified_at,username,full_name,created_at,last_login_at)
                      VALUES (?,?,?,?,?,?)
                      """,
                      "dashboard-day-" + offset + "@example.test",
                      at,
                      "dash.d" + offset,
                      "Dashboard Day",
                      at,
                      at);
                }
                return accounts.issueSession(SyntheticOwner.ID).token();
              });
        };
    PROVIDERS.catalogFreshness =
        populated -> {
          try (var crawler = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
              var sql = crawler.createStatement()) {
            sql.execute("DELETE FROM jobs.crawl_runs WHERE notes = 'admin-dashboard-fixture'");
            if (populated)
              sql.execute(
                  """
                  INSERT INTO jobs.crawl_runs (started_at, finished_at, catalog_refreshed_at, notes)
                  VALUES (timestamptz '2026-12-06 08:15:00+00', timestamptz '2026-12-06 08:15:00+00',
                          timestamptz '2026-12-06 08:15:00+00', 'admin-dashboard-fixture')
                  """);
          } catch (Exception ex) {
            throw new IllegalStateException("catalog freshness fixture failed");
          }
        };
    PROVIDERS.epoch = () -> CLOCK.instant().getEpochSecond();
    PROVIDERS.advance = seconds -> CLOCK.offset.addAndGet(seconds);
    var usageFlags = new java.util.HashMap<String, Object>();
    context
        .getEnvironment()
        .getPropertySources()
        .addFirst(new org.springframework.core.env.MapPropertySource("usage-ci", usageFlags));
    PROVIDERS.usageCollection =
        enabled -> {
          String value = Boolean.toString(enabled);
          usageFlags.put(UsageActivity.PROPERTY, value);
          if (enabled) System.setProperty(UsageActivity.PROPERTY, value);
          else {
            System.clearProperty(UsageActivity.PROPERTY);
            var db = context.getBean(org.springframework.jdbc.core.JdbcTemplate.class);
            db.update(
                """
                DELETE FROM app.security_log WHERE user_id IN
                  (SELECT id FROM app.users WHERE email = ?)
                """,
                UsageActivity.CANARY_EMAIL);
            db.update(
                """
                DELETE FROM app.sessions WHERE user_id IN
                  (SELECT id FROM app.users WHERE email = ?)
                """,
                UsageActivity.CANARY_EMAIL);
            db.update("DELETE FROM app.users WHERE email = ?", UsageActivity.CANARY_EMAIL);
            db.update("DELETE FROM app.usage_observed_days");
            db.update("DELETE FROM app.usage_collection_beats");
            db.update("DELETE FROM app.usage_intake_gaps");
            db.update("DELETE FROM app.usage_collection_start");
          }
        };
    PROVIDERS.usageRoute =
        origin -> {
          var usage = context.getBean(UsageActivity.class);
          var db = context.getBean(org.springframework.jdbc.core.JdbcTemplate.class);
          var proof = usage.proveRoute(java.net.URI.create(origin));
          int beats =
              db.queryForObject(
                  "SELECT count(*)::int FROM app.usage_collection_beats", Integer.class);
          int canaryDays =
              db.queryForObject(
                  """
                  SELECT count(*)::int FROM app.usage_activity_days d
                  JOIN app.usage_intake_canary c ON c.user_id = d.user_id
                  """,
                  Integer.class);
          int counted =
              db.queryForObject(
                  """
                  SELECT count(*)::int FROM app.usage_activity_days d
                  WHERE NOT EXISTS (
                    SELECT 1 FROM app.usage_intake_canary c WHERE c.user_id = d.user_id)
                  """,
                  Integer.class);
          var body = new java.util.LinkedHashMap<String, Object>();
          body.put("probeOk", proof.probeOk());
          body.put("delivered", proof.delivered());
          body.put("beats", beats);
          body.put("canaryDays", canaryDays);
          body.put("counted", counted);
          body.put("enabled", usage.enabled());
          return body;
        };
    PROVIDERS.usageCounts =
        () ->
            usageSnapshot(
                context.getBean(org.springframework.jdbc.core.JdbcTemplate.class),
                context.getBean(UsageActivity.class));
    PROVIDERS.usageCanary =
        () -> {
          var usage = context.getBean(UsageActivity.class);
          var access = usage.prepareCanary();
          var body =
              usageSnapshot(
                  context.getBean(org.springframework.jdbc.core.JdbcTemplate.class), usage);
          body.put("token", access == null ? "" : access.token());
          body.put("csrf", access == null ? "" : access.csrf());
          return body;
        };
    PROVIDERS.isolate =
        () -> {
          var lock = REQUESTS.writeLock();
          lock.lock();
          try {
            // Keep IDs distinct across browser scenarios. Jobs keeps per-user limits in memory.
            context
                .getBean(org.springframework.jdbc.core.JdbcTemplate.class)
                .execute(
                    "TRUNCATE"
                        + " app.users,app.sessions,app.security_log,app.preauth,app.google_flows,app.auth_flows,app.username_claims,app.pending_recovery_codes,app.recovery_codes,app.email_codes,app.code_requests,app.password_attempts,app.factor_attempts,app.claim_attempts,app.erased_account_ip_attempts"
                        + " CONTINUE IDENTITY CASCADE");
            CLOCK.offset.set(0);
            PROVIDERS.mail.clear();
            PROVIDERS.mode = "valid";
          } finally {
            lock.unlock();
          }
        };
  }
}
