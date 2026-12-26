package tech.naukri247.accounts;

import org.springframework.stereotype.Component;

/**
 * The single place in the API that answers whether an account may receive daily job alert mails.
 * Separate from the person's own on/off choice. Today: yes for all accounts. Later: paying
 * accounts only.
 */
@Component
class AlertEntitlement {
  boolean mayReceiveAlert(long accountId) {
    return true;
  }
}
