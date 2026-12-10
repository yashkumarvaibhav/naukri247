# Crawl run record persistence

## Progress

- 2026-12-10. Confirmed the Release K failure path and implemented the AS-7 fix and regressions on `task/crawl-run-record`.
- The branch push runs `crawler (task)`, which calls the full `crawler` workflow with PostgreSQL 18. The [branch run history](https://github.com/yashkumarvaibhav/naukri247/actions/workflows/crawler-task.yml?query=branch%3Atask%2Fcrawl-run-record) records the CI result by commit.
- Production follow-up starts with the first scheduled crawl running the fixed binary. This task covers the branch and its CI.

## Cause

Release K (`2758dc0`, deployed 2026-12-10 02:29 IST) opened one transaction for the crawl summary and then issued one synchronous `INSERT` for each board. At about 115 ms per India-to-Hong Kong database round trip, 1,060 board inserts alone take about 122 seconds. The 10-second save context expired and the transaction rolled back. `crawl.Run` discarded the error, so the CLI exited 0 even though its earlier job writes were all that survived.

The 05:30 and 13:30 IST runs on 2026-12-10 were both affected. The incident snapshot showed `jobs.crawl_runs` ending at run 124 (2026-12-09 21:30 IST), an empty `jobs.crawl_run_boards`, and `jobs.catalog_status.refreshed_at` stuck at 2026-12-09 21:58 IST.

## Fix

`Store.SaveRun` writes all eligible board rows with one pgx `CopyFrom` inside the same transaction as the run summary. It stores the existing nine columns and accepts the same `ok`, `not_modified` and `failed` outcomes. `crawl.Run` creates a fresh 60-second context immediately before saving and logs `save crawl run: <error>` if the save fails. It returns the underlying error with context so the scheduled CLI exits 1 and its wrapper can send the ntfy alert. Earlier board transactions have already committed their job changes. This uses the schema from migration 032 as deployed.

## Verification

- `TestSaveRunStoresAllBoardRows` checks 1,200 persisted board records across all three outcomes, their field values, the parent summary and the existing outcome filter.
- `TestSaveRunRollsBackOnBoardWriteFailure` checks that a rejected board row leaves both run tables empty.
- `TestSaveRunErrorIsLoggedAndReturned` checks that a save failure is logged and returned after a successful board apply, and that the board still counts as successful.
- The same CI job runs the existing catalog status and catalog activity tests with `go test -race ./...`, as well as the crawler linters and Linux AMD64 and ARM64 builds.

To look up the exact-tip run and block until it finishes, use GitHub Actions from the task checkout.

```sh
gh run list --workflow crawler-task.yml --branch task/crawl-run-record \
  --commit "$(git rev-parse HEAD)" --json databaseId,headSha,status,conclusion
gh run watch <id> --exit-status
```

## What the owner should see

After the first scheduled run with the fixed binary, the admin crawl history should show a new run with associated board outcomes and per-board published changes. If the run qualifies under the existing freshness rule (an unfiltered, uncancelled pass completing at least half its scheduled boards), `jobs.catalog_status.refreshed_at` and the dashboard's last crawl time should advance. A persistence failure should instead leave a `save crawl run` line with the database error in the crawl log and trigger the scheduled wrapper's failure alert.
