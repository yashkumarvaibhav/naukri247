# 05g-b Bound optional All jobs scoring

## Progress

- Started from `74ed0a6`, the integrated 05g branch that contains audited executive aliases
  through `c929b2a`. The correction is scoped to the API and its integration tests.
- The deadline and regression were pushed at `884b4a1`. The integrated crawler passed there.
  The final API workflow passed on `3aca32a`, which applied the CI Java formatting artifact.
- Exact-main API run `47604918838` on `e68db74` failed
  `followsProfileYearsAcrossSavedDefaultsAndKeepsLegacyBounds` because JobSeed rows 9007 and
  9017 can match Pune. The exact identifier queries now set `includeCompanies` to this test's
  Synthetic Matching Company on a copy of the restored filters. Legacy bounds, saved-search
  persistence, profile years, reset and digest assertions are unchanged. Production code,
  shared fixtures and `main` were not edited.

## Behavior

- After the signed-in Browse read returns, score annotation has a 200 ms monotonic deadline
  covering worker admission, database checkout, the current profile, the effective default,
  matching facts and scoring. The ordinary read and the Worker's four-second list timeout
  retain their existing behavior.
- One dedicated worker uses a direct handoff with zero queue capacity. Saturation, a failed read,
  or an elapsed deadline returns the ordinary page immediately after the scoring decision.
  Timeout requests interruption and discards the score batch. JDBC statements in the optional
  read-only transaction have a separate two-second transaction timeout. A call still unwinding
  holds the single worker until it exits.
- The worker receives only the authorized user ID and the returned job IDs. It computes its
  score map independently. Only the request thread can attach completed scores. Session checks,
  cache headers, pagination, and effective saved-search behavior follow the existing paths.

## Verification

- `MatchingJobsIntegrationTest#busyBrowseScoringReturnsTheOrdinaryPageBeforeTheOptionalReadFinishes`
  holds a lock on saved preferences in CI PostgreSQL. It asserts that the first request returns
  while the optional read is blocked, a saturated request preserves the same page, a next-page
  request still works, and scoring resumes after release. The existing revoked-view test covers
  the failed-read path. The existing parity and receipt tests exercise successful scores.
- The task branch's push workflows run the checks against isolated fixtures in GitHub Actions.

## GitHub Actions evidence

- API run `47606140172` passed on `ec7119803d13aadb95bbcb8ff709cfe01f7e29a1`.
  `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify` passed 176
  tests with zero failures, errors or skips, including all 17 `MatchingJobsIntegrationTest`
  cases. The committed Java formatting check passed.
  [API run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47606140172)
  · [API job log](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47606140172/job/145945028867)
- API run `47603099805` passed on `3aca32ae035fde0398494d699e1428ebf440fcbe`.
  `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify` passed 176
  tests with zero failures, errors or skips, including all 17 matching HTTP integration cases.
  The API role isolation and committed Java formatting checks passed.
  [API run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47603099805)
  · [API job log](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47603099805/job/145935647094)
- The same API run passed 196 connected browser cases with 24 skipped and 182 production Worker
  browser cases with 10 skipped. Both jobs-only outage suites passed 10 with two skipped, and the
  stopped-API checks passed. The browser suites rechecked score parity, session handling and
  saved-catalog fallback on the corrected integration.
  [Connected CI job](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47603099805/job/145935647094)
- Crawler run `47602923603` passed on `884b4a1ec45b0f4115e6507cf9ead757dc4abf7f`, which includes
  the executive-alias merge. It ran vet, staticcheck, gosec, govulncheck, the race suite, classifier
  and extraction checks, company calibration timings, and Linux `amd64` and `arm64` builds. The
  crawler, data and crawler-workflow trees are identical at `3aca32a`.
  [Crawler run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47602923603)
- Standalone web run `47600693456` passed on `2c480630fe9ef525900db4c99fc71ef11235e6c4`,
  with 121 unit tests, typecheck, builds, 32 standalone browser cases, four production cold-cache
  cases and the landing performance case. The web and web-workflow trees are identical at
  `3aca32a`. Connected web verification runs in the API workflow on the corrected integration.
  [Web run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47600693456)

## Release scope

The branch includes the audited executive-alias merge. The correction adds no migration and
uses existing session validation and search preferences. All builds and tests run in GitHub
Actions. The publication target is the task branch. There was no deployment, live database
access, crawl activation or email delivery.
