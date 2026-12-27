-- Keep existing projections and their grants stable. The companion view is
-- filtered through the same visibility barrier as cards and matching.
SET LOCAL lock_timeout = '2s';
ALTER TABLE jobs.jobs ADD COLUMN IF NOT EXISTS date_fact jsonb;
ALTER TABLE jobs.job_sources ADD COLUMN IF NOT EXISTS date_fact jsonb;

CREATE OR REPLACE VIEW jobs.published_job_dates WITH (security_barrier=true) AS
SELECT j.id,
       CASE WHEN j.posted_at IS NOT NULL THEN 'posted'
            ELSE coalesce(j.date_fact->>'kind','first_seen') END AS date_kind,
       coalesce(j.date_fact->>'source',CASE WHEN j.posted_at IS NOT NULL
                THEN 'legacy.posted_at' ELSE 'first_seen_at' END) AS date_source,
       coalesce((j.posted_at AT TIME ZONE 'UTC')::date,(j.date_fact->>'date')::date,
                (j.first_seen_at AT TIME ZONE 'Asia/Kolkata')::date) AS date_value,
       coalesce(j.date_fact->>'precision',CASE WHEN j.posted_at IS NOT NULL
                THEN 'unknown' ELSE 'instant' END) AS date_precision,
       coalesce((j.date_fact->>'approximate')::boolean,false) AS approximate,
       j.first_seen_at,
       CASE WHEN j.date_fact->>'precision'='instant' THEN j.posted_at END AS publication_instant,
       (j.date_fact->>'observed_at')::timestamptz AS observed_at,
       coalesce((j.posted_at AT TIME ZONE 'Asia/Kolkata')::date >
                (j.first_seen_at AT TIME ZONE 'Asia/Kolkata')::date,false) AS after_first_seen
FROM jobs.published_jobs p JOIN jobs.jobs j ON j.id=p.id;
REVOKE ALL ON jobs.published_job_dates FROM PUBLIC;
DO $$ BEGIN
    IF to_regrole('naukri247_api') IS NOT NULL THEN
        GRANT SELECT (id,date_kind,date_source,date_value,date_precision,approximate,
                      first_seen_at,publication_instant,observed_at,after_first_seen)
        ON jobs.published_job_dates TO naukri247_api;
    END IF;
END $$;

-- Small before-images only. No job bodies or addresses. Losing even one
-- source must fail the batch comparison, so do not cascade these rows.
CREATE SEQUENCE IF NOT EXISTS jobs.publication_batch;
CREATE TABLE IF NOT EXISTS jobs.publication_undo (
    batch_id bigint NOT NULL, board_id bigint NOT NULL, source_id bigint NOT NULL,
    job_id bigint NOT NULL, source_key text NOT NULL, source_hash bytea NOT NULL,
    first_seen timestamptz NOT NULL,
    old_job timestamptz, old_source timestamptz, old_search date,
    old_job_fact jsonb, old_source_fact jsonb,
    new_stamp timestamptz, new_fact jsonb NOT NULL,
    PRIMARY KEY (batch_id,source_id)
);
REVOKE ALL ON jobs.publication_undo FROM PUBLIC;
REVOKE ALL ON SEQUENCE jobs.publication_batch FROM PUBLIC;

CREATE OR REPLACE FUNCTION jobs.undo_publication(board bigint, batch bigint)
RETURNS integer LANGUAGE plpgsql SET search_path=pg_catalog AS $$
DECLARE
    r jobs.publication_undo%ROWTYPE;
    restored integer := 0;
BEGIN
    PERFORM pg_advisory_xact_lock(247,13);
    FOR r IN SELECT * FROM jobs.publication_undo
             WHERE board_id=board AND batch_id=batch ORDER BY source_id FOR UPDATE LOOP
        PERFORM 1 FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id
            JOIN jobs.job_search q ON q.job_id=j.id
            WHERE j.id=r.job_id AND s.id=r.source_id AND s.board_id=board
              AND s.source_job_id=r.source_key AND s.content_hash=r.source_hash
              AND j.first_seen_at=r.first_seen AND j.date_fact=r.new_fact AND s.date_fact=r.new_fact
              AND j.posted_at IS NOT DISTINCT FROM r.new_stamp
              AND s.source_posted_at IS NOT DISTINCT FROM r.new_stamp
              AND q.posted_on IS NOT DISTINCT FROM (r.new_stamp AT TIME ZONE 'UTC')::date
              AND NOT EXISTS(SELECT FROM jobs.job_sources x WHERE x.job_id=j.id AND x.id<>s.id)
            FOR UPDATE OF j,s,q;
        IF NOT FOUND THEN
            RAISE EXCEPTION 'publication undo basis changed';
        END IF;
        UPDATE jobs.job_sources SET source_posted_at=r.old_source,date_fact=r.old_source_fact WHERE id=r.source_id;
        UPDATE jobs.jobs SET posted_at=r.old_job,date_fact=r.old_job_fact WHERE id=r.job_id;
        UPDATE jobs.job_search SET posted_on=r.old_search WHERE job_id=r.job_id;
        restored := restored+1;
    END LOOP;
    DELETE FROM jobs.publication_undo WHERE board_id=board AND batch_id=batch;
    RETURN restored;
END $$;
REVOKE ALL ON FUNCTION jobs.undo_publication(bigint,bigint) FROM PUBLIC;
