package tech.naukri247.accounts;

import java.time.Clock;
import java.util.Base64;
import java.util.UUID;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Primary;
import org.springframework.test.context.DynamicPropertyRegistry;
import org.springframework.test.context.DynamicPropertySource;

/** Both HTTP suites share one API pool within the six-connection CI role limit. */
@SpringBootTest(
    webEnvironment = SpringBootTest.WebEnvironment.RANDOM_PORT,
    classes = {Application.class, JobsIntegrationSupport.Fixtures.class})
abstract class JobsIntegrationSupport {
  static final AccountIntegrationTest.TestClock clock = new AccountIntegrationTest.TestClock();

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
