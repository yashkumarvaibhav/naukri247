-- Jobs owner applies this after migrations 032 and 033. ops/api-role.sql includes it.
-- Migration 033 creates the staff catalog views. This file only grants.
-- The API role never receives table-wide SELECT on jobs.jobs, jobs.boards,
-- jobs.companies, or jobs.job_sources.
-- Identity inserts from the API pass an explicit id. Do not grant sequence use.
-- API CI applies this file as the crawler after migrate.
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
     OR to_regclass('jobs.catalog_admin_jobs') IS NULL
     OR to_regclass('jobs.catalog_admin_sources') IS NULL
     OR to_regclass('jobs.catalog_admin_boards') IS NULL
     OR to_regrole('naukri247_api') IS NULL THEN
    RAISE NOTICE 'catalog grants wait for migrations 032 and 033 and naukri247_api';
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
