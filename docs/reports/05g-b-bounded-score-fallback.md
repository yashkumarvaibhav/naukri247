# 05g-b Bound optional All jobs scoring

## Progress

- Started from `74ed0a6`, the integrated 05g branch that contains audited executive aliases
  through `c929b2a`. The correction is scoped to the API and its integration tests.
- GitHub Actions verification pending.

## Behavior

- After the signed-in Browse read returns, score annotation has a 200 ms monotonic deadline
  covering worker admission, database checkout, the current profile, the effective default,
  matching facts and scoring. The Worker keeps its existing four-second list timeout.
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
