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

  static OpeningGroups select(
      JdbcTemplate db,
      Map<Long, List<Long>> members,
      Long user,
      Long detail,
      String where,
      List<Object> args) {
    var result = new OpeningGroups();
    if (members.isEmpty()) return result;
    Collection<Long> candidates = detail == null ? members.keySet() : members.get(detail);
    var params = new ArrayList<Object>();
    params.add(ids(candidates));
    params.addAll(args);
    boolean pin = user != null && detail == null;
    if (pin) params.add(user);
    // Ranking and digest intersect these IDs with their own eligible rows.
    // For detail and browse, check publication and the account before counting.
    // 048 enforces the same visibility gates without building the card facts.
    // Only a filtered browse needs the wider publication view.
    String prefix = "";
    String published = "";
    if (!where.isEmpty()) {
      String source =
          where.equals(" WHERE " + Tracker.visibleJob("published_jobs.id"))
              ? "id FROM jobs.published_job_dates"
              : "* FROM jobs.published_jobs";
      if (candidates.size() > Jobs.PAGE) {
        prefix = "WITH published_jobs AS MATERIALIZED (SELECT " + source + ") ";
        published = " JOIN published_jobs ON published_jobs.id=m.member_id";
      } else {
        published =
            " CROSS JOIN LATERAL (SELECT "
                + source
                + " WHERE id=m.member_id LIMIT 1) published_jobs";
      }
    }
    String sql =
        prefix
            + "SELECT member_id FROM unnest(?::bigint[]) WITH ORDINALITY m(member_id,ord)"
            + published
            + where
            + " ORDER BY "
            + (pin
                ? "EXISTS (SELECT FROM app.applications a WHERE a.user_id=? AND"
                    + " a.job_id=m.member_id) DESC,"
                : "")
            + "m.ord";
    db.query(
        sql,
        rs -> {
          long id = rs.getLong(1);
          long group = members.get(id).getFirst();
          result.families.put(id, group);
          var list = result.groups.computeIfAbsent(group, ignored -> new ArrayList<>());
          list.add(id);
          result.ranks.put(id, list.size());
        },
        params.toArray());
    return result;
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
