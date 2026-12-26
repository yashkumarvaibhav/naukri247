-- A shared job's last writer cannot supply the other sources' facts.
ALTER TABLE jobs.job_sources
    ADD COLUMN source_title text,
    ADD COLUMN source_posted_at timestamptz,
    ADD COLUMN source_locations text[];
