-- D-100: a source on a Workday board counts as confirmation for 14 IST calendar
-- days, including day 14. Every other hiring system keeps the seven-day rule
-- from 018. The newest source still inside its own window supplies
-- last_checked_at. Only the cutoff changes; the view keeps its columns, grants
-- and the 018 backfill gate, and the matching view inherits the rule.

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
CROSS JOIN (SELECT EXISTS (SELECT 1 FROM jobs.last_checked_backfill) AS complete) AS backfill
LEFT JOIN LATERAL (
    SELECT s.last_seen_at
    FROM jobs.job_sources AS s
    JOIN jobs.boards AS b ON b.id = s.board_id
    WHERE backfill.complete AND s.job_id = j.id
      AND s.last_seen_at >= (((statement_timestamp() AT TIME ZONE 'Asia/Kolkata')::date
                              - CASE WHEN b.platform = 'workday' THEN 14 ELSE 7 END)::timestamp
                             AT TIME ZONE 'Asia/Kolkata')
    ORDER BY s.last_seen_at DESC
    LIMIT 1
) AS checked ON true
WHERE NOT backfill.complete OR checked.last_seen_at IS NOT NULL;
