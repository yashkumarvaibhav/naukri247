# Scheduled crawler database startup

## Progress

- 2026-12-23 — Traced the CLI and pgx pool path from the clean task branch at
  `c35ff39c8b146cb5e0c0292f4895261df65d0261`. Added safe store diagnostics
  and fake pool tests in `a2edbed`.
- 2026-12-23 — Wired the scheduled CLI, restricted retry to high-confidence
  network failures, added deterministic startup tests and updated traceability.
  The exact-tip Actions result accompanies the handoff.

## What the incident establishes

The supplied December 22 evening exit reached `runCrawl`'s `store.Open` error
branch after configuration validation and seed loading. It returned 1 before
migration, housekeeping, the scheduled pause check, coverage publication,
board processing or a success ping. The next morning reached boards. Neither
observation identifies the original fault.

`RequireDatabase` already parses the settings and checks TLS policy.
`Open` parses again, builds the pgx pool, then pings it. With zero minimum
connections, that first acquire can include resolution, connection, TLS,
authentication and the session search path setup. The previous CLI collapsed
all three open stages into the same message. The driver can join failures
from multiple addresses. No historical errors can be reconstructed.

## Reading the next scheduled run

No new flag or setting is required. The existing scheduled predicate is an
unfiltered database crawl without decisions or publication-date recovery.
A manual invocation with the same arguments is indistinguishable from cron.
An alternate seed still gets the pause check and cannot publish the configured
roster. Scoped database runs still open once. JSONL still skips the database.
Other commands keep the original single-attempt `store.Open` messages.

Scheduled stderr identifies configuration, signer, seed and database validation
failures before opening. Database stages are `parse`, `pool` and `ping`, with
`open` for cancellation or an unrecognized open error and `retry_wait` for an
interrupted delay. A recovered connection produces two lines like these.

```text
database connection retry stage=ping cause=connection_reset attempt=1
database connection recovered attempt=2
```

The recovery line says only that the second open succeeded. An exhausted retry
reports the second cause, for example `database connection failed stage=ping
cause=authentication attempt=2`, and exits 1. Migration, housekeeping, pause
and roster failures have their own stage and bounded cause, return 1 and
cannot restart the connection sequence. No startup error adds a report field
or a success ping.

- Only a typed failure during the initial pool ping can trigger the second
  open. Accepted causes are temporary DNS failure, socket timeout, connection
  reset or abort, and a combination consisting entirely of those failures.
  A refused connection or unreachable route can indicate a wrong endpoint or
  configuration, so both are classified and terminal. Missing names,
  ambiguous DNS, TLS, authentication, other server errors, configuration,
  unknown failures, cancellation and deadline expiry are terminal too.
- No matching on driver text. The store returns only constant categories and
  the legacy error message. It retains no raw error, connection settings or
  server fields. Some failures lose type information inside dependencies and
  will be `unknown`. A category cannot establish a provider outage.
- Failed ping pools close before control returns. Both opens and the two-second
  cancellable delay share the original signal-derived 4 h 45 min context.
  The cap counts application calls to `store.Open`. pgx's internal address
  selection and timeouts are unchanged.
- The successful store closes after use. The original signal context still
  governs the pause check. A paused run returns 0 with one health ping and
  skips roster and crawl. Otherwise the normal crawl and output run once.
  Only a successful finish pings. External locks, scheduler, alerts,
  migrations, boards and robots behavior are unchanged.

## Verification

Local work was limited to reading source and project guidance, formatting
edited Go files with `gofmt -w`, Git inspection, `git diff --cached --check`,
branch-only commits and pushes, and reading Actions metadata. No local build,
test suite, SSH, live database, crawl, deployment or merge.

- `TestPingOrClose` injects a pool and typed or joined errors, checks closure
  and safe formatting, and rejects unwrap access. `TestOpenParseFailure` uses
  invalid syntax before any pool can be created.
- `TestCrawlStartup` injects open, store, wait, work and ping functions. It
  compares the complete event sequence, status and diagnostic text, including
  transient errors after opening, cancellation around the wait and a successful
  open racing cancellation. `TestScheduledCrawlScope` covers exclusions.
  `TestWaitForDatabase` uses Go's virtual clock for the real timer and deadline.
- Builds and tests run only through the existing `crawler (task)` workflow.
  It runs vet, staticcheck, gosec, govulncheck, `go test -race ./...`, classifier,
  extraction and publication checks, and Linux amd64 and arm64 builds. The
  workflow's disposable PostgreSQL service is the only integration database.

To verify the pushed checkout, match the full SHA and inspect the job steps.

```sh
gh run list --workflow crawler-task.yml --branch task/crawler-startup \
  --commit "$(git rev-parse HEAD)" --json databaseId,headSha,status,conclusion,url
gh run view "$run_id" --json headSha,status,conclusion,jobs
```
