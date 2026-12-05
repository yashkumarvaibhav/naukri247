-- A planning lease carries neither provider budget nor permission to send.
ALTER TABLE app.email_alert_preferences
    ADD COLUMN claim_id uuid,
    ADD COLUMN claim_until timestamptz,
    ADD COLUMN checkpoint_attempt_id uuid,
    ADD CONSTRAINT email_alert_claim_pair CHECK ((claim_id IS NULL) = (claim_until IS NULL));

-- Reserved delivery rows continue to mean that a provider request is possible.
-- Preserve V009 reservations and checkpoints conservatively on upgrade.
