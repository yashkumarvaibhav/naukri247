-- Only canonical job IDs and removal times. The API reconciles expired entries before
-- pruning old markers so an outage cannot make a closed application look open again.
CREATE TABLE IF NOT EXISTS jobs.job_closures (
    id bigint PRIMARY KEY,
    closed_at timestamptz NOT NULL
);

CREATE INDEX IF NOT EXISTS job_closures_by_date ON jobs.job_closures (closed_at);

CREATE OR REPLACE FUNCTION jobs.record_job_closure() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    INSERT INTO jobs.job_closures (id, closed_at)
    VALUES (OLD.id, statement_timestamp())
    ON CONFLICT (id) DO NOTHING;
    RETURN OLD;
END;
$$;

REVOKE ALL ON FUNCTION jobs.record_job_closure() FROM PUBLIC;
CREATE OR REPLACE TRIGGER record_job_closure AFTER DELETE ON jobs.jobs
FOR EACH ROW EXECUTE FUNCTION jobs.record_job_closure();

CREATE OR REPLACE VIEW jobs.published_job_closures WITH (security_barrier = true) AS
SELECT id, closed_at,
       ((closed_at AT TIME ZONE 'UTC') + interval '6 months') AT TIME ZONE 'UTC' AS kept_until
FROM jobs.job_closures;

-- The API can run this fixed cleanup only. It cannot read or write the underlying table.
-- Bound the requested cleanup clock by the database clock.
CREATE OR REPLACE FUNCTION jobs.prune_job_closures(as_of timestamptz) RETURNS bigint
LANGUAGE sql SECURITY DEFINER SET search_path = pg_catalog AS $$
    WITH pruned AS (
        DELETE FROM jobs.job_closures
        WHERE as_of IS NOT NULL
          AND closed_at < (
              (LEAST(as_of, statement_timestamp()) AT TIME ZONE 'UTC') - interval '7 months'
          ) AT TIME ZONE 'UTC'
        RETURNING 1
    )
    SELECT count(*) FROM pruned;
$$;

REVOKE ALL ON FUNCTION jobs.prune_job_closures(timestamptz) FROM PUBLIC;
REVOKE ALL ON jobs.job_closures, jobs.published_job_closures FROM PUBLIC;
DO $$
BEGIN
    IF to_regrole('naukri247_api') IS NOT NULL THEN
        GRANT SELECT ON jobs.published_job_closures TO naukri247_api;
        GRANT EXECUTE ON FUNCTION jobs.prune_job_closures(timestamptz) TO naukri247_api;
    END IF;
END;
$$;
