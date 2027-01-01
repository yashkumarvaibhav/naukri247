-- No source rewrite or preparation at install. Retry a busy installation.
SET LOCAL lock_timeout = '2s';

-- The request reads the actual last_checked_at from 049 for its 21 cards.
-- Only the latest *deadline* matters for eligibility, even when the newest
-- timestamp and the longest-lived confirmation belong to different boards.
CREATE TABLE IF NOT EXISTS jobs.browse_order (
    id bigint PRIMARY KEY, title text NOT NULL, company text NOT NULL, locations text[], domains text[],
    experience_min smallint, experience_max smallint, fresher_tier text, job_type text,
    publication_order bigint NOT NULL, verified date, discovered date NOT NULL,
    company_id bigint NOT NULL, creation_day date, until_day date, search_text text NOT NULL
);
CREATE INDEX IF NOT EXISTS browse_creation ON jobs.browse_order(company_id,creation_day)
    WHERE creation_day IS NOT NULL;
CREATE TABLE IF NOT EXISTS jobs.browse_state (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    built_day date NOT NULL, threshold integer NOT NULL, row_count bigint NOT NULL,
    schema_versions text[] NOT NULL, candidates jsonb NOT NULL
);

-- No unique key, sequence watermark, FK or shared row. Each change commits
-- with its own facts. Keep both identities until the reader's snapshot can
-- resolve the dependencies, including other transactions' moves and votes.
CREATE TABLE IF NOT EXISTS jobs.browse_dirty (
    id bigint, company_id bigint, creation_day date, board_id bigint,
    reset boolean NOT NULL DEFAULT false, advance boolean NOT NULL DEFAULT false, regroup boolean NOT NULL DEFAULT false
);
REVOKE ALL ON jobs.browse_order, jobs.browse_state, jobs.browse_dirty FROM PUBLIC;

CREATE OR REPLACE FUNCTION jobs.dirty_browse() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
BEGIN
    IF TG_OP='TRUNCATE' OR TG_TABLE_NAME IN ('hidden_tech','last_checked_backfill') THEN
        INSERT INTO jobs.browse_dirty(reset) VALUES(true);
    ELSIF TG_TABLE_NAME='jobs' THEN
        -- Only structural changes invalidate the unpublished candidate sets.
        -- Publication and account filters are always checked at request time.
        IF TG_OP='UPDATE' THEN
            IF EXISTS (
                SELECT FROM old_rows o FULL JOIN new_rows n USING(id)
                WHERE (o.company_id,o.title,o.locations,o.description_hash,octet_length(o.description)>0)
                   IS DISTINCT FROM
                      (n.company_id,n.title,n.locations,n.description_hash,octet_length(n.description)>0)
            ) THEN
                INSERT INTO jobs.browse_dirty(regroup) VALUES(true);
            END IF;
        ELSE
            INSERT INTO jobs.browse_dirty(regroup) VALUES(true);
        END IF;
        -- Include possible legacy voters even if this job has never been public.
        IF TG_OP<>'INSERT' THEN
            INSERT INTO jobs.browse_dirty(id,company_id,creation_day)
            SELECT id,company_id,(posted_at AT TIME ZONE 'Asia/Kolkata')::date FROM old_rows;
        END IF;
        IF TG_OP<>'DELETE' THEN
            INSERT INTO jobs.browse_dirty(id,company_id,creation_day)
            SELECT id,company_id,(posted_at AT TIME ZONE 'Asia/Kolkata')::date FROM new_rows;
        END IF;
    ELSIF TG_TABLE_NAME='legacy_job_dates' THEN
        IF TG_OP<>'INSERT' THEN
            INSERT INTO jobs.browse_dirty(id,company_id,creation_day)
            SELECT job_id,company_id,(stamp AT TIME ZONE 'Asia/Kolkata')::date FROM old_rows;
        END IF;
        IF TG_OP<>'DELETE' THEN
            INSERT INTO jobs.browse_dirty(id,company_id,creation_day)
            SELECT job_id,company_id,(stamp AT TIME ZONE 'Asia/Kolkata')::date FROM new_rows;
        END IF;
    ELSIF TG_TABLE_NAME='expired_creation_counts' THEN
        IF TG_OP<>'INSERT' THEN
            INSERT INTO jobs.browse_dirty(company_id,creation_day)
            SELECT company_id,creation_day FROM old_rows;
        END IF;
        IF TG_OP<>'DELETE' THEN
            INSERT INTO jobs.browse_dirty(company_id,creation_day)
            SELECT company_id,creation_day FROM new_rows;
        END IF;
    ELSIF TG_TABLE_NAME='companies' THEN
        INSERT INTO jobs.browse_dirty(company_id)
        SELECT coalesce(o.id,n.id) FROM old_rows o FULL JOIN new_rows n USING(id)
        WHERE o.name IS DISTINCT FROM n.name;
    ELSIF TG_TABLE_NAME='boards' THEN
        INSERT INTO jobs.browse_dirty(board_id)
        SELECT coalesce(o.id,n.id) FROM old_rows o FULL JOIN new_rows n USING(id)
        WHERE o.platform IS DISTINCT FROM n.platform;
    ELSIF TG_TABLE_NAME='board_quarantine' THEN
        IF TG_OP<>'INSERT' THEN
            INSERT INTO jobs.browse_dirty(board_id) SELECT board_id FROM old_rows;
        END IF;
        IF TG_OP<>'DELETE' THEN
            INSERT INTO jobs.browse_dirty(board_id) SELECT board_id FROM new_rows;
        END IF;
    ELSIF TG_TABLE_NAME='job_sources' AND TG_OP='UPDATE' THEN
        -- Timestamp-only advances cannot remove an eligible job. A same-day
        -- change only affects the live last_checked_at on the returned card.
        INSERT INTO jobs.browse_dirty(id,advance)
        SELECT k, bool_and(coalesce(o.job_id=n.job_id AND o.board_id=n.board_id
                  AND n.last_seen_at IS NOT NULL AND
                      (o.last_seen_at IS NULL OR n.last_seen_at>=o.last_seen_at),false))
        FROM old_rows o FULL JOIN new_rows n USING(id)
        CROSS JOIN LATERAL (VALUES(o.job_id),(n.job_id)) a(k)
        WHERE k IS NOT NULL AND
            (o.job_id,o.board_id,(o.last_seen_at AT TIME ZONE 'Asia/Kolkata')::date)
            IS DISTINCT FROM
            (n.job_id,n.board_id,(n.last_seen_at AT TIME ZONE 'Asia/Kolkata')::date)
        GROUP BY k;
    ELSE
        IF TG_OP<>'INSERT' THEN
            INSERT INTO jobs.browse_dirty(id) SELECT job_id FROM old_rows;
        END IF;
        IF TG_OP<>'DELETE' THEN
            INSERT INTO jobs.browse_dirty(id) SELECT job_id FROM new_rows;
        END IF;
    END IF;
    RETURN NULL;
END $$;
REVOKE ALL ON FUNCTION jobs.dirty_browse() FROM PUBLIC;

-- Serialize destructive maintenance with the builder before touching rows.
-- Appending source events deliberately takes no advisory lock. The AFTER
-- trigger runs after the drain CTE has read the previous completion state.
-- Use the unique index to reach even a replacement singleton invisible to
-- the maintenance statement. A stale repeatable read must abort on conflict.
CREATE OR REPLACE FUNCTION jobs.invalidate_browse() RETURNS trigger
LANGUAGE plpgsql SET search_path=pg_catalog AS $$
BEGIN
    IF TG_WHEN='BEFORE' THEN
        PERFORM pg_advisory_xact_lock(247,56);
    ELSE
        INSERT INTO jobs.browse_state(built_day,threshold,row_count,schema_versions,candidates)
        VALUES ('-infinity',0,-1,'{}','[]')
        ON CONFLICT (singleton) DO UPDATE SET row_count=-1;
    END IF;
    RETURN NULL;
END $$;
REVOKE ALL ON FUNCTION jobs.invalidate_browse() FROM PUBLIC;
CREATE OR REPLACE TRIGGER lock_browse BEFORE INSERT OR UPDATE OR DELETE OR TRUNCATE
ON jobs.browse_order FOR EACH STATEMENT EXECUTE FUNCTION jobs.invalidate_browse();
CREATE OR REPLACE TRIGGER lock_browse BEFORE UPDATE OR DELETE OR TRUNCATE
ON jobs.browse_dirty FOR EACH STATEMENT EXECUTE FUNCTION jobs.invalidate_browse();
CREATE OR REPLACE TRIGGER lock_browse BEFORE UPDATE OF candidates
ON jobs.browse_state FOR EACH STATEMENT EXECUTE FUNCTION jobs.invalidate_browse();
CREATE OR REPLACE TRIGGER invalidate_browse AFTER UPDATE OF candidates
ON jobs.browse_state FOR EACH STATEMENT EXECUTE FUNCTION jobs.invalidate_browse();
CREATE OR REPLACE TRIGGER invalidate_browse AFTER INSERT OR UPDATE OR DELETE OR TRUNCATE
ON jobs.browse_order FOR EACH STATEMENT EXECUTE FUNCTION jobs.invalidate_browse();
CREATE OR REPLACE TRIGGER invalidate_browse AFTER UPDATE OR DELETE OR TRUNCATE
ON jobs.browse_dirty FOR EACH STATEMENT EXECUTE FUNCTION jobs.invalidate_browse();

-- Only previously cached creation voters can need peer invalidation. Any
-- uncached job becoming visible has a direct event of its own. Company and
-- board IDs are FK parents, so insertion/deletion alone has no dependents.
CREATE OR REPLACE VIEW jobs.browse_changes AS
SELECT id FROM jobs.browse_dirty WHERE id IS NOT NULL AND NOT advance
UNION
SELECT d.id FROM jobs.browse_dirty d LEFT JOIN jobs.browse_order b USING(id)
WHERE d.advance AND (b.id IS NULL OR b.until_day <
    (SELECT (statement_timestamp() AT TIME ZONE 'Asia/Kolkata')::date))
UNION
SELECT b.id FROM (SELECT DISTINCT company_id,creation_day FROM jobs.browse_dirty
                   WHERE creation_day IS NOT NULL) d
JOIN jobs.browse_order b USING(company_id,creation_day) WHERE b.creation_day IS NOT NULL
UNION
SELECT j.id FROM jobs.browse_dirty d JOIN jobs.jobs j USING(company_id)
WHERE d.id IS NULL AND d.company_id IS NOT NULL AND d.creation_day IS NULL
UNION
SELECT s.job_id FROM jobs.browse_dirty d JOIN jobs.job_sources s USING(board_id)
WHERE d.board_id IS NOT NULL;

-- Keep the two canonical barriers. A correlated equality below both barriers
-- gives the overlay and incremental refresh indexed point reads. The initial
-- build instead scans each relation once, using 049's broad confirmation.
CREATE OR REPLACE VIEW jobs.browse_expected AS
SELECT p.id,p.title,p.company,p.locations,p.domains,p.experience_min,p.experience_max,
       p.fresher_tier,p.job_type,d.publication_order,
       CASE WHEN d.posting IS NOT NULL THEN d.date_value END AS verified,
       (d.discovery AT TIME ZONE 'Asia/Kolkata')::date AS discovered,
       j.company_id,
       CASE WHEN j.date_fact->>'creation'='true' THEN
           (j.posted_at AT TIME ZONE 'Asia/Kolkata')::date END AS creation_day,
       least(base.apply_by,CASE WHEN EXISTS (SELECT FROM jobs.last_checked_backfill) THEN
           (SELECT max((s.last_seen_at AT TIME ZONE 'Asia/Kolkata')::date
                      + CASE WHEN b.platform='workday' THEN 14 ELSE 7 END)
            FROM jobs.job_sources s JOIN jobs.boards b ON b.id=s.board_id
            WHERE s.job_id=p.id) END) AS until_day,
       lower(concat_ws(chr(10),p.title,p.company,array_to_string(p.locations,chr(10)))) AS search_text
FROM jobs.published_jobs p JOIN jobs.job_date_basis j USING(id)
JOIN jobs.jobs base USING(id)
JOIN jobs.published_job_dates input USING(id)
-- Keep the indexed ID join outside both expression fences. Evaluate the
-- policy once per input, even when both order and verified use it.
CROSS JOIN LATERAL (
         SELECT date_kind, date_source, date_value, date_period, date_precision, approximate,
                first_seen_at AS discovery, NOT accepted AS use_discovery,
                CASE WHEN confirmed AND posted_within_eligible THEN effective_posted_at END AS posting,
                confirmed AND newness_eligible AS can_notify,
                CASE WHEN confirmed AND freshness_eligible THEN
                  20000000000000000 + (extract(epoch FROM effective_posted_at)*1000000)::bigint
                ELSE 10000000000000000 + CASE WHEN accepted AND date_period IS NOT NULL
                  THEN rpad(replace(date_period,'-',''),8,'0')::bigint
                  ELSE extract(year FROM evidence_day)::bigint*10000
                     + extract(month FROM evidence_day)::bigint*100 + extract(day FROM evidence_day)::bigint
                  END
                END AS publication_order
         FROM (
           SELECT checked.*,
                  accepted AND date_kind='posted' AND NOT approximate AND NOT creation_cluster
                    AND date_precision IN ('day','instant','unknown')
                    AND effective_posted_at IS NOT NULL AS confirmed,
                  CASE WHEN accepted THEN date_value ELSE seen_day END AS evidence_day
           FROM (
             SELECT facts.*,
                    (NOT after_first_seen AND date_kind IN ('posted','online_since')
                     AND date_source <> 'first_seen_at'
                     AND length(btrim(date_source)) BETWEEN 1 AND 256
                     AND (date_source='legacy.posted_at' OR date_source !~* '(^|[._:/ -])(last[_ -]?)?(date[_ -]?)?(updated|modified|edit|edited)([_ -]?(at|on|date|time|gmt))?($|[.+:/ -])')
                     AND CASE
                       WHEN date_precision IN ('year','month') THEN
                         effective_posted_at IS NULL AND date_value IS NULL
                         AND (approximate OR date_kind='posted')
                         AND left(date_period,4) <> '0000'
                         AND date_period <= to_char(seen_day,'YYYY-MM')
                         AND CASE WHEN date_precision='year' THEN date_period ~ '^[0-9]{4}$'
                                  ELSE date_period ~ '^[0-9]{4}-(0[1-9]|1[0-2])$' END
                       WHEN approximate THEN date_precision IN ('day','week')
                         AND effective_posted_at IS NULL AND date_value <= seen_day
                       WHEN date_kind='online_since' THEN
                         date_precision IN ('instant','day') AND date_value <= seen_day
                       WHEN date_precision='day' THEN
                         date_value=(effective_posted_at AT TIME ZONE 'UTC')::date AND date_value <= seen_day
                       ELSE date_precision IN ('instant','unknown') AND effective_posted_at <= first_seen_at
                         AND date_value=(effective_posted_at AT TIME ZONE 'Asia/Kolkata')::date
                     END) IS TRUE AS accepted
             FROM (
               SELECT input.date_kind,input.date_source,input.date_value,input.date_period,
                      input.date_precision,input.approximate,input.first_seen_at,input.after_first_seen,
                      input.creation_cluster,input.effective_posted_at,input.posted_within_eligible,
                      input.freshness_eligible,input.newness_eligible,
                      (input.first_seen_at AT TIME ZONE 'Asia/Kolkata')::date AS seen_day
               OFFSET 0
             ) facts OFFSET 0
           ) checked
         ) evidence OFFSET 0
       ) d;

REVOKE ALL ON jobs.browse_changes, jobs.browse_expected FROM PUBLIC;

-- The journal limit also bounds a stopped worker receiving repeated edits
-- to a single job. Never serve a truncated set of changed identities.
CREATE OR REPLACE VIEW jobs.published_browse_status WITH (security_barrier=true) AS
SELECT EXISTS (
    SELECT FROM jobs.browse_state
    WHERE built_day<=(statement_timestamp() AT TIME ZONE 'Asia/Kolkata')::date
      -- An older repeatable-read snapshot can miss the TRUNCATE event
      -- yet see the new empty heap. Compare its catalog tuple with the
      -- current relation mapping while the page query holds read locks.
      AND NOT EXISTS (
          SELECT FROM pg_class c
          WHERE c.relnamespace='jobs'::regnamespace
            AND c.relname IN ('jobs','job_sources','boards','companies','job_roles',
                'hidden_tech','job_moderation','board_quarantine','publication_holds',
                'last_checked_backfill','legacy_job_dates','expired_creation_counts',
                'browse_order','browse_dirty','browse_state','schema_migrations')
            AND c.relfilenode IS DISTINCT FROM pg_relation_filenode(c.oid)
      )
      AND threshold=jobs.creation_day_threshold()
      AND schema_versions=ARRAY(SELECT version FROM jobs.schema_migrations ORDER BY version)
      AND has_table_privilege(current_user,'jobs.published_jobs','SELECT')
      AND NOT EXISTS (
          SELECT FROM unnest(ARRAY['id','date_kind','date_source','date_value','date_precision',
              'approximate','first_seen_at','after_first_seen','creation_cluster','effective_posted_at',
              'posted_within_eligible','freshness_eligible','newness_eligible','date_period']) col(name)
          WHERE NOT has_column_privilege(current_user,'jobs.published_job_dates',col.name,'SELECT')
      )
      AND NOT EXISTS (SELECT FROM jobs.browse_dirty OFFSET 50000)
      AND NOT EXISTS (SELECT FROM jobs.browse_dirty WHERE reset)
      AND NOT EXISTS (SELECT FROM jobs.browse_changes OFFSET 5000)
      AND row_count=(SELECT count(*) FROM jobs.browse_order)
) AS complete, EXISTS (SELECT FROM jobs.browse_dirty WHERE regroup) AS live_regroup;

CREATE OR REPLACE VIEW jobs.published_browse_order WITH (security_barrier=true) AS
WITH changed AS MATERIALIZED (SELECT id FROM jobs.browse_changes)
SELECT id,title,company,locations,domains,experience_min,experience_max,fresher_tier,job_type,
       publication_order,verified,discovered,
       CASE WHEN (SELECT has_column_privilege(current_user,'jobs.published_browse_order','title','SELECT')
             AND has_column_privilege(current_user,'jobs.published_browse_order','company','SELECT')
             AND has_column_privilege(current_user,'jobs.published_browse_order','locations','SELECT'))
            THEN search_text END AS search_text
FROM (
    SELECT * FROM jobs.browse_order b
    WHERE (until_day IS NULL OR until_day >=
           (SELECT (statement_timestamp() AT TIME ZONE 'Asia/Kolkata')::date))
      AND NOT EXISTS (SELECT FROM changed c WHERE c.id=b.id)
    UNION ALL
    SELECT e.* FROM changed c CROSS JOIN LATERAL (
        SELECT * FROM jobs.browse_expected WHERE id=c.id OFFSET 0
    ) e
) combined
WHERE (SELECT complete FROM jobs.published_browse_status);
REVOKE ALL ON jobs.published_browse_status, jobs.published_browse_order FROM PUBLIC;

-- Store only candidate ID sets, including currently ineligible siblings.
-- Reapply 051's publication barrier before exposing even a group identifier.
CREATE OR REPLACE VIEW jobs.published_browse_openings WITH (security_barrier=true) AS
WITH usable AS MATERIALIZED (
    SELECT candidates FROM jobs.browse_state
    WHERE (SELECT complete FROM jobs.published_browse_status)
      AND NOT EXISTS (SELECT FROM jobs.browse_dirty WHERE regroup)
), candidates AS MATERIALIZED (
    -- Keep text conversion outside the barrier lookup. Only bigint equality
    -- may be pushed through published_jobs to the primary key.
    SELECT g.num,candidate.id::bigint AS member_id
    FROM usable u CROSS JOIN LATERAL jsonb_array_elements(u.candidates) WITH ORDINALITY g(ids,num)
    CROSS JOIN LATERAL jsonb_array_elements_text(g.ids) candidate(id)
), visible AS (
    SELECT min(p.id) AS group_id,array_agg(p.id) AS members
    FROM candidates g
    CROSS JOIN LATERAL (SELECT id FROM jobs.published_jobs WHERE id=g.member_id LIMIT 1) p
    GROUP BY g.num HAVING count(*)>1
    UNION ALL
    SELECT group_id,members FROM jobs.published_openings WHERE NOT EXISTS (SELECT FROM usable)
)
SELECT group_id,members FROM visible
WHERE (SELECT has_column_privilege(current_user,'jobs.published_openings','members','SELECT')
          AND has_column_privilege(current_user,'jobs.published_openings','group_id','SELECT'));
REVOKE ALL ON jobs.published_browse_openings FROM PUBLIC;

CREATE OR REPLACE FUNCTION jobs.prepare_browse() RETURNS boolean
LANGUAGE plpgsql SET search_path=pg_catalog SET jit=off
AS $$
DECLARE
    affected bigint[];
    day_ist date := (statement_timestamp() AT TIME ZONE 'Asia/Kolkata')::date;
    prior_mode text := current_setting('naukri247.broad_candidates',true);
    incremental boolean;
    advances bigint[];
BEGIN
    IF NOT pg_try_advisory_xact_lock(247,56) THEN RETURN false; END IF;
    -- Data-modifying CTE and all SELECTs share one snapshot, even at READ
    -- COMMITTED. Never consume an event committed after computing the set.
    WITH drained AS (DELETE FROM jobs.browse_dirty)
    SELECT complete, CASE WHEN complete THEN ARRAY(SELECT id FROM jobs.browse_changes) END,
           CASE WHEN complete THEN ARRAY(SELECT DISTINCT id FROM jobs.browse_dirty WHERE advance) END
    INTO incremental,affected,advances FROM jobs.published_browse_status;

    IF incremental THEN
        -- Keep tomorrow's expiration correct without projecting thousands of
        -- unchanged postings. Re-read the sources, never trust a board-wide max.
        IF cardinality(advances)>0 THEN
            UPDATE jobs.browse_order r SET until_day=least(j.apply_by,d.deadline)
            FROM jobs.jobs j JOIN (
                SELECT s.job_id,max((s.last_seen_at AT TIME ZONE 'Asia/Kolkata')::date
                       + CASE WHEN b.platform='workday' THEN 14 ELSE 7 END) AS deadline
                FROM jobs.job_sources s JOIN jobs.boards b ON b.id=s.board_id
                WHERE s.job_id=ANY(advances) GROUP BY s.job_id
            ) d ON d.job_id=j.id
            WHERE r.id=j.id AND EXISTS (SELECT FROM jobs.last_checked_backfill)
              AND r.until_day < least(j.apply_by,d.deadline);
        END IF;
        IF cardinality(affected)>0 THEN
            PERFORM set_config('naukri247.broad_candidates','off',true);
            DELETE FROM jobs.browse_order WHERE id=ANY(affected);
            INSERT INTO jobs.browse_order
            SELECT e.* FROM unnest(affected) c(id) CROSS JOIN LATERAL (
                SELECT * FROM jobs.browse_expected WHERE id=c.id OFFSET 0
            ) e;
        END IF;
    ELSE
        PERFORM set_config('naukri247.broad_candidates','on',true);
        DELETE FROM jobs.browse_order;
        INSERT INTO jobs.browse_order SELECT * FROM jobs.browse_expected;
    END IF;
    PERFORM set_config('naukri247.broad_candidates',coalesce(prior_mode,''),true);
    -- Only the builder replaces the invalid marker with a complete state.
    DELETE FROM jobs.browse_state;
    -- Repeat 051's identity test before its publication gate.
    WITH repeated AS MATERIALIZED (
        SELECT company_id, description_hash, array_agg(id) AS ids
        FROM jobs.jobs
        WHERE octet_length(description)>0 AND octet_length(description_hash)>0
          AND description_hash <> sha256(''::bytea)
        GROUP BY company_id, description_hash HAVING count(*)>1
    ), identical AS MATERIALIZED (
        SELECT array_agg(j.id) AS ids
        FROM repeated r CROSS JOIN LATERAL unnest(r.ids) candidate(id)
        JOIN jobs.jobs j ON j.id=candidate.id
        GROUP BY r.company_id, r.description_hash,
            -- Keep language suffixes such as C++ and C# inside the word.
            btrim(regexp_replace(lower(j.title), '((?![+#])[[:space:][:punct:]])+', ' ', 'g')),
            ARRAY(SELECT DISTINCT place FROM unnest(j.locations) place ORDER BY place)
        HAVING count(*)>1
    )
    INSERT INTO jobs.browse_state(built_day,threshold,row_count,schema_versions,candidates)
    SELECT day_ist,jobs.creation_day_threshold(),count(*),
           ARRAY(SELECT version FROM jobs.schema_migrations ORDER BY version),
           (SELECT coalesce(jsonb_agg(ids),'[]'::jsonb) FROM identical)
    FROM jobs.browse_order;
    RETURN true;
END $$;
REVOKE ALL ON FUNCTION jobs.prepare_browse() FROM PUBLIC;

DO $$
DECLARE
    source text;
BEGIN
    IF to_regrole('naukri247_api') IS NOT NULL THEN
        GRANT SELECT (group_id,members) ON jobs.published_browse_openings TO naukri247_api;
        GRANT SELECT (complete,live_regroup) ON jobs.published_browse_status TO naukri247_api;
        GRANT SELECT (id,title,company,locations,domains,experience_min,experience_max,fresher_tier,
                      job_type,publication_order,verified,discovered,search_text)
            ON jobs.published_browse_order TO naukri247_api;
    END IF;
    FOREACH source IN ARRAY ARRAY['jobs','job_sources','boards','companies','job_roles',
        'hidden_tech','job_moderation','board_quarantine','publication_holds','last_checked_backfill',
        'legacy_job_dates','expired_creation_counts'] LOOP
        EXECUTE format('LOCK TABLE jobs.%I IN SHARE ROW EXCLUSIVE MODE NOWAIT',source);
        IF source NOT IN ('companies','boards') THEN
            EXECUTE format('CREATE OR REPLACE TRIGGER browse_insert AFTER INSERT ON jobs.%I
                REFERENCING NEW TABLE AS new_rows FOR EACH STATEMENT EXECUTE FUNCTION jobs.dirty_browse()',source);
            EXECUTE format('CREATE OR REPLACE TRIGGER browse_delete AFTER DELETE ON jobs.%I
                REFERENCING OLD TABLE AS old_rows FOR EACH STATEMENT EXECUTE FUNCTION jobs.dirty_browse()',source);
        END IF;
        EXECUTE format('CREATE OR REPLACE TRIGGER browse_update AFTER UPDATE ON jobs.%I
            REFERENCING OLD TABLE AS old_rows NEW TABLE AS new_rows
            FOR EACH STATEMENT EXECUTE FUNCTION jobs.dirty_browse()',source);
        EXECUTE format('CREATE OR REPLACE TRIGGER browse_truncate AFTER TRUNCATE ON jobs.%I
            FOR EACH STATEMENT EXECUTE FUNCTION jobs.dirty_browse()',source);
    END LOOP;
END $$;
