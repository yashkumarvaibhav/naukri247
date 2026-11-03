# 01f-d — remaining classifier safety gaps

## Progress (2026-11-03, safety repair on `7eb06ca`, report follows)

Branch `task/01f-gpu-classifier`. CR-15 stays **partial**. No model is selected. The bar stays 95/95/95/0.90. This task did not download a model, run a GPU trial, migrate or prune Azure, crawl, or merge to `main`. The auditor's Azure and SSH checks timed out, so the older live counts were not treated as reverified.

The green implementation run is `7eb06ca`. This report is the commit after that, and its own CI run has to be green on that later SHA.

| Commit | What |
|---|---|
| `c1284b8` | Regressions for stale drop, invalid fallback, both commit orders, supervisor exits, and an empty score. CI failed in staticcheck before those tests ran: [run 41636001030](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41636001030). `internal/store/safety_test.go:507:2: this value of edited is never used (SA4006)`. |
| `5738b6a` | Shared liveness gate, conditional writes, supervisor cleanup, snapshot pin, fresh versus resume, and score coverage. Same staticcheck failure, now at line 508: [run 41638411068](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41638411068). |
| `7eb06ca` | The stale-drop regression reads `edited.Title`. CI passed, including race tests, the labelled benchmark, and the Python burst tests: [run 41638662037](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41638662037). |

`c1284b8` and `5738b6a` never reached `go test` or `python3 -m unittest`. The red evidence is the staticcheck stop. The first execution of the new regressions is the green run.

## What was still wrong, and what fixes it

### 1. A stale answer could still delete or relabel

`applyRow` checked liveness only for a keep. An old `keep:false` for a `RouteDecide` job deleted the posting even after the title and text changed. `noteInvalid` restored the queued rules labels after two malformed answers.

Keep, drop, and invalid fallback now share one check: the live title, department, team, and description must still hash to the queued inference key, and the queue row must still be that key and model version. A miss cancels that row and leaves the job. Other valid answers in the same batch still apply. A job write that loses the queue row afterwards is rolled back to a savepoint, so it is not committed.

| Regression | Where it was added | `7eb06ca` |
|---|---|---|
| `TestStaleKeepLeavesEditedJob` | `c1284b8`. The old keep path already checked staleness, so this one may already have passed. | Passes. Edited sub-domains stay `backend`. The live answer becomes `qa_test`. |
| `TestStaleDropLeavesEditedJob` | `c1284b8`. | Passes. The edited job remains. The live answer applies. |
| `TestStaleInvalidFallbackLeavesEditedJob` | `c1284b8`. | Passes. Two malformed answers do not restore `software_general` or set `tech_unsure`. |
| Rescue fixture in `crawl/safety_test.go` | `c1284b8` asserts `Classify("Associate", "", procurement text)` is not a keep and routes to `decide`, and the export purpose is `decide`. | Passes. It was not a red case. |

### 2. The check was not atomic across two writers

`applyMu` is per process. The identity read took no row lock, and `cancelRow` updated by id. Another `Store` could replace the key, or edit the job, after the first transaction had read it.

The write is conditional: cancel, finish, delete, and relabel all require the key, model version, and posting identity they observed. A savepoint drops a job write when the queue row no longer matches. The tests use two pools and a barrier inside the open transaction. `TestCrawlApplyRaceCancelsStaleAndKeepsLive` stays as delayed-result coverage. It is not a concurrency test.

The barrier waits before either side takes its row lock. Enqueue locks the job, then the queue. Holding the job lock across the barrier would deadlock the test that must commit the edit in that window, so the gate is the conditional update rather than a lock held across the check.

| Regression | `c1284b8` | `7eb06ca` |
|---|---|---|
| `TestEnqueueCommitsBeforeOldCancel` | Not executed (staticcheck). | Passes. The new pending row and `backend` labels stay. |
| `TestOldCancelCommitsBeforeEnqueue` | Not executed. | Passes. Release the old drop first. The job stays. The later enqueue is `pending`. |
| `TestJobEditCommitsBeforeRelabel` | Not executed. | Passes. The freshness read matched, then the other connection committed a new title. `ai_ml` does not land. |

### 3. The supervisor left the process group on some exits

The parent killed the new session only on timeout. Parent SIGINT or SIGTERM, an early worker exit, and a leader that had already exited could leave descendants. `kill_owned_group` used to stop when the leader was gone.

The parent records the process group at start (`pgid` must equal the child pid) and reaps that group on every return, including the `finally` path. A dead leader does not hide the remaining group. A neighbor outside the group is not signalled. Non-finite limits, including NaN, are rejected. The ceiling stays 60 minutes. Partial output is kept. `N247_BURST_KILL_FAIL=1` is a test-only way to make cleanup return failure.

| Regression | `c1284b8` | `7eb06ca` |
|---|---|---|
| `test_non_finite_limit_is_rejected` | Not executed. | Passes. |
| `test_orphan_after_leader_exit_is_reaped` | Not executed. | Passes. |
| `test_parent_signal_reaps_owned_group` | Not executed. | Passes. The neighbor stays alive. |
| `test_cleanup_failure_keeps_partial_output` | Not executed. | Passes. Outcome `cleanup_failed`, partial line kept. |
| The original eight burst tests | Already passed on `5573197`. | Still pass. |

### 4. The model identity was a date

`ModelRevision` was `2026-11-03`. The loader was not given a snapshot commit, and `--model-version` was not checked. Benchmark prompts called `ModelVersion("")` only as a default, which hid a mismatch.

`crawler/internal/filter/model_identity.json` is the source for Go and Python. The approved versions are:

- `Qwen/Qwen2.5-14B-Instruct-AWQ@539535859b135b0244c91f3e59816150c8056698+p1+2026-11-03`
- `Qwen/Qwen2.5-32B-Instruct-AWQ@5c7cb76a268fc6cfbb9c4777eb24ba6e27f9ee6c+p1+2026-11-03`

The loader requests `revision` and `tokenizer_revision`. Prompts, export, apply, the burst summary, and scoring use the same string. A different `--model-version` or input row fails before the engine starts. An unknown model id produces no version. No weights were downloaded.

| Regression | First run |
|---|---|
| `TestModelVersionPinsRevisionPromptAndTaxonomy` | Updated in `5738b6a`. Passes on `7eb06ca`. The revision is 40 hex characters, the 32B snapshot differs, and an unknown id is empty. |
| `test_loader_pins_snapshot_and_rejects_mismatch` | Added with the fix. Passes. The stub loader records the snapshot and the required options. A bad `--model-version` raises. |
| `test_busy_gpu_skips_without_engine` | The summary `model_version` contains the 14B snapshot. Passes. |

### 5. A later run could score an earlier file

The worker appended, or left the previous file in place, when the burst was skipped or failed. The scorer matched row ids and then fell back to the rules, which already pass the bar, so an empty file could print `meets bar`.

A fresh run moves a non-empty output to `*.jsonl.previous` (or a UTC suffix if that name exists) and writes `*.jsonl.run.json` with `run_id`, `model_version`, and `input_sha256`. `--resume` appends only when that manifest matches. Otherwise it exits 2 and does not move the file. vLLM opens the file with `w` unless resume sets `a`.

`classify score` requires `--csv`, `--prompts`, and `--results`. A completion counts only when its inference key, model version, and run id match the prompt. `ModelPass` needs `Needed > 0` and full coverage, and the model score must clear the bar. The rules score is printed as `fallback`. `Combine` still uses the rules when a live answer is missing. An old completion does not count for a new run.

| Regression | First run |
|---|---|
| `test_fresh_run_does_not_keep_old_answers` | Added in `c1284b8` for success, busy, failed load, and timeout. Passes on `7eb06ca`. The old line is absent from the new file and present in `*.previous*`. |
| `test_resume_rejects_a_different_run` | Added with the fix. Exit 2. The old line stays. No `.previous` file. |
| `TestEmptyResultsDoNotMeetModelBar` | Added in `c1284b8`. Passes. Missing prompts and an empty result file both exit non-zero. |
| `TestRulesPassIsNotAModelPass` | Added with the fix. The rules fallback passes. Zero answers, and one answer of many, do not. |
| `TestWrongRunDoesNotScoreAsThisCandidate` | Added with the fix. A different run id or inference key is rejected. |

## Retention and rollback

`TerminalQueueRetention` is 14 days. `PruneClassifyQueue` deletes `done`, `fallback`, and `cancelled` rows whose `answered_at` is older than that. Payloads are set to NULL when a row leaves `pending`. Pending rows and `jobs.expired_jobs` are not deleted.

`TestPruneTerminalQueueKeepsPendingAndFingerprints` was added with the fix and passes. It removes three old terminal rows, keeps a pending payload and a recent `done` row, and keeps the expiry fingerprint.

`naukri247 classify prune` prints the count. It was not run against Azure.

Migration 005 renames the cache key and adds `cancelled` and `absent_runs`. Swapping the binary is not a rollback. Old binaries expect `description_hash` and a status of `pending`, `done`, or `fallback`. Stored inference keys must not be copied back. This was not executed:

```sql
BEGIN;
TRUNCATE jobs.classify_cache;
TRUNCATE jobs.classify_queue;
ALTER TABLE jobs.classify_queue DROP CONSTRAINT classify_queue_status_check;
ALTER TABLE jobs.classify_queue ADD CONSTRAINT classify_queue_status_check
  CHECK (status IN ('pending', 'done', 'fallback'));
ALTER TABLE jobs.classify_queue DROP COLUMN absent_runs;
ALTER TABLE jobs.classify_queue RENAME COLUMN inference_key TO description_hash;
ALTER TABLE jobs.classify_cache RENAME COLUMN inference_key TO description_hash;
COMMIT;
```

`jobs`, `job_sources`, and `expired_jobs` are not part of that statement. `jobs.description_hash` is unchanged by migration 005.

## Commands

On the laptop, edit and git only. No `go test`, no database, no crawl.

```bash
gofmt -w crawler/internal/store/classify.go crawler/internal/store/apply.go \
  crawler/internal/store/safety_test.go crawler/internal/filter/model.go \
  crawler/internal/filter/score.go crawler/internal/filter/inference_test.go \
  crawler/internal/filter/model_test.go crawler/internal/filter/tech_bench_test.go \
  crawler/cmd/naukri247/classify.go crawler/cmd/naukri247/main.go \
  crawler/cmd/naukri247/score_safety_test.go
python3 -m py_compile crawler/gpu/burst.py crawler/gpu/burst_test.py
git push origin task/01f-gpu-classifier
gh run list -R yashkumarvaibhav/naukri247 -L 8
gh run watch 41638662037 -R yashkumarvaibhav/naukri247 --exit-status
```

CI on `7eb06ca` ran vet, staticcheck, gosec, govulncheck, `go test -race ./...`, `TestLabeledBenchmark`, `python3 -m unittest burst_test.py` from `crawler/gpu`, and linux/amd64 and linux/arm64 builds. All passed.

## Model quality, not started

Reuse the cached 14B first. Diagnose core-role tagging on development postings that are separate from the frozen 240-row benchmark and the hidden set. Keep legitimate multi-label jobs. At most 3 prompt trials and 30 GPU minutes. No third model. Do not lower 95/95/95/0.90. Do not run this plan in this task.

Saved scores, still not a selection: 14B precision 97.8%, recall 99.3%, domain 97.0%, sub-domain F1 0.724, 164 items/min. 32B precision 93.7%, recall 99.3%, domain 97.0%, sub-domain F1 0.749, 112 items/min. Neither meets the bar.

No 01g until this safety repair and an independent model-quality evaluation both pass.

## Limits

- The red runs did not execute the new tests. Staticcheck stopped the job first.
- Apply rejects a mismatched `model_version` and will not write a changed inference key. The run id is enforced when scoring a candidate. The queue does not store a run id.
- No Azure migration, backfill, prune, or crawl. No GPU run and no model download.
- The earlier Azure and SSH checks were not repeated.
