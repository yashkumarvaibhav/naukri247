package tech.naukri247.accounts;

import com.nimbusds.jose.util.JSONObjectUtils;
import java.net.URI;
import java.net.http.*;
import java.time.Duration;
import java.util.Map;
import java.util.UUID;
import org.springframework.stereotype.Component;

@Component
public class ResendEmailSender implements EmailSender, AlertEmailSender {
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
    try {
      int status =
          submit(
              email,
              "Your naukri24x7 sign-in code",
              "Your naukri24x7 code is "
                  + code
                  + ". It works for 10 minutes. If you did not ask for this, ignore this email.",
              null);
      if (status < 200 || status >= 300) {
        EmailDeliveryLog.observe("failed", null);
        throw new IllegalStateException("Email unavailable");
      }
      EmailDeliveryLog.observe("accepted", null);
    } catch (InterruptedException ignored) {
      Thread.currentThread().interrupt();
      EmailDeliveryLog.observe("failed", null);
      throw new IllegalStateException("Email unavailable");
    } catch (IllegalStateException e) {
      throw e;
    } catch (Exception ignored) {
      EmailDeliveryLog.observe("failed", null);
      throw new IllegalStateException("Email unavailable");
    }
  }

  @Override
  public void sendText(String email, String subject, String text) {
    if (settings.resendKey.isBlank()) throw new IllegalStateException("Email unavailable");
    try {
      int status = submit(email, subject, text, null);
      if (status < 200 || status >= 300) {
        EmailDeliveryLog.observe("failed", null);
        throw new IllegalStateException("Email unavailable");
      }
      EmailDeliveryLog.observe("accepted", null);
    } catch (InterruptedException ignored) {
      Thread.currentThread().interrupt();
      EmailDeliveryLog.observe("failed", null);
      throw new IllegalStateException("Email unavailable");
    } catch (IllegalStateException e) {
      throw e;
    } catch (Exception ignored) {
      EmailDeliveryLog.observe("failed", null);
      throw new IllegalStateException("Email unavailable");
    }
  }

  @Override
  public Outcome sendDigest(String address, String text, UUID attempt) {
    Outcome outcome = Outcome.UNCERTAIN;
    try {
      int status = submit(address, "New Strong matches on naukri24x7", text, "digest/" + attempt);
      if (status >= 200 && status < 300) outcome = Outcome.ACCEPTED;
      // Resend documents these statuses as a rejected request. Treat all other errors,
      // including conflicts, timeouts and server errors, as potentially accepted.
      else if (status == 400 || status == 401 || status == 403 || status == 422 || status == 429)
        outcome = Outcome.REJECTED;
    } catch (InterruptedException ignored) {
      Thread.currentThread().interrupt();
    } catch (Exception ignored) {
      // Provider errors and request metadata can contain private fields.
    }
    EmailDeliveryLog.observe(outcome == Outcome.ACCEPTED ? "accepted" : "failed", null);
    return outcome;
  }

  private int submit(String email, String subject, String text, String idempotencyKey)
      throws java.io.IOException, InterruptedException {
    String body =
        JSONObjectUtils.toJSONString(
            Map.of(
                "from",
                settings.from,
                "to",
                new String[] {email},
                "subject",
                subject,
                "text",
                text));
    var request =
        HttpRequest.newBuilder(URI.create("https://api.resend.com/emails"))
            .timeout(Duration.ofSeconds(10))
            .header("Authorization", "Bearer " + settings.resendKey)
            .header("Content-Type", "application/json")
            .POST(HttpRequest.BodyPublishers.ofString(body));
    if (idempotencyKey != null) request.header("Idempotency-Key", idempotencyKey);
    return client.send(request.build(), HttpResponse.BodyHandlers.discarding()).statusCode();
  }
}
