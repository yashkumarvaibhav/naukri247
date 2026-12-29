# Ordinary matching and source confirmation

## Progress

2026-12-30 · **Partial. MA-9 missed at 100k.** Code at
`ef9c2a07422dbd99d8272d615b9d82aa10f1af04`. [Crawler 52585752974](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52585752974)
passed. [API 52585753033](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52585753033)
failed the 20k combined scoring delta. The source loop is gone, but service
time still exceeds the target and short reads show small increases.
No retries. See [final measurements](#final-measurements).

2026-12-29 · Started clean on `task/posting-dates-broad-fix` at
`d9387efb4d6285f01716f9c38035ca650cadc770`. Regression checks first.
The original ready and ordinary measurements and gates precede the new plan pairs.

## Evidence at the start

API 52561422785 (artifact 18162112813) failed the separate 20k combined
scoring delta at +41 ms against +40. Ordinary 100k took 4171, 4205, 4231,
4201 ms (median 4203). Ready median was 1384 ms. The ordinary plan ran
in 2803.681 ms and scanned 17 boards 100001 times.

Comparison 52570323087 (artifact 18166246684) passed. The paired service
series for 040 and grouped were [3467,3475,3465,3411] and
[2604,2635,2648,2544] ms. Grouping globally reads all sources even for
a 20-ID range. The joined 040/048 range also had an independent repeated
048 scan in both versions. Keep that measurement separate from 040 alone.

## Regression design

Adapted the comparison fixture for pre/post-backfill IDs and exact stamps,
including IST boundaries, stale, missing and null sources, mixed quarantine,
holds, hidden and expired jobs. The disposable Actions fixture compares
040 with the installed private definition and restores it in close. Compare
broad, point, range and changing IDs on the same 100k jobs and again with
2048 additional boards and 98304 additional source rows. Check all positions
and public stamps. Plans go to `publication-comparison.txt` in the API artifact.

### Regression result

`012ba9355c5a230b9af9d8b9a409d1dfe697c7ad` · API 52577633142,
artifact 18168753939. 377 tests, 0 failures, 1 error, 0 skipped.
Original ready median 1124 ms, ordinary 3457.5 ms, 20k broad page 732 ms,
combined scoring +23 ms. Visibility and exact stamps passed. Both controls
were still 040. With 2065 boards, both scanned all boards 100001 times
(17489.345 / 17563.593 ms). The subsequent mixed candidate read timed out
in `compareOrdinaryPlans`. Later connected steps skipped. No rerun.

### Implementation

049 replaces only the private 040 candidates view in place, preserving
its columns, ownership and grants. The existing API login cannot access
its inputs directly. The original lateral seek and a grouped maximum
are mutually exclusive. Both need the marker and the same qualifying
source cutoffs. The marker's absence leaves the stamp null. Quarantine
and 048 visibility remain separate. No indexes, stored data or grants change.

Only the ordinary candidate transaction sets `naukri247.broad_candidates`
locally after the watermark. No application parameter enters this setting.
It selects equivalent source checks and confers no access. Unset, reset
and other values choose keyed. Keep the same two executed full checks
for ordinary and one for ready. The plan check also requires the unused
ordinary alternative to be reported as never executed. The version
inventory test expects 049. No budgets, sample counts or timeouts change.

### First implementation and small-read correction

`4913198971f0e4465164d8750f8274d3e910f799` passed API 52579111440
(all 56 steps) and crawler 52579111552 (all six jobs). Artifact 18169541942
records 447 ms for 20k, ordinary 2271.5 ms and ready 925 ms medians
at 100k and mixed 2369 ms median. Mixed broad SQL fell from 12025.023 to
1460.779 ms. All 100000 ordered IDs and checked times matched in each case.

That first 049 draft still allocated 1057 / 2081 kB of empty hash aggregate
state on the 20-ID ranges. Mixed point, range and changing-key execution
went from 0.146 / 0.333 / 0.326 ms to 0.185 / 0.518 / 0.486 ms.
The revised, uninstalled 049 selects the same maximum via DISTINCT ON
ordered by qualifying time. A zero limit for default reads stops the
broad branch above Unique. The enabled branch has no source cap.
Check for dormant grouping and collect five samples on each small query.

### Remaining broad work

`681e62edf121a983425600e9fd6ebcc6361b2c0d` passed crawler 52584096134.
API 52584096340 (artifact 18170509192) ran 377 tests with a single
failure in `meaningStaysWithinItsLimitsForTwentyThousandJobs` (+47 ms
against +40). Connected checks skipped. 20k took 615 ms. Ordinary median
2995 ms, ready 1135.5 ms, mixed 3173 ms. Both fixtures matched 100000
stamps and positions. The disabled aggregate allocation disappeared.
Mixed point / range / changing key medians were 0.151 / 0.395 / 0.440 ms
for 040 and 0.148 / 0.399 / 0.453 ms for this candidate.

The mixed broad plan still started an empty lateral sort 100001 times.
Stop the disabled keyed path at its limit too. Reject per-job sorts as
well as repeated board scans in the broad comparisons.

## Final measurements

[API artifact 18172583418](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52585753033/artifacts/18172583418)
contains `publication-{room,ordinary,cost,limit,confirmation,keyed,comparison}.txt`.
These runs use PostgreSQL 18.7, JIT off, work_mem 4 MB. Times are ms.
The original measurements precede fixture changes. Each service series
includes the first page. The comparison plans use EXPLAIN ANALYZE with
buffers and node timing off. Execution times exclude planning and Java.
Do not add these values to service times or compare different runners as a pair.

| Service | Samples | Result |
|---|---|---|
| Original 20k cap, 20005 eligible synthetic rows | 741 | <800 met. Ordinary candidate read 594, ready 218, seek 14, ready page 330 |
| Ready 100k | 1801, 1439, 1418, 1381 | 1428.5 median, existing ≤1500 gate passed |
| Ordinary 100k | 3769, 3763, 3757, 3780 | 3766 median, ≥3000 |
| Ordinary 100k with mixed sources | 3897, 3904, 3896, 3900 | 3898.5 median, ≥3000 |

| SQL execution | 17 boards 040 | 17 boards 049 | 2065 boards 040 | 2065 boards 049 |
|---|---:|---:|---:|---:|
| Candidate query | 2887.008 | 2251.224 | 22771.383 | 2356.259 |
| Point, median of 5 | 0.122 | 0.152 | 0.134 | 0.145 |
| Range of 20, median of 5 | 0.492 | 0.527 | 0.471 | 0.506 |
| 20 changing keys, median of 5 | 0.567 | 0.609 | 0.539 | 0.579 |
| Joined range including 048, single sample | 5139.839 | 5138.666 | 5369.463 | 5307.529 |

040 scanned boards 100001 times. 049 used 2 and 3 parallel scan loops
respectively for grouped confirmation plus one independent 048 scan.
The keyed sort never executed in the broad plans. The broad Unique node
never executed in the short plans. The small medians rose 0.011–0.042 ms,
so zero slowdown is unproven. The joined range still has the independent
048 cost. Standalone candidate reads including client transfer and
decoding took 3896 and 3793 ms even with only ID collection in the callback.
The paired SQL improvement alone does not establish end-to-end MA-9.
Further changes to data projections, client decoding or scoring would need
a wider scope. No production latency or deployment conclusion follows.

Both pairs matched all 100000 public ID/timestamp tuples and 100000
ordered positions. The original series verified membership, unique IDs,
LJ-14 order and two pages against ready. 100000 distinct ready rows had
current source deadlines. The 100005 ready cap check took 1433 ms.

## Checks and reproduction

Used only this branch and Actions. Local inspection used git status,
rev-parse, diff --check, show, ls-remote, repository text reads, gh run
list/view, gh api for job logs and artifacts, unzip and diff. Each push
used `git push origin HEAD:refs/heads/task/posting-dates-broad-fix`.
To reproduce use the existing task workflows on an authorized code push.
Observed each listed new numeric ID with
`gh run watch <numeric-id> --interval 30 --exit-status`.

- Crawler 52585752974 passed build (linux/amd64 and linux/arm64), lint
  (go vet, staticcheck, gosec, govulncheck), store, crawl, other race tests
  and samples. This covers the migration inventory and PostgreSQL fixtures.
- API 52585753033 ran `go run ./cmd/naukri247 migrate` and
  `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify`.
  377 tests, 1 failure, 0 errors, 0 skipped. Matching ran 58 with 1 failure.
  `ordinaryConfirmationParity`, `broadReadyPublicationBudget`,
  `broadConfirmationExcludesStaleSourcesBeforeCounting`,
  `publicationBeforeCapsWindowsAndAlertsOnBothProjections`,
  `ordersWithinBandsAndBindsEachCursorToItsSort`,
  `narrowsTheFullTwentyThousandCandidatePathAfterSqlFilters` and
  `readyRankingAppliesPublicationOrderBeforeTheFullCap` passed.
- `meaningStaysWithinItsLimitsForTwentyThousandJobs` failed at
  `measureCombinedPages`. Off [720,727,736,739,726,747], on
  [764,762,763,788,780,772], minimum delta 42 against 40 ms.
  The subsequent judge measurements were not reached. API login isolation,
  release JAR checks, connected browser steps and final formatting comparison
  skipped. All three changed Java files matched formatter artifact 18171158558
  by direct diff. The earlier successful run does not verify this revision.

## Rollback limits

No schema was installed outside disposable CI. With 048 alone the local
setting is inert. Reverting the candidate SQL stops opting into 049 after
old transactions drain. The extra planned branch remains until a separately
reviewed forward migration restores the original private 040 definition.
Do not edit applied migration history. Any already installed intermediate
049 would also require a forward migration. No stored facts, indexes, grants,
ready projection or saved lists are repaired or reversed here. The separate
048 rollout and data constraints in [the combined report](posting-dates-combined.md)
still apply. No release, live write or workflow change.
