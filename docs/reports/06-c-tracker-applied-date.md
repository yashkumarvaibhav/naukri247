# 06-c Tracker applied date

## Progress

- Implemented on `task/06-c-tracker-applied-date` from `92c043a`. Both task workflows passed on `76453095ac313a875e67c55f12d6a6e070ef21e5`, the latest commit touching code or tests. The CI results below were added in a report-only commit.

## Behaviour

- Saving an applied date refreshes the open editor from the saved entry. Applied steps show that date when present. Clearing it restores the recorded UTC calendar date. Other statuses use their recorded UTC calendar dates.
- The timeline shows the newest displayed day first and keeps newest-recorded first for dates that tie. The API still returns the original recorded days in version order. Status changes still append history in the same transaction.
- Timeline, next-step, closure and retention dates share the same display format, such as **9 Nov 2026**, and the original ISO date in `<time datetime="2026-11-09">`. The formatter uses UTC so a calendar day stays the same in any browser timezone. The editor uses native date inputs, whose appearance follows the browser locale.
- The Applied date field accepts valid future dates. The input has no maximum and the API validates the calendar date without checking it against today.

## Browser timeout

The click log from API run 47528123851 attempt 1 shows that **Try again** became unstable and detached in the mobile Hide rollback test. The log records the detachment. The client code accounts for it through an initial job-state GET still in flight when the test clicks **Hide**. A failed mutation restores the previous state and clears the busy flag. If the initial GET then completes, its state guard accepts the response and repaints the actions, clearing the mutation retry button. The browser test now waits for the initial read to paint the action's `aria-pressed` value before testing rollback. The For you portion waits for the same readiness signal. Test timeouts are unchanged. [Failed attempt](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47528123851/attempts/1)

## Verification

- Web task CI passed. `npm test` in `web` ran 111 tests with zero failures, including the timeline unit test. Typecheck, build and the browser checks passed. [Web run 47532019861](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47532019861)
- API task CI passed. `npx playwright test browser/tracker.spec.ts --output=test-results/production-tracker` passed all 12 tests against a production Worker build and a connected fixture API. The same browser spec passed in the connected suite. Reviewed the dark mobile editor and light desktop board screenshots. [API run 47532019755](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47532019755) · [Tracker screenshots](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47532019755/artifacts/15938136809)
- The browser regression backdates an application, changes the status to Rejected, and checks the Applied step immediately after saving. It then clears the date and checks the recorded-day fallback. The tracker browser tests use America/Los_Angeles to detect day shifts and check the board/list next-step date.
- Local checks were reads, Git operations and `git diff --check`. All test execution is in GitHub Actions.
