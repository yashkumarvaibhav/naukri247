package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.jdbc.core.JdbcTemplate;

class ReadyAccessTest extends JobsIntegrationSupport {
  @Autowired JdbcTemplate db;

  @Test
  void onlyTheOriginalMatchingFieldsAndAReadinessFlagAreGranted() {
    assertEquals(
        0,
        db.queryForObject(
            """
            SELECT count(*) FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
            WHERE n.nspname='jobs' AND c.relname IN
              ('ready_matching','matching_state','matching_current','matching_expected',
               'published_ready_matching_jobs','published_matching_status')
            AND (has_any_column_privilege(current_user,c.oid,'INSERT,UPDATE,REFERENCES')
              OR (c.relname NOT LIKE 'published_%' AND has_any_column_privilege(current_user,c.oid,'SELECT')))
            """,
            Integer.class));
    var names =
        """
        SELECT attname FROM pg_attribute WHERE attrelid=?::regclass AND attnum>0
          AND NOT attisdropped AND has_column_privilege(current_user,attrelid,attnum,'SELECT')
        ORDER BY attnum
        """;
    assertEquals(
        db.queryForList(names, String.class, "jobs.published_matching_jobs"),
        db.queryForList(names, String.class, "jobs.published_ready_matching_jobs"));
    assertEquals(
        java.util.List.of("complete"),
        db.queryForList(names, String.class, "jobs.published_matching_status"));
  }
}
