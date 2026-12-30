CREATE OR REPLACE VIEW jobs.creation_day_counts AS
SELECT company_id,creation_day,sum(votes)::bigint AS votes FROM (
    SELECT company_id,(posted_at AT TIME ZONE 'Asia/Kolkata')::date AS creation_day,
           count(*) AS votes
    FROM jobs.jobs
    WHERE date_fact->>'creation'='true' AND posted_at IS NOT NULL
    GROUP BY 1,2
    UNION ALL
    SELECT l.company_id,(l.stamp AT TIME ZONE 'Asia/Kolkata')::date,count(*)
    FROM jobs.legacy_job_dates l JOIN jobs.jobs j ON j.id=l.job_id
    WHERE l.fact->>'creation'='true' AND j.date_fact IS NULL
      AND l.stamp=j.posted_at AND l.company_id=j.company_id
    GROUP BY 1,2
    UNION ALL
    SELECT company_id,creation_day,expired FROM jobs.expired_creation_counts
) counts GROUP BY 1,2;
CREATE OR REPLACE VIEW jobs.published_job_dates WITH (security_barrier=true) AS
-- Visibility from 032 published_jobs_facts and 040 published_jobs.
-- Keep these gates in sync with Browse. Even complete matching IDs exclude
-- ordinary jobs past apply_by. The date basis and all policy checks below
-- stay inside this barrier, independent of matching installation or state.
WITH visible AS (
    -- Carry the basis from this row instead of joining jobs back by ID.
    -- Keep the exact identity and live precedence of job_date_basis above.
    SELECT j.id,j.company_id,j.posted_at,j.first_seen_at,coalesce(j.date_fact,l.fact) AS date_fact
    FROM jobs.jobs j JOIN jobs.companies c ON c.id=j.company_id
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
      AND (NOT j.tech_unsure OR j.id IN (
          SELECT id FROM jobs.hidden_tech_picks WHERE (SELECT enabled FROM jobs.hidden_tech)
      ))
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
           c.company_id IS NOT NULL AS clustered,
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
    LEFT JOIN jobs.creation_clusters c ON j.date_fact->>'creation'='true'
      AND c.company_id=j.company_id
      AND c.creation_day=days.posted_day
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
