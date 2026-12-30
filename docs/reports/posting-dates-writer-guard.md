# Posting date guard for 047 writes after 048

## Progress

### Board inserts · 2026-12-30

**Status at `62dbb26c7cf14b221ab7d3154374b301f084e56f`.**
[Crawler 52645476490 passed](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52645476490).
[API 52645476498 failed](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52645476498/job/162917531820)
in a mobile profile test. The two-workflow gate remains open.
The [049 proposal](#proposed-separate-migration-049) is tested in isolation only.

**Reproduced in 043 on both 047 and 048.** No change to live migrations.
The deadline fires in the matching refresh, which runs on both inserts
when the confirmation marker is absent. The new date capture does not
run on job insertion. Dropping the 048 creation-day index in a disposable
fixture did not prevent the failure.

Started at `dbb9af34fe88d2b51d1f9f72a1a9c90d96bac7b5`.
[52625273213](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52625273213/job/162849823470)
at `af76a90e1d71988c649709cf8725fe6dc1035b7e` and
[52623428326](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52623428326/job/162843463598)
at `7bebd23146cdea31c09d6e29e77d5caacb43a487` both timed out in
crawler / store after 24m56s in ReextractWithVectors at apply.go:653.
Their stacks show the source upsert. Neither historical run captured
the plan or statistics at that moment. The observed six versus zero
timeouts do not establish that 048 is necessary for the fault.

[Saved insert timings and two full nested plans](posting-dates-writer-guard-evidence.txt)
include the last completed eight-page control and a 400th candidate
source insert. The negative control uses fewer rows per page, so compare
the repeated work and completion status rather than computing a speedup
from those two times.

#### Controlled statistics

[52633074212, store 162876036741](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52633074212/job/162876036741)
at `a3e47d2d587c8fd8a35e027f0680b23cadd99eab` passed all 24 cases.
Each 048 case calls `vectorBoard(t,w,400)` once. The 047 control replays
the paired job inserts and source upserts in one transaction with the
same arguments except for remapped keys and the absent date_fact column.
It does not replay unrelated ApplyBoard work. Each case starts from
a fresh migration fixture and reset. The controls analyze before loading
the board. The small fixture retains 40 rows or truncates them again.
Autovacuum off refers to jobs, job_sources and ready_matching. Enabled
does not establish that a worker actually ran.

Seconds summed over 400 job and 400 source calls, including driver and
tracing overhead. The maximum single call across 19,200 was 19.476 ms.

| Statistics before new board | 047 off | 048 off | 047 on | 048 on |
|---|---:|---:|---:|---:|
| No manual analysis | 0.937 | 0.976 | 0.910 | 1.000 |
| Empty | 1.043 | 1.120 | 1.037 | 1.122 |
| 40 retained | 2.129 | 2.211 | 2.083 | 2.198 |
| 40 then truncate | 4.081 | 4.222 | 4.020 | 4.119 |
| Empty sources only | 0.909 | 0.985 | — | — |
| Empty jobs only | 1.039 | 1.147 | — | — |
| 30,000 analyzed | 3.905 | 4.065 | — | — |
| 30,000 loaded without analysis | 3.933 | 4.090 | — | — |

#### Collecting statistics while the transaction is open

[52635366631, store 162883682443](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52635366631/job/162883682443)
at `4a40814a7680147d666d7776bd2ea871136536eb` isolated the timing.
After 100 pairs a second session saw zero committed jobs on seven
occupied pages. The writer saw its own growing table. In 043,
`wanted` reads `jobs.matching_expected WHERE id=ANY(affected)`.
The ID restriction reached one jobs scan. Other aliases of jobs
were joined by filtering. PostgreSQL estimated one row for j_2,
got 400 and scanned j_3 400 times, reading 400 rows each time.
The j_4 scan also ran 400 times and discarded 399 rows each time.
The actual source refresh hit 22,918 shared buffers on both versions.
When analyzed empty before the load, the tables had zero pages too.
That 048 refresh at row 400 took 0.786 ms with 165 shared hits.

| Statement | Call 100 ms | 200 | 300 | 400 | Nested refresh at 400 ms |
|---|---:|---:|---:|---:|---:|
| 047 job | 0.676 | 18.380 | 38.711 | 66.038 | 64.393 |
| 047 source | 0.730 | 18.567 | 39.373 | 67.304 | 65.392 |
| 048 job | 0.950 | 18.885 | 38.928 | 65.758 | 64.184 |
| 048 source | 0.988 | 19.102 | 39.273 | 67.150 | 65.094 |

**Failing regression.** [52637288385, crawler / store 162890089701](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52637288385/job/162890089701)
at `232f7509e2a9afbebffae0f7eb78cdd58d642538` failed
`TestBoardWritePlans`. With background maintenance disabled, collecting
jobs statistics alone after 128 pairs recorded zero rows on eight pages.
The very next job insert exceeded 200 ms on both versions. PostgreSQL
reported SQLSTATE 57014 inside `jobs.refresh_matching()` line 110,
the 043 `WITH wanted` statement. The 160 and 240 checkpoints failed
similarly. The page sweep stopped at job 122 even without the 048 index.
Source statistics alone completed all 400 pairs. These are observed
page counts on this data and PostgreSQL version, not general thresholds.
The timed-out statement cannot emit its own completed auto_explain plan.

#### Where the risk applies

* **Analyzed catalogue.** On 30,000 committed synthetic jobs and sources,
  adding one 400-job board used jobs_pkey and job_sources_job. The 048
  source refresh at row 400 took 0.156 ms. The zero-visible-row condition
  did not hold. Board size alone did not reproduce it.
* **First large board.** A single transaction after a reset can expose
  pages before any rows commit. A concurrent statistics sample can
  trigger the bad plan even without 048. With a last_checked_backfill
  marker, 043 returns early on job insertion and normally defers a new
  unconfirmed source to confirmation. The measurements above exercise
  the marker-absent path. Other writes can still refresh matching.
* **Restore.** A bulk load of 30,000 committed rows without analysis
  also used indexed lookups (0.142 ms). A restore into empty tables
  that overlaps statistics collection and one-key refreshes can meet
  the failing conditions. This simulates data and statistics states,
  not a physical backup restore. No live database was inspected.

#### Proposal experiment

[52639716242, crawler / store 162898197828](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52639716242/job/162898197828)
at `d76f483912b0e5d62018339d317acf321f4e49ad` finished the proposed
400-pair writer in the jobs sweep. The test then stalled until the
25-minute package deadline in the separate unbounded CheckMatching
comparison (board_write_plan_test.go:200, ready_matching.go:49).
The writer session deadline did not cover this second connection.
The next probe bounded both sessions and compared all 400 rows by key.
It retained ordinary full comparisons before and after a 20-row update.
The broad check under pathological statistics remains a separate issue.

[52643878417, store 162912125626](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52643878417/job/162912125626)
at `d9fc97148dd9a42a90a556cfb365f6eb632ff627` passed. For the negative
controls only, fillfactor 20 exposed eight pages early enough to capture
a completed slow plan within the 200 ms statement deadline. Both controls
stopped on job 85 in 043. At source 84 on 048, j_2 returned 84 jobs,
j_3 returned 84 on each of 84 loops, and j_4 ran 7,056 times. This was a
single affected ID. The refresh took 192.392 ms with 228,464 shared hits.
The 047 source refresh took 193.326 ms. This confirms growing work
inside a nested loop. The historical CI runs lack the telemetry to
attribute the statistics snapshot to a particular background worker.

#### Proposed separate migration 049

Leave 043 intact. In a new migration, replace the definition of
`jobs.refresh_matching()` with its 043 definition changing only the
body of `wanted AS MATERIALIZED` to the following. Preserve SECURITY
DEFINER, the fixed search path, ACLs, advisory lock, transition tables,
the backfill checks and the unchanged compare/delete/returning logic.

```sql
SELECT * FROM jobs.matching_expected WHERE cardinality(affected)=1 AND id=affected[1]
UNION ALL
SELECT * FROM jobs.matching_expected WHERE cardinality(affected)<>1 AND id=ANY(affected)
```

The array is produced by array_agg. A singleton now supplies equality
across the joins. The alternatives are mutually exclusive. At 400 on
048 with the original density and the snapshot at 128, the source
refresh used one scan of j_5 and three single-loop index scans on the
scalar ID. The array branch was never executed. It took 0.442 ms with
116 shared hits. All 400 pairs finished on 047 and 048 with the same
200 ms statement and 35 s transaction limits. On 048 all 400 typed
rows agreed with matching_expected, including both deadlines, at
snapshots 100, 128 and 240. Full comparisons before and after a
20-row edit passed under ordinary statistics with and without the proposal.

The final focused `TestMatchingLookupProposal` runs the 128 checkpoint
against a disposable copy only. Its ANALYZE on a second connection
induces the fault condition. No change to the original ladder test or
any limit. The 048 diff is explanatory comments only. No executable
migration or production writer has changed. Before shipping a follow-up,
check multi-key refreshes, broad comparison and repair under these
statistics, plus the full matching, role, rollback and cost suites with
the new migration actually installed.

#### Final code checks

[Crawler 52645476490](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52645476490)
passed all six jobs at `62dbb26c7cf14b221ab7d3154374b301f084e56f`.
[Store](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52645476490/job/162917531972)
finished in 514.711 s with the isolated proposal and existing date,
matching, preview, vote, expiry, undo, role and cost tests. The verbose
[samples job](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52645476490/job/162917532075)
reported ReextractWithVectors passing in 7.14 s. Its re-extraction
comparison measured 587 ms without the vector trigger and 638 ms with
it. Those two numbers do not measure the insert phase.

[API reports 18196678209](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52645476498/artifacts/18196678209)
on that SHA contain 376 tests, no failures, errors or skips. I read
the Surefire XML and publication reports from
`gh api repos/{owner}/{repo}/actions/artifacts/18196678209/zip`.
Confirmation was active with 100,003 synthetic sources and 100,000
current deadlines. Both paths agreed at all 100,000 positions. The
four-call medians were 1,086 ms ready and 3,351.5 ms ordinary. The
ordinary median exceeded the MA-9 three-second target. The broad
companion executed in 257.811 ms. One and twenty IDs took 0.349 and
0.610 ms. These are single-run read measurements on the existing
migration set. They do not measure a deployed fix.

**API workflow failure.** [52645476498, api / accounts 162917531820](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52645476498/job/162917531820)
failed on `62dbb26c7cf14b221ab7d3154374b301f084e56f` in the production
Worker connected browser step. The mobile-360 experienced profile
scenario at `web/browser/profile.spec.ts:34` exceeded 30,000 ms.
The log lists the final attachment `16-revoked-scrubbed` and gives
no failing store statement. This step reported 231 passed, 12 skipped
and one failure. The test also ran earlier in the connected suite.
The evidence does not establish what consumed the browser deadline.
No profile code, workflow, timeout or migration behavior changed.
The store proposal runs in a separate crawler test database. No rerun
or push just to restart CI was made. The evidence-only follow-up is
outside the task workflow path filters.

#### Reproducing the insert measurements

All execution used the existing Actions PostgreSQL 18 service and
`go test -timeout=25m -race ./internal/store`. The samples job also ran
the original vector test with its usual verbose filter. The diagnostic
commits preserve the independent experiments. Use `git show` to inspect
their harnesses without changing branches. The service logs retain
the individual microsecond arrays and last sampled plans for each case.
The timings include client overhead. auto_explain used nested statements,
ANALYZE, BUFFERS and TIMING OFF. At the failed checkpoint PostgreSQL
also logged the statement and the PL/pgSQL function line.

```sh
git show a3e47d2d:crawler/internal/store/board_write_plan_test.go
git show 4a40814a:crawler/internal/store/board_write_plan_test.go
git show 232f7509:crawler/internal/store/board_write_plan_test.go
git show d9fc9714:crawler/internal/store/board_write_plan_test.go
gh api repos/{owner}/{repo}/actions/jobs/162890089701/logs | grep -A15 'ERROR:  canceling statement due to statement timeout' | head -16
gh api repos/{owner}/{repo}/actions/jobs/162912125626/logs | grep -E 'LOG:  (BOARD|NESTED) '
```

I matched runs to their head SHAs with `gh run list` and `gh run view`,
then used numeric watches and read the corresponding job logs.

```sh
gh run watch 52633074212 --interval 25 --exit-status
gh run watch 52635366631 --interval 30 --exit-status
gh run watch 52637288385 --interval 30 --exit-status
gh run watch 52639716242 --interval 30 --exit-status
gh run watch 52639716242 --interval 25 --exit-status
gh run watch 52643878417 --interval 25 --exit-status
gh run watch 52645476490 --interval 25 --exit-status
gh run watch 52645476498 --interval 25 --exit-status
```

The second watch of 52639716242 resumed observation after an interruption.
No reruns, local tests, live data, operational changes or release.

### Earlier discovery checks

**Discovery-only restore fixed.** [Crawler 52625085746](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52625085746)
and [API 52625085730](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52625085730)
passed on `df031c4391d934161b4b57019281dfe0f6d139c2`, including
connected Worker checks. No reruns, workflow edits or operational changes.

2026-12-30 · Discovery-only restore follow-up from `7f157d158bebaa0344ececf0ebe7cf677d777523`.
Test-first move fixture compares earlier discovery and an exact tie with
four and five jobs, including nonempty URL changes, one-row previews,
repeat and expiry.

[Run 52623432466, failed store job 162843477437](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52623432466/job/162843477437)
at `ec216b78ecfbc4bafd760fa06aebeaeaf7e0280b` failed only
`TestLeverMoveDiscoveryOnly` in store. At lines 103 and 108 earlier
discovery kept 4 instead of 3 votes or 5 instead of 4. The tie kept 3
instead of 4 or 4 instead of 5. The five-job previews inverted cluster
status. Line 122 showed one false expiry credit and one missing credit.
The changed nonempty URL control passed.

### Discovery-only restore

A split can move a source to a new job before restoring that job's
`first_seen_at` in a separate statement. See `apply.go` in `applyFull`
and the retained-job repair in `folded.go` in `catalog.restore`.
The migration already checked the canonical clock while deciding a
creation vote. The trigger did not listen for changes to that clock,
so a vote based on the temporary discovery time could survive the move.

At `df031c4391d934161b4b57019281dfe0f6d139c2` only the 048
`capture_legacy_job` trigger changes production behavior. A clock-only
update now refreshes legacy evidence when the truth of
`posted_at <= first_seen_at` changes. Exact ties qualify. A repeat or
a change on the same side of the cutoff adds no refresh. The existing
guard for live facts and missing raw postings remains. The trigger
does not write either clock. The public projections, identity tests,
expiry transfer, undo, grants, indexes and reader queries are unchanged.

The synthetic SQL fixture moves a link from job 8 to job 9, then
restores discovery alone from the moved link. The stamp is 2024-02-01
18:30:01 UTC. Both adjacent microseconds and the tie are on February 2
in India. This isolates the instant guard from the later-day guard.
The two one-row stored previews cover an unaffected member and the
moved job. The tests repeat the migration and restore, then delete
the last source before deleting the canonical job to exercise the
existing expiry trigger. They check the source, canonical, companion
and UTC search values, including unchanged discovery on the source.
A different nonempty source URL prevents a vote even at the exact tie.
Matching the canonical URL restores it and a new mismatch removes it.

The workflow uses the existing `go test -timeout=25m -race ./internal/store`
command from `crawler/`. I used `gh run watch 52623432466 --interval 20 --exit-status`
to check the failing job, filtered the diagnostic log with
`gh api repos/{owner}/{repo}/actions/jobs/162843477437/logs` and pushed
the fix with the evidence. The two watches for the code SHA were
`gh run watch 52625085746 --interval 30 --exit-status` and
`gh run watch 52625085730 --interval 30 --exit-status`.

[Crawler 52625085746](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52625085746/job/162849031720)
passed all six jobs. Store finished in 472.600 seconds. Its package-level
success covers these assertions, the nonempty URL control, earlier
writer and sibling tests, undo, role checks and existing cost limits.

| Jobs | Restored discovery | Votes | Clustered | Eligible | Expiry credit for job 9 |
|---:|---|---:|---:|---:|---:|
| 4 | One microsecond before posting | 3 | 0 | 3 | 0 |
| 4 | Equal to posting | 4 | 0 | 4 | 0 |
| 5 | One microsecond before posting | 4 | 0 | 4 | 0 |
| 5 | Equal to posting | 5 | 5 | 0 | 1 |

[API 52625085730 synthetic reports](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52625085730/artifacts/18188414360)
show 376 tests, zero failures, errors or skips. Both matching paths
agreed on all 100,000 positions with confirmation enabled. Ready and
ordinary four-call medians were 1,095 and 3,380 ms. The broad companion
plan took 253.101 ms. One and twenty IDs took 0.331 and 0.614 ms.
These are single-run synthetic read costs. The fixture models the legacy
SQL sequence without starting an old binary. No production throughput,
deployed roles or live expiry behavior was measured. The old-reader
and recorded-version limits below still apply.

### Earlier Lever sibling work

**Lever regression confirmed and fixed.** [Crawler 52617773723](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52617773723)
and [API 52617010618](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52617010618)
passed on identical unreleased 048 SQL, including isolation, matching and
connected Worker checks. A disputed fifth job now leaves four votes in
both arrival orders. No release or operational action was taken.

2026-12-30 · Lever follow-up from `925a62b827d73ebac98e2437d7754e9e5ca9dac1`.
Added a regression comparing the same four established creations and a fifth
job with two Lever sources before and after 048 in both arrival orders.
The clocks differ by one millisecond within one India day. A second test
checks source edits, stored preview and all three flags at the threshold.

[52610388665](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52610388665)
at `b902a534` timed out in store and samples at 25 minutes during
`TestCompanyLadderCost/ReextractWithVectors`. Neither timeout demonstrated
the Lever problem. Added rekey, expiry and recovery cases and placed the
Lever fixture earlier in store. [52615059301](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52615059301/job/162814869506)
at `3d73ace3` completed store in 533.449 seconds. Both pre-048 orders and
conflict-first after 048 passed. Match-first after 048 reported five
votes, five clustered jobs and zero eligible jobs twice, including after
repeat. Stored preview returned the stale creation for ID 9. All six
source-edit cases also failed. The other five jobs passed. Added bare and
live source controls and disputed expiry at `243bf225` before editing SQL.

### Why order mattered

The first matching link inserted a canonical creation snapshot. A later
conflict returned no candidate. The old upsert could promote independent
proof, but an empty input left the earlier vote intact. A stored source
stamp also survived title, hash or link changes that invalidated the match.

At `f053d9478da7d0669bb003daf27ad0d73e4e4041`, the write path checks
current employer, source key, nonempty matching title and link, content
hash, exact millisecond stamp, discovery and creation evidence for every
link. Live source evidence takes precedence. A job with no remaining
proof loses only its current inferred creation row. A risky origin can
replace that inference with a private exclusion. Independent publication
proof and existing exclusions remain protected. All reads still use the
same keys. No public view, threshold, visibility, grant or undo SQL changed.
The new helper runs as caller with PUBLIC execution revoked.

The fixture uses jobs 5–9. Job 9 has a matching timestamp of
2024-02-01 18:30:00 UTC and a sibling one millisecond later. The expected
creation day is 2024-02-02 in India in both cases. With a conflict the
first four jobs keep creation evidence and job 9 retains its raw posting
with unknown precision. All five remain eligible. With full concordance
the fifth identity counts once, all five show an online-since bound
and none is eligible. Source-only removal contributes no expiry credit.
The departing last source leaves the last decision available to the
existing canonical expiry trigger.

### Lever verification

[Crawler 52617010605](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52617010605/job/162821531803)
at `f053d947` passed five jobs. Store reached the expiry case after the
order and edit checks. The direct owner fixture omitted the pre-delete
hook normally installed by `Open`. It panicked at `Store.callHook`.
Test-only commit `51868862f910a3967701d45cdf07f5cb66b6f309`
installs a recording hook and asserts that only job 9 departs.

[Crawler 52617773723](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52617773723/job/162824215440)
at `51868862` passed all six jobs including `go test -timeout=25m -race ./internal/store`
in 537.919 seconds. The SQL blob is `823709c4c26d4cb813f686f7e3b6fef9880f2181`
on both `f053d947` and `51868862`. Store emits a package result, without
individual success logs. These are the assertions exercised on the fixture.

| Conflicting fifth job | Before 048 | After 048 | After repeat |
|---|---:|---:|---:|
| Matching link first | 4 votes | 4 votes | 4 votes |
| Conflicting link first | 4 votes | 4 votes | 4 votes |

* Both rows of the matrix check the private preview and all five visible
  projections. There are zero clustered jobs and five eligible postings.
  The primary preview marks ID 9 as unverified legacy Lever history.
* A second matching source counts once. A changed or missing stamp, title,
  content hash, link or blank key removes the fifth vote. Restoring the
  match restores the cluster. A bare sibling and a conflicting live
  creation also prevent that vote. The canonical hash is checked too.
* Moving the conflicting link between jobs 9 and 8 changes which job has
  the disputed origin. Deleting a conflicting link restores concordance.
  A duplicate disappearing adds no expiry credit. The real store expiry
  path removes the last link and job, credits exactly one vote and keeps
  the four survivors clustered. Removing both disputed links in one SQL
  statement before deleting their job adds no credit.
* A verified original at the same instant wins over a creation. A new
  sibling blocks batch undo. Removing it permits exactly one restore,
  followed by a zero-row repeat. Reintroducing a conflict removes the
  restored vote. A Workday exclusion and matching independent Ashby
  publication take precedence over legacy creation in separate checks.
* The previous six writer cases, discovery clocks, marker interruption,
  current and staged role checks, 4,100-row plan assertions and undated
  attachment guard remain in the unchanged suite.

The [API 52617010618 synthetic reports](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52617010618/artifacts/18186315369)
at `f053d947` show 376 tests with zero failures, errors or skips.
Confirmation was active for 100,000 current sources. Both matching
paths agreed on all 100,000 positions. Ready and ordinary four-call
medians were 856.5 ms and 2,363 ms. The broad companion executed in
197.392 ms and keyed reads for one and twenty IDs took 0.289 and
0.404 ms. These measurements use synthetic data and do not estimate
production throughput for large sibling sets.

This change is limited to the inferred canonical vote. It preserves raw
history and live facts and assumes the repository's writer serialization
and stable board definitions. It does not reclassify an already recorded
048. Older readers still cannot apply the evidence rules. The rollback
and operational limits at the end of this report still apply.

The tests use the existing store suite and PostgreSQL 18 service. I watched
the Lever pushes with `gh run watch 52610388665 --interval 30 --exit-status`,
`gh run watch 52615059301 --interval 30 --exit-status`,
`gh run watch 52617010605 --interval 30 --exit-status`,
`gh run watch 52617010618 --interval 30 --exit-status` and
`gh run watch 52617773723 --interval 30 --exit-status`.
No workflow or timeout changed and no run was restarted.

### Original writer guard

**Passed on the earlier writer-guard revision.** [API 52604635673](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52604635673)
at `4c948cc3` passed the API, isolation and connected Worker checks.
[Crawler 52606511016](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52606511016)
at `aba6813e` passed after a test-only decoder correction. The six original
false positives now fall back to discovery. Older readers remain unsafe
for date-sensitive decisions. No release or operational action was taken.

2026-12-30 · Started from `d9f1e073e14d1514dc008d21de4d32448e62c078` on
`task/posting-dates-writer-guard`. [Original store failure](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52593740727/job/162741612861)
showed six false postings on insert or update and again on repeat.
Added store regressions before changing SQL. They cover omitted versus supplied
facts, changing source evidence, corroboration, recovery, undo and writes
between file commit and marker retry. Verification uses Actions only.

[Regression push 4d67a4ee](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52598259790/job/162757151623)
failed the original writer test plus inherited evidence, source changes,
recovery preview and the file/marker gap. Five other jobs passed.
Added identity, live support and atomic refusal cases before committing the
guard. The implementation also checks plans on 4,100 synthetic jobs.

At `2d319169aa3963193179910dbfa4d70681150565` (includes `4c0d0f84`),
[API 52599900834](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52599900834)
passed. [Crawler 52599900786](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52599900786/job/162762791332)
passed five jobs. Store timed out after 25 minutes before the cutover tests.
The stack showed `TestCompanyLadderCost/ReextractWithVectors` in the 400-job
undated seed at `insertJob`. The stack alone cannot assign the elapsed time
to a particular SQL statement. Inspection found both capture queries were
entered even without either stamp. Added a transaction lock regression at
`a3c3542a`, then an early return for that path at
`4c948cc3151c979cbd72b420a2d9c1fb2fb0e65e`. The original timeout and
cost assertions are unchanged.

[Crawler 52604635523](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52604635523/job/162779090439)
at `4c948cc3` finished the store package in 512.770 s. Only
`TestCutoverWriterCost` failed. PostgreSQL 18 reported `Actual Rows` as
`1.00` and the Go test decoded an integer. Commit
`aba6813eeda2535737b1c3d27e0f8291c9b020f0` changes just the test decoder
to float64. It still requires exactly one returned row.

[Crawler 52606511016](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52606511016/job/162785499675)
at `aba6813e` passed all six jobs, including store in 497.180 s, lint,
crawl, samples, other packages and linux/amd64 and linux/arm64 builds.
The API and crawler revisions use the identical migration blob
`a59c7d904c42630be86905459df1ac1d0a83ad31`.

## Verified behavior

The existing workflow prints the store package result without per-test
success lines. The unchanged `TestCutoverLegacyWriter` and new tests run
in the Actions PostgreSQL fixture. Their assertions cover the following.

| 047 operation after 048 | Greenhouse | Career JSON | Workday | Genuine Ashby |
|---|---:|---:|---:|---:|
| Changed job, source and UTC search day | 2 | 3 | 4 | 1 |
| Inserted job, source and UTC search day | 6 | 7 | 8 | 5 |

All six risky IDs must display first seen on 2024-05-02 India time immediately
and after repeat. The effective posting and publication instant are NULL.
Posted-within, freshness and newness are false. Both Ashby IDs remain
eligible. The fixture checks the exact job, search and source values,
discovery, last check and all three raw projections. Other tests cover
the 7/14-day visibility boundary, holds, quarantine, original and staged
access, failed file rollback, interleaved writes before marker retry,
and independent corroboration surviving removal of a sibling. No original
test file changed.

## Why the six rows qualified

The original 048 took one snapshot on install. A new job had no snapshot and
a changed timestamp no longer matched its old one. The legacy fallback then
accepted a raw value before discovery. An older UPDATE also inherited any
live JSON left by a newer writer, even across a one-microsecond stamp change.
Repeating a recorded migration did nothing.

## How the guard works

* 048 shares its initial classification queries with write triggers. A job
  insert precedes source attachment. Attachment, reassignment and changes
  to either side can capture evidence, regardless of timestamp write order.
  Confirmation-only updates to last seen do not fire these triggers.
* When a stamp or its identity changes, paired PostgreSQL BEFORE triggers
  distinguish an explicit assignment to `date_fact` from omission. Only
  explicit non-null replacements of non-null facts get a temporary array
  wrapper in the first trigger. The second unwraps them or drops inherited
  proof. The trigger names determine their order. This preserves identical
  day JSON supplied for a different verified instant. Explicit NULL and
  unrelated changes keep their normal meaning.
* Source history is indexed by source and stamp. A rekey at the same stamp
  recomputes the private board, external key and reason. Reads still require
  all four fields. Job evidence is keyed by job, company and exact stamp.
  A different stamp cannot borrow earlier proof. Returning to a previously
  corroborated stamp preserves the proof even after the sibling disappears.
  Each distinct captured stamp consumes private space until its owner expires.
* Greenhouse edits, ambiguous career JSON and unproved Workday values use
  original discovery with no effective timestamp and three false flags.
  Workday remains suspect with a missing or divergent source date. After
  cutover a bare Greenhouse or JSON confirmation with no stamp, title or
  link supplies no date provenance. This preserves unrelated raw history.
  A match from another risky reader or Lever cannot corroborate. An
  independent publication needs the same company, nonblank key and matching
  nonblank title, and exact timestamp. Explicit approximate or creation
  facts cannot establish that match. Live canonical evidence still wins.
* There is no change to the SQL for the public companion, matching, cards,
  UTC search, the discovery cutoff, cluster threshold, expiry or undo.
  The new functions run with caller privileges and revoke PUBLIC execution.
  No grants were added. The API still needs the separately staged column
  grants and threshold function described in SPEC §4.

## Checks and limits

The disposable PostgreSQL 18 service runs `go test -timeout=25m -race ./internal/store`
from `crawler/`. The fixture uses synthetic 047 source, job and search writes
under the schema owner. The reader test switches to the synthetic API role.
The new recovery test uses the actual store window, assessment, write and
undo. A stale second row must abort the whole undo, leaving both undo records
available. After the simulated edit is rolled back, undo must restore both
sets of raw clocks, search dates, NULL facts and exclusions exactly once.

The undated fixture checks that neither history table gets a write lock
when the source and job are both undated. It then supplies a source stamp,
clears it and writes a canonical stamp. Both exclusions must survive.

The cost fixture starts with 4,100 jobs and changes 64 source and job stamps.
It checks cardinality and eligibility across the companion. For one job it
uses `EXPLAIN (ANALYZE, BUFFERS, TIMING OFF, FORMAT JSON)` on the two capture
queries and the private date basis. It rejects executed function scans and
sequential scans of jobs, sources or either history table. The partial
`legacy_creation_jobs` index isolates historical votes from excluded stamps.
The non-verbose workflow hides successful test logs including buffer counts.
This is a plan and correctness check. It sets no latency or throughput target.

The [API run 52599900834 synthetic reports](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52599900834/artifacts/18179480429)
for `2d319169` used PostgreSQL 18.7, JIT off and 4 MB work memory.
Confirmation was active with 100,003 sources. All 100,000 ready jobs had
current deadlines. Both matching paths agreed on all 100,000 positions.

| Measurement | Milliseconds |
|---|---:|
| Ready candidates, four-call median | 796.5 |
| Ordinary candidates, four-call median | 2,538 |
| Companion alone, broad EXPLAIN execution | 160.500 |
| Companion, one ID / twenty IDs, EXPLAIN execution | 0.310 / 0.489 |

The [earlier API run 52604635673 reports](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52604635673/artifacts/18180850896)
on the previous guard SQL at `4c948cc3` show 376 tests with zero errors, failures
or skips. The same confirmation and 100,000-position checks passed.

| Measurement | Milliseconds |
|---|---:|
| Ready candidates, four-call median | 780.0 |
| Ordinary candidates, four-call median | 2,387.5 |
| Companion alone, broad EXPLAIN execution | 168.585 |
| Companion, one ID / twenty IDs, EXPLAIN execution | 0.264 / 0.508 |

The broad API seed uses bare confirmation links. It exercises the reader
path without a large history of changing timestamps. These are synthetic
read costs from individual Actions runs. They do not measure the write triggers under
production load or establish a speedup over another revision.

## Old readers and rollback

* Old readers still see raw `posted_at`, `listed_at` and UTC search dates.
  Their filters and ordering can present edits as postings. A rollback to
  those readers is unsafe for date filtering, freshness and new-job delivery.
  Keep coordinated reader grants and rollout order. Keep ingestion and
  digests paused through cutover and any incompatible rollback. The tests
  do not establish safe mixed-version operation or actual alert delivery.
* An error inside the file rolls back its DDL. If the file committed and
  the separate marker failed, its triggers are already active. Retrying the
  same file recognizes the installed capture function and skips historical
  reclassification. A recorded earlier development 048 will be skipped by
  the migrator. This patch is only for an unreleased 048 on 047.
* Application rollback leaves database objects installed. Recovery undo is
  batch-specific and conditional on the unchanged write basis. It is neither
  a down migration nor a way to recover an overwritten raw value from a
  legacy writer. No downgrade or production repair was attempted.
* The guard assumes the repository writers' column lists, enabled triggers,
  stable board definitions and normal job-write serialization. It cannot
  identify an explicitly supplied false fact or a raw timestamp without a
  reliable source link. No live clients, credentials, external catalog,
  concurrent mixed binaries, production load or process kills were tested.

## Reproducing the evidence

The existing task workflows are path-filtered. For each code push I checked
`gh run list --branch task/posting-dates-writer-guard --commit <SHA> --json databaseId,workflowName,status,headSha`
or matched the branch result by full head SHA. I watched the new runs with
`gh run watch 52598259790 --interval 25 --exit-status`,
`gh run watch 52599900786 --interval 25 --exit-status`,
`gh run watch 52599900834 --interval 25 --exit-status`,
`gh run watch 52604635523 --interval 30 --exit-status`,
`gh run watch 52604635673 --interval 30 --exit-status` and
`gh run watch 52606511016 --interval 30 --exit-status`.
I checked conclusions with `gh run view`, filtered store failures with
`gh api repos/{owner}/{repo}/actions/jobs/<job-id>/logs` and read the
synthetic Surefire metrics from `gh api repos/{owner}/{repo}/actions/artifacts/<artifact-id>/zip`.
No reruns, workflow changes, local builds or local tests.
