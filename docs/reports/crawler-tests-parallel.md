# Parallel crawler CI

## Progress

Branch based on main 19d1574 (crawler #517). Coverage and failure checks complete.
The final push starts timing attempt 1. Run the entire successful workflow twice
more with gh run rerun RUN_ID and watch each with gh run watch RUN_ID --exit-status.

## Changes and verification

The task wrapper calls crawler.yml. Six independent Ubuntu jobs run lint, store,
crawl, remaining packages, verbose samples and both builds. Each test job has
a disposable PostgreSQL 18 service with durability disabled. Job limits are
30 minutes and Go package limits are 25 minutes. See crawler.yml for exact commands.

Main had no test-name artifact. Branch run 52059224609 replayed its go test
commands with -json and the new timeout. Split run 52060061939 used the same
instrumentation. Both sorted unique sets of package and test name from run events
(including subtests) had 1333 entries and SHA-256
3eed210120aa501bc44edd8dcedf883246214974afb0015ed5694c0096430cf8.
Run 52060722378 failed only in Store tests with an intentional t.Fatal.
The scratch test and all measurement code are removed. No local builds or tests.
