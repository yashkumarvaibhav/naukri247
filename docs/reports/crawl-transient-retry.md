# Late retries for job reads

## Progress

- 2026-12-30. Started on `task/crawl-transient-retry` from `origin/main` at `b040d921`.
  Tests first in `83ec0931a6f5e81234d451146025bb69cdd998cd`.
  [Run 52642090406, crawler / crawl 162906143152](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52642090406/job/162906143152)
  failed in `go test -timeout=25m -race ./internal/crawl`. `TestLateJobTransport`
  saw one jobs call for all four classes. TLS, connection and DNS were
  `error`. `TestLateJobConnectionReset` saw one request and `error`.
  `TestLateJobDetailFailureDoesNotApply` saw `lists=1 details=1 applied=1`
  and `truncated=1`. Retrieved the job evidence directly with
  `gh api repos/yashkumarvaibhav/naukri247/actions/jobs/162906143152/logs`.
- Implemented the bounded late pass and added burst, stop and typed wire tests.
  Final Actions verification pending.

## Scope and checks

CR-2, CR-3 and CR-9. Exercise the normal board path with the existing fake curl,
loopback fixtures and an in-memory applier. Only GitHub Actions runs builds and tests.
No live sources or operational data are needed.

## Behavior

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
