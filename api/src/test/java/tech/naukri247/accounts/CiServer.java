package tech.naukri247.accounts;

import java.util.Map;
import org.springframework.boot.SpringApplication;
import org.springframework.context.annotation.*;

/** Launched only by the CI browser job using target/test-classes; no fake providers in production. */
public class CiServer {
    static class Fixtures {
        @Bean @Primary EmailSender recordingSender(){return PROVIDERS::send;}
    }
    static final FakeProviders PROVIDERS=new FakeProviders(8799);
    public static void main(String[] args){
        var app=new SpringApplication(Application.class,Fixtures.class);
        app.setDefaultProperties(Map.ofEntries(
            Map.entry("server.port","8788"),Map.entry("NAUKRI247_PUBLIC_ORIGIN","http://127.0.0.1:4173"),
            Map.entry("NAUKRI247_AUTH_PEPPER",java.util.UUID.randomUUID().toString()+java.util.UUID.randomUUID()),
            Map.entry("NAUKRI247_TOTP_KEY",java.util.Base64.getEncoder().encodeToString(new java.security.SecureRandom().generateSeed(32))),
            Map.entry("NAUKRI247_GOOGLE_CLIENT_ID","ci-client"),Map.entry("NAUKRI247_GOOGLE_CLIENT_SECRET","ci-only-generated-config"),
            Map.entry("NAUKRI247_GOOGLE_ISSUER",PROVIDERS.origin()),Map.entry("NAUKRI247_GOOGLE_AUTHORIZE",PROVIDERS.origin()+"/authorize"),
            Map.entry("NAUKRI247_GOOGLE_TOKEN",PROVIDERS.origin()+"/token"),Map.entry("NAUKRI247_GOOGLE_JWKS",PROVIDERS.origin()+"/jwks")));
        app.run(args);
    }
}
