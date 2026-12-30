# Late retries for list and feed reads

## Progress

- 2026-12-30. Follow-up from `39b38cbd`. The owner clarified that the new
  transport pass applies only to lists and feeds. Replaced the earlier detail
  expectation with synthetic partial confirmation, budget, nested reader and
  later-page tests in `9a147fb8f82628c7b6de432d08e06a01fd9e5110`.
  [Run 52644281808, crawler / crawl 162913491063](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52644281808/job/162913491063)
  failed as expected. `TestDetailTransportKeepsPartialBoard` showed two list
  calls, zero applies and a connection failure in all three cases. Detail
  calls were 20, 2 and 22. `TestDetailTransportDoesNotRestartReader` showed
  two list calls, two details and one deferral for each reader. Evidence
  from `gh api repos/yashkumarvaibhav/naukri247/actions/jobs/162913491063/logs`.
- Restored the original detail paths, limited deferral to lists/feeds and
  added safe per-board diagnostics in `07fe594eb0ae00c9852b6a8227b00741fcbd4aec`.
  Pushed after collecting the failing crawl job evidence, while the unrelated
  store job was still running. All six jobs passed on attempt 1 in
  [run 52644822884](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52644822884).
  The final documentation commit records those results.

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

## Current behavior

- A typed failure reading a list or feed can qualify, including a later
  page or an interrupted response body. Both wires use the existing robots
  diagnostic mapping. The categories are `tls`, `connection`, `dns` and `timeout`. Text alone, a store
  error, cancellation, an unknown curl exit and a refused peer cannot qualify.
  A known non-success status takes precedence over an interrupted error body.
- Use the existing late pass after the first pass, once. At most 64 list or feed
  transport failures enter it per run. They share two minutes from the
  start of that pass, clipped by the original deadline. This accommodates
  a burst of roughly 40 without granting every board a new timeout window.
  Overflow and skipped retries keep their failures. Existing 429 and robots
  retries retain their own timing. The same client, challenge checks, host
  pacing, TLS verification, paths, request counters and detail budgets apply.
- Individual job reads follow the rules from `b040d921`. Ordinary required
  detail failures leave a partial board. The store skips absence checks and
  confirms only `ConfirmedPartialIDs`. Budgeted readers keep the failed ID in
  the waiting queue. SuccessFactors can defer a detail while retaining the
  complete list as presence evidence. Optional date recovery stays optional.
- Phenom defers unusable content returned successfully. A failed Phenom HTTP
  read still stops the board under CR-3. The career links reader and generic
  JSON-LD discovery also propagate failed detail reads. These stops cannot
  schedule a transport retry. For generic discovery, only the seed and known
  sitemaps qualify as feeds. Unclassified links may be individual jobs.
- The board line reports `detail_issue` and JSON `BoardEffort[].DetailIssues`
  lists each safe category once. Existing database status, outcome and
  reason values remain unchanged. The admin failure table only shows failed
  boards. Partial successes stay out of it.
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
  and one saved outcome. `TestLateJobConnectionReset` interrupts a Go response body.
- `TestDetailTransportKeepsPartialBoard` compares the saved and confirmed IDs
  for 21 Greenhouse postings with a middle failure, five failed detail reads
  plus one inline description, and 301 BambooHR postings with 300 attempts.
  `TestDetailTransportDoesNotRestartReader` checks Phenom, career links and
  generic JSON-LD. `TestSFForwardQueue` checks the SuccessFactors queue and
  timeout diagnostic. `TestLateTransportOnLaterListPage` interrupts page two
  of a Workday list and verifies one successful replay.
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

## Follow-up verification

[Run 52644822884](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52644822884)
ran the crawl race suite in 164.034 s. The in-memory applier received a single
truncated observation in each partial-board case. Each test compared the full
set of posting IDs with the expected IDs and `ConfirmedPartialIDs`. None
scheduled a transport retry or reported a closure. In `store/apply.go` this
path calls `confirmSources` for those IDs and skips `missUnseen`.

| Fixture | Detail reads | Saved and confirmed | Waiting IDs |
|---|---:|---:|---|
| Greenhouse with 21 postings, reset on ID 11 | 20 | 20 | None |
| Greenhouse with all requested details failing | 5 | 1 inline posting | None |
| BambooHR with 301 postings, reset on ID 11 | 300 | 299 | 11 and 301 |

The Workday page-two timeout produced four list calls across the original
and late attempts. Only the complete result reached the applier. The
SuccessFactors timeout remained in the queue and appeared in the run details.
The Phenom, career links and JSON-LD stop cases each requested one list
and one failed detail without a late retry.

Monitored with `gh run watch 52644822884 --interval 15 --exit-status` and
verified with `gh run view 52644822884 --json status,conclusion,headSha,jobs,url`.
The head SHA matched `07fe594eb0ae00c9852b6a8227b00741fcbd4aec`.

| Job in crawler (task) | Job ID | Result |
|---|---|---|
| build | 162915451499 | Passed on linux/amd64 and linux/arm64 |
| lint | 162915451843 | Passed |
| crawl | 162915451563 | Passed |
| other | 162915450927 | Passed |
| store | 162915451590 | Passed |
| samples | 162915451388 | Passed |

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

## Open items

No outstanding CI failures. The two-minute window and 64-board limit
are implementation choices. Actual recovery rates and added runtime on a live
network are unmeasured. No live crawl, deployment, PR, merge or release.
