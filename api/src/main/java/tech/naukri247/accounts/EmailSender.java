package tech.naukri247.accounts;

public interface EmailSender {
  void send(String email, String code);

  /** A non-code message. The default keeps older senders working. */
  default void sendText(String email, String subject, String text) {
    send(email, text);
  }
}
