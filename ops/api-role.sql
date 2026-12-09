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
-- Admin-suite grants. Migration 031 creates the tables and is what applies these on a
-- first provision (this file runs before the crawler migrates). Re-running as the jobs
-- owner after 031 applies the same boundary: the API login can insert and read the audit
-- log and cannot update or delete it. The crawler login can read pause flags.
DO $$
BEGIN
  IF to_regclass('jobs.admin_audit_events') IS NULL THEN
    RAISE NOTICE 'admin grants wait for migration 031';
    RETURN;
  END IF;
  IF NOT pg_has_role(current_user, (
        SELECT pg_get_userbyid(c.relowner)
        FROM pg_class c
        WHERE c.oid = 'jobs.admin_audit_events'::regclass), 'USAGE') THEN
    RAISE NOTICE 'jobs owner grants admin privileges from migration 031';
    RETURN;
  END IF;
  EXECUTE 'GRANT SELECT, INSERT ON jobs.admin_audit_events TO naukri247_api';
  EXECUTE 'REVOKE UPDATE, DELETE, TRUNCATE, REFERENCES, TRIGGER ON jobs.admin_audit_events FROM naukri247_api';
  EXECUTE 'GRANT SELECT ON jobs.admin_controls TO naukri247_crawler';
END $$;
COMMIT;
