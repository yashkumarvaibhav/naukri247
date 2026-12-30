# CR-5 place labels and office addresses

## Progress

Follow-up from `8fb7edc9`. The earlier refresh note was incomplete.
A version bump bypassed the list validator but legacy location marks and
matching stored signatures could still prevent detail reads. This follow-up
keeps RulesVersion at 8. The original 56 synthetic reader responses and
17 additional Ashby responses give 146 decisions across both employer settings.
The store checks use the real PostgreSQL store in GitHub Actions.

**All six checks passed** on `61c4350fb9d90931d4817bc73f1a767eb26d1adb`
in [crawler (task) 52783117683](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52783117683).
The final commit updates only the report and SPEC. Both target branches
have the two content conflicts listed under “Follow-up merge checks”.
No PR, merge, deployment, live replay or production backfill.

The real-store test verified recovery under the same source and job IDs
on two consecutive partial passes. The board version stayed at 7 throughout.
Both foreign controls stayed unpublished after one fresh read each. The
career links remained visible without another read. The worldwide row
retained worldwide scope. The old and current keys were present only for
the rejected jobs.

### Follow-up Actions verification

Ran `gh run watch 52783117683 --interval 25 --exit-status` and checked
`gh run view 52783117683 --json headBranch,headSha,status,conclusion,workflowName,url,jobs`
against the code commit. The task workflow ran the race tests for
`./internal/crawl`, `./internal/store` and the remaining packages in Actions.
Used `gh run list`, `gh run view` and `gh api` for per-job evidence before
each fix. No local tests or builds, workflow modifications or reruns.

| Successful job | ID |
|---|---|
| Store | [163376862613](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52783117683/job/163376862613) |
| Crawl | [163376861728](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52783117683/job/163376861728) |
| Other | [163376861659](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52783117683/job/163376861659) |
| Lint | [163376861780](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52783117683/job/163376861780) |
| Samples | [163376861206](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52783117683/job/163376861206) |
| Build, Linux amd64 and arm64 | [163376861908](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52783117683/job/163376861908) |

### Follow-up failure evidence

Tests-first `e018222c7351247b700f6f774da70e6dc880318c`,
[52780595046, crawler / crawl 163368193847](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52780595046/job/163368193847).
At place_office_test.go:189 and 195 all five new positive labels returned
`drop_location` for both employer settings. At place_marks_test.go:68 the links
reader never scheduled the old mark and converted a non-place mark to a place
mark. At line 101 the second enterprise pass read no details and retained
`location:sig0`. The separate PostgreSQL job
[52780595046, crawler / store 163368193792](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52780595046/job/163368193792)
failed TestPlaceMarkRecovery for both readers. At place_marks_test.go:147
each first partial pass reported `reads=0/0 published=false/false`, with two
list entries, no details and zero restored jobs.

| Ashby label with Austin, Texas, USA | 8fb7edc9 | Follow-up |
|---|---|---|
| Remote (India) | Drop | Remote India |
| Remote - India | Drop | Remote India |
| Noida, India | Drop | Noida, IN |
| Remote (Global) | Drop | Remote worldwide |
| Remote - Worldwide | Drop | Remote worldwide |
| India Gate, Little India, India sales, excluding India (four separate labels) | Drop | Drop |
| Anywhere | Drop | Drop |
| Global - Remote North America | Drop | Drop |
| Remote - Worldwide Plaza, Global Software Company, Worldwide Services (three separate labels) | Drop | Drop |
| Remote (Global) excluding India | Drop | Drop |
| Remote (India) - US only | Drop | Drop |
| Remote - Worldwide, must reside in USA | Drop | Drop |

### Additional failure evidence

The initial fix `80a124a9` ran in [52781628676](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52781628676)
until superseded by the tests-only push
`a7587ec3c85c0ff876f5a2a98030337354b2913a`.
In [52781895550, crawler / crawl 163372809243](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52781895550/job/163372809243),
TestSharedPlaceMarkPriority at place_marks_test.go:169 reported the new
detail second and old detail first. TestLinkPlaceMarkBudget at line 70
reported two fresh reads on pass three. Its fake had overwritten the stored
signature with an empty reuse value. The corrected fake follows
`Store.touchSource` and preserves the previous signature. The assertion
still requires exactly one read. All original label cases passed.

[52781895550, crawler / store 163372808479](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52781895550/job/163372808479)
passed the first two recovery cases. TestPlaceMarkRecovery/worldwide failed
at place_marks_test.go:148 on pass two with `reads=1/1 published=false/false`.
The saved words had joined the global offer and Austin office. Preserving
their boundary with the existing place separator lets the next list reuse
the original scope without another detail request.

### Version change and rollback

The board ETag check still works at board level. The new recovery decision
works per list signature. A committed foreign result writes both
`location:<signature>` and `location-rules:8:<signature>` in the existing
`workday_excluded` text array. The first key is exactly what `cbcfadb1`
matches. That revision ignores the companion key. There is no signature
rewrite, new column or migration. The rollback check is by code inspection
and assertions on the stored keys. No older binary ran against a database.

A legacy mark or a mark without the current companion goes behind ordinary
work. It bypasses matching stored details and the location skip. A successful
proof replaces the old mark even if the board is truncated. Deferred jobs
retain their old mark. The normal failure and retry policies still apply
when no valid detail or board transaction can be committed. A plain signature
for a different rejection remains a plain signature.

The links reader finishes new and changed details on all reachable list
pages before spending the remainder of its 40-detail employer allowance.
Enterprise lists keep their existing 300-detail allowance and the ordinary
SuccessFactors check of up to 40 open jobs. An eligible sitemap job can
therefore receive a routine check on a later pass. The rules change adds
only one successful re-evaluation per unchanged rejection. No additional
list or detail allowance was created.

A board with stale marks yields its worker slot until sibling sites sharing
the same budget finish their ordinary details or exit. This applies within
each normal or late pass. TestPlacePriorityBeyondWorkerCount uses 65 sites
for each budget, more than the pool of 32 workers. One participant exits
without requesting a recheck. The others wait twice to check repeat calls.
The first pass and late pass still share the same employer counters.

| Recovery scenario | Before | Verified result |
|---|---|---|
| Previously published SuccessFactors sitemap job with India in an office list, less than half the prior sitemap count | Both rows stayed hidden | Original ID visible again on both partial passes |
| Previously published career link with India (Noida) and Austin office, list page cap of one | Both rows stayed hidden | Original ID restored with one detail read across both passes |
| Previously published foreign control on each reader | Never revisited | One read, hidden on both passes, original rollback key retained |
| Career link with a prior non-place exclusion and no list place | Converted to a place mark | Same non-place signature, no request |
| One available link slot, new arrival on page two | Old job never reconsidered | New job first, old foreign job once on next pass |
| One available enterprise slot, stored signature equal, stale ID already waiting | Old job never reconsidered | New job first, recovered job next, no stale mark on subsequent partial pass |
| Two sites sharing the same company allowance | Site order could consume new-job slots | Ordinary jobs on both sites precede stale marks |
| Links job offering Remote (Global) beside Austin | Joined address loses scope on reuse | Worldwide on both passes under the original ID |

### Follow-up merge checks

After `git fetch --no-tags origin main task/dates-legacy`, both
`git merge-tree --write-tree --name-only origin/main HEAD` and
`git merge-tree --write-tree --name-only origin/task/dates-legacy HEAD`
reported content conflicts (exit 1) in exactly the same two files.

| Target | Tip checked | Conflicting paths |
|---|---|---|
| origin/main | `c0e903b089596c43ccdbe086807676805c8458e8` | `crawler/internal/crawl/run.go`, `crawler/internal/platform/careerpage/reader.go` |
| origin/task/dates-legacy | `efc3a4959d4f79a219da68d8b32192945d129a96` | Same two files |

Both targets have newer career-page restore and detail-budget handling.
The overlap covers the own-page callback, empty-signature guards and
link detail scheduling. Integration must retain the target's card fallback,
queue and budget behavior alongside the versioned place checks. The links
budget fixture on this branch seeds the original atomic counter. The
targets use `careerpage.DetailBudget` and will need the fixture adapted
when integrating. No merge was performed or tested.

## Original office fix at 8fb7edc9

Original code and tests
`6473ae70779ad056e6bf813bebd5e3f9fb7272f6` passed all six checks in
[crawler (task) 52778032804](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52778032804).
Commit `8fb7edc9` recorded those results.

### First failing run

2026-12-30 · Started on `task/place-scope-office` at `cbcfadb115ad472ddcdef0d5b739e72d103f374a`.
Tests first. Synthetic loopback feeds exercise the connectors and postingPlace for
both employer settings. Rules v7 failed at `75f54865db76a038bdd8b29fd4d9ea24f216914e`
in [run 52776417870, crawler / crawl 163353974522](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52776417870/job/163353974522).
`TestReaderOfficeScope` at place_office_test.go:116 and `TestOfficeLabelBoundaries` at
line 161 got `drop_location` for all 23 positive shapes. Line 118 showed
`Country="Romania - Bucharest"`. Career page JSON returned empty Text with USA
because the top-level country stopped the search at an absent key. All
negative controls passed. Pushed the fix without waiting for the store job.

## Reader coverage

These are synthetic responses through `connector`, `Fetch` (Workday uses
`Detail`), `platform.Posting`, `postingPlace`, `toLocs` and `DecidePosting`.
Both employer settings run on each parsed posting. A city result requires
the canonical city and IN. APAC requires remote mode and no inferred IN.
All traffic in these tests stays on the Actions runner's loopback interface.

| Reader and input | v7 | v8 |
|---|---|---|
| Ashby primary, India (Noida) beside Austin, Texas, USA | Drop | Noida |
| Ashby secondary, APAC, Australia, Japan beside AU with job remote flag | Drop | APAC |
| Teamtailor RSS, Remote - APAC beside street, Sydney, Australia | Drop | APAC |
| Recruitee XML, Remote (APAC) beside Harbour Office, Manila, PH | Drop | APAC |
| SmartRecruiters fullLocation, APAC - Singapore, Japan beside Singapore, SG, remote flag | Drop | APAC |
| Workable locations array, Remote (APAC) in city beside SG | Drop | APAC |
| Workable fallback, India (Noida) in city beside USA | Drop | Noida |
| Lever location, APAC, Australia, Singapore beside AU with remote workplace | Drop | APAC |
| Lever allLocations, four-office label beside RO | Drop | Pune |
| Greenhouse office location Remote - APAC with Sydney as office name | Drop | APAC |
| SuccessFactors HTML, four-office label | Drop | Pune |
| Keka jobLocations name India (Noida) beside Austin, US | Drop | Noida |
| JSON-LD jobLocation name Remote (APAC) beside Singapore, SG | Drop | APAC |
| Workday detail APAC (Australia, Japan) with remote type and Australia descriptor | Drop | APAC |
| Phenom embedded list, Remote - APAC beside Manila, Philippines | Drop | APAC |
| Breezy location name Remote - APAC beside Sydney, AU | Drop | APAC |
| BambooHR city Kochi in Japan | Drop | Drop |
| Zoho Recruit city Hyderabad in Pakistan | Drop | Drop |
| Career page JSON, India (Noida) with top-level USA | Drop | Noida |
| Oracle selected facet, primary India (Noida) beside US | Drop | Noida |

Four-office label — `France - Puteaux, Germany - Frankfurt, India - Pune, Romania - Bucharest`.
Only SuccessFactors inferred a country from the last comma segment. Its common
location reader serves the classic results, modern rows and detail pages.
Lever can attach one supplied country to every location. Oracle's separate
full-site scan still requires an IN code before CR-5. Radancy supplies only
address fields and has its own Indian-address requirement. Freshteam and
Eightfold pass free text without a paired structured address.

## Additional Ashby boundaries

| Label | Address or remote evidence | v7 | v8 |
|---|---|---|---|
| Remote - APAC | Sydney, AU | Drop | APAC |
| Remote (APAC) | Manila, no country | Drop | APAC |
| APAC | Singapore, SG and remote flag | Drop | APAC |
| APAC: Australia, Singapore, Japan | Sydney, AU and remote flag | Drop | APAC |
| India - Pune | Austin, US | Drop | Pune |
| India Street | London, GB | Drop | Drop |
| India sales | Austin, US | Drop | Drop |
| Austin | Austin, US | Drop | Drop |
| Remote | Sydney, AU | Drop | Drop |
| APAC | Remote: Australia, AU and remote flag | Drop | Drop |
| APAC | Sydney, AU without remote | Drop | Drop |
| APAC, Singapore, Japan | Singapore, SG without remote | Drop | Drop |
| Remote - APAC | London, GB | Drop | Drop |
| Remote - APAC | Sydney, Australia only, AU | Drop | Drop |
| Remote - APAC, must reside in Australia | Sydney, AU | Drop | Drop |
| APAC - Australia only | Sydney, AU and remote flag | Drop | Drop |
| Remote - APAC excluding India | Manila, PH | Drop | Drop |
| Anywhere in France, Belgium, Spain | Paris, FR | Drop | Drop |
| Remote - Europe | Paris, FR | Drop | Drop |
| Remote - Americas | Austin, US | Drop | Drop |
| Remote - Japan - APAC | Tokyo, JP | Drop | Drop |
| Remote, Europe Remote, Global | Paris, FR | Drop | Drop |
| Kochi | Kochi, JP | Drop | Drop |
| Hyderabad | Hyderabad, PK | Drop | Drop |
| Remote APAC or Australia | Sydney, AU | Drop | Drop |
| APAC, Australia, France | Sydney, AU and remote flag | Drop | Drop |
| India - Pune, Germany - Frankfurt, excluding India | Frankfurt, DE | Drop | Drop |

## Follow-up controls

The second tests-only push checks a top-level country with no label, a regional
list including India, and the same decisions without the help of a foreign
address. The v7 column below follows the unchanged baseline code by inspection.
Actions exercised these additional rows on the first v8 implementation and
on the corrected implementation.

| Shape | v7 | First v8 | Final v8 |
|---|---|---|---|
| Career page, USA with no label, description line “Location: Pune” | Drop | Pune | Drop |
| APAC, Australia, India, Japan beside Sydney, AU with remote flag | Drop | Drop | APAC |
| APAC, Remote: Australia, Japan beside Sydney, AU | Drop | APAC | Drop |
| Remote - APAC beside Residents of Australia, AU | Drop | APAC | Drop |
| India (Kochi) beside Kochi, JP | Drop | Kochi | Drop |
| APAC without remote or address | Unknown at Indian employer, otherwise drop | Same | Drop for both |
| Remote - Japan - APAC without address | Drop | Drop | Drop |
| Remote, Europe Remote, Global without address | Drop | Drop | Drop |
| Anywhere in France, Belgium, Spain without address | Drop | Drop | Drop |

## Decision and refresh

* Preserve the original name separately when Teamtailor and Recruitee append
  address information to the display text. Keep the joined text for audit and
  normal place matching. Pass Ashby's remote flag to secondary locations and
  Lever’s remote workplace to its labeled locations.
* Check the whole label. A supported India–city pair or an Indian entry in a
  country–city list supplies a canonical city. A matching town confirmed by a
  foreign address still belongs to that country. SuccessFactors leaves the
  country field unset for a validated multi-office list with an Indian office.
* A complete remote region can accompany an office in that region. With a
  structured foreign address, a region-led list needs at least two distinct
  member countries. This keeps the existing single-country and reversed-list
  decisions, including `TestPlaceScopeComparison` and `TestJoinedRemoteLimits`.
  No existing case was removed or changed.
* The career page reader searches for populated location keys before falling
  back to its top-level country. That country still precedes inferred text.
* `RulesVersion` advances from 7 to 8. The existing check in `crawl/run.go`
  withholds the ETag for an older version until a complete board list commits.
  This only refreshes lists. Under the original implementation an unchanged
  location mark could still block an own-page read indefinitely. See the
  follow-up for the correction.
  Existing list, detail and source-specific admission limits remain in force.

### Second failing run

`412122b2d91a140370642343544a36a16be29713` failed in
[52777295791, crawler / crawl 163357141661](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52777295791/job/163357141661).
The original 47 shapes passed. At place_office_test.go:118 the country-only
row gained Pune from the description. Line 171 lost the list containing India,
kept two restricted rows as remote_apac, kept Kochi as IN and JP, and returned
location_unknown for bare APAC at an Indian employer. The follow-up table
records all six failures. Pushed the correction immediately after collecting
the job evidence.

## Original verification and scope

The two tables of baseline cases and the follow-up controls cover 56 synthetic
responses across 17 readers. Each response goes through both employer settings
for 112 decisions. The second tests-only push superseded the first implementation
`4bb32a8c` in [52777148905](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52777148905).
The two runs with failing crawl jobs were also superseded by their fixes.
Cancellation of the remaining jobs does not change the captured failure evidence.

Used file inspection, `gofmt -w` on changed Go files, `git diff --check`,
branch commits and `git push origin HEAD:task/place-scope-office`. Used
`gh run list`, `gh run view` and `gh api` for the individual Actions job
results and diagnostics. To reproduce the reader checks in Actions, the
crawler task workflow runs `go test -timeout=25m -race ./internal/crawl`
from `crawler/` on crawler changes. Its other tests include the unchanged
filter comparison. Builds and tests ran exclusively in GitHub Actions.

No live requests to boards, production measurement, server operation, backfill,
PR, merge or release. No existing test expectations changed. The city and
regional vocabularies are finite. The number of live postings affected remains
unknown. A future release and successful refresh are needed for stored boards.

### Original Actions evidence

Ran `gh run watch 52778032804 --interval 25 --exit-status` and verified
`gh run view 52778032804 --json headBranch,headSha,status,conclusion,workflowName,url,jobs`
against the code SHA above. All six jobs completed successfully.

| Job | Actions ID |
|---|---|
| Crawl, including both new reader tests | [163359624673](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52778032804/job/163359624673) |
| Other, including existing filter tests | [163359624196](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52778032804/job/163359624196) |
| Store | [163359624470](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52778032804/job/163359624470) |
| Samples | [163359624377](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52778032804/job/163359624377) |
| Lint | [163359623809](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52778032804/job/163359623809) |
| Build, Linux amd64 and arm64 | [163359624219](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52778032804/job/163359624219) |

Actions reported the existing Node.js 20 deprecation warning for checkout
and setup-go. Workflows were left unchanged.

### Original merge compatibility at 8fb7edc9 only

After `git fetch --no-tags origin main task/dates-legacy`, both
`git merge-tree --write-tree --name-only origin/main HEAD` and
`git merge-tree --write-tree --name-only origin/task/dates-legacy HEAD`
exited 0 with no conflicts. The target tips were
`c0e903b089596c43ccdbe086807676805c8458e8` and
`efc3a4959d4f79a219da68d8b32192945d129a96`, respectively.
No merge was performed.
