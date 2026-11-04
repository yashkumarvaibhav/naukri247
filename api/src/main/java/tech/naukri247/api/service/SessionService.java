package tech.naukri247.api.service;

import org.springframework.beans.factory.annotation.Value;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import tech.naukri247.api.entity.Session;
import tech.naukri247.api.repository.SessionRepository;

import java.security.SecureRandom;
import java.time.Duration;
import java.time.Instant;
import java.util.HexFormat;
import java.util.List;
import java.util.Optional;

@Service
public class SessionService {

    private final SessionRepository sessionRepository;
    private final SecureRandom secureRandom = new SecureRandom();

    private final String cookieName;
    private final boolean cookieSecure;

    private static final Duration SESSION_DURATION = Duration.ofDays(30);
    private static final Duration STEP_UP_DURATION = Duration.ofMinutes(15);

    public record SessionInfo(String id, boolean current, Instant createdAt, Instant lastActiveAt, Instant expiresAt, String ipAddress, String userAgent) {}

    public SessionService(
            SessionRepository sessionRepository,
            @Value("${app.cookie.name:naukri247_session}") String cookieName,
            @Value("${app.cookie.secure:false}") boolean cookieSecure) {
        this.sessionRepository = sessionRepository;
        this.cookieName = cookieName;
        this.cookieSecure = cookieSecure;
    }

    public String getCookieName() {
        return cookieName;
    }

    public boolean isCookieSecure() {
        return cookieSecure;
    }

    @Transactional
    public Session createSession(Long userId, String ipAddress, String userAgent) {
        byte[] tokenBytes = new byte[32];
        secureRandom.nextBytes(tokenBytes);
        String sessionId = HexFormat.of().formatHex(tokenBytes);

        Instant now = Instant.now();
        Session session = new Session();
        session.setId(sessionId);
        session.setUserId(userId);
        session.setCreatedAt(now);
        session.setLastActiveAt(now);
        session.setExpiresAt(now.plus(SESSION_DURATION));
        session.setIpAddress(ipAddress);
        session.setUserAgent(userAgent);

        return sessionRepository.save(session);
    }

    @Transactional
    public Optional<Session> getValidSession(String sessionId) {
        if (sessionId == null || sessionId.isBlank()) return Optional.empty();
        Instant now = Instant.now();
        Optional<Session> sessionOpt = sessionRepository.findByIdAndExpiresAtAfter(sessionId, now);

        if (sessionOpt.isPresent()) {
            Session session = sessionOpt.get();
            // 30-day sliding expiry (AU-7): update last active and slide expiry if active > 1 day ago
            if (Duration.between(session.getLastActiveAt(), now).toHours() >= 12) {
                session.setLastActiveAt(now);
                session.setExpiresAt(now.plus(SESSION_DURATION));
                sessionRepository.save(session);
            }
        }
        return sessionOpt;
    }

    @Transactional
    public void recordStepUp(String sessionId) {
        sessionRepository.findById(sessionId).ifPresent(s -> {
            s.setStepUpAt(Instant.now());
            sessionRepository.save(s);
        });
    }

    public boolean isStepUpValid(Session session) {
        if (session == null || session.getStepUpAt() == null) return false;
        return Duration.between(session.getStepUpAt(), Instant.now()).compareTo(STEP_UP_DURATION) <= 0;
    }

    @Transactional
    public void revokeSession(String sessionId) {
        if (sessionId != null) {
            sessionRepository.deleteById(sessionId);
        }
    }

    @Transactional
    public int revokeOtherSessions(Long userId, String currentSessionId) {
        return sessionRepository.deleteAllByUserIdAndIdNot(userId, currentSessionId);
    }

    @Transactional
    public int revokeAllSessions(Long userId) {
        return sessionRepository.deleteAllByUserId(userId);
    }

    public List<SessionInfo> listSessions(Long userId, String currentSessionId) {
        return sessionRepository.findAllByUserId(userId).stream()
                .map(s -> new SessionInfo(
                        s.getId(),
                        s.getId().equals(currentSessionId),
                        s.getCreatedAt(),
                        s.getLastActiveAt(),
                        s.getExpiresAt(),
                        s.getIpAddress(),
                        s.getUserAgent()
                ))
                .toList();
    }
}
