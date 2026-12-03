# 05e — For you polish

2026-12-04. Branch `task/05e-for-you-polish`, based on the audited 05d commit
`c62ba5c04a9d2561f6ec7453dbfb46f68fca0380`.

## Progress

- The API sort, saved sort, compact chips and on-demand editor are implemented.
- The first web run on `db0c46e` found a type error in the editor toggle. Commit `42520d2`
  corrected the toggle and formatted the Java test fixture.
- API and web verification and the capture review are in progress.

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

## Joint release order

Release **05d and 05e together** from the verified candidate.

1. Back up the primary Azure PostgreSQL database and verify the restore point.
2. Install and start the API jar. Flyway applies `V005__search_preferences.sql` on startup. Verify
   API health, the release SHA and successful V005 migration.
3. Release the Worker from the same candidate. Smoke-check both sort orders and saved search
   persistence in a signed-in session.

Release remains pending. MA-8 outage snapshots and the MA-9 release-environment latency measurement
remain open from 05c and 05d.
