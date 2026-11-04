-- Part-1 extraction columns (D-039). Versions 004 and 005 belong to the
-- classifier branch and are intentionally not used here.
-- Filter values are columns on jobs and copies on job_search.
-- jobs.details holds every extracted fact as {value, source, confidence}.
-- Existing rows keep their current values; new columns use empty defaults.

ALTER TABLE jobs.jobs
    ADD COLUMN IF NOT EXISTS seniority text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS office_days smallint,
    ADD COLUMN IF NOT EXISTS shift text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS education_level text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS min_cgpa numeric(4,2),
    ADD COLUMN IF NOT EXISTS batch_years smallint[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS notice_period_max_days smallint,
    ADD COLUMN IF NOT EXISTS stipend_min integer,
    ADD COLUMN IF NOT EXISTS stipend_max integer,
    ADD COLUMN IF NOT EXISTS bond_months smallint,
    ADD COLUMN IF NOT EXISTS via_agency boolean NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS apply_by date,
    ADD COLUMN IF NOT EXISTS details jsonb NOT NULL DEFAULT '{}'::jsonb;

ALTER TABLE jobs.job_search
    ADD COLUMN IF NOT EXISTS seniority text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS office_days smallint,
    ADD COLUMN IF NOT EXISTS shift text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS education_level text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS min_cgpa numeric(4,2),
    ADD COLUMN IF NOT EXISTS batch_years smallint[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS notice_period_max_days smallint,
    ADD COLUMN IF NOT EXISTS stipend_min integer,
    ADD COLUMN IF NOT EXISTS stipend_max integer,
    ADD COLUMN IF NOT EXISTS bond_months smallint,
    ADD COLUMN IF NOT EXISTS via_agency boolean NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS apply_by date;
