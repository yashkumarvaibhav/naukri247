-- Missing timestamps have no confirmation evidence. Require a full read before
-- trusting validators written by older crawlers, which could retain truncated ETags.
ALTER TABLE jobs.boards ADD COLUMN last_ok_at timestamptz;
ALTER TABLE jobs.job_sources ADD COLUMN last_seen_at timestamptz;
UPDATE jobs.boards SET etag = '' WHERE etag <> '';

-- Keep the existing view identity, grants and typed projections. The matching
-- view inherits this gate; the cutoff advances at midnight in India.

CREATE OR REPLACE VIEW jobs.published_jobs WITH (security_barrier = true) AS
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
       checked.last_seen_at AS last_checked_at
FROM jobs.published_jobs_facts AS p
JOIN jobs.jobs AS j ON j.id = p.id
JOIN LATERAL (
    SELECT s.last_seen_at
    FROM jobs.job_sources AS s
    WHERE s.job_id = j.id
      AND s.last_seen_at >= (((statement_timestamp() AT TIME ZONE 'Asia/Kolkata')::date - 7)::timestamp
                             AT TIME ZONE 'Asia/Kolkata')
    ORDER BY s.last_seen_at DESC
    LIMIT 1
) AS checked ON true;
