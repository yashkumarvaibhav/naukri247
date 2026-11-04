package tech.naukri247.api.controller;

import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.springframework.http.HttpHeaders;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseCookie;
import org.springframework.http.ResponseEntity;
import org.springframework.security.core.annotation.AuthenticationPrincipal;
import org.springframework.web.bind.annotation.*;
import tech.naukri247.api.entity.User;
import tech.naukri247.api.security.UserPrincipal;
import tech.naukri247.api.service.*;

import java.time.Duration;
import java.util.List;
import java.util.Map;

@RestController
@RequestMapping("/api/auth")
public class AuthController {

    private final AuthService authService;
    private final EmailCodeService emailCodeService;
    private final UsernameService usernameService;
    private final SessionService sessionService;
    private final TotpService totpService;

    public AuthController(
            AuthService authService,
            EmailCodeService emailCodeService,
            UsernameService usernameService,
            SessionService sessionService,
            TotpService totpService) {
        this.authService = authService;
        this.emailCodeService = emailCodeService;
        this.usernameService = usernameService;
        this.sessionService = sessionService;
        this.totpService = totpService;
    }

    public record SendCodeRequest(String email, String purpose) {}
    public record VerifyCodeRequest(
            String email,
            String code,
            String username,
            String password,
            String fullName,
            String headline,
            String currentCity
    ) {
        public VerifyCodeRequest(String email, String code) {
            this(email, code, null, null, null, null, null);
        }
    }
    public record SignupRequest(
            String email,
            String password,
            String username,
            String fullName,
            String headline,
            String currentCity,
            Boolean agreePrivacy
    ) {}
    public record VerifySignupRequest(
            String email,
            String code,
            String username,
            String password,
            String fullName,
            String headline,
            String currentCity
    ) {}
    public record PasswordLoginRequest(String identifier, String password) {}
    public record GoogleLoginRequest(String idToken) {}
    public record Verify2faRequest(String email, String code) {}
    public record SetUsernameRequest(String username) {}
    public record Confirm2faRequest(String secretKey, String code) {}
    public record SetPasswordRequest(String password) {}
    public record VerifyStepUpRequest(String code) {}

    public record UserDto(
            Long id,
            String email,
            String username,
            boolean hasPassword,
            boolean has2fa,
            String status,
            boolean requiresUsername
    ) {
        public static UserDto from(User u) {
            return new UserDto(
                    u.getId(),
                    u.getEmail(),
                    u.getUsername(),
                    u.hasPassword(),
                    u.hasTotpEnabled(),
                    u.getStatus(),
                    u.getUsername() == null
            );
        }
    }

    @PostMapping("/signup")
    public ResponseEntity<?> signup(@RequestBody SignupRequest req, HttpServletRequest request) {
        String ip = extractClientIp(request);
        String ua = request.getHeader("User-Agent");
        boolean agree = Boolean.TRUE.equals(req.agreePrivacy());
        try {
            var res = authService.signup(
                    req.email(),
                    req.password(),
                    req.username(),
                    req.fullName(),
                    req.headline(),
                    req.currentCity(),
                    agree,
                    ip,
                    ua
            );
            if (!res.success()) {
                return ResponseEntity.status(HttpStatus.BAD_REQUEST).body(Map.of(
                        "message", res.message(),
                        "cooldownRemaining", res.cooldownRemainingSeconds(),
                        "cooldown", res.cooldownRemainingSeconds()
                ));
            }
            return ResponseEntity.ok(Map.of(
                    "message", res.message(),
                    "cooldownRemaining", res.cooldownRemainingSeconds(),
                    "cooldown", res.cooldownRemainingSeconds()
            ));
        } catch (IllegalArgumentException e) {
            return ResponseEntity.status(HttpStatus.BAD_REQUEST).body(Map.of("message", e.getMessage()));
        }
    }

    @PostMapping("/signup/verify")
    public ResponseEntity<?> verifySignup(@RequestBody VerifySignupRequest req, HttpServletRequest request, HttpServletResponse response) {
        String ip = extractClientIp(request);
        String ua = request.getHeader("User-Agent");
        var res = authService.verifySignup(
                req.email(),
                req.code(),
                req.username(),
                req.password(),
                req.fullName(),
                req.headline(),
                req.currentCity(),
                ip,
                ua
        );
        if (!res.success()) {
            return ResponseEntity.status(HttpStatus.BAD_REQUEST).body(Map.of("message", res.message()));
        }

        if (res.requires2fa()) {
            return ResponseEntity.ok(Map.of(
                    "requires2fa", true,
                    "email", res.tempAuthToken(),
                    "message", res.message()
            ));
        }

        setSessionCookie(response, res.session().getId());
        return ResponseEntity.ok(Map.of(
                "requires2fa", false,
                "user", UserDto.from(res.user()),
                "message", res.message()
        ));
    }

    @PostMapping("/email/send-code")
    public ResponseEntity<?> sendEmailCode(@RequestBody SendCodeRequest req, HttpServletRequest request) {
        String purpose = req.purpose() != null ? req.purpose() : "sign_in";
        String ip = extractClientIp(request);
        var res = emailCodeService.sendCode(req.email(), purpose, ip);
        if (!res.success()) {
            return ResponseEntity.status(HttpStatus.TOO_MANY_REQUESTS).body(Map.of("message", res.message(), "cooldownRemaining", res.cooldownRemainingSeconds()));
        }
        return ResponseEntity.ok(Map.of("message", res.message(), "cooldownRemaining", res.cooldownRemainingSeconds()));
    }

    @PostMapping("/email/verify")
    public ResponseEntity<?> verifyEmailCode(@RequestBody VerifyCodeRequest req, HttpServletRequest request, HttpServletResponse response) {
        String ip = extractClientIp(request);
        String ua = request.getHeader("User-Agent");
        boolean hasProfileFields = (req.username() != null && !req.username().isBlank())
                || (req.password() != null && !req.password().isBlank())
                || (req.fullName() != null && !req.fullName().isBlank())
                || (req.headline() != null && !req.headline().isBlank())
                || (req.currentCity() != null && !req.currentCity().isBlank());
        var res = hasProfileFields
                ? authService.verifyEmailCodeLogin(req.email(), req.code(), req.username(), req.password(), req.fullName(), req.headline(), req.currentCity(), ip, ua)
                : authService.verifyEmailCodeLogin(req.email(), req.code(), ip, ua);
        if (!res.success()) {
            return ResponseEntity.status(HttpStatus.BAD_REQUEST).body(Map.of("message", res.message()));
        }

        if (res.requires2fa()) {
            return ResponseEntity.ok(Map.of(
                    "requires2fa", true,
                    "email", res.tempAuthToken(),
                    "message", res.message()
            ));
        }

        setSessionCookie(response, res.session().getId());
        return ResponseEntity.ok(Map.of(
                "requires2fa", false,
                "user", UserDto.from(res.user()),
                "message", res.message()
        ));
    }

    @PostMapping("/password/login")
    public ResponseEntity<?> loginPassword(@RequestBody PasswordLoginRequest req, HttpServletRequest request, HttpServletResponse response) {
        String ip = extractClientIp(request);
        String ua = request.getHeader("User-Agent");
        var res = authService.loginWithPassword(req.identifier(), req.password(), ip, ua);
        if (!res.success()) {
            return ResponseEntity.status(HttpStatus.UNAUTHORIZED).body(Map.of("message", res.message()));
        }

        if (res.requires2fa()) {
            return ResponseEntity.ok(Map.of(
                    "requires2fa", true,
                    "email", res.tempAuthToken(),
                    "message", res.message()
            ));
        }

        setSessionCookie(response, res.session().getId());
        return ResponseEntity.ok(Map.of(
                "requires2fa", false,
                "user", UserDto.from(res.user()),
                "message", res.message()
        ));
    }

    @PostMapping("/google")
    public ResponseEntity<?> loginGoogle(@RequestBody GoogleLoginRequest req, HttpServletRequest request, HttpServletResponse response) {
        String ip = extractClientIp(request);
        String ua = request.getHeader("User-Agent");
        try {
            var res = authService.loginWithGoogle(req.idToken(), ip, ua);
            if (!res.success()) {
                return ResponseEntity.status(HttpStatus.BAD_REQUEST).body(Map.of("message", res.message()));
            }
            setSessionCookie(response, res.session().getId());
            return ResponseEntity.ok(Map.of(
                    "user", UserDto.from(res.user()),
                    "message", res.message()
            ));
        } catch (IllegalArgumentException e) {
            return ResponseEntity.status(HttpStatus.BAD_REQUEST).body(Map.of("message", e.getMessage()));
        }
    }

    @PostMapping("/2fa/verify")
    public ResponseEntity<?> verify2fa(@RequestBody Verify2faRequest req, HttpServletRequest request, HttpServletResponse response) {
        String ip = extractClientIp(request);
        String ua = request.getHeader("User-Agent");
        var res = authService.verify2faLogin(req.email(), req.code(), ip, ua);
        if (!res.success()) {
            return ResponseEntity.status(HttpStatus.UNAUTHORIZED).body(Map.of("message", res.message()));
        }

        setSessionCookie(response, res.session().getId());
        return ResponseEntity.ok(Map.of(
                "user", UserDto.from(res.user()),
                "message", res.message()
        ));
    }

    @GetMapping("/me")
    public ResponseEntity<?> me(@AuthenticationPrincipal UserPrincipal principal) {
        if (principal == null) {
            return ResponseEntity.status(HttpStatus.UNAUTHORIZED).build();
        }
        return ResponseEntity.ok(UserDto.from(principal.user()));
    }

    @GetMapping("/username/check")
    public ResponseEntity<?> checkUsername(@RequestParam("username") String username) {
        var res = usernameService.checkAvailability(username);
        return ResponseEntity.ok(res);
    }

    @PostMapping("/username")
    public ResponseEntity<?> setUsername(@RequestBody SetUsernameRequest req, @AuthenticationPrincipal UserPrincipal principal) {
        try {
            User updated = usernameService.setUsername(principal.user().getId(), req.username());
            return ResponseEntity.ok(UserDto.from(updated));
        } catch (IllegalArgumentException | IllegalStateException e) {
            return ResponseEntity.status(HttpStatus.BAD_REQUEST).body(Map.of("message", e.getMessage()));
        }
    }

    @PostMapping("/2fa/setup")
    public ResponseEntity<?> setup2fa(@AuthenticationPrincipal UserPrincipal principal) {
        var res = authService.setup2fa(principal.user());
        return ResponseEntity.ok(Map.of("secretKey", res.secretKey(), "otpauthUri", res.otpauthUri()));
    }

    @PostMapping("/2fa/confirm")
    public ResponseEntity<?> confirm2fa(
            @RequestBody Confirm2faRequest req,
            @AuthenticationPrincipal UserPrincipal principal,
            HttpServletRequest request) {
        String ip = extractClientIp(request);
        String ua = request.getHeader("User-Agent");
        try {
            var res = authService.confirm2fa(principal.user(), req.secretKey(), req.code(), ip, ua);
            return ResponseEntity.ok(Map.of("recoveryCodes", res.recoveryCodes(), "message", "Two-step verification turned on."));
        } catch (IllegalArgumentException e) {
            return ResponseEntity.status(HttpStatus.BAD_REQUEST).body(Map.of("message", e.getMessage()));
        }
    }

    @PostMapping("/2fa/disable")
    public ResponseEntity<?> disable2fa(
            @AuthenticationPrincipal UserPrincipal principal,
            HttpServletRequest request) {
        String ip = extractClientIp(request);
        String ua = request.getHeader("User-Agent");
        try {
            authService.disable2fa(principal.user(), principal.session(), ip, ua);
            return ResponseEntity.ok(Map.of("message", "Two-step verification turned off."));
        } catch (IllegalStateException e) {
            return ResponseEntity.status(HttpStatus.FORBIDDEN).body(Map.of("message", e.getMessage()));
        }
    }

    @PostMapping("/step-up/send-code")
    public ResponseEntity<?> sendStepUpCode(@AuthenticationPrincipal UserPrincipal principal, HttpServletRequest request) {
        String ip = extractClientIp(request);
        var res = emailCodeService.sendCode(principal.user().getEmail(), "step_up", ip);
        if (!res.success()) {
            return ResponseEntity.status(HttpStatus.TOO_MANY_REQUESTS).body(Map.of("message", res.message()));
        }
        return ResponseEntity.ok(Map.of("message", "We've sent a 6-digit code to your email."));
    }

    @PostMapping("/step-up/verify")
    public ResponseEntity<?> verifyStepUp(@RequestBody VerifyStepUpRequest req, @AuthenticationPrincipal UserPrincipal principal) {
        String code = req.code();
        boolean valid = false;

        // Try TOTP first if enabled
        if (principal.user().hasTotpEnabled() && principal.user().getTotpSecretEnc() != null) {
            String decrypted = totpService.decryptSecret(principal.user().getTotpSecretEnc());
            valid = totpService.verifyCode(decrypted, code);
        }

        // If not valid or TOTP not enabled, check email code
        if (!valid) {
            var emailVerify = emailCodeService.verifyCode(principal.user().getEmail(), "step_up", code);
            valid = emailVerify.success();
        }

        if (!valid) {
            return ResponseEntity.status(HttpStatus.BAD_REQUEST).body(Map.of("message", "That code doesn't match."));
        }

        sessionService.recordStepUp(principal.session().getId());
        return ResponseEntity.ok(Map.of("message", "Step-up verified."));
    }

    @PostMapping("/password/set")
    public ResponseEntity<?> setPassword(
            @RequestBody SetPasswordRequest req,
            @AuthenticationPrincipal UserPrincipal principal,
            HttpServletRequest request) {
        String ip = extractClientIp(request);
        String ua = request.getHeader("User-Agent");
        try {
            authService.setPassword(principal.user(), principal.session(), req.password(), ip, ua);
            return ResponseEntity.ok(Map.of("message", "Password set successfully."));
        } catch (IllegalStateException e) {
            return ResponseEntity.status(HttpStatus.FORBIDDEN).body(Map.of("message", e.getMessage()));
        } catch (IllegalArgumentException e) {
            return ResponseEntity.status(HttpStatus.BAD_REQUEST).body(Map.of("message", e.getMessage()));
        }
    }

    @GetMapping("/sessions")
    public ResponseEntity<?> listSessions(@AuthenticationPrincipal UserPrincipal principal) {
        List<SessionService.SessionInfo> sessions = sessionService.listSessions(principal.user().getId(), principal.session().getId());
        return ResponseEntity.ok(sessions);
    }

    @DeleteMapping("/sessions/{id}")
    public ResponseEntity<?> revokeSession(@PathVariable("id") String id, @AuthenticationPrincipal UserPrincipal principal) {
        sessionService.revokeSession(id);
        return ResponseEntity.ok(Map.of("message", "Session revoked."));
    }

    @DeleteMapping("/sessions")
    public ResponseEntity<?> revokeOtherSessions(@AuthenticationPrincipal UserPrincipal principal) {
        int count = sessionService.revokeOtherSessions(principal.user().getId(), principal.session().getId());
        return ResponseEntity.ok(Map.of("message", "Signed out of " + count + " other session(s)."));
    }

    @PostMapping("/logout")
    public ResponseEntity<?> logout(@AuthenticationPrincipal UserPrincipal principal, HttpServletResponse response) {
        if (principal != null) {
            sessionService.revokeSession(principal.session().getId());
        }
        clearSessionCookie(response);
        return ResponseEntity.ok(Map.of("message", "Logged out successfully."));
    }

    @DeleteMapping("/account")
    public ResponseEntity<?> deleteAccount(
            @AuthenticationPrincipal UserPrincipal principal,
            HttpServletRequest request,
            HttpServletResponse response) {
        String ip = extractClientIp(request);
        String ua = request.getHeader("User-Agent");
        try {
            authService.deleteAccount(principal.user(), principal.session(), ip, ua);
            clearSessionCookie(response);
            return ResponseEntity.ok(Map.of("message", "Your account has been deleted."));
        } catch (IllegalStateException e) {
            return ResponseEntity.status(HttpStatus.FORBIDDEN).body(Map.of("message", e.getMessage()));
        }
    }

    private void setSessionCookie(HttpServletResponse response, String sessionId) {
        ResponseCookie cookie = ResponseCookie.from(sessionService.getCookieName(), sessionId)
                .httpOnly(true)
                .secure(sessionService.isCookieSecure())
                .sameSite("Lax")
                .path("/")
                .maxAge(Duration.ofDays(30))
                .build();
        response.addHeader(HttpHeaders.SET_COOKIE, cookie.toString());
    }

    private void clearSessionCookie(HttpServletResponse response) {
        ResponseCookie cookie = ResponseCookie.from(sessionService.getCookieName(), "")
                .httpOnly(true)
                .secure(sessionService.isCookieSecure())
                .sameSite("Lax")
                .path("/")
                .maxAge(Duration.ZERO)
                .build();
        response.addHeader(HttpHeaders.SET_COOKIE, cookie.toString());
    }

    private String extractClientIp(HttpServletRequest request) {
        String xForwardedFor = request.getHeader("X-Forwarded-For");
        if (xForwardedFor != null && !xForwardedFor.isBlank()) {
            return xForwardedFor.split(",")[0].trim();
        }
        return request.getRemoteAddr();
    }
}
