# 05g Personal match scores in All jobs

## Progress

- Implemented and added regression coverage on `task/05g-all-jobs-match-score` from `ecdd033`.
- GitHub Actions verification pending.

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
  list. Display seniority and the fixed global receipts are independent of those cohorts.

## Verification

- Push the task branch to run `api (task)` and `web (task)`. The API workflow runs Maven with
  isolated PostgreSQL, including the published views, and runs the connected Playwright suites.
  The web workflow runs the unit suite, typecheck, Worker build and standalone browser checks.
- `MatchingJobsIntegrationTest` covers same-input scores and evidence, reactive profile input,
  known mismatches, first and second Browse pages, query filtering, scoring-only failure and
  session boundaries. Its executive fixtures check SQL eligibility against Java evaluation for
  all four company-only cohorts and verify score parity through both HTTP list endpoints.
- `for-you.spec.ts` exercises both views, saved and working-copy filters, paging, a Profile save,
  session loss, sign-out history and the anonymous preview at 360 and 1280 px.
- `jobs-fallback.spec.ts` checks that the saved catalog renders unscored cards during a jobs outage.

## Release scope

Verification uses synthetic fixtures in GitHub Actions. The task branch is the publication target.
