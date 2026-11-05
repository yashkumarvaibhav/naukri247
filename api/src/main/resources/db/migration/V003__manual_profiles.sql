-- Manual-only profile data. No resume uploads, job dictionary IDs, searches or matching state.
CREATE TABLE app.profiles (
 user_id bigint PRIMARY KEY REFERENCES app.users(id) ON DELETE CASCADE,
 version bigint NOT NULL CHECK (version > 0),
 document jsonb NOT NULL CHECK (jsonb_typeof(document) = 'object'),
 updated_at timestamptz NOT NULL,
 CHECK (octet_length(document::text) <= 262144)
);
