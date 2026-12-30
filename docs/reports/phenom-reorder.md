# Phenom moving page boundaries

## Progress

- 2026-12-30 · `task/phenom-reorder` from `c0affeb5b5ea273957c9e54a55c6e08059a8ac92`. Tests first. The synthetic list has 305 same-title postings. The regression checks whether the reader can recover a second boundary move within its original request budget.
- Tests only at `1e1007496073361ba5bb3baea5d25dafb5139564` failed in [run 52675379601, crawler / other 163016338390](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52675379601/job/163016338390). The Remaining tests step reported `TestPhenomMovingBoundaries/second_move_exposes_another_original` at `reorder_test.go:136` with `unique=304 missing=[101] requests=33 truncated=true, want 305 [] 34 false`. The other synthetic cases passed. Pushed the fix on that evidence under D-266.
- Fix and two additional guard cases at `b35f6a90cf8971484f5cd04cc4745b606cb8d0da` · [run 52675810488](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52675810488). All seven checks passed on attempt 1. The push superseded the first run, whose overall conclusion was cancelled after the relevant job failed.

## Why a job was missing

The first pass returned J100 twice and missed J101. The existing reader retried offset 100 (the repeat) then 90 (its original page). On the first retry, J111 displaced J101. The reader already knew J111 came from offset 110, but it had frozen the repair queue before seeing that move. Offset 110 now contained J101.

`Source.Fetch` now appends a newly implicated original offset behind the first-pass candidates. The queue retains consumed offsets to prevent another read of the same page. The first pass still sets the budget. For 31 pages that permits seven retries, subject to the board cap. The two-page midpoint exception remains separate. No speculative offsets, inferred postings or changes to the completion checks.

## Synthetic evidence

`TestPhenomMovingBoundaries` uses invented cards J1–J305 with separate requisitions R1–R305, one title, a fixed publication day and an India-filtered list. The scenarios model moving Phenom lists like Cisco, HPE and GE HealthCare. All requests went to the synthetic test server in Actions. The first pass reads 30 pages of ten and one of five. Each result below gives **unique IDs / missing IDs / list requests / Truncated**. Each fixture also serves one robots request. No details are fetched. The test checks exact sets, request order, dates, detail links and flags.

| Scenario | Before | After |
|---|---|---|
| Stable same-title IDs | 305 / none / 31 / false | 305 / none / 31 / false |
| Two repeats, offset 100 restores J101 and J102 | 305 / none / 32 / false | 305 / none / 32 / false |
| Offset 100 then 90 restores J100 | 305 / none / 33 / false | 305 / none / 33 / false |
| Second move, J101 now at offset 110 | 304 / J101 / 33 / true | 305 / none / 34 / false |
| Persistent repeat | 304 / J101 / 33 / true | 304 / J101 / 33 / true |
| Repeat within the short final page, offset 300 restores J305 | 305 / none / 32 / false | 305 / none / 32 / false |
| Total changes on final page | 300 / J301–J305 / 31 / true | 300 / J301–J305 / 31 / true |
| Total changes on retry | 304 / J101 / 32 / true | 304 / J101 / 32 / true |
| Conflicting signature on first pass | 304 / J101 / 31 / true | 304 / J101 / 31 / true |
| Conflict despite recovering every ID | 305 / none / 32 / true | 305 / none / 32 / true |
| Second move with 33-page cap | 304 / J101 / 33 / true | 304 / J101 / 33 / true |
| Eight boundaries, only seven retries | 304 / J81 / 38 / true | 304 / J81 / 38 / true |
| Challenge on first retry | Error at 32, zero rows | Error at 32, zero rows |

Two additional cases on the fix exercise the new path. A chain of moves uses offsets 100, 90, 110, 120, 130, 140 and 150, leaving 304 IDs, J101 missing, 38 requests and `Truncated=true`. Offset 160 would exceed the budget. A challenge on newly implicated offset 110 stops at request 34 with an error and zero returned rows.

## Limits

The reader cannot recover a job that never appears on an allowed page. Changed totals, conflicting signatures and unresolved gaps remain incomplete. As in [partial lists](partial-lists.md), retained IDs can be confirmed individually while unseen jobs are protected. No live coverage measurement, deployment or changes to dates, detail handling, filters, HTTP policy, seeds, migrations, dependencies or workflows.

## Verification

[Remaining tests, job 163017821292](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52675810488/job/163017821292) reported `ok .../internal/platform/phenom 1.987s` under the race detector. The table records the assertions checked by the two runs, including the observed first-run failure. The first commit added tests and a progress note only.

Used `git status -sb`, `git rev-parse HEAD c0affeb5`, `git diff --cached --check`, `git diff --check c0affeb5`, `git push -u origin task/phenom-reorder` then `git push origin task/phenom-reorder`, and `git ls-remote --heads origin task/phenom-reorder`. To inspect the Actions evidence, use `gh run list --branch task/phenom-reorder`, `gh run view 52675379601`, `gh run view 52675810488` and `gh api repos/yashkumarvaibhav/naukri247/actions/jobs/<job-id>/logs` for the numbered jobs above. Watched the fix with `gh run watch 52675810488 --interval 30 --exit-status` and checked the commit's check runs through `gh api`. The task workflow runs the Phenom package in the remaining packages group on crawler pushes. Documentation-only pushes do not trigger it. No local builds or tests and no reruns.

Verified `gh run view 52675810488` and `gh api repos/yashkumarvaibhav/naukri247/commits/b35f6a90cf8971484f5cd04cc4745b606cb8d0da/check-runs`. All seven jobs succeeded on the exact code SHA. Lint included vet, staticcheck, gosec and govulncheck. Store-1, store-2, crawl and other ran race tests. Samples covered classifier, extraction, publication preview and calibration. Both Linux builds passed. Actions emitted a nonblocking Node 20 deprecation warning for checkout and setup-go. Workflows stayed untouched.
