package tech.naukri247.accounts;

import com.nimbusds.jose.util.JSONObjectUtils;
import java.net.URI;
import java.net.http.*;
import java.time.Duration;
import java.util.Map;
import org.springframework.stereotype.Component;

@Component
public class ResendEmailSender implements EmailSender {
  private final Settings settings;
  private final HttpClient client =
      HttpClient.newBuilder()
          .connectTimeout(Duration.ofSeconds(5))
          .followRedirects(HttpClient.Redirect.NEVER)
          .build();

  ResendEmailSender(Settings settings) {
    this.settings = settings;
  }

  public void send(String email, String code) {
    if (settings.resendKey.isBlank()) throw new IllegalStateException("Email unavailable");
    String body =
        JSONObjectUtils.toJSONString(
            Map.of(
                "from",
                settings.from,
                "to",
                new String[] {email},
                "subject",
                "Your naukri24x7 sign-in code",
                "text",
                "Your naukri24x7 code is "
                    + code
                    + ". It works for 10 minutes. If you did not ask for this, ignore this"
                    + " email."));
    try {
      var request =
          HttpRequest.newBuilder(URI.create("https://api.resend.com/emails"))
              .timeout(Duration.ofSeconds(10))
              .header("Authorization", "Bearer " + settings.resendKey)
              .header("Content-Type", "application/json")
              .POST(HttpRequest.BodyPublishers.ofString(body))
              .build();
      var response = client.send(request, HttpResponse.BodyHandlers.discarding());
      if (response.statusCode() < 200 || response.statusCode() >= 300)
        throw new IllegalStateException("Email unavailable");
    } catch (Exception e) {
      throw new IllegalStateException("Email unavailable");
    }
  }
}
