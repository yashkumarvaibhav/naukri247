# Stored job refresh speed

## Progress

- Started from origin/main 526fc87. Added TestSkillFactLabels before changing the metadata heading rule. Short facts no longer change the surrounding section. Flattened text stays available for skill extraction.
- Tests and builds run only in crawler (task) on GitHub Actions.
- Added regression tests before the remaining fixes, including a cold-connection read/write counter and an HTTP fixture through crawl.Run and the CI database.
- Fixed robots retry suppression and parsed month-to-year bounds in descriptions and dashed structured fields. Kept the existing structured alternative and compound-duration rules.
- Queued coverage, skill and suggestion writes in one pgx batch per locked transaction. A missing search row aborts the batch.
- Compare reconstructed inputs with the previous source and job hash before refreshing either. Added rollback and mismatched-location coverage. Cold and warm counters run under the existing verbose company ladder cost test.
- Batched the conservative rewrite path for sources whose stored hash cannot be proven. Resolve known cities in the canonical read and preserve normal creation of new cities.
- Baseline CI run #262 (51623739825, a2c8b95) failed as expected with 89 trips per 20 jobs, one unnecessary update on replay and an incorrect two-year minimum. Strengthened the robots fixture to force a decision before the retry and check the final attempt.
- [Run #263](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51624900853) passed at 6679c2c, including race tests, sample checks and both Linux builds. The final test addition also replays a suggestion-only refresh and changes salary without changing the description.

## Database traffic

The CI Postgres fixture counts client write phases separated by a server read on one pgx connection. Each sample covers one 20-job transaction from BEGIN through COMMIT, including locks and reads. Cold includes statement preparation. Startup, dictionary sync, ladder loading and the terminal empty scan are outside the measurement.

| Path | Trips per 20 jobs | Trips per job |
|---|---:|---:|
| Original, cold, [run #262](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51623739825) | 89 | 4.45 |
| Batched, cold, run #263 | 9 | 0.45 |
| Batched, warm, run #263 | 6 | 0.30 |

The original warm path issued four sequential writes per upgraded job plus transaction overhead. A warm batch now takes one trip each for BEGIN, advisory lock, locked page read, hash inputs, queued writes and COMMIT. The statement count still scales with the number of jobs. A necessary warm crawl rewrite with known cities took two trips, including the canonical read. Before batching, that path issued seven sequential calls including the override check and canonical read, excluding city creation and optional hold changes. New cities can still require dictionary operations.

## Correctness and limits

- A local Ashby fixture runs through the real crawler and CI database. The first apply simulates version 6 without current skills. Reextract upgrades to 7. A full replay must report zero updates and preserve job, search and skill tuple IDs. Changing the description must cause one update, followed by zero on replay. Board confirmations still advance source observation times.
- The old source and canonical hashes must agree and be reproducible by hashPosting before either advances. The same encoder receives the refreshed facts, stored description digest and skill IDs. A mismatched canonical union, geo rejection or stale hash retains the conservative crawl path. Existing version 7 rows receive only the usual calibration refresh during reextract. No version bump or retroactive sweep of already-current coverage.
- One transaction still owns each page, with the shared advisory lock and FOR UPDATE. A missing search row fails the entire batch. Dry runs remain read-only. Resume and a second complete pass are covered by TestReextractPreviewAndResume.
- No production benchmark or live job requests. The measurements describe database traffic, not elapsed production time.

## Reproduction

Only GitHub Actions ran builds and tests. Push the task branch with a crawler change to run the existing crawler (task) workflow. It runs go vet, staticcheck, gosec, govulncheck, `go test -race ./...`, fixture checks, and linux/amd64 and linux/arm64 builds. The existing verbose store step prints the counters under `TestCompanyLadderCost/ReextractBatchTrips`. For a focused replay on an isolated CI Postgres fixture from crawler/ use

```sh
go test -count=1 -v -run 'TestCompanyLadderCost/ReextractBatchTrips|TestCrawlAfterReextract|TestCompanyLadderCrawlAndReextract|TestReextract' ./internal/store
```

Local checks used `git diff --check`, branch and commit inspection, and GitHub run metadata and filtered logs. Each watch used the explicit Actions run ID.
