-- Admit qualifying public Darwinbox careers boards.
ALTER TABLE jobs.boards DROP CONSTRAINT boards_platform_check;
ALTER TABLE jobs.boards ADD CONSTRAINT boards_platform_check
    CHECK (platform IN ('greenhouse', 'lever', 'ashby', 'smartrecruiters', 'workday', 'workable', 'jsonld', 'keka', 'zohorecruit', 'eightfold', 'phenom', 'freshteam', 'darwinbox'));
