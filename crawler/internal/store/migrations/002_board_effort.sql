-- Per-board timing from the last crawl. The crawler login owns these columns.

ALTER TABLE jobs.boards ADD COLUMN IF NOT EXISTS last_duration_ms integer NOT NULL DEFAULT 0;
ALTER TABLE jobs.boards ADD COLUMN IF NOT EXISTS last_request_count integer NOT NULL DEFAULT 0;
