-- Run in one transaction, with crawls stopped.
SET LOCAL lock_timeout = '2s';

CREATE INDEX IF NOT EXISTS jobs_company_id ON jobs.jobs (company_id);

INSERT INTO jobs.schema_migrations(version) VALUES ('058') ON CONFLICT DO NOTHING;
