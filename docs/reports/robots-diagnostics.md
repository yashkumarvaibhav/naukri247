# Robots failure diagnostics

## Progress

- 2026-12-23 — Confirmed remote main and the clean task branch at `25586d5`.
  Added HTTP client diagnostics and fake cache and transport tests in `243c488`.
  Added board reporting, redaction and end-to-end tests on the same branch.
  Only the crawler task workflow builds and tests this change.

## What the evidence supports

The supplied 2026-12-20 evening observation was 26 board skips with
`robots_unavailable`, status zero and `fetch failed`. The supplied 2026-12-21
morning observation was zero such skips. This establishes a loss of diagnostic
detail. It cannot identify the original fault or show that it was repaired.
One origin failure can affect multiple boards. These counts came from the
task description. No historical or live service was queried.

1. `httpclient.Client.fetch` checks robots before sending a job request.
   `robotsFor` shares a result by origin. A fresh disk record can satisfy
   the check. Otherwise `loadRobots` uses the same bounded fetch path.
2. `politeTransport.RoundTrip` selects Go or the Workday curl wire, including
   Workday robots redirects. Go can return wrapped network and certificate
   errors. `curlFailure` checks context first and can carry an exit code and
   stderr in `CurlError`. Neither stderr nor text matching is needed here.
   A transport error increments the hop's transport error count.
3. `onceWithClient` returns an empty response on a failed request or a
   failed body read, size check or decode. Status zero means the loader
   received no usable response status. A hop can already have returned
   headers. Inferring DNS or even a network failure from zero is unsafe.
4. Previously `loadRobots` collapsed most zero-status errors to
   `fetch failed` and the bare unavailable sentinel. Some preserved errors,
   including timeouts, could carry URL or stderr text. `classify` used
   the error string for board messages. The per-board log printed just
   status and reason, and the JSON failure list stores the reason alone.

## What changed

The host finding uses the existing `Error`, `Status`, `CacheHit` and
`CacheError` fields. The existing board failure message and verification
detail receive controlled text. Per-board failure lines can now end in
`robots_failure=<category>`. For example, a name lookup failure yields
`status=robots_unavailable reason=robots_unavailable robots_failure=dns`.
The CLI's final failed-board list and JSON `Failures[].Reason` retain the
existing reason. Failure log labels omit URL user info, queries and fragments.
Structured roster keys stay intact for receipt matching and closure safeguards.
No diagnostic copies a request URL, raw error, curl stderr or response body.

| Evidence | Diagnostic | Board contract |
|---|---|---|
| Typed DNS failure or curl 5/6 | `dns` | `robots_unavailable` |
| Dial failure, selected connection errors or curl 7 | `connection` | `robots_unavailable` |
| TLS or certificate error, including curl 35/60 | `tls` | `robots_unavailable` |
| Timeout, deadline or curl 28 | `timeout` | Existing network timeout check yields `robots_timeout` |
| Transport cancellation with live caller | `cancelled` | `robots_unavailable` |
| Unusable HTTP response | `http` on board, numeric status in finding | `robots_<status>` |
| Insufficient evidence, including unrecognized curl exit | `unknown` | `robots_unavailable` |

Caller cancellation and deadline still return the caller's context error.
An interrupted owner cannot publish an incomplete entry for reuse. An
already cancelled caller can exit before producing a finding. A wrapped
deadline can have a timeout diagnostic even when the existing board check
cannot see a timeout. Challenges, family cooldowns, missing curl and rejected
HTML retain their distinct handling. HTTP 403/429 on robots still stop the
host. Workday challenge stops still apply across the family.

A missing or expired disk entry remains an ordinary miss. Unreadable, invalid
or unwritable entries set `CacheError`, even when a refresh succeeds. The
boolean alone cannot identify the cache operation. A failed refresh retains
its separate fetch category. Failed checks produce no reusable disk policy.
The existing in-memory block, success TTL, coalescing, retry and late-pass
rules, request limits, and no-apply path on failed boards are unchanged.

## Read-only checks after a later scheduled run

Use a completed receipt and matching scheduler log from a revision that
contains this change. Confirm the run was neither paused nor partial.
No new crawl, site request, cache edit, server or database access is needed.
With local copies named by `report` and `log`, these commands print counts only.

```sh
jq '{
  paused: (.Paused // false), partial: (.Partial // false),
  unavailable_boards: ([.Failures[]? | select(.Reason=="robots_unavailable")] | length),
  cache_errors: ([.Robots[]? | select(.CacheError)] | length),
  zero_status: ([.Robots[]? | select(.Status==0 and .DisallowAll)
    | .Error | if IN("dns","connection","tls","timeout","cancelled","unknown","curl unavailable")
      then . else "other" end] | group_by(.) | map({category: .[0], hosts: length}))
}' "$report"
awk '/ status=robots_unavailable reason=robots_unavailable( |$)/ {
  k = ($NF ~ /^robots_failure=(dns|connection|tls|timeout|cancelled|unknown|html)$/ ? $NF : "other_or_missing")
  n[k]++
} END {for (k in n) print k, n[k]}' "$log"
```

Reconcile final board lines against the failure count, separately from host
counts. Check unexpected categories and verify that failed robots findings
are fail-closed. Compare matching host `HTTP` counters, `Via`, board effort,
cache flags and the next comparable run. These are aggregate counters.
Redirects, shared policies, body failures and cache hits preclude one-to-one
attribution. Zero occurrences give no positive test of the new diagnostic.
Use the fake-wire tests for proof of no job dispatch.

## Verification

- Local work used source inspection, the installed curl manual for exit codes,
  `git ls-remote origin refs/heads/main refs/heads/task/robots-diagnostics`,
  `gofmt -w` on edited Go files and `git diff --cached --check`.
  No local builds, test execution, database, crawler, SSH or live changes.
- [Crawler Actions for 243c488](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51201271915)
  passed all steps, including the Go and curl fake-wire matrix, cancellation
  and disk cache tests. This was the client change before the board tests.
- The final push adds `TestRobotsBoardDiagnostics` (fake curl executable
  through the Workday connector, board log, fake persistence, receipt and
  zero closures), `TestRobotsHTTPDiagnosticAndWrapperRedaction` (local 503
  and capped wait) and `TestRobotsRedirectChallengeRedaction` (fake redirect
  and challenge stop). No workflow changes. To verify the exact checkout
  using the existing task workflow, inspect the run matching the full SHA.

```sh
gh run list --workflow crawler-task.yml --branch task/robots-diagnostics \
  --commit "$(git rev-parse HEAD)" --json databaseId,headSha,status,conclusion,url
gh run view "$run_id" --json headSha,status,conclusion,jobs
```

The workflow runs `go vet ./...`, `staticcheck ./...`, `gosec ./...`,
`govulncheck ./...`, `go test -race ./...`, classifier, extraction and
publication checks, then builds the CLI for Linux amd64 and arm64. The
exact-tip run link and result accompany the handoff so recording them does
not create a new untested commit.
