# Admin app and analytics integration

## Progress

- 2026-12-07. Worktree `naukri247-admin-app-analytics-integration` started at main `2d4ab68`.
- Combined code is `f9090022196da849bcce27026f68670b428a2c11` on `task/admin-app-analytics-integration`.
- API and web ran on that commit. Ops, ops crawl operations, and crawler ran on the parent merge `720790e6f4b8106adf94f6a5c32c734c0b8fbf51`. The only change after that parent is the fixture privacy assertion and one traceability sentence. This report does not change product or test files.
- Not merged. Collection stays off. No production release.

## What was combined

| Tip | SHA | Role |
|---|---|---|
| Base | `2d4ab68a227ba7803c9dc7ac2f6199062b888be8` | Current main. Roster in `data/seed_boards.csv` and the public homepage |
| Admin app | `65d8eb520062ff6f5520be4ef920e82122f46de6` | Audited app candidate `task/admin-app-integration` |
| Live analytics | `41b63a29746f0b4774088b637efa4251c4a660c4` | Audited Jobs activity `task/admin-live-dau-mau` |

`data/seed_boards.csv` matches `2d4ab68`. The homepage heading in `web/src/render.ts` is still `Tech jobs in India. Matched to you.` Crawl history stays a standalone module: `web/src/index.ts` does not import it. Signed-in accessibility specs match `393f21c`. Crawl history, crawl operations, and the fixture calculator match `a3bb586`, except `web/src/analytics-metrics.test.ts` now expects the audited Jobs activity privacy notice. That notice is the one from `41b63a2`; the old sentence is gone from `render.ts`.

`docs/TRACEABILITY.md` keeps every section from both tips, in this order, and then the base text from the existing heading onward:

- `## admin-live-dau-mau — Jobs activity`
- `## admin-v1 — Owner dashboard` (includes the aligned KPI row check)
- `## 08a — Signed-in Jobs, Profile and Tracker accessibility`
- `## Admin crawl history panel (D-151)`
- `## Admin crawl operations (D-149)`
- `## Admin analytics metrics (D-149, no SPEC id yet)`
- `## 22d — Scroll-led public homepage`

From that 22d heading through the end of the file, the text matches both tips. The fixture section now records the audited privacy notice.

## Styles

`web/src/styles.ts` keeps the aligned owner KPI grid from `65d8eb5`: two columns, four columns from 900 px, subgrid rows, and `.kpi-body`. It also keeps the Jobs activity rules from `41b63a2`: `.usage-metrics`, `.usage-value`, and the 700 px two-column activity grid. Activity cards sit outside `.owner-kpis` and use their own padding so the subgrid rules do not stretch that section. `web/src/admin.ts` keeps the `.kpi-body` wrapper on the account cards and the Jobs activity section from `41b63a2`.

## Source check

Checked on `f9090022196da849bcce27026f68670b428a2c11`.

Files changed only on the app side since `18e59d2` match `65d8eb5`, except `web/src/analytics-metrics.test.ts` as noted above. Files changed only on the analytics side since `18e59d2` match `41b63a2`. The roster matches main:

```bash
git diff --exit-code 2d4ab68 f9090022196da849bcce27026f68670b428a2c11 -- data/seed_boards.csv
git diff --exit-code 393f21c f9090022196da849bcce27026f68670b428a2c11 -- \
  web/browser/for-you.spec.ts web/browser/live-jobs.spec.ts web/browser/profile-view.spec.ts \
  web/browser/profile.spec.ts web/browser/tracker.spec.ts web/browser/workspace.spec.ts
git diff --exit-code a3bb586 f9090022196da849bcce27026f68670b428a2c11 -- \
  web/src/crawl-history-panel.ts web/src/crawl-history-panel.css.ts \
  web/src/crawl-history-panel.test.ts web/browser/crawl-history-panel.spec.ts \
  web/src/analytics-metrics.ts
```

Collection is off unless the API property is exactly true. `UsageActivity` defaults that property to false. `api/.env.example` leaves `NAUKRI247_USAGE_ACTIVITY_COLLECTION` empty. The API workflow sets it to `false`. No production flag was changed.

## CI evidence

API and web are for `f9090022196da849bcce27026f68670b428a2c11`. Ops and crawler are for `720790e6f4b8106adf94f6a5c32c734c0b8fbf51`. `git diff 720790e6f4b8106adf94f6a5c32c734c0b8fbf51 f9090022196da849bcce27026f68670b428a2c11` is only `docs/TRACEABILITY.md` and `web/src/analytics-metrics.test.ts`. `crawler/**` and `data/**` match `2d4ab68` at both commits. The crawler workflow still started on the first push of this branch. Only this branch was pushed.

| Workflow | Run | Commit | Result |
|---|---|---|---|
| api (task) | [47804109357](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47804109357) | `f909002` | success |
| web (task) | [47804109276](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47804109276) | `f909002` | success |
| ops | [47803521639](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47803521639) | `720790e` | success |
| ops crawl operations | [47803521955](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47803521955) | `720790e` | success |
| crawler (task) | [47803521785](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47803521785) | `720790e` | success |

- **api (task).** Job `api / accounts` ([146577633856](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47804109357/job/146577633856)). Maven reported `Tests run: 196, Failures: 0, Errors: 0, Skipped: 0` and `BUILD SUCCESS`, including `UsageActivityIntegrationTest` (`Tests run: 15`) and `AdminOverviewIntegrationTest` (`Tests run: 5`). Connected account flows reported `214 passed`. The production connected suite, which includes `browser/admin-dashboard.spec.ts` and `browser/usage-intake.spec.ts`, reported `194 passed`. The jobs-down and stopped-API steps passed. The workflow environment sets `NAUKRI247_USAGE_ACTIVITY_COLLECTION` to `false`.
- **web (task).** Job `web / preview` ([146577431101](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47804109276/job/146577431101)). The `test` step reported `# tests 145`, `# pass 145`, `# fail 0`, including `IST calendar days change at 00:00 IST, including month boundaries`. Browser checks ran the crawl history panel at 360 px and 1280 px and reported `44 passed` and `204 skipped`. `typecheck` and `build` succeeded. `web / release-gate-probe` succeeded. `landing-before` was skipped because this is not `task/22c-landing-restore`.
- An earlier web run on `720790e` ([47803521914](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47803521914)) failed one unit test: `definitions name the active events, windows, and denominators` still required the pre-analytics privacy sentence. `f909002` points that check at the audited Jobs activity notice. The API run that had started on `720790e` was cancelled when this commit was pushed.
- **ops.** Job `safety-net` ([146575399551](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47803521639/job/146575399551)). shellcheck, retention, heartbeat, the backup round trip (including the usage-table excludes), and the systemd unit check succeeded.
- **ops crawl operations.** Job `summary` ([146575399935](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47803521955/job/146575399935)). `python3 -m unittest discover -s ops/tests -p 'test_crawl_operations.py' -v` reported `Ran 11 tests in 0.202s` and `OK`.
- **crawler (task).** [47803521785](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47803521785) succeeded. The tree does not change `crawler/**` or `data/**` from `2d4ab68`.

## Scope

This branch stops at the integration candidate. `main` was not updated, no pull request was opened, and Jobs activity collection was not turned on. Promoting main, releasing production, and activating analytics each need a separate approval.
