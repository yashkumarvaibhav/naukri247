# Role table · 2026-12-30

## Progress

- Follow-up on `task/role-table-1230` from `b9192313`. The owner's review identified existing returns lost by the technical-only fit. No live access in this work.
- Completed four company shuffles and chose the additive decision below. Export and Actions checks in progress. The earlier technical-only results are retained separately for comparison.

## Combined decision

**Use the technical fit at 1.90 or the existing branch role fit at 0.46.**
The role margin is the strongest real role minus the original `none`, before any technical adjustment. Map the role cutoff to the database scale by subtracting 0.26. The technical margin stays at 0.2 + (logit − 1.90) / 10. With text, the larger margin becomes the single lead for an unsure job. Without decoded text, lead is −1 regardless of either score. Ordinary jobs keep their original scores and lead. Only the unsure `none` column moves, preserving real-role ordering and the 0.15 gap rule. No switch, safety, level or SQL changes.

### Selection and tradeoff

The comparison uses 955 hidden jobs (493 technical and 462 other) and 2,499 shown jobs. We held each of 788 normalized company names together across all sources, with the original permutation and the three sensitivity seeds. Each fold refits both models and vocabularies. Every label, including low confidence, counts in evaluation. Only the role threshold changes within a shuffle. The published model is then fitted on all rows.

None of 0.20, 0.25 or 0.30 reached 95% precision across all hidden jobs in any shuffle. Extended the search in 0.01 steps, taking the lowest threshold that meets the aggregate floor on **each** shuffle. This maximizes returns among passing lines. Precision can decrease at a higher line if the jobs removed are technical. The coarse comparison suggested 0.52, but the full scan found 0.46 first. At 0.45 seeds 23 and 33 fell short. At 0.47 the lowest precision was exactly 95% with fewer finds.

With **0.46** the four all-hidden precisions range from 95.08% to 96.91%. Seed 3 gains 24 technical and 7 wrong returns over technical only, including 9 technical and 4 wrong on hidden-new. The 95% floor applies across sources. In particular hidden-b2 falls to 90.54% on seed 33. The primary false-positive rate is now 11/462 (2.38%), above the earlier technical-only target of about 1%. The seed 3 shown main count stays at 1,840/2,499. Shown main counts on 13, 23 and 33 are 1,815, 1,822 and 1,796 respectively.

### Found / wrong / precision

Each cell counts technical jobs returned, other jobs returned, then the fraction of returns that are technical. The pooled rows count four predictions per job and are descriptive only. These are selection results, not an independent estimate. In particular no offline result establishes how many of the 274 previously lost live jobs come back.

| Seed | Role cutoff | hidden-new | hidden-b1 | hidden-b2 | All hidden |
|---|---:|---:|---:|---:|---:|
| 3 | Technical only | 139 / 2 / 98.58% | 65 / 1 / 98.48% | 61 / 1 / 98.39% | 265 / 4 / 98.51% |
| 3 | 0.20 | 176 / 17 / 91.19% | 84 / 5 / 94.38% | 78 / 5 / 93.98% | 338 / 27 / 92.60% |
| 3 | 0.25 | 169 / 12 / 93.37% | 80 / 3 / 96.39% | 74 / 5 / 93.67% | 323 / 20 / 94.17% |
| 3 | 0.30 | 160 / 10 / 94.12% | 80 / 3 / 96.39% | 71 / 5 / 93.42% | 311 / 18 / 94.53% |
| 3 | 0.45 | 148 / 6 / 96.10% | 73 / 3 / 96.05% | 69 / 3 / 95.83% | 290 / 12 / 96.03% |
| 3 | 0.46 | 148 / 6 / 96.10% | 72 / 2 / 97.30% | 69 / 3 / 95.83% | 289 / 11 / 96.33% |
| 13 | Technical only | 131 / 4 / 97.04% | 64 / 0 / 100.00% | 60 / 2 / 96.77% | 255 / 6 / 97.70% |
| 13 | 0.20 | 167 / 17 / 90.76% | 86 / 6 / 93.48% | 75 / 7 / 91.46% | 328 / 30 / 91.62% |
| 13 | 0.25 | 156 / 12 / 92.86% | 82 / 5 / 94.25% | 70 / 7 / 90.91% | 308 / 24 / 92.77% |
| 13 | 0.30 | 153 / 9 / 94.44% | 80 / 2 / 97.56% | 70 / 5 / 93.33% | 303 / 16 / 94.98% |
| 13 | 0.45 | 143 / 6 / 95.97% | 75 / 0 / 100.00% | 64 / 3 / 95.52% | 282 / 9 / 96.91% |
| 13 | 0.46 | 143 / 6 / 95.97% | 75 / 0 / 100.00% | 64 / 3 / 95.52% | 282 / 9 / 96.91% |
| 23 | Technical only | 127 / 4 / 96.95% | 62 / 1 / 98.41% | 63 / 5 / 92.65% | 252 / 10 / 96.18% |
| 23 | 0.20 | 161 / 19 / 89.44% | 87 / 4 / 95.60% | 75 / 11 / 87.21% | 323 / 34 / 90.48% |
| 23 | 0.25 | 150 / 16 / 90.36% | 85 / 3 / 96.59% | 72 / 9 / 88.89% | 307 / 28 / 91.64% |
| 23 | 0.30 | 146 / 14 / 91.25% | 82 / 3 / 96.47% | 70 / 8 / 89.74% | 298 / 25 / 92.26% |
| 23 | 0.45 | 131 / 5 / 96.32% | 73 / 3 / 96.05% | 67 / 7 / 90.54% | 271 / 15 / 94.76% |
| 23 | 0.46 | 131 / 4 / 97.04% | 73 / 3 / 96.05% | 67 / 6 / 91.78% | 271 / 13 / 95.42% |
| 33 | Technical only | 139 / 6 / 95.86% | 63 / 2 / 96.92% | 62 / 6 / 91.18% | 264 / 14 / 94.96% |
| 33 | 0.20 | 179 / 19 / 90.40% | 87 / 6 / 93.55% | 74 / 12 / 86.05% | 340 / 37 / 90.19% |
| 33 | 0.25 | 170 / 14 / 92.39% | 83 / 5 / 94.32% | 72 / 10 / 87.80% | 325 / 29 / 91.81% |
| 33 | 0.30 | 166 / 12 / 93.26% | 81 / 5 / 94.19% | 70 / 9 / 88.61% | 317 / 26 / 92.42% |
| 33 | 0.45 | 148 / 8 / 94.87% | 76 / 3 / 96.20% | 67 / 7 / 90.54% | 291 / 18 / 94.17% |
| 33 | 0.46 | 148 / 6 / 96.10% | 75 / 2 / 97.40% | 67 / 7 / 90.54% | 290 / 15 / 95.08% |
| Pooled | Technical only | 536 / 16 / 97.10% | 254 / 4 / 98.45% | 246 / 14 / 94.62% | 1036 / 34 / 96.82% |
| Pooled | 0.20 | 683 / 72 / 90.46% | 344 / 21 / 94.25% | 302 / 35 / 89.61% | 1329 / 128 / 91.21% |
| Pooled | 0.25 | 645 / 54 / 92.27% | 330 / 16 / 95.38% | 288 / 31 / 90.28% | 1263 / 101 / 92.60% |
| Pooled | 0.30 | 625 / 45 / 93.28% | 323 / 13 / 96.13% | 281 / 27 / 91.23% | 1229 / 85 / 93.53% |
| Pooled | 0.45 | 570 / 25 / 95.80% | 297 / 9 / 97.06% | 267 / 20 / 93.03% | 1134 / 54 / 95.45% |
| Pooled | 0.46 | 570 / 22 / 96.28% | 295 / 7 / 97.68% | 267 / 19 / 93.36% | 1132 / 48 / 95.93% |

## Earlier technical-only fit at b9192313

- Started on `task/role-table-1230` from `cbcfadb1`. Read the MA-12 through MA-14 and CR-6 contracts and the earlier fits. No migration or change to publication settings.
- Added a 40,000-job Actions measurement under the existing verbose store suite. After the previous comparison rolls back, add 20,000 synthetic unsure jobs to the 20,000 ordinary jobs. Measure a complete fill and unchanged repeat, including levels and coverage, with GOMAXPROCS=2. Log cumulative Go allocations, both heap endpoints and the highest heap sample at 50 ms intervals. These exclude PostgreSQL memory and do not measure process RSS.
- The benchmark landed in `58a6735c`. [Crawler 52652663211](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52652663211) passed on the old fit. Fill took 11.354 s, repeat 2.689 s with zero changes. The final benchmark also decodes synthetic descriptions for unsure jobs.
- Selected a ridge fit for main roles and a separate linear technical decision for unsure jobs. The Go reader still consumes an embedded JSON file. No API code, settings, publication checks, level fit or schema changes.
- Trainer pushed in `87e736f7`. Its run 52654103048 was superseded. `e5dfa949` replaced the table and both role fixtures. Saved the table and 3,454 decisions outside Git. The parity, build, lint and measurement jobs passed on that code.
- API provenance caught a taxonomy documentation digest change on `9c96880b`. Restored the original taxonomy. See [CI correction](#ci-correction). Check both task workflows on the corrected SHA. Independent owner evaluation remains open. No reruns, PR, merge or release.

## Evaluation

Only the two supplied public files went into training. The group key is the case-folded company name with whitespace collapsed. Shuffle the 788 sorted unique keys with NumPy RandomState(3), assign the shuffled ranks modulo five, and hold out all jobs of each selected company together across sources. The fold sizes are 688, 592, 607, 737 and 830. Fit vocabularies, document frequencies, intercepts, coefficients and quantization on the training part only. Keep every doubtful label in the evaluation. No job ID, company, source batch or confidence is an inference feature. The crawler knows whether CR-6 marked a job unsure.

This is model selection on pooled out-of-fold predictions. The data were used to select settings and the cutoff, so these estimates can be optimistic. The three independent owner sets remain unseen. The 475 recent jobs were selected near the old line. Their 275/475 technical share is much higher than the estimated catalog share. Precision on this set cannot be extrapolated directly to the catalog.

The [reproducible recipe](../../crawler/tools/roles/README.md) uses a single logistic score for technical work. On the selected folds the grid chose 1.90. The effective lead is 0.2 + (logit − 1.90) / 10. The selection rule takes the first 0.05 step with at most 1% false positives and at least 92% precision in each hidden source. With the fitted word and vector weights this meets half recall on each source. We tried description multipliers from 0.6 to 1.5, minimum document frequencies from 3 to 20, several L2 penalties and lower weights for doubtful labels and ordinary jobs. Some variants with minimum skill counts met the line but excluded otherwise promising jobs. The selected fit has no skill-count requirement.

| Source | Technical recovered | Other jobs admitted | Precision | Main correct |
|---|---:|---:|---:|---:|
| **hidden-new** | **139/275 (50.55%)** | **2/200 (1.00%)** | **98.58%** | 291/475 |
| hidden-b1 | 65/116 (56.03%) | 1/125 (0.80%) | 98.48% | 179/241 |
| hidden-b2 | 61/102 (59.80%) | 1/137 (0.73%) | 98.39% | 167/239 |
| All hidden | 265/493 (53.75%) | 4/462 (0.87%) | 98.51% | 637/955 |
| shown | — | — | — | **1,840/2,499 (73.63%)** |

Recovery counts technical vs none independently of the precise role chosen. Main correct counts the top column, including none, before any publication threshold. Hidden top-column accuracy fell by 8 jobs overall even as return quality improved. Ordinary publication never consults this threshold. The CSV includes the threshold bit on every row for audit.

**Sensitivity.** Changing only the company permutation, holding the recipe and cutoff fixed, gave these extra checks. None of the three alternative partitions met both targets on hidden-new. These reuse the same data and are not independent tests.

| Seed | hidden-new true / false | All hidden true / false |
|---|---:|---:|
| 3 (selection) | 139 / 2 | 265 / 4 |
| 13 | 131 / 4 | 255 / 6 |
| 23 | 127 / 4 | 252 / 10 |
| 33 | 139 / 6 | 264 / 14 |

With only 200 negatives on hidden-new, one additional mistake changes its false-positive rate by half a percentage point. Keep the independent evaluation open.

### Comparison

The old file was trained on earlier examples from this pool. Instead of evaluating that file in sample, refit its recipe on exactly the same folds, including the 475 new examples. Use double precision for solving and score after int16 packing. With the earlier training pool (omit hidden-new), the exploratory ridge fit got 1,826 shown main roles right before packing. The all-label baseline got 1,820 after packing. Doubling the unit vector's training weight got **1,840/2,499** after packing. Increasing skill weight and regularization together gave only two additional correct answers before packing. Kept the simpler change. The deployed title, skill and rule multipliers are the same because the vector scale is folded into the weights.

| Source | Previous recipe true returns | False returns | Precision | Main correct |
|---|---:|---:|---:|---:|
| hidden-new | 78/275 | 13/200 | 85.71% | 283/475 |
| hidden-b1 | 55/116 | 5/125 | 91.67% | 184/241 |
| hidden-b2 | 57/102 | 4/137 | 93.44% | 178/239 |
| All hidden | 190/493 | 22/462 | 89.62% | 645/955 |
| shown | — | — | — | 1,820/2,499 |

With only the double-vector ridge change, hidden-new reached 94 true and 15 false returns. A direct technical fit can find related jobs even when the role score is split among several plausible roles. Vector alone, title and skill inputs, raw description counts, a scalar skill count, shorter text and squared hinge loss were explored. Raw repetition gave poorer separation. For example, with the initial binary weighting and at half recall on hidden-new, the vector alone admitted 12 nontechnical jobs. Adding distinct description words brought this to four. Raw counts in place of distinct words admitted eight. Weighting by inverse document frequency and adjusting training weights helped further. No hand-maintained role vocabulary was added.

## What runs

The writer reads the packed description only for `tech_unsure`, in its existing 256-job batches. It uses the existing bounded decoder. Missing or corrupt text gives a negative lead. The ordinary scorer and level fit receive no extra text. Role and level predictions still precede the same guarded writes, safety counts and publication switch. There is no new SQL object, network access, embedding, process or model download.

The JSON includes learned vocabulary keys and weights. Title words, title pairs and body words use truncated token digests to avoid storing text examples. Skill names and taxonomy labels retain their standard form. Training and Go both use distinct body words in token ID order. The logistic score uses the vector and normalized inverse document frequencies. It sets only the score of `none` for unsure jobs. The real-role order and second-label rule are untouched. The cutoff is mapped to the existing inclusive lead of 0.2. The displayed lead is a margin, not a probability. A score crossing is necessary but does not override any other publication condition.

### Tests with fixed values

- `TestContract` pins the ordered title and skill digest. It changed from `0a576b8eb6a8a85d3e06a17620053a7df0df8bd2a5066c3c8c222cbd64d7db18` to `268195988026763a3ac4ee06cb845871fa1305b0de63bf80e5a950b21bee2321` (1,377 title keys and 996 skills). It rejects a short technical vector and a table of 1,000,000 bytes or more.
- `TestParity` and `TestLeadParity` replace both sets of 60 inputs with invented examples and synthetic signed vectors. Compare all 3,840 scores and 120 leads to Python within 1e−8 (previously 0.0005), ordered picks, output labels and exact decisions. The unsure examples split 30/30 around the line. Keep the original level parity file and all SQL threshold constants.
- `TestTechnicalLead` checks a hand-calculated boundary with Unicode truncation and repeated words. `TestUnsureDescriptionScoring` checks the stored description and a corrupt payload, including no change to ordinary scoring and zero repeat writes.

## Actions measurements

[Samples job 162946978028](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52654290549/job/162946978028) on `e5dfa9494a34e02287bf9130a59b73517f167b71` ran the existing verbose store command below. The 20,000-job ordinary fill took 6.191 s in 16 trips and its zero-write repeat took 1.725 s in two trips. The hidden publication comparison passed.

```bash
go test -timeout=25m -count=1 -v -run '^(TestCompanyLadderCost|TestReclassifyPreviewAndPlan|TestRemoteRelabelBatchPreservesPublicationAndMetadata)$' ./internal/store
```

| 40,000-job pass | Writes | Seconds | Go heap before / after (MB) | Sampled peak (MB) | Cumulative allocations (MB) |
|---|---:|---:|---:|---:|---:|
| Fill | 40,000 | 14.494 | 18.95 / 64.03 | 72.76 | 1,456.85 |
| Unchanged | 0 | 3.920 | 33.69 / 44.63 | 80.95 | 1,393.11 |

Decimal MB. Peak is the largest observed heap including both endpoints. The much larger cumulative figure counts short-lived allocations throughout the pass. The two-core setting limits Go, not the database. This includes reads, description decoding, scoring, guarded writes, analysis when changed, and coverage. The synthetic description repeats a short sentence. Real postings can have more distinct terms. Times do not predict production latency.

The task workflows also run the crawler race suites, vet, staticcheck, gosec, govulncheck and cross-builds, plus API Maven verification, formatting and connected browser checks on the final push. No local tests, build, database, crawler, model download or live posting requests.

## Way back

Version remains the SHA-256 of the exact embedded file. The previous table at `cbcfadb1` is `897feebc12d202edba61862be3c96b4836f69d89564f9ec54a70d03693eab9c6`. The existing change detector rewrites an old version even when the prediction is identical.

For a separately approved rollback, turn off hidden-tech and verify status. Restore the previous crawler binary with its matching table and reader together. Run the normal unrestricted job-vectors pass and check coverage with `job-vectors --check`. Verify the old version, an unchanged repeat with zero writes and the preview before any separate decision to enable returns. Disabling the switch alone withdraws returns but does not restore ordinary role scores. Leave migrations, API settings and the level fit in place. No rollout was performed.

## Reproduction and handoff

Local work was limited to fitting, editing, formatting, inspecting the outputs, Git and Actions evidence. The training command ran at the repository root with the [recipe environment](../../crawler/tools/roles/README.md), including a 2,900,000 KiB address-space limit. NumPy used the system BLAS. Peak RSS for the final command was 451,412 KiB in 99.96 seconds. The temporary exploratory fits never ran more than four single-threaded processes together.

```bash
D=/home/yashkumarvaibhav/Desktop/IIITD/JobSearchEngine/research/relevance/role-table-1230
/usr/bin/time -v python3 -u crawler/tools/roles/fit.py "$D/input" out --baseline
cp out/role-table.json crawler/internal/roles/
cp out/{lead,role}-parity.json crawler/internal/roles/testdata/
mkdir -p "$D/out"
cp out/{role-table.json,cv.csv} "$D/out/"
```

The exported CSV has header `id,lead,decision` and 3,454 unique job IDs in input order. A 1 means the unrounded cross-validation lead reaches the line, including for already shown jobs. The JSON in both destinations is the all-job fit (721,609 bytes, 9,280 description keys). No training rows are part of that file.

| Artifact | SHA-256 |
|---|---|
| role-table.json | `892e7d9c5f5e0faba236d0de926869d53bd33fb72f14f0a06a7f83db4be246ae` |
| role-parity.json | `f3d1872cc4499d47f06ac7d697d75b10a3eeda770da875e1c539898e61c8ade1` |
| lead-parity.json | `37a9ea3de2189805e4f2e7171c7709316055192eee3820017636c6e7150ff71f` |
| cv.csv (outside Git) | `d279c6e351993212e6f689db8f84a16df1922b0d5f742a2cdee4710ae8efa498` |

## CI correction

At `9c96880bfe75ed9ac94d639bbb1d84fe7880eb53`, [API 52654814941, api / accounts job 162948602744](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52654814941/job/162948602744) failed “Verify shared profile catalog provenance and parity”. The generated diff at line 30394 contained only the SHA-256 for docs/TAXONOMY.md, from `a30e825c…` to `2c068a94…`, after an explanatory edit. Counts stayed at 2,630 skills and 31 roles. Restored the taxonomy document verbatim and kept the scoring detail in SPEC and the recipe. No catalog or seed edits. Pushed the correction without waiting for the superseded crawler run.
