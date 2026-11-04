package tech.naukri247.api.service;

import org.springframework.beans.factory.annotation.Value;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import tech.naukri247.api.entity.EmailCode;
import tech.naukri247.api.repository.EmailCodeRepository;

import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.security.SecureRandom;
import java.time.Duration;
import java.time.Instant;
import java.util.HexFormat;
import java.util.Optional;

@Service
public class EmailCodeService {

    private final EmailCodeRepository emailCodeRepository;
    private final EmailService emailService;
    private final SecureRandom secureRandom = new SecureRandom();

    private final int rateLimitPerHour;
    private final int cooldownSeconds;
    private final int expiryMinutes;
    private final int maxAttempts;

    public EmailCodeService(
            EmailCodeRepository emailCodeRepository,
            EmailService emailService,
            @Value("${app.email.rate-limit-per-hour:5}") int rateLimitPerHour,
            @Value("${app.email.cooldown-seconds:60}") int cooldownSeconds,
            @Value("${app.email.expiry-minutes:10}") int expiryMinutes,
            @Value("${app.email.max-attempts:5}") int maxAttempts) {
        this.emailCodeRepository = emailCodeRepository;
        this.emailService = emailService;
        this.rateLimitPerHour = rateLimitPerHour;
        this.cooldownSeconds = cooldownSeconds;
        this.expiryMinutes = expiryMinutes;
        this.maxAttempts = maxAttempts;
    }

    public record SendResult(boolean success, String message, int cooldownRemainingSeconds) {}
    public record VerifyResult(boolean success, String message, int attemptsRemaining) {}

    @Transactional
    public SendResult sendCode(String rawEmail, String purpose, String ipAddress) {
        if (rawEmail == null || !rawEmail.contains("@")) {
            return new SendResult(true, "If this email can be used, we've sent a 6-digit code to it. It works for 10 minutes.", 0);
        }
        String email = rawEmail.trim().toLowerCase();
        Instant now = Instant.now();
        Instant oneHourAgo = now.minus(Duration.ofHours(1));

        // Check abuse limits (AU-6, AU-8): max 5 per hour per email and per IP
        long emailCount = emailCodeRepository.countRecentByEmail(email, oneHourAgo);
        long ipCount = ipAddress != null ? emailCodeRepository.countRecentByIp(ipAddress, oneHourAgo) : 0;

        if (emailCount >= rateLimitPerHour || ipCount >= rateLimitPerHour * 2L) {
            return new SendResult(false, "Too many tries. Please wait 2 minutes before trying again.", 120);
        }

        // Check resend cooldown (60 seconds)
        Optional<EmailCode> activeOpt = emailCodeRepository.findActiveByEmailAndPurpose(email, purpose, now);
        if (activeOpt.isPresent()) {
            EmailCode active = activeOpt.get();
            long elapsedSeconds = Duration.between(active.getCreatedAt(), now).toSeconds();
            if (elapsedSeconds < cooldownSeconds) {
                int remaining = (int) (cooldownSeconds - elapsedSeconds);
                return new SendResult(false, "Please wait " + remaining + " seconds before requesting a new code.", remaining);
            }
            // Mark older code used so only 1 active code per purpose (AU-6)
            emailCodeRepository.markAllUsedByEmailAndPurpose(email, purpose, now);
        }

        // Generate 6-digit code
        String code = String.format("%06d", secureRandom.nextInt(1_000_000));
        String codeHash = hashCode(code);

        EmailCode entity = new EmailCode();
        entity.setEmail(email);
        entity.setCodeHash(codeHash);
        entity.setPurpose(purpose);
        entity.setAttempts(0);
        entity.setMaxAttempts(maxAttempts);
        entity.setExpiresAt(now.plus(Duration.ofMinutes(expiryMinutes)));
        entity.setIpAddress(ipAddress);
        emailCodeRepository.save(entity);

        // Send via email service
        emailService.sendVerificationCode(email, code, purpose);

        return new SendResult(true, "If this email can be used, we've sent a 6-digit code to it. It works for 10 minutes.", cooldownSeconds);
    }

    @Transactional
    public VerifyResult verifyCode(String rawEmail, String purpose, String inputCode) {
        if (rawEmail == null || inputCode == null) {
            return new VerifyResult(false, "That code doesn't match. You have 0 tries left.", 0);
        }
        String email = rawEmail.trim().toLowerCase();
        Instant now = Instant.now();

        Optional<EmailCode> codeOpt = emailCodeRepository.findActiveByEmailAndPurpose(email, purpose, now);
        if (codeOpt.isEmpty()) {
            // Check if there was an expired code
            return new VerifyResult(false, "This code has expired. We've sent you a new one.", 0);
        }

        EmailCode code = codeOpt.get();
        if (code.getAttempts() >= code.getMaxAttempts()) {
            code.setUsedAt(now);
            emailCodeRepository.save(code);
            return new VerifyResult(false, "Too many tries. Please wait 2 minutes before trying again.", 0);
        }

        String inputHash = hashCode(inputCode.trim());
        if (MessageDigest.isEqual(inputHash.getBytes(StandardCharsets.UTF_8), code.getCodeHash().getBytes(StandardCharsets.UTF_8))) {
            code.setUsedAt(now);
            emailCodeRepository.save(code);
            return new VerifyResult(true, "Verified successfully.", code.getMaxAttempts() - code.getAttempts());
        }

        // Increment attempt
        int newAttempts = code.getAttempts() + 1;
        code.setAttempts(newAttempts);
        int remaining = Math.max(0, code.getMaxAttempts() - newAttempts);
        if (remaining == 0) {
            code.setUsedAt(now);
        }
        emailCodeRepository.save(code);

        return new VerifyResult(false, "That code doesn't match. You have " + remaining + " tries left.", remaining);
    }

    public static String hashCode(String code) {
        try {
            MessageDigest sha256 = MessageDigest.getInstance("SHA-256");
            byte[] hash = sha256.digest(code.trim().getBytes(StandardCharsets.UTF_8));
            return HexFormat.of().formatHex(hash);
        } catch (Exception e) {
            throw new IllegalStateException("Failed to hash code", e);
        }
    }
}
