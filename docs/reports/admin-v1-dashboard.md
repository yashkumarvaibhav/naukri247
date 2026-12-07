# admin-v1 — Owner dashboard

## Progress

- The dashboard and its tests are on `task/admin-v1-dashboard` at `0f1eac17c96aa958f4a97e3707a556b625c735bc`.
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

The chart labels each IST day. At 360 px the days are rows. From 720 px they are vertical bars. The
donut legend states each hiring system's exact count out of the tracked-board total. An empty roster
says there are no tracked boards. A failed read has its own unavailable state.

## How to run

Tests run in GitHub Actions on this task branch. `api-task.yml` runs the API suite, including
`AdminOverviewIntegrationTest`, and the connected Playwright file `browser/admin-dashboard.spec.ts`.
`web-task.yml` runs `web/src/admin.test.ts`, `accounts.test.ts` and `http.test.ts`. The CI owner id is
the synthetic value `424242424242`. No production database is used.

## Screenshots

The production-connected browser job writes these files and uploads them as
`naukri247-admin-dashboard-0f1eac17c96aa958f4a97e3707a556b625c735bc`:

- `admin-dashboard-dark-mobile-360.png`
- `admin-dashboard-light-mobile-360.png`
- `admin-dashboard-dark-desktop-1280.png`
- `admin-dashboard-light-desktop-1280.png`

[Screenshot artifact](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47738698287/artifacts/16026672164)

## Commit and CI

Tested commit: `0f1eac17c96aa958f4a97e3707a556b625c735bc` on `task/admin-v1-dashboard`.

- [Web task run 47738698314](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47738698314) succeeded, including typecheck and the worker unit tests.
- [API task run 47738698287](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47738698287) succeeded. The first attempt passed the API suites and the owner-dashboard browser checks. One existing For you desktop check failed to find a match score after a profile save. The rerun of that job succeeded, and the screenshot artifact above is from that green run.

No production database, merge, or release was used.

## Open issues

None in this round. Analytics collection, production data access, crawler changes, admin writes,
provider changes, merges and releases were not part of the work.
