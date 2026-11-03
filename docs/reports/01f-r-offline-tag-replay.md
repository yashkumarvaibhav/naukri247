# 01f-r — offline tag replay

## Progress (2026-11-04)

Branch `task/01f-gpu-classifier`, started from `21b9ffc`. This step used the saved p3 development answers. It did not load the model. GPU time for this step is 0 seconds. The frozen benchmark was not scored again. Auditor holdouts were not opened. `Combine`, the prompt, the labels, and the crawler command are unchanged. No model is selected. CR-15 stays **partial**.

The comparison does not support either tag policy. Do not change the live combiner from this result.

## What was replayed

Saved p3 development artifacts on Mudit's server, under `~/Crypto_Paper_2/naukri247`, and the committed labelled CSV. The replay checks these hashes before it scores:

| File | SHA-256 |
|---|---|
| `app/docs/reports/01f-q-dev-labelled.csv` | `b78235e9ad5192f0370eddb5906058ec304a3cc35f03adc16d8a635ee08fa089` |
| `out/01f-q/p3/dev-prompts.jsonl` | `282091b72f56aa6192fe72896c7fd5b1b1d660af8e9440ddf4c037a66bfbb796` |
| `out/01f-q/p3-try2/dev-results.jsonl` | `9fbac7257d0046c5ff742109175517d77640d8e5b3258303826273c3c493a81b` |
| `out/01f-q/p3-try2/dev-summary.json` | `0512a0d4b0b6c6f43320447b5b98a7737171a75896cbd49a520f3ff0f9e573b7` |
| `out/01f-q/p3-try2/dev-results.jsonl.run.json` | `8b2c7e104ead992d13aa40b2f924f2c9fff377dac56ae909a67fa3bef109207d` |

The manifest is run `01f-q-p3-dev`, model `Qwen/Qwen2.5-14B-Instruct-AWQ@539535859b135b0244c91f3e59816150c8056698+p3+2026-11-03`, and its `input_sha256` is the prompt-file hash above. `ValidatePromptSet` accepted that set. `ScoreCandidate` reproduced the 01f-q lines before either policy was applied.

The helper is `crawler/internal/filter/tagreplay_test.go`. It is a test. The crawler binary does not call it. `TestDevelopmentTagReplay` skips unless `N247_REPLAY_ROOT` is set, so GitHub Actions does not read the server files. `TestTagReplayPoliciesKeepP3Decisions` always runs and checks that neither policy changes a clear drop or an ambiguous keep/drop.

## Command

```bash
source ~/Crypto_Paper_2/naukri247/env.sh
cd "$N247_HOME/app/crawler"
N247_REPLAY_ROOT="$N247_HOME" GOPROXY=off go test -count=1 -v -run 'TestTagReplayPoliciesKeepP3Decisions|TestDevelopmentTagReplay' ./internal/filter
```

Run on 2026-11-04 on Mudit's server. Exit code 0. No GPU process. The benchmark result files under `out/01f-q/bench-p3*` were not read.

## Baselines

Same definitions as `ScoreCandidate`: clear rule drops stay on the rules, and sub-domain F1 counts gold keeps only. Coverage is the saved model rows, 48 of 48, with 0 rejected rows and 12 clear drops.

| Policy | Coverage | Precision | Recall | Domain | Sub-domain F1 | Keep TP / FP / FN | Sub TP / FP / FN |
|---|---|---:|---:|---:|---:|---|---|
| p3, current combiner | 48/48 | 0.972 | 1.000 | 1.000 | 0.824 | 35 / 1 / 0 | 35 / 11 / 4 |
| Rules fallback | — | 0.967 | 0.829 | 0.800 | 0.595 | 29 / 1 / 6 | 22 / 13 / 17 |
| Rule tags on clear keeps | same keep/drop as p3 | 0.972 | 1.000 | 1.000 | 0.762 | 35 / 1 / 0 | 32 / 13 / 7 |
| Omitted title-stage tag added back | same keep/drop as p3 | 0.972 | 1.000 | 1.000 | 0.828 | 35 / 1 / 0 | 36 / 12 / 3 |

Both variants keep p3's keep/drop, including the one false keep (row 10, Project Engineer - Electrical Hardware Design). Precision, recall, and domain accuracy therefore stay on the p3 line. Domain accuracy stays 1.000 because every tag these variants added or removed is still in `software_it`, which is the gold domain on those rows. The F1 column is the comparison that shows the tag change.

The known frozen-benchmark p3 result stays 0.757 sub-domain F1 (176/176 coverage, precision 0.978, recall 0.993, domain 0.978, sub TP/FP/FN 131/41/43). It is context. This step did not recompute it.

## Where p3's tag errors sit

On the 35 gold keeps, p3 has 11 extra tags and 4 missing tags. A short description here means the requirements are under 200 runes. A multi-label row has more than one gold sub-domain.

| Rule route | Gold keeps | Short | Multi-label | Sub TP | Extra | Missing |
|---|---:|---:|---:|---:|---:|---:|
| Clear keep | 22 | 2 | 1 | 22 | 6 | 1 |
| Ambiguous decision | 13 | 0 | 3 | 13 | 5 | 3 |

The only clear-keep miss is row 47. The ambiguous rows hold three of the four misses. Neither variant changes an ambiguous decision, so those five extras and three misses stay.

Short gold keeps, both already correct under p3:

| Row | Title | Runes | Route | Gold and p3 |
|---|---|---:|---|---|
| 38 | Interaction Designer | 0 | clear keep, title | `ui_ux` |
| 45 | Sr. Data Engineer – Clinical Data Hub | 51 | clear keep, title | `data_engineering` |

The other short rows are empty requirements and title clear-drops (rows 8, 9, 14, 28, 31, 32, 43, 46, 50, 52, 58). They are not in the tag F1.

Genuinely multi-label keeps:

| Row | Title | Runes | Route | Gold | p3 |
|---|---|---:|---|---|---|
| 11 | Sr Engineer - Systems Architecture and Design | 800 | ambiguous | `embedded_firmware`, `solutions_architecture` | same |
| 30 | Senior Software Solutions Engineer | 800 | ambiguous | `devops_cloud`, `it_systems` | `devops_cloud`, `qa_test` |
| 34 | Solution Architecture Manager | 800 | clear keep, department | `engineering_management`, `solutions_architecture` | same |
| 41 | Software Solutions Engineer | 799 | ambiguous | `devops_cloud`, `it_systems` | `devops_cloud`, `qa_test` |

Rows 30 and 41 are the multi-label misses. They are ambiguous, so both variants leave the `qa_test` / `it_systems` swap in place. Row 11 is already right. Row 34 is the one multi-label clear keep, and p3 is already right there.

## Variant 1 — rule tags on clear keeps

On a clear keep, this variant discards p3's tags and uses `Classify` tags and domains. Ambiguous rows stay on p3. It changed seven rows. Net: 1 miss fixed, 4 new misses, 4 extras removed, 6 new extras. F1 falls from 0.824 to 0.762.

| Row | Title | Gold | Rules | p3 | After | What changed |
|---|---|---|---|---|---|---|
| 17 | Sr Principal Systems/Software Engineer | `solutions_architecture` | `software_general` | `engineering_management`, `solutions_architecture` | `software_general` | Drops the correct tag. Removes one extra and adds one. |
| 23 | Staff Engineer, API Platform | `backend` | `backend`, `software_general` | `backend` | `backend`, `software_general` | Adds `software_general`. |
| 34 | Solution Architecture Manager | both management and architecture | `software_general` | both gold tags | `software_general` | Breaks the multi-label clear keep. Two new misses. |
| 35 | Senior Specialist, Data Science & Artificial Intelligence | `ai_ml` | `ai_ml`, `data_science` | `ai_ml` | both | Adds extra `data_science`. |
| 47 | Sr. Data Scientist – AI Driven Operations Research | `data_science` | `data_science` | `ai_ml` | `data_science` | The one fix. Removes extra `ai_ml`. |
| 49 | Senior Software Engineer (RubyOnRails/Cypress/Cloud) | `qa_test` | `devops_cloud`, `software_general` | four tags, including `qa_test` | rules tags | Loses `qa_test`. Removes `backend` and `frontend`, adds `software_general`. |
| 54 | Lead Salesforce Full Stack AI Engineer | `full_stack` | `ai_ml`, `full_stack`, `it_systems` | `ai_ml`, `full_stack` | all three | Adds extra `it_systems`. |

## Variant 2 — one omitted title-stage tag

The anchor is narrower. The title stage, before the job description is applied, must have assigned exactly one specific tag (`software_general` and `hardware_general` do not count). On a clear keep, if p3 omitted that tag, the variant adds it and recomputes domains. It does not remove p3's other tags and does not replace the rule set. Department-stage clear keeps are not anchored. Zero or several specific title tags are not an anchor.

It fired twice, both times for `data_science`:

| Row | Title | Gold | p3 | After | What changed |
|---|---|---|---|---|---|
| 35 | Senior Specialist, Data Science & Artificial Intelligence | `ai_ml` | `ai_ml` | `ai_ml`, `data_science` | New extra. The title tag is the wrong one of the two. |
| 47 | Sr. Data Scientist – AI Driven Operations Research | `data_science` | `ai_ml` | `ai_ml`, `data_science` | Fixes the miss. Leaves the extra `ai_ml`. |

Net: 1 miss fixed, 0 new misses, 0 extras removed, 1 new extra. Sub TP/FP/FN moves from 35/11/4 to 36/12/3. F1 moves from 0.824 to 0.828. Row 54 has three specific title tags, so it is not anchored. Rows 11, 30, 34, and 41 do not change.

## Recommendation

Neither policy. Putting the current rule tags back on clear keeps is worse on this file and breaks the one multi-label clear keep. Adding the single omitted title tag fixes one development row and mis-tags another with the same tag. A 0.004 F1 move, with the extra left in place, is not evidence for a combiner change. The development errors these policies cannot touch are the ambiguous-route tag mistakes, including both solutions-engineer rows. The benchmark stays at 0.757 until a later evaluation. No production change, no rollout, and no 01g in this step.
