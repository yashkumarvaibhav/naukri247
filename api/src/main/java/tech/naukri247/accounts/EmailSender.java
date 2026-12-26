package tech.naukri247.accounts;

public interface EmailSender {
  void send(String email, String code);

  /** A code with the purpose stored beside it. The default keeps older senders working. */
  default void sendCode(String email, String purpose, String code) {
    send(email, code);
  }

  /** A non-code message. The default keeps older senders working. */
  default void sendText(String email, String subject, String text) {
    send(email, text);
  }

  /** A finished branded mail. The default keeps older senders working with its plain text. */
  default void sendMail(String email, Mail mail) {
    sendText(email, mail.subject(), mail.text());
  }

  /** A finished branded mail with an optional provider idempotency key. */
  default void sendMail(String email, Mail mail, String idempotencyKey) {
    sendMail(email, mail);
  }

  /**
   * Sends a branded mail with an optional idempotency key, classifying accepted, clearly rejected,
   * and uncertain outcomes. Older senders treat thrown errors as uncertain so no mail is retried.
   */
  default AlertEmailSender.Outcome sendMailWithOutcome(
      String email, Mail mail, String idempotencyKey) {
    try {
      sendMail(email, mail, idempotencyKey);
      return AlertEmailSender.Outcome.ACCEPTED;
    } catch (RuntimeException ignored) {
      return AlertEmailSender.Outcome.UNCERTAIN;
    }
  }
}
