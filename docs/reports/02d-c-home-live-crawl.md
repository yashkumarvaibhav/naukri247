# 02d-c homepage catalog activity

## Progress

- Crawler migration 028, run-scoped lease, and public catalog activity are in place.
- `GET /api/stats` reads one aggregate of published jobs, the qualifying sweep, and catalog activity
  in one statement. Concurrent refreshes share that read.
- The hero keeps its layout and the same cadence. A valid lease says “Live · scanning employers”.
  Idle says “Last catalog activity … ago”. A page opened from the saved list polls and replaces
  that sentence when the aggregate returns.
- Specs, UX copy, traceability and the staged rollout in `docs/RELEASE.md` §4c are updated.
  Migration 028 is a crawler startup dependency.
- This round does not migrate production, deploy, or touch the crawl that is running now.
- Source expiry records a public closure before the last source is removed, in that same transaction.
  A failed stats refresh keeps today's totals and does not return yesterday's after IST midnight.
- Applicable Actions evidence for this round is recorded below. The hero copy and the refresh and
  lease cadence are unchanged.

## What changed

A catalog-writing crawl holds one expiring row in `jobs.catalog_leases`, keyed by its own run id.
`crawl.Run` starts it, renews it, and deletes only that row on finish or cancellation. A second
run keeps its own row. A crash, a stalled heartbeat, a schedule slot with no boards, file-only
verification, and a JSONL run do not leave the badge on. If the lease table is missing, the crawl
logs `catalog lease not started` and continues.

Idle time is `jobs.catalog_activity.activity_at`: the newest committed `boards.last_ok_at`
(including HTTP 304 and rows already stored), `updated_at` of a job that is in `jobs.published_jobs`,
`job_closures.catalog_at` when the deleted job was published, or `coverage_roster.changed_at` when
the published employer roster actually changes. The ordinary source-expiry path records whether the
job was published before its last source is removed, and writes that public closure time before the
board transaction commits. A never-published job still gets a closure row and no public timestamp.
A hook error rolls the expiry and the timestamp back together. Hidden edits and deletes, failed or
truncated checks, a no-op roster sync and rolled-back transactions do not move it.
`jobs.catalog_status.refreshed_at` is unchanged and remains the Coverage and outage-export timestamp.

The API cache and the edge cache are 15 seconds. Both still drop `liveUntil` when their own clock
passes that timestamp. Concurrent successful refreshes share one snapshot. A failed refresh repeats
the totals cached earlier on the same IST day. After midnight, a failed refresh does not return the
previous day's totals as a successful response. The homepage polls
same-origin `GET /home/catalog` every 30 seconds while visible, and not more often than every 20
seconds, including a page that opened on the saved list. When that poll returns, the saved sentence
and the counts are replaced. The open page also clears the badge on a local timer at `liveUntil`
without another fetch. A hidden tab does not poll. The response is counts, timestamps and status
only. An older stats payload keeps “Updated X ago” after it is stored in the edge cache.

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

1. Crawler `naukri247 migrate` so 028 is applied before the next crawler process. Housekeeping and
   board writes need it. The lease-start log does not cover a missing `catalog_changed_at` column.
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

No production migration, deploy, or live crawl was run for this round.

These runs cover the source-expiry closure and the IST-midnight stats cutoff. Web files are unchanged
after `563f23ed5d98e505ec80d82a23c190a2fe06c7eb`, so that web run still covers the homepage. The API
sources are unchanged after `cf7d2fff39d1c195e98480822280a3f47f75b12f`. The crawler run on that
commit failed and does not count; `5b7c477ee0035a45a67259e2e5d47d67061c1912` is the crawler evidence.

| Check | SHA | Result |
|---|---|---|
| Crawler (task) | `5b7c477ee0035a45a67259e2e5d47d67061c1912` | [success](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47855077293) |
| API (task) | `cf7d2fff39d1c195e98480822280a3f47f75b12f` | [success](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47852342798) |
| Web (task) | `563f23ed5d98e505ec80d82a23c190a2fe06c7eb` | [success](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47815997393) |

The crawler run includes `TestSourceExpiryKeepsAPublishedClosure`: a previously published job and a
never-published control both leave through the ordinary two-miss expiry, only the published job gets
`catalog_at`, and a hook error rolls that write back. The API run's `JobsIntegrationTest` passed 24
tests, including the same-day fallback, one shared successful refresh, and a failed read after IST
midnight that returns `stats_unavailable` instead of yesterday's totals.

These earlier green runs do not cover those two fixes. The crawler tree at the branch tip is not the
same as `129c841cff28d54c5c178b124e50037ab00da2d1`. The API and web runs below are on
`563f23ed5d98e505ec80d82a23c190a2fe06c7eb`. That commit only gives the existing desktop job-tab
walkthrough three minutes so it can finish 1280, 1440 and 1920. It does not change the hero copy or
the refresh and lease cadence.

| Check | SHA | Result |
|---|---|---|
| Crawler (task) | `129c841cff28d54c5c178b124e50037ab00da2d1` | [success](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47797604850) |
| API (task) | `563f23ed5d98e505ec80d82a23c190a2fe06c7eb` | [success](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47815997744) |
| Web (task) | `563f23ed5d98e505ec80d82a23c190a2fe06c7eb` | [success](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47815997393) |

The crawler run covers a successful unchanged scan, a hidden edit and delete that do not move
activity, a visible edit, a published closure, a real roster change, a no-op roster sync, and a
rolled-back scan. The API run covers one aggregate, an expanded plan, one shared refresh, a
published closure marker, and a closure row that is not public. Its cold homepage step walks a
saved page through the production Worker and a synthetic stored lease, without intercepting
`GET /home/catalog`, then back to idle. The web run covers a legacy payload on an edge hit and the
saved page whose poll replaces the sentence. The web workflow does not start the API, so the
connected lease walk is the API run's cold step.

These earlier green runs do not cover the four fixes:

| Check | SHA | Result |
|---|---|---|
| Crawler | `e4bcd4ea0a4a773b66ac8ebcb60cd2e24e0fc8f5` | [success](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47792873211) |
| API | `4f30003dfc20d3789ccb544697e09505d75ac5e6` | [success](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47789510692) |
| Web | `75c84013770c12362b72f39741750a140aeb1acd` | [success](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47785588658) |
