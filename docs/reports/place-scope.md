# Place scope · 2026-12-30

## Progress

2026-12-30 · Complete on `task/own-page-places` from `698a59d4`.
Verified code and tests at `bccf00bb17b2f6de9aa9a3a4ab9d448083f55ac0` in
[Actions run 52643514628](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52643514628).
All six jobs passed, including crawl 162910905738 and store 162910905484.
Lint, other tests, samples and both Linux builds passed. The final commit
only records these results. RulesVersion remains 7. Synthetic cases only,
no live replay, deployment or backfill.

### Own-page regression evidence

Failing-first commit
`e1f10a60aaf2ebc9294ac7f832cbdcc18411759f`, [run 52642056031, crawler / crawl](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52642056031/job/162906028327).
`TestOwnPageKnownPlaces` at run_test.go:1623 kept foreign, fresh_restriction and cut
as remote_worldwide and dropped worldwide, offices and full_prefix as drop_location.
Pushed the fix immediately. The previous store job was cancelled.

`3f0e250f9711fad8e91a1481a95ca0b223749550`, [run 52642622129, crawler / store](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52642622129/job/162908056750).
Five checks passed including crawl. TestOwnPageStoredPlaces reported
`detail [Pune] [IN GB] hybrid` on both passes at careerpage_test.go:196.
The assertion incorrectly required IN alone despite the London office.
The passing test requires both countries, the detail city and hybrid mode.

### Original place-scope branch

2026-12-30 · Complete on `task/place-scope`. Verified code SHA
`34075b2d77593598cb9c2444eaf425052f358bb5` in
[52639607789](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52639607789).
All six checks passed. All 308 original comparison outcomes are intact.
The 96 new comparisons bring the total to 404, with 319 matches and
85 intended differences from `b040d921`. RulesVersion stays at 7.
The last commit records verification in this report only.

No open filter failures. The own-page follow-up is recorded below.
The wording tests use synthetic labels and a finite region vocabulary.
No live replay, PR, merge or release.

### Joined wording review

`a977ef6be651256b5172682250117471528fa77d` failed in
[52639141025 · crawler / other](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52639141025/job/162896424908).
`TestPlaceScopeComparison` line 166 dropped four shared time-zone labels
for both employers and kept four foreign-only zone labels at Indian employers
through `remote_india_company`. All 388 earlier cases passed. The temporary
main witness matched all 404 rows and was removed after verification.
The final code handles named zone lists in both orders and blocks the
employer fallback for explicit foreign time zones.

Pushed `574b9bed` for the first 388 cases. Added eight more synthetic labels
before refining the time-zone rule. These cover the “time zones” prefix,
a shared list ending in “only”, and regions whose adjectives can otherwise fall
through to the employer default. The comparison checks both employer countries.

Tests-first `afd149ea755a43b7a2c9227ec727cc540021fb26` failed in
[52638504957 · crawler / other](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52638504957/job/162894126556).
`TestPlaceScopeComparison` found 131 differences against main in 388 cases,
including dropped “Remote - Japan or APAC”. `TestJoinedRemoteScope` lost
“APAC or Singapore (Remote)” and “Hybrid or Worldwide”. All main outcomes
matched the temporary witness. Removed it after verification. The fix handles
region lists, shared time-zone labels and joined modes.

Resumed at `cbca2549` for joined region and country names, regional time zones
and worldwide work modes. Added synthetic tests first. The initial comparison added
40 additional locations under each employer country. Restored the temporary
main witness from `a5b7610b` for the tests-first run to verify all pinned outcomes.
RulesVersion remains 7.

### Previous review

2026-12-30 · Code complete on `task/place-scope` at
`cdf97038108af15da3f2486e120c3046fe83219e`. Verified the head SHA and all six
successful jobs in [crawler (task) 52637000538](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52637000538).
The comparison passed with 239 unchanged outcomes and 69 intended differences.
`TestStateContext` and `TestTownStateContext` passed unchanged. RulesVersion remains 7.
The follow-up report commit changes documentation only.

No filter test or CI failure remains open. The unchanged own-page limitation was still open at that revision. Place recognition uses a finite vocabulary. This comparison measures
synthetic cases only. No live replay, release, merge or PR.

### Review history

`310d406b32782b8af9d0598aee4e576134ee5246` failed in
[52636513397 · crawler / other](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52636513397/job/162887621029).
`TestStructuredPlaceDetails` lost Bengaluru with Region Karnataka and let a weak
KA suffix override City London. `TestRegionalOfficeWording` dropped APAC remote
labels beside Singapore, Tokyo and Sydney offices. The comparison totals passed.
Fixed structured precedence and regional office recognition in the next push.

`aab3cf5dc8c11c72283e9962b6d2a2beafec105a` passed
[52636052378 · crawler / other](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52636052378/job/162886091024)
including the two unmodified state tests. Review identified a city lost when
a structured region agrees and a regional label lost beside “office in”.
Added synthetic regressions first, plus an assertion for the comparison totals.

Tests-first commit `a5b7610b20571603d3aed4a06d8b9953b9c14a58` failed in
[52635624546 · crawler / other](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52635624546/job/162884546315).
`TestPinnedMain` had no mismatches. `TestPlaceScopeComparison` dropped Block 3/4 with
Country India, `TestPlaceFieldPrecedence` kept the DE version as unknown, and
`TestPlaceLimitsAndOffices` kept US only / Remote worldwide. Both state tests still
failed. Removed the temporary main copy after checking the baseline. Pushed
the filter fix with the comparison table and all pre-existing tests intact.

2026-12-30 · Resumed at `d7cd6067c3d193cfe696148fa4c86e7faaa5e7ce`.
[Run 52633585453](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52633585453/job/162877859533)
failed in `crawler / other`, Remaining tests. `TestStateContext` line 49 accepted
`Remote - TS/SCI clearance required` at an Indian employer. `TestTownStateContext`
line 101 accepted `Example Town, MH; Germany` and `Canada | Example Town, KA`.
Both existing tests stay unchanged. Added synthetic comparisons and field, restriction
and office tests first. A temporary test-only copy of main's decision functions
checked the pinned table against `b040d921` in Actions. RulesVersion stays at 7.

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

## Comparison with main b040d921

`TestPlaceScopeComparison` checks 202 synthetic locations for both Indian and
non-Indian employers. The outcome is drop, unknown, India (including the
plain-remote employer fallback), APAC or worldwide. The comparison covers
eligibility and remote scope. Separate tests check canonical cities, codes and
mode. The tests-first commit ran the same rows through main's decision functions
with renamed references. Shared lookup helpers were unchanged at that commit.

The table below lists all 85 intended changes out of 404 employer/location
combinations. The other 319 retain main's outcome. Each “both” row applies to both
employer countries. Structured fields are empty except where stated.

| Employer | Text and fields | Main → v7 | Count |
|---|---|---|---:|
| Indian | Each of `Block 3/4`, `Unit 2\|5`, `Floor 7;8`, `N/A`, `Fernapur` with either City London or Region California | unknown → drop | 10 |
| Indian | Each of `Remote/Hybrid`, `Remote \| Hybrid`, `Remote; Hybrid` with either City London or Region California | India → drop | 6 |
| Both | `Global`, `Global global`, `Home based global` | drop (foreign employer) or unknown (Indian employer) → worldwide | 6 |
| Both | `Worldwide; Europe only`, `Japan only / Anywhere`, `Anywhere in UK`, `Remote - Global Business Park`, `Remote anywhere, Zorvia` | worldwide → drop | 10 |
| Both | `Anywhere in Southeast Asia`, `Remote APAC - Singapore only` | APAC → drop | 4 |
| Both | `Worldwide \| excluding India`, `Except India; Anywhere` | India → drop | 4 |
| Indian | `Guadalajara`, `Cupertino`, `Menlo Park`, `San-Francisco` | unknown → drop | 4 |
| Indian | `Remote / London`, `Guadalajara \| Remote`, `Remote; Cupertino` | India → drop | 3 |
| Both | `Hyderabad, Pakistan`, `Kochi, Japan`, `Punjab, Pakistan` | India → drop | 6 |
| Both | Each of `Worldwide / London`, `Remote worldwide \| Berlin`, `Anywhere; Paris`, `Global anywhere` with either Country FR or City London | worldwide → drop | 16 |
| Both | `Remote EMEA or APAC time zones, must reside in Germany`, `Remote APAC or Singapore - Singapore only`, `Remote - East Asia time zones` | APAC → drop | 6 |
| Both | `APAC and Japan remote excluding India` | India → drop | 2 |
| Both | `Worldwide or hybrid in France` | worldwide → drop | 2 |
| Both | `Remote APAC or Australia` with Country AU | APAC → drop | 2 |
| Indian | `Remote - European time zones`, `Remote - American timezones`, `Remote - Pacific time zone`, `Remote - Australian time zones` | India → drop | 4 |

### Joined wording since cbca2549

These 48 new rows each run with both employer countries. All 308 previous
outcomes are retained. The last five difference rows above cover the 16 new
cases where a limit, structured country or foreign time zone takes precedence over main.

| New cases | Example | Expected outcome | Count |
|---|---|---|---:|
| Region and member country, both orders, including structured remote | Remote – Japan or APAC | APAC | 24 |
| Single and shared regional time zones | Remote – EMEA / APAC time zones | APAC | 28 |
| Worldwide with a work mode | Hybrid or remote – worldwide | worldwide | 16 |
| Foreign country or time zones outside India | Remote – North America timezones | drop, same as main | 8 |
| Foreign regional adjectives and Pacific time | Remote – European time zones | drop, differs from main for Indian employers | 8 |
| Restrictions and structured country | Remote APAC or Australia with Country AU | drop, differs from main | 12 |

The first red run showed 25 lost labels, each dropped for both employers.
Nine came from the country lists, eight from shared zones, and eight from
worldwide work modes. The next red run recovered all 25 and identified four
more lost shared-zone labels and four incorrect Indian-employer fallbacks.
These are synthetic regression counts, not estimates of live jobs.

| Group | Added wording that failed before its fix |
|---|---|
| Region with country | `Remote - Japan or APAC`, `Remote - Singapore and APAC`, `Remote - Australia, APAC`, `APAC or Singapore - Remote`, `APAC and Japan (Remote)`, `APAC, Australia - Remote`, `Remote in Asia or Malaysia`, `Remote in Japan, Asia`, `APAC or Japan` with Remote true |
| Shared zones | `Remote (EMEA or APAC time zones)`, `APAC and Europe time zones - Remote`, `Remote - Americas, Asia timezones`, `Remote - EMEA / APAC time zones`, `APAC / EMEA timezones (Remote)`, `Remote across Europe & Asia Pacific time zones`, `Remote - APAC timezone or LATAM timezone`, `Remote in Asia and North America time-zones` |
| Shared zone prefix or suffix | `Remote - time zones: Europe and APAC`, `Remote - time zones: EMEA / Asia`, `Remote - Europe and Asia timezones only`, `Remote - timezones across APAC & Americas` |
| Worldwide work mode | `Worldwide or hybrid`, `Hybrid and global`, `Anywhere, hybrid`, `Global / Hybrid`, `Worldwide or remote`, `Remote and global`, `Hybrid or remote - worldwide`, `Global (remote/hybrid)` |
| Foreign-only time zones | The four foreign labels in the last India-employer row of the main comparison above. |

`TestJoinedRemoteScope` checks both orders, all three country-list joiners,
retained country codes and remote versus hybrid work mode. `TestJoinedRemoteLimits`
checks restrictions and structured overrides for both employers.

## Decision

For remote work, read a region and a member country as a list when joined
by “and”, “or” or a comma. Keep the country code and grant regional scope.
Check the full time-zone phrase before splitting alternatives so that
“EMEA / APAC” can share one remote label. Recognised zones outside India
block the plain-remote employer fallback. Remove a conjunction with its
work mode for the worldwide check while retaining the original mode and
all geographic qualifiers.

Interpret “anywhere” with its qualifier. Match a complete unrestricted work location for
worldwide scope, including home-based wording, repeated global/anywhere tokens, and a
remote-work suffix. Keep structured country, city and region attached to the full
display label. Preserve canonical cities when an Indian region agrees. A known foreign
structured place blocks an employer fallback. Split free text on `/;|` only if every part
has independent place or scope evidence. A foreign-only restriction or an India
exclusion applies across that label. Building fragments, N/A, TS/SCI, bare work modes
and weak town/state suffixes cannot create an alternative.

Accept mixed global/anywhere wording, an Indian city listed alongside a foreign
country, and a regional remote label beside an APAC office. “Office in” locates
the office. “Remote in”, “within”, “from” and “only” can limit the remote worker.
A separate listed office does not cancel an eligible location. A bare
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

### Own-page unchanged listings

For careerpage links with a matching stored signature, `KnownSources` reads
`COALESCE(s.raw_location, '')` in the board query. `ownPage.Known` prefers
the untouched list locations. Without those, it splits the stored wording on
` | `, trims blanks and drops the final part at the PostgreSQL limit of
2,048 Unicode characters. Even an exactly full final part might be cut.
A row with neither original wording nor fresh places keeps the previous
derived-scope fallback. The crawler cannot reconstruct missing words.

Stored cities and country codes supplement the list, and the saved work mode
survives description reuse. A previous worldwide classification cannot override
“Anywhere in UK”. Kept rows use the new CR-5 result. Unchanged reads skip
writing reconstructed locations back to `raw_location`, including on rejection.
A new or changed entry still goes through the existing detail proof.
RulesVersion stays at 7. No additional query, page or detail request.

`TestOwnPageKnownPlaces` exercises the callback and CR-5, including a fresh
restriction, detail-only city and country, and complete prefixes at the limit.
`TestOwnPageStoredPlaces` seeds six synthetic rows using the reader's list
signatures, then checks two loopback crawls against disposable CI PostgreSQL.
It checks the UK restriction, worldwide scope, detail-only Pune and hybrid mode,
separate offices, a multibyte cut ending in “Anywhere”, and a legacy NULL.
Each pass must fetch just the list apart from robots checks.

## Verification

The crawler (task) workflow runs on task branch pushes that touch crawler code.
Final run 52639607789 passed all six jobs. The job IDs are lint `162897974309`,
other `162897974475` (including filter tests), build `162897974301` (both Linux
architectures), samples `162897974334`, store `162897973887` and crawl `162897974151`.
GitHub annotated the existing checkout and setup-go actions with a Node runtime
deprecation warning. No workflow changes were made.

### Actions results

The 2026-12-30 continuation used `git status`, `git log`, `git show`, `git diff`,
`git rev-parse`, `git ls-remote`, file inspection and editing, `gofmt -w` on changed
Go files, `git diff --check`, `git commit`, and `git push origin HEAD:task/place-scope`.
For CI, used `gh run list`, `gh run view`, `gh api repos/yashkumarvaibhav/naukri247/actions/jobs/<job-id>/logs`
and the numbered watches below. The filter runs under the workflow's Remaining tests
step with `go test -timeout=25m -race` over the selected packages. No local tests or builds.

| Commit | Command | Result |
|---|---|---|
| 34075b2d | `gh run watch 52639607789 --interval 25 --exit-status` | Success, six of six jobs. Verified with `gh run view 52639607789 --json workflowName,status,conclusion,headBranch,headSha,url,jobs`. |
| a977ef6b | `gh run watch 52639141025 --interval 20 --exit-status` | Other failed on 12 added time-zone cases. Next push cancelled crawl and store. |
| 574b9bed | `gh run watch 52638916664 --interval 25 --exit-status` | Superseded by additional time-zone tests. Only build had completed. |
| afd149ea | `gh run watch 52638504957 --interval 20 --exit-status` | Other failed on joined wording. Next push cancelled crawl and store. |
| cdf97038 | `gh run watch 52637000538 --interval 25 --exit-status` | Success, six of six jobs. Verified with `gh run view 52637000538 --json workflowName,status,conclusion,headBranch,headSha,url,jobs`. |
| 310d406b | `gh run watch 52636513397 --interval 20 --exit-status` | Other failed on city retention and APAC office wording. Next push cancelled samples, crawl and store. |
| a5b7610b | `gh run watch 52635624546 --interval 20 --exit-status` | Other failed. Next push cancelled store and crawl. |
| aab3cf5d | `gh run watch 52636052378 --interval 20 --exit-status` | Other, samples, build and lint passed. Follow-up tests superseded store and crawl. |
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
