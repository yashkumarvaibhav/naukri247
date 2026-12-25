# For you with five saved skills

## Progress

Pushed tests first in `dd27434`, then eligibility and website changes in `89cef4c` and scoring in `acf6d1d` on `task/for-you-for-all`. Updated the recorded unrestricted examples and loading checks in `b78ac70`. Corrected the new synthetic fixtures in `4a5ab55`. Both task workflows passed on that commit.

## Behavior and code

Java paths below are relative to `api/src/main/java/tech/naukri247/accounts/`.

- `Profiles.java:381,441` shares the existing saved skills check with matching. The four checks, 25 points each, and full-completion flag are unchanged. The five-skill fixture still has 25% completion.
- `MatchingJobs.java:165` admits ranked results. The existing detail panel uses their score and reasons in `web/src/for-you.ts:319`. `SearchPreferences.java:127–160` covers default and named searches, All jobs (`MatchingJobs.java:99`), alert settings and delivery (`EmailAlerts.java:85`, `AlertPublisher.java:193`) and the judge sweep (`JudgeSweep.java:97`). Confirmed sweep routing by reading the call site. No change to judge decisions or text.
- `MatchingFilters.java:130` honors explicit empty arrays ahead of profile values. `MatchingJobsRead.java:343–379,474` and the Java checks in `Matching.java:1067–1158` already skip empty filters. Explicit remote and hide-unknown controls still apply. Effective years and all other filters still apply, so eligibility does not guarantee a nonempty result.
- Both scoring paths use `Matching.java:1462–1504`. Each unrestricted half is worth five points before rounding and other existing scoring rules. A remote work mode or remote India selection counts as a place preference. With both city and mode selected the previous calculations and unknown-place shortcut are retained.
- `MatchingJobsController.java:64` and `SearchPreferencesController.java:145` preserve the 409 body and signal only saved profiles below five via `X-Matching-Needs-Skills: 1`. The private proxy in `web/src/accounts.ts:196` forwards the flag. `web/src/for-you.ts:359,411` uses it for Add skills and keeps Finish profile for no saved profile. `web/src/search-preferences.ts:68,372` paints the unrestricted note with the years line before revealing search controls.

## Tests

New cases in `api/src/test/java/tech/naukri247/accounts/` cover the four/five boundary, list and Browse percentage parity, default and named saves, individual and simultaneous clears against conflicting preferences, digest delivery and both scoring paths with stated and missing facts. The connected test in `web/browser/for-you.spec.ts` tabs to each action, presses Enter, and captures both states at 390 and 1280 in light and dark themes.

Six pre-existing cases had expectations tied to the old location rule. The first three are in `MatchingTest.java` and use a job with no place or mode.

| Test | Reason |
|---|---|
| `bandEdgesComeFromTheScore` | The unrestricted case earns 1000 instead of 500 for location, increasing 60 to 65 and changing the place reason. Missing evidence stays missing. |
| `freshnessOrdersABandAndIsNotPartOfTheScore` | The retained job now earns 65. Freshness still has no weight. |
| `minimumMatchHidesWithoutChangingThePercentage` | The same score is now 65. The inclusive and excluded thresholds follow it to 65 and 66. |
| `ScoringFTest.unrestrictedRolesAndOneSidedYearsReachTheScorer` | Both search variants leave place and mode open. Adding five points moves 64 to 69 and 40 to 45. |
| `MatchingJobsIntegrationTest.meaningStaysWithinItsLimitsForTwentyThousandJobs` | The `measureCombinedPages` helper clears city and keeps hybrid. Changed the expected percentages from 83 to 85, 35 to 37 and 65±1 to 67±1. Timing and tolerance are unchanged. |
| `MatchingJobsIntegrationTest.switchedOffEveryAnswerIsTheOneFromBeforeTheFeature` | Updated only the open-city pages in `api/src/test/resources/searches-before-meaning.json` from CI run 51832363382. The test code and exact equality checks are unchanged. |

The two recorded Pune/hybrid pages (eight jobs each) are identical to the original. Compared by job slug across each remaining query, scores rose by two or three points from the extra 2.5 points before rounding. Four additional jobs per person now meet 40% in the default visibility case, adding one page each. The recorded digest with city and mode chosen did not change.

## Verification

Push with `git push origin HEAD` to run the existing task workflows. No local build, browser, test suite, database or live data. The tests-only web run 51831931560 passed. The next push superseded API run 51831931459 before completion, so there is no completed red run. The connected browser test runs in the API workflow.


- Watched with `gh run watch 51831931459 --exit-status --interval 20`, then `gh run watch 51832363382 --exit-status --interval 45` and `gh run watch 51832363474 --exit-status --interval 45`. Web passed. The first implementation API run exposed three old score expectations and a new digest fixture with an unsuitable experience midpoint. The first correction changed 0–6 to 0–1. No experience rule changed.
- Inspected the CI formatter and Surefire artifacts with `gh run download 51832363382 -p '*formatted-source*'` and `gh run download 51832363382 -p 'naukri247-api-acf*'` into temporary directories. Applied the two line wraps from CI and compared recorded pages and job percentages before editing the fixture.
- Watched `gh run watch 51832933905 --exit-status --interval 45` and `gh run watch 51832933959 --exit-status --interval 45`. Web passed. The API run passed the revised score records but exposed two fixture errors. Unrestricted results also include other seeded companies, so the default assertion checks presence and the individual clear cases isolate the synthetic company. The published view treats 0–1 without employer numeric evidence as ambiguous (migration 040 lines 290–293). Both fixtures now state zero explicitly. The digest test checks 85% before dispatch.

### Final code verification

Commit `4a5ab551d3556aae5cd25672b17e09c131074769` passed [API and connected browser checks](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51833802573) and [web checks](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51833802586). Commands used for the final runs and evidence, with downloads directed to separate temporary directories via `-D`:

```sh
gh run watch 51833802573 --exit-status --interval 45
gh run watch 51833802586 --exit-status --interval 45
gh run download 51833802573 -p '*formatted-source*'
gh run download 51833802573 -p 'naukri247-api-4a5ab551d3556aae5cd25672b17e09c131074769'
gh run download 51833802573 -p '*for-you-*'
git diff --check
```

The Surefire reports recorded 352 tests across 34 suites, zero failures, errors or skips. The CI formatter output matched all changed Java files. The [For you artifact](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51833802573/artifacts/17868414248) contains all eight requested PNGs. Both actions passed keyboard activation. The note matched the years line's color and line height and retained its relative position from the ranking request to the loaded list. Reviewed both states in mobile dark and desktop light. The synthetic five-skill account showed nine matches.

## Open questions

None. CI used synthetic fixtures only. No production account outcomes were measured. No PR, merge or deployment.
