# 06-c Tracker applied date

## Progress

- Implemented on `task/06-c-tracker-applied-date` from `92c043a`. Web and API task CI verification is pending.

## Behaviour

- Saving an applied date refreshes the open editor from the saved entry. Applied steps show that date when present. Clearing it restores the recorded UTC calendar date. Other statuses use their recorded UTC calendar dates.
- The timeline shows the newest displayed day first and keeps newest-recorded first for dates that tie. The API still returns the original recorded days in version order. Status changes still append history in the same transaction.
- Timeline, next-step, closure and retention dates share the same display format, such as **9 Nov 2026**, and the original ISO date in `<time datetime="2026-11-09">`. The formatter uses UTC so a calendar day stays the same in any browser timezone. The editor uses native date inputs, whose appearance follows the browser locale.
- The Applied date field accepts valid future dates. The input has no maximum and the API validates the calendar date without checking it against today.

## Browser timeout

In [API run 47528123851, attempt 1](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47528123851/attempts/1), the mobile Hide rollback test reached **Try again**, but the click log shows the button became unstable and detached. The initial job-state GET could still be in flight when the test clicked **Hide**. A failed mutation restores the previous state and clears the busy flag. If the initial GET then completes, its state guard accepts the response and repaints the actions, clearing the mutation retry button. The browser test now waits for the initial read to paint the action's `aria-pressed` value before testing rollback. The For you portion waits for the same readiness signal. Test timeouts are unchanged.

## Verification

- GitHub Actions runs `npm test` in `web` for the timeline unit test. API task CI runs `npx playwright test browser/tracker.spec.ts --output=test-results/production-tracker` against a production Worker build and a connected fixture API. The same browser spec also runs in the connected suite.
- The browser regression backdates an application, changes the status to Rejected, and checks the Applied step immediately after saving. It then clears the date and checks the recorded-day fallback. The tracker browser tests use America/Los_Angeles to detect day shifts and check the board/list next-step date.
- Local checks were reads, Git operations and `git diff --check`. All test execution is in GitHub Actions.
