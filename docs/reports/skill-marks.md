# Skill marks

## Progress

- Started from `5b74f4b`. Added the supplied 260 cases and four role combinations before changing the scorer. Awaiting API CI.
- Red CI on `44d9c9c`, [run 51646815373](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51646815373). Only SkillMarksTest failed. The old scorer disagreed on 207 cases and awarded 500 for an open role search. The broad page took 1,246 ms.
- [Run 51647328990](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51647328990) on `038f052` passed all 260 cases, role checks, comparison and alert tests. Two ranking fixtures failed. Adjusted those below and applied CI formatting. [Run 51647838072](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51647838072) on `a369ce9` passed all 255 Maven tests. The connected browser suite exposed a separate fixture issue at both widths.
- Updated only API test data in `JobSeed` for the browser pagination checks. The final push triggers the full API workflow again.

## Rules

Skills still supply 50 points. A person with no skills gets half the skill points on every job, even one with no skills. Otherwise a job without skills earns 150 per mille, or 7.5 points. Both cases retain missing evidence. For a stated list, count each skill once, required before preferred. Multiply the held skill's strongest signal (700 listed, 850 used, 1000 recent) by 3 for required or 1 for preferred. Divide the sum by the job's total weight, counting the list as at least three and at most six required skills. Drop the remainder and stop at 1000. All skills still participate in the reasons.

Role fit still supplies 20 points. An unrestricted search gets all 20, even when the job states no roles. A search with targets still gets 10 when roles are unstated and the same proportional overlap otherwise. The scorer uses the search, including any effective defaults. Evidence and reason lines are unchanged.

## Five examples

Assume verified experience and full marks outside the component shown. Percentages use the existing final rounding.

| Situation | Component before → after (per mille) | Total before → after |
|---|---:|---:|
| Empty skill profile, job requires Java and SQL | 0 → 500 | 50% → 75% |
| Skilled person, job lists no skills | 500 → 150 | 75% → 58% |
| Only Java required, recently used | 1000 → 333 | 100% → 67% |
| 23 required, Java recent, SQL used, Git listed, no other matches | 110 → 425 | 56% → 71% |
| No target roles, job states none, full skills | 500 → 1000 | 90% → 100% |

## Tests and call paths

- `SkillMarksTest` reads the supplied JSONL unchanged. It constructs real profile signals, prepares them, checks skill marks and evidence, then fixes the other three components at 1000 and 500 independently. It also covers all four role combinations.
- `MatchingTest` updates alias, recency, profile document and prepared-skill expectations for the minimum denominator. A single required match now earns 233, 283 or 333. Empty-profile reasons still include the same sorted missing skills. Open searches change the inferred-years role assertion and the empty-job minimum threshold from 50 to 60. Band edges, evaluation, senior titles, unbounded experience and freshness use revised skill lists to keep testing the original boundaries and evidence caps.
- `MatchingJobsIntegrationTest` exercises For you through `MatchingJobs.Ranking.add` and card lookup, and All jobs through `scoreBrowse`. Both use `scorePrepared`. Browse checks the same score as For you for one listed required skill. The snapshot test expects Good for one listed required skill and Possible for one listed preferred skill. The outside-range and unverified tests use three skills to keep the underlying percentage above the cap. The within-band sort test also uses three so the row with unknown location remains Strong.
- `MatchingRankingTest` keeps the empty profile. Job 4 now ties jobs 2 and 1 at 50, including at the minimum. A separate 30% job preserves Show more coverage.
- `AlertPublisherIntegrationTest` checks `AlertPublisher` using that same method. Seven matched weight units out of twelve give 79%, still excluded alongside the 80% inclusion check. The unbounded-search test uses nine required and 23 preferred skills to exercise the ceiling. Only the verified Strong row reaches the test mailbox.
- Landing FAQ, help and privacy copy do not promise the former calculation. No public copy changed.

- `JobSeed.applyFacts` now gives three synthetic jobs Python and Docker. With only 19 visible rows, the previous fixtures lost the second page needed by the For you cursor expiry, sort and append tests. Kotlin/Kafka misses remain for Show more. Browser assertions are unchanged.

## Live comparison control

`ScoringComparison` already delegates to the production ranking loop. Only expectations and toy grades change. `StructuredScoring` stays untouched.

| Fixture | Change and reason |
|---|---|
| Software | 2,1,3,5,4 → 1,2,3,5,4. Two recent matches earn 666 versus 333 for one. The sparse row gets 150 for skills. |
| Switcher | 2,1,3 → 1,2,3. One backend match plus role fit gives 67%, ahead of two frontend matches without role fit at 63%. The long list gets 58%. |
| Required and preferred | 4,2,1,3 → 2,1,4,3. The shared floor gives required hits 333 and preferred hits 111. Higher ID resolves each tie. |
| Time ties, both permutations | 1,7,6,9 → 9,1,7,6. All have one required hit under the floor, so the latest first-seen time wins. |
| Minimum 60 | 1,2 → 1. The unverified one-skill job gets 57% and stays visible without the minimum. |
| Blind pool | The two top orders now agree. Reversed toy grades still exercise the discounted gain calculation with the lower grade first. |

## Verification

The existing `narrowsTheFullTwentyThousandCandidatePathAfterSqlFilters` checks the cap and pagination but had no timer. Added a timer around just its broad page request, excluding fixture insertion and the narrow query. The Surefire XML records **1,246 ms before** (51646815373) and **1,002 ms after** (51647328990), 244 ms less. The next run (51647838072) took **1,923 ms** for the same request with unchanged scoring logic. Full integration test times were 7.165 s before and 3.500 s and 6.837 s after. Both full tests were faster, but request timings were mixed. These are different hosted runners and the request includes SQL, scoring, sorting and HTTP. There is no existing isolated scorer benchmark, so these samples cannot rule out a scorer slowdown.

Reproduce on GitHub Actions by pushing API changes to `task/skill-marks`. The existing `api (task)` workflow runs Maven verify and browser checks. Used `git push origin task/skill-marks`, `gh run view 51646815373`, `gh run watch 51646815373 --interval 45 --exit-status`, `gh run view 51647328990` and numbered `gh run download` calls for Surefire and formatted source. Checked the branch diff with `git diff --check 5b74f4b`. No local suite or build, production traffic, merge or deployment. Release remains paired with the new skill extraction.

### Candidate query timing follow-up

[Run 51650397613](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51650397613) on `969d1ca` and its retry both returned 503 during the broad request. PostgreSQL recorded cancellation of the ordered candidate SELECT. The cause of that latency is unproven. The fixture bulk-loads 20,005 jobs and their source rows immediately before querying. The next run explicitly refreshes planner statistics for both test tables before timing, avoiding dependence on when automatic analysis runs. The data, timeout, query, cap and assertions are unchanged. Treat subsequent timings separately from the original comparison.

[Run 51651297002](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51651297002) passed all 255 API tests and the connected For you checks. A mobile sign-in route failed. The broad request took 2,877 ms and then 3,417 ms on retry, when even the narrow query for two jobs returned 503. Explicit analysis did not solve the problem and was removed. The final fixture keeps only timing instrumentation. All 20,000 rows have empty skill lists, so the scorer now returns immutable missing-evidence results directly in this case, avoiding a map and result allocation per row. Jobs with listed skills still run the full reasons logic.
