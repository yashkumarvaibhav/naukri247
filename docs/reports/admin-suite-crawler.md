# Admin suite crawler (AS-6, AS-7)

## Progress

- 2026-12-09. Branch `task/admin-suite-crawler`, base `4f71823`. Crawler only: `crawler/`, `ops/examples/`, `docs/`.
- Migration `032_admin_catalog_crawl.sql` is in place. It does not replace `jobs.published_jobs` and does not mention `jobs.publication_holds`.
- Publication withholds hidden jobs and jobs whose sources are all quarantined. Apply-link overrides are served. A changed source link sets `needs_review`.
- `naukri247 controls` claims one request. A running crawl observes `graceful_stop` between boards. A scheduled run checks `crawl_scheduled` at start. A missing `admin_controls` table is not a pause.
- Example timer is `ops/examples/naukri247-controls.timer`. It is not installed.
- Not merged, not deployed, production untouched, Mudit's server not contacted.
- Crawler CI run [48212407919](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48212407919) is green on `c87a81d`. `go vet`, `staticcheck`, `gosec`, `govulncheck`, and `go test -race` passed.

## What changed

`crawler/internal/store/migrations/032_admin_catalog_crawl.sql` adds:

| Table | Purpose |
|---|---|
| `jobs.job_moderation` | Hide or restore one canonical job. The reason is 10–500 characters. |
| `jobs.apply_link_overrides` | Replacement `url`, `evidence_url`, the source URL we last trusted, and `needs_review`. |
| `jobs.board_quarantine` | One row per board. `active` is true only while `released_at` is null. |
| `jobs.staged_sources` | A proposed source. Any status other than `enrolled` is off limits to the crawler. |
| `jobs.crawl_run_boards` | One row per board in a run: `ok`, `not_modified`, or `failed`, plus new, updated and closed counts. |
| `jobs.crawl_control_requests` | `retry_board` or `graceful_stop`. Status moves `queued` → `claimed` → `done` or `failed`, or `cancelled` / `expired`. |

`jobs.crawl_runs` already held the run totals. The migration adds `partial boolean NOT NULL DEFAULT false`. Deleting an old run still deletes its board rows.

The facts view is `CREATE OR REPLACE` of `jobs.published_jobs_facts` with the same output columns. Hidden jobs are removed. A job with no source on a non-quarantined board is removed. `apply_url` is the override when a row exists. Browse, For you, detail, previews, alerts and the outage export all read the outer `jobs.published_jobs` view, which reads these facts, so they inherit the filter. A job that still has a source on a board that is not quarantined stays public. Hiding or skipping does not delete sources, change the canonical id, advance `missed_runs`, or write `jobs.job_closures`.

`noteApplyOverride` runs in the same transaction as a source insert or update. It sets `needs_review` when the observed apply URL differs from `source_apply_url`. It does not clear the flag and does not change the stored override.

`BoardCrawlBlock` runs before a board row is created. A staged identity or an active quarantine is printed as `status=skipped` and is not fetched. A file-only verify has no database and is unchanged.

`naukri247 controls` is one shot:

1. Expire queued rows older than two hours (`detail=unclaimed`).
2. Fail queued rows past the ten oldest (`detail=queue_limit`).
3. If `jobs.admin_controls` has `crawl_scheduled` paused, commit that and claim nothing. A missing table, or a table with no row, is not a pause. Permission denied is an error.
4. If `jobs.catalog_leases` has an unexpired row, commit and claim nothing, including `graceful_stop`.
5. Otherwise lock the oldest queued row with `FOR UPDATE SKIP LOCKED`.
6. `graceful_stop` with no live lease is marked `done` / `idle`.
7. `retry_board` is rejected when the board is missing, disabled, quarantined, or still a staged source (`not_eligible`), or when three other retries for that board already count on the current Asia/Kolkata date (`retry_limit`). Counted rows are `claimed`, `done`, or a real `failed`. `retry_limit`, `queue_limit` and `not_eligible` do not use up the three.
8. The claim is checked again. A pause or a lease that appeared in between puts the row back to `queued`.
9. The existing runner crawls that one board under the catalog lease, with a 40 minute limit. The process marks the request `done` or `failed`. If it exits first, the request is `failed` / `interrupted`.

A full crawl (no platform, board, or limit) checks for `graceful_stop` between boards. Boards already inside a fetch finish. Boards not started are `status=stopped` and are not stored as failures. The run is saved with `partial=true`, `catalog_refreshed_at` null, and `partial=graceful_stop` in the notes. The request is marked `done` / `partial`, then the lease is released. A one-board retry does not consume a stop meant for the long crawl.

`naukri247 crawl` with no platform, board, limit, decisions file, or publication-date recovery checks the pause before it publishes the coverage roster. A paused scheduled run pings healthchecks and exits 0. `crawl.Run` checks again when `ScheduledCohorts` is set, before any fetch and before the lease. A targeted crawl is not blocked.

The example unit and timer are under `ops/examples/`. They are a user timer for the crawl host, `Type=oneshot`, every minute, `nice` 19. Nothing in this task installs or enables them.

## Wave 2 API grants

Not applied. `ops/api-role.sql` is owned by `task/admin-suite-core`. When wave 2 wires AS-6 and AS-7, the API role needs:

| Relation | Grants |
|---|---|
| `jobs.job_moderation` | `SELECT`, `INSERT`, `UPDATE`, `DELETE` |
| `jobs.apply_link_overrides` | `SELECT`, `INSERT`, `UPDATE`, `DELETE` |
| `jobs.board_quarantine` | `SELECT`, `INSERT`, `UPDATE`, `DELETE` |
| `jobs.staged_sources` | `SELECT`, `INSERT`, `UPDATE`, `DELETE` |
| `jobs.crawl_runs` | `SELECT` |
| `jobs.crawl_run_boards` | `SELECT` |
| `jobs.crawl_control_requests` | `SELECT`, `INSERT`, `UPDATE` (cancel a queued row; no `DELETE`) |
| `jobs.catalog_leases` | `SELECT` |

Do not grant the API role table-wide `SELECT` on `jobs.jobs`. The public views hide moderated rows, and the view functions run as the owner. Wave 2 needs its own catalog read, for example a later `jobs.catalog_jobs` security-barrier view, before staff can see hidden rows, evidence, moderation and overrides. That view is not in this migration.

`031_admin_core.sql` must create `jobs.admin_controls` in schema `jobs` with the AS-4 columns (`key`, `paused`, `reason`, `changed_by`, `changed_at`) and `GRANT SELECT ON jobs.admin_controls TO naukri247_crawler`. 032 grants that `SELECT` only when the table and the role already exist, and it ignores `insufficient_privilege`. If 031 is applied by another migrator after 032, the grant has to be in 031. The crawler does not get `INSERT`, `UPDATE`, or `DELETE` on `admin_controls`.

## How to run

From `crawler/`, with `DATABASE_URL` set (TLS except on localhost):

```bash
go run ./cmd/naukri247 migrate
go run ./cmd/naukri247 controls
```

`controls` prints `expired` and `trimmed`, then one of `paused`, `deferred`, `rejected`, `idle`, or the claimed request. A failed retry exits 1. Extra arguments exit 2.

The example timer is documentation only:

```bash
# not run by this task
# systemctl --user start naukri247-controls.service
```

## What I ran

On the laptop, from `crawler/`:

- `gofmt` on the edited Go files
- `go vet ./internal/store/ ./internal/crawl/ ./cmd/naukri247/`
- `go test -c` for `./internal/crawl/`, `./internal/store/`, and `./cmd/naukri247/`
- `go test -count=1 -timeout 60s -run 'TestScheduledRunHonorsCrawlPause|TestGracefulStopFinishesTheBoardInFlight' ./internal/crawl/` — pass

The database tests are `TestNextCrawlRespectsModeration`, `TestCrawlControls`, and `TestRetryBoardWritesTheRun`. They skip without `DATABASE_URL`. They were not run on this machine. GitHub Actions runs `go vet`, `staticcheck`, `gosec`, `govulncheck`, and `go test -race` against Postgres 18.

Run 48210404367 reached those linters clean and failed the race tests: `crawlerMigrationVersions` did not include 032, and `TestNextCrawlRespectsModeration` saw three old closure rows. Reset now truncates `jobs.job_closures`. Run 48211594093 then failed because restoring a job and releasing a board were sent as one prepared statement. Run [48212407919](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48212407919) on `c87a81d` is green.

## Open points

- A request left `claimed` because the process died is not expired. Only unclaimed rows expire after two hours.
- Domain checks for an override URL are wave 2. This branch serves the stored URL.
- Reports and bulk changes stay in 031 and wave 2. They are not in 032.
- `029` and `030` stay reserved. This branch does not add them.
