-- Pending signup can span verification and optional TOTP. Never infer consent for old flows.
ALTER TABLE app.auth_flows
    ADD COLUMN accepted_at timestamptz,
    ADD COLUMN accepted_terms date,
    ADD COLUMN accepted_privacy date;

CREATE TABLE app.account_consent (
    user_id bigint NOT NULL REFERENCES app.users(id) ON DELETE CASCADE,
    terms_version date NOT NULL,
    privacy_version date NOT NULL,
    accepted_at timestamptz NOT NULL,
    method text NOT NULL CHECK (method IN ('password', 'google', 'reaccept')),
    PRIMARY KEY (user_id, terms_version)
);

CREATE FUNCTION app.protect_account_consent() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'UPDATE' OR EXISTS (SELECT FROM app.users WHERE id = OLD.user_id) THEN
        RAISE EXCEPTION 'Account consent is append-only';
    END IF;
    RETURN OLD;
END;
$$;
CREATE TRIGGER protect_account_consent BEFORE UPDATE OR DELETE ON app.account_consent
    FOR EACH ROW EXECUTE FUNCTION app.protect_account_consent();
