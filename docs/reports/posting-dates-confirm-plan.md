# Ordinary date search and source confirmation

## Progress

**Repeated work in 040 accounts for part of the slowdown.** Grouping qualifying
sources by job reduced the median ordinary first page by **846.5 ms (24.4%)**
on the same fixture. The experiment cannot attribute that whole saving to the board scan.
The change also removes repeated source index probes, hash builds, sorts and
limits. The grouped plan did worse for a joined twenty-ID range.

[API 52570323087](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52570323087)
on `7520e1c02aa97def74e9a29e70a91d7f5d071a27` produced the
[paired plans and JUnit reports](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52570323087/artifacts/18166246684).
The workflow passed, including role isolation, connected checks and
formatting. All 377 Java tests passed with no skips. The 20k combined comparison
measured +38 ms against the unchanged 40 ms gate. Both changed Java
files matched the formatted artifact 18166436172.

Started on `task/posting-dates-confirm-plan` from `d9387efb4d6285f01716f9c38035ca650cadc770`.
First change pins the existing 040 semantics in `ordinaryConfirmationParity`.
The fixture rolls back. It tests both sides of backfill, both IST midnights
and one microsecond earlier, null and missing sources, two qualifying sources,
a newer stale source, mixed and fully quarantined boards, moderation, unsure
tech, a hold and the matching-only application deadline.

API 52565033735 passed the Java, role and connected checks. Step 50
failed on the line wrap in the moderation fixture. Applied the line wrap
from formatted artifact 18162033338 with the paired comparison. No rerun.
The final report and traceability update change only documentation.

## Regression

[API 52561422785](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52561422785)
had one failure in 376 tests. `meaningStaysWithinItsLimitsForTwentyThousandJobs`
failed in `measureCombinedPages` (+41 ms against 40). The broad test passed.
Artifact 18162112813 recorded ordinary [4171, 4205, 4231, 4201] ms,
median 4203 (SD 24.58), and ready [1782, 1387, 1307, 1381] ms, median 1384
(SD 214.93).
Ordinary candidate execution took 2803.681 ms. The 040 lateral lookup scanned
17 boards 100001 times. The independent 048 confirmation scanned them once.

## Comparison design

The parity commit `cd0d8f7fd060c698ed185820f339474e6efaf8b2` ran
[API 52565033735](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52565033735).
[All 377 Java tests](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52565033735/artifacts/18164485711)
passed, including the new expectation test. The ordinary median was 2906 ms
([3039, 3043, 2772, 2773], sample SD 155.03), ready 900.5 ms
([1238, 930, 871, 837], SD 183.40). Ordinary SQL took 1861.617 ms
with the same 100001 board scans. The service median moved by 1297 ms
before the experiment. The regression is a reference point only.

`ConfirmationProbe` extracts the private candidates view from the repository's
040 SQL and substitutes a left join to a grouped maximum of qualifying stamps.
The original cutoff expression runs before the maximum. The marker gates
the join, so absent backfill gives null even when sources exist. Quarantine
is still a separate visibility decision. No changes to the 048 check, security
barriers, grants, ready projection, scoring or application SQL.

The small transaction checks the expected results against each lookup and
rolls back. The broad test runs the original measurements first. In the
disposable Actions database the fixture owner switches only the private view
body so ordinary requests still use the API login and real action filter.
These switches must be visible across connections. The fixture checks the
view identity, grants and denied API access, restores in close and compares
the installed definition. The ready median assertion and probe both run
under JUnit assertAll, so either failure still fails the test.

Read `publication-room.txt`, `publication-room-plans.txt`,
`publication-ordinary.txt`, `publication-confirmation.txt` and
`publication-keyed.txt` for the original series. The original one and twenty
ID plans read only 048. In `publication-probe.txt`, the candidate query uses
the captured ordinary SQL with the same user, cap plus one and transaction-local
join settings. The one-ID and twenty-ID range reads include both 040 and 048
with default planner settings. A separate twenty-ID lateral probe exercises
changing card keys in 040 alone. The extra public-view plan enables node
timers separately from the repeated samples. EXPLAIN times exclude Java
and must not be added to service times.

Both series alternate current/grouped, grouped/current, current/grouped,
grouped/current. Four first-page samples per lookup include fetching,
scoring and assembling cards in the service. The second page is checked
outside the timer. View changes and plan collection are outside the service
timer. The ordered comparison covers every candidate before scoring.

## What matched

The synthetic cases use IDs 100001 through 100015. Below each number
is the ID minus 100000. All stamps are relative to midnight in Asia/Kolkata.
Both versions produced exactly these public rows in LJ-14 order. Matching
removed only 12 (expired apply-by) from each list.

| Backfill | Ordered public IDs | Latest qualifying stamps in order |
|---|---|---|
| Absent | 14, 13, 12, 7, 6, 5, 4, 3, 2, 1, 15 | All null |
| Complete | 12, 7, 6, 5, 3, 1, 15 | −1 day, −3 hours, −2 hours, −12 days, −14 days, −7 days, −1 day |

1 and 3 qualify at midnight exactly. 2 and 4 miss by one microsecond.
5 keeps Workday at 12 days even though the ordinary source at 8 days
is newer. 6 keeps the latest of two qualifying times. 7 has a stale clean
source and can use a current quarantined source. 8 has only quarantined
sources. 9 is held, 10 moderated, 11 unresolved tech. 13 has no source
and 14 has a null stamp. The tied postings sort by descending ID before
the discovery-only 15. Independent 040 checks prevent the join to 048
from masking a visibility error.

With the marker active, the broad fixture had 24 existing and 99,976
added jobs, 100,003 sources and 100,000 distinct ready IDs with current
deadlines. All 100,000 public ID/timestamp pairs matched exactly. Both
ordinary paths matched all 100,000 ready candidate positions and both
pages of cards. The original verification checked unique membership and
LJ-14 ordering against the canonical and date views. The independent cap
case still ranked 100,000 out of 100,005.

## Original measurements on the comparison run

PostgreSQL 18.7 on x86-64, JIT off, work_mem 4 MB. Before any broad
substitution, ready first pages were [1419, 1123, 1035, 1117] ms,
median 1120 (sample SD 168.52). Ordinary pages were [3408, 3399, 3398,
3413] ms, median 3403.5 (SD 7.23). Ready passed the unchanged 1500 ms
gate. Original candidate execution was 666.671 ms ready and 2280.475 ms
ordinary. The separate 20,029-row fixture recorded 672 ms ordinary and
247 ms ready. No grouped 20k claim follows.

## Paired timings and variance

All times are ms. Samples are in pair order. SD and variance use the
sample denominator of three. The SQL samples are PostgreSQL EXPLAIN
ANALYZE execution times with buffers and node timing off.

| Measurement | Lookup | Samples | Median | SD | Variance (ms²) |
|---|---|---|---:|---:|---:|
| Ordinary service | Current | 3467, 3475, 3465, 3411 | 3466 | 29.32 | 859.67 |
| Ordinary service | Grouped | 2604, 2635, 2648, 2544 | 2619.5 | 46.33 | 2146.92 |
| Candidate SQL | Current | 2282.948, 2235.410, 2252.019, 2260.613 | 2256.316 | 19.79 | 391.69 |
| Candidate SQL | Grouped | 1826.134, 1790.069, 1784.494, 1829.973 | 1808.1015 | 23.70 | 561.76 |
| One ID | Current | 0.330, 0.315, 0.314, 0.334 | 0.3225 | 0.0102 | 0.000105 |
| One ID | Grouped | 0.326, 0.351, 0.325, 0.341 | 0.3335 | 0.0125 | 0.000157 |
| Joined range of 20 | Current | 4042.680, 4013.972, 3937.491, 3908.657 | 3975.7315 | 63.00 | 3968.59 |
| Joined range of 20 | Grouped | 4197.760, 4130.254, 4224.681, 4167.845 | 4182.8025 | 40.56 | 1644.72 |

The four service savings were 863, 840, 817 and 867 ms (median paired
saving 851.5). The difference of the two medians was 846.5 ms.
Candidate execution fell by 448.2145 ms (19.9%) comparing medians.
The service also reads a watermark, streams results, scores and seeks
cards. These separate executions cannot assign the remaining difference
to a particular step.

## Where the plans differ

* **Broad.** Ready had one confirmation filter in 048. Ordinary kept two
  executed filters in every sample. The 048 hash join scanned 100,003
  sources and 17 boards once, with 100,002 qualifying source rows. The
  separate quarantine probes do not count as confirmations.
* **Current 040.** A lateral limit over a sort ran 100,001 times, with a
  source index scan and a scan of all 17 boards each time. This means
  1,700,017 board row visits. Pair zero had 100,001 board buffer hits
  and 300,003 source index/heap hits. These are shared-buffer accesses
  inside one statement. They do not imply disk reads or network calls.
* **Grouped 040.** A hash join scanned 100,003 sources and 17 boards
  once. The hash aggregate emitted 100,002 groups before the outer
  visibility checks. The subtree used 2,225 shared hits. The complete
  candidate plans used 438,513–440,625 hits current and 40,734–42,846
  grouped. Both still sorted 100,000 rows with a 22,928 KiB external
  merge and reported 12,415 temporary blocks read and 12,836 written.
* **Separate timed public view.** Reading ID and last check took
  954.309 ms current and 417.715 ms grouped, one observation each.
  Current reported 0.001 ms per board scan and 0.006 ms per enclosing
  limit across 100,001 loops. Rounding and instrumentation make these
  coarse estimates. The grouped board scan took 0.007 ms once. The
  parent timings include child work.
* **Keyed.** Both one-ID plans used source indexes in 040 and 048.
  Twenty changing lateral 040 keys used 20 source index probes and
  20 board scans on both paths (0.492 vs 0.475 ms once, 403 hits each).
  The original 048-only point and range were 0.301 and 0.604 ms with
  one and twenty board scans respectively. Neither scanned all sources.
* **Joined range risk.** The extra diagnostic joins public jobs to dates
  with a single ID range. Both nested loops processed 100,000 inner
  date rows 20 times and rejected 1,999,980 combinations. The 048
  confirmation hash itself built once. Current 040 probed 20 source
  keys. Grouped 040 also scanned all 100,003 sources and built all
  100,002 groups for those 20 IDs. Grouping lost all four comparisons
  (median 207.071 ms slower, 5.2%). This SQL shape differs from the
  bounded lateral card seek. Its execution times exceed three seconds
  in both versions. No request timeout or existing keyed gate changed.

## Limits and reproduction

The grouped median cleared MA-9's three-second target in this run. It
remained about 1.5 seconds above the original ready median. Four warm
pairs, one runner and a small reused board set give no production latency
guarantee. Different source multiplicity, board counts, planner estimates,
memory and concurrent traffic could change the result. Replacing the
whole lookup cannot isolate the board scan's causal share. A blanket
replacement also risks the range regression above. No change ships here.

Only branch pushes started Actions. The existing API job ran
`mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify`
in CI. The comparison lives in `broadReadyPublicationBudget` after the
original samples. `ordinaryConfirmationParity` uses the same helper.
For evidence I used `gh run view 52561422785`,
`gh run watch 52565033735 --exit-status --interval 30`,
`gh run watch 52570323087 --exit-status --interval 30` and
`gh api repos/yashkumarvaibhav/naukri247/actions/artifacts/<id>/zip`
with in-memory extraction of the named plans, test results and Java
formatting. Git checks used `git diff --check d9387efb` and pushes used
`git push origin HEAD:task/posting-dates-confirm-plan`. No local builds,
tests, external inputs, live calls or reruns.
