# Closed marks

## Progress

Tests first on `task/closed-marks` from `e13c2491`. Follow-up fixtures start at
`008a056e` and `0c8309ec`. Synthetic Actions checks only. No live data or release.

## Evidence and behavior

All five forms already parsed at the base revision. Shared forms suppressed
extraction even for separate jobs. A richer detail could also replace the card
deadline. These are reproducible causes. Individual production rows were not read.

| Job label | Parser path | India last day |
|---|---|---|
| Application deadline: Nov 16, 2026 | month first, comma | 2026-11-16 |
| Last date : Dec. 30, 2026 | spaces, dotted abbreviation | 2026-12-30 |
| closing date: 19 Nov 2026 | day first, short month | 2026-11-19 |
| closing date: 16/11/2026 | 16 cannot be a month | 2026-11-16 |
| closing date: 30 November 2026 | full month | 2026-11-30 |

Read each job's own section, record and verified detail. Honor job badges and
explicit closure sentences. Ignore contracts, office hours, neighbors, document
validity and notice periods. A bullet separates joining and application dates.
Group eligibility stays public. Named reservations and PRF restrictions hide
the source while retaining its ID. Names and teaser endings use heuristics.

Zoho checks unique same-ID embedded text before a detail request. Ellipses or
dangling connectives signal a teaser. A failed read preserves good text or keeps
a new teaser incomplete. Unmarked cuts can escape detection. Version 12 checks
matching version 11 detail signatures. Partial lists retain successful proofs.
Separate retry keys prevent a list ETag or exclusion from hiding a reopening.
Ordinary exclusions still work. Closed sources need fresh evidence to reopen.

## Actions evidence

- 227fba9ca782c137dee457fb23e2b659ff21b7fc · 53049693141 · other 164268861378
  · adjacent_test.go:154, three differences beside employee stories. Reused the scoped entry.
- cd6c38e3358b1aa14a1380c4d16f6b2ed410f77d · 53050151682 · crawl 164270365530
  · run_test.go:304, missing Workday exclusion. Restored warm reuse. 53051221863 passed.
- 6b115251d31db84053e25615ca27925cce85d75d · 53055619633 · crawl 164288154532
  · TestMarksUpgradePartialBudget, marks_cache_test.go:153, pass 3 reread ID 1.
  b31e7e74 distinguishes completed retries from unseen partial rows.
- 760f6f942a1a943ec09096e033e7a88199bbe8a2 · 53056855248 · store-2 164292222554
  · TestPlaceMarkRecovery, place_marks_test.go:149. Pass 2 read the foreign
  detail twice cumulatively. Leave cached exclusions to their existing recheck path.
- cdecfae2bb7e732ac85f450cc85f85bd72d10c78 · [53058291904](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53058291904)
  passed all seven jobs. Linked reads were 40/1/0 and enterprise reads 1/1/1/0
  with one slot left. Reproduce by pushing crawler changes on a task branch.
  Ran `gh run watch 53058291904 --interval 60 --exit-status` and `git diff --check e13c2491`.

- 08f7393d225ced1548b726c4138684cc0dbbbb37 · 53060545094 · other 164304219129
  · closing_test.go:61 accepted “Applications close 12/12/26”, :101 hid Riya Sen,
  reader_test.go:1078 attributed a neighboring status to Backend Engineer.
- 07e2b1d49aaa88486270e7231ac8b00073d74623 · 53061598912 · crawl 164307766880
  · closed.go:12 redeclared vacancyText from stories.go:16. Renamed helper.
