-- 02c-1: allow the Keka and Zoho Recruit connectors. Every earlier value stays.
-- 008/009 are reserved for other branches; the migrator applies each missing version,
-- so this file may run before them. A later platform CHECK must keep keka and zohorecruit.
ALTER TABLE jobs.boards DROP CONSTRAINT boards_platform_check;
ALTER TABLE jobs.boards ADD CONSTRAINT boards_platform_check
    CHECK (platform IN ('greenhouse', 'lever', 'ashby', 'smartrecruiters', 'workday', 'workable', 'jsonld', 'keka', 'zohorecruit'));
