# Ordinary search and publication dates

## Progress

**MA-9 remains open.** In the original paired run, asking for publication
values and order added a median 213.901 ms to broad ordinary SQL relative
to retaining only companion membership. Removing the whole companion
increased that gap to 389.346 ms. The historical miss has no paired controls.
The formatting push also missed 3 s, with its own paired evidence.

Finished on `task/posting-dates-isolate-finish` from
`ec44cdd5885e74c59b22266df02bfbe4a1f93cb2`.
The original API job **failed** at “Committed Java source matches CI formatting”
after JUnit and the connected checks passed. The earlier format step had
produced [formatted source 18152484771](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52544728175/artifacts/18152484771).
`5d2fd2b4d4912b212222b94127c7e96ca665e11f` wraps only the six parameters
of the `comparePlans` declaration. The whole file matched that artifact
byte for byte before the single fix push.
`gh run watch 52556699982 --interval 30 --exit-status` exited 0.
Every step passed, including the final committed-source formatting check.
Actions warned about Node 20 actions running under Node 24 and deprecated
setup-java v4. No workflow changes were made.

Started on `task/posting-dates-isolate` at `0f95ee9411ef3552dcf406137654e1deaf4edc2d`.
The [previous measurement](posting-dates-view-cost.md#one-scan-for-visibility-and-date-evidence)
in API 52482338877 missed MA-9. The four ordinary requests at 100,000 jobs
took 4,247, 4,327, 4,352 and 4,332 ms. The median of 4,329.5 ms needed to fall
by **more than 1,329.5 ms** to meet the strict 3 s target. The ordinary
20,000 page took 887 ms against a target below 800 ms. These are historical
observations. Use only within-job comparisons for attribution.

Reviewed the interrupted draft against `20165cf52b091785cb65d8ef29a0f73ee1629ad0`.
Only `MatchingJobsIntegrationTest` differed. It captured ordinary SQL,
constructed a listed-time comparison and retained the earlier assertions.
It assumed the two capped sets matched, only read the listed lookahead directly,
and had a single fixed-order pair. Removing the companion also removes its own
visibility and confirmation work, so that gap alone cannot isolate date evaluation.

- `e00a00cd` adds checks of the actual wide result sets, lookahead, uncapped
  ID sequences and fixture boundaries. The small fixture can start with no
  backfill marker depending on suite order. After its original measurements the
  existing scoped helper enables confirmation if absent and restores that state.
- `ec44cdd5885e74c59b22266df02bfbe4a1f93cb2` adds the intermediate control
  and rotates all three plans. Both commits went in one branch push.
  [API 52544728175](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52544728175)
  is the first measurement.

## What the comparison measures

All original measurements and assertions precede the extra work on each fixture.
Ready still runs before ordinary. The ready median gate remains ≤1,500 ms.
The ordinary 3 s target remains a reported requirement. The diagnostics run
on scope exit even when that ready gate or the combined or judge budget fails.
A failure before entry into that scope can still prevent a comparison.

| Arm | Ordinary candidate SQL | Executed source checks required |
|---|---|---|
| Full | Captured reader query with materialized LJ-14 keys, posting, descending evidence then numeric ID | 040 and 048 |
| Membership | Same materialized join with only IDs from the 048 barrier, no projected posting, descending listed time then ID | 040 and 048 |
| Listed | Same ordinary matching view and listed order, no companion or projected posting | 040 |

All arms retain tracker visibility, matching and scorer columns, filter arguments,
cap plus one and the reader's local join settings. Date windows cannot use these
controls. Each group shares one read-only repeatable-read transaction. Statement
time still advances. The diagnostic reader captures one fresh candidate query
before the plans. Three rounds run full / membership / listed, membership /
listed / full, then listed / full / membership. Each plan is a separate
`EXPLAIN (ANALYZE, BUFFERS, TIMING OFF)`. The tests also read IDs from
the wide statements and compare them to unbounded ID queries outside timing.
Neither control supplies a ranking, card or user response.

Full minus membership estimates the contribution of asking for the LJ-14
values, validation, wider keys and changed order. The ID-only barrier can
retain work inside the view. Full minus listed includes the extra visibility,
confirmation and join and any resulting changes in plans. Neither difference
is an isolated function time. Plan executions exclude JDBC result transfer,
Java scoring, snapshot construction and the rest of the page. Subtracting a
plan difference from a page time gives a scenario, not a timed request.

## Original comparison, 52544728175

[JUnit and plans](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52544728175/artifacts/18154949335)
for job `162571343857` show 376 passes, no failures, errors or skips.
PostgreSQL 18.7 x86-64, JIT off, 4 MB work memory, 384 MiB JVM heap cap.
Times below are ms. Original four-call medians include every call.

| 100k path | Requests in order | Median | Original SQL plan | Calling thread allocated bytes across four |
|---|---|---:|---:|---:|
| Ready | 1088, 880, 804, 812 | 846 | 530.837 | 1,377,430,456 |
| Ordinary | 2380, 2389, 2351, 2391 | 2384.5 | 1568.850 | 1,397,520,552 |

All calls had one fresh candidate statement. Ready verification took 714 ms
with six observed statements. The original ready listed control, keys, companion
and ready allowing nested loops took 101.112, 315.386, 192.792 and 664.364.
One and twenty IDs took 0.266 and 0.387 without a full source scan. The
100,005-job five-edit ready fixture narrowed to 100,000 in 886 ms.

The original small projection read 20,005 rows in 51 ms. Ordinary and ready ID
range scans took 319 and 124, seek 10, ordinary and ready pages 412 and 192,
Browse 197. The marker was absent immediately after the small page and scoring measurements.
All three subsequent small SQL groups recorded the marker initially absent,
then required it active throughout their comparisons. Do not divide those
post-backfill SQL gaps by 412 to claim a share of a confirmed page.

### SQL and variance

Each cell shows the three executions in round order. Differences use the median
of within-round differences. The ranges show noise across three observations,
without a confidence interval. No call is discarded.

| Fixture | Full | Membership | Listed | Full − membership, median [range] | Full − listed, median [range] |
|---|---|---|---|---|---|
| Ordinary 20k | 307.947, 302.585, 308.025 | 263.143, 261.339, 259.599 | 236.494, 230.803, 239.810 | 44.804 [41.246–48.426] | 71.453 [68.215–71.782] |
| Ordinary 100k | 1573.116, 1560.358, 1550.796 | 1366.687, 1346.457, 1325.836 | 1180.670, 1171.012, 1168.937 | 213.901 [206.429–224.960] | 389.346 [381.859–392.446] |
| Hardware on 100k | 1426.721, 1409.311, 1417.993 | 1207.062, 1230.282, 1199.884 | 1085.207, 1073.623, 1080.160 | 218.109 [179.029–219.659] | 337.833 [335.688–341.514] |
| Combined off 20k | 302.092, 292.140, 295.250 | 260.825, 254.457, 249.370 | 222.400, 220.480, 218.742 | 41.267 [37.683–45.880] | 76.508 [71.660–79.692] |
| Combined on 20k | 313.408, 296.371, 298.653 | 267.594, 260.260, 263.973 | 231.369, 223.263, 223.380 | 36.111 [34.680–45.814] | 75.273 [73.108–82.039] |

Using the median full plan as denominator, these ordinary gaps are 14.5% and
23.2% at 20k, 13.7% and 25.0% at 100k. The 100k gaps correspond to about
9.0% and 16.3% of the median ordinary request for scale. At 20k the difference
of separate medians is 46.608 ms for full minus membership, versus 44.804
when paired by round. The combined diagnostics use the fixture remaining after
the judge checks, with experience 0–1 and the combined-on text and level fields.
They measure SQL, separate from the scoring comparisons.

### Rows and executed work

- No existing matching jobs. The broad test activated confirmation before
  counting, filled IDs 100001–200000 and verified 100,000 distinct ready IDs
  with 100,000 current source deadlines from 100,000 sources. Every arm
  returned exactly those IDs without narrowing or lookahead. Both production
  paths agreed on all positions and two pages. Listed changed all 100,000
  positions. It put 199900 first, whose stamp was 15.330 ms later than discovery.
  LJ-14 correctly withheld that posting and put 199901 first. The two controls
  agreed at every position. The hardware case selected the 990 generated
  multiples of 101 relative to 100000. All 990 positions changed, first 195041
  versus 190900. The full plan still scanned 100,000 keys.
- Ordinary and both combined 20k comparisons used the request's synthetic
  company and effective filters. Each had exactly 20,005 unique eligible IDs
  from 100001 through 120005. All three SQL arms returned 20,001 rows with
  120005 down to 100006 ranked and 100005 as lookahead. The remaining four
  were 100004, 100002, 100001 and 100003. No ranked position changed. The
  original posted-within and Pune search still returned only 100001 and 100002.
- In round one the broad full and membership plans materialized 100,000 keys
  of estimated width 24 and 8. The 048 hash checked 100,000 sources against
  three boards once. Even listed retained the 040 source work. The full plan
  had 100,000 source index probes and correlated sorts with LIMIT, with a
  single three-row board scan. The earlier miss had 24 existing jobs, 100,003
  sources and 100,001 scans of 17 boards. The difference limits comparisons
  across runners. This run did not reproduce the historical miss.
- Broad full / membership / listed shared hits were 340770 / 340731 / 329725,
  temp blocks read/written 12415/12836, 12596/12603 and 12596/12603.
  External sort spills were 22928 / 22136 / 22136 KiB. At 20k they were
  3176 / 2872 / 2872 KiB with 20,005 keys in both companion plans. The
  controls keep the wide sort. The selective full sort used 280 KiB in memory.

### Scoring and judge

The original tests compare minima by design. These are the complete reported
series, with meaning already sorted by the test. Negative deltas are within
observed variability. All five assertions ran and passed.

| Check | Off | On | Minimum delta / limit |
|---|---|---|---|
| Meaning | 389,389,389,412,469,666 | 388,399,404,411,454,614 | −1 / <100 |
| Roles | 367,370,359,363,390,374 | 400,372,357,366,374,388 | −2 / ≤25 |
| Combined | 379,367,388,367,399,386 | 400,384,388,391,398,404 | +17 / ≤40 |
| Judge first | 408,387,389,392,412,393 | 400,409,418,386,400,392 | −1 / ≤20 |
| Judge page 16 | 18,15,9,12,15,9 | 10,10,11,10,13,9 | 0 / ≤20 |

The 20k vector and table delta was 9.7 MB, 14.11 after replacements, 11.5
after background work and 34.03 / 33.99 with reload and 64 lists. These are
retained deltas in decimal MB. The whole scoring test took 1,404.746 seconds.
There was a long interval before the combined samples, before any added
diagnostic on that fixture. The logs cannot identify the individual operation.


Judge kept combined scoring enabled for 20,000 candidates, aligned 400
and moved 100. After one warm-up per setting, the first ID on page 1
changed from 120005 to 119905 and page 16 from 119705 to 120005.
The page 16 band changed from Strong match to Good match with
`judgeMoved` set, while the score lists matched page 1 in each setting.

## Historical miss in 52482338877

[API 52482338877](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52482338877)
at `ef1a7f15`, [job 162359765812 evidence](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52482338877/artifacts/18127089623),
**failed** in API suites and fresh schema migrations. Of 376 tests, 375 passed
and one failed, with no errors or skips. The separate API-login proof was
skipped. Ready took 1765, 1395, 1354, 1288 ms (median 1374.5, gate passed).
Ordinary missed both MA-9 targets as recorded above. The small projection
had 20,029 rows versus 20,005. Broad confirmation was already enabled,
with 99,976 generated jobs alongside 24 existing jobs. Both broad fixtures
reached 100,000 distinct ready IDs with current deadlines.

| Slower scoring check | Off (ms) | On (ms) | Minimum delta |
|---|---|---|---|
| Meaning | 848,849,865,870,874,896 | 865,875,880,882,887,919 | +17 passed |
| Roles | 861,871,858,852,878,863 | 897,895,881,887,875,849 | −3 passed |
| Combined | 849,874,843,896,861,875 | 902,886,885,895,917,913 | **+42 failed ≤40** |

That assertion stopped both judge measurements. Neither has a result in
the slower job. Its ordinary plan took 2915.771 ms versus 1568.850 ms
in the paired job, a cross-job difference of 1346.921 ms. Both include
LJ-14. Repeated board scans, different seed data, suite order and runner
conditions confound attribution. The plans provide no node timings.

Even the largest broad full-minus-listed gap in 52544728175 (392.446 ms)
is smaller than the historical 1329.5 ms overrun. It is neither a bound
on the slower fixture nor a measured saving there. The small 87 ms overrun
also cannot be resolved from a different fixture and confirmation state.
These observations establish extra SQL work in the measured groups only.
They cannot identify the cause of the slower request, promise a budget pass
or justify replacing LJ-14 with listed order.

## Verification of 52544728175

Read the saved Actions artifacts in memory with `gh api` and Python zip/XML
readers. Recomputed the round differences from all 45 executions in
`publication-pair-*.txt` and checked the tails and first differences against
`checkPairRows` and the JUnit assertions. Across every rotation the executed
`last_seen_at` filters covered 20,005 rows each in the three small groups and
100,000 each in both large groups, including hardware. Full and membership
had two filters apiece and listed had one. These counts use actual rows
times loops, excluding unexecuted branches. Checked the original ready,
ordinary, cost, keyed, limit and confirmation artifacts and the scoring
series in `TEST-tech.naukri247.accounts.MatchingJobsIntegrationTest.xml`.
Only the existing push workflow ran builds and tests. No manual dispatch,
rerun or replacement of the original samples.


## Formatting push, 52556699982

[API job 162612930560](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52556699982/job/162612930560)
produced [artifact 18159629199](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52556699982/artifacts/18159629199).
All 376 JUnit tests passed. The API login proof passed.
The same diagnostics ran automatically on the formatting commit.
Keep this job separate from the first 45 plans.

- Ready 1509, 1176, 1138, 1095 ms, median 1157 passed.
  Ordinary 3518, 3569, 3481, 3505 ms, median **3511.5 missed MA-9**
  on all four calls. Its original plan took 2323.640 ms. Both pages and
  all 100,000 positions matched ready. Small ordinary 685 ms and ready
  244 ms passed, with 20,029 projection rows.
- Confirmation was active from the start in all five groups. As in the
  historical miss, 24 existing jobs (here 9001–9024) joined 99,976 generated
  jobs (100001–199976), 100,003 sources and 100,000 distinct ready IDs with
  current deadlines. All arms retained the 17-board scan looping 100,001
  times on broad and hardware. Full and membership added one 17-board scan.
- Across all three rotations, executed source filter rows for 048 / 040
  were 100002 / 100001 on broad and hardware, 20031 / 20026 on ordinary
  small and 20031 / 20025 on both combined groups. Listed retained only
  the latter count in each pair. These are plan node counts, not unique jobs.
- Listed changed 100,000 broad positions and all 993 hardware positions.
  First IDs were the same as the corresponding original arms. Hardware
  had 989 generated matches plus 9005, 9006, 9013 and 9016. Neither large
  group had a lookahead. All small groups retained the same 20,005 eligible
  synthetic IDs, ranked order, lookahead and tail as in 52544728175.
  Membership agreed with listed throughout.

| Fixture (ms) | Full | Membership | Listed | Full − membership, median [range] | Full − listed, median [range] |
|---|---|---|---|---|---|
| 20k | 411.592, 412.181, 411.074 | 358.793, 360.353, 356.803 | 317.897, 328.054, 320.022 | 52.799 [51.828–54.271] | 91.052 [84.127–93.695] |
| broad | 2352.011, 2296.835, 2434.510 | 2098.038, 2071.990, 2081.911 | 1797.757, 1792.560, 1905.289 | 253.973 [224.845–352.599] | 529.221 [504.275–554.254] |
| hardware | 2153.183, 2200.452, 2156.490 | 1887.228, 1894.081, 1872.294 | 1720.385, 1688.843, 1718.518 | 284.196 [265.955–306.371] | 437.972 [432.798–511.609] |
| combined-off | 443.909, 436.001, 432.391 | 396.550, 384.318, 387.645 | 353.938, 343.506, 338.868 | 47.359 [44.746–51.683] | 92.495 [89.971–93.523] |
| combined-on | 448.232, 449.080, 447.895 | 395.378, 402.282, 390.753 | 355.444, 345.407, 383.934 | 52.854 [46.798–57.142] | 92.788 [63.961–103.673] |

The broad median gaps are 10.8% and 22.5% of the median full plan.
The request needed more than 511.5 ms of savings. Every membership gap
fell short. The listed gaps straddle that amount (554.254, 504.275,
529.221 ms). Subtracting the median would give 2982.279 ms on paper,
but the controls never served a page and listed breaks LJ-14 order.
The additional visibility and join work cannot be assigned to date
calculation alone. Even this closer fixture cannot recover the missing
controls for 52482338877 or explain its 1329.5 ms overrun.

| Check (ms) | Off | On | Minimum delta |
|---|---|---|---|
| Meaning | 661,670,683,696,723,726 | 684,684,687,691,691,711 | +23 |
| Roles | 684,682,660,678,665,684 | 686,673,669,675,697,683 | +9 |
| Combined | 722,713,736,721,719,706 | 764,748,751,777,764,744 | +38 |
| Judge first | 760,718,723,748,722,742 | 774,769,729,724,725,718 | 0 |
| Judge page 16 | 12,12,11,12,15,12 | 14,13,192,14,21,13 | +2 |

All five gates passed under their existing minimum rules. The 192 ms
page 16 observation remains in the series. A passing minimum says little
about tail latency.
