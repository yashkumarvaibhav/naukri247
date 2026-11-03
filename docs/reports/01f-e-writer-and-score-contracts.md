# 01f-e — writer lock and score binding

## Progress (2026-11-04, safety repair on `11afaa5`)

Branch `task/01f-gpu-classifier`. CR-15 stays **partial**. No model is selected. The bar stays 95/95/95/0.90. This task did not download a model, run a GPU trial, migrate or prune Azure, crawl, or merge to `main`.

The implementation CI is [run 41699496368](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41699496368) on `11afaa5781da7acde1a461b14630522ec1516f38`. Conclusion: success. Vet, staticcheck, gosec, govulncheck, `go test -race ./...`, the labelled benchmark, `python3 -m unittest burst_test.py` (16 tests, OK), and both architecture builds passed. There is no red run for these commits: they were lint-clean, so staticcheck did not stop the job before the tests. The store package finished in 7.268s and `cmd/naukri247` in 32.998s. The benchmark line is unchanged: precision 1.000, recall 0.993, domain 0.993, sub-domain F1 0.953.

The report commit `24adbfe` is [run 41700103470](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41700103470), also success, on `24adbfe9fb7c06087b6c1b490197aacfaa2f3593`. This paragraph is the only change after that run.

| Commit | What |
|---|---|
| `30571da` | One transaction advisory lock for job, source, and classify-queue writers. Expiry clears a cancelled queue payload. Two-store tests for fallback versus enqueue, and relabel versus a changed board. |
| `65121d1` | `classify score` recomputes inference keys and the exact row set from the current CSV. |
| `11afaa5` | `revision` and `tokenizer_revision` cannot be dropped by the loader compatibility loop. |

`24adbfe` is the report commit after `11afaa5`, and its CI is green. The paragraph that records that run is the commit after `24adbfe`.

## What was still wrong, and what fixes it

### 1. Two writer pairs could deadlock

`noteInvalid` updated the queue row and then locked the job. `enqueueOne` locked the job and then updated the queue. `relabelMatched` locked the job and then the source hashes. A changed board's `touchSource` updated the source and then the job. Conditional freshness checks do not stop Postgres from aborting one of those transactions.

`beginWriter` takes `pg_advisory_xact_lock(247, 2)` before any read or materialization in `ApplyBoard`, `EnqueueClassify`, `ApplyClassify`, backfill, reclassify, and prune. The lock releases on commit or rollback. Cache lookup, export, and scoring do not take it. The two-argument key is not the session lock the tests use to truncate (`247001`).

The holder may wait at `writer-locked`. The other writer blocks on the advisory lock and is not given a second barrier. `writer-before-lock` is only so an older regression can commit the other writer before this transaction reads. Both of those barriers are nil outside tests.

| Regression | Result on `11afaa5` |
|---|---|
| `TestInvalidFallbackCommitsBeforeEnqueueResumes` | Passes. Export returns while the fallback transaction holds the lock. The enqueue waits in `pg_locks`, then finishes after commit. The queue is `pending` with the new key, attempts 0, and a null payload. The stored job stays `software_general` / unsure, and its content hash matches the source. |
| `TestChangedBoardCommitsBeforeRelabelResumes` | Passes. The relabel waits, then runs after the board commit. The job is `Backend Engineer` / `backend`, the source hash matches, the queue is `cancelled` with a null payload, and `ai_ml` is not stored. |
| `TestEnqueueCommitsBeforeOldCancel`, `TestOldCancelCommitsBeforeEnqueue`, `TestJobEditCommitsBeforeRelabel` | Still pass. They now wait before the lock, so the second writer can commit first. The stale answer still does not land. |

### 2. A score could ignore the current CSV

The scorer matched result lines to the prompt file and never checked those keys against the CSV being scored. An old prompt and result pair counted as full coverage for another file with the same row numbers.

`ValidatePromptSet` recomputes the inference key of every non-clear-drop row from the current CSV and the selected model. The prompt file must be exactly that set, with that key, that model, one run id, and `dataset_sha256` of the CSV bytes. A custom `--run-id` is stored and is not a substitute for the dataset hash. Rewriting `dataset_sha256` to the new file does not make old keys valid. Empty results, a partial result file, and a wrong result run id still fail. `Combine` still falls back to the rules when a live answer is missing. The frozen `labeled_titles.csv` and its hidden labels were not edited. The benchmark line above is the same one CI already prints.

| Regression | Result on `11afaa5` |
|---|---|
| `TestScoreBindsToTheCurrentCSV` | Passes. A current file with run id `custom-run-7` meets the bar at coverage 2/2. An edited CSV, a reordered CSV, and a substituted CSV do not, including when the dataset field is rewritten to the new file. Duplicate, missing, and extra prompt rows are rejected. One answer of two stays below the bar at coverage 1/2 and still prints the rules fallback. A different result run id stays at coverage 0/2. |
| `TestEmptyResultsDoNotMeetModelBar` | Still passes, including prompts generated with a custom run id from the frozen CSV. |

### 3. The loader could drop the snapshot pin

`drop_unsupported` removed any constructor argument that was not in the required set. `revision` and `tokenizer_revision` were not in that set, so a loader that rejected them would be called again without the pin.

Both names are now required. A rejecting stub raises, the burst does not retry, and the only call still carries both snapshot arguments.

| Regression | Result on `11afaa5` |
|---|---|
| `test_rejecting_loader_keeps_snapshot_revisions` | Passes, for `revision` and for `tokenizer_revision`. |
| `test_loader_pins_snapshot_and_rejects_mismatch` and the earlier burst tests | Still pass. The suite is 16 tests, previously 15. |

### 4. Expiry cancelled a queue row and left its payload

`expire` set `cancelled` and `answered_at` and did not clear `payload`. `TestExpireClearsPendingRescuePayload` stores a job, queues it with a rescue payload, misses it once (the row stays `pending` and the payload stays), then misses it again. The job is deleted, the kept job remains, and the queue row is `cancelled` with a null payload.

## Commands

On the laptop, edit and git only. No `go test`, no database, no crawl.

```bash
gofmt -w crawler/internal/store/store.go crawler/internal/store/apply.go \
  crawler/internal/store/classify.go crawler/internal/store/reclassify.go \
  crawler/internal/store/safety_test.go crawler/internal/filter/model.go \
  crawler/internal/filter/score.go crawler/cmd/naukri247/classify.go \
  crawler/cmd/naukri247/score_safety_test.go
python3 -m py_compile crawler/gpu/burst.py crawler/gpu/burst_test.py
git push origin task/01f-gpu-classifier
gh run watch 41699496368 -R yashkumarvaibhav/naukri247 --exit-status
```

`gh run watch` exited 0.

## Model quality, not started

Reuse the cached 14B first. Diagnose core-role tagging on development postings that are separate from the frozen 240-row benchmark and the hidden set. Keep legitimate multi-label jobs. At most 3 prompt trials and 30 GPU minutes. No third model. Do not lower 95/95/95/0.90. Do not run this plan in this task. Use a fresh result path when that step is authorized.

Saved scores, still not a selection: 14B precision 97.8%, recall 99.3%, domain 97.0%, sub-domain F1 0.724, 164 items/min. 32B precision 93.7%, recall 99.3%, domain 97.0%, sub-domain F1 0.749, 112 items/min. Neither meets the bar.

No 01g until this safety repair and an independent model-quality evaluation both pass.

## Limits

- No Azure migration, backfill, prune, or crawl. No GPU run and no model download.
- The queue still does not store a run id. Scoring enforces the run id from the prompt file.
- Rollback of migration 005 is unchanged and was not executed. `jobs.description_hash` is not part of that migration.
