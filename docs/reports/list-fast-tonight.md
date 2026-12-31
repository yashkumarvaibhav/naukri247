# All jobs list on schema 050

## Progress

Tests only on eaef32c0 in `6b8d24ead1da28d4c1a2a215f8fc206175d798d4`,
[Actions 52992230386, api / core 164077433385](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52992230386/job/164077433385).

## Design

One read-only repeatable-read transaction covers the For you eligibility check, total and page.
JIT is off only there. Left join date keys to Ready flags. A failed filter stays false.
Recheck an absent ID (including a past apply-by date) or a null experience bound under a years
filter by ID on published_jobs. Otherwise, when Ready is off or incomplete, materialize the
ordinary filtered IDs before joining keys. A concurrent invalidation affects the next snapshot.
Both paths fetch cards and evidence only for the 21-row window.

## Read-only SQL

Run one example as the API role for synthetic user -1 and the words software engineer.
Use Ready only with NAUKRI247_READY_MATCHING=on and both probes true. If the first probe
fails, skip the second. If either is false or null, roll back and use Ordinary.
The count precedes pagination. Ignore a null page ID. Row 21 indicates another page.
For the next page insert `WHERE (publication_order,id) < (21790000000000000::bigint,12345)`
before the page ORDER BY, substituting the cursor. For previous use `>`, order both sorts
ascending, discard row 21 and reverse the rows.

### Ready

```sql
BEGIN ISOLATION LEVEL REPEATABLE READ READ ONLY;
SET LOCAL jit = off;
SELECT has_table_privilege(current_user,'jobs.published_matching_jobs','SELECT')
  AND has_any_column_privilege(current_user,to_regclass('jobs.published_ready_matching_jobs'),'SELECT')
  AND has_any_column_privilege(current_user,to_regclass('jobs.published_matching_status'),'SELECT')
  AND to_regclass('jobs.ready_matching') IS NOT NULL;
SELECT complete FROM jobs.published_matching_status;
WITH keys AS MATERIALIZED (
  SELECT id,publication_order FROM (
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
      ) facts OFFSET 0
    ) checked
  ) evidence
) dates
), matches AS MATERIALIZED (
  SELECT k.* FROM keys k LEFT JOIN (
  SELECT id, (NOT EXISTS (SELECT 1 FROM app.job_actions action WHERE action.user_id=-1
                   AND action.job_id=published_jobs.id)
    AND concat_ws(chr(10),title,company,array_to_string(locations,chr(10))) ILIKE '%software%' ESCAPE '!'
    AND concat_ws(chr(10),title,company,array_to_string(locations,chr(10))) ILIKE '%engineer%' ESCAPE '!') IS TRUE AS keep
  FROM jobs.published_ready_matching_jobs published_jobs OFFSET 0
) r USING(id)
WHERE CASE WHEN r.id IS NULL THEN EXISTS (
  SELECT FROM (SELECT * FROM jobs.published_jobs WHERE id=k.id LIMIT 1) published_jobs WHERE NOT EXISTS (SELECT 1 FROM app.job_actions action WHERE action.user_id=-1
                   AND action.job_id=published_jobs.id)
    AND concat_ws(chr(10),title,company,array_to_string(locations,chr(10))) ILIKE '%software%' ESCAPE '!'
    AND concat_ws(chr(10),title,company,array_to_string(locations,chr(10))) ILIKE '%engineer%' ESCAPE '!'
) ELSE r.keep END
), page AS MATERIALIZED (
  SELECT id,publication_order FROM matches ORDER BY publication_order DESC, id DESC LIMIT 21
)
SELECT total,page.*,job.*,evidence.*
FROM (SELECT count(*) AS total FROM matches) counts
LEFT JOIN (
  page
  CROSS JOIN LATERAL (
    SELECT title,company,domains,locations,experience_min,experience_max,job_type,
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
) ON true ORDER BY publication_order DESC, id DESC;
ROLLBACK;
```

### Ordinary

```sql
BEGIN ISOLATION LEVEL REPEATABLE READ READ ONLY;
SET LOCAL jit = off;
WITH keys AS MATERIALIZED (
  SELECT id,publication_order FROM (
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
      ) facts OFFSET 0
    ) checked
  ) evidence
) dates
), matches AS MATERIALIZED (
  WITH filtered AS MATERIALIZED (SELECT id FROM jobs.published_jobs WHERE NOT EXISTS (SELECT 1 FROM app.job_actions action WHERE action.user_id=-1
                   AND action.job_id=published_jobs.id)
    AND concat_ws(chr(10),title,company,array_to_string(locations,chr(10))) ILIKE '%software%' ESCAPE '!'
    AND concat_ws(chr(10),title,company,array_to_string(locations,chr(10))) ILIKE '%engineer%' ESCAPE '!') SELECT k.* FROM keys k JOIN filtered USING (id)
), page AS MATERIALIZED (
  SELECT id,publication_order FROM matches ORDER BY publication_order DESC, id DESC LIMIT 21
)
SELECT total,page.*,job.*,evidence.*
FROM (SELECT count(*) AS total FROM matches) counts
LEFT JOIN (
  page
  CROSS JOIN LATERAL (
    SELECT title,company,domains,locations,experience_min,experience_max,job_type,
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
) ON true ORDER BY publication_order DESC, id DESC;
ROLLBACK;
```
