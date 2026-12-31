# Application closing day

## Progress

Tests first on `task/closed-by-date` from `71b148ff`. Synthetic Actions fixtures only.

- `d58ed1ae17db53827007c5793d5feb1cf7b45b31` started crawler 52994389098 and API 52994389304.
  The API / core formatted-source artifact differed in OutageCatalog (line wrapping of the
  upgrade condition, query, export and fence). Applied that artifact before the final format
  step. ConfirmationProbe also explicitly expected expired ID 100012 in Browse. Updated
  its expected IDs for both confirmation modes. Added offline restart and warm group checks.

## Decision and boundaries

Use a view. 052 records a reason when a writer or sweep runs. That cannot guarantee
midnight expiry if the board is unchanged or no process is running. 054 puts one
statement-time predicate on the existing canonical scan through private
`jobs.open_jobs`. Its scalar subquery computes the India date once. A long-lived
transaction gets the next date on its next statement. No job backfill, deletion,
new hold, release of another hold, scoring or extraction change.

Both 049 (the input to 040) and the independent 048 date projection use that scan.
054 deparses those two installed definitions with a fixed search path, checks the
base reference, substitutes the private view and keeps their public shapes and
security barriers. The original LJ-1 columns, identity and grants stay intact.
051 derives membership from LJ-1. Browse and detail intersect cached IDs with
current publication, ranking intersects with eligible rows. OpeningIndex also
checks the publication revision so a restored member can rejoin a warm group.
043 already tests the earlier of apply_by and seen_until against the statement
day. No ready rebuild. 050 reprojects on corrections. Stats already expire at
India midnight. A page already rendered changes on the next read.

A changed stored day advances the existing revision transactionally, including
extensions and removal. No change on an identical update. The revision invalidates
a stale export until the next successful refresh, even without a new full crawl.
The exporter reads a sparse map of dated, published, non-resolved IDs from the
additional column of published_hold_revision in its repeatable-read snapshot.
The private fence binds this map, revision and payload digest together. Each read
filters the original file, recalculates count, confirmations and all three digests.
The Worker still receives the same bounded row formats. No daily rewrite, file
refill or network call is needed for the clock check. During simultaneous database
failure the last validated export can enforce known deadlines but cannot know
about changes committed after export. Pre-054 files require live validation.

## Preview before migration

As the jobs owner, before installing 054, list only otherwise published openings.
The final predicate selects all that will disappear immediately. For tomorrow's
additional losses use equality to the India day instead. No live query was run.

```sql
BEGIN READ ONLY;
SELECT p.id, p.company, p.title, j.apply_by
FROM jobs.published_jobs p JOIN jobs.jobs j USING (id)
WHERE j.apply_by < (statement_timestamp() AT TIME ZONE 'Asia/Kolkata')::date
ORDER BY j.apply_by, p.id;
ROLLBACK;
```

## Rollout and way back

Install through 054 with the normal crawler migration command. The two-second
lock timeout aborts on contention. Retry the migration in a quiet window.
The old API selects revision by name and the public card columns are unchanged
(checked against origin/main eaef32c0). Install the updated API and verify a new
export before relying on offline expiry. An old binary cannot filter an old file
across midnight. No Worker change.

For rollback restore the previous API and stop exports during the switch. As
the jobs owner run the following in one transaction. Restore 049 and just the
048 view definition from the same release checkout. Never rerun 048 data work.
The revision is monotonic. Re-export with the restored API.

```sh
# From the repository root, with the owner connection selected by the operator.
m=crawler/internal/store/migrations
{
  echo "BEGIN; SET LOCAL lock_timeout='2s';"
  cat "$m/049_broad_confirmation.sql"
  sed -n '/^CREATE OR REPLACE VIEW jobs.published_job_dates /,/^FROM eligible j;/p' "$m/048_publication_dates.sql"
  cat <<'SQL'
DROP TRIGGER closing_copy ON jobs.jobs;
DROP FUNCTION jobs.invalidate_closing_copy();
DROP VIEW jobs.published_hold_revision;
CREATE VIEW jobs.published_hold_revision WITH (security_barrier=true) AS
SELECT revision FROM jobs.publication_hold_state;
REVOKE ALL ON jobs.published_hold_revision FROM PUBLIC;
GRANT SELECT ON jobs.published_hold_revision TO naukri247_api;
DROP VIEW jobs.open_jobs;
UPDATE jobs.publication_hold_state SET revision=revision+1, changed_at=now();
DELETE FROM jobs.schema_migrations WHERE version='054';
COMMIT;
SQL
} | psql -X -v ON_ERROR_STOP=1
```

Use the preceding crawler version until reapplying 054. The rollback assumes
the normal API role exists and no subsequent migration depends on 054.

## Actions measurements

`5194ff6bb0e8be5eff8f921f5a96b1cd16f27a6e`, [crawler 52994665835](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52994665835).
`TestCompanyLadderCost/PostingDateUpgrade/100000` ran in both samples and store-1
with PostgreSQL 18. For each query discard one warm-up pair and take the median of nine
alternating executions per version on the same synthetic rows. Roll back to the original
052 schema between trials, install 054 outside timing, disable JIT and parallel workers.
Compare the same result sizes with no expired rows. List probes select 20 rows from
cards joined to dates, ordered by date and ID, with a lower ID bound on reverse.
These measure database queries, excluding HTTP, account state and Java rendering.

| Job and query | Before ms | 054 ms | Change |
|---|---:|---:|---:|
| samples count | 711.74 | 727.72 | +2.24% |
| samples forward | 1040.60 | 1048.74 | +0.78% |
| samples reverse | 984.12 | 1002.82 | +1.90% |
| store-1 race count | 642.41 | 643.86 | +0.23% |
| store-1 race forward | 927.73 | 944.27 | +1.78% |
| store-1 race reverse | 872.14 | 874.94 | +0.32% |

### Upgrade fixture correction

`5194ff6bb0e8be5eff8f921f5a96b1cd16f27a6e`, crawler 52994665835, store-2
164085813298 failed TestMatchingLookupUpgrade at matching_upgrade_test.go:48
("changed function identity, grants, views or source data") and TestCutoverReaders
at publication_reader_cutover_test.go:168 ("047 view signature, grants or reader
output changed"). Both used oldViewContract, which included two 054 additions.
Keep every 047 attribute check. Separate the private open_jobs view and only the
second JSONB closing_days column with no column ACL. Check denial of the private
view as the API login and the empty map in the original fixture. TestClosingMidnight
passed. API 52994665845 core passed 397 plus 2 tests with zero skipped.

## Final code verification

Code `9652bbfc233c9d6c5fcf3a709cfbbfe3bdd6e58f`. Earlier API runs
52994389304 and 52994665845 were superseded and their remaining ordered jobs
cancelled to free the branch. Crawler 52994389098 was also superseded.
Only GitHub Actions built or tested code. Watched with
`gh run watch 52996742758 --interval 40 --exit-status` and
`gh run watch 52996742752 --interval 40 --exit-status`.

Same method on the final code, from [samples](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52996742758/job/164092624431)
and [store-1](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52996742758/job/164092624402).
All six median increases were below 5%.

| Job and query | Before ms | 054 ms | Change |
|---|---:|---:|---:|
| samples count | 518.16 | 524.48 | +1.22% |
| samples forward | 734.31 | 740.81 | +0.88% |
| samples reverse | 704.17 | 709.25 | +0.72% |
| store-1 race count | 599.91 | 621.47 | +3.59% |
| store-1 race forward | 868.42 | 888.22 | +2.28% |
| store-1 race reverse | 819.49 | 834.45 | +1.83% |

Both 9652bbfc runs passed. Crawler 52996742758 took 12m42s and API
52996742752 took 18m04s. Store-2 job 164092624565 confirmed
TestMatchingLookupUpgrade, TestCutoverReaders and TestClosingMidnight passed.

## F1 and F2 follow-up

- F1 test first in `74d85275`. JobsIntegrationTest.oneFilteredCopyPerDayFenceAndExport
  releases 24 concurrent readers together and checks object identity across all
  responses. A second day rebuilds once even with the same survivors. The original
  cached copy still contains the expired row. A new export replaces the result,
  a valid fence from the wrong file withholds it, and a moved live revision
  withholds it even when the cache is warm.
- `d1f490e1` keeps one derived result under the existing synchronized read.
  The key is the India day and verified fence (file digest, revision and deadline map).
  Disk byte comparison and revision checks still run before reuse. A hit skips
  parsing the saved file, filtering, serialization and response digest computation.
  On a miss release the previous entry before building. When nothing expires,
  the entry references the original copy. Legacy files keep their live validation.
- F2 in `1c4e91f9` changes only the Modal history date to 2026-12-31 in the page
  and the Markdown used by legal.test.ts. The separate privacy consent version
  and its Updated label stay unchanged.

Verified on `1c4e91f9ef566c719434469baeb3733f53213a7e` with
`gh run watch 53002501865 --interval 45 --exit-status` and
`gh run watch 53002501925 --interval 45 --exit-status`.
[API 53002501865](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53002501865)
passed in 13m17s, all six jobs. Core passed 398 plus 2 tests with zero skipped.
The Surefire artifact records the new concurrency test passing in 0.195s.
It checks shared result identity, not peak heap usage on a production-sized file.
[Web 53002501925](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53002501925)
passed in 6m43s including the D-174 text and version comparison. The two optional
landing galleries were skipped. No deployment or production access.
