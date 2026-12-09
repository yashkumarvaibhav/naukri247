-- 032: catalog moderation and crawl control (AS-6, AS-7).
-- jobs.published_jobs is not replaced. The outer view, including a per-job
-- publication hold added by another migration, keeps reading this facts view.
-- Hidden jobs and jobs whose sources are all on quarantined boards drop out of
-- every public read that uses the outer view, including the outage export.
-- An apply-link override replaces the URL the view serves. Source rows,
-- canonical ids, absence counters and closure snapshots are not modified here.
-- Run totals stay on jobs.crawl_runs. Per-board failures and published changes
-- are added beside that table.
-- admin_controls belongs to migration 031. When it is already in jobs, the
-- crawler role receives SELECT only.

CREATE TABLE jobs.job_moderation (
    job_id bigint PRIMARY KEY REFERENCES jobs.jobs (id) ON DELETE CASCADE,
    hidden boolean NOT NULL,
    reason text NOT NULL CHECK (char_length(reason) BETWEEN 10 AND 500),
    changed_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX job_moderation_hidden ON jobs.job_moderation (job_id) WHERE hidden;

CREATE TABLE jobs.apply_link_overrides (
    job_id bigint PRIMARY KEY REFERENCES jobs.jobs (id) ON DELETE CASCADE,
    url text NOT NULL CHECK (url ~ '^https://' AND char_length(url) BETWEEN 12 AND 2000),
    evidence_url text NOT NULL CHECK (evidence_url ~ '^https://' AND char_length(evidence_url) BETWEEN 12 AND 2000),
    source_apply_url text NOT NULL CHECK (char_length(source_apply_url) BETWEEN 1 AND 2000),
    needs_review boolean NOT NULL DEFAULT false,
    reason text NOT NULL CHECK (char_length(reason) BETWEEN 10 AND 500),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE jobs.board_quarantine (
    board_id bigint PRIMARY KEY REFERENCES jobs.boards (id) ON DELETE CASCADE,
    active boolean NOT NULL DEFAULT true,
    reason text NOT NULL CHECK (char_length(reason) BETWEEN 10 AND 500),
    quarantined_at timestamptz NOT NULL DEFAULT now(),
    released_at timestamptz,
    CHECK ((active AND released_at IS NULL) OR (NOT active AND released_at IS NOT NULL))
);

CREATE INDEX board_quarantine_active ON jobs.board_quarantine (board_id) WHERE active;

CREATE TABLE jobs.staged_sources (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    company text NOT NULL,
    domain text NOT NULL,
    platform text NOT NULL,
    token text NOT NULL DEFAULT '',
    tenant text NOT NULL DEFAULT '',
    site text NOT NULL DEFAULT '',
    wd text NOT NULL DEFAULT '',
    evidence_url text NOT NULL CHECK (evidence_url ~ '^https://' AND char_length(evidence_url) BETWEEN 12 AND 2000),
    status text NOT NULL DEFAULT 'staged' CHECK (status IN ('staged', 'submitted', 'enrolled', 'rejected')),
    reason text NOT NULL CHECK (char_length(reason) BETWEEN 10 AND 500),
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT staged_sources_identity UNIQUE (platform, token, tenant, site)
);

ALTER TABLE jobs.crawl_runs
    ADD COLUMN IF NOT EXISTS partial boolean NOT NULL DEFAULT false;

CREATE TABLE jobs.crawl_run_boards (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    run_id bigint NOT NULL REFERENCES jobs.crawl_runs (id) ON DELETE CASCADE,
    company text NOT NULL DEFAULT '',
    platform text NOT NULL,
    board text NOT NULL,
    outcome text NOT NULL CHECK (outcome IN ('ok', 'not_modified', 'failed')),
    reason text NOT NULL DEFAULT '',
    jobs_new integer NOT NULL DEFAULT 0,
    jobs_updated integer NOT NULL DEFAULT 0,
    jobs_closed integer NOT NULL DEFAULT 0
);

CREATE INDEX crawl_run_boards_run ON jobs.crawl_run_boards (run_id);

CREATE TABLE jobs.crawl_control_requests (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    request_type text NOT NULL CHECK (request_type IN ('retry_board', 'graceful_stop')),
    status text NOT NULL DEFAULT 'queued'
        CHECK (status IN ('queued', 'claimed', 'done', 'failed', 'cancelled', 'expired')),
    board_id bigint REFERENCES jobs.boards (id) ON DELETE CASCADE,
    reason text NOT NULL DEFAULT '' CHECK (reason = '' OR char_length(reason) BETWEEN 10 AND 500),
    detail text NOT NULL DEFAULT '',
    queued_at timestamptz NOT NULL DEFAULT now(),
    claimed_at timestamptz,
    finished_at timestamptz,
    CHECK (
        (request_type = 'graceful_stop' AND board_id IS NULL)
        OR (request_type = 'retry_board' AND board_id IS NOT NULL)
    )
);

CREATE INDEX crawl_control_requests_queued
    ON jobs.crawl_control_requests (id)
    WHERE status = 'queued';

CREATE OR REPLACE VIEW jobs.published_jobs_facts WITH (security_barrier = true) AS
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
           COALESCE(
               (SELECT o.url FROM jobs.apply_link_overrides AS o WHERE o.job_id = j.id),
               j.apply_url
           ) AS apply_url,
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
      AND NOT EXISTS (
          SELECT 1 FROM jobs.job_moderation AS m
          WHERE m.job_id = j.id AND m.hidden
      )
      AND (
          NOT EXISTS (SELECT 1 FROM jobs.job_sources AS s WHERE s.job_id = j.id)
          OR EXISTS (
              SELECT 1
              FROM jobs.job_sources AS s
              LEFT JOIN jobs.board_quarantine AS q
                  ON q.board_id = s.board_id AND q.active
              WHERE s.job_id = j.id AND q.board_id IS NULL
          )
      )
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


REVOKE ALL ON jobs.job_moderation, jobs.apply_link_overrides, jobs.board_quarantine,
    jobs.staged_sources, jobs.crawl_run_boards, jobs.crawl_control_requests FROM PUBLIC;

-- 031 creates jobs.admin_controls. SELECT is the only crawler privilege on it.
DO $$
BEGIN
    IF to_regclass('jobs.admin_controls') IS NOT NULL AND to_regrole('naukri247_crawler') IS NOT NULL THEN
        GRANT SELECT ON jobs.admin_controls TO naukri247_crawler;
    END IF;
EXCEPTION WHEN insufficient_privilege THEN
    RAISE NOTICE 'admin_controls SELECT grant left to migration 031';
END $$;
