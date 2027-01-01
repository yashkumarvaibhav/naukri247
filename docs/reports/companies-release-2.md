# Workday intake after a refusal

## Progress

Branch `task/companies-release-2` started clean at `f0e9a5543e488d43a107c9bb7b01d4d140b6c18b`, matching the requested Workday limit ref. No fast-forward was needed.

- `9573497140afd86b2c9dec7a7d03c8f553f5f30c` adds the initial failing fixtures and a clock hook.
- `ab3517c9` distinguishes a plain 403 from a bot page while preserving the family stop.
- `871bfd98` saves one marker and preserves it across board writes.
- `c8f1aa63` orders the serial worker, excludes holds before sharing detail slots and applies the refusal policy.

## Behavior

Each selected Workday board with a completed read runs before those without a rules version or with a `workday-initial:` marker. Order within each group stays stable. Detail allocation still rotates by last service across employers and sites. The HTTP family stop covers robots, lists, details and late attempts. The first refusal logs the company and `http_403`, `http_429` or `bot_page`.

A new employer gets a seven-day hold. A bot page or 429 also pauses all new reads for 24 hours, even on a present board. A plain present 403 stops only the current crawl. Equality with either deadline permits reading again unless another hold applies. Three distinct refusing employers since the last successful complete new read require review. Identity follows the detail budget, using lower-case domain with tenant fallback. A repeat renews its hold without adding a vote. Present reads, deferred details and skips cannot clear the streak. Skips report a reason without a board apply, job closure or wire request.

The oldest Workday board carries one `workday-intake:` JSON entry in `jobs.boards.workday_excluded`. Filtered runs read the same row. A failed state read blocks new intake. A failed or stale write surfaces a run error and blocks further new reads. A failed write cannot guarantee a durable hold, so inspect the refusal log and repair storage before restarting. File-only runs without an applier have no durable storage.

## Human review

With crawls stopped, inspect the lowest-id Workday board and the refusal logs. After review, clear only the JSON `Streak` array on that row. Keep `Holds`, `Pause`, initial markers and all unrelated exclusions intact. The following is an operator procedure only. It was not run.

```sql
UPDATE jobs.boards b
SET workday_excluded = ARRAY(
  SELECT CASE WHEN k LIKE 'workday-intake:%'
    THEN 'workday-intake:' || jsonb_set(
      substr(k, length('workday-intake:') + 1)::jsonb, '{Streak}', '[]'::jsonb)::text
    ELSE k END
  FROM unnest(b.workday_excluded) WITH ORDINALITY AS entries(k, pos)
  ORDER BY pos
)
WHERE b.id = (SELECT min(id) FROM jobs.boards WHERE platform = 'workday');
```

## Verification

Only GitHub Actions runs tests and builds. Push crawler changes to the task branch to trigger `crawler (task)`. The crawl job runs `go test -timeout=25m -race ./internal/crawl`. Fixtures use fake time, fresh clients and a loopback curl stub. Store CI checks that stale writes fail and clearing ordinary exclusions retains the marker. No live crawl, company list, migration or release.
