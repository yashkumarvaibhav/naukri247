CREATE SEQUENCE app.search_preference_version;

CREATE TABLE app.search_preferences (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id bigint NOT NULL REFERENCES app.users(id) ON DELETE CASCADE,
    name text CHECK (name IS NULL OR (char_length(name) BETWEEN 1 AND 60 AND lower(name) <> 'default search')),
    version bigint NOT NULL DEFAULT nextval('app.search_preference_version') CHECK (version > 0),
    filters jsonb NOT NULL CHECK (jsonb_typeof(filters) = 'object' AND octet_length(filters::text) <= 16384)
);

ALTER SEQUENCE app.search_preference_version OWNED BY app.search_preferences.version;

CREATE UNIQUE INDEX search_preferences_owner_name
    ON app.search_preferences (user_id, lower(name)) NULLS NOT DISTINCT;
