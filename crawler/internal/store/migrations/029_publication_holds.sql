-- 029: reversible per-job publication holds.
-- The hold table is not granted to the API. CREATE OR REPLACE keeps the
-- existing privileges on jobs.published_jobs. Browse, both For you sorts,
-- detail, previews, alerts, and the outage export read that view.

CREATE TABLE jobs.publication_holds (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    job_id bigint NOT NULL REFERENCES jobs.jobs (id) ON DELETE CASCADE,
    reason text NOT NULL CHECK (char_length(reason) BETWEEN 1 AND 500),
    batch_id text NOT NULL CHECK (batch_id ~ '^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$'),
    active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    released_at timestamptz,
    before_domains text[] NOT NULL DEFAULT '{}',
    before_subdomains text[] NOT NULL DEFAULT '{}',
    before_unsure boolean NOT NULL DEFAULT false,
    before_role_evidence jsonb,
    after_domains text[] NOT NULL DEFAULT '{}',
    after_subdomains text[] NOT NULL DEFAULT '{}',
    after_unsure boolean NOT NULL DEFAULT false,
    relabel boolean NOT NULL DEFAULT false,
    CHECK ((active AND released_at IS NULL) OR (NOT active AND released_at IS NOT NULL))
);

CREATE UNIQUE INDEX publication_holds_one_active
    ON jobs.publication_holds (job_id) WHERE active;

CREATE INDEX publication_holds_batch
    ON jobs.publication_holds (batch_id);

CREATE TABLE jobs.publication_hold_state (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    revision bigint NOT NULL DEFAULT 0,
    changed_at timestamptz NOT NULL DEFAULT now()
);

INSERT INTO jobs.publication_hold_state (singleton, revision) VALUES (true, 0);

CREATE VIEW jobs.published_hold_revision WITH (security_barrier = true) AS
SELECT revision
FROM jobs.publication_hold_state;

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
       checked.last_seen_at AS last_checked_at
FROM jobs.published_jobs_facts AS p
JOIN jobs.jobs AS j ON j.id = p.id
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

REVOKE ALL ON jobs.publication_holds, jobs.publication_hold_state, jobs.published_hold_revision FROM PUBLIC;

DO $$
BEGIN
    IF to_regrole('naukri247_api') IS NOT NULL THEN
        GRANT SELECT ON jobs.published_hold_revision TO naukri247_api;
    END IF;
END $$;
