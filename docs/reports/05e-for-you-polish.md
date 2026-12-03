# 05e — For you polish

2026-12-04. Branch `task/05e-for-you-polish`, based on the audited 05d commit
`c62ba5c04a9d2561f6ec7453dbfb46f68fca0380`.

## Progress

- API and web passed on `42520d2907b5b7056d4017ff5bcc22d7e5691abe`, the latest commit
  touching either workflow's code or tests. Later commits record the documentation and evidence.
- The first web run on `db0c46e` found a type error in the editor toggle. Commit `42520d2`
  corrected the toggle and formatted the Java test fixture. The two earlier API runs were
  superseded by newer pushes.
- All 12 requested screenshot states were verified from the production-connected artifact.

## What changed

In signed-in Jobs, choose **For you**. **Best match** orders each band by descending match
percentage, then newest listing and stable job ID. **Newest** keeps the previous order within each
band. Each change starts a fresh snapshot. Continuations send the same sort with the cursor. The API
rejects invalid sort values with `400 invalid_matching_filters` and mismatched sort and cursor with
`409 matching_filters_changed`.

The compact chips are the visible filter summary. **Edit search** opens **Your search** inline in the
list column. Per-line **Edit** focuses its control. **Edit filters** opens the full form, and
**Apply filters** returns to the overview. The editor also holds the default, reset and named-search
controls. Chips and editor lines keep acronyms such as **Delhi NCR**. All jobs uses its existing rail.

The current sort travels in the JSON body. V005's existing search documents store it with the default
and named searches. Older documents without a sort use **Best match**, as does **Reset to my profile**.
The matching and search routes use `private, no-store`. The open view keeps drafts, results and
cursors in memory. Search state stays out of URLs and browser storage.

## Verification

Builds, tests and browser captures run in GitHub Actions. The API workflow uses its isolated Postgres
fixture and exercises the development and production Worker against that fixture. The web workflow
runs the unit tests, type checking, builds, browser gates and private-output checks.

```bash
git diff --check c62ba5c...HEAD
gh run list --branch task/05e-for-you-polish --event push \
  --json headSha,name,status,conclusion,databaseId,url

# API workflow
mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify

# Connected development Worker, from web/
npm run test:browser -- --output=test-results/connected

# Web workflow, from web/
npm test
npm run typecheck
npm run build
npm run test:browser
node --experimental-strip-types scripts/check-private-output.ts
```

The API integration test uses same-band jobs with different scores and dates, tied listings and a
newer job in a lower band. It verifies both page orders and sort-bound cursors. Connected Playwright
checks that the default and a named search restore different sorts, that sort changes start at page
one and that continuations reuse the sort. It exercises the inline editor and checks for horizontal overflow.

### Final evidence

- **API** passed 139 Maven tests and 150 browser cases each against the development Worker and
  production Worker. The connected selections skipped 18 and 8 cases respectively. The production
  step runs `npx playwright test` with the spec list in `.github/workflows/api.yml`, including
  `browser/for-you.spec.ts`, and `NAUKRI247_WORKER_BUILD=production`. Role isolation, the jar checks,
  saved-list fallback, and stopped-API cases also passed. [API workflow](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47191513217)
- **Web** passed 101 unit tests, type checking, the Worker build, 16 preview browser cases, two
  production fallback browser cases, and the private-output checks. [Web workflow](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47191513426)
- **Captures** use the production Worker and synthetic CI accounts. The 12 requested PNGs are
  `for-you-best-match-chips-*`, `for-you-newest-chips-*` and `for-you-editor-open-*`, each in
  dark and light at 360 × 900 and 1440 × 900. The same Strong match jobs appear 88% first
  with Best match and 80% first with Newest. The browser also checked horizontal fit at 1920 CSS px.
  [Production For you captures](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47191513217/artifacts/15769800920)

The task diff passed Git whitespace validation. The added-line scan for private keys, GitHub and
OpenAI tokens, AWS access keys and credential-bearing URLs found zero matches. The worktree was used
for editing, Git and CI evidence inspection. Only the task branch was pushed.

## Joint release order

Release **05d and 05e together** from the verified candidate.

1. Back up the primary Azure PostgreSQL database and verify the restore point.
2. Install and start the API jar. Flyway applies `V005__search_preferences.sql` on startup. Verify
   API health, the release SHA and successful V005 migration.
3. Release the Worker from the same candidate. Smoke-check both sort orders and saved search
   persistence in a signed-in session.

Release remains pending. MA-8 outage snapshots and the MA-9 release-environment latency measurement
remain open from 05c and 05d.
