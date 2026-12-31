package tech.naukri247.accounts;

import java.util.*;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.jdbc.support.SqlArrayValue;

/** Request-local membership. No title, description, profile or cross-account choice is cached. */
final class OpeningGroups {
  private final Map<Long, Long> families = new HashMap<>();
  private final Map<Long, List<Long>> groups = new HashMap<>();
  private final Map<Long, Integer> ranks = new HashMap<>();

  static SqlArrayValue ids(Collection<Long> ids) {
    return new SqlArrayValue("bigint", ids.toArray());
  }

  // An older crawler exposes no reliable identity. Keep all of its rows separate.
  static OpeningGroups load(
      JdbcTemplate db, Long user, Long detail, String where, List<Object> args) {
    var result = new OpeningGroups();
    if (!Boolean.TRUE.equals(
        db.queryForObject(
            "SELECT"
                + " has_any_column_privilege(current_user,to_regclass('jobs.published_openings'),'SELECT')",
            Boolean.class))) return result;
    Map<Long, Long> candidates = new HashMap<>();
    db.query(
        "SELECT group_id,members FROM jobs.published_openings",
        rs -> {
          var members = (Long[]) rs.getArray(2).getArray();
          if (detail != null && !Arrays.asList(members).contains(detail)) return;
          for (long id : members) candidates.put(id, rs.getLong(1));
        });
    if (candidates.isEmpty()) return result;
    var params = new ArrayList<Object>();
    params.addAll(args);
    params.add(ids(candidates.keySet()));
    boolean pin = user != null && detail == null;
    if (pin) params.add(user);
    // Date evidence stays in the publication projection. Within one calendar day the
    // time of day has no vote. A literal day uses date_value, not a UTC conversion.
    // Restrict the second barrier independently, as in the ranked window read.
    String published =
        " JOIN LATERAL (SELECT * FROM jobs.published_jobs WHERE id=dates.id LIMIT 1)"
            + " published_jobs USING(id)";
    String sql =
        "SELECT id FROM "
            + Publication.PROJECTION
            + (where.isEmpty() ? " WHERE true" : published + where)
            + " AND id=ANY(?::bigint[]) ORDER BY "
            + (pin
                ? "EXISTS (SELECT FROM app.applications a WHERE a.user_id=? AND a.job_id=dates.id)"
                      + " DESC,"
                : "")
            + "CASE WHEN posting IS NOT NULL THEN date_value END DESC NULLS LAST,"
            + "(discovery AT TIME ZONE 'Asia/Kolkata')::date DESC,id";
    db.query(
        sql,
        rs -> {
          long id = rs.getLong(1);
          long group = candidates.get(id);
          result.families.put(id, group);
          var list = result.groups.computeIfAbsent(group, ignored -> new ArrayList<>());
          list.add(id);
          result.ranks.put(id, list.size());
        },
        params.toArray());
    return result;
  }

  static OpeningGroups ranked(JdbcTemplate db, long user) {
    return load(db, user, null, "", List.of());
  }

  long family(long id) {
    return families.getOrDefault(id, id);
  }

  int rank(long id) {
    return ranks.getOrDefault(id, 1);
  }

  List<Long> members(long id) {
    return groups.getOrDefault(families.get(id), List.of());
  }

  Collection<Long> others() {
    var others = new ArrayList<Long>();
    for (var group : groups.values()) others.addAll(group.subList(1, group.size()));
    return others;
  }

  // Preserve the exact sorted position and score of the chosen eligible opening.
  // Contiguous fallback rows retain their own scoring bytes and cost one bit per ID.
  List<MatchingJobs.Ranked> arrange(List<MatchingJobs.Ranked> sorted, BitSet siblings) {
    if (groups.isEmpty()) return sorted;
    var found = new HashMap<Long, MatchingJobs.Ranked>();
    for (var row : sorted) if (families.containsKey(row.id())) found.put(row.id(), row);
    if (found.isEmpty()) return sorted;
    for (var group : groups.values()) group.removeIf(id -> !found.containsKey(id));
    var result = new ArrayList<MatchingJobs.Ranked>(sorted.size());
    for (var row : sorted) {
      var family = families.get(row.id());
      if (family == null) {
        result.add(row);
      } else {
        var group = groups.get(family);
        if (row.id() != group.getFirst()) continue;
        siblings.set(result.size() + 1, result.size() + group.size());
        for (var id : group) result.add(found.get(id));
      }
    }
    return result;
  }
}
