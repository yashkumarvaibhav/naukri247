# Identical openings

## Progress

### Ordered groups after 60a6f5e7

- Ordered members join one fenced publication scan. Large detail families join visible IDs once. Single jobs and page windows stay keyed.
- Owner measurements on 2,292 live members were 16.5 s before and 1.07 s for the proposed join. API Actions [53028932240](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53028932240) on `dd887e8e` measured 1.140 s for 2,300 synthetic members in 100k jobs and passed the SQL shape and full 801-family checks.
- A 15 s group query hit the 4 s savepoint budget. Export logged one warning and wrote a readable ungrouped copy in 4.021 s. Scheduled failures identify the step without driver text. No live retest.

### Follow-up to ef90a2e1

- Regression cases first in `61365374`. The paired Actions benchmark in `edd7ec63` uses test-only copies of Jobs, MatchingJobs and MatchingJobsRead from `19ef7368` with class names prefixed and component registration removed. It alternates the two versions against the same rows, JVM and database. Each series starts after advancing the test clock six minutes and asserts exactly one membership query. The first sample includes the refresh. Use the median of the following four for steady state.
- F1 uses one immutable public ID lookup for detail, browse, rankings and alerts because all four needed the expensive view. A job-specific query alone would leave three scans. The catalog timestamp and a five-minute lifetime bound staleness. Only the refreshing caller waits. A missing view or failed membership query gives individual jobs. A savepoint protects the digest and scheduled export transactions. The export builds once per revision in its own snapshot. Publication, account exclusions, filters and tracker choices remain request-local.
- F2 keeps + and # in 051. F3 uses job/jobs in all grouped totals. F4 resolves an exact ID first, then a visible sibling from the complete signed-in detail ID list, even beyond the first ten links. The selected result drives the stepper and note. Saving still refreshes the representative.
- The dark applied screenshot said “Closed on 31 Dec 2026” because deleting the light fixtures wrote closure rows and the test reused their IDs. Production allocates fresh IDs after deletion. Dark fixtures now have separate IDs and assert no closure line.

#### D-266 follow-up evidence

`f26e0bacdb047843ead7ac3000829ade26da3778` · API [52959831976](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52959831976). Core 163969694055, 396 tests, one error. MatchingJobsIntegrationTest.measureSameOpenings:1948 received “permission denied to create temporary tables in database naukri247_test”. Use a fixture in the CI crawler’s own jobs schema, then drop it. Applied the CI Java format artifact. Browser-dev-mobile 163969693923, private-jobs.spec.ts:51 expected the sign-in redirect after the simulated 31 days but remained on /jobs/9001 for five seconds. The other 171 tests passed including identical openings. No session changes.

`ac8882921874e3745e6f6fe7ca94b195815b2833` · API [52960908561](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52960908561). Core 163975646579 passed all 396 and packaged tests. Format check required a one-line CREATE TABLE string. Browser-dev-desktop 163975647068 failed for-you.spec.ts:1034 waiting for the saved retry message. Target the injected 503 specifically at offset 10 and await that response. Web 52960908714 and crawler 52960908586 passed.

The first paired run showed a 375.57 ms warm grouped detail despite one membership scan. The batch join left one publication barrier unrestricted. Use lateral ID equality for both visibility and the ten links. Keep membership IDs in publication order at refresh and apply tracker preference on every request. The previous warm sample medians were 6.70 ms single, 375.57 ms grouped, 2157.86 ms browse, 1414.44 ms ready and 2451.00 ms ordinary. See the core log for the paired controls.

`663f64fbf754ad14d4eabfea262ba07c69f45072` · API [52963044844](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52963044844), core 163981825128. All 396 and packaged tests passed. Final formatting check required reflow of OpeningIndex.java SQL. Applied the artifact. The 500-member detail fell to 19.26 ms vs 0.96 ms and All jobs measured 2536.55 vs 2486.39 ms. Both still exceeded the overhead targets. Use the visibility gates of 048 published_job_dates for ID-only requests and keep the wider published_jobs view for additional browse predicates. Both For you paths met the target. Web 52963044829, crawler 52963044764 and all four connected browser jobs passed.

#### Paired result and final checks

`b32327da49462e519663db8457e44a2951e3cc5e` · [API 52965070252, core 163988686735](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52965070252/job/163988686735). 396 tests and packaged verification passed. The only core failure was the format check on the LATERAL string in OpeningGroups.java. Applied the formatter artifact. All four connected browser jobs and web 52965070258 passed.

The same runner alternated original and revised service calls on 100,000 published jobs with 600 triples, 200 pairs and one group of 500, leaving 98,101 results. The generated descriptions have 36 lines of synthetic engineering duties with varying component numbers, roughly 4.5 KB before gzip. The 500-member page includes the first ten links. Each path expires the copy independently before sample one. Times below are milliseconds, with warm medians from samples 2–5 and differences calculated before rounding.

| Path | Base first | Revised refresh | Base warm | Revised warm | Added warm |
|---|---:|---:|---:|---:|---:|
| Single job | 8.20 | 202.56 | 4.30 | 4.20 | -0.10 |
| 500-member job | 0.61 | 182.77 | 0.65 | 11.39 | 10.73 |
| All jobs | 1707.25 | 1915.01 | 1691.43 | 1741.05 | 49.62 |
| For you ready | 1095.56 | 1170.92 | 962.91 | 967.45 | 4.54 |
| For you ordinary | 1887.73 | 2088.74 | 1865.36 | 1896.99 | 31.63 |

All warm medians met the requested differences on this runner. All jobs had 0.38 ms of headroom. These are service times including database reads, without network, browser rendering or the optional All jobs score overlay. The winning caller still pays for the refresh. A membership change without a catalog stamp can take up to five minutes to regroup. Visibility does not wait for that refresh.

Use `gh api repos/yashkumarvaibhav/naukri247/actions/jobs/163988686735/logs | grep same-openings-` for raw pairs. The final test removes the three temporary baseline classes, keeps all five paths, asserts one view scan across each five calls and keeps the existing calibrated browse and ranking budgets. Check final runs with `gh run list --commit "$(git rev-parse HEAD)"`, and use `gh run watch` with the numeric run ID. Download the final API artifact named `naukri247-for-you-<SHA>` and select `for-you-openings-*.png`. Captures cover both themes at 360 and 1280 pixels, including a saved representative outside the first ten links. No live verification, rerun, PR, merge or release.

### Original implementation

- Base `19ef7368`. Added a final comparison to the existing isolated Actions 100,000-job suite. After its original measurements, give 500 openings the same employer, title, place and stored description and measure four first pages per path. Keep the existing machine calibration and record the middle-pair median.
- The ungrouped comparison ran on `c88a826e1866cf9d240af8a6e762bb50873e1c1a`, [API 52948440356, core 163931798818](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52948440356/job/163931798818). All 391 unit and integration cases and both packaged tests passed.
- Tests precede implementation in `e26e53fa`. The first combined push through `4664f34c` includes the view, live and saved read paths, browser fixtures and specs.

## Decisions

Migration 051 supplies the membership test. The API cannot read the employer ID or stored description hash directly. Matching's text version combines the original title with the hash. It would miss punctuation and spacing variants. Hashing clipped details or using displayed employer names could merge unrelated openings. The new barrier view uses the crawler's existing columns, first finds repeated employer and description pairs, then compares normalized titles and location sets. Only published IDs leave the view, and only the two named columns are granted. A missing view keeps the previous individual reads. There is no stored group key to fill, index build, data change or trigger to install. The migration sets a two-second lock timeout.

A tracked or saved member takes precedence within eligible matches. If several qualify, use the same posting day, discovery day and ascending ID tie breaks. A report does not hide a job by itself. A hidden opening drops out only for that account. Signed-in direct links and application actions keep the requested real ID. The detail list uses all visible siblings, independently of any temporary filters. A saved group reflects the eligible part of the bounded file. The account check and visibility lookup must still work for fallback. A complete API outage cannot authorize private pages.

For you retains every ranked ID and its own score data. A bit per position marks fallback members. Rechecking visibility before choosing a live row keeps the original snapshot count and lets the cursor advance past an entire group. All jobs retains LJ-14 keyset links. It remembers delivered sibling IDs for up to 30 minutes under an account and filter MAC, bounded to 128 continuations and 10,000 IDs each. After expiry, eviction or process restart, the keyset still works, but a changed representative can move across the boundary. The digest collapses eligible siblings inside the existing scan and delivery bounds, with no cross-day suppression.

## Actions measurements

Milliseconds for the same four service calls after the original broad tests. The 500 copies occupy 500 of the 100,000 openings. The expected totals after grouping are 99,501 cards and 100,000 openings. All jobs includes the filtered count and card query. The existing separately bounded optional score overlay is outside this call. The All jobs comparison checks the whole call against 3,000 ms in addition to its existing 3 s per-statement timeout. For you uses the existing calibrated thresholds, including the stricter ready test. The control had a factor of 1.

| Path | Before samples (ms) | Before median (ms) | Base limit (ms) |
|---|---|---:|---:|
| All jobs | 1862, 1857, 1854, 1841 | 1855.5 | <3000 |
| For you, ready | 1145, 1117, 1124, 1106 | 1120.5 | ≤2000 |
| For you, ordinary | 2195, 2196, 2190, 2209 | 2195.5 | <3600 |

The original comparison without the 500-copy substitution measured 1125.5 ms ready, 2195 ms ordinary and 2313 ms mixed at 100k. At 20k it measured 177 ms ready and 354 ms ordinary.

[Crawler 52949621890, samples 163935752611](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52949621890/job/163935752611) measured 051 at 1.74246 ms for 30,000 jobs and 1.865834 ms for 100,000. Both runs recorded AccessShareLock on jobs and published_jobs. Only the newly created published_openings had AccessExclusiveLock. The separate version markers took 0.131 and 0.167 ms.

## Checks and evidence

- All builds, suites, browser sessions and SQL fixtures ran in GitHub Actions. The local steps were source and log review, edits, Git operations and Actions artifact retrieval. The baseline workflow was marked cancelled after its successful core and four browser jobs. The core timings above are from its completed job, also preserved in [the baseline test artifact](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52948440356/artifacts/18323092437).
- On `4664f34cb9438c478b7036f829502c486d876979`, web 52949621913 and crawler 52949621890 passed. Connected production jobs [360px](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52949621881/job/163938385033) and [1280px](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52949621881/job/163938384922) ran the identical-openings case in both themes. The new browser fixture uses temporary synthetic jobs and simulates failed list/detail reads while the normal session and saved file remain available.
- Find the final checks with `gh run list --commit "$(git rev-parse HEAD)"`. The API workflow uses `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify`. For timing evidence read the core log lines beginning with `same-openings-`. The web workflow runs `npm test`, `npm run typecheck`, `npm run build` and Playwright. The connected screenshots are in the API workflow's `naukri247-for-you-` artifact as `for-you-openings-*.png`. The crawler workflow runs build, lint, race suites and publication samples. No workflow changes, reruns, live reads, PR, merge or release.

## D-266 diagnostic

`4664f34cb9438c478b7036f829502c486d876979` · [API 52949621881, core 163938385134](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52949621881/job/163938385134) · API suites and fresh schema migrations. One failure in 395 tests. MatchingJobsIntegrationTest.identityAndActionsBelongToRealOpenings line 155 expected 6 and received 0. Clearing cities left the profile's remote-India restriction active for hybrid fixtures. Clear both in that test. No matching predicate changed. Applied the Actions Java format artifact. The same job measured a 44.870331 ms reference (control 32.810701 ms) and these first grouped results.

| Path | Grouped samples (ms) | Median (ms) | Calibrated limit (ms) |
|---|---|---:|---:|
| All jobs | 3013, 3004, 3005, 3036 | 3009 | <3061.44 |
| For you, ready | 1509, 1403, 1386, 1412 | 1407.5 | ≤2040.96 |
| For you, ordinary | 2627, 2665, 2687, 2643 | 2654 | <3673.73 |

The All jobs margin prompted a keyed lateral lookup on the second publication barrier. The original 20k controls measured 237 ms ready and 479 ms ordinary. The original 100k controls measured 1332 ms ready, 2543 ms ordinary and 2772 ms mixed. Check the final core log for the keyed version. The measurements used different hosted runners, so differences include runner speed.

`17e2dad59f804ebc2e9b5bd8fdae483abc41cd02` · [API 52951764462, browser-prod-mobile 163945809670](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52951764462/job/163945809670) · production connected tests at 360px. The opening test attached all 26 captures through saved-more-dark-360. Its final cleanup at for-you.spec.ts:1002 then received HTTP 500 from the fixture endpoint. The endpoint had no underlying exception in the output. Cleanup could hit the one-second scheduler's lock, for which FileChannel.lock throws immediately within a JVM. The test-only cleanup now waits up to five seconds specifically for that overlap. Also applied the format artifact's two-space correction to OpeningGroups.java. Web 52951764383 passed.

[API 52951764462 core 163945809682](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52951764462/job/163945809682) at the same SHA passed all 395 tests and packaged verification. The final format step failed only on the two spaces before the DESC continuation. [Crawler 52951764380 store-2 163942901529](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52951764380/job/163942901529) failed TestPublicOpeningMembership at identical_openings_test.go:40 with SQLSTATE 23514, job_moderation_reason_check. Use the accepted synthetic reason “moderation” instead of “test”. No constraint changes.

## After the keyed lookup

The same API core job measured the final lookup on 100,000 openings, asserting 99,501 cards. Machine reference 31.102243 ms, factor 1. Independent runners mean this comparison verifies the limits, without establishing a speedup.

| Path | Before median (ms) | After samples (ms) | After median (ms) | Limit (ms) |
|---|---:|---|---:|---:|
| All jobs | 1855.5 | 1756, 1724, 1766, 1648 | 1740 | <3000 |
| For you, ready | 1120.5 | 1061, 1004, 1047, 1013 | 1030 | ≤2000 |
| For you, ordinary | 2195.5 | 1853, 1810, 1957, 1835 | 1844 | <3600 |

Original 100k controls measured 996 ms ready, 1701.5 ms ordinary and 1973 ms mixed. At 20k they measured 185 ms ready and 337 ms ordinary. Added browser checks for a member hidden between batches and a transient saved-detail request failure. If the count changes, the panel reloads the links from the beginning to avoid skipping a survivor. Live verification and release remain outside this task.
