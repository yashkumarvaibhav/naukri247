-- Coverage expansion only. Existing job/filter/extraction columns are unchanged.
ALTER TABLE jobs.boards DROP CONSTRAINT boards_platform_check;
ALTER TABLE jobs.boards ADD CONSTRAINT boards_platform_check
    CHECK (platform IN ('greenhouse', 'lever', 'ashby', 'smartrecruiters', 'workday', 'workable', 'jsonld'));
