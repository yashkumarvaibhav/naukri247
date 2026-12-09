-- 031: admin suite core (AS-1..AS-5). Additive. No app-schema dependency:
-- Flyway creates app.users after this file on a fresh API database.
-- Account ids are bigint values the API checks. There is no foreign key.
-- The crawler reads jobs.admin_controls only. A missing table means not paused.
-- 029 and 030 stay reserved.

CREATE TABLE IF NOT EXISTS jobs.admin_sessions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    token_hash text NOT NULL UNIQUE,
    account_id bigint NOT NULL,
    regular_session_id uuid NOT NULL,
    created_at timestamptz NOT NULL,
    last_seen_at timestamptz NOT NULL,
    idle_expires_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    step_up_until timestamptz,
    revoked_at timestamptz
);

CREATE INDEX IF NOT EXISTS admin_sessions_account
    ON jobs.admin_sessions (account_id) WHERE revoked_at IS NULL;
CREATE INDEX IF NOT EXISTS admin_sessions_regular
    ON jobs.admin_sessions (regular_session_id);

CREATE TABLE IF NOT EXISTS jobs.admin_grants (
    account_id bigint PRIMARY KEY,
    roles text[] NOT NULL,
    granted_by bigint NOT NULL,
    granted_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT admin_grants_roles_check CHECK (
        roles <@ ARRAY['support', 'privacy', 'catalog', 'crawl_ops']::text[]
        AND cardinality(roles) > 0
    )
);

CREATE TABLE IF NOT EXISTS jobs.admin_staff_invites (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    token_hash text NOT NULL UNIQUE,
    email text NOT NULL,
    roles text[] NOT NULL,
    invited_by bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    accepted_at timestamptz,
    accepted_by bigint,
    cancelled_at timestamptz,
    CONSTRAINT admin_staff_invites_roles_check CHECK (
        roles <@ ARRAY['support', 'privacy', 'catalog', 'crawl_ops']::text[]
        AND cardinality(roles) > 0
    )
);

CREATE INDEX IF NOT EXISTS admin_staff_invites_email
    ON jobs.admin_staff_invites (email);

-- Append-only. The API login receives INSERT and SELECT only.
CREATE TABLE IF NOT EXISTS jobs.admin_audit_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    at timestamptz NOT NULL DEFAULT now(),
    actor_account_id bigint,
    actor_roles text[] NOT NULL DEFAULT '{}',
    admin_session_id uuid,
    action text NOT NULL,
    target_type text,
    target_id text,
    reason text,
    summary jsonb NOT NULL DEFAULT '{}'::jsonb,
    outcome text NOT NULL CHECK (outcome IN ('ok', 'denied', 'failed')),
    request_id text
);

CREATE INDEX IF NOT EXISTS admin_audit_events_recent
    ON jobs.admin_audit_events (at DESC, id DESC);

CREATE OR REPLACE FUNCTION jobs.admin_audit_append_only() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'admin_audit_events is append-only';
END;
$$;

REVOKE ALL ON FUNCTION jobs.admin_audit_append_only() FROM PUBLIC;

DROP TRIGGER IF EXISTS admin_audit_no_update ON jobs.admin_audit_events;
CREATE TRIGGER admin_audit_no_update
    BEFORE UPDATE OR DELETE ON jobs.admin_audit_events
    FOR EACH ROW EXECUTE FUNCTION jobs.admin_audit_append_only();

CREATE TABLE IF NOT EXISTS jobs.admin_approvals (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    type text NOT NULL CHECK (type IN (
        'catalog_bulk_change', 'board_enrollment', 'privacy_request', 'announcement')),
    payload jsonb NOT NULL,
    payload_sha256 text NOT NULL,
    status text NOT NULL CHECK (status IN ('pending', 'approved', 'rejected', 'expired')),
    proposed_by bigint NOT NULL,
    proposed_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    decided_by bigint,
    decided_at timestamptz,
    decision_reason text
);

CREATE INDEX IF NOT EXISTS admin_approvals_status
    ON jobs.admin_approvals (status, proposed_at DESC);

CREATE TABLE IF NOT EXISTS jobs.admin_controls (
    key text PRIMARY KEY CHECK (key IN ('crawl_scheduled', 'digest_scheduled')),
    paused boolean NOT NULL DEFAULT false,
    reason text,
    changed_by bigint,
    changed_at timestamptz NOT NULL DEFAULT now()
);

INSERT INTO jobs.admin_controls (key)
VALUES ('crawl_scheduled'), ('digest_scheduled')
ON CONFLICT (key) DO NOTHING;

CREATE TABLE IF NOT EXISTS jobs.admin_settings (
    key text PRIMARY KEY,
    value jsonb NOT NULL,
    reason text,
    changed_by bigint,
    changed_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS jobs.admin_announcements (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    body text NOT NULL CHECK (char_length(body) BETWEEN 1 AND 280),
    link_path text,
    starts_at timestamptz,
    ends_at timestamptz,
    status text NOT NULL CHECK (status IN ('draft', 'pending', 'published', 'ended')),
    created_by bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    approval_id uuid,
    published_at timestamptz,
    ended_at timestamptz
);

CREATE INDEX IF NOT EXISTS admin_announcements_published
    ON jobs.admin_announcements (published_at DESC)
    WHERE status = 'published';

CREATE TABLE IF NOT EXISTS jobs.admin_suspensions (
    account_id bigint PRIMARY KEY,
    reason text NOT NULL,
    until timestamptz,
    suspended_by bigint NOT NULL,
    suspended_at timestamptz NOT NULL DEFAULT now(),
    restored_at timestamptz,
    restored_by bigint
);

CREATE TABLE IF NOT EXISTS jobs.admin_pilot_invites (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    token_hash text NOT NULL UNIQUE,
    email text,
    expires_at timestamptz NOT NULL,
    created_by bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    used_at timestamptz,
    used_by bigint,
    revoked_at timestamptz
);

CREATE TABLE IF NOT EXISTS jobs.privacy_requests (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id bigint NOT NULL,
    type text NOT NULL CHECK (type IN ('export', 'erasure', 'correction', 'other')),
    channel text NOT NULL,
    note text,
    status text NOT NULL CHECK (status IN ('received', 'approved', 'rejected', 'fulfilled')),
    approval_id uuid,
    recorded_by bigint NOT NULL,
    recorded_at timestamptz NOT NULL DEFAULT now(),
    fulfilled_by bigint,
    fulfilled_at timestamptz
);

CREATE INDEX IF NOT EXISTS privacy_requests_account
    ON jobs.privacy_requests (account_id, recorded_at DESC);

CREATE TABLE IF NOT EXISTS jobs.job_reports (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id bigint NOT NULL,
    account_id bigint NOT NULL,
    reason text NOT NULL CHECK (reason IN ('scam', 'duplicate', 'broken_link', 'other')),
    note text CHECK (note IS NULL OR char_length(note) <= 500),
    created_at timestamptz NOT NULL DEFAULT now(),
    status text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'resolved'))
);

CREATE INDEX IF NOT EXISTS job_reports_job ON jobs.job_reports (job_id, created_at DESC);

CREATE TABLE IF NOT EXISTS jobs.email_delivery_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id bigint,
    type text NOT NULL CHECK (type IN (
        'verification', 'sign_in_code', 'digest', 'staff_invite', 'other')),
    provider_message_id text,
    status text NOT NULL CHECK (status IN ('accepted', 'failed')),
    at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS email_delivery_events_account
    ON jobs.email_delivery_events (account_id, at DESC);

CREATE TABLE IF NOT EXISTS jobs.admin_backup_codes (
    account_id bigint NOT NULL,
    code_hash text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    used_at timestamptz,
    PRIMARY KEY (account_id, code_hash)
);

REVOKE ALL ON
    jobs.admin_sessions,
    jobs.admin_grants,
    jobs.admin_staff_invites,
    jobs.admin_audit_events,
    jobs.admin_approvals,
    jobs.admin_controls,
    jobs.admin_settings,
    jobs.admin_announcements,
    jobs.admin_suspensions,
    jobs.admin_pilot_invites,
    jobs.privacy_requests,
    jobs.job_reports,
    jobs.email_delivery_events,
    jobs.admin_backup_codes
FROM PUBLIC;

DO $$
BEGIN
    IF to_regrole('naukri247_api') IS NOT NULL THEN
        GRANT SELECT, INSERT, UPDATE, DELETE ON
            jobs.admin_sessions,
            jobs.admin_grants,
            jobs.admin_staff_invites,
            jobs.admin_approvals,
            jobs.admin_controls,
            jobs.admin_settings,
            jobs.admin_announcements,
            jobs.admin_suspensions,
            jobs.admin_pilot_invites,
            jobs.privacy_requests,
            jobs.job_reports,
            jobs.admin_backup_codes
        TO naukri247_api;
        -- Append-only logs. No UPDATE or DELETE.
        GRANT SELECT, INSERT ON jobs.admin_audit_events, jobs.email_delivery_events
            TO naukri247_api;
    ELSE
        RAISE NOTICE 'naukri247_api does not exist here; admin grants skipped';
    END IF;
    IF to_regrole('naukri247_crawler') IS NOT NULL THEN
        GRANT SELECT ON jobs.admin_controls TO naukri247_crawler;
    END IF;
END $$;
