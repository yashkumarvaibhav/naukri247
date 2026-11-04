-- Jobs schema. The crawler login owns this schema and cannot create objects in public.

CREATE TABLE IF NOT EXISTS jobs.schema_migrations (
    version text PRIMARY KEY,
    applied_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS jobs.companies (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL,
    domain text NOT NULL,
    india_based boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT companies_domain_key UNIQUE (domain)
);

CREATE TABLE IF NOT EXISTS jobs.boards (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    company_id bigint NOT NULL REFERENCES jobs.companies (id),
    platform text NOT NULL CHECK (platform IN ('greenhouse', 'lever', 'ashby', 'smartrecruiters', 'workday')),
    token text NOT NULL DEFAULT '',
    tenant text NOT NULL DEFAULT '',
    site text NOT NULL DEFAULT '',
    wd text NOT NULL DEFAULT '',
    etag text NOT NULL DEFAULT '',
    last_status text NOT NULL DEFAULT '',
    last_error text NOT NULL DEFAULT '',
    consecutive_failures integer NOT NULL DEFAULT 0,
    failing boolean NOT NULL DEFAULT false,
    last_run_at timestamptz,
    enabled boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT boards_identity UNIQUE (platform, token, tenant, site)
);

CREATE TABLE IF NOT EXISTS jobs.cities (
    id smallint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS jobs.skills (
    id integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL UNIQUE,
    category text NOT NULL
);

CREATE TABLE IF NOT EXISTS jobs.skill_aliases (
    alias text PRIMARY KEY,
    skill_id integer NOT NULL REFERENCES jobs.skills (id)
);

CREATE TABLE IF NOT EXISTS jobs.jobs (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    company_id bigint NOT NULL REFERENCES jobs.companies (id),
    title text NOT NULL,
    locations text[] NOT NULL DEFAULT '{}',
    country_codes text[] NOT NULL DEFAULT '{}',
    work_mode text NOT NULL,
    remote_scope text NOT NULL DEFAULT '',
    location_unknown boolean NOT NULL DEFAULT false,
    job_type text NOT NULL,
    experience_min smallint,
    experience_max smallint,
    salary_min integer,
    salary_max integer,
    salary_currency text NOT NULL DEFAULT '',
    salary_period text NOT NULL DEFAULT '',
    posted_at timestamptz,
    first_seen_at timestamptz NOT NULL DEFAULT now(),
    apply_url text NOT NULL DEFAULT '',
    description bytea NOT NULL DEFAULT ''::bytea,
    description_hash bytea NOT NULL,
    tech_category text NOT NULL,
    tech_unsure boolean NOT NULL DEFAULT false,
    fresher_friendly boolean NOT NULL DEFAULT false,
    content_hash bytea NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS jobs.job_sources (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    job_id bigint NOT NULL REFERENCES jobs.jobs (id) ON DELETE CASCADE,
    board_id bigint NOT NULL REFERENCES jobs.boards (id),
    source_job_id text NOT NULL,
    requisition_id text NOT NULL DEFAULT '',
    apply_url text NOT NULL DEFAULT '',
    apply_url_norm text NOT NULL DEFAULT '',
    content_hash bytea NOT NULL,
    missed_runs integer NOT NULL DEFAULT 0,
    first_seen_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT job_sources_board_source UNIQUE (board_id, source_job_id)
);

CREATE INDEX IF NOT EXISTS job_sources_job ON jobs.job_sources (job_id);
CREATE INDEX IF NOT EXISTS job_sources_norm ON jobs.job_sources (apply_url_norm) WHERE apply_url_norm <> '';
CREATE INDEX IF NOT EXISTS job_sources_req ON jobs.job_sources (requisition_id) WHERE requisition_id <> '';

CREATE TABLE IF NOT EXISTS jobs.job_skills (
    job_id bigint NOT NULL REFERENCES jobs.jobs (id) ON DELETE CASCADE,
    skill_id integer NOT NULL REFERENCES jobs.skills (id),
    PRIMARY KEY (job_id, skill_id)
);

CREATE TABLE IF NOT EXISTS jobs.job_search (
    job_id bigint PRIMARY KEY REFERENCES jobs.jobs (id) ON DELETE CASCADE,
    tech_category text NOT NULL,
    experience_min smallint,
    experience_max smallint,
    job_type text NOT NULL,
    work_mode text NOT NULL,
    city_ids smallint[] NOT NULL DEFAULT '{}',
    location_unknown boolean NOT NULL DEFAULT false,
    fresher_friendly boolean NOT NULL DEFAULT false,
    posted_on date,
    salary_min integer,
    salary_max integer,
    skill_ids integer[] NOT NULL DEFAULT '{}'
);

CREATE TABLE IF NOT EXISTS jobs.expired_jobs (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    company_name text NOT NULL,
    platform text NOT NULL,
    source_job_id text NOT NULL,
    requisition_id text NOT NULL DEFAULT '',
    apply_url_hash bytea,
    expired_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS expired_jobs_when ON jobs.expired_jobs (expired_at);
CREATE INDEX IF NOT EXISTS expired_jobs_source ON jobs.expired_jobs (platform, source_job_id);

CREATE TABLE IF NOT EXISTS jobs.crawl_runs (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    started_at timestamptz NOT NULL,
    finished_at timestamptz,
    platform text NOT NULL DEFAULT '',
    board text NOT NULL DEFAULT '',
    boards_ok integer NOT NULL DEFAULT 0,
    boards_not_modified integer NOT NULL DEFAULT 0,
    boards_failed integer NOT NULL DEFAULT 0,
    postings_seen integer NOT NULL DEFAULT 0,
    postings_kept integer NOT NULL DEFAULT 0,
    jobs_new integer NOT NULL DEFAULT 0,
    jobs_updated integer NOT NULL DEFAULT 0,
    jobs_expired integer NOT NULL DEFAULT 0,
    bytes_downloaded bigint NOT NULL DEFAULT 0,
    drop_location integer NOT NULL DEFAULT 0,
    drop_tech integer NOT NULL DEFAULT 0,
    duration_ms integer NOT NULL DEFAULT 0,
    notes text NOT NULL DEFAULT '',
    error text NOT NULL DEFAULT ''
);
