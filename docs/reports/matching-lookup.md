# Matching refresh after an empty restore

## Progress

**Production changes verified at 32cfc9ebe7b788536f0113433fea7335c4f73ce7.**
[Crawler 52661753129](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52661753129)
and [API 52661753141](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52661753141)
both passed. Crawler 52663891991 passed the same production code again
at 8ce1162e with a separate fixed-employer growth probe. Retiring the
one-off measurements and keeping the fast tests for installed behavior,
rollback, upgrade, planner restoration, shared IDs and the SQL outside
the keyed read. Final test cleanup checks pending.

[API artifact 18203208739](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52661753141/artifacts/18203208739)
reported 238 ms ready and 432 ms ordinary at 20k, both under 800.
At 100k, ready was 1,351.5 ms (limit 1,500), ordinary 2,563.5 ms and
mixed 2,745 ms (target under 3,000). Both layouts agreed at all 100,000
positions. The confirmation fixture had 100,003 sources and 100,000
current deadlines.

## Baseline

Merged the investigation at 2f1d0869 into 5536aa9d, retaining the candidate
048 intact. Migration 049 is the broad confirmation view. First probe runs
the installed 043 trigger on that candidate. The independent store probes
bound comparison and the repair insert separately. Synthetic Actions data only.

[Failure in crawler / store 162935894872](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52650980694/job/162935894872)
at df5f7673fd2b2d49fbadee1fb2d25e38430e8cd1. TestMatchingLookupBatches
reported SQLSTATE 57014 at 200 ms on 1, 2, 20 and 400 keys, company rename,
backward confirmation, comparison and the independent delete/refill statement.
Forward confirmation completed in 11.33 ms. All three plans showed a sequential
jobs scan and ID join filters. Ladder RoleRefresh/HiddenTech also failed.

050 uses one correlated lookup per distinct key. CheckMatching now
discourages nested loops locally in the comparison and repair transaction.

## Investigation and change

The 400-job board used a single synthetic employer, an Ashby board, a
confirmation marker, future apply-by dates and one source per job. A second
session collected statistics on jobs while the entire load was invisible.
The writer committed before the probes. We verified zero tuples on at least
eight pages and disabled background analysis on that relation in the fixture.
The failure is reproducible even **after commit** while those estimates survive.

| Operation on 043 | Elapsed ms | Outcome |
|---|---:|---|
| Change apply-by on 1, 2, 20, 400 IDs | 200.48, 200.40, 200.44, 200.49 | All canceled |
| Rename employer | 200.54 | Canceled |
| Confirm forward | 11.33 | Passed, already projected |
| Move confirmations back a day | 200.43 | Canceled |
| Full comparison | 200.45 | Canceled |
| Independent delete and refill | 200.72 | Canceled |

In the two-key plan and the refill plan, the joins to j, j_1 and j_2
filtered on the IDs after scanning j_3. Comparison showed the same inner
filters with the outer filter on p.id = j.id. The [earlier nested plans](posting-dates-writer-guard-evidence.txt)
show the multiplication with one key. The unrelated HiddenTech search
measurement on this run was 446.646 / 449.965 ms with the switch off / on
against 438.734 / 449.702 ms. The test and its limits are unchanged.

050 replaces only `jobs.refresh_matching()`. In the materialized wanted
set, deduplicate IDs from the transition array to preserve ANY semantics
when sources share a job. Use a correlated equality inside the view for
each distinct ID. OFFSET 0 keeps the planner from flattening that lookup
back into a broad join. An absent job produces no wanted row. The old
comparison, deletion order, deadline shortcut, advisory lock (247,43),
hidden-tech branch and whole-table trigger paths remain as in 043.

CheckMatching discourages nested loops with `SET LOCAL enable_nestloop = off`
inside its existing transaction. That preference covers comparison, refill
and recheck, and expires at commit or rollback. Required lateral loops can
still execute. There is no new statistics command or change to eligibility,
snapshot boundaries, completeness, locking or comparison counts. The existing
repair analyzes ready_matching after insertion, too late to fix the initial
comparison or refill.

## Installation and way back

Use the normal crawler migration runner with ingestion paused. For an
upgrade from 047 it runs 048 and 049 first, with their own existing locks.
050 itself does not acquire 043's SHARE ROW EXCLUSIVE locks on jobs tables,
take the trigger's advisory lock or rebuild anything. CREATE OR REPLACE
and REVOKE update the function in PostgreSQL's system catalogs, including
RowExclusiveLock on pg_proc and a write lock on its catalog tuple. The
runner separately reads and inserts into jobs.schema_migrations
(AccessShareLock and RowExclusiveLock respectively). A failed DDL transaction
rolls back. A stop between committed DDL and recording 050 leaves the new
body active. Rerun migrate while paused. An already recorded 050 is skipped.

Before upgrading, save the owner output of
`SELECT pg_get_functiondef('jobs.refresh_matching()'::regprocedure)`.
For rollback as that owner, execute the saved CREATE OR REPLACE statement.
Alternatively extract only the refresh_matching definition from the unchanged
043 file through its closing dollar quote and change CREATE FUNCTION to
CREATE OR REPLACE FUNCTION. Leave triggers, tables, version history, 048 and
049 intact. Verify the owner, fixed search path, SECURITY DEFINER and lack
of PUBLIC execute, then check matching. This restores the old planning risk.
To return to 050 after a recorded rollback, explicitly execute the 050 file
as the owner, since the runner skips a recorded version. Never replay all of
043 over an installed schema.

## First installed measurements

At b8d92ad3f8c07299ee78aee3fa4786823693f4dc, crawler 52653157357,
store 162943080192 passed the 400-job cases, upgrade and insert probes.
Three extraction migration tests expected a ledger ending at 049. The
larger measurement still failed inside wanted at 400 keys on 4,000 jobs
(SQLSTATE 57014). Twenty keys grew from about 9 to 23 ms. The independent
400-row plan used a sequential jobs scan at one point and a secondary
index at another. Test a consistent parameterized plan by enumerating
subscripts and collect nested trigger plans too. API 52653157234,
accounts 162943245779 failed the 1,500 ms ready gate at 1,671 ms and
the 40 ms meaning check at 51 ms. Ordinary medians were 3,027.5 ms
and 3,311.5 ms (mixed), both above 3,000. All 100,000 positions agreed.

At a6e87670b21cb2edbf7846686c9201d02e1c6419, crawler 52655476848,
store 162950739194 fixed the history checks but still canceled 400 keys
at 4,000 jobs. Nested auto_explain at 20 keys showed the cached plan
still costed a **15-page sequential scan** on j_4. It filtered out 3,999
jobs on each of 20 loops. The other three jobs aliases used the primary
key. Subscripts also raised one-key time to 169 ms at 30,000. Removed
that experiment. Replan the fixed statement with the current heap size
and a bound array, retaining one snapshot and unchanged CTEs.

Crawler [52657752032](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52657752032)
passed all six jobs on 74231e961a39c9a953377378aeb9a8b03a287608.
Store 162958228123 completed the 4,000-row probe, with 20-key lookups
using 1,044 shared hits vs 1,006 at 400 rows. But the analyzed 400-key
medians of 180.8 and 180.2 ms were unacceptable against 30.8 and 21.2
for 043. Keep replanning and supply the array through a scalar subquery
so the actual batch length does not multiply the view's plan cost.
Extend the growing-heap probe through 8,000 rows.
API 52657752242 job 162958391276 failed ready at 1,506 ms and meaning
at 41 ms. Ordinary 2,709.5 ms and mixed 2,895 ms met MA-9.

At 4c9c63db4e921db7135903387c397655f6abfa70, [crawler 52659787667](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52659787667)
passed through 8,000 jobs. Store 162964934776 measured 4.22–4.26 ms
for one key vs 3.98–4.06 in 043. 400 keys took 20.54–24.00 vs
15.01–22.94 ms. The gross regression was gone but unconditional planning
still cost time. Restrict custom planning to the occupied zero-row case
and restore the previous setting. API 52659787650 job 162964934308
passed ready at 1,345.5 and ordinary at 2,524.5 ms but failed the meaning
test at 43 ms against 40.

## Installed 050 results

At 32cfc9ebe7b788536f0113433fea7335c4f73ce7 [crawler 52661753129](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52661753129)
passed all six jobs. [Store 162971549260](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52661753129/job/162971549260)
ran the installed trigger, insert, migration and checker tests, the growing
heap probe and the analyzed comparison. The keyed statement now requests
a custom plan only while pg_class shows zero rows on occupied jobs pages.
The previous plan_cache_mode is restored before returning. With normal
statistics, PostgreSQL can reuse a plan. The same lateral lookup serves all
batch sizes. The scalar subquery supplies the array once as an InitPlan.

Elapsed milliseconds per update, including the driver, medians of seven.
The last 20 and 400 sample in each set includes nested plan logging.
The estimate remained zero on 15 pages throughout. Rows and old tuple
versions accumulated on the same heap as apply-by changed repeatedly.

| Actual jobs | 1 | 2 | 20 | 400 |
|---:|---:|---:|---:|---:|
| 400 | 4.809 | 4.961 | 7.337 | 27.009 |
| 4,000 | 4.459 | 4.691 | 5.637 | 36.002 |
| 8,000 | 4.394 | 4.564 | 5.722 | 37.662 |

The 400-key case rose from 68 to 94 microseconds per key. The next probe checks a
fixed employer on a growing board without rewriting the jobs to separate
heap churn from catalogue size. The full refresh no longer scans the
jobs heap per key. The one-key wanted statement took 0.747, 0.453 and
0.438 ms, and 400 keys took 12.989, 20.526 and 21.820 ms respectively.
The comparison and refill input took 10.142 and 7.512 ms at 400 jobs.

On 30,000 committed synthetic jobs and sources, wait for the service's
own autoanalysis of both relations and ready_matching. No manual analysis
for this baseline. Swap only the saved function definition on the same
schema in 043, 050, 050, 043 order. Each cell is a median of nine
updates after six warmups in ms. Check all 30,000 after reinstalling 050.

| IDs | 043 first | 050 first | 050 second | 043 last |
|---:|---:|---:|---:|---:|
| 1 | 3.806 | 0.749 | 0.744 | 3.799 |
| 2 | 3.874 | 0.849 | 0.808 | 3.930 |
| 20 | 7.469 | 1.502 | 1.493 | 7.208 |
| 400 | 27.691 | 19.600 | 17.895 | 15.950 |

Both 400-key medians fall inside the observed 043 range. Small and
medium batches improved. These are synthetic measurements on one runner.

### Plan evidence

Selected nodes from nested auto_explain in job 162971549260 at 8,000 jobs,
400 affected. Costs and unrelated nodes omitted. The outer loop is over IDs.
Each executed jobs alias returned one row per loop.

```text
CTE wanted
  Nested Loop                                      rows=400 loops=1
    Buffers: shared hit=34420
    HashAggregate                                  rows=400 loops=1
      InitPlan 1 -> Result                         rows=1   loops=1
      Function Scan on unnest u                    rows=400 loops=1
    Nested Loop                                    rows=1   loops=400
      Index Scan jobs_published_type_order on j_4  rows=1   loops=400  Index Cond: (id = u.id)
      Index Only Scan job_sources_job on s_1       rows=1   loops=400
      Index Scan job_sources_job on s_2            rows=1   loops=400
      Index Scan jobs_published_type_order on j_3  rows=1   loops=400  Index Cond: (id = u.id)
      Index Scan jobs_pkey on j                    never executed
      Index Scan jobs_published_type_order on j_2  rows=1   loops=400  Index Cond: (id = u.id)
      Index Scan jobs_published_type_order on j_1  rows=1   loops=400  Index Cond: (id = u.id)
```

In the comparison and refill input plans, j_3, j_2, j_1 and j each
used jobs_pkey once for 400 rows. j_4 was never executed. The checker
test separately deletes a row, verifies the exact pre-repair counts with
and without apply, and checks the post-repair state. The jobs estimate
remains zero. The tests compare entire typed rows, not just visible IDs.

### Fixed employer during a single uncommitted load

[Crawler 52663891991](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52663891991)
passed all six jobs at 8ce1162ea6e049a40dc44461b5d218533f00cc88 with
the same migration and checker. Store 162978648314 sampled the first
400 jobs from another session, then kept the writer transaction open.
Grow only a second employer and board. Rename the first employer nine
times at each size. Each update rewrites all 400 matching rows and leaves
the jobs heap unchanged. Check the projected count and the affected
employer's count after every set. The same statement and transaction
bounds apply.

| Total jobs | 400-key median ms | µs per key |
|---:|---:|---:|
| 400 | 28.383 | 71.0 |
| 4,000 | 17.099 | 42.7 |
| 8,000 | 18.781 | 47.0 |
| 16,000 | 19.860 | 49.7 |

A 40-fold larger heap finished below the initial per-key cost. There is
some variation, including a rise from 4,000 to 16,000. Neither series
supports a promise of identical timings. The plans and measurements rule
out the previous repeated full jobs scans in these tested cases. No live
table, backup data or physical restore was used.

### Reproduction

On the branch, the store job uses the disposable PostgreSQL 18 service
and `go test -timeout=25m -race ./internal/store`. The unchanged samples job
also exercises TestCompanyLadderCost. All execution was in Actions. The
one-off probes are preserved at the following commits. The permanent
tests use the real migrations through Store.Migrate, the existing owner
fixture and the same 200 ms statement and 35 s transaction limits.

```sh
git show df5f7673:crawler/internal/store/matching_lookup_test.go
git show 32cfc9eb:crawler/internal/store/matching_measure_test.go
git show 8ce1162e:crawler/internal/store/matching_measure_test.go
gh api repos/{owner}/{repo}/actions/jobs/162935894872/logs | grep matching_lookup_test.go
gh api repos/{owner}/{repo}/actions/jobs/162971549260/logs | grep 'LOG:  LOOKUP'
gh api repos/{owner}/{repo}/actions/jobs/162978648314/logs | grep 'LOG:  LOOKUP'
```

Use the nested service plans for the trigger and the saved EXPLAIN
ANALYZE, BUFFERS, TIMING OFF selections for the independent reads.
The API figures come from publication-room, publication-ordinary,
publication-comparison, publication-cost and publication-confirmation
text reports inside the API Actions artifact. The full workflow includes
browser checks after the Java tests.
