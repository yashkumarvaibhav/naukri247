# Publication evidence through a job split

## Progress

**Release held at `c2aa406e`.** All 14 regression cases passed.
API core failed the 20k role label timing check. See the final section
for the measurements and outstanding checks.

Started from `c0e903b089596c43ccdbe086807676805c8458e8` on `task/dates-legacy`.
Tests first at `791a314aa6012dd0b279562f5c6cb150671013da`.
[Actions 52703076515, crawler / store-2, job 163106919910](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52703076515/job/163106919910)
uses the existing disposable PostgreSQL 18 service. No local execution of builds or tests.

## What the fixtures exercise

* `crawler/internal/store/board_legacy_apply_test.go` uses the normal
  `ApplyBoard` transaction. `TestLegacyLeverApply` gives four peers a fifth
  job with two sources one millisecond apart. Its primary observation omits
  the clock. The original hash and a changed description exercise both
  update paths. The controls keep both links in agreement, supply an explicit
  original, or move the conflicting link to a distinct job. The second
  observation checks stability.
* `TestLiveCreationSplitClock` gives an incompatible source a discovery
  earlier than its temporary canonical job's. The new creation is exactly at
  source discovery or one microsecond later on the same India day. The real
  move restores source discovery after insertion. Three, four and five peers
  separate a bad count from a false cluster and a false expiry credit when
  a group already qualifies. Two successful misses exercise canonical expiry.
* `crawler/internal/store/board_legacy_split_test.go` uses the moving,
  no-duplicate path from `cbcfadb115ad472ddcdef0d5b739e72d103f374a`.
  The predecessor job insert and source upsert are copied from
  `crawler/internal/store/apply.go` lines 510–541 and 634–653 with test-only
  names. In particular the upsert omits the new column. The test seeds
  synthetic source facts and requires real partitioning, an unchanged
  board, key and stamp, a new canonical ID and restored source discovery.
  The shared loader reads the additional fact for an assertion. The old
  writer receives only the source clock. The undated retained anchor
  takes the same restore branch in both revisions. This exercises the
  predecessor SQL in process without running a second crawler binary.

## Reproduction

The existing crawler task workflow runs the store package in Actions with
`go test -timeout=25m -race -v -skip '^TestCompanyLadderCost$' ./internal/store`
from `crawler/`. The cost test has its own job. The three new cases are
`TestLegacyLeverApply`, `TestLiveCreationSplitClock` and `TestLegacyWriterSplit`.
The harness requires the disposable Actions service and runs migrations
and writes as the limited crawler role.

## Before correction

At `791a314aa6012dd0b279562f5c6cb150671013da`, run 52703076515,
job 163106919910 failed all three tests. The other six jobs passed.

* `board_legacy_apply_test.go:56,74` logged two links, zero new jobs,
  `lever.createdAt`, instant precision and five votes in both retained cases.
  The expected four votes became five clustered jobs and zero eligible jobs.
  A real split logged one new job and six votes across six distinct jobs.
  The concordant control stayed at five. The original posting kept four votes.
* `board_legacy_split_test.go:88` reported `intact=true` for moves 2→5
  (Greenhouse), 3→5 (career JSON) and 4→5 (Workday), each in its own
  fixture. All three returned `posted/legacy.posted_at` with an effective
  stamp and all three flags true despite the two exclusions and one bound.
* `board_legacy_apply_test.go:141,156` reported votes / clustered / eligible
  of 4/0/3, 5/5/0 and 6/6/0 instead of 3/0/3, 4/0/4 and 5/5/0 for late
  creations. Four and five peers each kept one erroneous expiry credit.
  All three exact ties passed.

## Correction at `c2aa406e8acae45a896b60f6f2da2f9a8bf1d527`

All production paths below are under `crawler/internal/store/`.

1. `apply.go:350–358` keeps a source's equal Lever creation from filling
   an unattributed canonical fact. Previously, resolving an omitted date
   recovered a private source creation. The equal-stamp branch in
   `date_choice.go:66–71` then promoted it to live canonical evidence.
   The source still keeps its proof. For the raw canonical stamp, 048
   can attribute creation only after checking every link. A genuine
   original can still win. A split can leave two separately supported
   creations, so six votes in that control are correct.
2. `migrations/048_publication_dates.sql:240–254` lets a moved source
   carrying a live exclusion or bound reach the existing keyed refresh.
   The previous fast return skipped the destination, and restoring
   discovery on the same side of the cutoff never triggered another check.
   The source retains its live evidence. A fresh raw destination on these
   risky readers falls back to first discovery pending independent proof.
   It does not inherit a verified posting or a bulk vote from the prior job.
3. The same file at lines 330–335, 359–363 and 439–442 checks discovery
   when counting live creations, granting expiry credit and joining a
   cluster. `publication.go:240–296` applies the same rule to stored and
   proposed preview contributions. The exact instant tie and the explicit
   literal-day exception remain valid. A later instant on the same day
   retains the raw stamp and precision, with no cluster membership,
   effective posting, window, freshness or newness. The moved-source
   preview is also asserted in the correction commit.

The existing partial creation index, company/day grouping and keyed job
refresh remain in place. No new catalogue pass, history rewrite, role,
grant, migration version or matching query. The discovery and search
columns, AL-2 checkpoint and opt-in predicates are unchanged.

## Inspection and limits

`git diff --exit-code cbcfadb1 b040d92 -- crawler/internal/store/apply.go crawler/internal/store/folded.go`
returned zero. A separate `diff -u` of the two copied functions against
`git show cbcfadb1:crawler/internal/store/apply.go` lines 510–542 and
634–653 returned zero after removing the test suffixes. Only formatting
with `gofmt -w`, repository inspection, Git operations and Actions
monitoring ran locally. The branch pushes selected existing workflows.
Monitoring used `gh run watch 52703076515 --interval 20 --exit-status`,
`gh run watch 52704888879 --interval 20 --exit-status` and
`gh run watch 52704888975 --interval 20 --exit-status`, exact-SHA run
lists, run views and numeric job logs.

These are synthetic state transitions. Neither the prevalence of those
states nor overlapping live clients, deployed grants or actual mail delivery
has been established. The mixed-writer test checks the split from the seeded
facts, not how often an employer would produce that history. A previously
recorded 048 will be skipped. Do not assume this corrects an installed
intermediate migration or makes a raw-date reader compatible. No production
action, replay or backfill was performed.

## After correction and remaining release gate

**Hold.** Both workflow runs below target code SHA
`c2aa406e8acae45a896b60f6f2da2f9a8bf1d527`.

[Action 52704888879, crawler / store-2, job 163112858045](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52704888879/job/163112858045)
passed the store package under the race detector in 624.965 s. All 14
new subtests ran and passed. The retained pair logged two links,
`legacy.posted_at`, unknown precision and four votes on both passes,
including changed content. The split, agreement and original controls
continued to report six, five and four votes respectively. All three
predecessor moves kept their source facts and raw clocks, with no
effective posting and all three flags false. All six live-clock cases
passed, including the moved-source preview and expiry assertions.
Independent proof, guarded undo, mixed writes, discovery boundaries,
visibility, reader permissions, keyed writer plans and matching lookup
tests also passed. All seven crawler jobs passed.

[Action 52704888975, api / core, job 163112857999](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52704888975/job/163112857999)
failed one of 389 tests, with zero errors and zero skipped. All 25
`AlertPublisherIntegrationTest` cases passed. The sole failure was
`MatchingJobsIntegrationTest.meaningStaysWithinItsLimitsForTwentyThousandJobs`,
reported through `verifySearchBudgets` line 87. In
`api/src/test/java/tech/naukri247/accounts/MatchingJobsIntegrationTest.java`
lines 3996–4014, the role label measurement subtracts the minimum disabled
time from the minimum enabled time. The log shows the following values in ms.

```text
off  [497, 496, 525, 488, 475, 485]
on   [516, 529, 529, 568, 529, 505]
actual 505 - 475 = 30
reference 52.178586   normal 43.969765   factor 1.186692401016926
limit 25 × factor = 29.66731002542315
```

Ordinary and ready 20k measured 519 and 308 ms. Ordinary, ready and
mixed 100k measured 3041, 1665.5 and 3304.5 ms. All five passed their
existing scaled checks. Combined scoring measured +54 ms against
62.76 ms. No failing date or matching parity assertion was reported.
The one comparison does not establish whether the date change caused
the role timing failure. No timing limit was changed. Investigation
beyond this single date correction round needs separate scope. No
manual rerun or additional code push was used to seek a passing sample.

After the API suite failure, the separate API-login migration and
isolation check, release checksum and upload, production JAR contents
check and final Java formatting comparison were skipped. The earlier
role provisioning and jobs migration steps completed.

Final job IDs from the exact-SHA run views follow.

| Workflow | Successful jobs | Failed job |
|---|---|---|
| [Crawler 52704888879](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52704888879) | store-2 163112858045, store-1 163112857950, build 163112857972, lint 163112857959, crawl 163112857908, other 163112857932, samples 163112857523 | None |
| [API 52704888975](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52704888975) | browser-dev-desktop 163112857639, browser-dev-mobile 163112857923, browser-prod-desktop 163112857998, browser-prod-mobile 163112858063, browser-ordered 163116399207 | core 163112857999 |

The only code paths changed relative to the starting SHA are the three
production files and two test files above. The records are this report
and `docs/TRACEABILITY.md`. No other migration, workflow, dependency,
seed, API, web or operational file changed. The documentation-only
follow-up falls outside the two task workflow path filters.
