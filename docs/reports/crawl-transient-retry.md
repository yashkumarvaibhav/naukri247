# Late retries for job reads

## Progress

- 2026-12-30. Follow-up from `39b38cbd`. The owner clarified that the new
  transport pass applies only to lists and feeds. Replaced the earlier detail
  expectation with synthetic partial confirmation, budget, nested reader and
  later-page tests. Awaiting failing Actions evidence.

### Initial implementation

- 2026-12-30. Started on `task/crawl-transient-retry` from `origin/main` at `b040d921`.
  Tests first in `83ec0931a6f5e81234d451146025bb69cdd998cd`.
  [Run 52642090406, crawler / crawl 162906143152](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52642090406/job/162906143152)
  failed in `go test -timeout=25m -race ./internal/crawl`. `TestLateJobTransport`
  saw one job request for all four classes. TLS, connection and DNS were
  `error`. `TestLateJobConnectionReset` saw one request and `error`.
  `TestLateJobDetailFailureDoesNotApply` saw `lists=1 details=1 applied=1`
  and `truncated=1`. Retrieved the job evidence directly with
  `gh api repos/yashkumarvaibhav/naukri247/actions/jobs/162906143152/logs`.
- Implemented the bounded late pass and added burst, stop and typed wire tests.
  Pushed `35b96ce77e7be314bb6476df8d154149e18486b0` immediately after
  confirming the failing crawl job. [Run 52642678650](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52642678650)
  passed all six jobs on attempt 1. The follow-up commit only records this
  evidence in the report and traceability table.

## Scope and checks

CR-2, CR-3 and CR-9. Exercise the normal board path with the existing fake curl,
loopback fixtures and an in-memory applier. Only GitHub Actions runs builds and tests.
No live sources or operational data are needed.

## Initial behavior (detail policy superseded below)

- A typed failure on a job wire hop or a successful HTTP response's body read
  can qualify. Both wires use the existing robots diagnostic mapping. The
  categories are `tls`, `connection`, `dns` and `timeout`. Text alone, a store
  error, cancellation, an unknown curl exit and a refused peer cannot qualify.
  A known non-success status takes precedence over an interrupted error body.
- Use the existing late pass after the first pass, once. At most 64 job
  transport failures enter it per run. They share two minutes from the
  start of that pass, clipped by the original deadline. This accommodates
  a burst of roughly 40 without granting every board a new timeout window.
  Overflow and skipped retries keep their failures. Existing 429 and robots
  retries retain their own timing. The same client, challenge checks, host
  pacing, TLS verification, paths, request counters and detail budgets apply.
- Required detail transport errors stop before applying any jobs. Preserve
  the existing SuccessFactors queue for independently deferred details and
  the optional date recovery policy. Neither is a failed board read.
- `DeferredTransport` retains the first reason even on recovery. Platform
  counts separate deferrals, attempts and recoveries. `BoardEffort` sums
  both attempts and marks a complete empty list with `EmptyList`. A failure
  has one final reason, no successful observation and no job changes.
  A successful retry takes the normal success path and clears the failure
  streak. A 304 confirms the previous list.

## Status consumers

- `store/store.go` writes text to `boards.last_status` and a final
  `crawl_run_boards` outcome and reason. `store/apply.go` retains `ok`,
  `not_modified` and `truncated`. `cmd/naukri247-measure/main.go` uses those
  existing success and truncation values, treating other nonempty statuses
  as failures. The crawl CLI prints reasons and serializes the summary.
- `AdminCatalog.java` selects failures by `outcome='failed'` and passes the
  reason through in run details and the failure list. `AdminSuite.java`
  reads run counts. `web/src/admin-suite.ts` escapes and displays the
  reason as text. No reason enum, API, schema or admin change is needed.
  The existing board status `forbidden` and report reason `http_403` stay intact.

## Reproduction and verification

The existing `crawler (task)` workflow runs on pushes that change crawler files.
No flags or configuration changes are required. The relevant commands in Actions
are `go test -timeout=25m -race ./internal/crawl` and the remaining-package
race step, which includes `./internal/httpclient`. The full workflow also runs
the store suite, samples, vet, staticcheck, gosec, govulncheck and both Linux builds.

- `TestLateJobTransport` covers all four causes, a different failure on retry,
  403 and 429 on retry, typed receipts, recovery to an explicit empty list,
  and one saved outcome. `TestLateJobDetailFailureDoesNotApply` protects job
  state and `TestLateJobConnectionReset` interrupts a Go response body.
- `TestLateJobTransportBurst` sends 67 synthetic boards through one family.
  At most 64 get a second request. `TestLateJobTransportStop` checks a stop
  between passes. `TestNoJobTransportRetry` and `TestJobTransportEvidence`
  cover non-wire failures, redirects, challenges, typed evidence and refusals.
  Existing `TestFailureSummaryAndInactiveSeeds`, `TestForbiddenDoesNotApply`
  and `TestLateRobots` cover HTTP exclusions and robots policy.
- Local checks used `git diff --check`, `git status --short --branch` and
  `git rev-parse HEAD origin/task/crawl-transient-retry`. CI was monitored
  with `gh run watch 52642678650 --interval 15 --exit-status` and
  `gh run view 52642678650 --json jobs,headSha`.

## Initial CI evidence

Verified the head SHA and conclusions with
`gh run view 52642678650 --json status,conclusion,headSha,jobs,url`.
The job receipts report 138.767 s for the crawl package and 46.793 s for the
HTTP client package under the race detector.

| Job in crawler (task) | Job ID | Result |
|---|---|---|
| build | 162908237905 | Passed on linux/amd64 and linux/arm64 |
| lint | 162908238415 | Passed |
| crawl | 162908238296 | Passed |
| other | 162908238321 | Passed |
| store | 162908238335 | Passed |
| samples | 162908238249 | Passed |

## Initial handoff

No outstanding code or CI failures. The two-minute window and 64-board limit
are implementation choices. Actual recovery rates and added runtime on a live
network are unmeasured. No live crawl, deployment, PR, merge or release.
