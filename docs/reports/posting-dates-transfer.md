# Ordinary candidate transfer at 100,000 jobs

## Progress

2026-12-30 · **Diagnosis complete. No production fix.** Final API test
revision `6ae21648604d37e66077b1f2f82e44a3a0d09953` passed
[52596699333](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52596699333),
all 56 steps including connected checks and committed formatting. The
following commit records evidence only.

The earlier 3.899 s median included a separate query omitted from the
candidate EXPLAIN. Finding the highest visible ID alone took 28–29%
of two later mixed requests. The candidate query still sorts 100,000
wide results and streams them for decoding and scoring. Historical
phase clocks are unavailable. Mixed medians on this branch were
2654.5, 3283.5 and 2280 ms against the strict 3000 ms target.
See [first-page timings](#first-page-confirmation),
[raw clocks on the slower runner](#raw-clocks-from-52594895182) and
[one proposed fix](#one-recommended-fix).

2026-12-30 · [52594895182](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52594895182)
at `27453a26ee7f6f3c01ce273455fb875a72090743`, artifact 18175743013.
The watermark alone took 866–879 ms on the mixed fixture. It still ran
100001 keyed source sorts before the candidate selector was enabled.
All probe assertions passed. The original combined 20k check failed at
+42 ms. Added separate first-page phase clocks after the measurements
to test the finding inside the actual service call. Included the two
formatter wraps from 18174594345.

2026-12-30 · Regression [52592038717](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52592038717)
at `1a9b0132733f2468271110c3eff0dc85209cf41c`, artifact 18173423983.
377 JUnit tests including 58 matching passed. API isolation and JAR checks
passed. Applied three formatter changes from 18174961552 in the diagnostic
commit. The original 20k page took 428. Ready [1190,947,836,858],
ordinary [2294,2275,2201,2219], mixed [2672,2679,2637,2619].
Medians 902.5, 2247 and 2654.5. Both fixtures matched all positions
and exact last-checked times and passed keyed checks after commit and
forced rollback. Mixed compared all four chains through page three.
The following push cancelled connected account flows. Later steps including
the final formatter check did not finish.

2026-12-30 · Started at `4f163dde149c9efb698151ef522080ed6d994f49` on
`task/posting-dates-transfer`. Regression tests first. Preserve the original
service series, clocks, gates, fixtures and 040 versus installed plans.
Check all four mixed results against ready ranking with 040 public cards
after timing. Consume both continuations before snapshot eviction. Check
the actual API transaction on commit and forced rollback, including the
next keyed reads on the same backend.

## Why investigate the scan

[Run 52585753033](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52585753033)
at `ef9c2a07422dbd99d8272d615b9d82aa10f1af04`, [artifact 18172583418](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52585753033/artifacts/18172583418).
Times throughout are milliseconds. The 3.899 s number rounds the
**3,898.5 ms mixed first-page median**. MA-9 requires under 3,000.
The run failed a different gate, the combined 20k scoring delta (+42 vs +40).

| Original 100k series | First-page samples | Median | 049 candidate with ID callback | Candidate SQL 040 → 049 |
|---|---|---:|---:|---:|
| 17 ordinary | 3769, 3763, 3757, 3780 | 3766 | 3896 | 2887.008 → 2251.224 |
| 2065 ordinary | 3897, 3904, 3896, 3900 | 3898.5 | 3793 | 22771.383 → 2356.259 |
| 17 ready | 1801, 1439, 1418, 1381 | 1428.5 | — | 844.049 |

The baseline 049 plans estimated 399 bytes at Limit. Both had a final
22,928 kB external merge. The grouped selector removed the per-job board
scan from the candidate statement. Ordinary still reads the matching facts and the independent publication
keys, checks visibility in each, joins them and orders the wide output before
the cap. The ID callback runs **after** `MatchingJobsRead.opening`. It includes
the watermark, the full projection over JDBC and the array cache, timestamp,
scalars and object construction. Even the 17-board ID callback exceeded its
own service median. Subtracting these independent samples cannot isolate
scoring, network or mapping. The artifact has no clocks inside that read.

## Measurement boundaries

The extra diagnostic uses the SQL captured from the ordinary service. It
runs after the original ready, ordinary, keyed, comparison and mixed clocks
and gates in `broadReadyPublicationBudget`. It uses the mixed fixture first,
then removes only the 98,304 additional synthetic sources and 2,048 boards,
vacuums and refreshes statistics. The 17-board jobs and original sources
survive. Cache state, physical layout and statistics can change. Treat these
as warm runs on an Actions runner. The fixture uses many repeated arrays.

- **Actual** brackets the real API candidate call with an ID and posting
  check. The five consecutive intervals cover entry to watermark execute,
  watermark execute, remaining setup, candidate execute through JDBC return
  and everything left through transaction completion. The tail includes
  later fetches, mapping and checks. The watermark result read is in setup.
- **SQL** uses separate EXPLAIN ANALYZE executions with buffers and node
  timers off. A fourth plan with node timing and SERIALIZE TEXT measures
  server conversion to text without sending the candidate rows. That time
  is inside execution. Plans can use different workers from cursor fetches.
- **Drain and mapped** replay the same bound command with the API login,
  repeatable read, local join settings and selector, limit 100001, fetch
  size 1024 and three-second JDBC query timeout. Alternate their order
  across rounds. Execute includes server work and the initial batch.
  Summed ResultSet.next includes later fetches, driver work, server work
  and waits. The mapper clock surrounds the actual private opening method
  via a bound method handle with a fresh candidate array cache. It includes
  JDBC getters, conversions and normalization. Rest includes checks, clocks
  and loop overhead. Drain reads each ID without mapping. The SQL projection
  and bytes requested stay wide. No score, page, watermark, statement
  preparation or close in these replay totals.
- **Widths** use a separate composite pg_column_size pass and a separate
  JDBC getBytes pass. Estimate DataRow bytes as field payload plus seven
  framing bytes per row and four per field, even null. This excludes
  message metadata outside DataRow, transport framing and retransmission.
  The driver may use mixed binary and text formats. No socket-level timing
  or exact network isolation is available. Do not sum across the methods,
  parent and child plan nodes, or service and scan samples.

## What the measurements show

**A second broad read precedes the candidate query.** In 52594895182
the 049 candidate plan saved a large amount of SQL work over 040. The
separate watermark still selected the highest visible ID before the local
selector was set. PostgreSQL sent 100,000 IDs into a top-N sort to return
one. Under that sort, the keyed confirmation sort and job_sources_job
index scan ran 100,001 times. With 17 boards the plan scanned the small
boards table 100,001 times. With 2,065 it used 198,305 boards_pkey
probes. The grouped Unique was dormant. This is a different plan from
the broad candidate query, which has the selector enabled. The original
candidate-plan guard does not inspect this statement.

| 52594895182 | 17 boards | 2,065 boards |
|---|---:|---:|
| Original ordinary first pages | 3082, 3036, 3030, 3042 | 3268, 3238, 3299, 3360 |
| First-page median | 3039 | 3283.5 |
| Original single ID callback scan | 3163 | 3184 |
| Median extra real candidate call | 2988.516 | 3105.068 |
| Median watermark execute inside those calls | 834.007 | 867.906 |
| Median mapping clock inside separate replays | 205.412 | 206.720 |

The second extra mixed candidate call is one example of a disjoint breakdown.
It took 3093.589, including 0.612 before the watermark, 866.139 executing
it, 1.366 preparing the scan, 1768.535 through the first JDBC block and
456.936 for everything after that. Independent replay 2 spent 233.375 in
next and 206.720 in the mapper. Both help explain the tail. Neither
should be added to it. The median drain with no mapper was 2023.821.
The mixed candidate SQL alone took 1943.121 at the median. Different
executions and server plans make their difference a poor network clock.

Both board counts had the same 21-column result, a 399-byte planner width,
238.920 mean composite bytes and 183.916 returned field bytes per row.
Four array fields accounted for 14,796,254 of 18,391,551 payload bytes.
Estimated DataRow framing adds 9,100,000 bytes across the 100,000 rows.
The 22,928 kB external sort recurred. The server's text serialization
clock was about 100 ms. It is part of its instrumented run. Even on
the slower mixed first pages, mapper cost alone is too small to explain
the observed time. No exact component durations can be backfilled into
52585753033. Runner speed and cache, parallelism, planning, driver
formats, scheduling, garbage collection and timer overhead all vary.

The original ready series was [1454,1255,1145,1162], median 1208.5
against ≤1500. The original 20k page took 704 against <800. The 100005
cap case took 1218. The combined 20k check used off
[646,631,634,665,675,686] and on [680,689,691,673,697,683].
The minimum delta was +42 vs ≤40. This was the only JUnit failure
(377 run, 1 failure, 0 errors, 0 skips). Both judge measurements after
that assertion and subsequent connected checks were unreached.

### Raw clocks from 52594895182

Clock values are ms in run order. W and Q are separate watermark and candidate EXPLAIN executions. P is planning. The timed text plan is separate again.

**2065 boards, 198307 sources**

| actual | total | before | watermark | setup | execute | tail |
|---|---:|---:|---:|---:|---:|---:|
| 1 | 3105.998 | 1.477 | 867.906 | 0.904 | 1777.055 | 458.655 |
| 2 | 3093.589 | 0.612 | 866.139 | 1.366 | 1768.535 | 456.936 |
| 3 | 3105.068 | 0.549 | 879.076 | 0.974 | 1782.744 | 441.724 |

| drain | total | execute | next | mapper | rest |
|---|---:|---:|---:|---:|---:|
| 1 | 2030.695 | 1789.561 | 232.375 | 0.000 | 8.759 |
| 2 | 2023.821 | 1793.771 | 225.490 | 0.000 | 4.560 |
| 3 | 2018.320 | 1782.172 | 231.685 | 0.000 | 4.463 |

| mapped | total | execute | next | mapper | rest |
|---|---:|---:|---:|---:|---:|
| 1 | 2293.101 | 1792.828 | 263.593 | 228.935 | 7.744 |
| 2 | 2229.032 | 1781.857 | 233.375 | 206.720 | 7.080 |
| 3 | 2253.825 | 1804.311 | 249.656 | 192.504 | 7.354 |

| Round | W P | W | Q P | Q |
|---|---:|---:|---:|---:|
| 1 | 2.843 | 942.569 | 5.678 | 1943.121 |
| 2 | 2.816 | 924.227 | 5.631 | 1948.056 |
| 3 | 2.891 | 929.848 | 5.592 | 1914.513 |

Timed text plan, 5.699 planning and 2329.539 execution, including 101.281 ms for 18700 kB.

- `record_bytes min=115 mean=238.920 max=260`
- `payload_bytes total=18391551 min=73 mean=183.916 max=203 data_rows=27491551 columns=21`

**17 boards, 100003 sources**

| actual | total | before | watermark | setup | execute | tail |
|---|---:|---:|---:|---:|---:|---:|
| 1 | 2988.516 | 1.111 | 840.871 | 0.924 | 1683.148 | 462.461 |
| 2 | 3054.287 | 0.579 | 834.007 | 1.117 | 1741.297 | 477.287 |
| 3 | 2930.524 | 0.621 | 828.481 | 0.871 | 1664.743 | 435.809 |

| drain | total | execute | next | mapper | rest |
|---|---:|---:|---:|---:|---:|
| 1 | 1923.221 | 1670.769 | 247.458 | 0.000 | 4.994 |
| 2 | 1905.526 | 1670.506 | 230.493 | 0.000 | 4.528 |
| 3 | 1885.856 | 1657.323 | 223.982 | 0.000 | 4.550 |

| mapped | total | execute | next | mapper | rest |
|---|---:|---:|---:|---:|---:|
| 1 | 2176.273 | 1698.232 | 243.709 | 227.240 | 7.091 |
| 2 | 2131.292 | 1682.808 | 242.246 | 199.162 | 7.077 |
| 3 | 2126.278 | 1673.022 | 240.735 | 205.412 | 7.109 |

| Round | W P | W | Q P | Q |
|---|---:|---:|---:|---:|
| 1 | 3.892 | 908.830 | 5.752 | 1790.551 |
| 2 | 2.717 | 910.987 | 5.577 | 1775.345 |
| 3 | 2.887 | 910.696 | 5.938 | 1806.057 |

Timed text plan, 5.737 planning and 2164.736 execution, including 99.280 ms for 18700 kB.

- `record_bytes min=115 mean=238.920 max=260`
- `payload_bytes total=18391551 min=73 mean=183.916 max=203 data_rows=27491551 columns=21`

**Paired plans and small reads**

Five samples per keyed shape in order. The joined 20-ID range includes 048. It is separate from both the plain range and the real page seek.

| Boards | View | Candidate | Point | Range | Changing | Joined |
|---|---|---:|---|---|---|---:|
| 17 | 040 | 2331.295 | 0.170, 0.123, 0.120, 0.122, 0.121 | 0.423, 0.413, 0.413, 0.402, 0.393 | 0.464, 0.440, 0.485, 0.482, 0.449 | 3928.462 |
| 17 | 049 | 1802.559 | 0.190, 0.166, 0.137, 0.161, 0.159 | 0.443, 0.447, 0.425, 0.444, 0.432 | 0.501, 0.516, 0.509, 0.505, 0.503 | 3877.274 |
| 2065 | 040 | 17180.135 | 0.176, 0.133, 0.128, 0.126, 0.122 | 0.413, 0.394, 0.392, 0.622, 0.401 | 0.447, 0.455, 0.459, 0.495, 0.448 | 3930.122 |
| 2065 | 049 | 1928.614 | 0.189, 0.141, 0.139, 0.137, 0.139 | 0.436, 0.414, 0.432, 0.426, 0.410 | 0.485, 0.469, 0.467, 0.465, 0.464 | 3910.410 |

The 049 point / range / changing medians went from 0.122 / 0.413 /
0.464 to 0.161 / 0.443 / 0.505 at 17 and from 0.128 / 0.401 /
0.455 to 0.139 / 0.426 / 0.467 at 2065. Those five-sample series
do not establish zero regression. The multi-second joined range is a
distinct SQL shape. The point, range and changing-key plans did not
execute the grouped branch.

## Regression coverage and controls

- In both fixtures the original 040 public ID and exact last_checked_at
  sequence matched installed broad reads across all 100,000 rows. Ordered
  IDs matched the independent LJ-14 order. Additional actual scans and
  mapped replays check every ID and nullable posting instant against the
  full publication projection. The minimal drain checks every ID only.
- After all four timed mixed searches, follow each first and second cursor
  before eviction. Compare full ordered cards including publication and
  confirmation, snapshot size, narrowing, Show more and new-jobs flags
  against ready ranking with the 040 public view on the same mixed data.
  Confirm 60 distinct slugs per chain, stable within-chain snapshot time
  and key, and positions 20, 40 and 60. Tokens and snapshot times are
  independent across rankings. The control avoids the known 040 mixed
  ordinary timeout. Actual ordinary 040 SQL is measured in the paired
  plans. There is no 040 mixed end-to-end service timing.
- Observe the real selector inside a filtered ordinary candidate callback.
  On both success and a forced exception check the completion status, same
  PostgreSQL backend PID and the reset value before Spring returns the
  connection. In that next transaction compare the ID and exact checked
  time for one point, a 20-ID range and 20 correlated changing keys against
  040. This proves same-session reuse, without depending on pool checkout
  order. Existing pre/post-backfill, stale, mixed, IST cutoff, cap, fallback
  and plan checks remain in place.

## First-page confirmation

[52596699333](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52596699333)
at `6ae21648604d37e66077b1f2f82e44a3a0d09953`,
[artifact 18178280140](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52596699333/artifacts/18178280140).
PostgreSQL 18.7, work_mem 4 MB, JIT off. All 377 JUnit tests including
58 matching passed, no skips. API login isolation and JAR checks passed.
All three changed files matched formatter artifact 18175174023 by diff.

| Original workload | Samples | Median or single observation |
|---|---|---:|
| 20k first page | 453 | 453 |
| 100k ready | 1043,825,806,775 | 815.5 |
| 100k ordinary, 17 | 2104,2115,2119,2121 | 2117 |
| 100k ordinary, 2065 | 2280,2273,2280,2280 | 2280 |
| 100005 eligible, ready cap | 846 | 846 |

Original ID callback 2205 / 2139 at 17 / 2065. Combined 20k off
[434,447,445,452,444,450], on [468,463,452,481,478,485], minimum delta
+18. Judge page 1 off [459,471,537,554,449,456], on
[471,469,524,463,486,452], delta +3. Page 16 off
[11,11,12,15,11,13], on [11,11,13,11,14,11], delta 0. Both judge gates require ≤20 ms.

After the three diagnostic rounds per fixture, two extra first pages use
the same frozen application clock without changing the original series.
The service intervals run consecutively from entry to watermark execute,
through its JDBC return, to candidate execute, through its JDBC return,
to page seek execute and finally to service return. **Through rank**
includes later fetches, mapping, scoring, transaction completion, ranking,
snapshot construction and seek preparation. **Page** includes the seek,
card work and subsequent snapshot storage. Neither is a pure CPU clock.

The two mixed first pages spent 28.1% and 28.8% executing the watermark.
Together the watermark and candidate execute intervals accounted for
82.1% and 83.0% of those complete requests. The 17-board requests showed
the same pattern. Both watermark plans repeated the earlier board access
counts. The first-page totals were much lower than 52585753033 even
though the query logic was unchanged. Passing here does not establish
consistent MA-9 compliance.

### Raw clocks from 52596699333

Clock values are ms in run order. W and Q are separate watermark and candidate EXPLAIN executions. P is planning. The timed text plan is separate again.

**2065 boards, 198307 sources**

| service | total | before | watermark | setup | execute | through rank | page |
|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | 2232.710 | 1.899 | 627.435 | 0.720 | 1206.720 | 383.133 | 12.801 |
| 2 | 2281.804 | 3.664 | 658.209 | 0.965 | 1235.151 | 380.400 | 3.415 |

| actual | total | before | watermark | setup | execute | tail |
|---|---:|---:|---:|---:|---:|---:|
| 1 | 2146.816 | 0.930 | 587.313 | 0.652 | 1222.404 | 335.517 |
| 2 | 2192.720 | 0.419 | 638.529 | 0.799 | 1215.834 | 337.139 |
| 3 | 2160.454 | 0.422 | 625.026 | 0.715 | 1203.630 | 330.662 |

| drain | total | execute | next | mapper | rest |
|---|---:|---:|---:|---:|---:|
| 1 | 1391.878 | 1231.871 | 153.099 | 0.000 | 6.908 |
| 2 | 1416.473 | 1267.288 | 145.011 | 0.000 | 4.174 |
| 3 | 1386.635 | 1237.859 | 144.728 | 0.000 | 4.047 |

| mapped | total | execute | next | mapper | rest |
|---|---:|---:|---:|---:|---:|
| 1 | 1566.516 | 1232.401 | 179.587 | 148.099 | 6.430 |
| 2 | 1545.754 | 1222.108 | 167.621 | 149.523 | 6.501 |
| 3 | 1571.740 | 1240.908 | 162.235 | 162.522 | 6.075 |

| Round | W P | W | Q P | Q |
|---|---:|---:|---:|---:|
| 1 | 2.302 | 687.687 | 4.310 | 1337.031 |
| 2 | 3.147 | 704.081 | 4.348 | 1327.971 |
| 3 | 2.366 | 688.273 | 4.310 | 1330.472 |

Timed text plan, 4.578 planning and 1653.962 execution, including 68.896 ms for 18700 kB.

- `record_bytes min=115 mean=238.920 max=260`
- `payload_bytes total=18391551 min=73 mean=183.916 max=203 data_rows=27491551 columns=21`

**17 boards, 100003 sources**

| service | total | before | watermark | setup | execute | through rank | page |
|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | 2177.120 | 2.436 | 612.157 | 0.733 | 1163.447 | 384.201 | 14.145 |
| 2 | 2140.863 | 1.834 | 609.109 | 0.945 | 1154.422 | 371.120 | 3.433 |

| actual | total | before | watermark | setup | execute | tail |
|---|---:|---:|---:|---:|---:|---:|
| 1 | 2100.982 | 0.525 | 592.208 | 0.549 | 1157.510 | 350.190 |
| 2 | 2296.005 | 0.454 | 619.688 | 0.896 | 1337.324 | 337.644 |
| 3 | 2043.030 | 0.449 | 572.683 | 0.825 | 1149.325 | 319.749 |

| drain | total | execute | next | mapper | rest |
|---|---:|---:|---:|---:|---:|
| 1 | 1320.405 | 1173.993 | 142.293 | 0.000 | 4.119 |
| 2 | 1326.332 | 1178.682 | 143.512 | 0.000 | 4.138 |
| 3 | 1310.949 | 1159.312 | 147.403 | 0.000 | 4.234 |

| mapped | total | execute | next | mapper | rest |
|---|---:|---:|---:|---:|---:|
| 1 | 1509.624 | 1176.883 | 157.963 | 168.386 | 6.391 |
| 2 | 1494.386 | 1171.451 | 157.065 | 159.416 | 6.454 |
| 3 | 1513.820 | 1176.589 | 160.645 | 170.183 | 6.403 |

| Round | W P | W | Q P | Q |
|---|---:|---:|---:|---:|
| 1 | 2.315 | 659.376 | 4.263 | 1269.304 |
| 2 | 2.441 | 667.231 | 4.322 | 1244.377 |
| 3 | 2.231 | 653.880 | 4.279 | 1244.822 |

Timed text plan, 5.110 planning and 1551.602 execution, including 68.963 ms for 18700 kB.

- `record_bytes min=115 mean=238.920 max=260`
- `payload_bytes total=18391551 min=73 mean=183.916 max=203 data_rows=27491551 columns=21`

**Paired plans and small reads**

Five samples per keyed shape in order. The joined 20-ID range includes 048. It is separate from both the plain range and the real page seek.

| Boards | View | Candidate | Point | Range | Changing | Joined |
|---|---|---:|---|---|---|---:|
| 17 | 040 | 1666.038 | 0.131, 0.099, 0.095, 0.091, 0.091 | 0.311, 0.314, 0.286, 0.281, 0.281 | 0.354, 0.325, 0.319, 0.319, 0.320 | 2630.560 |
| 17 | 049 | 1253.796 | 0.160, 0.114, 0.106, 0.106, 0.141 | 0.371, 0.333, 0.305, 0.327, 0.303 | 0.367, 0.361, 0.380, 0.342, 0.365 | 2659.786 |
| 2065 | 040 | 12425.187 | 0.191, 0.095, 0.093, 0.135, 0.097 | 0.323, 0.284, 0.304, 0.330, 0.302 | 0.394, 0.351, 0.327, 0.360, 0.340 | 2725.386 |
| 2065 | 049 | 1342.510 | 0.171, 0.118, 0.134, 0.112, 0.111 | 0.347, 0.353, 0.400, 0.326, 0.326 | 0.376, 0.357, 0.355, 0.338, 0.396 | 2693.561 |

The final 049 point / range / changing medians were 0.114 / 0.327 /
0.365 vs 040 at 0.095 / 0.286 / 0.320 on 17 boards and 0.118 /
0.347 / 0.357 vs 0.097 / 0.304 / 0.351 on 2065. These are small
absolute increases on this runner. No latency gate was added.

## One recommended fix

Derive the high-ID watermark from **the same ordinary matching scan**
that feeds ranking. Compute the maximum over the entire visible matching
input before the publication join, personal filters, tracker exclusions,
ordering or cap. Preserve the repeatable-read snapshot and its statement
time, including a usable watermark for an empty filtered result and zero
for an empty catalogue. Keep the ready path, keyed reads, public barriers,
LJ-11 windows, LJ-14 order and new-job notification semantics intact.

The repeated eligibility work makes this a better first target than the
roughly 150–210 ms median Java mapper. A shared scan could introduce
buffering or spills. Require a plan proving one physical matching pass,
compare notification and empty-result cases and remeasure both sizes
and short reads before accepting it. The watermark interval is an upper
bound on directly removable time in each measured request. No speedup
or reliable pass of MA-9 is established. No fix was implemented.

## Reproduction and scope

Worktree `task/posting-dates-transfer` only. Test sources under
`api/src/test/java/tech/naukri247/accounts/` and this report and
TRACEABILITY only. No production, workflow, schema or migration changes.
Use the existing task push workflow on an authorized API change. Actions
prepared the repository PostgreSQL fixture, ran
`go run ./cmd/naukri247 migrate` in crawler and
`mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify`.
The test writes `publication-transfer.txt` next to `publication-comparison.txt`,
`publication-room*.txt`, `publication-ordinary.txt`, `publication-cost.txt`,
`publication-keyed.txt`, `publication-limit.txt` and `publication-confirmation.txt`
in the existing API artifact. Full plans are subject to Actions retention.
Raw timings above are retained here.

Local work used git status, rev-parse, log, diff, add, commit,
`git push origin HEAD:refs/heads/task/posting-dates-transfer` and
ls-remote, repository text reads and edits, gh run list/view, gh api
artifact listing and download, unzip, formatter diffs and text extraction.
No builds or tests outside Actions. Each workflow came from a distinct
push. No reruns.

```sh
gh run watch 52592038717 --interval 30 --exit-status
gh run watch 52594895182 --interval 30 --exit-status
gh run watch 52596699333 --interval 30 --exit-status
```
