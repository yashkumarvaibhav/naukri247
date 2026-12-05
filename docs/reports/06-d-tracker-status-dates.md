# 06-d Tracker status dates

## Progress

- Implemented D-105 on `task/06-d-tracker-status-dates`, based on audited 06-c at `e5bb900`.
- API and web CI passed on `e8fce9d45a1b56e26ebb294434f8b9d69c7d6e6f`, the latest commit touching either surface.
- The CI results below are in a report-only commit. The branch is ready for audit.

## Behaviour

- Flyway `V008__tracker_status_dates.sql` adds `happened_on` to history and a dismissal flag to each application.
  The migration leaves existing rows in place. The API returns each step's recording version, displayed day
  and recorded UTC day. Corrections preserve `changed_at` and sort by displayed date, then by recording
  version, both descending.
- New status dates default to the browser's local day. The API checks supplied dates against today in
  the browser's reported time zone, with a lower limit of 1 Jan 2000. If a client omits the status date,
  the API uses the India calendar day. A legacy step without a user-set day keeps its recorded UTC day.
  Applied steps use the entry's single Applied date. Clearing that field restores the latest Applied
  step's recorded UTC day.
- The picker describes all eight statuses. Each timeline date has an inline edit, a labelled input
  and feedback. Date correction and dismissal use the same owner and version checks as the application editor.
- The suggestion appears in the entry when its current status is Applied and its newest displayed
  step is at least 30 India calendar days old. **Mark No reply** records a new step dated today in the
  browser. **Still waiting** persists a dismissal on the application. A status or step-date change
  clears that dismissal. Notes and other editor fields can be saved while the dismissal remains in effect.

## Verification

- The API workflow runs `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify`
  against a CI PostgreSQL service. Tests cover fresh Flyway migrations, reading rows with the V007
  shape, the India day across UTC midnight, backdating, corrections, date validation, 404 ownership,
  409 stale edits, deletion cascade and the 29/30-day boundary.
- The web workflow runs `npm test`, `npm run typecheck`, `npm run build` and browser checks. The API
  workflow also runs `npx playwright test browser/tracker.spec.ts --output=test-results/production-tracker`
  against the production Worker build and fixture API, followed by the wider connected browser checks.
  The tracker spec uses `America/Los_Angeles` at 360 and 1440 CSS px.
- The tracker artifact contains the board, list, editor, job actions, inline correction and No reply
  prompt. I reviewed the inline correction and prompt at both widths, along with the light editor captures.
  [360 px and 1440 px tracker screenshots](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47535287958/artifacts/15938647725)
- API task CI passed 151 Maven tests, all 14 production tracker browser tests, 178 connected browser
  tests and 164 wider production browser tests. The database isolation, outage and Java formatting
  checks also passed. [API run 47535287958](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47535287958)
- Web task CI passed 111 unit tests, typecheck, build, 22 preview browser tests and four production
  cold-cache browser tests. The connected browser tests run under the API workflow.
  [Web run 47535287981](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47535287981)
- The first code push passed the Maven tests. The web typecheck found a conflicting DOM signature for
  `HTMLSelectElement`, and the tracker browser locators matched hidden and visible controls. The
  follow-up uses DOM attributes for disabling controls and exact labels for date inputs.
  [First API run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47534885042) ·
  [First web run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47534885071)
- Local work used Git, file edits, `git diff --check` and GitHub Actions log and artifact retrieval.
  Tests ran only in GitHub Actions. The combined 06-c and 06-d release, including applying V008 to
  production, remains pending.
