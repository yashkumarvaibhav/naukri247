package tech.naukri247.api.service;

import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import tech.naukri247.api.entity.Profile;
import tech.naukri247.api.entity.RecoveryCode;
import tech.naukri247.api.entity.SecurityLog;
import tech.naukri247.api.entity.Session;
import tech.naukri247.api.entity.User;
import tech.naukri247.api.repository.ProfileRepository;
import tech.naukri247.api.repository.RecoveryCodeRepository;
import tech.naukri247.api.repository.SecurityLogRepository;
import tech.naukri247.api.repository.UserRepository;

import java.time.Instant;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.Optional;
import java.util.concurrent.ConcurrentHashMap;

@Service
public class AuthService {

    private final UserRepository userRepository;
    private final EmailCodeService emailCodeService;
    private final Argon2Service argon2Service;
    private final TotpService totpService;
    private final RecoveryCodeRepository recoveryCodeRepository;
    private final SessionService sessionService;
    private final GoogleAuthService googleAuthService;
    private final SecurityLogRepository securityLogRepository;
    private final UsernameService usernameService;
    private final ProfileRepository profileRepository;

    private final Map<String, PendingSignup> pendingSignups = new ConcurrentHashMap<>();

    public record LoginResult(
            boolean success,
            String message,
            Session session,
            User user,
            boolean requires2fa,
            String tempAuthToken,
            boolean requiresUsername
    ) {}

    public record SignupResult(boolean success, String message, int cooldownRemainingSeconds) {}

    public record PendingSignup(
            String email,
            String passwordHash,
            String username,
            String fullName,
            String headline,
            String currentCity,
            Instant createdAt
    ) {}

    public record Setup2faResult(String secretKey, String otpauthUri) {}
    public record Confirm2faResult(List<String> recoveryCodes) {}

    public AuthService(
            UserRepository userRepository,
            EmailCodeService emailCodeService,
            Argon2Service argon2Service,
            TotpService totpService,
            RecoveryCodeRepository recoveryCodeRepository,
            SessionService sessionService,
            GoogleAuthService googleAuthService,
            SecurityLogRepository securityLogRepository,
            UsernameService usernameService,
            ProfileRepository profileRepository) {
        this.userRepository = userRepository;
        this.emailCodeService = emailCodeService;
        this.argon2Service = argon2Service;
        this.totpService = totpService;
        this.recoveryCodeRepository = recoveryCodeRepository;
        this.sessionService = sessionService;
        this.googleAuthService = googleAuthService;
        this.securityLogRepository = securityLogRepository;
        this.usernameService = usernameService;
        this.profileRepository = profileRepository;
    }

    @Transactional
    public SignupResult signup(
            String email,
            String password,
            String username,
            String fullName,
            String headline,
            String currentCity,
            boolean agreePrivacy,
            String ipAddress,
            String userAgent) {
        if (!agreePrivacy) {
            throw new IllegalArgumentException("You must agree to the Privacy Policy to create an account.");
        }
        if (email == null || email.isBlank() || !email.contains("@") || !email.contains(".")) {
            throw new IllegalArgumentException("Enter a valid email address.");
        }
        String cleanEmail = email.trim().toLowerCase(Locale.ROOT);

        if (password == null || password.length() < 8) {
            throw new IllegalArgumentException("Password must be at least 8 characters long.");
        }

        if (username == null || username.isBlank()) {
            throw new IllegalArgumentException("Username cannot be empty.");
        }
        var check = usernameService.checkAvailability(username);
        if (!check.available()) {
            throw new IllegalArgumentException(check.reason());
        }
        String cleanUsername = username.trim().toLowerCase(Locale.ROOT);

        if (fullName == null || fullName.trim().isBlank()) {
            throw new IllegalArgumentException("Full name cannot be empty.");
        }

        Optional<User> existing = userRepository.findByEmail(cleanEmail);
        if (existing.isPresent() && existing.get().getPasswordHash() != null) {
            throw new IllegalArgumentException("An account with this email already exists. Please sign in.");
        }

        var sendResult = emailCodeService.sendCode(cleanEmail, "sign_up", ipAddress);
        if (!sendResult.success()) {
            return new SignupResult(false, sendResult.message(), sendResult.cooldownRemainingSeconds());
        }

        String passwordHash = argon2Service.hash(password);
        pendingSignups.put(cleanEmail, new PendingSignup(
                cleanEmail,
                passwordHash,
                cleanUsername,
                fullName != null && !fullName.isBlank() ? fullName.trim() : null,
                headline != null && !headline.isBlank() ? headline.trim() : null,
                currentCity != null && !currentCity.isBlank() ? currentCity.trim() : null,
                Instant.now()
        ));

        logSecurity(null, "SIGNUP_INITIATED", ipAddress, userAgent, "Signup code sent to " + cleanEmail);
        return new SignupResult(true, sendResult.message(), sendResult.cooldownRemainingSeconds());
    }

    @Transactional
    public LoginResult verifySignup(String rawEmail, String code, String ipAddress, String userAgent) {
        return verifyEmailCodeLogin(rawEmail, code, null, null, null, null, null, ipAddress, userAgent);
    }

    @Transactional
    public LoginResult verifySignup(
            String rawEmail,
            String code,
            String username,
            String password,
            String fullName,
            String headline,
            String currentCity,
            String ipAddress,
            String userAgent) {
        return verifyEmailCodeLogin(rawEmail, code, username, password, fullName, headline, currentCity, ipAddress, userAgent);
    }

    @Transactional
    public LoginResult verifyEmailCodeLogin(String rawEmail, String code, String ipAddress, String userAgent) {
        return verifyEmailCodeLogin(rawEmail, code, null, null, null, null, null, ipAddress, userAgent);
    }

    @Transactional
    public LoginResult verifyEmailCodeLogin(
            String rawEmail,
            String code,
            String username,
            String password,
            String fullName,
            String headline,
            String currentCity,
            String ipAddress,
            String userAgent) {
        if (rawEmail == null || code == null) {
            return new LoginResult(false, "Email and code are required.", null, null, false, null, false);
        }
        String email = rawEmail.trim().toLowerCase(Locale.ROOT);

        // Verify code: try sign_in first, then sign_up
        var verify = emailCodeService.verifyCode(email, "sign_in", code);
        if (!verify.success()) {
            verify = emailCodeService.verifyCode(email, "sign_up", code);
        }
        if (!verify.success()) {
            return new LoginResult(false, verify.message(), null, null, false, null, false);
        }

        PendingSignup pending = pendingSignups.remove(email);

        String finalUsername = (username != null && !username.isBlank())
                ? username.trim().toLowerCase(Locale.ROOT)
                : (pending != null ? pending.username() : null);

        String finalPasswordHash = null;
        if (password != null && !password.isBlank()) {
            finalPasswordHash = argon2Service.hash(password);
        } else if (pending != null) {
            finalPasswordHash = pending.passwordHash();
        }

        String finalFullName = (fullName != null && !fullName.isBlank())
                ? fullName.trim()
                : (pending != null ? pending.fullName() : null);

        String finalHeadline = (headline != null && !headline.isBlank())
                ? headline.trim()
                : (pending != null ? pending.headline() : null);

        String finalCurrentCity = (currentCity != null && !currentCity.isBlank())
                ? currentCity.trim()
                : (pending != null ? pending.currentCity() : null);

        // Find or create user (AU-1)
        Instant now = Instant.now();
        User user = userRepository.findByEmail(email).orElseGet(() -> {
            User newUser = new User();
            newUser.setEmail(email);
            newUser.setEmailVerifiedAt(now);
            newUser.setStatus("active");
            return newUser;
        });

        if (user.getEmailVerifiedAt() == null) {
            user.setEmailVerifiedAt(now);
        }
        user.setLastLoginAt(now);
        user.setStatus("active");

        if (finalUsername != null && (user.getUsername() == null || user.getUsername().isBlank())) {
            user.setUsername(finalUsername);
        }
        if (finalPasswordHash != null && user.getPasswordHash() == null) {
            user.setPasswordHash(finalPasswordHash);
        }
        user = userRepository.save(user);

        // Create or update initial Profile entity in app.profiles
        if (finalFullName != null && !finalFullName.isBlank()) {
            final Long userId = user.getId();
            Profile profile = profileRepository.findByUserId(userId)
                    .orElseGet(() -> new Profile(userId, finalFullName));
            profile.setFullName(finalFullName);
            if (finalHeadline != null && !finalHeadline.isBlank()) {
                profile.setHeadline(finalHeadline);
            }
            if (finalCurrentCity != null && !finalCurrentCity.isBlank()) {
                profile.setCurrentCity(finalCurrentCity);
            }
            profileRepository.save(profile);
        }

        // Check if 2FA is required (AU-4)
        if (user.hasTotpEnabled()) {
            // Generate temporary email code for 2FA flow
            emailCodeService.sendCode(email, "2fa_pending", ipAddress);
            return new LoginResult(true, "Please enter your two-step authenticator code.", null, user, true, email, user.getUsername() == null);
        }

        Session session = sessionService.createSession(user.getId(), ipAddress, userAgent);
        String logAction = (pending != null || finalPasswordHash != null) ? "SIGNUP_VERIFIED" : "LOGIN_EMAIL_CODE";
        String logDetail = (pending != null || finalPasswordHash != null) ? "Signed up and verified email" : "Signed in via email code";
        logSecurity(user.getId(), logAction, ipAddress, userAgent, logDetail);

        return new LoginResult(true, "Signed in successfully.", session, user, false, null, user.getUsername() == null);
    }

    @Transactional
    public LoginResult loginWithPassword(String identifier, String rawPassword, String ipAddress, String userAgent) {
        if (identifier == null || rawPassword == null) {
            return new LoginResult(false, "That email and password don't match. Try again, or sign in with an email code.", null, null, false, null, false);
        }
        String clean = identifier.trim().toLowerCase();
        Optional<User> userOpt = clean.contains("@") ? userRepository.findByEmail(clean) : userRepository.findByUsername(clean);

        if (userOpt.isEmpty() || userOpt.get().getPasswordHash() == null) {
            return new LoginResult(false, "That email and password don't match. Try again, or sign in with an email code.", null, null, false, null, false);
        }

        User user = userOpt.get();
        if (!argon2Service.matches(rawPassword, user.getPasswordHash())) {
            logSecurity(user.getId(), "LOGIN_PASSWORD_FAILED", ipAddress, userAgent, "Incorrect password attempt");
            return new LoginResult(false, "That email and password don't match. Try again, or sign in with an email code.", null, null, false, null, false);
        }

        Instant now = Instant.now();
        user.setLastLoginAt(now);
        userRepository.save(user);

        // Check 2FA
        if (user.hasTotpEnabled()) {
            return new LoginResult(true, "Please enter your two-step authenticator code.", null, user, true, user.getEmail(), user.getUsername() == null);
        }

        Session session = sessionService.createSession(user.getId(), ipAddress, userAgent);
        logSecurity(user.getId(), "LOGIN_PASSWORD", ipAddress, userAgent, "Signed in via password");

        return new LoginResult(true, "Signed in successfully.", session, user, false, null, user.getUsername() == null);
    }

    @Transactional
    public LoginResult loginWithGoogle(String idToken, String ipAddress, String userAgent) {
        var googleUser = googleAuthService.verifyToken(idToken);
        if (!googleUser.emailVerified()) {
            return new LoginResult(false, "Your Google account's email isn't verified, so we can't use it. Continue with email instead.", null, null, false, null, false);
        }

        Instant now = Instant.now();
        String email = googleUser.email().trim().toLowerCase();

        // Check by Google sub or email (AU-1)
        User user = userRepository.findByGoogleSub(googleUser.sub())
                .or(() -> userRepository.findByEmail(email))
                .orElseGet(() -> {
                    User newUser = new User();
                    newUser.setEmail(email);
                    newUser.setEmailVerifiedAt(now);
                    newUser.setGoogleSub(googleUser.sub());
                    newUser.setStatus("active");
                    return userRepository.save(newUser);
                });

        if (user.getGoogleSub() == null) {
            user.setGoogleSub(googleUser.sub());
        }
        if (user.getEmailVerifiedAt() == null) {
            user.setEmailVerifiedAt(now);
        }
        user.setLastLoginAt(now);
        userRepository.save(user);

        // Google sign-in does not ask for 2FA as Google handles 2FA (AU-4)
        Session session = sessionService.createSession(user.getId(), ipAddress, userAgent);
        logSecurity(user.getId(), "LOGIN_GOOGLE", ipAddress, userAgent, "Signed in via Google");

        return new LoginResult(true, "Signed in with Google.", session, user, false, null, user.getUsername() == null);
    }

    @Transactional
    public LoginResult verify2faLogin(String email, String codeOrRecovery, String ipAddress, String userAgent) {
        User user = userRepository.findByEmail(email.trim().toLowerCase())
                .orElseThrow(() -> new IllegalArgumentException("User not found"));

        if (!user.hasTotpEnabled() || user.getTotpSecretEnc() == null) {
            throw new IllegalStateException("Two-step verification is not enabled for this user.");
        }

        String decryptedSecret = totpService.decryptSecret(user.getTotpSecretEnc());
        boolean valid = totpService.verifyCode(decryptedSecret, codeOrRecovery);

        if (!valid) {
            // Check recovery codes
            String hashed = totpService.hashRecoveryCode(codeOrRecovery);
            List<RecoveryCode> unused = recoveryCodeRepository.findUnusedByUserId(user.getId());
            Optional<RecoveryCode> match = unused.stream().filter(r -> r.getCodeHash().equals(hashed)).findFirst();

            if (match.isPresent()) {
                RecoveryCode rc = match.get();
                rc.setUsedAt(Instant.now());
                recoveryCodeRepository.save(rc);
                valid = true;
                logSecurity(user.getId(), "RECOVERY_CODE_USED", ipAddress, userAgent, "Signed in using a recovery code");
            }
        }

        if (!valid) {
            return new LoginResult(false, "That code doesn't match. Please try again.", null, null, true, email, false);
        }

        Session session = sessionService.createSession(user.getId(), ipAddress, userAgent);
        logSecurity(user.getId(), "LOGIN_2FA", ipAddress, userAgent, "Completed two-step sign-in");

        return new LoginResult(true, "Signed in successfully.", session, user, false, null, user.getUsername() == null);
    }

    public Setup2faResult setup2fa(User user) {
        String base32 = totpService.generateBase32Secret();
        String username = user.getUsername() != null ? user.getUsername() : user.getEmail();
        String uri = totpService.generateOtpAuthUri(username, base32);
        return new Setup2faResult(base32, uri);
    }

    @Transactional
    public Confirm2faResult confirm2fa(User user, String base32Secret, String verificationCode, String ipAddress, String userAgent) {
        if (!totpService.verifyCode(base32Secret, verificationCode)) {
            throw new IllegalArgumentException("That code doesn't match. Please check your authenticator app.");
        }

        byte[] encryptedSecret = totpService.encryptSecret(base32Secret);
        user.setTotpSecretEnc(encryptedSecret);
        user.setTotpEnabledAt(Instant.now());
        userRepository.save(user);

        // Delete any existing recovery codes and generate 10 new ones (AU-4)
        recoveryCodeRepository.deleteAllByUserId(user.getId());
        List<String> plainCodes = totpService.generateRecoveryCodes(10);
        for (String c : plainCodes) {
            RecoveryCode entity = new RecoveryCode();
            entity.setUserId(user.getId());
            entity.setCodeHash(totpService.hashRecoveryCode(c));
            recoveryCodeRepository.save(entity);
        }

        logSecurity(user.getId(), "2FA_ENABLED", ipAddress, userAgent, "Two-step verification enabled");
        return new Confirm2faResult(plainCodes);
    }

    @Transactional
    public void disable2fa(User user, Session session, String ipAddress, String userAgent) {
        requireStepUp(session);

        user.setTotpSecretEnc(null);
        user.setTotpEnabledAt(null);
        userRepository.save(user);
        recoveryCodeRepository.deleteAllByUserId(user.getId());

        logSecurity(user.getId(), "2FA_DISABLED", ipAddress, userAgent, "Two-step verification disabled");
    }

    @Transactional
    public void setPassword(User user, Session session, String newPassword, String ipAddress, String userAgent) {
        requireStepUp(session);
        argon2Service.validatePassword(newPassword);

        user.setPasswordHash(argon2Service.hash(newPassword));
        userRepository.save(user);

        logSecurity(user.getId(), "PASSWORD_CHANGED", ipAddress, userAgent, "Password set or changed");
    }

    @Transactional
    public void deleteAccount(User user, Session session, String ipAddress, String userAgent) {
        requireStepUp(session);

        logSecurity(user.getId(), "ACCOUNT_DELETED", ipAddress, userAgent, "Account deleted");
        sessionService.revokeAllSessions(user.getId());
        userRepository.delete(user);
    }

    public void requireStepUp(Session session) {
        if (!sessionService.isStepUpValid(session)) {
            throw new IllegalStateException("To change this, enter the code we just emailed you (or your authenticator code if two-step is on).");
        }
    }

    private void logSecurity(Long userId, String eventType, String ip, String ua, String detail) {
        SecurityLog log = SecurityLog.of(userId, eventType, ip, ua, detail);
        securityLogRepository.save(log);
    }
}
