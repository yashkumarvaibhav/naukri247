# Ordinary ranking watermark

## Progress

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
Every returned row carries the maximum. The reader ignores an ineligible row
before counting or decoding it. Zero rows means the visible catalogue itself
was empty. The statement still limits the result to cap plus one, fetches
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
