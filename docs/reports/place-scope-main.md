# CR-5 place scope integration

## Progress

The worktree started clean on `task/place-scope-main`. Verified both remote tips.
The first parent is `c0e903b089596c43ccdbe086807676805c8458e8` (main).
The second is `e4474459aa8f6e37a439e6be1ca7d060e4a945bd` (place-scope-office).
The common base is `cbcfadb115ad472ddcdef0d5b739e72d103f374a`.
This plan precedes conflict resolution. Actions verification is pending.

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

## Verification plan

Adapt the office budget fixture by spending real DetailBudget slots with
synthetic reads. Retain every assertion. Add card fallback and exhausted
budget coverage, then check the exact push and jobs in GitHub Actions.
