package tech.naukri247.accounts;

import jakarta.servlet.Filter;
import jakarta.servlet.http.HttpServletRequest;
import java.nio.channels.FileChannel;
import java.nio.file.Files;
import java.nio.file.StandardOpenOption;
import java.util.Map;
import java.util.Set;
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
              if (PROVIDERS.savedOpenings
                  && request instanceof HttpServletRequest job
                  && job.getRequestURI().matches("/api/jobs(/[0-9]+)?")) {
                ((jakarta.servlet.http.HttpServletResponse) response).setStatus(503);
                return;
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
            Map.entry(JobSeed.POOL_INIT, JobSeed.JIT_OFF),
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
            Map.entry("NAUKRI247_OWNER_ACCOUNT_ID", Long.toString(SyntheticOwner.ID)),
            Map.entry("NAUKRI247_CRAWL_SCHEDULE_IST", "05:30,13:30,21:30")));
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
                ConsentFixture.accepted(accounts, SyntheticOwner.ID);
                return accounts.issueSession(SyntheticOwner.ID).token();
              });
        };
    PROVIDERS.openings =
        state -> {
          PROVIDERS.savedOpenings = false;
          if (state.equals("saved")) {
            context.getBean(OutageCatalog.class).refreshScheduled();
            PROVIDERS.savedOpenings = true;
            return;
          }
          try (var crawler = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
              var sql = crawler.createStatement()) {
            sql.execute("DELETE FROM jobs.jobs WHERE id BETWEEN 71000 AND 71999");
            sql.execute("DELETE FROM jobs.crawl_runs WHERE notes='same-openings'");
            if (state.equals("clear")) {
              clearOutageCatalog(context);
              return;
            }
            var companies = new java.util.HashMap<String, Long>();
            for (int size : java.util.List.of(2, 12, 63)) {
              for (int i = 0; i < size; i++) {
                int id = 71000 + (state.equals("dark") ? 200 : 0) + size * 10 + i;
                JobSeed.insert(
                    crawler,
                    companies,
                    JobSeed.job(
                        id,
                        "Backend apprentice " + size,
                        "Copperline Systems",
                        "software_it",
                        "Pune",
                        "full-time",
                        0,
                        18,
                        java.time.Instant.now().minusSeconds(i * 86400L + 60).toString(),
                        "https://example.test/apply/" + id,
                        "Build and test our Go services with the engineering team in Pune."));
              }
            }
            sql.execute(
                """
                UPDATE jobs.jobs SET subdomains='{backend}',work_mode='hybrid',
                  details='{"skills_required":{"value":["Go","Java","Docker"]},
                    "work_mode":{"value":"hybrid","source":"api","confidence":"high"}}'
                WHERE id BETWEEN 71000 AND 71999
                """);
            sql.execute(
                """
                INSERT INTO jobs.crawl_runs(started_at,finished_at,catalog_refreshed_at,notes)
                VALUES (now(),now(),now(),'same-openings')
                """);
          } catch (Exception ex) {
            throw new IllegalStateException(ex);
          }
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
    PROVIDERS.alertLink =
        email ->
            context
                .getBean(EmailAlerts.class)
                .offAddress(
                    context
                        .getBean(org.springframework.jdbc.core.JdbcTemplate.class)
                        .queryForObject(
                            "SELECT id FROM app.users WHERE email=?", Long.class, email));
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
    PROVIDERS.adminGallerySeed = galleryMode -> seedAdminGallery(context, galleryMode);
    var fixtureRead = context.getBean(Jobs.class).read;
    PROVIDERS.readJit = fixtureRead.queryForObject("SHOW jit", String.class);
    PROVIDERS.seedStatistics =
        fixtureRead.queryForObject(
            "SELECT count(*) FROM pg_class WHERE reltuples > 0 AND oid IN"
                + " ('jobs.jobs'::regclass, 'jobs.job_sources'::regclass)",
            String.class);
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
            context.getBean(Jobs.class).stats = null;
            PROVIDERS.mail.clear();
            PROVIDERS.mode = "valid";
          } finally {
            lock.unlock();
          }
        };
  }

  private static String gallerySha256(String value) {
    try {
      var digest = java.security.MessageDigest.getInstance("SHA-256");
      return java.util.HexFormat.of()
          .formatHex(digest.digest(value.getBytes(java.nio.charset.StandardCharsets.UTF_8)));
    } catch (Exception ex) {
      throw new IllegalStateException(ex);
    }
  }

  private static long insertGalleryUser(
      org.springframework.jdbc.core.JdbcTemplate db,
      Totp totp,
      java.sql.Timestamp now,
      String email,
      String username,
      String fullName,
      String secret) {
    db.update(
        """
        INSERT INTO app.users(
          email, email_verified_at, username, full_name, created_at, last_login_at,
          profile_prompt_ack_at)
        VALUES (?,?,?,?,?,?,?)
        """,
        email,
        now,
        username,
        fullName,
        now,
        now,
        now);
    long id = db.queryForObject("SELECT id FROM app.users WHERE email=?", Long.class, email);
    if (secret != null && !secret.isEmpty()) {
      db.update(
          "UPDATE app.users SET totp_secret_enc=?, totp_enabled_at=?, last_totp_step=-1"
              + " WHERE id=?",
          totp.encrypt(secret, "user:" + id),
          now,
          id);
    }
    return id;
  }

  private static Map<String, Object> seedAdminGallery(
      org.springframework.context.ConfigurableApplicationContext context, String mode) {
    var lock = REQUESTS.writeLock();
    lock.lock();
    try {
      var accounts = context.getBean(Accounts.class);
      var db = context.getBean(org.springframework.jdbc.core.JdbcTemplate.class);
      var totp = context.getBean(Totp.class);
      boolean cleanupMode = "cleanup".equals(mode);
      boolean emptyMode = "empty".equals(mode);
      boolean ownerNoTotp = "owner-no-totp".equals(mode);
      boolean unrecordedFailures = "unrecorded-failures".equals(mode);
      var out = new java.util.LinkedHashMap<String, Object>();

      accounts.transaction(
          () -> {
            CLOCK.offset.set(0);
            context.getBean(Jobs.class).stats = null;
            PROVIDERS.mail.clear();
            PROVIDERS.mode = "valid";
            db.execute(
                "TRUNCATE"
                    + " app.users,app.sessions,app.security_log,app.preauth,app.google_flows,app.auth_flows,app.username_claims,app.pending_recovery_codes,app.recovery_codes,app.email_codes,app.code_requests,app.password_attempts,app.factor_attempts,app.claim_attempts,app.erased_account_ip_attempts"
                    + " CONTINUE IDENTITY CASCADE");
            db.update("UPDATE jobs.admin_controls SET paused=false, reason=NULL, changed_by=NULL");
            db.update("DELETE FROM jobs.admin_settings");
            db.update("DELETE FROM jobs.admin_approvals");
            db.update("DELETE FROM jobs.admin_announcements");
            db.update("DELETE FROM jobs.admin_staff_invites");
            db.update("DELETE FROM jobs.admin_pilot_invites");
            db.update("DELETE FROM jobs.privacy_requests");
            db.update("DELETE FROM jobs.job_reports");
            db.update("DELETE FROM jobs.admin_suspensions");
            db.update("DELETE FROM jobs.admin_grants");
            db.update("DELETE FROM jobs.admin_sessions");
            db.update("DELETE FROM jobs.admin_backup_codes");
            db.update("DELETE FROM jobs.job_moderation");
            db.update("DELETE FROM jobs.apply_link_overrides");
            db.update("DELETE FROM jobs.board_quarantine");
            db.update("DELETE FROM jobs.staged_sources");
            if (cleanupMode) {
              try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"));
                  var st = c.createStatement()) {
                st.execute("DELETE FROM jobs.crawl_control_requests");
                st.execute("DELETE FROM jobs.crawl_run_boards");
                st.execute(
                    "DELETE FROM jobs.crawl_runs WHERE notes LIKE 'gallery-%'"
                        + " OR notes = 'admin-dashboard-fixture'");
                st.execute(
                    "UPDATE jobs.boards SET failing=false, consecutive_failures=0,"
                        + " last_error='', last_status='200'");
              } catch (Exception ex) {
                throw new IllegalStateException("gallery cleanup failed", ex);
              }
              return out;
            }

            var now = accounts.now();
            var instant = accounts.clock.instant();
            var ts1h = java.sql.Timestamp.from(instant.minus(java.time.Duration.ofHours(1)));
            var ts2d = java.sql.Timestamp.from(instant.minus(java.time.Duration.ofDays(2)));
            var ts15m = java.sql.Timestamp.from(instant.plus(java.time.Duration.ofMinutes(15)));
            var ts8h = java.sql.Timestamp.from(instant.plus(java.time.Duration.ofHours(8)));
            var ts12h = java.sql.Timestamp.from(instant.plus(java.time.Duration.ofHours(12)));
            var ts7d = java.sql.Timestamp.from(instant.plus(java.time.Duration.ofDays(7)));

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
                "Owner Account",
                now,
                now,
                now);
            String ownerSecret = ownerNoTotp ? "" : totp.secret();
            if (!ownerNoTotp) {
              db.update(
                  "UPDATE app.users SET totp_secret_enc=?, totp_enabled_at=?,"
                      + " last_totp_step=-1 WHERE id=?",
                  totp.encrypt(ownerSecret, "user:" + SyntheticOwner.ID),
                  now,
                  SyntheticOwner.ID);
            }
            ConsentFixture.accepted(accounts, SyntheticOwner.ID);
            String ownerToken = accounts.issueSession(SyntheticOwner.ID).token();

            String catalogSecret = totp.secret();
            long catalogId =
                insertGalleryUser(
                    db,
                    totp,
                    now,
                    "staff.catalog@example.test",
                    "staff.catalog",
                    "Priya Nair",
                    catalogSecret);
            db.update(
                "INSERT INTO jobs.admin_grants(account_id, roles, granted_by, granted_at)"
                    + " VALUES (?, string_to_array(?, ','), ?, ?)",
                catalogId,
                "catalog",
                SyntheticOwner.ID,
                now);
            ConsentFixture.accepted(accounts, catalogId);
            String catalogToken = accounts.issueSession(catalogId).token();

            String supportSecret = totp.secret();
            long supportId =
                insertGalleryUser(
                    db,
                    totp,
                    now,
                    "staff.support@example.test",
                    "staff.support",
                    "Rohan Kulkarni",
                    supportSecret);
            db.update(
                "INSERT INTO jobs.admin_grants(account_id, roles, granted_by, granted_at)"
                    + " VALUES (?, string_to_array(?, ','), ?, ?)",
                supportId,
                "support,privacy",
                SyntheticOwner.ID,
                now);
            ConsentFixture.accepted(accounts, supportId);
            String supportToken = accounts.issueSession(supportId).token();

            String inviteeSecret = totp.secret();
            long inviteeId =
                insertGalleryUser(
                    db,
                    totp,
                    now,
                    "invitee.staff@example.test",
                    "invitee.staff",
                    "Neha Sharma",
                    inviteeSecret);
            ConsentFixture.accepted(accounts, inviteeId);
            String inviteeToken = accounts.issueSession(inviteeId).token();
            String staffInviteToken = accounts.crypto.token();
            db.update(
                """
                INSERT INTO jobs.admin_staff_invites(
                  token_hash, email, roles, invited_by, expires_at)
                VALUES (?, ?, string_to_array(?, ','), ?, ?)
                """,
                Crypto.hash(staffInviteToken),
                "invitee.staff@example.test",
                "support,catalog",
                SyntheticOwner.ID,
                ts7d);

            String lookupSecret = totp.secret();
            long lookupId =
                insertGalleryUser(
                    db,
                    totp,
                    now,
                    "aarav.mehta@example.test",
                    "aarav.mehta",
                    "Aarav Mehta",
                    lookupSecret);

            if (!emptyMode && !ownerNoTotp && !unrecordedFailures) {
              String kavyaSecret = totp.secret();
              long kavyaId =
                  insertGalleryUser(
                      db,
                      totp,
                      ts1h,
                      "kavya.rao@example.test",
                      "kavya.rao",
                      "Kavya Rao",
                      kavyaSecret);
              String aaravProfileJson =
                  """
                  {
                    "basics": {
                      "name": "Aarav Mehta",
                      "headline": "Backend & Distributed Systems Engineer",
                      "city": "Bengaluru",
                      "contactEmail": "aarav.contact@example.test",
                      "phone": "+91-9811100222",
                      "links": [{"label": "GitHub", "url": "https://github.com/aarav-mehta"}]
                    },
                    "summary": "Builds low-latency Java and Go backend services for job indexing.",
                    "education": [{
                      "institute": "IIIT Delhi",
                      "degree": "B.Tech",
                      "branch": "CSE",
                      "start": "2020-08",
                      "end": "2024-05",
                      "expectedGraduation": false,
                      "grade": "8.9 CGPA",
                      "coursework": ["Distributed Systems", "Operating Systems", "Databases"]
                    }],
                    "experience": [{
                      "company": "Acme Payments",
                      "role": "Backend Engineer",
                      "type": "full_time",
                      "start": "2024-06",
                      "ongoing": true,
                      "location": "Bengaluru",
                      "workMode": "hybrid",
                      "skills": [
                        {"name": "Java", "custom": false, "group": "languages", "level": "advanced", "years": 2},
                        {"name": "Go", "custom": false, "group": "languages", "level": "intermediate", "years": 1}
                      ],
                      "bullets": [
                        "Cut p99 search API latency from 240 ms to 75 ms across 12M postings.",
                        "Built idempotent webhook consumers with PostgreSQL advisory locks."
                      ]
                    }],
                    "projects": [{
                      "title": "Naukri Feed Ranker",
                      "oneLiner": "Fast ATS job indexer and near-duplicate filter",
                      "role": "Lead builder",
                      "teamSize": 2,
                      "start": "2023-09",
                      "end": "2024-02",
                      "links": [{"label": "GitHub", "url": "https://github.com/aarav-mehta/ranker"}],
                      "skills": [{"name": "TypeScript", "custom": false, "group": "languages", "level": "intermediate", "years": 1}],
                      "bullets": ["Processed 40k job postings per hour with deterministic URL dedupe."]
                    }],
                    "skills": [
                      {"name": "Java", "custom": false, "group": "languages", "level": "advanced", "years": 3},
                      {"name": "Go", "custom": false, "group": "languages", "level": "intermediate", "years": 2},
                      {"name": "PostgreSQL", "custom": false, "group": "databases", "level": "advanced", "years": 3},
                      {"name": "TypeScript", "custom": false, "group": "languages", "level": "intermediate", "years": 2},
                      {"name": "Docker", "custom": false, "group": "cloud_devops", "level": "intermediate", "years": 2},
                      {"name": "Kubernetes", "custom": false, "group": "cloud_devops", "level": "beginner", "years": 1},
                      {"name": "Redis", "custom": false, "group": "databases", "level": "intermediate", "years": 2}
                    ],
                    "achievements": [{
                      "title": "Smart India Hackathon Finalist",
                      "issuer": "AICTE",
                      "date": "2023-11",
                      "description": "National finalist for civic transit routing.",
                      "link": "https://sih.gov.in"
                    }],
                    "certifications": [{
                      "title": "AWS Certified Developer",
                      "issuer": "Amazon Web Services",
                      "date": "2025-01",
                      "expiry": "2028-01",
                      "credentialId": "AWS-DEV-4091",
                      "description": "Associate developer certification.",
                      "link": "https://aws.amazon.com/certification/"
                    }],
                    "availability": {
                      "noticeDays": 30,
                      "earliestJoining": "2026-12-22",
                      "graduation": "2024-05"
                    },
                    "preferences": {
                      "roles": ["backend", "systems"],
                      "jobTypes": ["full_time"],
                      "workModes": ["remote", "hybrid"],
                      "locations": ["Bengaluru", "Delhi NCR"],
                      "relocate": true,
                      "remoteIndia": true,
                      "salaryMin": 1800000,
                      "salaryMax": 2600000,
                      "companyTypes": ["product", "startup"]
                    }
                  }
                  """;
              String kavyaProfileJson =
                  """
                  {
                    "basics": {
                      "name": "Kavya Rao",
                      "headline": "Frontend Engineer",
                      "city": "Hyderabad"
                    },
                    "summary": "Focuses on accessible TypeScript web interfaces.",
                    "skills": [
                      {"name": "TypeScript", "custom": false, "group": "languages", "level": "advanced", "years": 2},
                      {"name": "React", "custom": false, "group": "frameworks", "level": "advanced", "years": 2},
                      {"name": "Node.js", "custom": false, "group": "frameworks", "level": "intermediate", "years": 1}
                    ],
                    "preferences": {
                      "roles": ["frontend"],
                      "jobTypes": ["full_time"],
                      "workModes": ["remote"],
                      "locations": ["Hyderabad"],
                      "remoteIndia": true
                    }
                  }
                  """;
              db.update(
                  """
                  INSERT INTO app.profiles(user_id, version, document, updated_at)
                  VALUES (?, 1, CAST(? AS jsonb), ?), (?, 1, CAST(? AS jsonb), ?)
                  """,
                  lookupId,
                  aaravProfileJson,
                  ts1h,
                  kavyaId,
                  kavyaProfileJson,
                  ts2d);
              var zone = java.time.ZoneId.of("Asia/Kolkata");
              var today = java.time.LocalDate.now(zone);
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
              db.update(
                  """
                  INSERT INTO jobs.admin_sessions(
                    id, token_hash, account_id, regular_session_id, created_at, last_seen_at,
                    idle_expires_at, expires_at, step_up_until, device_label)
                  VALUES (?,?,?,?,?,?,?,?,?,?)
                  """,
                  java.util.UUID.randomUUID(),
                  Crypto.hash(accounts.crypto.token()),
                  SyntheticOwner.ID,
                  java.util.UUID.randomUUID(),
                  ts1h,
                  ts1h,
                  ts15m,
                  ts8h,
                  ts15m,
                  "Safari · macOS");
              db.update(
                  """
                  INSERT INTO jobs.admin_settings(key, value, reason, changed_by, changed_at)
                  VALUES
                    ('jobs_activity.enabled', 'true'::jsonb, 'Gallery initial setting', ?, ?),
                    ('digest.enabled', 'true'::jsonb, 'Gallery initial setting', ?, ?),
                    ('pilot.invite_only_signup', 'false'::jsonb, 'Gallery initial setting', ?, ?),
                    ('announcements.enabled', 'true'::jsonb, 'Gallery initial setting', ?, ?)
                  """,
                  SyntheticOwner.ID,
                  ts1h,
                  SyntheticOwner.ID,
                  ts1h,
                  SyntheticOwner.ID,
                  ts1h,
                  SyntheticOwner.ID,
                  ts1h);
            }

            long board1Id = 0;
            long board2Id = 0;
            long board3Id = 0;
            String b1Name = "PayPal";
            String b1Token = "ci-1";
            String b2Name = "Cisco";
            String b2Token = "ci-2";
            String b3Name = "BlackRock";
            String b3Token = "ci-3";
            long latestRunId = 0;
            try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"))) {
              try (var st = c.createStatement()) {
                var jobCheck = st.executeQuery("SELECT count(*) FROM jobs.jobs WHERE id = 9001");
                if (jobCheck.next() && jobCheck.getInt(1) == 0) JobSeed.seed(c);
                st.execute("DELETE FROM jobs.crawl_control_requests");
                st.execute("DELETE FROM jobs.crawl_run_boards");
                st.execute(
                    "DELETE FROM jobs.crawl_runs WHERE notes LIKE 'gallery-%'"
                        + " OR notes = 'admin-dashboard-fixture'");
                st.execute(
                    "UPDATE jobs.boards SET failing=false, consecutive_failures=0,"
                        + " last_error='', last_status='200'");
                var bRs =
                    st.executeQuery(
                        """
                        SELECT b.id, c.name, b.token FROM jobs.boards b
                        JOIN jobs.companies c ON c.id = b.company_id
                        WHERE b.token LIKE 'ci-%' ORDER BY b.id LIMIT 3
                        """);
                if (bRs.next()) {
                  board1Id = bRs.getLong(1);
                  b1Name = bRs.getString(2);
                  b1Token = bRs.getString(3);
                }
                if (bRs.next()) {
                  board2Id = bRs.getLong(1);
                  b2Name = bRs.getString(2);
                  b2Token = bRs.getString(3);
                }
                if (bRs.next()) {
                  board3Id = bRs.getLong(1);
                  b3Name = bRs.getString(2);
                  b3Token = bRs.getString(3);
                }
              }

              if (unrecordedFailures) {
                var rSql =
                    """
                    INSERT INTO jobs.crawl_runs(
                      started_at, finished_at, catalog_refreshed_at, boards_ok,
                      boards_not_modified, boards_failed, jobs_new, jobs_updated,
                      jobs_expired, partial, notes)
                    VALUES (?,?,?,?,?,?,?,?,?,?,?) RETURNING id
                    """;
                try (var rPs = c.prepareStatement(rSql)) {
                  var rStart =
                      java.sql.Timestamp.from(instant.minus(java.time.Duration.ofMinutes(28)));
                  rPs.setTimestamp(1, rStart);
                  rPs.setTimestamp(2, now);
                  rPs.setTimestamp(3, null);
                  rPs.setInt(4, 1000);
                  rPs.setInt(5, 62);
                  rPs.setInt(6, 1);
                  rPs.setInt(7, 123);
                  rPs.setInt(8, 192);
                  rPs.setInt(9, 67);
                  rPs.setBoolean(10, false);
                  rPs.setString(11, "gallery-unrecorded-failures");
                  try (var rRs = rPs.executeQuery()) {
                    rRs.next();
                    latestRunId = rRs.getLong(1);
                  }
                }
              } else if (!emptyMode && !ownerNoTotp && board3Id > 0) {
                var rSql =
                    """
                    INSERT INTO jobs.crawl_runs(
                      started_at, finished_at, catalog_refreshed_at, boards_ok,
                      boards_not_modified, boards_failed, jobs_new, jobs_updated,
                      jobs_expired, partial, notes)
                    VALUES (?,?,?,?,?,?,?,?,?,?,?) RETURNING id
                    """;
                var rbSql =
                    """
                    INSERT INTO jobs.crawl_run_boards(
                      run_id, company, platform, board, outcome, reason,
                      jobs_new, jobs_updated, jobs_closed)
                    VALUES (?,?,?,?,?,?,?,?,?)
                    """;
                try (var rPs = c.prepareStatement(rSql);
                    var rbPs = c.prepareStatement(rbSql)) {
                  long run2Id = 0;
                  var r2Start =
                      java.sql.Timestamp.from(instant.minus(java.time.Duration.ofHours(10)));
                  var r2End =
                      java.sql.Timestamp.from(instant.minus(java.time.Duration.ofMinutes(590)));
                  rPs.setTimestamp(1, r2Start);
                  rPs.setTimestamp(2, r2End);
                  rPs.setTimestamp(3, r2End);
                  rPs.setInt(4, 10);
                  rPs.setInt(5, 0);
                  rPs.setInt(6, 1);
                  rPs.setInt(7, 18);
                  rPs.setInt(8, 7);
                  rPs.setInt(9, 3);
                  rPs.setBoolean(10, false);
                  rPs.setString(11, "gallery-run-2");
                  try (var r2Rs = rPs.executeQuery()) {
                    r2Rs.next();
                    run2Id = r2Rs.getLong(1);
                  }
                  rbPs.setLong(1, run2Id);
                  rbPs.setString(2, b3Name);
                  rbPs.setString(3, "greenhouse");
                  rbPs.setString(4, b3Token);
                  rbPs.setString(5, "failed");
                  rbPs.setString(6, "HTTP 429 rate limited by upstream board");
                  rbPs.setInt(7, 0);
                  rbPs.setInt(8, 0);
                  rbPs.setInt(9, 0);
                  rbPs.executeUpdate();

                  var r1Start =
                      java.sql.Timestamp.from(instant.minus(java.time.Duration.ofMinutes(132)));
                  var r1End =
                      java.sql.Timestamp.from(instant.minus(java.time.Duration.ofMinutes(120)));
                  rPs.setTimestamp(1, r1Start);
                  rPs.setTimestamp(2, r1End);
                  rPs.setTimestamp(3, r1End);
                  rPs.setInt(4, 8);
                  rPs.setInt(5, 2);
                  rPs.setInt(6, 1);
                  rPs.setInt(7, 42);
                  rPs.setInt(8, 19);
                  rPs.setInt(9, 6);
                  rPs.setBoolean(10, true);
                  rPs.setString(11, "gallery-run-1");
                  try (var r1Rs = rPs.executeQuery()) {
                    r1Rs.next();
                    latestRunId = r1Rs.getLong(1);
                  }
                  rbPs.setLong(1, latestRunId);
                  rbPs.setString(2, b1Name);
                  rbPs.setString(3, "greenhouse");
                  rbPs.setString(4, b1Token);
                  rbPs.setString(5, "ok");
                  rbPs.setString(6, "");
                  rbPs.setInt(7, 24);
                  rbPs.setInt(8, 10);
                  rbPs.setInt(9, 2);
                  rbPs.executeUpdate();

                  rbPs.setLong(1, latestRunId);
                  rbPs.setString(2, b2Name);
                  rbPs.setString(3, "greenhouse");
                  rbPs.setString(4, b2Token);
                  rbPs.setString(5, "not_modified");
                  rbPs.setString(6, "");
                  rbPs.setInt(7, 0);
                  rbPs.setInt(8, 4);
                  rbPs.setInt(9, 1);
                  rbPs.executeUpdate();

                  rbPs.setLong(1, latestRunId);
                  rbPs.setString(2, b3Name);
                  rbPs.setString(3, "greenhouse");
                  rbPs.setString(4, b3Token);
                  rbPs.setString(5, "failed");
                  rbPs.setString(6, "HTTP 504 gateway timeout after 30s");
                  rbPs.setInt(7, 0);
                  rbPs.setInt(8, 0);
                  rbPs.setInt(9, 0);
                  rbPs.executeUpdate();
                }

                try (var uPs =
                    c.prepareStatement(
                        "UPDATE jobs.boards SET failing=true, consecutive_failures=2,"
                            + " last_status='504', last_error='HTTP 504 gateway timeout after"
                            + " 30s', last_run_at=? WHERE id=?")) {
                  uPs.setTimestamp(1, ts1h);
                  uPs.setLong(2, board3Id);
                  uPs.executeUpdate();
                }
                try (var cPs =
                    c.prepareStatement(
                        "INSERT INTO jobs.crawl_control_requests(request_type, status, board_id,"
                            + " reason) VALUES (?,?,?,?)")) {
                  cPs.setString(1, "retry_board");
                  cPs.setString(2, "queued");
                  cPs.setLong(3, board3Id);
                  cPs.setString(4, "Gallery fixture: retry board after upstream timeout");
                  cPs.executeUpdate();
                  cPs.setString(1, "retry_board");
                  cPs.setString(2, "done");
                  cPs.setLong(3, board1Id);
                  cPs.setString(4, "Gallery fixture: completed manual board refresh");
                  cPs.executeUpdate();
                }
              }
            } catch (Exception ex) {
              throw new IllegalStateException("gallery crawler seed failed", ex);
            }

            java.util.UUID approval1Id = java.util.UUID.randomUUID();
            java.util.UUID erasureId = java.util.UUID.randomUUID();
            if (!emptyMode && !ownerNoTotp && !unrecordedFailures && board2Id > 0) {
              db.update(
                  "INSERT INTO jobs.job_moderation(job_id, hidden, reason, changed_at)"
                      + " VALUES (9003, true, ?, ?)",
                  "Gallery fixture: duplicate repost removed from public feed",
                  ts1h);
              db.update(
                  """
                  INSERT INTO jobs.apply_link_overrides(
                    job_id, url, evidence_url, source_apply_url, needs_review, reason)
                  VALUES (9002, ?, ?, ?, true, ?)
                  """,
                  "https://careers.cisco.example/jobs/9002",
                  "https://cisco.example/careers",
                  "https://example.com/jobs/cisco",
                  "Gallery fixture: updated to direct employer ATS posting");
              db.update(
                  "INSERT INTO jobs.board_quarantine(board_id, active, reason, quarantined_at)"
                      + " VALUES (?, true, ?, ?)",
                  board2Id,
                  "Gallery fixture: board paused due to outdated closed listings",
                  ts1h);
              db.update(
                  """
                  INSERT INTO jobs.staged_sources(
                    id, company, domain, platform, token, evidence_url, status, reason)
                  OVERRIDING SYSTEM VALUE VALUES
                    (1, 'Stripe', 'stripe.com', 'greenhouse', 'gallery-stripe',
                     'https://stripe.com/jobs', 'staged',
                     'Gallery fixture: verified India engineering roles board'),
                    (2, 'Razorpay', 'razorpay.com', 'lever', 'gallery-razorpay',
                     'https://razorpay.com/jobs', 'submitted',
                     'Gallery fixture: submitted for owner review and enrollment')
                  """);
              db.update(
                  """
                  INSERT INTO jobs.job_reports(job_id, account_id, reason, note, status)
                  VALUES
                    (9002, ?, 'broken_link', 'Private reporter note must stay masked', 'open'),
                    (9004, ?, 'scam', 'Private reporter note must stay masked', 'open'),
                    (9003, ?, 'duplicate', NULL, 'resolved')
                  """,
                  lookupId,
                  lookupId,
                  lookupId);
              db.update(
                  """
                  INSERT INTO jobs.admin_pilot_invites(
                    token_hash, email, expires_at, created_by, used_at, used_by)
                  VALUES
                    (?, 'candidate.one@example.test', ?, ?, NULL, NULL),
                    (?, 'candidate.two@example.test', ?, ?, NULL, NULL),
                    (?, 'aarav.mehta@example.test', ?, ?, ?, ?)
                  """,
                  Crypto.hash("pilot-gal-1"),
                  ts7d,
                  supportId,
                  Crypto.hash("pilot-gal-2"),
                  ts7d,
                  SyntheticOwner.ID,
                  Crypto.hash("pilot-gal-3"),
                  ts7d,
                  SyntheticOwner.ID,
                  ts2d,
                  lookupId);

              String bulkPayload =
                  "{\"action\":\"hide\",\"targets\":[\"9001\",\"9004\"],"
                      + "\"reason\":\"Hide two outdated campus hiring listings\"}";
              String enrollPayload =
                  "{\"stagedSourceId\":2,\"company\":\"Razorpay\",\"domain\":\"razorpay.com\","
                      + "\"platform\":\"lever\",\"token\":\"gallery-razorpay\","
                      + "\"evidenceUrl\":\"https://razorpay.com/jobs\"}";
              java.util.UUID approval3Id = java.util.UUID.randomUUID();
              java.util.UUID priv1Id = java.util.UUID.randomUUID();
              String privPayload =
                  "{\"privacyRequestId\":\""
                      + priv1Id
                      + "\",\"accountId\":"
                      + lookupId
                      + ",\"requestType\":\"export\"}";
              String annPayload =
                  "{\"body\":\"Scheduled maintenance notice.\",\"linkPath\":\"/coverage\"}";
              db.update(
                  """
                  INSERT INTO jobs.admin_approvals(
                    id, type, payload, payload_sha256, status, proposed_by, expires_at,
                    decided_by, decided_at, decision_reason)
                  VALUES
                    (?, 'catalog_bulk_change', CAST(? AS jsonb), ?, 'pending', ?, ?,
                     NULL, NULL, NULL),
                    (?, 'board_enrollment', CAST(? AS jsonb), ?, 'pending', ?, ?,
                     NULL, NULL, NULL),
                    (?, 'privacy_request', CAST(? AS jsonb), ?, 'pending', ?, ?,
                     NULL, NULL, NULL),
                    (?, 'announcement', CAST(? AS jsonb), ?, 'approved', ?, ?,
                     ?, ?, 'Approved maintenance notice')
                  """,
                  approval1Id,
                  bulkPayload,
                  gallerySha256(bulkPayload),
                  catalogId,
                  ts7d,
                  java.util.UUID.randomUUID(),
                  enrollPayload,
                  gallerySha256(enrollPayload),
                  catalogId,
                  ts7d,
                  approval3Id,
                  privPayload,
                  gallerySha256(privPayload),
                  supportId,
                  ts7d,
                  java.util.UUID.randomUUID(),
                  annPayload,
                  gallerySha256(annPayload),
                  supportId,
                  ts7d,
                  SyntheticOwner.ID,
                  ts1h);
              db.update(
                  """
                  INSERT INTO jobs.privacy_requests(
                    id, account_id, type, channel, note, status, approval_id, recorded_by,
                    recorded_at, fulfilled_by, fulfilled_at)
                  VALUES
                    (?, ?, 'export', 'Support email', 'Private note masked',
                     'received', ?, ?, ?, NULL, NULL),
                    (?, ?, 'erasure', 'In-app request', 'Private note masked',
                     'approved', ?, ?, ?, NULL, NULL),
                    (?, ?, 'export', 'Support email', NULL,
                     'fulfilled', ?, ?, ?, ?, ?)
                  """,
                  priv1Id,
                  lookupId,
                  approval3Id,
                  supportId,
                  ts1h,
                  erasureId,
                  lookupId,
                  java.util.UUID.randomUUID(),
                  supportId,
                  ts1h,
                  java.util.UUID.randomUUID(),
                  lookupId,
                  java.util.UUID.randomUUID(),
                  supportId,
                  ts2d,
                  supportId,
                  ts1h);
              db.update(
                  """
                  INSERT INTO jobs.admin_announcements(
                    body, link_path, starts_at, ends_at, status, created_by, published_at)
                  VALUES
                    ('Scheduled maintenance tonight 23:00-23:30 IST. Saved jobs remain available.',
                     '/coverage', ?, ?, 'published', ?, ?),
                    ('Added 45 semiconductor and embedded systems teams across Bengaluru.',
                     '/jobs', NULL, NULL, 'draft', ?, NULL)
                  """,
                  ts1h,
                  ts12h,
                  supportId,
                  ts1h,
                  supportId);
              db.update(
                  """
                  INSERT INTO jobs.email_delivery_events(
                    account_id, type, provider_message_id, status, at)
                  VALUES
                    (?, 'verification', 'msg-gal-1', 'accepted', ?),
                    (?, 'digest', 'msg-gal-2', 'failed', ?)
                  """,
                  lookupId,
                  ts2d,
                  lookupId,
                  ts1h);
              db.update(
                  """
                  INSERT INTO jobs.admin_audit_events(
                    at, actor_account_id, actor_roles, action, target_type, target_id,
                    reason, summary, outcome, request_id)
                  VALUES
                    (?, ?, ARRAY[]::text[], 'controls.write', 'control', 'crawl_scheduled',
                     'Verified evening crawl window', '{}'::jsonb, 'ok', 'req-gal-1'),
                    (?, ?, ARRAY['catalog'], 'catalog.jobs.hide', 'job', '9003',
                     'Gallery fixture: duplicate repost removed', '{}'::jsonb, 'ok', 'req-gal-2'),
                    (?, ?, ARRAY['support'], 'accounts.lookup', 'account', ?,
                     'Verified user account delivery status', '{}'::jsonb, 'ok', 'req-gal-3'),
                    (?, ?, ARRAY['catalog'], 'catalog.boards.quarantine', 'board', ?,
                     'Paused board with closed postings', '{}'::jsonb, 'ok', 'req-gal-4'),
                    (?, ?, ARRAY['support'], 'privacy.record', 'privacy_request', ?,
                     'User requested an export of their account data by support email',
                     '{}'::jsonb, 'ok', 'req-gal-5')
                  """,
                  ts1h,
                  SyntheticOwner.ID,
                  now,
                  catalogId,
                  now,
                  supportId,
                  Long.toString(lookupId),
                  now,
                  catalogId,
                  Long.toString(board2Id),
                  ts1h,
                  supportId,
                  priv1Id.toString());
            }

            out.put("ownerToken", ownerToken);
            out.put("ownerSecret", ownerSecret);
            out.put("ownerId", SyntheticOwner.ID);
            out.put("catalogToken", catalogToken);
            out.put("catalogSecret", catalogSecret);
            out.put("catalogId", catalogId);
            out.put("supportToken", supportToken);
            out.put("supportSecret", supportSecret);
            out.put("supportId", supportId);
            out.put("inviteeToken", inviteeToken);
            out.put("inviteeSecret", inviteeSecret);
            out.put("inviteeId", inviteeId);
            out.put("staffInviteToken", staffInviteToken);
            out.put("lookupUserId", lookupId);
            out.put("sampleJobId", 9002L);
            out.put("hiddenJobId", 9003L);
            out.put("sampleBoardId", board1Id);
            out.put("quarantinedBoardId", board2Id);
            out.put("failedBoardId", board3Id);
            out.put("sampleRunId", latestRunId);
            out.put("sampleApprovalId", approval1Id.toString());
            out.put("erasureRequestId", erasureId.toString());
            out.put("clockEpoch", instant.getEpochSecond());
            return out;
          });
      if (cleanupMode) clearOutageCatalog(context);
      return out;
    } finally {
      lock.unlock();
    }
  }

  // A scheduler in this same JVM can hold the channel during fixture cleanup.
  // FileChannel.lock throws immediately for that overlap instead of waiting.
  private static java.nio.channels.FileLock cleanupLock(FileChannel channel) throws Exception {
    int attempt = 0;
    while (true) {
      try {
        return channel.lock();
      } catch (java.nio.channels.OverlappingFileLockException busy) {
        if (++attempt > 100) throw busy;
        Thread.sleep(50);
      }
    }
  }

  private static void clearOutageCatalog(
      org.springframework.context.ConfigurableApplicationContext context) {
    context.getBean(Jobs.class).stats = null;
    var outage = context.getBean(OutageCatalog.class);
    if (!outage.enabled || !Files.isDirectory(outage.directory)) {
      synchronized (outage) {
        outage.cached = null;
      }
      return;
    }
    var lockPath = outage.directory.resolve("refresh.lock");
    try (var channel =
        FileChannel.open(lockPath, Set.of(StandardOpenOption.CREATE, StandardOpenOption.WRITE))) {
      try (var fileLock = cleanupLock(channel)) {
        synchronized (outage) {
          outage.cached = null;
        }
        Files.deleteIfExists(outage.directory.resolve(OutageCatalog.FILE));
        Files.deleteIfExists(outage.directory.resolve("publication-fence"));
      }
    } catch (Exception ex) {
      throw new IllegalStateException("outage catalog cleanup failed", ex);
    }
  }
}
