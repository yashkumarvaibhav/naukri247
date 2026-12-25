-- Extend the existing board check without changing any enrolled board.
ALTER TABLE jobs.boards DROP CONSTRAINT boards_platform_check;
ALTER TABLE jobs.boards ADD CONSTRAINT boards_platform_check
    CHECK (platform IN (
        'greenhouse', 'lever', 'ashby', 'smartrecruiters', 'workday', 'workable', 'jsonld',
        'keka', 'zohorecruit', 'eightfold', 'phenom', 'freshteam', 'recruitee', 'teamtailor', 'careerpage'
    ));
