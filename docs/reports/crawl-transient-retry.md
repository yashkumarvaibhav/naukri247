# Late retries for job reads

## Progress

- 2026-12-30. Started on `task/crawl-transient-retry` from `origin/main` at `b040d921`.
  Added synthetic regression cases first. Awaiting the initial GitHub Actions crawl result.

## Scope and checks

CR-2, CR-3 and CR-9. Exercise the normal board path with the existing fake curl,
loopback fixtures and an in-memory applier. Only GitHub Actions runs builds and tests.
No live sources or operational data are needed.
