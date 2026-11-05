-- The production administrator provisions app for the API role. Avoid issuing CREATE SCHEMA
-- even with IF NOT EXISTS when it exists: PostgreSQL requires database CREATE before that check.
DO $$ BEGIN
 IF to_regnamespace('app') IS NULL THEN CREATE SCHEMA app; END IF;
END $$;
CREATE TABLE app.users (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 email text NOT NULL UNIQUE CHECK (email = lower(email)),
 email_verified_at timestamptz NOT NULL,
 username text UNIQUE CHECK (username ~ '^[a-z0-9._-]{3,30}$'),
 google_sub text UNIQUE,
 created_at timestamptz NOT NULL, last_login_at timestamptz NOT NULL,
 status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','locked','deleting'))
);
-- username NULL is ONLY constrained onboarding. Immutability also holds outside the application.
CREATE FUNCTION app.immutable_identity() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF NEW.email IS DISTINCT FROM OLD.email OR (OLD.username IS NOT NULL AND NEW.username IS DISTINCT FROM OLD.username)
 THEN RAISE EXCEPTION 'identity is immutable'; END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER immutable_identity BEFORE UPDATE ON app.users FOR EACH ROW EXECUTE FUNCTION app.immutable_identity();
CREATE TABLE app.sessions (
 token_hash text PRIMARY KEY, id uuid NOT NULL UNIQUE, user_id bigint NOT NULL REFERENCES app.users(id),
 created_at timestamptz NOT NULL, last_seen_at timestamptz NOT NULL, expires_at timestamptz NOT NULL
);
CREATE INDEX ON app.sessions(user_id);
CREATE TABLE app.preauth (token_hash text PRIMARY KEY, expires_at timestamptz NOT NULL);
CREATE TABLE app.code_requests (
 id uuid PRIMARY KEY, email text NOT NULL, ip_hash text NOT NULL, requested_at timestamptz NOT NULL
);
CREATE INDEX ON app.code_requests(email, requested_at);
CREATE INDEX ON app.code_requests(ip_hash, requested_at);
CREATE TABLE app.email_codes (
 email text PRIMARY KEY, purpose text NOT NULL CHECK (purpose = 'signin'), request_id uuid NOT NULL UNIQUE,
 code_hash text NOT NULL, expires_at timestamptz NOT NULL,
 attempts integer NOT NULL DEFAULT 0 CHECK (attempts BETWEEN 0 AND 5),
 state text NOT NULL CHECK (state IN ('pending','active','used','failed'))
);
CREATE TABLE app.google_flows (
 state_hash text PRIMARY KEY, preauth_hash text NOT NULL, nonce_hash text NOT NULL, verifier text NOT NULL,
 expires_at timestamptz NOT NULL
);
CREATE TABLE app.security_log (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, user_id bigint REFERENCES app.users(id),
 event text NOT NULL, created_at timestamptz NOT NULL
);
