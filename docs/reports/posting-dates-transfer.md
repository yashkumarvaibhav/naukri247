# Ordinary candidate transfer at 100,000 jobs

## Progress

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
scan. Ordinary still reads the matching facts and the independent publication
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
