# Fast list

## Progress

Release fix `3b7d075bf5f88918506fbbf53342f451d42ea36d`, [run 53011145706, API core 164144209125](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53011145706/job/164144209125).
All six Actions jobs and all 403 core tests passed, including deadline removal and restoration in both modes,
a separate missing open ID with a complete flag, the concurrent snapshot,
grouped windows in both directions and the 20k selective gate.

| 100k ready search | c3353ded ms | 3b7d075b ms |
| --- | ---: | ---: |
| All, cold | 1470.130 | 884.397 |
| synthetic engineer | 1500.924 | 882.648 |
| repeated apprentice | 1318.066 | 781.208 |
| Field, experience and type | 1229.578 | 712.858 |
| missing term | 1318.544 | 761.871 |

The maximum fell 41.1% across these two Ubuntu 26.04 Actions core jobs.
The unchanged ceiling is 1,500 ms. Ready-off browse refresh and warm median
went from 1,396.254 / 1,171.059 to 827.678 / 657.550 ms. These are raw
measurements on separate runners. The ready100k reference also ran faster
(52.305 vs 33.295 ms), so the change alone cannot be credited with the full drop.

Both publication-confirmation.txt artifacts show 100,000 distinct ready IDs.
The first used 24 existing fixtures and 99,976 generated jobs, the second
zero existing and 100,000 generated. The first 2,700 generated jobs become
repeated apprentices. Synthetic engineer therefore returned 97,276 vs 97,300.
The combined filters returned 9,757 vs 9,744. All, repeated and empty returned
98,101 / 801 / 0 in both. Use the fixed-fixture comparison tests for parity.

Diagnostic `1c15ff110901d0f827aa26bb96293f9c391730ef`, [run 53009975262, API core 164137066126](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53009975262/job/164137066126).
The deadline and missing-ID regression passed. Only the instrumented budget failed
(1,720 ms including the extra EXPLAIN ANALYZE). The single plan ran in 915.979 ms.
Keys took 611.601 ms including 338.006 ms for the date view and 100,000 evaluations
of the lateral projection. The inner days expression had 99,795 memo hits, but the
outer projection ran per job. Removed instrumentation. Group by all inputs used
for browse, calculate once per tuple and expand every ID before matching. The
unused notification flag has no bearing on browse. Unique evidence can still
require one calculation per job and incur grouping overhead.

Release join `c3353ded19234ad707a5cb271dcdeb959fe54167`, [run 53004652439, API core 164119175780](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53004652439/job/164119175780).
JobsIntegrationTest:1512 expected 45 but saw 44 after 054 correctly excluded
a closed job. MatchingJobsIntegrationTest.broadReadyPublicationBudget measured
1,470.130 / 1,500.924 / 1,318.066 / 1,229.578 / 1,318.544 ms in test order.
The synthetic engineer search exceeded 1,500 ms.

Tests only on 71b148ff, commit `955af912efd9ffc4d45c39ae45dc24b947dc8f39`, [run 52987700985, api / core 164062205684](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52987700985/job/164062205684). Both page queries in `selectiveBrowseIncludesCountWithinThreeSeconds` hit the JDBC timeout (PostgreSQL “canceling statement due to user request” for two words and field + fresher + type). One failed test of 398. Merged eaef32c0 and pushed the snapshot implementation for Actions.

Commit `9551e7a81ae14a7caed455112c888c94fb74aa5d`, [run 52989578260, api / core 164069237296](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52989578260/job/164069237296).
Two failures in 400 tests. The ordinary two-word call took 3,100 ms and
the cold 100k ready list took 1,549 ms. Broad words, grouped words, multiple
filters and empty measured 1,431 / 1,268 / 1,183 / 1,254 ms. Fenced the ordinary
ID projection separately, turned off JIT locally in the list transaction and
applied the CI formatter artifact.

Commit `c60fe50f3c738f752e6b7d66247b4605ca20d695`, [run 52991716197, api / core 164076543131](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52991716197/job/164076543131).
The 20k gate passed. Cold ready list 1,607 ms was the only failure in 400 tests.
The other searches took 1,464 / 1,309 / 1,210 / 1,305 ms. Desktop dev job
164076543055 also exceeded 30 seconds in profile.spec.ts:34.
Moved the unique ID outside the date calculation to allow statement-local reuse
and removed the redundant ready join when there is no catalog predicate.

Commit `5dd0826625eb1f9f210cee2bb8ec02b15fb66058`, [run 52993904563, api / core 164084135849](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52993904563/job/164084135849). All 400 tests passed. The only core failure was Java formatting in OpeningIndex and Publication. Applied both files from the Actions artifact. Ready list measurements in order were 820, 888, 759, 687 and 744 ms.

Commit `fc8b3f9af1ae4f82e8876b196192de621afd6dd8`, [run 52995453998](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52995453998).
All six jobs passed. Ready calls took 1,363 / 1,414 / 1,223 / 1,146 / 1,220 ms.
The existing ready-off unfiltered control took 2,074 ms cold and 1,862 ms warm
median. Use the 048 ID set for an unfiltered request in both modes and check
each of the five ready-off unfiltered calls against 1,500 ms too.

## Design

Merged `eaef32c0` at `a24b3c31`. All jobs runs in one read-only repeatable-read
transaction. It probes 051 inside a savepoint so a missing grant or failed
optional membership read can still return individual cards. The existing
catalog timestamp, five-minute lifetime and single-loader policy apply. Browse
can consume the ordered public copy or refresh just the family IDs. Its refresh
does not replace the copy used by detail, ranking or alerts. No account choice
is part of either copy.

Without catalog filters both modes need only the 048 ID set and account exclusion.
The list and ranking share `MatchingJobsRead.readyForScan()`. When the switch,
installation, grants and complete flag permit it, compute one boolean per ready
ID. An outer join from the 048 published IDs keeps open jobs even if their
ready row is missing. Both paths exclude jobs after their last day (054). Only missing IDs need a keyed ordinary predicate
check for text, field, tier and type searches. Experience searches also check
IDs with either ready bound null because 040 can clear ambiguous 0–1 and
out-of-range values. A false predicate never means an absent ID. The fallback
materializes ordinary filtered IDs separately from the date projection.

Both paths use the existing Publication expression with a pull-up fence.
A persisted date key would need invalidation on sibling creation votes, retained
expiry counts, threshold changes and legacy proof repairs. Matching completeness
does not certify those inputs. No new migration or persistent date cache.
The keys CTE computes order and the two tie-breaking days independently of
filter selectivity. Only matching family members enter the aggregate that prefers
a saved or tracked opening, then verified day, discovery day in India and lowest ID.
The aggregate produces one ordered array per surviving multi-opening family.
Count all matches before the cursor and subtract array tails. Exclude those tails
and the direction-specific continuation IDs before the 21-row window. Only that
window loads full cards and evidence by ID. Remember siblings of returned cards
only. The count anchor survives an empty page.

## Scope and open cases

No live measurement, deployment, reader cutover or schema change. The 700 ms
production target remains unverified. Cold 051 membership still reads the catalog
once. The public ID cache has the existing refresh lag for membership changes.
A high fraction of missing or normalized experience bounds can increase keyed
ordinary reads. No measurements here cover concurrent production crawl or repair
load. Query timeout remains three seconds. JIT is disabled only inside the list
transaction. Reverting the API change requires no data rollback.

## Read-only SQL

Run the setup and one example in the same psql session with the API role. These
examples use a synthetic account (-1), two literal words and no continuation history.
The setup mimics a cold membership read. With a warm copy the API binds the cached
arrays directly. The two arrays use identical ordering and the family label is only
an equality key. Skip the membership read if 051 is unavailable and use empty arrays.
The ready example requires the application switch on and both probes true.
Run the ordinary example when off or incomplete. Skip probes for missing relations
as the application does. Each example ends the transaction.

```sql
BEGIN ISOLATION LEVEL REPEATABLE READ READ ONLY;
SET LOCAL jit = off;
SELECT refreshed_at,
       has_any_column_privilege(current_user,to_regclass('jobs.published_openings'),'SELECT')
FROM jobs.catalog_status;
SELECT coalesce(array_agg(id ORDER BY id),'{}') AS ids,
       coalesce(array_agg(group_id ORDER BY id),'{}') AS families
FROM (SELECT group_id,id FROM jobs.published_openings CROSS JOIN unnest(members) m(id)) g
\gset
SELECT has_table_privilege(current_user,'jobs.published_matching_jobs','SELECT')
  AND has_any_column_privilege(current_user,to_regclass('jobs.published_ready_matching_jobs'),'SELECT')
  AND has_any_column_privilege(current_user,to_regclass('jobs.published_matching_status'),'SELECT')
  AND to_regclass('jobs.ready_matching') IS NOT NULL;
SELECT complete FROM jobs.published_matching_status;
```

For an unfiltered page in either mode, replace the body of `matches` in either
example with the following query. Keep every other CTE, including keys.

```sql
SELECT * FROM keys published_jobs
WHERE NOT EXISTS (SELECT 1 FROM app.job_actions action WHERE action.user_id=-1
                  AND action.job_id=published_jobs.id)
```

The SQL returns opening count in `total`. Subtract `excluded` to get card count.
Ignore a null page ID. Row 21 indicates another page. For a forward cursor add
`AND (publication_order,id) < (21790000000000000::bigint,12345)` before the page
ORDER BY. For a backward cursor use `>`, change both page and output orders to
ascending, drop row 21 and reverse. The history array replaces the empty bigint array.

### Ready

```sql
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
), families AS MATERIALIZED (
  SELECT array_agg(id ORDER BY EXISTS (
    SELECT FROM app.applications a WHERE a.user_id=-1 AND a.job_id=m.id
  ) DESC,verified DESC NULLS LAST,discovered DESC,id) AS members
  FROM matches m JOIN unnest(:'ids'::bigint[],:'families'::bigint[]) g(id,family) USING(id)
  GROUP BY family HAVING count(*)>1
), omitted AS MATERIALIZED (
  SELECT unnest(members[2:]) AS id FROM families
), page AS MATERIALIZED (
  SELECT id,publication_order FROM matches
  WHERE id NOT IN (SELECT id FROM omitted)
    AND id NOT IN (SELECT unnest('{}'::bigint[])) ORDER BY publication_order DESC, id DESC LIMIT 21
)
SELECT total,excluded,page.*,members,job.*,evidence.*
FROM (SELECT count(*) AS total,(SELECT count(*) FROM omitted) AS excluded FROM matches) counts
LEFT JOIN (
  page LEFT JOIN families ON members[1]=page.id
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
  WITH filtered AS MATERIALIZED (SELECT id FROM jobs.published_jobs WHERE NOT EXISTS (SELECT 1 FROM app.job_actions action WHERE action.user_id=-1
                   AND action.job_id=published_jobs.id)
    AND concat_ws(chr(10),title,company,array_to_string(locations,chr(10))) ILIKE '%software%' ESCAPE '!'
    AND concat_ws(chr(10),title,company,array_to_string(locations,chr(10))) ILIKE '%engineer%' ESCAPE '!') SELECT k.* FROM keys k JOIN filtered USING (id)
), families AS MATERIALIZED (
  SELECT array_agg(id ORDER BY EXISTS (
    SELECT FROM app.applications a WHERE a.user_id=-1 AND a.job_id=m.id
  ) DESC,verified DESC NULLS LAST,discovered DESC,id) AS members
  FROM matches m JOIN unnest(:'ids'::bigint[],:'families'::bigint[]) g(id,family) USING(id)
  GROUP BY family HAVING count(*)>1
), omitted AS MATERIALIZED (
  SELECT unnest(members[2:]) AS id FROM families
), page AS MATERIALIZED (
  SELECT id,publication_order FROM matches
  WHERE id NOT IN (SELECT id FROM omitted)
    AND id NOT IN (SELECT unnest('{}'::bigint[])) ORDER BY publication_order DESC, id DESC LIMIT 21
)
SELECT total,excluded,page.*,members,job.*,evidence.*
FROM (SELECT count(*) AS total,(SELECT count(*) FROM omitted) AS excluded FROM matches) counts
LEFT JOIN (
  page LEFT JOIN families ON members[1]=page.id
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
