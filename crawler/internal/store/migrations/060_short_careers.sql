-- Keep reviewer, age, judge and career text decisions independent.
SET LOCAL lock_timeout = '2s';
DO $$ BEGIN
    IF EXISTS (SELECT FROM jobs.publication_holds WHERE batch_id='automatic-career-text')
       AND NOT EXISTS (SELECT FROM jobs.schema_migrations WHERE version='060') THEN
        RAISE EXCEPTION 'automatic-career-text batch already exists';
    END IF;
END $$;
DROP INDEX jobs.publication_holds_one_active;
CREATE UNIQUE INDEX publication_holds_one_active ON jobs.publication_holds
    (job_id, (batch_id='automatic-age'), (batch_id='automatic-judge'),
     (batch_id='automatic-career-text')) WHERE active;
