# 02d-c homepage catalog activity

## Progress

- Crawler migration 028, run-scoped lease, and committed-activity view are in place.
- `GET /api/stats` reads counts, the qualifying sweep, and catalog activity in one statement.
- The hero keeps its layout. A valid lease says “Live · scanning employers”. Idle says
  “Last catalog activity … ago”. `GET /home/catalog` refreshes a visible page.
- Specs, UX copy, traceability and the staged rollout in `docs/RELEASE.md` §4c are updated.
- This round does not migrate production, deploy, or touch the crawl that is running now.
- Verified on 2026-12-07. The crawler suite is green at `e4bcd4ea0a4a773b66ac8ebcb60cd2e24e0fc8f5`.
  The API suite is green at `4f30003dfc20d3789ccb544697e09505d75ac5e6` (no API change after that).
  The web suite is green at `75c84013770c12362b72f39741750a140aeb1acd` (no web change after that).

## What changed

A catalog-writing crawl holds one expiring row in `jobs.catalog_leases`, keyed by its own run id.
`crawl.Run` starts it, renews it, and deletes only that row on finish or cancellation. A second
run keeps its own row. A crash, a stalled heartbeat, a schedule slot with no boards, file-only
verification, and a JSONL run do not leave the badge on. If the lease table is missing, the crawl
logs `catalog lease not started` and continues.

Idle time is `jobs.catalog_activity.activity_at`: the newest committed `boards.last_ok_at`
(including HTTP 304 and rows already stored), `jobs.updated_at`, `companies.catalog_changed_at`,
or `job_closures.closed_at`. Failed checks, truncated scans, no-op writes and rolled-back
transactions do not move it. Closures and edits count even when the published totals stay the same.
`jobs.catalog_status.refreshed_at` is unchanged and remains the Coverage and outage-export timestamp.

The API cache and the edge cache are 15 seconds. Both still drop `liveUntil` when their own clock
passes that timestamp. The homepage polls same-origin `GET /home/catalog` every 30 seconds while
visible, and not more often than every 20 seconds. The open page also clears the badge on a local
timer at `liveUntil` without another fetch. A hidden tab does not poll. The response is counts,
timestamps and status only.

## Cadence

| Step | Interval |
|---|---|
| Lease lifetime | 75 seconds, renewed about every 25 seconds |
| API stats cache | 15 seconds, then the absolute `liveUntil` check |
| Edge stats cache | 15 seconds, same absolute check |
| Visible homepage poll | 30 seconds, minimum gap 20 seconds |

A graceful finish is visible within about a minute (the short caches plus one poll). A crash or a
stale cached payload stops saying Live at `liveUntil` even when the cache entry is still fresh.

## Staged rollout

Do this only after the current production crawl has exited. Leave that crawl, the current
deployments and production data alone until then. Details: `docs/RELEASE.md` §4c.

1. Crawler `naukri247 migrate` so 028 is applied. The new crawler still runs if 028 is missing.
2. Install the API. An older Worker ignores `activityAt` and `liveUntil` and keeps “Updated X ago”.
   A new API on a database without 028 still returns counts and `updatedAt`.
3. Release the Worker. With an older API it never says “Live · scanning employers”.

Smoke after that, on an idle homepage and then on the next scheduled crawl: “Last catalog activity”,
then Live, then the activity line again after finish. Coverage and the outage export stay on
`jobs.catalog_status`.

## How to run

Tests run in GitHub Actions, not on the laptop. Pushing this branch runs the crawler, API and web
task workflows. The crawler workflow runs the lease and activity tests. The API workflow runs
`JobsIntegrationTest` and the connected Playwright homepage. The web workflow runs the same
homepage spec; its live cases skip when the API is not configured, and the snapshot case still runs.

## Actions evidence

No production migration, deploy, or live crawl was run.

| Check | SHA | Result |
|---|---|---|
| Crawler: vet, staticcheck, gosec, govulncheck, `go test -race`, amd64 and arm64 builds | `e4bcd4ea0a4a773b66ac8ebcb60cd2e24e0fc8f5` | [success](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47792873211) |
| API: unit and integration tests, connected Playwright homepage, Java format | `4f30003dfc20d3789ccb544697e09505d75ac5e6` | [success](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47789510692) |
| Web: node tests, Playwright without an API, production-build homepage | `75c84013770c12362b72f39741750a140aeb1acd` | [success](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47785588658) |

`web/` is unchanged after `75c8401`, and `api/` is unchanged after `4f30003`. Those runs still cover the tree at the crawler SHA.

The crawler tests cover lease start, heartbeat, finish, cancellation, a failed start, a scoped run, file-only verification, an empty schedule slot, expiry, HTTP 304, failure, truncation, a hidden-job edit, a no-op write, rollback, a closure with the same published count, and an employer rename. The API tests cover one snapshot, a committed edit, a closure, a rolled-back write, an expired lease still inside the 15-second cache, a missing activity view, and Coverage's `updatedAt` staying put. The connected browser checks an already open homepage: a poll about 30 seconds later shows Live, the next poll returns to catalog activity, a lease timestamp clears the badge with no second fetch, a hidden tab does not poll, an older payload does not say Live, and a failed refresh leaves the page up. The web run covers the same page with the API absent: the saved-list sentence and no live badge.
