-- Public profiles, privacy consent history, 3-state alert choices, default alert schedule,
-- widened daily alert cap, and resumable privacy-notice mail campaign.
-- Additive only: the previous API continues to operate against V014 without changes.

-- Allow composite foreign key so a user's chosen public resume can only belong to that user.
ALTER TABLE app.resume_uploads
    ADD CONSTRAINT resume_uploads_id_user_unique UNIQUE (id, user_id);

-- Visibility settings per account. Absence of a row means page public, all contact details
-- and resume file hidden (defaults).
CREATE TABLE app.profile_visibility (
    user_id bigint PRIMARY KEY REFERENCES app.users(id) ON DELETE CASCADE,
    version bigint NOT NULL CHECK (version > 0),
    page_public boolean NOT NULL DEFAULT true,
    show_phone boolean NOT NULL DEFAULT false,
    show_email boolean NOT NULL DEFAULT false,
    show_city boolean NOT NULL DEFAULT false,
    show_links boolean NOT NULL DEFAULT false,
    show_resume boolean NOT NULL DEFAULT false,
    public_resume_id uuid,
    updated_at timestamptz NOT NULL,
    FOREIGN KEY (public_resume_id, user_id)
        REFERENCES app.resume_uploads(id, user_id)
        ON DELETE SET NULL (public_resume_id)
);

-- Append-only consent records keyed by (user_id, terms_version, privacy_version) so a new
-- privacy version is always recorded even when terms_version stays the same, while keeping
-- app.account_consent's (user_id, terms_version) primary key intact for older API builds.
CREATE TABLE app.account_privacy_consent (
    user_id bigint NOT NULL REFERENCES app.users(id) ON DELETE CASCADE,
    terms_version date NOT NULL,
    privacy_version date NOT NULL,
    accepted_at timestamptz NOT NULL,
    method text NOT NULL CHECK (method IN ('password', 'google', 'reaccept')),
    PRIMARY KEY (user_id, terms_version, privacy_version)
);

CREATE FUNCTION app.protect_account_privacy_consent() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'UPDATE' OR EXISTS (SELECT FROM app.users WHERE id = OLD.user_id) THEN
        RAISE EXCEPTION 'Account privacy consent is append-only';
    END IF;
    RETURN OLD;
END;
$$;

CREATE TRIGGER protect_account_privacy_consent
    BEFORE UPDATE OR DELETE ON app.account_privacy_consent
    FOR EACH ROW EXECUTE FUNCTION app.protect_account_privacy_consent();

-- Person's own alert choice, stored apart from any plan/entitlement check.
-- Absence of a row means 'unset' (never chosen).
CREATE TABLE app.email_alert_choices (
    user_id bigint PRIMARY KEY REFERENCES app.users(id) ON DELETE CASCADE,
    version bigint NOT NULL CHECK (version > 0),
    choice text NOT NULL CHECK (choice IN ('unset', 'on', 'off')),
    updated_at timestamptz NOT NULL
);

-- Accounts that had alert delivery activity before V014 and no active preference row
-- now are conservatively recorded as 'off' so default alerts never turn them back on.
INSERT INTO app.email_alert_choices (user_id, version, choice, updated_at)
SELECT DISTINCT d.user_id, 1, 'off', now()
FROM app.email_alert_deliveries d
WHERE NOT EXISTS (
    SELECT 1 FROM app.email_alert_preferences p WHERE p.user_id = d.user_id
)
ON CONFLICT (user_id) DO NOTHING;

DO $$
BEGIN
    IF to_regclass('jobs.email_delivery_events') IS NOT NULL THEN
        INSERT INTO app.email_alert_choices (user_id, version, choice, updated_at)
        SELECT DISTINCT e.account_id, 1, 'off', now()
        FROM jobs.email_delivery_events e
        JOIN app.users u ON u.id = e.account_id
        WHERE e.type = 'digest'
          AND e.account_id IS NOT NULL
          AND NOT EXISTS (
              SELECT 1 FROM app.email_alert_preferences p WHERE p.user_id = e.account_id
          )
        ON CONFLICT (user_id) DO NOTHING;
    END IF;
END $$;

-- Track when an alert mail was last sent for fair oldest-waiter-first scheduling.
ALTER TABLE app.email_alert_preferences
    ADD COLUMN last_sent_at timestamptz;

-- Default-on alert schedule kept separate from app.email_alert_preferences so an older API
-- build or JudgeSweep never sends or sweeps default-only accounts when the switch is off.
CREATE TABLE app.email_alert_default_schedule (
    user_id bigint PRIMARY KEY REFERENCES app.users(id) ON DELETE CASCADE,
    consent_id uuid NOT NULL DEFAULT gen_random_uuid(),
    opted_in_at timestamptz NOT NULL,
    next_check_at timestamptz NOT NULL,
    seen_through_id bigint NOT NULL DEFAULT 0 CHECK (seen_through_id >= 0),
    claim_id uuid,
    claim_until timestamptz,
    checkpoint_attempt_id uuid,
    judge_until timestamptz,
    last_sent_at timestamptz,
    CONSTRAINT email_alert_default_claim_pair CHECK ((claim_id IS NULL) = (claim_until IS NULL))
);
CREATE INDEX email_alert_default_due ON app.email_alert_default_schedule (next_check_at, user_id);

-- Widen daily alert attempt cap from 10 to 70 (API enforces 10 when switch is off, 70 when on).
-- Track privacy-change mail attempts in the same UTC-day row so alerts and privacy mails share
-- one lock and can never exceed 70 combined (or 40 privacy) per UTC day concurrently.
ALTER TABLE app.email_alert_budget
    DROP CONSTRAINT IF EXISTS email_alert_budget_attempts_check;
ALTER TABLE app.email_alert_budget
    ADD CONSTRAINT email_alert_budget_attempts_check CHECK (attempts BETWEEN 0 AND 70),
    ADD COLUMN privacy_attempts integer NOT NULL DEFAULT 0 CHECK (privacy_attempts BETWEEN 0 AND 40);

-- Owner-triggered, resumable privacy-notice mail campaign (at most 40/UTC day, once per account).
-- Daily counts live on app.email_alert_budget so both mailers share one UTC-day limit.
CREATE TABLE app.privacy_mail_campaign (
    singleton boolean PRIMARY KEY CHECK (singleton),
    state text NOT NULL CHECK (state IN ('idle', 'running', 'stopped', 'done')),
    started_at timestamptz,
    stopped_at timestamptz,
    updated_at timestamptz NOT NULL,
    paused_until timestamptz NOT NULL DEFAULT '-infinity',
    privacy_version date,
    terms_version date
);
INSERT INTO app.privacy_mail_campaign (singleton, state, updated_at, paused_until)
VALUES (true, 'idle', '-infinity', '-infinity');

CREATE TABLE app.privacy_mail_deliveries (
    user_id bigint PRIMARY KEY REFERENCES app.users(id) ON DELETE CASCADE,
    attempt_id uuid NOT NULL UNIQUE,
    utc_day date NOT NULL,
    reserved_at timestamptz NOT NULL,
    outcome text NOT NULL CHECK (outcome IN ('reserved', 'accepted', 'failed'))
);
CREATE INDEX privacy_mail_deliveries_day ON app.privacy_mail_deliveries (utc_day);

REVOKE ALL ON
    app.profile_visibility,
    app.account_privacy_consent,
    app.email_alert_choices,
    app.email_alert_default_schedule,
    app.privacy_mail_campaign,
    app.privacy_mail_deliveries
FROM PUBLIC;
