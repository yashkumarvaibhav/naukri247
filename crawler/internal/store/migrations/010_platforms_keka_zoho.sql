-- 010: allow Keka and Zoho Recruit boards (02c-1-lite, D-067).
-- 009_published_jobs.sql is already in this tree. The migrator sorts file names,
-- so 010 runs only after 009. This file replaces boards_platform_check and
-- does not change jobs.published_jobs, its indexes, or its grants.
-- Every platform admitted by 007 stays. Darwinbox and Freshteam stay paused.
ALTER TABLE jobs.boards DROP CONSTRAINT boards_platform_check;
ALTER TABLE jobs.boards ADD CONSTRAINT boards_platform_check
    CHECK (platform IN ('greenhouse', 'lever', 'ashby', 'smartrecruiters', 'workday', 'workable', 'jsonld', 'keka', 'zohorecruit'));
