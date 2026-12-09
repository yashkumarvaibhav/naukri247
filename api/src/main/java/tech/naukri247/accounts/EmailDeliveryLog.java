package tech.naukri247.accounts;

import java.sql.Timestamp;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.stereotype.Component;
import org.springframework.transaction.PlatformTransactionManager;
import org.springframework.transaction.TransactionDefinition;
import org.springframework.transaction.support.TransactionTemplate;

/**
 * Delivery facts written by the sender. The address, subject and body are never stored. The row
 * commits on its own so a later rollback cannot drop the fact that a message was handed off.
 */
@Component
public class EmailDeliveryLog {
  static volatile EmailDeliveryLog instance;

  private final JdbcTemplate db;
  private final java.time.Clock clock;
  private final TransactionTemplate independent;

  EmailDeliveryLog(JdbcTemplate db, java.time.Clock clock, PlatformTransactionManager tx) {
    this.db = db;
    this.clock = clock;
    independent = new TransactionTemplate(tx);
    independent.setPropagationBehavior(TransactionDefinition.PROPAGATION_REQUIRES_NEW);
    instance = this;
  }

  /** The active sender calls this. A missing context is recorded as {@code other}. */
  public static void observe(String status, String providerMessageId) {
    EmailDeliveryLog log = instance;
    if (log != null) log.write(status, providerMessageId);
  }

  private void write(String status, String providerMessageId) {
    EmailContext.Meta meta = EmailContext.current();
    String type = meta == null ? "other" : meta.type();
    Long account = meta == null ? null : meta.accountId();
    String stored = status.equals("accepted") ? "accepted" : "failed";
    independent.execute(
        ignored -> {
          db.update(
              """
              INSERT INTO jobs.email_delivery_events(account_id, type, provider_message_id, status, at)
              VALUES (?,?,?,?,?)
              """,
              account,
              type,
              providerMessageId,
              stored,
              Timestamp.from(clock.instant()));
          return null;
        });
  }
}

final class EmailContext {
  record Meta(Long accountId, String type) {}

  private static final ThreadLocal<Meta> CURRENT = new ThreadLocal<>();

  private EmailContext() {}

  static void run(Long accountId, String type, Runnable work) {
    CURRENT.set(new Meta(accountId, type));
    try {
      work.run();
    } finally {
      CURRENT.remove();
    }
  }

  static Meta current() {
    return CURRENT.get();
  }
}
