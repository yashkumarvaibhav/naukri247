-- Optional remediation only: run as naukri247_crawler (jobs owner), after reviewing grants.
-- The admin provisioning script never runs this or changes crawler-owned objects.
\set ON_ERROR_STOP on
BEGIN;
DO $$ BEGIN
 IF current_user <> 'naukri247_crawler'
    OR (SELECT pg_get_userbyid(nspowner) FROM pg_namespace WHERE nspname='jobs') <> current_user
 THEN RAISE EXCEPTION 'only the jobs owner may run this remediation'; END IF;
END $$;
REVOKE ALL ON SCHEMA jobs FROM PUBLIC;
REVOKE ALL ON ALL TABLES IN SCHEMA jobs FROM PUBLIC;
REVOKE ALL ON ALL SEQUENCES IN SCHEMA jobs FROM PUBLIC;
REVOKE ALL ON ALL FUNCTIONS IN SCHEMA jobs FROM PUBLIC;
ALTER DEFAULT PRIVILEGES IN SCHEMA jobs REVOKE ALL ON TABLES FROM PUBLIC;
ALTER DEFAULT PRIVILEGES IN SCHEMA jobs REVOKE ALL ON SEQUENCES FROM PUBLIC;
ALTER DEFAULT PRIVILEGES IN SCHEMA jobs REVOKE ALL ON FUNCTIONS FROM PUBLIC;
COMMIT;
