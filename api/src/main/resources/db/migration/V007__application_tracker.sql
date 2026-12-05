CREATE TABLE app.job_actions (
    user_id bigint NOT NULL REFERENCES app.users(id) ON DELETE CASCADE,
    job_id bigint NOT NULL CHECK (job_id > 0),
    visibility text NOT NULL CHECK (visibility IN ('hidden', 'not_interested')),
    PRIMARY KEY (user_id, job_id)
);

-- Snapshot lives with the application. There is no FK or write from the jobs schema.
CREATE TABLE app.applications (
    id uuid PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES app.users(id) ON DELETE CASCADE,
    job_id bigint NOT NULL CHECK (job_id > 0),
    status text NOT NULL CHECK (status IN
      ('saved', 'applied', 'assessment', 'interview', 'offer', 'rejected', 'withdrawn', 'no_reply')),
    version integer NOT NULL DEFAULT 1,
    title varchar(300) NOT NULL,
    company varchar(200) NOT NULL,
    location varchar(480) NOT NULL,
    job_link varchar(2000) NOT NULL,
    description varchar(1000) NOT NULL,
    applied_on date,
    applied_at_url varchar(2000),
    referral_person varchar(120),
    referral_contact varchar(254),
    referral_status text CHECK (referral_status IN ('asked', 'referred', 'declined')),
    notes varchar(4000),
    next_step varchar(240),
    next_step_on date,
    resume_version varchar(120),
    updated_at timestamptz NOT NULL,
    UNIQUE (user_id, job_id)
);

CREATE INDEX applications_by_job ON app.applications(job_id);
CREATE INDEX job_actions_by_job ON app.job_actions(job_id);

CREATE TABLE app.application_status_history (
    application_id uuid NOT NULL REFERENCES app.applications(id) ON DELETE CASCADE,
    version integer NOT NULL,
    status text NOT NULL CHECK (status IN
      ('saved', 'applied', 'assessment', 'interview', 'offer', 'rejected', 'withdrawn', 'no_reply')),
    changed_at timestamptz NOT NULL,
    PRIMARY KEY (application_id, version)
);
