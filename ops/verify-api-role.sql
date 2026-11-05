-- CI only, connected as the actual API login, after Flyway V001-V003 and account tests.
\set ON_ERROR_STOP on
DO $$
BEGIN
  IF current_user <> 'naukri247_api' THEN RAISE EXCEPTION 'wrong test role'; END IF;
  IF (SELECT count(*) FROM app.flyway_schema_history WHERE success AND version IN ('001','002','003')) <> 3
     AND (SELECT count(*) FROM app.flyway_schema_history WHERE success) <> 3
  THEN RAISE EXCEPTION 'migrations missing'; END IF;
  IF (SELECT pg_get_userbyid(nspowner) FROM pg_namespace WHERE nspname='app') <> current_user
  THEN RAISE EXCEPTION 'app ownership missing'; END IF;
  BEGIN
    PERFORM * FROM jobs.role_probe;
    RAISE EXCEPTION 'jobs read unexpectedly allowed';
  EXCEPTION WHEN insufficient_privilege THEN NULL; END;
  IF has_schema_privilege(current_user, 'jobs', 'USAGE')
     OR has_database_privilege(current_user, current_database(), 'CREATE')
     OR has_database_privilege(current_user, current_database(), 'TEMP')
  THEN RAISE EXCEPTION 'unexpected schema/database privileges'; END IF;
  IF EXISTS (SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
             WHERE n.nspname='app' AND pg_get_userbyid(c.relowner) <> current_user)
  THEN RAISE EXCEPTION 'app object owner mismatch'; END IF;
  BEGIN
    UPDATE jobs.role_probe SET id=2;
    RAISE EXCEPTION 'jobs update unexpectedly allowed';
  EXCEPTION WHEN insufficient_privilege THEN NULL; END;
  BEGIN
    DELETE FROM jobs.role_probe;
    RAISE EXCEPTION 'jobs delete unexpectedly allowed';
  EXCEPTION WHEN insufficient_privilege THEN NULL; END;
  BEGIN
    INSERT INTO jobs.role_probe VALUES (2);
    RAISE EXCEPTION 'jobs write unexpectedly allowed';
  EXCEPTION WHEN insufficient_privilege THEN NULL; END;
  BEGIN
    CREATE TABLE jobs.api_must_not_create(id integer);
    RAISE EXCEPTION 'jobs DDL unexpectedly allowed';
  EXCEPTION WHEN insufficient_privilege THEN NULL; END;
  BEGIN
    CREATE SCHEMA api_must_not_create;
    RAISE EXCEPTION 'database CREATE unexpectedly allowed';
  EXCEPTION WHEN insufficient_privilege THEN NULL; END;
  BEGIN
    CREATE TABLE public.api_must_not_create(id integer);
    RAISE EXCEPTION 'public CREATE unexpectedly allowed';
  EXCEPTION WHEN insufficient_privilege THEN NULL; END;
END $$;
BEGIN;
INSERT INTO app.users(email,email_verified_at,username,full_name,created_at,last_login_at)
VALUES ('role-proof@example.test',now(),'role-proof','Role Proof',now(),now());
INSERT INTO app.profiles(user_id,version,document,updated_at)
SELECT id,1,'{}',now() FROM app.users WHERE username='role-proof';
SELECT version FROM app.profiles JOIN app.users ON user_id=id WHERE username='role-proof';
ROLLBACK;
