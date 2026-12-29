# Java ranking cost · 2026-12-29 to 2026-12-30

## Progress

- Started on `task/posting-dates-java-fix` at `d9387efb4d6285f01716f9c38035ca650cadc770`.
  API runs 52561422785 and 52570450587 failed MA-14 at +41 and +52 ms.
- Tests first. Compare the stream and ranked rows to fresh cards with a scalar cosine
  reference. Keep the 20,000-job page clocks and thresholds first. Collect the existing
  judge checks even on a combined miss and then time Java candidate addition separately.
  Tests-only commit `2fa0f5fd06f1a19a3da9f0cafc9c8dfe944dc33d` passed the whole workflow
  in run 52577419949 (377 + 2 tests, none skipped). MA-14 was +28 ms before production changes, showing variation.
- Implementation changes only `Matching` and the scoring call in `MatchingJobs.Ranking.add`.
  Commit `2dfb0a35f10b1ddccfc703e280763a72e1e2ae6e` passed the API suite
  in run 52583243464 (377 + 2 tests, zero failures, errors or skips). The workflow
  **failed** in the production Worker browser checks. Stopped at the scoring boundary.
  No retry, merge, release or deployment.

## Remaining failure · 2026-12-30 IST

[Job 162705362062](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52583243464/job/162705362062)
passed the API tests, isolated homepage (1), tracker (14) and first connected suite
(278 passed, 64 skipped). The production Worker suite had 228 passes, 12 skips
and four failures. Both mobile-360 and desktop-1280 expected “Last checked 4 days ago”
and received “Last checked 5 days ago” for Platform Engineer in For you
(`web/browser/for-you.spec.ts:655`) and All jobs (`web/browser/last-checked.spec.ts:95`).

The timing matches an IST midnight rollover. `JobSeed.java:421–424` assigns job 9002
the India calendar date at seed time minus four days. The isolated API started at
18:19 UTC on December 29 (23:49 IST). The first connected suite crossed 18:30 UTC.
The failing suite began at 18:30:28 UTC (00:00:28 IST December 30), when that date
was five days old. The raw fixture timestamp was not logged. This is consistent
with a date-sensitive expectation in both views. No date or browser changes made.

The subsequent admin gallery, catalog refresh and outage checks, stopped-API
check and final formatting step were skipped. The four changed Java sources
matched Actions formatted-source artifact 18169264451 byte for byte.
The final documentation-only commit does not trigger the API workflow.

## Results and limitations

| Measurement | Tests only | Changed loop | Original limit |
|---|---:|---:|---:|
| MA-12, fastest on minus fastest off | +16 ms | +12 ms | <100 ms |
| MA-13, same comparison | +8 ms | +15 ms | ≤25 ms |
| MA-14, same comparison | +28 ms | +32 ms | ≤40 ms |
| MA-15 page 1 / page 16 | +5 / +1 ms | +12 / 0 ms | ≤20 ms each |
| Vectors with table / after replacements | 9.7 / 14.05 MB | 9.7 / 14.05 MB | ≤15 MB each |
| Reload and 64 lists, meaning / combined | 33.89 / 33.92 MB | 33.88 / 33.91 MB | ≤35 MB each |
| After background steps | 11.3 MB | 14.5 MB | <25 MB |
| Java loop off, median of six | 5.268 ms | 1.559 ms | diagnostic |
| Java loop combined, median of six | 16.3715 ms | 5.659 ms | diagnostic |
| Java loop off, bytes allocated per 20,000 rows | 21,538,136 | 4,738,848 | diagnostic |
| Java loop combined, bytes allocated per 20,000 rows | 25,538,280 | 5,858,960 | diagnostic |

The strongest evidence is lower allocation in every diagnostic round (78.0% off,
77.1% combined). The extra allocation for combined scoring fell from 4,000,144
to 1,120,112 bytes. Times include a 12.140 ms off outlier after the change.
The new runner also read vectors and scanned the publication projection faster.
The runs cannot isolate how much wall time the change saved. The combined page
delta increased by 4 ms relative to tests only, within budget on both runs.
Neither a repeatable end-to-end improvement nor protection against future
timing failures is established. Real streams with fewer adjacent equal fields
can save less work.

The initial and tests-only ordinary 20,000-job page timings missed MA-9's
<800 ms target. Ordinary 100,000-job medians also missed <3 s.
On the changed run, all measured 20,000-job pages were below 800 ms,
including background steps. The 100,000-job ordinary median was 2,565.5 ms
and ready median was 846 ms, also below the separate 1,500 ms ready gate.
The 100,005-eligible case ranked 100,000 in 820 ms. No remaining measured
budget miss on this run. These are CI fixtures only.

## Verification

Used numeric `gh run watch 52577419949 --interval 15 --exit-status` and
`gh run watch 52583243464 --interval 15 --exit-status`. Read job logs and
Surefire reports from Actions, including the two supplied failures. Used
`git diff --check` locally. No local build or suite.

Both new runs passed `RankingParityTest` (1), `MatchingTest` (29),
`MatchingRankingTest` (3), `ScoringFTest` (5), `JobVectorsTest` (5),
`MatchingSnapshotsTest` (2), `ReadyLimitsTest` (2), `JudgeFactsTest` (4),
`PublicationCalendarTest` (2) and `MatchingJobsIntegrationTest` (57).
Integration coverage includes `combinedNeedsFreshLevelCoverageButStandaloneMeaningDoesNot`,
`combinedPagesKeepTheirScaleAcrossSafetyStopAndRecovery`,
`editedJobsUseCurrentFactsEvenWithZeroPointsOrNoVector`,
`bestMatchOrdersCappedJobsByFullFitEvenOnLaterPages`,
`judgePrivacyRotationAndVersions`, `readyJudgeKeepsAllPrivacyAndVersionChecks`,
`publicationBeforeCapsWindowsAndAlertsOnBothProjections`,
`broadReadyPublicationBudget` and `meaningStaysWithinItsLimitsForTwentyThousandJobs`.

## What changed

A ranking stream keeps only the previous opening for two additional comparisons.
Experience reuse requires identical employer flag, both bounds and complete suggestion.
Location reuse requires identical ordered locations, unknown flag, work mode and remote
scope. Profile and search belong to one stream. Existing skill and role comparisons
remain intact. The shared calculation returns both percentages, band, components and
level reason. Only full scoring assembles the final evidence, reasons and experience
line. A changed level or signal always runs through the formula again. No vector read,
precision, text check, snapshot, judge, publication, filter or sorting code changed.

`RankingParityTest` compares 84 openings × 10 search-year choices × 2 orders × 3
scoring configurations. It checks the scalar float result, including a stale upper
version bit and missing row, equal complete streamed and fresh scores, and the list
of IDs, full text versions, signals, bands and pre-cap percentages after filtering.
It covers absent levels, both sides of the senior reason threshold, stated,
reversed and suggested ranges, and changes in city, mode and remote scope.
`ScoringFTest` independently checks the 120 supplied marks and packed cosine behavior.

## Scope and method

Only the Java ranking loop is in scope. The two starting failures compare the fastest
of six timings in each arm after one warm-up per arm. Combined costs were 894 − 853
and 895 − 843 ms. The first assertion stopped before MA-15 in 52561422785.
The diagnostic run 52570450587 reached MA-15 (+20/+1 ms) and separately recorded
candidate scoring at 19.522–30.157 ms off and 32.840–44.147 ms on after warm-up.
The first-row waits alone were over 500 ms in both arms. A Java saving cannot be
assumed to eliminate the full page difference.

The push workflow runs `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify`
on Actions. Keep the original test fixture, warm-ups, refreshes, sampling order,
assertions and clocks. MA-12 requires less than 100 ms extra in this test.
MA-13 allows 25 ms, MA-14 40 ms, MA-15 20 ms on each page. Judge checks cover 400
answers, 100 moves, the first ID on pages 1 and 16, identical percentages,
Strong/Good bands and the moved flag. The combined assertion runs first in
`assertAll`, so failure is retained while judge measurements can still run.

The extra diagnostic follows those measurements. It times only 20,000
`Ranking.add` calls on prebuilt synthetic openings with repeated component inputs,
distinct deterministic vectors and fixed search inputs. It excludes setup, reads,
sorting, snapshot packing, judge and card work. Rounds 0–1 are warm-ups. Bytes
are calling-thread allocations for that loop, distinct from live heap. This
diagnostic is sensitive to repeated facts and runner noise. It has no pass threshold.
The earlier SCORE COST diagnostic included instrumentation on a different path.

## Recorded samples

Times are milliseconds unless labelled. MA-12 prints sorted arrays. Role, combined
and judge arrays are in collection order. The original clocks omit warm-ups unless
shown. Publication reports include the four ordinary and ready 100,000-job readings,
allocation totals across four searches, the capped ready case and the separate
20,000-job fixture. Posted dates and ages do not enter the score.

### Starting revision d9387efb · [run 52561422785](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52561422785)

Job 162629371369, API test reports artifact 18162112813.

```text
MEANING 20,000 vectors in memory: 8.3 MB, all points once: 7.9 ms (-6000000)
MEANING one changed row among 20,000: 0.11 ms, 800 KB allocated
MEANING 20,000 vectors written in one statement: 341 ms
MEANING read 9,000 vectors from PostgreSQL: 298 ms
MEANING read 20,000 vectors from PostgreSQL: 298 ms
MEANING profile table: 9 ms, held 1.3 MB
MEANING 20,000 vectors loaded in 386 ms, held with the table: 9.7 MB
MEANING background step after 1,900 new vectors, ms: [63, 64, 63, 62, 68]
MEANING held after 11,024 replacements: 14.08 MB, with reload and 64 full lists: 33.93 MB
MEANING scoring 2 with reload and 64 full lists: 33.98 MB
MEANING background step after 5,000 new vectors: 495 ms
MEANING For you during such background steps, ms: [1017, 1053, 1017, 1062, 1057, 1434]
MEANING held after all of this: 12.1 MB
MEANING For you with 20,000 jobs, ms: off [851, 872, 881, 886, 904, 910], on [869, 883, 892, 903, 904, 955]
ROLE LABELS For you 20000 ms off [843, 842, 819, 838, 822, 832] on [821, 852, 834, 847, 841, 836] extra 2
SCORING 2 For you 20000 ms off [853, 872, 891, 876, 866, 861] on [896, 959, 894, 908, 922, 916] extra 41
publication-cost.txt rows=20029 projection_ms=82 candidates_off_ms=746 candidates_on_ms=222 seek_ms=14 broad_page_ms=885 ready_page_ms=322 browse_ms=520
publication-limit.txt eligible=100005 ranked=100000 ready_page_ms=1422
publication-ordinary.txt ordinary_ms=[4171, 4205, 4231, 4201] median_ms=4203.0 calling_thread_allocated_bytes_for_four=1359880704
publication-room.txt ready_ms=[1782, 1387, 1307, 1381] median_ms=1384.0 calling_thread_allocated_bytes_for_four=1360022560 verification_scan_ms=1174 statements=6
```

### Existing diagnostic 61f44249 · [run 52570450587](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52570450587)

Job 162660851826, API test reports artifact 18166901166.

```text
MEANING 20,000 vectors in memory: 8.3 MB, all points once: 7.9 ms (-6000000)
MEANING one changed row among 20,000: 0.15 ms, 800 KB allocated
MEANING 20,000 vectors written in one statement: 344 ms
MEANING read 9,000 vectors from PostgreSQL: 283 ms
MEANING read 20,000 vectors from PostgreSQL: 286 ms
MEANING profile table: 10 ms, held 1.3 MB
MEANING 20,000 vectors loaded in 361 ms, held with the table: 9.7 MB
MEANING background step after 1,900 new vectors, ms: [61, 61, 61, 61, 67]
MEANING held after 11,024 replacements: 14.05 MB, with reload and 64 full lists: 33.97 MB
MEANING scoring 2 with reload and 64 full lists: 33.90 MB
MEANING background step after 5,000 new vectors: 481 ms
MEANING For you during such background steps, ms: [1056, 1060, 1014, 1027, 1026, 1038]
MEANING held after all of this: 11.3 MB
MEANING For you with 20,000 jobs, ms: off [854, 860, 865, 868, 885, 898], on [877, 885, 886, 887, 904, 906]
ROLE LABELS For you 20000 ms off [844, 884, 805, 795, 822, 829] on [843, 842, 807, 820, 819, 840] extra 12
SCORING 2 For you 20000 ms off [850, 856, 864, 882, 844, 843] on [903, 907, 895, 913, 910, 923] extra 52
MEANING JUDGE 20000/400/100 page 1 ms off [877, 881, 888, 875, 882, 930] on [909, 956, 899, 909, 895, 900] extra 20
MEANING JUDGE 20000/400/100 page 16 ms off [14, 15, 15, 15, 20, 16] on [19, 16, 16, 15, 24, 15] extra 1
MEANING combined warmup ms [off, on] [889, 932]
SCORE COST round=0 on=false ms scan=836.515 first=535.231 fetch=47.347 decode=39.696 score=21.592 other=192.649 sort=1.254 page=13.340 rescore=0.132
SCORE COST round=1 on=true ms scan=893.868 first=563.932 fetch=51.859 decode=45.681 score=34.390 other=198.006 sort=1.330 page=5.655 rescore=0.184
SCORE COST round=2 on=false ms scan=833.494 first=537.424 fetch=44.800 decode=31.048 score=22.968 other=197.254 sort=0.980 page=17.734 rescore=0.142
SCORE COST round=3 on=true ms scan=906.663 first=582.442 fetch=50.459 decode=43.290 score=32.840 other=197.632 sort=0.788 page=4.129 rescore=0.152
SCORE COST round=4 on=false ms scan=836.837 first=536.359 fetch=49.201 decode=35.898 score=20.023 other=195.357 sort=0.904 page=13.425 rescore=0.124
SCORE COST round=5 on=true ms scan=886.846 first=565.291 fetch=47.097 decode=39.320 score=34.403 other=200.735 sort=0.751 page=4.135 rescore=0.139
SCORE COST round=6 on=false ms scan=847.534 first=535.151 fetch=48.137 decode=36.052 score=19.522 other=208.672 sort=0.887 page=3.693 rescore=0.096
SCORE COST round=7 on=true ms scan=859.885 first=549.277 fetch=49.534 decode=33.451 score=34.484 other=193.140 sort=1.034 page=3.592 rescore=0.092
SCORE COST round=8 on=false ms scan=874.151 first=528.997 fetch=50.942 decode=65.798 score=30.157 other=198.256 sort=1.301 page=4.164 rescore=0.199
SCORE COST round=9 on=true ms scan=872.619 first=563.520 fetch=45.572 decode=33.654 score=35.482 other=194.391 sort=0.962 page=3.653 rescore=0.132
SCORE COST round=10 on=false ms scan=849.332 first=526.540 fetch=47.946 decode=41.692 score=21.272 other=211.882 sort=0.765 page=20.628 rescore=0.234
SCORE COST round=11 on=true ms scan=856.493 first=540.951 fetch=46.253 decode=39.179 score=32.946 other=197.163 sort=0.970 page=18.643 rescore=0.107
SCORE COST round=12 on=false ms scan=833.925 first=537.008 fetch=45.152 decode=31.200 score=22.454 other=198.110 sort=1.009 page=3.523 rescore=0.115
SCORE COST round=13 on=true ms scan=925.950 first=558.375 fetch=61.181 decode=55.657 score=44.147 other=206.589 sort=0.870 page=4.016 rescore=0.155
SCORE COST verified 20000 ordered IDs and postings, scores and 21 live rows per arm
publication-cost.txt rows=20029 projection_ms=85 candidates_off_ms=715 candidates_on_ms=219 seek_ms=18 broad_page_ms=923 ready_page_ms=332 browse_ms=499
publication-limit.txt eligible=100005 ranked=100000 ready_page_ms=1364
publication-ordinary.txt ordinary_ms=[4070, 4031, 4074, 4069] median_ms=4069.5 calling_thread_allocated_bytes_for_four=1398501984
publication-room.txt ready_ms=[1807, 1390, 1307, 1251] median_ms=1348.5 calling_thread_allocated_bytes_for_four=1398292696 verification_scan_ms=1210 statements=6
```

### Tests only 2fa0f5fd · [run 52577419949](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52577419949)

Job 162685179099, API test reports artifact 18167788159.

```text
MEANING 20,000 vectors in memory: 8.3 MB, all points once: 9.7 ms (-6000000)
MEANING one changed row among 20,000: 0.22 ms, 800 KB allocated
MEANING 20,000 vectors written in one statement: 320 ms
MEANING read 9,000 vectors from PostgreSQL: 267 ms
MEANING read 20,000 vectors from PostgreSQL: 268 ms
MEANING profile table: 5 ms, held 1.3 MB
MEANING 20,000 vectors loaded in 343 ms, held with the table: 9.7 MB
MEANING background step after 1,900 new vectors, ms: [55, 58, 54, 64, 54]
MEANING held after 11,024 replacements: 14.05 MB, with reload and 64 full lists: 33.89 MB
MEANING scoring 2 with reload and 64 full lists: 33.92 MB
MEANING background step after 5,000 new vectors: 444 ms
MEANING For you during such background steps, ms: [990, 987, 1017, 1014, 989, 995]
MEANING held after all of this: 11.3 MB
MEANING For you with 20,000 jobs, ms: off [815, 819, 824, 827, 851, 890], on [831, 833, 838, 838, 840, 841]
ROLE LABELS For you 20000 ms off [811, 820, 811, 813, 806, 840] on [817, 814, 814, 820, 814, 842] extra 8
SCORING 2 For you 20000 ms off [819, 826, 833, 828, 847, 867] on [847, 869, 848, 885, 862, 854] extra 28
MEANING JUDGE 20000/400/100 page 1 ms off [828, 814, 808, 841, 813, 827] on [831, 815, 824, 818, 853, 813] extra 5
MEANING JUDGE 20000/400/100 page 16 ms off [15, 15, 14, 15, 16, 14] on [15, 15, 18, 20, 15, 15] extra 1
RANK LOOP round=0 on=false ms=7.389 bytes=21538136
RANK LOOP round=1 on=true ms=18.504 bytes=25538280
RANK LOOP round=2 on=false ms=7.174 bytes=21538136
RANK LOOP round=3 on=true ms=16.549 bytes=25538280
RANK LOOP round=4 on=false ms=18.287 bytes=21538136
RANK LOOP round=5 on=true ms=17.264 bytes=25538280
RANK LOOP round=6 on=false ms=5.438 bytes=21538136
RANK LOOP round=7 on=true ms=16.028 bytes=25538280
RANK LOOP round=8 on=false ms=5.070 bytes=21538136
RANK LOOP round=9 on=true ms=21.914 bytes=25538280
RANK LOOP round=10 on=false ms=5.098 bytes=21538136
RANK LOOP round=11 on=true ms=15.833 bytes=25538280
RANK LOOP round=12 on=false ms=4.989 bytes=21538136
RANK LOOP round=13 on=true ms=16.194 bytes=25538280
publication-cost.txt rows=20029 projection_ms=77 candidates_off_ms=684 candidates_on_ms=224 seek_ms=18 broad_page_ms=829 ready_page_ms=333 browse_ms=446
publication-limit.txt eligible=100005 ranked=100000 ready_page_ms=1353
publication-ordinary.txt ordinary_ms=[3807, 3825, 3828, 3804] median_ms=3816.0 calling_thread_allocated_bytes_for_four=1340678592
publication-room.txt ready_ms=[1730, 1310, 1278, 1187] median_ms=1294.0 calling_thread_allocated_bytes_for_four=1343743160 verification_scan_ms=1066 statements=7
```

### Changed loop 2dfb0a35 · [run 52583243464](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52583243464)

Job 162705362062, API test reports artifact 18169759689.

```text
MEANING 20,000 vectors in memory: 8.3 MB, all points once: 3.9 ms (-6000000)
MEANING one changed row among 20,000: 0.14 ms, 800 KB allocated
MEANING 20,000 vectors written in one statement: 228 ms
MEANING read 9,000 vectors from PostgreSQL: 200 ms
MEANING read 20,000 vectors from PostgreSQL: 202 ms
MEANING profile table: 4 ms, held 1.3 MB
MEANING 20,000 vectors loaded in 249 ms, held with the table: 9.7 MB
MEANING background step after 1,900 new vectors, ms: [37, 36, 36, 39, 37]
MEANING held after 11,024 replacements: 14.05 MB, with reload and 64 full lists: 33.88 MB
MEANING scoring 2 with reload and 64 full lists: 33.91 MB
MEANING background step after 5,000 new vectors: 307 ms
MEANING For you during such background steps, ms: [587, 601, 707, 647, 726, 622]
MEANING held after all of this: 14.5 MB
MEANING For you with 20,000 jobs, ms: off [497, 509, 513, 517, 519, 555], on [509, 511, 513, 517, 520, 560]
ROLE LABELS For you 20000 ms off [522, 493, 507, 507, 496, 494] on [518, 524, 508, 512, 527, 558] extra 15
SCORING 2 For you 20000 ms off [532, 518, 537, 538, 545, 533] on [560, 550, 556, 659, 569, 557] extra 32
MEANING JUDGE 20000/400/100 page 1 ms off [555, 579, 560, 527, 522, 488] on [563, 546, 533, 520, 530, 500] extra 12
MEANING JUDGE 20000/400/100 page 16 ms off [12, 12, 14, 11, 11, 12] on [14, 12, 12, 16, 11, 11] extra 0
RANK LOOP round=0 on=false ms=2.470 bytes=4738848
RANK LOOP round=1 on=true ms=7.705 bytes=5858960
RANK LOOP round=2 on=false ms=12.140 bytes=4738848
RANK LOOP round=3 on=true ms=6.911 bytes=5858960
RANK LOOP round=4 on=false ms=1.928 bytes=4738848
RANK LOOP round=5 on=true ms=6.834 bytes=5858960
RANK LOOP round=6 on=false ms=2.029 bytes=4738848
RANK LOOP round=7 on=true ms=6.039 bytes=5858960
RANK LOOP round=8 on=false ms=1.085 bytes=4738848
RANK LOOP round=9 on=true ms=5.245 bytes=5858960
RANK LOOP round=10 on=false ms=1.190 bytes=4738848
RANK LOOP round=11 on=true ms=5.266 bytes=5858960
RANK LOOP round=12 on=false ms=1.167 bytes=4738848
RANK LOOP round=13 on=true ms=5.279 bytes=5858960
publication-cost.txt rows=20029 projection_ms=49 candidates_off_ms=439 candidates_on_ms=176 seek_ms=12 broad_page_ms=500 ready_page_ms=178 browse_ms=308
publication-limit.txt eligible=100005 ranked=100000 ready_page_ms=820
publication-ordinary.txt ordinary_ms=[2579, 2580, 2552, 2546] median_ms=2565.5 calling_thread_allocated_bytes_for_four=1020469248
publication-room.txt ready_ms=[1089, 890, 802, 784] median_ms=846.0 calling_thread_allocated_bytes_for_four=1023681520 verification_scan_ms=736 statements=6
```
