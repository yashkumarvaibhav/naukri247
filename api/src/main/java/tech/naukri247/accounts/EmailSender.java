package tech.naukri247.accounts;

public interface EmailSender {
  void send(String email, String code);
}
