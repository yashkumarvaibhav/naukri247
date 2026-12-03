-- Zero denotes archive rows that predate versioned experience and skills.
ALTER TABLE jobs.jobs ADD COLUMN IF NOT EXISTS extraction_version integer NOT NULL DEFAULT 0;
