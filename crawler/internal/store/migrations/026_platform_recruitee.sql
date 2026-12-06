-- Admit the Recruitee company XML reader.
-- Migration 025 stays reserved for Darwinbox and is not created here.
ALTER TABLE jobs.boards DROP CONSTRAINT boards_platform_check;
ALTER TABLE jobs.boards ADD CONSTRAINT boards_platform_check
    CHECK (platform IN (
        'greenhouse', 'lever', 'ashby', 'smartrecruiters', 'workday', 'workable', 'jsonld',
        'keka', 'zohorecruit', 'eightfold', 'phenom', 'freshteam', 'recruitee'
    ));
