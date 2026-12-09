-- Jobs owner applies this after migration 032. ops/api-role.sql includes it.
-- The public views hide moderated rows, so staff reads go through these
-- security-barrier views. The API role never receives table-wide SELECT on
-- jobs.jobs, jobs.boards, jobs.companies, or jobs.job_sources.
-- Identity inserts from the API pass an explicit id. Do not grant sequence use.
\set ON_ERROR_STOP on
DO $$
DECLARE
  owner name;
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_namespace WHERE nspname = 'jobs')
     OR NOT has_schema_privilege(current_user, 'jobs', 'USAGE') THEN
    RAISE NOTICE 'catalog grants wait for the jobs schema';
    RETURN;
  END IF;
  IF to_regclass('jobs.job_moderation') IS NULL
     OR to_regclass('jobs.apply_link_overrides') IS NULL
     OR to_regclass('jobs.board_quarantine') IS NULL
     OR to_regclass('jobs.staged_sources') IS NULL
     OR to_regclass('jobs.crawl_runs') IS NULL
     OR to_regclass('jobs.crawl_run_boards') IS NULL
     OR to_regclass('jobs.crawl_control_requests') IS NULL
     OR to_regclass('jobs.catalog_leases') IS NULL
     OR to_regrole('naukri247_api') IS NULL THEN
    RAISE NOTICE 'catalog grants wait for migration 032 and naukri247_api';
    RETURN;
  END IF;
  SELECT pg_get_userbyid(c.relowner) INTO owner
  FROM pg_class c
  JOIN pg_namespace n ON n.oid = c.relnamespace
  WHERE n.nspname = 'jobs' AND c.relname = 'job_moderation';
  IF current_user <> owner AND NOT pg_has_role(current_user, owner, 'USAGE') THEN
    RAISE NOTICE 'jobs owner applies catalog grants';
    RETURN;
  END IF;
  IF current_user <> owner THEN
    EXECUTE format('SET LOCAL ROLE %I', owner);
  END IF;

  EXECUTE $view$
    CREATE OR REPLACE VIEW jobs.catalog_admin_jobs WITH (security_barrier = true) AS
    SELECT j.id,
           j.title,
           c.name AS company,
           c.domain AS company_domain,
           j.apply_url AS source_apply_url,
           (m.hidden IS TRUE) AS hidden,
           m.reason AS moderation_reason,
           m.changed_at AS moderation_at,
           o.url AS override_url,
           o.evidence_url AS override_evidence_url,
           COALESCE(o.needs_review, false) AS override_needs_review,
           o.source_apply_url AS override_source_apply_url,
           (
             SELECT b.id
             FROM jobs.job_sources s
             JOIN jobs.boards b ON b.id = s.board_id
             WHERE s.job_id = j.id
             ORDER BY s.id
             LIMIT 1
           ) AS board_id,
           (
             SELECT b.platform
             FROM jobs.job_sources s
             JOIN jobs.boards b ON b.id = s.board_id
             WHERE s.job_id = j.id
             ORDER BY s.id
             LIMIT 1
           ) AS board_platform,
           (
             EXISTS (SELECT 1 FROM jobs.job_sources s WHERE s.job_id = j.id)
             AND NOT EXISTS (
               SELECT 1
               FROM jobs.job_sources s
               LEFT JOIN jobs.board_quarantine q
                 ON q.board_id = s.board_id AND q.active
               WHERE s.job_id = j.id AND q.board_id IS NULL
             )
           ) AS quarantined
    FROM jobs.jobs j
    JOIN jobs.companies c ON c.id = j.company_id
    LEFT JOIN jobs.job_moderation m ON m.job_id = j.id
    LEFT JOIN jobs.apply_link_overrides o ON o.job_id = j.id
    WHERE j.domains && ARRAY['software_it', 'hardware_electronics']::text[]
      AND (
        'IN' = ANY (j.country_codes)
        OR j.remote_scope IN ('india', 'apac', 'worldwide')
        OR j.location_unknown
      )
  $view$;

  EXECUTE $view$
    CREATE OR REPLACE VIEW jobs.catalog_admin_sources WITH (security_barrier = true) AS
    SELECT s.job_id,
           s.apply_url,
           s.source_job_id,
           b.id AS board_id,
           b.platform,
           b.token,
           b.tenant,
           b.site,
           b.wd,
           c.name AS company,
           c.domain AS company_domain,
           EXISTS (
             SELECT 1 FROM jobs.board_quarantine q
             WHERE q.board_id = b.id AND q.active
           ) AS quarantined
    FROM jobs.job_sources s
    JOIN jobs.boards b ON b.id = s.board_id
    JOIN jobs.companies c ON c.id = b.company_id
    JOIN jobs.jobs j ON j.id = s.job_id
    WHERE j.domains && ARRAY['software_it', 'hardware_electronics']::text[]
      AND (
        'IN' = ANY (j.country_codes)
        OR j.remote_scope IN ('india', 'apac', 'worldwide')
        OR j.location_unknown
      )
  $view$;

  EXECUTE $view$
    CREATE OR REPLACE VIEW jobs.catalog_admin_boards WITH (security_barrier = true) AS
    SELECT b.id,
           c.name AS company,
           c.domain,
           b.platform,
           b.token,
           b.tenant,
           b.site,
           b.wd,
           b.enabled,
           b.failing,
           b.last_status,
           b.last_error,
           b.last_run_at,
           b.last_ok_at,
           b.consecutive_failures,
           COALESCE(q.active, false) AS quarantined,
           q.reason AS quarantine_reason,
           q.quarantined_at,
           q.released_at
    FROM jobs.boards b
    JOIN jobs.companies c ON c.id = b.company_id
    LEFT JOIN jobs.board_quarantine q ON q.board_id = b.id
  $view$;

  EXECUTE 'REVOKE ALL ON jobs.catalog_admin_jobs, jobs.catalog_admin_sources, jobs.catalog_admin_boards FROM PUBLIC';
  EXECUTE 'GRANT SELECT ON jobs.catalog_admin_jobs, jobs.catalog_admin_sources, jobs.catalog_admin_boards TO naukri247_api';

  EXECUTE 'GRANT SELECT, INSERT, UPDATE, DELETE ON jobs.job_moderation TO naukri247_api';
  EXECUTE 'GRANT SELECT, INSERT, UPDATE, DELETE ON jobs.apply_link_overrides TO naukri247_api';
  EXECUTE 'GRANT SELECT, INSERT, UPDATE, DELETE ON jobs.board_quarantine TO naukri247_api';
  EXECUTE 'GRANT SELECT, INSERT, UPDATE, DELETE ON jobs.staged_sources TO naukri247_api';
  EXECUTE 'REVOKE TRUNCATE, REFERENCES, TRIGGER ON jobs.job_moderation, jobs.apply_link_overrides, jobs.board_quarantine, jobs.staged_sources FROM naukri247_api';

  EXECUTE 'GRANT SELECT ON jobs.crawl_runs TO naukri247_api';
  EXECUTE 'GRANT SELECT ON jobs.crawl_run_boards TO naukri247_api';
  EXECUTE 'GRANT SELECT ON jobs.catalog_leases TO naukri247_api';
  EXECUTE 'REVOKE INSERT, UPDATE, DELETE, TRUNCATE, REFERENCES, TRIGGER ON jobs.crawl_runs, jobs.crawl_run_boards, jobs.catalog_leases FROM naukri247_api';

  EXECUTE 'GRANT SELECT, INSERT, UPDATE ON jobs.crawl_control_requests TO naukri247_api';
  EXECUTE 'REVOKE DELETE, TRUNCATE, REFERENCES, TRIGGER ON jobs.crawl_control_requests FROM naukri247_api';
END $$;
