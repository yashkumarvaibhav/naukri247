-- Metadata only. Neither extracted text nor abandoned drafts are persisted.
CREATE TABLE app.resume_uploads (
 id uuid PRIMARY KEY,
 user_id bigint NOT NULL REFERENCES app.users(id) ON DELETE CASCADE,
 object_key text NOT NULL UNIQUE,
 media_type text NOT NULL CHECK (media_type IN ('application/pdf','application/vnd.openxmlformats-officedocument.wordprocessingml.document')),
 size_bytes integer NOT NULL CHECK (size_bytes BETWEEN 1 AND 2097152),
 profile_version bigint NOT NULL CHECK (profile_version > 0),
 created_at timestamptz NOT NULL,
 state text NOT NULL DEFAULT 'pending' CHECK (state IN ('pending','stored'))
);
CREATE INDEX resume_uploads_owner ON app.resume_uploads(user_id);
CREATE TABLE app.resume_limits (
 user_id bigint PRIMARY KEY REFERENCES app.users(id) ON DELETE CASCADE,
 window_start timestamptz NOT NULL,
 attempts integer NOT NULL CHECK (attempts BETWEEN 1 AND 10)
);
