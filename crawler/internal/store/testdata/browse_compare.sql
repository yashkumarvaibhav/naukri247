-- Release comparison SQL, empty synthetic history and root shared block counters.
CREATE TEMP TABLE IF NOT EXISTS measurements(version text,seq int,label text,ms numeric,blocks bigint,probes bigint) ON COMMIT DROP;
DO $compare$
DECLARE
  installed text := (SELECT max(version) FROM jobs.schema_migrations);
  t timestamptz;
  n int := 0;
  plan json;
  item record;
  ordinary text;
  fast text;
  reference_page jsonb;
  prepared_page jsonb;
  reference_all bigint[];
  prepared_all bigint[];
  fast_ms numeric;
  live_groups boolean;
  equal_page boolean;
  equal_all boolean;
  -- Publication.BROWSE_KEYS from the ordinary query. Never read ready matching as truth.
  keys_sql constant text := $keys$
WITH keys AS MATERIALIZED (
  SELECT unnest(d.ids) AS id,p.* FROM (
  SELECT array_agg(id) AS ids,date_kind,date_source,date_value,date_period,date_precision,
         approximate,first_seen_at,after_first_seen,creation_cluster,effective_posted_at,
         posted_within_eligible,freshness_eligible,NULL::boolean AS newness_eligible
  FROM jobs.published_job_dates
  GROUP BY date_kind,date_source,date_value,date_period,date_precision,approximate,
           first_seen_at,after_first_seen,creation_cluster,effective_posted_at,
           posted_within_eligible,freshness_eligible
) d CROSS JOIN LATERAL (
SELECT publication_order,CASE WHEN posting IS NOT NULL THEN date_value END AS verified,
       (discovery AT TIME ZONE 'Asia/Kolkata')::date AS discovered FROM (
  SELECT id, date_kind, date_source, date_value, date_period, date_precision, approximate,
         first_seen_at AS discovery, NOT accepted AS use_discovery,
         CASE WHEN confirmed AND posted_within_eligible THEN effective_posted_at END AS posting,
         confirmed AND newness_eligible AS can_notify,
         CASE WHEN confirmed AND freshness_eligible THEN
           20000000000000000 + (extract(epoch FROM effective_posted_at)*1000000)::bigint
         ELSE 10000000000000000 + CASE WHEN accepted AND date_period IS NOT NULL
           THEN rpad(replace(date_period,'-',''),8,'0')::bigint
           ELSE extract(year FROM evidence_day)::bigint*10000
              + extract(month FROM evidence_day)::bigint*100 + extract(day FROM evidence_day)::bigint
           END
         END AS publication_order
  FROM (
    SELECT checked.*,
           accepted AND date_kind='posted' AND NOT approximate AND NOT creation_cluster
             AND date_precision IN ('day','instant','unknown')
             AND effective_posted_at IS NOT NULL AS confirmed,
           CASE WHEN accepted THEN date_value ELSE seen_day END AS evidence_day
    FROM (
      SELECT facts.*,
             (NOT after_first_seen AND date_kind IN ('posted','online_since')
              AND date_source <> 'first_seen_at'
              AND length(btrim(date_source)) BETWEEN 1 AND 256
              AND (date_source='legacy.posted_at' OR date_source !~* '(^|[._:/ -])(last[_ -]?)?(date[_ -]?)?(updated|modified|edit|edited)([_ -]?(at|on|date|time|gmt))?($|[.+:/ -])')
              AND CASE
                WHEN date_precision IN ('year','month') THEN
                  effective_posted_at IS NULL AND date_value IS NULL
                  AND (approximate OR date_kind='posted')
                  AND left(date_period,4) <> '0000'
                  AND date_period <= to_char(seen_day,'YYYY-MM')
                  AND CASE WHEN date_precision='year' THEN date_period ~ '^[0-9]{4}$'
                           ELSE date_period ~ '^[0-9]{4}-(0[1-9]|1[0-2])$' END
                WHEN approximate THEN date_precision IN ('day','week')
                  AND effective_posted_at IS NULL AND date_value <= seen_day
                WHEN date_kind='online_since' THEN
                  date_precision IN ('instant','day') AND date_value <= seen_day
                WHEN date_precision='day' THEN
                  date_value=(effective_posted_at AT TIME ZONE 'UTC')::date AND date_value <= seen_day
                ELSE date_precision IN ('instant','unknown') AND effective_posted_at <= first_seen_at
                  AND date_value=(effective_posted_at AT TIME ZONE 'Asia/Kolkata')::date
              END) IS TRUE AS accepted
      FROM (
        SELECT NULL::bigint AS id,date_kind,date_source,date_value,date_period,date_precision,approximate,
               first_seen_at,after_first_seen,creation_cluster,effective_posted_at,
               posted_within_eligible,freshness_eligible,newness_eligible,
               (first_seen_at AT TIME ZONE 'Asia/Kolkata')::date AS seen_day

      ) facts OFFSET 0
    ) checked
  ) evidence
) dates OFFSET 0) p
), matches AS MATERIALIZED (
$keys$;
  visible_sql constant text := $visible$
    WHERE NOT EXISTS (SELECT 1 FROM pg_temp.job_actions action
      WHERE action.user_id=-1 AND action.job_id=published_jobs.id)
$visible$;
  families_sql constant text := $families$
), families AS MATERIALIZED (
  SELECT array_agg(id ORDER BY EXISTS (
    SELECT FROM pg_temp.applications a WHERE a.user_id=-1 AND a.job_id=m.id
  ) DESC,verified DESC NULLS LAST,discovered DESC,id) AS members
  FROM matches m JOIN (SELECT group_id AS family,unnest(members) AS id FROM jobs.published_openings) g USING(id)
  GROUP BY family HAVING count(*)>1
), omitted AS MATERIALIZED (
  SELECT unnest(members[2:]) AS id FROM families
)
$families$;
  -- Materialize the actual card and evidence columns so planning cannot prune the lookups.
  -- Pack only this window for equality. The empty-page counts row is retained.
  page_sql text := $page$
, page AS MATERIALIZED (
  SELECT id,publication_order FROM matches
  WHERE id NOT IN (SELECT id FROM omitted)
    AND id NOT IN (SELECT unnest('{}'::bigint[])) ORDER BY publication_order DESC, id DESC LIMIT 21
)
SELECT total,excluded,page.*,members,job.*,evidence.*@REGROUP@
FROM (SELECT count(*) AS total,(SELECT count(*) FROM omitted) AS excluded FROM matches) counts
LEFT JOIN (
  page LEFT JOIN families ON members[1]=page.id
  CROSS JOIN LATERAL (
    SELECT title,company,domains,locations,place_line,experience_min,experience_max,job_type,
           fresher_friendly,fresher_reason,last_checked_at,fresher_tier
    FROM jobs.published_jobs WHERE id=page.id LIMIT 1
  ) job
  CROSS JOIN LATERAL (
    SELECT posting,date_kind,date_source,date_value,date_period,date_precision,approximate,discovery,use_discovery FROM (
  SELECT id, date_kind, date_source, date_value, date_period, date_precision, approximate,
         first_seen_at AS discovery, NOT accepted AS use_discovery,
         CASE WHEN confirmed AND posted_within_eligible THEN effective_posted_at END AS posting,
         confirmed AND newness_eligible AS can_notify,
         CASE WHEN confirmed AND freshness_eligible THEN
           20000000000000000 + (extract(epoch FROM effective_posted_at)*1000000)::bigint
         ELSE 10000000000000000 + CASE WHEN accepted AND date_period IS NOT NULL
           THEN rpad(replace(date_period,'-',''),8,'0')::bigint
           ELSE extract(year FROM evidence_day)::bigint*10000
              + extract(month FROM evidence_day)::bigint*100 + extract(day FROM evidence_day)::bigint
           END
         END AS publication_order
  FROM (
    SELECT checked.*,
           accepted AND date_kind='posted' AND NOT approximate AND NOT creation_cluster
             AND date_precision IN ('day','instant','unknown')
             AND effective_posted_at IS NOT NULL AS confirmed,
           CASE WHEN accepted THEN date_value ELSE seen_day END AS evidence_day
    FROM (
      SELECT facts.*,
             (NOT after_first_seen AND date_kind IN ('posted','online_since')
              AND date_source <> 'first_seen_at'
              AND length(btrim(date_source)) BETWEEN 1 AND 256
              AND (date_source='legacy.posted_at' OR date_source !~* '(^|[._:/ -])(last[_ -]?)?(date[_ -]?)?(updated|modified|edit|edited)([_ -]?(at|on|date|time|gmt))?($|[.+:/ -])')
              AND CASE
                WHEN date_precision IN ('year','month') THEN
                  effective_posted_at IS NULL AND date_value IS NULL
                  AND (approximate OR date_kind='posted')
                  AND left(date_period,4) <> '0000'
                  AND date_period <= to_char(seen_day,'YYYY-MM')
                  AND CASE WHEN date_precision='year' THEN date_period ~ '^[0-9]{4}$'
                           ELSE date_period ~ '^[0-9]{4}-(0[1-9]|1[0-2])$' END
                WHEN approximate THEN date_precision IN ('day','week')
                  AND effective_posted_at IS NULL AND date_value <= seen_day
                WHEN date_kind='online_since' THEN
                  date_precision IN ('instant','day') AND date_value <= seen_day
                WHEN date_precision='day' THEN
                  date_value=(effective_posted_at AT TIME ZONE 'UTC')::date AND date_value <= seen_day
                ELSE date_precision IN ('instant','unknown') AND effective_posted_at <= first_seen_at
                  AND date_value=(effective_posted_at AT TIME ZONE 'Asia/Kolkata')::date
              END) IS TRUE AS accepted
      FROM (
        SELECT id,date_kind,date_source,date_value,date_period,date_precision,approximate,
               first_seen_at,after_first_seen,creation_cluster,effective_posted_at,
               posted_within_eligible,freshness_eligible,newness_eligible,
               (first_seen_at AT TIME ZONE 'Asia/Kolkata')::date AS seen_day
        FROM jobs.published_job_dates
      ) facts
    ) checked
  ) evidence
) dates WHERE id=page.id LIMIT 1
  ) evidence
) ON true
@GUARD@
ORDER BY publication_order DESC, id DESC
$page$;
  pack_sql constant text := $pack$
SELECT jsonb_agg(to_jsonb(win) ORDER BY win.publication_order DESC,win.id DESC)
FROM (%s) win
$pack$;
  -- Separate untimed check. Include every surviving ID in order, including duplicates.
  all_sql constant text := $all$
SELECT ARRAY(SELECT id FROM matches WHERE id NOT IN (SELECT id FROM omitted)
             ORDER BY publication_order DESC,id DESC)
$all$;
BEGIN
  -- Keep the same JSON shape on the pre-059 readers. The third pass
  -- measures the actual place_line and both wide projection plans.
  IF installed IN ('056','057') THEN
    page_sql := replace(page_sql,',place_line,',',NULL::text AS place_line,');
  END IF;
  IF (SELECT count(*) FROM pg_attribute
      WHERE attrelid=to_regclass('jobs.published_openings')
        AND attname IN ('members','group_id') AND NOT attisdropped
        AND has_column_privilege(current_user,attrelid,attnum,'SELECT')) <> 2 THEN
    RAISE EXCEPTION 'Live opening access unavailable';
  END IF;
  IF (SELECT complete FROM jobs.published_browse_status WHERE live_regroup IS NOT NULL) IS NOT TRUE THEN
    RAISE EXCEPTION 'Prepared order unavailable. Check status, do not count a fallback as a pass';
  END IF;
  SELECT live_regroup INTO STRICT live_groups FROM jobs.published_browse_status;
  FOR item IN SELECT * FROM (VALUES
      (1,'none',
       $ref$true$ref$,
       $fast$true$fast$),
      (2,'one word',
       $ref$concat_ws(chr(10),title,company,array_to_string(locations,chr(10))) ILIKE '%java%' ESCAPE '!'$ref$,
       $fast$strpos(coalesce(search_text,lower(concat_ws(chr(10),title,company,array_to_string(locations,chr(10))))),(SELECT lower('java')))>0$fast$),
      (3,'two words',
       $ref$concat_ws(chr(10),title,company,array_to_string(locations,chr(10))) ILIKE '%python%' ESCAPE '!' AND concat_ws(chr(10),title,company,array_to_string(locations,chr(10))) ILIKE '%bengaluru%' ESCAPE '!'$ref$,
       $fast$strpos(coalesce(search_text,lower(concat_ws(chr(10),title,company,array_to_string(locations,chr(10))))),(SELECT lower('python')))>0 AND strpos(coalesce(search_text,lower(concat_ws(chr(10),title,company,array_to_string(locations,chr(10))))),(SELECT lower('bengaluru')))>0$fast$),
      (4,'three words',
       $ref$concat_ws(chr(10),title,company,array_to_string(locations,chr(10))) ILIKE '%data%' ESCAPE '!' AND concat_ws(chr(10),title,company,array_to_string(locations,chr(10))) ILIKE '%engineer%' ESCAPE '!' AND concat_ws(chr(10),title,company,array_to_string(locations,chr(10))) ILIKE '%pune%' ESCAPE '!'$ref$,
       $fast$strpos(coalesce(search_text,lower(concat_ws(chr(10),title,company,array_to_string(locations,chr(10))))),(SELECT lower('data')))>0 AND strpos(coalesce(search_text,lower(concat_ws(chr(10),title,company,array_to_string(locations,chr(10))))),(SELECT lower('engineer')))>0 AND strpos(coalesce(search_text,lower(concat_ws(chr(10),title,company,array_to_string(locations,chr(10))))),(SELECT lower('pune')))>0$fast$),
      (5,'no match',
       $ref$concat_ws(chr(10),title,company,array_to_string(locations,chr(10))) ILIKE '%zzzqqq%' ESCAPE '!'$ref$,
       $fast$strpos(coalesce(search_text,lower(concat_ws(chr(10),title,company,array_to_string(locations,chr(10))))),(SELECT lower('zzzqqq')))>0$fast$),
      (6,'field',
       $ref$domains @> ARRAY['hardware_electronics']$ref$,
       $fast$domains @> ARRAY['hardware_electronics']$fast$),
      (7,'fresher',
       $ref$fresher_tier = 'fresher'$ref$,
       $fast$fresher_tier = 'fresher'$fast$),
      (8,'experience',
       $ref$((experience_min IS NULL AND experience_max IS NULL AND true) OR (NOT (experience_min IS NULL AND experience_max IS NULL) AND NOT (experience_min IS NOT NULL AND experience_max IS NOT NULL AND experience_min > experience_max) AND COALESCE(experience_min,-32768) <= 3 AND 1 <= COALESCE(experience_max,32767)))$ref$,
       $fast$((experience_min IS NULL AND experience_max IS NULL AND true) OR (NOT (experience_min IS NULL AND experience_max IS NULL) AND NOT (experience_min IS NOT NULL AND experience_max IS NOT NULL AND experience_min > experience_max) AND COALESCE(experience_min,-32768) <= 3 AND 1 <= COALESCE(experience_max,32767)))$fast$),
      (9,'type',
       $ref$(job_type IN ('internship'))$ref$,
       $fast$(job_type IN ('internship'))$fast$),
      (10,'field+fresher+type',
       $ref$domains @> ARRAY['software_it'] AND fresher_tier = 'fresher' AND (job_type IN ('internship'))$ref$,
       $fast$domains @> ARRAY['software_it'] AND fresher_tier = 'fresher' AND (job_type IN ('internship'))$fast$),
      (11,'word+field+fresher',
       $ref$concat_ws(chr(10),title,company,array_to_string(locations,chr(10))) ILIKE '%engineer%' ESCAPE '!' AND domains @> ARRAY['software_it'] AND fresher_tier IS NOT NULL$ref$,
       $fast$strpos(coalesce(search_text,lower(concat_ws(chr(10),title,company,array_to_string(locations,chr(10))))),(SELECT lower('engineer')))>0 AND domains @> ARRAY['software_it'] AND fresher_tier IS NOT NULL$fast$)
    ) v(seq,label,ref_filter,fast_filter) ORDER BY seq
  LOOP
    n := n+1;
    ordinary := keys_sql || CASE WHEN item.label='none'
      THEN ' SELECT * FROM keys published_jobs ' || visible_sql
      ELSE ' WITH filtered AS MATERIALIZED (SELECT id FROM jobs.published_jobs ' ||
        visible_sql || ' AND (' || item.ref_filter || ')) SELECT k.* FROM keys k JOIN filtered USING(id)'
      END || families_sql;
    fast := 'WITH matches AS MATERIALIZED (
      SELECT id,publication_order,verified,discovered FROM jobs.published_browse_order published_jobs '
      || visible_sql || ' AND (' || item.fast_filter || ')'
      || replace(families_sql,'jobs.published_openings','jobs.published_browse_openings');

    EXECUTE format(pack_sql,ordinary || replace(replace(page_sql,'@REGROUP@',''),'@GUARD@','')) INTO STRICT reference_page;
    t := clock_timestamp();
    EXECUTE format(pack_sql,fast || replace(replace(page_sql,'@REGROUP@',
      ',(SELECT live_regroup FROM jobs.published_browse_status) AS live_regroup'),
      '@GUARD@',' WHERE (SELECT complete FROM jobs.published_browse_status)')) INTO STRICT prepared_page;
    fast_ms := extract(epoch FROM clock_timestamp()-t)*1000;
    IF prepared_page IS NULL THEN RAISE EXCEPTION 'No prepared counts row for %',item.label; END IF;
    EXECUTE 'EXPLAIN (ANALYZE, BUFFERS, TIMING OFF, FORMAT JSON) ' || format(pack_sql,
      fast || replace(replace(page_sql,'@REGROUP@',
      ',(SELECT live_regroup FROM jobs.published_browse_status) AS live_regroup'),
      '@GUARD@',' WHERE (SELECT complete FROM jobs.published_browse_status)')) INTO plan;
    IF installed='059' AND item.label='none' THEN
      CREATE TEMP TABLE wide_plans(label text, doc jsonb) ON COMMIT DROP;
      INSERT INTO wide_plans VALUES ('after',plan);
      DECLARE old_plan jsonb;
      BEGIN
    EXECUTE 'EXPLAIN (ANALYZE, BUFFERS, TIMING OFF, FORMAT JSON) ' || format(pack_sql,
      fast || replace(replace(replace(page_sql,',place_line',''),'@REGROUP@',
      ',(SELECT live_regroup FROM jobs.published_browse_status) AS live_regroup'),
      '@GUARD@',' WHERE (SELECT complete FROM jobs.published_browse_status)')) INTO old_plan;
        INSERT INTO wide_plans VALUES ('before',old_plan);
      END;
    END IF;
    INSERT INTO measurements SELECT installed,n,item.label,round(fast_ms,2),
        (plan->0->'Plan'->>'Shared Hit Blocks')::bigint+(plan->0->'Plan'->>'Shared Read Blocks')::bigint,
        (SELECT coalesce(sum((node->>'Actual Loops')::bigint),0)
         FROM jsonb_path_query(plan::jsonb,'strict $.** ? (@."Index Name" == "jobs_pkey")', '{}', true) node);
      EXECUTE ordinary || all_sql INTO STRICT reference_all;
      EXECUTE fast || all_sql INTO STRICT prepared_all;
      -- Keep the API field in the timed query. Check it separately from ordinary card data.
      SELECT reference_page IS NOT DISTINCT FROM jsonb_agg(row_data - 'live_regroup' ORDER BY pos)
             AND bool_and((row_data->>'live_regroup')::boolean IS NOT DISTINCT FROM live_groups)
      INTO equal_page
      FROM jsonb_array_elements(prepared_page) WITH ORDINALITY AS win(row_data,pos);
      equal_all := reference_all IS NOT DISTINCT FROM prepared_all
        AND cardinality(prepared_all) = (prepared_page->0->>'total')::bigint
                                      - (prepared_page->0->>'excluded')::bigint;
      IF installed='056' THEN
        INSERT INTO oracle VALUES(item.label,reference_page,reference_all);
      ELSIF installed NOT IN ('057','059') OR NOT EXISTS (
        SELECT FROM oracle WHERE label=item.label AND card=reference_page AND ids=reference_all
      ) THEN
        RAISE EXCEPTION 'Ordinary answer changed for %',item.label;
      END IF;
      IF (equal_page AND equal_all) IS NOT TRUE THEN
        RAISE EXCEPTION 'Mismatch % % page % order %',installed,item.label,equal_page,equal_all;
      END IF;
  END LOOP;
  IF n<>11 THEN RAISE EXCEPTION 'Expected eleven comparisons, got %',n; END IF;
END $compare$;
