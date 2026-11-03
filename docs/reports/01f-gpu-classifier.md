# 01f — GPU classifier

## Progress (2026-11-03, first model scored, second model downloading)

Branch `task/01f-gpu-classifier`, from `task/01-crawler` plus `origin/main` (`7e33044`, CR-15).

`Qwen/Qwen2.5-14B-Instruct-AWQ` (Apache-2.0, 9.3 GB) scored the 240-row benchmark on GPU 0: precision 97.8%, recall 99.3%, domain 97.0%, sub-domain F1 0.724. The first three clear the bar. Sub-domain F1 does not (bar 0.90). The burst classified 176 rows in 64 seconds (164 items/minute), host CPU 32%, RSS about 2.3 GB, then unloaded. GPU 0 was 0 MiB afterwards.

vLLM is 0.32.0+cu129 in `venvs/gpu129` because the machine's driver is CUDA 12.9. The engine runs in-process with eager mode; the multiprocess engine hung on this host. Weights were downloaded with xet disabled after xet stalled.

`relabelJob` read job-source rows and updated them on the same connection, which made `TestClassifyQueueCacheRescueAndFallback` fail with "conn busy". The rows are closed before the updates. CI on `0bb4a85` is green, including that test. The burst script now redirects Triton, FlashInfer, Torch, vLLM, CUDA, Hugging Face and uv caches into the project folder, and exits if a run creates anything new under `~/.cache`, `~/.triton`, `~/.nv` or `~/.local/share`.

Stalled 14B partial files were deleted. The Hugging Face folder is 13 GB: the complete 9.3 GB 14B weights, plus the 32B download still in progress. GPU memory stays capped at 60% for the 32B run.

Next: `Qwen/Qwen2.5-32B-Instruct-AWQ` (Apache-2.0, 18 GB) is downloading into the same cache. Not done yet: that model's scores, the Azure backfill, and one crawl plus its burst.

## What the code does

`naukri247 classify prompts` writes one JSONL row per benchmark posting the rules do not clearly drop. `classify score` applies the model answers and prints the CR-6 line. `classify export`, `classify apply`, and `classify backfill` are the database side. `crawler/gpu/burst.py` checks GPU 0, loads the model at 60% of the 40 GB card (24 GB), classifies, unloads, and writes GPU seconds, items, and host CPU and RSS.

CI has no GPU. It tests the queue, the prompt, and the JSON fixtures.
