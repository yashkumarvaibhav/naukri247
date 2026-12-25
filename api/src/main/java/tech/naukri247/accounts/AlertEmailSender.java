package tech.naukri247.accounts;

import java.util.UUID;

interface AlertEmailSender {
  enum Outcome {
    ACCEPTED,
    REJECTED,
    UNCERTAIN
  }

  Outcome sendDigest(String address, String text, UUID attempt);

  /** The branded digest. The default keeps older senders working with its plain text. */
  default Outcome sendDigest(String address, Mail mail, UUID attempt) {
    return sendDigest(address, mail.text(), attempt);
  }
}
