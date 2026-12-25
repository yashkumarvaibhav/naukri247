-- No foreign key or identifier into app. Only the matching projection goes into facts.
SET LOCAL lock_timeout = '2s';
CREATE TABLE jobs.judge_requests (
    token uuid NOT NULL,
    job_id bigint NOT NULL REFERENCES jobs.jobs(id) ON DELETE CASCADE,
    text_version bigint NOT NULL,
    judge_version text NOT NULL,
    facts text NOT NULL CHECK (octet_length(facts) BETWEEN 1 AND 65536),
    queued_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY (token, job_id)
);
CREATE INDEX judge_queue ON jobs.judge_requests (queued_at);
CREATE INDEX judge_request_job ON jobs.judge_requests (job_id);
CREATE TABLE jobs.judge_answers (
    token uuid NOT NULL,
    job_id bigint NOT NULL REFERENCES jobs.jobs(id) ON DELETE CASCADE,
    text_version bigint NOT NULL,
    judge_version text NOT NULL,
    grade double precision NOT NULL CHECK (grade BETWEEN 0 AND 3),
    PRIMARY KEY (token, job_id, text_version, judge_version)
);
CREATE INDEX judge_answer_job ON jobs.judge_answers (job_id);
CREATE TABLE jobs.judge_state (
    singleton boolean PRIMARY KEY CHECK (singleton),
    last_run timestamptz,
    utc_day date NOT NULL DEFAULT '-infinity',
    answered integer NOT NULL DEFAULT 0 CHECK (answered >= 0)
);
INSERT INTO jobs.judge_state(singleton) VALUES (true);
REVOKE ALL ON jobs.judge_requests, jobs.judge_answers, jobs.judge_state FROM PUBLIC;
-- The table owner needs TRUNCATE for catalog resets and DELETE plus job_id for FK cascades.
REVOKE INSERT, UPDATE ON jobs.judge_requests FROM CURRENT_USER;
REVOKE SELECT, UPDATE ON jobs.judge_answers FROM CURRENT_USER;
GRANT SELECT (job_id) ON jobs.judge_answers TO CURRENT_USER;
DO $$
BEGIN
    IF to_regrole('naukri247_api') IS NOT NULL THEN
        GRANT INSERT, DELETE ON jobs.judge_requests TO naukri247_api;
        -- Predicate columns for scoped deletion, outstanding count and idempotent refill.
        GRANT SELECT (token,job_id,text_version,judge_version) ON jobs.judge_requests TO naukri247_api;
        GRANT SELECT, DELETE ON jobs.judge_answers TO naukri247_api;
        GRANT SELECT (last_run) ON jobs.judge_state TO naukri247_api;
    END IF;
END $$;
