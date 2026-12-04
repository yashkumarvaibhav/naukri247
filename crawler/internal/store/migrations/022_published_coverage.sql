-- The configured roster is separate from historical boards, which retain their
-- job sources and confirmation timestamps after a board is paused or removed.
CREATE TABLE jobs.coverage_roster (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    boards jsonb NOT NULL CHECK (jsonb_typeof(boards) = 'array')
);

-- A synchronized empty roster has one row with zero boards. Before the first
-- sync, the view has no rows so the API can report coverage as unavailable.
CREATE VIEW jobs.published_coverage_boards WITH (security_barrier = true) AS
SELECT b.domain, b.company, b.platform, count(b.platform) AS boards
FROM jobs.coverage_roster AS r
LEFT JOIN LATERAL jsonb_to_recordset(r.boards)
    AS b(domain text, company text, platform text) ON true
GROUP BY b.domain, b.company, b.platform;

REVOKE ALL ON jobs.coverage_roster, jobs.published_coverage_boards FROM PUBLIC;

DO $$
BEGIN
    IF to_regrole('naukri247_api') IS NOT NULL THEN
        GRANT SELECT ON jobs.published_coverage_boards TO naukri247_api;
    END IF;
END $$;
