SET LOCAL lock_timeout = '2s';

-- Inline this gate into the existing jobs scan in both publication paths.
-- Keep the calendar expression out of the row loop.
CREATE OR REPLACE VIEW jobs.open_jobs AS
SELECT * FROM jobs.jobs
WHERE apply_by IS NULL OR apply_by >=
    (SELECT (statement_timestamp() AT TIME ZONE 'Asia/Kolkata')::date);
REVOKE ALL ON jobs.open_jobs FROM PUBLIC;

-- 049 supplies 040's cards. 048 intentionally reads the same base row
-- independently for the lightweight date projection. Preserve both plans,
-- every output column, grants and dependent objects. Fail on schema drift.
DO $$
DECLARE
    v regclass;
    definition text;
    previous_path text := current_setting('search_path');
BEGIN
    PERFORM set_config('search_path','pg_catalog',true);
    FOREACH v IN ARRAY ARRAY['jobs.publication_candidates'::regclass,
                             'jobs.published_job_dates'::regclass] LOOP
        definition := pg_get_viewdef(v);
        IF regexp_count(definition, 'jobs\.open_jobs\M') = 1 THEN CONTINUE; END IF;
        IF regexp_count(definition, 'jobs\.jobs\M') <> 1 THEN
            RAISE EXCEPTION 'Expected one jobs scan in %', v;
        END IF;
        EXECUTE format('CREATE OR REPLACE VIEW %s %s AS %s', v,
            CASE WHEN v='jobs.published_job_dates'::regclass
                 THEN 'WITH (security_barrier=true)' ELSE '' END,
            replace(definition,'jobs.jobs','jobs.open_jobs'));
    END LOOP;
    PERFORM set_config('search_path',previous_path,true);
END $$;

-- Only the exporter requests column two. The existing revision stays first. No new API relation, job fields
-- or access to unpublished IDs. Ordinary revision reads prune the subquery.
CREATE OR REPLACE VIEW jobs.published_hold_revision WITH (security_barrier=true) AS
SELECT revision, (SELECT coalesce(jsonb_object_agg(j.id,j.apply_by),'{}'::jsonb)
    FROM jobs.jobs j JOIN jobs.published_jobs p ON p.id=j.id
    WHERE j.apply_by IS NOT NULL AND NOT p.resolved_tech) AS closing_days
FROM jobs.publication_hold_state;

-- A corrected date invalidates the previous export even without a qualifying
-- full crawl. Midnight itself requires no writes, holds or locks.
CREATE OR REPLACE FUNCTION jobs.invalidate_closing_copy() RETURNS trigger
LANGUAGE plpgsql SET search_path=pg_catalog AS $$
BEGIN
    UPDATE jobs.publication_hold_state SET revision=revision+1, changed_at=now();
    RETURN NULL;
END $$;
REVOKE ALL ON FUNCTION jobs.invalidate_closing_copy() FROM PUBLIC;
CREATE OR REPLACE TRIGGER closing_copy AFTER UPDATE OF apply_by ON jobs.jobs
FOR EACH ROW WHEN (OLD.apply_by IS DISTINCT FROM NEW.apply_by)
EXECUTE FUNCTION jobs.invalidate_closing_copy();
