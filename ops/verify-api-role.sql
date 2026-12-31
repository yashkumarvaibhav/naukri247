-- CI only, connected as the actual API login, after Flyway V001-V003, crawler migration 009 and account tests.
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
  -- USAGE on jobs and SELECT on the explicitly published views.
  PERFORM count(*) FROM jobs.published_jobs;
  PERFORM count(*) FROM jobs.published_matching_jobs;
  PERFORM refreshed_at FROM jobs.catalog_status;
  PERFORM live_until, activity_at FROM jobs.catalog_activity;
  PERFORM count(*) FROM jobs.published_coverage_boards;
  PERFORM revision FROM jobs.published_hold_revision;
  PERFORM id, role_evidence FROM jobs.published_role_evidence LIMIT 1;
  PERFORM closed_at, kept_until FROM jobs.published_job_closures;
  PERFORM job_id, revision, vector FROM jobs.published_job_vectors LIMIT 1;
  PERFORM finished_at, published_jobs, jobs_with_vector FROM jobs.published_job_vector_state;
  IF has_schema_privilege(current_user, 'jobs', 'CREATE')
     OR NOT has_table_privilege(current_user, 'jobs.judge_requests', 'INSERT')
     OR NOT has_table_privilege(current_user, 'jobs.judge_requests', 'DELETE')
     OR has_table_privilege(current_user, 'jobs.judge_requests', 'SELECT,UPDATE,TRUNCATE,REFERENCES,TRIGGER')
     OR has_column_privilege(current_user, 'jobs.judge_requests', 'facts', 'SELECT')
     OR NOT has_table_privilege(current_user, 'jobs.judge_answers', 'SELECT')
     OR NOT has_table_privilege(current_user, 'jobs.judge_answers', 'DELETE')
     OR has_table_privilege(current_user, 'jobs.judge_answers', 'INSERT,UPDATE,TRUNCATE,REFERENCES,TRIGGER')
     OR NOT has_schema_privilege(current_user, 'jobs', 'USAGE')
     OR NOT has_table_privilege(current_user, 'jobs.published_jobs', 'SELECT')
     OR has_table_privilege(current_user, 'jobs.published_jobs', 'INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER')
     OR NOT has_table_privilege(current_user, 'jobs.published_matching_jobs', 'SELECT')
     OR has_table_privilege(current_user, 'jobs.published_matching_jobs', 'INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER')
     OR NOT has_table_privilege(current_user, 'jobs.catalog_status', 'SELECT')
     OR has_table_privilege(current_user, 'jobs.catalog_status', 'INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER')
     OR NOT has_table_privilege(current_user, 'jobs.catalog_activity', 'SELECT')
     OR has_table_privilege(current_user, 'jobs.catalog_activity', 'INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER')
     OR NOT has_table_privilege(current_user, 'jobs.published_coverage_boards', 'SELECT')
     OR has_table_privilege(current_user, 'jobs.published_coverage_boards', 'INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER')
     OR NOT has_table_privilege(current_user, 'jobs.published_job_closures', 'SELECT')
     OR has_table_privilege(current_user, 'jobs.published_job_closures', 'INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER')
     OR NOT has_table_privilege(current_user, 'jobs.admin_audit_events', 'SELECT,INSERT')
     OR has_table_privilege(current_user, 'jobs.admin_audit_events', 'UPDATE')
     OR has_table_privilege(current_user, 'jobs.admin_audit_events', 'DELETE')
     OR has_table_privilege(current_user, 'jobs.admin_audit_events', 'TRUNCATE')
     OR NOT has_table_privilege(current_user, 'jobs.email_delivery_events', 'SELECT,INSERT')
     OR has_table_privilege(current_user, 'jobs.email_delivery_events', 'UPDATE')
     OR has_table_privilege(current_user, 'jobs.email_delivery_events', 'DELETE')
     OR NOT has_table_privilege(current_user, 'jobs.admin_sessions', 'SELECT,INSERT,UPDATE,DELETE')
     OR has_table_privilege(current_user, 'jobs.admin_sessions', 'TRUNCATE')
     OR NOT has_table_privilege(current_user, 'jobs.admin_grants', 'SELECT,INSERT,UPDATE,DELETE')
     OR has_table_privilege(current_user, 'jobs.admin_grants', 'TRUNCATE')
     OR NOT has_table_privilege(current_user, 'jobs.admin_staff_invites', 'SELECT,INSERT,UPDATE,DELETE')
     OR has_table_privilege(current_user, 'jobs.admin_staff_invites', 'TRUNCATE')
     OR NOT has_table_privilege(current_user, 'jobs.admin_approvals', 'SELECT,INSERT,UPDATE,DELETE')
     OR has_table_privilege(current_user, 'jobs.admin_approvals', 'TRUNCATE')
     OR NOT has_table_privilege(current_user, 'jobs.admin_controls', 'SELECT,INSERT,UPDATE,DELETE')
     OR has_table_privilege(current_user, 'jobs.admin_controls', 'TRUNCATE')
     OR NOT has_table_privilege(current_user, 'jobs.admin_settings', 'SELECT,INSERT,UPDATE,DELETE')
     OR has_table_privilege(current_user, 'jobs.admin_settings', 'TRUNCATE')
     OR NOT has_table_privilege(current_user, 'jobs.admin_announcements', 'SELECT,INSERT,UPDATE,DELETE')
     OR has_table_privilege(current_user, 'jobs.admin_announcements', 'TRUNCATE')
     OR NOT has_table_privilege(current_user, 'jobs.admin_suspensions', 'SELECT,INSERT,UPDATE,DELETE')
     OR has_table_privilege(current_user, 'jobs.admin_suspensions', 'TRUNCATE')
     OR NOT has_table_privilege(current_user, 'jobs.admin_pilot_invites', 'SELECT,INSERT,UPDATE,DELETE')
     OR has_table_privilege(current_user, 'jobs.admin_pilot_invites', 'TRUNCATE')
     OR NOT has_table_privilege(current_user, 'jobs.privacy_requests', 'SELECT,INSERT,UPDATE,DELETE')
     OR has_table_privilege(current_user, 'jobs.privacy_requests', 'TRUNCATE')
     OR NOT has_table_privilege(current_user, 'jobs.job_reports', 'SELECT,INSERT,UPDATE,DELETE')
     OR has_table_privilege(current_user, 'jobs.job_reports', 'TRUNCATE')
     OR NOT has_table_privilege(current_user, 'jobs.admin_backup_codes', 'SELECT,INSERT,UPDATE,DELETE')
     OR has_table_privilege(current_user, 'jobs.admin_backup_codes', 'TRUNCATE')
     OR NOT has_table_privilege(current_user, 'jobs.job_moderation', 'SELECT,INSERT,UPDATE,DELETE')
     OR has_table_privilege(current_user, 'jobs.job_moderation', 'TRUNCATE')
     OR NOT has_table_privilege(current_user, 'jobs.apply_link_overrides', 'SELECT,INSERT,UPDATE,DELETE')
     OR has_table_privilege(current_user, 'jobs.apply_link_overrides', 'TRUNCATE')
     OR NOT has_table_privilege(current_user, 'jobs.board_quarantine', 'SELECT,INSERT,UPDATE,DELETE')
     OR has_table_privilege(current_user, 'jobs.board_quarantine', 'TRUNCATE')
     OR NOT has_table_privilege(current_user, 'jobs.staged_sources', 'SELECT,INSERT,UPDATE,DELETE')
     OR has_table_privilege(current_user, 'jobs.staged_sources', 'TRUNCATE')
     OR NOT has_table_privilege(current_user, 'jobs.crawl_runs', 'SELECT')
     OR has_table_privilege(current_user, 'jobs.crawl_runs', 'INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER')
     OR NOT has_table_privilege(current_user, 'jobs.crawl_run_boards', 'SELECT')
     OR has_table_privilege(current_user, 'jobs.crawl_run_boards', 'INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER')
     OR NOT has_table_privilege(current_user, 'jobs.catalog_leases', 'SELECT')
     OR has_table_privilege(current_user, 'jobs.catalog_leases', 'INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER')
     OR NOT has_table_privilege(current_user, 'jobs.crawl_control_requests', 'SELECT,INSERT,UPDATE')
     OR has_table_privilege(current_user, 'jobs.crawl_control_requests', 'DELETE')
     OR has_table_privilege(current_user, 'jobs.crawl_control_requests', 'TRUNCATE')
     OR NOT has_table_privilege(current_user, 'jobs.catalog_admin_jobs', 'SELECT')
     OR has_table_privilege(current_user, 'jobs.catalog_admin_jobs', 'INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER')
     OR NOT has_table_privilege(current_user, 'jobs.catalog_admin_sources', 'SELECT')
     OR has_table_privilege(current_user, 'jobs.catalog_admin_sources', 'INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER')
     OR NOT has_table_privilege(current_user, 'jobs.catalog_admin_boards', 'SELECT')
     OR has_table_privilege(current_user, 'jobs.catalog_admin_boards', 'INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER')
     OR has_table_privilege(current_user, 'jobs.jobs', 'SELECT,INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER')
     OR NOT has_table_privilege(current_user, 'jobs.published_hold_revision', 'SELECT')
     OR has_table_privilege(current_user, 'jobs.published_hold_revision', 'INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER')
     OR has_table_privilege(current_user, 'jobs.published_job_vectors', 'INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER')
     OR has_table_privilege(current_user, 'jobs.published_job_vector_state', 'INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER')
     OR NOT has_table_privilege(current_user, 'jobs.published_role_evidence', 'SELECT')
     OR has_table_privilege(current_user, 'jobs.published_role_evidence', 'INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER')
     OR EXISTS (SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
                WHERE n.nspname='jobs' AND c.relname NOT IN (
                  'published_jobs', 'published_matching_jobs', 'catalog_status', 'catalog_activity',
                  'published_coverage_boards', 'published_job_closures', 'published_hold_revision',
                  'published_role_evidence',
                  'published_job_vectors', 'published_job_vector_state',
                  'judge_requests', 'judge_answers',
                  'admin_sessions', 'admin_grants', 'admin_staff_invites', 'admin_audit_events',
                  'admin_approvals', 'admin_controls', 'admin_settings', 'admin_announcements',
                  'admin_suspensions', 'admin_pilot_invites', 'privacy_requests', 'job_reports',
                  'email_delivery_events', 'admin_backup_codes',
                  'job_moderation', 'apply_link_overrides', 'board_quarantine', 'staged_sources',
                  'crawl_runs', 'crawl_run_boards', 'crawl_control_requests', 'catalog_leases',
                  'catalog_admin_jobs', 'catalog_admin_sources', 'catalog_admin_boards') AND CASE WHEN c.relkind IN ('r','p','v','m','f') THEN
                  has_table_privilege(current_user, c.oid, 'SELECT,INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER') ELSE false END)
     OR EXISTS (SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
                WHERE n.nspname='jobs' AND CASE WHEN c.relkind='S' THEN
                  has_sequence_privilege(current_user, c.oid, 'USAGE,SELECT,UPDATE') ELSE false END)
     OR NOT has_function_privilege(current_user, 'jobs.prune_job_closures(timestamptz)', 'EXECUTE')
     OR EXISTS (SELECT FROM pg_proc WHERE oid=to_regprocedure('jobs.careers_page(bigint,text)')
          AND (NOT has_function_privilege(current_user,oid,'EXECUTE')
            OR has_function_privilege(current_user,oid,'EXECUTE WITH GRANT OPTION')
            OR EXISTS (SELECT FROM aclexplode(coalesce(proacl,acldefault('f',proowner)))
                       WHERE grantee=0)))
     OR EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid=p.pronamespace
                WHERE n.nspname='jobs'
                  AND p.oid <> 'jobs.prune_job_closures(timestamptz)'::regprocedure
                  AND p.oid IS DISTINCT FROM to_regprocedure('jobs.careers_page(bigint,text)')
                  AND has_function_privilege(current_user, p.oid, 'EXECUTE'))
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
DO $$
BEGIN
  UPDATE jobs.admin_audit_events SET reason='nope' WHERE false;
  RAISE EXCEPTION 'audit update unexpectedly allowed';
EXCEPTION WHEN insufficient_privilege THEN NULL;
END $$;
BEGIN;
INSERT INTO jobs.admin_audit_events(actor_roles, action, summary, outcome)
VALUES ('{}', 'role_probe', '{}', 'ok');
SELECT count(*) FROM jobs.admin_audit_events WHERE action='role_probe';
ROLLBACK;
BEGIN;
INSERT INTO app.users(email,email_verified_at,username,full_name,created_at,last_login_at)
VALUES ('role-proof@example.test',now(),'role-proof','Role Proof',now(),now());
INSERT INTO app.profiles(user_id,version,document,updated_at)
SELECT id,1,'{}',now() FROM app.users WHERE username='role-proof';
SELECT version FROM app.profiles JOIN app.users ON user_id=id WHERE username='role-proof';
ROLLBACK;
