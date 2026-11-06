-- 009: read-only published jobs for the API (D-068, 03b-lite).
-- Versions 004, 005, 007 and 008 belong to other branches and are intentionally not used here.
-- The API login (naukri247_api) reads only this view: open India / India-remote tech jobs
-- (CR-5: an Indian location, remote scope India / APAC / worldwide, or an India-based company
-- with no recognised location). Expired jobs are deleted by the crawler, so every row is open.
-- The view runs with its owner's (crawler) rights; the API gets no rights on any jobs table.

-- Newest-first keyset paging: ORDER BY listed_at DESC, id DESC with (listed_at, id) < cursor.
CREATE INDEX IF NOT EXISTS jobs_published_order
    ON jobs.jobs ((COALESCE(posted_at, first_seen_at)), id);
-- The job-type filter (full-time / internship / ...) with the same order.
CREATE INDEX IF NOT EXISTS jobs_published_type_order
    ON jobs.jobs (job_type, (COALESCE(posted_at, first_seen_at)), id);
-- The field filter (domains @> ARRAY['software_it']).
CREATE INDEX IF NOT EXISTS jobs_domains_gin ON jobs.jobs USING gin (domains);

-- security_barrier: the row filter below runs before any caller-supplied condition.
-- description is the crawler's gzip-compressed plain text (CR-7, at most 80,000 characters).
CREATE OR REPLACE VIEW jobs.published_jobs WITH (security_barrier = true) AS
SELECT j.id,
       j.title,
       c.name AS company,
       j.domains,
       j.locations,
       j.experience_min,
       j.experience_max,
       j.job_type,
       j.posted_at,
       COALESCE(j.posted_at, j.first_seen_at) AS listed_at,
       j.apply_url,
       j.description
FROM jobs.jobs AS j
JOIN jobs.companies AS c ON c.id = j.company_id
WHERE j.domains && ARRAY['software_it', 'hardware_electronics']::text[]
  AND ('IN' = ANY (j.country_codes)
       OR j.remote_scope IN ('india', 'apac', 'worldwide')
       OR j.location_unknown);

REVOKE ALL ON jobs.published_jobs FROM PUBLIC;

-- Only the API login, and only USAGE on the schema plus SELECT on this view.
-- The role is created by ops/api-role.sql; databases without it (crawler CI, local) skip the grant.
DO $$
BEGIN
    IF to_regrole('naukri247_api') IS NOT NULL THEN
        GRANT USAGE ON SCHEMA jobs TO naukri247_api;
        GRANT SELECT ON jobs.published_jobs TO naukri247_api;
    ELSE
        RAISE NOTICE 'naukri247_api does not exist here; published_jobs grant skipped';
    END IF;
END $$;
