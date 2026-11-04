package tech.naukri247.accounts;

import java.util.*;
import jakarta.servlet.http.*;
import org.springframework.http.*;
import org.springframework.web.bind.annotation.*;

@RestController
@RequestMapping("/api")
public class AccountController {
    final Accounts accounts;
    final GoogleLogin google;
    final Settings settings;
    AccountController(Accounts accounts, GoogleLogin google, Settings settings) { this.accounts=accounts; this.google=google; this.settings=settings; }
    static String session(HttpServletRequest req) { return Security.cookie(req,"__Host-naukri247_session"); }
    static void cookie(HttpServletResponse res,String name,String value,long seconds) {
        res.addHeader("Set-Cookie",ResponseCookie.from(name,value).path("/").secure(true).httpOnly(true).sameSite("Lax").maxAge(seconds).build().toString());
    }
    static void refresh(HttpServletRequest req,HttpServletResponse res) { cookie(res,"__Host-naukri247_session",session(req),Accounts.SESSION_LIFE.toSeconds()); }
    String ip(HttpServletRequest req) {
        if (!settings.gatewayKey.isBlank() && Crypto.equal(settings.gatewayKey,req.getHeader("X-Naukri247-Gateway"))) {
            String candidate=req.getHeader("X-Naukri247-Client-IP");
            if (candidate!=null && candidate.length()<=45 && candidate.matches("[0-9a-fA-F:.]+")) return candidate;
        }
        return req.getRemoteAddr();
    }
    @GetMapping("/auth/bootstrap") Map<String,Object> bootstrap(HttpServletRequest req,HttpServletResponse res) {
        if (session(req)!=null) {
            try { var me=accounts.me(session(req)); refresh(req,res); return me; }
            catch (ApiError e) { cookie(res,"__Host-naukri247_session","",0); }
        }
        String token=Security.cookie(req,"__Host-naukri247_preauth");
        if (!accounts.preauth(token)) { token=accounts.newPreauth(); cookie(res,"__Host-naukri247_preauth",token,1800); }
        return Map.of("authenticated",false,"csrf",accounts.csrf(token));
    }
    @GetMapping("/auth/me") Map<String,Object> me(HttpServletRequest req,HttpServletResponse res) {
        var me=accounts.me(session(req)); refresh(req,res); return me;
    }
    record EmailBody(String email) {}
    record VerifyBody(String email,String code) {}
    record UsernameBody(String username) {}
    ResponseEntity<?> result(Accounts.Result result,HttpServletResponse res) {
        if (result.session()!=null) cookie(res,"__Host-naukri247_session",result.session().token(),Accounts.SESSION_LIFE.toSeconds());
        var builder=ResponseEntity.status(result.status());
        if (result.body().containsKey("retryAfter")) builder.header("Retry-After",result.body().get("retryAfter").toString());
        return builder.body(result.body());
    }
    @PostMapping("/auth/email/request") ResponseEntity<?> request(@RequestBody EmailBody body,HttpServletRequest req,HttpServletResponse res) { return result(accounts.requestCode(body.email,ip(req)),res); }
    @PostMapping("/auth/email/verify") ResponseEntity<?> verify(@RequestBody VerifyBody body,HttpServletResponse res) { return result(accounts.verifyCode(body.email,body.code),res); }
    @PostMapping("/auth/google/start") Map<String,String> start(HttpServletRequest req) { return Map.of("url",google.start(Security.cookie(req,"__Host-naukri247_preauth"))); }
    @GetMapping("/auth/google/callback") ResponseEntity<?> callback(@RequestParam(required=false) String state,@RequestParam(required=false) String code,HttpServletRequest req,HttpServletResponse res) {
        try {
            var session=google.callback(Security.cookie(req,"__Host-naukri247_preauth"),state,code);
            cookie(res,"__Host-naukri247_session",session.token(),Accounts.SESSION_LIFE.toSeconds());
            return ResponseEntity.status(303).header("Location","/accounts").build();
        } catch (ApiError e) { return ResponseEntity.status(303).header("Location","/accounts?notice="+(e.code.equals("google_email_unverified")?e.code:"google_failed")).build(); }
    }
    @GetMapping("/account/username") Map<String,Object> availability(@RequestParam String name,HttpServletRequest req,HttpServletResponse res) { var value=accounts.availability(session(req),name); refresh(req,res); return value; }
    @PostMapping("/account/username") Map<String,Object> username(@RequestBody UsernameBody body,HttpServletRequest req,HttpServletResponse res) { var value=accounts.chooseUsername(session(req),body.username); refresh(req,res); return value; }
    @GetMapping("/account/sessions") Map<String,Object> sessions(HttpServletRequest req,HttpServletResponse res) { var value=accounts.sessions(session(req)); refresh(req,res); return Map.of("sessions",value); }
    @DeleteMapping("/account/sessions/{id}") Map<String,Object> revoke(@PathVariable String id,HttpServletRequest req,HttpServletResponse res) { if (accounts.revoke(session(req),id)) cookie(res,"__Host-naukri247_session","",0); else refresh(req,res); return Map.of("ok",true); }
    @PostMapping("/auth/signout") Map<String,Object> logout(HttpServletRequest req,HttpServletResponse res) { accounts.logout(session(req)); cookie(res,"__Host-naukri247_session","",0); return Map.of("ok",true); }
    @ExceptionHandler(ApiError.class) ResponseEntity<?> expected(ApiError e) { return ResponseEntity.status(e.status).body(Map.of("code",e.code)); }
    @ExceptionHandler(Exception.class) ResponseEntity<?> unexpected(Exception e) { return ResponseEntity.status(503).body(Map.of("code","unavailable")); }
}
