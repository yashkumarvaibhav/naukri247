-- 039: one text vector per job for matching by meaning. Public job data only.
-- revision rises with every write. Both writers (the trigger below and the job-vectors command)
-- hold the job-write lock (247, 13) while they take a number, so numbers appear in commit order.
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
    finished_at timestamptz NOT NULL,
    published_jobs integer NOT NULL,
    jobs_with_vector integer NOT NULL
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

CREATE VIEW jobs.published_job_vectors WITH (security_barrier = true) AS
SELECT job_id, model, recipe, revision, vector FROM jobs.job_vectors;

CREATE VIEW jobs.published_job_vector_state WITH (security_barrier = true) AS
SELECT model, recipe, finished_at, published_jobs, jobs_with_vector FROM jobs.job_vector_state;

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
