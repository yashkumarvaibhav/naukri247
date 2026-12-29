-- Preserve 040's private view identity, grants, public barriers and consumers.
-- Only ordinary ranking opts in, after its watermark. A source must qualify
-- before max, independently of the quarantine rule in published_jobs_facts.
SET LOCAL lock_timeout = '2s';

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
JOIN jobs.jobs AS j ON j.id = p.id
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
