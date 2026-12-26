# Partial lists and Oracle towns

## Progress

- 2026-12-26 · `task/partial-lists`. Tests first, followed by source confirmation, Oracle catch-up and reader integration tests.

## What confirms a job

A retained list ID with fresh or validly reused nonempty text gets the board run time, including unchanged enterprise rows that skip writes. This clears a prior miss for that ID. No coverage threshold applies. An incomplete pass leaves other confirmations and misses alone, closes nothing, clears the ETag and preserves the last good time and rules version. Board status stays `truncated`. Existing run summaries count fetched boards in `BoardsOK` and subtract `BoardsTruncated` for catalog freshness. Two complete misses still close a job.

## Truncation audit

- SmartRecruiters, Workday, Workable, Eightfold, Freshteam, Phenom, Keka, Zoho Recruit, Recruitee and Teamtailor return rows from actual response pages or feeds. Caps, duplicates and paging gaps do not supply missing IDs.
- Own pages use the current JSON rows, inline sections or links. Dedicated JSON-LD Radancy and Paradox use current search pages. **Excluded generic JSON-LD discovery** (`platform/jsonld/jsonld.go`). A sitemap or related link can reach an orphan JobPosting absent from the current vacancy list.
- Oracle, SuccessFactors search, RippleHire, BambooHR, Breezy, Kula and Radancy use returned list rows. SuccessFactors sitemap postings come from current employer job URLs. Bare presence IDs and saved queue entries alone never qualify. Oracle's oversize fallback returns no rows. Saved RippleHire inspection and verification limits do not write sources.
- A required detail failure in `crawl.finish` can truncate an otherwise complete list, including Greenhouse. Other retained rows still qualify. A failed fetch, lost filter or board-blocking response exits before apply.

## Oracle

The two supplied details used country codes on office entries. Only same-country towns supplement a country-only place. Existing normalization handles the aliases. On the next daily company slot, up to 40 unchanged legacy rows without towns per domain share the existing 300 detail attempts. The stored `@office` suffix marks a successful read even without a town. Failed reads can retry. With enough budget, 42 eligible rows take two runs. No schema change, dependency, live employer requests, live database, local build or local test.

## Verification

- Test-only `2428154` failed [51899687751](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51899687751). Four list paths kept nine but confirmed zero, stored enterprise text went unconfirmed and Oracle missed office towns. Subsequent pushes superseded three intermediate runs.
- Last code commit `52674661fa45d79b72d5f80b3b57d94a230e76e9` passed [51900737774, attempt 4](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51900737774/attempts/4). Attempts 1 and 2 timed out in the existing company ladder cost suite. Attempt 3 took 10.133 s for the 10 s role refresh check. No code or workflow changes between attempts. Vet, Staticcheck, gosec, govulncheck, race tests with CI PostgreSQL, classifier, extraction, publication and calibration checks, Linux amd64 and arm64 builds passed.
- Used `gofmt -w` on edited Go files, `git diff --check`, `git push` on the task branch, `gh run list --branch task/partial-lists`, `gh run watch 51899687751 --interval 30 --exit-status`, `gh run watch 51900737774 --interval 30 --exit-status`, `gh run view`, `gh api repos/yashkumarvaibhav/naukri247/actions/jobs/<job-id>/logs` and `gh run rerun 51900737774 --failed` followed by the same numbered watch. To reproduce, push a crawler change on a task branch and watch its numbered crawler run.
- No open implementation questions. Live recovery counts remain unmeasured.
