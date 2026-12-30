# Oracle office town check

## Progress

- 2026-12-30 · `task/oracle-office-check` from `c0affeb5b5ea273957c9e54a55c6e08059a8ac92`.
- Added synthetic regression tests in `crawler/internal/platform/enterprise/oracle_town_test.go` at `871aa32e7461dd2d1d002452030ab76205f41dea`.
- Verified all 7 jobs passed in GitHub Actions run `52675752038` (attempt 1). No office extraction bug reproduced in `oracle.go`; `oracle.go`, shared filters, crawl code, dates, request budgets, seeds, migrations, dependencies, and workflows remain unchanged.

## What changed

- Expanded [oracle_town_test.go](../../crawler/internal/platform/enterprise/oracle_town_test.go) with `decideOraclePlaces` (forwarding `Text`, `City`, `Region`, and `Country` into `filter.Decide`) and three test functions while preserving all seven original `TestOracleOfficeTowns` cases:
  - `TestOracleOfficeTownScenarios` (24 synthetic cases asserting raw `p.Locations` where exact and normalized `Keep`, `Reason`, `Cities`, `CountryCodes`, `WorkMode`, and `RemoteScope`):
    - Primary (`workLocation`) and additional (`otherWorkLocations`) offices, multiple entries per array.
    - Mixed countries across both office arrays, mixed countries on list (`India`/`IN` + `United States`/`US`), detail adding a foreign secondary location (`Singapore`/`SG`), conflicting primary text and country (`India`/`US`), foreign posting rejecting an `IN` office, and foreign posting with a matching foreign office named `Bangalore` (stays `Keep: false`).
    - Missing country codes on office entries (omitted key, `""`, `"   "`, `null`), missing posting country code with explicit `"India"` text (matches `IN` office, rejects missing-country office), missing posting location (office never establishes eligibility), empty posting text with `"IN"` code, blank secondary entry (`{"Name":"","CountryCode":""}`), equivalent explicit India spellings (`"in"`, `" IND "`, `"India"`, `"IND"`), and blank towns.
    - Repeated aliases and trimmed duplicates across both arrays (`Trivandrum`/` Trivandrum `/`Thiruvananthapuram`, `Bangalore`/`Bengaluru`/`bangalore`, `Cochin`/`Kochi`, `Secunderabad`/`Hyderabad`, `Greater Noida`/`Noida`), checking exact trimmed dedup on `Trivandrum` in `p.Locations` and single canonical names in `place.Cities`.
    - Existing towns and regions: list and detail both `"Bangalore, India"`, town added by detail, town on list with country-only detail, secondary town added by detail, bare `"Hyderabad"`, structured `City: "Pune"`, and structured `Region: "Karnataka"`.
    - India-only locations: absent office arrays, empty/null office arrays, and `"India"` as `TownOrCity`.
  - `TestOracleListCountry` (15 boundary cases on `OracleListCountry`: `nil`, blank, name+code, lowercase code only, name only, `IND`, repeated same country, mixed countries, conflicting text/code, named town, secondary town, `"Remote"`, structured city, structured region, blank secondary).
  - `TestOracleOfficeDetailRetryable` (HTTP 503, invalid JSON, wrong requisition ID, empty `items`): confirms `p.NeedsDetail` stays `true`, `p.DescriptionHTML` stays empty, `p.Locations` is unchanged, and a subsequent valid detail read extracts the towns and clears `p.NeedsDetail`.
- No production code changed in `oracle.go`, `crawler/internal/filter/`, or `crawler/internal/crawl/`.

## Separate catch-up findings (not modified)

Inspected `crawler/internal/crawl/run.go` and `crawler/internal/crawl/enterprise.go`; left unchanged per task scope:

1. **Failed or budget-deferred Oracle rechecks omit partial confirmation** (`crawler/internal/crawl/run.go:1219-1299`). When an unchanged legacy Oracle row (`info.Stored && !info.GeoRejected && info.ListSignature == listSignature && len(info.Locations) == 0 && enterprise.OracleListCountry(p.Locations) != ""`) takes a `recheckBudget` slot and then either hits `!opt.budget.take(b)` (lines 1254–1257) or fails `src.Detail` (lines 1292–1299), `finish` appends the ID to `waiting` and `continue`s without calling `confirmStored(p.SourceJobID, info)`. Rows past the 40-row recheck cap hit `!isRecheck` and *do* call `confirmStored` (line 1226). Failed/deferred rows are not appended to `kept`, so `@office` is not written to `ListSignature` and they remain retryable on the next crawl (`waitingFirst` orders them first). On a detail failure, `res.Truncated` is set to `true`, so nothing closes on that pass.
2. **`recheckBudget` is consumed before `detailBudget` and on empty-description legacy rows** (`crawler/internal/crawl/run.go:1222-1257`). Line 1224 calls `opt.recheck.take(b)` before line 1254 checks `opt.budget.take(b)`, so if another enterprise board on the same domain exhausts the 300-slot domain `detailBudget`, Oracle still consumes up to 40 `recheckBudget` slots for rows that immediately defer to `waiting`. Because `detailBudget` is domain-wide at 300, no further detail call on that domain can proceed in the same run anyway. Empty-description unchanged legacy Oracle rows also consume a `recheckBudget` slot (consistent with line 1219 skipping warm unchanged signatures before checking `info.DescriptionEmpty`).
3. **Budget scoping matches spec**: `recheckBudget` (`crawler/internal/crawl/enterprise.go:38-57`) caps at 40 keyed by `b.Platform + ":" + strings.ToLower(b.Domain)`; `detailBudget` (lines 18–36) caps at 300 keyed by `strings.ToLower(b.Domain)`. Two Oracle sites on one domain share both the 40 rechecks and 300 details; Oracle and another enterprise platform on one domain keep separate 40-slot recheck budgets while sharing 300 details.
4. **Crawl catch-up test coverage gap**: `TestOracleTownCatchup` (`crawler/internal/crawl/partial_test.go:89-107`) exercises 42 rows across 3 runs (`40`, `2`, `0`) with empty `Domain` and always-succeeding `Detail`. It does not exercise a failing detail on a catch-up row, `waiting` retry ordering, two Oracle sites sharing `recheckBudget` on one domain, or Oracle sharing the 300-slot `detailBudget` with another enterprise board.

## Verification

- Base SHA: `c0affeb5b5ea273957c9e54a55c6e08059a8ac92`
- Code/test SHA: `871aa32e7461dd2d1d002452030ab76205f41dea`
- GitHub Actions run: [52675752038](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52675752038) (`crawler (task)`, attempt 1, `success`, no reruns):
  - `crawler / lint` (`163017520727`): `success`
  - `crawler / store-1` (`163017520980`): `success`
  - `crawler / store-2` (`163017520941`): `success`
  - `crawler / crawl` (`163017521004`): `success`
  - `crawler / other` (`163017521150`): `success` (includes `crawler/internal/platform/enterprise`)
  - `crawler / samples` (`163017520957`): `success`
  - `crawler / build` (`163017521065`): `success`
- Commands run locally: git inspection (`git status`, `git log`, `git rev-parse`, `git ls-files`, `git grep`, `git show`, `git diff --check`), `git add`/`commit`/`push`, and `gh run list`/`watch`/`view`. No local builds, tests, live requests, private data, database access, or workflow reruns.
- To reproduce: push a change under `crawler/` on a `task/**` branch and watch its `crawler (task)` workflow run.

## Remaining gaps

- Raw `p.Locations` deduplication in `oracle.go:245-248` trims whitespace and uses exact struct equality, so case variants such as `"Bangalore"` and `"bangalore"` both remain in raw `p.Locations`; downstream `filter.Decide` deduplicates them to `"Bengaluru"`, and `store.Posting.Locations` stores `place.Cities` (not raw `p.Locations`). Left unchanged since no office extraction bug was reproduced.
- `oracleCountry` (`oracle.go:180-186`) uppercases any 2-byte trimmed value without ISO validation, so `"UK"` does not match `"GB"` / `"United Kingdom"` (conservative; does not affect India matching or eligibility).
- Employer-entered workplace words such as `"Remote"` in `TownOrCity` with `"Country":"IN"` would still pass to `filter.Decide` (affecting `WorkMode`/`RemoteScope` while keeping `Keep: true`, `Reason: "india"`, and `Cities: nil`). Left unchanged per spec.
- Live Oracle employer responses and production catch-up recovery counts remain unmeasured (synthetic fixtures only).
- The `crawler/internal/crawl` catch-up gaps above were reported only because crawl code and budgets were out of scope.
- `crawler / other` runs without `-v`, so individual subtest names are not printed in its log; the full package test suite passed under `-race`.
