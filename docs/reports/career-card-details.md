# Career cards and publication dates

## Progress

- 2027-01-01 — Live replay of `495c8051` still gave zero jobs. In `00a8a1ba`, `jobLinks` set `fromSlug` even for visible card titles. Keep strict proof for URL guesses and newly inferred titles, and restore ordinary proof when the original links reader agrees.
  Later `scopeDetail` conflicts include navigation, a dialog, an editorial link and an employment path. Keep heading isolation and allow punctuation in the selected wrapper. The button rule alone cannot explain all seven results at `087704e3`.
  From `crawler/`, run `NAUKRI247_LINKS_PAGES=/path/to/pages go test ./internal/platform/careerpage -run '^TestSavedLinks$' -count=1 -v` for p1–p7 (3/3/5/5/6/11/9 expected). Local replay reserved to owner.
  Test-only `4a2085a9cb49cd80eefac1601cd468366b20bff9`, [run 53036118016, crawler / other](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53036118016/job/164224200819) failed all seven `TestLinksVisibleCardTitle` layouts at `details_test.go:297` with “invalid careers portal”.
  Test-only `86354dfebf6f427af5bd38dd9fff564694128688`, [run 53030677713, crawler / other](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53030677713/job/164206038098) failed at `details_test.go:255` with “invalid careers portal” for whole_card, action and linked_title.

- 2026-12-27 — Entry boundaries and duplicate renderings from `55c06a3`.
  Test-only commit `e5730df` adds four transformed saved lists and a fifth
  example from the written expectations.
  [Actions 52056110379](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52056110379)
  passed the static checks and failed at the test step. Step status alone
  does not identify failing cases. `6a4fb52` bounds the entries and adds
  a separate local-evidence test. `b30542a` checks panel ownership and groups
  repeated renderings. Run 52057284823 was superseded. Run 52057310001
  failed at the test step. `4ddfbbc` adds check annotations for failed
  synthetic rosters. In run 52058372387 the annotations showed the five
  tab rows with extra text and the 26 direct detail results with the list
  facts. The later Apply form had replaced the download card boundary.
  The featured test expected another list's metadata from a template whose
  sidebar is excluded. `5db88e8` keeps the boundary and checks this list's
  own place and years.
  [Actions 52059498750](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52059498750)
  passed on `5db88e8177da61f094670786f8d2f02a4e77f746`, including vet,
  staticcheck, gosec, govulncheck, the race suite, classifier benchmark,
  extraction sample, publication preview and company calibration, and Linux
  amd64 and arm64 builds. The subsequent commit is documentation only.
  [Fixture counts and limits](#entry-boundaries).

- 2026-12-27 — Saved layout follow-up from `05fc0b8`. Test-first commit
  `c4568ad` passed static checks and failed at the test step in
  [Actions 52040410555](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52040410555).
  The step status does not identify individual failures. No logs were read.
  `b6775bf` handles the HTTP response and employer budget. `669e91e` reuses
  the existing waiting queue and reports server stops. `99ca563` associates
  headings and panels and checks place evidence. `4d2bcde` adds mixed
  redirect coverage, competing labels, curl connection errors and checks
  for conflicting facts across repeated destinations. Intermediate runs
  were superseded under the existing workflow concurrency rule.
  [Actions 52041716264](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52041716264)
  passed on `4d2bcde13d942ddd96fb83587146fcbda7c20d82`, including vet,
  staticcheck, gosec, govulncheck, race tests, classifier benchmark,
  extraction sample, publication preview and company calibration, and
  Linux amd64 and arm64 builds. The following commit is documentation only.
  [Case details and verification](#saved-layout-follow-up).

- 2026-12-27 — Request timeouts after `46bd70e`. Test-first `f9f46b5` passed
  static checks and failed at the test step in [Actions 52031444385](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52031444385).
  No logs were read to attribute individual failures. Fix `4d24677` passed
  [Actions 52032426434](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52032426434),
  including race tests, sample and calibration checks and both Linux builds.
  The board context now decides cancellation and expiry. Synthetic requests
  use a 150 ms client limit. One slow second page keeps all three jobs and
  uses the first and third details. Two timeouts close the employer's remaining
  detail budget across lists and late passes and log `detail_issue=timeout`
  without a refusal or challenge. A fresh crawl can retry the cards. Tests
  also cover wrapped pacing timeouts, offline errors and an expired board.
  Local formatting and checks used `gofmt` and `git diff 46bd70e --check`.
  Watched `gh run watch 52031444385 --interval 45 --exit-status` and
  `gh run watch 52032426434 --interval 45 --exit-status`. Only Actions ran
  builds and tests. No live employer requests or external database access.

- 2026-12-27 — Optional job page refusals. Starting from `14717fc`, pushed
  synthetic regression tests in `e47491a`. [Actions 52028896500](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52028896500)
  failed at the test step. No logs were inspected to attribute individual failures.
  `ea986dc` adds wrapped context and late-pass tests. `4a1292d` carries a refusal
  on the result and closes the employer's shared detail budget. `9bc79d1`
  reports it in the board line and failure list and counts challenges.
  The successful list still supplies postings, closing decisions and freshness.
  A robots exclusion adds only a note. Cancellation and expiry abort the read.
  The second-page fixtures expect one list and two detail requests, or only
  one detail request when robots excludes the second. The separate late-pass
  fixture checks another board of the same employer and an unrelated employer.
  Local checks used `gofmt` and `git diff 14717fc --check`. Only Actions ran
  tests and builds. No live employer or external database access.
  Watched with `gh run watch 52028896500 --interval 45 --exit-status` and
  `gh run watch 52030134424 --interval 45 --exit-status`.
  [Actions 52030134424](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52030134424)
  passed on `9bc79d1`, including static checks, race tests, sample and calibration
  steps, and Linux amd64 and arm64 builds. The following commit is documentation only.

- 2026-12-27 — [Actions 52024625895](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52024625895)
  on `fbf4620` caught two issues in `TestQueryCards` and `TestCardTitleBoundaries`.
  The watch was `gh run watch 52024625895 --interval 45 --exit-status`.
  Include the returned title and breadcrumb in comparisons of repeated pages.
  Pass the verified heading spelling to the existing publication reader and retain
  the listing spelling for storage. No date parser or storage changes.

- 2026-12-27 — Test-first commit `d4451f9` reached the race suite and failed in
  [Actions 52023459500](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52023459500).
  The numbered watch was `gh run watch 52023459500 --interval 45 --exit-status`.
  `2d61424` separates listing and enrichment, `f3ddb26` adds further regression
  fixtures and `6d9724f` adds title proof, content checks and metadata extraction.
  Later pushes supersede the intermediate runs under the task workflow's
  existing concurrency rule. Use the exact final commit's Actions result.
- 2026-12-27 — Continuing from `1041a31`. Added synthetic page layouts, proof failures, duplicate responses and protection stops before implementation. Publication rules are unchanged.

- 2026-12-27 — Optional page links, WordPress dates and nested facts complete.
  [Actions 52004253788](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52004253788)
  passed on attempt 1 at `c1b0dd0765567298581c25b87dbb80edf8630d78`.
  The follow-up report commit changes no crawler code.

- Optional page links and WordPress follow-up. Synthetic tests landed first in
  `5e6607a` for [Actions 52003195228](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52003195228).
  Added cache, identity and PostgreSQL checks for optional actions.

- 2026-12-27 — Earlier repost iteration complete. [Actions 52000662799](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52000662799)
  passed on the first attempt at `7e8d86ce755238012322c345233fdc4b25133cb7`.
  The subsequent commit only records the verification in this report.

- Repost follow-up on `task/career-card-details`. Merged `origin/main` at `c677081`
  once in `1380b4b`, including its database-trip test and upstream roster. The
  seed file is identical to that main revision. Regression commit `43e04b0`
  started Actions 51998930315 before implementation.
- Prior iteration. [Actions 51989446624, attempt 5](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51989446624/attempts/5)
  passed on code `7fc2af1`. The next commit updated only the report.

- Started at `b2517bb` on `task/career-card-details`. The first synthetic commit
  `c0b0331` reproduced stub acceptance and false freshness in Actions 51985858070.
- 51986718970 stopped at vet. Retained `cb82aab`, added follow-up fixtures in
  `a88ce01`, and pushed the unused import fix in `087704e`. Run 51987929032 reached tests.
- Run 51987929032 reproduced the follow-up cases. Its existing title test also caught a heading overwriting parsed experience. Detail metadata now skips blank lines and preserves title-derived experience.
- Added scoped detail reads, stable listing IDs, publication evidence and a separate
  recovery command. No live requests, database access outside Actions fixtures, deployments or repairs.

## Entry boundaries

The previous title lookup could return the section being examined. Absorbing
itself marked the entire entry as skipped. A tab control could also attach a
different title to the preceding section. The reader now closes complete
entries at their container edge and checks identity before joining panels.
It keeps the first position and longest rendering without concatenating
previews. Existing tests still protect independently described vacancies
and the explicitly wired popup with a regional caption. No request,
redirect, pacing, refusal, location or date parser changed.

Only the designated pages directory was used for external input. I checked
`EXPECTED.md`, `INDEX.tsv` and the HTML there. An in-memory Python transform
kept job subtrees, field labels, controls and link shapes. It replaced titles,
facts, URLs and prose, removed contacts and scripts, and added row markers.
The test reads these invented fixtures with an in-memory loader. It checks the
ordered titles and exact byte lengths after folding whitespace for the four
inline examples. Distinct markers catch a body assigned to the wrong title
even if two descriptions are the same length. The featured example checks
the full ordered list, direct URLs, location, experience, a lower bound on
every description and exactly one detail read per destination.

| Case | What the supplied HTML shows | Fixture |
|---|---|---|
| Worksent | The file has **12** accordion items including the final SOC Intern, although the hand count is 11. Each place precedes its title. | `entries` covers all 12 with a start and end marker, their own place, 1,264–3,631 bytes each and no detail requests. |
| iSteer list-now | The six country tabs have 15 + 1 + 1 + 2 + 3 + 1 cards. The rotating “Lead” is outside them. A one-word title has local years and place. | `tabs` covers all 23 raw rows, including 15 in the first tab. Each has only its own 72–90 bytes and posting label. This is before downstream filtering. The previous 14 kept jobs are a separate measurement. |
| InfoBeans | Three featured Apply links repeat table destinations with an added slash. | `featured` has three featured cards and 26 rows. All 26 jobs use their pages, including the three repeated jobs. Two equal titles on distinct links remain separate. |
| Dimensionslive | The folder and index contain no matching HTML. Only the written example was available. | `repeats` models three copies of a role and two of a trainee position. It expects the longest text for each and excludes unit and count headings. Original markup remains unverified. |
| Indel Money list-now | “Job Title: PHP Developer (CodeIgniter)” and “Internship Opportunity” are strong text under Job Description within the PHP Developer and Internship Opportunity - All Departments slides. Neither has a separate card or application route. | `slides` covers 19 slides including those two parent jobs with the embedded wording in their text. |

The saved pages were inspected only. No live site or database was queried.
These are parser checks on transformed inputs. The historical admission counts
and full source-text lengths at `1041a31` cannot be certified from this evidence.

Local checks used `gofmt -w` on edited Go files and `git diff 55c06a3 --check`.
All tests and builds ran in the existing crawler task workflow. To locate
the run use `gh run list --commit "$(git rev-parse 5db88e8)"`. I watched
`gh run watch 52056110379 --interval 45 --exit-status`,
`gh run watch 52057310001 --interval 45 --exit-status`,
`gh run watch 52058372387 --interval 45 --exit-status` and
`gh run watch 52059498750 --interval 45 --exit-status`.
Used step results and check annotations only. No run logs were read.

## Saved layout follow-up

I inspected the supplied `EXPECTED.md`, `INDEX.tsv` and HTML in the designated
pages folder. An uncommitted Python helper outside the crawler extracted
selected job subtrees, kept their markup, selectors, labels and URL shapes,
replaced content and hosts, and stripped scripts, styles, images and contacts.
Only the transformed fixtures are in `careerpage/testdata/layouts`. For the
three lists without a saved job file, the job fixture is the embedded subtree.
The test inserts it back at its original position. Several synthetic jobs
reuse a single transformed detail template with the corresponding new title.

The checks compare row count and order, exact titles, URLs, shared-link flags,
place lists, experience strings and per-row minimum description lengths.
All checks below passed in Actions 52041716264. The counts measure the
transformed fixtures. Live admission counts and complete before-and-after
replays on the original pages remain unverified.

| Saved case | Verified fixture result |
|---|---|
| Legitquest | `posting` gives all seven rows individual links and the place after the split label. Separate tests keep the list place if the value is unusable. No classifier changes or live tech count. |
| InfoBeans | `overlay` sends a 301 through an in-process HTTP server. The mixed test uses two direct links and sixteen one-hop redirects, 34 budget slots for 18 final URLs. |
| Xanthus | `panels` pairs seven cards with distant dialogs, including one whose heading differs. Four other openings remain. All 11 rows have description length floors. |
| Indel Money | `tiles` uses 13 transformed slides from the 19 in the saved carousel. The state filter and job description caption produce no rows. A separate test checks a repeated title inside the description. |
| Pinmicro | `categories` uses all ten cards from list-now. Frontend Developer, iOS Developer, QA Engineer, System Architect and Software Test Engineer are present in that file. The saved System Architect and QA Engineer details say expired. The fixture checks both a proved detail and an expired response with list fallback. |
| Agnisys | `accordion` keeps seven job headings including the transformed senior R&D opening. Full job description stays in the body. |
| CittaSolutions | `query` checks all 24 query links on successful responses. Three 522s stop requests with 24 list rows intact. A separate mixed-error test checks recovery, four five-second waits and the 18 unrequested cards going first next time. |

The original no-redirect client returned an error before exposing Location to
the reader. Only the optional page context now asks Go to return that response.
The reader validates the target and reuses the same client for the second
request. Robots and other readers retain their prior redirect policy. The
reader uses a new page signature so cached exclusions based on label fragments
do not persist. Rechecks share the 40-request cap. The existing board queue
stores deferred IDs, including openings filtered later in the crawl. A server
stop adds `detail_issue=server` to the successful board line. Timeouts,
refusals and publication evidence still use their existing rules.

Local work used HTML and source inspection, `git diff 1041a31` scoped to the
reader, `gofmt -w` on edited Go files and `git diff 05fc0b8 --check`.
Builds and tests ran only in the task workflow on GitHub Actions.
Use `gh run list --commit "$(git rev-parse HEAD)"` on a crawler revision.
I used `gh run watch 52040410555 --interval 45 --exit-status`,
`gh run watch 52041476188 --interval 45 --exit-status` (superseded)
and `gh run watch 52041716264 --interval 45 --exit-status`.
The workflow runs `go test -race ./...` with its existing service fixtures.
No employer requests, separate database access, release or data repair.

## Page card follow-up, 2026-12-27

All 15 examples use `page`. I inspected the supplied HTML and its two index files.
Only invented fixtures run in Actions. No saved page or employer-specific rule
was added to the repository. These are expected outcomes from the structures,
not a replay of the saved files or a measurement on other employers.

The previous reader discarded cards with more than one title or destination,
skipped long inline sections, required certain detail links to succeed and
propagated protection failures. Title proof also used two different comparisons.
The broad one could accept a different job and the strict one rejected harmless
typography. A wrapper with a differently punctuated heading could be stripped as
a recommendation. Finally, metadata could fall outside the first seven lines.

The page reader now builds the list before probing. One card can have multiple
links and one opening can appear in several layouts. A separate Details action
wins over Apply. Distinct roles or conflicting worksite facts disqualify a common
destination. Detail text, years, place and publication evidence are applied
together after title, content and repeated-response checks. Protection stops
the probes. The list still supplies the jobs. The existing links-only reader,
request client, publication parser, recovery and storage rules remain in place.

| Saved list | Expected reader behavior and evidence |
|---|---|
| anandrathiit | Read the whole link once despite the repeated overlay title. Read years and place from adjacent icon cells. |
| apphienz | Follow the nested button and use the developer page's prose. Keep the analyst card inline because the saved heading omits a title word. |
| codiant | Use the job description and experience above the separate related openings section. |
| fininfocom | Prefer Details beside Apply Now and use the small location and skills headings. Collapse repeated tabs. |
| ideas2it | Use the matching hero heading, work and skills sections inside the header and nearby years and city. |
| infobeans | Pair the empty row link with its local heading. Deduplicate featured rows, normalize dashes and bind files 2 and 3 to the sales manager and finance consultant shown on the pages. |
| kamedainfologics | Follow matching title and Read More links even with substantial inline text. Take the labelled city and experience. |
| pega | Associate the title link and combined action across custom elements. Use the work and candidate sections and the labelled location. |
| pinmicro | Use the active DevOps job and its structured description. The architect and QA files contain expiry notices with no description, so retain the list rows. |
| xtrastaff | Follow the arrow action and read the role overview, required experience and remote region. |
| cittasolutions | Keep each query ID. Corroborate short technology titles using local facts and secondary headings. The supplied 1002 page states 3 to 5 years. |
| experionglobal | Keep whole-card URLs and list facts without sending a disallowed detail request. The snapshot contains 24 linked rows. The synthetic protection case covers 25 plus two other cards. |
| exacoreitsolutions | Skip the role-parameter form links. All three files show the same job. |
| isteer | Leave inline descriptions and the shared URL intact. Skip PDF downloads and the application form. |
| dasinfomedia | Keep accordion jobs on the list. Service navigation and sales pages supply no job detail. |

### Verification of page cards

Local work used read-only source and HTML inspection, gofmt for the edited Go
files, `git diff --check`, Git commits and pushes. All test and build commands
run only in Actions using the existing crawler workflow listed under Verification
below. The task branch runs it for crawler changes. Locate the run with
`gh run list --commit "$(git rev-parse HEAD)"` and pass the returned numeric ID
to `gh run watch` with `--interval 45 --exit-status`. There was no live crawl,
external database access, seed change, deployment or data repair.

### Scope and limits

A signature hit reuses a completed positive or negative decision. A changed
detail behind an unchanged card can remain invisible. Inconclusive transport
errors and budget deferrals can retry. Repeated response detection compares
the visible bodies, document titles and breadcrumbs fetched for different titles in one pass. It cannot compare
unread pages or responses from earlier runs. An absent field stays absent
unless the listing already provided it. The reader does not execute scripts.

## Reader audit against b2517bb

Compared the previous publication assignments and parsers with the changed paths in
`crawler/internal/platform`. This is a code and synthetic fixture audit. It does not
measure coverage or date accuracy on production boards.

“Aliases” means explicit camel or snake case publication fields on that job, including
`publish_date`, `publishDate`, `published_at`, `datePosted` and `postingDate`.
“Scoped HTML” includes job attributes, labelled dates, posting-specific time and
microdata, matched JSON state and a complete day in the element immediately below the
job heading. A page timestamp needs a proven single detail. Job creation ranks below publication evidence.
All readers reject placeholder years, ambiguous unsupported dates and relative ages.

| Reader | Job publication field | Fallback | Repost audit and limits |
|---|---|---|---|
| Career page, page | Own section or proved direct detail | Matched embedded `createdAt` or `created_at` last | Merge local explicit dates. No sibling, footer or unproved detail evidence. |
| Career page, links | Detail JobPosting and scoped HTML | Own card, then matched creation last | Compare the card and detail within the same link. |
| Career page, JSON | Row aliases and labelled description | `careerpage.createdAt` last | Earliest explicit field within one record. No generic date, edit or start. |
| WordPress career JSON | Published REST job row under `/wp-json/wp/v2/`, `date_gmt` in UTC | Local `date` day when GMT is unavailable | One publication. Require `status=publish`, type, link, date and modified. Ignore modified as evidence. |
| Greenhouse | `first_published`, original publication metadata | `published_at`, aliases, matching detail | Compare explicit dates by ID. `updated_at` is correction evidence only. |
| Lever | `publishedAt` or aliases | `lever.createdAt` last | Reconcile explicit fields. Creation does not establish a repost. |
| Ashby | RFC3339 `publishedAt` | Legacy `publishedDate`, then aliases | Deliberate exception. Keep the documented last publication. |
| Workday | Detail `jobPostingInfo.startDate` | Absolute `postedOn`, `datePosted`, `postedDate`, aliases | Reconcile list and matched detail. Ignore ages. |
| SmartRecruiters | `releasedDate` | Aliases | Compare a matching detail ID when available. Robots restriction remains, no repair requests. |
| Workable | `published_on` | Aliases | Single record, reconcile explicit aliases. |
| Eightfold | `postedTs` in seconds | Matching detail, aliases | Removed the list-first short circuit. Ignore creation and updates. |
| Phenom | `postedDate` including compact zone | Requisition-matched markup and validated embedded job | Reconcile all three. Reject unrelated embedded IDs, end dates and changes. |
| Freshteam | JobPosting `datePosted` including UTC | Scoped card and detail | Compare only the matching tenant and posting. |
| Zoho Recruit | Explicit fields and `Date_Opened` | Unique matching detail, scoped HTML or description | Removed the list-first short circuit on details already read. Reject duplicate detail IDs. |
| Keka | `publishedOn` | Aliases or description label | Compare within the record and across matching split-location rows. Ignore year one and `publishedSinceDays`. |
| Recruitee | Feed `published-at` | `published_at` | Compare both names within one offer. No creation fallback. |
| Teamtailor | RSS `pubDate` | RFC1123 variants | One required feed field, no list/detail reconciliation. Invalid feed still fails safely. |
| JSON-LD | JobPosting `datePosted` | Publication aliases and description label | Compare within one object. Ignore `validThrough` and other objects. |
| JSON-LD Radancy and Paradox | Verified detail JobPosting | Same-object aliases | No list publication field. Keep existing identity proof. |
| Enterprise Radancy | JobPosting `datePosted` | Aliases | Compare within a unique JobPosting. Ambiguous markup fails. |
| Oracle | `ExternalPostedStartDate` | `PostedDate`, aliases | Compare list and verified detail fields. Ignore generic starts. |
| SAP SuccessFactors | Classic job date, detail field or JobPosting | Locale-aware posting labels | Compare list and detail even with an existing list date. Unsupported numeric orders stay unknown. |
| RippleHire | `jobPostingDate` | Aliases | Reconcile list and matched JobSeq detail instead of overwriting. |
| BambooHR | `datePosted` | Aliases on job opening | Compare list with verified job opening. Reject a different supplied opening ID. |
| Breezy | `published_date` | Detail JobPosting, aliases | Compare matching list and detail dates. Ignore generic changes. |
| Kula | Verified detail JobPosting | Same-object aliases | Single detail, no second list date. |

Within a proved job, differing explicit publication days select the earliest and
append `+reposted` to the winning evidence. The synthetic Phenom pair selects
2026-09-29 over 2026-11-25. The Breezy pair selects 2026-09-10 over 2026-12-12.
Equal instants expressed in different zones are one observation. A job-specific
date takes precedence over a title-adjacent day or page-level timestamp. Those
fallbacks do not prove a repost. The earliest known day can still be later than
the original if an employer publishes only its latest date.

A label can share a line with icons, comments or another fact, or stand beside
its value through nested wrappers containing a single fact. A one-item list can
wrap a time element. Intervening facts and multi-item lists stop this pairing. A missing value cannot skip over closing,
last, updated, joining, walk-in or validity labels. Both numeric orders are
validated. For example 28/10/2026 and 10/28/2026 both resolve to October 28.
An ambiguous 10/09/2026 casts no independent vote. Another bound date can
supply the day. The section boundary still stops evidence from another job.

The intentional exclusions versus the base are Greenhouse edits, Workday ages,
placeholders and unproved generic JSON fields such as `created`, `createdOn`,
`updated*`, `modified*`, `lastModified`, `lastUpdated`, `date`, `startDate` and
month-only values. Structural field counts remain separate. Only Lever and
employer career records have a creation fallback. Creation can predate public
availability. It never wins over a known publication or counts as a repost.

## Recovery runbook

Only for a later authorized operation. Use the configured crawler host, active roster,
normal signer and **existing crawl lock**. Hold that lock across the preview, review,
apply and verification for **one board at a time**. The CLI does not acquire the outer
lock. It does use the normal database writer lock and rechecks the source row, job,
first seen, hash, dates and single-source membership in a short transaction. Do not
run alongside a scheduled crawl. Never supply a URL from a stored job as a fetch target.

1. Choose the enrolled numeric board ID and an exclusive numeric job_sources row ID
   cursor, initially zero. Use the same board and range throughout the review.
2. Preview first, without database writes. The reader makes ordinary public requests
   with existing guards and no list validator. It bypasses cached proof only for
   selected career rows. Inspect job ID, numeric SourceID, source key, stored source
   and canonical dates, FirstSeen, Proposed, Evidence, Status and StoredAfterFirstSeen.
3. If approved, repeat with `--apply`. It reads the current evidence again. A preview
   is not a frozen manifest. Repeat preview to verify the result before advancing.
4. Save the last returned numeric SourceID only after a successful batch. Resume with
   that value as `--after-source-id`. A short batch ends the board. Retry the same
   cursor after a failure or uncertain commit. Keep partial and failed rows for retry.

```sh
naukri247 publication-dates --board-id "$BOARD_ID" --after-source-id "$CURSOR" --limit 20
naukri247 publication-dates --board-id "$BOARD_ID" --after-source-id "$CURSOR" --limit 20 --apply
naukri247 publication-dates --board-id "$BOARD_ID" --after-source-id "$CURSOR" --limit 20
```

Default 20 rows, hard limit 40, one reader pass per window, 30-minute deadline.
This path never calls ApplyBoard, migration, housekeeping or scheduling. It cannot
insert a job or change a source ID, confirmation, absence, ETag, saved reference,
classification, hold or first seen. Canonical and source timestamps plus the UTC
search day change together. The existing projection triggers maintain ready matching.
The ordinary `crawl --recover-publication-dates` command is still a crawl with normal
observation consequences and is not the preview.

| Preview status | Meaning and action |
|---|---|
| `fill` | A missing source or canonical date has uncontested evidence. Eligible for apply. |
| `correct_edit` | Original Greenhouse publication predates the matching stored edit. Eligible for apply. |
| `unchanged` | Both stored dates already agree to database precision. No write. |
| `after_first_seen` | Proposed day exceeds first seen in IST without accepted republication evidence, or is in the future. No write. |
| `unsupported` | A matched job has no usable public date. Preserve existing values. |
| `conflict` | Stored source and canonical dates disagree, a proposed date would replace a protected date, or evidence is unresolved. Distinct verified publication days alone do not cause this status. |
| `identity_conflict` | Source ID or normalized title differs. No write. |
| `shared_review` | A change could affect another source of this canonical job. No write. |
| `duplicate` | More than one returned posting has the selected key. No write. |
| `unverified` | Selected source absent from the reader result. No write or absence mark. |
| `detail_failed` | Ordinary detail request or proof failed. Retry later. |
| `partial_list` | Incomplete reader pass. The whole batch remains read-only. |

For example, if Greenhouse first published on 2024-05-20 and the old row contains
2024-05-21 from the exact same `updated_at` instant, a matching unshared source with
first seen on May 20 can move back to May 20. A changed edit stamp or absent original
cannot establish that correction. `StoredAfterFirstSeen` independently flags existing
late values, even when a fresh date cannot be recovered. Ordinary crawls never rewrite
populated dates. Explicit Ashby `publishedAt` may support a later fill as last publication.
No relative Workday estimate is reverse-engineered. Without original provenance, a
conflicting historic estimate or generic edit needs review.

## Earlier implementation and remaining limits at 1041a31

- Page mode also reads Apply variants and whole-card links. It checks for a
  single destination per card and a single card per destination before fetching.
  An empty or image anchor repeating the button URL is harmless. The crawler
  skips obvious form paths, including role-parameter forms, common links, login,
  mail, fragment and third-party destinations. No application is submitted.
- Optional requests use the existing reader and shared employer limit. A copy
  of the job receives new evidence only after a title match and duties on the
  same site. Form prompts cannot prove duties. A form-only or title-only
  response keeps the original inline text and shared address and gets its own
  signature. A normal cache hit costs no new detail read. Changed cards can
  be checked again. A temporary failure remains retryable and preserves a
  previously proved detail if one exists. Optional deferral keeps the complete
  inline listing. Required failures, incomplete lists and protection responses
  still prevent false confirmation.

- The page reader pairs a generic action with one local title and reuses the existing
  signed, paced, public-peer, redirect-refusing client. Inline sections without their
  own URL remain inline. The role's old title, location and listing experience feed
  the ID before the detail replaces any fields. Existing direct links can resolve
  same-title ties on subsequent observations. Indistinguishable old stubs without a
  prior direct URL have no historical evidence of which same-title link they meant.
- Ordinary success caches the listing signature, including detail-only locations
  restored on reuse. On subsequent passes the 40-detail employer budget goes to
  remaining new or changed rows. Repeated failures can consume the budget. A changed
  detail with an unchanged list is invisible to normal signature reuse. Explicit
  recovery revisits dates only. Use an authorized ordinary crawl for stub upgrades.
- No JavaScript runs. The reader handles valid JSON and serialized channel-1 Next.js
  object chunks. A changed renderer, ambiguous card, absent public field, unrelated
  recommendation or an unmatchable state record provides no reliable date. The
  crawler does not infer a calendar day from relative ages or the current time.
- Calendar days retain midnight UTC. The India date comparison is separate from
  the existing UTC job_search projection. Evidence types and conflicts appear in
  preview, without a provenance migration. Preserve previews externally for review.
- No API, sorting, matching, classifier, workflow, schema, seed or dependency changes.
  The existing view uses `listed_at = COALESCE(posted_at,first_seen_at)` and Newest
  uses `(listed_at,id)`. An older recovered date may therefore move a job down.
  Unknowns still sort by discovery. Putting all unknowns last or changing date
  display, cursor or filter semantics would require separate API/index and client
  work. The alert discovery window remains based on first seen.

## Verification

### Optional links and nested publication facts, 2026-12-27

- Watched `gh run watch 52003195228 --interval 35 --exit-status` on regression
  commit `5e6607a`. Actions reproduced the shared list address for a direct
  Apply link, the rejected whole-card link and missing WordPress and nested
  publication dates. The cache and protection checks also failed because the
  earlier reader never attempted the candidate.
- Watched `gh run watch 52004253788 --interval 45 --exit-status` on
  `c1b0dd0`. [Job 160791448059](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52004253788/job/160791448059)
  passed in 9m17s. All four static checks, the race suite, classifier and
  extraction samples, publication preview and company calibration, and both
  Linux builds passed. The careerpage race tests took 15.93 s and the store
  race tests took 273.15 s. Commands are listed below.
- The 42-candidate mixed fixture checks 40, then 2, then 0 requests for
  optional destinations, including a cached form and a separate inline job.
  The PostgreSQL fixture checks a held job through form-only reuse, direct
  detail reuse and retry after a 404, including the job and source IDs,
  source key, first seen, publication date, address and body.
- Only synthetic fixtures ran in Actions. No live employer requests, repairs
  or database access outside CI. A normal authorized refresh is still needed
  to apply direct links to stored jobs. An unchanged form signature will not
  discover a later form-to-detail conversion until the card changes or the
  cache is bypassed. The date recovery command only repairs dates.

### Repost follow-up, 2026-12-27

- [Regression run 51998930315](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51998930315)
  at `43e04b0` failed on the synthetic Phenom and Breezy reposts, missing creation
  fallback and label cases. Independently the store package timed out at 600 s
  during RoleRefresh. The watcher was `gh run watch 51998930315 --interval 40 --exit-status`.
- [Job 160779917088](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52000662799/job/160779917088)
  passed in 9m08s, watched with `gh run watch 52000662799 --interval 45 --exit-status`.
  All four static checks, the complete race suite with PostgreSQL, classifier
  benchmarks, extraction samples, publication preview and company calibration,
  and Linux amd64 and arm64 builds passed. The workflow commands are listed below.
  The store race package took 256.89 s. The verbose 20,000-job role refresh
  reported 16 database trips for 20,000 writes and two trips on the unchanged pass.
- `TestRepeatedOpeningPublication` covers the repeated-ID case. Where a reader
  already coalesces repeated rows, the date merge requires identical source keys,
  matching titles and compatible requisition IDs. Existing partial-list and
  duplicate diagnostics remain in effect. No new read requests were introduced.
- `git diff --check origin/main` passed. The merge brought in the upstream
  roster and role test, with no task edits to either. Evidence is from synthetic
  fixtures in Actions. No saved live employer files or external audits were read.

### Earlier iteration

Only GitHub Actions runs builds, lint, race tests and PostgreSQL fixtures. Local work
used source inspection, gofmt, git diff --check, git commits and pushes, and numbered
GitHub Actions watches. No external fixtures beyond the permitted shape were used.

- Code SHA `7fc2af161290349de20c1206eb7eecb4e13c3b32`. Superseded runs
  51989004999 and 51989016537 were cancelled. I requested cancellation of the
  first when it stalled without steps. Run 51989446624 was
  watched with `gh run watch 51989446624 --interval 40 --exit-status` and retried
  with `gh run rerun 51989446624 --failed` and numbered watches.
- Attempt 1 passed the reader and crawl tests but the store package reached its
  600 s timeout with the Zoho fixture active. Attempt 2 finished store in 268 s
  with a single cost failure (20,000 role refreshes in 11.51 s vs a 10 s limit).
  Attempt 3 timed out during setup for ReextractWithVectors. No thresholds,
  workflows or production pacing were changed for these failures.
- Attempt 4 completed the store package in 264.94 s with the same 20,000-write
  cost check at 11.15 s. Attempt 5 passed on unchanged code. The
  [successful job 160763017428](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51989446624/job/160763017428)
  took 10m52s. The store race package took 310.74 s. The separate verbose
  non-race cost step recorded 4.80 s for 20,000 writes and 1.34 s for zero writes.
  These measurements show variability. The failures do not establish its cause.

The green run executed the crawler workflow's checks below inside Actions.
The classifier and extraction entries use the workflow's existing named test lists.

```sh
go vet ./...
staticcheck ./...
gosec ./...
govulncheck ./...
go test -race ./...
go test -count=1 -v -run '^(TestLabeledBenchmark|TestCatalogHoldout|TestCatalogIncidentFixtures|TestSpotRelevance|TestRelevanceAuditRegressions)$' ./internal/filter
go test -count=1 -v -run '^(TestFixedSample|TestPublicSample|TestArchivedCoverage|TestAuditHoldoutYears|TestAuditHoldoutSkills|TestAuditFresher|TestTitleSeniorityAndSuggestions|TestClassifierCatalogFrozen|TestExtractionVocabulary)$' ./internal/extract ./internal/skills
go test -count=1 -v -run '^(TestCompanyLadderCost|TestReclassifyPreviewAndPlan|TestRemoteRelabelBatchPreservesPublicationAndMetadata)$' ./internal/store
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /tmp/naukri247-amd64 ./cmd/naukri247
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o /tmp/naukri247-arm64 ./cmd/naukri247
```
