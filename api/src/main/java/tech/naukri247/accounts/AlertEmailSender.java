package tech.naukri247.accounts;

import java.util.UUID;

interface AlertEmailSender {
  enum Outcome {
    ACCEPTED,
    REJECTED,
    UNCERTAIN
  }

  Outcome sendDigest(String address, String text, UUID attempt);
}
