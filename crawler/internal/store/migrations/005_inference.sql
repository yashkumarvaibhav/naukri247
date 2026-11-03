-- The classify cache key is an inference key, not jobs.description_hash.
-- A pending rescue that leaves the board is counted here, separate from job expiry.
-- Cancelled rows are stale answers and must not be applied.

ALTER TABLE jobs.classify_cache RENAME COLUMN description_hash TO inference_key;
ALTER TABLE jobs.classify_queue RENAME COLUMN description_hash TO inference_key;

ALTER TABLE jobs.classify_queue ADD COLUMN IF NOT EXISTS absent_runs integer NOT NULL DEFAULT 0;

ALTER TABLE jobs.classify_queue DROP CONSTRAINT classify_queue_status_check;
ALTER TABLE jobs.classify_queue ADD CONSTRAINT classify_queue_status_check
    CHECK (status IN ('pending', 'done', 'fallback', 'cancelled'));
