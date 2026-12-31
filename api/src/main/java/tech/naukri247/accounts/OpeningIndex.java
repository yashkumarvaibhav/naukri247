package tech.naukri247.accounts;

import java.time.*;
import java.util.*;
import java.util.concurrent.atomic.AtomicBoolean;
import org.springframework.dao.DataAccessException;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.transaction.PlatformTransactionManager;
import org.springframework.transaction.TransactionDefinition;
import org.springframework.transaction.support.TransactionSynchronizationManager;
import org.springframework.transaction.support.TransactionTemplate;

/** One immutable public ID index per API. Never cache eligibility, ordering or tracker state. */
final class OpeningIndex {
  private record Copy(Instant until, Instant refresh, Map<Long, List<Long>> members) {}

  private volatile Copy current;
  private final AtomicBoolean loading = new AtomicBoolean();
  private final Clock clock;
  private final TransactionTemplate nested;

  OpeningIndex(Clock clock, PlatformTransactionManager manager) {
    this.clock = clock;
    nested = new TransactionTemplate(manager);
    nested.setPropagationBehavior(TransactionDefinition.PROPAGATION_NESTED);
  }

  void clear() {
    current = null;
  }

  OpeningGroups ranked(JdbcTemplate db, long user) {
    return load(db, user, null, "", List.of());
  }

  OpeningGroups load(JdbcTemplate db, Long user, Long detail, String where, List<Object> args) {
    try {
      // A failed optional query must not abort the digest or saved export transaction.
      if (TransactionSynchronizationManager.isActualTransactionActive())
        return nested.execute(status -> select(db, user, detail, where, args));
      return select(db, user, detail, where, args);
    } catch (DataAccessException failure) {
      return new OpeningGroups();
    }
  }

  private OpeningGroups select(
      JdbcTemplate db, Long user, Long detail, String where, List<Object> args) {
    var members = index(db);
    if (detail != null && !members.containsKey(detail)) return new OpeningGroups();
    return OpeningGroups.select(db, members, user, detail, where, args);
  }

  private Map<Long, List<Long>> index(JdbcTemplate db) {
    var previous = current;
    if (!loading.compareAndSet(false, true))
      return previous == null ? Map.of() : previous.members;
    try {
      previous = current;
      var now = clock.instant();
      var stamp =
          db.queryForObject(
              """
              SELECT refreshed_at,
                has_any_column_privilege(current_user,to_regclass('jobs.published_openings'),'SELECT')
              FROM jobs.catalog_status
              """,
              (rs, i) -> {
                if (!rs.getBoolean(2)) return null;
                var value = rs.getObject(1, OffsetDateTime.class);
                return value == null ? Instant.MIN : value.toInstant();
              });
      if (stamp == null) {
        clear();
        return Map.of();
      }
      if (previous != null && previous.refresh.equals(stamp) && now.isBefore(previous.until))
        return previous.members;
      var next = new HashMap<Long, List<Long>>();
      db.query(
          "SELECT group_id,members FROM jobs.published_openings",
          rs -> {
            var ids = List.of((Long[]) rs.getArray(2).getArray());
            for (long id : ids) next.put(id, ids);
          });
      current = new Copy(now.plusSeconds(300), stamp, Map.copyOf(next));
      return current.members;
    } catch (DataAccessException failure) {
      clear();
      throw failure;
    } finally {
      loading.set(false);
    }
  }
}
