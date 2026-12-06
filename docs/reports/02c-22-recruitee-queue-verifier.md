# 02c-22 Recruitee queue verifier

2026-12-06. Branch `task/02c-22-recruitee-queue-verifier`.

## Progress

- Started at 02c-17 verifier `1d28d10af6de772fb843a70bd2feaa4e42ba3996`.
- Carried only `crawler/internal/platform/recruitee/recruitee.go` and `crawler/internal/platform/recruitee/recruitee_test.go` from audited `34177392d275b843dfa2ffa0c646e156fd2bc612`. Those blobs are the same on release `d8b76c7d2fcce6fe5f0d0bc533127f57959c3a38`.
- Reader blob `32c99686608af84f1b082b1e2937481aec427c2c`. Test blob `14c38a96078d05b4abaffce6493041265409581c`. `cmp` against both commits matched.
- The 02c-17 runner, testdata, queue, and every other file stay as they were on `1d28d10`.
- One push. Only the crawler task workflow matches (`crawler/**`). That commit is the verifier build. Its SHA and Actions run are in the implementor reply, because a later push would cancel the in-progress crawler run.

## What the carried reader accepts

The request is still `GET https://{company}.recruitee.com/api/offers.xml`. The root may be `offers`, or `hash` with exactly one direct `offers` child. A second container, any other hash child, another root, or trailing markup still fails the document. `published` stays in the open set. `closed` and `draft` stay out. Any other status fails the board.

## Live evidence already on disk

No new request in this step. The production crawler at `d8b76c7` already recorded clean HTTP 200 first-witness results for both blocked feeds in `../logs/rolling-onboarding-2026-12-06/recruitee-recheck/`. `recruitee-recheck-http.json` shows two 200 responses and no transport errors for `framestore.recruitee.com` and `tether.recruitee.com`. `recruitee-recheck.json` shows status `ok`: Framestore 25 jobs, Tether 188 jobs.

## What this step does not do

No laptop test run. No live process. No production change. No edit to the ongoing queue. No new runner. No migration, seed, schedule, merge, or release.
