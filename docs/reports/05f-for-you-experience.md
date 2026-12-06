# 05f For you experience controls

## Progress

- Implementation and regression cases are on `task/05f-for-you-experience`, based on
  `669c8c5` above audited Ashby commit `8935ebd`.
- The API and web workflows passed on `84a19f9e803542f29e296bb8c298b658fdb787d6`. Live email
  delivery stayed disabled in GitHub Actions.

## Behavior

- Profile shows the saved matching total, the calculated full-time total and internship
  time. Edit Experience places the optional override first. Clearing it uses the calculated total.
- For you shows the active years range and its source. **Use profile years** applies the Profile
  range to the working search. The existing save controls persist that choice for a default or
  named search. The existing Profile-derived range is zero through the rounded-up effective
  total, capped at 60. Explicit null and numeric bounds preserve the meaning of earlier records.
- **Use estimated experience in filters** defaults off. When on, a calibrated suggestion is
  tested for overlap in the absence of employer years. This includes the fixed global receipts
  and company receipts with a valid title cohort, date and sample of at least five postings.
  Both use the existing Naukri24x7 suggested label. The unknown-experience control applies to
  rows without usable years under the selected mode. Employer bounds take precedence over
  the fresher filter. Browsing and digest candidate eligibility share this rule.
- Role fit uses target-role overlap. Confidence in a title classification adds no points.
  An estimate can contribute to the weighted percentage. Only an employer range can verify
  experience fit against the active range for a Good or Strong band. The card and job detail
  show the uncertainty alongside the percentage.

## Checks

- `MatchingTest` covers the VP / Senior Principal example, VP, AVP, Director and Head without
  number evidence, role overlap, credible employer evidence, optional estimates and fresher conflicts.
- `MatchingJobsIntegrationTest` covers saved and legacy ranges, digest candidate parity, the
  2-year search against a 5–7 estimate, invalid calibration evidence, employer precedence,
  the 0–1-year regression cases and cursor binding.
- `TestTitleSeniorityAndSuggestions` exercises the report's mixed title and the distinct
  VP, AVP, Director and Head titles without company or employer years.
- `for-you.spec.ts` exercises the Profile override, range source, estimate option and restore
  on a connected Worker and API, with keyboard interaction and a 360 px layout check.

## GitHub Actions evidence

- `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify` ran 170 tests
  against the isolated PostgreSQL 18 fixture. Zero failures, errors or skips. This includes
  22 `MatchingTest`, 13 `MatchingJobsIntegrationTest` and 12 `AlertPublisherIntegrationTest`
  cases. [API run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47594574416)
- The API workflow's `NAUKRI247_ACCOUNT_CI=1 npm run test:browser -- --output=test-results/connected`
  passed 180 cases (22 skipped). The production Worker connected run passed 166 cases (10 skipped).
  Both ran the new For you test at 360 and 1280 px. The complete workflow also passed isolation,
  outage and Java formatting checks. [Browser job](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47594574416/job/145908523549)
  [Production For you screenshots](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47594574416/artifacts/15964981414)
- The web workflow passed `npm test` (118), `npm run typecheck`, `npm run build`,
  `npm run test:browser` (22 standalone browser checks), four production cold-cache browser
  checks and the empty production fallback build verification. The isolated API workflow runs
  the connected browser cases. [Web run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47594574402)
- The crawler workflow passed `go test -race ./...`, analyzers and both Linux architecture builds
  on `70adccb9ac6911207cb1a17193900c636727f2e5`, whose crawler tree matches the API and web
  test commit. [Crawler run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47593559386)

## Scope

- The experience eligibility cases use synthetic records in the published PostgreSQL
  projection. Extracting missing employer-wide experience from stored postings is tracked
  separately under the senior experience evidence task.
- Actions runs start on pushes to the task branch. The API and web jobs use isolated fixtures
  and the API workflow keeps `NAUKRI247_EMAIL_ALERT_DELIVERY=false`. Changes need no schema migration.
