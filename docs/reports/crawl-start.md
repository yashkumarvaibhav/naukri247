# Crawl startup

## Progress

Tests first in 974a56c1, ordered bulk lookup in 02f5859b, then preserve immediate
logging on a single-reader failure. See the final handoff for the Actions result.

Run via the crawler task workflow on push. Local checks used git diff --check
and source inspection only. CI runs go test -timeout=25m -race ./internal/crawl
and the store suite against disposable PostgreSQL. TestBoardCrawlBlocks traces
one pgx query for 3,000 inputs and zero for none. TestOmitBlocked checks order,
fallback and failure. Startup takes one statement snapshot, with no later cache.

No other serial whole-roster lookup found. Migrations, housekeeping, scheduled
pause checks, roster publication, company ladder and lease setup remain. Workers
serialize graceful-stop claims when enabled and load board identity, ETag,
source history and applicable queues/exclusions as they start. Moving these
earlier would change live decisions or require bulk writes and history loading.
No live timings or production access.

Run 53020580093 on f2090ee80b52e97de30cde20f93f4bf047010218 failed only
in crawler / store-2 (164172686424), crawl_blocks_test.go:79,
"results=3000 err=<nil> queries=2". Open installs an AfterConnect SET search_path.
Warm the test connection and reset the tracer before measuring the lookup.
