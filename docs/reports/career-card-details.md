# Career cards and publication dates

## Progress

- Complete on `task/career-card-details`. [Actions 51989446624, attempt 5](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51989446624/attempts/5)
  passed on code `7fc2af1`. The final report update changes documentation only.

- Started at `b2517bb` on `task/career-card-details`. The first synthetic commit
  `c0b0331` reproduced stub acceptance and false freshness in Actions 51985858070.
- 51986718970 stopped at vet. Retained `cb82aab`, added follow-up fixtures in
  `a88ce01`, and pushed the unused import fix in `087704e`. Run 51987929032 reached tests.
- Run 51987929032 reproduced the follow-up cases. Its existing title test also caught a heading overwriting parsed experience. Detail metadata now skips blank lines and preserves title-derived experience.
- Added scoped detail reads, stable listing IDs, publication evidence and a separate
  recovery command. No live requests, database access outside Actions fixtures, deployments or repairs.

## Reader audit against b2517bb

Compared the previous publication assignments and parsers with the changed paths in
`crawler/internal/platform`. This is a code and synthetic fixture audit. It does not
measure coverage or date accuracy on production boards.

“Aliases” means explicit camel or snake case publication fields on that job, including
`publish_date`, `publishDate`, `published_at`, `datePosted` and `postingDate`.
“Scoped HTML” includes job attributes, labelled dates, posting-specific time and
microdata, matched JSON state and a complete day in the element immediately below the
job heading. A page timestamp is weakest and needs a proven single detail.
All readers reject placeholder years, ambiguous unsupported dates and relative ages.

| Reader | Primary field or evidence | Fallback | Excluded or unknown |
|---|---|---|---|
| Career page, page | Own section or proved direct detail | Scoped HTML, matching JobPosting or streamed state | Neighbouring jobs, footer, unproved details |
| Career page, links | Detail JobPosting or scoped HTML | Own card date | Other cards, general list metadata |
| Career page, JSON | Original publication or row aliases | Labelled description | Generic creation, date, edit and start fields |
| Greenhouse | `first_published` or explicit original field | `published_at`, aliases or matching detail | `updated_at` alone |
| Lever | `publishedAt` or aliases | `lever.createdAt` as conservative lower bound | No valid timestamp |
| Ashby | RFC3339 `publishedAt` (last publication) | Legacy `publishedDate`, aliases | Invalid current stamp without fallback |
| Workday | Detail `jobPostingInfo.startDate` | Absolute `postedOn`, `datePosted`, `postedDate`, aliases | Today, yesterday, exact-looking or approximate day ages |
| SmartRecruiters | `releasedDate` | Aliases | Robots restriction remains, no repair requests |
| Workable | `published_on` | Aliases | Missing publication |
| Eightfold | `postedTs` in seconds | Matching position detail, aliases | Creation and update timestamps |
| Phenom | `postedDate` including compact zone | Requisition-matched JobPosting or validated embedded job | Created, updated and end dates |
| Freshteam | Matched JobPosting `datePosted` including UTC text | Scoped HTML on list card and detail | Wrong tenant or job, unverified detail |
| Zoho Recruit | Explicit publication or `Date_Opened` | Unique matching detail record, scoped HTML or description label | Duplicate or mismatched record |
| Keka | `publishedOn` | Aliases or description label | Year one, `publishedSinceDays` |
| Recruitee | Feed `published-at` | `published_at` | No valid feed stamp |
| Teamtailor | RSS `pubDate` | Existing RFC1123 variants | Invalid required feed data still fails safely |
| JSON-LD | Each JobPosting's `datePosted` | Publication aliases, labelled description | `validThrough`, unrelated objects |
| JSON-LD Radancy and Paradox | Verified JobPosting as above | Same object only | Unverified detail |
| Enterprise Radancy | JobPosting `datePosted` | Aliases | Ambiguous JobPosting |
| Oracle | `ExternalPostedStartDate` | `PostedDate`, aliases | Generic start date |
| SAP SuccessFactors | Classic job date, explicit detail field or JobPosting | Posting labels with locale-aware numeric parsing | Ambiguous day/month without locale |
| RippleHire | `jobPostingDate` | Aliases | No publication in matching record |
| BambooHR | `datePosted` | Aliases on job opening | Missing posting date |
| Breezy | `published_date` | Aliases or detail JobPosting | Generic modification fields |
| Kula | Verified detail JobPosting | Same-object publication aliases | No job-specific date |

The deliberate reductions from the base are Greenhouse edits, Workday relative ages,
placeholders and the career JSON fallbacks that do not establish publication. Those
include `created*`, `updated*`, `modified*`, `lastModified`, `lastUpdated`, generic
`date`, `startDate` and month-only values that formerly manufactured the first day.
Structural field counts remain separate. Explicit original dates outrank republication.
Unresolved contradictions or failed job binding can also withhold an unsafe value.
Lever creation is the only creation fallback. It may predate public availability.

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
| `conflict` | Evidence disagrees with itself or a protected stored value. Review separately. |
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

## Implementation and remaining limits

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
