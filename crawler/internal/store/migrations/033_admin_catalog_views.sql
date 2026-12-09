-- 033: staff catalog views (AS-9). Grants stay in ops.
-- The public views hide moderated rows. Staff reads use these
-- security-barrier views. The API role is not granted here.
-- ops/api-catalog-grants.sql grants SELECT after this migration.

CREATE VIEW jobs.catalog_admin_jobs WITH (security_barrier = true) AS
SELECT j.id,
       j.title,
       c.name AS company,
       c.domain AS company_domain,
       j.apply_url AS source_apply_url,
       (m.hidden IS TRUE) AS hidden,
       m.reason AS moderation_reason,
       m.changed_at AS moderation_at,
       o.url AS override_url,
       o.evidence_url AS override_evidence_url,
       COALESCE(o.needs_review, false) AS override_needs_review,
       o.source_apply_url AS override_source_apply_url,
       (
         SELECT b.id
         FROM jobs.job_sources s
         JOIN jobs.boards b ON b.id = s.board_id
         WHERE s.job_id = j.id
         ORDER BY s.id
         LIMIT 1
       ) AS board_id,
       (
         SELECT b.platform
         FROM jobs.job_sources s
         JOIN jobs.boards b ON b.id = s.board_id
         WHERE s.job_id = j.id
         ORDER BY s.id
         LIMIT 1
       ) AS board_platform,
       (
         EXISTS (SELECT 1 FROM jobs.job_sources s WHERE s.job_id = j.id)
         AND NOT EXISTS (
           SELECT 1
           FROM jobs.job_sources s
           LEFT JOIN jobs.board_quarantine q
             ON q.board_id = s.board_id AND q.active
           WHERE s.job_id = j.id AND q.board_id IS NULL
         )
       ) AS quarantined
FROM jobs.jobs j
JOIN jobs.companies c ON c.id = j.company_id
LEFT JOIN jobs.job_moderation m ON m.job_id = j.id
LEFT JOIN jobs.apply_link_overrides o ON o.job_id = j.id
WHERE j.domains && ARRAY['software_it', 'hardware_electronics']::text[]
  AND (
    'IN' = ANY (j.country_codes)
    OR j.remote_scope IN ('india', 'apac', 'worldwide')
    OR j.location_unknown
  );

CREATE VIEW jobs.catalog_admin_sources WITH (security_barrier = true) AS
SELECT s.job_id,
       s.apply_url,
       s.source_job_id,
       b.id AS board_id,
       b.platform,
       b.token,
       b.tenant,
       b.site,
       b.wd,
       c.name AS company,
       c.domain AS company_domain,
       EXISTS (
         SELECT 1 FROM jobs.board_quarantine q
         WHERE q.board_id = b.id AND q.active
       ) AS quarantined
FROM jobs.job_sources s
JOIN jobs.boards b ON b.id = s.board_id
JOIN jobs.companies c ON c.id = b.company_id
JOIN jobs.jobs j ON j.id = s.job_id
WHERE j.domains && ARRAY['software_it', 'hardware_electronics']::text[]
  AND (
    'IN' = ANY (j.country_codes)
    OR j.remote_scope IN ('india', 'apac', 'worldwide')
    OR j.location_unknown
  );

CREATE VIEW jobs.catalog_admin_boards WITH (security_barrier = true) AS
SELECT b.id,
       c.name AS company,
       c.domain,
       b.platform,
       b.token,
       b.tenant,
       b.site,
       b.wd,
       b.enabled,
       b.failing,
       b.last_status,
       b.last_error,
       b.last_run_at,
       b.last_ok_at,
       b.consecutive_failures,
       COALESCE(q.active, false) AS quarantined,
       q.reason AS quarantine_reason,
       q.quarantined_at,
       q.released_at
FROM jobs.boards b
JOIN jobs.companies c ON c.id = b.company_id
LEFT JOIN jobs.board_quarantine q ON q.board_id = b.id;

REVOKE ALL ON jobs.catalog_admin_jobs, jobs.catalog_admin_sources, jobs.catalog_admin_boards FROM PUBLIC;
