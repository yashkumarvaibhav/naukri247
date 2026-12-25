# Enterprise readers

## Progress

- 2026-12-25. Read the reference readers and supplied capture formats. Reserved 042 because both match judge and careerpage branches use 041. Added synthetic regression cases before implementation.
- Actions 51813178150 failed before implementation at the missing classic parser. Added the two readers and shared distinct-ID pagination.
- Added the shared daily cohort and per-domain detail budget. Migration 042 stores the ordered source IDs on each board. The inspector now replays GET and POST records without loading network configuration.
- Added coverage for a reversed 700-row list, page-only HTML, modern POST numbering, private peers, robots redirects, migration persistence and two complete misses. Corrected the database fixture to give each platform a distinct normalized URL.

## What changed

- Oracle Recruiting uses the public site number and host. The reader discovers the India facet, checks its echo and reads groups of 25. Secondary locations count even when the primary office is overseas. The human link and requisition use the public ID.
- SuccessFactors reads server-rendered rows or the ten-row search service. It treats the final URL component as the source ID. A labelled employer requisition can differ. A country code before a postcode still supplies the country.
- Both use the normal robots, signer, challenge and refusal handling. The enterprise transport checks the resolved peer before connect and requires the original HTTPS origin even on robots redirects. Oracle hosts share a single slot. SuccessFactors uses a per-host slot. Minimum spacing is one second.
- The shared pager counts distinct IDs before filtering. On a shortfall it retries affected offsets first, then other offsets once if necessary. Changing totals, lost Oracle selection, conflicting duplicates and malformed responses cannot establish absence. The initial pass has a safety bound of 1,000 pages.
- Scheduled runs use the Workday company slot. A complete list confirms existing IDs including those waiting on details. New and changed candidates pass the existing location and title gates before details. The first 300 detail attempts per company domain share a budget across sites and late retries. Waiting order is durable per board, with publisher order breaking ties. Separate boards for one company can compete for that budget. A failed required detail suppresses misses. A refusal aborts the board before applying it.
- Migration 042 extends the installed platform constraint and adds an empty-by-default text array. The existing crawler can continue to write its old boards. Both `origin/task/own-page-reader` and `origin/task/match-judge` contain a 041. Coordinate their numbering and apply platform migrations in order before a combined rollout.

## Operator commands

From `crawler/` on an authorized machine with the commands installed, replay a single saved directory without credentials or network access.

```sh
naukri247-inspect oracle --folder "$ORACLE_CAPTURE"
naukri247-inspect successfactors --folder "$SF_CAPTURE"
```

Standard output has one JSON object per distinct observed list row including foreign matches, with `india` and list `complete` flags. Standard error has the list receipt, even for an empty list. `NeedsDetail` and `details_missing` distinguish missing or unusable details from missing pages. The inspector reads indexed files under the supplied root only. It does not create a client.

For a separately authorized online verification, use `naukri247 seeds verify --seed "$SEEDS" --count-tech`. The seed token is a bare lower-case DNS host. Set site only for Oracle. Verification reports a capped sample as incomplete. Verification has no stored crawl history.

## Verification

- Used read-only file inspection, Git branch and migration inspection, `gofmt -w` on edited Go files, `git diff --check`, small commits and `git push`. No local build or test, live job request, live database, or capture upload. Inspected the supplied examples as text. The actual inspector runs in CI against synthetic inputs only.
- The first test-only push was superseded. Run 51813178150 reported the missing parser. Superseded run 51813917184 reported Staticcheck ST1012. Renamed the error variables.
- Last code commit `a5186b66a0b6702724d386b311852474e8a79a35`. Watched with `gh run watch 51814388099 --interval 30 --exit-status`. Read the failed job via `gh api repos/yashkumarvaibhav/naukri247/actions/jobs/160186670962/logs`. [Crawler run 51814388099](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51814388099) passed `go vet ./...`, `staticcheck ./...`, `gosec ./...` and `govulncheck ./...`. In `go test -race ./...` the enterprise, crawl and HTTP packages passed. Only the store package failed. No new test failed. The workflow skipped subsequent benchmarks and both architecture builds.

## Open issues

The existing `crawler/internal/store/extraction_migrate_test.go:12` pins the exact migration list through 040. The three failing comparisons are at lines 41, 158 and 212 in `TestFreshExtractionMigration`, `TestUpgradeFrom003PreservesRows` and `TestMigrationFillsPlatformGapAfter016`. Each observed the expected list plus 042. Existing tests were left untouched as requested. A green run requires approval to append `,042` to the shared expectation. No migration was hidden or renumbered to satisfy the old expectation.

Detail ordering is per board with a shared company limit. Redirects stay on the exact seed host, including for robots. No employer was enrolled. Real saved files were inspected read-only and were never committed or run through the binary on the laptop.
