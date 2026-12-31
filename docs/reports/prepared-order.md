# Prepared All jobs order

## Progress

Base `5281450f` on task/prepared-order. Tests first at
`5070b71714dff97c304aef277817e5e1a518bff8`.
[Run 53041283326, API core 164241126644](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53041283326/job/164241126644)
logged PostgreSQL `function jobs.prepare_browse() does not exist at character 8`.
The implementation superseded this run. Cancelled the remaining ordered job to release its queue.
Migration and scheduled fill at `0def3a54`, API at `471adcbc`.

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
DELETE and INSERT and writes the India day and row count, all in one transaction.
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
| Creation-day votes and jobs.expired_creation_counts | All jobs, including hidden jobs, and applicable legacy marks vote. Crossing five votes can change peers at the same employer. Retained expiry votes also invalidate. |
| jobs.last_checked_backfill | Installing or removing the singleton changes every confirmation gate. |
| apply_by and India midnight | Deadline edits mark jobs dirty. Read-time day equality expires the whole copy at midnight, including inclusive application deadlines, hidden-tech picks and confirmation cutoffs, even without writes. |
| Prepared data | Any direct order-table DML or truncate removes the completion record. Missing state, wrong day, mismatched count or any dirty marker closes both public views to prepared reads. |
| Account hides and tracked or saved openings | Never copied. app.job_actions and app.applications are read for the current person in the list statement. Description hash, normalized title and locations for identical openings remain with 051. |
| Ready matching, apply link overrides, reports and alerts | None supplies a prepared card field. Ready status and missing IDs retain the existing behavior on fallback. |

## Installation, diagnosis and rollback

Run `naukri247 migrate` as the jobs owner. Installation creates empty objects
and attaches triggers without a data fill. Existing binaries keep their reads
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
