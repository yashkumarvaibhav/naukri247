# 05g Personal match scores in All jobs

## Progress

- Implemented and added regression coverage on `task/05g-all-jobs-match-score` from `ecdd033`.
- Standalone web and Maven checks passed on `e8b99bbb1b54403d1066a0c082ec06d7732da19e`.
  The connected development Worker passed. The production Worker run then exposed a sign-out test
  that assumed one exact sign-in URL. The revised test checks the sign-out response, revoked session,
  scrubbed history and public preview.

## Behavior

- The signed-in Browse list keeps its existing search, filters, newest-first order, count and
  cursors. After pagination, the API fetches published matching facts in one query for up to
  20 returned IDs. It prepares skills once from the current profile and uses the effective
  saved default through `SearchPreferences.effectiveDefault`. The same scoring function and
  experience explanation formatter serve both job views.
- A disjoint employer range keeps its weighted percentage and receives at most a Possible
  match band. Its card explains which employer requirement is outside the search. Estimated
  years carry the calibrated label and the same unverified note as For you. For you still checks
  eligibility before ranking. Draft filters and selected named searches are local to For you.
- A missing or incomplete profile, unavailable matching projection or failed score batch returns
  the original Browse page. The list API and Worker HTML use `private, no-store` and vary by
  cookie. The Worker pairs rendered scores with the validated session, clears them on session
  loss and sign-out, and reloads the current Browse page after saved Profile or default edits.
  Share previews, job links and the saved catalog use the existing public facts.
- The company receipt validator accepts `vp`, `avp`, `director`, and `head` with the company-ladder
  method, one employer, at least five posts and valid date and bounds. SQL uses the same cohort
  list. The previously accepted company cohorts remain supported. Display seniority and the fixed
  global receipts are independent of the company receipt cohorts.

## Verification

- Push the task branch to run `api (task)` and `web (task)`. The API workflow runs Maven with
  isolated PostgreSQL, including the published views, and runs the connected Playwright suites.
  The web workflow runs the unit suite, typecheck, Worker build and standalone browser checks.
- `MatchingJobsIntegrationTest` covers same-input scores and evidence, scores after a profile change,
  known mismatches, first and second Browse pages, query filtering, scoring-only failure and
  session boundaries. Its executive fixtures check SQL eligibility against Java evaluation for
  all four company-only cohorts and verify score parity through both HTTP list endpoints.
- `for-you.spec.ts` exercises both views, saving and editing default filters, paging, a Profile save,
  session loss, sign-out history and the anonymous preview at 360 and 1280 px.
- `jobs-fallback.spec.ts` checks that the saved catalog renders unscored cards for a ready profile
  during a jobs outage.

## GitHub Actions evidence

- `npm test` passed 121 unit tests on `e8b99bbb1b54403d1066a0c082ec06d7732da19e`.
  `npm run typecheck`, `npm run build` and the private-build inspection passed. The web job
  passed 32 standalone browser cases, four production cold-cache cases and the mobile landing
  performance check. [Web run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47599369185)
- The first API run surfaced two fixture assertions and a change to the scorer's band contract.
  The next commit corrected the assertions and applied the mismatch badge cap at the Browse
  annotation boundary. [First API run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47599062278)
- The integrated crawler passed vet, staticcheck, gosec, govulncheck, the race suite, the extraction
  sample, company calibration checks, and Linux `amd64` and `arm64` builds on
  `1eb4b967e51bdaacd89ff741dfaf925ebbc648f2`. The crawler and data tree are identical at the later
  05g commits. [Crawler run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47599062270)

## Release scope

Verification uses synthetic fixtures in GitHub Actions. The task branch is the publication target.
