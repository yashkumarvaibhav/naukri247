package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.nio.file.*;
import java.time.Clock;
import java.util.Base64;
import java.util.UUID;
import javax.sql.DataSource;
import org.springframework.beans.factory.config.BeanPostProcessor;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Primary;
import org.springframework.test.context.DynamicPropertyRegistry;
import org.springframework.test.context.DynamicPropertySource;
import tools.jackson.databind.JsonNode;

/** Both HTTP suites share one API pool within the six-connection CI role limit. */
@SpringBootTest(
    webEnvironment = SpringBootTest.WebEnvironment.RANDOM_PORT,
    classes = {Application.class, JobsIntegrationSupport.Fixtures.class})
abstract class JobsIntegrationSupport {
  static final AccountIntegrationTest.TestClock clock = new AccountIntegrationTest.TestClock();

  @org.junit.jupiter.api.BeforeAll
  static void grantDates() throws Exception {
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"))) {
      JobSeed.publicationAccess(c, true);
    }
  }

  @org.junit.jupiter.api.AfterAll
  static void revokeDates() throws Exception {
    try (var c = JobSeed.crawler(System.getenv("NAUKRI247_DATABASE_URL"))) {
      JobSeed.publicationAccess(c, false);
    }
  }

  static class Fixtures {
    @Bean
    @Primary
    Clock testClock() {
      return clock;
    }

    @Bean
    @Primary
    EmailSender quietSender() {
      return (email, code) -> EmailDeliveryLog.observe("accepted", null);
    }

    @Bean
    @Primary
    AlertPublisherIntegrationTest.FakeDigestSender fakeDigestSender() {
      return new AlertPublisherIntegrationTest.FakeDigestSender();
    }

    @Bean
    static BeanPostProcessor gatedDataSource() {
      return new BeanPostProcessor() {
        @Override
        public Object postProcessAfterInitialization(Object bean, String name) {
          return bean instanceof DataSource source ? SqlGate.watch(source) : bean;
        }
      };
    }
  }

  /**
   * Compares with answers recorded from d7387fd, the last commit without matching by meaning. Every
   * run leaves its own answers beside the test reports.
   */
  static void assertAsBeforeMeaning(String file, JsonNode answers) throws Exception {
    var reports = Files.createDirectories(Path.of("target/surefire-reports"));
    Files.writeString(reports.resolve(file), answers.toString());
    var recorded = Path.of("src/test/resources", file);
    assertTrue(Files.exists(recorded), "nothing recorded in " + recorded);
    var expected = Profiles.JSON.readTree(Files.readString(recorded));
    answers = Profiles.JSON.readTree(answers.toString());
    assertEquals(expected.size(), answers.size());
    for (int i = 0; i < expected.size(); i++)
      assertEquals(expected.get(i), answers.get(i), file + " " + i);
  }

  @DynamicPropertySource
  static void properties(DynamicPropertyRegistry p) {
    p.add(JobSeed.POOL_INIT, () -> JobSeed.JIT_OFF);
    p.add("NAUKRI247_AUTH_PEPPER", () -> UUID.randomUUID().toString() + UUID.randomUUID());
    p.add(
        "NAUKRI247_TOTP_KEY",
        () ->
            Base64.getEncoder().encodeToString(new java.security.SecureRandom().generateSeed(32)));
    p.add("NAUKRI247_PUBLIC_ORIGIN", () -> "https://naukri247.test");
  }
}
