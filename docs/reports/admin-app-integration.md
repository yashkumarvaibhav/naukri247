# Admin app integration

## Progress

- 2026-12-07. Combined the audited owner dashboard, signed-in accessibility checks, and crawl history panel on `task/admin-app-integration`, starting from `9181a83`.
- Combined code commit `f66c1af1a3cd813ec407af7dd87ec26245f3f2d1`. This report does not change product or test files.
- API, web, ops, and ops crawl operations were run on that commit. The first API attempt failed one unchanged desktop walkthrough on its 120-second limit. The rerun of that same commit passed. Not merged.

## What was combined

| Tip | SHA | Role |
|---|---|---|
| Base | `9181a832d782de4b66085eb99b1359ece9425655` | Worktree start. Same commit as `origin/main`. |
| Owner dashboard | `eef80262e8b40374b09a264826ca99a496a90d9e` | Audited KPI dashboard |
| Accessibility checks | `393f21c55f63b097f69ceff9a4031ee65387913b` | Audited Jobs, Profile, and Tracker checks |
| Crawl history | `a3bb586b3f198d1f636c028012c86c23d9a3b7cf` | Audited standalone panel. Ancestor `20c79f8` is the admin foundations integration |

`98b1672` (`task/admin-live-dau-mau`) is not an ancestor and none of its live activity files are in this tree. Crawl history stays a standalone module: `web/src/index.ts` does not import it, and the panel tests still require that.

`docs/TRACEABILITY.md` keeps every section those three tips added, in this order, and then the base text from the existing heading onward:

- `## admin-v1 — Owner dashboard`
- `## 08a — Signed-in Jobs, Profile and Tracker accessibility`
- `## Admin crawl history panel (D-151)`
- `## Admin crawl operations (D-149)`
- `## Admin analytics metrics (D-149, no SPEC id yet)`
- `## 22d — Scroll-led public homepage`

From that 22d heading through the end of the file, the text matches `9181a83`. The homepage heading in `web/src/render.ts` is unchanged: `Tech jobs in India. Matched to you.`

## Source check

Checked on `f66c1af1a3cd813ec407af7dd87ec26245f3f2d1`.

Dashboard product and tests match `eef8026`:

```bash
git diff --exit-code eef8026 f66c1af1a3cd813ec407af7dd87ec26245f3f2d1 -- \
  .github/workflows/api.yml api docs/SPEC.md docs/UX-SPEC.md \
  docs/reports/admin-v1-dashboard.md web/browser/admin-dashboard.spec.ts \
  web/src/accounts.test.ts web/src/accounts.ts web/src/admin.test.ts web/src/admin.ts \
  web/src/http.test.ts web/src/http.ts web/src/render.ts web/src/styles.ts
```

Accessibility tests match `393f21c`:

```bash
git diff --exit-code 393f21c f66c1af1a3cd813ec407af7dd87ec26245f3f2d1 -- \
  docs/reports/08a-app-accessibility.md web/browser/for-you.spec.ts \
  web/browser/live-jobs.spec.ts web/browser/profile-view.spec.ts \
  web/browser/profile.spec.ts web/browser/tracker.spec.ts web/browser/workspace.spec.ts
```

Crawl history, crawl operations, and fixture analytics match `a3bb586`:

```bash
git diff --exit-code a3bb586 f66c1af1a3cd813ec407af7dd87ec26245f3f2d1 -- \
  .github/workflows/ops-crawl-operations.yml ops web/fixtures \
  web/browser/crawl-history-panel.spec.ts web/scripts/render-crawl-history-preview.ts \
  web/src/analytics-metrics.test.ts web/src/analytics-metrics.ts \
  web/src/crawl-history-panel.css.ts web/src/crawl-history-panel.test.ts \
  web/src/crawl-history-panel.ts docs/analytics-collection-proposal.md \
  docs/reports/admin-analytics-metrics.md docs/reports/admin-crawl-history-panel.md \
  docs/reports/admin-crawl-operations.md docs/reports/admin-foundations-integration.md
```

The only path that differs from each individual tip is `docs/TRACEABILITY.md`, which holds the union above. The file list versus `9181a83` is exactly the union of the three tips. Each command produced no diff.

## CI evidence

All runs are for `f66c1af1a3cd813ec407af7dd87ec26245f3f2d1` on `task/admin-app-integration`. No other branch was pushed. Crawler workflows did not run because `crawler/**` and `data/**` did not change.

| Workflow | Run | Result |
|---|---|---|
| api (task) | [47766765860](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47766765860) | success on attempt 2 |
| web (task) | [47766765756](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47766765756) | success |
| ops | [47766765682](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47766765682) | success |
| ops crawl operations | [47766765800](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47766765800) | success |

- **api (task), attempt 1.** Job `api / accounts` failed at 2026-12-07T07:00:50Z in `Connected Worker-to-API account flows at 360px and desktop`. `browser/owner-walkthrough.spec.ts` reached its 120-second limit on the desktop project while clicking **Light theme** in the last viewport. That spec is unchanged from `9181a83` and from `eef8026`. The same step reported 211 passed and 1 failed. Maven had already reported `Tests run: 181, Failures: 0, Errors: 0, Skipped: 0` and `BUILD SUCCESS`.
- **api (task), attempt 2.** The failed job was rerun on the same SHA. Job `api / accounts` ([146459310526](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47766765860/job/146459310526)) completed 2026-12-07T07:21:59Z. Maven reported `Tests run: 181, Failures: 0, Errors: 0, Skipped: 0`, including `AdminOverviewIntegrationTest` (`Tests run: 5`), and `BUILD SUCCESS`. Connected account flows reported `212 passed`. The production connected suite, which includes the dashboard and accessibility specs, reported `192 passed`. The same owner-walkthrough test completed. The jobs-down and stopped-API steps passed.
- **web (task).** Job `web / preview` ([146453630986](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47766765756/job/146453630986)) completed 2026-12-07T06:50:52Z. The `test` step reported `# tests 144`, `# pass 144`, `# fail 0`, including `IST calendar days change at 00:00 IST, including month boundaries`. Browser checks ran the crawl history panel at 360 px and 1280 px and reported `44 passed` and `202 skipped`. `typecheck` and `build` succeeded. `web / release-gate-probe` succeeded. `landing-before` was skipped because this is not `task/22c-landing-restore`.
- **ops.** Job `safety-net` ([146453630068](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47766765682/job/146453630068)) completed 2026-12-07T06:50:17Z. shellcheck, retention, heartbeat, the role and migration setup, the backup round trip, and the systemd unit check all succeeded.
- **ops crawl operations.** Job `summary` ([146453630995](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47766765800/job/146453630995)) completed 2026-12-07T06:49:09Z. `python3 -m unittest discover -s ops/tests -p 'test_crawl_operations.py' -v` reported `Ran 11 tests in 0.239s` and `OK`.

## Scope

This branch stops at the merge candidate. `main` was not updated, and no pull request was opened.
