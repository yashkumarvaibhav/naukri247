-- Only expose a positive fact for the exact published target. RippleHire
-- fragments identify individual jobs even though CR-8 ignores them.
SET LOCAL lock_timeout = '2s';
CREATE OR REPLACE VIEW jobs.published_careers_pages WITH (security_barrier=true) AS
SELECT p.id, p.apply_url
FROM jobs.published_jobs p
WHERE p.apply_url <> '' AND (
    SELECT bool_or(b.platform = 'careerpage' AND s.apply_url = p.apply_url)
       AND bool_and(s.apply_url_norm = '' AND b.platform <> 'ripplehire'
           AND s.apply_url !~* '^https://([^. /]+[.])*ripplehire[.]com[/:].*#.+')
    FROM jobs.job_sources s JOIN jobs.boards b ON b.id = s.board_id
    WHERE s.job_id = p.id
);
REVOKE ALL ON jobs.published_careers_pages FROM PUBLIC;
DO $$
BEGIN
    IF to_regrole('naukri247_api') IS NOT NULL THEN
        GRANT SELECT (id, apply_url) ON jobs.published_careers_pages TO naukri247_api;
    END IF;
END $$;
