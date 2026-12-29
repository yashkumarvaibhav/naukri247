# Combined scoring cost on confirmed postings

## Progress

- Started on `task/posting-dates-score-cost` at `d9387efb4d6285f01716f9c38035ca650cadc770`. Repository fixtures and the existing API Actions workflow only.
- Read [API 52561422785](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52561422785), job 162629371369. The original MA-14 result remains a failure. Of 376 tests, one failed, zero errored and zero were skipped. The assertion stopped MA-15 before either page. The job then skipped 32 steps including isolation verification, JAR checks, connected browser and outage checks, uploads and setup.
- First change adds diagnostic assertions after the original clocks. The existing 40 ms decision, original judge benchmark and diagnostics are independent JUnit assertions in the same test. Any failure still fails the test. The comparison pins the synthetic search and combined vector state before the judge replaces 400 embeddings. This retains one extra vector state during judge timing, after the original heap checks. No new database writes are needed.
- Assertions commit `22fabb196f77050a8dbe7d3aadf2c7bb4f5f0876`, [API 52565148446](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52565148446), job 162642320622, **failed** the final committed Java formatting check in both changed files. All 376 JUnit tests passed with zero skipped. The combined delta was 38 ms. Both judge checks and the parity assertions passed. The next commit incorporates the Actions formatter changes.
- Added the stage clocks below. Actions results pending.

## Original evidence

`meaningStaysWithinItsLimitsForTwentyThousandJobs` on the starting revision, milliseconds in log order. The original MA-12 log sorts each arm. The other rows preserve alternating sample order. Warm-ups were not logged.

| Path | Off | On | Min off / on | Extra |
|---|---|---|---|---|
| Meaning | 851 872 881 886 904 910 | 869 883 892 903 904 955 | 851 / 869 | 18 |
| Roles | 843 842 819 838 822 832 | 821 852 834 847 841 836 | 819 / 821 | 2 |
| Combined | 853 872 891 876 866 861 | 896 959 894 908 922 916 | 853 / 894 | **41** |

Concurrent refresh pages took 1017, 1053, 1017, 1062, 1057 and 1434 ms. The two combined minima came from different pairs (1 and 3). The limit is 40 ms inclusive. These are whole HTTP pages, including SQL, JDBC, Java ranking, card reads and JSON. The log has no component clocks. Even the off minimum exceeded the separate MA-9 target of less than 800 ms.

## Reproduction

Push an API test change on the task branch. Actions runs `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify` against its synthetic database. Inspect with `gh run watch <numeric-id> --exit-status` and filter the job log for `MEANING`, `ROLE LABELS`, `SCORING 2` and `SCORE COST`. No local builds or tests.

The paired combined differences were 43, 87, 3, 32, 56 and 55 ms (mean 46, median 49, sample variance 783.20 ms²). Off and on sample variances were 173.37 and 566.57 ms². The observed minimum difference is based on integer milliseconds truncated for each request. It exceeds the limit even though the margin is small compared with the spread. The alternating order always puts off first. Six dependent pairs on one runner cannot establish a stable population difference.

## What the additional clocks measure

After both original budgets, a separate ordinary reader runs 14 alternating scans with the same filters, capped at 20,000 plus lookahead. Only this reader gets the callback timer. For every sample the test checks the production ranking keys and order, optional columns, cap, IDs 120005 down to 100006, identical non-null effective posting, role level, score and sorted position. It compares the 20 cards to the original HTTP result and verifies the 21st live row too. The fixture has confirmed legacy dates tied at the same instant above the cut. This does not measure a distribution of mixed date kinds.

- **Scan** includes the transaction, watermark, planner settings, SQL, driver work, decoding and scoring. First measures JDBC query entry to the first row callback, including server work and the first fetch. Fetch measures the remaining time outside row callbacks including subsequent batches, driver iteration and cleanup. Both can include database execution, transfer and scheduling.
- **Decode** runs from each callback entry to receipt of the typed opening and text version. **Score** is the real `Ranking.add` including vector lookup, similarity, scoring and insertion. **Other** is the scan remainder, including transaction setup and completion, callback bookkeeping and clocks. The cap lookahead is fetched but never scored.
- **Sort** times `Ranking.sorted`. **Page** times the first live page read and mapping, including lookahead. **Rescore** evaluates 20 cards using their ranked signals. Snapshot packing, final card assembly, session work, HTTP and JSON are outside these component clocks.
- **Server** comes from a separate `EXPLAIN (ANALYZE, BUFFERS, TIMING OFF, SERIALIZE TEXT)` of the captured candidate SQL with fresh matching binds and the same transaction configuration and planner settings. It converts output to text without sending candidate rows to Java. It can use a different plan, cache state and output format from the JDBC portal. The difference between the two clocks cannot isolate wire latency. The extra execution can warm the next probe.
- No component timings feed an acceptance check. The original HTTP, heap and judge limits remain authoritative. The original combined sample does not include the diagnostic clocks, callbacks or plans. Retained response objects and pinned vectors can affect later heap pressure. The judge restores the role rows and leaves changed database vectors, so the probes use the pinned pre-judge vector state with the verified text versions.
