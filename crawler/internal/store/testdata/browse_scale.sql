-- Isolated store database. Represent the synthetic user's empty history.
SET LOCAL jit=off;
CREATE TEMP TABLE job_actions(user_id bigint,job_id bigint) ON COMMIT DROP;
CREATE TEMP TABLE applications(user_id bigint,job_id bigint) ON COMMIT DROP;
INSERT INTO jobs.companies(name,domain) VALUES ('Example','example.test');
INSERT INTO jobs.boards(company_id,platform,token) VALUES (1,'greenhouse','example');
INSERT INTO jobs.jobs(company_id,title,locations,domains,country_codes,job_type,work_mode,
    posted_at,first_seen_at,description,description_hash,content_hash,tech_unsure,fresher_friendly,details)
SELECT 1,CASE WHEN k%34=0 THEN 'Java Engineer ' WHEN k%5=0 THEN 'Python Developer '
              ELSE 'Data Engineer ' END||k,
    ARRAY[CASE WHEN k%2=0 THEN 'Bengaluru' ELSE 'Pune' END],
    ARRAY[CASE WHEN k%7=0 THEN 'hardware_electronics' ELSE 'software_it' END],
    CASE WHEN i<=35836 THEN '{IN}' ELSE '{US}' END::text[],
    CASE WHEN k%179=0 THEN 'internship' ELSE 'full-time' END,'onsite',
    now()-interval '1 day',now(),body,sha256(body),sha256(i::text::bytea),
    -- Exercise lazy role lookups inside candidates and on the internship
    -- page, but not the Java page. Also reject 1916 unsure jobs outright.
    i<=1915 OR i=26134 OR i BETWEEN 26309 AND 28224,
    k%3=0 OR k%179=0,'{"fresher_friendly_reason":{"value":"internship"}}'
FROM generate_series(1,41853) i
-- 644 triples and 197 pairs. Another 1445 held siblings share these keys.
CROSS JOIN LATERAL (SELECT CASE WHEN i<=1932 THEN (i+2)/3 WHEN i<=2326 THEN 644+(i-1931)/2
    WHEN i BETWEEN 28225 AND 29669 THEN 1+i%841 ELSE i END AS k) x
CROSS JOIN LATERAL (SELECT (SELECT string_agg(sha256((k||'-'||n)::bytea),''::bytea)
    FROM generate_series(1,42) n) AS body) d;
INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,content_hash,last_seen_at)
SELECT 1+(i-1)%41853,1,i::text,sha256(i::text::bytea),now() FROM generate_series(1,43081) i;
INSERT INTO jobs.last_checked_backfill DEFAULT VALUES;
INSERT INTO jobs.publication_holds(job_id,reason,batch_id)
SELECT i,'fixture','speed' FROM generate_series(28225,35836) i;
INSERT INTO jobs.job_vectors(job_id,model,recipe,text_hash,vector,text_chars)
SELECT id,'BAAI/bge-small-en-v1.5','r1',jobs.job_text_hash(title,description_hash),
       decode(repeat('01',384),'hex'),200 FROM jobs.jobs WHERE id<=40209;
INSERT INTO jobs.job_roles(job_id,labels,best,gap,table_version,lead)
SELECT id,'{backend}','backend',0.1,'test',CASE WHEN id<=26308
    OR id BETWEEN 28225 AND 28263 THEN 0.3 ELSE 0 END FROM jobs.jobs WHERE id<=40209;
UPDATE jobs.hidden_tech SET enabled=true;
INSERT INTO jobs.legacy_job_dates
SELECT id,company_id,posted_at,'{"kind":"posted","source":"lever.createdAt","creation":true,"precision":"instant"}'
FROM jobs.jobs WHERE id<=1061;
ANALYZE jobs.jobs, jobs.job_sources, jobs.job_roles, jobs.legacy_job_dates, jobs.publication_holds;
SELECT jobs.prepare_browse();
ANALYZE jobs.browse_order, jobs.browse_dirty, jobs.browse_state;
DO $$
BEGIN
    IF (SELECT count(*) FROM jobs.jobs)<>41853
       OR (SELECT count(*) FROM jobs.job_roles)<>40209
       OR (SELECT count(*) FROM jobs.job_sources)<>43081
       OR (SELECT count(*) FROM jobs.publication_holds)<>7612
       OR (SELECT count(*) FROM jobs.jobs WHERE tech_unsure)<>3832
       OR (SELECT count(*) FROM jobs.browse_order)<>26308
       OR (SELECT count(*) FROM jobs.hidden_tech_picks)<>1916
       OR (SELECT count(*) FROM jobs.hidden_tech_roles)<>26347
       OR (SELECT sum(jsonb_array_length(g)) FROM jobs.browse_state,
           jsonb_array_elements(candidates) g)<>3771
       OR NOT (SELECT count(*)=841 AND sum(cardinality(members))=2326 FROM jobs.published_openings)
    THEN RAISE EXCEPTION 'Wrong publication fixture'; END IF;
END $$;
