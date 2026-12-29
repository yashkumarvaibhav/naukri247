# Place scope · 2026-12-27

## Progress

Merged `origin/main` (`b040d921`) into `task/place-scope` at `35e595e0` → merge `df6bb0de` (seed enrollments only).
Pushed failing review regressions next (home-based / repeated world wording, combined alternatives,
bare remote beside a foreign office, Mexico and US office towns with hyphen and spacing variants).
Implementation and RulesVersion bump still open. Work stays in `crawler/internal/filter` and docs.

Final prior code c4cacdd passed all six crawler jobs in [run 52068027320](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52068027320).
Watched with `gh run watch 52068027320 --interval 25 --exit-status` and verified headSha and conclusion with `gh run view`.

Started on task/place-scope at freshly fetched origin/main `1900266`.
Pushed synthetic regression tests first in `8d8617f` (Actions run 52060720139).
The implementation changes only the filter and its tests. CR-5 describes the place rule.
CR-3 and CR-4 govern refresh and detail selection. CR-6 title rules are unchanged.

## Decision

Interpret “anywhere” with its qualifier. Match a complete unrestricted work location for
worldwide scope. Reject known foreign places before the Indian employer fallback.
Keep unrecognised locations at Indian employers flagged unknown. Resolve shared names
against their own country's evidence. Test each eligible alternative alongside a foreign
onsite location in both orders. The foreign vocabulary is finite and supplies no inferred
country codes for cities.

## Stored listings

RulesVersion advances once from 5 to 6. In `crawler/internal/crawl/run.go`, the version
comparison near line 734 suppresses the previous ETag on refresh. The list loop near
line 1055 calls postingPlace before detail selection. A rejected stored source goes through
remember and `crawler/internal/crawl/convert.go:107` (scopeUpdate replaces geography).
The filter performs no I/O. Existing list and detail budgets still apply.

**Open** — In `crawl/run.go:824–842`, ownPage.Known replaces unchanged list locations
with previously derived scope, cities and country codes. A stored “Remote worldwide”
alone cannot reveal an original “Anywhere in UK”. For parity, pass through the original
list evidence or replay the stored raw place fields before restoring derived values,
preserving genuine detail-only India evidence. If neither source retains the original
text, the filter cannot recover that restriction. No reader, crawl or store changes here.
This is a code-path review. No live job, database, or production verification.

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
