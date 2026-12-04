-- Only canonical job IDs and removal times. Retain these tiny public-catalog markers
-- so expiry can be reconciled even when the API has been offline through several crawls.
CREATE TABLE IF NOT EXISTS jobs.job_closures (
    id bigint PRIMARY KEY,
    closed_at timestamptz NOT NULL
);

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

REVOKE ALL ON jobs.job_closures, jobs.published_job_closures FROM PUBLIC;
DO $$
BEGIN
    IF to_regrole('naukri247_api') IS NOT NULL THEN
        GRANT SELECT ON jobs.published_job_closures TO naukri247_api;
    END IF;
END;
$$;
