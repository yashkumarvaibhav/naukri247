# Migration 048 and older clients

## Progress

2026-12-30 IST · **Unsafe with an old writer.** The old API can still read its
views, but its raw date filters still include edits and uncertain dates.
Stopped with the regression failing on `task/posting-dates-cutover` from
`d9387efb4d6285f01716f9c38035ca650cadc770`. No product changes.

| Pushed revision | Crawler (task) run | Result |
|---|---|---|
| `58b57d0d7d4c69dd5c93eda4376f2785b601776d` | [52592194340](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52592194340/job/162736292415) | Store failed before 048. The fixture selected both `id` and `id::text` and used an ambiguous sort key (42702). Five other jobs passed. |
| `19c70bf5ae7341cd952e281a27b1e346f6771afc` | [52593740727](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52593740727/job/162741612861) | Includes `7fe329e5` with qualified `j.id`, discovery and interruption tests, plus the reader tests. Only `TestCutoverLegacyWriter` failed in store. Lint, build, crawl, samples and other packages passed. |

## What breaks

The unsafe sequence is **install 048, then let a 047 writer insert a job
or change its canonical stamp without supplying evidence**. This also
affects a reader that joins the new companion. The failing rows all kept
their original discovery of 2024-05-01 18:30 UTC (May 2 in India).

| Legacy operation | Greenhouse edit | Ambiguous career JSON | Unproved Workday | Incorrect Posted day in India |
|---|---|---|---|---|
| Changed canonical and source timestamps plus search day | ID 2 | ID 3 | ID 4 | 2024-03-01 |
| New job, source and search row | ID 6 | ID 7 | ID 8 | 2024-02-02 |

All six should show first seen on 2024-05-02 with no effective posting.
Instead they returned `posted`, `legacy.posted_at`, unknown precision, the
raw stamp as effective and **all three eligibility flags true**. The same
six failed again after `Migrate` (12 mismatches across four subtests).
This proves false eligibility. Actual alert delivery also depends on a
separate discovery window and was outside this test.

The [companion join](../../crawler/internal/store/migrations/048_publication_dates.sql#L178)
requires the original job, company and stamp. New IDs have no snapshot.
A changed stamp loses the match. With no live fact, the
[eligibility expression](../../crawler/internal/store/migrations/048_publication_dates.sql#L230)
accepts a non-late legacy stamp by default. The
[migrator](../../crawler/internal/store/migrate.go#L52) skips an already
recorded 048. A repeat therefore leaves these rows exposed.

**The unsafe interval starts when the file commits**, even if the version
record is still missing. Keep old ingestion and digest delivery paused
across the cutover per the [existing rollout order](posting-dates-site.md#rollout-and-rollback).
The tests give no basis for restarting an old writer after a rollback
of application code. No operational step was taken.

## What held in run 52593740727

The workflow runs the store package without verbose success lines. The
completed package failure list contained only the four writer subtests above.

| Check | Observed result |
|---|---|
| Failure inside 048 | A late 42P13 left the 047 catalog, version ledger, source, canonical and search rows unchanged after removing the fixture conflict. Clean retry and repeat preserved rows and snapshots. |
| Version insert failure | The file committed before the separate marker insert failed. The new columns, snapshots and view were present without version 048. A quiet retry recorded 048 without replacing the snapshots. No interleaved writer was tested in this gap. |
| Old API reads | Old view columns and grants and the three sets of returned rows stayed identical. Both raw matching filters returned IDs 4, 3, 2, 1. The staged evidence-aware card query returned only ID 1 at the same cutoff. SQL compatibility alone leaves old date semantics in place. |
| Access | The synthetic API could read the old views, including the column-only ready projection. New objects stayed private. The narrow grants passed the repository role proof and rollback restored denials. |
| Visibility and clocks | Day 7 and Workday day 14 remained visible. Stale, null, held and quarantined cases were excluded and returned on reconfirmation or release. Missing dates, later instants on the same India day and later days failed eligibility. Exact discovery ties qualified on the genuine control. |
| Writer controls | Genuine Ashby IDs 1 and 5 remained eligible. Updating only risky source stamps preserved the existing canonical exclusions. The old writer could still write the raw/search columns and visibility and discovery remained intact. |

## Scope and reproduction

The tests use the disposable PostgreSQL 18 store service in the existing
crawler task workflow. The runner executes `go test -timeout=25m -race ./internal/store`
from `crawler/`. The workflow also runs its normal lint, build, crawl, sample
and other package jobs. No local build, database or test execution.

Each test push triggered one new run. I matched the SHA via
`gh run list --branch task/posting-dates-cutover --commit <SHA> --json databaseId,headSha,status,workflowName`
and watched with `gh run watch 52592194340 --interval 20 --exit-status` and
`gh run watch 52593740727 --interval 25 --exit-status`. I checked job results
with `gh run view` and filtered the Actions store job logs with
`gh api repos/{owner}/{repo}/actions/jobs/<job-id>/logs`. No reruns.

- `publication_cutover_test.go` installs embedded SQL through 047 with
  `installMigrationFixture`. The image login sets up synthetic roles and
  switches identities. The schema owner loses database CREATE before
  `Store.Migrate` applies 048 and performs the version check on repeat.
  The writer uses explicit 047 columns in the pattern of `b040d92`
  `store/apply.go`. The four boards represent Ashby publication, Greenhouse
  edit, ambiguous career JSON and Workday age-derived stamps.
- `publication_upgrade_test.go` interrupts the last function definition with
  a conflicting return type. A separate trigger vetoes the version insert.
  The tests distinguish file rollback from a committed file without a marker.
  They compare catalog objects, ledger entries, original rows, row versions
  and private source and job evidence. The marker retry assumes no new writes.
- `publication_reader_cutover_test.go` compares ordered columns, types,
  modifiers, collations, owners, options and ACLs across old views. Under
  `SET LOCAL ROLE naukri247_api` it reads cards and both matching paths,
  including the raw filter and ordering from `b040d92`. It checks private
  privileges and real denials before staging the SPEC §4 grants in a
  rolled-back transaction with `api/verify-publication-role.sql`.
  Visibility includes 7/14-day IST boundaries, missing confirmation,
  reconfirmation, holds and quarantine. Date checks separate India display
  days, UTC search days, original discovery, last check and all three flags.

## Limits

The tests use invented rows and SQL projections. They exercised synthetic
NOLOGIN `naukri247_crawler` (jobs owner) and `naukri247_api` through role
switches. Separate login sessions with real credentials, deployed grants,
non-owner writers and other operator or service roles were untested.
The tests do not start old binaries or exercise real catalog scale,
concurrent load, process death or a previously recorded development copy
of 048. No workflow, migration, product code or live access changed.
