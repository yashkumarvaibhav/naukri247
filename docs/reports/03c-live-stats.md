# 03c — live landing-page numbers (D-069)

Branch `task/03c-live-stats` from main `f0d83d8`, 2026-11-07. CI only; nothing run on the laptop; no merge, deploy,
Azure, Cloudflare or Mudit's server changes.

## What changed

- **API** `GET /api/stats` (`Jobs.stats`, `StatsController`): gateway key required (the existing `/api/*` filter), no
  session. One aggregate query on `jobs.published_jobs` (no new grants): `jobs`, `companies` (distinct),
  `internships`, `fullTime`, `updatedAt` (newest `listed_at`). Cached 5 minutes in the API; on a query error the last
  good numbers are served, with none cached it answers 503 `stats_unavailable`.
- **Worker** `web/src/stats.ts`: `readApi` allows `/api/stats` (gateway key, never the visitor's cookie); not in the
  browser allowlist (`/api/stats` from a browser is 404). Result cached ~10 minutes at the edge (Cache API, memory
  fallback), last copy kept as the outage fallback.
- **Home** (`renderHome`): "N open jobs", "M companies", "Updated X ago" (hover shows the IST time). No "snapshot".
- **API down:** last cached numbers with "Last known numbers, updated X ago"; with nothing cached, the packaged
  snapshot's own counts, dated: "N jobs in the saved list from YYYY-MM-DD". Never an error or a blank.
- Signed-out home shows totals only (tests assert no job titles or company names).

## Tests

API: `JobsIntegrationTest` stats test; `GatewaySecurityTest` includes `/api/stats`. Web unit: `stats.test.ts`.
Browser: `stats-home.spec.ts` (live in account CI, snapshot fallback otherwise; dev and production builds).

## Exact-SHA CI

(filled in after the final run)
