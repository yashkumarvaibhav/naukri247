# Role table · 2026-12-30

## Progress

- Follow-up on `task/role-table-1230` from `b9192313`. The owner's review identified existing returns lost by the technical-only fit. No live access in this work.
- Completed four company shuffles and chose the additive decision below. Trainer and comparison in `57843883`. Delivered the new table, CSV and synthetic fixtures. The push runs both task workflows. No deployment, merge or live assessment.

## Combined decision

**Use the technical fit at 1.90 or the existing branch role fit at 0.46.**
The role margin is the strongest real role minus the original `none`, before any technical adjustment. Map the role cutoff to the database scale by subtracting 0.26. The technical margin stays at 0.2 + (logit − 1.90) / 10. With text, the larger margin becomes the single lead for an unsure job. Without decoded text, lead is −1 regardless of either score. Ordinary jobs keep their original scores and lead. Only the unsure `none` column moves, preserving real-role ordering and the 0.15 gap rule. No switch, safety, level or SQL changes.

### Selection and tradeoff

The comparison uses 955 hidden jobs (493 technical and 462 other) and 2,499 shown jobs. We held each of 788 normalized company names together across all sources, with the original permutation and the three sensitivity seeds. Each fold refits both models and vocabularies. Every label, including low confidence, counts in evaluation. Only the role threshold changes within a shuffle. The published model is then fitted on all rows.

None of 0.20, 0.25 or 0.30 reached 95% precision across all hidden jobs in any shuffle. Extended the search in 0.01 steps, taking the lowest threshold that meets the aggregate floor on **each** shuffle. This maximizes returns among passing lines. Precision can decrease at a higher line if the jobs removed are technical. The full scan found 0.46 first. Comparing 0.45 with 0.46 over all four partitions, 0.45 found two additional technical jobs at a cost of six additional errors. At 0.45 seeds 23 and 33 fell short. At 0.47 the lowest precision was exactly 95% with fewer finds.

With **0.46** the four all-hidden precisions range from 95.08% to 96.91%. Seed 3 gains 24 technical and 7 wrong returns over technical only, including 9 technical and 4 wrong on hidden-new. On the incremental picks alone, 24/31 (77.42%) are technical, including 9/13 on hidden-new. The 95% floor applies to the union across sources. In particular hidden-b2 falls to 90.54% on seed 33. The primary false-positive rate is now 11/462 (2.38%), above the earlier technical-only target of about 1%. The seed 3 shown main count stays at 1,840/2,499. Shown main counts on 13, 23 and 33 are 1,815, 1,822 and 1,796 respectively.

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

## Reproduction and files

Run from the repository root with the [recipe environment](../../crawler/tools/roles/README.md). Each exploratory process used one BLAS thread. At most four ran together under separate 700,000 KiB address-space limits. The full command below runs sequentially. The seed 3 command produces the same output set without the three sensitivity fits.

```bash
D=/home/yashkumarvaibhav/Desktop/IIITD/JobSearchEngine/research/relevance/role-table-1230
python3 -u crawler/tools/roles/fit.py "$D/input" out/release --shuffles
python3 -u crawler/tools/roles/fit.py "$D/input" out/primary
cp out/primary/role-table.json crawler/internal/roles/
cp out/primary/{role,lead}-parity.json crawler/internal/roles/testdata/
cp out/primary/{cv.csv,role-table.json} "$D/out/"
```

The CSV holds one seed 3 out-of-fold prediction per job in input order. Its columns are `id,lead,decision,technical,role`. A 1 means the unrounded lead reaches 0.2. On unsure rows the component columns are on that same scale. Add 0.26 to the role column to recover the original role margin. On shown rows the lead and role columns both contain the unadjusted role margin. The technical column is for analysis only. The all-row fit in JSON has the same two sets of coefficients as the earlier branch fit plus `role_cutoff`.

The primary fit took 65.69 seconds with 450,852 KiB peak RSS. The CSV contains 3,454 unique IDs. Comparing the two JSON objects, only the new `role_cutoff` key differs from `b9192313`.

| Artifact | SHA-256 |
|---|---|
| role-table.json (721,628 bytes) | `54c6a9e540bc8fb3e36daaa0a10fee17a7443dd2d2677282ccf5b229c30b3c89` |
| cv.csv (outside Git) | `70e86ebbcfeed329c3253fba5c1d42c89d3d06131627eaa153fcc1b087b0a16f` |
| role-parity.json | `1adb50800c8e74daca54441a899239e22f1e42246aa19226907df867632b030a` |
| lead-parity.json | `d583f6753c352b9fbbcdb69e3d5f0e2a551ab875f4d94db4e5d48be97231ae52` |

## Actions measurements

The existing Actions samples job measures the full 40,000-job refresh and unchanged repeat with two Go cores, counting allocations and sampling heap every 50 ms. This excludes PostgreSQL memory. See the [original measurement and training history](https://github.com/yashkumarvaibhav/naukri247/blob/b91923135e54ff8729ce4322e54332479c35046c/docs/reports/role-table.md#actions-measurements) for the earlier scorer. All builds and tests run only on GitHub Actions.

`TestParity` and `TestLeadParity` check 60 invented ordinary jobs and 60 invented unsure jobs, 3,840 scores, both component paths, the single lead, decisions, ordered picks and labels. The unsure fixture has 10 role-only, 10 technical-only, 10 both and 30 neither. `TestContract` pins the two cutoffs and rejects missing configuration. `TestCombinedLead` fixes both inclusive boundaries, both possible winners, neither, missing text, ordinary scoring and the second real label. `TestUnsureDescriptionScoring` uses the stored rule label when comparing against the direct scorer. The level table and its parity file are unchanged.

## Connected browser failure

At `b251b8e61954dc23a07c9860b2134bf1483fe682`, [crawler 52661239662](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52661239662) passed. The 40,000-job fill and repeat took 9.598 and 2.410 seconds with sampled peaks of 68.46 and 79.61 MB. [API 52661239904, api / accounts job 162969833852](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52661239904/job/162969833852) failed only the mobile-360 owner dashboard case in the production Worker connected suite. At `admin-dashboard.spec.ts:98` the 15-second poll still read “Unlock admin mode” instead of “Dashboard” with no status message. That poll did not establish whether the session POST had occurred. The test now waits for fonts before the click, observes the single POST, requires success and checks the heading within the open, unlocked dashboard. No retry, auth changes or relaxed assertions. The evidence does not establish the underlying cause.

## Rollback and remaining checks

The version is the SHA-256 of the exact JSON bytes. For an approved rollback, turn hidden-tech off and verify status. Restore the matching crawler and table together. The technical-only branch version at `b9192313` is `892e7d9c5f5e0faba236d0de926869d53bd33fb72f14f0a06a7f83db4be246ae`. The original role-only fit at `cbcfadb1` is `897feebc12d202edba61862be3c96b4836f69d89564f9ec54a70d03693eab9c6`. Run the normal unrestricted vector pass, check coverage and version, repeat for zero changes and review a preview before any separate decision to enable. No schema or API switch change is needed.

The additive rule guarantees preservation of the frozen technical route for unchanged valid inputs. It cannot guarantee preservation of every return from the older role-only table. The role coefficients differ from that earlier release and the new role cutoff is higher. Before merging, the owner still needs to compare this file against the 10,834-job snapshot, particularly the 274 previously lost returns. No live data entered this work.
