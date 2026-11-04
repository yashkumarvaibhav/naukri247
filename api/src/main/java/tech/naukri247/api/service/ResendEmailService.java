package tech.naukri247.api.service;

import org.springframework.beans.factory.annotation.Value;
import org.springframework.boot.autoconfigure.condition.ConditionalOnExpression;
import org.springframework.stereotype.Service;

import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.time.Duration;

@Service
@ConditionalOnExpression("!'${app.resend.api-key:}'.isEmpty()")
public class ResendEmailService implements EmailService {

    private final String apiKey;
    private final String fromEmail;
    private final HttpClient httpClient;

    public ResendEmailService(
            @Value("${app.resend.api-key}") String apiKey,
            @Value("${app.email.from:no-reply@naukri247.tech}") String fromEmail) {
        this.apiKey = apiKey;
        this.fromEmail = fromEmail;
        this.httpClient = HttpClient.newBuilder()
                .connectTimeout(Duration.ofSeconds(10))
                .build();
    }

    @Override
    public void sendVerificationCode(String toEmail, String code, String purpose) {
        String subject = "Your verification code: " + code + " — naukri247";
        String htmlBody = "<div style=\"font-family:sans-serif;max-width:480px;margin:0 auto;padding:24px;background:#15110f;color:#f5eee7;border-radius:12px;\">" +
                "<h2 style=\"color:#ff9b57;margin-top:0;\">naukri<b>247</b></h2>" +
                "<p>Your 6-digit verification code is:</p>" +
                "<div style=\"font-size:32px;font-weight:bold;letter-spacing:6px;background:#211813;padding:16px;text-align:center;border-radius:8px;color:#ff9b57;\">" +
                code + "</div>" +
                "<p style=\"color:#b4a79e;font-size:14px;margin-top:20px;\">This code works for 10 minutes. If you did not request it, you can safely ignore this email.</p>" +
                "</div>";

        String jsonPayload = String.format("""
                {
                  "from": "%s",
                  "to": ["%s"],
                  "subject": "%s",
                  "html": "%s"
                }
                """, fromEmail, toEmail, subject, htmlBody.replace("\"", "\\\""));

        try {
            HttpRequest request = HttpRequest.newBuilder()
                    .uri(URI.create("https://api.resend.com/emails"))
                    .header("Authorization", "Bearer " + apiKey)
                    .header("Content-Type", "application/json")
                    .POST(HttpRequest.BodyPublishers.ofString(jsonPayload))
                    .timeout(Duration.ofSeconds(10))
                    .build();

            httpClient.send(request, HttpResponse.BodyHandlers.discarding());
        } catch (Exception e) {
            // Log warning without failing caller (SE-4: no secrets/tokens in logs)
            System.err.println("Failed to send verification email via Resend: " + e.getMessage());
        }
    }
}
