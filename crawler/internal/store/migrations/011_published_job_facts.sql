-- 011: typed experience and pay projection on jobs.published_jobs (D-077, 03f).
-- Migration 010 belongs to Keka/Zoho and is not used here.
-- The API login still has only SELECT on this view. details stays on jobs.jobs.
-- Pay requires agreement between the column and the archive, and an explicit unit.
-- Title text is never read. Suggested years stay out of experience_min / experience_max.

CREATE OR REPLACE VIEW jobs.published_jobs WITH (security_barrier = true) AS
WITH src AS (
    SELECT j.id,
           j.title,
           c.name AS company,
           j.domains,
           j.locations,
           j.experience_min,
           j.experience_max,
           j.job_type,
           j.posted_at,
           COALESCE(j.posted_at, j.first_seen_at) AS listed_at,
           j.apply_url,
           j.description,
           j.salary_min,
           j.salary_max,
           j.salary_currency,
           j.salary_period,
           j.stipend_min,
           j.stipend_max,
           j.details -> 'salary_min' IS NULL AS sal_min_missing,
           j.details -> 'salary_max' IS NULL AS sal_max_missing,
           j.details #> '{salary_min,value}' AS sal_min_value,
           j.details #>> '{salary_min,source}' AS sal_min_source,
           j.details #>> '{salary_min,confidence}' AS sal_min_confidence,
           j.details #> '{salary_max,value}' AS sal_max_value,
           j.details #>> '{salary_max,source}' AS sal_max_source,
           j.details #>> '{salary_max,confidence}' AS sal_max_confidence,
           j.details #>> '{pay_basis,value}' AS basis_value,
           j.details #>> '{pay_basis,source}' AS basis_source,
           j.details #>> '{pay_basis,confidence}' AS basis_confidence,
           j.details -> 'stipend_min' IS NULL AS stip_min_missing,
           j.details -> 'stipend_max' IS NULL AS stip_max_missing,
           j.details #> '{stipend_min,value}' AS stip_min_value,
           j.details #>> '{stipend_min,source}' AS stip_min_source,
           j.details #>> '{stipend_min,confidence}' AS stip_min_confidence,
           j.details #> '{stipend_max,value}' AS stip_max_value,
           j.details #>> '{stipend_max,source}' AS stip_max_source,
           j.details #>> '{stipend_max,confidence}' AS stip_max_confidence,
           j.details #>> '{foreign_pay_range,value}' AS foreign_value,
           jsonb_typeof(j.details #> '{foreign_pay_range,value}') AS foreign_type,
           j.details #>> '{foreign_pay_range,source}' AS foreign_source,
           j.details #>> '{foreign_pay_range,confidence}' AS foreign_confidence,
           j.details #> '{suggested_experience,min_years}' AS sug_min,
           j.details #> '{suggested_experience,max_years}' AS sug_max,
           j.details #>> '{suggested_experience,label}' AS sug_label,
           j.details #>> '{suggested_experience,source}' AS sug_source,
           j.details #>> '{suggested_experience,confidence}' AS sug_confidence,
           (j.details -> 'employer_numeric_experience') IS NOT DISTINCT FROM 'true'::jsonb
               AS employer_numeric_experience,
           (j.details -> 'exp_min' IS NULL AND j.details -> 'exp_max' IS NULL) AS no_archived_years,
           j.details -> 'exp_months_min' AS months_min_fact,
           j.details -> 'exp_months_max' AS months_max_fact
    FROM jobs.jobs AS j
    JOIN jobs.companies AS c ON c.id = j.company_id
    WHERE j.domains && ARRAY['software_it', 'hardware_electronics']::text[]
      AND ('IN' = ANY (j.country_codes)
           OR j.remote_scope IN ('india', 'apac', 'worldwide')
           OR j.location_unknown)
),
checked AS (
    -- Pay validates against the canonical JSON number for a bounded column.
    -- Comparisons and casts elsewhere in the view use only validated values.
    SELECT src.*,
           (
               salary_currency = 'INR'
               AND salary_period IN ('year', 'month')
               AND salary_min IS NOT NULL
               AND salary_min BETWEEN 0 AND 1000000000
               AND jsonb_typeof(sal_min_value) = 'number'
               AND sal_min_value::text = salary_min::text
               AND sal_min_source IN ('api', 'rules')
               AND sal_min_confidence IN ('high', 'medium')
           ) AS sal_min_ok,
           (
               salary_currency = 'INR'
               AND salary_period IN ('year', 'month')
               AND salary_max IS NOT NULL
               AND salary_max BETWEEN 0 AND 1000000000
               AND jsonb_typeof(sal_max_value) = 'number'
               AND sal_max_value::text = salary_max::text
               AND sal_max_source IN ('api', 'rules')
               AND sal_max_confidence IN ('high', 'medium')
           ) AS sal_max_ok,
           (salary_min IS NULL AND sal_min_missing) AS sal_min_absent,
           (salary_max IS NULL AND sal_max_missing) AS sal_max_absent,
           (
               stipend_min IS NOT NULL
               AND stipend_min BETWEEN 0 AND 1000000000
               AND jsonb_typeof(stip_min_value) = 'number'
               AND stip_min_value::text = stipend_min::text
               AND stip_min_source IN ('api', 'rules')
               AND stip_min_confidence IN ('high', 'medium')
           ) AS stip_min_ok,
           (
               stipend_max IS NOT NULL
               AND stipend_max BETWEEN 0 AND 1000000000
               AND jsonb_typeof(stip_max_value) = 'number'
               AND stip_max_value::text = stipend_max::text
               AND stip_max_source IN ('api', 'rules')
               AND stip_max_confidence IN ('high', 'medium')
           ) AS stip_max_ok,
           (stipend_min IS NULL AND stip_min_missing) AS stip_min_absent,
           (stipend_max IS NULL AND stip_max_missing) AS stip_max_absent,
           CASE WHEN jsonb_typeof(sug_min) = 'number' AND sug_min::text ~ '^(?:[0-9]|[1-5][0-9]|60)$'
                THEN sug_min::text::smallint END AS sug_min_years,
           CASE WHEN jsonb_typeof(sug_max) = 'number' AND sug_max::text ~ '^(?:[0-9]|[1-5][0-9]|60)$'
                THEN sug_max::text::smallint END AS sug_max_years,
           CASE WHEN months_min_fact ->> 'source' IN ('api', 'rules')
                  AND months_min_fact ->> 'confidence' IN ('high', 'medium')
                  AND jsonb_typeof(months_min_fact -> 'value') = 'number'
                  AND months_min_fact ->> 'value' ~ '^(?:[0-9]|[1-9][0-9]|[1-6][0-9]{2}|7[01][0-9]|720)$'
                THEN (months_min_fact ->> 'value')::smallint END AS months_min,
           CASE WHEN months_max_fact ->> 'source' IN ('api', 'rules')
                  AND months_max_fact ->> 'confidence' IN ('high', 'medium')
                  AND jsonb_typeof(months_max_fact -> 'value') = 'number'
                  AND months_max_fact ->> 'value' ~ '^(?:[0-9]|[1-9][0-9]|[1-6][0-9]{2}|7[01][0-9]|720)$'
                THEN (months_max_fact ->> 'value')::smallint END AS months_max
    FROM src
),
experience AS (
    SELECT checked.*,
           (experience_min IS NULL AND experience_max IS NULL
            AND NOT employer_numeric_experience AND no_archived_years
            AND months_min_fact IS NULL AND months_max_fact IS NULL
            AND sug_label = 'Naukri24x7 suggested' AND sug_source = 'title' AND sug_confidence = 'medium'
            AND sug_min_years <= sug_max_years) AS suggestion_ok,
           ((months_min_fact IS NULL OR months_min IS NOT NULL)
            AND (months_max_fact IS NULL OR months_max IS NOT NULL)
            AND (months_min IS NULL OR months_max IS NULL OR months_min <= months_max)) AS months_ok
    FROM checked
)
SELECT id,
       title,
       company,
       domains,
       locations,
       experience_min,
       experience_max,
       job_type,
       posted_at,
       listed_at,
       apply_url,
       description,
       CASE
           WHEN sal_min_ok AND (sal_max_absent OR (sal_max_ok AND salary_max >= salary_min AND sal_min_source = sal_max_source))
           THEN salary_min
       END AS pay_min,
       CASE
           WHEN sal_max_ok AND (sal_min_absent OR (sal_min_ok AND salary_max >= salary_min AND sal_min_source = sal_max_source))
           THEN salary_max
       END AS pay_max,
       CASE
           WHEN (sal_min_ok AND (sal_max_absent OR (sal_max_ok AND salary_max >= salary_min AND sal_min_source = sal_max_source)))
             OR (sal_max_ok AND (sal_min_absent OR (sal_min_ok AND salary_max >= salary_min AND sal_min_source = sal_max_source)))
           THEN CASE salary_period WHEN 'year' THEN 'INR/year' WHEN 'month' THEN 'INR/month' END
       END AS pay_unit,
       CASE
           WHEN (
               (sal_min_ok AND (sal_max_absent OR (sal_max_ok AND salary_max >= salary_min AND sal_min_source = sal_max_source)))
               OR (sal_max_ok AND (sal_min_absent OR (sal_min_ok AND salary_max >= salary_min AND sal_min_source = sal_max_source)))
           )
           AND basis_value IN ('ctc', 'fixed')
           AND basis_source IN ('api', 'rules')
           AND basis_confidence IN ('high', 'medium')
           AND basis_source = CASE WHEN sal_min_ok THEN sal_min_source ELSE sal_max_source END
           THEN basis_value
       END AS pay_basis,
       CASE
           WHEN stip_min_ok AND (stip_max_absent OR (stip_max_ok AND stipend_max >= stipend_min AND stip_min_source = stip_max_source))
           THEN stipend_min
       END AS stipend_min,
       CASE
           WHEN stip_max_ok AND (stip_min_absent OR (stip_min_ok AND stipend_max >= stipend_min AND stip_min_source = stip_max_source))
           THEN stipend_max
       END AS stipend_max,
       CASE
           WHEN (stip_min_ok AND (stip_max_absent OR (stip_max_ok AND stipend_max >= stipend_min AND stip_min_source = stip_max_source)))
             OR (stip_max_ok AND (stip_min_absent OR (stip_min_ok AND stipend_max >= stipend_min AND stip_min_source = stip_max_source)))
           THEN 'INR/month'
       END AS stipend_unit,
       CASE
           WHEN foreign_type = 'string'
            AND foreign_source IN ('api', 'rules')
            AND foreign_confidence IN ('high', 'medium')
            AND foreign_value ~ '^[A-Z]{3} [0-9]{4,12}(-[0-9]{4,12})?$'
           THEN CASE
               WHEN strpos(foreign_value, '-') = 0
                 OR lpad(split_part(substr(foreign_value, 5), '-', 1), 12, '0') COLLATE "C"
                    <= lpad(split_part(foreign_value, '-', 2), 12, '0') COLLATE "C"
               THEN foreign_value
           END
       END AS foreign_pay,
       CASE WHEN suggestion_ok THEN sug_min_years END AS suggested_min,
       CASE WHEN suggestion_ok THEN sug_max_years END AS suggested_max,
       CASE WHEN suggestion_ok THEN sug_label END AS suggested_label,
       employer_numeric_experience,
       CASE WHEN months_ok THEN months_min END AS experience_months_min,
       -- The older archive duplicated the minimum into the maximum for N+ months.
       CASE
           WHEN months_ok AND (employer_numeric_experience OR experience_max IS NOT NULL)
           THEN months_max
       END AS experience_months_max
FROM experience;

REVOKE ALL ON jobs.published_jobs FROM PUBLIC;

-- Same grant as 009. CREATE OR REPLACE keeps it; repeat it where the role exists.
DO $$
BEGIN
    IF to_regrole('naukri247_api') IS NOT NULL THEN
        GRANT USAGE ON SCHEMA jobs TO naukri247_api;
        GRANT SELECT ON jobs.published_jobs TO naukri247_api;
    ELSE
        RAISE NOTICE 'naukri247_api does not exist here; published_jobs grant skipped';
    END IF;
END $$;
