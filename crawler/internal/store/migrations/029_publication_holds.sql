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
    kind text NOT NULL DEFAULT 'hold' CHECK (kind IN ('hold', 'relabel')),
    restored_at timestamptz,
    after_role_evidence jsonb,
    before_country_codes text[] NOT NULL DEFAULT '{}',
    before_remote_scope text NOT NULL DEFAULT '',
    before_location_unknown boolean NOT NULL DEFAULT false,
    before_work_mode text NOT NULL DEFAULT '',
    before_job_type text NOT NULL DEFAULT '',
    after_country_codes text[] NOT NULL DEFAULT '{}',
    after_remote_scope text NOT NULL DEFAULT '',
    after_location_unknown boolean NOT NULL DEFAULT false,
    after_work_mode text NOT NULL DEFAULT '',
    after_job_type text NOT NULL DEFAULT '',
    CHECK (
        (kind = 'hold' AND active AND released_at IS NULL AND restored_at IS NULL)
        OR (kind = 'hold' AND NOT active AND released_at IS NOT NULL)
        OR (kind = 'relabel' AND NOT active AND released_at IS NULL)
    )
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

ALTER TABLE jobs.job_sources
    ADD COLUMN scope_decision text,
    ADD COLUMN scope_domains text[] NOT NULL DEFAULT '{}',
    ADD COLUMN scope_subdomains text[] NOT NULL DEFAULT '{}',
    ADD COLUMN scope_unsure boolean NOT NULL DEFAULT false,
    ADD COLUMN scope_evidence jsonb,
    ADD COLUMN scope_country_codes text[] NOT NULL DEFAULT '{}',
    ADD COLUMN scope_remote_scope text NOT NULL DEFAULT '',
    ADD COLUMN scope_location_unknown boolean NOT NULL DEFAULT false,
    ADD COLUMN scope_work_mode text NOT NULL DEFAULT '',
    ADD COLUMN scope_geo boolean NOT NULL DEFAULT false,
    ADD CONSTRAINT job_sources_scope_decision
        CHECK (scope_decision IS NULL OR scope_decision IN ('keep', 'drop'));

-- Stage 2 reads this view. Legacy rows synthesize lower-confidence labels.
-- The API does not receive jobs.jobs or the hold table.
CREATE VIEW jobs.published_role_evidence WITH (security_barrier = true) AS
SELECT j.id,
       CASE
           WHEN jsonb_typeof(j.details -> 'role_evidence') = 'object'
                AND j.details #>> '{role_evidence,version}' = '1'
           THEN j.details -> 'role_evidence'
           ELSE jsonb_build_object(
               'version', 1,
               'decision', CASE WHEN cardinality(j.subdomains) > 0 THEN 'keep' ELSE 'drop' END,
               'reason', 'legacy_flat',
               'evidence_strength', 'legacy',
               'legacy_flat', true,
               'primary', '[]'::jsonb,
               'co_primary', '[]'::jsonb,
               'secondary', COALESCE((
                   SELECT jsonb_agg(jsonb_build_object(
                       'id', tag, 'provenance', 'legacy', 'strength', 'legacy') ORDER BY tag)
                   FROM unnest(j.subdomains) AS tag), '[]'::jsonb))
       END AS role_evidence
FROM jobs.published_jobs AS p
JOIN jobs.jobs AS j ON j.id = p.id;

REVOKE ALL ON jobs.publication_holds, jobs.publication_hold_state, jobs.published_hold_revision,
    jobs.published_role_evidence FROM PUBLIC;

DO $$
BEGIN
    IF to_regrole('naukri247_api') IS NOT NULL THEN
        GRANT SELECT ON jobs.published_hold_revision TO naukri247_api;
        GRANT SELECT ON jobs.published_role_evidence TO naukri247_api;
    END IF;
END $$;
