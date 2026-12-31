# Closed marks

## Progress

Synthetic regressions first on task/closed-marks from e13c2491. Actions only.

## What the fixtures show

All five forms already parse at e13c2491. The shared-form guard skipped the parser
for inline jobs, even after the reader had separated their text. A card deadline
could also disappear when a richer detail replaced the card. With no live or
private data, these are reproducible causes, not a diagnosis of individual rows.

| Label and value | Existing parser path | Last day in India |
|---|---|---|
| Application deadline: Nov 16, 2026 | month first, comma | 2026-11-16 |
| Last date : Dec. 30, 2026 | optional spaces, dotted abbreviation | 2026-12-30 |
| closing date: 19 Nov 2026 | day first, short month | 2026-11-19 |
| closing date: 16/11/2026 | 16 cannot be a month | 2026-11-16 |
| closing date: 30 November 2026 | day first, full month | 2026-11-30 |

Rules 12 pass job-local evidence separately from apply identity. Structured priority,
posting bounds and India midnight expiry remain. A closed mark or explicit reservation
rejects the source immediately. A present source retains its ID, a sibling can still
keep the job public and an identical reopened body can restore publication.
Actual disappearance still uses CR-9.

Zoho previously accepted any nonempty list text. Ellipses and dangling connectives
trigger same-ID recovery. A unique embedded record saves a page request. Otherwise
the shared 300-detail domain counter bounds reads. A completed teaser signature
permits reuse. Ordinary failures or deferral leave the board partial, preserve good
text and allow a new teaser without confirming it. Protection stops still fail the board.
A cut without a recognizable ending can escape detection.

## Verification

- 227fba9ca782c137dee457fb23e2b659ff21b7fc · 53049693141 · crawler / other
  164268861378 · TestStoryNavigationBesideRealLinks, adjacent_test.go:154.
  Three links comparisons differed with two complete jobs. Use the same scoped
  entry as the existing list signature, avoiding a second subtree serialization.
- cd6c38e3358b1aa14a1380c4d16f6b2ed410f77d · 53050151682 · crawler / crawl
  164270365530 · TestWorkdayWarmCrawlReusesDetailExclusions, run_test.go:304.
  Empty exclusions on the first internal-only read. Restore signature caching
  for internal decisions. Closed marks remain separate from that cache.
- ea794c2ccf8baea11565d4baa266f16647ccf89d · [53051221863](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53051221863)
  passed all seven jobs (build, lint, samples, other, crawl, store-1, store-2).
  Reproduce via a crawler push on the task branch. Used `gh run watch 53051221863 --exit-status --interval 20`
  and `gh run view 53051221863 --json status,conclusion,headSha,jobs`.
  Local formatting and `git diff --check e13c2491` only. No live verification or release.
- 6b115251d31db84053e25615ca27925cce85d75d · 53055619633 · crawler / crawl
  164288154532 · TestMarksUpgradePartialBudget, marks_cache_test.go:153.
  Pass 3 reread ID 1. A completed retry was mistaken for an unseen partial row.
  b31e7e74 explicitly resolves it and f5f660b3 covers the transition.
