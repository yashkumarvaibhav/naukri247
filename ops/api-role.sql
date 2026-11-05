-- Run once as the database administrator, connected to the target database.
-- psql -v api_password=...: supply via a protected file/prompt, never a shell history value.
-- This fail-closed placeholder is supplied by the operator; no password in this template.
\if :{?api_password}
\else
\echo 'Set api_password through a protected psql input file before applying this template'
\quit 1
\endif
BEGIN;
CREATE ROLE naukri247_api LOGIN PASSWORD :'api_password'
  NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION NOBYPASSRLS CONNECTION LIMIT 6;
-- Azure enforces require_secure_transport=on; the production app also requires sslmode=require.
SELECT format('REVOKE CREATE, TEMPORARY ON DATABASE %I FROM PUBLIC', current_database()) \gexec
SELECT format('GRANT CONNECT ON DATABASE %I TO naukri247_api', current_database()) \gexec
REVOKE ALL ON SCHEMA public FROM PUBLIC;
REVOKE ALL ON SCHEMA jobs FROM PUBLIC, naukri247_api;
REVOKE ALL ON ALL TABLES IN SCHEMA jobs FROM PUBLIC, naukri247_api;
REVOKE ALL ON ALL SEQUENCES IN SCHEMA jobs FROM PUBLIC, naukri247_api;
REVOKE ALL ON ALL FUNCTIONS IN SCHEMA jobs FROM PUBLIC, naukri247_api;
-- Run as the existing jobs owner too if different from the admin executing this file.
ALTER DEFAULT PRIVILEGES IN SCHEMA jobs REVOKE ALL ON TABLES FROM PUBLIC;
ALTER DEFAULT PRIVILEGES IN SCHEMA jobs REVOKE ALL ON SEQUENCES FROM PUBLIC;
ALTER DEFAULT PRIVILEGES IN SCHEMA jobs REVOKE ALL ON FUNCTIONS FROM PUBLIC;
CREATE SCHEMA app AUTHORIZATION naukri247_api;
REVOKE ALL ON SCHEMA app FROM PUBLIC;
ALTER ROLE naukri247_api SET search_path = app, pg_catalog;
COMMIT;
