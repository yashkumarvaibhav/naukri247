-- No production account rollout has happened. A legacy incomplete user must be reviewed,
-- not silently converted into a completed identity with an invented username/name.
ALTER TABLE app.users ADD COLUMN full_name text NOT NULL;
ALTER TABLE app.users ALTER COLUMN username SET NOT NULL;
ALTER TABLE app.users ADD COLUMN password_hash text;
ALTER TABLE app.users ADD COLUMN totp_secret_enc text;
ALTER TABLE app.users ADD COLUMN totp_enabled_at timestamptz;
ALTER TABLE app.users ADD COLUMN last_totp_step bigint NOT NULL DEFAULT -1;
ALTER TABLE app.users ADD COLUMN auth_version bigint NOT NULL DEFAULT 0;
ALTER TABLE app.users ADD COLUMN profile_prompt_ack_at timestamptz;
ALTER TABLE app.users ADD CONSTRAINT full_name_length CHECK(length(full_name) BETWEEN 2 AND 120);
-- Invalidate the superseded ephemeral passwordless codes, without refunding quota records.
DELETE FROM app.email_codes;
ALTER TABLE app.email_codes DROP CONSTRAINT email_codes_pkey;
ALTER TABLE app.email_codes DROP CONSTRAINT email_codes_purpose_check;
ALTER TABLE app.email_codes ADD CONSTRAINT email_codes_pkey PRIMARY KEY(email,purpose);
ALTER TABLE app.email_codes ADD CONSTRAINT email_codes_purpose_check CHECK(purpose IN ('signup','reset'));
ALTER TABLE app.email_codes ADD COLUMN flow_id uuid NOT NULL;
CREATE TABLE app.auth_flows (
 id uuid PRIMARY KEY, preauth_hash text NOT NULL UNIQUE, kind text NOT NULL CHECK(kind IN ('signup','google','login','reset')),
 stage text NOT NULL, username text, full_name text, email text, password_hash text, google_sub text,
 user_id bigint REFERENCES app.users(id), auth_version bigint,
 totp_secret_enc text, confirmed_step bigint, attempts integer NOT NULL DEFAULT 0,
 created_at timestamptz NOT NULL, expires_at timestamptz NOT NULL
);
CREATE TABLE app.username_claims (
 username text PRIMARY KEY, flow_id uuid NOT NULL UNIQUE REFERENCES app.auth_flows(id) ON DELETE CASCADE,
 expires_at timestamptz NOT NULL
);
CREATE TABLE app.pending_recovery_codes (
 flow_id uuid NOT NULL REFERENCES app.auth_flows(id) ON DELETE CASCADE, code_hash text NOT NULL,
 PRIMARY KEY(flow_id,code_hash)
);
CREATE TABLE app.recovery_codes (
 user_id bigint NOT NULL REFERENCES app.users(id), code_hash text NOT NULL,
 PRIMARY KEY(user_id,code_hash)
);
CREATE TABLE app.password_attempts (
 id uuid PRIMARY KEY, identity_hash text NOT NULL, ip_hash text NOT NULL,
 attempted_at timestamptz NOT NULL, failed boolean NOT NULL DEFAULT true
);
CREATE INDEX ON app.password_attempts(identity_hash,attempted_at);
CREATE INDEX ON app.password_attempts(ip_hash,attempted_at);
CREATE TABLE app.factor_attempts (
 id uuid PRIMARY KEY, identity_hash text NOT NULL, ip_hash text NOT NULL, attempted_at timestamptz NOT NULL
);
CREATE INDEX ON app.factor_attempts(identity_hash,attempted_at);
CREATE INDEX ON app.factor_attempts(ip_hash,attempted_at);
CREATE TABLE app.claim_attempts (id uuid PRIMARY KEY,ip_hash text NOT NULL,attempted_at timestamptz NOT NULL);
CREATE INDEX ON app.claim_attempts(ip_hash,attempted_at);
CREATE INDEX ON app.auth_flows(expires_at);
CREATE INDEX ON app.security_log(created_at);
