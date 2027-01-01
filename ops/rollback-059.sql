-- Run in one transaction with crawls stopped. Use the pre-059 writer and
-- run prepare-browse after commit. No rehearsal files or psql commands.
SET LOCAL lock_timeout = '2s';

DO $rollback$
DECLARE
    deadline timestamptz := clock_timestamp() + current_setting('lock_timeout')::interval;
    old_views oid[] := ARRAY['jobs.open_jobs'::regclass, 'jobs.publication_candidates'::regclass,
                             'jobs.published_jobs'::regclass];
    readers text[];
    columns058 text;
    ddl text;
    previous_path text := current_setting('search_path');
BEGIN
    IF EXISTS (SELECT FROM jobs.schema_migrations WHERE version>'059') THEN
        RAISE EXCEPTION 'Later migrations installed';
    END IF;
    IF NOT EXISTS (SELECT FROM jobs.schema_migrations WHERE version='059') THEN
        RETURN;
    END IF;

    -- Also protect the direct readers we rebind below. The outer prepared
    -- openings view references pg_class through status, so lock just that
    -- view by a transactional rename and rename back before capturing SQL.
    -- This is the only blocking acquisition and comes before all others.
    LOOP
        BEGIN
            ALTER VIEW jobs.published_browse_openings RENAME TO published_browse_openings_059;
            ALTER VIEW jobs.published_browse_openings_059 RENAME TO published_browse_openings;
            LOCK TABLE jobs.published_matching_jobs, jobs.published_openings,
                       jobs.published_role_evidence, jobs.catalog_admin_jobs,
                       jobs.published_hold_revision, jobs.browse_expected,
                       jobs.published_job_dates, jobs.published_jobs,
                       jobs.publication_candidates, jobs.open_jobs, jobs.jobs
                IN ACCESS EXCLUSIVE MODE NOWAIT;
            EXIT;
        EXCEPTION WHEN lock_not_available THEN
            PERFORM pg_sleep(0.01);
            IF clock_timestamp() >= deadline THEN
                RAISE EXCEPTION '059 rollback lock timeout' USING ERRCODE='55P03';
            END IF;
        END;
    END LOOP;

    PERFORM set_config('search_path','pg_catalog',true);
    -- PostgreSQL cannot shorten a view in place. Capture just the direct
    -- readers before renaming, then rebind them in place to keep their
    -- identities, barriers, grants and downstream dependencies.
    SELECT array_agg(format('CREATE OR REPLACE VIEW %s %s AS %s', c.oid::regclass,
               coalesce('WITH (' || array_to_string(c.reloptions, ',') || ')',''),
               pg_get_viewdef(c.oid)) ORDER BY c.oid)
    INTO readers
    FROM pg_class c
    WHERE c.relnamespace='jobs'::regnamespace AND c.relkind='v'
      AND NOT c.oid=ANY(old_views)
      AND EXISTS (
          SELECT FROM pg_rewrite r JOIN pg_depend d ON d.objid=r.oid
          WHERE r.ev_class=c.oid AND d.classid='pg_rewrite'::regclass
            AND d.refclassid='pg_class'::regclass AND d.refobjid=ANY(old_views)
      );

    ALTER VIEW jobs.published_jobs RENAME TO published_jobs_059;
    ALTER VIEW jobs.publication_candidates RENAME TO publication_candidates_059;
    ALTER VIEW jobs.open_jobs RENAME TO open_jobs_059;

    -- 054 SELECT * as expanded before the two appended columns.
    SELECT string_agg(quote_ident(attname), ',' ORDER BY attnum) INTO columns058
    FROM pg_attribute WHERE attrelid='jobs.open_jobs_059'::regclass
        AND attnum>0 AND NOT attisdropped AND attname NOT IN ('place_line','wide_city');
    EXECUTE format($view$
        CREATE VIEW jobs.open_jobs AS SELECT %s FROM jobs.jobs
        WHERE apply_by IS NULL OR apply_by >=
            (SELECT (statement_timestamp() AT TIME ZONE 'Asia/Kolkata')::date)
    $view$, columns058);

    -- 049 with 054's open_jobs substitution, followed by 057's public card.
    CREATE OR REPLACE VIEW jobs.publication_candidates AS
    SELECT p.*,
           CASE WHEN j.work_mode IN ('onsite', 'hybrid', 'remote')
                     AND j.details #>> '{work_mode,value}' = j.work_mode
                     AND j.details #>> '{work_mode,source}' IN ('api', 'rules')
                     AND j.details #>> '{work_mode,confidence}' IN ('high', 'medium')
               THEN j.work_mode END AS published_work_mode,
           (j.details #>> '{work_mode,source}') IS NOT DISTINCT FROM 'rules'
               AS work_mode_from_description,
           COALESCE(j.fresher_friendly, false) AS fresher_friendly,
           CASE WHEN j.fresher_friendly
                     AND j.details #>> '{fresher_friendly_reason,value}' IN (
                         'low_experience_minimum', 'internship', 'early_career_title',
                         'entry_level_eligibility', 'freshers_can_apply', 'graduate_eligibility',
                         'eligible_batch', 'apprenticeship', 'no_experience_required'
                     )
               THEN j.details #>> '{fresher_friendly_reason,value}' END AS fresher_reason,
           COALESCE(checked.last_seen_at, grouped.last_seen_at) AS last_checked_at,
           CASE WHEN j.fresher_friendly THEN
               CASE j.details #>> '{fresher_friendly_reason,value}'
                   WHEN 'early_career_title' THEN
                       CASE WHEN p.title !~* '\m(junior|jr)\M' THEN 'fresher'
                            WHEN minimum.months = 0 AND p.employer_numeric_experience THEN 'fresher'
                            WHEN minimum.months IS NULL OR minimum.months <= 12 THEN 'early_career' END
                   WHEN 'low_experience_minimum' THEN
                       CASE WHEN minimum.months = 0 THEN 'fresher'
                            WHEN minimum.months BETWEEN 1 AND 12 THEN 'early_career' END
                   WHEN 'internship' THEN 'fresher'
                   WHEN 'apprenticeship' THEN 'fresher'
                   WHEN 'no_experience_required' THEN 'fresher'
                   WHEN 'freshers_can_apply' THEN 'fresher'
                   WHEN 'graduate_eligibility' THEN 'fresher'
                   WHEN 'entry_level_eligibility' THEN 'fresher'
                   WHEN 'eligible_batch' THEN 'fresher'
               END
           END AS fresher_tier, j.tech_unsure, j.apply_by, j.seniority, j.id AS canonical_id
    FROM jobs.published_jobs_facts AS p
    JOIN jobs.open_jobs AS j ON j.id = p.id
    CROSS JOIN LATERAL (
        SELECT COALESCE(p.experience_months_min, p.experience_min::integer * 12) AS months
    ) AS minimum
    CROSS JOIN (SELECT EXISTS (SELECT 1 FROM jobs.last_checked_backfill) AS complete) AS backfill
    -- The setting only selects between equivalent checks. NULL, a reset
    -- placeholder and unknown values all use the original keyed lookup.
    -- A WHERE guard below a hash aggregate still allocates its full table
    -- for a small range. Stop above Unique instead. LIMIT NULL has no cap.
    LEFT JOIN (
        SELECT DISTINCT ON (s.job_id) s.job_id, s.last_seen_at
        FROM jobs.job_sources s JOIN jobs.boards b ON b.id=s.board_id
        WHERE s.last_seen_at >= CASE WHEN b.platform='workday'
              THEN (SELECT (((statement_timestamp() AT TIME ZONE 'Asia/Kolkata')::date-14)::timestamp
                             AT TIME ZONE 'Asia/Kolkata'))
              ELSE (SELECT (((statement_timestamp() AT TIME ZONE 'Asia/Kolkata')::date-7)::timestamp
                             AT TIME ZONE 'Asia/Kolkata'))
          END
        ORDER BY s.job_id, s.last_seen_at DESC
        LIMIT CASE WHEN current_setting('naukri247.broad_candidates', true) = 'on'
                    AND EXISTS (SELECT 1 FROM jobs.last_checked_backfill)
                   THEN NULL ELSE 0 END
    ) AS grouped ON grouped.job_id=j.id
    LEFT JOIN LATERAL (
        SELECT s.last_seen_at
        FROM jobs.job_sources AS s
        JOIN jobs.boards AS b ON b.id = s.board_id
        WHERE backfill.complete AND s.job_id = j.id
          AND s.last_seen_at >= (((statement_timestamp() AT TIME ZONE 'Asia/Kolkata')::date
                                  - CASE WHEN b.platform = 'workday' THEN 14 ELSE 7 END)::timestamp
                                 AT TIME ZONE 'Asia/Kolkata')
        ORDER BY s.last_seen_at DESC
        -- Do not start an empty top-one sort per job during a broad scan.
        LIMIT CASE WHEN (SELECT current_setting('naukri247.broad_candidates', true) = 'on')
                   THEN 0 ELSE 1 END
    ) AS checked ON true
    WHERE (NOT backfill.complete OR checked.last_seen_at IS NOT NULL OR grouped.last_seen_at IS NOT NULL)
      AND NOT EXISTS (
          SELECT 1 FROM jobs.publication_holds AS h
          WHERE h.job_id = j.id AND h.active
      );
    CREATE OR REPLACE VIEW jobs.published_jobs WITH (security_barrier = true) AS
    SELECT p.id, p.title, p.company,
           CASE WHEN p.tech_unsure THEN (SELECT h.domains FROM jobs.hidden_tech_roles h WHERE h.id=p.canonical_id)
                ELSE p.domains END AS domains,
           p.locations, p.experience_min, p.experience_max, p.job_type, p.posted_at, p.listed_at,
           p.apply_url, p.description, p.pay_min, p.pay_max, p.pay_unit, p.pay_basis,
           p.stipend_min, p.stipend_max, p.stipend_unit, p.foreign_pay,
           p.suggested_min, p.suggested_max, p.suggested_label, p.employer_numeric_experience,
           p.experience_months_min, p.experience_months_max, p.published_work_mode,
           p.work_mode_from_description, p.fresher_friendly, p.fresher_reason,
           p.last_checked_at, p.fresher_tier, p.tech_unsure AS resolved_tech
    FROM jobs.publication_candidates p
    WHERE NOT p.tech_unsure OR p.canonical_id IN (
        SELECT id FROM jobs.hidden_tech_roles
        WHERE (SELECT enabled FROM jobs.hidden_tech) AND cardinality(domains)>0
    );

    FOREACH ddl IN ARRAY coalesce(readers, ARRAY[]::text[]) LOOP
        EXECUTE ddl;
    END LOOP;

    -- Replay relation and surviving column privileges on the three views.
    FOR ddl IN
        SELECT format('GRANT %s%s ON jobs.%I TO %s%s', g.privilege_type,
                      coalesce(' (' || quote_ident(a.attname) || ')',''),
                      left(c.relname,-4),
                      CASE WHEN g.grantee=0 THEN 'PUBLIC' ELSE quote_ident(pg_get_userbyid(g.grantee)) END,
                      CASE WHEN g.is_grantable THEN ' WITH GRANT OPTION' ELSE '' END)
        FROM pg_class c
        CROSS JOIN LATERAL (
            SELECT NULL::name AS attname, c.relacl AS acl
            UNION ALL
            SELECT attname, attacl FROM pg_attribute WHERE attrelid=c.oid
              AND attnum>0 AND NOT attisdropped AND attname NOT IN ('place_line','wide_city')
        ) a
        CROSS JOIN LATERAL aclexplode(a.acl) g
        WHERE c.oid=ANY(old_views) AND g.grantee<>c.relowner
    LOOP
        EXECUTE ddl;
    END LOOP;

    DROP VIEW jobs.published_jobs_059, jobs.publication_candidates_059, jobs.open_jobs_059;
    ALTER TABLE jobs.jobs DROP COLUMN place_line, DROP COLUMN wide_city;
    DELETE FROM jobs.schema_migrations WHERE version='059';
    PERFORM set_config('search_path',previous_path,true);
END $rollback$;
