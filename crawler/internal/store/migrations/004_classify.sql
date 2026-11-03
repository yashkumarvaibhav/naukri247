-- Model queue and answer cache (CR-15). The crawler login owns jobs.

CREATE TABLE IF NOT EXISTS jobs.classify_cache (
    description_hash bytea NOT NULL,
    model_version text NOT NULL,
    keep boolean NOT NULL,
    domains text[] NOT NULL DEFAULT '{}',
    subdomains text[] NOT NULL DEFAULT '{}',
    confidence real NOT NULL,
    reason text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (description_hash, model_version)
);

CREATE TABLE IF NOT EXISTS jobs.classify_queue (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    board_id bigint NOT NULL REFERENCES jobs.boards (id) ON DELETE CASCADE,
    source_job_id text NOT NULL,
    job_id bigint REFERENCES jobs.jobs (id) ON DELETE SET NULL,
    description_hash bytea NOT NULL,
    title text NOT NULL,
    department text NOT NULL DEFAULT '',
    requirements text NOT NULL DEFAULT '',
    responsibilities text NOT NULL DEFAULT '',
    purpose text NOT NULL CHECK (purpose IN ('decide', 'subdomains')),
    rules_keep boolean NOT NULL,
    rules_domains text[] NOT NULL DEFAULT '{}',
    rules_subdomains text[] NOT NULL DEFAULT '{}',
    rules_unsure boolean NOT NULL DEFAULT false,
    rules_stage text NOT NULL DEFAULT '',
    rules_reason text NOT NULL DEFAULT '',
    payload jsonb,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'done', 'fallback')),
    attempts integer NOT NULL DEFAULT 0,
    model_version text NOT NULL DEFAULT '',
    enqueued_at timestamptz NOT NULL DEFAULT now(),
    answered_at timestamptz,
    CONSTRAINT classify_queue_posting UNIQUE (board_id, source_job_id)
);

CREATE INDEX IF NOT EXISTS classify_queue_pending
    ON jobs.classify_queue (description_hash)
    WHERE status = 'pending';

CREATE TABLE IF NOT EXISTS jobs.classify_bursts (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    started_at timestamptz NOT NULL,
    finished_at timestamptz,
    model_version text NOT NULL DEFAULT '',
    skipped boolean NOT NULL DEFAULT false,
    skip_reason text NOT NULL DEFAULT '',
    items integer NOT NULL DEFAULT 0,
    gpu_seconds real NOT NULL DEFAULT 0,
    items_per_minute real NOT NULL DEFAULT 0,
    host_cpu_pct real,
    host_rss_kb integer,
    notes text NOT NULL DEFAULT ''
);
