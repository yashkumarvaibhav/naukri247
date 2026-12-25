# Room for jobs

## Progress

- Merged `origin/main` at `78f48cb` into `task/room-for-jobs` in `a06f5d8`. The only conflict was the shared version list, now ending in `041,042,043,044`. The merge preserved the reader code and migrations from main.
- [Failing write regression 51823977083](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51823977083) showed both row versions changed for a repeat confirmation of two jobs, although only one needed a new deadline. Late installation passed in that same run.
- Failing tests first at fde9515. [API 51816718086](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51816718086) reported 20,000 instead of 100,000. [Crawler 51816718106](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51816718106) lacked 043 and the ready projection. [Web 51816718061](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51816718061) lacked the subset notice.
- [Web 51817380540](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51817380540) passed. [API 51817731148](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51817731148) passed all 50 matching tests and 23 alert tests. The new exact-fit test caught a short final row smaller than the partial marker. Fixed in b93e8d6, preserving the assertion.
- [One synthetic benchmark 51817985167](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51817985167) passed on 2497755. Filter plans informed the final 043 indexes. No production database or deployment.

- Original search and memory step [2e2a6dde39656efae27b2d63f4091260a01ce51c](https://github.com/yashkumarvaibhav/naukri247/commit/2e2a6dde39656efae27b2d63f4091260a01ce51c). Verified all three workflow conclusions and head SHAs. The original report was committed at 259d037.

## Verification after the reader merge

- [78bcb76](https://github.com/yashkumarvaibhav/naukri247/commit/78bcb76) is the last migration change. Both subsequent code commits changed only the manual fixture in `tools/room_writes_test.go`. The application, crawler, migrations and regular tests are identical on all three commits.
- On [8e204f2](https://github.com/yashkumarvaibhav/naukri247/commit/8e204f2a393f2af0f2d6ca5a52c8204c19ba2e70), [crawler 51825268446](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51825268446) passed lint, race tests including both new installation and write-count tests, calibration and both Linux builds. [API 51825268430](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51825268430) passed 358 tests plus two packaged tests with no failures or skips. This includes 50 matching tests and 23 alert tests. The connected browser suite passed 276 (56 skipped), the production suite passed 230 (12 skipped), and the outage suites each passed 10 (2 skipped). The isolation checks, production admin and stopped-API checks and formatting passed. [Write benchmark 51825268443](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51825268443) also passed.
- [fe9e573](https://github.com/yashkumarvaibhav/naukri247/commit/fe9e57307ac7e8f250d799958d0c8088cb2d7609) is the last code commit. It adds exact per-operation write assertions and waits for the dead-row estimate to fall as well as the vacuum counter to rise. The only triggered workflow, [write benchmark 51826183876](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51826183876), passed. See Checklist limit 8 below for timings and the 5% check.
- Verified run SHAs with `gh run list` and `gh run view`, inspected the job logs with `gh api`, and watched by number with `gh run watch 51825268446`, `gh run watch 51825268430`, `gh run watch 51825268443` and `gh run watch 51826183876`. All measurements used disposable GitHub Actions PostgreSQL databases. No live data, PR, merge to main or release.

## Verification before the reader merge

| Workflow on 2e2a6dd | Result |
|---|---|
| [Crawler 51819066433](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51819066433) | Passed vet, staticcheck, gosec, govulncheck, `go test -race ./...`, classifier, extraction, publication and calibration checks, and Linux amd64 and arm64 builds. Includes `TestMatchingDeadlinesWithoutAnotherCrawl`, two independent crawler pools, re-extraction and both hidden-tech switch directions. |
| [API 51819065917](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51819065917) | Passed `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify` with 358 tests plus 2 packaged integration tests, zero skips or failures. Includes 50 matching and 23 alert tests. Schema isolation, ready column grants and formatting passed. Connected browser runs passed 276 (56 skipped) and production 230 (12 skipped). Jobs-down runs each passed 10 (2 skipped). Refresh, stopped-API and privacy checks passed. |
| [Web 51819065969](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51819065969) | Passed all 179 unit tests, 81 preview browser tests (251 skipped in preview), 4 production fallback checks, landing performance and release gate probe. The two unrelated branch-only galleries were skipped. |

Every build, test, SQL plan and measurement ran on GitHub Actions. Local work used file editing, Git, `git diff --check 90664bf..HEAD`, `gh run list`, `gh run view`, `gh api` for job logs and `gh run download` for formatted source. Watched the final runs with `gh run watch 51819066433 --interval 60 --exit-status`, `gh run watch 51819065917 --interval 60 --exit-status` and `gh run watch 51819065969 --interval 60 --exit-status`. Earlier superseded pushes canceled some intermediate runs. No old assertion was disabled. No open implementation decision. Live latency and total VM memory remain unmeasured.

## Installing 043 after the readers

`TestInstallReadyMatchingLast` builds a schema with 042 and 044 but no 043. It simulates a later 045 in the test database only by adding nullable `source_title text`, `source_posted_at timestamptz` and `source_locations text[]`, then populating them for Oracle, SuccessFactors and careerpage jobs. The normal migrator finds the missing version and fills it after the later versions. The test checks all three source values and all three ready rows, then repeats the zero-difference check after updating confirmations. The candidate 045 exists only in this fixture. See [the late-install test](../../crawler/internal/store/ready_install_test.go#L15) and [the row-version regression](../../crawler/internal/store/ready_install_test.go#L83).

## Read and write paths

043 copies the typed output of `jobs.published_matching_jobs` into a private table keyed by ID. This reuses the publication, extraction and role rules. Changes committed by an older crawler or by staff SQL run the same statement triggers as new writes. Transition tables collect both previous and current IDs. Company renames and platform changes follow affected jobs, as do quarantine, moderation, holds and role changes. The hidden-tech switch affects resolved jobs. The confirmation backfill changes the whole visibility rule.

[The 043 update trigger](../../crawler/internal/store/migrations/043_ready_matching.sql#L89) preserves precise source timestamps on same-day confirmations. The ready projection ignores it unless a board, job or IST date changed. A forward confirmation raises the stored maximum only if the source now outlasts the existing deadline. A missing row still goes through full publication rules. A changed membership or backward time also takes the full path. [The general refresh](../../crawler/internal/store/migrations/043_ready_matching.sql#L156) compares complete typed rows and deletes or inserts only differences. New jobs wait for confirmation when the backfill is active.

The writer takes a projection lock (247,43) before refreshing affected IDs, separate from the existing job writer lock (247,13). Repair uses the projection lock too. A read sees the previous or the committed state. Direct writes to the backing table, including deletes and truncation, disable ready reads until a verified repair. The API has column grants for the existing matching fields and one status flag. There is no grant on the underlying table, maintenance code, deadlines or JSON. The original API grant is still required.

Keep the greatest source deadline across **all** sources, including an older Workday source. Compare the earlier of that date and apply-by to today's IST date, inclusive. A null deadline imposes no limit. Before the backfill marker the source deadline is null. Expiry only removes rows, so a previously invisible job needs a write to reappear. The checker compares the current projection including both future deadlines. Expired physical rows stay invisible and are replaced on change or removed on closure or rebuild. Card confirmation time and fresher reason still come from the original keyed published lookup. This preserves the latest qualifying timestamp even when the newest source ages out before another source.

The switch selects the candidate query and watermark in one repeatable-read transaction. Short queries gate both branches in one statement so an incomplete cache cannot mix with the authoritative result. A 40-ID page probe retains the full seek on insufficient lookahead. Scoring, judge decisions, visibility predicates, reasons, sort and cursor binding are unchanged.

## Switch-over and recovery

1. With `NAUKRI247_READY_MATCHING` unset or off, apply `naukri247 migrate` outside a crawl. 043 locks source writers with a two-second lock acquisition timeout, fills the projection, installs maintenance and publishes the completed fill atomically. Old APIs and crawlers continue to use their existing schema.
2. Run `naukri247 check-matching`. Expect `differences=0` and `complete=true`. A dirty check exits nonzero. Review missing IDs, extra IDs, deadlines and other facts by category. Run `naukri247 check-matching --apply` to rebuild a dirty or incomplete projection and compare before committing. Its output reports the original counts and whether it repaired them. Recheck without the flag. Scheduled crawls perform the apply check before the health ping.
3. Install the Worker that recognizes the optional partial flag before exporting bounded catalog files. Set `NAUKRI247_READY_MATCHING=on` and restart the API only after a clean comparison. Verify first and later pages, alerts, the next scheduled comparison and latency. Leave all scoring and judge settings as they were.
4. To switch back, unset the setting or set it to `off` and restart the API. Leave 043 installed. If rolling the binaries back too, the legacy reader needs a complete five-field v1 copy. An older reader rejects the optional flag safely. Missing schema objects require restoring the migration, while ordinary row damage uses the repair command.

## Measurements

The manual benchmark ran once on GitHub Actions, Java 25 with `-Xmx384m`, PostgreSQL 18, JIT off and 4 MB work memory. A separate task-branch push with the exact subject `Measure room for jobs` and the benchmark files started it. A workflow created outside the default branch is not registered there for manual dispatch. The normal test workflows did not change. The manual job alone copies `tools/RoomBenchmark.java` into the test tree and runs `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" -Dtest=RoomBenchmark test` and `go run ./cmd/naukri247 check-matching` in the crawler. It uses disposable roles, synthetic JobSeed rows and synthetic vectors.

First-page service time includes profile, visibility, candidate streaming, scoring, sorting, snapshot creation and cards. Both paths use the raised limit, with the judge and optional scoring off. Four rounds alternate order. Medians include round zero. The first-page comparison includes cards, count, continuation presence and narrowing. The full check at 100,000 reported zero missing, extra, date or fact differences.

| Jobs | Path | SQL EXPLAIN ANALYZE (ms) | First pages (ms) | Median (ms) |
|---:|---|---:|---|---:|
| 10,000 | Original | 136.241 | 752, 563, 555, 536 | 559 |
| 10,000 | Ready | 13.409 | 191, 172, 165, 134 | 168.5 |
| 100,000 | Original | 1,467.559 | 5,633, 5,445, 5,503, 5,531 | 5,517 |
| 100,000 | Ready | 95.045 | 1,130, 1,093, 1,055, 1,055 | 1,074 |

The ready broad plan used a parallel sequential scan with an external merge sort at 100,000. It still used temporary disk for the sort. Candidate filter plans used bitmap scans on posted date (3.158 ms) and published work mode (4.790 ms). City (69.559 ms), domain (32.805 ms) and experience (28.369 ms, including a trial upper bound) scanned the table even with trial indexes. Retain only the primary key and those two used filter indexes. The trial listing-order index was also unused. These timings precede final index selection and do not predict Azure performance, client network delay or concurrent searches.

| Jobs | Base MB | Vector load delta MB | Full combined lists | Lists delta MB | Steady MB | During full reload MB |
|---:|---:|---:|---:|---:|---:|---:|
| 10,000 | 40.83 | 10.05 | 64 | 12.50 | 63.38 | 67.63 |
| 100,000 | 50.11 | 42.79 | 12 | 28.77 | 121.67 | 163.12 |

Decimal MB of retained Java heap, minimum of four forced-GC readings. The baseline includes Spring, the test harness and ordinary page caches. Combined lists retain eight-byte IDs, eight-byte text versions and three-byte packed cosines. The shared budget is 1,280,000 entries and 64 lists, at most four per account. The extra independent list cache was kept reachable while the background reload was held just before commit. The 163.12 MB reading is below the 300 MB target. Peak allocation, process RSS and other services on the 944 MB machine are outside this measurement.

## Test boundaries

- The existing 20,005-row fixture still narrows to 20,000 under a test-only cap. Its counts, scores, order and 64-list memory test stay intact. Vector edge fixtures now start 100 below the production limit. Keep the separate six-hour pause and resumption tests. Update the browser sentence and migration ledger only where they name the former limit or last migration.
- Replay all 20 recorded search and browse responses and six digest records on each path. Run judge privacy, rotation, version and digest checks on both paths. Compare changes, direct damage and missing projection reads. The crawler checks every typed column against the original view, concurrent crawls, deadline boundaries and repair.
- The newest outage prefix is ordered by listing time then ID descending. Count UTF-8 JSON including the complete envelope. Accept the unmarked legacy payload or `partial: true` only. The revision fence, digest, validation, session, suppression and seven-day saved eligibility checks still apply.

## Checklist limit 8 · crawl write cost

**Limit 8 passes in the synthetic model.** The estimated average per 50-minute crawl is 3.19 seconds at 10,000 stored jobs and 5.30 seconds at 100,000, including the clean comparison. The budget is 150 seconds. The largest individual board cost is the 300-job board with 100 text edits. The limit applies to the whole crawl.

[Final write benchmark 51826183876](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51826183876) on `fe9e573`. Off and on are median milliseconds per committed operation. The last rows show the modeled overhead, including one daily date advance. The dead-row column counts updates and deletes on `jobs.ready_matching` only.

| Operation | 10,000 off | 10,000 on | 100,000 off | 100,000 on | Ready versions made obsolete per call, on |
|---|---:|---:|---:|---:|---:|
| Fixed overhead, empty 304 | 0.961 | 1.090 | 1.038 | 1.128 | 0 |
| 800 confirmed, same IST day | 25.307 | 25.131 | 26.054 | 27.147 | 0 |
| 800 confirmed, next IST day | 26.431 | 37.677 | 26.977 | 35.999 | 800 |
| 300 jobs, 100 texts changed, same day | 159.382 | 520.110 | 172.034 | 509.130 | 100 |
| 300 jobs, 100 texts changed, next day | 162.758 | 515.358 | 155.562 | 516.443 | 400 |
| 200 new jobs | 249.987 | 274.535 | 247.887 | 269.181 | 0 |
| 2,000 role writes | 968.492 | 1,187.364 | 1,974.865 | 2,255.350 | 2,000 |
| One scheduled clean comparison | — | 2,384.440 | — | 4,487.035 | 0 |
| Extra seconds, same day | — | 3.135 | — | 5.245 | 2,100 |
| Extra seconds, advancing dates | — | 3.306 | — | 5.396 | 15,200 at most |
| Mean extra seconds per crawl | — | 3.192 | — | 5.295 | |
| Mean share of 50 minutes | — | 0.106% | — | 0.177% | |
| Extra seconds for three crawls | — | 9.576 | — | 15.886 | 19,400 at most |

The clean comparison alone accounts for about 85% of the estimate at 100,000. Its three timings were 4,487.035, 4,518.468 and 4,476.582 ms. At 10,000 they were 2,378.142, 2,388.116 and 2,384.440 ms. Both phases at both sizes completed with zero differences. The preceding [optimized run 51825268443](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51825268443) on `8e204f2` yielded 4.164 seconds (0.139%) and 7.157 seconds (0.239%) under the same model. Commit `fe9e573` only tightened the manual benchmark checks for obsolete versions and autovacuum completion. Timing varies between runners.

### Method

Run the **writes** choice of [the manual workflow](../../.github/workflows/room-for-jobs.yml) with [the synthetic fixture](../../tools/room_writes_test.go). The same deliberate task-branch push mechanism as the read benchmark uses the exact subject `Measure matching writes`. The normal workflows and application dependencies are unchanged. The measurement calls `GOMAXPROCS=2 go test -count=1 -timeout=15m -v -run '^TestMeasureMatchingWrites$' ./internal/store` in Actions. The harness lives outside the normal Go test tree and checks for a loopback Actions test database.

For each size the job makes two fresh PostgreSQL 18 databases from one migrated template. Both get the same synthetic companies, boards, jobs, sources and 2,000 vectors. Only the control disables triggers that call `jobs.refresh_matching()`. All original constraints, vector invalidation and role triggers remain active. A single connection per fixture lets us flush PostgreSQL statistics from the writing backend. The workloads use the real `ApplyBoard` and `RefreshRoles` methods including commit. Every role pass recomputes and writes 2,000 predictions. The untimed reset deletes the previous roles. New-board cleanup and moving source dates back for a next-day confirmation are outside the timers.

Run one warm-up pair and three measured pairs, then swap the trigger settings between databases, reconcile the former control and repeat. Alternate which side goes first. Report the medians of the six measured times per side. The checker must find zero differences in each enabled phase. Time a clean `CheckMatching(true)` separately three times, since the scheduled crawler also pays for that scan. The control crawl has no such step.

The first attempt [51824175266](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51824175266) caught a disabled control reused while seeding the next size. The separate databases fixed that. [51824518733](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51824518733) measured the original 043 writes. A same-day 800-job confirmation replaced 800 rows, and a board with 100 text changes replaced 500 rows. The control's 100,000-job new-board time also diverged sharply from the enabled database. The final comparison supplies distinct requisitions and normalized application URLs on filler rows and crosses the databases over to control for differences between them. The timing comparison uses paired off/on measurements within a run. Write counts are compared across versions.

### How the crawl estimate is calculated

Use the supplied 3,000-second crawl, three times per day. Model the unspecified mix of 300 new or changed jobs as one 300-job board with 100 edits and 200 unchanged, plus one 200-job new board. Sixteen confirmations of 800 add 12,800 unchanged jobs. This totals 13,000 unchanged and 300 new or changed. Use 1,132 zero-row 304s for the remaining fixed board overhead. This separates fixed and per-job costs. The actual distribution of board sizes is unknown. Include one full 2,000-write role pass and one scheduled comparison per crawl.

For each workload take enabled minus disabled median milliseconds. Charge zero for a negative difference so runner noise cannot lower the estimate. Multiply the fixed board cost by 1,132 and the 800-job confirmation cost by 16. Add the edit, new, role and checker costs once each. The daily estimate uses two same-day crawls and one advancing-date crawl. Compare one crawl with 150 seconds, the allowed 5%. The test measures database and local processing time. No HTTP requests to companies or live database reads were used.

### Dead rows

Use changes in `pg_stat_user_tables.n_tup_upd + n_tup_del` on the private matching table for obsolete heap versions created. Inserts alone create no dead row. This measures generation independently of pruning. With refresh triggers disabled, the ready table receives zero writes. With the earlier 043, each crawl generated 16 × 800 + 500 + 2,000 = 15,300 obsolete versions, or 45,900 per day. The optimized same-day case generates 100 + 2,000 = 2,100. The advancing-date case generates up to 16 × 800 + 400 + 2,000 = 15,200. The modeled daily total is **19,400**, a 57.7% reduction. This assumes each of the 13,100 existing sources can extend a deadline once. Repeated confirmations of a shared job can lower that count. For 10,000 distinct jobs with one effective deadline advance each, the corresponding total is 16,300. The intentionally full role rewrites account for 6,000 of these versions per day. A no-change role pass writes none.

Separately, source timestamps and edits still produce 13,400 source updates per modeled crawl, or 40,200 per day with either setting. These are pre-existing source writes. The projection totals exclude other tables and the benchmark's untimed resets.

### Does stock autovacuum keep up?

Yes for the tested bursts. PostgreSQL 18 reported autovacuum on, a one-minute naptime, threshold 50 and scale factor 0.2. After a one-time setup vacuum, advance source dates for a batch exceeding the calculated threshold by 1,000. Leave automatic maintenance alone and sample the estimated dead rows and autovacuum counter every two seconds.

- At 10,000 rows the threshold was 2,050. A 3,050-row renewal produced an initial estimate of 6,100, including setup/statistics effects. It fell to zero after one automatic vacuum within 6.01 seconds.
- At 100,000 rows the threshold was 20,050. A 21,050-row renewal fell from 21,050 to zero after one automatic vacuum within 14.01 seconds. The preceding run also reached zero at 100,000, within 48.04 seconds. That run's 10,000 probe stopped on a counter change before the estimate dropped, so the final harness waits for both signals.

The elapsed times include waiting for the next worker and sampling its results. At 100,000 jobs one modeled day generates slightly fewer obsolete versions than the threshold. Some can remain past midnight until more writes cross the threshold. The observed cleanup rate supports leaving the defaults unchanged. Long-running transactions, disk contention and actual Azure settings were outside the test.
