# Room for jobs

## Progress

- Branch `task/room-for-jobs` starts at 90664bf and retains the judge. Migration **043** leaves 042 for enterprise readers.
- Failing tests first at fde9515. [API 51816718086](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51816718086) reported 20,000 instead of 100,000. [Crawler 51816718106](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51816718106) lacked 043 and the ready projection. [Web 51816718061](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51816718061) lacked the subset notice.
- [Web 51817380540](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51817380540) passed. [API 51817731148](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51817731148) passed all 50 matching tests and 23 alert tests. The new exact-fit test caught a short final row smaller than the partial marker. Fixed in b93e8d6, preserving the assertion.
- [One synthetic benchmark 51817985167](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51817985167) passed on 2497755. Filter plans informed the final 043 indexes. No production database or deployment.

- Last code commit [2e2a6dde39656efae27b2d63f4091260a01ce51c](https://github.com/yashkumarvaibhav/naukri247/commit/2e2a6dde39656efae27b2d63f4091260a01ce51c). Verified all three workflow conclusions and head SHAs. The last push after this commit updates documentation only.

## Final verification

| Workflow on 2e2a6dd | Result |
|---|---|
| [Crawler 51819066433](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51819066433) | Passed vet, staticcheck, gosec, govulncheck, `go test -race ./...`, classifier, extraction, publication and calibration checks, and Linux amd64 and arm64 builds. Includes `TestMatchingDeadlinesWithoutAnotherCrawl`, two independent crawler pools, re-extraction and both hidden-tech switch directions. |
| [API 51819065917](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51819065917) | Passed `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify` with 358 tests plus 2 packaged integration tests, zero skips or failures. Includes 50 matching and 23 alert tests. Schema isolation, ready column grants and formatting passed. Connected browser runs passed 276 (56 skipped) and production 230 (12 skipped). Jobs-down runs each passed 10 (2 skipped). Refresh, stopped-API and privacy checks passed. |
| [Web 51819065969](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51819065969) | Passed all 179 unit tests, 81 preview browser tests (251 skipped in preview), 4 production fallback checks, landing performance and release gate probe. The two unrelated branch-only galleries were skipped. |

Every build, test, SQL plan and measurement ran on GitHub Actions. Local work used file editing, Git, `git diff --check 90664bf..HEAD`, `gh run list`, `gh run view`, `gh api` for job logs and `gh run download` for formatted source. Watched the final runs with `gh run watch 51819066433 --interval 60 --exit-status`, `gh run watch 51819065917 --interval 60 --exit-status` and `gh run watch 51819065969 --interval 60 --exit-status`. Earlier superseded pushes canceled some intermediate runs. No old assertion was disabled. No open implementation decision. Live latency and total VM memory remain unmeasured.

## Read and write paths

043 copies the typed output of `jobs.published_matching_jobs` into a private table keyed by ID. This reuses the publication, extraction and role rules. Changes committed by an older crawler or by staff SQL run the same statement triggers as new writes. Transition tables collect both previous and current IDs. Company renames and platform changes follow affected jobs, as do quarantine, moderation, holds and role changes. The hidden-tech switch affects resolved jobs. The confirmation backfill changes the whole visibility rule.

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
