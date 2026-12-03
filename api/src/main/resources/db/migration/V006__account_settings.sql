CREATE TABLE app.account_step_up (
 session_id uuid NOT NULL REFERENCES app.sessions(id) ON DELETE CASCADE,
 purpose text NOT NULL CHECK (purpose IN ('password','two_step_on','two_step_off','recovery','delete')),
 expires_at timestamptz NOT NULL,
 PRIMARY KEY (session_id,purpose)
);

CREATE TABLE app.account_totp_setup (
 session_id uuid PRIMARY KEY REFERENCES app.sessions(id) ON DELETE CASCADE,
 secret_enc text NOT NULL,
 confirmed_step bigint,
 expires_at timestamptz NOT NULL
);

CREATE TABLE app.account_totp_recovery (
 session_id uuid NOT NULL REFERENCES app.account_totp_setup(session_id) ON DELETE CASCADE,
 code_hash text NOT NULL,
 PRIMARY KEY (session_id,code_hash)
);

ALTER TABLE app.email_codes DROP CONSTRAINT email_codes_purpose_check;
ALTER TABLE app.email_codes ADD CONSTRAINT email_codes_purpose_check CHECK (
 purpose IN ('signup','reset','step_up_password','step_up_two_step_on','step_up_two_step_off','step_up_recovery','step_up_delete')
);

CREATE INDEX account_auth_flow_owner ON app.auth_flows(user_id);
CREATE INDEX account_auth_flow_email ON app.auth_flows(email);
CREATE INDEX account_security_log_owner ON app.security_log(user_id);

-- The outbox survives account deletion. Its only payload is the storage object key.
CREATE TABLE app.resume_delete_queue (
 object_key text PRIMARY KEY,
 requested_at timestamptz NOT NULL,
 next_attempt_at timestamptz NOT NULL,
 alerted_at timestamptz
);

CREATE INDEX resume_delete_due ON app.resume_delete_queue(next_attempt_at);
CREATE INDEX resume_delete_overdue ON app.resume_delete_queue(requested_at) WHERE alerted_at IS NULL;

-- Keep only the network side of a deleted account's rolling abuse limits.
CREATE TABLE app.erased_account_ip_attempts (
 kind text NOT NULL CHECK (kind IN ('email','password','factor')),
 ip_hash text NOT NULL,
 attempted_at timestamptz NOT NULL,
 failed boolean NOT NULL
);
CREATE INDEX erased_account_ip_window ON app.erased_account_ip_attempts(kind,ip_hash,attempted_at);
CREATE INDEX erased_account_ip_cleanup ON app.erased_account_ip_attempts(attempted_at);
