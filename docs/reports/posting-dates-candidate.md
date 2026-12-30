# Combined posting dates candidate

## Progress

### MA-13 ordinary ranking · 2026-12-30

**Passed on attempt 1.** All six API workflow jobs passed. MA-13 added
20 ms against ≤28.733892 ms. No remaining blocker for this branch task.
The follow-up commit changes only this report and TRACEABILITY.

Started on `task/posting-dates-candidate` at
`c0affeb5b5ea273957c9e54a55c6e08059a8ac92`. The only changes since
`d915112ca0bcb9d21bc44e9a3478c8095977e821` were the two evidence documents.
[API 52672521139, core 163006959786](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52672521139/job/163006959786)
confirmed one failure in 389 tests. The fastest labels-on page took 483 ms
and the fastest off took 452 ms. The 31 ms difference exceeded the scaled
25 ms limit by 1.981574 ms. The original samples and browser results are below.

Pushed `0a564b6d88792c9070ee18c2fbaa671f4357fd8b` for
[API 52675094152](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52675094152).
[Core 163015383541](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52675094152/job/163015383541)
passed all 389 tests with no failures, errors or skips.
[Surefire 18209263444](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52675094152/artifacts/18209263444)
confirms all 64 MatchingJobsIntegrationTest cases including the strengthened
fallback test, unchanged off answers, later pages and the timing test.
Catalog parity, unsafe grant refusals, migrations, API login isolation,
JAR checks and source formatting passed.

| MA-13 ms | Off, in order | On, in order | Fastest on − fastest off | Limit |
|---|---|---|---:|---:|
| d915112c | 478, 467, 469, 452, 469, 457 | 483, 487, 485, 492, 524, 504 | 483 − 452 = 31 | ≤29.018426 |
| 0a564b6d | 500, 476, 482, 472, 456, 479 | 492, 492, 508, 497, 513, 476 | 476 − 456 = 20 | ≤28.733892 |

The same warmup per mode and six alternating samples per mode gave
8.733892 ms headroom. The fastest enabled page was 7 ms faster and the
unchanged off path measured 4 ms slower. The 11 ms difference between
runs is not an isolated measurement of the optimization. The new reference
sums were 50.536899, 50.909266, 50.591601, 50.504007 and 50.333097 ms.
Median 50.536899 divided by 43.969765 gave factor 1.1493556765654762.

| Other API checks, ms | d915112c | 0a564b6d | Final limit |
|---|---:|---:|---:|
| Ready 100k median | 1628 | 1578 | ≤2302.430 and <3453.644 |
| Ordinary 100k, 17 boards | 2991 | 2938.5 | <3467.398 |
| Ordinary 100k, 2065 boards | 3210.5 | 3203 | <3442.744 |
| Ordinary / ready 20k | 514 / 307 | 507 / 293 | each <923.518 |
| Meaning | +17 | +26 | <115.223 |
| Combined | +32 | +49 | ≤61.8 |
| Judge page 1 / 16 | −2 / 0 | +9 / +1 | each ≤22.974 |

The factor-one control took 18 ms. The delayed page was rejected at
828 ms. Memory checks passed at 9.7 MB loaded, 14.07 MB after replacements,
34.00 MB with reload and 64 lists and 33.99 MB for combined scoring.

| Connected browser job on 0a564b6d | Passed | Skipped |
|---|---:|---:|
| [Development mobile](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52675094152/job/163015383178) | 135 | 36 |
| [Development desktop](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52675094152/job/163015383466) | 143 | 28 |
| [Production mobile](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52675094152/job/163015383471) | 114 | 8 |
| [Production desktop](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52675094152/job/163015383563) | 118 | 4 |

All four passed with the same counts as d915112c. All 16 LJ-11 log
observations showed two matches in light and dark themes, at both widths.
The label advanced from four to five days at 18:30 UTC (IST midnight).

[Ordered browser 163019109781](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52675094152/job/163019109781)
passed fixture retry 3/3, cold homepage 1/1, tracker 14/14 and admin
gallery 1/1. Catalog refresh and both jobs-down runs passed (10 passed,
2 skipped each). Both outage setups passed. Stopped API checks passed
4/4 development and 6/6 production. The counts match d915112c.
Verified [merged reports](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52675094152/artifacts/18210287644),
[last checked](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52675094152/artifacts/18210146687),
[For you](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52675094152/artifacts/18210346359),
[tracker](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52675094152/artifacts/18209961943)
and [admin gallery](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52675094152/artifacts/18210606572)
uploads.

#### Where the extra work occurs

- Both modes use the ordinary published view, one full visible maximum-ID
  window, the same publication keys and a fresh ranking. MA-12 points are
  off. With labels off, the reader uses `subdomains` directly. PostgreSQL
  can drop the view's unique left join for the unused prediction column.
  With labels on, the view must also supply `role_labels`. The Backend
  search admits Full stack as a near match. The old SQL needed both arrays
  above the window, with `COALESCE(role_labels,subdomains)` in the projection
  and both branches of the role predicate. SQL can short-circuit the second
  branch. A field restriction adds two more references.
- JDBC already receives one effective array in either mode. `CandidateArrays`
  compares its complete encoding per column and reuses adjacent decodes.
  `RankingScorer` reuses the role component for equal adjacent labels,
  seniority, confidence and near-mode flag. The timing rows repeat those
  inputs. Java still builds each opening and ranks each job. On the returned
  cards, labels also determine fields and near-match reasons. The existing
  assertions check all 20 scores are ten points lower with Full stack.
- [Baseline Surefire 18208127790](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52672521139/artifacts/18208127790)
  includes a 100k ordinary plan in `publication-transfer.txt`. The mixed
  window used 20,990 kB of disk. Its two service samples spent 2535.343
  and 2536.879 ms in statement execution, followed by 696.710 and 612.324 ms
  through fetch and ranking. These are different workloads. The 20k role
  log only separates Java and SQL for the independent calibration loops.
  It cannot establish a 20k spill, an exclusive Java time or how many of
  the 31 ms came from the join, window, scoring or runner variation.

`MatchingJobsRead.ordinaryCandidates` now projects one effective array
below the window when the scorer requests roles, including combined scoring.
`OFFSET 0` keeps the projection separate so the filter and scorer can reuse
it. Only that array is needed above the projection. The prediction join
and null fallback stay in place. The off and ready queries, bound arguments,
visibility, source confirmation, evidence order, lookahead, pagination,
scorer and grants are unchanged. No fixture or timing code changed.

`rolesControlEligibilityCreditsCardsAndAllJobsWithRuleFallback` now captures
the actual ranking statement and checks one scan, one prediction reference
and use of the same array for scoring and eligibility. It retains the
existing assertions for missing rows, null predictions, near and mixed
roles, percentages, field filters and cards.

#### Workflow scope and verification

Only the API task workflow matched the two Java paths. The crawler task
filters cover `crawler/`, `data/` and its two workflow files. The standalone
web task filters cover `web/` and its two workflow files.
`git diff --exit-code d915112c 0a564b6d -- crawler data web .github/workflows`
was empty. `git ls-tree` confirmed identical trees for crawler
(`39e7fa77158e5d0ec1928779258d029477466015`), data
(`af67bf26415e62fd63d74f807d72f7c293ca0483`), web
(`0a87d4f10d7bf945c5013570899ae0f167b3624f`) and workflows
(`36e3a40a73d23ef22b52d7d3905208a43c576178`).
[Crawler 52672521103](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52672521103)
passed all seven jobs and [web 52672521133](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52672521133)
passed preview and release-gate-probe on d915112c. Both landing jobs were
branch-specific skips. Neither workflow ran on the new code SHA.

Used `gh run view`, `gh api` for job logs and artifacts, and
`gh run watch 52675094152 --interval 30 --exit-status`. Actions ran
`mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify`
and the five browser jobs. No local builds or tests, live access, rerun,
PR, main merge or release.

### Baseline on d915112c

2026-12-30 · Owner approved ≤2000 ms × machine factor for the four-sample
ready 100k median. The previous 1500 ms threshold fell inside the reported
1014–1674 ms range over ten runs. The independent MA-9 check remains
strictly below 3000 ms × factor. All other limits, samples and calibration
are unchanged. SPEC contains no separate ready threshold. Merged main
0e038293 with its parallel workflows unchanged. The only conflict was in
TRACEABILITY and both entries were retained.

**Original MA-13 failure on d915112ca0bcb9d21bc44e9a3478c8095977e821.**
[API 52672521139, core 163006959786](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52672521139/job/163006959786)
failed API suites and fresh schema migrations. [Surefire 18208127790](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52672521139/artifacts/18208127790)
had 389 tests with one failure, zero errors and zero skips.
MatchingJobsIntegrationTest.meaningStaysWithinItsLimitsForTwentyThousandJobs
failed verifySearchBudgets for role labels. Off 478, 467, 469, 452, 469,
457 ms and on 483, 487, 485, 492, 524, 504 ms. Fastest on minus fastest
off was 483 − 452 = 31 ms. Reference sums were 51.037334, 50.938870,
51.335748, 51.012978 and 51.063482 ms. The median divided by 43.969765
gave 1.160737. The unchanged 25 ms × factor allowed 29.018426 ms.
The excess was 1.981574 ms. Two previous candidate runs measured
+12 and +14 ms. The samples alone cannot identify a cause. No rerun
or change to role scoring, limits, reference or sample selection.

Ready 100k took 1909, 1682, 1542 and 1574 ms. Median 1628 ms passed
both ≤2320.985 ms and <3481.477 ms (reference 51.026576 ms, factor
1.160492). Ordinary medians 2991 and 3210.5 passed <3506.341 and
<3463.317. Ordinary and ready 20k took 514 and 307 against <928.157.
Meaning +17, combined +32 (522 to 554 against ≤62.64), judge −2 and
0 passed. Memory passed at 9.7 then 14.08 MB, reload 33.85 and
combined 33.90 MB. The factor-one control took 23 ms and the delayed
832 ms page was rejected.

[Crawler 52672521103](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52672521103)
passed all seven jobs including both store partitions. [Samples 163006959311](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52672521103/job/163006959311)
passed ReextractWithVectors in 5.54 s. At 30k / 100k the committed file
times in ms were 048 822.481 / 2299.812, 049 6.510 / 5.484 and 050
1.257 / 1.322. The 048 simultaneous exclusive lock observations spanned
819.455 / 2296.152 ms. The 049 spans were 5.565 / 2.549 ms. No jobs
relation lock was observed for 050. See the earlier fixture method below.
[Web 52672521133](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52672521133)
passed preview and release-gate-probe. Standalone preview showed 89
passes and 253 skips, then 4 and 1 passes. Separate branch-only landing
galleries were inapplicable.

### Parallel connected browser evidence

| Job | Passed | Skipped |
|---|---:|---:|
| [Development mobile](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52672521139/job/163006959879) | 135 | 36 |
| [Development desktop](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52672521139/job/163006959805) | 143 | 28 |
| [Production mobile](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52672521139/job/163006959875) | 114 | 8 |
| [Production desktop](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52672521139/job/163006959452) | 118 | 4 |

All four jobs passed. Counts match the earlier connected totals of
278/64 and 232/12. Despite the production step name the runs include
skips. The specs include conditions for offline, cold catalog and
desktop-only cases. All four job logs include last-checked and shared
preview and all 16 LJ-11 clock/theme observations. Both themes at 360
and 1280 px showed two matches before and after IST midnight. At
2026-12-30T18:29:59.999Z the label was “Last checked 4 days ago”.
At 18:30:00.000Z it was “Last checked 5 days ago”.

[Ordered browser job 163010112608](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52672521139/job/163010112608)
passed independently of core. Fixture retry 3/3, cold homepage 1/1,
tracker 14/14, admin gallery 1/1, jobs-down development and production
each 10 passed and 2 skipped, two outage setups passed and stopped
API development / production passed 4 and 6. No browser failures.
Confirmed uploads of [merged reports](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52672521139/artifacts/18207664922),
[last checked](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52672521139/artifacts/18209666073),
[For you](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52672521139/artifacts/18208138858),
[tracker](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52672521139/artifacts/18209400797)
and [admin gallery](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52672521139/artifacts/18208183551).

Only Actions built and tested. Watched numeric IDs 52672521139,
52672521103 and 52672521133 with gh run watch. Checked individual job
logs and conclusions using gh api and gh run view. No release.

### Prior integration attempt

2026-12-30 · Release integration from 2179062f. Main b41b77d8 merged in
e12d89a1 and audited 34a3644c in 1f52e4af. Both merges were clean. Staff
crawl progress, the lookup fix and 050 are included. No workflow changes.

MA-14 now uses the greater of 40 ms × machine factor and 12% of fastest
off. The percentage already reflects the machine. Keep one warm pair, six
alternating pairs, fastest on minus fastest off, inclusive comparison, the
1.5 refusal and every other budget unchanged. At factor 1.25 the numeric
tests allow 50 ms on a 400 ms page and 60 ms on a 500 ms page, reject
51 and 61 respectively, and check 61.8 ms at 515. The prior 57 ms excess
would fit the approved rule. This does not reclassify the earlier run.

Red 8d74c76fdeaa02612d4096fce0bbfa0634b390d3 · API 52668540671 accounts
162993887042, Surefire 18207690485. One failure in 388 tests. At factor
1.25 and 500 ms off the old calculation returned 50 instead of 60.
662522d1 implements the new rule. The verbose crawler samples now measure
048–050 under the restricted fixture owner at 30k and 100k.

**Release blocked at 83675f09eb47437e35a1a3fdbe66abb436f08a4f.**
[API 52669855018, accounts 162998222207](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52669855018/job/162998222207)
failed API suites and fresh schema migrations. [Surefire 18207821728](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52669855018/artifacts/18207821728)
reports 389 tests, one failure, no errors or skips. Only
broadReadyPublicationBudget missed. The 100k ready times 1748, 1631,
1447 and 1505 ms gave 1568 ms against ≤1551.461874 ms. Reference totals
45.637561, 45.044590, 44.966519, 45.478276 and 45.741883 ms gave
45.478276 / 43.969765 = 1.034308. The miss was 16.538126 ms. The same
page met the separate <3102.924 ms MA-9 gate. Both ordinary layouts
passed at 2859 / 3034 ms against <3070.343 / <3082.570 ms. Ordinary and
ready 20k pages passed at 532 / 300 ms against <806.175 ms.

MA-14 off 489, 507, 489, 524, 505, 493 and on 524, 524, 535, 543, 545,
548 ms gave +35 ms (7.16%). Factor 1.010766 gave 40.431 ms fixed.
12% of 489 gave 58.68 ms and governed. Meaning +18, roles +12 and
judge +0 / +0 passed. Vector memory 9.6 then 14.02 MB, reload 34.03
and combined 34.06 MB passed. Factor-one delay rejected 829 ms after
a 20 ms control. No other timing rule or machine reference changed.

Against 8d74c76f, ready median rose from 1340.5 to 1568 ms while its
reference rose from 44.195372 to 45.478276 ms. The separate
publication-room-plans.txt diagnostic rose from 932.927 to 1039.206 ms
for ready SQL and from 656.820 to 758.741 ms for evidence keys. Both
used one 100k ready scan and a 22928 kB external merge. These separate
EXPLAIN observations cannot apportion the service delay or establish
a cause. The ready query and its gate are unchanged. No retry, removed
sample, recalibration or product change.

[Web 52669855063](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52669855063)
passed preview and release-gate-probe. Preview reported 89 passed and
253 skipped, then 4 and 1 passed in the additional suites. The API job
skipped connected setup, retry contract, cold homepage, tracker, both
connected suites, admin gallery and outage checks after Maven failed.
No connected browser result is available on this SHA. The previous
browser results below belong to an older commit.
[Ops 52669854993](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52669854993)
passed the safety-net job. [Crawler 52669855121](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52669855121)
passed all six jobs including store 162998222691 and samples 162998222571.
ReextractWithVectors passed in 3.05 s. Both upgrade sizes passed.

Push-triggered Actions only. Watched API 52668540671, API 52669855018,
web 52669855063 and crawler 52669855121 with numeric gh run watch IDs.
Inspected job steps, Surefire XML and verbose sample output with gh run
view and gh api. No workflow, dependency or seed edits. No release.

### Migration timings and blocking windows

[Samples 162998222571](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52669855121/job/162998222571)
on 83675f09, TestCompanyLadderCost/PostingDateUpgrade. Two independent
047 fixtures, one source per job, four boards split evenly, every raw
stamp populated. The restricted crawler owner executed each unchanged
embedded file through execSQL. The test checked legacy output after each
step and replayed a four-row old insert after 050. Of 30,000 / 100,000
jobs, 7,500 / 25,000 retained effective posting dates as expected.

| Jobs | File | SQL to commit ms | Separate marker ms | Simultaneous exclusive locks observed from–to ms after start | Approximate span ms |
|---:|---|---:|---:|---|---:|
| 30,000 | 048 | 448.589 | 0.484 | 1.970–447.380 | 445.410 |
| 30,000 | 049 | 3.059 | 0.187 | 0.459–3.031 | 2.572 |
| 30,000 | 050 | 0.748 | 0.187 | none | — |
| 100,000 | 048 | 1485.628 | 0.475 | 2.195–1484.838 | 1482.643 |
| 100,000 | 049 | 3.808 | 0.171 | 0.580–3.813 | 3.233 |
| 100,000 | 050 | 0.825 | 0.169 | none | — |

One warm committed observation per size, after a separate instrumented
rollback to inspect pg_locks. A second connection sampled granted
AccessExclusiveLock on jobs, job_sources and publication_candidates.
Times mark receipt of first and last peak observations. Sampling and reply
latency explain the 0.005 ms overshoot on 049. Exact acquisition and
release instants are unknown. The committed SQL time bounds lock holding
within that transaction. Marker time excludes the runner's version lookup.
The Actions PostgreSQL 18 service disables fsync, synchronous_commit and
full_page_writes. These figures exclude fixture creation, pool setup,
SyncSkills, competing writers and production storage latency.

- **048** holds AccessExclusiveLock on jobs.jobs and jobs.job_sources
  through commit, blocking reads and writes, plus exclusive locks on new
  history, creation, companion, sequence and undo objects. The pre-rollback
  snapshot also shows ShareRowExclusiveLock on companies (blocks writes),
  both altered tables and history tables, RowExclusiveLock on both legacy
  snapshots, RowShareLock on both altered tables, ShareLock for index
  creation and AccessShareLock on read dependencies. For secondary locks
  only the file duration is an upper bound. See the sample job for the
  relation list. The 2 s lock_timeout limits waits, not total runtime.
- **049** holds AccessExclusiveLock on publication_candidates until commit,
  blocking users of that view. AccessShareLock on boards, job_sources,
  jobs, last_checked_backfill, publication_holds and published_jobs_facts.
  Same 2 s acquisition timeout.
- **050** holds no jobs relation locks at the pre-rollback snapshot and
  the observer saw no exclusive lock on the three targets. Function
  replacement modifies the pg_proc catalog tuple. Transient catalog locks
  were not individually timed. No projection rebuild or trigger advisory
  lock during installation. All three ledger inserts are separate
  RowExclusiveLock writes on schema_migrations after the DDL commits.

### Upgrade and rollback for the combined candidate

Start with released 047. Pause ingestion, publication recovery and digest
delivery during the change. Preserve a restorable pre-change backup and
the definitions, owners and grants of jobs.publication_candidates and
jobs.refresh_matching(). Drain long transactions before the normal crawler
migration runner. Its file transaction and subsequent version insert are
separate. A failed file rolls back that file only. After a marker failure
the objects are already active. Keep writers paused, inspect the actual
objects and ledger, then retry the same unrecorded version. Never delete
markers or assume editing a recorded file will replay it.

| Step | What changes | Way back after commit |
|---|---|---|
| 048 | Nullable facts on jobs and sources, legacy snapshots, identity guards, creation history, companion and undo objects. Grant staged API access before switching readers. | Roll back compatible Worker and API together. Keep the additive schema, evidence and triggers. Drain new readers before withdrawing companion grants. Keep date-dependent delivery paused on raw readers. Batch undo only reverses eligible unchanged recovery writes. A physical return to 047 requires an isolated pre-change restore and reconciliation of later writes. |
| 049 | Replaces the private publication_candidates view in place. Broad scans opt in by transaction setting. | Roll back the opting-in reader and drain its transactions to resume keyed reads. To restore the physical definition, use a reviewed forward change as owner with the saved 040 CREATE OR REPLACE VIEW, preserving identity and grants. Recheck ordering, visibility and plans. The old mixed-board path can time out. Leave 048 intact. |
| 050 | Replaces the body of refresh_matching() and tightens access without rebuilding the projection. | As owner restore only the saved 043 CREATE OR REPLACE FUNCTION definition. Keep the triggers and ledger. Verify SECURITY DEFINER, search path, owner and ACLs, run the matching consistency check and watch for the old slow inserts. To return to recorded 050 explicitly reinstall its file as owner. Never replay all of 043. |

048 re-entry skips the historical snapshot once capture is installed.
TestCutoverMigration and TestCutoverWriterBetweenFileAndMarker cover
failed DDL and post-commit writes. ConfirmationProbe switches 040 and
049 on the fixture and checks identity and grants. TestMatchingLookupUpgrade
interrupts the 050 marker, repeats migration, restores the prior body,
checks a company write, aborts DDL and reinstalls 050. No live downgrade
or backup restore was performed.

**Legacy crawler.** The 047 explicit-column SQL still inserts and updates
jobs, sources and the UTC search day. It omits date_fact. Raw stamps remain
visible through legacy projections. A changed stamp or identity clears
inherited evidence, and the triggers maintain separate historical evidence.
For the four-source fixture, only genuine Ashby publication remains eligible.
Greenhouse edits, ambiguous career JSON and Workday fallback clocks display
first seen in the new reader, with no effective posting, freshness, newness
or posted-within eligibility. A legacy reader can still present edits as
postings. Use coordinated versions. Evidence covers SQL replay, including
source-only updates, changed content, new inserts, marker interruption and
repeat migration. It does not establish safe concurrent mixed binaries.

### Previous timing gate

**Stopped at MA-14 on a803e32cd15c12cf755634db5627b9664bbf27f9.**
[API 52660247559, accounts 162966490215](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52660247559/job/162966490215)
failed API suites and fresh schema migrations. [Surefire 18204690323](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52660247559/artifacts/18204690323)
has 387 tests, one failure, no errors or skips. The connected Worker and
production Worker checks were skipped by the workflow.
[Web 52660247600](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52660247600)
passed preview and release-gate-probe. [Crawler 52660247569](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52660247569)
passed all six jobs including store 162966490165. Sample 162966490151
passed TestCompanyLadderCost/ReextractWithVectors in 7.35 s. No workaround.

The independent reference accounts for the broad page misses on this
runner. It does not cover the full MA-14 increment in
`meaningStaysWithinItsLimitsForTwentyThousandJobs`. Off took
522, 515, 533, 536, 573, 568 ms. On took 576, 572, 584, 592, 610, 589 ms.
Fastest on minus fastest off = 572 − 515 = 57 ms. Four of six paired
differences also exceed 50.659 ms. The refresh runs outside the timer.
The measured increment is in the combined page path. These measurements
cannot isolate SQL, transfer, Java scoring or transient contention within it.
No new baseline, changed statistic, product fix or rerun. A fully green
commit and both connected checks remain open.

| Gate | Raw ms (median, single or fastest difference) | Reference ms | Factor | Limit ms (rounded here only) |
|---|---:|---:|---:|---:|
| Ready 100k | 1674 | 56.219694 | 1.27860 | ≤1917.898 and <3835.797 |
| Ordinary 100k, 17 | 3137 | 56.238191 | 1.27902 | <3837.059 |
| Ordinary 100k, 2065 | 3434 | 56.231364 | 1.27886 | <3836.593 |
| Ordinary / ready 20k | 554 / 324 | 55.902264 | 1.27138 | <1017.104 |
| Meaning | +16 | 55.855532 | 1.27032 | <127.032 |
| Roles | +14 | 55.691708 | 1.26659 | ≤31.665 |
| Combined | +57 | 55.686448 | 1.26647 | ≤50.659 |
| Judge pages 1 / 16 | +5 / 0 | 55.807680 | 1.26923 | ≤25.385 |

Factor-one control 18 ms, delayed 827 ms rejected. Memory passed unchanged
at 9.7 MB initially, 14.08 after replacements, 33.99 and 34.07 with reload
and snapshots, 11.3 at the end. The web and crawler documentation updates
triggered the independent path filters. No product, workflow, dependency,
migration or seed edits.

2026-12-30 · Search timing calibration, MA-9 and MA-12 through MA-15.
Started at 8458a83c. Build and test only via push-triggered Actions.
Use `gh run watch <numeric ID> --interval 30 --exit-status` and the API
Surefire artifact, especially `TEST-tech.naukri247.accounts.MatchingJobsIntegrationTest.xml`.
No reruns. The job uses `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify`.

### Calibration

Before results, bb8a067e fixed the rule as the median of the first three
complete sets of group medians, including failing suites. Each group warms
twice and takes the middle of five elapsed sums in ms. Java runs 12 million
dependent rotate/multiply steps with a volatile sink. PostgreSQL sums squares
of 1 through 200000 from pg_catalog.generate_series and the test verifies
the answer. Neither input depends on a job, view, application function or
product code. The XML prints each Java time, SQL time and sum.

| API run | Ready 100k | Ordinary 17 | Ordinary 2065 | 20k | Meaning | Roles | Combined | Judge | Median ms |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| [52656316510](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52656316510) | 43.874729 | 43.940291 | 43.999239 | 44.336140 | 43.568991 | 44.161752 | 43.926548 | 44.089735 | 43.969765 |
| [52657584215](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52657584215) | 30.148509 | 30.149076 | 30.813898 | 30.226437 | 30.292358 | 30.521314 | 30.158244 | 30.137770 | 30.1923405 |
| [52658674185](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52658674185) | 52.218473 | 51.809880 | 52.344090 | 52.166935 | 51.621990 | 51.899174 | 52.102981 | 52.755322 | 52.134958 |

Normal = 43.969765 ms. Scale only time limits by max(1, measured/normal).
Above 1.5 fail as too slow to judge and print the capped limit. Keep
<800, <3000, ≤1500 and the original fastest deltas <100, ≤25, ≤40 and
≤20 on both judge pages at factor one. No heap or allocation changes.
The first run would still miss ready and combined at this baseline.
The third would pass the four timing comparisons. Neither was rerun.

- Red bb8a067e6f585441c19b6d40c3d303664b1cc04c, accounts 162953517070,
  Surefire 18201624060. Both SearchTimingTest cases failed on a fixed
  factor of one and no rejection. Ready 1631.5 ms and combined +44 missed.
- f35d651c73e64d2997de76a35f85622b850319a1, accounts 162957665581,
  Surefire 18201434273. All 64 matching and three arithmetic tests passed.
  A control took 17 ms. SqlGate held the candidate query for 810 ms and
  the 825 ms page failed the strict 800 ms gate as expected. The next push
  canceled the workflow after artifact collection. The temporary comparison
  had one formatting difference and was removed after measurement.
- 2a2138cdf32e912806c04f464e8dea7e4bab0db6, accounts 162961378326,
  Surefire 18203810956. At factor one all four misses surfaced together.
  Ready 1666, ordinary 3086.5 and 3327, combined +42. Both judge pages
  still ran. Control 19 and delayed 827 ms. Scaling enabled in a803e32c.

The first two independent reference medians differ by 1.46×. Ready search
differed by 1.59× (1631.5 vs 1029), ordinary by 1.49× (2945.5 vs 1979)
and mixed by 1.46× (3172.5 vs 2167.5). This supports a substantial runner
effect. The historical runs have no independent reference and cannot be
retrospectively certified.

### Date cost on the same runner

API 52657584215, 100k jobs and 17 boards. See the temporary test probe
in f35d651c. One warm pair per path, four pairs reversing order each
round. ConfirmationProbe selected main cbcfadb1's 040 confirmation
definition or the installed 049. Main used listed_at without the 048
companion in the ranking scan. The branch used its actual date keys.
The same service scored and returned 20 cards from 100000 positions
each time. Ordinary kept the high-ID window for the branch reader.
This estimates ranking and view cost with shared Java and card code.
It does not compare two complete API binaries. No limit uses this result.

| Search | Main ms | Branch ms | Main median | Branch median | Difference |
|---|---|---|---:|---:|---:|
| Ready | 414, 386, 399, 393 | 1056, 1068, 1070, 1071 | 396 | 1069 | +673 |
| Ordinary | 1539, 1551, 1562, 1551 | 2082, 2061, 2061, 2106 | 1551 | 2071.5 | +520.5 |

### Previous release attempt

2026-12-30 · Crawler release candidate `c882066132e2adb0dc65a6d9bbfe49c4aa869ea7`.
**API timing blocked.** The merge `b4fef3261165ad698913c95de3a68869350af06d`
has first parent 105514df (new regression tests on 5536aa9d) and second
parent `cbcfadb115ad472ddcdef0d5b739e72d103f374a`. Verified RulesVersion 7,
both parents' traceability lines, unchanged inherited tests and no migration
diff. No change to limits, workflows, dependencies or seed data.

- [Web 52653447686](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52653447686)
  passed preview and release-gate probe. The new web unit test for point 2
  verified a later check leaves the location, timestamp, fact and posting
  label intact. This change also triggers the API and web path filters.
- [API 52653447766, accounts 162944105305](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52653447766/job/162944105305)
  failed API suites and fresh schema migrations. Maven ran 383 tests, two
  failures, zero errors or skips. MatchingJobsIntegrationTest failed
  broadReadyPublicationBudget at measureBroadReady:1774 and
  meaningStaysWithinItsLimitsForTwentyThousandJobs at measureCombinedPages:3995.
  Connected browser stages skipped. No API code changed and no timing
  workaround or rerun was attempted.
- [Crawler 52653447673](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52653447673)
  [crawl 162944177648](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52653447673/job/162944177648)
  passed in 268.284 s. Sample ReextractWithVectors passed in 3.65 s.
  [Store 162944177780](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52653447673/job/162944177780)
  passed in 827.903 s. All six jobs passed. TestCandidateWarmPlacesAndDates
  kept the worldwide job and excluded the UK-only job despite a stored
  worldwide scope. Both source and canonical dates and original place text
  survived. The unchanged jobs needed zero detail calls and all 40 slots
  remained available to new links. The full store job did not time out.
  Migration 050 and the slow-insert fix remain separate.

### Release measurements

All service times in ms. [Final API artifact 18200038412](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52653447766/artifacts/18200038412)
and [merge artifact 18201120151](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52652421979/artifacts/18201120151).
The earlier artifact was available before cancellation. Its individual results
do not constitute a green workflow.

| Workload | Merge b4fef326 | Final c8820661 | Final assessment |
|---|---|---|---|
| 20k ordinary / ready pages | 340 / 186 | 539 / 298 | Both <800 |
| 20k ordinary / ready candidate read | 272 / 127 | 452 / 217 | Diagnostic |
| Ready 100k | 1266, 1041, 986, 922 | 1969, 1704, 1515, 1571 | 1637.5 median, exceeds ≤1500 by 137.5 |
| Ordinary 100k, 17 boards | 1944, 1915, 1888, 1858 | 3081, 3002, 3035, 3081 | 3058 median, misses <3000 |
| Ordinary 100k, 2065 boards | 2046, 2089, 2042, 2093 | 3237, 3227, 3238, 3225 | 3232 median, misses <3000 |
| Ready 100005 eligible | 801 | 1332 | 100000 ranked |
| MA-14 off | 330, 340, 342, 353, 350, 337 | 520, 569, 515, 524, 543, 517 | Minimum 515 |
| MA-14 on | 362, 381, 373, 395, 382, 373 | 614, 588, 566, 572, 562, 561 | Minimum 561 |
| MA-14 extra | +32 | +46 | Exceeds ≤40 by 6 |

Both artifacts show 100000 matching positions on each layout, plus four
matching full-card and cursor chains. Merge medians for ready, ordinary
17 and ordinary 2065 were 1013.5, 1901.5 and 2067.5 ms. The two runs used
identical matching code. Timing variation alone does not establish a cause.

### Release integration details

2026-12-30 · Release integration starts at 5536aa9d with cbcfadb1 pinned.
Tests first for original places and dates on a warm list, all 40 slots,
optional and mandatory detail resets, per-job missing pages and a reset
on page two of a list. The earlier verification below predates this merge.

[Regression 52651205561, crawl 162936643110](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52651205561/job/162936643110)
at `105514dfbfe1109e0c94b2870d0415e2c5ce45b4` failed before the release merge.
TestCandidateLaterListRetryBudget saw list counts 1/1, zero applies and
zero saved jobs. TestCandidateDetailTransport saw one list and one detail
in both modes without a transport diagnostic. Required links failed and
optional cards applied once. Store was still running at integration.
Merged with the existing shared DetailBudget and separate transport counter.
Complete list pagination before charging detail slots. Preserve original
locations in both restoration paths and classify required and optional
job transport failures. Added a matching web test for point 2 to verify
location and publication on reconfirmation. [Crawler 52652422026, crawl 162940789317](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52652422026/job/162940789317)
at `b4fef3261165ad698913c95de3a68869350af06d` failed only
TestCareerCardRequestTimeouts/twice=false at careerpage_test.go:273.
One list, three details and a successful board printed detail_issue=timeout
after a single optional timeout. Preserve the structured detail observation
and leave the board-line timeout to the existing two-timeout stop.
The new warm-card test also checks the unchanged timestamp itself.
GitHub canceled all three merge workflows after the diagnostic fix was pushed,
including API 52652421979 and web 52652422023. The earlier test-first run
was also canceled after its crawl failure was recorded.

The synthetic second-page reset must yield two reads per list page, one
deferral, one retry, one recovery, one apply and exactly one read for each
of 40 dated details. A required detail reset fails the board once. An optional
card reset preserves the list. Both record connection as a detail issue
without deferral. Missing files, HTTP 404 and 410 leave the other job intact.

Local checks used Git, source inspection and Actions evidence only. All builds
and tests ran in the push workflows. No PR, merge to main or deployment.

```sh
git merge --no-ff --no-commit cbcfadb1
git push origin HEAD:refs/heads/task/posting-dates-candidate
gh run watch 52651205561 --interval 25 --exit-status
gh run watch 52652422026 --interval 40 --exit-status
gh run watch 52652421979 --interval 40 --exit-status
gh run watch 52652422023 --interval 40 --exit-status
gh run watch 52653447673 --interval 40 --exit-status
gh run watch 52653447766 --interval 40 --exit-status
gh run watch 52653447686 --interval 40 --exit-status
git diff --check 5536aa9d HEAD
```

## Previous date-only candidate

2026-12-30 · Combined tests at `57546685dfdc0d3e4c32e682bf049118c0012cfc`.
**All three workflows passed on this SHA.** This report update is documentation only.

| Workflow | Evidence |
|---|---|
| [Crawler 52645105597](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52645105597) | All six jobs passed. [Store 162916406600](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52645105597/job/162916406600) passed in 698.459 s. Sample ReextractWithVectors passed in 7.17 s. |
| [API 52645106552](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52645106552) | [Accounts 162916275249](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52645106552/job/162916275249) passed every workflow step. Maven reported 383 + 2 passed with no skips. |
| [Web 52645105683](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52645105683) | Preview and release-gate probe passed. Both landing-specific jobs skipped. Standalone browser 89 passed, 253 skipped. Fallback 4 and performance 1 passed. |

Store ran the complete package with the original 25-minute race command.
TestSharedPreviewCutover and TestSharedPreviewEqualEdits (both keys) now
pass the version and both 11-row history assertions, reviewed apply, undo
and final restored review. Store is nonverbose on success. The same suite
covers the 047→048→049 upgrade, repeated migration, rollback boundaries,
grants and Freshteam and Zoho batch undo described below.

### Connected browser evidence

| API workflow suite | Passed | Skipped |
|---|---:|---:|
| Cold homepage / production tracker | 1 / 14 | 0 / 0 |
| Connected development | 278 | 64 |
| Connected production | 232 | 12 |
| Admin gallery | 1 | 0 |
| Jobs unavailable, development / production | 10 / 10 | 2 / 2 |
| Stopped API, development / production | 4 / 6 | 0 / 0 |

The production step name says no skipped tests. Playwright actually reported
12 skips, matching the prior [midnight report](posting-dates-midnight.md).
The LJ-11 For you test ran in development and production at mobile-360 and
desktop-1280. Across light and dark themes all 16 clock/theme observations
reported two matches. At 2026-12-30T18:29:59.999Z the label read “Last checked
4 days ago” and at 18:30:00.000Z it read “Last checked 5 days ago”. The
unchecked role stayed absent. The same two source clocks were asserted.

No product, migration, seed, dependency, workflow or budget changes. Slow
inserts remain separate. No Actions reruns. The first follow-up and final
pushes used the task workflow filters. Watches used numeric IDs as follows.

```sh
git push origin HEAD:refs/heads/task/posting-dates-candidate
gh run watch 52643801394 --interval 35 --exit-status
gh run watch 52643801376 --interval 35 --exit-status
gh run watch 52643801374 --interval 35 --exit-status
git push origin HEAD:refs/heads/task/posting-dates-candidate
gh run watch 52645105597 --interval 40 --exit-status
gh run watch 52645106552 --interval 40 --exit-status
gh run watch 52645105683 --interval 40 --exit-status
gh run list -b task/posting-dates-candidate --commit "$(git rev-parse 57546685)" --json databaseId,workflowName,status,headSha,conclusion
git diff --check b37955fe
```

### Final fixture measurements

[API 52645106552, Surefire artifact 18196658131](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52645106552/artifacts/18196658131)
records 383 tests with zero failures, errors or skips. Small fixture parity
and the separate Workday attachment check passed. The newer raw timestamp
initially ranked first. After attachment it returned first_seen, null
posting and no notification eligibility, behind the older proven posting.
Both board layouts matched 100,000 ID/confirmation pairs and every one of
100,000 positions in the original sequence. No sorting was added. Four
mixed card and cursor chains matched the ready control with the 040 view.
Same-backend keyed reads held after both commit and rollback.

| Service (ms) | Samples in run order | Median or single | Target |
|---|---|---:|---|
| Ordinary 20k | 379 | 379 | <800 |
| Ready 20k | 201 | 201 | <800 |
| Ordinary 100k, 17 boards | 2063, 2055, 2073, 2011 | 2059 | <3000 |
| Ordinary 100k, 2065 boards | 2228, 2226, 2145, 2189 | 2207.5 | <3000 |
| Ready 100k | 1294, 1071, 1031, 992 | 1051 | median ≤1500 |
| Ready 100005 eligible | 884 | 884 | exactly 100000 ranked |

20,029-row fixture in ms · projection 54, candidate off/on 297/143, seek
11, browse 338. Broad installed ID collection took 2184/2129 for 17/2065
boards. SQL control 104.379, ready 728.573, evidence keys 514.740, companion
233.179, ready with nested loops allowed 802.888. One and twenty IDs took
0.359 and 0.686 with no sequential source scan. The column-only publication
grant, original matching grant and missing-companion checks all passed.

| Boards and view | Candidate ms | Point median of 5 | Range median of 5 | Changing keys median of 5 | Range with companion ms |
|---|---:|---:|---:|---:|---:|
| 17, 040 | 2234.041 | 0.099 | 0.314 | 0.376 | 4141.916 |
| 17, 049 | 1834.532 | 0.105 | 0.325 | 0.385 | 4088.943 |
| 2065, 040 | 12393.396 | 0.093 | 0.286 | 0.334 | 4011.275 |
| 2065, 049 | 1857.133 | 0.101 | 0.309 | 0.358 | 3988.305 |

The joined range diagnostic took about four seconds with both definitions.
It includes separate companion work and has no standalone service gate.
The shorter keyed queries and end-to-end page timings above are separate.

| Gate | Off ms | On ms | Fastest delta | Limit ms |
|---|---|---|---:|---:|
| MA-12 meaning | 315,318,327,327,341,354 | 324,333,335,338,341,350 | +9 | <100 |
| MA-13 role labels | 325,331,332,331,314,328 | 353,337,359,346,340,336 | +22 | ≤25 |
| MA-14 combined | 357,359,359,380,363,379 | 386,381,398,404,408,393 | +24 | ≤40 |
| MA-15 judge page 1 | 409,380,375,391,384,382 | 383,416,384,387,397,375 | 0 | ≤20 |
| MA-15 judge page 16 | 13,14,12,14,16,13 | 14,13,13,14,13,13 | +1 | ≤20 |

Background pages took 413,422,401,537,396,402 ms. Vectors and table held
9.7 MB, then 14.08 after replacements (≤15). Reload and 64 lists took
33.99 MB, combined scoring 34.01 (≤35). Final retained 11.7 MB (<25).
No scoring or timing limits changed. Timing varied across runners, so
these passes do not establish a speedup from the fixture updates.

### First fixture correction

2026-12-30 · Test-only follow-up from b37955fe. The two failures below
reproduce the outdated fixture assumptions. First follow-up SHA
`e454188997dc4dc0386ed478da2336134ed44148` passed web 52643801374.
[API 52643801376, accounts 162911868593](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52643801376/job/162911868593)
failed two timing gates (383 tests, 2 failures, 0 errors). [Artifact 18197695007](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52643801376/artifacts/18197695007)
shows ordinaryConfirmationParity passed including the Workday demotion.
Ready 2057, 1770, 1559, 1554 ms gave 1664.5 median against ≤1500 at
measureBroadReady:1773, preventing the 2,065-board comparison. Ordinary
3145, 3012, 2994, 3010 gave 3011 median. MA-14 at measureCombinedPages:3993
was +42 against ≤40 (off 517,530,516,523,557,538 and on 558,559,595,566,584,580).
MA-12/13/15 deltas +17/+17/+1/0 passed. Connected tests skipped.
GitHub canceled crawler 52643801394 on the next test push during store and samples.

Group the unchanged ready assertion and full comparison with assertAll to
retain both results on a timing failure. Separate the migration and history
diagnostics and record the verified connected result per theme and clock.
See final measurements above.
The shared studies now accept max(version) >= 048 with the original historical
checks intact. The small and broad fixtures give dated synthetic jobs explicit
jsonld.datePosted instants with India dates. Generated broad rows use their
insert clock for discovery so the newest instants cannot postdate discovery.
Both layouts still compare every position directly. A separate case checks
the newer legacy stamp on 100001 first, then its demotion behind 100003
after a bare Workday link. The connected browser checks the two returned
matches as well as the two displayed cards on both sides of midnight.

### Original candidate

2026-12-30 · Starting at d9387efb (contains b040d921), merged the six
pinned commits with git merge --no-ff in order. Only TRACEABILITY conflicted.
Kept both sections in all four conflicts. All three Actions runs used
`5576cd95b0b907e597666d5e9bd078831a2ad9a1`. The original run was blocked on API ordering and shared preview.
[Web 52640932562](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52640932562)
passed preview and release-gate-probe. Both landing-only jobs skipped by design.
[API 52640932500, accounts 162902265999](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52640932500/job/162902265999)
failed in API suites and fresh schema migrations. The connected browser checks
were skipped. [Crawler 52640932545, store 162902266604](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52640932545/job/162902266604)
failed only the shared studies. Build, crawl, samples, lint and other passed.
The original shared preview expected the highest recorded version to be 048
after Migrate, although this candidate also installs 049.

| Second parent | Merge |
|---|---|
| dbb9af34 | 09461853 |
| 0e9ac6b8 | b4fea175 |
| f5a289f0 | 50a2c2b4 |
| 90d885a4 | bf83e82a |
| 3e2d3e1f | ffca0329 |
| bd99a41f | 7b6f7246 |

## Scope

The additional TestReaderRecovery absolute cases use the existing synthetic
Freshteam instant and Zoho Recruit calendar day. Check a positive batch ID,
both stored facts, public projection, identity, discovery and content, undo
exactly one row, recheck the original NULL dates and preview again before
ordinary recovery. No product edits beyond the merges. Push the whole stack
together so all three task workflow path filters see their changes.

## Original store evidence

Store finished in 736.321 seconds without a timeout. The separate
[samples job 162902266846](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52640932545/job/162902266846)
passed TestCompanyLadderCost in 58.65 seconds including ReextractWithVectors
in 5.70 seconds. No changes to the test, timeout or slow inserts.

Both TestSharedPreviewCutover (3.50 s) and TestSharedPreviewEqualEdits
(7.08 s, both numeric and hexadecimal controls) failed with
`048 captured both histories failed: <nil>`. The common predicate at
shared_preview_test.go:160 requires max(version) = '048' after all
migrations. That conjunct is false with 049 installed. The compound
failure cannot independently establish the history counts or contents.
The 047 setup ran. Later review, stale response, apply and undo assertions
remain unverified on this SHA. The initial run left that predicate intact.

The nonverbose store command completed with only these failures. On that
basis the Freshteam and Zoho Recruit apply/undo paths, cutover checks below,
legacy writer guards and migration inventory passed in the disposable
Actions database. There are no individual success timings for those tests.

## Migration and rollback boundaries

- `TestCutoverMigration` starts at 047 as the restricted crawler. A late
  SQLSTATE 42P13 inside 048 must leave the catalogue, ledger and rows intact.
  Clean migration and a second pass compare original rows, catalogue, version
  ledger and history including xmin. `TestFreshExtractionMigration` checks
  the full ordered inventory through 049. The 049 view replaces the private
  ordinary candidate definition without rewriting stored jobs.
- `TestCutoverInterruptedVersionRecord` interrupts the separate marker
  insert (P0480). The committed 048 objects and triggers are already active.
  Retrying must preserve history. A previously recorded development version
  is skipped, so editing a recorded migration cannot upgrade it.
- `TestCutoverReaders` compares the old view contracts, grants and four
  rows across two passes. Before grants and after transactional rollback it
  expects six reads to fail with 42501. The staged API receives SELECT on
  exactly 14 companion columns and EXECUTE on creation_day_threshold().
  The role proof rejects table-wide reads, writes, grant options, private
  relations, the batch sequence and undo execution. Only one of the four
  synthetic rows should qualify under the staged filter.
- A Worker revert needs a compatible API serving the older copy. Keep ingestion
  and digest delivery paused across incompatible transitions. Legacy reads
  can still treat edits as postings. Application rollback leaves grants,
  timestamps, history, triggers and saved copies in place. Drain readers
  before revoking access. Reverting ordinary SQL stops opting into 049 once
  transactions drain. Restoring the old view requires a forward migration.
  Guarded batch undo only restores unchanged reviewed writes. It cannot
  reverse unrelated legacy writes or downgrade the schema. No live downgrade
  or release was attempted.

## Original API failures and measurements

[Surefire artifact 18195167908](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52640932500/artifacts/18195167908)
on the code SHA above. Maven reported 383 tests, 2 failures, 0 errors and
0 skipped. Both failures were in MatchingJobsIntegrationTest (63 tests).

- `ordinaryConfirmationParity:1501` reached ConfirmationProbe.checkFixtures.
  All 11 IDs matched as a set, all checked values were null. After the first
  four positions the actual order puts 100002, 100001 and 100015 ahead of
  100006 through 100003. Those last four are precisely the Workday additions.
- `broadReadyPublicationBudget:1657 → measureBroadReady:1760 →
  compareOrdinaryPlans:1841` failed ordered ID equality after adding 2,048 boards
  and 98,304 sources. Both layouts matched 100,000 ID/confirmation pairs
  between 040 and installed SQL. All original 100,000 positions matched on
  17 boards. On 2,065 boards the sets still matched but 99,436 positions
  differed, starting at position 565 (expected 198282, actual 199903).
  The comparison reuses the order from before the source additions.
  In 048, capture_legacy_dates revisits bare Workday attachments and
  legacy_job_candidates can assign first_seen to uncorroborated dates.
  This is a plausible interaction with the fixture's assumption of unchanged
  evidence. Neither a product defect nor a fixture-only cause is established.
  No fix, assertion change or rerun.

### Matching and companion reads

All timings in ms. MA-9 uses <800 at 20k and <3000 at 100k.
The ready 100k median also has a separate ≤1500 assertion.

| Workload | Samples | Assessment |
|---|---|---|
| 20,005 eligible, 20k ordinary / ready first page | 360 / 169 | Both below 800 |
| 100k ordinary, 17 boards | 1897, 1861, 1862, 1847 | Median 1861.5, all below 3000 |
| 100k ready | 933, 911, 830, 792 | Median 870.5, both limits met |
| 100k ordinary, 2,065 boards | No service samples | Ordering failure before timing loop |
| 100,005 eligible ready | 791 | Ranked exactly 100,000 |

The 20k projection took 45, candidate reads off/on 293/116, seek 10,
browse 160. At 100k the verification scan took 720 in six statements.
The ready fixture had 100,000 distinct candidates, verified LJ-14 order
and 40 unique slugs over two pages. Four first pages allocated
1,058,051,720 calling-thread bytes for ordinary matching and 1,054,471,976
for ready matching. Standalone
installed candidate reads took 2024 and 2006 on 17 and 2,065 boards.
These exclude service work. The mixed service median remains unknown.

SQL diagnostics from publication-room-plans, keyed and comparison, in ms.
Listed control 103.864, ready 532.343, keys 326.235, companion 199.930,
ready allowing nested loops 684.540. One and twenty IDs took 0.282 and 0.670 respectively. Neither plan
scanned job_sources sequentially.
These are separate measurements with no independent MA-9 page gate.

| Boards and view | Candidate | Point median of 5 | Range median of 5 | Changing keys median of 5 | Range with companion |
|---|---:|---:|---:|---:|---:|
| 17, 040 | 1840.719 | 0.085 | 0.234 | 0.259 | 292.159 |
| 17, 049 | 1702.267 | 0.108 | 0.286 | 0.294 | 297.486 |
| 2065, 040 | 12571.959 | 0.087 | 0.259 | 0.303 | 354.313 |
| 2065, 049 | 1813.922 | 0.104 | 0.280 | 0.333 | 349.947 |

### Scoring at 20k

| Gate | Off ms | On ms | Fastest on minus fastest off | Limit ms |
|---|---|---|---:|---:|
| MA-12 meaning | 328,330,336,337,345,348 | 336,337,338,341,344,360 | +8 | <100 |
| MA-13 role labels | 344,341,333,342,324,333 | 336,338,350,352,354,357 | +12 | ≤25 |
| MA-14 combined | 337,344,336,336,351,342 | 358,365,352,352,362,367 | +16 | ≤40 |
| MA-15 judge page 1 | 357,360,371,357,353,353 | 355,361,360,356,372,355 | +2 | ≤20 |
| MA-15 judge page 16 | 10,9,12,10,10,9 | 10,10,10,10,10,12 | +1 | ≤20 |

All five passed. RankingParityTest also passed (1/1). During background replacement the six pages took 389,
502, 459, 403, 408 and 474. Vectors plus table held 9.7 MB, rising to
14.07 MB after replacements (≤15). Reload plus 64 lists held 33.91 MB
and combined scoring 33.89 MB (≤35). After background work 13.7 MB (<25).

API role provisioning rejected all four unsafe PUBLIC grant classes. The
crawler migration and owner grant steps passed. Surefire recorded passes
for publicationGrantsAreColumnOnly, missingCompanionCannotLowerTheVisibleMaximum
and onlyTheOriginalMatchingFieldsAndAReadinessFlagAreGranted.

## Original run reproduction and verification

Local work used repository inspection, Git and Actions evidence only.
No local builds, tests, database or live sources. The existing push workflows
ran the synthetic suites, including Go store with -race and -timeout=25m,
Maven verify with -Xmx384m and web preview. API measurements used
PostgreSQL 18.7, JIT off and work_mem 4 MB.

```sh
git push -u origin HEAD:refs/heads/task/posting-dates-candidate
gh run list -b task/posting-dates-candidate --limit 3 --json databaseId,headSha,conclusion,workflowName
gh run watch 52640932545 --interval 35 --exit-status
gh run watch 52640932500 --interval 35 --exit-status
gh run watch 52640932562 --interval 35 --exit-status
gh api repos/{owner}/{repo}/actions/jobs/162902266604/logs | grep -E 'FAIL|_test.go:' | cut -c1-245
git diff --check d9387efb
```

Initial watches used 45 seconds, resumed watches 35 seconds on the same IDs.
Inspected the API job, publication reports and JUnit XML in memory. Checked
all six second parents and compared added traceability lines against the
merged file. The subsequent report and traceability push is outside the three
task path filters. No rerun, PR, release or change to the gates.
