package tech.naukri247.accounts;

import java.util.Map;
import org.springframework.boot.SpringApplication;
import org.springframework.context.annotation.*;

/** Launched only by the CI browser job using target/test-classes; no fake providers in production. */
public class CiServer {
    @Configuration(proxyBeanMethods=false)
    static class Fixtures {
        @Bean @Primary EmailSender recordingSender(){return PROVIDERS::send;}
    }
    static final FakeProviders PROVIDERS=new FakeProviders(8799);
    public static void main(String[] args){
        var app=new SpringApplication(Application.class,Fixtures.class);
        app.setDefaultProperties(Map.of(
            "server.port","8788","NAUKRI247_PUBLIC_ORIGIN","http://127.0.0.1:4173",
            "NAUKRI247_AUTH_PEPPER",java.util.UUID.randomUUID().toString()+java.util.UUID.randomUUID(),
            "NAUKRI247_GOOGLE_CLIENT_ID","ci-client","NAUKRI247_GOOGLE_CLIENT_SECRET","ci-only-generated-config",
            "NAUKRI247_GOOGLE_ISSUER",PROVIDERS.origin(),"NAUKRI247_GOOGLE_AUTHORIZE",PROVIDERS.origin()+"/authorize",
            "NAUKRI247_GOOGLE_TOKEN",PROVIDERS.origin()+"/token","NAUKRI247_GOOGLE_JWKS",PROVIDERS.origin()+"/jwks"));
        app.run(args);
    }
}
