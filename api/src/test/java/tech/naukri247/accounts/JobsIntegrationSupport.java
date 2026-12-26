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

  static volatile EmailSender mailDelegate;
  static volatile ResumeStorage resumeStorageDelegate;
  static volatile java.util.function.LongPredicate alertEntitlementRule;

  static class Fixtures {
    @Bean
    @Primary
    Clock testClock() {
      return clock;
    }

    @Bean
    @Primary
    EmailSender quietSender() {
      return new EmailSender() {
        @Override
        public void send(String email, String code) {
          var d = mailDelegate;
          if (d != null) d.send(email, code);
          else EmailDeliveryLog.observe("accepted", null);
        }

        @Override
        public void sendCode(String email, String purpose, String code) {
          var d = mailDelegate;
          if (d != null) d.sendCode(email, purpose, code);
          else EmailDeliveryLog.observe("accepted", null);
        }

        @Override
        public void sendMail(String email, Mail mail) {
          var d = mailDelegate;
          if (d != null) d.sendMail(email, mail);
          else EmailDeliveryLog.observe("accepted", null);
        }

        @Override
        public void sendMail(String email, Mail mail, String idempotencyKey) {
          var d = mailDelegate;
          if (d != null) d.sendMail(email, mail, idempotencyKey);
          else EmailDeliveryLog.observe("accepted", null);
        }

        @Override
        public AlertEmailSender.Outcome sendMailWithOutcome(
            String email, Mail mail, String idempotencyKey) {
          var d = mailDelegate;
          if (d != null) return d.sendMailWithOutcome(email, mail, idempotencyKey);
          EmailDeliveryLog.observe("accepted", null);
          return AlertEmailSender.Outcome.ACCEPTED;
        }
      };
    }

    @Bean
    @Primary
    ResumeStorage testResumeStorage() {
      ResumeStorage none = new ResumeStorage.None();
      return new ResumeStorage() {
        @Override
        public boolean enabled() {
          var d = resumeStorageDelegate;
          return d != null ? d.enabled() : none.enabled();
        }

        @Override
        public void put(String key, byte[] bytes, String type) {
          var d = resumeStorageDelegate;
          if (d != null) d.put(key, bytes, type);
          else none.put(key, bytes, type);
        }

        @Override
        public byte[] get(String key) {
          var d = resumeStorageDelegate;
          return d != null ? d.get(key) : none.get(key);
        }

        @Override
        public void delete(String key) {
          var d = resumeStorageDelegate;
          if (d != null) d.delete(key);
          else none.delete(key);
        }
      };
    }

    @Bean
    @Primary
    AlertEntitlement testAlertEntitlement() {
      return new AlertEntitlement() {
        @Override
        boolean mayReceiveAlert(long accountId) {
          var rule = alertEntitlementRule;
          return rule == null || rule.test(accountId);
        }
      };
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
