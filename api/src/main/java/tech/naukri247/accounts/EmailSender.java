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
}
