# Combined scoring cost on confirmed postings

## Progress

- Started on `task/posting-dates-score-cost` at `d9387efb4d6285f01716f9c38035ca650cadc770`. Repository fixtures and the existing API Actions workflow only.
- Read [API 52561422785](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52561422785), job 162629371369. The original MA-14 result remains a failure. Of 376 tests, one failed, zero errored and zero were skipped. The assertion stopped MA-15 before either page. The job then skipped 32 steps including isolation verification, JAR checks, connected browser and outage checks, uploads and setup.
- First change adds diagnostic assertions after the original clocks. The existing 40 ms decision, original judge benchmark and diagnostics are independent JUnit assertions in the same test. Any failure still fails the test. The comparison pins the synthetic search and combined vector state before the judge replaces 400 embeddings. This retains one extra vector state during judge timing, after the original heap checks. No new database writes are needed.
- Assertions commit `22fabb196f77050a8dbe7d3aadf2c7bb4f5f0876`, [API 52565148446](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52565148446), job 162642320622, **failed** the final committed Java formatting check in both changed files. All 376 JUnit tests passed with zero skipped. The combined delta was 38 ms. Both judge checks and the parity assertions passed. The next commit incorporates the Actions formatter changes.
- Timing commit `61f442490257e4b5224bd11dcde7362794ada96f`, [API 52570450587](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52570450587), job 162660851826, **failed** MA-14 at 52 ms. All 14 diagnostic rounds and both judge measurements completed. No retry. The final change records the results in documentation only.

## Finding

The original 41 ms breach was a real failure of the full-page comparison. We cannot assign those original milliseconds to individual methods. On the instrumented revision, the two consistent increases were **waiting for the candidate query and its results** and **Java scoring**. Both were positive in all six measured pairs with identical effective dates and IDs. The measurements give no basis for blaming changed dates or a changed candidate set.

The mean paired candidate scan increase was 38.864 ms. Of this, 28.716 ms was outside the JDBC row callbacks in the candidate query (26.396 ms to the first callback, 2.320 ms thereafter), 12.984 ms was scoring, 0.477 ms was decoding and −3.313 ms was the remainder. A separate server execution increased by 24.228 ms on average. That supports a substantial database contribution and overlaps the query measurement. Adding it again would double-count work. Sorting and card rescoring changed by less than a tenth of a millisecond on average. The page read was variable and averaged 4.167 ms faster with scoring enabled.

The instrumented scans ran after the HTTP test. Minima come from different samples, and the mean scan difference cannot reconstruct the 52 ms HTTP verdict or the earlier 41 ms. This fixture gives evidence for an incremental cost, with too much variation to claim a fixed number. The distinct MA-9 absolute target was missed by both combined arms in the original and timing runs, and met by both in the assertions run.

## Original evidence

`meaningStaysWithinItsLimitsForTwentyThousandJobs` on the starting revision, milliseconds in log order. The original MA-12 log sorts each arm. The other rows preserve alternating sample order. Warm-ups were not logged. All variance columns use the sample variance (n−1) in ms².

| Path | Off | On | Min off / on | Extra | Variance off / on |
|---|---|---|---|---|---|
| Meaning | 851 872 881 886 904 910 | 869 883 892 903 904 955 | 851 / 869 | 18 | 464.40 / 871.60 |
| Roles | 843 842 819 838 822 832 | 821 852 834 847 841 836 | 819 / 821 | 2 | 104.67 / 118.70 |
| Combined | 853 872 891 876 866 861 | 896 959 894 908 922 916 | 853 / 894 | 41 | 173.37 / 566.57 |

Concurrent refresh pages took 1017, 1053, 1017, 1062, 1057 and 1434 ms. The two combined minima came from different pairs (1 and 3). The limit is 40 ms inclusive. These are whole HTTP pages, including SQL, JDBC, Java ranking, card reads and JSON. The log has no component clocks. Even the off minimum exceeded the separate MA-9 target of less than 800 ms.

The paired combined differences were 43, 87, 3, 32, 56 and 55 ms (mean 46, median 49, sample variance 783.20 ms²). Off and on sample variances were 173.37 and 566.57 ms². The observed minimum difference is based on integer milliseconds truncated for each request. It exceeds the limit even though the margin is small compared with the spread. The alternating order always puts off first. Six dependent pairs on one runner cannot establish a stable population difference.

## Assertions run 52565148446

Combined warm-up off/on was 582 / 626 ms, excluded as before. Additional HTTP measurements in milliseconds follow.

| Path | Off | On | Min off / on | Extra | Variance off / on |
|---|---|---|---|---|---|
| Meaning | 591 593 597 606 613 675 | 597 602 603 604 610 635 | 591 / 597 | 6 | 1006.30 / 185.90 |
| Roles | 618 618 585 600 593 593 | 608 593 602 615 608 617 | 585 / 593 | 8 | 192.57 / 77.37 |
| Combined | 588 604 597 605 582 623 | 620 620 631 624 632 621 | 582 / 620 | 38 | 209.37 / 30.27 |
| Judge p1 | 565 557 561 561 584 567 | 552 613 588 585 566 631 | 557 / 552 | -5 | 91.37 / 850.97 |
| Judge p16 | 10 17 10 11 11 18 | 12 11 13 12 11 12 | 10 / 11 | 1 | 13.37 / 0.57 |

Combined paired differences were 32, 16, 34, 19, 50 and −2 ms (mean 24.83, median 25.5, sample variance 320.17 ms²). Concurrent refresh pages took 869, 661, 717, 752, 675 and 792 ms. All ordered IDs, effective posting instants, scores and live lookahead checks passed. There were no component clocks yet.

Browser summaries included 278 passed / 64 skipped in the connected run, 232 / 12 in production connected and 10 / 2 in each jobs-down run. The workflow step name mentioning no skips does not override those log counts. Actions also skipped the Node and Go post-setup steps. The overall red result is retained.

## Timing run 52570450587

Combined warm-up off/on was 889 / 932 ms, excluded. Original HTTP results in milliseconds follow.

| Path | Off | On | Min off / on | Extra | Variance off / on |
|---|---|---|---|---|---|
| Meaning | 854 860 865 868 885 898 | 877 885 886 887 904 906 | 854 / 877 | 23 | 275.47 / 133.37 |
| Roles | 844 884 805 795 822 829 | 843 842 807 820 819 840 | 795 / 807 | 12 | 1005.37 / 229.90 |
| Combined | 850 856 864 882 844 843 | 903 907 895 913 910 923 | 843 / 895 | 52 | 217.50 / 89.50 |
| Judge p1 | 877 881 888 875 882 930 | 909 956 899 909 895 900 | 875 / 895 | 20 | 426.97 / 510.67 |
| Judge p16 | 14 15 15 15 20 16 | 19 16 16 15 24 15 | 14 / 15 | 1 | 4.57 / 12.30 |

The combined differences by pair were 53, 51, 31, 31, 66 and 80 ms (mean and median 52, sample variance 372.80 ms²). Off reached its minimum in pair 6 and on in pair 3. Concurrent refresh pages took 1056, 1060, 1014, 1027, 1026 and 1038 ms. The original off scores stayed at 85. On kept five scores within one point of 67 and the remaining page scores at 37. The judge still had 400 current answers and 100 below the line. Its first-page delta was **exactly** the 20 ms allowance.

JUnit reported 376 tests, one failure, zero errors and zero skipped. The grouped assertion contained only `extra 52 ms`. The 32 skipped workflow steps included isolation verification, JAR checks, connected setup, browser suites, gallery, outage and stopped-API checks, uploads, final formatting comparison and Go post-setup. The three test files matched the Actions formatted-source artifact 18163389872 by direct comparison. The workflow's final formatting step itself did not run.

## What the additional clocks measure

After both original budgets, a separate ordinary reader runs 14 alternating scans with the same filters, capped at 20,000 plus lookahead. Only this reader gets the callback timer. For every sample the test checks the production ranking keys and order, optional columns, cap, IDs 120005 down to 100006, identical non-null effective posting, role level, score and sorted position. It compares the 20 cards to the original HTTP result and verifies the 21st live row too. The fixture has confirmed legacy dates tied at the same instant above the cut. This does not measure a distribution of mixed date kinds.

- **Scan** includes the transaction, watermark, planner settings, SQL, driver work, decoding and scoring. First measures JDBC query entry to the first row callback, including server work and the first fetch. Fetch measures the remaining time outside row callbacks including subsequent batches, driver iteration and cleanup. Both can include database execution, transfer and scheduling.
- **Decode** runs from each callback entry to receipt of the typed opening and text version. **Score** is the real `Ranking.add` including vector lookup, similarity, scoring and insertion. **Other** is the scan remainder, including transaction setup and completion, callback bookkeeping and clocks. The cap lookahead is fetched but never scored.
- **Sort** times `Ranking.sorted`. **Page** times the first live page read and mapping, including lookahead. **Rescore** evaluates 20 cards using their ranked signals. Snapshot packing, final card assembly, session work, HTTP and JSON are outside these component clocks.
- **Server** comes from a separate `EXPLAIN (ANALYZE, BUFFERS, TIMING OFF, SERIALIZE TEXT)` of the captured candidate SQL with fresh matching binds and the same transaction configuration and planner settings. It converts output to text without sending candidate rows to Java. It can use a different plan, cache state and output format from the JDBC portal. The difference between the two clocks cannot isolate wire latency. The extra execution can warm the next probe.
- No component timings feed an acceptance check. The original HTTP, heap and judge limits remain authoritative. The original combined sample does not include the diagnostic clocks, callbacks or plans. Retained response objects and pinned vectors can affect later heap pressure. The judge restores the role rows and leaves changed database vectors, so the probes use the pinned pre-judge vector state with the verified text versions.

### Samples in milliseconds

The two warm-up rows are shown but excluded from the summaries. Plan and server are the separate PostgreSQL planning and execution clocks. Each plan reported a role scan marker in both arms, two 25 kB in-memory sorts and one external merge. The external merge reported 3960 kB off and 4280 kB on. Serialized text rose from 3380 to 4032 kB (+652 kB, about 19%). This is consistent with a wider projection and different role filters. The marker alone cannot identify which role access executed or how much it cost. Neither the text size nor the sort size measures actual network bytes.

| Pair | Arm | scan | first | fetch | decode | score | other | sort | page | rescore | plan | server |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| warm | off | 836.515 | 535.231 | 47.347 | 39.696 | 21.592 | 192.649 | 1.254 | 13.340 | 0.132 | 5.564 | 582.649 |
| warm | on | 893.868 | 563.932 | 51.859 | 45.681 | 34.390 | 198.006 | 1.330 | 5.655 | 0.184 | 5.643 | 618.362 |
| 1 | off | 833.494 | 537.424 | 44.800 | 31.048 | 22.968 | 197.254 | 0.980 | 17.734 | 0.142 | 5.507 | 589.812 |
| 1 | on | 906.663 | 582.442 | 50.459 | 43.290 | 32.840 | 197.632 | 0.788 | 4.129 | 0.152 | 5.570 | 617.645 |
| 2 | off | 836.837 | 536.359 | 49.201 | 35.898 | 20.023 | 195.357 | 0.904 | 13.425 | 0.124 | 8.655 | 596.999 |
| 2 | on | 886.846 | 565.291 | 47.097 | 39.320 | 34.403 | 200.735 | 0.751 | 4.135 | 0.139 | 5.597 | 650.497 |
| 3 | off | 847.534 | 535.151 | 48.137 | 36.052 | 19.522 | 208.672 | 0.887 | 3.693 | 0.096 | 5.664 | 613.157 |
| 3 | on | 859.885 | 549.277 | 49.534 | 33.451 | 34.484 | 193.140 | 1.034 | 3.592 | 0.092 | 5.601 | 626.239 |
| 4 | off | 874.151 | 528.997 | 50.942 | 65.798 | 30.157 | 198.256 | 1.301 | 4.164 | 0.199 | 5.644 | 595.350 |
| 4 | on | 872.619 | 563.520 | 45.572 | 33.654 | 35.482 | 194.391 | 0.962 | 3.653 | 0.132 | 5.577 | 626.256 |
| 5 | off | 849.332 | 526.540 | 47.946 | 41.692 | 21.272 | 211.882 | 0.765 | 20.628 | 0.234 | 5.647 | 577.336 |
| 5 | on | 856.493 | 540.951 | 46.253 | 39.179 | 32.946 | 197.163 | 0.970 | 18.643 | 0.107 | 5.621 | 590.959 |
| 6 | off | 833.925 | 537.008 | 45.152 | 31.200 | 22.454 | 198.110 | 1.009 | 3.523 | 0.115 | 5.571 | 583.647 |
| 6 | on | 925.950 | 558.375 | 61.181 | 55.657 | 44.147 | 206.589 | 0.870 | 4.016 | 0.155 | 5.866 | 590.075 |

### Six measured pairs

JDBC below is first plus fetch within each sample. The scan includes both plus decode, score and other. The reported scan components reconcile within 0.001 ms of rounding. The residual of about 200 ms in each arm includes the watermark query. No individual clock isolates that query. Times use ms and sample variances use ms². Each Δ is on minus off.

| Clock | Min off / on | Δ minima | Mean off / on | Mean Δ | Variance off / on | Paired Δ variance |
|---|---|---|---|---|---|---|
| scan | 833.494 / 856.493 | 22.999 | 845.879 / 884.743 | 38.864 | 238.403 / 749.180 | 1493.398 |
| first | 526.540 / 540.951 | 14.411 | 533.580 / 559.976 | 26.396 | 21.457 / 204.903 | 147.749 |
| fetch | 44.800 / 45.572 | 0.772 | 47.696 / 50.016 | 2.320 | 5.583 / 33.503 | 58.950 |
| jdbc | 574.486 / 587.204 | 12.718 | 581.276 / 609.992 | 28.716 | 14.395 / 253.430 | 198.275 |
| decode | 31.048 / 33.451 | 2.403 | 40.281 / 40.758 | 0.477 | 171.583 / 67.362 | 360.935 |
| score | 19.522 / 32.840 | 13.318 | 22.733 / 35.717 | 12.984 | 15.008 / 18.064 | 30.354 |
| other | 195.357 / 193.140 | -2.217 | 201.588 / 198.275 | -3.313 | 47.391 / 23.656 | 101.583 |
| sort | 0.765 / 0.751 | -0.014 | 0.974 / 0.896 | -0.079 | 0.033 / 0.012 | 0.044 |
| page | 3.523 / 3.592 | 0.069 | 10.528 / 6.361 | -4.167 | 59.723 / 36.257 | 34.339 |
| rescore | 0.096 / 0.092 | -0.004 | 0.152 / 0.130 | -0.022 | 0.003 / 0.001 | 0.004 |
| plan | 5.507 / 5.570 | 0.063 | 6.115 / 5.639 | -0.476 | 1.552 / 0.013 | 1.618 |
| server | 577.336 / 590.075 | 12.739 | 592.717 / 616.945 | 24.228 | 154.068 / 539.314 | 293.573 |

## Other original controls

| API run | Background replacement samples, 1900 vectors (ms) | Retained vectors + table (MB) | Reload + 64 lists, ordinary / combined (MB) | Retained after concurrent refresh (MB) |
|---|---|---|---|---|
| 52561422785 | 63 64 63 62 68 | 9.7 | 33.93 / 33.98 | 12.1 |
| 52565148446 | 44 39 40 38 39 | 9.7 | 34.11 / 34.10 | 12.9 |
| 52570450587 | 61 61 61 61 67 | 9.7 | 33.97 / 33.90 | 11.3 |

The original controls passed the 15 MB retained and 35 MB simultaneous limits under the 384 MB heap. The original role and meaning page checks passed in all three runs. Their separate deltas cannot be added to predict MA-14. They use different fixture stages and scoring rules. Original role and judge warm-ups were excluded by the existing code and are unavailable in the logs.

## How to inspect the evidence

The two API-test pushes triggered the existing API workflow. Its Maven command was `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify`. The local work consisted of repository inspection, edits, log analysis, artifact comparisons, Git checks, commits, branch pushes and Actions queries. No local build, test, live data, deployment or workflow change. Final scope check with `git diff --check d9387efb4d6285f01716f9c38035ca650cadc770`.

The watches used `gh run watch 52565148446 --exit-status --interval 30` and `gh run watch 52570450587 --exit-status --interval 30`. Both returned exit code 1. The original completed failure was inspected through `gh run view 52561422785` and its Actions job log. Read the same job logs with the following commands.

```sh
for job in 162629371369 162642320622 162660851826
do
  gh api "repos/{owner}/{repo}/actions/jobs/$job/logs" |
    grep -E 'MEANING |ROLE LABELS |SCORING 2 |SCORE COST |SCORE PLAN |Tests run: 376|extra [0-9]+ ms'
done
```
