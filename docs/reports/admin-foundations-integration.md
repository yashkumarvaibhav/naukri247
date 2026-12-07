# Admin foundations integration

## Progress

- 2026-12-07. Combined the audited crawl-operations tip and the fixture-analytics tip on `task/admin-foundations-integration`, starting from `origin/main` `9181a83`.
- Combined code commit `f8b37dfa80b2a3f69bdc862f5a81ac662dd2e8f2`. Parents are `91b0648ac8e14fffe75af3334af39ce24aba2815` and `91fa35f031bfc563fe36c9e4afeee8d73ebb76d1`.
- Ops, ops crawl operations, web (task), and api (task) all succeeded on that commit. This report does not change `ops/` or `web/`.
- Not merged. The branch is a merge candidate for an independent audit.

## What was combined

| Tip | SHA | Role |
|---|---|---|
| Base (`origin/main`) | `9181a832d782de4b66085eb99b1359ece9425655` | Worktree start |
| Crawl operations | `91b0648ac8e14fffe75af3334af39ce24aba2815` | First parent |
| Fixture analytics | `91fa35f031bfc563fe36c9e4afeee8d73ebb76d1` | Second parent |

`docs/TRACEABILITY.md` kept both new sections and restored the heading the analytics tip had dropped:

- `## Admin crawl operations (D-149)`
- `## Admin analytics metrics (D-149, no SPEC id yet)`
- `## 22d — Scroll-led public homepage`

From that 22d heading through the end of the file, the text matches `9181a83`.

## Source trees

Checked on `f8b37dfa80b2a3f69bdc862f5a81ac662dd2e8f2`.

The ops tree and its workflow match the crawl-operations tip:

```bash
git diff --exit-code 91b0648ac8e14fffe75af3334af39ce24aba2815 f8b37dfa80b2a3f69bdc862f5a81ac662dd2e8f2 -- ops .github/workflows/ops-crawl-operations.yml
```

The web tree matches the analytics tip:

```bash
git diff --exit-code 91fa35f031bfc563fe36c9e4afeee8d73ebb76d1 f8b37dfa80b2a3f69bdc862f5a81ac662dd2e8f2 -- web
```

Both commands produced no diff.

Against the crawl-operations tip, the only other changes are the analytics additions plus the resolved traceability file:

- `docs/TRACEABILITY.md`
- `docs/analytics-collection-proposal.md`
- `docs/reports/admin-analytics-metrics.md`
- `web/fixtures/analytics/example-activity.json`
- `web/src/analytics-metrics.ts`
- `web/src/analytics-metrics.test.ts`

Against the analytics tip, the only other changes are the crawl-operations additions plus the resolved traceability file:

- `.github/workflows/ops-crawl-operations.yml`
- `docs/TRACEABILITY.md`
- `docs/reports/admin-crawl-operations.md`
- `ops/crawl_operations.py`
- `ops/tests/test_crawl_operations.py`
- `ops/tests/fixtures/crawl-operations/example/report-20261201-2130.json`
- `ops/tests/fixtures/crawl-operations/example/report-20261202-0530.json`
- `ops/tests/fixtures/crawl-operations/example/report-20261203-1330.json`

Excluding those intended additions, each comparison to its audited tip is empty. No API or crawler source changed relative to `9181a83`.

## CI evidence

All four runs are `push` events on `f8b37dfa80b2a3f69bdc862f5a81ac662dd2e8f2` (`task/admin-foundations-integration`). No other ref was pushed.

| Workflow | Run | Result |
|---|---|---|
| ops crawl operations | [47748200477](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47748200477) | success |
| ops | [47748200440](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47748200440) | success |
| web (task) | [47748200512](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47748200512) | success |
| api (task) | [47748200470](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47748200470) | success |

- **ops crawl operations.** Job `summary` ([146394744986](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47748200477/job/146394744986)) completed 2026-12-07T04:17:26Z. `Python 3.12.3`. `python3 -m unittest discover -s ops/tests -p 'test_crawl_operations.py' -v` reported `Ran 11 tests in 0.197s` and `OK`.
- **ops.** Job `safety-net` ([146394745104](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47748200440/job/146394745104)) completed 2026-12-07T04:18:43Z. shellcheck, retention, heartbeat, the role and migration setup, the backup round trip, and the systemd unit check all succeeded. Triggered because `ops/**` changed. No API code changed.
- **web (task).** Job `web / preview` ([146394746098](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47748200512/job/146394746098)) completed 2026-12-07T04:19:11Z. The `test` step reported `# tests 131`, `# pass 131`, `# fail 0`, including `IST calendar days change at 00:00 IST, including month boundaries` and `a missing activity day is not a measured zero, and it withholds partial windows`. `typecheck`, `build`, and the browser steps succeeded. `web / release-gate-probe` succeeded. `landing-before` was skipped because this is not `task/22c-landing-restore`.
- **api (task).** Job `api / accounts` ([146394745102](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47748200470/job/146394745102)) completed 2026-12-07T04:35:57Z. Triggered because `web/**` changed. Maven reported `Tests run: 176, Failures: 0, Errors: 0, Skipped: 0` and `BUILD SUCCESS`. No API source changed.

## Scope

This branch stops at the merge candidate. `main` was not updated, and no pull request was opened.
