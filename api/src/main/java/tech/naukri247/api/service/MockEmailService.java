package tech.naukri247.api.service;

import org.springframework.boot.autoconfigure.condition.ConditionalOnProperty;
import org.springframework.stereotype.Service;

import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;

@Service
@ConditionalOnProperty(name = "app.resend.api-key", havingValue = "", matchIfMissing = true)
public class MockEmailService implements EmailService {

    public record SentMessage(String toEmail, String code, String purpose, long timestamp) {}

    private final Map<String, SentMessage> latestByEmail = new ConcurrentHashMap<>();

    @Override
    public void sendVerificationCode(String toEmail, String code, String purpose) {
        latestByEmail.put(toEmail.toLowerCase(), new SentMessage(toEmail.toLowerCase(), code, purpose, System.currentTimeMillis()));
    }

    public SentMessage getLatestFor(String email) {
        return latestByEmail.get(email.toLowerCase());
    }

    public void clear() {
        latestByEmail.clear();
    }
}
