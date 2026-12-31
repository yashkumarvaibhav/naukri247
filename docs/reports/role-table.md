# Role table · 2026-12-31

## Progress

Migration 055 adds a [second judge](second-judge.md) for ordinary jobs. Its packed table
keeps this unsure return policy and the prior training set for unsure jobs. The measurements
and single-fit reproduction below describe the earlier release.

- Refit from `7efb2dc5` with 66 hidden-b3 examples. Delivered the table and seed 3 CSV outside Git and replaced both synthetic parity files.
- Committed the refresh tests before changing the writer. The Go scorer, level fit, database views and schema are unchanged.
- See [Actions measurements](#actions-measurements) for the refresh cost. Live impact and release remain open.

## Combined decision

Five folds held out entire companies across sources using seed 3. The 3,520 examples cover 801 normalized company names. Both models and vocabularies were fitted within each fold. The final exported table uses all rows. The only trainer change adds hidden-b3 to the summaries. Features, weights, penalties and cutoffs are unchanged.

| Source | Main correct | Technical returned / technical | Other returned / other | Precision |
|---|---:|---:|---:|---:|
| shown | 1,809 / 2,499 | 2,039 / 2,332 | 30 / 167 | 98.55% |
| hidden-b1 | 181 / 241 | 87 / 116 | 5 / 125 | 94.57% |
| hidden-b2 | 166 / 239 | 77 / 102 | 9 / 137 | 89.53% |
| hidden-b3 | 45 / 66 | 16 / 41 | 2 / 25 | 88.89% |
| hidden-new | 295 / 475 | 167 / 275 | 11 / 200 | 93.82% |
| **All hidden** | **687 / 1,021** | **347 / 534** | **27 / 487** | **92.78%** |

Here “returned” means the fresh lead reached 0.20. For shown jobs this is a diagnostic on the ordinary role margin only. For unsure jobs with usable text, the lead is the larger of the raw best real score minus the original `none` score and `0.2 + (logit - 1.90) / 10`. Both cutoffs are inclusive. Missing or corrupt text gives −1. The scorer adjusts only the unsure `none` score and picks labels using the existing 0.15 gap rule.

The [previous comparison](https://github.com/yashkumarvaibhav/naukri247/blob/7efb2dc5/docs/reports/role-table.md#combined-decision) used a different pool and company split. The owner's earlier projection of about 630 additions and 92 losses, including 22 clear technical losses, predates both changes here. The CSV has no previous stored lead. It cannot establish how many of those jobs stay or how many other jobs the tolerance retains.

## Refresh and full recalculation

`store/job_roles.go` uses the stored lead as history, independently of the switch. For an unsure job with a prior lead ≥ 0.20, a fresh lead from 0.15 inclusive to 0.20 exclusive is stored as 0.20 before comparing changes. A new or previously subthreshold job still needs 0.20. A lower score, winning `none` or lost text ends retention. The writer keeps the fresh best role, both picks, gap and level. All ordinary jobs and all publication safeguards, including the 200-character check, are unchanged.

There is no expiry. A lifted 0.20 counts on the next refresh, even with a different table. A job can stay at the line indefinitely. A title or description hash edit clears the prediction through vector invalidation. A table change or toggling hidden-tech alone does not reset history.

For a separately approved full recalculation, turn hidden-tech off, verify status and pause competing writers. Run an unrestricted vector and role pass with the desired table and the retention assignment bypassed, storing fresh leads for every candidate. The pre-tolerance writer at `912232f1` already does this for this fit. Verify coverage and version, restore the normal writer, repeat for zero changed role rows and inspect the preview before any decision to enable. For rollback to the earlier fit use its matching writer and table at `7efb2dc5` (table SHA-256 `b6cd00665b6c571804104b4e37cd0f770a4d580e44bf32f12a23c353ac18cbc2`). Neither procedure was run.

## Reproduction and files

From the repo root with the [recipe environment](../../crawler/tools/roles/README.md), Python 3.12.3, NumPy 1.26.4 and SciPy 1.11.4, one thread and a 1,850,000 KiB virtual memory limit.

```bash
D=/home/yashkumarvaibhav/Desktop/IIITD/JobSearchEngine/research/relevance/role-table-1231
export OPENBLAS_NUM_THREADS=1 OMP_NUM_THREADS=1 MKL_NUM_THREADS=1
export PYTHONDONTWRITEBYTECODE=1 TMPDIR="$PWD"
ulimit -v 1850000
python3 -u crawler/tools/roles/fit.py "$D/input" out/keep >out-keep.log
mkdir -p "$D/out"
cp out/keep/{role-table.json,cv.csv} "$D/out/"
cp out/keep/role-table.json crawler/internal/roles/
cp out/keep/{role,lead}-parity.json crawler/internal/roles/testdata/
sha256sum out/keep/* "$D/out/"{role-table.json,cv.csv}
```

Only the 0.20 row of the existing cutoff comparison was used. The trainer matched vector IDs to jobs. The two delivered files matched their generated hashes. Updated the contract digest for ordered title and skill keys. The technical vocabulary contains 9,344 keys.

| Artifact | SHA-256 |
|---|---|
| role-table.json (727,693 bytes) | `6133eb5baafc987d3b9ad4384905187ba3fcc900bd237b85c2c0faca2a5e63d7` |
| cv.csv (outside Git) | `53f6daba648fd6745b3dd755e9754b4754cc39b5e3ecb4d7eacc26852e40206e` |
| role-parity.json | `53d943c0370b8e23982bb84c0a7d1e9cebea1e8d6cf712797204cc815185880f` |
| lead-parity.json | `955fa6a631911b72c6834455c4f26a168c1c1eab471b22fd624d255538b3a9fa` |

## Actions measurements

All builds and tests run only in GitHub Actions. `TestParity` and `TestLeadParity` compare 3,840 scores across 120 invented cases. `TestStoredRoleLead` exercises exact and adjacent floats, missing history, ordinary jobs and both sides of the retention band. `TestRoleRetentionRefresh` uses invented parity cases to exercise actual storage, a winning none, corrupt text, repeated refreshes and a simulated next table version with identical coefficients.

[Crawler samples job 163502880756](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52819958116/job/163502880756) passed at `3d3c19a9ff5e7c2c6756f2af1c8db60469228e60`. The existing `TestCompanyLadderCost/RoleRefresh/RoleTable40K` uses 20,000 ordinary and 20,000 unsure jobs, two Go cores and 50 ms heap samples. PostgreSQL memory is excluded.

| Pass | Role rows written | Seconds | Allocated bytes | Sampled peak heap bytes |
|---|---:|---:|---:|---:|
| Fill | 40,000 | 3.340645754 | 1,456,330,696 | 69,408,176 |
| Unchanged repeat | 0 | 2.097853268 | 1,392,969,312 | 87,749,288 |

Use the final branch SHA for both required workflow conclusions. The samples job above measures the code before the documentation push.

## Connected browser failure

At `b251b8e61954dc23a07c9860b2134bf1483fe682`, [crawler 52661239662](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52661239662) passed. The 40,000-job fill and repeat took 9.598 and 2.410 seconds with sampled peaks of 68.46 and 79.61 MB. [API 52661239904, api / accounts job 162969833852](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52661239904/job/162969833852) failed only the mobile-360 owner dashboard case in the production Worker connected suite. At `admin-dashboard.spec.ts:98` the 15-second poll still read “Unlock admin mode” instead of “Dashboard” with no status message. That poll did not establish whether the session POST had occurred. The test now waits for fonts before the click, observes the single POST, requires success and checks the heading within the open, unlocked dashboard. No retry, auth changes or relaxed assertions. The evidence does not establish the underlying cause.
