package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.nio.file.Files;
import java.nio.file.Path;
import java.sql.Statement;
import java.time.Instant;
import java.time.ZoneId;
import java.util.ArrayList;
import java.util.List;

/** Synthetic sources only. Keep the public and matching expectations independent of the lookup. */
final class ConfirmationProbe implements AutoCloseable {
  private record View(long id, String grants, String body) {}

  // The real API login cannot see the inputs. Change only the private view body in the
  // disposable fixture. Keep its OID, grants and both public security barriers intact.
  private final Statement fixture;
  private final String original;
  private final String migrated;
  private final View installed;
  private boolean usingOriginal;

  ConfirmationProbe(Statement fixture) throws Exception {
    this.fixture = fixture;
    try (var row = fixture.executeQuery("SELECT current_database(),current_user")) {
      assertTrue(row.next());
      assertEquals("naukri247_test", row.getString(1));
      assertEquals("naukri247_crawler", row.getString(2));
    }
    installed = definition();
    var migration = Path.of("../crawler/internal/store/migrations/040_job_roles.sql");
    String sql = Files.readString(migration);
    int start = sql.indexOf("CREATE VIEW jobs.publication_candidates AS");
    String body = sql.substring(start, sql.indexOf(';', start));
    original = body.replace("CREATE VIEW", "CREATE OR REPLACE VIEW");
    migrated = "CREATE OR REPLACE VIEW jobs.publication_candidates AS " + installed.body();
  }

  private View definition() throws Exception {
    try (var row =
        fixture.executeQuery(
            """
            SELECT oid,relacl,pg_get_viewdef(oid),
                   has_table_privilege('naukri247_api',oid,'SELECT')
            FROM pg_class
            WHERE oid='jobs.publication_candidates'::regclass
            """)) {
      assertTrue(row.next());
      assertFalse(row.getBoolean(4), "API must not see the private candidates");
      return new View(row.getLong(1), row.getString(2), row.getString(3));
    }
  }

  void select(boolean old) throws Exception {
    if (usingOriginal == old) return;
    fixture.execute(old ? original : migrated);
    usingOriginal = old;
    var current = definition();
    assertEquals(installed.id(), current.id());
    assertEquals(installed.grants(), current.grants());
    if (!old) assertEquals(installed, current);
  }

  @Override
  public void close() throws Exception {
    select(false);
    assertEquals(installed, definition());
  }

  record Seen(long id, Instant checked) {}

  static void checkFixtures(Statement s) throws Exception {
    // Last digits: 1/2 and 3/4 straddle the two IST midnights. A newer stale normal
    // source must not beat an older current Workday one (5). Both qualify for 6.
    s.executeUpdate(
        """
        UPDATE jobs.jobs SET posted_at=CASE WHEN id<>100015 THEN now()-interval '2 days' END,
          date_fact=CASE WHEN id<>100015 THEN jsonb_build_object(
            'kind','posted','source','jsonld.datePosted','precision','instant',
            'date',((now()-interval '2 days') AT TIME ZONE 'Asia/Kolkata')::date) END,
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
        "INSERT INTO jobs.job_moderation(job_id,hidden,reason) VALUES (100010,true,'fixture"
            + " hide')");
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
    for (var expected : List.of(before, after)) {
      if (expected == after)
        s.executeUpdate("INSERT INTO jobs.last_checked_backfill DEFAULT VALUES");
      for (String mode : List.of("off", "on")) {
        s.execute("SET LOCAL naukri247.broad_candidates = '" + mode + "'");
        assertVisibility(s, expected);
      }
      s.execute("SET LOCAL naukri247.broad_candidates = 'off'");
    }
  }

  // Run after both confirmation modes. Job 3 has an older proven posting and a
  // Workday source. Job 1 starts with a newer raw stamp on its ordinary source.
  static void checkUnprovenWorkdayLink(Statement s) throws Exception {
    assertEquals(
        1,
        s.executeUpdate(
            """
            UPDATE jobs.jobs SET date_fact=NULL, posted_at=now()-interval '1 day' WHERE id=100001
            """));
    String order =
        "SELECT id,date_kind,date_source,posting,can_notify FROM "
            + Publication.PROJECTION
            + " WHERE id IN (100001,100003)"
            + Publication.ORDER;
    try (var rows = s.executeQuery(order)) {
      assertTrue(rows.next());
      assertEquals(100001, rows.getLong(1));
      assertEquals("legacy.posted_at", rows.getString(3));
      assertNotNull(rows.getTimestamp(4));
      assertTrue(rows.next());
      assertEquals(100003, rows.getLong(1));
      assertFalse(rows.next());
    }
    assertEquals(
        1,
        s.executeUpdate(
            """
            INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,content_hash,last_seen_at)
            SELECT j.id,b.id,j.id::text,j.content_hash,now()
            FROM jobs.jobs j JOIN jobs.boards b ON b.tenant='probe-wd' WHERE j.id=100001
            """));
    try (var rows = s.executeQuery(order)) {
      assertTrue(rows.next());
      assertEquals(100003, rows.getLong(1));
      assertEquals("jsonld.datePosted", rows.getString(3));
      assertNotNull(rows.getTimestamp(4));
      assertTrue(rows.next());
      assertEquals(100001, rows.getLong(1));
      assertEquals("first_seen", rows.getString(2));
      assertEquals("first_seen_at", rows.getString(3));
      assertNull(rows.getTimestamp(4));
      assertFalse(rows.getBoolean(5));
      assertFalse(rows.next());
    }
  }

  private static void assertVisibility(Statement s, List<Seen> expected) throws Exception {
    // Expired ordinary jobs still have public dates. Matching alone drops them.
    for (boolean matching : List.of(false, true)) {
      var wanted = expected.stream().filter(r -> !matching || r.id != 100012).toList();
      String view = matching ? "published_matching_jobs" : "published_jobs";
      String range = " WHERE id BETWEEN 100001 AND 100015";
      // Check 040 alone first. An inner join to 048 could mask a leaked row.
      var ids = new ArrayList<Long>();
      try (var rows = s.executeQuery("SELECT id FROM jobs." + view + range + " ORDER BY id")) {
        while (rows.next()) ids.add(rows.getLong(1));
      }
      assertEquals(wanted.stream().map(Seen::id).sorted().toList(), ids);
      String join = matching ? " JOIN jobs.published_matching_jobs USING (id)" : "";
      assertEquals(wanted, read(s, join + Publication.JOIN + range + Publication.ORDER));
    }
  }

  static List<Seen> read(Statement s, String suffix) throws Exception {
    var result = new ArrayList<Seen>();
    try (var rows = s.executeQuery("SELECT id,last_checked_at FROM jobs.published_jobs" + suffix)) {
      while (rows.next()) {
        var stamp = rows.getTimestamp(2);
        result.add(new Seen(rows.getLong(1), stamp == null ? null : stamp.toInstant()));
      }
    }
    return result;
  }

  // Every additional board is used. Mix ordinary and extended deadlines, including
  // stale stamps. The original synthetic source still qualifies for each job.
  static void addBoards(Statement s) throws Exception {
    assertEquals(
        2048,
        s.executeUpdate(
            """
            INSERT INTO jobs.boards(company_id,platform,token,tenant,site)
            SELECT company_id,CASE WHEN g%2=0 THEN 'workday' ELSE 'lever' END,
              'mixed-'||g,'mixed-'||g,'Careers'
            FROM jobs.jobs CROSS JOIN generate_series(0,2047) g WHERE id=100001
            """));
    assertEquals(
        98304,
        s.executeUpdate(
            """
            INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,content_hash,last_seen_at)
            SELECT j.id,b.id,j.id::text,j.content_hash,
              statement_timestamp() - (j.id%17)*interval '1 day'
            FROM jobs.jobs j JOIN jobs.boards b ON b.token='mixed-'||(j.id%2048)
            WHERE j.id BETWEEN 100001 AND 198304
            """));
    JobSeed.analyzePublishedJobs(s.getConnection());
  }
}
