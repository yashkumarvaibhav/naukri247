# 02c-23 India location eligibility

## Progress

- Branch `task/02c-23-location-eligibility` starts from `9181a832d782de4b66085eb99b1359ece9425655`.
- Parser, fixtures, and traceability are `76ab129f20240f0f04911959b84ec3fc5e13f5e6`.
- Crawler GitHub Actions passed on that SHA. The run URL is in Verification.
- This report is a later docs commit. `crawler/` is unchanged since `76ab129`.
- Offline fixtures only. No live crawl, seed edit, enrollment, merge, or production change.

## What changed

`Chattanooga, TN` was kept as India because the free-text token `tn` matched Tamil Nadu. The same path treated `ct` as Chhattisgarh and `ut` as Uttarakhand.

In free text, `TN`, `CT`, and `UT` are US postal abbreviations when that same location has no Indian city, spelled-out Indian state, India, or Bharat. The place is then recognized as the United States. It is dropped, including for an India-based company, so it does not become `location_unknown`. A remote flag on that place is foreign-only.

An explicit India signal in the same text still wins. `Chennai, TN`, `Tamil Nadu`, `Dehradun, UT`, `Uttarakhand`, `Raipur, CT`, `Chhattisgarh`, `Remote - Chennai, TN`, and `Remote - India - Chattanooga, TN` stay India-eligible. `Pune, MH` and the other short codes that are not these three postal abbreviations still match, including `AS` for Assam.

A structured country still wins over the free-text token. Country `IN` keeps `Chattanooga, TN`. Country `US` or `United States` drops it. Separate location entries stay independent: `Chattanooga, TN` plus `Bengaluru` is kept because Bengaluru is India.

`GA`, `OR`, `UK`, `ID`, `IN`, and `ME` were already left out of free-text Indian-state matching. This change does not label `GA` or `OR` as the United States.

## Shared parser

`filter.Decide` in `crawler/internal/filter/location.go` is the eligibility decision.

The regular crawl calls it on every posting (`crawl/run.go`, the posting loop) and again after a career-list detail fetch. `toLocs` copies text, city, region, country, and the remote flag into `filter.Loc`.

`crawl.Verify` uses those same filters. `verifyOne` counts an India listing with `filter.Decide`. `verifyPosting` requires `filter.Decide` before the detail fetch and again after it. The verifier does not write the database.

Workday facet selection calls the same function. `indiaValue` in `platform/workday/workday.go` accepts a facet whose descriptor is kept with reason `india`. A `Chattanooga, TN` descriptor no longer selects an India facet. `Bangalore, In` still matches the city.

## Fixtures

`TestLocationTable` and `TestAmbiguousRegionFieldsAndSeparateLocations` in `location_test.go`. These strings were written for the rule. They are not a live sample.

| Fixture | Result |
|---|---|
| `Chattanooga, TN` | drop, including an India-based company |
| City `Chattanooga`, region `TN` | drop |
| `Remote - Chattanooga, TN` | drop, including an India-based company |
| `Hartford, CT` and `Salt Lake City, UT` | drop |
| `Chennai, TN`, `Dehradun, UT`, `Raipur, CT` | keep, named city |
| `Tamil Nadu`, `Uttarakhand`, `Chhattisgarh` | keep |
| `Remote - Chennai, TN` | keep, hybrid, scope `india` |
| `Remote - India - Chattanooga, TN` | keep, remote, scope `india` |
| `Bengaluru / Chattanooga, TN` | keep |
| Separate `Chattanooga, TN` and `Bengaluru` | keep, reason `india` |
| `Chattanooga, TN` with country `IN` | keep |
| `Chattanooga, TN` with country `US` or `United States` | drop |

The older table cases stay, including `Pune, MH`, `Remote - India`, APAC, worldwide, `US-Remote`, and structured US over Bangalore.

## Verification

Tests were not run on the laptop. Crawler Actions is the run.

**Crawler passed** on `76ab129f20240f0f04911959b84ec3fc5e13f5e6`. `gh run view 47748868935` reports `success` for that SHA. The only workflow was `crawler (task)`. The job `crawler / test` completed in 5m35s: `go vet`, `staticcheck`, `gosec`, `govulncheck`, `go test -race` with PostgreSQL 18, the classifier benchmark, extraction sample, company calibration timings, and Linux amd64 and arm64 builds. [Crawler Actions run 47748868935](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47748868935). API and web workflows did not run.

## Scope

The diff is `crawler/internal/filter/location.go`, `crawler/internal/filter/location_test.go`, `docs/TRACEABILITY.md`, and this report. No connector, seed, migration, or crawl-schedule change. This round stops at the branch handoff.
