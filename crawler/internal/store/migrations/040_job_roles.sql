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
        lead double precision CHECK (lead > '-Infinity' AND lead < 'Infinity'),
        eligible_text boolean NOT NULL DEFAULT false,
        CHECK ((labels IS NULL AND best = 'none') OR
               (labels IS NOT NULL AND cardinality(labels) BETWEEN 1 AND 2
                AND array_position(labels, NULL) IS NULL AND NOT ('none' = ANY(labels))
                AND best = labels[1]))
    );
    REVOKE ALL ON jobs.job_roles FROM PUBLIC;

    ALTER TABLE jobs.job_vectors ADD COLUMN text_chars integer CHECK (text_chars >= 0);

    -- Searches must work even with an exclusive lock on job_vectors. Certify
    -- the text at prediction time. The FK and the invalidation trigger below
    -- remove this certificate on every change to any input of this check.
    CREATE FUNCTION jobs.check_role_text() RETURNS trigger
    LANGUAGE plpgsql SET search_path = pg_catalog AS $body$
    BEGIN
        NEW.eligible_text := false;
        IF NEW.lead >= 0.2 AND NEW.labels IS NOT NULL THEN
            NEW.eligible_text := EXISTS (
                SELECT 1 FROM jobs.job_vectors v JOIN jobs.jobs j ON j.id=v.job_id
                WHERE v.job_id=NEW.job_id AND v.model='BAAI/bge-small-en-v1.5' AND v.recipe='r1'
                  AND v.vector IS NOT NULL AND v.text_chars >= 200
                  AND v.text_hash=jobs.job_text_hash(j.title,j.description_hash)
            );
        END IF;
        RETURN NEW;
    END;
    $body$;
    REVOKE ALL ON FUNCTION jobs.check_role_text() FROM PUBLIC;
    CREATE TRIGGER check_role_text BEFORE INSERT OR UPDATE ON jobs.job_roles
    FOR EACH ROW EXECUTE FUNCTION jobs.check_role_text();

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
                       OR OLD.recipe <> NEW.recipe OR OLD.text_hash <> NEW.text_hash
                       OR OLD.text_chars IS DISTINCT FROM NEW.text_chars)
    EXECUTE FUNCTION jobs.clear_job_roles();

    CREATE TABLE jobs.hidden_tech (
        singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
        enabled boolean NOT NULL DEFAULT false
    );
    INSERT INTO jobs.hidden_tech DEFAULT VALUES;

    -- 037 without the unsure veto. Only the crawler may read this intermediate view.
    CREATE VIEW jobs.publication_candidates AS
    SELECT p.*,
           CASE WHEN j.work_mode IN ('onsite', 'hybrid', 'remote')
                     AND j.details #>> '{work_mode,value}' = j.work_mode
                     AND j.details #>> '{work_mode,source}' IN ('api', 'rules')
                     AND j.details #>> '{work_mode,confidence}' IN ('high', 'medium')
               THEN j.work_mode END AS published_work_mode,
           (j.details #>> '{work_mode,source}') IS NOT DISTINCT FROM 'rules'
               AS work_mode_from_description,
           COALESCE(j.fresher_friendly, false) AS fresher_friendly,
           CASE WHEN j.fresher_friendly
                     AND j.details #>> '{fresher_friendly_reason,value}' IN (
                         'low_experience_minimum', 'internship', 'early_career_title',
                         'entry_level_eligibility', 'freshers_can_apply', 'graduate_eligibility',
                         'eligible_batch', 'apprenticeship', 'no_experience_required'
                     )
               THEN j.details #>> '{fresher_friendly_reason,value}' END AS fresher_reason,
           checked.last_seen_at AS last_checked_at,
           CASE WHEN j.fresher_friendly THEN
               CASE j.details #>> '{fresher_friendly_reason,value}'
                   WHEN 'early_career_title' THEN
                       CASE WHEN p.title !~* '\m(junior|jr)\M' THEN 'fresher'
                            WHEN minimum.months = 0 AND p.employer_numeric_experience THEN 'fresher'
                            WHEN minimum.months IS NULL OR minimum.months <= 12 THEN 'early_career' END
                   WHEN 'low_experience_minimum' THEN
                       CASE WHEN minimum.months = 0 THEN 'fresher'
                            WHEN minimum.months BETWEEN 1 AND 12 THEN 'early_career' END
                   WHEN 'internship' THEN 'fresher'
                   WHEN 'apprenticeship' THEN 'fresher'
                   WHEN 'no_experience_required' THEN 'fresher'
                   WHEN 'freshers_can_apply' THEN 'fresher'
                   WHEN 'graduate_eligibility' THEN 'fresher'
                   WHEN 'entry_level_eligibility' THEN 'fresher'
                   WHEN 'eligible_batch' THEN 'fresher'
               END
           END AS fresher_tier, j.tech_unsure, j.apply_by, j.seniority
    FROM jobs.published_jobs_facts AS p
    JOIN jobs.jobs AS j ON j.id = p.id
    CROSS JOIN LATERAL (
        SELECT COALESCE(p.experience_months_min, p.experience_min::integer * 12) AS months
    ) AS minimum
    CROSS JOIN (SELECT EXISTS (SELECT 1 FROM jobs.last_checked_backfill) AS complete) AS backfill
    LEFT JOIN LATERAL (
        SELECT s.last_seen_at
        FROM jobs.job_sources AS s
        JOIN jobs.boards AS b ON b.id = s.board_id
        WHERE backfill.complete AND s.job_id = j.id
          AND s.last_seen_at >= (((statement_timestamp() AT TIME ZONE 'Asia/Kolkata')::date
                                  - CASE WHEN b.platform = 'workday' THEN 14 ELSE 7 END)::timestamp
                                 AT TIME ZONE 'Asia/Kolkata')
        ORDER BY s.last_seen_at DESC
        LIMIT 1
    ) AS checked ON true
    WHERE (NOT backfill.complete OR checked.last_seen_at IS NOT NULL)
      AND NOT EXISTS (
          SELECT 1 FROM jobs.publication_holds AS h
          WHERE h.job_id = j.id AND h.active
      );

    -- Shared by preview and publication. No read of the embedding table.
    CREATE VIEW jobs.hidden_tech_picks AS
    SELECT j.id, r.labels, r.lead,
           array_remove(ARRAY[
             CASE WHEN r.labels && ARRAY['software_general','backend','frontend','full_stack',
                 'mobile','ai_ml','data_science','data_engineering','data_analytics','devops_cloud',
                 'qa_test','security','it_systems','product_management','ui_ux','technical_program',
                 'engineering_management','solutions_architecture','devrel_techwriting','embedded_firmware']
                  THEN 'software_it' END,
             CASE WHEN r.labels && ARRAY['hardware_general','asic_digital_design','design_verification',
                 'physical_design','dft','analog_mixed_signal','post_silicon_validation','fpga',
                 'embedded_firmware','board_hardware','semiconductor_process','cad_eda']
                  THEN 'hardware_electronics' END
           ], NULL) AS domains
    FROM jobs.jobs j
    JOIN jobs.job_roles r ON r.job_id = j.id
    WHERE j.tech_unsure AND (j.apply_by IS NULL OR j.apply_by >= (statement_timestamp() AT TIME ZONE 'Asia/Kolkata')::date)
      AND r.eligible_text AND r.labels IS NOT NULL AND r.best <> 'none' AND r.lead >= 0.2;

    REVOKE ALL ON jobs.hidden_tech, jobs.publication_candidates, jobs.hidden_tech_picks FROM PUBLIC;

    -- CASE leaves ordinary reads on the original path. The singleton is an
    -- uncorrelated initplan. Probe picks by primary key only for unsure jobs.
    CREATE OR REPLACE VIEW jobs.published_jobs WITH (security_barrier = true) AS
    SELECT p.id, p.title, p.company,
           CASE WHEN p.tech_unsure THEN (SELECT h.domains FROM jobs.hidden_tech_picks h WHERE h.id=p.id)
                ELSE p.domains END AS domains,
           p.locations, p.experience_min, p.experience_max, p.job_type, p.posted_at, p.listed_at,
           p.apply_url, p.description, p.pay_min, p.pay_max, p.pay_unit, p.pay_basis,
           p.stipend_min, p.stipend_max, p.stipend_unit, p.foreign_pay,
           p.suggested_min, p.suggested_max, p.suggested_label, p.employer_numeric_experience,
           p.experience_months_min, p.experience_months_max, p.published_work_mode,
           p.work_mode_from_description, p.fresher_friendly, p.fresher_reason,
           p.last_checked_at, p.fresher_tier, p.tech_unsure AS resolved_tech
    FROM jobs.publication_candidates p
    WHERE CASE WHEN NOT p.tech_unsure THEN true
               WHEN (SELECT enabled FROM jobs.hidden_tech) THEN
                   (SELECT cardinality(h.domains) > 0 FROM jobs.hidden_tech_picks h WHERE h.id=p.id)
               ELSE false END;

    -- Only the private fence needs the set digest. It catches read-time
    -- expiry and moderation even when no crawler transaction advances revision.
    CREATE OR REPLACE VIEW jobs.published_hold_revision WITH (security_barrier = true) AS
    SELECT revision, CASE WHEN (SELECT enabled FROM jobs.hidden_tech) THEN (
        SELECT encode(sha256(convert_to(string_agg(id::text || domains::text, ',' ORDER BY id), 'UTF8')), 'hex')
        FROM jobs.published_jobs WHERE resolved_tech
    ) END AS resolved_digest
    FROM jobs.publication_hold_state;

    -- Invalidation can run inside an old crawler. Fence changes are atomic
    -- with role removal, including a cascading canonical deletion.
    CREATE FUNCTION jobs.fence_removed_pick() RETURNS trigger
    LANGUAGE plpgsql SET search_path = pg_catalog AS $body$
    BEGIN
        IF (SELECT enabled FROM jobs.hidden_tech)
           AND NOT EXISTS (SELECT 1 FROM jobs.jobs WHERE id=OLD.job_id AND NOT tech_unsure) THEN
            UPDATE jobs.publication_hold_state SET revision=revision+1, changed_at=now();
        END IF;
        RETURN NULL;
    END;
    $body$;
    REVOKE ALL ON FUNCTION jobs.fence_removed_pick() FROM PUBLIC;
    CREATE TRIGGER removed_pick AFTER DELETE ON jobs.job_roles
    FOR EACH ROW WHEN (OLD.lead >= 0.2 AND OLD.labels IS NOT NULL)
    EXECUTE FUNCTION jobs.fence_removed_pick();

    CREATE OR REPLACE VIEW jobs.catalog_admin_jobs WITH (security_barrier = true) AS
    SELECT j.id,
           j.title,
           c.name AS company,
           c.domain AS company_domain,
           j.apply_url AS source_apply_url,
           (m.hidden IS TRUE) AS hidden,
           m.reason AS moderation_reason,
           m.changed_at AS moderation_at,
           o.url AS override_url,
           o.evidence_url AS override_evidence_url,
           COALESCE(o.needs_review, false) AS override_needs_review,
           o.source_apply_url AS override_source_apply_url,
           (
             SELECT b.id
             FROM jobs.job_sources s
             JOIN jobs.boards b ON b.id = s.board_id
             WHERE s.job_id = j.id
             ORDER BY s.id
             LIMIT 1
           ) AS board_id,
           (
             SELECT b.platform
             FROM jobs.job_sources s
             JOIN jobs.boards b ON b.id = s.board_id
             WHERE s.job_id = j.id
             ORDER BY s.id
             LIMIT 1
           ) AS board_platform,
           (
             EXISTS (SELECT 1 FROM jobs.job_sources s WHERE s.job_id = j.id)
             AND NOT EXISTS (
               SELECT 1
               FROM jobs.job_sources s
               LEFT JOIN jobs.board_quarantine q
                 ON q.board_id = s.board_id AND q.active
               WHERE s.job_id = j.id AND q.board_id IS NULL
             )
           ) AS quarantined,
           CASE WHEN p.id IS NULL THEN 'unpublished'
                WHEN j.tech_unsure THEN 'role_table' ELSE 'rules' END AS publication_reason,
           CASE WHEN p.id IS NOT NULL AND j.tech_unsure THEN r.lead END AS publication_lead,
           CASE WHEN p.id IS NOT NULL AND j.tech_unsure THEN array_to_string(r.labels, ', ') END AS publication_roles
    FROM jobs.jobs j
    JOIN jobs.companies c ON c.id = j.company_id
    LEFT JOIN jobs.job_moderation m ON m.job_id = j.id
    LEFT JOIN jobs.apply_link_overrides o ON o.job_id = j.id
    LEFT JOIN jobs.published_jobs p ON p.id = j.id
    LEFT JOIN jobs.job_roles r ON r.job_id = j.id
    WHERE j.domains && ARRAY['software_it', 'hardware_electronics']::text[]
      AND (
        'IN' = ANY (j.country_codes)
        OR j.remote_scope IN ('india', 'apac', 'worldwide')
        OR j.location_unknown
      );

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
           CASE WHEN p.resolved_tech THEN (SELECT h.labels FROM jobs.hidden_tech_picks h WHERE h.id=p.id)
                ELSE j.subdomains END AS subdomains, j.fresher_friendly,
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
           r.labels AS role_labels, r.job_level, p.resolved_tech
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
