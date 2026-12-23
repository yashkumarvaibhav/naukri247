# Robots late retry · 2026-12-23

## Progress

- Added failing loopback tests on base `1f77a07` before implementation. Actions only.
- Reused the existing late pass and origin cache. Updated CR-2, CR-9 and traceability.

## Behaviour

A first-pass robots transport failure (`tls`, `connection`, `dns`, `timeout`) queues the
board without waiting or writing a failure. After the queues drain, the client drops
completed eligible failures once. The normal robots gate shares the next lookup and
enforces the returned policy. The late pass cannot enqueue another attempt.

The log uses `deferred_robots`, `retried_robots` and `recovered_robots`. The JSON report
lists `DeferredRobots` and gives per-platform `DeferredRobots`, `RobotsRetried` and
`RobotsRecovered` separately from the existing 429 counts. A board using a shared
lookup counts as retried even if another board made the request. Only final outcomes
count toward failures. A failed robots recheck cannot apply jobs or advance expiry.

## Verification

Use the existing `crawler (task)` push workflow. Its `go test -race ./...` step includes
the loopback fixtures and Go transport doubles. Local checks were formatting and
`git diff --check` only. No live crawl or deployment. Recovery of the 26 observed boards
remains unmeasured.

[Tests-only run at 6cd37bb](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51391441278)
failed in the new crawl tests. Each recovery case made one robots request and no jobs
request. In the mixed test only the 429 board recovered. The implementation push
runs the same workflow, with additional effort and counter assertions.
