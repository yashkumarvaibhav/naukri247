# 06 — Application tracker

## Progress

- 2026-12-05. Started on `task/06-application-tracker` from Release C `5977d8c`.
- Tracker API and Jobs workspace are implemented on the task branch.
- The web workflow on `da38b16` passed unit tests, typecheck, production build and the Worker browser suite.
  The same commit passed the dedicated production tracker test at both widths, including the light and dark
  capture matrix. [Web run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47419513565) ·
  [Connected API run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47419513179)
- The crawler workflow on `e11dd48` passed fresh and upgrade migration checks, lint, the race suite and
  both architecture builds. [Crawler run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47418960441)
- The first API integration run passed all 65 account integration tests, including tracker ownership,
  CRUD, timelines, expiry, and the 04g cascade. Its browser run was superseded by a newer push.
  [API run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47417012634)

## What changed

The job panel groups Save, Applied, Hide and Not interested together. Applied opens the application editor. Hide and
Not interested filter both Browse and For you, with Undo. Tracker opens in the existing profile context
slot with a status-grouped list below 900 px and a board at wider widths. Entry editing covers the
application date and link, referral, notes, next step and date, and resume version. The timeline
records creation and each status change. Updates validate ownership, CSRF, input and version.

The API captures the snapshot at save or apply time. Crawler migration `024_published_job_closures` records
the canonical job ID and removal time atomically with job deletion. This projection lets tracker reads
distinguish a genuine close from a missing list result. The crawler holds no privileges on the app
schema. The public-catalog marker has an ID and timestamp only and is durable so the API can reconcile
even after downtime. Tracker entries expire at the six-calendar-month UTC boundary. The API omits
expired entries from reads and sweeps them every ten minutes. Account deletion cascades through all
application, snapshot, history and visibility data.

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
