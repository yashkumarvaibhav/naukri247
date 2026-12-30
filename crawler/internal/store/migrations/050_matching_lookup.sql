-- Preserve 043's trigger identity, owner and grants. Only wanted changes.
CREATE OR REPLACE FUNCTION jobs.refresh_matching() RETURNS trigger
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
    -- An empty statistics sample can cache a small-table scan throughout
    -- the first load. Only then replan the keyed statement for the current
    -- heap size. Leave ordinary analyzed boards on their normal plan cache.
    DECLARE
        prior_mode text;
    BEGIN
        IF EXISTS (SELECT FROM pg_class WHERE oid='jobs.jobs'::regclass
                   AND reltuples=0 AND relpages>0) THEN
            prior_mode := current_setting('plan_cache_mode');
            PERFORM set_config('plan_cache_mode', 'force_custom_plan', true);
        END IF;
        WITH wanted AS MATERIALIZED (
            -- Keep equality inside the view for every key, even when statistics
            -- saw pages but no committed jobs. OFFSET 0 prevents pull-up of the
            -- correlated lookup. DISTINCT preserves ANY semantics for shared jobs.
            SELECT e.*
            -- Evaluate the array as an InitPlan so a large constant array does
            -- not inflate the estimated cost of this parameterized view.
            FROM (SELECT DISTINCT id FROM unnest((SELECT affected)) AS u(id)) AS k
            CROSS JOIN LATERAL (
                SELECT * FROM jobs.matching_expected WHERE id=k.id OFFSET 0
            ) AS e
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
        IF prior_mode IS NOT NULL THEN
            PERFORM set_config('plan_cache_mode', prior_mode, true);
        END IF;
    END;
    RETURN NULL;
END $$;

REVOKE ALL ON FUNCTION jobs.refresh_matching() FROM PUBLIC;
