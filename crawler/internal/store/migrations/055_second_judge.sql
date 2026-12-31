SET LOCAL lock_timeout = '2s';
DO $$ BEGIN
    IF NOT EXISTS (SELECT FROM pg_attribute WHERE attrelid='jobs.publication_hold_state'::regclass
                   AND attname='judge_enabled' AND NOT attisdropped)
       AND EXISTS (SELECT FROM jobs.publication_holds WHERE batch_id='automatic-judge') THEN
        RAISE EXCEPTION 'automatic-judge batch already exists';
    END IF;
END $$;
ALTER TABLE jobs.publication_hold_state ADD COLUMN IF NOT EXISTS judge_enabled boolean NOT NULL DEFAULT false;
DROP INDEX jobs.publication_holds_one_active;
CREATE UNIQUE INDEX publication_holds_one_active ON jobs.publication_holds
    (job_id, (batch_id='automatic-age'), (batch_id='automatic-judge')) WHERE active;

ALTER TABLE jobs.job_roles ADD COLUMN IF NOT EXISTS judge_body double precision;

-- A missing calibration always leaves the job alone. Bind lines to the exact
-- fitted bytes so a writer using a different table cannot silently apply them.
CREATE TABLE IF NOT EXISTS jobs.judge_lines (
    table_version text NOT NULL,
    reason text NOT NULL,
    enter_at double precision NOT NULL,
    retain_at double precision NOT NULL CHECK (retain_at < 0 AND retain_at >= enter_at),
    max_body double precision NOT NULL,
    PRIMARY KEY (table_version,reason)
);
REVOKE ALL ON jobs.judge_lines FROM PUBLIC;

-- The body lead is 0.01 + logit/10. See docs/reports/second-judge.md.
INSERT INTO jobs.judge_lines(table_version,reason,enter_at,retain_at,max_body)
SELECT 'f6d330ad299076ff7e0e8fe7860b63929944239f1bdc673ab33ce0d952f0aecd', lines.*
FROM (VALUES ('jd_role',-0.40,-0.39,-0.04), ('title_role:strong',-0.50,-0.49,0.06)) AS lines
ON CONFLICT DO NOTHING;

CREATE OR REPLACE VIEW jobs.judge_candidates AS
SELECT j.id, l.reason, r.lead, r.lead <= l.enter_at AS entering
FROM jobs.job_roles r
JOIN jobs.jobs j ON j.id=r.job_id
JOIN jobs.job_vectors v ON v.job_id=j.id
JOIN jobs.judge_lines l ON l.table_version=r.table_version AND l.reason=CASE
    WHEN j.details #>> '{role_evidence,reason}'='title_role'
        THEN 'title_role:' || (j.details #>> '{role_evidence,evidence_strength}')
    ELSE coalesce(nullif(j.details #>> '{role_evidence,reason}',''),'missing') END
WHERE NOT j.tech_unsure AND r.best='none' AND r.lead <= l.retain_at
  AND r.judge_body <= l.max_body
  AND v.model='BAAI/bge-small-en-v1.5' AND v.recipe='r1'
  AND v.vector IS NOT NULL AND v.text_chars>=200 AND octet_length(j.description)>0
  AND v.text_hash=jobs.job_text_hash(j.title,j.description_hash);
REVOKE ALL ON jobs.judge_candidates FROM PUBLIC;

CREATE OR REPLACE FUNCTION jobs.sync_judge(target bigint) RETURNS bigint
LANGUAGE plpgsql SET search_path=pg_catalog SET plan_cache_mode=force_custom_plan AS $$
DECLARE
    enabled boolean;
    added bigint := 0;
    released bigint;
BEGIN
    SELECT judge_enabled INTO STRICT enabled FROM jobs.publication_hold_state WHERE singleton;
    IF enabled THEN
        INSERT INTO jobs.publication_holds(job_id,batch_id,reason)
        SELECT id,'automatic-judge','Role model none ('||c.reason||')'
        FROM jobs.judge_candidates c
        WHERE (target IS NULL OR id=target) AND entering
          AND NOT EXISTS (SELECT FROM jobs.publication_holds h
                          WHERE h.job_id=c.id AND h.active AND h.batch_id='automatic-judge');
        GET DIAGNOSTICS added = ROW_COUNT;
    END IF;
    WITH back AS (
        UPDATE jobs.publication_holds h SET active=false,released_at=statement_timestamp()
        WHERE h.active AND h.batch_id='automatic-judge' AND (target IS NULL OR h.job_id=target)
          AND (NOT enabled OR NOT EXISTS (SELECT FROM jobs.judge_candidates c WHERE c.id=h.job_id))
        RETURNING job_id
    ), announce AS (
        UPDATE jobs.job_vectors v SET revision=nextval('jobs.job_vector_revision')
        FROM back WHERE v.job_id=back.job_id AND v.vector IS NOT NULL
    ) SELECT count(*) INTO released FROM back;
    IF added+released>0 THEN
        UPDATE jobs.publication_hold_state SET revision=revision+1,changed_at=statement_timestamp()
        WHERE singleton;
    END IF;
    RETURN added+released;
END $$;
REVOKE ALL ON FUNCTION jobs.sync_judge(bigint) FROM PUBLIC;

CREATE OR REPLACE FUNCTION jobs.check_judge() RETURNS trigger
LANGUAGE plpgsql SET search_path=pg_catalog AS $$
DECLARE
    target bigint;
    held boolean;
BEGIN
    IF NOT (SELECT judge_enabled FROM jobs.publication_hold_state WHERE singleton) THEN RETURN NULL; END IF;
    IF TG_TABLE_NAME='jobs' THEN target := NEW.id;
    ELSIF TG_OP='DELETE' THEN target := OLD.job_id;
    ELSE target := NEW.job_id;
    END IF;
    SELECT EXISTS (SELECT FROM jobs.publication_holds WHERE job_id=target AND active
                   AND batch_id='automatic-judge') INTO held;
    IF held <> EXISTS (SELECT FROM jobs.judge_candidates WHERE id=target AND (held OR entering)) THEN
        PERFORM jobs.sync_judge(target);
    END IF;
    RETURN NULL;
END $$;
REVOKE ALL ON FUNCTION jobs.check_judge() FROM PUBLIC;
-- Avoid invoking PL/pgSQL on the bulk of the 40K refresh.
CREATE OR REPLACE TRIGGER judge_insert AFTER INSERT ON jobs.job_roles
FOR EACH ROW WHEN (NEW.judge_body IS NOT NULL) EXECUTE FUNCTION jobs.check_judge();
CREATE OR REPLACE TRIGGER judge_update AFTER UPDATE ON jobs.job_roles
FOR EACH ROW WHEN (OLD.judge_body IS NOT NULL OR NEW.judge_body IS NOT NULL)
EXECUTE FUNCTION jobs.check_judge();
CREATE OR REPLACE TRIGGER judge_delete AFTER DELETE ON jobs.job_roles
FOR EACH ROW WHEN (OLD.judge_body IS NOT NULL) EXECUTE FUNCTION jobs.check_judge();
CREATE OR REPLACE TRIGGER judge_evidence AFTER UPDATE ON jobs.jobs FOR EACH ROW
WHEN (OLD.tech_unsure IS DISTINCT FROM NEW.tech_unsure OR
      OLD.details->'role_evidence' IS DISTINCT FROM NEW.details->'role_evidence' OR
      (OLD.description IS NULL) <> (NEW.description IS NULL))
EXECUTE FUNCTION jobs.check_judge();
