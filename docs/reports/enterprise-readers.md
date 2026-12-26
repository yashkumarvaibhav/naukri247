# Enterprise readers

## Progress

- 2026-12-26. Added [SuccessFactors RSS](#successfactors-rss) on `task/sf-feed` for boards that publish complete jobs at the sitemap address.

- 2026-12-26. Added [title-only sitemaps and Phenom prefixes](#title-only-sitemaps-and-phenom-prefixes) on `task/small-gaps-1`.

- 2026-12-26. The [SuccessFactors layout changes](#successfactors-locales-and-unlabelled-places) cover numeric forwards, missing location labels and regional posting dates on `task/sf-layout`.

- 2026-12-26. Added the Oracle country fallback and synthetic reader and store regressions. See [Oracle country fallback](#oracle-country-fallback).

- 2026-12-26. Oracle now falls back to `ShortDescriptionStr` only when all three external sections are blank. It drops sentences containing bracketed placeholders and ignores corporate and internal text. A matching Oracle detail can be empty. SuccessFactors requires a matching page title and public ID for an empty detail, using the canonical job link when available and otherwise a page ID. The normal title rules decide eligibility. Both kept and filtered results reuse unchanged list signatures, so empty text neither delays closure after two complete misses nor invalidates `--count-tech`. Synthetic parser, crawl, count and PostgreSQL tests cover these paths separately. No live requests. Before the fix, [run 51829550557](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51829550557) failed the Oracle text, SuccessFactors identity and count regressions. Code commit `2b00b99b71ad1c22b186ee23cfa2560ef38004b2` passed [run 51830604079](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51830604079), including `go test -race ./...` and both Linux builds. Watched both runs with `gh run watch <run-id> --interval 30 --exit-status`.

- Original reader commit `3b8cd6c817220640d2e3bc5214cb6c2fe65d0674` passed [crawler run 51816466396](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51816466396). Watched with `gh run watch 51816466396 --interval 30 --exit-status`. All lint and security checks, race-enabled tests, classifier and extraction samples, publication preview, company calibration and Linux amd64 and arm64 builds passed.

- Follow-up. Added variable-width HTML paging, normalized modern Indian locations, and filled missing start dates from the detail page. Added 042 to the expected migration list with owner approval. The previous 040 expectation conflict is resolved.

- 2026-12-25. Read the reference readers and supplied capture formats. Reserved 042 because both match judge and careerpage branches use 041. Added synthetic regression cases before implementation.
- Actions 51813178150 failed before implementation at the missing classic parser. Added the two readers and shared distinct-ID pagination.
- Added the shared daily cohort and per-domain detail budget. Migration 042 stores the ordered source IDs on each board. The inspector now replays GET and POST records without loading network configuration.
- Added coverage for a reversed 700-row list, page-only HTML, modern POST numbering, private peers, robots redirects, migration persistence and two complete misses. Corrected the database fixture to give each platform a distinct normalized URL.

## SuccessFactors RSS

The search fallback checks the XML root at `/sitemap.xml`. The HTTP client passes the successful response stream, including gzip decoding, to the reader. Offline inspection opens the indexed file directly. RSS has a 25 MiB decoded limit. URL sets and indexes retain their 20 MiB limit. Index children still use the existing same-host reader.

The reader decodes one item at a time. It counts distinct public path numbers worldwide so the previous sitemap count stays comparable across formats. It discards foreign descriptions and keeps only Indian postings. The country is the last comma-separated field before an optional postcode. The reader removes only the matching place suffix, unescapes HTML once and leaves the posting date blank. Neither the GUID nor the Google ID overrides the link. The cleaned path, title, place and HTML determine the signature. A switch can refresh an existing row once. Identical repeats only confirm presence. RSS bypasses both the detail queue and stored page rechecks.

A valid foreign-only feed can have zero Indian results. An empty feed, invalid item, conflicting signature for one number, malformed XML, trailing document, oversize response or drop below half the previous count cannot establish absence. Exactly half is accepted.

- `TestSFFeed` checks Indian locations with and without a state, both Indiana spellings, Germany, parentheses, tracking, differing IDs, description decoding, signature changes and completeness. `TestSFFeedLimit` checks the exact cap and one byte over. `TestSFFeedInspect` exercises `naukri247-inspect successfactors` through the folder reader without detail files.
- `TestSFFeedSwitch` exercises `seeds verify --count-tech` through Verify and replays gzip responses with a loopback server and in-memory store. It checks one stored source, no feed detail calls, zero posting writes on repeat, one text update and no misses on two malformed reads.
- Tests first at `b0c55b9`. [Run 51897156557](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51897156557) failed all four tests. The reader and inspector rejected RSS, verification marked the board dead and the size check rejected 25 MiB. The streaming push superseded run 51898082685 on `eba5084`.
- Vet caught a missing HTTP client import in run 51898087349 and a leftover reader import in run 51898349049. Last code commit `ce45fea7c1398b30eacf0f567ee11f92ff6050b9` passed [crawler run 51898558982](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51898558982). Vet, Staticcheck, gosec, govulncheck, `go test -race ./...`, classifier benchmark, extraction sample, publication preview, company calibration and both Linux builds (amd64 and arm64) passed. No open implementation questions. Live counts remain unverified.
- Reproduce by pushing the crawler changes on the task branch. Used `gofmt -w` on edited Go files, `git diff --check`, `git push origin task/sf-feed`, `gh run list -b task/sf-feed`, `gh run watch 51897156557 --interval 30 --exit-status`, `gh api repos/yashkumarvaibhav/naukri247/actions/jobs/160451887870/logs` `gh run watch 51898087349 --interval 30 --exit-status`, `gh run watch 51898349049 --interval 30 --exit-status` and `gh run watch 51898558982 --interval 30 --exit-status`. Only invented fixtures went to Actions. The two supplied captures were read locally as text. No local tests or builds, live employer requests, live database access or deployment.

## Title-only sitemaps and Phenom prefixes

SuccessFactors counts all distinct valid job IDs across the sitemap, including skipped jobs. With at least 200 IDs and fewer than 1% carrying an existing place cue, it adds a final group for unclear titles without a place. The place check includes names, codes and postal or numeric cues anywhere the reader already recognizes them. The title classifier can defer business occupations, so this group also excludes hunter and recruiting titles. A saved ID wins over new arrivals only within its priority. Clear technical titles still come first, followed by unclear Indian titles. The per-company 300 attempts, presence, rechecks, closure and incomplete rules are unchanged.

The read-only XML tally used decoded title frequencies and the source rules. Of 13,637 distinct IDs, 2,837 were clear technical, zero were unclear with an India cue and 10,238 were new last-priority candidates. The 562 skips comprised 86 place cues (48 named places and 38 additional numeric or postal matches), 419 title exclusions and 57 further business titles. These are estimates of queue membership. A numeric suffix can be a product version. Only job pages can confirm eligibility. The capture was never run through the crawler or uploaded.

Phenom accepts up to two ASCII alphanumeric or hyphen segments before the locale. The existing pager retains the entire list path and India filter. Detail links and requests now replace the final list segment with `job/<id>`. Canonical identity uses the final job route even when a prefix contains `job`. The supplied list and its index were read as text only.

- `TestSitemapTitleOnly` checks order, skipped IDs, presence, 300 entries with zero or 60 foreign cities, 20 and 199 entries, and one versus two city matches at 200. `TestSFSitemapTitleOnlyWaiting` uses the reader, queue and budget over two simulated days with stored signatures. `TestPublicEmbeddedListAndJobPosting` exercises page two and details with zero, one and two prefix segments. `TestPhenomInvalidPrefix` and `TestPhenomJobPrefixCanonical` cover refusals and identity.
- Tests first, `82ab265`. [Run 51894726273](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51894726273) returned two of six expected IDs, no day-one waiting IDs and rejected both prefixed lists. The SuccessFactors push superseded Phenom run 51895563556 on `ca42179`.
- Last code commit `064bf48127f6d12cf3362adfb34983a03d0aacd7` passed [crawler run 51895573741](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51895573741). Vet, Staticcheck, gosec, govulncheck, `go test -race ./...`, classifier benchmark, extraction sample, publication preview, company calibration and Linux amd64 and arm64 builds passed. No open implementation questions.
- To reproduce, push a crawler change on the task branch and watch the numbered crawler run. Used `gofmt -w` on edited Go files, `git diff --check`, `git push`, `gh run list`, `gh run watch 51894726273 --interval 30 --exit-status`, `gh api repos/yashkumarvaibhav/naukri247/actions/jobs/160444111614/logs` and `gh run watch 51895573741 --interval 30 --exit-status`. Only invented fixtures went to Actions. No local builds or tests, live employer requests, live database, seed edits or deployment.

## SuccessFactors locales and unlabelled places

- `f1330c1` shares the numeric ID rule between list rows and job paths. Only a complete numeric segment followed by `-ll_CC` loses its suffix. A changed number still requires the original title check. The original source ID and the localized apply path survive.
- `30a29ec` reads plain layout tokens only between a page title and a description, after the existing location sources. Exact filter lookups reuse the country and Indian state tables without changing filter decisions. The reader combines a country and a recognized city pair into one location. `Others` leaves the city blank. Foreign city and US state recognition uses a limited vocabulary, so an unrecognized pair leaves a known country alone.
- `f84de72` tries both numeric slash orders on SuccessFactors pages. If both give different valid dates, a regional language on the field or its ancestors takes precedence over the job address. The canonical link can supply a missing address locale. Unknown date order leaves the date empty. The old sitemap fixture for `12/2/26` now states `en-US` explicitly to preserve its expected result. A separate test checks that the same value without a locale stays empty.
- Test-only commit `ddd8a09` failed [run 51889259896](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51889259896) in `TestSFLocalizedForward`, `TestSFLayoutPlaces` and `TestSFLayoutDate`. The date push superseded intermediate run 51890187165.
- Last code commit `f84de72fe0e7be3e4e1e55eea67dceae7a651d63` passed [crawler run 51890200637](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51890200637). Vet, staticcheck, gosec, govulncheck, `go test -race ./...`, classifier benchmark, extraction sample, publication preview, company calibration and Linux amd64 and arm64 builds all passed.
- To repeat the checks, push the code on a task branch and watch the numbered crawler run. Used `gofmt -w` on edited Go files, `git diff --check`, `git push`, `gh run list`, `gh run watch 51889259896 --interval 30 --exit-status`, `gh api repos/yashkumarvaibhav/naukri247/actions/jobs/160426582339/logs` and `gh run watch 51890200637 --interval 30 --exit-status`. Only invented fixtures went to Actions. The supplied files were inspected as text only. No local builds or tests, live employer requests or live database access. Live recovery counts remain unmeasured.

## What changed

- Oracle Recruiting uses the public site number and host. When India appears in the locations facet, the reader checks its echo and reads groups of 25. Otherwise it checks countries across the full site within the limits below. Secondary locations count even when the primary office is overseas. The human link and requisition use the public ID.
- SuccessFactors reads server-rendered rows or the ten-row search service. It treats the final URL component as the source ID. A labelled employer requisition can differ. A country code before a postcode still supplies the country.
- Both use the normal robots, signer, challenge and refusal handling. The enterprise transport checks the resolved peer before connect and requires the original HTTPS origin even on robots redirects. Oracle hosts share a single slot. SuccessFactors uses a per-host slot. Minimum spacing is one second.
- The shared pager counts distinct IDs before filtering. On a shortfall it retries affected offsets first, then other offsets once if necessary. Changing totals, lost Oracle selection, conflicting duplicates and malformed responses cannot establish absence. The initial pass has a safety bound of 1,000 pages.
- Scheduled runs use the Workday company slot. A complete list confirms existing IDs including those waiting on details. New and changed candidates pass the existing location and title gates before details. The first 300 detail attempts per company domain share a budget across sites and late retries. Waiting order is durable per board, with publisher order breaking ties. Separate boards for one company can compete for that budget. A failed required detail suppresses misses. A refusal aborts the board before applying it.
- Migration 042 extends the installed platform constraint and adds an empty-by-default text array. The existing crawler can continue to write its old boards. Both `origin/task/own-page-reader` and `origin/task/match-judge` contain a 041. Coordinate their numbering and apply platform migrations in order before a combined rollout.

## Oracle country fallback

The facet can omit smaller locations. With a valid facet and no India entry, zero site jobs confirms an empty list. Above 5,000 the reader stops after discovery and marks the result incomplete. Otherwise it uses the saved request shape with `limit=200`, secondary locations and posting date order, omitting the facet list and selection. The board page cap still applies.

The existing pager checks all IDs, including foreign jobs, and retries gaps. The site count must stay equal to the discovery count. A failed page, missing country or secondary location data, unresolved gap or cap leaves the Indian count unknown and cannot establish absence. A complete scan counts each job with a primary or secondary `IN` once. Both paths use the same posting conversion and preserve all places, the public link and the list signature.

- Inspected only the two supplied capture sets as read-only JSON. The full lists contained 747 distinct IDs with three Indian matches and 274 distinct IDs with none. No capture data or employer fixtures were added. No live requests, live database, local builds or local tests.
- `TestOracleCountry` covers three pages, secondary and final-page matches, zero matches, zero jobs, 5,001 jobs, the verification cap, changing totals, failure, ambiguous data and repaired and persistent duplicates. `TestOracleUnknownFacet` checks missing or null facets and a missing site count. `TestOracleCountrySwitch` replays invented responses through the offline inspector and applies the results to CI PostgreSQL. It checks both transitions for identical postings, two distinct jobs, no new copies, no misses and no expirations.
- Formatted edited Go files with `gofmt -w`, checked whitespace with `git diff --check` and pushed each commit with Git. To repeat the suite, push a crawler change to the task branch and watch the numbered crawler run.
- Tests first, `bdb592f`. Ran `gh run watch 51886139252 --interval 30 --exit-status` and inspected `gh api repos/yashkumarvaibhav/naukri247/actions/jobs/160416651027/logs`. [Run 51886139252](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51886139252) failed all three new tests. The three-page case made only the discovery request and the first store pass saw zero jobs.
- Last code commit `f78feda8242d1be1e9951e5f61cb219fa6e97495`. Ran `gh run watch 51886955220 --interval 30 --exit-status`. [Run 51886955220](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51886955220) passed vet, Staticcheck, gosec, govulncheck, `go test -race ./...`, classifier and extraction checks, publication preview, company calibration and Linux amd64 and arm64 builds. No open questions for this change.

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
- Earlier code commit `a5186b66a0b6702724d386b311852474e8a79a35`. Watched with `gh run watch 51814388099 --interval 30 --exit-status`. Read the failed job via `gh api repos/yashkumarvaibhav/naukri247/actions/jobs/160186670962/logs`. [Crawler run 51814388099](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51814388099) passed `go vet ./...`, `staticcheck ./...`, `gosec ./...` and `govulncheck ./...`. In `go test -race ./...` the enterprise, crawl and HTTP packages passed. Only the store package failed. No new test failed. The workflow skipped subsequent benchmarks and both architecture builds.

- The owner approved the change to `crawler/internal/store/extraction_migrate_test.go:12`. Commit `7f485e4` appends only `,042` to the shared expected list. Migration 042 itself is unchanged.
- The earlier migration push also triggered [API run 51813178111](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51813178111) on `80461da`. Its mobile sign-in waiting test failed at `browser/waiting.spec.ts:127`. No API, website or workflow files changed.

## Follow-up coverage

- `TestClassicPageWidths` covers 7, 10 and 40 rows, short final pages, page-only counts and an extra first-page table. The original 25-row regression remains.
- `TestModernPlaces` covers foreign and Indian places on the same job, HTML breaks, postcodes, state-only locations, Karnataka, Maharashtra, Delhi, Telangana and Tamil Nadu.
- `TestModernDateFallback` covers the visible date field, microdata, JobPosting JSON-LD, list precedence and an absent date in both sources.

## Open issues

The owner will reconcile parallel migration numbers at merge. Ordering is per board with a shared company limit. Redirects stay on the exact seed host, including for robots. No employer was enrolled. Real saved files were inspected read-only and were never committed or run through the binary on the laptop.
