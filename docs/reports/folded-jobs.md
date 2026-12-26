# Folded jobs · 2026-12-25

## Progress

Branch `task/folded-jobs` started at `2914cb4`. Tests came first in `e78a2bf`.
The URL and validator changes are in `e32c206`, storage and healing in `8d53f83`,
preview in `550e20a` and shared partitioning and date restoration in `2f7c46a`.
`d7e05e3` puts source facts into the existing rewrite batch.
Merged `origin/main` at `78f48cb` into this branch in `e8eeed9`. The only conflict was
`internal/store/extraction_migrate_test.go:12`, resolved with `041,042,044,045`.
Shared-link tests landed in `8dc45d2` before the fix in `e0397ef`.
No production connection, deployment, PR or merge to main.

## Shared career-page links

- `internal/store/folded.go:47–65` reads `s.apply_url_norm`. An empty stored identity leaves
  both the source identity and canonical link comparison empty. The raw application link
  stays available. The post-045 preview uses that query and the pre-045 query in
  `internal/store/folded_preview.go:54–56` supplies the same column to the same scanner.
- Checked all `normalize.ApplyURL` calls. `internal/crawl/convert.go:177–180` already guards
  `reuseStoredBody` with `info.ApplyNorm != ""`. Lines 219–223 respect `SharedApply` on intake.
  `internal/crawl/run.go:803–804` restores it on detail reuse. The remaining reader calls
  identify page links, detect shared destinations or verify Greenhouse details.
- `TestQuillSharedApply` in `internal/store/folded_shared_test.go:9–100` exercises the store
  contract with six titles sharing one URL over two observations. Both preview queries
  project six jobs. A seventh entry with the same title and text in Pune keeps one job
  with Bengaluru and Pune. A Lever posting with another title and the identical address
  as a real job link stays separate. The preview then shows eight entries and seven jobs
  before and after projection.

Cause 2. The original matcher had no text comparison, so the audit attributes the 29 mixed-title groups to shared requisition numbers. `TestQuillTitles` covers that collision.

## What changed

Paths below are relative to `crawler/` unless stated otherwise.

- `internal/normalize/url.go:10–55` keeps the job parameters in CR-8 unless a whole path
  component already supplies that value. Query keys are compared case-insensitively. The
  remaining exclusions are attribution fields `gh_src`, `lever-source`, `lever-origin`,
  `source`, `ref`, `src` and `utm_*`. The existing `normalize/url_test.go:6` repeats
  1 in the path, so its expectation stands. No existing duplicate test was edited.
- `internal/store/folded.go:15–115,130–215,220–317` compares title words, selects a keeper
  before any job changes and looks up company candidates by requisition, URL and title.
  Even a shared key cannot link conflicting titles on one board. Across boards, an exact
  key still works when title wording varies. Lookups recompute nonempty stored identities from raw links
  so a stale normalized link on an unrefreshed board cannot cause a new fold.
- The checkout's old `findDup` contained only requisition and URL matching. CR-8 described
  MinHash as future work. I added a conservative text fallback for alternate boards, different
  cities and absent predecessors. It requires equal normalized title words, no conflicting
  nonempty requisitions for the candidate pair, and at least 120 bytes per description.
  Exact bodies qualify. Otherwise require 20 shared word trigrams and Jaccard similarity at
  least 0.90. These thresholds are implementation choices tested on synthetic examples.
- `internal/store/apply.go:115–198,316–400,634–652` moves the source in the board transaction,
  preserving the source row, restoring dates and retaining the canonical ID for the best
  title match. The tie breakers favor an exact title, matching link and then earliest source.
  The saved-reference test uses a test-only foreign key. No private user tables are needed.
- `internal/store/migrations/045_source_facts.sql:1–5` retains title, posting date and cities
  per source. Those were previously shared, so copying the last writer to every source would
  invent history. First-seen timestamps already exist per source. `internal/store/store.go:267–286`
  requests missing detail for legacy shared rows and clears their list signature on read.
  `internal/filter/version.go:5` advances 4 to 5. `internal/crawl/run.go:722` suppresses the
  old ETag until a complete successful list records the version in `internal/store/apply.go:81–111`.
  Detail budgets and failed or partial observations still apply.

## URL audit

- Fresh intake and stored-body reuse use `internal/crawl/convert.go:80,177–179`.
  Verification also uses the helper in `internal/crawl/admission.go:208` and
  `internal/platform/greenhouse/greenhouse.go:90–91`. Readers were untouched.
- `internal/store/migrations/001_init.sql:87,95` stores and indexes the normalized source URL.
  `apply.go` reads it in loadSources and confirmMisses, writes it in touchSource and insertSource,
  and uses it in expiry and fingerprint checks. `store.go:276,560` loads and hashes it.
  `reextract_hash.go:20` reads the stored value for hash verification. `stats.go:98` and
  `cmd/naukri247-measure/main.go:117` count duplicate groups from persisted values.
- API review found no `apply_url_norm`, `gh_jid` removal or matching equivalent.
  In `api/src/main/java/tech/naukri247/accounts/`, `Jobs.java:543–549` reads the raw URL
  with a length cap. `Tracker.java:398,538–549` validates the link and returns it unchanged.

## How to run

With the usual crawler database configuration on an approved host, run
`naukri247 folded-jobs --dry-run` before or after migration. The command in
`cmd/naukri247/main.go:614` calls `internal/store/folded_preview.go:44` with a read-only
transaction. JSON Lines contains each company's source count, current and projected job
counts, titles and number of unknown source titles. It assumes the same sources remain present,
including sources still in the two-miss window. It projects splits within existing jobs.
A missing title falls back to the canonical title for display. Missing observations, new links,
text comparisons on fresh bodies and reattachment to a different job can change the actual total.

For rollout, apply `naukri247 migrate` before using the changed crawler. Normal board crawls
perform the repair. No separate write command is needed. The preview and rollout commands
were not run against live data.

## Verification

- Last code commit `499505a0f88577b60f76168b1357208461a388aa` passed
  [crawler run 51824721771](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51824721771).
  `gh run watch 51824721771 --interval 30 --exit-status` returned zero. All static checks,
  race-enabled tests including `TestQuillSharedApply`, benchmarks, publication and calibration
  checks and Linux amd64 and arm64 builds passed. Confirmed the SHA with `gh run view`.

- After the merge, newer pushes superseded crawler runs 51823682563 and 51823756341.
  Run 51823794093 failed setting up the careerpage board. The earlier migration-gap test
  restored the platform constraint through 027 while leaving 044 marked applied.
  `499505a` uses the existing fresh-schema test helper and runs migrations before creating
  the board. The legacy-preview subtest temporarily hides the 045 marker in the CI fixture
  to exercise the older SELECT. No production migrations or readers changed in this fix.

- Reviewed the local specs, `git grep` results for `ApplyURL(`, `apply_url_norm`, `gh_jid`,
  `ApplyNorm` and API link handling. Checked `git fetch origin main` and searched the
  implementation and history for an existing near-text matcher. Used `gofmt -w` on edited Go
  files, `git diff --check`, small commits and `git push`. No local builds, tests or database.
- Used `gh run list -b task/folded-jobs`, `gh run watch RUN_ID --interval 20 --exit-status`
  (15 seconds on the first run) and `gh run view` with numeric IDs. GitHub concurrency
  canceled crawler runs 51818449943, 51818795954, 51818932058 and 51819041583.
  The regression tests were pushed before the fix. The first run did not finish.
- Run 51819282695 failed only `TestCompanyLadderCost/ReextractBatchTrips`. The
  job log from `gh api repos/yashkumarvaibhav/naukri247/actions/jobs/160202296901/logs`
  showed three trips per warm rewrite against the existing limit of two. The follow-up
  commit removes the separate update on the rewrite path. No limits were relaxed.
- Pre-merge code commit `d7e05e38254edc02a1fbf0a04fe32255cf8df975` passed
  [crawler run 51820479443](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51820479443).
  `gh run watch 51820479443 --interval 20 --exit-status` completed. CI ran
  `go vet ./...`, `staticcheck ./...`, `gosec ./...`, `govulncheck ./...`, `go test -race ./...`,
  classifier, extraction and publication/calibration checks and CGO-disabled Linux amd64
  and arm64 builds. The log from `gh api repos/yashkumarvaibhav/naukri247/actions/jobs/160206021370/logs`
  verifies two trips including the canonical read. The store preview was exercised in CI.
  The command-line entry point was built but was not run against a real database.
- Migration commit `8d53f83` also passed
  [API run 51818932064](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51818932064),
  watched separately. Later changes did not touch the migration. Both workflows reported
  action deprecation warnings. Workflow files were left alone.

## Open questions

Only a later authorized board refresh can establish the count
restored or supply missing source dates and titles. The dry-run cannot reconstruct those
facts from a single canonical record. No production count is claimed.
