# SuccessFactors sitemap & changing totals

## Progress

### 2026-12-26 follow-up on the signed file crawl

Last code commit `01b2a62db62a5fb196f4fb0437fb46201e938c7a` passed [crawler task #406, run 51865320645](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51865320645). Watched with `gh run watch 51865320645 --interval 30 --exit-status` and verified the SHA with `gh run view 51865320645 --json headSha,conclusion,number,url`. Vet, staticcheck, gosec, govulncheck, `go test -race ./...`, classifier benchmark, extraction sample, publication preview and company calibration, and both Linux builds passed.

The original implementation notes below describe the earlier branch. This follow-up supersedes the rules about redirects, place fallback, empty pages and queue order.

- `crawler/internal/platform/enterprise/source.go:127` and `sf_detail.go:14–86` use the final same-origin job path as the applicant link. For a changed number, require the page title to agree with the original slug after removing a known Indian city prefix, state and PIN suffixes and punctuation. Keep C++ and C# distinct. The page requisition wins, with the forwarded number as fallback. The public ID, list signature and normalized deduplication URL stay tied to the list (`crawler/internal/crawl/convert.go:219`).
- `sf_detail.go:40–56` uses a known city prefix only when no place was extracted from the sitemap job page. `crawler/internal/filter/location.go:604` exposes the existing alias lookup. A mismatch or an unreadable shell remains present and waits. A 404, 410, non-job redirect or unavailable notice counts as a miss.
- `sitemap.go:139–164,312–358` preserves the geographic list groups and records file position. `crawler/internal/crawl/enterprise.go:65` and `run.go:894,1636` schedule sure tech first, including eligible placeless titles. Waiting IDs take precedence within their group, followed by new arrivals in file order. The existing recheck and 300-read budgets remain.
- `sf_read.go:17–56`, `successfactors.go:20–54`, `source.go:161–290` and `sitemap.go:171–221` retry list transport failures once. A missing subsequent page or sitemap child leaves the available rows usable and blocks expiry. The initial search response and root sitemap remain necessary to determine what to read. Refusals, challenges and rate limits propagate.
- `crawler/internal/crawl/run.go:1115–1144,1355–1363,1392–1396` queues an unreadable job without marking the list incomplete and reports safe labels such as `detail_issue=timeout`, `list_issue=connection` and `too_large`. The shared HTTP size error retains its previous text. Verification continues past unreadable SF details but records an incomplete sample.
- Read-only inspection covered saved BASF, Worldline and Indegene markup and original URLs. No company requests, local tests, migration, deployment, PR or merge. The saved files were neither edited nor committed. No rerun of the signed 22-company crawl. The run-wide deadline is unchanged.

#### Regression evidence

- Test-only `f4940be` stopped at staticcheck in [51863011759](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51863011759) because of numeric redirect constants. With named constants, `ed1baa0` failed [51863346166](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51863346166) in exactly `TestSFForwardQueue` (zero stored, mismatch absent and list truncated), `TestSFQueue700` (queue started at 297) and `TestSFListTransport` (one attempt, two rows).
- Implementation commits were `2197c05` and `dca2c3c`. In `f08ae7a`, the one existing assertion directly covering the new different-title rule changed in `TestSFSitemapGonePageTwoMisses` (`crawler/internal/crawl/sf_sitemap_test.go:345–364`). It now requires 402 to remain open with no misses and to wait. The same fixture still expires 401, 403 and 405. All unrelated tests are unchanged.
- [51864272098](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51864272098) failed only the existing raw-list ordering assertion in `TestSitemapAddressTriageChinesePostcodeAndBrand`. Commit `01b2a62` moved prioritization to detail scheduling and mixed placeless and India-cued sure titles into the 700-address queue test.
- Reproduce using the crawler task workflow on the code commit. The new fixtures use invented jobs and loopback servers, including a handler that waits for request cancellation. The 700-address test checks the entire 400-ID queue after the first 300 reads.

### Original implementation

- 2026-12-26. Removed `POST /services/recruiting/v1/jobs` completely and replaced the newer-layout fallback with `GET https://<host>/sitemap.xml` (plus sitemap index support) when `/search/?q=&locationsearch=India` shows no jobs of its own. Updated `pages()` to continue with the newest total and keep the newer row when list text changes. Added no DB migration (046 remains latest).
- Test-first commit `8f19a62` failed as expected in [crawler run 51852624049](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51852624049).
- Last code commit `2408524908cecd618fd4ac58d69ef8ba4a8e5df3` passed [crawler run 51856221165](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51856221165) (watched with `gh run watch 51856221165 --interval 30 --exit-status`): `go vet ./...`, `staticcheck ./...`, `gosec ./...`, `govulncheck ./...`, `go test -race ./...`, classifier benchmark, extraction sample, publication preview, company calibration, and `linux/amd64` + `linux/arm64` builds all passed.

## What changed

- **Remove `/services/recruiting/v1/jobs` & add sitemap reader:**
  - `crawler/internal/platform/enterprise/successfactors.go`: removed `POST /services/recruiting/v1/jobs` and `modern()`, falling back to `successFactorsSitemap` when `/search/` shows no jobs (`L20-L50`). Extended `htmlDetail` (`L300-L540`) and `date()` (`L85-L92`) to extract title, places, date (`1/2/06` included), requisition number, department, employment, workplace, and description strictly from the page (supporting schema.org, `joblayouttoken-label`, `data-careersite-propertyid`, and RMK `aTokenConfig` token lists) and to return `ErrJobGone` on unavailable notices or empty/non-job pages (`L267-L295`, `L416-L448`).
  - `crawler/internal/platform/enterprise/sitemap.go`: implemented `successFactorsSitemap`, XML parser (`urlset` and `sitemapindex` up to 10 same-host files, 20 MB/file, 50,000 addresses), seed-host URL validation (`/job/<slug>/<number>/` and `/<brand>/job/...`), India-cue + title-step triage (`Tier 1`) vs placeless sure-tech (`Tier 2`), Chinese 6-digit postcode exclusion vs Indian state+PIN matching, and >50%-drop / empty sitemap detection (`L17-L445`).
  - `crawler/internal/filter/location.go`: exported `HasIndiaCity` and `HasIndiaStateName` reusing the existing place list (`L800-L808`).
  - `crawler/internal/httpclient/client.go`, `enterprise.go`, `transport.go`: added `FinalURL` on `Response` (`client.go:138,552`), `WithEnterpriseLoopback` (`enterprise.go:12`), and configurable `EnterpriseGap` defaulting to 1s (`client.go:110,275`, `transport.go:311`).
  - `crawler/internal/platform/enterprise/source.go`: added `ErrJobGone` (`L34`), 404/410 and redirect-away detection on SuccessFactors job URLs before `BaseURL` rewrite (`L49-L111`), and branded `/<brand>/job/` validation in `detail()` (`L153`).
  - `crawler/internal/platform/enterprise/inspect.go`: updated `captureKey` for branded job paths (`L31`) and routed `Inspect` to `successFactorsSitemap` when `index.json` captures `/sitemap.xml` without `/search/` (`L101-L106`).
  - `crawler/internal/platform/types.go`: added `Board.PrevSitemapCount`, `Posting.SitemapPlaceless`, `Result.SitemapCount`, and `Result.PresentIDs` (`L163-L320`).
  - `crawler/internal/store/store.go`: added `SourceInfo.Missed` reading `s.missed_runs` (`L255,279,306`) without any migration.
  - `crawler/internal/crawl/enterprise.go`, `run.go`, `admission.go`: added per-company 40-job `recheckBudget` (`enterprise.go:39-57`), kept Tier 2 placeless postings strictly after Tier 1 in `waitingFirst` (`enterprise.go:65-75`), prioritized `Missed > 0` then longest-unchecked (`@<unixNano>` in `list_signature`) stored open jobs (`run.go:755-780`, `L902-L953`), omitted `ErrJobGone` jobs from `PresentSourceIDs` so two misses close them (`run.go:1098-1101`), preserved `sf-sitemap-count:<N>` in `workday_excluded` (`run.go:1224-1236`), and supported pre-detail empty sitemap rows in `verifyPosting` (`run.go:1645-1665`) and `countSample` (`admission.go:169-227`).
- **Changing total & changed row in `pages()`:**
  - `crawler/internal/platform/enterprise/source.go`: updated `pages()` (`L172-L293`) to adopt the newest declared total, keep the newer row when a duplicate ID has a changed `ListSignature`, fetch any newly added pages when `n` grows during repair, and mark the list complete only when `n <= limit`, no page is missing, and `len(seen) == total` (plus `lastConfirmed` for `pagesOnly`).

## Existing tests modified/removed

Only tests expecting `/services/recruiting/v1/jobs` (`modern`) or the old error on a changed total were changed:
1. `TestModernRefusal` (`crawler/internal/platform/enterprise/enterprise_test.go`): removed (tested `POST /services/recruiting/v1/jobs` refusal).
2. `TestSuccessFactorsPaging` (`crawler/internal/platform/enterprise/enterprise_test.go:61-82`): removed the `jsonLayout == true` (`/services/recruiting/v1/jobs`) subcase; classic `/search/` subcase unchanged.
3. `TestModernPlaces` (`crawler/internal/platform/enterprise/successfactors_test.go:45-64`): switched from `modern(...)` to calling `modernPlaces(...)` directly (still used by `ripple.go`).
4. `TestModernDateFallback` (`crawler/internal/platform/enterprise/successfactors_test.go:65-85`): switched from `modern(...)` to constructing `platform.Posting` directly to keep `htmlDetail` date-fallback coverage.
5. `TestRipplePages` (`crawler/internal/platform/enterprise/small_test.go:17-62`): updated `mode == "changed"` to hold the increased total (`1439`) with `1438` rows and assert `err == nil && r.Truncated` instead of an error (and allowed repair-pass page numbers).

## Careful choices made (no migration)

- **No DB migration 047:** Stored previous sitemap address count as `sf-sitemap-count:<N>` in `jobs.boards.workday_excluded` (outside sha256 hex signatures) and per-job page-check timestamp as `@<unixNano>` on `jobs.job_sources.list_signature` (stripped by `baseSig()` during comparisons, keeping `ListExcluded` un-stamped). This avoids altering `jobs` schema or `crawlerMigrationVersions`.
- **Recheck priority:** Within the 40-per-run stored open job check, jobs with `missed_runs > 0` go ahead of `missed_runs == 0`, then sorted oldest-checked first so a pending miss on a >40-job board closes in two consecutive runs rather than waiting a full cycle.
- **Chinese 6-digit postcodes:** Accepted 6-digit postcodes as India cues only when paired with a 2-letter Indian state code whose postal zone first digit (`1`–`8`) matches the PIN, and without foreign city/country names in the slug.

## How to run

```sh
naukri247-inspect successfactors --folder /path/to/capture
naukri247 seeds verify --seed data/seed_boards.csv --platform successfactors --count-tech
```

All CI checks ran on GitHub Actions against synthetic fixtures only; no builds, tests, or live requests ran on the laptop.

## Open questions

- The signed run did not capture enough detail to identify the original Alstom failure. Whether BASF finishes within the overall run deadline remains unmeasured. Synthetic tests cover individual slow or broken responses.
- The follow-up request changes the older page-only and placeless-last wording in `docs/SPEC.md:341–345`. This report documents the requested behavior. The spec itself was left unchanged.
