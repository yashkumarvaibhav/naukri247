# Prepared All jobs order

## Progress

Final code `6428242dea165af574e48515e2b54fe7d6c167a8` passed all 13 jobs.
[API 53044250576](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53044250576)
passed core and all five browser jobs.
[Crawler 53044250558](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53044250558)
passed build, lint, samples, crawl, other and both store jobs.
The measurements below are from this SHA, including the NOWAIT installation change.
No deployment or live measurement.

Base `5281450f` on task/prepared-order. Tests first at
`5070b71714dff97c304aef277817e5e1a518bff8`.
[Run 53041283326, API core 164241126644](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53041283326/job/164241126644)
logged PostgreSQL `function jobs.prepare_browse() does not exist at character 8`.
The implementation superseded this run. Cancelled the remaining ordered job to release its queue.
Migration and scheduled fill at `0def3a54`, API at `471adcbc`.

## Actions measurements and open cases

[API core 164250995306](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53044250576/job/164250995306)
passed 406 tests, including 41
JobsIntegrationTest and 71 MatchingJobsIntegrationTest cases. Raw Jobs.list
wall time with totals on 100,000 synthetic public jobs, 2,700 members of
repeated groups and a cold 051 index at the first call. Each row is one
observation. Preparation took 2,268.83 ms separately.

| Search | Cards | ms |
|---|---:|---:|
| All | 98,101 | 396.13 |
| synthetic engineer | 97,276 | 425.89 |
| repeated apprentice | 801 | 160.58 |
| Software, 1–4 years, known, full time | 9,757 | 91.22 |
| 1–4 years, known | 9,856 | 66.06 |
| missing term | 0 | 144.68 |

With ready matching off, All took 355.83 ms on opening-index refresh
and 127.51 ms warm median. The [store job](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53044250558/job/164250881123)
also confirmed writer parity and migration coverage.
TestBrowseLateCommit, TestBoardWriterParity, TestMatchingLookupInserts and
TestBoardTrips passed. For 300 new, known, redated, changed, absent and
expired jobs the trips were 23, 11, 11, 13, 11 and 31 respectively, identical
to [the existing batched writer](crawl-writes.md).

The fixture does not establish live latency, throughput under simultaneous
heavy searches, or unchanged production crawl wall time. Source DML adds a
statement trigger and the publisher adds a full read and replacement after
the crawl. Monitor actual table size, WAL, vacuum and the fraction of time
complete. After any invalidation or midnight the old query pays the old cost
until a clean fill. No background writer runs under the API login.
A future view or rule migration must invalidate the state in its transaction
and update the builder as needed. Clear state before serving restored data or
maintenance that bypasses triggers. Never restore the cache independently
as evidence of freshness.

## What a request reads

The supplied years plan spent 784.306 ms in keys for 25,774 rows out of
1,188.058 ms. The card lateral alone averaged 8.273 ms over 21 loops.
These are input measurements. No live traffic or database access here.

056 copies only public All jobs fields. It reads 049/054 cards using broad
confirmation and 048/054 evidence in **one** INSERT. The full join, primary
key and required order and discovery columns reject either missing side and
duplicates. Publication.PROJECTION is expressed in SQL in 056. Keep these
expressions paired in future date changes and rebuild before reuse. The test
compares every key with Publication.BROWSE_KEYS. The extra space buys direct
filtering of the original year bounds, including unknown and reversed ranges,
and avoids running both publication views again for each returning card.
No descriptions, URLs, private evidence, scores or accounts are stored.

A successful scheduled matching check with apply calls PrepareBrowse after its
transaction finishes. One extra presence check and one build per scheduled run,
zero client calls per job. No change to matching repair, scoring or its lock.
The builder tries advisory key (247,56) without waiting. It deletes visible
dirty markers **before** reading the public views, replaces the copy with
DELETE and INSERT and writes the India day, creation threshold and row count, all in one transaction.
A source writer inserts its own full transaction ID once with ON CONFLICT
DO NOTHING. It never updates a shared counter. The builder cannot erase a
marker committed after its DELETE snapshot, even if the transaction started
earlier. A rollback undoes the marker with the source write. Readers keep their
MVCC snapshot. A failed build rolls back and logs a warning. An overlapping
commit can leave a successful build dirty. Check the status view for usability.

The API checks status inside the existing read-only repeatable-read transaction.
A nested savepoint isolates missing optional relations and grants. A second
check in the page statement covers midnight between statements. A valid
zero-result query still returns the counts row. No counts row signals a retry
on the old path. Both paths use identical filters, family arrays, saved/tracked
preference, history, count, cursor comparison, limit and result decoding.
OpeningIndex retains LJ-15's existing timestamp, hold revision, five-minute
expiry and cold/concurrent behavior. A prepared copy never owns membership.

## What invalidates the copy

Each source below has an AFTER STATEMENT trigger for INSERT, UPDATE, DELETE
and TRUNCATE, including cascading and trigger-driven writes. Invalidation
covers the whole copy. This deliberately includes unrelated columns and
zero-row statements. The next read falls back until the next successful clean fill.

| Input | Effect and protection |
|---|---|
| jobs.jobs | Crawl, repair, split, merge, expiry or delete. ID, employer, posted_at, first_seen_at and date_fact determine evidence and ties. Domains, country_codes, remote_scope, location_unknown and tech_unsure gate visibility. Title, locations, details, year bounds, type and fresher fields supply search and display. All mark dirty. |
| jobs.companies | Employer join and displayed/searchable name. Changes mark dirty. |
| jobs.job_sources and jobs.boards | Membership, reassignment, confirmation, losing the last source, platform and last_seen_at. Rebuild tests any qualifying source using 14 India days for Workday and 7 otherwise. Source proof and undo can also rewrite legacy evidence. |
| jobs.job_moderation and jobs.board_quarantine | Hide, unhide, quarantine and release. All-quarantined and mixed-source cases use the original views. |
| jobs.publication_holds | Active marks, releases, automated age and second-judge decisions all invalidate. Policy settings and calibration affect visibility through the resulting hold writes. |
| jobs.job_roles and jobs.hidden_tech | Eligible text, labels, best, lead, role removal and the global switch change resolved visibility and projected domains. Vector changes that clear a role fire the role trigger. |
| jobs.legacy_job_dates and jobs.legacy_source_dates | Install, re-key, correct, retire or undo a mark. Live evidence takes precedence. The source table also invalidates conservatively. |
| Creation-day votes and jobs.expired_creation_counts | All jobs, including hidden jobs, and applicable legacy marks vote. Crossing five votes can change peers at the same employer. Retained expiry votes also invalidate. Reads compare the current threshold with the stored one. |
| jobs.last_checked_backfill | Installing or removing the singleton changes every confirmation gate. |
| apply_by and India midnight | Deadline edits mark jobs dirty. Read-time day equality expires the whole copy at midnight, including inclusive application deadlines, hidden-tech picks and confirmation cutoffs, even without writes. |
| Prepared data | Any direct order-table DML or truncate removes the completion record. Missing state, missing original card or date access, wrong day, mismatched count or any dirty marker closes both public views to prepared reads. |
| Account hides and tracked or saved openings | Never copied. app.job_actions and app.applications are read for the current person in the list statement. Description hash, normalized title and locations for identical openings remain with 051. |
| Ready matching, apply link overrides, reports and alerts | None supplies a prepared card field. Ready status and missing IDs retain the existing behavior on fallback. |

## Installation, diagnosis and rollback

Run `naukri247 migrate` as the jobs owner. Installation creates empty objects
and attaches triggers without a data fill. Trigger installation requests
the PostgreSQL DDL locks with NOWAIT. A conflicting writer makes the installation
fail immediately. Retry migrate when the writer has finished. Existing binaries keep their reads
and writes. A new crawler skips a missing function. A new API can run before
056. To populate as the crawler, use the scheduled run or the standalone
builder below. The usual `check-matching --apply` also runs the builder and can
repair matching. The builder alone does not repair matching.

```sql
-- Writer only, outside the read-only examples
SELECT jobs.prepare_browse();
SELECT complete FROM jobs.published_browse_status;
SELECT built_day,row_count,(SELECT count(*) FROM jobs.browse_dirty) AS dirty_transactions
FROM jobs.browse_state;
SELECT pg_total_relation_size('jobs.browse_order') AS bytes;
```

naukri247_crawler owns the three tables, two barrier views, triggers and
functions. Keep the API's existing rights. 056 grants naukri247_api column
SELECT on complete and the listed public fields of published_browse_order
only. If that login is created later, apply the two GRANTs in 056 as owner.
No API EXECUTE or direct backing-table access. Verify as the API login with
`api/verify-publication-role.sql`.

Set `NAUKRI247_PREPARED_ORDER=off` and restart the API to use the previous
query. The default is on when unset. To remove 056 after switching off, as
the crawler owner run this transaction outside a crawl. Leave migrations
through 055 intact. Reapplying migrations restores empty objects.

```sql
BEGIN;
SET LOCAL lock_timeout='2s';
DROP VIEW jobs.published_browse_order, jobs.published_browse_status;
DROP FUNCTION jobs.prepare_browse();
DO $$
DECLARE src text;
BEGIN
  FOR src IN SELECT tgrelid::regclass::text FROM pg_trigger
             WHERE tgfoid='jobs.dirty_browse()'::regprocedure LOOP
    EXECUTE format('DROP TRIGGER dirty_browse ON %s',src);
  END LOOP;
END $$;
DROP FUNCTION jobs.dirty_browse();
DROP TABLE jobs.browse_order, jobs.browse_state, jobs.browse_dirty;
DELETE FROM jobs.schema_migrations WHERE version='056';
COMMIT;
```

## CI diagnostics

`471adcbcfad8b499d22ed9608a8c2523dc12df09` [53041587875](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53041587875)
core 164242635619 and browser-dev-mobile 164242635518 failed migration
with `permission denied to set parameter "naukri247.broad_candidates"`.
Moved the custom option from CREATE FUNCTION to a transaction-local
set_config during the build, restoring the caller's setting. Applied the
Actions formatter output for Jobs.java.

`065e78aa30a24e759a30c019c3136d6bf4407f59` [53041956173, crawler store-2 164243406578](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53041956173/job/164243406578)
logged TestBoardWriterParity seed differences at apply_compare_test.go:147
(writer 14040 versus 7377) and version assertions at extraction_migrate_test.go
43, 161 and 216 ending at 055 instead of 056. Compare marker counts across
independent transactions and update the migration inventory. The companion
API run 53041956189 core 164243342641 completed 41 JobsIntegrationTest cases
without failures before supersession. Neither cancelled run certifies the branch.

## Read-only psql examples

Run the setup, then **one** matching block. Repeat the setup for another
block. Use the API login. These are first pages for a synthetic user -1,
experience 1 through 4, unknown off. The third and second blocks also work
as controls after a fill. Use `\timing on` or prefix WITH with
`EXPLAIN (ANALYZE, BUFFERS)` to measure without printing cards. Compare
like-for-like with a warm 051 index by timing the page separately from setup.

```sql
BEGIN ISOLATION LEVEL REPEATABLE READ READ ONLY;
SET LOCAL jit = off;
SELECT refreshed_at,
       has_any_column_privilege(current_user,to_regclass('jobs.published_openings'),'SELECT'),
       (SELECT revision FROM jobs.published_hold_revision)
FROM jobs.catalog_status;
SELECT coalesce(array_agg(id ORDER BY id),'{}') AS ids,
       coalesce(array_agg(group_id ORDER BY id),'{}') AS families
FROM (SELECT group_id,id FROM jobs.published_openings CROSS JOIN unnest(members) m(id)) g
\gset
-- Skip absent or ungranted probes on older installations.
SELECT complete FROM jobs.published_browse_status;
SELECT has_table_privilege(current_user,'jobs.published_matching_jobs','SELECT')
  AND has_any_column_privilege(current_user,to_regclass('jobs.published_ready_matching_jobs'),'SELECT')
  AND has_any_column_privilege(current_user,to_regclass('jobs.published_matching_status'),'SELECT')
  AND to_regclass('jobs.ready_matching') IS NOT NULL;
SELECT complete FROM jobs.published_matching_status;
```

Use prepared when the first complete flag is true and enabled. Otherwise
use ready when enabled, installed and complete, ordinary in all other cases.
The API probes ready only on fallback. The setup supplies the parallel 051
arrays on a cold read. If 051 is unavailable use `\set ids '{}'` and
`\set families '{}'` instead of its query. The SQL total is openings.
Subtract excluded for cards. Drop a null page ID. Row 21 signals more.
For a forward page insert `AND (publication_order,id) < (21790000000000000::bigint,12345)`
before the page ORDER BY. For backward use > and ASC in both page and result,
discard any 21st row then reverse. Replace the empty bigint array in page
with the actual continuation exclusion IDs when applicable.

For unfiltered requests keep the account exclusion alone in prepared.
In both fallback blocks the unfiltered matches body is exactly
`SELECT * FROM keys published_jobs WHERE NOT EXISTS (SELECT 1 FROM app.job_actions action WHERE action.user_id=-1 AND action.job_id=published_jobs.id)`.

### Prepared

```sql
WITH matches AS MATERIALIZED (
  SELECT id,publication_order,verified,discovered
  FROM jobs.published_browse_order published_jobs
  WHERE NOT EXISTS (SELECT 1 FROM app.job_actions action
       WHERE action.user_id=-1 AND action.job_id=published_jobs.id)
    AND (((experience_min IS NULL AND experience_max IS NULL) AND false)
      OR (NOT (experience_min IS NULL AND experience_max IS NULL)
        AND NOT (experience_min IS NOT NULL AND experience_max IS NOT NULL
                 AND experience_min > experience_max)
        AND COALESCE(experience_min,-32768) <= 4 AND 1 <= COALESCE(experience_max,32767)))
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
SELECT total,excluded,page.*,members,job.*
FROM (SELECT count(*) AS total,(SELECT count(*) FROM omitted) AS excluded FROM matches) counts
LEFT JOIN (
  page LEFT JOIN families ON members[1]=page.id
  CROSS JOIN LATERAL (
    SELECT title,company,domains,locations,experience_min,experience_max,job_type,fresher_friendly,
           posting,date_kind,date_source,date_value,date_period,date_precision,approximate,
           discovery,use_discovery,fresher_reason,last_checked_at,fresher_tier
    FROM jobs.published_browse_order WHERE id=page.id LIMIT 1
  ) job
) ON true WHERE (SELECT complete FROM jobs.published_browse_status)
ORDER BY publication_order DESC, id DESC;
ROLLBACK;
```

### Ready fallback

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
    SELECT id, (NOT EXISTS (SELECT 1 FROM app.job_actions action
       WHERE action.user_id=-1 AND action.job_id=published_jobs.id)
    AND (((experience_min IS NULL AND experience_max IS NULL) AND false)
      OR (NOT (experience_min IS NULL AND experience_max IS NULL)
        AND NOT (experience_min IS NOT NULL AND experience_max IS NOT NULL
                 AND experience_min > experience_max)
        AND COALESCE(experience_min,-32768) <= 4 AND 1 <= COALESCE(experience_max,32767)))) IS TRUE AS keep,
           experience_min IS NULL OR experience_max IS NULL AS uncertain
    FROM jobs.published_ready_matching_jobs published_jobs OFFSET 0
  ) r USING(id)
  WHERE CASE WHEN r.id IS NULL OR r.uncertain THEN EXISTS (
    SELECT FROM (SELECT * FROM jobs.published_jobs WHERE id=k.id LIMIT 1) published_jobs
    WHERE NOT EXISTS (SELECT 1 FROM app.job_actions action
       WHERE action.user_id=-1 AND action.job_id=published_jobs.id)
    AND (((experience_min IS NULL AND experience_max IS NULL) AND false)
      OR (NOT (experience_min IS NULL AND experience_max IS NULL)
        AND NOT (experience_min IS NOT NULL AND experience_max IS NOT NULL
                 AND experience_min > experience_max)
        AND COALESCE(experience_min,-32768) <= 4 AND 1 <= COALESCE(experience_max,32767)))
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

### Ordinary fallback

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
  WITH filtered AS MATERIALIZED (SELECT id FROM jobs.published_jobs
    WHERE NOT EXISTS (SELECT 1 FROM app.job_actions action
       WHERE action.user_id=-1 AND action.job_id=published_jobs.id)
    AND (((experience_min IS NULL AND experience_max IS NULL) AND false)
      OR (NOT (experience_min IS NULL AND experience_max IS NULL)
        AND NOT (experience_min IS NOT NULL AND experience_max IS NOT NULL
                 AND experience_min > experience_max)
        AND COALESCE(experience_min,-32768) <= 4 AND 1 <= COALESCE(experience_max,32767))))
  SELECT k.* FROM keys k JOIN filtered USING (id)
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
