-- Reuse the publication plan across detail reads. Only answer for the
-- exact published target. RippleHire fragments are job-specific despite CR-8.
SET LOCAL lock_timeout = '2s';
CREATE OR REPLACE FUNCTION jobs.careers_page(bigint, text) RETURNS boolean
LANGUAGE plpgsql STABLE STRICT SECURITY DEFINER
SET search_path = pg_catalog SET plan_cache_mode = force_generic_plan AS $$
BEGIN
    RETURN EXISTS (
        SELECT FROM jobs.published_jobs p
        WHERE p.id = $1 AND p.apply_url = $2 AND p.apply_url <> '' AND (
            SELECT bool_or(b.platform = 'careerpage' AND s.apply_url = p.apply_url)
               AND bool_and(s.apply_url_norm = '' AND b.platform <> 'ripplehire'
                   AND s.apply_url !~* '^https://([^. /]+[.])*ripplehire[.]com[/:].*#.+')
            FROM jobs.job_sources s JOIN jobs.boards b ON b.id = s.board_id
            WHERE s.job_id = p.id
        )
    );
END $$;
REVOKE ALL ON FUNCTION jobs.careers_page(bigint,text) FROM PUBLIC;
DO $$
BEGIN
    IF to_regrole('naukri247_api') IS NOT NULL THEN
        GRANT EXECUTE ON FUNCTION jobs.careers_page(bigint,text) TO naukri247_api;
    END IF;
END $$;
