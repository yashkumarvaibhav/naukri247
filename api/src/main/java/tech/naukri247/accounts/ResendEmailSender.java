package tech.naukri247.accounts;

import com.nimbusds.jose.util.JSONObjectUtils;
import java.net.URI;
import java.net.http.*;
import java.time.Duration;
import java.util.LinkedHashMap;
import java.util.Map;
import java.util.UUID;
import org.springframework.stereotype.Component;

@Component
public class ResendEmailSender implements EmailSender, AlertEmailSender {
  private final Settings settings;
  private final BrandedMails mails;
  private final HttpClient client =
      HttpClient.newBuilder()
          .connectTimeout(Duration.ofSeconds(5))
          .followRedirects(HttpClient.Redirect.NEVER)
          .build();

  ResendEmailSender(Settings settings) {
    this.settings = settings;
    mails = BrandedMails.of(settings);
  }

  public void send(String email, String code) {
    deliver(
        plain(
            email,
            "Your naukri24x7 sign-in code",
            "Your naukri24x7 code is "
                + code
                + ". It works for 10 minutes. If you did not ask for this, ignore this email."));
  }

  @Override
  public void sendCode(String email, String purpose, String code) {
    if (mails == null) send(email, code);
    else sendMail(email, mails.code(purpose, code));
  }

  @Override
  public void sendText(String email, String subject, String text) {
    deliver(plain(email, subject, text));
  }

  @Override
  public void sendMail(String email, Mail mail) {
    deliver(branded(email, mail), null);
  }

  @Override
  public void sendMail(String email, Mail mail, String idempotencyKey) {
    deliver(branded(email, mail), idempotencyKey);
  }

  @Override
  public Outcome sendMailWithOutcome(String email, Mail mail, String idempotencyKey) {
    if (settings.resendKey.isBlank()) return Outcome.REJECTED;
    return sendWithOutcome(branded(email, mail), idempotencyKey);
  }

  private void deliver(Map<String, Object> message) {
    deliver(message, null);
  }

  private void deliver(Map<String, Object> message, String idempotencyKey) {
    if (settings.resendKey.isBlank()) throw new IllegalStateException("Email unavailable");
    try {
      int status = submit(message, idempotencyKey);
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
    return sendWithOutcome(
        plain(address, "New Strong matches on naukri24x7", text), "digest/" + attempt);
  }

  @Override
  public Outcome sendDigest(String address, Mail mail, UUID attempt) {
    return sendWithOutcome(branded(address, mail), "digest/" + attempt);
  }

  static boolean isRejectedStatus(int status) {
    // Resend documents these statuses as a rejected request. Treat all other errors,
    // including conflicts, timeouts and server errors, as potentially accepted.
    return status == 400 || status == 401 || status == 403 || status == 422 || status == 429;
  }

  private Outcome sendWithOutcome(Map<String, Object> message, String idempotencyKey) {
    Outcome outcome = Outcome.UNCERTAIN;
    try {
      int status = submit(message, idempotencyKey);
      if (status >= 200 && status < 300) outcome = Outcome.ACCEPTED;
      else if (isRejectedStatus(status)) outcome = Outcome.REJECTED;
    } catch (InterruptedException ignored) {
      Thread.currentThread().interrupt();
    } catch (Exception ignored) {
      // Provider errors and request metadata can contain private fields.
    }
    EmailDeliveryLog.observe(outcome == Outcome.ACCEPTED ? "accepted" : "failed", null);
    return outcome;
  }

  /** The request from before branded mails. */
  private Map<String, Object> plain(String email, String subject, String text) {
    return Map.of(
        "from", settings.from, "to", new String[] {email}, "subject", subject, "text", text);
  }

  private Map<String, Object> branded(String email, Mail mail) {
    var message = new LinkedHashMap<>(plain(email, mail.subject(), mail.text()));
    message.put(
        "from", settings.from.contains("<") ? settings.from : "naukri24x7 <" + settings.from + ">");
    message.put("html", mail.html());
    // One click in the mail app (RFC 8058). The provider sends its POST to this same address.
    if (mail.unsubscribe() != null)
      message.put(
          "headers",
          Map.of(
              "List-Unsubscribe",
              "<" + mail.unsubscribe().address() + ">",
              "List-Unsubscribe-Post",
              "List-Unsubscribe=One-Click"));
    return message;
  }

  private int submit(Map<String, Object> message, String idempotencyKey)
      throws java.io.IOException, InterruptedException {
    String body = JSONObjectUtils.toJSONString(message);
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
