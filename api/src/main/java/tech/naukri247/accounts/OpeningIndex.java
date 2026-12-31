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

/** One immutable public ID index per API. Never cache account eligibility or tracker state. */
final class OpeningIndex {
  static final String ORDERED =
      "WITH m AS MATERIALIZED (SELECT group_id,member_id FROM jobs.published_openings"
          + " CROSS JOIN unnest(members) u(member_id)), d AS MATERIALIZED ("
          + Publication.OPENING_KEYS
          + ") SELECT group_id,id FROM m JOIN d ON d.id=m.member_id ORDER BY group_id,"
          + "CASE WHEN posting IS NOT NULL THEN date_value END DESC NULLS LAST,"
          + " (discovery AT TIME ZONE 'Asia/Kolkata')::date DESC,id";

  private record Stamp(Instant refresh, long revision) {}

  private record Copy(Instant until, Stamp refresh, Map<Long, List<Long>> members) {}

  private volatile Copy current;
  private volatile Copy browseCopy;
  private final AtomicBoolean loading = new AtomicBoolean();
  private final Clock clock;
  private final TransactionTemplate nested;

  OpeningIndex(Clock clock, PlatformTransactionManager manager) {
    this.clock = clock;
    nested = new TransactionTemplate(manager);
    nested.setPropagationBehavior(TransactionDefinition.PROPAGATION_NESTED);
  }

  void clear() {
    current = browseCopy = null;
  }

  // Browse already computes publication keys. Share only the public families and
  // let that same statement order their eligible members, even on a cold start.
  Map<Long, List<Long>> browse(JdbcTemplate db) {
    try {
      return nested.execute(status -> index(db, false));
    } catch (DataAccessException failure) {
      return Map.of();
    }
  }

  OpeningGroups export(JdbcTemplate db) {
    return nested.execute(
        status -> {
          // Roll back even on success to restore the outer statement timeout.
          status.setRollbackOnly();
          db.execute("SET LOCAL statement_timeout = '4s'");
          return select(db, null, null, "", List.of());
        });
  }

  OpeningGroups ranked(JdbcTemplate db, long user) {
    return load(db, user, null, "", List.of());
  }

  OpeningGroups load(JdbcTemplate db, Long user, Long detail, String where, List<Object> args) {
    try {
      // A failed optional query must not abort the digest transaction.
      if (TransactionSynchronizationManager.isActualTransactionActive())
        return nested.execute(status -> select(db, user, detail, where, args));
      return select(db, user, detail, where, args);
    } catch (DataAccessException failure) {
      return new OpeningGroups();
    }
  }

  private OpeningGroups select(
      JdbcTemplate db, Long user, Long detail, String where, List<Object> args) {
    var members = index(db, true);
    if (detail != null && !members.containsKey(detail)) return new OpeningGroups();
    return OpeningGroups.select(db, members, user, detail, where, args);
  }

  private Map<Long, List<Long>> index(JdbcTemplate db, boolean order) {
    var previous = order ? current : browseCopy;
    if (!loading.compareAndSet(false, true)) return previous == null ? Map.of() : previous.members;
    try {
      previous = order ? current : browseCopy;
      var now = clock.instant();
      var stamp =
          db.queryForObject(
              """
              SELECT refreshed_at,
                has_any_column_privilege(current_user,to_regclass('jobs.published_openings'),'SELECT'),
                (SELECT revision FROM jobs.published_hold_revision)
              FROM jobs.catalog_status
              """,
              (rs, i) -> {
                if (!rs.getBoolean(2)) return null;
                var value = rs.getObject(1, OffsetDateTime.class);
                return new Stamp(value == null ? Instant.MIN : value.toInstant(), rs.getLong(3));
              });
      if (stamp == null) {
        clear();
        return Map.of();
      }
      if (previous != null && previous.refresh.equals(stamp) && now.isBefore(previous.until))
        return previous.members;
      // Other readers need IDs in publication order. A literal day uses date_value, not
      // a UTC conversion. Within a day, time of day has no vote.
      var grouped = new LinkedHashMap<Long, List<Long>>();
      db.query(
          !order
              ? "SELECT group_id,id FROM jobs.published_openings CROSS JOIN unnest(members) m(id)"
              : ORDERED,
          rs -> {
            grouped.computeIfAbsent(rs.getLong(1), ignored -> new ArrayList<>()).add(rs.getLong(2));
          });
      var next = new LinkedHashMap<Long, List<Long>>();
      for (var group : grouped.values()) {
        var ids = List.copyOf(group);
        for (long id : ids) next.put(id, ids);
      }
      var nextCopy = new Copy(now.plusSeconds(300), stamp, Collections.unmodifiableMap(next));
      if (order) current = nextCopy;
      browseCopy = nextCopy;
      return nextCopy.members;
    } catch (DataAccessException failure) {
      clear();
      throw failure;
    } finally {
      loading.set(false);
    }
  }
}
