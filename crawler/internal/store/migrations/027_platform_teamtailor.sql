-- Admit the Teamtailor public RSS reader.
-- Migration 026 remains the Recruitee check. Migration 025 stays reserved and is not created.
ALTER TABLE jobs.boards DROP CONSTRAINT boards_platform_check;
ALTER TABLE jobs.boards ADD CONSTRAINT boards_platform_check
    CHECK (platform IN (
        'greenhouse', 'lever', 'ashby', 'smartrecruiters', 'workday', 'workable', 'jsonld',
        'keka', 'zohorecruit', 'eightfold', 'phenom', 'freshteam', 'recruitee', 'teamtailor'
    ));
