-- Keep existing projections and their grants stable. The companion view is
-- filtered through the same visibility barrier as cards and matching.
SET LOCAL lock_timeout = '2s';
ALTER TABLE jobs.jobs ADD COLUMN IF NOT EXISTS date_fact jsonb;
ALTER TABLE jobs.job_sources ADD COLUMN IF NOT EXISTS date_fact jsonb;

-- Count verified creation-only canonical identities, never source links,
-- page rows, matching subsets or the current recovery window.
CREATE OR REPLACE FUNCTION jobs.creation_day_threshold() RETURNS integer
LANGUAGE sql IMMUTABLE PARALLEL SAFE AS 'SELECT 5';
CREATE INDEX IF NOT EXISTS jobs_creation_day ON jobs.jobs
    (company_id, ((posted_at AT TIME ZONE 'Asia/Kolkata')::date))
    WHERE date_fact->>'creation'='true' AND posted_at IS NOT NULL;

-- Only confirmed creation clusters earn expiry credit. No expired identity,
-- URL or body survives here. A correction/undo updates the live row instead
-- of deleting it and must not contribute to this count.
CREATE TABLE IF NOT EXISTS jobs.expired_creation_counts (
    company_id bigint NOT NULL REFERENCES jobs.companies(id) ON DELETE CASCADE,
    creation_day date NOT NULL,
    expired integer NOT NULL CHECK (expired > 0),
    PRIMARY KEY (company_id,creation_day)
);

CREATE OR REPLACE VIEW jobs.creation_day_counts AS
SELECT company_id,creation_day,sum(votes)::bigint AS votes FROM (
    SELECT company_id,(posted_at AT TIME ZONE 'Asia/Kolkata')::date AS creation_day,
           count(*) AS votes
    FROM jobs.jobs
    WHERE date_fact->>'creation'='true' AND posted_at IS NOT NULL
    GROUP BY 1,2
    UNION ALL
    SELECT company_id,creation_day,expired FROM jobs.expired_creation_counts
) counts GROUP BY 1,2;

CREATE OR REPLACE VIEW jobs.creation_clusters AS
SELECT company_id,creation_day FROM jobs.creation_day_counts
WHERE votes >= jobs.creation_day_threshold();

-- Source deletion alone is not canonical expiry. The BEFORE trigger sees the
-- departing job in the group. Each removal transfers one vote atomically,
-- including when one statement removes several members of the same group.
CREATE OR REPLACE FUNCTION jobs.retain_creation_count() RETURNS trigger
LANGUAGE plpgsql SET search_path=pg_catalog AS $$
DECLARE
    day_ist date := (OLD.posted_at AT TIME ZONE 'Asia/Kolkata')::date;
BEGIN
    IF EXISTS (SELECT FROM jobs.creation_clusters
               WHERE company_id=OLD.company_id AND creation_day=day_ist) THEN
        INSERT INTO jobs.expired_creation_counts AS counts(company_id,creation_day,expired)
        VALUES (OLD.company_id,day_ist,1)
        ON CONFLICT (company_id,creation_day) DO UPDATE SET expired=counts.expired+1
        WHERE counts.expired < jobs.creation_day_threshold();
    END IF;
    RETURN OLD;
END $$;
REVOKE ALL ON FUNCTION jobs.retain_creation_count() FROM PUBLIC;
CREATE OR REPLACE TRIGGER retain_creation_count BEFORE DELETE ON jobs.jobs
FOR EACH ROW WHEN (OLD.date_fact->>'creation'='true' AND OLD.posted_at IS NOT NULL)
EXECUTE FUNCTION jobs.retain_creation_count();

REVOKE ALL ON jobs.creation_clusters FROM PUBLIC;

CREATE OR REPLACE VIEW jobs.published_job_dates WITH (security_barrier=true) AS
WITH facts AS (
    SELECT j.id,j.posted_at,j.first_seen_at,j.date_fact,
           c.company_id IS NOT NULL AS clustered,
           coalesce((j.posted_at AT TIME ZONE 'Asia/Kolkata')::date >
                    (j.first_seen_at AT TIME ZONE 'Asia/Kolkata')::date,false) AS late
    FROM jobs.published_jobs p JOIN jobs.jobs j ON j.id=p.id
    LEFT JOIN jobs.creation_clusters c ON j.date_fact->>'creation'='true'
      AND c.company_id=j.company_id
      AND c.creation_day=(j.posted_at AT TIME ZONE 'Asia/Kolkata')::date
), eligible AS (
    SELECT *,posted_at IS NOT NULL AND NOT clustered AND NOT late
             AND coalesce(date_fact->>'kind','posted')='posted'
             AND NOT coalesce((date_fact->>'approximate')::boolean,false) AS usable
    FROM facts
)
SELECT j.id,
       CASE WHEN clustered THEN 'online_since'
            WHEN j.posted_at IS NOT NULL THEN 'posted'
            ELSE coalesce(j.date_fact->>'kind','first_seen') END AS date_kind,
       coalesce(j.date_fact->>'source',CASE WHEN j.posted_at IS NOT NULL
                THEN 'legacy.posted_at' ELSE 'first_seen_at' END) AS date_source,
       CASE WHEN j.date_fact->>'precision' NOT IN ('month','year') OR j.date_fact IS NULL
            THEN coalesce((j.posted_at AT TIME ZONE 'UTC')::date,(j.date_fact->>'date')::date,
                (j.first_seen_at AT TIME ZONE 'Asia/Kolkata')::date) END AS date_value,
       coalesce(j.date_fact->>'precision',CASE WHEN j.posted_at IS NOT NULL
                THEN 'unknown' ELSE 'instant' END) AS date_precision,
       coalesce((j.date_fact->>'approximate')::boolean,false) AS approximate,
       j.first_seen_at,
       CASE WHEN usable AND j.date_fact->>'precision'='instant' THEN j.posted_at END AS publication_instant,
       (j.date_fact->>'observed_at')::timestamptz AS observed_at,
       late AS after_first_seen,clustered AS creation_cluster,
       j.posted_at AS raw_posted_at,
       CASE WHEN usable THEN j.posted_at END AS effective_posted_at,
       usable AS posted_within_eligible,usable AS freshness_eligible,
       usable AS newness_eligible,
       CASE WHEN j.date_fact->>'precision' IN ('month','year')
            THEN j.date_fact->>'date' END AS date_period
FROM eligible j;
REVOKE ALL ON jobs.published_job_dates FROM PUBLIC;
-- The deployed API has a closed relation allowlist. Coordinate the column
-- grant with the later API change (SPEC section 4), not crawler installation.
REVOKE ALL ON FUNCTION jobs.creation_day_threshold() FROM PUBLIC;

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
