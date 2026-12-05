-- Account-bound state is owned by the API role in app and erased with the account.
CREATE TABLE app.email_alert_preferences (
    user_id bigint PRIMARY KEY REFERENCES app.users(id) ON DELETE CASCADE,
    consent_id uuid NOT NULL DEFAULT gen_random_uuid(),
    opted_in_at timestamptz NOT NULL,
    next_check_at timestamptz NOT NULL,
    seen_through_id bigint NOT NULL DEFAULT 0 CHECK (seen_through_id >= 0)
);
CREATE INDEX email_alert_due ON app.email_alert_preferences (next_check_at, user_id);

CREATE TABLE app.email_alert_deliveries (
    id uuid PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES app.users(id) ON DELETE CASCADE,
    ist_day date NOT NULL,
    reserved_at timestamptz NOT NULL,
    outcome text NOT NULL CHECK (outcome IN ('reserved','accepted','uncertain','cancelled','rejected'))
);
CREATE INDEX email_alert_deliveries_owner ON app.email_alert_deliveries (user_id);
CREATE INDEX email_alert_deliveries_age ON app.email_alert_deliveries (reserved_at);
CREATE UNIQUE INDEX email_alert_delivery_day
    ON app.email_alert_deliveries (user_id, ist_day)
    WHERE outcome IN ('reserved','accepted','uncertain');

-- Anonymous UTC provider budget. Erasing an account must not refund provider capacity.
CREATE TABLE app.email_alert_budget (
    singleton boolean PRIMARY KEY CHECK (singleton),
    utc_day date NOT NULL,
    attempts integer NOT NULL CHECK (attempts BETWEEN 0 AND 10),
    next_attempt_at timestamptz NOT NULL
);
INSERT INTO app.email_alert_budget VALUES (true, '-infinity', 0, '-infinity');

REVOKE ALL ON app.email_alert_preferences, app.email_alert_deliveries, app.email_alert_budget FROM PUBLIC;
