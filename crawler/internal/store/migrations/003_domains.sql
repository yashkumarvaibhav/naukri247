-- domains[] and subdomains[] replace the single tech_category (CR-6, CR-7).
-- department and team are the board's own fields (EX-F4).

ALTER TABLE jobs.jobs
    ADD COLUMN IF NOT EXISTS domains text[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS subdomains text[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS department text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS team text NOT NULL DEFAULT '';

UPDATE jobs.jobs SET
    domains = CASE
        WHEN tech_category = 'hardware_embedded' THEN ARRAY['hardware_electronics']::text[]
        ELSE ARRAY['software_it']::text[]
    END,
    subdomains = CASE tech_category
        WHEN 'software' THEN ARRAY['software_general']::text[]
        WHEN 'data' THEN ARRAY['data_analytics']::text[]
        WHEN 'ml_ai' THEN ARRAY['ai_ml']::text[]
        WHEN 'devops_sre_cloud' THEN ARRAY['devops_cloud']::text[]
        WHEN 'qa_test' THEN ARRAY['qa_test']::text[]
        WHEN 'security' THEN ARRAY['security']::text[]
        WHEN 'hardware_embedded' THEN ARRAY['hardware_general']::text[]
        WHEN 'it_support' THEN ARRAY['it_systems']::text[]
        WHEN 'product_management' THEN ARRAY['product_management']::text[]
        WHEN 'ui_ux' THEN ARRAY['ui_ux']::text[]
        WHEN 'technical_program' THEN ARRAY['technical_program']::text[]
        ELSE ARRAY['software_general']::text[]
    END,
    tech_unsure = tech_unsure OR tech_category = 'unsure'
WHERE domains = '{}';

ALTER TABLE jobs.jobs DROP COLUMN tech_category;

ALTER TABLE jobs.job_search
    ADD COLUMN IF NOT EXISTS subdomains text[] NOT NULL DEFAULT '{}';

UPDATE jobs.job_search AS s
SET subdomains = j.subdomains
FROM jobs.jobs AS j
WHERE j.id = s.job_id AND s.subdomains = '{}';

ALTER TABLE jobs.job_search DROP COLUMN tech_category;
