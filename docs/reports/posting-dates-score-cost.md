# Combined scoring cost on confirmed postings

## Progress

- Started on `task/posting-dates-score-cost` at `d9387efb4d6285f01716f9c38035ca650cadc770`. Repository fixtures and the existing API Actions workflow only.
- Read [API 52561422785](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52561422785), job 162629371369. The original MA-14 result remains a failure. Of 376 tests, one failed, zero errored and zero were skipped. The assertion stopped MA-15 before either page. The job then skipped 32 steps including isolation verification, JAR checks, connected browser and outage checks, uploads and setup.
- First change adds diagnostic assertions after the original clocks. The existing 40 ms decision, original judge benchmark and diagnostics are independent JUnit assertions in the same test. Any failure still fails the test. The comparison pins the synthetic search and combined vector state before the judge replaces 400 embeddings. This retains one extra vector state during judge timing, after the original heap checks. No new database writes are needed.
- Stage measurements and Actions results pending.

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
