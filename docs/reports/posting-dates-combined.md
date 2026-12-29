# Posting dates and ages together

## Progress

2026-12-29 · Integration candidate only. The clean local branch
`task/posting-dates-combined` already started at verified origin main
`b040d921d227598b821f21422a8b9b4427d707fe`. The remote candidate was absent.

| Merge | Second parent verified at origin | Resolution |
|---|---|---|
| `dd23f45c435dc6521934dce7573004b2da9d7426` | `task/posting-dates-all` at `3235fa05cfbaf971cb09d65058956490ef5cfc26` | Kept both Oracle field sets, all prefix and repost tests and both traceability additions. |
| `ea59757046986a951a7fd189b48ed87741914dd7` | `task/posting-dates-age` at `00121550290ecfbac77eedc287b80671bdfdc280` | Kept both traceability sections at each conflict. SQL merged automatically. |

Before merging, checked the existing failures. Crawler 52538074273 missed job-local dates
and web 52544608789 failed four saved-order assertions. Their fixes are in the inputs.
API 52529231521 failed at the connected browser step. API 52544851975 failed at
+55 ms combined scoring against +40 ms and skipped connected checks. These are
parent results only. No new behavior, tests, resource changes or threshold changes.

## Integration review

- Git tree comparisons match main for all of `data` and `.github`, and the age tip
  for `api` and `web`. The second merge changes only 048 and the visibility test
  under `crawler`. Both original date reports and the later site, view and age
  evidence remain in branch history.
- Inspected `crawl/run.go`, `store/apply.go` and `store/store.go`. On truncated
  lists, fresh or validly reused nonempty text can confirm only retained IDs.
  Generic JSON-LD discovery is excluded. A confirmation can clear that source's
  prior miss. It cannot advance board success or absence. Reviewed date recovery
  stays separate. Oracle keeps the bounded office revisit and date aliases.
  Phenom preserves the list prefix through canonical validation and keeps repost evidence.
- Compared 048 with both parents. Unproved Workday stamps stay excluded at source
  and canonical level. A later instant or unknown clock fails even on the same India
  day. Only a literal day has the clock exception. Later days remain ineligible.
  Explicit online-since bounds survive cluster shrinkage. All three eligibility flags
  use the guarded effective date. The security barrier keeps the single jobs scan,
  live-over-legacy precedence, shared India days and separate quarantine and source
  confirmation checks, including the 7-day and Workday 14-day windows.
- LJ-14 orders confirmed timestamps first, then evidence periods and descending
  numeric ID before the cap. Age uses the displayed fact and India calendar.
  Raw timestamps alone cannot confirm old saved rows.

## Verification

Used `git ls-remote --heads origin`, `git rev-parse`, `git merge-base`, `git show`,
`git diff`, `git ls-tree`, `git diff --cached --check` and `gh run view`.
Used `git merge --no-ff --no-commit` once per pinned SHA in table order.
One push with `git push origin HEAD:refs/heads/task/posting-dates-combined`
requests the existing crawler, API and web task workflows. Connected browser tests
are inside API. At push time results are pending. Match runs to the full pushed
SHA and use numeric run IDs with `gh run watch`. Keep skipped checks separate
from passes. No local builds or tests and no retries.

## Compatibility and rollback limits

This candidate assumes an uninstalled 048. An intermediate installed version
would need separate review. No installation or data change here. For a future
authorized rollout see [site procedure](posting-dates-site.md#rollout-and-rollback)
and [history assumptions](posting-dates-all.md#historical-cutover). Pause ingestion
and delivery, verify the final schema and narrow grants, then API with old Worker,
version 2 Worker and corrected writer last. Verify both saved-copy shapes, digest
and visibility fence. An old cursor restarts and a bounded copy cannot recover
omitted rows. Keep the compatible API for Worker rollback. Pause the writer
instead of resuming an old one against classified rows. An old API can expose
withheld dates. Full rollback needs compatible data and a fenced saved copy,
and all 048 readers must drain before revoking access. Git rollback alone
does not reverse persisted facts, snapshots or grants. No production coverage
or deployment conclusion follows from repository fixtures.
