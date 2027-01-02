-- Presentation only. 056 orders IDs, both readers fetch these facts after paging.
SET LOCAL lock_timeout = '2s';

-- Readers enter published_jobs through publication_candidates. Its facts
-- branch already reaches jobs.jobs before the open_jobs branch. Dates enter
-- open_jobs directly, openings and browse_changes can start at jobs.jobs,
-- and matching/administration can join both sides. There is no single
-- blocking order. Never wait holding part of the recursive view lock.
-- Only lock the changed tree: recursing from prepared status would also
-- request ACCESS EXCLUSIVE on pg_class. Judge/writer table locks conflict
-- at jobs.jobs too. A failed subtransaction releases every partial lock.
DO $locks$
DECLARE
    deadline timestamptz := clock_timestamp() + current_setting('lock_timeout')::interval;
BEGIN
    LOOP
        BEGIN
            LOCK TABLE jobs.published_jobs, jobs.publication_candidates,
                       jobs.open_jobs, jobs.jobs IN ACCESS EXCLUSIVE MODE NOWAIT;
            EXIT;
        EXCEPTION WHEN lock_not_available THEN
            PERFORM pg_sleep(0.01);
            IF clock_timestamp() >= deadline THEN
                RAISE EXCEPTION '059 lock timeout before altering jobs.jobs' USING ERRCODE='55P03';
            END IF;
        END;
    END LOOP;
END $locks$;

ALTER TABLE jobs.jobs ADD COLUMN IF NOT EXISTS place_line text,
                      ADD COLUMN IF NOT EXISTS wide_city text;

CREATE OR REPLACE VIEW jobs.open_jobs AS
SELECT * FROM jobs.jobs
WHERE apply_by IS NULL OR apply_by >=
    (SELECT (statement_timestamp() AT TIME ZONE 'Asia/Kolkata')::date);

-- Append to 049 and 057 without replacing grants or the visibility predicates.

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
       END AS fresher_tier, j.tech_unsure, j.apply_by, j.seniority, j.id AS canonical_id, j.place_line, j.wide_city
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
       -- 051 and 056 group by the original source locations. Only readers
       -- and the prepared search projection see the additional town.
       CASE WHEN cardinality(p.locations)=0 AND p.wide_city IS NOT NULL
            THEN ARRAY[p.wide_city] ELSE p.locations END AS locations,
       p.experience_min, p.experience_max, p.job_type, p.posted_at, p.listed_at,
       p.apply_url, p.description, p.pay_min, p.pay_max, p.pay_unit, p.pay_basis,
       p.stipend_min, p.stipend_max, p.stipend_unit, p.foreign_pay,
       p.suggested_min, p.suggested_max, p.suggested_label, p.employer_numeric_experience,
       p.experience_months_min, p.experience_months_max, p.published_work_mode,
       p.work_mode_from_description, p.fresher_friendly, p.fresher_reason,
       p.last_checked_at, p.fresher_tier, p.tech_unsure AS resolved_tech, p.place_line
FROM jobs.publication_candidates p
WHERE NOT p.tech_unsure OR p.canonical_id IN (
    SELECT id FROM jobs.hidden_tech_roles
    WHERE (SELECT enabled FROM jobs.hidden_tech) AND cardinality(domains)>0
);

-- Invalidate the old certification atomically. The next prepare refreshes
-- schema_versions and the existing dirty overlay handles any town changes.
INSERT INTO jobs.schema_migrations(version) VALUES ('059') ON CONFLICT DO NOTHING;
