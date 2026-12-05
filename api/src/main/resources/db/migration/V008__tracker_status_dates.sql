-- Existing steps retain their recorded-day fallback.
ALTER TABLE app.application_status_history ADD COLUMN happened_on date;
ALTER TABLE app.applications ADD COLUMN no_reply_dismissed boolean NOT NULL DEFAULT false;
