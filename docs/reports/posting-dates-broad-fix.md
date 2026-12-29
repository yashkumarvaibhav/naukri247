# Ordinary matching and source confirmation

## Progress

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
