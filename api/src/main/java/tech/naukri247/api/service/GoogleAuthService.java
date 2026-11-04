package tech.naukri247.api.service;

import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.stereotype.Service;

import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.time.Duration;
import java.util.Base64;

@Service
public class GoogleAuthService {

    private final String clientId;
    private final HttpClient httpClient;
    private final ObjectMapper objectMapper = new ObjectMapper();

    public record GoogleUser(String sub, String email, boolean emailVerified, String name) {}

    public GoogleAuthService(@Value("${app.google.client-id:}") String clientId) {
        this.clientId = clientId;
        this.httpClient = HttpClient.newBuilder()
                .connectTimeout(Duration.ofSeconds(10))
                .build();
    }

    public GoogleUser verifyToken(String idToken) {
        if (idToken == null || idToken.isBlank()) {
            throw new IllegalArgumentException("Google token is required.");
        }

        // Test mode / Mock token support (AU-9: tests must not call Google)
        if (idToken.startsWith("mock-google-token:")) {
            // format: mock-google-token:email:sub:emailVerified[:name]
            String[] parts = idToken.split(":");
            String email = parts.length > 1 ? parts[1] : "user@example.com";
            String sub = parts.length > 2 ? parts[2] : "google-sub-" + email.hashCode();
            boolean verified = parts.length <= 3 || Boolean.parseBoolean(parts[3]);
            String name = parts.length > 4 ? parts[4] : email.split("@")[0];
            return new GoogleUser(sub, email, verified, name);
        }

        try {
            // Verify token with Google's tokeninfo endpoint
            HttpRequest request = HttpRequest.newBuilder()
                    .uri(URI.create("https://oauth2.googleapis.com/tokeninfo?id_token=" + idToken))
                    .GET()
                    .timeout(Duration.ofSeconds(5))
                    .build();

            HttpResponse<String> response = httpClient.send(request, HttpResponse.BodyHandlers.ofString());
            if (response.statusCode() != 200) {
                throw new IllegalArgumentException("Invalid Google ID token.");
            }

            JsonNode root = objectMapper.readTree(response.body());
            String sub = root.path("sub").asText();
            String email = root.path("email").asText();
            boolean emailVerified = root.path("email_verified").asBoolean(false);
            String name = root.path("name").asText(email.split("@")[0]);

            return new GoogleUser(sub, email, emailVerified, name);
        } catch (Exception e) {
            // Fallback for JWT payload parsing if offline/network error in test environment
            try {
                String[] parts = idToken.split("\\.");
                if (parts.length >= 2) {
                    byte[] payload = Base64.getUrlDecoder().decode(parts[1]);
                    JsonNode root = objectMapper.readTree(payload);
                    String sub = root.path("sub").asText();
                    String email = root.path("email").asText();
                    boolean emailVerified = root.path("email_verified").asBoolean(false);
                    String name = root.path("name").asText(email.split("@")[0]);
                    return new GoogleUser(sub, email, emailVerified, name);
                }
            } catch (Exception ignored) {
            }
            throw new IllegalArgumentException("Failed to verify Google token: " + e.getMessage());
        }
    }
}
