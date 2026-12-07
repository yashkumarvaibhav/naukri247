-- 028: homepage crawl lease and catalog activity.
-- Migration 025 is intentionally unused. This file is additive.
-- jobs.catalog_status is unchanged: Coverage and the outage export still read
-- the qualifying full-sweep timestamp from that view.
--
-- A catalog-writing crawl holds one lease row for its own run id. Heartbeats
-- move that row's expiry. Finish deletes only that row. A crash, a stalled
-- heartbeat, or a file-only check leaves no live row once the expiry passes.
--
-- Activity reuses boards.last_ok_at for a committed successful scan, including
-- an unchanged board confirmed by HTTP 304. Real committed job edits and
-- additions are jobs.updated_at. Closures are job_closures.closed_at, including
-- when the published totals do not change. Employer inserts and real renames
-- stamp companies.catalog_changed_at. Failed checks, truncated scans, no-op
-- company writes, and rolled-back transactions do not move these columns.

ALTER TABLE jobs.companies
    ADD COLUMN IF NOT EXISTS catalog_changed_at timestamptz;

ALTER TABLE jobs.companies
    ALTER COLUMN catalog_changed_at SET DEFAULT now();

CREATE TABLE IF NOT EXISTS jobs.catalog_leases (
    run_id uuid PRIMARY KEY,
    expires_at timestamptz NOT NULL
);

CREATE INDEX IF NOT EXISTS catalog_leases_expires ON jobs.catalog_leases (expires_at);
CREATE INDEX IF NOT EXISTS boards_last_ok_at ON jobs.boards (last_ok_at) WHERE last_ok_at IS NOT NULL;
CREATE INDEX IF NOT EXISTS jobs_updated_at ON jobs.jobs (updated_at);
CREATE INDEX IF NOT EXISTS companies_catalog_changed_at ON jobs.companies (catalog_changed_at)
    WHERE catalog_changed_at IS NOT NULL;

-- Two timestamps only. No run id, board, company, platform, or error.
CREATE OR REPLACE VIEW jobs.catalog_activity WITH (security_barrier = true) AS
SELECT
    (
        SELECT max(expires_at)
        FROM jobs.catalog_leases
        WHERE expires_at > clock_timestamp()
    ) AS live_until,
    (
        SELECT max(stamp)
        FROM (
            SELECT max(last_ok_at) AS stamp FROM jobs.boards
            UNION ALL
            SELECT max(updated_at) FROM jobs.jobs
            UNION ALL
            SELECT max(catalog_changed_at) FROM jobs.companies
            UNION ALL
            SELECT max(closed_at) FROM jobs.job_closures
        ) AS stamps
    ) AS activity_at;

REVOKE ALL ON jobs.catalog_leases FROM PUBLIC;
REVOKE ALL ON jobs.catalog_activity FROM PUBLIC;

DO $$
BEGIN
    IF to_regrole('naukri247_api') IS NOT NULL THEN
        GRANT SELECT ON jobs.catalog_activity TO naukri247_api;
    ELSE
        RAISE NOTICE 'naukri247_api does not exist here; catalog_activity grant skipped';
    END IF;
END $$;
