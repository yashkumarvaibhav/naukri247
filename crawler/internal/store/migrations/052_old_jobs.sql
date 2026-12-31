-- Opt in after preview. Preserve 029's single reviewer slot independently
-- of the automatic slot. All existing active-hold readers see both.
SET LOCAL lock_timeout = '2s';
DO $$ BEGIN
    IF NOT EXISTS (SELECT FROM pg_attribute WHERE attrelid='jobs.publication_hold_state'::regclass
                   AND attname='age_enabled' AND NOT attisdropped)
       AND EXISTS (SELECT FROM jobs.publication_holds WHERE batch_id='automatic-age') THEN
        RAISE EXCEPTION 'automatic-age batch already exists';
    END IF;
END $$;
ALTER TABLE jobs.publication_hold_state ADD COLUMN IF NOT EXISTS age_enabled boolean NOT NULL DEFAULT false;
DROP INDEX jobs.publication_holds_one_active;
CREATE UNIQUE INDEX publication_holds_one_active ON jobs.publication_holds
    (job_id, (batch_id='automatic-age')) WHERE active;

-- 048 binds live and legacy evidence in job_date_basis. observed.go stores
-- the upper day for N days/weeks ago (observation minus N whole units).
CREATE OR REPLACE FUNCTION jobs.latest_posting_day(stamp timestamptz, seen timestamptz, fact jsonb)
RETURNS date LANGUAGE plpgsql STABLE PARALLEL SAFE SET search_path=pg_catalog AS $$
DECLARE
    kind text := coalesce(fact->>'kind','posted');
    src text := coalesce(fact->>'source',CASE WHEN stamp IS NOT NULL THEN 'legacy.posted_at' END);
    unit text := coalesce(fact->>'precision','unknown');
    value text := fact->>'date';
    approx boolean := coalesce(fact->>'approximate','false')='true';
    discovery date := (seen AT TIME ZONE 'Asia/Kolkata')::date;
    posted date := (stamp AT TIME ZONE 'Asia/Kolkata')::date;
BEGIN
    -- Publication.PROJECTION rejects edits, invalid evidence and late stamps.
    IF kind NOT IN ('posted','online_since') OR src IS NULL OR src='first_seen_at'
       OR length(btrim(src)) NOT BETWEEN 1 AND 256
       OR src ~* '(^|[._:/ -])(last[_ -]?)?(date[_ -]?)?(updated|modified|edit|edited)([_ -]?(at|on|date|time|gmt))?($|[.+:/ -])'
       OR posted>discovery OR (stamp>seen AND unit<>'day') THEN RETURN NULL; END IF;
    IF unit IN ('month','year') THEN
        IF stamp IS NOT NULL OR (NOT approx AND kind<>'posted') OR left(value,4)='0000'
           OR value>to_char(discovery,'YYYY-MM') THEN RETURN NULL; END IF;
        IF unit='year' AND value ~ '^[0-9]{4}$' THEN RETURN (value||'-12-31')::date; END IF;
        IF unit='month' AND value ~ '^[0-9]{4}-(0[1-9]|1[0-2])$' THEN
            RETURN ((value||'-01')::date + interval '1 month - 1 day')::date;
        END IF;
    ELSIF unit IN ('week','day') AND value ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$'
          AND pg_input_is_valid(value,'date') THEN
        IF value::date<=discovery AND (approx OR (unit='day' AND
             (kind='online_since' OR value::date=(stamp AT TIME ZONE 'UTC')::date))) THEN
            RETURN value::date;
        END IF;
    ELSIF NOT approx AND (unit='instant' OR (unit='unknown' AND kind='posted')) THEN
        RETURN posted;
    END IF;
    RETURN NULL;
END $$;

CREATE OR REPLACE FUNCTION jobs.posting_is_old(latest date, clock_at timestamptz)
RETURNS boolean LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
    SELECT coalesce(latest < (clock_at AT TIME ZONE 'Asia/Kolkata')::date - 365,false)
$$;

CREATE OR REPLACE VIEW jobs.posting_age AS
SELECT id,jobs.latest_posting_day(posted_at,first_seen_at,date_fact) AS latest,
       coalesce(date_fact->>'precision','unknown') AS precision
FROM jobs.job_date_basis;

-- NULL target is the clock sweep. Keep the single-ID plan keyed even after
-- repeated executions. Separate statements let 043 see each committed change
-- inside the transaction, including a still-active reviewer hold.
CREATE OR REPLACE FUNCTION jobs.sync_posting_age(target bigint) RETURNS bigint
LANGUAGE plpgsql SET search_path=pg_catalog SET plan_cache_mode=force_custom_plan AS $$
DECLARE
    enabled boolean;
    added bigint := 0;
    released bigint;
BEGIN
    SELECT age_enabled INTO STRICT enabled FROM jobs.publication_hold_state WHERE singleton;
    IF enabled THEN
        INSERT INTO jobs.publication_holds(job_id,batch_id,reason)
        SELECT id,'automatic-age','Posted over a year ago'
        FROM jobs.posting_age a
        WHERE (target IS NULL OR id=target)
          AND jobs.posting_is_old(latest,statement_timestamp())
          AND NOT EXISTS (SELECT FROM jobs.publication_holds h
                          WHERE h.job_id=a.id AND h.active AND h.batch_id='automatic-age');
        GET DIAGNOSTICS added = ROW_COUNT;
    END IF;
    UPDATE jobs.publication_holds h SET active=false,released_at=statement_timestamp()
    FROM jobs.posting_age a WHERE h.job_id=a.id AND h.active AND h.batch_id='automatic-age'
      AND (target IS NULL OR h.job_id=target)
      AND (NOT enabled OR NOT jobs.posting_is_old(latest,statement_timestamp()));
    GET DIAGNOSTICS released = ROW_COUNT;
    IF added+released>0 THEN
        UPDATE jobs.publication_hold_state SET revision=revision+1,changed_at=statement_timestamp()
        WHERE singleton;
    END IF;
    RETURN added+released;
END $$;
REVOKE ALL ON FUNCTION jobs.sync_posting_age(bigint) FROM PUBLIC;

-- Run after capture_legacy_job. Source-only evidence can independently
-- reclassify an inherited stamp. Never acquire the crawler lock in a trigger.
CREATE OR REPLACE FUNCTION jobs.check_posting_age() RETURNS trigger
LANGUAGE plpgsql SET search_path=pg_catalog AS $$
DECLARE
    target bigint;
BEGIN
    IF NOT (SELECT age_enabled FROM jobs.publication_hold_state WHERE singleton) THEN RETURN NULL; END IF;
    IF TG_TABLE_NAME='jobs' THEN
        target := NEW.id;
    ELSIF TG_OP='DELETE' THEN
        target := OLD.job_id;
    ELSE
        target := NEW.job_id;
    END IF;
    -- Avoid firing two statement-level matching triggers per unchanged
    -- decision, particularly on boards that refresh relative dates.
    IF EXISTS (SELECT FROM jobs.posting_age a WHERE a.id=target
        AND jobs.posting_is_old(a.latest,statement_timestamp()) <>
            EXISTS (SELECT FROM jobs.publication_holds h WHERE h.job_id=target
                    AND h.active AND h.batch_id='automatic-age')) THEN
        PERFORM jobs.sync_posting_age(target);
    END IF;
    RETURN NULL;
END $$;
REVOKE ALL ON FUNCTION jobs.check_posting_age() FROM PUBLIC;
CREATE OR REPLACE TRIGGER check_age_insert AFTER INSERT ON jobs.jobs FOR EACH ROW
WHEN (NEW.posted_at IS NOT NULL OR NEW.date_fact IS NOT NULL) EXECUTE FUNCTION jobs.check_posting_age();
CREATE OR REPLACE TRIGGER check_age_update AFTER UPDATE ON jobs.jobs FOR EACH ROW
WHEN ((OLD.posted_at,OLD.date_fact,OLD.company_id,OLD.first_seen_at) IS DISTINCT FROM
      (NEW.posted_at,NEW.date_fact,NEW.company_id,NEW.first_seen_at)) EXECUTE FUNCTION jobs.check_posting_age();
CREATE OR REPLACE TRIGGER check_age_legacy AFTER INSERT OR UPDATE OR DELETE ON jobs.legacy_job_dates
FOR EACH ROW EXECUTE FUNCTION jobs.check_posting_age();
REVOKE ALL ON FUNCTION jobs.latest_posting_day(timestamptz,timestamptz,jsonb),
    jobs.posting_is_old(date,timestamptz) FROM PUBLIC;
REVOKE ALL ON jobs.posting_age FROM PUBLIC;
