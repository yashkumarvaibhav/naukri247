package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;
import static org.mockito.Mockito.*;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.*;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.*;

import java.util.Properties;
import org.junit.jupiter.api.*;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.info.BuildProperties;
import org.springframework.boot.webmvc.test.autoconfigure.WebMvcTest;
import org.springframework.context.annotation.*;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.test.context.ActiveProfiles;
import org.springframework.test.context.bean.override.mockito.MockitoBean;
import org.springframework.test.web.servlet.MockMvc;

@WebMvcTest(
    value = HealthController.class,
    properties = {
      "NAUKRI247_AUTH_PEPPER=synthetic-production-test-pepper-000000",
      "NAUKRI247_TOTP_KEY=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
      "NAUKRI247_GATEWAY_KEY=synthetic-worker-gateway-key-000000000",
      "NAUKRI247_DATABASE_URL=jdbc:postgresql://127.0.0.1/test?sslmode=verify-full"
    })
@ActiveProfiles("production")
@Import({Security.class, Settings.class, GatewaySecurityTest.Build.class})
class GatewaySecurityTest {
  static final String KEY = "synthetic-worker-gateway-key-000000000";
  static final String SHA = "0123456789012345678901234567890123456789";

  @org.springframework.boot.test.context.TestConfiguration
  static class Build {
    @Bean
    BuildProperties buildProperties() {
      Properties p = new Properties();
      p.setProperty("sha", SHA);
      return new BuildProperties(p);
    }
  }

  @Autowired MockMvc mvc;
  @MockitoBean Accounts accounts;
  @MockitoBean JdbcTemplate database;

  @Test
  void refusesBeforeAccountsOrDatabaseAcrossAllApiPathsAndMethods() throws Exception {
    for (String path :
        new String[] {
          "/api",
          "/api/health",
          "/api/auth/bootstrap",
          "/api/auth/google/callback",
          "/api/profile",
          "/api/profile/catalog",
          "/api/profile/visibility",
          "/api/public/profiles/alice",
          "/api/public/profiles/alice/resume",
          "/api/account/sessions",
          "/api/jobs",
          "/api/matching/jobs",
          "/api/jobs/9001",
          "/api/jobs/9001/preview",
          "/api/jobs/outage/catalog",
          "/api/stats",
          "/api/coverage",
          "/api/admin/overview",
          "/api/unknown"
        }) {
      for (String key : new String[] {"", "wrong"}) {
        var request = get(path);
        if (!key.isEmpty()) request.header("X-Naukri247-Gateway", key);
        mvc.perform(request)
            .andExpect(status().isForbidden())
            .andExpect(content().json("{\"code\":\"gateway_required\"}"));
      }
      for (String method : new String[] {"POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"})
        mvc.perform(request(org.springframework.http.HttpMethod.valueOf(method), path))
            .andExpect(status().isForbidden());
    }
    mvc.perform(get("/api/health").header("X-Naukri247-Gateway", KEY, KEY))
        .andExpect(status().isForbidden());
    verifyNoInteractions(accounts, database);
  }

  @Test
  void healthRevealsOnlyShaAndReachabilityAndDoesNotUseAccounts() throws Exception {
    when(database.queryForObject("SELECT 1", Integer.class)).thenReturn(1);
    mvc.perform(get("/api/health").header("X-Naukri247-Gateway", KEY))
        .andExpect(status().isOk())
        .andExpect(header().string("Cache-Control", "private, no-store"))
        .andExpect(
            content()
                .json(
                    "{\"sha\":\"" + SHA + "\",\"databaseReachable\":true}",
                    org.springframework.test.json.JsonCompareMode.STRICT));
    when(database.queryForObject("SELECT 1", Integer.class))
        .thenThrow(new IllegalStateException("must never escape"));
    mvc.perform(get("/api/health").header("X-Naukri247-Gateway", KEY))
        .andExpect(status().isServiceUnavailable())
        .andExpect(
            content()
                .json(
                    "{\"sha\":\"" + SHA + "\",\"databaseReachable\":false}",
                    org.springframework.test.json.JsonCompareMode.STRICT));
    verifyNoInteractions(accounts);
  }

  @Test
  void correctKeyReachesRoutingAcrossApiRoutes() throws Exception {
    for (String path :
        new String[] {
          "/api",
          "/api/auth/bootstrap",
          "/api/auth/google/callback",
          "/api/profile",
          "/api/profile/catalog",
          "/api/profile/visibility",
          "/api/public/profiles/alice",
          "/api/public/profiles/alice/resume",
          "/api/account/sessions",
          "/api/jobs",
          "/api/matching/jobs",
          "/api/jobs/9001",
          "/api/jobs/9001/preview",
          "/api/jobs/outage/catalog",
          "/api/admin/overview",
          "/api/unknown"
        }) {
      // This MVC slice has only the health controller. Other routes reach routing (404),
      // proving the gateway admitted them instead of invoking account logic in this test.
      mvc.perform(get(path).header("X-Naukri247-Gateway", KEY)).andExpect(status().isNotFound());
    }
    verifyNoInteractions(accounts, database);
  }

  @Autowired org.springframework.core.env.Environment environment;

  @Test
  void productionPoolUsesTheJreVerifyingTrustFactory() throws Exception {
    assertEquals(
        "verify-full",
        environment.getRequiredProperty("spring.datasource.hikari.data-source-properties.sslmode"));
    String factory =
        environment.getRequiredProperty(
            "spring.datasource.hikari.data-source-properties.sslfactory");
    assertEquals("org.postgresql.ssl.DefaultJavaSSLFactory", factory);
    assertNotNull(Class.forName(factory).asSubclass(javax.net.ssl.SSLSocketFactory.class));
  }

  @Test
  void productionRequiresKeyAndTlsWhileDevelopmentRemainsUsable() {
    var env =
        new org.springframework.mock.env.MockEnvironment()
            .withProperty("NAUKRI247_AUTH_PEPPER", "synthetic-test-pepper-000000000000000")
            .withProperty("NAUKRI247_TOTP_KEY", "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=");
    assertFalse(new Settings(env).production);
    var req = new org.springframework.mock.web.MockHttpServletRequest("GET", "/api/profile");
    assertTrue(Gateway.allowed(req, false, ""));
    env.setActiveProfiles("production");
    assertThrows(IllegalStateException.class, () -> new Settings(env));
    env.setProperty("NAUKRI247_GATEWAY_KEY", KEY);
    env.setProperty("NAUKRI247_DATABASE_URL", "jdbc:postgresql://127.0.0.1/test");
    assertThrows(IllegalStateException.class, () -> new Settings(env));
    env.setProperty(
        "NAUKRI247_DATABASE_URL",
        "jdbc:postgresql://127.0.0.1/test?sslmode=require&sslmode=disable");
    assertThrows(IllegalStateException.class, () -> new Settings(env));
    env.setProperty(
        "NAUKRI247_DATABASE_URL", "jdbc:postgresql://127.0.0.1/test?sslmode=verify-full");
    assertTrue(new Settings(env).production);
    env.setProperty("NAUKRI247_DATABASE_URL", "jdbc:postgresql://127.0.0.1/test?sslmode=require");
    assertThrows(IllegalStateException.class, () -> new Settings(env));
    env.setProperty(
        "NAUKRI247_DATABASE_URL",
        "jdbc:postgresql://127.0.0.1/test?sslmode=verify-full&sslfactory=org.postgresql.ssl.NonValidatingFactory");
    assertThrows(IllegalStateException.class, () -> new Settings(env));
    env.setProperty(
        "NAUKRI247_DATABASE_URL",
        "jdbc:postgresql://127.0.0.1/test?sslmode=verify-full&sslhostnameverifier=unsafe");
    assertThrows(IllegalStateException.class, () -> new Settings(env));
  }
}
