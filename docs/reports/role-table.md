# Role table · 2026-12-30

## Progress

- Refitted seed 3 from `405625f6` with the owner's fixed role cutoff. Regenerated both synthetic fixtures and delivered the table and CSV. No live access, merge or deployment.

## Combined decision

**Use the technical fit at 1.90 or the role fit at 0.20.**
The role margin is the strongest real role minus the original `none`, before any technical adjustment. The role margin is already on the database scale. The technical margin stays at 0.2 + (logit − 1.90) / 10. With text, the larger margin becomes the single lead for an unsure job. Without decoded text, lead is −1 regardless of either score. Ordinary jobs keep their original scores and lead. Only the unsure `none` column moves, preserving real-role ordering and the 0.15 gap rule. No switch, safety, level or SQL changes.

### Selection and tradeoff

The comparison uses 955 hidden jobs (493 technical and 462 other) and 2,499 shown jobs. We held each of 788 normalized company names together across all sources, with the original permutation and the three sensitivity seeds. Each fold refits both models and vocabularies. Every label, including low confidence, counts in evaluation. Only the role threshold changes within a shuffle. The published model is then fitted on all rows.

Previously, 0.46 was the lowest hundredth giving at least 95% combined hidden precision in every shuffle. The owner scored 10,834 hidden jobs and found that 0.46 would lose 196 currently visible jobs, most of those reviewed technical, and add 551. At 0.20 the estimated losses fall to 92 and additions rise to about 630. The owner accepted lower precision to keep more technical jobs. These snapshot counts come from the owner.

Seed 3 at 0.20 returned **365** hidden jobs, **338 technical and 27 other** (92.60% precision). Compared with 0.46 this adds 49 technical and 16 other jobs. The false-positive rate is 27/462 (5.84%). Shown main accuracy stays at 1,840/2,499. The other seeds and technical-only baseline below come from the prior comparison at `405625f6`. The trainer no longer selects a cutoff.

### Found / wrong / precision

Each cell counts technical jobs returned, other jobs returned, then the fraction of returns that are technical. The pooled rows count four predictions per job and are descriptive only. These company folds do not measure live retention.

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

## Reproduction and files

Run from the repository root with the [recipe environment](../../crawler/tools/roles/README.md).

```bash
D=/home/yashkumarvaibhav/Desktop/IIITD/JobSearchEngine/research/relevance/role-table-1230
export OPENBLAS_NUM_THREADS=1 OMP_NUM_THREADS=1 MKL_NUM_THREADS=1
export PYTHONDONTWRITEBYTECODE=1 TMPDIR="$PWD"
ulimit -v 1850000
python3 -u crawler/tools/roles/fit.py "$D/input" out/primary >fit.log
git show 405625f6:crawler/internal/roles/role-table.json | sed 's/"role_cutoff":0.46/"role_cutoff":0.2/' | cmp - out/primary/role-table.json
cp out/primary/role-table.json crawler/internal/roles/
cp out/primary/{role,lead}-parity.json crawler/internal/roles/testdata/
cp out/primary/{cv.csv,role-table.json} "$D/out/"
```

The CSV holds one seed 3 out-of-fold prediction per job in input order. Its columns are `id,lead,decision,technical,role`. A 1 means the unrounded lead reaches 0.2. On unsure rows the component columns are on that same scale. The role column contains the original role margin. On shown rows the lead and role columns both contain the unadjusted role margin. The technical column is for analysis only. The all-row fit in JSON has the same two sets of coefficients as the earlier branch fit plus `role_cutoff`.

Matched all 3,454 unique CSV IDs to input labels in order and counted hidden decisions independently. The JSON object comparison found only `role_cutoff` changed. Replacing that single literal in the original bytes reproduced the entire new file byte for byte (Python bytes comparison, equivalent command above). All learned values and the ordinary parity file are identical.

| Artifact | SHA-256 |
|---|---|
| role-table.json (721,627 bytes) | `b6cd00665b6c571804104b4e37cd0f770a4d580e44bf32f12a23c353ac18cbc2` |
| cv.csv (outside Git) | `119b0e072766d21e5295f71ec828a6df5a55dd23b3f4f88fdf98917f56143c00` |
| role-parity.json | `1adb50800c8e74daca54441a899239e22f1e42246aa19226907df867632b030a` |
| lead-parity.json | `c340cd3b9b9210e4ca2964999729beddbfc5daec0c97723177dc1d9eddea7af5` |

The [API compatibility notes](../../api/README.md#role-table-compatibility-ma-13--ma-14) document the unchanged single lead received by readers.

## Actions measurements

The existing Actions samples job measures the full 40,000-job refresh and unchanged repeat with two Go cores, counting allocations and sampling heap every 50 ms. This excludes PostgreSQL memory. See the [original measurement and training history](https://github.com/yashkumarvaibhav/naukri247/blob/b91923135e54ff8729ce4322e54332479c35046c/docs/reports/role-table.md#actions-measurements) for the earlier scorer. All builds and tests run only on GitHub Actions.

`TestParity` and `TestLeadParity` check 60 invented ordinary jobs and 60 invented unsure jobs, 3,840 scores, both component paths, the single lead, decisions, ordered picks and labels. The unsure fixture has 10 role-only, 10 technical-only, 10 both and 30 neither. `TestContract` pins the two cutoffs and rejects missing configuration. `TestCombinedLead` fixes both inclusive boundaries, the float immediately below 0.20, a role-only return, both possible winners, neither, missing text, ordinary scoring and the second real label. `TestUnsureDescriptionScoring` uses the stored rule label when comparing against the direct scorer. The level table and its parity file are unchanged.

## Connected browser failure

At `b251b8e61954dc23a07c9860b2134bf1483fe682`, [crawler 52661239662](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52661239662) passed. The 40,000-job fill and repeat took 9.598 and 2.410 seconds with sampled peaks of 68.46 and 79.61 MB. [API 52661239904, api / accounts job 162969833852](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52661239904/job/162969833852) failed only the mobile-360 owner dashboard case in the production Worker connected suite. At `admin-dashboard.spec.ts:98` the 15-second poll still read “Unlock admin mode” instead of “Dashboard” with no status message. That poll did not establish whether the session POST had occurred. The test now waits for fonts before the click, observes the single POST, requires success and checks the heading within the open, unlocked dashboard. No retry, auth changes or relaxed assertions. The evidence does not establish the underlying cause.

## Rollback and remaining checks

The version is the SHA-256 of the exact JSON bytes. For an approved rollback, turn hidden-tech off and verify status. Restore the matching crawler and table together. The technical-only branch version at `b9192313` is `892e7d9c5f5e0faba236d0de926869d53bd33fb72f14f0a06a7f83db4be246ae`. The original role-only fit at `cbcfadb1` is `897feebc12d202edba61862be3c96b4836f69d89564f9ec54a70d03693eab9c6`. Run the normal unrestricted vector pass, check coverage and version, repeat for zero changes and review a preview before any separate decision to enable. No schema or API switch change is needed.

The additive rule guarantees preservation of the frozen technical route for unchanged valid inputs. It cannot guarantee preservation of every return from the older role-only table. The role coefficients differ from that earlier release. The previous 0.46 table at `405625f6` has SHA-256 `54c6a9e540bc8fb3e36daaa0a10fee17a7443dd2d2677282ccf5b229c30b3c89`. The owner’s snapshot still projects 92 losses. Rollout and live verification remain separate decisions.
