package tech.naukri247.accounts;

import org.junit.jupiter.api.*;
import static org.junit.jupiter.api.Assertions.*;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.test.web.server.LocalServerPort;
import org.springframework.test.context.DynamicPropertyRegistry;
import org.springframework.test.context.DynamicPropertySource;
import org.springframework.context.annotation.*;
import org.springframework.jdbc.core.JdbcTemplate;
import java.net.*;
import java.net.http.*;
import java.time.*;
import java.util.*;
import java.util.concurrent.*;
import com.nimbusds.jose.util.JSONObjectUtils;

@SpringBootTest(webEnvironment=SpringBootTest.WebEnvironment.RANDOM_PORT,classes={Application.class,AccountIntegrationTest.Fixtures.class})
class AccountIntegrationTest {
    static final FakeProviders provider=new FakeProviders(0);
    static final TestClock clock=new TestClock();
    static class Fixtures {
        @Bean @Primary Clock testClock(){return clock;}
        @Bean @Primary EmailSender fakeSender(){return provider::send;}
    }
    @DynamicPropertySource static void properties(DynamicPropertyRegistry p){
        p.add("NAUKRI247_AUTH_PEPPER",()->UUID.randomUUID().toString()+UUID.randomUUID());
        p.add("NAUKRI247_PUBLIC_ORIGIN",()->"https://naukri247.test");
        p.add("NAUKRI247_GOOGLE_CLIENT_ID",()->"ci-client");p.add("NAUKRI247_GOOGLE_CLIENT_SECRET",()->"ci-only-generated-config");
        p.add("NAUKRI247_GOOGLE_ISSUER",provider::origin);p.add("NAUKRI247_GOOGLE_AUTHORIZE",()->provider.origin()+"/authorize");
        p.add("NAUKRI247_GOOGLE_TOKEN",()->provider.origin()+"/token");p.add("NAUKRI247_GOOGLE_JWKS",()->provider.origin()+"/jwks");
    }
    @LocalServerPort int port;
    @Autowired Accounts accounts;
    @Autowired JdbcTemplate db;
    @Autowired Settings settings;
    final HttpClient http=HttpClient.newBuilder().followRedirects(HttpClient.Redirect.NEVER).build();
    @BeforeEach void reset(){db.execute("TRUNCATE app.security_log,app.sessions,app.users,app.email_codes,app.code_requests,app.google_flows,app.preauth RESTART IDENTITY CASCADE");clock.reset();provider.mail.clear();provider.failMail.set(false);provider.email="google@example.test";provider.sub="stable-sub";provider.mode="valid";}
    @AfterAll static void close(){provider.close();}
    static class TestClock extends Clock {volatile Instant instant=Instant.now();void reset(){instant=Instant.now();}void advance(Duration d){instant=instant.plus(d);}public Instant instant(){return instant;}public ZoneId getZone(){return ZoneOffset.UTC;}public Clock withZone(ZoneId zone){return this;}}
    class Browser {
        String preauth,session,csrf;
        HttpResponse<String> call(String method,String path,Object body){return call(method,path,body,"https://naukri247.test",csrf,"");}
        HttpResponse<String> call(String method,String path,Object body,String origin,String csrfOverride,String extra){
            var b=HttpRequest.newBuilder(URI.create("http://127.0.0.1:"+port+path)).timeout(Duration.ofSeconds(20));
            var cookies=new ArrayList<String>();if(preauth!=null)cookies.add("__Host-naukri247_preauth="+preauth);if(session!=null)cookies.add("__Host-naukri247_session="+session);
            if(!cookies.isEmpty())b.header("Cookie",String.join("; ",cookies));
            if(origin!=null)b.header("Origin",origin);if(csrfOverride!=null)b.header("X-CSRF-Token",csrfOverride);
            b.header("Content-Type","application/json");if(!extra.isBlank())b.header("X-Forwarded-For",extra);
            b.method(method,body==null?HttpRequest.BodyPublishers.noBody():HttpRequest.BodyPublishers.ofString(JSONObjectUtils.toJSONString((Map<String,Object>)body)));
            try {var r=http.send(b.build(),HttpResponse.BodyHandlers.ofString());for(String cookie:r.headers().allValues("set-cookie")){String first=cookie.split(";",2)[0];String[] p=first.split("=",2);if(p[0].endsWith("_preauth"))preauth=p[1];if(p[0].endsWith("_session"))session=p[1].isEmpty()?null:p[1];}return r;}catch(Exception e){throw new AssertionError(e);}
        }
        Map<String,Object> json(HttpResponse<String> r){try{return JSONObjectUtils.parse(r.body());}catch(Exception e){throw new AssertionError(r.body());}}
        void boot(){var r=call("GET","/api/auth/bootstrap",null);assertEquals(200,r.statusCode());csrf=(String)json(r).get("csrf");}
        void login(String email){boot();assertEquals(200,call("POST","/api/auth/email/request",Map.of("email",email)).statusCode());var r=call("POST","/api/auth/email/verify",Map.of("email",email,"code",provider.mail.get(email)));assertEquals(200,r.statusCode(),r.body());csrf=(String)json(r).get("csrf");}
        void username(String name){assertEquals(200,call("POST","/api/account/username",Map.of("username",name)).statusCode());}
        String[] authorization(){boot();var start=call("POST","/api/auth/google/start",Map.of());assertEquals(200,start.statusCode(),start.body());try{var auth=http.send(HttpRequest.newBuilder(URI.create((String)json(start).get("url"))).GET().build(),HttpResponse.BodyHandlers.ofString());var params=FakeProviders.params(URI.create(auth.headers().firstValue("location").orElseThrow()).getRawQuery());return new String[]{params.get("state"),params.get("code")};}catch(Exception e){throw new AssertionError(e);}}
        HttpResponse<String> callback(String[] auth){return call("GET","/api/auth/google/callback?state="+auth[0]+"&code="+auth[1],null);}
    }
    @Test void migrationsAndCookieAuthorityAndCsrf(){
        assertEquals(1,db.queryForObject("SELECT count(*) FROM app.flyway_schema_history WHERE success AND type='SQL'",Integer.class));
        Browser b=new Browser();b.boot();assertNotNull(b.preauth);
        assertEquals(403,b.call("POST","/api/auth/email/request",Map.of("email","a@example.test"),"https://evil.test",b.csrf,"").statusCode());
        assertEquals(403,b.call("POST","/api/auth/email/request",Map.of("email","a@example.test"),"https://naukri247.test","forged","").statusCode());
        assertEquals(403,b.call("POST","/api/auth/google/start",Map.of(),null,b.csrf,"").statusCode());
        b.session="arbitrary";assertEquals(401,b.call("GET","/api/auth/me",null).statusCode());
        assertEquals(0,db.queryForObject("SELECT count(*) FROM app.code_requests",Integer.class));
        b.session=null;b.login("a@example.test");
        var me=b.call("GET","/api/auth/me",null);String cookie=me.headers().firstValue("set-cookie").orElseThrow();
        assertTrue(cookie.contains("Secure")&&cookie.contains("HttpOnly")&&cookie.contains("SameSite=Lax")&&cookie.contains("Max-Age=2592000"));
        assertEquals(403,b.call("POST","/api/auth/signout",Map.of(),"https://naukri247.test","wrong","").statusCode());
        assertEquals(403,b.call("POST","/api/account/username",Map.of("username","forged"),"https://evil.test",b.csrf,"").statusCode());
        assertEquals(403,b.call("DELETE","/api/account/sessions/"+UUID.randomUUID(),Map.of(),"https://naukri247.test","wrong","").statusCode());
    }
    @Test void normalizedEmailRequiredUsernameSuggestionsAndImmutable(){
        Browser b=new Browser();b.boot();assertEquals(200,b.call("POST","/api/auth/email/request",Map.of("email","  YASH@Example.Test ")).statusCode());
        var r=b.call("POST","/api/auth/email/verify",Map.of("email","yash@example.test","code",provider.mail.get("yash@example.test")));assertEquals(200,r.statusCode());b.csrf=(String)b.json(r).get("csrf");
        assertEquals(true,b.json(r).get("onboarding"));assertEquals(409,b.call("GET","/api/account/sessions",null).statusCode());
        for(String bad:List.of("ab","UPPER","admin","a/b","a".repeat(31)))assertEquals(400,b.call("POST","/api/account/username",Map.of("username",bad)).statusCode(),bad);
        assertEquals(true,b.json(b.call("GET","/api/account/username?name=yash.vaibhav",null)).get("available"));
        b.username("yash.vaibhav");assertEquals(409,b.call("POST","/api/account/username",Map.of("username","other.name")).statusCode());
        assertThrows(Exception.class,()->db.update("UPDATE app.users SET username='different'"));
        assertEquals(false,b.json(b.call("GET","/api/account/username?name=yash.vaibhav",null)).get("available"));
    }
    @Test void emailCooldownRollingLimitsAndForwardedHeadersAreIgnored(){
        Browser b=new Browser();b.boot();String email="limit@example.test";
        for(int i=0;i<5;i++){assertEquals(200,b.call("POST","/api/auth/email/request",Map.of("email",email)).statusCode());assertEquals(429,b.call("POST","/api/auth/email/request",Map.of("email",email)).statusCode());clock.advance(Duration.ofSeconds(61));}
        assertEquals(429,b.call("POST","/api/auth/email/request",Map.of("email","other@example.test"),"https://naukri247.test",b.csrf,"8.8.8.8").statusCode());
        assertEquals(429,accounts.requestCode(email,"different-trusted-ip").status()); // independent email cap
        clock.advance(Duration.ofHours(1));b.boot();assertEquals(200,b.call("POST","/api/auth/email/request",Map.of("email",email)).statusCode());
    }
    @Test void codeAttemptsDurableResendOneUseExpiryAndNoPlaintext(){
        Browser b=new Browser();b.boot();String email="code@example.test";
        assertEquals(200,b.call("POST","/api/auth/email/request",Map.of("email",email)).statusCode());String original=provider.mail.get(email);
        assertNotEquals(original,db.queryForObject("SELECT code_hash FROM app.email_codes",String.class));
        for(int i=4;i>=0;i--){String wrong=original.equals("000000")?"000001":"000000";var r=b.call("POST","/api/auth/email/verify",Map.of("email",email,"code",wrong));assertEquals(400,r.statusCode());assertEquals(i,((Number)b.json(r).get("triesLeft")).intValue());}
        assertEquals(400,b.call("POST","/api/auth/email/verify",Map.of("email",email,"code",original)).statusCode());
        assertEquals(5,db.queryForObject("SELECT attempts FROM app.email_codes",Integer.class));
        clock.advance(Duration.ofSeconds(61));assertEquals(200,b.call("POST","/api/auth/email/request",Map.of("email",email)).statusCode());
        clock.advance(Duration.ofMinutes(10));assertEquals("code_expired",b.json(b.call("POST","/api/auth/email/verify",Map.of("email",email,"code",provider.mail.get(email)))).get("code"));
        b.boot();assertEquals(200,b.call("POST","/api/auth/email/request",Map.of("email",email)).statusCode());
        String fresh=provider.mail.get(email);var accepted=b.call("POST","/api/auth/email/verify",Map.of("email",email,"code",fresh));assertEquals(200,accepted.statusCode());b.csrf=(String)b.json(accepted).get("csrf");
        assertEquals(400,b.call("POST","/api/auth/email/verify",Map.of("email",email,"code",fresh)).statusCode());
        assertEquals(1,db.queryForObject("SELECT count(*) FROM app.sessions",Integer.class));
    }
    @Test void sendFailureConsumesLimitAndCannotVerify(){
        provider.failMail.set(true);Browser b=new Browser();b.boot();var r=b.call("POST","/api/auth/email/request",Map.of("email","fail@example.test"));assertEquals(503,r.statusCode());
        assertEquals("failed",db.queryForObject("SELECT state FROM app.email_codes",String.class));assertEquals(1,db.queryForObject("SELECT count(*) FROM app.code_requests",Integer.class));
        assertEquals(429,b.call("POST","/api/auth/email/request",Map.of("email","fail@example.test")).statusCode());
        assertEquals(400,b.call("POST","/api/auth/email/verify",Map.of("email","fail@example.test","code","000000")).statusCode());
    }
    @Test void slidingExpiryStatusSignoutAndOwnership(){
        Browser a=new Browser();a.login("owner@example.test");a.username("owner");
        String aToken=a.session;clock.advance(Duration.ofDays(29));a.boot();
        Instant expires=db.queryForObject("SELECT expires_at FROM app.sessions WHERE token_hash=?",java.sql.Timestamp.class,Crypto.hash(aToken)).toInstant();assertEquals(clock.instant().plus(Duration.ofDays(30)).getEpochSecond(),expires.getEpochSecond());
        Browser b=new Browser();b.login("other@example.test");b.username("other");
        String otherId=db.queryForObject("SELECT id FROM app.sessions WHERE token_hash=?",UUID.class,Crypto.hash(b.session)).toString();
        assertFalse(a.call("GET","/api/account/sessions",null).body().contains(otherId));
        assertEquals(200,a.call("DELETE","/api/account/sessions/"+otherId,Map.of()).statusCode());assertEquals(200,b.call("GET","/api/auth/me",null).statusCode());
        db.update("UPDATE app.users SET status='locked' WHERE email='owner@example.test'");assertEquals(403,a.call("GET","/api/auth/me",null).statusCode());
        db.update("UPDATE app.users SET status='deleting' WHERE email='owner@example.test'");assertEquals(403,a.call("GET","/api/auth/me",null).statusCode());
        db.update("UPDATE app.users SET status='active' WHERE email='owner@example.test'");
        assertEquals(200,a.call("POST","/api/auth/signout",Map.of()).statusCode());a.session=aToken;assertEquals(401,a.call("GET","/api/auth/me",null).statusCode());
        clock.advance(Duration.ofDays(31));assertEquals(401,b.call("GET","/api/auth/me",null).statusCode());
    }
    @Test void googleRealExchangePkceLinkingAndReplay(){
        Browser b=new Browser();b.login("google@example.test");String[] auth=b.authorization();int before=provider.exchanges.get();
        assertEquals("/accounts",b.callback(auth).headers().firstValue("location").orElseThrow());assertTrue(b.callback(auth).headers().firstValue("location").orElseThrow().contains("notice="));
        assertEquals(before+1,provider.exchanges.get());b.boot();assertEquals(true,b.json(b.call("GET","/api/auth/me",null)).get("googleLinked"));
        assertEquals(1,db.queryForObject("SELECT count(*) FROM app.users",Integer.class));assertEquals("stable-sub",db.queryForObject("SELECT google_sub FROM app.users",String.class));
        assertEquals(0,db.queryForObject("SELECT count(*) FROM app.google_flows",Integer.class));
    }
    @Test void googleRejectsSignatureIssuerAudienceExpiryNonceUnverifiedUnsignedAndMissingExpiry(){
        for(String mode:List.of("signature","issuer","audience","expired","nonce","unverified","unsigned","noexpiry")){
            provider.mode=mode;Browser b=new Browser();String[] auth=b.authorization();var r=b.callback(auth);assertTrue(r.headers().firstValue("location").orElseThrow().contains("notice="),mode);assertNull(b.session,mode);
        }
        assertEquals(0,db.queryForObject("SELECT count(*) FROM app.users",Integer.class));
    }
    @Test void googleStateCookieExpiryAndIdentityConflict(){
        Browser a=new Browser();String[] auth=a.authorization();Browser b=new Browser();b.boot();assertTrue(b.callback(auth).headers().firstValue("location").orElseThrow().contains("notice="));
        String saved=auth[0];auth[0]=Crypto.hash("wrong-state");assertTrue(a.callback(auth).headers().firstValue("location").orElseThrow().contains("notice="));auth[0]=saved;
        clock.advance(Duration.ofMinutes(11));assertTrue(a.callback(auth).headers().firstValue("location").orElseThrow().contains("notice="));
        clock.reset();a=new Browser();assertEquals("/accounts",a.callback(a.authorization()).headers().firstValue("location").orElseThrow());
        provider.email="different@example.test";Browser c=new Browser();assertTrue(c.callback(c.authorization()).headers().firstValue("location").orElseThrow().contains("notice="));
        assertEquals(1,db.queryForObject("SELECT count(*) FROM app.users",Integer.class));
        provider.email="google@example.test";provider.sub="different-sub";Browser d=new Browser();assertTrue(d.callback(d.authorization()).headers().firstValue("location").orElseThrow().contains("notice="));
    }
    <T> List<T> race(java.util.function.Supplier<T> work,int count)throws Exception{
        try(var pool=Executors.newVirtualThreadPerTaskExecutor()){var start=new CountDownLatch(1);var futures=new ArrayList<Future<T>>();for(int i=0;i<count;i++)futures.add(pool.submit(()->{start.await();return work.get();}));start.countDown();var results=new ArrayList<T>();for(var future:futures)results.add(future.get(30,TimeUnit.SECONDS));return results;}
    }
    @Test void concurrentRequestsAndVerifyAndFailedAttemptsAreAtomic()throws Exception{
        var requested=race(()->accounts.requestCode("race@example.test","same-ip").status(),8);assertEquals(1,requested.stream().filter(s->s==200).count());assertEquals(1,db.queryForObject("SELECT count(*) FROM app.code_requests",Integer.class));
        String code=provider.mail.get("race@example.test");String wrong=code.equals("000000")?"000001":"000000";
        race(()->accounts.verifyCode("race@example.test",wrong).status(),10);assertEquals(5,db.queryForObject("SELECT attempts FROM app.email_codes",Integer.class));
        clock.advance(Duration.ofSeconds(61));accounts.requestCode("race@example.test","same-ip");String fresh=provider.mail.get("race@example.test");
        var verified=race(()->accounts.verifyCode("race@example.test",fresh).status(),8);assertEquals(1,verified.stream().filter(s->s==200).count());assertEquals(1,db.queryForObject("SELECT count(*) FROM app.users",Integer.class));
    }
    @Test void concurrentGoogleEmailLinkAndUsernameCollision()throws Exception{
        accounts.requestCode("google@example.test","same-ip");String code=provider.mail.get("google@example.test");Browser google=new Browser();String[] auth=google.authorization();
        try(var pool=Executors.newVirtualThreadPerTaskExecutor()){
            var f1=pool.submit(()->accounts.verifyCode("google@example.test",code));var f2=pool.submit(()->google.callback(auth));assertEquals(200,f1.get().status());assertEquals("/accounts",f2.get().headers().firstValue("location").orElseThrow());
        }
        assertEquals(1,db.queryForObject("SELECT count(*) FROM app.users",Integer.class));assertEquals(2,db.queryForObject("SELECT count(*) FROM app.sessions",Integer.class));
        Browser other=new Browser();other.login("second@example.test");var me=google.call("GET","/api/auth/me",null);google.csrf=(String)google.json(me).get("csrf");
        try(var pool=Executors.newVirtualThreadPerTaskExecutor()){
            var f1=pool.submit(()->google.call("POST","/api/account/username",Map.of("username","same.name")).statusCode());var f2=pool.submit(()->other.call("POST","/api/account/username",Map.of("username","same.name")).statusCode());var values=List.of(f1.get(),f2.get());assertTrue(values.contains(200)&&values.contains(409),values.toString());
        }
        assertEquals(1,db.queryForObject("SELECT count(*) FROM app.users WHERE username='same.name'",Integer.class));
    }
    @Test void exactCooldownExpiryAndRollingHourBoundaries(){
        String email="boundaries@example.test";
        assertEquals(200,accounts.requestCode(email,"boundary-ip").status());
        clock.advance(Duration.ofSeconds(59));assertEquals(429,accounts.requestCode(email,"boundary-ip").status());
        clock.advance(Duration.ofSeconds(1));assertEquals(200,accounts.requestCode(email,"boundary-ip").status());
        for(int n=0;n<3;n++){clock.advance(Duration.ofSeconds(60));assertEquals(200,accounts.requestCode(email,"boundary-ip").status());}
        clock.advance(Duration.ofSeconds(60));assertEquals(429,accounts.requestCode(email,"boundary-ip").status());
        clock.advance(Duration.ofSeconds(3300));assertEquals(200,accounts.requestCode(email,"boundary-ip").status());
        String code=provider.mail.get(email);clock.advance(Duration.ofMinutes(10));assertEquals("code_expired",accounts.verifyCode(email,code).body().get("code"));
    }
    @Test void concurrentDistinctEmailRequestsShareIpLimit()throws Exception{
        var sequence=new java.util.concurrent.atomic.AtomicInteger();
        var outcomes=race(()->accounts.requestCode("ip"+sequence.incrementAndGet()+"@example.test","one-ip").status(),12);
        assertEquals(5,outcomes.stream().filter(v->v==200).count());
        assertEquals(5,db.queryForObject("SELECT count(*) FROM app.code_requests",Integer.class));
    }
    @Test void lockedAndDeletingSigninsNeverCreateSessionsAndConsumeVerification(){
        Browser existing=new Browser();existing.login("locked@example.test");
        for(String status:List.of("locked","deleting")){
            db.update("UPDATE app.users SET status=? WHERE email='locked@example.test'",status);
            clock.advance(Duration.ofSeconds(60));assertEquals(200,accounts.requestCode("locked@example.test","separate-ip").status());
            String code=provider.mail.get("locked@example.test");assertEquals(403,accounts.verifyCode("locked@example.test",code).status());
            assertEquals("used",db.queryForObject("SELECT state FROM app.email_codes WHERE email='locked@example.test'",String.class));
            provider.email="locked@example.test";Browser google=new Browser();assertTrue(google.callback(google.authorization()).headers().firstValue("location").orElseThrow().contains("notice="));assertNull(google.session);
        }
        assertEquals(1,db.queryForObject("SELECT count(*) FROM app.sessions",Integer.class));
    }
    @Test void failedSessionTransactionCannotRefundConsumedVerification(){
        String email="commit@example.test";accounts.requestCode(email,"commit-ip");String code=provider.mail.get(email);
        db.execute("CREATE FUNCTION app.test_fail_session() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'test-only session failure'; END $$");
        db.execute("CREATE TRIGGER test_fail_session BEFORE INSERT ON app.sessions FOR EACH ROW EXECUTE FUNCTION app.test_fail_session()");
        try {assertThrows(Exception.class,()->accounts.verifyCode(email,code));}
        finally {db.execute("DROP TRIGGER test_fail_session ON app.sessions");db.execute("DROP FUNCTION app.test_fail_session()");}
        // A fresh service instance reads the durable one-use state, without an in-memory replay flag.
        Accounts restarted=new Accounts(accounts.db,accounts.tx,accounts.clock,accounts.crypto,accounts.sender);
        assertEquals(400,restarted.verifyCode(email,code).status());assertEquals("used",db.queryForObject("SELECT state FROM app.email_codes",String.class));
        assertEquals(0,db.queryForObject("SELECT count(*) FROM app.sessions",Integer.class));
    }
    @Test void concurrentResendAndVerificationAndImmutableUsername()throws Exception{
        String email="resend@example.test";accounts.requestCode(email,"resend-ip");String code=provider.mail.get(email);clock.advance(Duration.ofSeconds(60));
        try(var pool=Executors.newVirtualThreadPerTaskExecutor()){
            var first=pool.submit(()->accounts.verifyCode(email,code));var second=pool.submit(()->accounts.requestCode(email,"resend-ip"));
            assertTrue(List.of(200,400).contains(first.get().status()));assertEquals(200,second.get().status());
        }
        assertEquals(1,db.queryForObject("SELECT count(*) FROM app.email_codes",Integer.class));
        var verified=accounts.verifyCode(email,provider.mail.get(email));assertEquals(200,verified.status());String token=verified.session().token();
        var names=new java.util.concurrent.atomic.AtomicInteger();
        var results=race(()->{try{accounts.chooseUsername(token,"immutable"+names.incrementAndGet());return 200;}catch(ApiError e){return e.status;}},6);
        assertEquals(1,results.stream().filter(v->v==200).count());assertEquals(5,results.stream().filter(v->v==409).count());
        var sessions=accounts.sessions(token);assertTrue(sessions.size()>=1);
        String own=(String)sessions.stream().filter(row->Boolean.TRUE.equals(row.get("current"))).findFirst().orElseThrow().get("id");
        assertTrue(accounts.revoke(token,own));assertThrows(ApiError.class,()->accounts.me(token));
    }

    @Test void concurrentGoogleCallbackOnlyExchangesOnceAndPkceCannotBeReplaced()throws Exception{
        Browser b=new Browser();String[] auth=b.authorization();int before=provider.exchanges.get();
        var locations=race(()->b.callback(auth).headers().firstValue("location").orElseThrow(),8);
        assertEquals(1,locations.stream().filter("/accounts"::equals).count());assertEquals(before+1,provider.exchanges.get());
        assertEquals(1,db.queryForObject("SELECT count(*) FROM app.sessions",Integer.class));
        Browser bad=new Browser();String[] altered=bad.authorization();db.update("UPDATE app.google_flows SET verifier=? WHERE state_hash=?",accounts.crypto.token(),Crypto.hash(altered[0]));
        assertTrue(bad.callback(altered).headers().firstValue("location").orElseThrow().contains("notice="));assertNull(bad.session);
        assertEquals(1,db.queryForObject("SELECT count(*) FROM app.sessions",Integer.class));
    }

    @Test void revokeAndSessionValidationAreLinearized()throws Exception{
        Browser b=new Browser();b.login("revoke@example.test");b.username("revoke.member");String raw=b.session;
        String id=accounts.sessions(raw).getFirst().get("id").toString();
        try(var pool=Executors.newVirtualThreadPerTaskExecutor()){
            var start=new CountDownLatch(1);var revoke=pool.submit(()->{start.await();return accounts.revoke(raw,id);});
            var reads=new ArrayList<Future<Integer>>();for(int i=0;i<10;i++)reads.add(pool.submit(()->{start.await();try{accounts.me(raw);return 200;}catch(ApiError e){return e.status;}}));
            start.countDown();assertTrue(revoke.get());for(var read:reads)assertTrue(List.of(200,401).contains(read.get()));
        }
        assertThrows(ApiError.class,()->accounts.me(raw));assertEquals(0,db.queryForObject("SELECT count(*) FROM app.sessions",Integer.class));
    }

    @Test void cleanupNeverRefundsRollingWindowOrDeletesActiveSession(){
        Browser b=new Browser();b.login("cleanup@example.test");String token=b.session;
        clock.advance(Duration.ofMinutes(59));new AuthCleanup(accounts).clean();
        assertEquals(1,db.queryForObject("SELECT count(*) FROM app.code_requests",Integer.class));
        assertNotNull(accounts.me(token));
        clock.advance(Duration.ofHours(2));new AuthCleanup(accounts).clean();
        assertEquals(0,db.queryForObject("SELECT count(*) FROM app.code_requests",Integer.class));assertNotNull(accounts.me(token));
        clock.advance(Duration.ofDays(31));new AuthCleanup(accounts).clean();
        assertEquals(0,db.queryForObject("SELECT count(*) FROM app.sessions",Integer.class));
        assertEquals(0,db.queryForObject("SELECT count(*) FROM app.preauth",Integer.class));
        assertEquals(0,db.queryForObject("SELECT count(*) FROM app.email_codes",Integer.class));
    }

    @Test void missingProductionProvidersFailClosedWithoutNetwork(){
        var env=new org.springframework.mock.env.MockEnvironment().withProperty("NAUKRI247_AUTH_PEPPER",UUID.randomUUID().toString()+UUID.randomUUID());
        Settings missing=new Settings(env);
        assertThrows(IllegalStateException.class,()->new ResendEmailSender(missing).send("unconfigured@example.test","000000"));
        ApiError error=assertThrows(ApiError.class,()->new GoogleLogin(missing,accounts,accounts.crypto).start(accounts.newPreauth()));
        assertEquals(503,error.status);assertEquals(0,db.queryForObject("SELECT count(*) FROM app.sessions",Integer.class));
    }

    @Test void onlyDocumentedGoogleIssuerVariantsAreAccepted()throws Exception{
        var env=new org.springframework.mock.env.MockEnvironment()
            .withProperty("NAUKRI247_AUTH_PEPPER",UUID.randomUUID().toString()+UUID.randomUUID())
            .withProperty("NAUKRI247_GOOGLE_CLIENT_ID","ci-client").withProperty("NAUKRI247_GOOGLE_CLIENT_SECRET","ci-only-generated-config")
            .withProperty("NAUKRI247_GOOGLE_AUTHORIZE",provider.origin()+"/authorize").withProperty("NAUKRI247_GOOGLE_TOKEN",provider.origin()+"/token")
            .withProperty("NAUKRI247_GOOGLE_JWKS",provider.origin()+"/jwks");
        GoogleLogin login=new GoogleLogin(new Settings(env),accounts,accounts.crypto);
        for(String mode:List.of("google_https","google_bare")){
            provider.mode=mode;String preauth=accounts.newPreauth();String authorization=login.start(preauth);
            var response=http.send(HttpRequest.newBuilder(URI.create(authorization)).GET().build(),HttpResponse.BodyHandlers.ofString());
            var params=FakeProviders.params(URI.create(response.headers().firstValue("location").orElseThrow()).getRawQuery());
            assertNotNull(login.callback(preauth,params.get("state"),params.get("code")));
        }
        assertEquals(1,db.queryForObject("SELECT count(*) FROM app.users",Integer.class));
    }

    @Test void lockedAndDeletingUsersCanStillInvalidateTheirOwnSession(){
        for(String status:List.of("locked","deleting")){
            Browser b=new Browser();String email=status+"signout@example.test";b.login(email);String raw=b.session;
            db.update("UPDATE app.users SET status=? WHERE email=?",status,email);
            assertEquals(403,b.call("GET","/api/auth/me",null).statusCode());
            assertEquals(200,b.call("POST","/api/auth/signout",Map.of()).statusCode());
            b.session=raw;assertEquals(401,b.call("GET","/api/auth/me",null).statusCode());
            assertEquals(200,b.call("POST","/api/auth/signout",Map.of()).statusCode());
        }
        assertEquals(0,db.queryForObject("SELECT count(*) FROM app.sessions",Integer.class));
    }

}
