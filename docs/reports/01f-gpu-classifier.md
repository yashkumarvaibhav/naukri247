# 01f — GPU classifier

## Progress (2026-11-03, both models scored, neither meets the bar)

Branch `task/01f-gpu-classifier`, from `task/01-crawler` plus `origin/main` (`7e33044`, CR-15).

`Qwen/Qwen2.5-14B-Instruct-AWQ` (Apache-2.0, 9.3 GB) scored the 240-row benchmark on GPU 0: precision 97.8%, recall 99.3%, domain 97.0%, sub-domain F1 0.724. The first three clear the bar. Sub-domain F1 does not (bar 0.90). The burst classified 176 rows in 64 seconds (164 items/minute), host CPU 32%, RSS about 2.3 GB, then unloaded. GPU 0 was 0 MiB afterwards.

vLLM is 0.32.0+cu129 in `venvs/gpu129` because the machine's driver is CUDA 12.9. The engine runs in-process with eager mode; the multiprocess engine hung on this host. Weights were downloaded with xet disabled after xet stalled.

`relabelJob` read job-source rows and updated them on the same connection, which made `TestClassifyQueueCacheRescueAndFallback` fail with "conn busy". The rows are closed before the updates. CI on `0bb4a85` is green, including that test. The burst script now redirects Triton, FlashInfer, Torch, vLLM, CUDA, Hugging Face and uv caches into the project folder, and exits if a run creates anything new under `~/.cache`, `~/.triton`, `~/.nv` or `~/.local/share`.

Stalled partial files are gone. The Hugging Face folder is 28 GB, which is the complete 9.3 GB 14B weights plus the complete 18.0 GB 32B weights.

`Qwen/Qwen2.5-32B-Instruct-AWQ` (Apache-2.0, 18.0 GB) fits in the 60% cap. vLLM reported 18.47 GiB of weights, 1.58 GiB of activation, and 3.65 GiB of KV cache, inside the 23.7 GiB budget. A 5,120-token request has room for about 2.9 at once, so the batch was left as it is. The cap was not raised. The burst classified 176 rows in 95 seconds (112 items/minute), host CPU 41%, RSS about 2.6 GB, then unloaded. GPU 0 was 0 MiB afterwards, and the home-directory cache check found nothing new.

Scores on the 240-row file, bar 95% / 95% / 95% / 0.90:

| Model | Licence | Size | Precision | Recall | Domain | Sub-domain F1 | Items/min | GPU seconds |
|---|---|---|---|---|---|---|---|---|
| Qwen2.5-14B-Instruct-AWQ | Apache-2.0 | 9.3 GB | 97.8% | 99.3% | 97.0% | 0.724 | 164 | 64 |
| Qwen2.5-32B-Instruct-AWQ | Apache-2.0 | 18.0 GB | 93.7% | 99.3% | 97.0% | 0.749 | 112 | 95 |

Neither model meets the bar, so none is selected. The 14B model is the one that uses less GPU time and is the only one that clears precision. Sub-domain F1 is the miss for both. Azure backfill and the live crawl stay off until a model clears the bar.

## What the code does

`naukri247 classify prompts` writes one JSONL row per benchmark posting the rules do not clearly drop. `classify score` applies the model answers and prints the CR-6 line. `classify export`, `classify apply`, and `classify backfill` are the database side. `crawler/gpu/burst.py` checks GPU 0, loads the model at 60% of the 40 GB card (24 GB), classifies, unloads, and writes GPU seconds, items, and host CPU and RSS.

CI has no GPU. It tests the queue, the prompt, and the JSON fixtures.
