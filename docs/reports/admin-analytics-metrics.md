# Admin analytics metrics

## Progress

- 2026-12-07. Started on `task/admin-analytics-metrics` from `9181a83` in this worktree.
- Calculator, synthetic fixture, and collection proposal are in `7f307726396f8e65bf919a67cc5feb6a19dd97b2`.
- Web and API task workflows passed on that commit. This report's evidence commit does not change `web/`.

## Metric definitions

The calculator is `web/src/analytics-metrics.ts`. It is not imported by the Worker. Inputs are synthetic fixtures. Outputs are counts and metric states. The same words are exported as `ACTIVITY_METRIC_DEFINITIONS`.

Active means a test account has at least one accepted event on that IST calendar day. The accepted events are `page_view`, `search_submit`, `job_open`, `apply_click`, `save`, and `tracker_action`. A signup does not make an account active. An Apply click counts as a click. It does not count as a submitted application, and it is not a tracker action. The identity is the test account id. Two devices with one account are one account. One event id is one event; the same id with different contents is rejected.

Days are IST calendar days (`Asia/Kolkata`, UTC+05:30, no daylight-saving time). A day starts at 00:00 IST, which is 18:30 UTC on the previous UTC date. Windows end on the chosen report day and include that day:

| Metric | Window |
|---|---|
| DAU | The report day. |
| WAU | The report day and the six preceding IST days. |
| MAU | The report day and the twenty-nine preceding IST days. |

DAU, WAU, and MAU count distinct accounts with a qualifying event on any day in the window. The window is reported only when every day in it was observed. DAU/MAU uses DAU as the numerator and MAU as the denominator. It is measured only when both windows were fully observed and MAU is greater than zero. A fully observed MAU of zero makes the ratio undefined (`zero_denominator`), not zero. A measured DAU of zero over a positive MAU is the ratio 0/MAU.

Daily totals count deduplicated events, not people: page views, submitted searches, job opens, Apply clicks, saves, and tracker actions.

Repeat-activity retention takes accounts active on the cohort day. Signup-cohort retention takes accounts whose signup falls on the cohort day. D1 is the next IST day. D7 is seven IST days after the cohort day, not "any time within seven days". The denominator is the cohort size. The numerator is how many of those accounts are active on the return day.

States:

- **Measured zero.** The required days were observed and the count is 0.
- **Missing.** A required observation day is absent. The count is omitted, not stored as 0. A window that contains a gap is missing as a whole, not filled with the days that were present.
- **Undefined.** The required days were observed and the denominator is 0, so a ratio is not 0.
- **Immature.** The retention return day is after the report day, so the rate is omitted rather than stored as 0.

## Example aggregate output

Fixture: `web/fixtures/analytics/example-activity.json`. Report day `2026-12-07`. Every IST day from `2026-11-07` through `2026-12-07` is observed. The 30-day series itself starts on `2026-11-08`. Account `acct-a5` acts at `2026-11-07T18:29:59.999Z` (still 7 November IST) and is outside MAU. Account `acct-a4` acts at `2026-11-07T18:30:00.000Z` (8 November IST, the first MAU day). Account `acct-a3` acts at `2026-11-30T18:30:00.000Z` (1 December IST, the first WAU day). The repeated `evt-a1-apply-2` counts once. `acct-a6` uses two device ids and counts once.

```json
{
  "reportDay": "2026-12-07",
  "timezone": "Asia/Kolkata",
  "windows": {
    "dau": { "start": "2026-12-07", "end": "2026-12-07", "days": 1 },
    "wau": { "start": "2026-12-01", "end": "2026-12-07", "days": 7 },
    "mau": { "start": "2026-11-08", "end": "2026-12-07", "days": 30 }
  },
  "activeAccounts": {
    "dau": { "status": "measured", "count": 5 },
    "wau": { "status": "measured", "count": 7 },
    "mau": { "status": "measured", "count": 9 },
    "dauOverMau": { "status": "measured", "numerator": 5, "denominator": 9 }
  }
}
```

DAU/MAU for this fixture is 5/9. The 7 December event totals are 2 page views, 1 submitted search, 0 job opens, 3 Apply clicks, 1 save, and 1 tracker action. 5 December was observed and has measured zeros. 8 November repeat-activity D1 is measured 0/2. The signup cohort that day is undefined because nobody signed up. 30 November repeat-activity is 2/3 on D1 and 1/3 on D7. The signup cohort that day is 1/2 on both horizons. 7 December D1 and D7 retention are immature. The other measured days in the 30-day series have zero event totals. `web/src/analytics-metrics.test.ts` asserts this aggregate.

## Collection proposal

The proposal for a later round is [docs/analytics-collection-proposal.md](../analytics-collection-proposal.md). It keeps an allowlisted schema, consent and withdrawal, a cookieless default, an optional first-party preference that starts off, a 45-day raw-event retention proposal, and an explicit exclusion of search text, credentials, and profile data. The live notice is unchanged.

## Tests

`web/src/analytics-metrics.test.ts` covers IST midnight and month boundaries, distinct accounts across devices, duplicate event ids, a missing day versus a measured zero, undefined DAU/MAU, measured 0/MAU, signup-only inactivity, and D1/D7 maturity. GitHub Actions runs it with `npm test` in the web task workflow. Nothing here was run against production.

## CI evidence

Code commit `7f307726396f8e65bf919a67cc5feb6a19dd97b2` on `task/admin-analytics-metrics`.

- Web task workflow [run 47735898209](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47735898209) succeeded. Job `web / preview` completed at 2026-12-07T02:30:42Z. The `test` step passed 131 tests and failed 0, including `IST calendar days change at 00:00 IST, including month boundaries`, `a missing activity day is not a measured zero, and it withholds partial windows`, `an empty observed window is measured zero, and DAU/MAU is undefined when MAU is zero`, `two devices and one account are one active user, and duplicate event ids count once`, `a signup alone is not activity, and D7 stays immature until the return day`, and `conflicting duplicates, unknown kinds, and forbidden fields produce no aggregate`. `typecheck`, `build`, and the browser steps also passed.
- API task workflow [run 47735898118](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47735898118) succeeded on the same commit because `web/**` changed. Job `api / accounts` concluded success. No API code changed.
