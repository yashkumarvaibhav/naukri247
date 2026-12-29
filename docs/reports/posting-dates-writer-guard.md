# Posting date guard for 047 writes after 048

## Progress

### Board insert investigation · 2026-12-30

Started at `dbb9af34fe88d2b51d1f9f72a1a9c90d96bac7b5`.
[52625273213](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52625273213/job/162849823470)
at `af76a90e1d71988c649709cf8725fe6dc1035b7e` and
[52623428326](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52623428326/job/162843463598)
at `7bebd23146cdea31c09d6e29e77d5caacb43a487` both timed out in
crawler / store after 24m56s in ReextractWithVectors at apply.go:653.
The stacks identify the source upsert but do not identify its slow work.

Test-first probe `TestBoardWritePlans` uses disposable Actions databases.
It records individual job and source insert times and sampled auto_explain
nested statements on the vector board, and replays the paired writes without
the new column on 047. The original ladder test is unchanged. [Probe 52633074212, store 162876036741](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52633074212/job/162876036741)
at `a3e47d2d587c8fd8a35e027f0680b23cadd99eab` passed all 24 cases.
The maximum of 19,200 insert calls was 19.476 ms. ANALYZE before any
inserts gave 0 rows and 0 pages. At insert 400 the 048 source matching
refresh scanned 400 sources twice, each once, and took 0.786 ms.
With 30,000 visible rows, analyzed or loaded without statistics, the
same refresh used job and source keys and took 0.156 or 0.142 ms.
Next probe checks concurrent statistics collection during the uncommitted
board transaction and one-row estimates. No production change yet.

[Concurrent probe 52635366631](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52635366631/job/162883682443)
at `4a40814a7680147d666d7776bd2ea871136536eb` passed the time bounds but
exposed repeated scans on **both** versions. After 100 uncommitted
pairs, another session recorded zero visible jobs on seven pages. On
048 the 400th source refresh in 043 took 65.094 ms and hit 22,918
buffers. The planner estimated one row for j_2 and got 400. It scanned
400 rows of j_3 400 times. Testing other page counts and asserting
against that repeated work before deciding on a fix.

**Confirmed failure.** [52637288385, crawler / store 162890089701](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52637288385/job/162890089701)
at `232f7509e2a9afbebffae0f7eb78cdd58d642538` failed
`TestBoardWritePlans` with SQLSTATE 57014 in `jobs.refresh_matching()`
line 110, the 043 `WITH wanted` query. Both versions stopped on job 129
after collecting zero rows on eight pages at 128. The page sweep
stopped at job 122 with or without the 048 index. Source statistics
alone passed. No change to 043. Testing a singleton equality branch
in a disposable schema and capturing the eight-page plan at lower density.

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
