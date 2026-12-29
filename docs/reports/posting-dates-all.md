# Posting dates across readers

## Progress

### Indented disclosure days and bare JOB references from 185b7674

Started clean on `task/posting-dates-all` at `185b767451a72d6d0b61cfe65257a1f8211fb740`.
The tests-only push `40fc5b60d8c6e9ef865c98acd096e766a41d5a8f` failed in
the race suite in [crawler 52538074273](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52538074273).
Four `TestReadDetailPublicationFields` annotations reproduced the misses.
The padded value, padded wrapper and `JOB123-456` returned no date.
`JOB-123-45-678 · Posted on: 21-07-2024` left an approximate yesterday in place.

On an ordinary career page, a publication label can take the adjacent
value inside `details` even when indentation exceeds the old field limit.
The additional pass allows 32 KiB of node data and 64 nodes, with the
existing depth limit of 10. It trims only the outside of one nonempty
text node, rejects internal line breaks and retains the 180-byte field
limit and the existing whole-day parser. It never joins date fragments.

The JOB prefix takes two to four hyphen-separated numeric parts, with
an optional hyphen immediately after JOB. The first part allows 1–20
digits and each following part 1–12. A separator such as `·` or `|`,
the posting label and an unambiguous day-first date must fit with the
reference on one line in one text node of at most 180 bytes. Only an
independently selected job can receive the day. Existing heading and
table checks still decide which evidence survives. Shared and cached
descriptions cannot complete a field. The source key, links, request
path, roster, closure rules and 048 discovery guard are unchanged.

Implementation `0f522f746e52a85f89e40e8c91dc91c3393698fb` passed
[crawler 52540529468](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52540529468)
on the first attempt. Vet, staticcheck, gosec, govulncheck,
`go test -race ./...`, the classifier benchmark, extraction sample,
publication preview and company calibration, and Linux amd64 and arm64
builds all passed. Only documentation follows this tested revision.

Used `gh run watch 52538074273 --exit-status --interval 30` and
`gh run watch 52540529468 --exit-status --interval 30`, run metadata and
failure annotations. Local checks were Go formatting and
`git diff --check 185b767451a72d6d0b61cfe65257a1f8211fb740`.
No local builds or tests, live requests, data changes, installation or
deployment. The earlier connected API fixture reset failure remains
outside this change and was not retried. Live coverage is unknown.

### Ordinary HTML fields and the 048 discovery cutoff from 9c6e9ce4

Started clean on `task/posting-dates-all` at `9c6e9ce4862415b204e6335fae5b6c594dc69684`.
The tests-only push `ab501a46` failed in the race suite in
[52526488858](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52526488858).
The annotations showed two missing detail days, a month estimate and yesterday
winning over exact dates, and a date accepted without a matching title.
They did not expose an independent SQL failure. The same push included the
047 migration fixture. The implementation push ends at `5e7fadbe`.

The ordinary reader keeps label evidence separate until a matching job heading
or a single title row establishes ownership. A brand heading supplies no proof.
A table title cannot validate another table or page metadata. Skip competing
titles, nested tables with uncertain ownership, unrelated roles, hidden fields,
deadlines and ambiguous order. An adjacent disclosure field may supply a day.
A bounded job code must be separated from the posting label and cannot select
a job. Inline strong labels use their immediate value within the same section.
Merge those days after building the original duplicate key. A cached description
cannot restore lost HTML boundaries. No new detail request or flattened fallback.

In uninstalled 048, a raw stamp at or before discovery passes the clock check.
Missing and unknown precision have no exception. A literal day can be encoded
at UTC midnight after discovery on that India day. Later days still fail and
only they set `after_first_seen`. All three eligibility flags use the effective
posting guard. A withheld stamp remains raw and the listing falls back to
original discovery. The 16 synthetic rows cover both sides of midnight IST,
equality, precision, Workday and a lower bound. No historical row was repaired.

On `5e7fadbe78124bcbdaa8c6242a0d84f4f829f07a`,
[crawler 52529231479](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52529231479)
passed vet, staticcheck, gosec, govulncheck, `go test -race ./...`, classifier
benchmark, extraction sample, publication preview and company calibration,
and both Linux builds. [API 52529231521](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52529231521)
passed the crawler migration, grants, API suites and isolation steps. It failed
in “Production Worker connected accounts, profile, private jobs and privacy
(no skipped tests)”. The failure annotation reported exit code 1 without an
assertion or cause. No logs or artifacts were opened and no run was retried.

Used `gh run watch 52526488858 --exit-status --interval 30`,
`gh run watch 52529231479 --exit-status --interval 30` and
`gh run watch 52529231521 --exit-status --interval 30`. Checked run metadata
and annotations, formatted Go changes and ran `git diff --check 9c6e9ce4`.
Only documentation follows the tested implementation. No local build or
test, live sampling, installation or deployment. Live coverage is unknown.

### Job-local text days from e417f155

Started clean on `task/posting-dates-all`. The tests-only push `19cbe484` failed
at the race-enabled test step in [52509806264](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52509806264).
The annotations identified `TestExactPublicationText`,
`TestDescriptionDayBeforePublishedAge` and `TestStoredPublicationTextDays`.
The two implementation commits `a27cacfb` and `9834fbef` were pushed together.
Use the combined revision. The first commit references the label matcher
introduced in the second and was not built independently.

On `9834fbef`, [52512024872 attempt 1](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52512024872/attempts/1)
passed the race suite, classifier benchmark and extraction sample. The separate
publication preview and company calibration step failed after 10m03s with
exit code 1. Both builds were skipped. The annotations gave no further
cause. After `gh run rerun 52512024872 --failed`,
[attempt 2](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52512024872/attempts/2)
passed on the same SHA, including vet, staticcheck, gosec, govulncheck,
`go test -race ./...`, all three follow-up checks and both Linux builds
(amd64 and arm64). One watch connection failed. The resumed watch and run
metadata confirmed success. To inspect these results use
`gh run view 52509806264` and `gh run view 52512024872`. Watch commands
used `gh run watch 52509806264 --exit-status --interval 30` and
`gh run watch 52512024872 --exit-status --interval 30`.

The existing label parser now accepts a complete day immediately after a
bare posting label, skipping blank lines only. A field separator or terminal
punctuation can surround the day. A delimited job reference can precede the
label but never supplies identity. The parser validates English ordinal
suffixes and the actual calendar day. It accepts forms such as
`21st July, 2024`, `21/Jul/2024` and `21-07-2024`. A generic `03-04-2024`
remains unresolved. SuccessFactors can use a known field locale, then the
job address locale, as for slash dates.

The next line must stand alone. An intervening field consumes the opportunity
and a separate call cannot complete the label. Scoped HTML keeps the existing
job boundaries. Career JSON checks row admission first and inline cards keep
their existing key inputs. An exact day outranks a rounded age in either order.
Stored preview still has no observation for ages and ignores shared descriptions.
No changes to precision, eligibility, Workday history, storage or requests.

Verification uses repository fixtures and the existing crawler Actions workflow.
Local checks were Go formatting, `git diff --check e417f155` and review of the
test diff. No local builds or tests, live sampling, data repair or release.
The number of affected jobs is unknown. Labels outside the supported forms
and titles or descriptions that cannot be attributed remain unresolved.

### Workday historical clocks from 7add53c7

This section supersedes the Workday exception in [Historical cutover](#historical-cutover).
At `b040d92`, `wdJob.posting` passed `postedOn` and `time.Now()` to
`ParsePostedOn`. The parser tried literal dates first, then Today, Yesterday
and day counts after trimming a trailing plus. Even 30+ became an exact
clock. On unchanged content, `touchSource` could update the source clock
alone. No saved input can reliably distinguish those clocks from genuine
literal dates, including midnight values.

The test-only push `eeb1a63b` failed in [crawler 52501901856](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52501901856).
Actions reported job 1 as `unsupported posted` in preview and unexpected
projections for jobs 1 and 6, covering equal and divergent clocks.
`e116d8fb` adds ordinary reader, identity and precision fixtures.
`8ea5a3f9` changes only uninstalled 048. It snapshots each non-null Workday
source stamp and independently withholds the canonical stamp, including
when source evidence is missing. The private reason is `legacy.workday.postedOn`.
Workday, Greenhouse, career JSON and Lever cannot supply an independent
publication vote. A matching publication on an independent reader still counts.

`e1aceaef` rejects bare Workday clocks and conflicting detail evidence.
An unproved row keeps raw timestamps and the search day. The public fallback
uses original first discovery, no observation and no eligibility. A fresh
relative observation cannot explain the old stamp. A new listing can retain
its own observed age or lower bound. A verified original on the matching job
can replace withheld clocks within the discovery guards. Bounded preview
continues to refuse divergent non-null stamps and shared rows. Exact undo
restores the old facts, including NULL, and the saved search day.

Verification uses repository fixtures in GitHub Actions only. Find runs with
`gh run list --commit "$(git rev-parse HEAD)"` and watch each numeric ID with
`gh run watch 52501901856 --exit-status --interval 35` (the test-only example).
No live coverage was measured. This change neither installs 048 nor repairs
existing data. A reader that never supplies an absolute date may leave a
genuine historical posting on first discovery indefinitely.

### Bulk creation lower bounds from 6336cf09

The test-only push `f45dbf2f` failed as expected in [crawler 52469688480](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52469688480).
The command was `gh run watch 52469688480 --exit-status --interval 35`.
`TestPartialJSONBulkCreation` sends six synthetic jobs through `crawl.Run`,
ordinary conversion and the unmodified store. It checks independent stored
identities, hashes, locations, skills and raw clocks before clearing live
facts and copying the actual stamps into both private 048 snapshots.
Actions reported that stored job 1 returned `shared_review`, `first_seen`
and zero votes at the five-job assertion.

Commit `c7e4473a` adds the reader proof. Commit `c0be2d19` gates writes
and retains the bound. Commit `7d1b9164` extends the regression through
undo and ordinary observation. To verify the combined revision, use
`gh run list --commit "$(git rev-parse HEAD)"` and pass the numeric crawler
run ID to `gh run watch` with `--exit-status --interval 35`.

[Bulk creation review](#bulk-creation-review) reuses the existing opt-in
and transaction. The reader fixture exercises the closed field set and
competing claims. The PostgreSQL fixture checks separate IST days, a
four-job window with outside support, stale response and stored evidence,
a writer committing a source snapshot change while replay waits, atomic
undo, fresh replay, ordinary repeat and loss of a vote through an
independently verified publication.

At this base the numbered LJ entries in SPEC end at LJ-13. The effective
view and eligibility requirements are in §4, with visibility under LJ-1.
Local work used only file editing, gofmt, Git and Actions metadata.
All execution uses the existing crawler Actions workflow. No live evidence,
repair, deployment or consumer change.

### Ordinary JSON landing verification from 4ab2f1db

The test-only push `8856e21a` failed in [crawler 52432996366](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52432996366).
The watch command was `gh run watch 52432996366 --exit-status --interval 35`.
The two new jobs passed ordinary storage checks, then both returned
`shared_review` at the expected `verify_legacy` assertions.
`TestPartialJSONOrdinaryLanding` uses the unmodified store with `crawl.Run`.
It simulates the cutover only after ingestion by clearing current date
facts and copying the actual source and job stamps into the legacy tables.
The retained-requisition fixture still exercises its separate rule.

Commit `88a907d3` adds the [fallback proof](#confirming-a-job-on-a-shared-careers-page)
and offline reader tests. Commit `da61c0f0` checks it against the stored
window, including exact locations and skills. Coverage includes two
different instants, duplicate and stale input, same-day discovery,
changed content, review replay, visibility, unchanged timestamps and
observations, repeat application and guarded undo.

[Crawler 52434745144](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52434745144)
on `0022b743` stopped at vet. The annotation identified an unused platform
import in the offline test. Removed that import before repeating Actions.
For the final crawler result, use `gh run list --commit "$(git rev-parse HEAD)"`
and `gh run watch` with the numeric crawler run ID and `--exit-status --interval 35`.
Only GitHub Actions executes the fixtures, PostgreSQL tests and builds.
Local checks were gofmt and `git diff --check`. No live verification or repair.

### Shared careers page confirmation from a351c8ac

Test-only commit `37d44cf8` failed as expected in
[52424126025](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52424126025).
The PostgreSQL fixture reported `shared_review` for both jobs. Commit
`1ffb2051` checks direct fields and `1bc68b31` binds current content to
the locked window. Commit `faaaa8cd` guards against fractional digits
lost during parsing. Run [52426082751](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52426082751)
failed in the test step after 11m11s. The annotation gave only exit code 1.
The next revision moves field combinations to the offline reader and
checks stale response replay once per window to reduce paced loopback
calls. Both tests now identify failing stages in Actions annotations. See [confirmation limits](#confirming-a-job-on-a-shared-careers-page).
The final verification target is the crawler (task) run for this revision.
Look up the exact commit with `gh run list --commit "$(git rev-parse HEAD)"`
and run `gh run watch <numeric-run-id> --exit-status` with its numeric ID.
Local checks used gofmt and `git diff --check`. All tests and builds use the
existing Actions workflow. No live data or recovery was used.

### Calendar lines and incomplete JSON from fd4790a0

Started with synthetic regression commits `5960d666` and `4ae95577`. Run
`52369926112` was superseded by the combined test-only push. Run
[52370198393](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52370198393)
on `4ae95577` failed at the test step with both expected annotations,
`TestCalendarPublicationLines` and `TestPartialJSONDefaultRefusesAndReportsDuplicate`.
The implementation passed the race-enabled Go and PostgreSQL tests on
`b0c6826b` in [52372280949](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52372280949).
That run failed in the separate publication preview and company calibration
step after 10m03s. The annotation reports exit code 1 without a specific
cause. Builds were skipped. Commit `8c32a175` adds synthetic coverage and
refusal for shadowed JSON values and collisions with generated IDs.
For the final result use the crawler (task) run on this report's commit.
All execution
is confined to the existing crawler Actions workflow and its synthetic
PostgreSQL 18 service. No live action or consumer rollout is enabled here.

The calendar grammar in `b2c1c30b` accepts a single 📅, 📆 or 🗓 with an optional
emoji presentation selector, then an existing anchored label. A marked day
must end the line. A full HTML document needs a matching job heading and no
competing role. Explicit days outrank relative ages in either order.
`f906d316` retains the publisher ID evidence before deduplication for
publication review. `166bf0b0` and `1b32bce8` reuse the transaction and
before-images for [reviewed partial JSON](#reviewed-partial-json).
`3a11f977` bounds retained review identities and creation days.
The ordinary crawler keeps its existing request and truncation behavior.

### Previous historical cutover

Fix4 complete. [Crawler 52096492791](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52096492791)
passed on `a6bc3e1`. [API compatibility 52095262818](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52095262818)
passed on `e7e0054` with identical migration files. The final handoff changes
only documentation. No failures remain in either named run.

Historical cutover follow-up from `b2f61c1`. Read the predecessor directly with
`git show b040d92:crawler/internal/platform/greenhouse/greenhouse.go` and the
corresponding Lever, career JSON, crawl conversion and store writers.
Synthetic migration fixtures came first in `5362b21` and `bb4507e`. The first
test-only run was superseded before completion. The snapshot and observation
changes are in `b1daf1b` and `475958c`. Subsequent commits cover provenance-only
repair, mixed-source protection, ordinary refresh, expiry and undo. The migration
is in `e7e0054`. `e9032e3` adds literal month and year handling. The public
column set, API permissions, HTTP behavior and job URL selection stay unchanged.

### Previous follow-up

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
Use `date_value` directly for a displayed calendar day. The existing UTC
`posted_on` column serves compatibility and can differ by one day. Instants,
legacy stamps, original discovery and relative-age calculations use Asia/Kolkata.
For example, 2024-04-01 18:29:59 UTC displays April 1, while 18:30:00 UTC displays
April 2. The same India boundary determines creation groups and calendar bounds.
Absolute stored instants keep their original value. A verified instant must pass
the discovery-instant guard, even within one India day. A literal employer day
and a clock without a zone keep the written calendar day. Do not shift or
reparse a date-only string.

For month or year precision, `date_value` is NULL. Use `date_period` as supplied,
in YYYY-MM or YYYY form. An explicit job publication field can supply a literal
period with `approximate=false`. A relative period uses its IST observation and
`approximate=true`. Neither supplies a posting instant or time-window eligibility.
Neither a midnight encoding nor an unknown historical timestamp proves precision.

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
The remaining three no longer meet the threshold. An explicit
[bulk creation bound](#bulk-creation-review) survives that change. A stronger posting similarly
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

## Historical cutover

The writer in `b040d92` supplies the interpretation of pre-048 rows. The database
has no independent per-row writer revision. This boundary must be true for the
installation. If a different writer already populated those fields, review
the affected boards before installing this migration. Do not apply an intermediate
048 and expect a changed 048 to rerun automatically.

| Previous writer | Stored evidence and action before the first fetch |
|---|---|
| Greenhouse, greenhouse.go line 149 | Only updated_at fed PostedAt. With matching identity and stamp, record a private edit exclusion. Display the original first_seen_at with all eligibility flags false. A mismatch remains reviewable without claiming that an edit has been proved. |
| Lever, lever.go line 109 | Only createdAt in milliseconds fed PostedAt. Require the same employer, nonempty source key, matching nonempty title and link, equal content hashes, identical source and canonical timestamps, millisecond precision and a valid instant no later than discovery. Every source must support this origin for a canonical creation vote. Unproved Lever history keeps its legacy date and cannot create a cluster by coincidence. |
| Career JSON, careerpage/json.go lines 193–198 | The first populated alias could be posted, published, created, generic, updated or modified. The stored timestamp does not identify the alias. Retain it privately and show first seen pending proof. This can temporarily withhold a genuine JSON date until it is reverified. The rule does not cover career page or links modes. |
| Multiple sources | Independent, matching non-edit evidence on the same canonical job protects the date as legacy publication. Duplicate Lever sources count as one job. Conflicting evidence cannot prove creation. A linked source whose stamp changed while the canonical stayed fixed is insufficient. |
| Other historical stamps | Retain legacy dates and unknown precision. The old Workday parser could also turn a relative age into a timestamp. Without the input, one cannot reliably separate these from literal Workday dates. Never reconstruct a historical age using today's clock. |

Migration 048 scans the stored rows once and inserts only affected evidence into
private, primary-keyed `jobs.legacy_source_dates` and `jobs.legacy_job_dates`.
It never mass-updates the canonical, source or search tables. The source evidence
is tied to row, board, source key and stamp. The canonical evidence is tied to job,
company and stamp. Source and canonical records expire with their owners. The
canonical snapshot remains valid if a sibling link disappears. Publication reads
use `jobs.job_date_basis` with one indexed historical key per job. No public result
requires rebuilding provenance from all its sources. Creation grouping combines
the private snapshot, verified current rows and expiry counts, without counting
an overridden snapshot twice. Existing 304 confirmations do not alter evidence.

The public first-seen fallback uses `date_source='first_seen_at'`. The private
recovery preview keeps the exclusion reason in `LegacyReview`. A historical
`raw_posted_at` can therefore coexist with a first-seen display and NULL
`effective_posted_at`. Do not use the raw field as a display fallback.
The intended rollout is the final migration under the previous writer boundary,
then compatible readers and writer, followed by bounded recovery. Avoid old
writers adding new unclassified dates after the snapshot.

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
rows need review. Truncation prevents every write by default. The ordinary crawl recovery
flag remains a crawl, with observation consequences.

Stdout retains the row array. Stderr gives a per-system JSON summary by
projected kind, evidence and status with separate conflict, clustered and
stored-after-discovery counts. Review the IDs, Stored, SourceDate, FirstSeen,
Proposed, Fact, EffectiveKind, LegacyReview, MatchedEdit and Status.

| Status | Action |
|---|---|
| `review_legacy` | No write. Revisit the same selected IDs with the ordinary reader preview once authorized. Inspect mixed JSON aliases, unproved Lever origins and Greenhouse mismatches. |
| `edit_only` | No write. Keep first seen. A new authentic posting field can resolve the exclusion later. |
| `mark_edit` | Eligible to record an exact edit comparison on a withheld job, preserving the raw stamp and search day. Proposed remains NULL. A changed edit or equal calendar day alone is insufficient. |
| `verify_legacy` | Eligible to persist stronger direct evidence, including a publication at exactly the stored instant. The existing stamp and search date stay intact when only provenance changes. |
| `correct_edit` | Eligible to replace a proved edit with an authentic publication, earlier or later than the edit, subject to first seen, identity and repost guards. |
| `fill`, `earlier`, `stronger` | Existing bounded date repair paths. |
| `shared_review`, `conflict`, `identity_conflict`, partial or missing proof | No write. Keep the cursor for review. No inference across neighbouring jobs. |

For JSON, the comparison follows the old first-populated precedence. An earlier
populated publication or creation alias precludes blaming a later edit alias.
The comparison accepts supported complete date and clock forms. Changed fields,
missing data and unsupported legacy encodings may remain unresolved. A private
comparison never supplies the proposed publication value.

A repeated identical application should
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

### Reviewed partial JSON

This is an opt-in for a **later authorized** reader pass on one active
`careerpage` board with site `json`. The default keeps refusing truncated
lists. The opt-in rejects complete lists, other readers, stored-only mode,
undo and malformed or missing replay tokens. Keep the existing outer lock,
30-minute command timeout, board checks, source cursor and 1–40 row limit.
Use the same signed client, robots rules and paced list GET. No pagination
or extra details are fetched. Neither mode marks the list complete.

For preview, add `--partial-json` to the existing reader command without
`--apply`. Inspect every stdout row, including `PartialList`, `Status`,
`LegacyReview`, both raw dates, `Proposed`, `Fact`, `EffectiveKind` and
`CreationVotes` where applicable. Only eligible rows form the proposed
write set. Preserve the stderr summary's `Review` string with the exact
board, cursor and limit. For an independently authorized replay, keep
the same arguments and add `--apply --review "$REVIEW"`. A token detects
change. It grants no permissions and does not replace human review.

Replay repeats the ordinary read and recomputes the entire window under
the job writer lock. Its SHA-256 comparison includes the response bytes,
board and window, IDs, source and job titles, links, requisition, hashes,
both discovery times, raw stamps, facts, search day, status and projected
evidence. New, changed or lost proposals invalidate the entire review.
Even formatting or unrelated changes within the JSON response require
a fresh preview. A vanished or now-complete list cannot fall through to
the complete-list writer. On any error keep the cursor and repeat preview.
After success confirm the returned BatchID, re-preview, and use the existing
guarded batch undo above if needed. A stale pre-write token must fail.
An unchanged fresh review and replay creates no further batch.

Only directly identified, single-source legacy JSON rows with concordant
stored identity, URL, hashes and stamps can change. The ordinary individual-link case
requires a unique direct ID, matching
title and normalized application URL. Shared destinations require one of the proofs below. A synthetic ID, missing title or job,
contradictory publication fields, values masked by field normalization, a date after discovery or a
divergent source stays unresolved.
Check days on the India calendar and instants against both original
discovery clocks. An independently verified publication can correct a
proved edit. An edit alone stays excluded. Only a matching exact creation
instant can verify a creation fallback. Employer-wide creation groups
remain subject to the existing cluster rule and eligibility flags.

`missing`, `duplicate`, `identity_conflict`, `shared_review`, `conflict`,
`after_first_seen`, `edit_only` and `insufficient_evidence` are non-writing
outcomes. A period or age cannot supply a date here. A previously withheld
row without adequate proof keeps its first-seen display and raw stamp.
Absent pages, aliases lost to historical storage and unverified identities
cannot be reconstructed. The preview proves nothing about unseen pages,
live coverage or the number of historical jobs that can be recovered.

#### Confirming a job on a shared careers page

Only `--partial-json` can confirm an existing legacy JSON stamp when the
normalized URL is already empty. The source and canonical raw URLs must
both equal the configured public careers address (`tenant`). The list
endpoint is `token`. Never look up a job by the landing page, assign the
page’s date, fetch another page or populate the normalized identity.

All cases require a unique direct publisher key on the selected board,
one source on the canonical job, matching titles and locations, and a
reproducible description and posting hash. Review inspects the winning
list before deduplication. A repeated object member anywhere in the
response disables shared-page confirmation for that response.

* **Retained requisition.** The job explicitly supplies the exact landing
  address and a separate, nonempty matching `requisitionId`. The existing
  key rules accept numeric IDs, short alphabetic prefixes with a numeric
  suffix and UUIDs. The ID and requisition must be distinct.
* **Ordinary reader fallback.** The job must omit every requisition and
  link field. The stored requisition and normalized URL must both be
  empty. Neither omission identifies the job. Require a direct string
  key of 24 hexadecimal characters containing both digits and letters
  in `_id`, `id`, job ID or posting ID. Secondary claims on rejected
  records also disqualify it. No clock is decoded from the key.
  Accept only a flat row with a single title, location, description and
  supported clock. Optional scalar fields are country, department,
  employment type and experience. Unknown fields, wrappers, blank or null
  values, normalized collisions and competing aliases require review.
  Compare the newly converted nonempty locations with storage and the
  extracted skill names with the registered IDs used by the hash.

Both private 048 snapshots must still apply with identical raw stamps and
no overriding facts. Only one direct publication or creation instant
matching both stamps exactly can yield `verify_legacy`. The fallback case
accepts zoned RFC3339 clocks with no precision loss or ten- or thirteen-digit
epochs. Both discovery clocks and creation cluster rules still apply.
Verification can change provenance and effective date eligibility only.
The ordinary reader does not persist original JSON field presence. This
proof concerns the reviewed response and the retained posting. It cannot
recover an earlier payload, certify a publisher's key history or measure
live coverage. If conversion, extraction or calibration differs enough
to change the hash, the row stays unresolved.

#### Bulk creation review

The additional shared-page case requires a literal top-level `id` with
a canonical, independent UUID v4 and standard variant. Reject extra
row members, even null ones. Require non-placeholder strings for
`title`, `department`, `location`, `description`, `requirements`, `jobType`,
`slug`, `benefits` and `salaryRange`. Require `status` equal to `ACTIVE`,
boolean `isActive` true, and explicit nulls for `closingDate`, `deletedAt`
and `createdById`. There can be no requisition or link field. An additional
UUID claim anywhere in the response, even on a rejected row, blocks proof.
The slug and descriptive metadata cannot establish identity. The same
converted content, location and skill checks as the ordinary fallback apply.

Only `createdAt` can supply the exact zoned RFC3339 instant. Require
lossless comparison at PostgreSQL precision. The optional `updatedAt`
must repeat the identical string, even when a different spelling would
represent the same instant. It never supplies evidence. This exception
does not extend to any other proof.

Before projecting catalogue totals, group only independently eligible
new confirmations in the reviewed window by employer and IST day.
Require `jobs.creation_day_threshold()` distinct canonical IDs, currently
five. Four remain withheld even with outside, expired or already verified
votes. Short groups return `insufficient_evidence`. Replay recomputes
the groups after acquiring the writer lock.

Store `kind=online_since` with creation provenance on both rows. Preserve
the raw instant and UTC search day. Ordinary creation observations cannot
promote the bound. A stronger independent publication can replace it.
If the group shrinks, `creation_cluster` can become false while the
remaining bounds still display **Online since at least**. Both publication
and effective instants stay NULL and all three eligibility flags stay
false. This requires the final 048 `date_kind` expression. An installation
already recording an earlier 048 will skip it. Do not use this path
there without a separately authorized migration decision.

## Verification

### Calendar and partial JSON follow-up

The task branch push invokes `crawler-task.yml` and its existing `crawler.yml`
job. The runner executes `go vet ./...`, `staticcheck ./...`, `gosec ./...`,
`govulncheck ./...`, `go test -race ./...`, the classifier and extraction
samples, publication preview and company calibration, then the linux/amd64
and linux/arm64 builds. Use `gh run list --commit "$(git rev-parse HEAD)"`
and check the numeric ID with `gh run view` to verify the exact result.
Local verification used `git diff --check fd4790a0 HEAD` and
`git diff --name-only fd4790a0 HEAD`. No local tests or builds.

The tests use invented pre-048 rows, loopback JSON and a signed transport
fixture. They compare state across a repeat, rejection, two-row apply,
stale undo and successful undo. They also check a disappearing or arriving
candidate, duplicate IDs, alias or timestamp changes, late instants, literal
days, conflicting sources, scope, links and a pre-existing creation cluster.
There is no live board count, production measurement or authorization to run
a recovery in this handoff.

### Historical cutover

The earlier crawler run `52095404165` failed in synthetic data setup before
migration 048. Commit `a6bc3e1` disambiguated the fixture's source ordering.
Final status was checked using `gh run view 52096492791` and
`gh run view 52095262818`. Both returned completed/success.
`git diff --exit-code e7e0054 a6bc3e1 -- crawler/internal/store/migrations api web .github/workflows`
confirmed identical migration, API, website and workflow files. The later
crawler commit includes the literal-period handling and fixture correction.
No new test or build was started during the documentation handoff.

These runs do not verify the separate API worker branch, actual historical
writer versions, production impact, or live mixed-source attribution. Review
the predecessor assumption and any previously installed 048 before rollout.
Use the bounded preview for unresolved rows. The API should use date_value
directly, or date_period for month/year, and enforce the three eligibility flags.

Synthetic tests cover pre-048 rows, duplicate and competing sources, mismatched
stamps, unchanged observations, 304s, explicit proof at the same timestamp,
correction in either direction, preview/apply/undo, migrated-plus-new creation
groups, expiry, all eligibility flags and the UTC-to-IST boundary. All database
execution and builds are confined to GitHub Actions. No live source was consulted.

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
