# 01f — GPU classifier

## Progress (2026-11-03, code on the branch, benchmark not run yet)

Branch `task/01f-gpu-classifier`, from `task/01-crawler` plus `origin/main` (`7e33044`, CR-15).

Done in the repo: the queue, the cache, prompt building, JSON checking, the crawl hook, and `crawler/gpu/burst.py`. Clear title and department decisions stay with the rules. Unclear postings, including ones the rules would drop, are queued, and so is sub-domain tagging for kept jobs. A missing or invalid model answer leaves the rules decision and sets `tech_unsure` on an undecided keep.

Model chosen for the first burst: `Qwen/Qwen2.5-14B-Instruct-AWQ`, Apache-2.0, about 9 GB, run with vLLM on Python 3.12. Weights and caches stay in `~/Crypto_Paper_2/naukri247/` and are not in git. vLLM is still installing on Mudit's server. GPU 0 was idle on memory (0 MiB) with utilisation above the 10% line when this note was written, so the burst waits until GPU 0 is under 2 GB and under 10%.

Not done yet: the 240-row scores, a second model if those miss the bar, the Azure backfill, and one crawl plus its burst. Those numbers replace this note.

## What the code does

`naukri247 classify prompts` writes one JSONL row per benchmark posting the rules do not clearly drop. `classify score` applies the model answers and prints the CR-6 line. `classify export`, `classify apply`, and `classify backfill` are the database side. `crawler/gpu/burst.py` checks GPU 0, loads the model at 60% of the 40 GB card (24 GB), classifies, unloads, and writes GPU seconds, items, and host CPU and RSS.

CI has no GPU. It tests the queue, the prompt, and the JSON fixtures.
