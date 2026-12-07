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
-- an unchanged board confirmed by HTTP 304. A job edit counts only while that
-- job is in jobs.published_jobs. A closure counts only when the deleted job
-- was published, recorded as job_closures.catalog_at. A real change to the
-- published employer roster stamps coverage_roster.changed_at. Hidden edits
-- and deletes, failed or truncated scans, no-op roster syncs, and rolled-back
-- transactions do not move activity. companies.catalog_changed_at stays for
-- the crawl writer; the homepage does not read it.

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

ALTER TABLE jobs.job_closures
    ADD COLUMN IF NOT EXISTS catalog_at timestamptz;

ALTER TABLE jobs.coverage_roster
    ADD COLUMN IF NOT EXISTS changed_at timestamptz;

-- A direct delete can still see the row in jobs.published_jobs. Source expiry
-- removes the last confirming source first, so the crawler records publication
-- before that delete and stamps catalog_at in the same transaction. The later
-- AFTER trigger keeps the closure for every delete and does not clear catalog_at.
CREATE OR REPLACE FUNCTION jobs.note_published_closure() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM jobs.published_jobs WHERE id = OLD.id) THEN
        INSERT INTO jobs.job_closures (id, closed_at, catalog_at)
        VALUES (OLD.id, statement_timestamp(), statement_timestamp())
        ON CONFLICT (id) DO UPDATE
            SET catalog_at = EXCLUDED.catalog_at
            WHERE jobs.job_closures.catalog_at IS NULL;
    END IF;
    RETURN OLD;
END;
$$;

REVOKE ALL ON FUNCTION jobs.note_published_closure() FROM PUBLIC;
DROP TRIGGER IF EXISTS jobs_note_published_closure ON jobs.jobs;
CREATE TRIGGER jobs_note_published_closure
    BEFORE DELETE ON jobs.jobs
    FOR EACH ROW EXECUTE FUNCTION jobs.note_published_closure();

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
            SELECT max(j.updated_at)
            FROM jobs.jobs AS j
            WHERE EXISTS (SELECT 1 FROM jobs.published_jobs AS p WHERE p.id = j.id)
            UNION ALL
            SELECT max(changed_at) FROM jobs.coverage_roster
            UNION ALL
            SELECT max(catalog_at) FROM jobs.job_closures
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
