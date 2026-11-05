-- Disposable CI only. The image superuser builds the starting state, never provisions the API role.
\set ON_ERROR_STOP on
CREATE ROLE naukri247admin LOGIN PASSWORD 'ephemeral-ci-admin-only'
 NOSUPERUSER CREATEROLE CREATEDB NOREPLICATION NOBYPASSRLS;
CREATE ROLE naukri247_crawler LOGIN PASSWORD 'ephemeral-ci-crawler-only'
 NOSUPERUSER NOCREATEROLE NOCREATEDB NOREPLICATION NOBYPASSRLS;
SELECT format('ALTER DATABASE %I OWNER TO naukri247admin', current_database()) \gexec
SELECT format('REVOKE CONNECT ON DATABASE %I FROM PUBLIC', current_database()) \gexec
SELECT format('GRANT CONNECT ON DATABASE %I TO naukri247_crawler', current_database()) \gexec
CREATE SCHEMA jobs AUTHORIZATION naukri247_crawler;
SET ROLE naukri247_crawler;
CREATE TABLE jobs.role_probe(id integer);
INSERT INTO jobs.role_probe VALUES (1);
REVOKE ALL ON SCHEMA jobs FROM PUBLIC;
RESET ROLE;
