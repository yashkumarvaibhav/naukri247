-- Replace in place to retain both views’ ownership and grants.
CREATE OR REPLACE VIEW jobs.published_jobs WITH (security_barrier = true) AS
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
       END AS fresher_tier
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
  AND NOT j.tech_unsure
  AND NOT EXISTS (
      SELECT 1 FROM jobs.publication_holds AS h
      WHERE h.job_id = j.id AND h.active
  );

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
       p.fresher_tier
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
