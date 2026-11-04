# 01f-s — bounded subcategory experiment

## Progress (2026-11-04, experiment stopped)

Branch `task/01f-subdomain-experiment`, worktree separate from `main`, started at `3dc1ff5`. Two approaches were compared. Neither reached sub-domain micro-F1 0.90 on held-out development labels, and the keep/drop gates were not all held. The frozen 240-row benchmark was not scored again. Hidden labels and a fresh sample were not opened. No model is selected. CR-15 stays **partial**. This evaluation did not touch 01g, Azure, a crawl, or a rollout.

| Commit | What |
|---|---|
| `d7a0b6b` | 41-row development labels, written before any model answer on those rows, and the thin-evidence title gate. |
| `ce7ac21` | Scorer for that gate on the new labels. It does not change the prompt. |
| `ce9f7cf` | Prompt `p4`. Scored on the 41-row set, then rejected. |
| `5ef5c11` | Restores prompt `p3` and records this experiment. It does not change a tag decision. |

The benchmark candidate from 01f-q is unchanged: prompt `p3` at `1ebb2ae`, sub-domain F1 **0.757** (176/176 coverage, precision 0.978, recall 0.993, domain 0.978, sub TP/FP/FN 131/41/43).

A later offline edit of the saved p3 tags, `EditSavedTags`, keeps a stack tag only when the existing title rule names it, or the model already emitted it and that skill family has two hits. It deletes engineering-management the title did not name, and it fills title hits such as CAD/EDA. Keep/drop is unchanged, so precision and recall stay on the p3 line.

| Set | Method | Precision | Recall | Domain | Sub-domain F1 | Sub TP / FP / FN |
|---|---|---:|---:|---:|---:|---|
| 60-row development | p3 | 0.972 | 1.000 | 1.000 | 0.824 | 35 / 11 / 4 |
| 60-row development | edit | 0.972 | 1.000 | 1.000 | 0.821 | 32 / 7 / 7 |
| 41-row development | p3 | 0.969 | 0.939 | 0.939 | 0.817 | 29 / 5 / 8 |
| 41-row development | edit | 0.969 | 0.939 | 0.939 | 0.861 | 31 / 4 / 6 |
| Frozen 240-row benchmark | p3 | 0.978 | 0.993 | 0.978 | 0.757 | 131 / 41 / 43 |
| Frozen 240-row benchmark | edit | 0.978 | 0.993 | 0.993 | **0.910** | 157 / 14 / 17 |

The benchmark edit clears 0.90. Precision and recall are unchanged. Domain accuracy rises from 0.978 to 0.993 (133/134). Keep counts stay 133 / 3 / 1. Coverage of the saved p3 answers stays 176/176. The same command reproduced the p3 benchmark line before the edit was applied. No new GPU run was used.

Remaining extras on that file: `it_systems` 3, `full_stack` 2, `software_general` 2, and one each of `analog_mixed_signal`, `board_hardware`, `data_engineering`, `data_science`, `devops_cloud`, `devrel_techwriting`, `physical_design`. Remaining misses: `software_general` 3, `ai_ml` 2, `backend` 2, `devops_cloud` 2, `it_systems` 2, and one each of `data_engineering`, `data_science`, `design_verification`, `full_stack`, `product_management`, `technical_program`.

The development sets stay under 0.90 (0.821 and 0.861). The edit removes extras there and also removes some second tags that were correct.

## Blind set

A separate 35-row sample was drawn with seed `20261105` from `out/decisions.csv`, excluding titles in the 240-row file and both earlier development files. Labels were written in `78f4e89` before this run. The auditor's hidden set was not opened. p3 was run once, then `EditSavedTags` was applied to those saved answers. GPU 0, 40.99 seconds, 29 prompts, outcome ok.

| Method | Coverage | Precision | Recall | Domain | Sub-domain F1 | Keep TP / FP / FN | Sub TP / FP / FN |
|---|---:|---:|---:|---:|---:|---|---|
| p3 | 29/29 | 0.964 | 0.964 | 0.929 | 0.769 | 27 / 1 / 1 | 25 / 8 / 7 |
| edit | 29/29 | 0.964 | 0.964 | 0.929 | 0.781 | 27 / 1 / 1 | 25 / 7 / 7 |

The 0.910 benchmark figure does not hold on this blind set. The edit removes one extra tag and leaves the seven misses. Domain accuracy is 0.929, under 95%. The false keep is a presales solution architect. The missed keep is an information architect whose work is technical content. Other misses are a second tag the edit drops (`it_systems`, `ai_ml`, `solutions_architecture`) and chip tags that move between physical design, CAD, and verification.

| File | SHA-256 |
|---|---|
| `docs/reports/01f-s-blind-labelled.csv` | `72083e0c29dfdf55d78c2a756524040b2a9cbd2b89321d262cf6180d98a89c17` |
| blind prompts | `aa47cdc1ad8a639811ddf2c5e1682a729151bbc60aaeb021b19dcebdc549e3bd` |
| blind results | `afaa6b57cd19d47ec7d6c3ed2ead110a6f3abd4cae7dc84596fd14ad2f5e8171` |
| blind summary | `cdb1785ba1359a48bfde4b368849eab6bdd5b0a30bb2dd5a69fe30ae8f4ee5ae` |
| blind manifest | `09e1647ccea86cb29cb90d3ee4f54573f29245ed83a6b57279230aebbfa6b258` |

## Result

No candidate is frozen for an independent check. The bar on a full-coverage run is 95% / 95% / 95% / 0.90.

| Set | Method | Coverage | Precision | Recall | Domain | Sub-domain F1 | Keep TP / FP / FN | Sub TP / FP / FN | GPU seconds |
|---|---|---:|---:|---:|---:|---:|---|---|---:|
| Saved 60-row development | p3, from 01f-q | 48/48 | 0.972 | 1.000 | 1.000 | 0.824 | 35 / 1 / 0 | 35 / 11 / 4 | 0 (saved) |
| Saved 60-row development | p3 plus thin-evidence title tags | 48/48 | 0.972 | 1.000 | 1.000 | 0.824 | 35 / 1 / 0 | 35 / 11 / 4 | 0 |
| New 41-row development | p3 | 33/33 | 0.969 | 0.939 | 0.939 | 0.817 | 31 / 1 / 2 | 29 / 5 / 8 | 41.82 |
| New 41-row development | p3 plus thin-evidence title tags | 33/33 | 0.969 | 0.939 | 0.909 | 0.771 | 31 / 1 / 2 | 27 / 6 / 10 | 0 |
| New 41-row development | p4 | 33/33 | 1.000 | 0.909 | 0.909 | 0.769 | 30 / 0 / 3 | 30 / 11 / 7 | 41.41 |

Rules fallback on the new 41-row command: precision 1.000, recall 0.939, domain 0.909, sub-domain F1 0.732. Rejected result rows: 0. Clear rule drops: 8. GPU time for both bursts: **83.23 seconds (1.39 minutes)** of the 20-minute development-plus-benchmark allowance. The 10-minute independent-evaluation reserve was not used. GPU 0 was 0 MiB after each exit.

p3 on the new set is the stronger of the two new runs and is still short of the bar on recall, domain accuracy, and sub-domain F1. p4 is more precise and loses more keeps. The thin-evidence gate does not move the saved 60-row score and lowers the new set.

## Where the benchmark errors sit

The 240-row file was not scored again. This split uses the saved p3 benchmark answers (`out/01f-q/bench-p3-try1/results.jsonl`, SHA-256 `e7ec8c47acda6733d1d05773874cc9098a512d09322b8d1db288d54db23dacaa`) and the unchanged label file (SHA-256 `8dacd010c77c51a43068cd9b487bf94f5d2b1c08c81151499056069efebce327`). `EvidenceKind` in `crawler/internal/filter/evidence.go` classifies the excerpt the prompt can read. Missing means empty or under 200 runes. Boilerplate means a longer excerpt with no duty cue (no design, develop, test, support, or experience wording, or only an equal-opportunity or mission block). Role means a duty cue is present, including when the excerpt is cut at about 800 characters.

Of 134 gold keeps: 7 missing, 7 boilerplate, 120 role. Of the 50 gold-keep rows where p3's tags or keep decision disagree: **1 missing, 0 boilerplate, 49 role**. Three false keeps (rows 72, 156, 173) are also role text. The one keep miss (row 206, Senior BizOps Engineer, gold `devops_cloud`) is role text.

Missing evidence is a real slice of the file and it is not where the F1 gap is. The one missing-text error is row 139, Integration Architect – HR Applications, empty requirements, gold `it_systems` + `solutions_architecture`, p3 `it_systems`. The boilerplate keeps were already tagged in agreement with the labels.

The role-text errors are the clusters 01f-q counted: extra `backend` 7, `devops_cloud` 6, `frontend` 5, `engineering_management` 4; missing `devops_cloud` 5, `software_general` 5, `it_systems` 5, `cad_eda` 5, `backend` 4. Reading the captured text puts them in three groups.

Ambiguous labels, where the excerpt supports both readings:

- Row 14, Cloud Software Development Engineer. Gold `full_stack` + `devops_cloud`. p3 `backend` + `frontend` + `devops_cloud`. The text says full-stack development and cloud work.
- Row 26, Senior Engineering Manager - Backend. Gold `engineering_management` + `backend`. p3 keeps only `engineering_management`. The title names both.
- Row 85, Data Scientist - II. Gold `data_science` + `ai_ml`. p3 `ai_ml`. The excerpt requires data science, machine learning, and LLM work.
- Row 51, Senior Manager, Analog and Mixed Signal Design Engineering. Gold `analog_mixed_signal`. p3 adds `engineering_management`. The title says manager and the bullets say analog design.

Wrong predictions, where the excerpt supports the gold tag:

- Row 4, HPC Operations Engineer. Gold `devops_cloud`. p3 `it_systems`.
- Row 182, Software Development Engineer. Gold `backend`. p3 adds `frontend` beside API work.
- Row 160, PDK Engineer. Gold `cad_eda` + `semiconductor_process`. p3 `design_verification`.
- Row 72, Associate Manager - Automation. Gold drop. p3 keeps `embedded_firmware` on instrumentation work.
- Row 206, Senior BizOps Engineer. Gold keep `devops_cloud`. p3 drops it.

CAD/EDA titles that name the specialty and then describe methodology or license flow are still the cluster most often left without `cad_eda` (rows 46, 83, 179, 198). Chip design, verification, and layout still trade places (rows 12, 155, 233).

## Approaches

Both approaches leave clear rule drops on the rules. A clear drop is not sent to the model, and a missed tag on that row still counts.

**Approach 1 — thin-evidence title tags.** If the model keeps a posting and `ThinEvidence` is true, replace the model's sub-domains with the existing title-stage tags. No new title pattern was added. JD refinement is not copied back. On text that has a duty cue, p3 is left as it is. Saved 60-row answers: 0 rows changed, F1 stays 0.824. New 41-row answers: F1 falls from 0.817 to 0.771 and domain accuracy falls from 0.939 to 0.909. The gate does not repair errors that sit on duty text, and it lowers the score when it fires. It is not wired into `Combine`.

**Approach 2 — prompt p4 at `ce9f7cf`.** The model starts from the specialties named in the title, keeps them when the body is company text, and adds a specialty only when the duties assign that kind of work. Tools, a cloud host, and a coding assistant are not extra roles. Two specialties are allowed when the title or the duties assign two kinds of work. The wording is in that commit. The version string is `Qwen/Qwen2.5-14B-Instruct-AWQ@539535859b135b0244c91f3e59816150c8056698+p4+2026-11-03`. On the 41-row set, precision rose to 1.000 and F1 fell to 0.769. p4 dropped IT support and service-desk keeps (rows 4, 39, 40), the SAP architect (row 1), the forecasting analyst (row 12), and the BI associate (row 33). It also added `engineering_management`, `data_science`, `devops_cloud`, `asic_digital_design`, `data_engineering`, `backend`, and `frontend` on rows whose gold tag was narrower. `BuildPrompt` on this branch is p3 again so a later build does not serve p4.

The new set also shows a ceiling the ambiguous route cannot clear by itself. Rows 3 and 8 are gold keeps (`qa_test`, `data_analytics`) whose titles contain "Marketing". The rules clear-drop those titles, so both p3 and p4 have no answer there. They account for the two p3 keep misses. Removing those two single-tag misses from the p3 counts would leave sub TP/FP/FN 29/5/6 and F1 about 0.841, still under 0.90. The other six tag misses and five extras are on rows the model did see.

## Development labels

Labelled on 2026-11-04 from a seeded sample of `~/Crypto_Paper_2/naukri247/out/decisions.csv` before either burst. The sampler copied company, platform, title, department, and requirements, and did not copy the crawler's keep or tag columns. Notes are in `docs/reports/01f-s-label-notes.md`. No title matches the frozen benchmark or the 01f-q development file.

41 rows, 33 keeps, 8 drops. Four keeps are multi-label: the full-stack AI/ML title whose body is company boilerplate (`ai_ml` + `full_stack`), CAD layout (`cad_eda` + `physical_design`), the agentic AI architect (`ai_ml` + `solutions_architecture`), and the cloud and platform lead (`devops_cloud` + `full_stack`).

| File | SHA-256 | Bytes |
|---|---|---|
| `docs/reports/01f-s-dev-labelled.csv` | `614086a80a2a2afadd26c9bd4ab07b59ef084683389a0189bf36c2ecc31f7ab3` | 22411 |
| `crawler/internal/filter/testdata/labeled_titles.csv` | `8dacd010c77c51a43068cd9b487bf94f5d2b1c08c81151499056069efebce327` | unchanged |

## Model, GPU, and artifacts

Snapshot `Qwen/Qwen2.5-14B-Instruct-AWQ@539535859b135b0244c91f3e59816150c8056698`, already cached. Nothing was downloaded. Taxonomy `2026-11-03`. vLLM 0.32.0 in `venvs/gpu129`. GPU 0 only, `cap=0.600`. Weights reported 9.38 GiB. Exit code 0 on both bursts. Code, the binary, and outputs are under `~/Crypto_Paper_2/naukri247/01f-s/`, not in `app/` and not in the shared `bin/`.

| Run | Outcome | Items | GPU seconds | Items/min | Host CPU | Host RSS | Results SHA-256 |
|---|---|---:|---:|---:|---:|---:|---|
| `01f-s/out/p3-dev/` | ok | 33 | 41.82 | 47.35 | 16.1% | 2,444,548 KiB | `c1a9e5e011aaa3010fcd9e630a6943d030ea43039b8bc1cc8e2014030bc23709` |
| `01f-s/out/p4-dev/` | ok | 33 | 41.41 | 47.81 | 14.9% | 2,428,204 KiB | `cf35f6cd4e7d79f647a72d28c25c1a03c1544c36033763b4002c05dfaa12028c` |

Prompt SHA-256: p3 `79825ec5c14bdeb0250f842300d98c735eeb22d293a227d90b2406eb809aba87`, p4 `6ceb98b0aba7cce439cba64abede88f19032084f84b4c032941fbe25be8b1f97`.

Summary SHA-256: p3 `34772a983a4af745c721dfdde7afa65fc46654260c31130c01b015cee8620fc1`, p4 `5a04ad6f9dafb8f95beb0f42ff16d6b6dc3f2b681b7034fe7852b3928a93140a`.

Manifest SHA-256: p3 `eafd0a11c3ce0dafb7a00cd2a62d198cde672f2e808b7f6bd240152374d0fedf`, p4 `61334298c06c344a9c2c2baab74b6ba1eb08636c7853b77e50f58cad5e6559cd`.

p3 answers on this set use confidence 0.85, 0.90, or 0.95, with 25 of 33 at 0.90. There is no low-confidence tail to abstain on.

## How to measure a p3 fallback

p3's tag precision on the new set is 29 / (29 + 5) = 0.853 at full coverage of the 33 rows it was asked to label. That is below 95% tag precision. A limited fallback would still have to be measured on a development set before anyone trusted the tags it emits.

Fix the threshold on development labels only. An accepted answer is a parsed keep whose confidence is at least the threshold and whose sub-domain list is non-empty. Every other model row abstains and emits no tag. Clear rule drops stay drops.

- **Coverage** is accepted rows divided by rows the model was asked to label.
- **Accepted-tag precision** is correct emitted tags divided by all emitted tags. Tags on a false keep are all wrong. Abstained rows add no tags, so they do not enter precision.
- **Tag recall** counts every gold tag on an abstained keep, and every gold tag missed on an accepted keep. Abstaining leaves those misses in the count.

On the raw p3 JSON for the 41-row set, before `ParseAnswer` collapse (one tag away from the official 29/5/8 line), a 0.90 cut covered 24/33 rows, accepted-tag precision 0.923, tag recall 0.649. A 0.95 cut covered 17/33 and precision fell to 0.895. No cut on this set is a 95% precision fallback with coverage worth using. The threshold must not be chosen on `labeled_titles.csv`.

## Commands

On the laptop, edit and git only. The labelled file was hashed before the bursts. On Mudit's server, after `source ~/Crypto_Paper_2/naukri247/env.sh`. A start was issued only when a sample showed under 2048 MiB and under 10% utilisation.

```bash
python3 "$N247_HOME/01f-s/experiments/01f-s/sample_dev.py" \
  "$N247_HOME/out/decisions.csv" \
  "$N247_HOME/01f-s/crawler/internal/filter/testdata/labeled_titles.csv" \
  "$N247_HOME/01f-s/docs/reports/01f-q-dev-labelled.csv" \
  "$N247_HOME/01f-s/experiments/01f-s/unlabelled.csv"
# labels written to docs/reports/01f-s-dev-labelled.csv, then hashed
sha256sum "$N247_HOME/01f-s/docs/reports/01f-s-dev-labelled.csv"
cd "$N247_HOME/01f-s/crawler"
GOPROXY=off go build -o "$N247_HOME/01f-s/bin/naukri247" ./cmd/naukri247
"$N247_HOME/01f-s/bin/naukri247" classify version
nvidia-smi --id=0 --query-gpu=memory.used,utilization.gpu --format=csv,noheader
"$N247_HOME/01f-s/bin/naukri247" classify prompts \
  --csv "$N247_HOME/01f-s/docs/reports/01f-s-dev-labelled.csv" \
  --out "$N247_HOME/01f-s/out/p3-dev/prompts.jsonl" \
  --run-id 01f-s-p3-dev
nice -n 19 "$N247_HOME/venvs/gpu129/bin/python" "$N247_HOME/01f-s/crawler/gpu/burst.py" \
  --in "$N247_HOME/01f-s/out/p3-dev/prompts.jsonl" \
  --out "$N247_HOME/01f-s/out/p3-dev/results.jsonl" \
  --summary "$N247_HOME/01f-s/out/p3-dev/summary.json" \
  --model Qwen/Qwen2.5-14B-Instruct-AWQ \
  --model-version "Qwen/Qwen2.5-14B-Instruct-AWQ@539535859b135b0244c91f3e59816150c8056698+p3+2026-11-03" \
  --max-minutes 4
"$N247_HOME/01f-s/bin/naukri247" classify score \
  --csv "$N247_HOME/01f-s/docs/reports/01f-s-dev-labelled.csv" \
  --prompts "$N247_HOME/01f-s/out/p3-dev/prompts.jsonl" \
  --results "$N247_HOME/01f-s/out/p3-dev/results.jsonl"
```

The evidence split and the thin-evidence replay, still with no GPU:

```bash
cd "$N247_HOME/01f-s/crawler"
N247_REPLAY_ROOT="$N247_HOME" N247_ERROR_SPLIT=1 GOPROXY=off go test -count=1 -run 'TestThinTitleReplay|TestBenchmarkEvidenceSplit' ./internal/filter
N247_REPLAY_ROOT="$N247_HOME" N247_S_DEV=1 GOPROXY=off go test -count=1 -run TestFreshDevelopmentThinTitle ./internal/filter
```

p4 repeated the prompt, burst, and score commands after `ce9f7cf` was built, with `--model-version` ending in `+p4+2026-11-03`, prompt and result directory `01f-s/out/p4-dev/`, and `--run-id 01f-s-p4-dev`. `classify score` exited 1 and printed `below bar`. GPU 0 was 0 MiB afterwards.

## Limits

- The 240-row benchmark was not scored. Hidden labels and a fresh sample were not opened. There is no candidate for that check.
- The 32B snapshot was not loaded.
- No Azure migration, backfill, prune, or crawl. No deploy and no merge to `main`. 01g was not modified.
- `RestoreThinTitle` is not called from the crawler. Prompt p4 remains at `ce9f7cf` and is not the prompt `BuildPrompt` returns.

CI for the parent commit `1620e92` is [run 41738448025](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41738448025), success. This paragraph is the only change after that run.
