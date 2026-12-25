-- 039: one text vector per job for matching by meaning. Public job data only.
--
-- RULE FOR EVERY WRITER. Whoever changes title or description_hash in jobs.jobs, or writes a
-- vector, first takes the job-write lock in the same transaction:
--     SELECT pg_advisory_xact_lock(247, 13)
-- Both take a number from job_vector_revision, and the API reads only numbers above the highest
-- one it knows. PostgreSQL frees the lock after the commit, so numbers appear in commit order and
-- none is missed. The trigger does not take the lock itself: it runs after the row is locked, and
-- waiting there could stop a crawl. A writer without the lock can delay a new vector until the
-- API's daily reload. It cannot cause a wrong score: the view below shows a vector only while its
-- text_hash is the one of the current text, and the API compares text_version for every job.
-- TestEveryWriterOfJobTextTakesTheLock lists the writers.

-- Creating the foreign key and the trigger needs a moment without writers, replacing the view one
-- without readers. Give up soon instead of making everyone queue behind this migration.
SET LOCAL lock_timeout = '2s';
DO $migration$
BEGIN
    LOCK TABLE jobs.jobs IN SHARE ROW EXCLUSIVE MODE;

    -- As in 037, plus text_version: the same number as long as title and text stay the same.
    -- Compare it only with the one in jobs.published_job_vectors, never store it.
    CREATE OR REPLACE VIEW jobs.published_matching_jobs WITH (security_barrier = true) AS
    SELECT p.id, p.title, p.company, p.domains, p.locations, p.job_type, p.posted_at, p.listed_at,
           CASE WHEN NOT exp.ambiguous AND p.experience_min BETWEEN 0 AND 60
                THEN p.experience_min END AS experience_min,
           CASE WHEN NOT exp.ambiguous AND p.experience_max BETWEEN 0 AND 60
                THEN p.experience_max END AS experience_max,
           p.pay_min, p.pay_max, p.pay_unit, p.pay_basis,
           p.stipend_min, p.stipend_max, p.stipend_unit,
           CASE p.pay_unit WHEN 'INR/year' THEN p.pay_min::bigint
                           WHEN 'INR/month' THEN p.pay_min::bigint * 12 END AS salary_min_inr,
           p.published_work_mode, j.remote_scope, j.first_seen_at,
           j.subdomains, j.fresher_friendly,
           j.seniority,
           CASE WHEN j.details #>> '{seniority,value}' = j.seniority
                 AND j.details #>> '{seniority,confidence}' IN ('high', 'medium')
                THEN j.details #>> '{seniority,confidence}' END AS seniority_confidence,
           ARRAY(SELECT value #>> '{}' FROM jsonb_array_elements(f.required) AS item(value)
                 WHERE jsonb_typeof(value) = 'string' AND length(value #>> '{}') BETWEEN 1 AND 160
                 LIMIT 200) AS skills_required,
           ARRAY(SELECT value #>> '{}' FROM jsonb_array_elements(f.preferred) AS item(value)
                 WHERE jsonb_typeof(value) = 'string' AND length(value #>> '{}') BETWEEN 1 AND 160
                 LIMIT 200) AS skills_preferred,
           CASE j.education_level WHEN 'diploma' THEN 1 WHEN 'bachelor''s' THEN 2
                                  WHEN 'master''s' THEN 3 WHEN 'phd' THEN 4 END AS education_rank,
           (j.details #> '{equivalent_experience,value}') IS NOT DISTINCT FROM 'true'::jsonb
               AS equivalent_experience,
           ARRAY(SELECT lower(value #>> '{}') FROM jsonb_array_elements(f.fields) AS item(value)
                 WHERE jsonb_typeof(value) = 'string'
                   AND lower(value #>> '{}') IN ('cs', 'it', 'ece', 'ee', 'mca', 'any degree', 'any engineering')
                 LIMIT 20) AS education_fields,
           j.batch_years,
           j.min_cgpa,
           CASE WHEN jsonb_typeof(j.details #> '{min_percent,value}') = 'string'
                  AND j.details #>> '{min_percent,value}' ~ '^[0-9]{1,3}(\.[0-9]{1,8})?$'
                THEN (j.details #>> '{min_percent,value}')::numeric END AS min_percent,
           p.suggested_min, p.suggested_max, p.suggested_label,
           CASE WHEN p.suggested_min IS NOT NULL THEN left(j.details #>> '{suggested_experience,cohort}', 20)
                END AS suggested_cohort,
           CASE WHEN p.suggested_min IS NOT NULL THEN left(j.details #>> '{suggested_experience,method}', 60)
                END AS suggested_method,
           CASE WHEN p.suggested_min IS NOT NULL
                  AND jsonb_typeof(j.details #> '{suggested_experience,evidence_date}') = 'string'
                  AND length(j.details #>> '{suggested_experience,evidence_date}') = 10
                THEN j.details #>> '{suggested_experience,evidence_date}' END AS suggested_evidence_date,
           CASE WHEN p.suggested_min IS NOT NULL AND jsonb_typeof(j.details #> '{suggested_experience,evidence_employers}') = 'number'
                  AND j.details #>> '{suggested_experience,evidence_employers}' ~ '^[0-9]{1,6}$'
                THEN (j.details #>> '{suggested_experience,evidence_employers}')::integer END AS suggested_employers,
           CASE WHEN p.suggested_min IS NOT NULL AND jsonb_typeof(j.details #> '{suggested_experience,evidence_posts}') = 'number'
                  AND j.details #>> '{suggested_experience,evidence_posts}' ~ '^[0-9]{1,6}$'
                THEN (j.details #>> '{suggested_experience,evidence_posts}')::integer END AS suggested_posts,
           p.fresher_tier,
           hashtextextended(j.title, hashtextextended(encode(j.description_hash, 'hex'), 0)) AS text_version
    FROM jobs.published_jobs AS p
    JOIN jobs.jobs AS j ON p.id = j.id
    CROSS JOIN LATERAL (
        SELECT NOT p.employer_numeric_experience
           AND (p.experience_min IS NOT DISTINCT FROM 0)
           AND (p.experience_max IS NOT DISTINCT FROM 1) AS ambiguous
    ) AS exp
    CROSS JOIN LATERAL (
        SELECT CASE WHEN jsonb_typeof(j.details #> '{skills_required,value}') = 'array'
                    THEN j.details #> '{skills_required,value}' ELSE '[]'::jsonb END AS required,
               CASE WHEN jsonb_typeof(j.details #> '{skills_preferred,value}') = 'array'
                    THEN j.details #> '{skills_preferred,value}' ELSE '[]'::jsonb END AS preferred,
               CASE WHEN jsonb_typeof(j.details #> '{education_fields,value}') = 'array'
                    THEN j.details #> '{education_fields,value}' ELSE '[]'::jsonb END AS fields
    ) AS f
    WHERE j.apply_by IS NULL OR j.apply_by >= (statement_timestamp() AT TIME ZONE 'Asia/Kolkata')::date;
EXCEPTION WHEN lock_not_available THEN
    RAISE EXCEPTION 'migration 039 changed nothing: jobs.jobs or jobs.published_matching_jobs was in use for 2 seconds, probably by a crawl. Run migrate again when no crawl is running'
        USING ERRCODE = 'lock_not_available';
END $migration$;

CREATE SEQUENCE jobs.job_vector_revision;

CREATE TABLE jobs.job_vectors (
    job_id bigint PRIMARY KEY REFERENCES jobs.jobs (id) ON DELETE CASCADE,
    model text NOT NULL,
    recipe text NOT NULL,
    text_hash bytea NOT NULL,
    vector bytea CHECK (octet_length(vector) = 384),
    revision bigint NOT NULL DEFAULT nextval('jobs.job_vector_revision')
);

CREATE UNIQUE INDEX job_vectors_revision ON jobs.job_vectors (revision);

CREATE TABLE jobs.job_vector_state (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    model text NOT NULL,
    recipe text NOT NULL,
    -- A first limited pass can finish levels before any full vector run.
    finished_at timestamptz,
    published_jobs integer NOT NULL,
    jobs_with_vector integer NOT NULL,
    levels_finished_at timestamptz,
    level_published_jobs integer,
    jobs_with_level integer
);

-- What the vector was made from. description_hash already is the SHA-256 of the stored text.
CREATE FUNCTION jobs.job_text_hash(title text, description_hash bytea) RETURNS bytea
LANGUAGE sql STABLE SET search_path = pg_catalog AS $$
    SELECT sha256(convert_to(title, 'UTF8') || '\x00'::bytea || description_hash);
$$;

-- A changed text loses its vector in the same transaction. The row stays, so readers that ask
-- for higher revisions learn about it.
CREATE FUNCTION jobs.clear_job_vector() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    UPDATE jobs.job_vectors
    SET vector = NULL, revision = nextval('jobs.job_vector_revision')
    WHERE job_id = NEW.id AND vector IS NOT NULL;
    RETURN NULL;
END;
$$;

CREATE TRIGGER job_vector_text_changed AFTER UPDATE OF title, description_hash ON jobs.jobs
FOR EACH ROW
WHEN (OLD.title IS DISTINCT FROM NEW.title
      OR OLD.description_hash IS DISTINCT FROM NEW.description_hash)
EXECUTE FUNCTION jobs.clear_job_vector();

-- The bytes only for jobs the site shows, and only while they belong to the current text (the hash
-- is written out because the API may not call job_text_hash). A hidden job keeps its row, so a text
-- that changes in the meantime is still announced by a higher revision.
CREATE VIEW jobs.published_job_vectors WITH (security_barrier = true) AS
SELECT v.job_id, v.model, v.recipe, v.revision,
       CASE WHEN v.text_hash = sha256(convert_to(j.title, 'UTF8') || '\x00'::bytea || j.description_hash)
             AND EXISTS (SELECT 1 FROM jobs.published_matching_jobs AS p WHERE p.id = v.job_id)
            THEN v.vector END AS vector,
       hashtextextended(j.title, hashtextextended(encode(j.description_hash, 'hex'), 0)) AS text_version
FROM jobs.job_vectors AS v JOIN jobs.jobs AS j ON j.id = v.job_id;

CREATE VIEW jobs.published_job_vector_state WITH (security_barrier = true) AS
SELECT model, recipe, finished_at, published_jobs, jobs_with_vector,
       levels_finished_at, level_published_jobs, jobs_with_level
FROM jobs.job_vector_state;

REVOKE ALL ON SEQUENCE jobs.job_vector_revision FROM PUBLIC;
REVOKE ALL ON FUNCTION jobs.job_text_hash(text, bytea), jobs.clear_job_vector() FROM PUBLIC;
REVOKE ALL ON jobs.job_vectors, jobs.job_vector_state, jobs.published_job_vectors,
    jobs.published_job_vector_state FROM PUBLIC;
DO $$
BEGIN
    IF to_regrole('naukri247_api') IS NOT NULL THEN
        GRANT SELECT ON jobs.published_job_vectors, jobs.published_job_vector_state TO naukri247_api;
    END IF;
END $$;
