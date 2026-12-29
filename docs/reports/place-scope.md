# Place scope · 2026-12-27

## Progress

Tests-first commit `a5b7610b20571603d3aed4a06d8b9953b9c14a58` failed in
[52635624546 · crawler / other](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52635624546/job/162884546315).
`TestPinnedMain` had no mismatches. `TestPlaceScopeComparison` dropped Block 3/4 with
Country India, `TestPlaceFieldPrecedence` kept the DE version as unknown, and
`TestPlaceLimitsAndOffices` kept US only / Remote worldwide. Both state tests still
failed. Removed the temporary main copy after checking the baseline. Pushing
the filter fix with the comparison table and all pre-existing tests intact.

2026-12-30 · Resumed at `d7cd6067c3d193cfe696148fa4c86e7faaa5e7ce`.
[Run 52633585453](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52633585453/job/162877859533)
failed in `crawler / other`, Remaining tests. `TestStateContext` line 49 accepted
`Remote - TS/SCI clearance required` at an Indian employer. `TestTownStateContext`
line 101 accepted `Example Town, MH; Germany` and `Canada | Example Town, KA`.
Both existing tests stay unchanged. Added synthetic comparisons and field, restriction
and office tests first. A temporary test-only copy of main's decision functions
checks the pinned table against `b040d921` in Actions. RulesVersion stays at 7.

Merged `origin/main` (`b040d921`) into `task/place-scope` at `35e595e0` → merge `df6bb0de`.
Failing review regressions `06e754c2` — [run 52632975498](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52632975498),
job `crawler / other` (162875852157). Failures: `TestHomeBasedAndRepeatedWorldWording`,
`TestWorldwideOrIndiaBesideForeignOffice` (combined `/` alternatives),
`TestBareRemoteBesideForeignOffice` (employer fallback with London/Guadalajara/Cupertino),
`TestMexicoAndUSOfficeTowns` (unknown-location keep for those towns under `local=true`).
Filter fix + RulesVersion 6→7 pushed next. Work stays in `crawler/internal/filter` and docs.

Final prior code c4cacdd passed all six crawler jobs in [run 52068027320](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52068027320).
Watched with `gh run watch 52068027320 --interval 25 --exit-status` and verified headSha and conclusion with `gh run view`.

Started on task/place-scope at freshly fetched origin/main `1900266`.
Pushed synthetic regression tests first in `8d8617f` (Actions run 52060720139).
The implementation changes only the filter and its tests. CR-5 describes the place rule.
CR-3 and CR-4 govern refresh and detail selection. CR-6 title rules are unchanged.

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
