# Own career pages

## Progress

- Read CR-1 through CR-8, the three reference connectors and permitted saved material. No live crawl.
- Pushed contract tests before implementing the reader.
- Seed validation, banned host guards and additive migration 041 added.
- HTML, JSON and bounded link readers implemented. Test-first run 51809461003 failed at vet on missing CareerPage and Read, as expected.
- Registered the connector in crawl and verification, reused proof by signature and added the offline inspector. Added CI-only mock HTTP refresh, admission, redirect, robots and file tests.
- Added field and pagination checks, signed request coverage and cached worksite reuse.
- Run 51810159204 exposed an existing JSON-LD discovery seed that failed the broader address check. Scoped the expanded exclusion list to careerpage seeds, pagination, details and application links. Kept the shared transport, existing readers, CSVs and tests unchanged.
- Code commit `3faab5f` passed the reader, crawler, inspector and seed packages. Three existing store tests require an exact migration list ending at 040. Awaiting the owner's decision on the fixture exception.
- Added `041` to `crawler/internal/store/extraction_migrate_test.go:12`, measured against the 72 visible saved portals via `check-visible.sh`, and improved `links`, `page`, `json` and location parsing in `78d0c94`.
- Merged `origin/task/enterprise-readers` (`2914cb4`) in `f9c659c`, resolving conflicts across `crawl`, `seed`, `cmd/`, `docs/` and moving careerpage's migration to `044_platform_careerpage.sql` so it dynamically extends `boards_platform_check` alongside `041` (`judge`) and `042` (`oracle`, `successfactors`). Updated `crawler/internal/store/extraction_migrate_test.go` to expect `040,041,042,044` and test storing `oracle`, `successfactors`, and `careerpage` boards after migrations (`assertNewPlatformsStored`).
- In `87e25f0`, broadened JSON parsing (`json.go`: `>=200`-char descriptions with duties/skills/experience words count as 2 fields; expanded date keys/formats including `"Dec 2025"`, `updatedAt`, `modified`, `created`, `post date`; kept rows with unusable apply URLs like banned/HTTP external hosts, `mailto:`, or bare form names by falling back to the public career page; tried `positionName`/`jobTitle`/alt title keys in order; raised recursion depth to 16 for nested `pageData`/`content`/`job_openings`; extracted object/list `department`/`category`/`location`; avoided rejecting `"category"` values via `unrelated`) and cleaned page title parsing (`proof.go`/`html.go`: stripped leading IDs like `16265 - ` and signs like `↡ `, retained plural/bracketed/trailing `( ASET )` roles, rejected SEO plural-role+city service lines and standalone `"Internship"`, and decoded HTML entities via `normalize.Title` everywhere including JSON-LD `proveDetail`). Re-verified on `check-visible.sh`: `links` 49/54 (90.7%), `page` 104/117 (88.9%), `json` 80/80 (100.0%, 0 extra), `none` 6 extra (`125`, `137`).
- On `task/own-page-live-fix` (`2026-12-26`), added failing regression tests (`84e4e57`, run `51841268882`) and fixed live-check title, filter, and location issues across `page`, `links` (including JSON-LD detail), and `json` (`e16f31a`, `5b315a4`, green run `51843747189`).
- Follow-up live-fix pass on `task/own-page-live-fix` (`2026-12-26`, test-first commit `2ce2b40`, code commits `a6a40a4`, `f0d87e3`, `ae2a87c`, `6ad65d3`, green CI run `51848312628`):
  - **HTML cell borders (`html.go`)**: added `isCellGroup` (`html.go:187`), `simple` deferral (`html.go:223`), cell newline / `dt`–`dd` & `th`–`td` `": "` emission (`html.go:112`), `sectionExperience` (`html.go:263`), and `material-icons`/`material-symbols` filtering (`html.go:42`). Accordion/card/table rows (`Ampcus Cyber`, `Techraq`, `Spintly`, `Imedhas`, `Experion`, `ZipNom`, `Trustgrid`) now split at cell boundaries instead of merging whole rows into titles or mixing years and places on one line.
  - **Places (`proof.go`, `html.go`, `json.go`)**: replaced duplicated `city` / `bareCityTail` regexes with `cityCanon`, `stateNames`, `countryNames`, `usCityState`, `hasKnownPlace`, `isPlacePart`, `isUnnamedPlaceSegment`, and `splitPlaceText(raw, named)` (`proof.go:118-205, 553-719`). Unnamed lines accept parts only when they are or contain a known city, state, country, US `City, ST`, or `Remote`/`Work From Home`, rejecting prose sentences (`Team spirit...`, `Monitor KPIs...`, `Willingness to travel...`, `Senior Individual Contributor | Functional Consultant`, `WITH US`, `Mobile app development in Hyderabad`) and non-place metadata (`Flexibility to Work from Anywhere...`, `Work Timing: US Business Hours`) while preserving named place fields (`Location: Warrenville, IL (hybrid)`, `Koratty/ Hybrid`, `Location: United States – Remote with limited travel`). Kept `naukri247-inspect`'s `" | "` multi-location join unchanged (Way 2) so human-readable multi-place outputs stay intact.
  - **Identity & titles (`proof.go`)**: added `p.Experience` to `identify` (`proof.go:739`) so same-title/same-place roles with different years stay distinct (`Leadsoc`); generalized `parseTitle` (`proof.go:263`) and `isNonJobTitle` (`proof.go:405`) to handle `7 to 10+ Years`, `(experience not mentioned)`, close unmatched qualifier brackets (`CA Trainee (Tax and Regulatory Compliance)`), strip cut numeric brackets (`(1`, `(4`, `(5 to`), clean zero-width spaces and `)- <Place>` (`Hsinchu`, `Fatorda, Margao`, `New York`, `Bangalore, India, or Remote`), shorten `Dotnet Developer having handson experience...` to `Dotnet Developer`, and reject requirement/duty/meta headings (`UI/UX Designer responsibilities include`, `Qualification of Leads`, `Lead Generation`, `Full stack development experience or understanding`, `Reporting to: Technical Lead`, `Full Time | Part Time | Internship`, `2+ years in ...`, `Bangalore 3–4 years in QA...`).
  - Measured on 168 live pages via `check-live.sh` on `6ad65d3`: `jobs [1714, 1745]`, `without place [420, 390]`, `changed titles 224`, `gone 14`, `new 45`, `still odd 30`, `lost a place 50`. See [Live 168-page check](#live-168-page-check-6ad65d3-2026-12-26) for the per-item breakdown.

## Use

The CSV schema is unchanged. Illustrative rows only, with no new production boards enrolled.

```csv
company,domain,platform,token,tenant,site,wd,india_based,how_found,inactive_reason
Lilac,lilac.example,careerpage,https://lilac.example/jobs?lang=en,,links,,true,example,
Lilac,lilac.example,careerpage,https://lilac.example/careers,,page,,true,example,
Lilac,lilac.example,careerpage,https://lilac.example/open.json,https://lilac.example/careers,json,,true,example,
```

Use the existing seed verification flow with `--count-tech`. Verification has no stored history.
For a saved list, use the following command with the appropriate mode. With JSON, use the public page
as the base for relative application links. Each job is one JSON line with up to 200 Unicode characters
of description. The last line contains `complete`. An invalid portal also exits unsuccessfully.

```sh
naukri247-inspect careerpage --mode links --file list.html --details saved --base https://lilac.example/jobs
naukri247-inspect careerpage --mode page --file list.html --base https://lilac.example/careers
naukri247-inspect careerpage --mode json --file list.json --base https://lilac.example/careers
```

For links, put files and `index.json` inside the same directory. For example,
`{"https://lilac.example/jobs/42":"42.html","https://lilac.example/jobs?page=2":"page2.html"}`.
Only file names are accepted. There is no network fallback.

## Reading the 72 examples

These are expectations from inspecting saved text, markup, field names and the supplied labels.
No reader, benchmark or reference script was run against the corpus. The examples are not ground truth.
The counts below describe the input categories, not successes. IDs only are shown to keep the material private.

| Input group | IDs | Likely behavior or concern |
|---|---|---|
| Links (21) | 003, 012, 014, 027, 031, 033, 035, 037 | JobPosting is present in sampled details. A matching source title and usable proof are still needed. Slug-derived labels in 003 and 014 can disagree with displayed titles. |
| | 005, 007, 010, 016, 018, 020, 022, 024, 029, 039, 041, 043 | Sampled details have duty and application cues. Results depend on whether the anchor or a nearby heading identifies one role. Some list entries include cities or numbering. |
| | 001 | The first sample does not show clear English duty and application cues. Expect omissions. |
| Inline (20) | 051, 053, 057, 061, 065, 067, 069, 071, 073, 081, 083 | Plausible sections. Some examples separate summary cards from full descriptions. Only a single section with both signals qualifies. 051 includes an apparent editor placeholder in a label. |
| | 045, 047, 055, 059 | Short cards or missing signals. An application link, experience or location alone is insufficient. |
| | 049, 063, 075, 077, 079 | Suspect labels. 049 includes a reporting manager, 063 and 075 include employee stories, 077 includes a product name and 079 describes course attendees. Other sections on the same pages may be genuine. |
| JSON (16) | 097, 087, 116, 121 | 097 has position, content and a URL. 087 and 116 contain job descriptions but may lack an application route in individual rows. 121 has structured fields and some free-form duties that may miss the English cues. |
| | 089, 100, 105, 110 | Job-like summaries without sufficient row-local duties. The reader never requests another API or borrows the public page as proof. |
| | 094, 103, 108, 114, 123 | Likely wrong positives. Respectively a menu, templates, role options, a contact form and toys. |
| | 085, 092, 119 | The first two contain HTML. The last looks like a jobs feed but the saved copy contains invalid JSON numeric syntax. Reject all three as saved. |
| No list (15) | 129 | Explicit no-open-positions text may qualify as empty. |
| | 137, 139, 143, 149 | Recheck negative labels. There are role cards, an application table or non-English openings. They may still lack sufficient proof in the saved pages. |
| | 125, 127, 131, 133, 135, 141, 145, 147, 151, 153 | No clear proof seen in the inspected excerpts. 127 shows a loading failure. Treat an unrecognized shell as invalid. |

For many links examples only one to three details were saved. Missing files cannot certify a complete list.
An inferred title from the URL, a service description and an employee story are not reliable hiring evidence.

## Implementation and limits

- `crawler/internal/platform/types.go:41,179` validates token, tenant and mode. The expanded
  exclusions apply to this platform. `crawler/internal/store/migrations/044_platform_careerpage.sql`
  dynamically extends `boards_platform_check` with `'careerpage'` on top of `042_enterprise_readers.sql`
  (`oracle`, `successfactors`). No columns or existing migration files changed.
- `crawler/internal/platform/careerpage/reader.go` uses the shared HTTP client and a fixed
  origin. All redirects are refused, including same-origin redirects and robots redirects.
  Use a final list URL; `resolve` upgrades same-host `http` links on an `https` base to `https`.
  Additional pages must be explicitly linked. A missing or rejected detail makes a partial list
  incomplete. If no candidate survives, the reader fails the board.
- `html.go` keeps `html`/`body`/`main` out of `chrome` filtering, checks
  all descendants in `simple` without treating `<li>` as a job heading, accepts page-wide apply
  evidence (ignoring search/filter forms and training-banner CTAs) alongside section duties or
  experience/job-type/location, allows address-only slug finding with detail-page title verification,
  groups opaque ID subpaths, checks `<aside>` apply CTAs on detail pages, decodes entities on
  JSON-LD `JobPosting` titles in `proveDetail`, and falls back to plain HTML when JobPosting JSON-LD
  is missing, broken or multi-posting.
- `json.go` parses a single JSON document (up to depth 16 for nested `pageData`/`content`/`job_openings`),
  handles ISO/text/epoch timestamps (`updatedAt`, `updated`, `modified`, `created`, `post date`, `"Dec 2025"`),
  accepts object/list-of-object `department`/`category`/`location`, tries candidate title keys in order,
  counts `>=200`-char descriptions containing duties/skills/experience cues as 2 fields, and falls back
  to the public career page (keeping the row) when an apply address is absent or unusable (`mailto:`,
  banned/HTTP external host, bare form name), while still rejecting menus, staff, products, courses, and emoji.
- `proof.go` removes singular `resource`/`service` false rejections while rejecting office-address/section headings,
  SEO plural-role + city service lines, and standalone `"Internship"`, strips leading symbols (`↡`) and
  numeric ID prefixes (`16265 - `), decodes HTML entities (`&#8211;`), retains plurals and bracketed
  suffixes (`Developers`, `Tester (QA)`, `( ASET )`), matches titles by containment or word agreement,
  extracts discovery-only slug candidates, and cleans/validates locations.
- `crawler/internal/store/extraction_migrate_test.go` expects `040,041,042,044` in `crawlerMigrationVersions`
  and tests storing `oracle`, `successfactors`, and `careerpage` boards after migrations via `assertNewPlatformsStored`.
- `crawler/internal/platform/careerpage/reader_test.go` includes `TestLinksTitleMatchingAndMarkupFallback`,
  `TestPageSectionsPageWideApplyAndEvidence`, `TestJSONTwoFieldsWithoutDuties`, `TestLocationCleaning`,
  `TestJSONExtendedPatterns`, and `TestPageTitlesPrefixesEntitiesAndServices`.
- `crawler/internal/crawl/run.go:772,1340` shares the 40-detail budget by employer domain across
  boards and retries. A matching stored signature reuses the description and worksite. The budget
  counts detail fetches, with the normal HTTP client's retry policy. Verification starts without a
  job cache. `crawl/convert.go:219` prevents shared application destinations from merging roles.
- `crawler/cmd/naukri247-inspect/careerpage.go:15` runs before client and credential setup.
  `TestInspectCareerFiles` checks rooted file access and the snippet limit.

## Open questions

- Should a summary-only JSON API ever qualify when the application form or duties are available
  only on a separate page? This implementation requires row-local evidence.
- Should a confirmed employer-owned second origin ever be allowed for detail pages? Currently only
  the list origin can be fetched. Off-origin links in a list can prevent complete confirmation.
- English role and proof cues will miss some headings and languages. A text-only change on a detail
  page without a changed list entry is outside the refresh signal. An unmarked page with no
  pagination or total cannot reveal a silently omitted page. Shared or ambiguous sections may be
  omitted. No claim of measured coverage is possible from reading alone.

## Live 168-page check (`6ad65d3`, 2026-12-26)

Measured via `check-live.sh` against `./inspect-old` on the 168 saved career pages (`pages/list.txt` not committed):

- **Summary**: `jobs [1714, 1745]`, `without place [420, 390]`, `changed titles 224`, `gone 14`, `new 45`, `still odd 30`, `lost a place 50`.
- **Choice on multi-place serialization**: Left `crawler/cmd/naukri247-inspect/careerpage.go` unchanged (joining multiple `platform.Location` entries with `" | "`), and kept readable place names (`Bangalore (Work from Office)`, `US - New Hampshire - Remote`, `Warrenville, IL (hybrid)`) intact.
- **`still odd` (30 rows — 29 real places + 1 source-page typo)**:
  - `Intellinum Technologies` (4): `"United States – Remote with limited travel"` (3 rows; `"UnitedStates"` on 1 row in source HTML), `"India -Pune (5 Days work from office)"` (`work` + >40 chars, real place).
  - `Cloudbyz` (2): `"Warrenville, IL (hybrid) or Bengaluru, India"`, `"Warrenville, IL (hybrid) or remote, US"` (real dual places).
  - `Baryons Software Solutions` (1): `"Bengaluru (work from office)"` (real place + work mode).
  - `Ampcus Cyber` (6): `"Bangalore (Work from Office)"` (4 rows), `"Bengaluru (Preferred) | Work From Home"` (1 row), `"Whitefield, Bangalore (Work From Office)"` (1 row; all real places).
  - `Pegasystems Worldwide` (7): `"US - New Hampshire - Remote"` (2 rows), `"Italy - Remote + 1 other locations"`, `"Germany - Berlin - Remote + 1 other locations"`, `"Canada - ON- TOR - Remote"`, `"US - Georgia - Remote + 1 other locations"`, `"US - Georgia - Remote + 5 other locations"` (all real places).
  - `ThoughtSpot` (1): `"Remote (New York, US) United States"` (6 words, real place).
  - `PlanetSpark` (6): `"Work From Home"` (4 rows), `"Gurugram, Haryana (Work from office)"` (2 rows; all real places).
  - `Gravita` (2): `"Birmingham, commutable from Birmingham, Worcester, ..."` (>40 chars, real place in source JSON).
  - `FuGenX Technologies` (1): title `"Pre-Sales Consultant/Business Development Associate/ Business Analyst {Pre Sales Team)"` (>90 chars and mismatched `{`/`)` literally present in the source HTML).
- **`gone` (14 rows — 7 non-jobs + 7 deduped/re-split rows)**:
  - Non-jobs (7): `PMO Manager Requirements` (Baryons), `Qualification of Leads` (Verificient), `Full stack development experience or understanding` (Verificient), `roles of Business Analyst` (Paltech), `Reporting to: Technical Lead` (Damco), `Full-Stack Engineering` (Riod Logic service card), `Category Select Category Business Development ...` (Codiant filter select).
  - Deduplicated / re-headed duplicates (7): `Cseidc Technologies` x3 (`Senior .NET Developer`, `.NET Developer`, `Senior Java Developer` — detail tables gained `Job Location: Riyadh, Saudi Arabia` via `th`–`td` pairing and deduplicated against the summary rows); `AppInventiv` x1 (`AI Engineer And Reseracher Noida, Uttar Pradesh` — summary card deduplicated against modal); `PlanetSpark` x1 (`Urgent Hiring | Sales Associate` — stripped to `Sales Associate` and deduplicated against matching `Sales Associate`); `Cashkaro` x1 (`Engineering Internship Gurgaon` — cell borders split header into actual role titles `DevOps Engineer Intern (AWS Focus)` and `MERN Stack Developer Intern`); `Infomerica` x1 (`Data Governance Analyst II` — duplicate removed).
- **`lost a place` (50 vs 58 on `./inspect-old` self-comparison)**:
  - `cmp.py` keys `pa` by `n(title)[:18]`, so any portal listing a duplicate heading or summary card without a location alongside a modal/second entry with a location (`Mirafra` 24 cards+modals, `AKM Global` 4, `Paltech` 2, `Pozibility` 1, `Verificient` 1, `Vrize` 1, `Dimensions` 1, `Pixdynamics` 1, `Aerlync` 1, `Infomerica` 1, `Ksolves` 1, `Rysun` 1) is counted even in an identity run (`58` on `./inspect-old`). Comparing `6ad65d3` against `./inspect-old`'s own `lost a place` leaves only 4 diffs: `Mirafra` `dftlead` (+1 duplicate card), `Rising Pharma` `researchassociates` (+1 unlocated duplicate), `American IT Systems` `devsecopssiterelia` (dropped non-place prose containing `remote`), and `Epsilon` `aspnetdeveloperrol` (dropped prose `"expanding our software's reach to every village in India."`).

## Visible measurement (`87e25f0`, 2026-12-25)

Measured via `check-visible.sh` on the 72 visible portals:

| Mode | Wanted | Found | Given | Extra | Notes |
|---|---:|---:|---:|---:|---|
| `links` | 54 | 49 (90.7%) | 53 | 4 | Misses: `001` truncated detail (`1`), `003` page title `— India` vs slug `chennai` (`3`), `043` full `<h1>` vs abbreviated expected (`1`). |
| `page` | 117 | 104 (88.9%) | 201 | 68 | Misses: `061`/`081` bullet lines (`2`), `063` testimonial (`1`), `071`/`073` HTML comments (`6`), `075` story (`1`), `077` product (`1`), `079` course (`2`). Extras are real jobs omitted by `expected.json` (`059`: 47, `057`: 10, `069`: 7, `071`: 4, `049`/`065`/`067`). |
| `json` | 80 | 80 (100.0%) | 79 | 0 | All 80 wanted titles matched; 0 extra. |
| `none` | 0 | 0 | 6 | 6 | `125` (`Tech Lead` template card + resume drop) and `137` (4 inline job cards with `mailto:`); all 13 empty/trap/unbacked portals gave 0. |

## Verification record

Edits used shell redirection, Python for text editing, and `gofmt -w` on changed Go files.
Read-only checks included `git status -sb`, `git diff --check`, source searches and inspection
of the permitted sample files. No local builds, tests, database, live career requests or browser.
CI runs on branch pushes. The actual workflow commands are in `.github/workflows/crawler.yml`.
The initial test-only commit was `bf9d781`. Intermediate crawler runs 51809733692, 51809955223,
51810159204 and 51811166903 were superseded by later pushes. In the canceled integration run,
the inspector, crawl and reader packages passed before the repository seed failure.
Used `gh run watch 51810159204 --interval 20 --exit-status`,
`gh run watch 51811166903 --interval 20 --exit-status` and
`gh run watch 51811372363 --interval 20 --exit-status` with explicit run IDs.

[Run 51811372363](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51811372363)
tested `3faab5f19ab1fa3d68fbb60717e18967ab03d876`. The job log was inspected with
`gh api repos/yashkumarvaibhav/naukri247/actions/jobs/160177051879/logs`. Vet and staticcheck
passed, gosec reported zero issues and govulncheck found no vulnerabilities. In
`go test -race ./...`, the only reported failures were `TestFreshExtractionMigration`,
`TestUpgradeFrom003PreservesRows` and `TestMigrationFillsPlatformGapAfter016`. They all compare
the recorded migration list against `crawler/internal/store/extraction_migrate_test.go:12`.
The recorded list includes 041 and the constant ends at 040. The workflow skipped its later
benchmark, extraction, publication and cross-build steps. The expectation was previously updated
for 038, 039 and 040. Hiding the version or changing the migration runner would invalidate the check.
