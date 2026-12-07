-- Opt-in Jobs activity. One account and one IST day. No path, search text, device, or profile fields.
-- Activity, observation, intake-gap and heartbeat rows are left out of the app backup
-- (exclude-table-data). The recording generation is left out too, so a restored opt-in does not
-- match the generation the restored database mints and cannot resume counting. The empty tables
-- stay in the dump so a restore still has the schema. Consent and the collection-start marker
-- are backed up, as is the synthetic witness marker. Its activity rows are not. An older dump
-- that has none of these tables still restores.

CREATE TABLE app.usage_recording_generation (
    id boolean PRIMARY KEY DEFAULT true CHECK (id),
    generation bigint NOT NULL CHECK (generation > 0)
);

CREATE TABLE app.usage_activity_consent (
    user_id bigint PRIMARY KEY REFERENCES app.users (id) ON DELETE CASCADE,
    opted_in_at timestamptz NOT NULL,
    generation bigint NOT NULL CHECK (generation > 0)
);

CREATE TABLE app.usage_activity_days (
    user_id bigint NOT NULL REFERENCES app.users (id) ON DELETE CASCADE,
    activity_day date NOT NULL,
    PRIMARY KEY (user_id, activity_day)
);

CREATE INDEX usage_activity_day ON app.usage_activity_days (activity_day);

-- A day is inserted here only after intake coverage closed that whole IST day.
CREATE TABLE app.usage_observed_days (
    activity_day date PRIMARY KEY
);

-- Written only when an opted-in request reaches the collector. A database probe that matches
-- nobody does not add a beat, so it cannot close a day as a measured zero.
CREATE TABLE app.usage_collection_beats (
    beat_at timestamptz PRIMARY KEY
);

-- A known failure of that same insert path. Any gap inside a day keeps the day unobserved.
CREATE TABLE app.usage_intake_gaps (
    gap_at timestamptz PRIMARY KEY
);

-- First successful intake. Retention of beats does not move this value.
CREATE TABLE app.usage_collection_start (
    id boolean PRIMARY KEY DEFAULT true CHECK (id),
    started_at timestamptz NOT NULL
);

-- Synthetic route witness. Not a person, and not included in DAU, WAU or MAU.
-- probe_id is the scheduled request currently in flight. acknowledged_at is set only when
-- that request commits in the collector. Another account's heartbeat does not set it.
CREATE TABLE app.usage_intake_canary (
    id boolean PRIMARY KEY DEFAULT true CHECK (id),
    user_id bigint NOT NULL UNIQUE REFERENCES app.users (id) ON DELETE CASCADE,
    probe_id uuid,
    acknowledged_at timestamptz
);

REVOKE ALL ON
    app.usage_recording_generation,
    app.usage_activity_consent,
    app.usage_activity_days,
    app.usage_observed_days,
    app.usage_collection_beats,
    app.usage_intake_gaps,
    app.usage_collection_start,
    app.usage_intake_canary
FROM PUBLIC;
