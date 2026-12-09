-- 034: coarse device label on admin sessions (AU-3). Additive.
-- Stores only browser family and OS family (no version numbers, no IP).

ALTER TABLE jobs.admin_sessions
    ADD COLUMN IF NOT EXISTS device_label text;
