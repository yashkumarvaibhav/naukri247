# 01f-c — classifier pipeline safety

## Progress (2026-11-03, safety fixes on `d9e71e7`, report follows)

Branch `task/01f-gpu-classifier`. CR-15 stays **partial**. No model is selected. Azure was not migrated, backfilled, or crawled. No model was downloaded and no weights or caches were deleted. The green implementation run is `d9e71e7`. This report is the commit after that, and its own CI run has to be green on that later SHA.

| Commit | What |
|---|---|
| `0110df8` | Regressions only. CI failed: [run 41620540801](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41620540801). |
| `cb1b1f7` | Observation, stale answers, warm-cache writes, inference key, migration `005`. |
| `a9695ba` | Burst process-group deadline. |
| `d9e71e7` | Burst tests run from `crawler/gpu`. CI passed: [run 41623014936](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41623014936). |

`a9695ba` itself went red on the burst step because `working-directory: gpu` resolved to the repository root (`/home/runner/work/naukri247/naukri247/gpu`). The Go tests, vet, staticcheck, gosec, and govulncheck on that commit passed. [Run 41622764752](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41622764752).

## What failed, and what fixes it

### 1. A rescued listing was treated as absent

A rules-drop that the model keeps is still on the board. Later full responses used to send only kept postings, so `missUnseen` counted the rescued source as missing. A cache hit did not reset `missed_runs`.

`ApplyInput.Observed` now lists every location-passing source that is not a clear title or department drop. `applyFull` treats those ids as seen and resets `missed_runs` only when it is already non-zero. A 304 confirms an existing queue absence. Truncation does not count. Two full misses cancel an unstored rescue.

| Regression | `0110df8` | `d9e71e7` |
|---|---|---|
| `TestRescuedJobSurvivesTwoFullResponses` | Passed for the wrong fixture: the associate still had department Engineering, which the rules keep. | Passes with an empty department and a non-tech JD, so the rules route is `decide` and `Keep` is false. |
| `TestRescuedJobSurvivesFullThen304` | Same fixture. | Passes on the corrected fixture. |
| `TestRealAbsenceStillExpires` | Same fixture. | Passes. Hook once, one fingerprint, the engineer remains. |
| `TestTruncationDoesNotCountAsAbsence` | Same fixture. | Passes. |
| `TestListedRescueSourceIsNotMissedWhenAnotherSourceExists` | Same fixture. | Passes. |

The corrected fixture landed in `cb1b1f7` together with the fix, so there is no red run of that fixture. The red run still shows the other safety failures below.

### 2. One stale answer rolled back the batch

A kept job queued for tagging has no rescue payload. If it expires first, the foreign key sets `job_id` to null and `applyRow` used to return `rescue payload missing`, which rolled the whole transaction back.

`expire` still calls the hook and writes the fingerprint, then cancels pending queue rows for those job ids before the delete. `applyRow` cancels, and continues, when the payload is missing, `absent_runs > 0`, the fingerprint blocks the insert, the job is gone, or the live title, department, and text no longer match the queued inference key. An old keep answer does not insert a closed listing.

| Regression | `0110df8` failure | `d9e71e7` |
|---|---|---|
| `TestExpiredTagDoesNotRollbackLiveAnswer` | `rescue payload missing` | Passes. Hook once, live sub-domain `qa_test`, expired URL stays gone. |
| `TestVanishedRescueIsNotInserted` | the answer inserted the associate | Passes. Count stays 0. The hook does not run. |
| `TestStaleAnswerDoesNotRelabelChangedInput` | title stayed Backend Engineer and sub-domains became `ai_ml` | Passes. Sub-domains stay `backend`. |
| `TestCrawlApplyRaceCancelsStaleAndKeepsLive` | added with the fix | Passes. Empty board twice, then a live posting, then both answers in one apply. |

### 3. A warm crawl rewrote unchanged rows

Every cache hit updated the queue, and `relabelJob` set `updated_at = now()`. A full response could store rule labels and then put the model labels back.

The crawl resolves `CachedClassify` before `ApplyBoard`. A hit is combined into the posting and is not queued again. An already-done queue row with the same inference key and model version is left untouched. `relabelJob` updates the job, the search row, and source hashes only when the new values differ.

| Regression | `0110df8` failure | `d9e71e7` |
|---|---|---|
| `TestWarmCacheRepeatDoesNotRewrite` | `warm repeat wrote rows` | Passes. `ctid`, `updated_at`, content hashes, `description_hash`, and sub-domains stay put on a Lever list that already includes the description. |

### 4. The cache ignored title and department

`CacheKey` hashed only the description once it was non-empty. The prompt also reads the title and the department. `jobs.description_hash` is unchanged and still dedups on the plain text.

The cache primary key is `(inference_key, model_version)`. The key hashes `naukri247-inference`, the model version, the title, the department, and the requirements and responsibilities sections. `ModelVersion` is `<id>@<ModelRevision>+<PromptVersion>+<TaxonomyVersion>` (`2026-11-03`, `p1`, `2026-11-03`). JSON answers may use `inference_key` or `description_hash`; both carry the inference key.

| Regression | `0110df8` failure | `d9e71e7` |
|---|---|---|
| `TestCacheKeyIncludesTitleAndDepartment` | the two titles shared one key | Passes. A department edit changes the key. The key is not `description_hash`. |
| `TestCacheKeyReusesIdenticalDecisionInputs` | passed (identical inputs already matched) | Passes. |
| `TestModelVersionChangeMissesCache` | passed (a different `model_version` was already a miss) | Passes. |
| `TestSameTextDifferentRolesDoNotShareAnswer` | `export rows=1, want 2` | Passes. One `description_hash`, two inference keys. The DV answer does not retag the STA job. |
| `TestModelVersionPinsRevisionPromptAndTaxonomy` | added with the fix | Passes. Revision, prompt, and taxonomy each change the key. |

### 5. The deadline could not stop a stuck load

The old script checked the clock between batches, inside the same process as `LLM()` and `llm.chat`. A stuck load could not be killed, and an unexpected constructor argument, including a memory or device option, was dropped.

The parent re-executes the script with `N247_BURST_WORKER=1` in a new session. `burst_limit_seconds` caps the wall clock at 60 minutes. On timeout the parent signals that process group only (`pgid` must equal the child pid), keeps the JSONL already written, and records `outcome=timeout`, `skipped=false`. A busy or unreadable GPU is `outcome=skipped` and exit 0. A non-zero engine is `outcome=failed` and a non-zero exit. `gpu_memory_utilization`, `tensor_parallel_size`, `max_model_len`, `quantization`, and `trust_remote_code` are never removed. `CUDA_VISIBLE_DEVICES` is forced to `0`. Importing the module does not create directories or walk the home directory. GPU 0, the 2 GB / 10% idle check, the 60% cap (never above about 24 GB), `nice 19`, the cache redirects, and the home-leak check are unchanged.

The burst step did not start on `0110df8`, because `go test` failed first. `gpu/burst_test.py` is what failed the import and the missing supervisor on that tree. `d9e71e7` runs it with fake GPU and engine processes and no vLLM.

| Regression | `d9e71e7` |
|---|---|
| `test_limit_is_capped_at_one_hour` | Passes. 2 minutes → 120 seconds. 60 and 90 minutes → 3600. |
| `test_required_options_are_not_dropped` | Passes. Device stays `0`. |
| `test_busy_gpu_skips_without_engine` | Passes. `gpu_busy`, exit 0. |
| `test_unavailable_gpu_skips` | Passes. `gpu_check_failed`, exit 0. |
| `test_stuck_load_is_killed` | Passes. `timeout`, output file exists, items 0. |
| `test_stuck_generation_keeps_partial_output` | Passes. The flushed line is kept, items 1. |
| `test_cleanup_kills_only_the_owned_tree` | Passes. The grandchild is gone. A `start_new_session` neighbor stays. |
| `test_engine_failure_is_not_a_skip` | Passes. `failed`, non-zero exit. |

## Commands

On the laptop, edit and git only. No `go test`, no database, no crawl, no model download.

```text
gofmt -w internal/filter/model.go internal/filter/inference_test.go \
  internal/store/classify.go internal/store/apply.go internal/store/store.go \
  internal/store/safety_test.go internal/store/classify_test.go \
  internal/crawl/run.go internal/crawl/queue.go internal/crawl/safety_test.go \
  cmd/naukri247/classify.go
python3 -m py_compile gpu/burst.py
git push origin task/01f-gpu-classifier
gh run list -R yashkumarvaibhav/naukri247 -L 8
gh run watch 41620540801 -R yashkumarvaibhav/naukri247 --exit-status
gh run watch 41622764752 -R yashkumarvaibhav/naukri247 --exit-status
gh run watch 41623014936 -R yashkumarvaibhav/naukri247 --exit-status
```

`d9e71e7` job `test`: vet, staticcheck, gosec, govulncheck, `go test -race ./...`, the labelled benchmark, `python3 -m unittest burst_test.py`, and linux/amd64 plus linux/arm64 builds. All passed in 1m33s.

## Schema and cache rollout

Do this only after the safety repair is audited, and before any classify run. This task did not connect to Azure.

Azure, at the start of this step, had 3,494 jobs and no migration `004`. The classify tables are not there. CI applies `001` through `005` on an empty Postgres 18.

1. Apply `004_classify.sql` (creates `classify_cache`, `classify_queue`, `classify_bursts`).
2. Apply `005_inference.sql`. It renames `description_hash` to `inference_key` on the cache and the queue, adds `classify_queue.absent_runs`, and allows status `cancelled`.
3. Leave `classify_cache` empty. The stored bytes of an old description hash are not inference keys, and `model_version` is now `<id>@2026-11-03+p1+2026-11-03`. A miss recomputes. Do not copy old hashes forward.
4. Do not backfill labels and do not turn the model on for a live crawl until a model clears 95/95/95/0.90 on the frozen benchmark and the hidden set.

`jobs.description_hash` is not part of this migration.

## Remaining work

CR-15 is still partial. Saved answers rescore to sub-domain F1 0.724 (14B) and 0.749 (32B). 32B precision is 93.7%. The bar is 95/95/95/0.90.

Next quality step, not run here: start from the 14B weights already on Mudit's server. They have the higher precision (97.8%) and the higher throughput (164 items/min). Diagnose mistakes on postings that are not the frozen benchmark. Tag the core role, and keep a real multi-label job when the posting actually has more than one role. Freeze the benchmark and the hidden labels, and version each prompt. Propose a small bounded trial and GPU budget before any new burst. After that prompt is audited, run the hidden and fresh evaluation. Only then consider a backfill and a model-enabled crawl check.

Extraction (01g) stays blocked on that evaluation and on applying migrations `004` and `005`.
