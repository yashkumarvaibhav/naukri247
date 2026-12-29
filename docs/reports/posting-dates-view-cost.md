# Publication date visibility cost

## Progress

### One scan for visibility and date evidence

**Ready passed at 1,374.5 ms. The full budget set failed.** Ordinary
measured 4,329.5 ms and combined scoring added 42 ms against 40.
Both judge timings were unreachable. Stopped after one implementation.

Started clean at `b2431fd211e7afe94a192c3428f6bc4eced2a777` on
`task/posting-dates-view-cost`. The [first supplied plan](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52476473425/artifacts/18127000033)
and [second supplied plan](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52479258086/artifacts/18127002242)
both show 048 selecting 100,000 visible IDs and separately scanning 100,003
jobs for their date basis. Both paths hash that second input in two batches
(4,156 KiB). The date companion alone took 599.576 and 587.075 ms. This
includes real source confirmation. The plans do not time individual nodes.
The same posting and discovery days also occur in the cluster join, display
value, lateness check and eligibility expressions after SQL expansion.

The separate ordinary matching view in 040 runs its own correlated source
lookup, board scan and sort with LIMIT once per job. The candidate plans
already took 3,124.465 and 3,018.717 ms on that path before accounting for
the rest of the request. That work is outside this change.

#### Regression and scope

* [Test-only API 52481120212](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52481120212)
  at `5e610308cc9c7a64a9dfd10d58046d2225bc6d44`
  ([JUnit and plans](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52481120212/artifacts/18128526717))
  passed 375 of 376 tests, with no errors or skips. Only the new
  `publicationReadsDateBasisFromTheVisibilityScan` failed. Its planning-only
  EXPLAIN of the actual ranking keys found a separate dates scan. It reported
  `[dates]` instead of `[visibility + dates]`. The initial detector looked
  for the domain predicate only in Filter. The executed ordinary plan shows
  a bitmap heap scan with domains in Recheck Cond. The implementation push
  checks Filter, Recheck Cond and Index Cond for the same predicate. It
  still requires one jobs scan supplying both visibility and discovery.
  The assertion depends on PostgreSQL's verbose JSON representation.
  The existing broad budget **already passed** on this runner. The failure
  stopped downstream login, packaging, browser and format gates. The changed
  test matched the [formatter output](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52481120212/artifacts/18127008049).
* One implementation at `ef1a7f15ddb1be336d8ae8f0dcfd7230ddc13193`.
  Only the uninstalled 048 companion changes production SQL. The API
  reads the same columns through the same security barrier. No change
  to permissions, stored state, 040, 043, clocks, transaction, watermark,
  fallback, filters, order, limit, scoring, judge, fixture, timing, resources
  or workflows.
  [API 52482338877](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52482338877)
  ([JUnit and plans](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52482338877/artifacts/18127089623))
  passed 375 of 376 tests with zero errors or skips. The new assertion and
  `broadReadyPublicationBudget` passed. Only the combined comparison in
  `meaningStaysWithinItsLimitsForTwentyThousandJobs` failed. Downstream
  API-login isolation, packaging checks, connected browsers and format
  gate were skipped again. The changed Java file matched the
  [formatter output](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52482338877/artifacts/18128276717).
* [Crawler 52482338879](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52482338879)
  passed on the same implementation SHA, including vet, staticcheck,
  gosec, govulncheck, `go test -race ./...`, the fixture checks and
  linux/amd64 and linux/arm64 builds. The suite includes
  `TestPublicationVisibility` for Browse parity and multiplicity,
  split quarantine and confirmation, missing ready views and IST
  day 7 / 14 boundaries. All three new runs were attempt 1.
  The final report and traceability commit changes documentation only.

The visible row already has the unique jobs primary key. Rejoining that ID
to the same table in the same statement cannot supply a different row.
048 now carries its timestamps and fact through visibility. As in
`job_date_basis`, a legacy fact requires the same ID, company and exact
stamp. Its job ID is unique. The left join retains missing matches and
the live fact still wins. Keep those two definitions in sync. The lateral
SELECT always returns one row, including for a null posting. OFFSET 0
keeps the two India days as columns without fencing the jobs scan.
The same days feed creation grouping, lateness and display. Literal days
still use the encoded fact and periods still have no day. Creation counts
remain global. No visibility or source predicate moved outside the barrier.

#### Measurements with the backfill marker

All times in ms. Allocations count the calling thread over four requests,
including garbage and checks. Ordinary follows ready and is diagnostic.
The median uses all four calls. The two supplied series are repeated here
for comparison with the new runs.

| API | Path | Calls in order | Median | Allocated bytes | Candidate plan |
|---|---|---|---:|---:|---:|
| 52476473425 | Ready | 2176, 1760, 1718, 1654 | 1739 | 1,363,782,616 | 1165.504 |
| 52476473425 | Ordinary | 4593, 4558, 4528, 4441 | 4543 | 1,398,508,256 | 3124.465 |
| 52479258086 | Ready | 2059, 1682, 1606, 1612 | 1647 | 1,360,041,296 | 1111.191 |
| 52479258086 | Ordinary | 4419, 4410, 4424, 4508 | 4421.5 | 1,359,899,872 | 3018.717 |
| 52481120212 | Ready | 1824, 1486, 1419, 1443 | 1464.5 | 1,398,444,440 | 942.207 |
| 52481120212 | Ordinary | 3895, 3900, 3865, 3865 | 3880 | 1,398,302,504 | 2648.643 |
| 52482338877 | Ready | 1765, 1395, 1354, 1288 | **1374.5** | 1,398,663,544 | 855.223 |
| 52482338877 | Ordinary | 4247, 4327, 4352, 4332 | **4329.5** | 1,398,521,632 | 2915.771 |

| API | Verification / statements | Listed | Keys | Companion | Ready allowing nested loops | One / twenty IDs |
|---|---|---:|---:|---:|---:|---:|
| 52481120212 | 1260 / 6 | 140.783 | 684.143 | 519.699 | 969.841 | 0.369 / 0.753 |
| 52482338877 | 1149 / 6 | 144.296 | 514.067 | 311.488 | 888.704 | 0.398 / 0.757 |

Both new API runs used PostgreSQL 18.7 x86-64, JIT off, 4 MB work memory
and a 384 MiB heap cap. Each path issued exactly one fresh candidate
statement for each timed search. The separate verification counter can
include other threads. All ready calls met three seconds, all ordinary
calls missed. Ready median fell 272.5 ms against 52479258086 and 90 ms
against the test-only run. Ordinary fell 92 ms against 52479258086 but
rose 449.5 ms against the test-only run. Listed control time also changed.
EXPLAIN ANALYZE ran separately with TIMING OFF. These numbers cannot
isolate a single cost or establish a repeatable improvement.

#### Executed work and order

* The two new runs started with the marker present and active before the
  count, 24 existing and 99,976 added, 100,000 distinct ready IDs and
  100,000 current source deadlines. The independent rolled-back test
  exercised both initial marker states and cleanup on failure. In both
  paths the 048 confirmation hash join read 100,003 sources and 17 boards
  once, with 100,002 matches and one rejected. The second quarantine scan
  never ran. The plans passed the existing one / two executed confirmation
  assertions. Ordinary still has the separate 040 check with 100,001
  source index probes, board scans and sorts with LIMIT. The one and
  twenty ID controls retained the source index and one and twenty board
  scans respectively.
* Both final plans show one 100,000-row bitmap heap scan for visibility
  and basis in 048. The extra 100,003-row scan and two-batch hash are
  gone. Creation counts and hidden picks remain independent. PostgreSQL
  chose statement-local Memoize for the two calendar conversions keyed
  by exact posting and discovery timestamps, 99,795 hits, 205 misses,
  25 KiB and no evictions. The fixture repeats timestamp pairs heavily.
  More distinct timestamps can reduce that benefit. No source decision,
  job result or cross-request data is cached by this change.
* Each final plan read checked evidence and the materialized keys once,
  hashed and sorted 100,000 joined rows by descending publication order
  and numeric ID before LIMIT 100001. Sort estimates were 9,323,014 rows
  of width 357 ready and 20,551,780 of width 399 ordinary. Both external
  merges still spilled 22,928 KiB. Ready temp blocks read/written fell
  from 3,354/3,775 to 2,866/3,287, ordinary from 12,903/13,324 to
  12,415/12,836. Final shared hits were 16,079 and 438,561.
* Both runs matched canonical membership and every position against the
  separate API projection and LJ-14 ordering, then matched ordinary to
  ready across all 100,000 IDs without narrowing. That oracle shares the
  048 view. The explicit 14-row calendar order and keyed opening checks
  also passed. The first two pages agreed and the 40 slugs matched the
  supplied runs. With 100,005 eligible jobs and five edits, 200000 led
  the narrowed 100,000. Column grants, read/write restrictions, tracker,
  missing and incomplete ready fallback, recorded searches, Browse, alerts,
  digest and judge privacy/version tests passed.

#### Other budgets

| API | 20k pages ordinary / ready | Scans off / on | Seek / Browse | 100,005 ready | Meaning | Roles | Combined | Judge page 1 | Judge page 16 |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 52481120212 | 820 / 333 | 723 / 273 | 16 / 496 | 1506 | 802 → 818 (+16) | 797 → 811 (+14) | 801 → 825 (+24) | 796 → 798 (+2) | 13 → 15 (+2) |
| 52482338877 | 887 / 325 | 750 / 218 | 13 / 537 | 1353 | 848 → 865 (+17) | 852 → 849 (−3) | 843 → 885 (**+42**) | unreached | unreached |

The 20k fixture counted 20,029 rows. The ready page met 800 ms and
ordinary missed in both runs. Meaning and roles met <100 and ≤25 ms.
Final combined off samples were 849, 874, 843, 896, 861, 875 and on
samples were 902, 886, 885, 895, 917, 913. The existing minimum
comparison missed by 2 ms. The evidence does not isolate its cause.
Neither ≤20 ms judge comparison ran on the implementation. The test-only
results cannot stand in for them.

Both runs retained 9.7 MB with the vector and profile tables and 14.07 MB
after replacements. After background steps they held 13.7 and 12.1 MB.
With a reload and 64 lists they held 33.98 / 33.93 MB and 34.04 / 34.01 MB
(regular / combined). All within the 15, 25 and 35 MB limits. These are
decimal MB. No peak 100k heap or process RSS measurement.

The ordinary candidate SQL alone used 2,915.771 ms in its separate plan.
Changing the correlated 040 check would require wider scope. No second
attempt, timing retry, release or repair. All results use synthetic data.

#### Verification commands

Used Git for branch and diff inspection, `git diff --check` and pushes.
Used `gh run list`, `gh run view` and `gh api` for run metadata and
in-memory inspection of the repository fixture artifacts. Only Actions
ran builds and tests, following the existing workflows and Maven command
under Reproduction and limits. No reruns or live checks.

```sh
git push origin HEAD:refs/heads/task/posting-dates-view-cost
gh run watch 52481120212 --interval 30 --exit-status
gh run watch 52482338877 --interval 30 --exit-status
gh run watch 52482338879 --interval 30 --exit-status
```

### Ranking date validation

**The implementation still misses the ready gate by 147 ms.** Ready
measured 1,647 ms and ordinary 4,421.5 ms. PostgreSQL planned one copy
of validation per output list on both paths, down from six. The results
do not establish a repeatable speedup. The test-only run with unchanged
reader code was faster than both the supplied run and the implementation.
Stopped after one implementation and no reruns.

Started clean on `task/posting-dates-view-cost` at
`616be0092ad9932a17d0f6b4784ffb6923451e3e`. Only documentation separates
that commit from the supplied [API run 52476473425](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52476473425).
The controlled test failed its 1,500 ms ready median at 1,739 ms. Ordinary
measured 4,543 ms. The original four samples and allocations are below.

#### What the plans suggest

The supplied [plans](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52476473425/artifacts/18127000033)
show a single materialized set of narrow keys. Materializing the result
does not prevent PostgreSQL from expanding the expressions used to build
each row. Both posting and order test `confirmed`, which checks `accepted`.
The fallback also checks `accepted` for the period and for each of the year,
month and day extractions. The evidence query took 861.357 ms against
599.576 ms for the companion alone. These separate executions cannot
isolate validation time. CASE branches can skip work.

Allowing nested loops on ready took 1,178.884 ms against 1,165.504 ms
with the two scan-local preferences. The hash join streams the wide
matching side and builds on narrow keys. A merge could introduce ID sorts
before the required evidence sort. Ordinary still executes a correlated
limit and sort inside the matching view even with nested loops discouraged.
Its source index probe and full 17-board scan ran 100,001 times. Changing
the outer join does not remove that dependency. No evidence from these
plans supports relaxing the preferences, bypassing the view or dropping
either confirmation.

#### Regression and one implementation

1. [Test-only run 52478185952](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52478185952)
   at `55eafb6293704f0698ed8a8aea0a7227e937720b`
   ([JUnit and plans](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52478185952/artifacts/18127186604))
   passed 374 of 375 tests with no errors or skips. Only the added assertion
   in `calendarEvidenceControlsBothReadersAndNotificationWindows` failed.
   Each captured query had **six** copies of the edit predicate in one
   output list, expected one. All 14 openings matched the keyed reader and
   the explicit order on both paths before that assertion. The unchanged
   ready median already passed on this runner. Both judge checks passed.
2. [Implementation run 52479258086](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52479258086)
   at `bc33437fba0505b148e7125cfa2940e569f28a53`
   ([JUnit and plans](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52479258086/artifacts/18127002242))
   passed 373 of 375 tests with no errors or skips. The new regression
   passed. The final ready median assertion and the combined scoring
   comparison failed. The latter stopped both timed judge checks.

`Publication.RANKING_KEYS` uses the same SQL template as `PROJECTION`.
Only for the existing full candidate scan it adds `OFFSET 0` inside
`checked`, after computing `accepted`. This skips zero rows. It keeps the
validation result as a column for posting and ordering instead of expanding
its expression. The materialized keys still contain only ID, posting and
order. No extra stored results or cross-request state. All other uses keep
the original SQL so that ID restrictions can still reach the barrier.

The new small test uses a planning-only verbose EXPLAIN of the captured
statement with the same cap plus one and local join preferences. It counts
the maximum occurrences of the exact edit pattern in an output list.
This depends on PostgreSQL 18's rendering and measures expression copies,
not dynamic invocations. The full benchmark retains both SQL captures,
both executed plans, the one/two confirmation assertions, and its original
unmodified projection as the independent order oracle. The standalone
evidence diagnostic uses the very same ranking keys as the candidate CTE.
The listed, keyed, companion and nested-loop controls remain in place.

#### Measurements with confirmation active

Times in ms. Bytes are cumulative calling-thread allocations across four
calls including checks and garbage. No peak heap or RSS measurement.

| Run | Path | Four calls in order | Median | Bytes | Candidate SQL |
|---|---|---|---:|---:|---:|
| 52476473425 supplied | Ready | 2176, 1760, 1718, 1654 | 1739 | 1,363,782,616 | 1165.504 |
| 52476473425 supplied | Ordinary | 4593, 4558, 4528, 4441 | 4543 | 1,398,508,256 | 3124.465 |
| 52478185952 test | Ready | 1623, 1418, 1385, 1362 | 1401.5 | 1,359,945,928 | 956.312 |
| 52478185952 test | Ordinary | 3696, 3668, 3634, 3701 | 3682 | 1,359,899,688 | 2583.688 |
| 52479258086 implementation | Ready | 2059, 1682, 1606, 1612 | **1647** | 1,360,041,296 | 1111.191 |
| 52479258086 implementation | Ordinary | 4419, 4410, 4424, 4508 | **4421.5** | 1,359,899,872 | 3018.717 |

| Run | Ready verification / statements | Listed | Evidence keys | Companion | Ready allowing nested loops | One / twenty IDs |
|---|---:|---:|---:|---:|---:|---:|
| 52476473425 | 1525 / 6 | 152.215 | 861.357 | 599.576 | 1178.884 | 0.402 / 1.023 |
| 52478185952 | 1286 / 6 | 124.132 | 695.783 | 507.310 | 942.882 | 0.306 / 0.633 |
| 52479258086 | 1480 / 9 | 144.959 | 801.411 | 587.075 | 1073.473 | 0.526 / 0.784 |

PostgreSQL 18.7 x86-64, JIT off, 4 MB work memory, 384 MiB Java heap
cap. Both new runs started with the marker present, counted 24 jobs and
filled 99,976. The separate rolled-back control passed both starting
states, including cleanup after failure. Each path issued one candidate
statement per timed call. The separate verification count includes all
wrapped connections and can include other threads.

Both new runs verified 100,000 distinct IDs and current source deadlines.
The actual ready and ordinary candidate plans each show one marker row and
a date-view hash join that scanned 100,003 sources and 17 boards once,
accepted 100,002 source rows and rejected one. The unused second quarantine
probe is separate. Ordinary also ran the 040 lateral timestamp check,
source index probe, 17-row board scan and sort/limit 100,001 times. Its
two other source reads for membership each saw 100,003 rows. The final
keyed plans used the source index and one or twenty board scans without
a sequential source scan.

Both final plans show `Subquery Scan on checked` with 100,000 rows in one
loop and one scan of the narrow materialized keys. The hash join still fed
100,000 rows to a descending evidence and numeric ID sort below LIMIT
100001. Estimated sort rows and widths were 9,324,855 / 307 and
20,559,995 / 399 in the test run, then 9,331,556 / 355 and 20,589,735 / 399.
Both runs spilled 22,928 KiB per sort with 3,354 / 3,775 temp blocks
read / written for ready and 12,903 / 13,324 for ordinary across the
whole statement. Final shared hits were 24,434 and 447,138.

Ready and ordinary medians fell 92 and 121.5 ms against the supplied run
but rose 245.5 and 739.5 ms against the test-only run. The listed control
also moved. Candidate SQL fell 54.313 and 105.748 ms against the supplied
run. The evidence minus companion difference went from 261.781 to 188.473
to 214.336 ms. These are separate EXPLAIN ANALYZE executions with node
timing off. They cannot apportion latency. The full companion, spilled
sort, transfer, conversion, scoring and ordinary correlated lookup remain.
All ready calls met MA-9's three-second target and all ordinary calls
missed it. Ordinary is diagnostic. This fixture cannot predict live costs.

#### Parity and other limits

Both new runs matched canonical membership and every ordered ID across
100,000 candidates without narrowing. The two pages matched on both
paths, with the same 40 slugs as the supplied run. In the separate 100,005
case the five edits left job 200000 first, exactly 100,000 ranked and a
narrowed result. Window, tracker, missing and incomplete ready fallback,
recorded search and Browse, digest, alert, judge privacy and version,
API read/write restriction and column-only grant tests passed.

| Run | 20k pages ordinary / ready | Scans off / on | Seek / Browse | 100,005 ready | Meaning | Roles | Combined | Judge page 1 | Judge page 16 |
|---|---:|---:|---:|---:|---|---|---|---|---|
| 52476473425 | 1012 / 408 | 846 / 292 | 15 / 569 | 1772 | 887 → 930 (+43) | 877 → 880 (+3) | 943 → 959 (+16) | 960 → 954 (−6) | 14 → 15 (+1) |
| 52478185952 | 724 / 311 | 639 / 226 | 11 / 456 | 1407 | 714 → 737 (+23) | 690 → 708 (+18) | 732 → 755 (+23) | 774 → 778 (+4) | 11 → 11 (0) |
| 52479258086 | 942 / 387 | 833 / 288 | 20 / 565 | 1687 | 916 → 947 (+31) | 859 → 859 (0) | 909 → 967 (**+58**) | unreached | unreached |

The 20k fixture counted 20,029 rows. Final ready met the 800 ms target,
ordinary missed it. Six-sample minima use the existing extra-time limits
of <100 ms for meaning, ≤25 for roles, ≤40 for combined and ≤20 for
each judge page. The judge comparison toggles only the judge with
scoring 2 active in both arms, 400 answers and 100 below threshold.
The implementation has no timed judge verdict. Both
new runs retained 9.7 MB with vectors and the profile table (limit 15).
After replacements, after background steps and with reload and 64 lists
(regular / combined), the test measured 14.07, 13.7 and 34.06 / 34.05 MB.
The implementation measured 14.06, 13.7 and 34.01 / 33.92 MB, within
the 15, 25 and 35 MB limits respectively.

#### Verification

Both new runs were attempt 1. Actions ran the existing Maven verify
command under Reproduction and limits. Both stopped before separate
API-login isolation, packaging checks, connected browser checks and the
format gate. Applied the [test formatter's](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52478185952/artifacts/18125509301)
line wrap. All three changed Java files matched the
[implementation formatter output](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52479258086/artifacts/18127221179).

Used Git for inspection, `git diff --check` and branch pushes. Identified
runs by SHA with `gh run list` and `gh api`, checked conclusions and steps
with `gh run view` and read the synthetic plans, JUnit and formatted
source artifacts in memory through `gh api`.

```sh
git push origin HEAD:refs/heads/task/posting-dates-view-cost
gh run watch 52478185952 --interval 30 --exit-status
gh run watch 52479258086 --interval 30 --exit-status
```

No changes to privileges, barrier views, transaction or watermark,
clocks, candidate columns, filters, ordering, cap, fallback, scoring,
judge, saved searches, fixture data, budgets, sampling, timing or resource
settings. Final report and traceability commit changes documentation only.

### Controlled post-backfill measurement

**Ready missed the 1,500 ms median gate by 239 ms.** The corrected run
measured 1,739 ms ready and 4,543 ms ordinary with source confirmation active.
All four ready calls met the broader MA-9 three-second target. All four
ordinary calls missed it. Ordinary remains diagnostic. Stopped after this
one corrected run without changing the budget, tuning or retrying.

Started clean at `24636ee8f9db56876dd201b7caa0b765969271f0` on
`task/posting-dates-view-cost`. Run 52465378241 measured the pre-backfill
branch. Both attempts of 52440453236 had a marker. The earlier table below
retains those results separately.

1. [Regression 52475427589](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52475427589)
   at `55b4c7930268b0dc86dea47ad3c20a7531c78fc2`
   ([JUnit and plans](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52475427589/artifacts/18124359340))
   failed as intended. Inside a rolled-back transaction the new test removed the
   singleton and installed two jobs with fresh and ten-day-old Greenhouse
   confirmations. Both were visible before backfill. The shared pre-count
   assertion required one marker and saw zero. The independent broad test
   inherited a marker in this run. Of 375 tests, 372 passed and three failed
   with no errors or skips. The other failures were the ready median and
   combined scoring overhead. The latter stopped the timed judge checks.
2. [Corrected run 52476473425](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52476473425)
   at `d98966f7326a8486e1ee894d77d9753e56608fae`
   ([JUnit and plans](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52476473425/artifacts/18127000033))
   passed 374 of 375 tests, with no errors or skips. Only the final ready
   median assertion failed. The controlled regression passed. The large
   fixture started with the singleton present, counted 24 existing jobs
   and filled 99,976. The absent starting state was exercised by the small
   control only. No cleanup failure was reported.

#### Fixture and evidence

`MatchingJobsIntegrationTest.broadReadyPublicationBudget` records the original
marker state on the fixture connection. It registers cleanup before writing,
inserts only when absent and verifies one marker and complete ready status
before counting. Even a conflicting insert could fire the statement trigger.
The ordinary and ready seed counts must agree. The original generator fills
the remaining positions, and the real source triggers populate matching facts.
The test rechecks the marker and status before timing. After the existing
fixture cleanup, resource closure removes only a test-owned marker and checks
the starting state, including on assertion failure.

`broadConfirmationExcludesStaleSourcesBeforeCounting` exercises both starting
states with a deliberate exception inside the scope. It checks the marker,
the fresh job's seven-day IST deadline and both IDs in Browse, the date
companion and both matching views before, during and after the scope. The
marker trigger must drop the stale job and set the deadline without another
source write. Rollback isolates the two-job control from the broad sample.

No new warm-up or trial searches. The original four calls per path include
the first call. Ready still precedes its diagnostics and ordinary. Each call
advances the test clock by 61 seconds, times the service with `nanoTime`
and requires one fresh candidate statement. The median averages the middle
two elapsed milliseconds. Allocations are cumulative calling-thread bytes
over four calls including garbage and checks, without a peak heap or RSS
measurement. Distributions, filters, caps, fallback cases, sample counts,
timing loops, role and judge comparisons and budgets are unchanged.

After both series, `publication-confirmation.txt` records source rows and the
number of distinct ready IDs with a current deadline matching the maximum
source day plus seven days, or fourteen for Workday. The test checks the
actual candidate EXPLAINs for at least 100,000 rows across loops at each
timestamp filter, once for ready and twice for ordinary. This uses PostgreSQL
18 text node output and depends on that format and filter placement.
EXPLAIN ANALYZE re-executes the captured statements separately. Its times
are not individual components of the timed searches.

#### Measurement results

All times in milliseconds. PostgreSQL 18.7 x86-64, JIT off, 4 MB work memory
and the existing 384 MiB Java heap cap.

| Run | Path | Calls in order | Median | Four-call bytes | Candidate SQL |
|---|---|---|---:|---:|---:|
| 52475427589 | Ready | 1965, 1667, 1632, 1592 | 1649.5 | 1,360,027,976 | 1103.520 |
| 52475427589 | Ordinary | 4421, 4428, 4423, 4440 | 4425.5 | 1,359,886,784 | 3034.984 |
| 52476473425 | Ready | 2176, 1760, 1718, 1654 | **1739** | 1,363,782,616 | 1165.504 |
| 52476473425 | Ordinary | 4593, 4558, 4528, 4441 | **4543** | 1,398,508,256 | 3124.465 |

| Run | Ready verification / statements | Listed control | Evidence keys | Companion | Nested loops allowed | One / twenty IDs |
|---|---:|---:|---:|---:|---:|---:|
| 52475427589 | 1597 / 6 | 154.079 | 817.070 | 624.341 | 1099.027 | 0.415 / 0.782 |
| 52476473425 | 1525 / 6 | 152.215 | 861.357 | 599.576 | 1178.884 | 0.402 / 1.023 |

In both runs the marker scan returned one row. Each candidate plan's 048
hash join read 100,003 source rows and 17 boards once. Its timestamp filter
accepted 100,002 source rows and rejected one. The ordinary 040 lateral
confirmation also ran 100,001 times, each probing the source index and
scanning 17 boards. The unused second quarantine probe is separate.
The corrected fixture had exactly 100,000 ready rows, 100,000 distinct
IDs and 100,000 matching current source deadlines. Keyed lookups used the
source index with one and twenty board probes and no sequential source scan.

Both runs sorted 100,000 joined rows by descending publication order then
numeric ID under LIMIT 100001. Each external merge spilled 22,928 KiB.
Ready read/wrote 3,354/3,775 temp blocks and ordinary 12,903/13,324.
Corrected sort estimates were 9,327,536 rows at width 379 and 20,572,000
at width 399 respectively. The separate ID verification statement counter
can include other threads. Both paths returned 100,000 unique candidates
without narrowing, matched canonical membership, agreed at every LJ-14
position and returned identical first and second pages. The same 40 slugs
ran from 199901 to 192881 in both runs. The separate 100,005-job case
marked the five highest IDs as edits, narrowed to 100,000 and returned
200000 first. Missing, incomplete and damaged ready projection fallback,
recorded searches, publication windows, alerts and digest checks passed.

| Run | 20k ordinary / ready | Scans off / on | Seek / Browse | 100,005 ready | Meaning | Role | Combined | Judge first / later |
|---|---:|---:|---:|---:|---|---|---|---|
| 52475427589 | 938 / 375 | 804 / 298 | 14 / 545 | 1734 | 899 → 932 (+33) | 855 → 873 (+18) | 918 → 962 (+44) | neither reached |
| 52476473425 | 1012 / 408 | 846 / 292 | 15 / 569 | 1772 | 887 → 930 (+43) | 877 → 880 (+3) | 943 → 959 (+16) | 960 → 954 (−6) / 14 → 15 (+1) |

The 20k fixture had 20,029 rows in both runs. Only ready met the 800 ms
page target in each. The last four columns use the original minima from
six samples per arm. Limits are <100 ms for meaning, ≤25 for role, ≤40
for combined and ≤20 for each judge page. The corrected judge comparison
used scoring 2 with 400 answers, 100 below the line, on pages 1 and 16.
Both assertions ran. The negative first delta is within runner variation.
Judge privacy and version tests passed in both runs. Retained vectors with
the profile table measured 9.7 MB both times. Reload with 64 lists measured
33.96 / 33.97 MB (standard / combined) then 33.94 / 33.92 MB, under 35 MB.

The JUnit API-login read/write restrictions and column-only publication
grant checks passed in both runs. Both failed Maven verification and skipped
the separate API-login isolation step, packaging checks, connected browser
checks and final format gate. The test source matched the CI-formatted
artifacts [18125800836](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52475427589/artifacts/18125800836)
and [18125272894](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52476473425/artifacts/18125272894).
Both runs were attempt 1. These synthetic timings do not establish production
latency or isolate the cost of any individual plan node.

#### Commands and scope

Only the API integration test and repository documentation changed. Actions
ran the existing Maven verify command shown under Reproduction and limits.
Used Git for source and diff inspection, `git diff --check` and the branch
push below. Identified runs by SHA with `gh run list` and `gh api`, checked
conclusions and steps with `gh run view` and read the synthetic JUnit, plans
and formatted-source ZIPs in memory via `gh api`.

```sh
git push origin HEAD:refs/heads/task/posting-dates-view-cost
gh run watch 52475427589 --interval 30 --exit-status
gh run watch 52476473425 --interval 30 --exit-status
```

### Previous API result

**[API 52465378241](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52465378241)
passed all 56 steps and 374 JUnit tests on the first attempt.** This includes
API login isolation, packaging, connected browser and outage checks. Ready median was
1,027 ms, ordinary 2,134 ms and judge overhead −6 ms / +1 ms. This run
measured before confirmation backfill. See the controlled measurement above
for the subsequent post-backfill result.

### API candidate read follow-up

Started with a clean `task/posting-dates-view-cost` at
`0f052546aaf8a84792de30bc6a17455ffd07a3c9`. Only documentation differed from
the code in both attempts of API 52440453236 at `b837b7d58b53b0bb90d0501793ebe2c2c5db05d9`.
Each had one failure in 373 tests, with zero errors or skips.
[Attempt 1](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52440453236/attempts/1)
missed the first judge check.
[Attempt 2](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52440453236/attempts/2)
([artifact 18112077641](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52440453236/artifacts/18112077641))
passed both judge checks but missed the ready median. Neither run established
consistent compliance. All times below are milliseconds.

| Run | Ready in call order | Median | ID scan / statements | Four calls allocated bytes |
|---|---|---:|---:|---:|
| 52440453236 / 1 | 1486, 1394, 1269, 1131 | 1331.5 | 1132 / 6 | 2,347,003,704 |
| 52440453236 / 2 | 2292, 1912, 1856, 1859 | 1885.5 | 1752 / 9 | 2,308,602,360 |
| 52463368067 | 1366, 1114, 1065, 1055 | 1089.5 | 964 / 6 | 2,341,046,696 |
| 52464420173 | 2445, 1839, 1875, 1798 | 1857 | 1680 / 9 | 2,346,976,352 |
| 52465378241 | 1242, 1033, 1021, 991 | **1027** | 872 / 6 | 1,353,417,424 |

| Run | Ordinary in call order | Median | Four calls allocated bytes | SQL | One / twenty IDs |
|---|---|---:|---:|---:|---:|
| 52440453236 / 1 | 2933, 2894, 2823, 2829 | 2861.5 | 2,346,861,744 | 1988.435 | 0.332 / 0.557 |
| 52440453236 / 2 | 4674, 4621, 4600, 4620 | 4620.5 | 2,308,459,816 | 3161.416 | 0.388 / 0.811 |
| 52463368067 | 2250, 2259, 2256, 2271 | 2257.5 | 2,346,401,768 | 1583.532 | 0.326 / 0.469 |
| 52464420173 | 4714, 4678, 4670, 4616 | 4674 | 2,346,834,088 | 3172.768 | 0.373 / 0.782 |
| 52465378241 | 2125, 2142, 2137, 2131 | **2134** | 1,387,876,168 | 1566.504 | 0.297 / 0.431 |

| Run | Listed control | Ready SQL | Evidence keys | Companion | Nested loops allowed | Sort estimate / width |
|---|---:|---:|---:|---:|---:|---:|
| 52440453236 / 1 | 89.241 | 735.920 | 516.791 | 374.703 | 746.579 | 9,322,343 / 331 |
| 52440453236 / 2 | 158.207 | 1147.768 | 844.091 | 610.607 | 1175.252 | 9,335,576 / 358 |
| 52463368067 | 86.249 | 699.499 | 510.003 | 350.183 | 769.997 | 9,325,358 / 383 |
| 52464420173 | 130.587 | 1161.016 | 845.945 | 603.371 | 1143.340 | 9,331,891 / 331 |
| 52465378241 | 87.084 | 683.614 | 500.747 | 343.818 | 771.668 | 9,326,363 / 383 |

Both prior ready plans hashed the narrow keys and sorted 100,000 joined rows
by publication key and ID descending before LIMIT. Each external merge used
22,928 KiB. Ready temp blocks read/written were 3,354/3,775, including
488/902 below the sort. Ordinary had the same final spill, width 399 and
12,903/13,324 temp blocks. Its separate matching view still scanned 17 boards
100,001 times. Attempt 2 ordinary SQL alone exceeded the 3 s service target.
A narrow sort followed by fetching facts would need another join and an order
guarantee. Limiting the dates before matching would drop eligible replacements.

The keys plans exceeded their companion controls by 142.088 and 233.484 ms.
Ready SQL exceeded the keys plans by 219.129 and 303.677 ms including the
matching scan, join and wide sort. The separate unscored ID scans took 396
and 604 ms longer than ready SQL, including transaction setup, watermark,
transfer, row conversion and collection. These differences are indications
of scale only. The plans are separate executions with node timing disabled.
Even listed control varied by 77%. No isolated sort, key or JDBC latency
can be inferred. The verification statement counter spans threads.

| Run | 20k ordinary / ready pages | Candidate scans off / on | Seek / Browse | 100,005 ready | Meaning / role / combined extra | Judge page 1 off / on (extra) | Page 16 off / on (extra) |
|---|---:|---:|---:|---:|---:|---:|---:|
| 52440453236 / 1 | 529 / 208 | 476 / 186 | 10 / 325 | 1104 | 16 / 18 / 36 | 508 / 535 (+27) | 8 / 9 (+1 measured only) |
| 52440453236 / 2 | 887 / 360 | 818 / 312 | 19 / 557 | 1823 | 46 / 7 / 38 | 923 / 917 (−6) | 14 / 16 (+2) |
| 52463368067 | 473 / 239 | 403 / 177 | 10 / 237 | 1233 | 13 / 19 / 21 | 440 / 442 (+2) | 9 / 10 (+1) |
| 52464420173 | 967 / 369 | 829 / 298 | 14 / 579 | 1837 | 23 / 48 / — | — | — |
| 52465378241 | 492 / 230 | 377 / 174 | 11 / 238 | 1123 | 12 / 11 / 21 | 454 / 448 (−6) | 9 / 10 (+1) |

Judge uses the minima of six alternating samples per arm with combined scoring.
Both pages have a 20 ms limit. Attempt 1 failed before asserting page 16.
The 20k ordinary page missed 800 ms on attempt 2.

#### Regression and one implementation

- [API 52463368067](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52463368067)
  at `366d4c7e4b1f6c0fb741f9e1aff92680b30a7099`
  ([artifact 18120169107](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52463368067/artifacts/18120169107))
  had 373 passes and one setup failure in my new test. I assumed the matching
  suite could see the eleven seed jobs. It saw zero. The smaller benchmark had
  20,005 rows instead of 20,029 and the ordinary plan never ran its board scan.
  Its lower times cannot be used as evidence of a speedup.
- Moved the regression to `JobsIntegrationTest`, which already installs those
  rows in `@BeforeAll`, and applied the formatter wrap. No seed changes.
  [API 52464420173](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52464420173)
  at `61fd9ae6e9ab46bb58fa9cefeed70c0ce43eb7f7`
  ([artifact 18122100444](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52464420173/artifacts/18122100444))
  passed 371 of 374 tests. Point reads matched, then the new regression found
  two distinct decoded Gurugram strings for jobs 9018 and 9019. The other
  failures were the 1,857 ms ready median and +48 ms role overhead against
  25 ms. The latter stopped combined and both judge checks. This run again had
  20,029 rows and 100,001 ordinary board scans.
- [API 52465378241](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52465378241)
  at `df6e82c8f582ddebb26e7b6e70548e115f9e9bc2` is the only implementation run.

`MatchingJobsRead.candidates` keeps at most four previous array values, one
each for subdomains, locations, required skills and preferred skills. For
each column it compares the complete PostgreSQL text representation, including
element order and escaping. A change goes through the existing typed JDBC
array reader and frees the SQL array. SQL null clears that column. The opening
constructor still cleans and copies the lists. A scan owns the map and discards
it on return. A different result set, page, alert or point read cannot reuse it.
Changing arrays incur an extra string read. Benefit depends on adjacent
repetition and the driver's text conversion cost.

No SQL changed. The same repeatable-read choice and watermark, visibility and
tracker gates, posting and discovery boundaries, eligibility, hard filters,
evidence order, numeric tiebreak and cap plus one still run. Only row conversion
after the limit changed. All scalar values including posting, level, experience
and text version are still read per job. No changes to grants, settings,
fixtures, benchmarks, scoring, judge or snapshot handling.

#### What the green JUnit result proves

[Artifact 18121351874](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52465378241/artifacts/18121351874)
has 374 passes, no errors, failures or skips. The new regression compared all
eleven openings and text versions against the independent point reader in
both configured modes with combined off and on. The two pages matched across
paths and all 40 slugs matched both original attempts. Each timed search still
issued one candidate statement. Both paths returned all 100,000 distinct jobs
in canonical membership and LJ-14 order. Five edits in 100,005 jobs still
left 100,000 ranked with 200000 first. Date windows, fallback, permissions,
alerts, digest and recorded searches passed. Neither keyed plan scanned the
full source table. Both judge assertions ran. The negative difference on
page 1 is within run variation. The 20k retained vector and table delta was
9.7 MB, with reload and 64 lists at 34.10 MB or 34.00 MB combined.

**The benchmark database state varied across runs.** In 52465378241 and
52463368067, the plans show zero rows in `last_checked_backfill`. The ready
confirmation scan and ordinary lateral board scan both say `never executed`.
Both smaller cases had 20,005 rows. In both supplied attempts and 52464420173,
the ready confirmation scan saw 100,003 sources and ordinary executed 100,001
board scans. This is consistent with suite ordering. `JobsIntegrationTest`
installs the seed and inserts the backfill marker. The matching benchmark
fills around existing rows. No fixture, ordering or timing changes were made
to control this variation.

The closest comparison is 52463368067 to 52465378241. Both used the same
pre-backfill branch and nearly equal controls. Ready and ordinary allocated
42.2% and 40.9% fewer bytes over four calls. These are cumulative allocations,
including garbage, not retained heap. Ready median fell 62.5 ms, ordinary
123.5 ms and verification 92 ms across different runners. The final ready
and ordinary hash joins still sorted wide rows, spilled 22,928 KiB each and
used 3,354/3,775 and 12,903/13,324 temp blocks respectively. No evidence of a
cheaper sort or publication expression. The post-backfill budgets remain
unproven on this implementation, especially ordinary SQL and judge variance.
No further implementation or rerun.

#### Follow-up verification

Pushed each revision with `git push origin HEAD:refs/heads/task/posting-dates-view-cost`.
Used `gh api` for attempt metadata, run IDs by SHA and artifact ZIPs in memory,
and `gh run view` to verify heads and conclusions. Watched with numeric IDs only.

```sh
gh run watch 52463368067 --interval 30 --exit-status
gh run watch 52464420173 --interval 30 --exit-status
gh run watch 52465378241 --interval 30 --exit-status
```

Local watchers lagged after Actions reported completion. Used the completed
run metadata and JUnit artifacts to verify outcomes. Both changed Java
files match the [CI formatter output](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52465378241/artifacts/18120998282).
Same Actions verification command and diagnostic files as below. Local checks
were limited to source, Git and reading the synthetic Actions evidence.
Final report and traceability changes are documentation only.

### Earlier visibility work

At `b837b7d58b53b0bb90d0501793ebe2c2c5db05d9`, the first attempt of
[API 52440453236](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52440453236)
had 372 passes, one failure, no errors and no skips in 373 JUnit tests.
The first-page judge comparison cost 27 ms against 20 ms.
[API artifact 18110527614](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52440453236/artifacts/18110527614)
contains both ranking paths, the keyed plans and all measured comparisons.
[Crawler 52440453281](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52440453281)
passed on the same SHA, including the store tests and linux/amd64 and linux/arm64
builds. The subsequent report commit changes documentation only.

- Started from `b07923ef481cfdff8c72e792e8d6ae5b2c306265` on `task/posting-dates-view-cost`.
  [API 52431574484](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52431574484)
  and [artifact 18107082686](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52431574484/artifacts/18107082686)
  show the broad ready failure at 2,248 ms and 100,001 lateral source lookups.
- Tests first. Compare sorted ID lists against Browse, simulate an IST rollover without
  writing data between reads and probe missing and incomplete ready views. After
  the unchanged ready measurements, compare ordinary rankings, every candidate
  and keyed plans on the same data.
- Tests `923a60660bbe8042050fb682ca772ed0c579b753`. [API 52437594321](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52437594321)
  failed only the 1,500 ms assertion. [Artifact 18109617679](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52437594321/artifacts/18109617679)
  shows 1,718.5 ms. The 20-ID range repeated all 100,001 board probes.
  Round one extends the single-ID plan guard to that range and takes the ID
  from the facts side of the equality so both filters can reach the barrier.
  Applied the Java line wrap shown by the CI formatter.
  [Crawler 52437594194](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52437594194) passed.
- Round one `100cfee30177d1c99ab963a6c049831a4e7441a7`.
  [API 52439035430](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52439035430)
  [artifact 18109224000](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52439035430/artifacts/18109224000)
  shows one board scan, but three source scans, three full job scans for
  visibility and evidence and a 2,173.5 ms median. Ready order passed.
  The ordinary statement was canceled before the final ready assertion.
  The role comparison missed by 8 ms. Combined and judge comparisons were
  not reached.
  [Crawler 52439035415](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52439035415) passed.
- Round two folds 032 and 040 membership into one job scan inside the
  companion. It precomputes the two cutoffs per statement. Keyed plans
  are saved separately even if ordinary measurement fails.

## Why this preserves visibility

Only the companion's ID input changes. Its security barrier encloses the
company join and the same domain, location and moderation predicates as
032. Write Q for the existence of an actively quarantined source, U for
an unquarantined source. The 032 condition is no sources or U, equivalent
to (not Q) or U. With no sources both accept. With just quarantined
sources both reject. With any unquarantined source both accept.
Testing Q first avoids building two full sets when quarantine is empty.
The same job supplies the `tech_unsure` tested by 040.
An active hold excludes the ID, and an unsure job still needs both the switch
and 040's hidden-tech pick, including its apply-by check. Matching projections
exclude ordinary jobs past apply-by too, so even a complete matching projection
alone cannot represent Browse. No branch depends on 043, its health flag or a
new grant. The ordinary reader remains usable when ready reads are unavailable.

Before backfill, no confirmation is required. After backfill the old lateral
query picks the latest timestamp passing the per-board cutoff and tests that
it is non-null. A null timestamp cannot satisfy that comparison. Therefore
the test succeeds exactly when at least one joined source and board passes
the same comparison. EXISTS can hash the IDs or probe by job ID. It cannot
multiply rows. Quarantine remains independent of which source confirms.
Both gates read the same statement snapshot and IST day. There is no timestamp
cache. The companion still joins the same date basis and creation groups and
retains all date expressions, column permissions and the outer barrier.
Future changes to 032 or 040 publication gates must keep 048 in sync.

## Synthetic checks

`TestPublicationVisibility` compares each sorted ID list, including duplicates,
to Browse and explicit expectations. It covers pre-backfill missing and null
sources, late postings, ordinary apply-by, two confirmations, split quarantine
and confirmation, all quarantined, moderation, holds, hidden tech, invalidation,
absent ready views, domain and location changes, expired resolved jobs,
vector invalidation and rollback. In a disposable transaction it substitutes a
session clock for statement time in the installed definitions. Only that clock
moves between three reads spanning IST day seven for an ordinary source and
day fourteen for an older Workday source. The test rolls back all DDL.
The clock simulated midnight without an overnight wait.

The API checks a fresh candidate statement per call and compares the first
two pages and every ordinary candidate to the ready sequence checked against
canonical membership and LJ-14 order. The extra ordinary calls follow the
existing ready verification and use a warmed fixture. They are diagnostic.
The one-ID and 20-ID plans use the API projection with default join settings.
The plan guard rejects a sequential source scan on this analyzed fixture.

## Actions measurements

Milliseconds throughout. PostgreSQL 18.7 x86-64, JIT off, 4 MB work memory,
384 MiB Java heap cap. All four samples count, including the first for this
fixture. The median averages the two middle samples. Runner speed varied.
In particular, the unchanged listed control ranged from 89 to 149 ms.
The measured change cannot all be attributed to SQL.

| API run | Ready samples in order | Median | Verification scan / statements | Four-call thread allocations, bytes |
|---|---|---:|---:|---:|
| 52431574484 supplied | 2612, 2243, 2197, 2253 | 2248 | 2050 / 9 | 2,347,006,200 |
| 52437594321 tests | 2015, 1738, 1699, 1621 | 1718.5 | 1607 / 6 | 2,347,013,080 |
| 52439035430 round 1 | 2563, 2206, 2141, 2077 | 2173.5 | 2037 / 6 | 2,385,415,856 |
| 52440453236 round 2 | 1486, 1394, 1269, 1131 | **1331.5** | 1132 / 6 | 2,347,003,704 |

The ready candidate statement ran exactly once per timed search. The separate
verification counter watches all wrapped data sources, so its total can include
other threads. It does not measure the entire search request. The final ordinary
calls likewise issued four candidate statements. Allocations include garbage
and checks. Neither peak heap at 100k nor process RSS was measured.

| Run | Ordinary samples | Median | Four-call bytes | Ordinary SQL | One ID / 20 IDs |
|---|---|---:|---:|---:|---:|
| Tests | 3526, 3547, 3571, 3514 | 3536.5 | 2,346,870,344 | 2592.097 | 0.340 / 664.767 |
| Round 1 | PostgreSQL reported cancellation during ordinary search | — | — | — | not captured |
| Round 2 | 2933, 2894, 2823, 2829 | **2861.5** | 2,346,861,744 | 1988.435 | 0.332 / 0.557 |

The final ordinary samples all met the 3-second MA-9 target. Ready met the
stricter 1,500 ms median gate by 168.5 ms. The two pages (40 slugs) matched
the supplied result. Both paths produced the same 100,000 distinct IDs at every
position, with no narrowing. The separate five-edit case narrowed 100,005 to
100,000 with 200000 first. The date, grant, alert, recorded search and digest,
and missing or incomplete projection tests passed. A pass on this synthetic
fixture cannot establish deployment latency.

### Plans

| Run | Listed control | Ready SQL | Publication keys | Companion | Ready allowing nested loops |
|---|---:|---:|---:|---:|---:|
| Supplied | 149.132 | 1712.645 | 1436.739 | 1263.732 | 1775.110 |
| Tests | 90.940 | 1297.863 | 1082.745 | 926.764 | 1357.849 |
| Round 1 | 139.711 | 1439.529 | 1089.039 | 874.258 | 1503.673 |
| Round 2 | 89.241 | 735.920 | 516.791 | 374.703 | 746.579 |

These are separate overlapping executions. In round two the ready query
hashed confirmed IDs from a single scan of 100,003 sources and one scan of
17 boards. The two cutoffs became InitPlans 11 and 12. With no active quarantine,
the quarantine probe stopped after one source and the second probe never ran.
The original companion read all 17 boards 100,001 times. Shared hits on the
whole ready plan fell from 432,947 to 24,517. The remaining jobs scan for
date basis and cluster aggregation are separate from visible ID selection.

The sort still estimated 9,322,343 rows for 100,000 actual, spilled 22,928 KiB
and retained the same evidence and ID order. The ready plan used 3,354 temp
blocks read and 3,775 written. The keyed plans used job and source indexes
with one and twenty board probes respectively. The ordinary **matching**
view still has its own 100,001 board probes. That view is outside 048.
The fixture has only 17 boards and does not benchmark heavy quarantine.

### Other budgets and retained heap

| Run | 20k ordinary / ready pages | Candidates ordinary / ready | Seek / Browse | 100,005 ready | Meaning / role / combined / judge first / judge later extra |
|---|---:|---:|---:|---:|---|
| Supplied | 914 / 450 | 850 / 395 | 17 / 635 | 2214 | 19 / 13 / 33 / 6 / 1 |
| Tests | 694 / 346 | 648 / 309 | 17 / 480 | 1725 | 33 / 5 / 21 / 13 / 2 |
| Round 1 | 1117 / 505 | 857 / 373 | 16 / 641 | 2128 | 64 / **33** / — / — / — |
| Round 2 | 529 / 208 | 476 / 186 | 10 / 325 | 1104 | 16 / 18 / 36 / **27** / 1 |

Both final 20k pages met the 800 ms target. Final minima were 492 / 508
for meaning (extra <100), 492 / 510 for roles (≤25), 513 / 549 for combined
(≤40), 508 / 535 for judge page 1 (≤20) and 8 / 9 for judge page 16 (≤20).
The page 1 failure stopped the method before its page 16 assertion, so the
last comparison is measured only. The evidence does not isolate a cause for
the 7 ms miss. No scoring, thresholds, sample selection or resources changed.

| Run | 20k vector table and vectors, MB | Reload with 64 lists / combined, MB |
|---|---:|---:|
| Supplied | 9.7 | 33.97 / 33.99 |
| Tests | 9.7 | 34.01 / 34.01 |
| Round 1 | 9.7 | 34.04 / 33.96 |
| Round 2 | 9.7 | 34.06 / 33.92 |

Final retained deltas also included 14.01 MB after replacements and 12.8 MB
after background steps, within the 15 and 25 MB limits. Both reload variants
remained below 35 MB. Units are decimal MB.

## Reproduction and limits

Only branch-push Actions ran builds and tests. Used
`git push origin HEAD:refs/heads/task/posting-dates-view-cost` and
`gh run list -b task/posting-dates-view-cost`. The API task uses
`mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify`.
Watched each numeric run once.

```sh
gh run watch 52437594321 --interval 30 --exit-status
gh run watch 52437594194 --interval 30 --exit-status
gh run watch 52439035430 --interval 30 --exit-status
gh run watch 52439035415 --interval 30 --exit-status
gh run watch 52440453236 --interval 30 --exit-status
gh run watch 52440453281 --interval 30 --exit-status
```

Verified run heads with `gh run view` and read artifact ZIPs in memory with
`gh api`. Compare `publication-room.txt`, `publication-room-plans.txt`,
`publication-ordinary.txt`, `publication-keyed.txt`, `publication-cost.txt`,
`publication-limit.txt` and the matching JUnit XML. Earlier runs have only
the probes available at their revision. Used `git diff --check` locally.

The API failure skipped downstream role isolation, packaging and connected
browser steps. The changed Java test matched the [CI-formatted file](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52440453236/artifacts/18109544544)
by direct comparison. The final format step itself was skipped. No runs were
restarted. No prior migration, grants, scoring, reader or writer code changed.
No installation, live traffic, release or deployment occurred.
