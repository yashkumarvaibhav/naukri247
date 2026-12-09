-- Run once as the database-owning Azure admin (CREATEROLE/CREATEDB, not superuser).
-- Supply api_password through a protected psql input file, never command history.
\set ON_ERROR_STOP on
\if :{?api_password}
\else
\echo 'Set api_password through a protected psql input file before applying this template'
\quit 1
\endif
BEGIN;
CREATE ROLE naukri247_api LOGIN PASSWORD :'api_password'
  NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION NOBYPASSRLS CONNECTION LIMIT 6;
-- PG16+ gives the creator ADMIN only, not SET/INHERIT. Add SET temporarily, never INHERIT.
GRANT naukri247_api TO CURRENT_USER WITH ADMIN FALSE, INHERIT FALSE, SET TRUE;
SELECT format('REVOKE CREATE, TEMPORARY ON DATABASE %I FROM PUBLIC', current_database()) \gexec
SELECT format('GRANT CONNECT ON DATABASE %I TO naukri247_api', current_database()) \gexec
REVOKE ALL ON SCHEMA public FROM PUBLIC;
-- jobs belongs to the crawler, not this admin. Inspect effective privileges; never mutate jobs.
DO $$
BEGIN
 IF to_regnamespace('jobs') IS NULL THEN RAISE EXCEPTION 'jobs schema must exist'; END IF;
 IF has_schema_privilege('naukri247_api', 'jobs', 'USAGE,CREATE')
    OR EXISTS (SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
               WHERE n.nspname='jobs' AND CASE WHEN c.relkind IN ('r','p','v','m','f') THEN
                 has_table_privilege('naukri247_api', c.oid, 'SELECT,INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER') ELSE false END)
    OR EXISTS (SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
               WHERE n.nspname='jobs' AND CASE WHEN c.relkind='S' THEN
                 has_sequence_privilege('naukri247_api', c.oid, 'USAGE,SELECT,UPDATE') ELSE false END)
    OR EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid=p.pronamespace
               WHERE n.nspname='jobs' AND has_function_privilege('naukri247_api', p.oid, 'EXECUTE'))
 THEN RAISE EXCEPTION 'API isolation failed: crawler owner must review jobs grants'; END IF;
END $$;
CREATE SCHEMA app AUTHORIZATION naukri247_api;
SET LOCAL ROLE naukri247_api;
REVOKE ALL ON SCHEMA app FROM PUBLIC;
RESET ROLE;
ALTER ROLE naukri247_api SET search_path = app, pg_catalog;
REVOKE naukri247_api FROM CURRENT_USER GRANTED BY CURRENT_USER;
-- The bootstrap-granted ADMIN-only membership cannot be removed by a non-superuser.
-- It remains SET FALSE / INHERIT FALSE; the admin retains role-management authority only.
-- Admin-suite grants. This file runs before migration 031, and this admin cannot use the
-- jobs schema. Look the tables up in the catalog only. Migration 031, run by the jobs
-- owner, is what grants them: the API login can insert and read the audit log and cannot
-- update or delete it, and the crawler login can read the pause flags.
DO $$
DECLARE
  audit_owner name;
  controls_owner name;
BEGIN
  SELECT pg_get_userbyid(c.relowner) INTO audit_owner
  FROM pg_class c
  JOIN pg_namespace n ON n.oid = c.relnamespace
  WHERE n.nspname = 'jobs' AND c.relname = 'admin_audit_events' AND c.relkind = 'r';
  SELECT pg_get_userbyid(c.relowner) INTO controls_owner
  FROM pg_class c
  JOIN pg_namespace n ON n.oid = c.relnamespace
  WHERE n.nspname = 'jobs' AND c.relname = 'admin_controls' AND c.relkind = 'r';
  IF audit_owner IS NULL OR controls_owner IS NULL THEN
    RAISE NOTICE 'admin grants wait for migration 031';
    RETURN;
  END IF;
  IF NOT pg_has_role(current_user, audit_owner, 'USAGE')
     OR NOT pg_has_role(current_user, controls_owner, 'USAGE') THEN
    RAISE NOTICE 'jobs owner grants admin privileges from migration 031';
    RETURN;
  END IF;
  EXECUTE 'GRANT SELECT, INSERT ON jobs.admin_audit_events TO naukri247_api';
  EXECUTE 'REVOKE UPDATE, DELETE, TRUNCATE, REFERENCES, TRIGGER ON jobs.admin_audit_events FROM naukri247_api';
  EXECUTE 'GRANT SELECT ON jobs.admin_controls TO naukri247_crawler';
END $$;
-- Wave 2 catalog and crawl grants (AS-6, AS-7). Migrations 032 and 033 do not
-- grant the API role. This file no-ops until those tables, the 033 staff
-- views and naukri247_api exist and the current user can act as the jobs
-- owner. CI applies the same file as the crawler login after migrate.
-- Least privilege:
--   job_moderation, apply_link_overrides, board_quarantine, staged_sources:
--     SELECT, INSERT, UPDATE, DELETE
--   crawl_control_requests: SELECT, INSERT, UPDATE (cancel; no DELETE)
--   crawl_runs, crawl_run_boards, catalog_leases: SELECT
--   catalog_admin_jobs, catalog_admin_sources, catalog_admin_boards: SELECT
-- No table-wide SELECT on jobs.jobs. No sequence privileges.
\ir api-catalog-grants.sql
COMMIT;
