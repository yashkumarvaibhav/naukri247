# 06 — Application tracker

## Progress

- 2026-12-05. Started on `task/06-application-tracker` from Release C `5977d8c`.
- Tracker API and Jobs workspace are implemented on the task branch.
- The audited tip `5a996dc` passed web CI, API integration and the dedicated tracker browser step.
  Four connected browser cases failed in the existing private-job and shared-preview tests.
  [API run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47421200167)
- The follow-up keeps those scenarios unchanged and adds a browser regression that delays an already
  authenticated tracker response until after the cookie is cleared. The API test prunes markers after a
  delayed sweep and the crawler test verifies that a future cutoff cannot prune recent markers.

## What changed

The job panel groups Save, Applied, Hide and Not interested together. Applied opens the application editor. Hide and
Not interested filter both Browse and For you, with Undo. Tracker opens in the existing profile context
slot with a status-grouped list below 900 px and a board at wider widths. Entry editing covers the
application date and link, referral, notes, next step and date, and resume version. The timeline
records creation and each status change. Updates validate ownership, CSRF, input and version.

The API captures the snapshot at save or apply time. Crawler migration `024_published_job_closures` records
the canonical job ID and removal time atomically with job deletion. This projection lets tracker reads
distinguish a genuine close from a missing list result. The crawler holds no privileges on the app
schema. Tracker entries expire at the six-calendar-month UTC boundary. The API omits them from reads
and sweeps them every ten minutes. The sweep deletes expired entries and prunes public closure markers
older than seven calendar months in one transaction. The API calls a jobs-owned routine that enforces
the age cutoff and has no direct table-write privileges. Account deletion cascades through all
application, snapshot, history and visibility data.

The original tracker startup check issued a competing sign-in navigation when a session expired.
Background session and tracker reads also renewed the session cookie, so a late response could reset
a previously cleared cookie. Tracker now validates its session on demand through a private cookie-free
endpoint and clears tracker state in place on a failed revalidation. Server navigation still applies
the Jobs session gate and preserves the intended return.

## Run and verify

[Task branch checks](https://github.com/yashkumarvaibhav/naukri247/actions?query=branch%3Atask%2F06-application-tracker)
show the API, web and crawler workflows by commit.

On a signed-in Jobs page, open a posting, choose **Applied**, edit the entry, and use **All applications**
to return to the board or list. **Tracker** in the header opens the same context from Browse or For you.

The release order is crawler jobs migration 024, then the API whose Flyway startup applies V007, then
the Worker. Migration 024 is required for the API to read closing dates. This branch has no production
or Azure execution.

Commands are run in GitHub Actions.

- API workflow runs crawler migrations as the isolated crawler role, then
  `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify`, the database role probe,
  and dev and production Worker browser suites against the isolated API. Production Playwright
  coverage includes `browser/tracker.spec.ts`.
- Web workflow runs `npm test`, `npm run typecheck`, `npm run build`, and `npm run test:browser`.
- Crawler workflow covers migration sequences, linting, race tests and both Linux architectures.
- The API workflow uploads `naukri247-tracker-<sha>` with light/dark captures at 360 and 1440 px for
  the list or board, the editor, and job panel actions. CI uses synthetic account fields.
