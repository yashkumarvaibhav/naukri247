# Staff crawl progress

## Progress

Branch task/admin-crawl-progress from b040d921. Regression tests pushed first. See the final SHA checks in GitHub Actions and the handoff for run IDs.

- 582102d6cad8d5408c63de3884658cfeeccad81c, web run 52645206505, web / preview job 162916616292, test step. Subtest 26 failed at admin-suite.test.ts:836 on the first expected Running · 0 of 3,000 boards after a five-board trial. API run 52645206596 started on the same SHA.
- Runs and dashboard now use currentBoardsDone only for live progress. Missing counts show Running. Failed status reads no longer imply a healthy schedule.
- 195f473b passed the web regression. The first API run was superseded. API run 52645358469 tests the original endpoint with the new integration fixture.
- AdminCatalog now counts enabled boards and reads the saved run, activity, pause and leases in one statement. The gallery commit covers nine states on each view, 72 captures in total.

## AS-7 contract and limits

GET /api/admin/crawl/status keeps running, paused, boardsDone (OK + unchanged + failed in the saved row), boardsTotal, activity and updatedAt. lastFinishedAt explicitly excludes the legacy started_at fallback. currentBoardsDone is nullable. Exactly one unexpired lease and a saved finish are required. The filtered aggregate counts enabled boards strictly after that finish, including failed attempts with a recorded timestamp. Zero at startup is a measured value. Both counts share one pass over the enabled board view with one latest row via the primary key. No per-board requests, extra grants, schema or crawler changes. CI exercises 3,000 enabled boards plus one disabled board. This is a functional size check, not a latency benchmark.

- Two active leases cannot be separated. The heading says Running without a count. The same applies without a finish or with an older API. After overlap ends, the newer saved finish can exclude earlier reads by the remaining crawl.
- If a run ends without saving, its reads can carry into the next count and make it start high. A stale but unexpired lease can still appear running. Once all leases expire the page shows the schedule or pause and the last saved result. Activity alone cannot establish progress.
- A board is counted once. Missing timestamps, clock skew, enablement changes and targeted crawls can change how the figure relates to actual work. The denominator is the enabled catalog, not a run plan. No remaining time is predicted.
- A pause blocks future scheduling and can coexist with a running lease. A failed status request leaves the history available and shows unavailable status. The dashboard uses the finish time on its historical card.

## Review and verification

Use the existing task push workflows only. API CI runs the Maven integration tests and Playwright admin gallery. Web CI runs the TypeScript checks, rendering tests and browser suite. Open index.html in the naukri247-admin-gallery artifact. The crawl-runs and crawl-dashboard sections use the real section renderer with made-up replies in the CI owner shell. Each state has dark and light captures at 1440×900 and 390×844.
