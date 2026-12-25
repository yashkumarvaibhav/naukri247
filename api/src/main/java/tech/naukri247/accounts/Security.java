package tech.naukri247.accounts;

import jakarta.servlet.*;
import jakarta.servlet.http.*;
import java.io.IOException;
import java.util.*;
import org.springframework.context.annotation.*;
import org.springframework.security.config.annotation.web.builders.HttpSecurity;
import org.springframework.security.config.http.SessionCreationPolicy;
import org.springframework.security.web.SecurityFilterChain;
import org.springframework.security.web.csrf.CsrfFilter;
import org.springframework.web.filter.OncePerRequestFilter;

@Configuration
public class Security {
  private static boolean canary(HttpServletRequest req, Accounts accounts, long id) {
    return req.getMethod().equals("POST")
        && req.getRequestURI().equals("/api/account/usage-activity")
        && accounts.db.queryForObject(
            "SELECT EXISTS (SELECT FROM app.usage_intake_canary WHERE user_id=?)",
            Boolean.class,
            id);
  }

  static String cookie(HttpServletRequest request, String name) {
    String found = null;
    if (request.getCookies() != null)
      for (Cookie cookie : request.getCookies())
        if (name.equals(cookie.getName())) {
          if (found != null) throw new ApiError(403, "ambiguous_cookie");
          found = cookie.getValue();
        }
    return found;
  }

  @Bean
  org.springframework.security.core.userdetails.UserDetailsService noPasswordLogin() {
    return _ -> {
      throw new org.springframework.security.core.userdetails.UsernameNotFoundException(
          "Password login is not enabled");
    };
  }

  @Bean
  SecurityFilterChain chain(HttpSecurity http, Accounts accounts, Settings settings)
      throws Exception {
    return http.csrf(
            c -> c.disable()) // Replaced with bound opaque-session/preauth CSRF below; no servlet
        // sessions.
        .sessionManagement(s -> s.sessionCreationPolicy(SessionCreationPolicy.STATELESS))
        .requestCache(c -> c.disable())
        .formLogin(c -> c.disable())
        .httpBasic(c -> c.disable())
        .authorizeHttpRequests(a -> a.anyRequest().permitAll())
        .addFilterBefore(
            new OncePerRequestFilter() {
              protected void doFilterInternal(
                  HttpServletRequest req, HttpServletResponse res, FilterChain chain)
                  throws ServletException, IOException {
                res.setHeader("Cache-Control", "private, no-store");
                res.setHeader("Referrer-Policy", "no-referrer");
                try {
                  if (!Gateway.allowed(req, settings.production, settings.gatewayKey))
                    throw new ApiError(403, "gateway_required");
                  if (Set.of("POST", "PUT", "PATCH", "DELETE").contains(req.getMethod())) {
                    if (!settings.origin.equals(req.getHeader("Origin")))
                      throw new ApiError(403, "csrf");
                    boolean upload =
                        req.getMethod().equals("POST")
                            && req.getRequestURI().equals("/api/profile/resume");
                    if (!(upload ? "application/octet-stream" : "application/json")
                        .equalsIgnoreCase(
                            Objects.toString(req.getContentType(), "").split(";")[0].strip()))
                      throw new ApiError(415, "json_required");
                    // The key from a mail is the proof there. It uses no session, so a bound
                    // token has nothing to protect (AL-5).
                    if (!(req.getMethod().equals("POST")
                        && req.getRequestURI().equals(AlertLinkController.PATH)))
                      accounts.csrfCheck(
                          cookie(req, "__Host-naukri247_session"),
                          cookie(req, "__Host-naukri247_preauth"),
                          req.getHeader("X-CSRF-Token"));
                  }
                  String session = cookie(req, "__Host-naukri247_session");
                  if (session != null
                      && !Set.of(
                              "/api/auth/me",
                              "/api/auth/bootstrap",
                              "/api/auth/accept",
                              "/api/auth/signout")
                          .contains(req.getRequestURI())) {
                    Long id = accounts.sessionUserId(session);
                    if (id != null && Consent.pending(accounts, id) && !canary(req, accounts, id))
                      throw new ApiError(403, "acceptance_required");
                  }
                  if (session != null && OwnerGate.blocked(req.getRequestURI())) {
                    Long id = accounts.sessionUserId(session);
                    if (id != null && accounts.adminOnly(id))
                      throw new ApiError(403, "admin_only_account");
                  }
                  chain.doFilter(req, res);
                } catch (ApiError e) {
                  res.setStatus(e.status);
                  res.setContentType("application/json");
                  res.getWriter().write("{\"code\":\"" + e.code + "\"}");
                }
              }
            },
            CsrfFilter.class)
        .build();
  }
}
