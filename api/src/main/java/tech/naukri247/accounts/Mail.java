package tech.naukri247.accounts;

/** A finished mail. This constructor is the last check before the provider gets it. */
record Mail(String subject, String text, String html, MailTemplate.Link unsubscribe) {
  Mail {
    if (subject.isBlank() || subject.length() > 150 || !subject.equals(MailTemplate.line(subject)))
      throw new IllegalArgumentException("Unsafe mail subject");
  }
}
