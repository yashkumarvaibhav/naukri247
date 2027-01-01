-- Run in one transaction, with crawls stopped.
-- Keep the pre-058 migrator during rollback and run prepare-browse after commit.
SET LOCAL lock_timeout = '2s';

DO $$
BEGIN
    IF EXISTS (SELECT FROM jobs.schema_migrations WHERE version>'058') THEN
        RAISE EXCEPTION 'Later migrations installed';
    END IF;
END $$;

DROP INDEX IF EXISTS jobs.jobs_company_id;
DELETE FROM jobs.schema_migrations WHERE version='058';
