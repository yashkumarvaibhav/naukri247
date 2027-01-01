-- Run in one transaction. Preserve all column grants, OIDs and dependents.
SET LOCAL lock_timeout = '2s';

-- Keep 040's hashable ID test for broad readers. The current candidate
-- already supplies tech_unsure and passes 054 open_jobs. Joining the role
-- set back to jobs to check those same facts would repeat one probe per
-- prediction. Only the positive-domain test remains from hidden_tech_picks.
CREATE OR REPLACE VIEW jobs.published_jobs WITH (security_barrier = true) AS
SELECT p.id, p.title, p.company,
       CASE WHEN p.tech_unsure THEN (SELECT h.domains FROM jobs.hidden_tech_roles h WHERE h.id=p.canonical_id)
            ELSE p.domains END AS domains,
       p.locations, p.experience_min, p.experience_max, p.job_type, p.posted_at, p.listed_at,
       p.apply_url, p.description, p.pay_min, p.pay_max, p.pay_unit, p.pay_basis,
       p.stipend_min, p.stipend_max, p.stipend_unit, p.foreign_pay,
       p.suggested_min, p.suggested_max, p.suggested_label, p.employer_numeric_experience,
       p.experience_months_min, p.experience_months_max, p.published_work_mode,
       p.work_mode_from_description, p.fresher_friendly, p.fresher_reason,
       p.last_checked_at, p.fresher_tier, p.tech_unsure AS resolved_tech
FROM jobs.publication_candidates p
WHERE NOT p.tech_unsure OR p.canonical_id IN (
    SELECT id FROM jobs.hidden_tech_roles
    WHERE (SELECT enabled FROM jobs.hidden_tech) AND cardinality(domains)>0
);

-- Keep 054 visibility and 048 date policy. Change only the two lookups.
CREATE OR REPLACE VIEW jobs.published_job_dates WITH (security_barrier=true) AS
-- Visibility from 032 published_jobs_facts and 040 published_jobs.
-- Keep these gates in sync with Browse. Even complete matching IDs exclude
-- ordinary jobs past apply_by. The date basis and all policy checks below
-- stay inside this barrier, independent of matching installation or state.
WITH visible AS (
    -- Carry the basis from this row instead of joining jobs back by ID.
    -- Keep the exact identity and live precedence of job_date_basis above.
    SELECT j.id,j.company_id,j.posted_at,j.first_seen_at,coalesce(j.date_fact,l.fact) AS date_fact
    FROM jobs.open_jobs j JOIN jobs.companies c ON c.id=j.company_id
    LEFT JOIN jobs.legacy_job_dates l ON l.job_id=j.id
      AND l.company_id=j.company_id AND l.stamp=j.posted_at
    WHERE j.domains && ARRAY['software_it','hardware_electronics']::text[]
      AND ('IN'=ANY(j.country_codes) OR j.remote_scope IN ('india','apac','worldwide')
           OR j.location_unknown)
      AND NOT EXISTS (SELECT FROM jobs.job_moderation m WHERE m.job_id=j.id AND m.hidden)
      -- 032 rejects exactly jobs with one or more sources and all of them
      -- quarantined. Only IDs with a quarantined source need a second probe.
      AND (NOT EXISTS (
          SELECT FROM jobs.job_sources s JOIN jobs.board_quarantine q ON q.board_id=s.board_id
          WHERE s.job_id=j.id AND q.active
      ) OR EXISTS (
          SELECT FROM jobs.job_sources s LEFT JOIN jobs.board_quarantine q
            ON q.board_id=s.board_id AND q.active
          WHERE s.job_id=j.id AND q.board_id IS NULL
      ))
      AND NOT EXISTS (SELECT FROM jobs.publication_holds h WHERE h.job_id=j.id AND h.active)
      AND (NOT j.tech_unsure OR ((SELECT enabled FROM jobs.hidden_tech) AND EXISTS (
            SELECT FROM jobs.hidden_tech_picks h WHERE h.id=j.id OFFSET 0
      )))
      -- 040 needs the newest qualifying stamp. Here its existence suffices.
      -- Keep the two statement-constant midnights out of the source loop.
      -- Any source may confirm, independently of the quarantine test above.
      AND (NOT EXISTS (SELECT FROM jobs.last_checked_backfill) OR EXISTS (
          SELECT FROM jobs.job_sources s JOIN jobs.boards b ON b.id=s.board_id
          WHERE s.job_id=j.id AND s.last_seen_at >= CASE WHEN b.platform='workday'
              THEN (SELECT (((statement_timestamp() AT TIME ZONE 'Asia/Kolkata')::date-14)::timestamp
                             AT TIME ZONE 'Asia/Kolkata'))
              ELSE (SELECT (((statement_timestamp() AT TIME ZONE 'Asia/Kolkata')::date-7)::timestamp
                             AT TIME ZONE 'Asia/Kolkata'))
          END
      ))
), facts AS (
    SELECT j.id,j.posted_at,j.first_seen_at,j.date_fact,days.posted_day,days.seen_day,
           c.clustered,
           coalesce(days.posted_day > days.seen_day,false) AS late
    FROM visible j
    -- Keep the two conversions as columns for the cluster, display and
    -- eligibility expressions. Fence only this one-row calculation so ID
    -- restrictions can still reach the jobs and source indexes.
    CROSS JOIN LATERAL (
        SELECT (j.posted_at AT TIME ZONE 'Asia/Kolkata')::date AS posted_day,
               (j.first_seen_at AT TIME ZONE 'Asia/Kolkata')::date AS seen_day
        OFFSET 0
    ) days
    -- Evaluate once per row, even though several output fields use this flag.
    -- A non-creation card never starts the cluster scan. For broad reads
    -- PostgreSQL can hash the independent set once for all eligible rows.
    CROSS JOIN LATERAL (
        SELECT CASE WHEN j.date_fact->>'creation'='true'
                    AND (j.posted_at<=j.first_seen_at OR
                         (j.date_fact->>'precision'='day' AND days.posted_day<=days.seen_day))
               THEN (j.company_id,days.posted_day) IN (
                    SELECT company_id,creation_day FROM jobs.creation_clusters)
               ELSE false END AS clustered
        OFFSET 0
    ) c
), eligible AS (
    SELECT *,posted_at IS NOT NULL AND NOT clustered AND NOT late
             -- Only a literal day may be encoded later than discovery.
             -- Missing and unknown precision cannot prove a day encoding.
             AND (posted_at<=first_seen_at OR coalesce(date_fact->>'precision'='day',false))
             AND coalesce(date_fact->>'kind','posted')='posted'
             AND NOT coalesce((date_fact->>'approximate')::boolean,false) AS usable
    FROM facts
)
SELECT j.id,
       CASE WHEN j.date_fact->>'kind'='first_seen' THEN 'first_seen'
            WHEN clustered OR j.date_fact->>'kind'='online_since' THEN 'online_since'
            WHEN j.posted_at IS NOT NULL THEN 'posted'
            ELSE coalesce(j.date_fact->>'kind','first_seen') END AS date_kind,
       CASE WHEN j.date_fact->>'kind'='first_seen' THEN 'first_seen_at'
            ELSE coalesce(j.date_fact->>'source',CASE WHEN j.posted_at IS NOT NULL
                THEN 'legacy.posted_at' ELSE 'first_seen_at' END) END AS date_source,
       CASE WHEN j.date_fact->>'kind'='first_seen' THEN j.seen_day
            WHEN j.date_fact->>'precision' IN ('month','year') THEN NULL
            WHEN j.date_fact->>'precision'='day' THEN (j.date_fact->>'date')::date
            ELSE coalesce(j.posted_day,(j.date_fact->>'date')::date,j.seen_day) END AS date_value,
       coalesce(j.date_fact->>'precision',CASE WHEN j.posted_at IS NOT NULL
                THEN 'unknown' ELSE 'instant' END) AS date_precision,
       coalesce((j.date_fact->>'approximate')::boolean,false) AS approximate,
       j.first_seen_at,
       CASE WHEN usable AND j.date_fact->>'precision'='instant' THEN j.posted_at END AS publication_instant,
       (j.date_fact->>'observed_at')::timestamptz AS observed_at,
       late AS after_first_seen,clustered AS creation_cluster,
       j.posted_at AS raw_posted_at,
       CASE WHEN usable THEN j.posted_at END AS effective_posted_at,
       usable AS posted_within_eligible,usable AS freshness_eligible,
       usable AS newness_eligible,
       CASE WHEN j.date_fact->>'precision' IN ('month','year')
            THEN j.date_fact->>'date' END AS date_period
FROM eligible j;

CREATE OR REPLACE VIEW jobs.published_browse_openings WITH (security_barrier=true) AS
WITH usable AS MATERIALIZED (
    SELECT candidates FROM jobs.browse_state
    WHERE (SELECT complete FROM jobs.published_browse_status)
      AND NOT EXISTS (SELECT FROM jobs.browse_dirty WHERE regroup)
), candidates AS MATERIALIZED (
    SELECT g.num,candidate.id::bigint AS member_id
    FROM usable u CROSS JOIN LATERAL jsonb_array_elements(u.candidates) WITH ORDINALITY g(ids,num)
    CROSS JOIN LATERAL jsonb_array_elements_text(g.ids) candidate(id)
), changed AS MATERIALIZED (
    SELECT id FROM jobs.browse_changes
), current_members AS (
    -- The same eligibility proof as published_browse_order, restricted
    -- to siblings. Never use the cached copy of a changed candidate.
    SELECT g.num,b.id FROM candidates g JOIN jobs.browse_order b ON b.id=g.member_id
    WHERE (b.until_day IS NULL OR b.until_day >=
           (SELECT (statement_timestamp() AT TIME ZONE 'Asia/Kolkata')::date))
      AND NOT EXISTS (SELECT FROM changed c WHERE c.id=b.id)
    UNION ALL
    SELECT g.num,p.id FROM (
        SELECT num,member_id FROM candidates JOIN changed ON id=member_id OFFSET 0
    ) g
    CROSS JOIN LATERAL (SELECT id FROM jobs.published_jobs WHERE id=g.member_id LIMIT 1) p
), visible AS (
    SELECT min(id) AS group_id,array_agg(id) AS members
    FROM current_members GROUP BY num HAVING count(*)>1
    UNION ALL
    SELECT group_id,members FROM jobs.published_openings WHERE NOT EXISTS (SELECT FROM usable)
)
SELECT group_id,members FROM visible
WHERE (SELECT has_column_privilege(current_user,'jobs.published_openings','members','SELECT')
          AND has_column_privilege(current_user,'jobs.published_openings','group_id','SELECT'));

-- Resolve each set of changed identities from one physical journal scan.
-- A bulk refresh may leave many dead event tuples. Skip unrelated parent
-- scans entirely and expand each changed parent only once.
CREATE OR REPLACE VIEW jobs.browse_changes AS
WITH events AS MATERIALIZED (
    SELECT id,company_id,creation_day,board_id,advance FROM jobs.browse_dirty
)
SELECT id FROM events WHERE id IS NOT NULL AND NOT advance
UNION
SELECT d.id FROM events d LEFT JOIN jobs.browse_order b USING(id)
WHERE d.advance AND (b.id IS NULL OR b.until_day <
    (SELECT (statement_timestamp() AT TIME ZONE 'Asia/Kolkata')::date))
UNION
SELECT b.id FROM (SELECT DISTINCT company_id,creation_day FROM events
                   WHERE creation_day IS NOT NULL) d
JOIN jobs.browse_order b USING(company_id,creation_day) WHERE b.creation_day IS NOT NULL
UNION
SELECT j.id FROM (SELECT DISTINCT company_id FROM events
                  WHERE id IS NULL AND company_id IS NOT NULL AND creation_day IS NULL) d
JOIN jobs.jobs j USING(company_id)
WHERE EXISTS (SELECT FROM events WHERE id IS NULL AND company_id IS NOT NULL AND creation_day IS NULL)
UNION
SELECT s.job_id FROM (SELECT DISTINCT board_id FROM events WHERE board_id IS NOT NULL) d
JOIN jobs.job_sources s USING(board_id)
WHERE EXISTS (SELECT FROM events WHERE board_id IS NOT NULL);

-- Commit the marker with the views even under the crawler migration runner.
INSERT INTO jobs.schema_migrations(version) VALUES ('057') ON CONFLICT DO NOTHING;
