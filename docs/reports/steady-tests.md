# Steady tests

2027-01-02 · Branch `task/steady-tests` from `origin/main` `482b590f` · Tested code SHA: `fc3675eede227e9d85f4c0a7247a8393f69f69c9` (tests only; no product code, migration, or wider limit).

## What changed

- `crawler/internal/store/compare_timing_test.go`: Added `compareABBA` (plus `medianFloat`, `measureABBA`, `evalPaired`) to sample base (`A`) and candidate (`B`) in `A B B A` order, compare medians against the caller's limit, and run more `A B B A` blocks (3 initial, +5 on retry; 16 samples/side total) before failing. `TestCompareABBA` checks call order, median handling, equal sides with noise/drift passing, a transient spike passing after retry, and a 10% slowdown failing after retry against a 5% limit.
- `crawler/internal/store/hidden_tech_cost_test.go`: Replaced best-of-11 with warmed `compareABBA(3, 5, ...)` for each reader's `off` and `on` checks using the original limits (`base + 300` for `admin-*`, `base + max(20, 0.05*base)` otherwise, `20500/20000` scaled for `search on`). Logs medians, limits, retry flag, and raw samples.
- `crawler/internal/store/browse_writers_test.go`: Dropped the obsolete `056` / `056+058` baseline comparison, kept one warm-up and one `off` control log, and compared `057+058` against `057` via `compareABBA(3, 5, ...)` with the original 1.05 limit.
- `api/src/test/java/tech/naukri247/accounts/MatchingJobsIntegrationTest.java`: No test in this class pauses `@Scheduled`; locked `JobVectors.refreshing` in `aChangedTextAndEveryFailureGiveTheRuleBasedScore` (reentrant on the test thread) so scheduled refreshes wait until the test finishes.

## Three consecutive CI runs on `fc3675eede227e9d85f4c0a7247a8393f69f69c9`

All jobs succeeded on all 3 consecutive attempts with no repeated jobs and `retried=false` for every reader.

| Check | Run 1 | Run 2 | Run 3 | `main` `482b590f` |
|---|---|---|---|---|
| `crawler (task)` `53294356641` | green (att. 1) | green (att. 2) | green (att. 3) | `53288733645` |
| `search off` ms (cand / base / limit, `store-1`) | 243.088 / 239.324 / 259.324 | 439.264 / 421.322 / 442.389 | 350.719 / 344.778 / 364.778 | — |
| `search on` ms (cand / base / limit, `store-1`) | 247.678 / 240.118 / 266.121 | 438.077 / 424.068 / 456.403 | 356.870 / 343.655 / 372.246 | — |
| `HiddenTech` time (`store-1` / `samples`) | 33.08s / 48.18s | 54.62s / 48.80s | 47.72s / 48.15s | 76.81s / 45.39s |
| `058 on 057` ratio (`cand/base`, limit 1.05) | 1.0038 (5248.71/5228.86 ms) | 0.9981 (5351.48/5361.46 ms) | 0.9958 (5342.67/5365.36 ms) | 0.9894 |
| `TestBrowseFortySites` time (`store-3`) | 108.34s | 110.81s | 110.14s | 167.03s |
| `store-1` / `store-2` / `store-3` job time | 3m34s / 10m32s / 12m12s | 5m44s / 11m44s / 12m26s | 4m53s / 12m58s / 12m26s | 6m09s / 10m21s / 11m29s |
| `api (task)` `53294356600` (`api / core`) | green (10m37s, 71/71 in 407.0s) | green (13m12s, 71/71 in 520.5s) | green (13m06s, 71/71 in 512.8s) | — |

Store cost delta: both changed tests are faster (`HiddenTech` in `store-1` −22 to −44s, `TestBrowseFortySites` −56 to −59s; `samples` +2.8 to +3.4s). `store-2` only gained `TestCompareABBA` (`0.00s`); its wall-clock spread is runner variance.

## Other unsteady tests in the same files (not changed)

`hidden_tech_cost_test.go` and `browse_writers_test.go` contain no other tests. In `MatchingJobsIntegrationTest.java`:

- **Scheduled `JobVectors.refresh()` race**: `combinedNeedsFreshLevelCoverageButStandaloneMeaningDoesNot` (checks `active` after making `levels_finished_at` stale before calling `vectors.refresh()`), `aHalfReadListOfChangesCannotHideANewText` (asserts pre-refresh score after updating `job_vectors`), `aBlockedVectorTableCostsNoSearchItsScores` (holds table lock across search expecting `moved`), `aLoadThatBreaksHalfWayIsNeverUsed` (asserts `0` / `plain` after terminated reload before explicit refresh), and `measureTwentyThousandJobs` (notes a scheduled refresh can clear cache during an off round); `aSlowReloadCannotBringBackTheVectorOfAnOlderText` shares the Spring-managed `vectors` bean under `SqlGate`.
- **Single-shot / unretried timing checks**: `busyBrowseScoringReturnsTheOrdinaryPageBeforeTheOptionalReadFinishes` (< 1250 ms), `measureCareersPages` (median ≤ 2 ms), `measureSameOpenings` (single-shot < 800 ms and < 4000 ms, max < 1500 ms, unretried `SearchTiming`), `measureBroadReady` / `compareOrdinaryPlans` / `checkOrdinaryPublication` (`ready100k`, `mixed100k`, `ordinary100k`), `narrowsTheFullTwentyThousandCandidatePathAfterSqlFilters` (`ordinary20k`, `ready20k`), `aBlockedVectorTableCostsNoSearchItsScores` (< 1000 ms, < 4000 ms), `switchedOffTheVectorsAreNeitherReadNorNoticed` (< 1000 ms), and `measureTwentyThousandJobs` / `measureRolePages` / `measureCombinedPages` / `measureJudgePages` (unretried min-difference budgets).
