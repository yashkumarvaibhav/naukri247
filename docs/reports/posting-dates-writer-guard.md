# Posting date guard for 047 writes after 048

## Progress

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

### Original writer guard

**Passed on the final 048 SQL.** [API 52604635673](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52604635673)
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

The [API run 52604635673 reports](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52604635673/artifacts/18180850896)
on the final SQL at `4c948cc3` show 376 tests with zero errors, failures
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
