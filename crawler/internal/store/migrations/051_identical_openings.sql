-- Compute membership from the writer's existing full, untruncated facts. No backfill,
-- mutable group identity, jobs rewrite or grant on a raw title, employer ID or hash.
SET LOCAL lock_timeout = '2s';
CREATE OR REPLACE VIEW jobs.published_openings WITH (security_barrier=true) AS
WITH repeated AS MATERIALIZED (
    SELECT company_id, description_hash, array_agg(id) AS ids
    FROM jobs.jobs
    WHERE octet_length(description)>0 AND octet_length(description_hash)>0
      AND description_hash <> sha256(''::bytea)
    GROUP BY company_id, description_hash HAVING count(*)>1
), identical AS MATERIALIZED (
    SELECT array_agg(j.id) AS ids
    FROM repeated r CROSS JOIN LATERAL unnest(r.ids) candidate(id)
    JOIN jobs.jobs j ON j.id=candidate.id
    GROUP BY r.company_id, r.description_hash,
        -- Keep language suffixes such as C++ and C# inside the word.
        btrim(regexp_replace(lower(j.title), '((?![+#])[[:space:][:punct:]])+', ' ', 'g')),
        ARRAY(SELECT DISTINCT place FROM unnest(j.locations) place ORDER BY place)
    HAVING count(*)>1
)
-- Use only published IDs, including for the temporary group identifier. A hidden
-- sibling cannot turn a single into a group or reveal its ID to the API role.
SELECT min(p.id) AS group_id, array_agg(p.id) AS members
FROM identical i CROSS JOIN LATERAL unnest(i.ids) candidate(id)
CROSS JOIN LATERAL (SELECT id FROM jobs.published_jobs WHERE id=candidate.id LIMIT 1) p
GROUP BY i.ids[1] HAVING count(*)>1;
REVOKE ALL ON jobs.published_openings FROM PUBLIC;
DO $$
BEGIN
    IF to_regrole('naukri247_api') IS NOT NULL THEN
        GRANT SELECT (group_id, members) ON jobs.published_openings TO naukri247_api;
    END IF;
END $$;
