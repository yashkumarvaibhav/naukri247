-- Run in one transaction, with crawls stopped.
-- The marker invalidates prepared browse state. Run prepare-browse after commit.
SET LOCAL lock_timeout = '2s';

-- Equality only. A B-tree permits a full index scan per matching ID
-- when ANALYZE saw pages but zero committed tuples (050).
CREATE INDEX IF NOT EXISTS jobs_company_id ON jobs.jobs USING hash (company_id);

INSERT INTO jobs.schema_migrations(version) VALUES ('058') ON CONFLICT DO NOTHING;
