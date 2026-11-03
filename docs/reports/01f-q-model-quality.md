# 01f-q — bounded 14B model evaluation

## Progress (2026-11-04, experiment stopped)

Branch `task/01f-gpu-classifier`. Candidate commit **`1ebb2ae`** (prompt `p3`) was frozen before the benchmark. The unchanged 240-row file was scored once. Coverage is full. Precision, recall, and domain accuracy clear the bar. **Sub-domain micro-F1 is 0.757, below 0.90.** No model is selected. CR-15 stays **partial**. Hidden labels and a fresh sample were not run. No further prompt, no 32B rerun, no Azure migration, no crawl, no backfill, no deploy, no merge.

| Commit | What |
|---|---|
| `fccdafd` | 60-row development labels, written before any model answer. |
| `24379b8` | Prompt `p2`. |
| `1ebb2ae` | Prompt `p3`. This is the frozen candidate the benchmark scored. |
| `9300884` | This report. It does not change the prompt. |

## Result

Bar: full model coverage and 95% / 95% / 95% / 0.90.

| Set | Prompt | Coverage | Precision | Recall | Domain | Sub-domain F1 | Keep TP / FP / FN | Sub TP / FP / FN | GPU seconds |
|---|---|---:|---:|---:|---:|---:|---|---|---:|
| Development, 60 rows | p1 | 48/48 | 0.943 | 0.943 | 0.943 | 0.719 | 33 / 2 / 2 | 32 / 18 / 7 | 52.94 |
| Development | p2 | 48/48 | 0.971 | 0.943 | 0.943 | 0.714 | 33 / 1 / 2 | 30 / 15 / 9 | 42.95 |
| Development | p3 | 48/48 | 0.972 | 1.000 | 1.000 | 0.824 | 35 / 1 / 0 | 35 / 11 / 4 | 43.90 |
| Frozen benchmark, 240 rows | p3 | 176/176 | 0.978 | 0.993 | 0.978 | **0.757** | 133 / 3 / 1 | 131 / 41 / 43 | 56.99 |

Rules fallback on the same benchmark command: precision 1.000, recall 0.993, domain 0.993, sub-domain F1 0.953. That line is not a model pass. Rejected result rows: 0. Clear rule drops: 64 on the benchmark, 12 on the development file.

The benchmark miss is sub-domain F1. The gap to 0.90 is 0.143. The experiment stops here.

## Where the benchmark misses

Keep/drop is inside the bar. Three false keeps and one miss:

| Row | Title | Gold | Model |
|---|---|---|---|
| 72 | Associate Manager - Automation | drop | keep `embedded_firmware` |
| 156 | Business Support Manager – Strategic Projects, Securities and Pricing Operations | drop | keep `it_systems` |
| 173 | Project Engineering Entry Professional | drop | keep `design_verification` |
| 206 | Senior BizOps Engineer | keep `devops_cloud` | drop |

Domain accuracy is 0.978 (131/134 gold keeps). Two kept jobs disagree on the domain set, and the missed keep contributes the third domain miss.

Sub-domain errors are both extra and missing tags (41 extra, 43 missing). The largest extra counts are `backend` 7, `devops_cloud` 6, `frontend` 5, `engineering_management` 4, `it_systems` 3, `data_engineering` 3, `design_verification` 3, `asic_digital_design` 2. The largest missing counts are `devops_cloud` 5, `software_general` 5, `it_systems` 5, `cad_eda` 5, `backend` 4, `data_analytics` 3, `data_science` 3, `solutions_architecture` 3. Chip design and verification still trade places, and CAD/EDA methodology roles are the cluster most often left untagged. Compared with the saved p1 benchmark (sub-domain F1 0.724, sub FP 62, sub FN 40), p3 cut extra tags and did not close the gap.

## Development labels

Labelled on 2026-11-04 from `../research/benchmarks/01f-quality-dev.csv` before any model output was opened. Notes and the ambiguous cases are in `docs/reports/01f-q-label-notes.md`. The copy is `docs/reports/01f-q-dev-labelled.csv`. Company, platform, title, department, and requirements are unchanged. No development title matches the frozen benchmark.

| File | SHA-256 | Bytes |
|---|---|---|
| `research/benchmarks/01f-quality-dev.csv` | `377585f108648300b5c8eb6d0703c5f07996d7d71707ad6ea78ed5a889d1dde1` | 39467 |
| `docs/reports/01f-q-dev-labelled.csv` | `b78235e9ad5192f0370eddb5906058ec304a3cc35f03adc16d8a635ee08fa089` | 41023 |
| `crawler/internal/filter/testdata/labeled_titles.csv` | `8dacd010c77c51a43068cd9b487bf94f5d2b1c08c81151499056069efebce327` | unchanged |

60 rows, 35 keeps, 25 drops. Four keeps are genuinely multi-label: systems architecture with embedded Linux (`embedded_firmware` + `solutions_architecture`), the two NVIDIA software solutions engineers (`devops_cloud` + `it_systems`), and the Canonical solution-architecture manager (`engineering_management` + `solutions_architecture`). Ambiguous cases are flagged in the notes file. Several Workday texts are cut at about 800 characters, and some are title only.

## Why p3

p1 over-tagged. Seniority became `engineering_management`, an AI product or a coding assistant became `ai_ml`, and cloud hosting became `devops_cloud`. It also dropped technical escalations and a Workday consulting manager, and it kept a partner-architecture director whose visible work was partner engagement.

p2 fixed that partner-director keep and the escalations miss, and precision rose to 0.971. It dropped a ServiceNow managed-services lead as presales, retagged the solutions engineers as `backend` + `qa_test`, and sub-domain F1 fell to 0.714.

p3 is the best of the three on the development file: recall and domain accuracy reached 1, precision 0.972, sub-domain F1 0.824, still short of 0.90. The remaining development false keep is row 10, Project Engineer - Electrical Hardware Design. The rules clear-keep that title because it contains "hardware design", and a clear keep is not flipped by a model drop. The prompt cannot remove it.

Development errors that p3 still made, and that show up in kind on the benchmark: extra `ai_ml` on a Java lead and on AI-assisted full-stack work, `engineering_management` on a vice-president who writes code, `qa_test` instead of `it_systems` on the support-and-tooling solutions engineers, and `dft` instead of `analog_mixed_signal` on an SRAM title whose captured text is company boilerplate.

## Model, GPU, and artifacts

Snapshot `Qwen/Qwen2.5-14B-Instruct-AWQ@539535859b135b0244c91f3e59816150c8056698`, already cached at `~/Crypto_Paper_2/naukri247/hf/hub/models--Qwen--Qwen2.5-14B-Instruct-AWQ/snapshots/539535859b135b0244c91f3e59816150c8056698`. `refs/main` points at that commit. Nothing was downloaded. Taxonomy `2026-11-03`. vLLM 0.32.0 in `venvs/gpu129`. GPU 0 only, `cap=0.600` (23.7 GiB on the 40 GB card). Each log line shows `revision=539535859b135b0244c91f3e59816150c8056698`. Weights reported about 9.4–9.7 GiB. Exit code 0 on every completed burst. GPU 0 memory was 0 MiB after each exit. Two starts were skipped because utilisation was at or above 10% with 0 MiB used; those seconds are included.

Prompt file at the candidate: `crawler/internal/filter/prompt.go` SHA-256 `8b1c5df7c15bb15328975acbb6b624f057fee9416a82407c67c052f8384ec4b2`. Identity file SHA-256 `a2f3e809e63dc043dbb0676f40961eb32ac737062c431b834b931f671520a5e1`.

| Run | Outcome | Items | GPU seconds | Items/min | Host CPU | Host RSS | Results SHA-256 |
|---|---|---:|---:|---:|---:|---:|---|
| `out/01f-q/p1/` | skipped, gpu_busy | 0 | 1.93 | 0 | — | — | empty results `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| `out/01f-q/p1-try5/` | ok | 48 | 52.94 | 54.40 | 14.6% | 2,378,628 KiB | `0e9821ca5f05435879822c77f4929d81bc246977c474ae46969d02219031bd15` |
| `out/01f-q/p2-try2/` | ok | 48 | 42.95 | 67.06 | 18.3% | 2,434,924 KiB | `97e349033846971c71d4a655695b82caae6f3168dc616f69db5be2a9567d2b1c` |
| `out/01f-q/p3-try1/` | skipped, gpu_busy | 0 | 1.95 | 0 | — | — | — |
| `out/01f-q/p3-try2/` | ok | 48 | 43.90 | 65.60 | 17.8% | 2,452,536 KiB | `9fbac7257d0046c5ff742109175517d77640d8e5b3258303826273c3c493a81b` |
| `out/01f-q/bench-p3-try1/` | ok | 176 | 56.99 | 185.30 | 36.0% | 2,396,096 KiB | `e7ec8c47acda6733d1d05773874cc9098a512d09322b8d1db288d54db23dacaa` |

Prompt SHA-256: p1 `22359668fa15a17c75d5f92007d7a9f4404a53e6499ab3acf33ec3a5d0cc1809`, p2 `49da1d41466856ace94fad978b82640ca22e2385b6505f9a953c4e372d95dd4f`, p3 `282091b72f56aa6192fe72896c7fd5b1b1d660af8e9440ddf4c037a66bfbb796`, benchmark `39c92eead7a975fc7737a8d6f50fad591a7ff13b51f6b19720510bb85866357a`.

Summary SHA-256: p1 skip `179e482b8ba288745d9132324fc3b88eb0e2ade7d22b4109b3025f23fab547d4`, p1 `25e72b0e0173ef3b9a7ddb2d1d396587c6ada0f4e83151268109a4330e125654`, p2 `e207a99126083d111aaafae005e759730896e1e378bb99537d9b8ad5d27ef5a0`, p3 `0512a0d4b0b6c6f43320447b5b98a7737171a75896cbd49a520f3ff0f9e573b7`, benchmark `dd4a26a2adf27ae665ec27dc08fb078da72cb737f076790fb47a38823f5c538d`.

Manifest beside each results file (`.run.json`): p1 `02c04e7f0a53a697ccd2eeacb80cae16126a4ad38b9377c96c6cbea82d1a998f`, p2 `3427076540d196efff50ac27daf9030ad7985439abae4dad3b32e2c7ec1be6fc`, p3 `8b2c7e104ead992d13aa40b2f924f2c9fff377dac56ae909a67fa3bef109207d`, benchmark `5eb9ccba5d92d9bb2f16b00487e6410ca018bc421793e678957ab3468ae97b9f`.

GPU time used: **200.66 seconds (3.34 minutes)** of the 20-minute development-plus-benchmark allowance, including both skips. The 10-minute independent-evaluation reserve was not used.

## Commands

On the laptop, edit and git only. The labelled file was hashed there before rsync. On Mudit's server, after `source ~/Crypto_Paper_2/naukri247/env.sh`, code lives in `$N247_HOME/app` and outputs in `$N247_HOME/out/01f-q/`. Each burst used a new results path. `--max-minutes` was 4 for development and 8 for the benchmark.

```bash
sha256sum ../research/benchmarks/01f-quality-dev.csv
# labelled copy written to docs/reports/01f-q-dev-labelled.csv, then hashed
rsync -a --exclude .git --exclude '.env' --exclude '.env.*' --exclude 'crawler/bin/' \
  ./ collegeVM-Mudit:~/Crypto_Paper_2/naukri247/app/
# server, env.sh sourced
cd "$N247_HOME/app/crawler"
GOPROXY=off go build -o "$N247_HOME/bin/naukri247" ./cmd/naukri247
"$N247_HOME/bin/naukri247" classify version
nvidia-smi --id=0 --query-gpu=memory.used,memory.total,utilization.gpu --format=csv,noheader
"$N247_HOME/bin/naukri247" classify prompts \
  --csv "$N247_HOME/app/docs/reports/01f-q-dev-labelled.csv" \
  --out "$N247_HOME/out/01f-q/p1/dev-prompts.jsonl" \
  --run-id 01f-q-p1-dev
nice -n 19 "$N247_HOME/venvs/gpu129/bin/python" "$N247_HOME/app/crawler/gpu/burst.py" \
  --in "$N247_HOME/out/01f-q/p1/dev-prompts.jsonl" \
  --out "$N247_HOME/out/01f-q/p1-try5/dev-results.jsonl" \
  --summary "$N247_HOME/out/01f-q/p1-try5/dev-summary.json" \
  --model Qwen/Qwen2.5-14B-Instruct-AWQ \
  --model-version "Qwen/Qwen2.5-14B-Instruct-AWQ@539535859b135b0244c91f3e59816150c8056698+p1+2026-11-03" \
  --max-minutes 4
"$N247_HOME/bin/naukri247" classify score \
  --csv "$N247_HOME/app/docs/reports/01f-q-dev-labelled.csv" \
  --prompts "$N247_HOME/out/01f-q/p1/dev-prompts.jsonl" \
  --results "$N247_HOME/out/01f-q/p1-try5/dev-results.jsonl"
```

p2 and p3 repeated that sequence after rebuilding the binary, with `--model-version` ending in `+p2+2026-11-03` and `+p3+2026-11-03`, prompt dirs `p2` and `p3`, and result dirs `p2-try2` and `p3-try2`. The p1 skip is `out/01f-q/p1/`. The p3 skip is `out/01f-q/p3-try1/`. A start was issued only when a sample showed under 2048 MiB and under 10% utilisation. The burst checks again and skips if that sample has moved.

The benchmark, after `1ebb2ae` and with the server prompt file matching that commit:

```bash
"$N247_HOME/bin/naukri247" classify prompts \
  --csv "$N247_HOME/app/crawler/internal/filter/testdata/labeled_titles.csv" \
  --out "$N247_HOME/out/01f-q/bench-p3/prompts.jsonl" \
  --run-id 01f-q-p3-bench
nice -n 19 "$N247_HOME/venvs/gpu129/bin/python" "$N247_HOME/app/crawler/gpu/burst.py" \
  --in "$N247_HOME/out/01f-q/bench-p3/prompts.jsonl" \
  --out "$N247_HOME/out/01f-q/bench-p3-try1/results.jsonl" \
  --summary "$N247_HOME/out/01f-q/bench-p3-try1/summary.json" \
  --model Qwen/Qwen2.5-14B-Instruct-AWQ \
  --model-version "Qwen/Qwen2.5-14B-Instruct-AWQ@539535859b135b0244c91f3e59816150c8056698+p3+2026-11-03" \
  --max-minutes 8
"$N247_HOME/bin/naukri247" classify score \
  --csv "$N247_HOME/app/crawler/internal/filter/testdata/labeled_titles.csv" \
  --prompts "$N247_HOME/out/01f-q/bench-p3/prompts.jsonl" \
  --results "$N247_HOME/out/01f-q/bench-p3-try1/results.jsonl"
nvidia-smi --id=0 --query-gpu=memory.used,utilization.gpu --format=csv,noheader
```

`classify score` exited 1 and printed `below bar`. GPU 0 was 0 MiB afterwards. Row-level tag lists were printed by a temporary `cmd/diffscore` on the server that calls `ParseAnswer` and `Combine`. That directory was removed. It is not in git. The numbers above are the `classify score` lines.

## Limits

- No Azure migration, backfill, prune, or crawl. No deploy and no merge to `main`.
- No hidden-set run and no fresh sample. Those stay with the orchestrator. The candidate is `1ebb2ae` plus this report. The benchmark already missed 0.90, so a pass on a later set would not by itself select the model.
- The 32B snapshot was not loaded.
- Tests stay on GitHub Actions. CI for `9300884` is [run 41718040107](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41718040107), success, on `9300884c35d2d6dac49e78ccf84db30bda0f47f4`. Vet, staticcheck, gosec, govulncheck, `go test -race`, the rules benchmark, the burst supervisor, and both architecture builds passed. This paragraph is the only change after that run.
