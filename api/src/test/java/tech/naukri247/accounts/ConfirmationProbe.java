package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.sql.Statement;
import java.time.Instant;
import java.time.ZoneId;
import java.util.ArrayList;
import java.util.List;

/** Synthetic sources only. Keep the public and matching expectations independent of the lookup. */
final class ConfirmationProbe {
  private record Seen(long id, Instant checked) {}

  static void checkFixtures(Statement s) throws Exception {
    // Last digits: 1/2 and 3/4 straddle the two IST midnights. A newer stale normal
    // source must not beat an older current Workday one (5). Both qualify for 6.
    s.executeUpdate(
        """
        UPDATE jobs.jobs SET posted_at=CASE WHEN id<>100015 THEN now()-interval '2 days' END,
          first_seen_at=now(), tech_unsure=(id=100011),
          apply_by=CASE WHEN id=100012 THEN date '2000-01-01' END
        WHERE id BETWEEN 100001 AND 100015
        """);
    s.executeUpdate(
        """
        INSERT INTO jobs.boards(company_id,platform,token,tenant,site)
        SELECT company_id,platform,token,tenant,site FROM jobs.jobs CROSS JOIN
          (VALUES ('workday','','probe-wd','Careers'),('lever','probe-q','',''))
          b(platform,token,tenant,site) WHERE id=100001
        """);
    s.executeUpdate(
        """
        DELETE FROM jobs.job_sources WHERE job_id IN (100003,100004,100008,100013)
        """);
    s.executeUpdate(
        """
        UPDATE jobs.job_sources SET last_seen_at=
          (date_trunc('day',now() AT TIME ZONE 'Asia/Kolkata') -
           CASE job_id WHEN 100001 THEN interval '7 days'
             WHEN 100002 THEN interval '7 days 1 microsecond'
             WHEN 100005 THEN interval '8 days' WHEN 100007 THEN interval '9 days'
             WHEN 100014 THEN NULL ELSE interval '1 day' END) AT TIME ZONE 'Asia/Kolkata'
        WHERE job_id BETWEEN 100001 AND 100015
        """);
    s.executeUpdate(
        """
        INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,content_hash,last_seen_at)
        SELECT j.id,b.id,j.id::text,j.content_hash,
          (date_trunc('day',now() AT TIME ZONE 'Asia/Kolkata') -
           CASE j.id WHEN 100003 THEN interval '14 days'
             WHEN 100004 THEN interval '14 days 1 microsecond'
             WHEN 100005 THEN interval '12 days' WHEN 100006 THEN interval '2 hours'
             ELSE interval '3 hours' END) AT TIME ZONE 'Asia/Kolkata'
        FROM jobs.jobs j JOIN jobs.boards b ON
          (j.id BETWEEN 100003 AND 100006 AND b.tenant='probe-wd')
          OR (j.id IN (100007,100008) AND b.token='probe-q')
        """);
    // The only current source for 7 is quarantined, but a separate clean source exists.
    s.executeUpdate(
        """
        INSERT INTO jobs.board_quarantine(board_id,reason)
        SELECT id,'fixture quarantine' FROM jobs.boards WHERE token='probe-q'
        """);
    s.executeUpdate(
        "INSERT INTO jobs.publication_holds(job_id,reason,batch_id) VALUES (100009,'test','test')");
    s.executeUpdate(
        "INSERT INTO jobs.job_moderation(job_id,hidden,reason) VALUES (100010,true,'fixture hide')");
    Instant midnight;
    try (var row = s.executeQuery("SELECT (now() AT TIME ZONE 'Asia/Kolkata')::date")) {
      assertTrue(row.next());
      midnight = row.getDate(1).toLocalDate().atStartOfDay(ZoneId.of("Asia/Kolkata")).toInstant();
    }
    var before =
        List.of(14, 13, 12, 7, 6, 5, 4, 3, 2, 1, 15).stream()
            .map(n -> new Seen(100000 + n, null))
            .toList();
    var after =
        List.of(
            new Seen(100012, midnight.minusSeconds(86400)),
            new Seen(100007, midnight.minusSeconds(10800)),
            new Seen(100006, midnight.minusSeconds(7200)),
            new Seen(100005, midnight.minusSeconds(12 * 86400)),
            new Seen(100003, midnight.minusSeconds(14 * 86400)),
            new Seen(100001, midnight.minusSeconds(7 * 86400)),
            new Seen(100015, midnight.minusSeconds(86400)));
    assertVisibility(s, before);
    s.executeUpdate("INSERT INTO jobs.last_checked_backfill DEFAULT VALUES");
    assertVisibility(s, after);
  }

  private static void assertVisibility(Statement s, List<Seen> expected) throws Exception {
    // Expired ordinary jobs still have public dates. Matching alone drops them.
    for (boolean matching : List.of(false, true)) {
      String sql =
          "SELECT id,last_checked_at FROM jobs.published_jobs"
              + (matching ? " JOIN jobs.published_matching_jobs USING (id)" : "")
              + Publication.JOIN
              + " WHERE id BETWEEN 100001 AND 100015"
              + Publication.ORDER;
      var actual = new ArrayList<Seen>();
      try (var rows = s.executeQuery(sql)) {
        while (rows.next()) {
          var stamp = rows.getTimestamp(2);
          actual.add(new Seen(rows.getLong(1), stamp == null ? null : stamp.toInstant()));
        }
      }
      assertEquals(expected.stream().filter(r -> !matching || r.id != 100012).toList(), actual);
    }
  }
}
