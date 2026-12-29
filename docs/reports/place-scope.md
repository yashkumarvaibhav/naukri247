# Place scope · 2026-12-27

## Progress

2026-12-30: Test-first commit `779d8378` was pushed to `task/place-scope-fusion`.
CI run [52635838985](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52635838985)
failed in `crawler / other` (job `162885244694`), `Remaining tests`. Diagnostics confirmed
that structured slash fields and restrictions were lost, `TestStateContext` accepted
`Remote - TS/SCI clearance required`, and `TestTownStateContext` accepted
`Example Town, MH; Germany` and `Canada | Example Town, KA`.

Final code SHA `fe31da207fb6b9d28f5354fb9a7bd3c47a297c71` passed all six required crawler
jobs in [run 52637370966](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52637370966):
`crawler / build`, `crawl`, `lint`, `other`, `samples`, and `store`. Intermediate runs
`52636632466` and `52637145939` were cancelled by later pushes, not failures. RulesVersion
remains 7.

## Place-text fusion · 2026-12-30

The failing run showed that place splitting dropped `Country`, `City`, and `Region`, and
treated number fractions, N/A, Remote/Hybrid and TS/SCI as alternatives. Alternatives now
retain structured fields and are split only when every side is a recognized place or work
scope. A recognized foreign country prevents a weaker unlisted-town/state suffix from
establishing India. Whole-text restrictions constrain any worldwide/APAC scope found among
the alternatives; a foreign office by itself does not.

`TestPlaceScopeMainComparison` uses made-up text, structured fields and employer-country
combinations. Its `mainKeep` column records the expected result from main `b040d921`; its
`wantKeep`/`wantScope` columns assert this branch. Intended main-to-branch differences:

| Made-up case(s) | Main `b040d921` | This branch |
|---|---|---|
| `Canada \| Example Town, KA` | keep | drop; weak suffix is not India evidence with a foreign country present |
| `Excluding India; Global`; `Remote worldwide; excluding India`; `Remote worldwide except India` | keep | drop; India exclusions constrain worldwide scope |
| `Anywhere in Latin America`; `Anywhere in France, Belgium, Spain`; `Anywhere in UK` | keep | drop; a worldwide token does not override a country/region limit |
| `Remote anywhere, Zorvia`; `Anywhere within Southeast Asia`; `Anywhere in East Asia`; `Worldwide - Europe only` | keep | drop; an unknown qualifier and narrower regions do not become worldwide/APAC |
| `Remote - Global Business Park`; `Remote - 42 Global Street`; `Remote - World Plaza`; `Remote - Worldview Tower`; `Remote - World Trade Park, Paris` | keep | drop; scope words inside office/street/place names are not worldwide scope |
| Indian-employer `Guadalajara` / `Cupertino`; `Remote` beside `London`, `Guadalajara` or `Cupertino` | keep | drop; recognized foreign locations block employer fallback |
| `Remote / London`; `Remote / Guadalajara`; `Remote / Cupertino` at an Indian employer | keep | drop; a bare remote label does not override a foreign office |

Comparison rows which remain unchanged include structured-country precedence, the Indian
city alternative beside foreign text, worldwide/APAC alternatives beside separate foreign
offices, both global/anywhere orders, `US only`, foreign-only/Europe remote rejection, and
home-based/repeated worldwide wording. Existing Mexico/US-town and unknown-Indian-town tests
remain intact. RulesVersion stays at 7. The own-page stored-list trace below remains valid:
this change is confined to the filter and does not change its inputs or crawl flow.

## Current verification

- `gofmt -w crawler/internal/filter/location.go crawler/internal/filter/place_scope_test.go`
- `git diff --check`
- No local builds or tests were run. GitHub Actions run `52637370966` passed all six jobs
  listed above on the final code SHA `fe31da207fb6b9d28f5354fb9a7bd3c47a297c71`.
- The report's own-page trace was not changed; filter inputs and the crawl/detail flow are
  unchanged. No open issues.

## Decision

Interpret “anywhere” with its qualifier. Match a complete unrestricted work location for
worldwide scope, including home-based wording, repeated global/anywhere tokens, and a
remote-work suffix. Split `/;|` alternatives so one worldwide or Indian place can keep the
posting beside a foreign office without treating a building name as worldwide. A bare
remote marker beside a recognised foreign office does not use the Indian employer fallback.
Normalise hyphens, spaces and letter case before the foreign-place vocabulary. Reject known
foreign places before the Indian employer fallback. Keep unrecognised locations at Indian
employers flagged unknown. Resolve shared names against their own country's evidence.
Test each eligible alternative alongside a foreign onsite location in both orders. The
foreign vocabulary is finite and supplies no inferred country codes for cities.

## Stored listings

RulesVersion advances once from 6 to 7 on this review fix (earlier place-scope work used 5→6).
In `crawler/internal/crawl/run.go`, the version comparison near line 734 suppresses the
previous ETag on refresh. The list loop near line 1055 calls postingPlace before detail
selection. A rejected stored source goes through remember and
`crawler/internal/crawl/convert.go:107` (scopeUpdate replaces geography).
The filter performs no I/O. Existing list and detail budgets still apply.

### Own-page unchanged listing (code-path review)

In `crawl/run.go:824–842`, `ownPage.Known` clears the list row's places when the stored
list signature matches, then rebuilds `p.Locations` from derived fields only:
`Remote ` + `SourceInfo.RemoteScope`, each string in `SourceInfo.Locations` (canonical
cities), and each `SourceInfo.CountryCodes` entry. `Workplace` is restored from
`WorkMode`. No title change.

Still available for that re-check: derived remote scope, canonical cities, country codes,
and work mode from `KnownSources`. The crawl also writes joined list place text into
`jobs.job_sources.raw_location` via `ApplyInput.RawLocations` (`run.go` ~1040–1046,
`store/apply.go`), including rejected rows.

Lost on the unchanged own-page path: the original list wording (for example
“Anywhere in UK”, a building name, or a slash-separated foreign office).
`KnownSources` does not load `raw_location`, and `ownPage.Known` discards the fresh list
`Locations` before CR-5 runs. A stored “Remote worldwide” alone cannot reveal that
restriction.

Smallest safe follow-up outside the filter (not done here): load `raw_location` into
`SourceInfo` in `KnownSources`, and in `ownPage.Known` prefer that original text (or the
untouched list `Locations`) when re-running CR-5, while still merging any detail-only
Indian cities/country codes that the list never carried. If a row has no raw text and the
list was already overwritten, the filter cannot recover the restriction. No live job,
database, or production verification.

## Verification

Use the crawler (task) push workflow. In CI, `cd crawler && go test -race ./...`
includes TestPlaceScope and TestLocationTable. The workflow also checks lint,
vulnerabilities, benchmarks and both Linux builds. Locally used git fetch, status,
rev-parse, diff, grep, file inspection, gofmt, git commit and push, gh run list/view
and numbered gh run watch. No local build or test.

### Actions results

| Commit | Command | Result |
|---|---|---|
| 8d8617f | `gh run watch 52060720139 --interval 20 --exit-status` | Tests-only change failed at test |
| f044609 | `gh run watch 52061709519 --interval 30 --exit-status` | Failed at test |
| 6783324 | `gh run watch 52062781911 --interval 30 --exit-status` | Failed at test |
| 06e754c2 | `gh run watch 52632975498 --interval 25 --exit-status` | Review regressions failed at `crawler / other` |

Static review after the first implementation found a remote address could fall back
to employer location when the building name contained a compound word. Commit
`6783324` blocks that fallback.

## Repeated structured place labels

The reported failure in 52062781911 was TestLocaleFeedMapsFieldsAndRemoteFlag
(teamtailor_test.go:134). A location with Worldwide in both Text and City became
“worldwide worldwide”, which failed the whole-statement check. After merging
origin/main at 1beb395 (merge 60a202d), c4cacdd trims and lowercases each field,
then joins distinct nonempty fields. A different city or region remains a qualifier.
Structured country precedence is unchanged. TestRepeatedWorldwidePlace covers the
duplicate label with a remote flag. No reader or existing test changed.

Reader inspection under `crawler/internal/platform/` found the following paths.

| Reader | How matching fields arise |
|---|---|
| teamtailor/teamtailor.go:331–339 | Text includes city or name. City falls back to name. |
| workable/workable.go:170–173 | The fallback combines city and state in Text and retains City. The structured array can pass just City. |
| smartrecruiters/smartrecruiters.go:143–160 | FullLocation or a fallback built from city, region and country can equal City. |
| recruitee/recruitee.go:339–369 | A location label or name can match the separately supplied city. |
| jsonld/jsonld.go:362 | A place name can equal addressLocality. |

These are code paths, not measurements of live feed frequency.
