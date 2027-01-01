-- Run as the API login after the 048 grants. The original verifier applies before/after this stage.
DO $$
DECLARE
  expected text[] := ARRAY['id','date_kind','date_source','date_value','date_precision','approximate',
    'first_seen_at','after_first_seen','creation_cluster','effective_posted_at',
    'posted_within_eligible','freshness_eligible','newness_eligible','date_period'];
BEGIN
  -- Earlier variants of 048 have the same public columns but different calendar
  -- and legacy semantics. Require the final private objects without selecting them.
  IF current_user <> 'naukri247_api'
     OR NOT has_schema_privilege(current_user,'jobs','USAGE')
     OR has_schema_privilege(current_user,'jobs','CREATE')
     OR EXISTS (SELECT FROM unnest(ARRAY['legacy_source_dates','legacy_job_dates','job_date_basis',
             'creation_day_counts','expired_creation_counts','creation_clusters','publication_undo'])
          AS private_relation(name)
          WHERE to_regclass('jobs.' || name) IS NULL)
     OR to_regprocedure('jobs.retain_creation_count()') IS NULL
     OR NOT has_function_privilege(current_user,'jobs.prune_job_closures(timestamptz)','EXECUTE')
     OR (SELECT array_agg(attname::text ORDER BY attnum) FROM pg_attribute
         WHERE attrelid='jobs.published_job_dates'::regclass AND attnum>0 AND NOT attisdropped
           AND has_column_privilege(current_user,attrelid,attnum,'SELECT')) IS DISTINCT FROM expected
     OR has_table_privilege(current_user,'jobs.published_job_dates',
        'SELECT,INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER,MAINTAIN')
     OR has_any_column_privilege(current_user,'jobs.published_job_dates','INSERT,UPDATE,REFERENCES')
     OR NOT has_function_privilege(current_user,'jobs.creation_day_threshold()','EXECUTE')
     OR has_function_privilege(current_user,'jobs.creation_day_threshold()','EXECUTE WITH GRANT OPTION')
     OR EXISTS (SELECT FROM pg_attribute WHERE attrelid='jobs.published_job_dates'::regclass
          AND attnum>0 AND has_column_privilege(current_user,attrelid,attnum,'SELECT WITH GRANT OPTION'))
     OR EXISTS (SELECT FROM pg_proc WHERE oid=to_regprocedure('jobs.careers_page(bigint,text)')
          AND (NOT has_function_privilege(current_user,oid,'EXECUTE')
            OR has_function_privilege(current_user,oid,'EXECUTE WITH GRANT OPTION')
            OR EXISTS (SELECT FROM aclexplode(coalesce(proacl,acldefault('f',proowner)))
                       WHERE grantee=0)))
     OR EXISTS (SELECT FROM pg_proc WHERE pronamespace='jobs'::regnamespace
          AND oid NOT IN ('jobs.creation_day_threshold()'::regprocedure,
                         'jobs.prune_job_closures(timestamptz)'::regprocedure)
          AND oid IS DISTINCT FROM to_regprocedure('jobs.careers_page(bigint,text)')
          AND has_function_privilege(current_user,oid,'EXECUTE'))
     OR has_table_privilege(current_user,'jobs.judge_state','SELECT,DELETE,TRUNCATE,TRIGGER,MAINTAIN')
     OR has_any_column_privilege(current_user,'jobs.judge_state','INSERT,UPDATE,REFERENCES')
     OR (SELECT array_agg(attname::text) FROM pg_attribute
         WHERE attrelid='jobs.judge_state'::regclass AND attnum>0 AND NOT attisdropped
           AND has_column_privilege(current_user,attrelid,attnum,'SELECT'))
        IS DISTINCT FROM ARRAY['last_run']
     OR EXISTS (SELECT FROM pg_class WHERE oid IN ('jobs.published_jobs'::regclass,
            'jobs.published_job_dates'::regclass, to_regclass('jobs.published_browse_openings'),
            to_regclass('jobs.published_browse_status'), to_regclass('jobs.published_browse_order'))
          AND (relkind <> 'v' OR NOT coalesce(reloptions @> ARRAY['security_barrier=true'],false)))
     OR EXISTS (SELECT FROM pg_class WHERE oid IN (to_regclass('jobs.published_browse_openings'),
                                                  to_regclass('jobs.published_browse_status'),
                                                  to_regclass('jobs.published_browse_order'))
          AND (has_table_privilege(current_user,oid,'SELECT,INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER,MAINTAIN')
            OR has_any_column_privilege(current_user,oid,'INSERT,UPDATE,REFERENCES')
            OR EXISTS (SELECT FROM pg_attribute WHERE attrelid=oid AND attnum>0 AND NOT attisdropped
                AND (NOT has_column_privilege(current_user,attrelid,attnum,'SELECT')
                     OR has_column_privilege(current_user,attrelid,attnum,'SELECT WITH GRANT OPTION')))))
     OR EXISTS (SELECT FROM pg_class WHERE oid=to_regclass('jobs.published_openings')
          AND (has_table_privilege(current_user,oid,'SELECT,INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER,MAINTAIN')
            OR has_any_column_privilege(current_user,oid,'INSERT,UPDATE,REFERENCES')
            OR (SELECT array_agg(attname::text ORDER BY attnum) FROM pg_attribute
                WHERE attrelid=oid AND attnum>0 AND NOT attisdropped
                  AND has_column_privilege(current_user,attrelid,attnum,'SELECT'))
                IS DISTINCT FROM ARRAY['group_id','members']))
     OR EXISTS (SELECT FROM pg_class WHERE relnamespace='jobs'::regnamespace
          AND relkind IN ('r','p','v','m','f')
          AND relname NOT IN (
                  'published_jobs', 'published_matching_jobs', 'catalog_status', 'catalog_activity',
                  'published_coverage_boards', 'published_job_closures', 'published_hold_revision',
                  'published_role_evidence',
                  'published_job_vectors', 'published_job_vector_state',
                  'judge_requests', 'judge_answers', 'judge_state',
                  'admin_sessions', 'admin_grants', 'admin_staff_invites', 'admin_audit_events',
                  'admin_approvals', 'admin_controls', 'admin_settings', 'admin_announcements',
                  'admin_suspensions', 'admin_pilot_invites', 'privacy_requests', 'job_reports',
                  'email_delivery_events', 'admin_backup_codes',
                  'job_moderation', 'apply_link_overrides', 'board_quarantine', 'staged_sources',
                  'crawl_runs', 'crawl_run_boards', 'crawl_control_requests', 'catalog_leases',
                  'catalog_admin_jobs', 'catalog_admin_sources', 'catalog_admin_boards',
            'published_ready_matching_jobs','published_matching_status','published_job_dates','published_openings',
            'published_browse_status','published_browse_order','published_browse_openings')
          AND (has_any_column_privilege(current_user,oid,'SELECT,INSERT,UPDATE,REFERENCES')
            OR has_table_privilege(current_user,oid,'DELETE,TRUNCATE,TRIGGER,MAINTAIN')))
     OR has_sequence_privilege(current_user,'jobs.publication_batch','USAGE,SELECT,UPDATE')
  THEN RAISE EXCEPTION 'unexpected publication privileges'; END IF;
  PERFORM jobs.creation_day_threshold();
  PERFORM id,date_kind FROM jobs.published_job_dates LIMIT 1;
END $$;
