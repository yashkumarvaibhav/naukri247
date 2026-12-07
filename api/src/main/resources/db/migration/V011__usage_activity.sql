-- Opt-in Jobs activity. One account and one IST day. No path, search text, device, or profile fields.
-- Activity, observation and heartbeat rows are left out of the app backup (exclude-table-data).
-- The empty tables stay in the dump so a restore still has the schema. Consent is an account
-- setting and is backed up with the rest of the account.

CREATE TABLE app.usage_activity_consent (
    user_id bigint PRIMARY KEY REFERENCES app.users (id) ON DELETE CASCADE,
    opted_in_at timestamptz NOT NULL
);

CREATE TABLE app.usage_activity_days (
    user_id bigint NOT NULL REFERENCES app.users (id) ON DELETE CASCADE,
    activity_day date NOT NULL,
    PRIMARY KEY (user_id, activity_day)
);

CREATE INDEX usage_activity_day ON app.usage_activity_days (activity_day);

-- A day is inserted here only after the server has seen collection cover that whole IST day.
CREATE TABLE app.usage_observed_days (
    activity_day date PRIMARY KEY
);

-- Heartbeats while collection is enabled. Gaps longer than the collector's allowance stay unobserved.
CREATE TABLE app.usage_collection_beats (
    beat_at timestamptz PRIMARY KEY
);

REVOKE ALL ON
    app.usage_activity_consent,
    app.usage_activity_days,
    app.usage_observed_days,
    app.usage_collection_beats
FROM PUBLIC;
