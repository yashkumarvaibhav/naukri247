CREATE TABLE app.judge_keys (
    user_id bigint NOT NULL REFERENCES app.users(id) ON DELETE CASCADE,
    token uuid UNIQUE NOT NULL DEFAULT gen_random_uuid(),
    fingerprint text NOT NULL,
    last_used bigserial NOT NULL,
    PRIMARY KEY (user_id, fingerprint)
);
REVOKE ALL ON app.judge_keys FROM PUBLIC;
ALTER TABLE app.email_alert_preferences ADD COLUMN judge_until timestamptz;

-- A worker must DELETE the request to publish. Delete requests first so a racing
-- publication either loses its request or commits before the answer cleanup.
CREATE FUNCTION app.erase_judge_rows() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    DELETE FROM jobs.judge_requests WHERE token = OLD.token;
    DELETE FROM jobs.judge_answers WHERE token = OLD.token;
    RETURN OLD;
END $$;
CREATE TRIGGER erase_judge_rows AFTER DELETE ON app.judge_keys
FOR EACH ROW EXECUTE FUNCTION app.erase_judge_rows();

CREATE FUNCTION app.invalidate_judge_key() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    DELETE FROM app.judge_keys WHERE user_id = COALESCE(NEW.user_id, OLD.user_id);
    RETURN NULL;
END $$;
CREATE TRIGGER invalidate_profile_judge AFTER UPDATE OR DELETE ON app.profiles
FOR EACH ROW EXECUTE FUNCTION app.invalidate_judge_key();
CREATE TRIGGER invalidate_default_judge AFTER INSERT OR UPDATE ON app.search_preferences
FOR EACH ROW WHEN (NEW.name IS NULL) EXECUTE FUNCTION app.invalidate_judge_key();
CREATE TRIGGER remove_default_judge AFTER DELETE ON app.search_preferences
FOR EACH ROW WHEN (OLD.name IS NULL) EXECUTE FUNCTION app.invalidate_judge_key();

-- One completed default pass per catalog timestamp, including across API restarts.
CREATE TABLE app.judge_refresh (
    user_id bigint PRIMARY KEY REFERENCES app.users(id) ON DELETE CASCADE,
    refreshed_at timestamptz NOT NULL
);
REVOKE ALL ON app.judge_refresh FROM PUBLIC;
