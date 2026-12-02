# 02d — catalog freshness evidence

Branch `task/02d-catalog-freshness`. Source contract only. No local build, test, crawl, server inspection, production query, or deploy.

## Progress

- Writer decision, migration 013, API read, landing copy, and synthetic fixtures are in this branch.
- CI receipt: not filled yet (push next).

## What the stored summary can and cannot say

`crawl.Run` calls `SaveRun` after a pass that selected at least one board. `finished_at` is `now()` for that row even when every board failed. `platform` and `board` are stored as empty strings for every invocation, including `--platform` and `--board`. `boards_ok` counts truncated boards as well as complete ones. `error` is empty on those rows. An empty selection returns before `SaveRun`. `seeds verify` does not write a run. The scheduled crawl (`tools/ops/naukri247-scheduled-crawl.sh` in the orchestration repo) is an unfiltered `crawl` of the seed file: no `--platform`, `--board`, or `--limit`. A not-modified board is a successful observation. A pass can succeed with `jobs_new = 0`.

Those columns cannot identify a qualifying catalog pass. Migration 013 adds nullable `jobs.crawl_runs.catalog_refreshed_at` and does not backfill it. The crawl writer sets it, equal to `finished_at`, only when `CatalogRefresh` is true:

- no platform, board, or positive limit, and no run-level error
- at least one complete observation: `boards_ok - boards_truncated`, or `boards_not_modified`

A pass with no new listings qualifies. A not-modified pass qualifies. Board failures and truncated boards do not erase a pass that still has a complete observation, and they do not qualify a pass that has none. Platform-only, per-board, limit, empty, failed-only, and truncated-only passes leave the column null. `SaveRun` does not infer the flag from counters.

## What the API and landing show

`jobs.catalog_status` is a `security_barrier` view with one column, `refreshed_at` = `max(catalog_refreshed_at)`. `naukri247_api` may `SELECT` that view and `jobs.published_jobs` only. It cannot read `crawl_runs` or any board, company, platform, note, or error column. Versions 010–012 are not used.

`GET /api/stats` keeps the same JSON keys. The counts still come from `jobs.published_jobs`. `updatedAt` is `refreshed_at`, or null when no qualifying pass is stored. It is not `max(listed_at)`. The landing page says "Updated X ago" from that timestamp. A null value is "Refresh time unknown" (or "Last known numbers, refresh time unknown" for a cached copy). The time the page was opened is not used. The signed-in jobs list is unchanged. Its outage notice is still the packaged snapshot's export time: "You're seeing the saved list, updated X ago."

Rows written before this writer stay null, so the live site shows unknown until a crawl built from this branch finishes a qualifying pass. `Housekeep` still deletes `crawl_runs` older than 14 days; after that, with no newer qualifying pass, the signal is unknown again.

## Tests (GitHub Actions only)

- `crawler/internal/crawl/freshness_test.go`: the decision table, and one writer pass each for a full success, `--platform`, `--board`, `--limit`, an all-failed pass, and an empty selection.
- `crawler/internal/store/catalog_status_test.go`: explicit timestamps survive later non-qualifying rows; the API role reads only `refreshed_at`.
- `JobsIntegrationTest`: with no qualifying row, `updatedAt` is null while `max(listed_at)` is not. A mixed fixture (older success, partial failure, platform-only, per-board, unsuccessful, empty, success with no new jobs, and a newer not-modified success) returns `2026-11-08T02:30:00Z`. The body has no board, platform, or error text. The API role still cannot read `crawl_runs`.
- `stats.test.ts`: null `updatedAt` does not become "just now".
- `stats-home.spec.ts`: the seeded browser database has jobs and no qualifying pass, so the live totals say "Refresh time unknown".
- Existing `jobs-fallback.spec.ts`: jobs read revoked after a valid session still shows the saved list with "updated X ago".

## Remaining integration

1. Apply migration 013 as the crawler login (`naukri247 migrate`) before installing an API jar that selects `jobs.catalog_status`. See `docs/RELEASE.md` §4b. If the role was missing when 013 ran: `GRANT SELECT ON jobs.catalog_status TO naukri247_api`.
2. Ship a crawler built from this writer. The scheduled script does not need a change. The next unfiltered pass that completely observes at least one board sets the timestamp.
3. Until that pass exists, the landing age is unknown. Do not backfill from `finished_at` or from job times.
4. No crontab, deploy, or production query in this task.

## CI receipt

Pending the push of this branch.
