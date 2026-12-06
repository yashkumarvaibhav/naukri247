# 05f-b Employer experience with Any years

## Progress

- Fixed the audit finding on `task/05f-for-you-experience`, based on `4cbb2ed`.
- Both GitHub Actions workflows passed on `3a7deda6f873605b9360c51f5b587174e36bb532`.

## Behavior

- An explicitly unbounded search keeps the neutral experience contribution. Credible employer
  years retain employer provenance, so the existing weighted percentage determines the band.
  The ranked detail names the employer range and shows that the search has no years comparison.
- Missing and estimated years still receive the uncertainty treatment and limit the band.
  Bounded overlap and eligibility keep the existing rules.

## Checks

- `MatchingTest#unboundedExperienceStaysNeutralAndKeepsItsProvenance` checks neutral points,
  provenance, and bands for employer, missing, and estimated years.
- `AlertPublisherIntegrationTest#legacyUnboundedSearchesPreserveEmployerBandsAndOnlyStrongJobsEnterDigest`
  inserts old default and named documents with explicit null bounds into isolated PostgreSQL,
  reads ranked cards, checks bounded exclusion, and verifies the Strong selection through fake
  email delivery. The Actions workflow keeps live sending off.
- `for-you.spec.ts` checks the saved Any years label and card and detail text at 360 and 1280 px.

## GitHub Actions evidence

- `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify` passed
  172 tests without failures, errors or skips. This includes 23 `MatchingTest` cases and
  13 `AlertPublisherIntegrationTest` cases, with both new regressions passing.
  [API run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47596457527)
- `NAUKRI247_ACCOUNT_CI=1 npm run test:browser -- --output=test-results/connected` passed
  182 browser cases with 22 skipped. The production Worker connected suite passed 168 with
  10 skipped. Both ran the new Any years test at 360 and 1280 px. The complete job also
  passed the outage and Java formatting checks.
  [Connected browser job](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47596457527/job/145914555546)
- The standalone web workflow passed 118 unit tests, type checking, the build, 22 browser
  checks and 4 production cold-cache checks. The API workflow runs the connected browser cases.
  [Web run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47596457541)
