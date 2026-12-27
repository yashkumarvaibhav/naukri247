# Posting dates across readers

## Progress

Follow-up complete. [Crawler 52090869679](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52090869679)
and [API compatibility 52090789689](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52090789689)
passed. The handoff commit is documentation only.

Follow-up from `303aee7` (D-238 to D-240). Tests `58de96c` and first fix
`6439127` were pushed before the other changes. Migration 048 now requires a usable effective
posting for posted-within, freshness and newness alike. Added regression coverage for
migrated and newly ingested nulls, estimated ages, recovery and undo. The API
columns, including date_period, and the grant boundary are unchanged.

The existing stronger-original path was confirmed. Added repost and repeat
coverage in `03bf3dc` and `0b4d048`, with selection changes in `67cd156` and
`bd31258`. Expiry tests `2cd0cf8` precede the aggregate fix `524ff43`.
No API, consumer, workflow or existing grant changed.

### Earlier verification at 303aee7

[Crawler run 52081560129](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52081560129)
passed on `06f2a6d`. [API compatibility run 52079217959](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52079217959)
passed on `42acdf4` with the pre-follow-up version of 048. API implementation,
grants, live checks and rollout remain separate.

Work started at `302ecc5` on `task/posting-dates-all`. The first synthetic test
push was `44c9d06`. The owner's correction in `5aefddf` restored the original
heading, metadata, creation and Ashby expectations. The additive SQL contract
started in `2481bb9`. The creation exception followed in `effb963`, the bounded
writer in `6de17fb` and the access boundary in `962a5c3`. The API rollout must
coordinate its role policy with the column grant in [SPEC §4](../SPEC.md#4-crawler-milestone-m1).

Resumed from `cc66275` with the four pending documentation edits intact. New
tests `ba7dae9` and implementation `d9d93e1` cover partial periods, duplicate
source order and a verified label replacing creation. `42acdf4` establishes the
048 column contract. A synthetic HCLTech failure isolated an unlabelled date
fallback below the heading. `2f09537` and `06f2a6d` cover and fix that case.
A marked posting end date, modification or deadline cannot act as a heading
date. The plain whole day and the metadata row remain supported.

No live job, employer, server, archive, production database or deployment was
accessed. All reader and database examples are synthetic. All build and test
execution belongs to GitHub Actions.

## API handoff and migration order

1. Install the final crawler schema through migration 048 before this crawler,
   preview command or API join runs. Keep old readers operating during installation.
2. Coordinate the API role allowlist with the jobs owner. Use the exact column
   SELECT and threshold function EXECUTE grants in SPEC §4. The migration grants
   neither automatically. Keep the base tables, group view and undo function private.
3. Check the grant as the API login and enable both matching paths, card and
   search reads together. Use date_period when date_value is null. Gate date filters,
   ranking and alerts before recovery. A crawler rollback can leave the additive
   schema installed. Keep the effective filters in place for previously classified jobs.

## What the dates mean

The raw source timestamp is `jobs.job_sources.source_posted_at`. The canonical
timestamp is `jobs.jobs.posted_at`. Search keeps `jobs.job_search.posted_on` as
the UTC day of that value. They remain compatible with the old projections.
The two new nullable `date_fact` JSONB columns retain the selected evidence
independently on each source and canonical job. Keys are `kind`, `source`, `date`,
`precision`, `approximate`, optional `creation` and optional `observed_at`.
Absolute values retain UTC display days, including date-only midnight encodings.
A floating date-time supplies only its displayed day. A raw timestamp carried
forward without proof cannot reveal its precision.

The effective contract is `jobs.published_job_dates`. It inherits visibility
from `jobs.published_jobs`. It never grants access to unpublished jobs or
source rows. Use the same join for the full and ready matching paths. A reader
can use the following projection, replacing the driving relation as appropriate.

```sql
SELECT p.id, d.date_kind, d.date_source, d.date_value, d.date_period, d.date_precision,
       d.approximate, d.first_seen_at, d.publication_instant, d.observed_at,
       d.after_first_seen, d.creation_cluster, d.raw_posted_at,
       d.effective_posted_at, d.posted_within_eligible, d.freshness_eligible,
       d.newness_eligible
FROM jobs.published_matching_jobs p
JOIN jobs.published_job_dates d ON d.id = p.id;
```

For posted-within use `d.posted_within_eligible AND d.effective_posted_at >= $1`.
For freshness require `d.freshness_eligible`. For new labels and alerts require
`d.newness_eligible` and use the original discovery window on `d.first_seen_at`.
Each eligibility flag now equals `effective_posted_at IS NOT NULL`. This excludes
first-seen-only dates, approximate ages, existence bounds, suspected imports and
late days. A recovery does not change discovery or create a new alert event.
Search joins on `d.id = q.job_id`. Existing `posted_at`, `listed_at`, search
days and matching snapshots alone cannot express these exclusions. The later
API and website release must consume the flags. No consumer was changed here.

| Effective kind | Interpretation |
|---|---|
| `posted` | A job-specific publication or an owner-approved fallback. If approximate, display the rounded unit without an exact time. A legacy raw date has source `legacy.posted_at` and precision `unknown` until verified. |
| `online_since` | Online since at least. Includes bounded ages such as 30+ days and verified creation clusters. Never eligible for posted-within, freshness or newness. |
| `first_seen` | First seen by us. The value comes from original first_seen_at, independently of the last confirmation. |

The initial reviewable threshold is `jobs.creation_day_threshold() = 5`. Group
stored canonical IDs by company and IST day of a verified creation-only date.
This counts one identity regardless of links or repeated ingestion. Neither
unverified same-day historical timestamps nor explicit postings count. The
read-time grouping covers the employer across boards and outside the 40-row
window. Crossing four to five reclassifies the older four with no metadata
rewrite. Once confirmed, the group survives routine expiry. Before deleting a
canonical job, 048 transfers one qualifying contribution to
`jobs.expired_creation_counts`. Only the company ID, IST day and count survive
there. The count is capped at five and retained until the employer is removed.
Deleting one source of a surviving job contributes nothing. Neither an explicit
posting nor a group below the threshold earns expiry credit.

Both the view and preview use `jobs.creation_day_counts`. With five creations,
losing one job leaves four live contributions and one retained contribution.
All four remain online-since only. Deliberately undoing a mistaken creation
on a different surviving job then leaves three live and one retained contribution.
The remaining three no longer meet the threshold. A stronger posting similarly
removes the corrected job from creation-only membership. A guarded undo still
refuses to restore a job that itself expired.

Preview projects the current stored group plus eligible
changes from this window. It cannot anticipate unseen future input. Repeat
earlier previews after completing a multi-window pass for final totals.

The observation clock anchors a relative age once. Minutes and hours round to
the India day after subtraction. Today, yesterday and N days retain day
precision. Weeks retain week precision. Months and years return only
`date_period` (YYYY-MM or YYYY) and leave `date_value` NULL. For example
“Posted 3 years ago” observed in 2026 IST gives 2023 with year precision.
Plus ages are bounds. Inputs above 59 minutes, 23 hours, 3,650 days, 520 weeks,
120 months or 10 years are ignored. The ceilings are conservative implementation choices.
304s do not recompute ages. Stored-only recovery does not use ages from old
text because the original observation time is absent.

## Evidence and limitations

- The [baseline reader matrix](career-card-details.md) describes the underlying
  connectors. The current owner decisions in SPEC §4 take precedence. Preserve
  job-local explicit aliases, structured fields and feeds, adjacent labels,
  matching heading dates and the first whole date in a metadata row. The
  Path Infotech shape is represented by the original 2026-08-19 fixture.
  WordPress still requires a published REST job entry. Single-detail page
  metadata includes article:published_time and datePublished. JSON-LD page
  fallback requires one record with an explicit matching URL outside ItemList.
- A job record's verified createdAt or created_at is the last absolute fallback.
  Stronger job-local labels replace creation even when the publication is later,
  subject to first observation. Once verified, a posting cannot revert to a
  creation-only date. A later last-publication observation or non-original
  `+reposted` winner cannot promote the fallback. A first-publication field
  carrying the same suffix still proves the original. Across explicit posting
  dates keep the earliest and prefer original provenance on an instant tie.
  This includes Lever and employer career JSON or matching embedded job state.
  A company, template, generic page clock, edit, closing date or discovery
  timestamp cannot create a posting date. A bare unrelated calendar mention
  in a body is insufficient. Retain the earlier explicit observation across
  repeats. Missing evidence and approximate dates cannot clear raw dates.
- Freshteam already binds JobPosting URLs to tenant and posting ID, accepts UTC
  timestamps and refuses duplicate matching details. A newer publication or a
  prior writer could explain a historical late date. Neither is proven for the
  58 owner-reported rows. Report existing late days separately. New creation
  stamps and verified posting instants must pass first observation, including
  within the day. Ashby's baseline raw last-publication exception is isolated
  from recovery and late dates are ineligible for all three public uses.
- Zoho accepts Date_Opened on the selected listing or unique matching detail.
  Keka retains publishedOn and split-location identity checks. Year-one dates
  stay invalid. A bounded publishedSinceDays can supply approximate evidence
  only in the absence of publishedOn. Do not interpret 739955 as a real age.
- HCLTech uses the SuccessFactors reader. The classic path reads jobDate.
  Sitemap discovery does not treat lastmod as publication. The verified
  detail parser now also accepts postingStartDate and jobPostingDate properties
  and Job Posting Date or Job Posted On layout labels. The locale parser still
  rejects unresolved numeric order. `TestHCLTechPublication` uses synthetic
  markup under careers.hcltech.com. The actual markup, feed availability and
  explanation for the owner's 240 undated jobs remain unverified.
- No production coverage delta was measured. The owner's starting figures
  were 1,869 missing of 20,034 shown and four posting labels among 148 sampled
  undated jobs. Neither that sample nor the 749 reported dated Lever jobs were
  fetched. Only source re-observation can establish missing provenance in many
  old rows. No Internet Archive reader or lookup was added.

## Bounded operation for a later authorized run

Use the normal crawler environment after migration 048. Hold the existing
outer crawl lock throughout preview, apply and repeat preview. Use one
enabled, non-quarantined roster board at a time. Supply its numeric ID as
BOARD_ID. Start with an exclusive numeric source-row cursor of zero. The
examples use four rows. Default 20, hard limit 40, timeout 30 minutes.

```sh
CURSOR=0
naukri247 publication-dates --stored-only --board-id "$BOARD_ID" --after-source-id "$CURSOR" --limit 4
naukri247 publication-dates --stored-only --board-id "$BOARD_ID" --after-source-id "$CURSOR" --limit 4 --apply
naukri247 publication-dates --stored-only --board-id "$BOARD_ID" --after-source-id "$CURSOR" --limit 4
```

Stored-only uses the retained title and attributable body without a signer
or reader requests. Omit `--stored-only` for the existing bounded reader pass
only when live access is authorized. That pass rechecks current evidence,
using the usual robots, pacing, host, detail and stop rules. Shared canonical
rows need review. Truncation prevents every write. The ordinary crawl recovery
flag remains a crawl, with observation consequences.

Stdout retains the row array. Stderr gives a per-system JSON summary by
projected kind, evidence and status with separate conflict, clustered and
stored-after-discovery counts. Review the IDs, Stored, SourceDate, FirstSeen,
Proposed, Fact, EffectiveKind and Status. Only fill, earlier, stronger and correct_edit
are writable. Historical Greenhouse edit correction still needs the matching
edit and earlier original evidence. A repeated identical application should
have no new BatchID. Advance with the last SourceID only after verification.
Retry the same cursor after errors. A short window ends the board.

Apply checks identity, content hash, dates, facts, first seen and single-source
membership under the normal writer lock. The transaction saves old source,
canonical and search values and both facts. The command does not touch
updated_at, source confirmation, misses, holds, links, descriptions, board
freshness or validators. Capture the returned BatchID for each applied window.
Undo newer windows before older overlapping ones.

```sh
naukri247 publication-dates --board-id "$BOARD_ID" --undo-batch "$BATCH_ID" --apply
naukri247 publication-dates --stored-only --board-id "$BOARD_ID" --after-source-id "$CURSOR" --limit 4
```

Undo calls `jobs.undo_publication(board,batch)`. It fails atomically if a job,
source, fingerprint, first observation, membership or applied date projection
changed. Investigate any failure before retry. Success removes the saved
before-images and returns a restored count. An already undone batch or wrong
board/batch returns zero. An uncertain commit can be located by the board and
source IDs in the crawler-only jobs.publication_undo table. Undo rows remain
until explicitly restored. No automatic purge or schema rollback was added.

## Verification

### Follow-up from 303aee7

[Crawler run 52090869679](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52090869679)
passed on `bd31258`. The numbered watch was
`gh run watch 52090869679 --exit-status --interval 35`. The race suite, linters,
classifier and extraction fixtures, publication preview and calibration, and
Linux amd64 and arm64 builds passed. The first push was superseded by the
expiry change, and the crawler run for the expiry commit was superseded by
the final provenance tie fix. No cancelled run counts as a pass.

[API compatibility run 52090789689](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52090789689)
passed on `524ff43` with the final migration, existing role policy, fresh schema
and connected checks. The numbered watch was
`gh run watch 52090789689 --exit-status --interval 35`.
`git diff --exit-code 524ff43 bd31258 -- crawler/internal/store/migrations`
confirmed identical migration files. `git diff --quiet 303aee7 -- crawler/internal/platform`
confirmed no reader or reader test changes in this follow-up.
`git diff --check 303aee7` passed. The separate API worker branch and any
production database were outside this verification. The retained expiry count
starts at installation and cannot reconstruct already-deleted historical members.

The only local operations were repository reads, editing, gofmt, git diff
checks, commits, pushes to the requested branch and GitHub Actions status
checks. No local build, test, database or crawl. No workflow or dependency changes.


### Baseline verification before the follow-up

The baseline comparison used `git diff 302ecc5 -U0 -- 'crawler/**/*test.go'`.
No original reader test lines were removed. The sole replaced test line adds
048 to the expected migration list. Lever and careerpage/details_test.go retain
their original assertions. This comparison and synthetic regression coverage
cannot establish per-job parity on a live catalogue.

The initial Actions test push was superseded before completion. Run
`52078223749` failed in the crawler test step. API run `52078045130` passed
its migration and API suite steps before the final 048 push superseded it.
Run `52079217919` failed in the test step. Failure-only synthetic annotations
in `52080522373` identified `TestHCLTechPublication`. No run logs were opened.

The previous handoff watches were `gh run watch 52081560129 --exit-status --interval 35`
and `gh run watch 52079217959 --exit-status --interval 45`. Both completed successfully.
Crawler Actions ran go vet, staticcheck, gosec, govulncheck, `go test -race ./...`,
the classifier benchmark, extraction sample, publication preview and company calibration
checks, and Linux amd64 and arm64 builds. API Actions verified the existing role,
fresh migrations, API suite and connected flows with the companion private.
The proposed new API grant and new consumer behavior were not exercised.
`git diff --exit-code 42acdf4 06f2a6d -- crawler/internal/store/migrations` confirmed
the migration is identical. `git diff --check 302ecc5` passed.
