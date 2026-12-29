# Ordinary ranking watermark

## Progress

2026-12-30 · **Complete.** [52606587585](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52606587585)
passed all 56 steps on attempt 1 at `c3637867f46dc10876355173df3f97b7fe8dfa3d`.
All 382 JUnit tests passed. API-login isolation, JAR checks, connected
Worker flows, admin checks, catalogue refresh, outage tests and committed
formatting passed. Actions reported deprecation warnings for the existing
Node 20 actions and setup-java v4. No gate failed on this revision.
The final commit updates only this report and TRACEABILITY.

Both 100k fixtures showed one ordinary matching scan. First-page medians
were 2795.5 ms on 17 boards and 2963.5 ms on 2065 boards. The 20k
first page took 576 ms. The mixed median and combined scoring delta
passed with little margin. Both plans spilled the window to disk.
See [measurements and limits](#final-measurements).

2026-12-30 · [52604564266](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52604564266)
at `7418efdbc99f72672ee33901c329bc1edbcd9a49`, artifact 18180473605.
Both plans and parity passed. The mixed median missed MA-9. The 20k
combined check failed. The next change folds eligibility into the left
join and removes a projection and a result column. Gates are unchanged.

2026-12-30 · [52602840336](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52602840336)
at `132e9544e9cc2c75441e36510b3d364e73273f53`, artifact 18180481622.
Only the new scan-count assertion failed (2 instead of 1, 381 tests).
Ordinary medians 3105.5 and 3313.5 ms. Added the full-input window,
a clock-only snapshot query and checks for missing publication keys,
executed plans and mixed allocation. Reused the formatter wrap from
18178532832. See measurements below.

2026-12-30 · Started at `9e4387e2134385fb1e128a92e908cf069ca9bb05`
on `task/posting-dates-watermark`. Tests first for the duplicate matching read,
the full visible high ID, tracker exclusions, cap and lookahead, empty catalogue,
empty selection and a committed arrival after the database snapshot.
Keep the original clocks and limits from the [transfer report](posting-dates-transfer.md).

## What changed

Only `MatchingJobsRead.candidates` and its private SQL construction changed in
the API. Ordinary ranking now takes its original PostgreSQL statement time
without reading jobs. This still establishes the repeatable-read snapshot
before the local planner settings. The ready path retains its existing time
and high-ID lookup, view selection and inner join.

For ordinary reads, `max(id) OVER ()` sees the full security-barrier matching
view before the date join. A left join preserves jobs with missing publication
keys. Eligibility requires a key and a true result from all the original SQL
predicates, including tracker visibility. The SQL retains eligible rows and
the highest visible row. Eligible rows sort first in LJ-14 order. An excluded
maximum sorts last and can never displace a candidate or the lookahead.
Each eligible row carries the maximum in `highest_id`. For the excluded
maximum only, that column is null and `id` itself is the watermark. The
reader skips this row before counting or decoding it. Zero rows means the
visible catalogue itself was empty. The statement still limits the result
to cap plus one, fetches
1,024 rows per block and uses the original three-second JDBC timeout.
The Java reader retains just scalar state and the existing per-scan array cache.

The small regression cases compare the maximum with a known visible job
below an expired higher ID. They cover a maximum beyond lookahead, hidden
by the tracker, outside a filter or absent from a replay of the publication
keys. The replay changes only the captured SQL under the API role. Another
test holds all visible fixture jobs and restores them in a finally block.
The arrival test pauses before scan setup, commits a new job through the
fixture connection and bounds the recorded timestamp by database clocks.
It checks the old empty result, positive notification, ID fence and rejection
of an old posting.

## Measurement method

The first push used the baseline reader. The API workflow ran the repository
PostgreSQL 18 fixture, crawler migrations and
`mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify`.
The original four first pages, service and JDBC phase boundaries, independent
EXPLAINs, ID callback, replays, keyed samples, cursor checks and budget
assertions remain in place. The transfer probe now identifies the clock-only
statement and window query. The installed plan checks require a single
100,000-row window executed once, two active source checks (matching and
independent date evidence) and one dormant keyed alternative. The mixed
series also records calling-thread allocation around the four requests.

All times below are milliseconds in run order. Allocation is cumulative,
not peak live heap. PostgreSQL buffer counts include child nodes. The
diagnostic replays follow the original workloads and use warm synthetic
data. Different Actions runners and caches limit comparisons across pushes.

## Baseline

| Workload | Samples | Median or single time |
|---|---|---:|
| 20k ordinary | 658 | 658 |
| 100k ready | 1442, 1286, 1180, 1131 | 1233 |
| 100k ordinary, 17 boards | 3148, 3111, 3087, 3100 | 3105.5 |
| 100k ordinary, 2065 boards | 3328, 3299, 3419, 3253 | 3313.5 |
| 100005 eligible, ready cap | 1176 | 1176 |

The original ID callbacks took 3221 and 3206. The two extra first pages
spent 802.308 and 798.920 executing the separate high-ID query at 17
boards and 852.474 and 851.875 at 2065. The 17-board ordinary series
allocated 1,359,889,768 bytes on the calling thread. No equivalent mixed
allocation counter existed. Both candidate plans sorted 22,928 kB on disk.
The separate watermark plan did additional work. The candidate stream
had 21 columns and an estimated 27,491,551 DataRow bytes.

The 20k combined delta was +32 and the judge deltas were +3 and +1.
The failure of the duplicate-read assertion stopped the later API isolation,
JAR and connected checks on this push.

## First implementation

381 of 382 JUnit tests passed. The combined 20k comparison failed at +56
against ≤40. Off [560,549,577,583,564,563], on [611,616,605,613,606,612].
The two judge timings and subsequent isolation, JAR and connected steps
were unreached. Reload and 64 lists measured 34.01 and 34.03 MB. All three
Java files matched formatter artifact 18179966883.

| Workload | Samples | Median or single time |
|---|---|---:|
| 20k ordinary | 561 | 561 |
| 100k ready | 1844, 1456, 1350, 1331 | 1403 |
| 100k ordinary, 17 boards | 2917, 2863, 2835, 2868 | 2865.5 |
| 100k ordinary, 2065 boards | 3099, 3041, 3052, 3022 | 3046.5 |
| 100005 eligible, ready cap | 1387 | 1387 |

Both plans had one 100,000-row matching window, 20,990 kB of window
storage on disk, a 24,488 kB external sort and 17,401/15,656 temporary
blocks read/written. The stream carried 23 columns and an estimated
29,191,551 DataRow bytes. The two four-request series allocated
1,382,295,464 and 3,420,336,224 bytes on the calling thread. ID callbacks
took 2971 and 2922. Extra service clocks took 0.374, 0.449 and 0.287,
0.311 for the snapshot statement alone. All positions, stamps, both
pages, four mixed chains and same-session reuse checks passed.

## Final measurements

[52606587585](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52606587585)
at `c3637867f46dc10876355173df3f97b7fe8dfa3d`,
[API artifact 18182121005](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52606587585/artifacts/18182121005).
382 JUnit tests passed, including 63 in MatchingJobsIntegrationTest,
zero errors or skips. All three files matched formatter artifact 18181696062.
PostgreSQL 18.7, JIT off, work_mem 4 MB. The 17-board fixture had
100,003 sources. The 2065-board fixture had 198,307.

| Original workload | Samples | Median or single time | Limit or target |
|---|---|---:|---|
| 20k ordinary | 576 | 576 | <800 |
| 100k ready | 1809, 1361, 1282, 1328 | 1344.5 | median ≤1500 |
| 100k ordinary, 17 boards | 2800, 2791, 2820, 2788 | 2795.5 | <3000 |
| 100k ordinary, 2065 boards | 2991, 2946, 2981, 2945 | 2963.5 | <3000 |
| 100005 eligible, ready cap | 1393 | 1393 | 100000 ranked |

MA-9 is a target for ordinary requests. The original ordinary clocks
record the times without asserting that target. Compared with the
tests-first run the medians fell by 310 and 350 ms. The mixed median
cleared the target by only 36.5 ms. The slowest timed mixed request
cleared it by 9 ms. No guarantee follows for other runners or loads.

### Scan and parity evidence

- The new counter saw one matching-view statement and one reference in
  its SQL. All six clock plans were single-row Result nodes. The installed
  plans in `publication-comparison.txt` had exactly one
  `Subquery Scan on published_matching_jobs` feeding one `WindowAgg`,
  each with `actual rows=100000.00 loops=1`. Each had a separate
  `published_job_dates` pass with the same count. The grouped confirmation
  Unique ran once and the keyed confirmation sort never executed. Neither
  plan executed board scans or sorts thousands of times.
- At both sizes 100,000 ID and exact last-checked pairs matched 040.
  The ordered positions matched ready and the independent LJ-14 projection.
  The three extra candidate calls per fixture checked the actual high ID
  against the maximum of the full ID set. Those callbacks and the mapped
  replays checked order and nullable posting timestamps. The minimal drain compares
  IDs only. The 17-board test compared the first two pages. All four mixed
  rankings matched 040 public cards with ready ranking through both cursors,
  including narrowing, Show more, new-job flags and cursor offsets 20,
  40 and 60. Each chain retained the same snapshot key and time and
  returned 60 distinct slugs. There is no end-to-end
  ordinary 040 comparison on the mixed fixture.
- Both modes kept 100004 as the high ID when 100005 was expired and
  100004 fell outside the lookahead, was hidden by a tracker action, or
  failed a filter that left zero candidates. Ordinary-only checks covered
  a truly empty catalogue (zero, no callbacks), missing publication key
  (SQL replay) and a concurrent arrival after the snapshot. Existing ready
  fallback, publication grants, keyed access after
  commit and rollback on the same backend, date, score and notification
  tests passed. The ordinary cap tests cover a small cap and the original
  20k case. The separate 100005-row cap fixture uses ready ranking.

### Memory and temporary storage

| Four original first pages | Calling-thread allocation, bytes |
|---|---:|
| Ready | 1,398,427,360 |
| Ordinary, 17 boards | 1,407,897,112 |
| Ordinary, 2065 boards | 3,423,648,680 |

The mixed counter spans the four requests and their checks in the existing
comparison harness. Its higher allocation is observed in both changed runs.
The baseline lacks this counter. These measurements cannot establish the
source of the difference or peak resident memory per request. All runs used
the original 384 MiB Java heap limit. The original vector test measured
14.07 MB before compaction (≤15), 33.90 and 33.92 MB over plain lists
during reload with 64 full lists (≤35), and 12.1 MB afterward (<25).

Both installed plans used 20,990 kB of disk for the window and 24,488 kB
for the external sort. Top-level temporary blocks read/written were
17,401/15,656 on both sizes, compared with 12,415/12,836 and
12,655/13,076 for the baseline candidate plans alone. The old watermark
had its own plan. Removing the extra flag saved 500,000 estimated DataRow
bytes per scan compared with the first implementation. It did not eliminate
the spill. Both final streams had 22 columns, mean composite size 247.934
bytes, 19,191,551 bytes of field payload including 800,000 for the high ID,
and an estimated 28,691,551 bytes with DataRow framing. This is 1,200,000
bytes more than the baseline candidate stream. No network measurement.

### Additional clocks

| Measurement | 17 boards | 2065 boards |
|---|---|---|
| Original ID callback | 2847 | 2834 |
| Actual candidate call | 2730.773, 2817.264, 2807.633 | 2814.898, 2884.589, 2850.163 |
| Clock statement within those calls | 0.394, 0.357, 0.293 | 0.293, 0.380, 0.301 |
| Candidate EXPLAIN execution | 2338.566, 2359.548, 2375.678 | 2484.213, 2470.412, 2468.790 |
| Drain replay | 2571.046, 2504.692, 2525.499 | 2588.770, 2629.989, 2618.808 |
| Mapped replay | 2776.120, 2741.035, 2766.099 | 2881.367, 2847.549, 2898.094 |
| Extra service calls | 2917.092, 2926.899 | 2950.644, 2949.602 |
| Clock statement in extra service calls | 0.296, 0.334 | 0.310, 0.289 |

Independent diagnostic executions cannot be summed. The original paired
plans use the final candidate SQL against the two confirmation definitions.
The first three short-read columns are five-sample medians. The joined
range includes the independent date projection and is a separate shape
from the real page seek. Its multi-second cost remains.

| Boards | Definition | Candidate | Point | Range | Changing keys | Joined range |
|---:|---|---:|---:|---:|---:|---:|
| 17 | 040 | 2989.613 | 0.116 | 0.448 | 0.521 | 4297.258 |
| 17 | Installed | 2351.948 | 0.138 | 0.478 | 0.569 | 4409.658 |
| 2065 | 040 | 23386.433 | 0.157 | 0.649 | 0.753 | 4534.493 |
| 2065 | Installed | 2475.676 | 0.142 | 0.482 | 0.533 | 4429.828 |

### Existing 20k gates

| Check | Off | On | Minimum delta | Limit |
|---|---|---|---:|---:|
| Meaning, sorted | 509,513,515,520,521,546 | 526,538,539,540,542,573 | +17 | <100 |
| Role labels | 508,535,491,503,492,501 | 510,527,521,529,504,513 | +13 | ≤25 |
| Combined | 557,546,566,555,541,585 | 580,588,585,616,614,592 | +39 | ≤40 |
| Judge page 1 | 594,601,639,598,608,611 | 631,613,581,590,595,678 | −13 | ≤20 |
| Judge page 16 | 21,16,18,17,16,22 | 22,16,17,17,16,19 | 0 | ≤20 |

The concurrent vector replacement workload recorded 651, 646, 612,
836, 633 and 733. One sample exceeded 800. Its existing assertions check
scores and the separate memory and timing deltas. No limits were changed.

## Reproduction

Local work was confined to repository reads, edits, git checks and pushes,
Actions status and in-memory inspection of the relevant test and formatter
artifacts. No local build or test. Each run was an automatic task workflow
on a distinct API change. The final documentation push is outside its
path filter. No workflow, schema, grants, deployment or scoring changes.

```sh
git push origin HEAD:refs/heads/task/posting-dates-watermark
gh run watch 52602840336 --interval 30 --exit-status
gh run watch 52604564266 --interval 30 --exit-status
gh run watch 52606587585 --interval 30 --exit-status
```
