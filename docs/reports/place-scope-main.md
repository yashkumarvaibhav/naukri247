# CR-5 place scope integration

## Progress

The worktree started clean on `task/place-scope-main`. Verified both remote tips.
The first parent is `c0e903b089596c43ccdbe086807676805c8458e8` (main).
The second is `e4474459aa8f6e37a439e6be1ca7d060e4a945bd` (place-scope-office).
The common base is `cbcfadb115ad472ddcdef0d5b739e72d103f374a`.
Wrote the plan below before resolving either conflict. Merge commit
`0c388594508a950e2ac56fd706211196587fe2c8` is pushed with these parents.
The two integration tests are in the final code commit
`a27647b01c83a856e4a5b8cc0775396db5edc6a4`. All seven checks on that
commit passed. The last commit updates only this report.

## How the changes overlap

* In `crawl/run.go`, main restores proved details, remembers direct card URLs,
  queues unrequested cards and shares a `careerpage.DetailBudget` per employer
  across both passes. The office branch bypasses signature reuse for old place
  decisions and writes a rules key alongside the rollback key. Check the old
  mark before reuse, retain the restore and fallback callbacks, and keep
  empty signatures out of exclusion keys. Carry unresolved marks through
  failures and deferrals. Replace them only after a completed decision, even
  on a partial list. Preserve other exclusions and the boundary between a
  remote label and its office.
* In `platform/careerpage/reader.go`, main finishes pagination before reading
  links and centralizes proof, error handling and budget reservation. The office
  branch postpones old marks behind ordinary reads. Schedule both groups
  through main's existing detail path. Keep the original slug proof and a
  single allowance. Both page cards and links spend it, so include both modes
  in the same employer group. Yield the worker before rechecks, outside the
  card request lock. Keep the exit signal for empty lists and errors.
* Card fallback and proved detail have distinct signatures. Check both when
  scheduling the optional read, keep the waiting order within each group and
  leave the result in list order. An inconclusive card read can still supply
  main's fallback without consuming the prior place decision. Preserve main's
  date handling and migrations 048–050 unchanged.

## Verification

* `TestLinkPlaceMarkBudget` spends 39 slots on a synthetic sibling site
  through the real DetailBudget. Only the fixture setup changed. All
  three passes and their original assertions remain.
* `TestCardFallbackWithOldPlaceMark` checks a new inline fallback and a
  failed read of a stale inline mark on the same list.
* `TestCardBudgetEndsBeforePlaceRecheck` starts with a direct detail mark
  first in the waiting queue. A sibling links site has spent 39 slots.
  The new card receives slot 40. Only the old ID waits for the next pass.
* Both tests check the exact pair of old keys, fallback URL, text and
  signature, request counts, listing order and recovery under the same
  ID in Mumbai. The second pass reuses the completed fallback.

## Checks and reproduction

1. Inspected `git status -sb`, `git rev-parse HEAD origin/main origin/task/place-scope-office`,
   `git ls-remote origin refs/heads/{main,task/place-scope-office,task/place-scope-main}`
   and the parent diffs. Read CR-5 and the office report at the incoming commit.
2. Ran `git merge --no-ff --no-commit origin/task/place-scope-office`.
   `git diff --name-only --diff-filter=U` showed only the two paths above.
   The two scheduling changes outside those files are in `crawl/enterprise.go`
   (group page and links together) and `careerpage/optional.go` (queue stale
   cards after ordinary reads before entering the existing card request path).
3. Ran `gofmt -w` on the integrated Go files, `git diff --cached --check`,
   `git commit`, then `git push -u origin HEAD:refs/heads/task/place-scope-main`
   for the merge. Subsequent commits use `git push origin HEAD:refs/heads/task/place-scope-main`.
   Checked the two parents with `git show -s --format='%H %P' 0c388594`.
4. Compared new tests using `git diff --name-status c0e903b0 HEAD -- '*_test.go'`
   and `git diff e4474459 HEAD -- crawler/internal/crawl/place_marks_test.go`.
   No main test changed. Office assertions are intact. The diff against main
   leaves migrations, workflows, dependencies and seed data untouched.
5. Used `gh run list --branch task/place-scope-main`,
   `gh run watch 52785461339 --interval 20 --exit-status` and
   `gh run view` with numeric IDs, commit hashes and job results.
   The existing crawler task workflow runs `go test -timeout=25m -race ./internal/crawl`
   from `crawler/` in Actions. The store suite includes `TestPlaceMarkRecovery`.
   Both new tests use made-up HTML and loopback handlers in CI.

## GitHub Actions evidence

The only workflow on `a27647b01c83a856e4a5b8cc0775396db5edc6a4` was
[crawler (task) 52785461339](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52785461339).
The watch exited 0. Verified each job against the commit's check runs via
`gh api`. All seven finished successfully.

| Job | Job ID |
|---|---|
| Crawl | [163385157534](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52785461339/job/163385157534) |
| Store, company ladder cost | [163385157251](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52785461339/job/163385157251) |
| Store, remaining tests | [163385157960](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52785461339/job/163385157960) |
| Other packages | [163385157296](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52785461339/job/163385157296) |
| Samples | [163385157469](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52785461339/job/163385157469) |
| Lint | [163385157348](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52785461339/job/163385157348) |
| Linux amd64 and arm64 builds | [163385156782](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52785461339/job/163385156782) |

The verbose output of the second store job explicitly shows PASS for
`TestPlaceMarkRecovery/successfactors`, `/careerpage` and `/worldwide`.
These cover partial passes, original IDs, confirmed foreign controls and
saved worldwide wording beside an office.

The merge push at `0c388594508a950e2ac56fd706211196587fe2c8` also passed
[API 52785255588](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52785255588),
[web 52785255508](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52785255508)
and [ops 52785255579](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52785255579).
Web skipped its two branch-specific landing jobs. The test push superseded
[crawler 52785255623](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52785255623).
That run was cancelled without a failing job. No reruns.

## Still open

No failing checks or unresolved conflicts. Actions warned about the Node.js 20
targets of checkout and setup-go. Workflows are unchanged. No local tests or
builds, live board requests, external database or server work, PR, main push,
release or backfill. The effect on live postings remains unmeasured.
