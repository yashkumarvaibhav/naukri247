-- Public predictions only. The 039 writer lock (247, 13) covers both vector
-- invalidation and role writes. Never wait for that lock inside a trigger.
SET LOCAL lock_timeout = '2s';
DO $migration$
BEGIN
    LOCK TABLE jobs.jobs IN SHARE ROW EXCLUSIVE MODE;

    CREATE TABLE jobs.job_roles (
        job_id bigint PRIMARY KEY REFERENCES jobs.job_vectors (job_id) ON DELETE CASCADE,
        labels text[],
        best text NOT NULL,
        gap double precision NOT NULL CHECK (gap >= 0),
        table_version text NOT NULL,
        job_level double precision CHECK (job_level BETWEEN 0 AND 4),
        CHECK ((labels IS NULL AND best = 'none') OR
               (labels IS NOT NULL AND cardinality(labels) BETWEEN 1 AND 2
                AND array_position(labels, NULL) IS NULL AND NOT ('none' = ANY(labels))
                AND best = labels[1]))
    );
    REVOKE ALL ON jobs.job_roles FROM PUBLIC;

    -- 039 clears vector on title or description_hash edits in the same transaction.
    -- Also forget predictions if an older writer replaces the embedding.
    CREATE FUNCTION jobs.clear_job_roles() RETURNS trigger
    LANGUAGE plpgsql SET search_path = pg_catalog AS $body$
    BEGIN
        DELETE FROM jobs.job_roles WHERE job_id = OLD.job_id;
        RETURN NULL;
    END;
    $body$;
    REVOKE ALL ON FUNCTION jobs.clear_job_roles() FROM PUBLIC;
    CREATE TRIGGER job_roles_vector_changed AFTER UPDATE ON jobs.job_vectors
    FOR EACH ROW WHEN (OLD.vector IS DISTINCT FROM NEW.vector OR OLD.model <> NEW.model
                       OR OLD.recipe <> NEW.recipe OR OLD.text_hash <> NEW.text_hash)
    EXECUTE FUNCTION jobs.clear_job_roles();

    -- Preserve 039's projection, security barrier and grants. The unique left join
    -- can be removed by the planner when a client does not request role_labels.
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
           hashtextextended(j.title, hashtextextended(encode(j.description_hash, 'hex'), 0)) AS text_version,
           r.labels AS role_labels, r.job_level
    FROM jobs.published_jobs AS p
    JOIN jobs.jobs AS j ON p.id = j.id
    LEFT JOIN jobs.job_roles AS r ON r.job_id = j.id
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
    RAISE EXCEPTION 'migration 040 changed nothing: jobs.jobs or jobs.published_matching_jobs was in use for 2 seconds, probably by a crawl. Run migrate again when no crawl is running'
        USING ERRCODE = 'lock_not_available';
END $migration$;
