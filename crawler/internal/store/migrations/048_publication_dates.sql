-- Keep existing projections and their grants stable. The companion view is
-- filtered through the same visibility barrier as cards and matching.
SET LOCAL lock_timeout = '2s';
ALTER TABLE jobs.jobs ADD COLUMN IF NOT EXISTS date_fact jsonb;
ALTER TABLE jobs.job_sources ADD COLUMN IF NOT EXISTS date_fact jsonb;

-- b040d92 wrote Greenhouse edits, Lever millisecond creation instants
-- and a mixture of publication and edit aliases in career JSON. Workday
-- postedOn could be literal or computed from a lost list clock (even 30+).
-- Neither midnight nor matching source and job values prove which. Capture
-- only affected historical evidence, never rewrite jobs, links or stamps.
-- The migration transaction holds the DDL locks on both source tables.
-- Keep previous stamps addressable across 047 rewrites, corrections and
-- undo. All consumers already join on the full evidence key.
CREATE TABLE IF NOT EXISTS jobs.legacy_source_dates (
    source_id bigint REFERENCES jobs.job_sources(id) ON DELETE CASCADE,
    board_id bigint NOT NULL, source_key text NOT NULL,
    stamp timestamptz NOT NULL, fact jsonb NOT NULL,
    PRIMARY KEY (source_id,stamp)
);
CREATE TABLE IF NOT EXISTS jobs.legacy_job_dates (
    job_id bigint REFERENCES jobs.jobs(id) ON DELETE CASCADE,
    company_id bigint NOT NULL, stamp timestamptz NOT NULL, fact jsonb NOT NULL,
    PRIMARY KEY (job_id,company_id,stamp)
);

-- Require positive identity and an exact stamp. A writer could refresh its
-- source timestamp without touching the canonical timestamp. Never infer
-- creation from the platform, a calendar day, or a null source date alone.
-- Share the two set queries between installation and keyed captures. Keep
-- these SQL functions inlinable so an outer job predicate reaches both
-- jobs_pkey and job_sources_job before the aggregation.
CREATE OR REPLACE FUNCTION jobs.legacy_source_candidates()
RETURNS TABLE(owner_id bigint,source_id bigint,board_id bigint,source_key text,stamp timestamptz,fact jsonb)
LANGUAGE sql STABLE AS $$
WITH candidates AS (
    SELECT s.job_id,s.id,s.board_id,s.source_job_id,s.source_posted_at AS stamp,b.platform,
           coalesce(s.source_posted_at=j.posted_at AND b.company_id=j.company_id
              AND btrim(s.source_job_id)<>'' AND btrim(s.source_title)<>''
              AND s.source_title=j.title AND s.apply_url=j.apply_url
              AND s.apply_url<>'' AND s.content_hash=j.content_hash,false) AS matched,
           j.first_seen_at
    FROM jobs.job_sources s JOIN jobs.jobs j ON j.id=s.job_id
    JOIN jobs.boards b ON b.id=s.board_id
    WHERE s.date_fact IS NULL AND s.source_posted_at IS NOT NULL
      AND (b.platform IN ('greenhouse','lever','workday') OR (b.platform='careerpage' AND b.site='json'))
)
SELECT job_id,id,board_id,source_job_id,stamp,
       CASE WHEN platform='lever' THEN jsonb_build_object(
                 'kind','posted','creation',true,'source','lever.createdAt',
                 'date',to_char(stamp AT TIME ZONE 'Asia/Kolkata','YYYY-MM-DD'),
                 'precision','instant','approximate',false)
            ELSE jsonb_build_object('kind','first_seen','precision','instant','source',
                 CASE WHEN platform='careerpage' THEN 'legacy.careerpage.json'
                      WHEN platform='workday' THEN 'legacy.workday.postedOn'
                      WHEN matched THEN 'legacy.greenhouse.updated_at'
                      ELSE 'legacy.greenhouse.review' END)
       END
FROM candidates
WHERE platform<>'lever' OR (matched AND stamp=date_trunc('milliseconds',stamp)
      AND stamp >= '1971-01-01'::timestamptz AND stamp<=first_seen_at)
$$;
REVOKE ALL ON FUNCTION jobs.legacy_source_candidates() FROM PUBLIC;

-- Decide once per canonical ID. Include Workday even if its current source
-- stamp moved or is missing. Only independent matching publication evidence
-- protects the job. Disagreement never turns into a Lever cluster vote.
CREATE OR REPLACE FUNCTION jobs.legacy_job_candidates(at_cutover boolean)
RETURNS SETOF jobs.legacy_job_dates LANGUAGE sql STABLE AS $$
WITH history AS (
    SELECT j.id,j.company_id,j.posted_at,
           -- Recheck today's identity even when a saved source stamp matches.
           -- A live source fact takes precedence over that source's history.
           bool_and(coalesce(b.platform='lever' AND b.company_id=j.company_id
              AND s.source_posted_at=j.posted_at AND j.posted_at<=j.first_seen_at
              AND j.posted_at=date_trunc('milliseconds',j.posted_at)
              AND j.posted_at>='1971-01-01'::timestamptz
              AND btrim(s.source_job_id)<>'' AND btrim(s.source_title)<>''
              AND s.source_title=j.title AND s.apply_url=j.apply_url
              AND s.apply_url<>'' AND s.content_hash=j.content_hash
              AND coalesce(s.date_fact,l.fact) @> '{"kind":"posted","source":"lever.createdAt","creation":true,"precision":"instant"}'
              AND NOT coalesce(s.date_fact,l.fact) @> '{"approximate":true}',false)) AS only_lever,
           bool_and(coalesce(l.fact->>'source'='legacy.greenhouse.updated_at',false)) AS only_edit,
           -- A bare post-cutover confirmation link supplies no date evidence.
           -- Workday remains suspect even with no saved source fields.
           bool_or((b.platform='greenhouse' OR (b.platform='careerpage' AND b.site='json'))
              AND (at_cutover OR s.source_posted_at IS NOT NULL OR btrim(s.source_title)<>''
                   OR s.apply_url<>'')) AS risky,
           bool_or(b.platform='lever') AS has_lever,
           bool_or(b.platform='workday') AS has_workday,
           bool_or(b.platform='careerpage' AND b.site='json') AS mixed_json,
           bool_or(b.platform NOT IN ('greenhouse','lever','workday') AND
              NOT (b.platform='careerpage' AND b.site='json') AND b.company_id=j.company_id
              AND s.source_posted_at=j.posted_at AND s.source_title=j.title
              AND btrim(s.source_job_id)<>'' AND btrim(s.source_title)<>''
              AND (s.date_fact IS NULL OR (s.date_fact->>'kind'='posted'
                  AND s.date_fact->>'precision' IN ('instant','day')
                  AND NOT s.date_fact @> '{"creation":true}'
                  AND NOT s.date_fact @> '{"approximate":true}'))) AS corroborated
    FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id
    JOIN jobs.boards b ON b.id=s.board_id
    LEFT JOIN jobs.legacy_source_dates l ON l.source_id=s.id AND l.stamp=j.posted_at
      AND l.board_id=s.board_id AND l.source_key=s.source_job_id AND l.stamp=s.source_posted_at
    WHERE j.date_fact IS NULL AND j.posted_at IS NOT NULL
    GROUP BY j.id
)
SELECT id,company_id,posted_at,
       CASE WHEN corroborated THEN jsonb_build_object(
               'kind','posted','source','legacy.posted_at','precision','unknown')
            WHEN only_lever THEN jsonb_build_object(
               'kind','posted','creation',true,'source','lever.createdAt',
               'date',to_char(posted_at AT TIME ZONE 'Asia/Kolkata','YYYY-MM-DD'),
               'precision','instant','approximate',false)
            ELSE jsonb_build_object('kind','first_seen','precision','instant','source',
               CASE WHEN only_edit THEN 'legacy.greenhouse.updated_at'
                    WHEN has_workday THEN 'legacy.workday.postedOn'
                    WHEN mixed_json THEN 'legacy.careerpage.json'
                    ELSE 'legacy.greenhouse.review' END)
       END
FROM history
WHERE only_lever OR risky OR has_workday OR (has_lever AND corroborated)
$$;
REVOKE ALL ON FUNCTION jobs.legacy_job_candidates(boolean) FROM PUBLIC;

-- The file may have committed without its version marker. In that case
-- the triggers have already handled intervening writes. Do not reinterpret
-- them as pre-cutover data when the migrator retries the file.
DO $$
BEGIN
    IF to_regprocedure('jobs.capture_legacy_dates()') IS NULL THEN
        INSERT INTO jobs.legacy_source_dates
        SELECT source_id,board_id,source_key,stamp,fact FROM jobs.legacy_source_candidates()
        ON CONFLICT DO NOTHING;
        INSERT INTO jobs.legacy_job_dates SELECT * FROM jobs.legacy_job_candidates(true)
        ON CONFLICT DO NOTHING;
    END IF;
END $$;

-- A 047 UPDATE inherits the old JSON even if it moves the stamp by one
-- microsecond. Comparing JSON cannot distinguish a writer that explicitly
-- supplied identical evidence (two instants can encode the same day).
-- PostgreSQL runs BEFORE triggers alphabetically. Only UPDATE OF date_fact
-- wraps the supplied value. The second trigger unwraps it or clears an
-- inherited fact. The wrapper never reaches a stored row or an AFTER trigger.
CREATE OR REPLACE FUNCTION jobs.bind_date_fact() RETURNS trigger
LANGUAGE plpgsql SET search_path=pg_catalog AS $$
BEGIN
    IF TG_ARGV[0]='mark' THEN
        NEW.date_fact := jsonb_build_array(NEW.date_fact);
    ELSIF NEW.date_fact=OLD.date_fact THEN
        NEW.date_fact := NULL;
    ELSE
        NEW.date_fact := NEW.date_fact->0;
    END IF;
    RETURN NEW;
END $$;
REVOKE ALL ON FUNCTION jobs.bind_date_fact() FROM PUBLIC;

CREATE OR REPLACE TRIGGER date_fact_a_mark BEFORE UPDATE OF date_fact ON jobs.jobs
FOR EACH ROW WHEN (OLD.date_fact IS NOT NULL AND NEW.date_fact IS NOT NULL AND
    (NEW.posted_at,NEW.company_id) IS DISTINCT FROM (OLD.posted_at,OLD.company_id))
EXECUTE FUNCTION jobs.bind_date_fact('mark');
CREATE OR REPLACE TRIGGER date_fact_b_bind BEFORE UPDATE OF posted_at,company_id ON jobs.jobs
FOR EACH ROW WHEN (OLD.date_fact IS NOT NULL AND NEW.date_fact IS NOT NULL AND
    (NEW.posted_at,NEW.company_id) IS DISTINCT FROM (OLD.posted_at,OLD.company_id))
EXECUTE FUNCTION jobs.bind_date_fact('bind');

CREATE OR REPLACE TRIGGER date_fact_a_mark BEFORE UPDATE OF date_fact ON jobs.job_sources
FOR EACH ROW WHEN (OLD.date_fact IS NOT NULL AND NEW.date_fact IS NOT NULL AND
    (NEW.source_posted_at,NEW.board_id,NEW.source_job_id) IS DISTINCT FROM
    (OLD.source_posted_at,OLD.board_id,OLD.source_job_id))
EXECUTE FUNCTION jobs.bind_date_fact('mark');
CREATE OR REPLACE TRIGGER date_fact_b_bind BEFORE UPDATE OF source_posted_at,board_id,source_job_id ON jobs.job_sources
FOR EACH ROW WHEN (OLD.date_fact IS NOT NULL AND NEW.date_fact IS NOT NULL AND
    (NEW.source_posted_at,NEW.board_id,NEW.source_job_id) IS DISTINCT FROM
    (OLD.source_posted_at,OLD.board_id,OLD.source_job_id))
EXECUTE FUNCTION jobs.bind_date_fact('bind');

-- Refresh only the affected job and its siblings. The public and preview
-- queries keep the same indexed historical keys, with no source recount.
CREATE OR REPLACE FUNCTION jobs.refresh_legacy_dates(target bigint) RETURNS void
LANGUAGE plpgsql SET search_path=pg_catalog AS $$
DECLARE
    candidate jobs.legacy_job_dates%ROWTYPE;
BEGIN
    -- Re-key a source only from its new board and key. Do not copy the
    -- previous identity's proof, or index an unbounded external key twice.
    INSERT INTO jobs.legacy_source_dates AS saved
    SELECT source_id,board_id,source_key,stamp,fact FROM jobs.legacy_source_candidates()
    WHERE owner_id=target
    ON CONFLICT (source_id,stamp) DO UPDATE
        SET board_id=excluded.board_id,source_key=excluded.source_key,fact=excluded.fact
    WHERE (saved.board_id,saved.source_key) IS DISTINCT FROM (excluded.board_id,excluded.source_key);

    -- An empty result means there is no longer a provable creation.
    -- Retire just that inference at the current raw key. Other stamps,
    -- real publication proof and exclusions remain available for undo.
    SELECT * INTO candidate FROM jobs.legacy_job_candidates(false) WHERE job_id=target;
    IF NOT FOUND THEN
        DELETE FROM jobs.legacy_job_dates l USING jobs.jobs j
        WHERE j.id=target AND j.date_fact IS NULL AND l.job_id=j.id
          AND l.company_id=j.company_id AND l.stamp=j.posted_at
          AND l.fact->>'creation'='true';
    ELSE
        INSERT INTO jobs.legacy_job_dates AS saved VALUES (candidate.job_id,candidate.company_id,candidate.stamp,candidate.fact)
        ON CONFLICT (job_id,company_id,stamp) DO UPDATE SET fact=excluded.fact
        WHERE (excluded.fact->>'source'='legacy.posted_at'
               AND saved.fact->>'source'<>'legacy.posted_at')
           OR (saved.fact->>'creation'='true' AND excluded.fact->>'kind'='first_seen');
    END IF;
END $$;
REVOKE ALL ON FUNCTION jobs.refresh_legacy_dates(bigint) FROM PUBLIC;

-- A job is inserted before its sources. Capture on attachment and on either
-- side of a later rewrite, in either order. Keep a proved posting when a link
-- moves or expires. Only independent corroboration may upgrade an exclusion.
CREATE OR REPLACE FUNCTION jobs.capture_legacy_dates() RETURNS trigger
LANGUAGE plpgsql SET search_path=pg_catalog AS $$
DECLARE
    target bigint;
BEGIN
    IF TG_TABLE_NAME='jobs' THEN
        target := NEW.id;
    ELSE
        -- A surviving Lever sibling can regain concordance. Leave the
        -- final link's decision intact until retain_creation_count sees
        -- the departing job. Source removal itself earns no expiry credit.
        IF TG_OP='DELETE' OR (TG_OP='UPDATE' AND OLD.job_id<>NEW.job_id) THEN
            IF EXISTS (SELECT FROM jobs.job_sources s JOIN jobs.boards b ON b.id=s.board_id
                       JOIN jobs.jobs j ON j.id=s.job_id
                       WHERE s.job_id=OLD.job_id AND b.platform='lever'
                         AND j.date_fact IS NULL AND j.posted_at IS NOT NULL) THEN
                PERFORM jobs.refresh_legacy_dates(OLD.job_id);
            END IF;
            IF TG_OP='DELETE' THEN RETURN NULL; END IF;
        END IF;
        target := NEW.job_id;
        -- Even an undated or live link can invalidate a legacy vote.
        -- A corrected live link can also restore it.
        -- A 047 split can reattach a live exclusion or lower bound to a
        -- raw job without changing the source key or clock. Assess the
        -- destination even when the source cannot corroborate a posting.
        IF NEW.date_fact IS NOT NULL
          AND NOT (TG_OP='UPDATE' AND OLD.job_id<>NEW.job_id
                   AND NEW.date_fact->>'kind' IN ('first_seen','online_since'))
          AND NOT EXISTS (
            SELECT FROM jobs.jobs j JOIN jobs.boards b ON b.id=NEW.board_id
            WHERE j.id=target AND j.date_fact IS NULL AND j.posted_at IS NOT NULL
              AND (b.platform='lever' OR (j.posted_at=NEW.source_posted_at
                  AND b.platform NOT IN ('greenhouse','workday')
                  AND NOT (b.platform='careerpage' AND b.site='json'))
                  OR EXISTS (SELECT FROM jobs.legacy_job_dates l WHERE l.job_id=j.id
                     AND l.company_id=j.company_id AND l.stamp=j.posted_at AND l.fact->>'creation'='true'))
        ) THEN RETURN NULL; END IF;
        IF NEW.source_posted_at IS NULL THEN
            -- An undated attachment has nothing to snapshot unless a raw
            -- canonical date needs assessment. A later job write fires its
            -- own trigger, including when the source date is still NULL.
            IF NOT EXISTS (SELECT FROM jobs.jobs WHERE id=target
                           AND posted_at IS NOT NULL AND date_fact IS NULL)
            THEN RETURN NULL; END IF;
            IF coalesce(btrim(NEW.source_title),'')='' AND NEW.apply_url=''
               AND NOT EXISTS (SELECT FROM jobs.boards WHERE id=NEW.board_id AND platform IN ('workday','lever'))
               AND NOT EXISTS (SELECT FROM jobs.legacy_job_dates l
                               WHERE l.job_id=target AND l.fact->>'creation'='true')
            THEN RETURN NULL; END IF;
        END IF;
    END IF;

    PERFORM jobs.refresh_legacy_dates(target);
    RETURN NULL;
END $$;
REVOKE ALL ON FUNCTION jobs.capture_legacy_dates() FROM PUBLIC;

-- A split can attach the link first and restore discovery in a separate
-- UPDATE. Reassess a clock-only change when it crosses the inclusive
-- instant cutoff, even within one India day. Live facts remain authoritative.
CREATE OR REPLACE TRIGGER capture_legacy_job
AFTER UPDATE OF posted_at,company_id,title,apply_url,content_hash,first_seen_at ON jobs.jobs
FOR EACH ROW WHEN (NEW.date_fact IS NULL AND NEW.posted_at IS NOT NULL AND
    ((NEW.posted_at<=NEW.first_seen_at) IS DISTINCT FROM (OLD.posted_at<=OLD.first_seen_at)
     OR (NEW.posted_at,NEW.company_id,NEW.title,NEW.apply_url,NEW.content_hash,NEW.date_fact) IS DISTINCT FROM
        (OLD.posted_at,OLD.company_id,OLD.title,OLD.apply_url,OLD.content_hash,OLD.date_fact)))
EXECUTE FUNCTION jobs.capture_legacy_dates();
CREATE OR REPLACE TRIGGER capture_legacy_source
AFTER INSERT OR UPDATE OF source_posted_at,board_id,source_job_id,job_id,source_title,apply_url,content_hash
ON jobs.job_sources FOR EACH ROW WHEN (NEW.date_fact IS NULL)
EXECUTE FUNCTION jobs.capture_legacy_dates();
CREATE OR REPLACE TRIGGER capture_departing_source
AFTER DELETE ON jobs.job_sources FOR EACH ROW
EXECUTE FUNCTION jobs.capture_legacy_dates();
CREATE OR REPLACE TRIGGER capture_publication_proof
AFTER INSERT OR UPDATE OF date_fact,source_posted_at,board_id,source_job_id,job_id,source_title,apply_url,content_hash
ON jobs.job_sources FOR EACH ROW WHEN (NEW.date_fact IS NOT NULL)
EXECUTE FUNCTION jobs.capture_legacy_dates();

-- Live facts override the snapshot. Undo can restore the exact NULLs and
-- regain the pre-fetch interpretation without re-inferring any provenance.
CREATE OR REPLACE VIEW jobs.job_date_basis AS
SELECT j.id,j.company_id,j.posted_at,j.first_seen_at,coalesce(j.date_fact,l.fact) AS date_fact
FROM jobs.jobs j LEFT JOIN jobs.legacy_job_dates l ON l.job_id=j.id
 AND l.company_id=j.company_id AND l.stamp=j.posted_at;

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

-- Point reads should not scan a history of excluded dates to find votes.
CREATE INDEX IF NOT EXISTS legacy_creation_jobs ON jobs.legacy_job_dates (job_id,company_id,stamp)
    WHERE fact->>'creation'='true';

CREATE OR REPLACE VIEW jobs.creation_day_counts AS
SELECT company_id,creation_day,sum(votes)::bigint AS votes FROM (
    SELECT company_id,(posted_at AT TIME ZONE 'Asia/Kolkata')::date AS creation_day,
           count(*) AS votes
    FROM jobs.jobs
    WHERE date_fact->>'creation'='true' AND posted_at IS NOT NULL
      -- Discovery may have been restored after a split. Only a literal
      -- day can be encoded later than the original discovery instant.
      AND (posted_at<=first_seen_at OR (date_fact->>'precision'='day'
           AND (posted_at AT TIME ZONE 'Asia/Kolkata')::date <= (first_seen_at AT TIME ZONE 'Asia/Kolkata')::date))
    GROUP BY 1,2
    UNION ALL
    SELECT l.company_id,(l.stamp AT TIME ZONE 'Asia/Kolkata')::date,count(*)
    FROM jobs.legacy_job_dates l JOIN jobs.jobs j ON j.id=l.job_id
    WHERE l.fact->>'creation'='true' AND j.date_fact IS NULL
      AND l.stamp=j.posted_at AND l.company_id=j.company_id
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
    -- Even an already qualifying group must not inherit a non-voter.
    IF OLD.posted_at>OLD.first_seen_at AND
       (OLD.date_fact->>'precision' IS DISTINCT FROM 'day'
        OR day_ist>(OLD.first_seen_at AT TIME ZONE 'Asia/Kolkata')::date)
    THEN RETURN OLD; END IF;
    IF OLD.date_fact IS NULL AND NOT EXISTS (
        SELECT FROM jobs.legacy_job_dates l WHERE l.job_id=OLD.id
          AND l.company_id=OLD.company_id AND l.stamp=OLD.posted_at AND l.fact->>'creation'='true'
    ) THEN RETURN OLD; END IF;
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
FOR EACH ROW WHEN ((OLD.date_fact IS NULL OR OLD.date_fact->>'creation'='true') AND OLD.posted_at IS NOT NULL)
EXECUTE FUNCTION jobs.retain_creation_count();

REVOKE ALL ON jobs.creation_clusters FROM PUBLIC;

CREATE OR REPLACE VIEW jobs.published_job_dates WITH (security_barrier=true) AS
-- Visibility from 032 published_jobs_facts and 040 published_jobs.
-- Keep these gates in sync with Browse. Even complete matching IDs exclude
-- ordinary jobs past apply_by. The date basis and all policy checks below
-- stay inside this barrier, independent of matching installation or state.
WITH visible AS (
    -- Carry the basis from this row instead of joining jobs back by ID.
    -- Keep the exact identity and live precedence of job_date_basis above.
    SELECT j.id,j.company_id,j.posted_at,j.first_seen_at,coalesce(j.date_fact,l.fact) AS date_fact
    FROM jobs.jobs j JOIN jobs.companies c ON c.id=j.company_id
    LEFT JOIN jobs.legacy_job_dates l ON l.job_id=j.id
      AND l.company_id=j.company_id AND l.stamp=j.posted_at
    WHERE j.domains && ARRAY['software_it','hardware_electronics']::text[]
      AND ('IN'=ANY(j.country_codes) OR j.remote_scope IN ('india','apac','worldwide')
           OR j.location_unknown)
      AND NOT EXISTS (SELECT FROM jobs.job_moderation m WHERE m.job_id=j.id AND m.hidden)
      -- 032 rejects exactly jobs with one or more sources and all of them
      -- quarantined. Only IDs with a quarantined source need a second probe.
      AND (NOT EXISTS (
          SELECT FROM jobs.job_sources s JOIN jobs.board_quarantine q ON q.board_id=s.board_id
          WHERE s.job_id=j.id AND q.active
      ) OR EXISTS (
          SELECT FROM jobs.job_sources s LEFT JOIN jobs.board_quarantine q
            ON q.board_id=s.board_id AND q.active
          WHERE s.job_id=j.id AND q.board_id IS NULL
      ))
      AND NOT EXISTS (SELECT FROM jobs.publication_holds h WHERE h.job_id=j.id AND h.active)
      AND (NOT j.tech_unsure OR j.id IN (
          SELECT id FROM jobs.hidden_tech_picks WHERE (SELECT enabled FROM jobs.hidden_tech)
      ))
      -- 040 needs the newest qualifying stamp. Here its existence suffices.
      -- Keep the two statement-constant midnights out of the source loop.
      -- Any source may confirm, independently of the quarantine test above.
      AND (NOT EXISTS (SELECT FROM jobs.last_checked_backfill) OR EXISTS (
          SELECT FROM jobs.job_sources s JOIN jobs.boards b ON b.id=s.board_id
          WHERE s.job_id=j.id AND s.last_seen_at >= CASE WHEN b.platform='workday'
              THEN (SELECT (((statement_timestamp() AT TIME ZONE 'Asia/Kolkata')::date-14)::timestamp
                             AT TIME ZONE 'Asia/Kolkata'))
              ELSE (SELECT (((statement_timestamp() AT TIME ZONE 'Asia/Kolkata')::date-7)::timestamp
                             AT TIME ZONE 'Asia/Kolkata'))
          END
      ))
), facts AS (
    SELECT j.id,j.posted_at,j.first_seen_at,j.date_fact,days.posted_day,days.seen_day,
           c.company_id IS NOT NULL AS clustered,
           coalesce(days.posted_day > days.seen_day,false) AS late
    FROM visible j
    -- Keep the two conversions as columns for the cluster, display and
    -- eligibility expressions. Fence only this one-row calculation so ID
    -- restrictions can still reach the jobs and source indexes.
    CROSS JOIN LATERAL (
        SELECT (j.posted_at AT TIME ZONE 'Asia/Kolkata')::date AS posted_day,
               (j.first_seen_at AT TIME ZONE 'Asia/Kolkata')::date AS seen_day
        OFFSET 0
    ) days
    LEFT JOIN jobs.creation_clusters c ON j.date_fact->>'creation'='true'
      AND (j.posted_at<=j.first_seen_at OR (j.date_fact->>'precision'='day' AND days.posted_day<=days.seen_day))
      AND c.company_id=j.company_id
      AND c.creation_day=days.posted_day
), eligible AS (
    SELECT *,posted_at IS NOT NULL AND NOT clustered AND NOT late
             -- Only a literal day may be encoded later than discovery.
             -- Missing and unknown precision cannot prove a day encoding.
             AND (posted_at<=first_seen_at OR coalesce(date_fact->>'precision'='day',false))
             AND coalesce(date_fact->>'kind','posted')='posted'
             AND NOT coalesce((date_fact->>'approximate')::boolean,false) AS usable
    FROM facts
)
SELECT j.id,
       CASE WHEN j.date_fact->>'kind'='first_seen' THEN 'first_seen'
            WHEN clustered OR j.date_fact->>'kind'='online_since' THEN 'online_since'
            WHEN j.posted_at IS NOT NULL THEN 'posted'
            ELSE coalesce(j.date_fact->>'kind','first_seen') END AS date_kind,
       CASE WHEN j.date_fact->>'kind'='first_seen' THEN 'first_seen_at'
            ELSE coalesce(j.date_fact->>'source',CASE WHEN j.posted_at IS NOT NULL
                THEN 'legacy.posted_at' ELSE 'first_seen_at' END) END AS date_source,
       CASE WHEN j.date_fact->>'kind'='first_seen' THEN j.seen_day
            WHEN j.date_fact->>'precision' IN ('month','year') THEN NULL
            WHEN j.date_fact->>'precision'='day' THEN (j.date_fact->>'date')::date
            ELSE coalesce(j.posted_day,(j.date_fact->>'date')::date,j.seen_day) END AS date_value,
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
              AND q.posted_on IS NOT DISTINCT FROM
                  CASE WHEN r.new_stamp IS NOT DISTINCT FROM r.old_job
                       THEN r.old_search ELSE (r.new_stamp AT TIME ZONE 'UTC')::date END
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
