-- The 040 view remains authoritative. Project on writes, including those made
-- by older crawlers and by moderation. Never grant access to the backing rows.
SET LOCAL lock_timeout = '2s';
DO $$ BEGIN
LOCK TABLE jobs.jobs, jobs.job_sources, jobs.job_roles, jobs.publication_holds,
    jobs.job_moderation, jobs.boards, jobs.board_quarantine, jobs.companies,
    jobs.hidden_tech, jobs.last_checked_backfill IN SHARE ROW EXCLUSIVE MODE;
END $$;

CREATE VIEW jobs.matching_expected AS
SELECT p.*, j.apply_by,
       CASE WHEN EXISTS (SELECT FROM jobs.last_checked_backfill) THEN
           (SELECT max((s.last_seen_at AT TIME ZONE 'Asia/Kolkata')::date
                     + CASE WHEN b.platform = 'workday' THEN 14 ELSE 7 END)
            FROM jobs.job_sources s JOIN jobs.boards b ON b.id=s.board_id
            WHERE s.job_id=p.id)
       END AS seen_until
FROM jobs.published_matching_jobs p JOIN jobs.jobs j ON j.id=p.id;

CREATE TABLE jobs.ready_matching AS SELECT * FROM jobs.matching_expected WITH NO DATA;
ALTER TABLE jobs.ready_matching ADD PRIMARY KEY (id);
-- Only the two selective bitmap scans observed in the manual 100k plans.
CREATE INDEX ready_matching_posted ON jobs.ready_matching (posted_at);
CREATE INDEX ready_matching_mode ON jobs.ready_matching (published_work_mode);
CREATE TABLE jobs.matching_state (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    complete boolean NOT NULL DEFAULT false
);
INSERT INTO jobs.matching_state DEFAULT VALUES;

-- Direct edits, a partial import or a truncate disable the projection atomically.
-- Maintenance inside a source trigger is already atomic with that source write.
CREATE FUNCTION jobs.invalidate_matching() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    IF pg_trigger_depth() = 1 THEN
        UPDATE jobs.matching_state SET complete=false WHERE complete;
    END IF;
    RETURN NULL;
END $$;
CREATE TRIGGER matching_external_write AFTER INSERT OR UPDATE OR DELETE OR TRUNCATE
ON jobs.ready_matching FOR EACH STATEMENT
EXECUTE FUNCTION jobs.invalidate_matching();

-- No row triggers on a whole-board confirmation or a role pass. Transition
-- tables also cover reassignment, cascades and both halves of an upsert.
-- The distinct lock orders refreshes against staff changes and repair. Do
-- not take the crawler's (247,13) writer lock inside a trigger (039).
CREATE FUNCTION jobs.refresh_matching() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog AS $$
DECLARE
    keys bigint[];
    affected bigint[];
    key_column text := TG_ARGV[0];
    changes text;
    advances_only boolean := false;
BEGIN
    IF to_regclass('jobs.ready_matching') IS NULL THEN
        UPDATE jobs.matching_state SET complete=false WHERE complete;
        RETURN NULL;
    END IF;
    -- Toggling hidden tech only adds or removes resolved jobs. Rewriting
    -- the ordinary catalogue here would amplify every switch and rollback.
    IF TG_TABLE_NAME='hidden_tech' THEN
        IF TG_OP='UPDATE' THEN
            IF NOT EXISTS (SELECT FROM new_rows n CROSS JOIN old_rows o
                           WHERE n.enabled IS DISTINCT FROM o.enabled) THEN RETURN NULL; END IF;
        END IF;
        PERFORM pg_advisory_xact_lock(247,43);
        DELETE FROM jobs.ready_matching WHERE resolved_tech;
        IF (SELECT enabled FROM jobs.hidden_tech) THEN
            SELECT array_agg(id) INTO keys FROM jobs.hidden_tech_picks;
            IF keys IS NOT NULL THEN
                INSERT INTO jobs.ready_matching
                SELECT * FROM jobs.matching_expected WHERE id=ANY(keys) AND resolved_tech;
            END IF;
        END IF;
        RETURN NULL;
    END IF;
    IF TG_OP='TRUNCATE' OR key_column='all' THEN
        PERFORM pg_advisory_xact_lock(247,43);
        DELETE FROM jobs.ready_matching;
        INSERT INTO jobs.ready_matching SELECT * FROM jobs.matching_expected;
        RETURN NULL;
    END IF;
    -- The matching projection depends on source membership and the IST date,
    -- never the sub-day timestamp or any of the per-source content fields.
    -- Card reads still get the actual confirmation time from published_jobs.
    IF TG_TABLE_NAME='job_sources' AND TG_OP='UPDATE' THEN
        SELECT array_agg(DISTINCT k) FILTER (WHERE k IS NOT NULL),
               bool_and(o.job_id IS NOT DISTINCT FROM n.job_id
                    AND o.board_id IS NOT DISTINCT FROM n.board_id
                    AND n.last_seen_at IS NOT NULL
                    AND (o.last_seen_at IS NULL OR n.last_seen_at >= o.last_seen_at))
        INTO keys, advances_only
        FROM old_rows o FULL JOIN new_rows n USING(id)
        CROSS JOIN LATERAL (VALUES(o.job_id),(n.job_id)) AS ids(k)
        WHERE (o.job_id,o.board_id,(o.last_seen_at AT TIME ZONE 'Asia/Kolkata')::date)
           IS DISTINCT FROM
              (n.job_id,n.board_id,(n.last_seen_at AT TIME ZONE 'Asia/Kolkata')::date);
    ELSIF TG_TABLE_NAME='jobs' AND TG_OP='INSERT'
          AND EXISTS (SELECT FROM jobs.last_checked_backfill) THEN
        -- A new job cannot be published until its first confirmed source.
        -- The source insert/confirmation also covers data-modifying CTEs.
        RETURN NULL;
    ELSIF TG_TABLE_NAME='job_sources' AND TG_OP='INSERT'
          AND EXISTS (SELECT FROM jobs.last_checked_backfill) THEN
        -- A new unconfirmed source can still unquarantine a multi-source job.
        SELECT array_agg(n.job_id) INTO keys FROM new_rows n
        WHERE n.last_seen_at IS NOT NULL OR EXISTS (
            SELECT FROM jobs.job_sources s WHERE s.job_id=n.job_id AND s.last_seen_at IS NOT NULL
        );
    ELSIF TG_TABLE_NAME='boards' THEN
        SELECT array_agg(n.id) INTO keys FROM new_rows n JOIN old_rows o USING(id)
        WHERE n.platform IS DISTINCT FROM o.platform;
    ELSIF TG_TABLE_NAME='companies' THEN
        SELECT array_agg(n.id) INTO keys FROM new_rows n JOIN old_rows o USING(id)
        WHERE n.name IS DISTINCT FROM o.name;
    ELSE
        changes := CASE TG_OP
            WHEN 'DELETE' THEN 'SELECT %1$I FROM old_rows'
            WHEN 'INSERT' THEN 'SELECT %1$I FROM new_rows'
            ELSE 'SELECT %1$I FROM new_rows UNION SELECT %1$I FROM old_rows'
        END;
        EXECUTE format('SELECT array_agg(k) FROM (' || changes || ') t(k)', key_column) INTO keys;
    END IF;
    IF keys IS NULL THEN RETURN NULL; END IF;
    PERFORM pg_advisory_xact_lock(247,43);
    IF advances_only THEN
        IF NOT EXISTS (SELECT FROM jobs.last_checked_backfill) THEN RETURN NULL; END IF;
        -- If membership is unchanged and timestamps only advanced, no existing
        -- deadline can shrink. Keep a later deadline from any other source.
        UPDATE jobs.ready_matching r SET seen_until=d.until_day
        FROM (
            SELECT n.job_id, max((n.last_seen_at AT TIME ZONE 'Asia/Kolkata')::date
                       + CASE WHEN b.platform='workday' THEN 14 ELSE 7 END) AS until_day
            FROM new_rows n JOIN jobs.boards b ON b.id=n.board_id
            GROUP BY n.job_id
        ) d
        WHERE r.id=d.job_id AND r.seen_until < d.until_day;
        -- Newly confirmed or previously absent jobs still need full eligibility.
        SELECT array_agg(k) INTO affected FROM unnest(keys) k
        WHERE NOT EXISTS (SELECT FROM jobs.ready_matching r WHERE r.id=k);
    ELSIF TG_TABLE_NAME='companies' THEN
        SELECT array_agg(id) INTO affected FROM jobs.jobs WHERE company_id=ANY(keys);
    ELSIF TG_TABLE_NAME IN ('boards','board_quarantine') THEN
        SELECT array_agg(job_id) INTO affected FROM jobs.job_sources WHERE board_id=ANY(keys);
    ELSE
        affected := keys;
    END IF;
    IF affected IS NULL THEN RETURN NULL; END IF;
    IF TG_TABLE_NAME='jobs' AND TG_OP='DELETE' THEN
        DELETE FROM jobs.ready_matching WHERE id=ANY(affected);
        RETURN NULL;
    END IF;
    -- Compare complete typed rows, including future deadlines. The CTEs
    -- share the pre-write snapshot. RETURNING orders replacement after
    -- deletion, and a metadata-only change leaves the old tuple untouched.
    WITH wanted AS MATERIALIZED (
        SELECT * FROM jobs.matching_expected WHERE id=ANY(affected)
    ), previous AS MATERIALIZED (
        SELECT * FROM jobs.ready_matching WHERE id=ANY(affected)
    ), removed AS (
        DELETE FROM jobs.ready_matching r
        USING previous p LEFT JOIN wanted w USING(id)
        WHERE r.id=p.id AND p IS DISTINCT FROM w
        RETURNING r.id
    )
    INSERT INTO jobs.ready_matching
    SELECT w.* FROM wanted w LEFT JOIN previous p USING(id) LEFT JOIN removed d USING(id)
    WHERE p.id IS NULL OR d.id IS NOT NULL;
    RETURN NULL;
END $$;

REVOKE ALL ON FUNCTION jobs.invalidate_matching(), jobs.refresh_matching() FROM PUBLIC;
DO $$
DECLARE
    source record;
BEGIN
    FOR source IN SELECT * FROM (VALUES
        ('jobs','id'), ('job_sources','job_id'), ('job_roles','job_id'),
        ('publication_holds','job_id'), ('job_moderation','job_id'),
        ('companies','id'), ('boards','id'), ('board_quarantine','board_id'),
        ('hidden_tech','all'), ('last_checked_backfill','all')
    ) AS sources(tbl,key) LOOP
        IF source.tbl NOT IN ('companies','boards') THEN
            EXECUTE format('CREATE TRIGGER matching_insert AFTER INSERT ON jobs.%I
                REFERENCING NEW TABLE AS new_rows FOR EACH STATEMENT
                EXECUTE FUNCTION jobs.refresh_matching(%L)', source.tbl,source.key);
            EXECUTE format('CREATE TRIGGER matching_delete AFTER DELETE ON jobs.%I
                REFERENCING OLD TABLE AS old_rows FOR EACH STATEMENT
                EXECUTE FUNCTION jobs.refresh_matching(%L)', source.tbl,source.key);
        END IF;
        EXECUTE format('CREATE TRIGGER matching_update AFTER UPDATE ON jobs.%I
            REFERENCING OLD TABLE AS old_rows NEW TABLE AS new_rows FOR EACH STATEMENT
            EXECUTE FUNCTION jobs.refresh_matching(%L)', source.tbl,source.key);
        EXECUTE format('CREATE TRIGGER matching_truncate AFTER TRUNCATE ON jobs.%I
            FOR EACH STATEMENT EXECUTE FUNCTION jobs.refresh_matching(%L)', source.tbl,source.key);
    END LOOP;
END $$;

-- The public projection has exactly 040's columns. A narrowing clock can
-- remove a row without a write. A new confirmation or extension reprojects it.
CREATE VIEW jobs.matching_current AS
SELECT * FROM jobs.ready_matching
WHERE least(apply_by,seen_until) IS NULL OR
      least(apply_by,seen_until) >= (statement_timestamp() AT TIME ZONE 'Asia/Kolkata')::date;

CREATE VIEW jobs.published_matching_status WITH (security_barrier=true) AS
SELECT EXISTS (SELECT FROM jobs.matching_state WHERE complete) AS complete;

DO $$
DECLARE
    fields text;
BEGIN
    SELECT string_agg(quote_ident(attname),',' ORDER BY attnum) INTO fields
    FROM pg_attribute WHERE attrelid='jobs.published_matching_jobs'::regclass
      AND attnum>0 AND NOT attisdropped;
    EXECUTE format('CREATE VIEW jobs.published_ready_matching_jobs WITH (security_barrier=true) AS
        SELECT %s FROM jobs.matching_current WHERE (SELECT complete FROM jobs.published_matching_status)',fields);
    -- Explicit column grants prevent a future appended field becoming readable.
    IF to_regrole('naukri247_api') IS NOT NULL THEN
        EXECUTE format('GRANT SELECT (%s) ON jobs.published_ready_matching_jobs TO naukri247_api',fields);
        GRANT SELECT (complete) ON jobs.published_matching_status TO naukri247_api;
    END IF;
END $$;
REVOKE ALL ON jobs.matching_expected, jobs.ready_matching, jobs.matching_state,
    jobs.matching_current, jobs.published_matching_status, jobs.published_ready_matching_jobs FROM PUBLIC;

INSERT INTO jobs.ready_matching SELECT * FROM jobs.matching_expected;
UPDATE jobs.matching_state SET complete=true;
ANALYZE jobs.ready_matching;
