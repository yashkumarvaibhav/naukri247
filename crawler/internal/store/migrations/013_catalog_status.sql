-- 013: catalog freshness for the public "updated" time.
-- Versions 010, 011 and 012 are reserved by other branches.
--
-- The crawl writer sets catalog_refreshed_at only for an unfiltered catalog pass
-- with at least one complete observation (a non-truncated ok board, or
-- not-modified). That includes a pass with no new listings, a not-modified pass,
-- and a pass that also had board failures or truncated boards, as long as one
-- observation was complete. Platform, board and limit invocations, empty passes,
-- failed-only passes, truncated-only passes and run errors leave the column null.
--
-- Rows written before this column existed stay null. Do not backfill them from
-- finished_at, boards_ok, or job activity: those fields do not identify a
-- qualifying pass (platform and board were stored empty, and boards_ok includes
-- truncated boards).

ALTER TABLE jobs.crawl_runs
    ADD COLUMN IF NOT EXISTS catalog_refreshed_at timestamptz;

-- One timestamp for the API login. No board, company, platform, error, or count.
CREATE OR REPLACE VIEW jobs.catalog_status WITH (security_barrier = true) AS
SELECT max(catalog_refreshed_at) AS refreshed_at
FROM jobs.crawl_runs;

REVOKE ALL ON jobs.catalog_status FROM PUBLIC;

-- The role is created by ops/api-role.sql. Crawler CI has no such role and skips the grant.
DO $$
BEGIN
    IF to_regrole('naukri247_api') IS NOT NULL THEN
        GRANT SELECT ON jobs.catalog_status TO naukri247_api;
    ELSE
        RAISE NOTICE 'naukri247_api does not exist here; catalog_status grant skipped';
    END IF;
END $$;
