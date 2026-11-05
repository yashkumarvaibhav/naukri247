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
