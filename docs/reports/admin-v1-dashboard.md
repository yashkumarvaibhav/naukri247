# admin-v1 — Owner dashboard

## Progress

- Audit fixes for the account snapshot, the interrupted overview body, and the chart and freshness layout
  are on `task/admin-v1-dashboard`. The tested code is `40b9deecdd109f57492884131a2cba994345755c`.
- API and web task runs for that commit succeeded. This file records those runs. It does not merge or release.

## What changed

The first read-only owner dashboard. `GET /api/admin/overview` and the unlisted page `/admin` show
aggregate account and published-catalog numbers. There is no account list, no new cookie, no crawler
change and no admin write.

Access uses the existing gateway and the completed sign-in session. `NAUKRI247_OWNER_ACCOUNT_ID` is
optional and is read on each admin request. An empty or non-canonical value does not stop the rest of
the API. A missing session is `401 signed_out`. A locked or deleting account is `403 account_unavailable`.
Any other non-owner, including a missing setting, is `403 forbidden`. A query is rejected only after the
caller is the owner, as `400 invalid_request`. Headers such as `X-Naukri247-Owner` are ignored.

The API and the Worker send `Cache-Control: private, no-store` on success and on errors. Dashboard HTML,
including the denied and unavailable pages, does the same and sends `Referrer-Policy: no-referrer`.
Signed-out visitors go to `/signin?next=%2Fadmin`.

## Metric definitions

Windows are inclusive Asia/Kolkata calendar dates. Seven days means today and the previous six dates.
Thirty days means today and the previous twenty-nine dates. A timestamp uses its IST date.

| Metric | Meaning |
|---|---|
| Verified accounts | Current `app.users` rows. Pending sign-up is not an account. |
| New verified accounts, 7 and 30 days | Rows whose `email_verified_at` falls on an IST date in the window. |
| Sign-in activity, 7 and 30 days | Distinct current accounts whose latest recorded sign-in, `last_login_at`, falls in the window. Not a session count. |
| Signup chart | One count for each of the 30 IST dates, including zeros. The 7-day total is the last seven days. The 30-day total is the whole series. |
| Published jobs, companies, full-time, internships, freshness | The same relations as `GET /api/stats`. |
| Companies tracked and boards by hiring system | `jobs.published_coverage_boards`, the same relation as `GET /api/coverage`. The donut denominator is the sum of `systems[].boards`. |

Locked accounts, and accounts marked deleting, stay in the counts until the row is removed. Deleting an
account removes it from the current total, every signup day and sign-in activity. These totals do not
keep a tombstone. Opening the dashboard extends the session's last-seen time and does not change
`last_login_at`. The onboarding queue is not part of the catalog figures. A catalog field that cannot
be read is null and the page says Unavailable. The page returns aggregates and timestamps only.

The verified total, both sign-in windows and the 30 signup days are one repeatable-read snapshot. A
deletion that commits during that read cannot make the signup series disagree with the current total.
Catalog reads stay outside the snapshot. A rejected, interrupted or malformed overview body is the
private unavailable page, and the partial body is not shown.

KPI labels in a row share one grid area, so the large numbers line up when a label wraps. A desktop
row holds four cards. At 360 px the cards are two across, and catalog freshness uses the full width.
Freshness times and the Unavailable label stay on one line.

The chart keeps every IST day's exact count. At 360 px the days are a compact grid. From 720 px the
bars share one baseline and the date ticks stay horizontal. The donut legend states each hiring system's exact count out of the tracked-board
total. An empty roster says there are no tracked boards. A failed read has its own unavailable state.

## How to run

Tests run in GitHub Actions on this task branch. `api-task.yml` runs the API suite, including
`AdminOverviewIntegrationTest`, and the connected Playwright file `browser/admin-dashboard.spec.ts`.
`web-task.yml` runs `web/src/admin.test.ts`, `accounts.test.ts` and `http.test.ts`. The CI owner id is
the synthetic value `424242424242`. No production database is used.

## Screenshots

The production-connected browser job writes one capture for each theme, width and freshness state.
Each capture uses several IST signup days. `unavailable` shows the freshness label Unavailable.
`populated` shows `2026-12-06 13:45 IST`.

- `admin-dashboard-dark-mobile-360-unavailable.png`
- `admin-dashboard-light-mobile-360-unavailable.png`
- `admin-dashboard-dark-mobile-360-populated.png`
- `admin-dashboard-light-mobile-360-populated.png`
- `admin-dashboard-dark-desktop-1280-unavailable.png`
- `admin-dashboard-light-desktop-1280-unavailable.png`
- `admin-dashboard-dark-desktop-1280-populated.png`
- `admin-dashboard-light-desktop-1280-populated.png`

[Screenshot artifact](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47749882540/artifacts/16030490943)

## Commit and CI

Tested code: `40b9deecdd109f57492884131a2cba994345755c` on `task/admin-v1-dashboard`.

- [Web task run 47749882582](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47749882582) succeeded, including typecheck and the worker unit tests.
- [API task run 47749882540](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47749882540) succeeded, including `AdminOverviewIntegrationTest`, the owner and ordinary-user browser checks, and the eight captures above.

An earlier commit on this branch, `d0f72c1`, left the CI outage-catalog file in place after the populated freshness capture. `40b9dee` removes that file after the capture. The green runs above are for `40b9dee`.

No production database, merge, or release was used.

## Open issues

None in this round. Analytics collection, production data access, crawler changes, admin writes,
provider changes, merges and releases were not part of the work.
