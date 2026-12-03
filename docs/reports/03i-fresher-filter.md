# 03i Fresher-friendly jobs

Branch `task/03i-fresher-filter` starts from live main `f44ebf9` on 2026-12-03.

## Progress

- Migration 016 appends the crawler flag and its whitelisted reason to the existing published view.
- The signed-in API uses the flag for the list count and keyset pages and returns both fields on cards and detail.
- The Worker adds the filter, reason badges and facts, and a clear action for zero matching results.
- The API workflow runs the connected browser spec on both Worker builds and collects the production captures.

## Behavior

Sign in and choose **Fresher-friendly** below Keywords. The URL carries `fresher=1` through paging
and the job panel's return link. The filter applies together with keywords, field, years and job type.
The same checkbox and **Show jobs** submit a GET request with JavaScript off. If the result is empty,
**Clear fresher filter** turns off that checkbox and keeps the other filters. The packaged snapshot
has no fresher flags, so the saved-list fallback announces that this filter is paused.

The view publishes all nine reason codes emitted by extraction v3. Cards and details use the four
labels in UX-SPEC §5. The numeric **0–1 years** label describes the qualifying minimum. The employer's
range or month value stays in the experience field. The job card shares the **Internship** chip when it
also labels the job type. The signed-out preview still returns only title and company.

016 keeps the columns and row eligibility of 012 and preserves its grants through
`CREATE OR REPLACE VIEW`. 013 defines its own catalog view. 014 reads named, existing columns from
the published view. Neither is a dependency for 016.

## Release order

Apply migration 016 before installing the API jar. The jar selects the new columns on every
signed-in jobs read. Apply the migration using the normal crawler migration command during an
authorized release.

## Verification

Builds and tests run in GitHub Actions. The API workflow applies crawler migrations to its isolated
PostgreSQL fixture, runs Maven verification, runs `ops/verify-api-role.sql` as the API login, and
exercises the dev and built Workers with Playwright. The web workflow runs `npm test`,
`npm run typecheck`, the Worker build and browser tests. The crawler workflow runs its vet,
staticcheck, gosec, govulncheck, benchmark and race gates, then builds linux/amd64 and linux/arm64.

The production spec checks the toggle and clear action without document navigation, verifies all
four badge labels and the detail fact, exercises the GET form with JavaScript off, and checks the
title/company preview of a flagged job. Both themes are checked for horizontal overflow at 360,
1280, 1440 and 1920 CSS px. Capture files at 360 and 1440 cover filter off and on, badges, detail and
empty results. They use the CI job fixture.

The list and detail integration tests and API role verification passed on `bc6cee4`. The web and
crawler workflows also passed on that commit. Earlier feedback found an incomplete synthetic paging row,
an older card response assertion, and a badge markup assertion. The first browser pass also caught
selectors that treated inline CSS as content, could not find the checkbox when the mobile rail was
closed, or matched both the job type and fresher facts. The tests now check rendered badge markup,
the checkbox state after clearing, and the named Job type fact.
[API](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47021688077) ·
[Web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47021688115) ·
[Crawler](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47021688153)

Use the branch commit and its push runs to retrieve the exact revision's evidence.

```bash
git status --short --branch
gh run list --branch task/03i-fresher-filter --commit "$(git rev-parse HEAD)" --event push \
  --json headSha,name,status,conclusion,databaseId,url
gh run download API_RUN_ID -n "naukri247-fresher-filter-$(git rev-parse HEAD)"
```

[Branch Actions](https://github.com/yashkumarvaibhav/naukri247/actions?query=branch%3Atask%2F03i-fresher-filter)
