# 02d — catalog freshness evidence

Branch `task/02d-catalog-freshness`. Source contract only. No local build, test, crawl, server inspection, production query, or deploy.

## Progress

- The original catalog timestamp and permission checks passed the 02d audit at `523f4fd`.
- 02d-b integrates main and applies D-086. The exact-SHA workflow links are under CI verification below.

## What the stored summary can and cannot say

`crawl.Run` calls `SaveRun` after a pass that selected at least one board. `finished_at` is `now()` for that row even when every board failed. `platform` and `board` are stored as empty strings for every invocation, including `--platform` and `--board`. `boards_ok` counts truncated boards as well as complete ones. `error` is empty on those rows. An empty selection returns before `SaveRun`. `seeds verify` does not write a run. The scheduled crawl (`tools/ops/naukri247-scheduled-crawl.sh` in the orchestration repo) is an unfiltered `crawl` of the seed file: no `--platform`, `--board`, or `--limit`. A not-modified board is a successful observation. A pass can succeed with `jobs_new = 0`.

Those columns cannot identify a qualifying catalog pass. Migration 013 adds nullable
`jobs.crawl_runs.catalog_refreshed_at`. Legacy rows stay null. The crawl writer records
`finished_at` in that column when the pass qualifies under D-086.

## What the API and landing show

`jobs.catalog_status` is a `security_barrier` view with one column, `refreshed_at` = `max(catalog_refreshed_at)`. `naukri247_api` may `SELECT` that view and `jobs.published_jobs` only. It cannot read `crawl_runs` or any board, company, platform, note, or error column.

`GET /api/stats` keeps the same JSON keys, with counts from `jobs.published_jobs` and `updatedAt` from
`jobs.catalog_status`. The landing page omits the age when `updatedAt` is null. Cached counts with a null age
say "Last known numbers." The signed-in saved-list outage notice uses the packaged snapshot export time.

## 02d-b — main integration and D-086 (2026-12-03)

Merged `origin/main` at `50715da62fc882e7f15e7cc3a017a0a79b27e6ea` into the audited
`523f4fdf326503d57ca79dc814f729c613605304` branch. The merge preserves the extraction and
`reextract` paths, migrations 011, 012 and 015, and the 03g/03h panels and polish. Migration 013
depends on the original `crawl_runs` table and is independent of migrations 011, 012 and 015.
Migration 016 was outside the fetched main.

Only an uncancelled, unfiltered pass that completes at least half of its scheduled boards advances the age.
The denominator is the number of boards selected for that invocation. An untruncated success or a 304 counts
as complete even if the pass finds zero new jobs. Failed and truncated boards count toward the denominator.
When the scheduled count is odd, the required completion count rounds up. Scoped and limited runs and empty
selections cannot advance the age.

Housekeeping preserves one qualifying row beyond the 14-day cleanup window so a stretch of failed passes
does not erase the age. The Worker uses a new totals cache key because older cache entries could carry a job
listing date in `updatedAt`. The saved home totals can still show their snapshot export date as a saved-list date.

## Tests (GitHub Actions only)

- `crawler/internal/crawl/freshness_test.go` exercises the writer with 49%, 50%, 100% and all-failed passes, plus scoped and empty selections. The threshold test covers 304, truncation and odd totals.
- `crawler/internal/store/catalog_status_test.go` checks applying 013 after 015 with legacy run rows, the timestamp projection, role grants and retention past 14 days.
- `JobsIntegrationTest` checks null with no qualifying pass and the latest 50% timestamp with newer 49% and all-failed rows. It also checks that crawl details stay private.
- `stats.test.ts` and `stats-home.spec.ts` check live totals without an age. Unit coverage also checks a cached null timestamp, a known age, the old listing-date cache key, and the dated saved-list fallback.
- Existing `jobs-fallback.spec.ts`: jobs read revoked after a valid session still shows the saved list with "updated X ago".

## Remaining integration

1. Apply migration 013 as the crawler login (`naukri247 migrate`) before installing an API jar that selects `jobs.catalog_status`. See `docs/RELEASE.md` §4b. If the role was missing when 013 ran: `GRANT SELECT ON jobs.catalog_status TO naukri247_api`.
2. Ship a crawler built from this writer. The next unfiltered pass that completes at least 50% of scheduled boards sets the timestamp.
3. Until that pass exists, the landing page omits the age. Legacy run and job timestamps are not backfill sources.

## CI verification

The original checkpoint `523f4fd` passed [API and browser](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46813243507),
[web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46813243548), and
[crawler](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46813243545).

At `42d6874`, [web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47032506557) and
[crawler](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47032506636) passed. The
[API run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47032506624) passed the tests and browser
suites and failed the final Java formatting comparison. The next commit uses the line wrap from the CI
formatted-source artifact and adds migration-upgrade and legacy-cache regression coverage.

At `a35cb22`, [web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47034367509) passed.
The [crawler upgrade test](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47034367394) failed
because the fixture created the API role after 009 had run. The corrected fixture supplies the existing
009 schema and view grants before applying 013, matching an installation that already serves job reads.

02d-b is tested on GitHub Actions. Check the latest branch SHA for green `api (task)`, `web (task)`, and
`crawler (task)` workflows. The API run includes connected and production-build browser checks.
[Branch runs](https://github.com/yashkumarvaibhav/naukri247/actions?query=branch%3Atask%2F02d-catalog-freshness)

```sh
gh run list --branch task/02d-catalog-freshness --commit "$(git rev-parse HEAD)" \
  --json workflowName,headSha,status,conclusion,url
```
