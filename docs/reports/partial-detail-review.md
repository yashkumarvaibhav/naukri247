# HCLTech and Yubi partial detail review

## Progress

- 2026-12-30 · `task/partial-detail-review` from `c0affeb5b5ea273957c9e54a55c6e08059a8ac92`. Testing repeated SuccessFactors sitemap files at the exact half-size boundary. Synthetic fixtures and GitHub Actions only.
- Test-only `91b19b9b63339ff6804f91c711c4286c878f9258`, [run 52675339329, crawler / other 163016209981](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52675339329/job/163016209981). Both `TestSitemapRepeatedChild/replay` and `reordered_replay` failed at sitemap_test.go:395 with `err=<nil> truncated=false issue="" present=[1 2] candidates=2`. A repeated child could count as a complete miss for the missing half. Pushing the adapter fix immediately under D-266.
- Reader change `4009169a6a802a6688a9fe4c29aca6c6a812716e` and integration tests `5a852083ab07773a44bb9b7c79ce264e4a9c0661` went up together in [run 52675757709](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52675757709).

## What changed

The SuccessFactors sitemap index reader compares sorted, distinct, whitespace-trimmed address lists from the child files within one response. A matching file containing a job link sets `SFListIssue=repeated_page` and makes the list incomplete. The original addresses stay in publisher order for triage. The existing distinct-ID logic still supplies the usable rows. Partial overlap and different locale URLs remain valid. Repetition across runs is normal. No new requests, retries, signature changes, date changes or extra saved state.

## Synthetic runs

`crawler/internal/platform/partial_detail_test.go` uses the production readers via `crawl.Run`, a fresh loopback HTTP server per pass, and the existing Actions PostgreSQL service. Each board keeps its own stored state across passes. All jobs and replies are invented.

- **HCLTech scale.** The 13,003 candidate fixture uses 300 detail attempts. Sixty return foreign locations, 240 qualify and 12,703 remain queued. This models the reported counts without inferring the reason for the historical difference.
- **HCLTech completion.** The 565 candidate fixture has the same first 300 attempts, leaving 265 waiting. Run two spends 40 on stored jobs and 260 on the queue. A shell for 301 leaves 301 and 561–565 waiting. Run three rechecks 40, retries 301 and reaches 565. Run four only checks the next 40 stored jobs. The test checks the ordered requests and the full saved queue each time.
- **HCLTech absences.** Start with four jobs. Job 4 disappears on a complete run. Two passes then replay one child in reverse order, hiding 3 and 4. Job 1 returns a shell and waits. Only job 2 advances to the partial run time. The next complete run recovers 1, sees 3, drains the queue and closes 4.
- **Yubi.** Zoho Recruit embeds one list, with a limit of 5,000 distinct published jobs. Job 102 has one complete miss. Job 103 occurs twice and its detail returns 101. A required detail failure alone makes the list partial. Two more passes put 102 beyond the cap and repeat that failure. Each pass requests 103 once, confirms 101 and leaves 102 alone. A matching detail on another capped pass supplies 103's description and date. The next complete list reuses it without another detail read and closes 102. No change to the Zoho reader.

## Confirmation and closure

1. `crawl/run.go` loads known sources, queue and prior sitemap size. `crawl/enterprise.go` orders deferred IDs within title priority. Rechecks share the 300 attempts. The list coverage flag and the outstanding detail count are independent under CR-4.
2. On a truncated run, `crawl.finish` supplies `ConfirmedPartialIDs` for retained current rows with fresh nonempty text or eligible stored text. A failed required detail, queue entry or bare presence does not qualify. A challenge or board-blocking error exits before apply. `store/apply.go` saves the queue, clears the validator and keeps the previous board success and rules version. `confirmSources` uses `last_run_at` for the qualifying IDs. It skips absence accounting entirely on this path.
3. For a complete 200, `applyFull` combines retained and present IDs, acknowledges presence, and confirms at `last_ok_at`. A full SuccessFactors inventory can establish presence even when a detail is deferred. An explicit gone response removes that ID from presence. A Zoho 304 confirms zero-miss sources from the last complete list and can finish a pending absence. On the first complete absence `missUnseen` records one miss. Partial or failed runs do not advance an unseen source. The second complete absence removes that source. `expire` deletes the canonical job only if it has no other sources.

## Shared code review and limits

- **Separate shared finding, by inspection.** A stored Zoho source can encounter a required refresh failure, for example during a decisions export. In `crawl/run.go` the stored-body path can still append a posting after failure, while withholding its ID from `ConfirmedPartialIDs` because `wantText` was true. In `store/apply.go`, `touchSource` resets a prior `missed_runs` on either write path before the truncated branch. Thus a listed, failed refresh can clear a prior miss without moving `last_seen_at`. This concerns a listed row, not an unseen one. It is separate from the mismatched new ID fixture. No shared code was changed.
- A capped detail queue on a complete SuccessFactors list does not mark the inventory truncated. A stored ID present on that complete list can get the list confirmation timestamp even if its recheck fails. That is the CR-4 presence rule. The stored detail remains unrefreshed. CR-17 partial confirmation applies when the list is incomplete.
- Zoho has no paging cursor or saved enterprise detail queue. An unchanged oversized response will always expose the same prefix. The fixture reaches completion when the list comes back within the cap. The test does not establish access to a permanently hidden tail.
- The replay guard detects identical sets of trimmed addresses within an index. It cannot prove completeness for arbitrary overlapping sets. A publisher intentionally serving identical job files will remain partial until those files differ. No live employer or production measurements were made.

## Verification

- Used `git status --short --branch`, `git rev-parse HEAD c0affeb5`, `git diff --check`, `git diff --cached --check`, `git push origin HEAD:refs/heads/task/partial-detail-review` (first push with `-u`) and `git ls-remote --heads origin task/partial-detail-review`.
- Inspected `gh run list --branch task/partial-detail-review`, `gh run view 52675339329`, `gh api repos/yashkumarvaibhav/naukri247/actions/jobs/163016209981/logs` and `gh run view 52675757709` with JSON fields for head, jobs and conclusions. The test-only run ended cancelled after the relevant job failed and the new push superseded unrelated jobs.
- To reproduce in Actions, the existing task crawler workflow runs the reader tests in `crawler / other` with `go test -timeout=25m -race` over the remaining packages. No local builds, tests, live requests, reruns, workflow changes, PR, merge or release.
- At `5a852083ab07773a44bb9b7c79ce264e4a9c0661`, [run 52675757709, crawler / other 163017657427](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52675757709/job/163017657427) reported only `TestYubiPartialDetail` at partial_detail_test.go:298. The first portal response failed with `status=invalid_portal reason=invalid_portal`. The synthetic pageJson lacked its outer closing brace. Corrected the fixture without changing the reader or assertions and pushed immediately.
