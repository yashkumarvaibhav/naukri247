# Publication dates in four crawler readers

## Progress

- Started the connected reader and database tests from `65f92570d6b0698668891a46c154bcdf656b1f68` on `task/posting-dates-reader-gaps`. [Run 52628531817](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52628531817) on `1dce85080ac2437ed41b6c6396c4ebdf46dd3d60` built both Linux targets. The second test push superseded it and GitHub cancelled the five other jobs, including [store 162860706912](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52628531817/job/162860706912).
- Expanded the same tests in `80d7d74cd39cf65df024c46f7e24bdd6d2c116a7`. [Run 52628843662](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52628843662) passed all six jobs. [Store 162861883991](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52628843662/job/162861883991) reported `ok` for `internal/store` in 528.438s with the [17 connected recovery cases](#connected-recovery-tests) included. Crawl 162861883883, other 162861883875, samples 162861883827, lint 162861883982 and Linux amd64/arm64 build 162861883311 passed. No unexpected failure or product change. Only documentation followed this tested commit.

## Connected recovery tests

[TestReaderRecovery and TestKekaRecoveryDisagreement](../../crawler/internal/store/reader_recovery_test.go) use the external store test package so the actual crawl and publication readers share the disposable Actions PostgreSQL 18 fixture. Each case serves synthetic responses through a loopback server, seeds one undated job through `crawl.Run` and pins both discovery clocks to 2024-05-15 18:30:00 UTC, midnight on May 16 in India. The test never inserts a proposed date directly.

The ordinary read reuses the stored job. A separate `crawl.PublicationBatch` preview reads the candidate without applying it. The recovery crawl sets `RecoverPublicationDates` for exactly one pass. SuccessFactors then needs the batch apply for this unchanged classic row. The next ordinary read omits the selected date. Each step checks the source and canonical IDs, application identity, title, compressed description, content hash, discovery, stored facts, `KnownSources.PostedMissing`, UTC search day, listing timestamp and the public date view. Every network pass expects one list request. Counts below are additional detail requests, excluding robots.

| Reader | Seed | Ordinary | Batch preview | Recovery crawl | Separate batch apply | Ordinary again |
|---|---:|---:|---:|---:|---:|---:|
| SuccessFactors classic | 1 | 0 | 1 | 0 | 1 | 0 |
| Freshteam | 1 | 0 | 1 | 1 | — | 0 |
| Zoho Recruit with complete list text | 0 | 0 | 1 | 1 | — | 0 |
| Keka | 0 | 0 (304) | 0 | 0 | — | 0 |

### Recovery limits

- **SuccessFactors** skips detail when the classic list signature matches, even on the recovery crawl. The batch reads the selected detail. A same-title link to job 99 beside employment metadata cannot supply job 7’s date. With only the other job dated, the batch returns `unsupported`.
- **Freshteam and Zoho Recruit** can request one optional detail for a stored null. A response containing only different IDs gives `detail_failed` in the batch preview. The list still confirms presence during the recovery crawl.
- **Keka** has no detail recovery. The first conditional request returns 304. Recovery fetches a full list without the validator. A year-one sentinel gives `unsupported`.
- **Stored text alone** contains no publication field on these four fixtures. After each pass `StoredPublication(..., false)` returns the saved source and canonical facts, if any, but reports `unsupported` for a new proposal from the retained title and plain description.

### Precision and eligibility

The four cases per reader cover absolute evidence, a literal period, a late observation and no matching evidence. A seventeenth case supplies two explicit Keka days together. The earlier 2024-04-10 wins with `datePosted+reposted`.

| Field | Accepted absolute evidence | Separate period case | Rejected when first seen at 2024-05-15 18:30:00 UTC |
|---|---|---|---|
| `sf.postingstartdate` | 2024-05-16 calendar day | 2024-04 | 2024-05-17 |
| `jsonld.datePosted` | 2024-04-01 18:30:00 UTC | 2024 | 2024-05-15 18:30:01 UTC |
| `Date_Opened` | 2024-05-16 calendar day | 2024 | 2024-05-17 |
| `publishedOn` | 2024-04-01 18:30:00.353 UTC | 2024-04 | 2024-05-15 18:30:01 UTC |

The calendar day remains valid even though its UTC midnight encoding falls after discovery. Both instants display 2024-04-02 in India while search keeps 2024-04-01. For both instant cases, a subsequent batch apply with 2024-05-01 12:00:00 UTC must return `conflict` and preserve the earlier posting. That pass adds one list per reader and only Freshteam requests a detail.

Only accepted absolute dates can set the effective timestamp and all three eligibility flags. A literal month or year remains a non-approximate period with a null timestamp. This leaves `PostedMissing` true. Missing and rejected evidence retain first-seen display.

**Scope.** This checks the crawler and SQL projection for one source per job. It does not measure employer coverage, historical recoverability, shared jobs, sitemap scheduling, application rendering or alert delivery. No product code, workflows, migrations, live reads or historical repairs.

**Verification.** Both pushes used the existing crawler task workflow. The store job runs `go test -timeout=25m -race ./internal/store`. The two watches were `gh run watch 52628531817 --interval 15 --exit-status` and `gh run watch 52628843662 --interval 15 --exit-status`. No local builds, local test runs or reruns.

## Earlier wrapper progress

- From `613c62d20727f835a616095249a84d488a739ede`, test-only commit `8bca1e0af2c8ebf915435aa87ba7a871e6b46a42` reproduced 34 failures in 40 synthetic `TestSFWrapperDateOwnership` cases in [run 52626004653, job 162852162147](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52626004653/job/162852162147). All four baseline combinations passed. Each of the seven unrelated additions exposed 2020-01-02 in both orders. Undated job 7 borrowed job 99’s day as `sf.postingstartdate`. A dated selection lost 2024-05-16 and gained `+reposted`. Both separate-card orders, structured sibling, label, period and anonymous-script cases also failed.
- The fix push `000b699ea2e1ba340eaf6b098ef5077e6e192b68` followed the recorded reader failure under D-266. The [test-only run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52626004653) concluded as cancelled. The reader job had failed, lint, samples and builds had passed, and GitHub cancelled the unfinished crawl and store jobs.
- [Fix run 52626539309](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52626539309) passed all six jobs on `000b699ea2e1ba340eaf6b098ef5077e6e192b68`. The [reader package](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52626539309/job/162854125931) passed all 40 new cases and existing controls. Crawl, PostgreSQL store, samples, lint and Linux amd64 and arm64 builds passed. Only documentation changed after this tested revision.

## SuccessFactors wrapper ownership

**Why the date leaked.** The [old check](https://github.com/yashkumarvaibhav/naukri247/blob/613c62d20727f835a616095249a84d488a739ede/crawler/internal/platform/enterprise/sf_publication.go#L123-L192) treated every meta, time or script element and common words such as “date” as signs of a publication field. An unrelated element beside the foreign title and location therefore ended the card search one level early. The title disappeared while its adjacent date remained available to the selected job.

**Change.** [The SuccessFactors reader](../../crawler/internal/platform/enterprise/sf_publication.go) now checks field values using the same property, layout, and HTML publication parsers used for extraction. It tests script evidence on a copy so the normal reader can still evaluate the original data and the identity of each structured record. An independently identified matching JobPosting does not serve as an anonymous date for a foreign title group. The temporary evidence only determines scope. It is never merged into the selected job. Existing title and URL identity rules, locale, precision, forwarding, request budgets and storage are unchanged.

**Regression matrix.** [TestSFWrapperDateOwnership](../../crawler/internal/platform/enterprise/sf_publication_test.go) compares the baseline against employment metadata, an edit field, a department script, Organization JSON-LD, descriptive prose, a location class and an expiry time. Each runs with the foreign date before and after the title group and with a missing or present selected day. Eight more cases cover separate records in both orders, navigation, a label, a month, an anonymous script and two placements of a matching structured posting. The assertions check the complete selected fact and UTC timestamp or absence of evidence and conflict.

**Limits.** These are synthetic fixtures. The markup of live employers, the prevalence of this bug and any impact on stored rows are unknown. Plain wrappers still require a structural inference when the employer supplies no explicit card identity. No historical repairs or requests to employer sites were made.

Used `gh run watch 52626004653 --interval 15 --exit-status` and `gh run watch 52626539309 --interval 15 --exit-status`. All tests and builds ran in Actions. No reruns.

## Plain-wrapper progress

- Plain-wrapper follow-up from `111c7c49fddd627c7901f3556486d634bc416f78`. The test-only commit `52708d43a2a1a5c6cdbac5ca4d6d8ae8371ccfbb` reproduced 10 failures in 15 synthetic `TestSFPlainLocationWrapper` cases in [run 52623238370, job 162842814867](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52623238370/job/162842814867). In either field order, job 7 borrowed job 99’s 2020-01-02 or replaced its own 2024-05-16 with `sf.postingstartdate+reposted`. A labelled day and a 2020-01 month also crossed the boundary. Both separate-card orders failed.
- The fix is `6dedf347f08a832d67de1db5929f420e89501b83`. Only the SuccessFactors detail date scope changed. After the reader failure was recorded, the fix push superseded the test-only run while its store and crawl jobs were still running.
- [Actions 52623865566](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52623865566) passed all six jobs on `6dedf347f08a832d67de1db5929f420e89501b83`. The [reader package](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52623865566/job/162845084624) passed the 15 new cases and earlier controls. Crawl, store, samples, lint and Linux amd64 and arm64 builds passed. The final update changes documentation only.

## Plain title and location wrappers

In the [synthetic cases](../../crawler/internal/platform/enterprise/sf_publication_test.go), a plain div contained a same-title link to job 99 and a location. Its parent contained the date. Counting the inner div's two children made it look like a complete foreign card. The reader masked that div and lost the link's identity before reaching the sibling date.

[The corrected walk](../../crawler/internal/platform/enterprise/sf_publication.go) carries the foreign identity out of the location group until a plain div or section contains potential date evidence. Explicit cards still bound their own evidence. A matching title link on the selected URL protects the selected record alongside another undated card. Existing field parsers still determine date validity, provenance and precision. No change to forwarding, locale, fetch conditions or budgets.

The cases cover both orders of the date and the title group, the selected date before and after the foreign card, an explicit label, a literal month, separate cards in both orders, hidden groups, navigation and a matching primary heading. For a dated selection the tests require the original source, date, precision and exact UTC value. For an undated selection both fact and timestamp must stay empty. Plain wrapper boundaries remain a structural inference. These examples do not establish live employer layouts or repair historical rows.

The [controls run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52623238370) finished as cancelled. Its reader job finished with the 10 failures above. An independent [vector timing sample](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52623238370/job/162842814919) failed at 546 ms with the trigger and 304 ms without. Lint and builds passed. No reruns or local tests. Used `gh run watch 52623238370 --interval 15 --exit-status` and `gh run watch 52623865566 --interval 15 --exit-status`.

## Earlier nested-link progress

- Nested-link follow-up from `6c3c7622ef2c07d8d2cf6be8d484d3b5c256e175`. The test-only push `947444326a8b98df45cf53098086aaf33759c43e` confirmed the leak in [Actions 52614320988](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52614320988). Nine of the first twelve `TestSFNestedSameTitleCard` cases failed. The package job completed with those failures. The overall run was cancelled during the store job. Crawl, samples, build and lint passed.
- Further controls in `19fcbe58`, `28b932bf` and `738e0d33` brought the table to 25 cases. The fix in `357b39c72d8da39f1c50c39301479b6f7116c6a8` changes only SuccessFactors detail date scoping.
- [Actions 52615910030](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52615910030) passed all six jobs on `357b39c7`. The [enterprise package](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52615910030/job/162817914987) passed all 25 cases. The original [crawl checks](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52615910030/job/162817914986), [store suite](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52615910030/job/162817914895), samples, lint and Linux amd64 and arm64 builds passed. Only documentation changed after this tested revision.

## Nested same-title SuccessFactors cards

The [failing package log](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52614320988/job/162812324053) shows job 7 taking job 99’s 2020-01-02 when its own date was missing. With a selected date of 2024-05-16, the earlier day won as `sf.postingstartdate+reposted`. A labelled day and a literal month also crossed the card boundary. Both links used the title Software Engineer. These are synthetic outcomes, with no estimate of affected live jobs.

**Cause and fix.** The existing walk discarded the other job's link within a heading. When it returned from that heading it could still read a sibling field in the same card. The [SuccessFactors date reader](../../crawler/internal/platform/enterprise/sf_publication.go) now checks nested links before reading any date or script. A visible same-title link to another job or a conflicting job URL property identifies the containing card, including fields that precede the link. The check stops at the owning card to protect adjacent records. It skips hidden and navigation regions and respects a selected primary heading. URL matching still uses the original job or validated destination on the same host.

**Checks and limits.** [TestSFNestedSameTitleCard](../../crawler/internal/platform/enterprise/sf_publication_test.go) checks the absence of both timestamp and fact, or the complete original day, source and UTC timestamp when the selected job has a date. Controls include title wrappers, icons, location badges, card scripts, literal periods, named navigation, localized matching URLs and separate cards. An unmarked div or section uses sibling structure to infer the boundary. Unseen employer layouts remain unverified. The change neither requests additional pages nor rewrites existing jobs. The original identity, forwarding, locale, precision and request-count assertions remain in place.

Both pushes used the existing crawler task workflow. Checked them with `gh run watch 52614320988 --interval 20 --exit-status` and `gh run watch 52615910030 --interval 20 --exit-status`. No reruns or local builds or tests.

## Earlier reader fix progress

- 2026-12-30 · Reader fixes started at `0b6c0f3f8492819ec5351038b5d6a4f653983555` on the same branch. Kept all six original crawl assertions and the store checks intact.
- `fc73fdbd1a6392e3a0e6a444f4b390d72cc826c3` added reader controls before implementation. [Actions 52606907948](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52606907948) reproduced all six original failures and failures in the new controls. The vector timing sample failed separately and the store suite timed out. See the run details below.
- `a2bb8138` handles Zoho periods. `18372d48` adds more SuccessFactors identity controls. `46a89f40` scopes the SuccessFactors date paths and keeps verified periods.
- `4f24901a` added [container and heading controls](../../crawler/internal/platform/enterprise/sf_publication_test.go). `6b40fb3c01a24507d6cb2ca2cf447bedead6074b` narrows the exclusions to preserve selected-job dates.
- [Actions 52612037213](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52612037213) passed all six jobs on `6b40fb3c`. The original six regressions now pass. The follow-up commit changes only this report and TRACEABILITY.

## Reader changes

**SuccessFactors.** [The date reader](../../crawler/internal/platform/enterprise/sf_publication.go) checks classic row dates against their own job and visibility. For details, [htmlDetailAt](../../crawler/internal/platform/enterprise/successfactors.go) first extracts the description and other fields. The date reader then filters that parsed document before layout pairs, properties, structured records and the shared HTML scan read it. Empty elements keep adjacent labels from jumping over removed content. A conflicting canonical job URL rules out detail dates while leaving the list evidence intact.

Structured jobs must agree with the selected title when supplied. Explicit job URLs must identify the same host and original or validated destination number. An employer requisition can justify an identifier but cannot justify another URL. The reader checks multiple scripts together, retains a unique title match and allows a single anonymous JSON-LD job. It removes handled objects and conflicting records from the script data before the shared scan can accept them again. Locale and forwarding validation still use the existing reader rules.

**Broad containers and headings.** A wrapper can contain the selected job and a link to another opening. Checking every child link before descending could discard the whole wrapper. Checking a role noun alone could also lose a date under “Meet the hiring manager”. The reader now walks siblings in order. Another job link or competing heading limits the following fields in its section. A matching primary heading can reestablish scope. A separate structured job after a competing heading requires matching identity. The controls cover both link orders, a nested main section, headings in the description, hidden navigation, other cards, and an independently identified job in script state.

**Precision.** A verified SuccessFactors property can carry a literal year or month in content, datetime or text. A full calendar date or instant still wins. The [Zoho reader](../../crawler/internal/platform/zohorecruit/zohorecruit.go) passes literal YYYY and YYYY-MM values from `Date_Opened` to the shared validator on both list and selected detail. It retains the existing full-date parser. The new facts have month or year precision, no approximation, no observation clock and no `PostedAt`. They cannot confer freshness, posted-within or newness eligibility under LJ-14.

**Scope.** The changes use only the existing responses. Fetch logic, validators, queues, request limits and recovery paths are unchanged. No shared reader, storage, API, website, workflow or migration changes. This does not repair previously stored rows. Current employer formats, historical recovery counts and live coverage remain unknown.

## Reader fix verification

- [Controls run 52606907948](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52606907948) failed on `fc73fdbd`. The [crawl job](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52606907948/job/162786864797) reproduced the original six failures. The [other packages job](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52606907948/job/162786865469) also exposed classic-list, scope, forwarding and period failures in the added tests. Lint and both Linux builds passed.
- Two failures in that controls run concerned `TestCompanyLadderCost/ReextractWithVectors`. The [sample](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52606907948/job/162786865256) measured 976 ms with the trigger versus 308 ms without it for 400 jobs, above the 1.5× limit. The [race-enabled store suite](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52606907948/job/162786865346) hit its 25-minute timeout with that subtest running for 24m56s. Its stack was in `vectorBoard` at `job_vectors_test.go:42`, seeding a synthetic Greenhouse board through `ApplyBoard`. Neither check exercises these two readers. The logs do not establish a common cause. No vector or store changes were made.
- [Fix run 52612037213](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52612037213) passed on `6b40fb3c01a24507d6cb2ca2cf447bedead6074b`. The [crawl suite](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52612037213/job/162804476186) passed with all original assertions. The three false dates were excluded and the three lost periods retained their literal month or year without timestamps. The [other packages](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52612037213/job/162804475569) included both reader packages. The [store suite](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52612037213/job/162804476055) passed in 9m19s. The [sample](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52612037213/job/162804475979) passed at 646 ms with the trigger versus 592 ms without it. Lint and Linux amd64 and arm64 builds passed. A green sample does not diagnose the earlier timing failure.

Used the existing crawler task workflow for each test push. Builds and tests ran only in Actions. No reruns. The follow-up checks used numeric IDs.

```sh
gh run watch 52606907948 --exit-status --interval 20
gh run watch 52612037213 --interval 20 --exit-status
```

## Original audit progress

- 2026-12-30 · `task/posting-dates-reader-gaps` from `d9387efb4d6285f01716f9c38035ca650cadc770`. Reviewed SPEC §4, LJ-14 and the existing crawler fixtures. Tests and documentation only.
- `1bf14a9325e0449c2e467735ded8cf8b3e3a148a` added SuccessFactors and Freshteam tests. [Actions 52602945651](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52602945651) failed three SuccessFactors controls. All other jobs passed.
- `c1bd69af0bdd4ee375258789db7cd5d7c17d4dee` added Zoho Recruit and Keka coverage, plus hidden-field and sitemap controls. Pushed together with `1629610e5dd79ae23966a6266cd5fa769d680a1c` for the four stored previews and future-date checks. [Actions 52604484893](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52604484893) checked both commits. Six synthetic subtests failed in crawl, four for SuccessFactors and two for Zoho Recruit. Store, other packages, samples, lint and both architectures passed. All six failures were visible at the audit revision.

## Evidence and limits at the audit revision

The full dates in the checked-in examples have reader paths. A job can still stay undated when only its detail has a date and the normal crawl reuses prior work. There is a separate correctness risk on SuccessFactors. Its detail parser can attribute another job's day to the selected job.

The files under `crawler/internal/platform/*/testdata` are examples. Inline Go fixtures, replacement fields, synthetic URLs and synthetic old rows test behavior. They cannot establish what any employer currently serves, how often a format occurs or how many jobs can be repaired. [02c-15](02c-15-posting-date-coverage.md#verified-causes) describes earlier observations of Freshteam UTC timestamps, Zoho detail days and Keka sentinels. Those historical descriptions give context only. The [later publication report](posting-dates-all.md) and current SPEC supersede its old precedence and age rules.

### SuccessFactors

- **List.** [Classic search](../../crawler/internal/platform/enterprise/successfactors.go) reads the selected table row's `jobDate` text as `sf.jobDate`. [TestSuccessFactorsPaging](../../crawler/internal/platform/enterprise/enterprise_test.go) supplies inline rows. Our synthetic December 11 day and October month reach the store input at their original precision. A bare ambiguous slash date stays unknown. [sfDate](../../crawler/internal/platform/enterprise/sf_date.go) uses a unique reading, then a regional field or ancestor language, then the job address locale.
- **Sitemap and reuse.** [Sitemap](../../crawler/internal/platform/enterprise/sitemap.go) supplies identity and a candidate URL. The existing [robots fixture](../../crawler/internal/platform/enterprise/sitemap_test.go) now asserts that `lastmod` cannot supply a date, even after an undated detail. A matching classic signature can confirm presence without producing a new row. Sitemap jobs have a bounded recheck path of up to 40 per company inside the 300-detail budget. The older recovery flag adds no SuccessFactors date-only request.
- **Detail.** [sfDetail](../../crawler/internal/platform/enterprise/sf_detail.go) keeps the list identity through a validated forward. `htmlDetailAt` merges layout labels, property IDs, microdata, JobPosting JSON-LD and the shared HTML reader. The earlier of two explicit days wins with `+reposted`. A labelled field with `en-IN` resolves 02/03/2024 to March 2. The separate property loop and JSON-LD title match are the sources of the scope failures below.
- **Missing evidence.** The [HCLTech examples](../../crawler/internal/platform/enterprise/successfactors_test.go) are explicitly synthetic. There is no paired employer capture here establishing which list, posting property, label, script or feed is available for an undated HCLTech job. A sitemap edit, an unrelated card and a same-title job at a different URL cannot supply that proof.

### Freshteam

- **List.** [list.html](../../crawler/internal/platform/freshteam/testdata/list.html) has no publication field. The test removes only its next-page link. [cardPosting](../../crawler/internal/platform/freshteam/freshteam.go) scopes HTML dates to the anchor. Its signature uses ID, title, link, location, remote and job-type markers and teaser. The added `data-portal-published-at` attribute is a synthetic conflict control.
- **Detail.** [detail.html](../../crawler/internal/platform/freshteam/testdata/detail.html) has `JobPosting.datePosted=2026-11-28`. [JSON-LD parsing](../../crawler/internal/platform/jsonld/jsonld.go) yields `jsonld.datePosted`. Freshteam requires one matching tenant and ID and usable text, tolerating an encoded title instead of the list slug. It merges that record, scans page fields only for a single parsed job and reads selected description labels. An unrelated second record contributes nothing. The UTC control keeps 18:30 UTC on April 1 as the timestamp and displays April 2 in India. A literal year has no timestamp.
- **Reuse.** An unchanged card with a stored null date skips detail. The test shows an empty incoming date on that pass and the fixture day on explicit recovery. The body alone cannot reconstruct a lost JSON-LD field. There is no fixture evidence of another missing absolute field, or a paired original observation and later edit explaining historical late dates.

### Zoho Recruit

- **List.** [careers.html](../../crawler/internal/platform/zohorecruit/testdata/careers.html) has a hidden `jobs` array. The selected record supplies `Date_Opened=2026-11-04`. [job.dates](../../crawler/internal/platform/zohorecruit/zohorecruit.go) also checks typed publication aliases, `Published_On`, `Posting_Date`, `Date_Posted` and labelled description text. These alternate names are code paths. The added original-date alias is a synthetic control. [missing.html](../../crawler/internal/platform/zohorecruit/testdata/missing.html) represents a closed or invalid portal.
- **Detail.** The [existing detail tests](../../crawler/internal/platform/zohorecruit/zohorecruit_test.go) build inline `var jobs = JSON.parse(...)` payloads. A single matching ID in one payload can supply the date. A required text read also needs usable text. The test places another dated ID first, checks that an earlier matching detail day beats a later list day and verifies the list description survives optional recovery. Detail HTML also goes through `DetailDates`.
- **Reuse.** A complete list description can avoid detail even when the date is absent. A stored null and a list without a timestamp qualify for the explicit recovery read. A 304 supplies no evidence. No captured paired list and detail here establishes how many such dates remain available. The partial `Date_Opened` cases are synthetic.

### Keka

- **List only.** [active.json](../../crawler/internal/platform/keka/testdata/active.json) supplies `publishedOn=2026-11-04T10:28:36.353Z` and `publishedSinceDays=1` for ID 101. [The reader](../../crawler/internal/platform/keka/keka.go) keeps the clock, checks aliases and job-local labels, and merges dates on matching split-location records only when title and requisition permit it. Its detail method does nothing.
- **Age and reuse.** A blank `publishedOn` permits a bounded day count. The synthetic age-only check derives the India day from the fact's own observation and requires a null timestamp. The year-one sentinel with 739955 days supplies nothing. A nonempty invalid clock also suppresses the age branch. No fixture establishes a trustworthy age beside such a clock. A 304 cannot refresh an observation. There is no evidence here of a missed employer detail date or a basis for adding requests.

## From a response to stored evidence

1. [Run](../../crawler/internal/crawl/run.go) checks list validators, presence, location, title, history and the reader's detail rules. [KnownSources](../../crawler/internal/store/store.go) derives `PostedMissing` from the canonical `j.posted_at IS NULL`. When enabled, the older recovery crawl omits the list validator and can add a Freshteam or Zoho read under the conditions above. Separately, [PublicationBatch](../../crawler/internal/crawl/publication.go) selects a source window, reads without a validator and requests details for `NeedsDetail` or undated Zoho candidates. It checks identity and blocks writes on incomplete evidence. Neither command ran against any board.
2. [OfferDate and MergeDate](../../crawler/internal/platform/publication.go) compare explicit days and rely on the caller to establish job identity. [ResolveDate](../../crawler/internal/platform/observed.go) handles fallbacks, literal periods and relative observations. [toStore](../../crawler/internal/crawl/convert.go) sets `store.Posting.PostedAt` and `DateFact` before `reuseStoredBody`. A warm row with no incoming date leaves an established date intact. The [reader tests](../../crawler/internal/crawl/reader_dates_test.go) use local fixture servers in Actions, count detail calls and intercept `ApplyBoard` for the requested ID. They check source, day or period, precision, approximation and the raw UTC timestamp independently.
3. [applyFull](../../crawler/internal/store/apply.go) calls [resolveSource](../../crawler/internal/store/date_choice.go) before deduplication. A syntactically valid future date can reach that boundary. The writer checks now and first seen, comparing instants to the clock and days to the India calendar. `chooseDate` protects established evidence on omission and invalid refresh. Source and canonical winners carry separate `date_fact` values alongside `source_posted_at` and `posted_at`. Search retains the UTC `posted_on`. Under [LJ-14 and §4](../SPEC.md#4-crawler-milestone-m1), only eligible absolute postings can populate the effective timestamp. A literal period stays at its written precision. An age needs an observation and cannot qualify for freshness, posted-within or newness. Missing evidence falls back to discovery.
4. [StoredPublication](../../crawler/internal/store/publication.go) is a separate path. It uses the retained title and decompressed plain body with a zero observation time. Shared jobs require review. A missing normalized application link disables body evidence. Only explicit job-local text can support a stored day. There is no original DOM, list field, JSON-LD or age observation to reconstruct. The [store test](../../crawler/internal/store/reader_dates_test.go) submits synthetic rows to the real writer in Actions PostgreSQL, then previews without applying repairs. It checks one labelled leap day, conflicting labels, an unanchored age, edits and deadlines, related jobs, a bare day and a future date on each platform. This exercises the shared store contract independently of the HTTP tests.

## Original fix priority

1. **Protect SuccessFactors identity and visibility first.** In `htmlDetailAt`, check the owning job and visible ancestors before collecting properties or layout pairs. A later guarded `JobDates` walk cannot retract an already merged day. In `jobPostingDates`, reject conflicting URLs and identifiers before accepting even an exact title match. Retain validated forwards and the locale controls. A borrowed exact day can wrongly qualify for filters and ordering even when it predates discovery.
2. **Preserve partial periods on verified fields.** The SuccessFactors property loop only calls `OfferParsedDate` after `sfDate` returns a timestamp. The Zoho list and detail both require `ParseTime(Date_Opened)` before offering the field. Both gates can discard a literal period before the shared period parser sees it. Keep such values display-only, preserve existing day and locale validation and avoid manufacturing midnight on the first of the month. No input fixture shows that these partial formats are common.
3. **Separate missed reads from parser work.** A full Freshteam or Zoho detail could fill a null that an ordinary repeat leaves alone. The existing bounded paths already cover this condition. No evidence supports broadening normal requests, treating edits as dates, enabling extra aliases by guesswork or deriving an absolute date from Keka ages. Quantifying recoverable jobs needs matched dated and undated source examples, with original discovery and observation times and the actual list, detail and validator history. Those inputs were unavailable in this review.

## Original audit verification

The crawler task workflow selects pushes that touch crawler files. Both test pushes ran the existing workflow. The report and traceability update are documentation only. The tests run in Actions with fixture HTTP servers and the workflow's disposable PostgreSQL service. No local builds or tests, workflow modifications, reruns, live board requests or production operations.

```sh
gh run watch 52602945651 --exit-status --interval 20
gh run watch 52604484893 --interval 20 --exit-status
```

The workflow runs `go test -timeout=25m -race ./internal/crawl`, `go test -timeout=25m -race ./internal/store` and the remaining packages with the race detector. It also runs samples, lint and Linux amd64 and arm64 builds. The first run's [crawl job](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52602945651/job/162773279448) failed only `related_job`, `same_title_different_URL` and `detail_period` in `TestSuccessFactorsReaderDates`. Both incorrect assignments produced 2024-01-02 for job 7. The period returned no fact.

The second [crawl job](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52604484893/job/162778577689) had exactly six failing subtests. These were the six synthetic regressions, including the same three as the first run.

| Reader and subtest | Selected evidence expected at store input | Actual input |
|---|---|---|
| SuccessFactors `hidden` | None from a hidden subtree | `sf.postingstartdate` day 2024-04-03 |
| SuccessFactors `related_job` | None from another card in an aside | `sf.datePosted` day 2024-01-02 |
| SuccessFactors `same_title_different_URL` | None from job 99 on job 7 | `datePosted` day 2024-01-02 |
| SuccessFactors `detail_period` | `postingStartDate` month 2024-10 | No fact |
| Zoho Recruit `period` | List `Date_Opened` month 2024-05 | No fact |
| Zoho Recruit `detail_period` | Detail `Date_Opened` year 2024 | No fact |

Each of the first three produced an unwanted UTC-midnight timestamp. Each of the last three correctly had a null timestamp but lost the literal display period. All Freshteam and Keka reader cases passed. None of the tested full fixture dates was dropped when the corresponding response was read.

The second [store job](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52604484893/job/162778578004) passed. All four platforms rejected the synthetic future input at storage. Preview proposed the explicit leap day, flagged conflicting days and refused the future label. The remaining text cases provided no usable evidence. These results cover the separate store test inputs. The synthetic wrong-job cases were intercepted before storage, so their downstream production impact remains unknown.
