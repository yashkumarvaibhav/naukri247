-- Optional, initially absent from reads. No catalogue scan during installation.
SET LOCAL lock_timeout = '2s';

CREATE TABLE IF NOT EXISTS jobs.browse_order (
    id bigint PRIMARY KEY, title text, company text, locations text[], domains text[],
    experience_min smallint, experience_max smallint, fresher_tier text, job_type text,
    publication_order bigint NOT NULL, verified date, discovered date NOT NULL,
    fresher_friendly boolean, fresher_reason text, last_checked_at timestamptz,
    posting timestamptz, date_kind text, date_source text, date_value date, date_period text,
    date_precision text, approximate boolean, discovery timestamptz, use_discovery boolean
);
CREATE TABLE IF NOT EXISTS jobs.browse_state (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    built_day date NOT NULL,
    threshold integer NOT NULL,
    row_count bigint NOT NULL
);
CREATE TABLE IF NOT EXISTS jobs.browse_dirty (writer xid8 PRIMARY KEY);
REVOKE ALL ON jobs.browse_order, jobs.browse_state, jobs.browse_dirty FROM PUBLIC;

-- No shared row lock or sequence watermark. Even an older transaction committing
-- after the build adds its own marker. Admin writes need no new table grants.
CREATE OR REPLACE FUNCTION jobs.dirty_browse() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
BEGIN
    IF TG_TABLE_NAME='browse_order' THEN
        DELETE FROM jobs.browse_state;
    ELSE
        INSERT INTO jobs.browse_dirty VALUES (pg_current_xact_id()) ON CONFLICT DO NOTHING;
    END IF;
    RETURN NULL;
END $$;
REVOKE ALL ON FUNCTION jobs.dirty_browse() FROM PUBLIC;

CREATE OR REPLACE VIEW jobs.published_browse_status WITH (security_barrier=true) AS
SELECT EXISTS (
    SELECT FROM jobs.browse_state
    WHERE built_day=(statement_timestamp() AT TIME ZONE 'Asia/Kolkata')::date
      AND threshold=jobs.creation_day_threshold()
      AND has_table_privilege(current_user,'jobs.published_jobs','SELECT')
      AND NOT EXISTS (
          SELECT FROM unnest(ARRAY['id','date_kind','date_source','date_value','date_precision',
              'approximate','first_seen_at','after_first_seen','creation_cluster','effective_posted_at',
              'posted_within_eligible','freshness_eligible','newness_eligible','date_period']) col(name)
          WHERE NOT has_column_privilege(current_user,'jobs.published_job_dates',col.name,'SELECT')
      )
      AND NOT EXISTS (SELECT FROM jobs.browse_dirty)
      AND row_count=(SELECT count(*) FROM jobs.browse_order)
) AS complete;
CREATE OR REPLACE VIEW jobs.published_browse_order WITH (security_barrier=true) AS
SELECT * FROM jobs.browse_order WHERE (SELECT complete FROM jobs.published_browse_status);
REVOKE ALL ON jobs.published_browse_status, jobs.published_browse_order FROM PUBLIC;

-- One caller after check-matching. DELETE (never TRUNCATE) leaves readers on
-- their original MVCC version. Concurrent source commits remain dirty.
CREATE OR REPLACE FUNCTION jobs.prepare_browse() RETURNS boolean
LANGUAGE plpgsql SET search_path=pg_catalog SET jit=off
AS $$
DECLARE
    built bigint;
    prior_mode text := current_setting('naukri247.broad_candidates',true);
BEGIN
    IF NOT pg_try_advisory_xact_lock(247,56) THEN RETURN false; END IF;
    PERFORM set_config('naukri247.broad_candidates','on',true);
    DELETE FROM jobs.browse_dirty;
    DELETE FROM jobs.browse_order;
    -- Publication.PROJECTION and the three LJ-2 keys. Compare all IDs
    -- against Publication.BROWSE_KEYS in JobsIntegrationTest.
    WITH cards AS MATERIALIZED (
        SELECT id,title,company,locations,domains,experience_min,experience_max,fresher_tier,job_type,
               fresher_friendly,fresher_reason,last_checked_at
        FROM jobs.published_jobs
    ), dates AS MATERIALIZED (
        SELECT id,publication_order,CASE WHEN posting IS NOT NULL THEN date_value END AS verified,
               (discovery AT TIME ZONE 'Asia/Kolkata')::date AS discovered,
               posting,date_kind,date_source,date_value,date_period,date_precision,approximate,
               discovery,use_discovery
        FROM
        (
         SELECT id, date_kind, date_source, date_value, date_period, date_precision, approximate,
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
               SELECT id,date_kind,date_source,date_value,date_period,date_precision,approximate,
                      first_seen_at,after_first_seen,creation_cluster,effective_posted_at,
                      posted_within_eligible,freshness_eligible,newness_eligible,
                      (first_seen_at AT TIME ZONE 'Asia/Kolkata')::date AS seen_day
               FROM jobs.published_job_dates
             ) facts OFFSET 0
           ) checked
         ) evidence
       ) dates
    )
    INSERT INTO jobs.browse_order
    SELECT cards.id,title,company,locations,domains,experience_min,experience_max,fresher_tier,
           job_type,publication_order,verified,discovered,fresher_friendly,fresher_reason,last_checked_at,
           posting,date_kind,date_source,date_value,date_period,date_precision,approximate,
           discovery,use_discovery
    FROM cards FULL JOIN dates USING(id);
    GET DIAGNOSTICS built = ROW_COUNT;
    PERFORM set_config('naukri247.broad_candidates',coalesce(prior_mode,''),true);
    INSERT INTO jobs.browse_state(built_day,threshold,row_count)
    VALUES ((statement_timestamp() AT TIME ZONE 'Asia/Kolkata')::date,jobs.creation_day_threshold(),built);
    RETURN true;
END $$;
REVOKE ALL ON FUNCTION jobs.prepare_browse() FROM PUBLIC;

DO $$
DECLARE
    source text;
BEGIN
    IF to_regrole('naukri247_api') IS NOT NULL THEN
        GRANT SELECT (complete) ON jobs.published_browse_status TO naukri247_api;
        GRANT SELECT (id,title,company,locations,domains,experience_min,experience_max,fresher_tier,
                      job_type,publication_order,verified,discovered,fresher_friendly,fresher_reason,
                      last_checked_at,posting,date_kind,date_source,date_value,date_period,date_precision,
                      approximate,discovery,use_discovery)
            ON jobs.published_browse_order TO naukri247_api;
    END IF;
    FOREACH source IN ARRAY ARRAY['jobs','job_sources','boards','companies','job_roles',
        'hidden_tech','job_moderation','board_quarantine','publication_holds','last_checked_backfill',
        'legacy_source_dates','legacy_job_dates','expired_creation_counts','browse_order'] LOOP
        -- Take only the lock CREATE TRIGGER requires. Do not queue behind a crawl
        -- while retaining locks on earlier tables. A busy install can be retried.
        EXECUTE format('LOCK TABLE jobs.%I IN SHARE ROW EXCLUSIVE MODE NOWAIT',source);
        EXECUTE format('CREATE OR REPLACE TRIGGER dirty_browse AFTER INSERT OR UPDATE OR DELETE OR TRUNCATE
            ON jobs.%I FOR EACH STATEMENT EXECUTE FUNCTION jobs.dirty_browse()',source);
    END LOOP;
END $$;
