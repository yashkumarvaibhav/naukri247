-- Keep eligibility in the existing detail projection. A legacy column value
-- alone is insufficient because some old sources assumed on-site from a city.
ALTER VIEW jobs.published_jobs RENAME TO published_jobs_facts;

CREATE VIEW jobs.published_jobs WITH (security_barrier = true) AS
SELECT p.*,
       CASE WHEN j.work_mode IN ('onsite', 'hybrid', 'remote')
                 AND j.details #>> '{work_mode,value}' = j.work_mode
                 AND j.details #>> '{work_mode,source}' IN ('api', 'rules')
                 AND j.details #>> '{work_mode,confidence}' IN ('high', 'medium')
           THEN j.work_mode END AS published_work_mode,
       (j.details #>> '{work_mode,source}') IS NOT DISTINCT FROM 'rules'
           AS work_mode_from_description
FROM jobs.published_jobs_facts AS p
LEFT JOIN jobs.jobs AS j ON j.id = p.id;

DO $$
BEGIN
    IF to_regrole('naukri247_api') IS NOT NULL THEN
        REVOKE SELECT ON jobs.published_jobs_facts FROM naukri247_api;
        GRANT SELECT ON jobs.published_jobs TO naukri247_api;
    END IF;
END $$;
