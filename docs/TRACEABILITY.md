# naukri247 — traceability

_Implementors keep this table current: every requirement ID from `docs/SPEC.md` you implement gets a row with where
the code is and which tests prove it. Auditors check it against the code._

## Good matches in daily alerts · 2027-01-02

| Requirements | Implementation | Evidence |
|---|---|---|
| AL-2, AL-4 | `AlertPublisher.scan`, `AlertPublisher.text`, `ResendEmailSender.sendDigest`, `BrandedMails.jobAlert`, `resources/mail/job-alert.{html,txt}`, `resources/mail/job.{html,txt}`, `web/src/account-settings.ts`, `web/src/alerts-off.ts` | `AlertPublisherIntegrationTest` (`strongTakePriorityAndDroppedGoodMatchesDoNotCarryOver`, `noStrongOrGoodMatchSendsNoMail`, `goodOnlySendsWithoutWaitingAndOmitsMovedStrong`, `groupWithStrongAndGoodKeepsStrong`, `scanLimitCapsEachDayWithoutCarryingDroppedGoodMatches`), `BrandedMailsTest.alertVariantsCoverBandsPluralizationExplanationsAndSize`, `browser/branded-emails.spec.ts` · [report](reports/alert-good.md) |

## Welcome upload and crawl progress · 2027-01-02

- **U-5a, PR-3.** `web/src/accounts.ts` opens the picker and places feedback beneath it. `styles.ts` separates welcome controls on narrow screens. `profile.ts` reads and reviews the file in memory. See `profile.test.ts`, `browser/profile.spec.ts` and the [report](reports/small-repairs.md).
- **AS-7.** `web/src/admin-suite.ts` shows completed boards without a catalog denominator. Covered by `admin-suite.test.ts` and `browser/admin-gallery.spec.ts`.

## Fresher marks as 0–1 years · 2027-01-02

| Requirements | Implementation | Evidence |
|---|---|---|
| MA-3a, MA-4, MA-5, AL-4 | `Matching.markedRole`, `MatchingJobsRead.experience`, `Jobs.facts`, `BrandedMails.years`, `AlertPublisher.mail`, `render.ts`, `for-you.ts` | `MatchingTest.markedRoleWithoutYearsCountsAsZeroToOneOnly`, `MatchingTest.rankingScorerDoesNotReuseExperienceAcrossFresherTiers`, `BrandedMailsTest.markedRoleUsesTierLabelWhenYearsAreAbsent`, `facts.test.ts`, `fresher-filter.spec.ts` |

## Experience field precedence · 2027-01-01

| Requirements | Implementation | Evidence |
|---|---|---|
| CR-6, EX-10, EX-19 | `parse.PreferJobText`, `extract.extractExperience`, stored coverage v10 | `TestWholeJobOverField`, `TestKeepSiteYears`, `TestSiteFieldContext`, `TestStructuredExperienceWinsOverDescription`, `TestStoredExperienceReading`, `TestExportBounds` · [report](reports/years-field.md) |

## Prepared All jobs order · 2027-01-01

| Requirements | Implementation | Evidence |
|---|---|---|
| LJ-2, LJ-11, LJ-14–17 | 057 prepared group membership, keyed role decisions and conditional creation clusters, api/verify-publication-role.sql, ops/rollback-057.sql | TestBrowseSpeed, TestBrowseSpeedRollback, TestBrowseMidnight, TestBrowseFortySites, [comparison and reversal](reports/prepared-order.md#057-prepared-search-speed) |
| LJ-2, LJ-11, LJ-14–17, MA-6 | 056 change journal, creation peers, inclusive deadlines, `store.PrepareBrowse`, `prepare-browse`, Jobs.listSnapshot, PREPARED_GATE, browseProbe and readPage savepoints, browsePage with 051, logBrowseCounts | JobsIntegrationTest.preparedGateCoversActualPageDependencies, eachPreparedRightIsRequiredBeforeReadingThePage, sameSearchTracksBoardMinimumYearsAndMaximumMonths, lockedPreparedProbeKeepsOrdinaryGroups, failedOpeningProbeKeepsList, missingRegroupGrantKeepsSavedRepresentative, compareBrowseProjection, TestBrowseChangeLimits, TestBrowseCandidateDamage, TestBrowseMaintenanceDuringFill, JobsIntegrationTest.failedOpeningReadKeepsSnapshotAndArguments, browseCountsOneFinalOutcomeAndChangingFilters, TestPublicOpeningMembership, TestBrowseTruncateDuringSnapshot, TestBrowseLateCommit, TestBrowseHiddenPeer, TestBrowseCopyAndRollback, TestBrowseClosedMark, TestBrowseLastDay, TestBrowseWithoutText, TestBrowseMidnight, TestBrowseForwardConfirmations, TestBrowseBulkAndRecovery, TestBrowseLostJournal, TestBrowseRefreshDoesNotFenceWriter, TestBrowseFortySites, TestCutoverReaders, TestOldJobLifecycle, TestSecondJudge, JobsIntegrationTest.compareEveryCommittedWindowWhileChangingTheCatalog, browseRechecksGroupsDuringWritesWithoutRefresh, preparedOrderTracksEveryPublicationInput, preparedReadersKeepTheirSnapshotAcrossCrawlCommit, MatchingJobsIntegrationTest.broadReadyPublicationBudget, [SQL and results](reports/prepared-order.md) |

CR-1 · [Page encoding](reports/page-encoding.md) · `jobtext.Decode`, `crawl.toStore`, `careerpage` · `TestJobResponseEncoding`, `TestStoreTextEncoding`, `TestCountryMenuBesideShortRoles`.

## Closed marks · 2027-01-01

CR-9, EX-30, EX-33 and 02c-6 · `careerpage`, `extract`, `crawl`, `store`, `zohorecruit`.
`TestOwnMarks`, `TestClosedDetailOwnership`, `TestReopenIdenticalPosting`, `TestZohoTeaserRefresh`
and `TestDeferredTeaser` cover card headers, competing Open statuses, unrelated deadline headings and suffixes,
restoration and incomplete reads.
`TestMarksCache`, `TestMarksUpgradePartialBudget` and `TestLinkedUpgradeAcrossPartialLists`
exercise version 11 upgrades, rotation across 41 links, sibling capacity, failed probes,
same-ID inline and JSON reopening, and warm reuse. `TestAssignmentEvidence` and
`TestClosingDates` cover the PRF restriction and fixed labels. See [report](reports/closed-marks.md).

## Crawl startup · 2027-01-01

`crawl.omitBlocked` reads staged and quarantine reasons in seed order with one
`store.BoardCrawlBlocks` query for nonempty input. Single-board checks remain live.
Covered by `TestOmitBlocked` and `TestBoardCrawlBlocks`.

## Board write batching · 2027-01-01

| Requirements | Implementation | Evidence |
|---|---|---|
| CR-7, CR-8, CR-9 | `crawler/internal/store/{apply,apply_batch,scope}.go` preserves board transactions, source identity, date and expiry decisions while grouping independent writes | `TestBoardTrips`, `TestBoardWriterParity`, `TestMatchingLookupInserts`, [round trips](reports/crawl-writes.md) |

## Second-source publication dates · 2026-12-31

| Requirements | Implementation | Evidence |
|---|---|---|
| CR-3/7, LJ-14 | `KnownSources` and `applyFull` recheck unproved Workday siblings once per unchanged signature and rules version on partial boards | `TestWorkdaySecondSource`, `TestSecondSourceIndiaDay`, `TestSecondSourceSignatureControlsProof` · [report](reports/dates-second-source.md) |

## General Apply links · 2026-12-31

| Requirements | Implementation | Evidence |
|---|---|---|
| LJ-3, LJ-15, LJ-17, CR-8 | Migration 053, `api/verify-publication-role.sql`, `Jobs.job` and `markCareersPages` | `MatchingJobsIntegrationTest.careersPageRequiresSharedTargetAndNoDirectSource` and `broadReadyPublicationBudget` |
| U-13 job location | `web/src/labels.ts`, `render.ts`, `panel.ts`, `tracker.ts`, `for-you.ts` | `http.test.ts`, browser jobs-fallback, panel-interaction and tracker specs · [report](reports/no-place-note.md) |
| U-13, LJ-5, LJ-17 | `web/src/live.ts`, `types.ts`, `render.ts` and `styles.ts` | `facts.test.ts`, `browser/publication.spec.ts` and [Actions evidence](reports/general-link-hint.md) |

## Missing career JSON descriptions · 2026-12-31

| Requirements | Implementation | Evidence |
|---|---|---|
| CR-1, CR-3, CR-7, CR-8 | `platform/careerpage/{json,json_text,json_detail,reader}.go` binds text after list selection and proves one job | `TestJSONMissingBody`, `TestJSONDetailProof`, `TestJSONNoCrossJobProof`, `TestJSONRoleBoundaries`, `TestJSONRepeatedDetail`, `TestJSONCodePage`, `TestJSONGroupedUUID` |
| CR-1, CR-2, CR-3, CR-7 | `platform/careerpage/{json_detail,json_text}.go` restricts details to seeded origins, stops on refusal and checks nested ownership | `TestJSONRefusedHostStops`, `TestJSONJobObject` |
| CR-3, CR-5, CR-6, CR-9, CR-17, LJ-11 | `crawl/run.go` confirms identified JSON vacancies with decisive technical titles and refreshes empty stored page bodies | `TestPartialJSONTitleConfirmation`, `TestPartialListConfirmation`, `TestCareerPageStoredEmptyRefresh` |
| CR-2, CR-3, CR-5, CR-6, CR-9 | `crawl/run.go` and `platform/careerpage/json_detail.go` reuse the employer budget, waiting list, eligibility checks and stored decisions | `TestJSONBudgetAndEmptyCache`, `TestCareerJSONTextRefresh`, [comparison and limits](reports/empty-texts.md) |

## After the date release · 2026-12-30

| Requirements | Combined behavior | Evidence |
|---|---|---|
| CR-1, CR-3, CR-5, CR-6, CR-7, CR-9, CR-17 | Rules v9 joins city names and listing integrity on the final date and place base, with partial detail, Phenom and Oracle coverage | `TestCityNamesWithPlaceAlternatives`, `TestPresenceCityPreservesPublication`, `TestCardFallbackWithOldPlaceMark`, `TestPlaceMarkRecovery`, [merge order and file inventory](reports/after-dates-join.md) |

## Ordinary search fallback budget

MA-9 · `MatchingJobsIntegrationTest.broadReadyPublicationBudget` checks
`ordinary100k` and `mixed100k` against a strict 3,600 ms base with the
existing machine factor. The ready path keeps both ≤2,000 ms and <3,000 ms
before scaling. See [ten API measurements and the bfc79cf9 failure](reports/dates-role-measure.md#ma-9-ordinary-search-fallback).

## Role timing across publication views · 2026-12-30

MA-13, LJ-14 · [Comparison, raw samples and four plans](reports/dates-role-measure.md).
API 52776370901 core 163353817006 at 6d11dfd4 ran the temporary
`MatchingJobsIntegrationTest.compareRoleDateViews` and passed all 390 tests.
Across 56 balanced rounds, the median paired label cost changed from 7.0
to 6.5 ms, a −0.5 ms difference (95% interval −7.0 to +5.5 ms).
No change to 048 or MA-13. The diagnostic was removed after measurement.
The six-pair risk estimate applies only to this runner's sample.

## Legacy dates during Apply and splits · 2026-12-30

See [reproductions and correction](reports/dates-legacy-guard.md).
At 791a314a, crawler 52703076515 job 163106919910 reproduced all three failures.
At c2aa406e, crawler 52704888879 job 163112858045 passed all 14 subtests.
API 52704888975 job 163112857999 passed all 25 alert tests but failed
the 20k role label timing gate at +30 ms against 29.667 ms. Release held.

| Requirements | Implementation in `crawler/internal/store/` | Actions regression |
|---|---|---|
| CR-7/8/10, LJ-14 | `apply.go` leaves an equal disputed Lever creation to the canonical check in 048 | `TestLegacyLeverApply` covers retained links with unchanged or changed content, real split, agreement and explicit original |
| CR-7/8, LJ-14, AL-2 | 048 `capture_legacy_dates` checks a reassigned exclusion or bound even with an unchanged source key and stamp | `TestLegacyWriterSplit` uses the cbcfadb1 insert and upsert for Greenhouse, career JSON and Workday |
| CR-7/8/9, LJ-14, MA-6/7, AL-2 | 048 `creation_day_counts`, `published_job_dates`, `retain_creation_count` and `publication.go` respect restored discovery | `TestLiveCreationSplitClock` checks three to five peers, one microsecond late, exact tie, preview, all three eligibility flags and two-miss expiry |

## Phenom moving page boundaries · 2026-12-30

| Requirement | Implementation | Evidence |
|---|---|---|
| CR-1, CR-2, CR-8, CR-9, CR-17 | `crawler/internal/platform/phenom/phenom.go` retains original offsets identified during repair within the same page and retry caps | `TestPhenomMovingBoundaries`, `TestBoundedPageRepair`, `TestOverlappingPagesRecoverUnstableBoundaries` and [305-card results](reports/phenom-reorder.md) |

## Matching lookup · 2026-12-30

MA-6, LJ-11, MA-9 · [Migration 050 and CheckMatching](reports/matching-lookup.md).
043 failed in store 162935894872 at df5f7673. At 32cfc9eb crawler
52661753129 and API 52661753141 passed. Crawler 52663891991 passed again
with the fixed employer up to 16,000 jobs. TestMatchingLookupInserts and
TestMatchingLookupBatches verify typed equality, both deadlines, duplicate
keys and repair. TestMatchingLookupUpgrade verifies 047 through 050,
interruption, ACLs, relation locks, repeat and rollback. TestMatchingLookupScope
compares the untouched SQL with 043. Merged store and samples passed in 52669855121.

## Combined posting dates candidate · 2026-12-30

MA-13, MA-14, SF-4, MA-6 · At 0a564b6d,
`MatchingJobsRead.ordinaryCandidates` resolves the role fallback before
the full visible watermark window. The filter and scorer share that array.
`rolesControlEligibilityCreditsCardsAndAllJobsWithRuleFallback` checks the
executed projection, role predicate, null and missing predictions, near
matches, fields and scores. `measureRolePages` retains the alternating
20k comparison. API 52675094152 passed all 389 tests and all five browser
jobs. MA-13 measured +20 ms against ≤28.733892 ms. See
[MA-13 evidence](reports/posting-dates-candidate.md#progress).

MA-9 · broadReadyPublicationBudget checks the ready 100k median against
≤2000 ms × factor and separately <3000 ms × factor. See [parallel run
evidence](reports/posting-dates-candidate.md#progress).

At d915112c ready 100k passed at 1628 ms. Crawler 52672521103 and web
52672521133 passed. API 52672521139 passed all five browser jobs including
LJ-11 at both widths and themes. Only core failed, MA-13 role labels +31 ms
against ≤29.018426 ms. See [results](reports/posting-dates-candidate.md#progress).

At 83675f09 with b41b77d8 and audited 34a3644c, MA-14 passed at +35 ms
against ≤58.68 ms. API 52669855018 failed only the separate ready 100k
gate (1568 ms against ≤1551.462 ms). Connected stages skipped. Web
52669855063, crawler 52669855121 and ops 52669854993 passed. See
[release evidence and 048–050 rollback](reports/posting-dates-candidate.md#progress).

MA-14 · SearchTimingTest.combinedUsesTheLargerAllowanceAndScalesOnlyTheFixedPart
exercises both arms of the approved combined scoring budget.
TestCompanyLadderCost/PostingDateUpgrade measures 048–050 file and marker
times, samples exclusive locks and checks legacy date semantics.

MA-9, MA-12–15 · `MatchingJobsIntegrationTest.verifySearchBudgets` checks
both 20k pages, the 100k ready and ordinary medians on the applicable
layouts and all five scoring deltas. `SearchTimingTest` covers scaling,
strict and inclusive boundaries and refusal above 1.5.
`delayedCandidateQueryMissesTheNormalPageBudget` verifies a real SQL
barrier at factor one. See [reference samples and paired view costs](reports/posting-dates-candidate.md#progress).

At a803e32c API 52660247559 passed both broad layouts, arithmetic, delay
and memory checks. MA-14 added 57 ms against ≤50.659 ms after scaling.
Connected checks skipped. Web 52660247600 passed. Crawler 52660247569 passed all six jobs.

CR-3/5/7/9, LJ-14 · TestCandidateWarmPlacesAndDates, TestCandidateDetailTransport,
TestCandidateMissingDetailIsLocal and TestCandidateLaterListRetryBudget cover
the interaction of own-page location reuse, date facts and network retries.
See [release integration progress](reports/posting-dates-candidate.md#progress).
At `c8820661` after merging `cbcfadb1`, RulesVersion 7 and the combined
tests passed in crawler 52653447673 and web 52653447686. API 52653447766
matched both 100k orders but failed ready timing (1637.5 ms) and MA-14
(+46 ms). Ordinary medians also exceeded 3 s. Connected checks skipped.

[Integration report](reports/posting-dates-candidate.md) · CR-7/8/9, LJ-14, MA-9.
`TestReaderRecovery/{freshteam,zohorecruit}/absolute` exercises publication batch
apply, one-row undo, repeat preview and recovery on the combined migrations.
The follow-up accepts 048 or later in the shared history check. ConfirmationProbe
and broadReadyPublicationBudget isolate confirmation with explicit posting facts.
checkUnprovenWorkdayLink checks the raw stamp losing eligibility and rank.
The connected For you case also verifies the response count at midnight.
**Verified at `57546685`** · crawler 52645105597, API 52645106552 and web
52645105683 passed. Both shared studies reached restored preview. Both layouts
matched all 100,000 positions. The 2,065-board ordinary median was 2207.5 ms.
Connected midnight counts and labels passed at both widths in both themes.

At `e4541889` small parity passed but API 52643801376 missed ready and
MA-14 timing. Group ready timing and mixed comparison to report both.
At `5576cd95`, crawler 52640932545 completed the upgrade and reader
checks but both shared studies stopped at the 048 maximum-version assertion.
API 52640932500 failed ordinaryConfirmationParity and broadReadyPublicationBudget
on order. Scoring and grant checks passed. Web 52640932562 passed.

## Board insert plans · 2026-12-30

CR-7/8/9, MA-9 · [Insert plans and proposed migration](reports/posting-dates-writer-guard.md#progress).
The 400-job seed exposed a 043 matching plan on both 047 and 048.
No runtime changes to 048, 043 or the writer.
At `62dbb26c7cf14b221ab7d3154374b301f084e56f`,
[crawler 52645476490](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52645476490)
passed. [API 52645476498](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52645476498/job/162917531820)
passed the Java suite but failed the mobile profile browser deadline.
The two-workflow gate and the production fix remain open.
[Per-insert timings and nested plans](reports/posting-dates-writer-guard-evidence.txt).

| Evidence | Result |
|---|---|
| 52633074212 and 52635366631 | Baselines, 30,000 sources and the concurrent statistics snapshot |
| 232f7509 / 52637288385 | Both versions timed out in refresh_matching on job 129 |
| 52639716242 | The subsequent broad comparison also stalled |
| d9fc9714 / 52643878417 | Real nested 7,056-loop control and successful test-only singleton proposal |
| `TestMatchingLookupProposal` | Exercises 400 pairs and compares all typed rows with bad estimates in a disposable schema. Original `TestCompanyLadderCost/ReextractWithVectors` still uses unchanged 043. |

## Lever discovery after a source move · 2026-12-30

[Regression 52623432466](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52623432466/job/162843477437)
confirmed stale and missing creation votes after discovery alone changed.
[Crawler 52625085746](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52625085746)
and [API 52625085730](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52625085730)
passed at `df031c4391d934161b4b57019281dfe0f6d139c2`.
See the [restore checks and limitations](reports/posting-dates-writer-guard.md#discovery-only-restore).

| Requirements | Implementation in unreleased 048 | Store tests |
|---|---|---|
| CR-7/8/9, LJ-14, AL-2 | `capture_legacy_job` rechecks a clock-only change across the inclusive posting cutoff. Preview, votes, all three flags and expiry use the restored decision. | `TestLeverMoveDiscoveryOnly` with four and five identities, earlier discovery, exact tie, repeat and expiry |
| CR-7/8, LJ-14 | Existing link equality still gates creation proof when the clock changes. | `TestLeverMoveNonemptyURL` changes nonempty source and canonical URLs independently |

## Lever sibling concordance in unreleased 048 · 2026-12-30

See the [writer guard follow-up](reports/posting-dates-writer-guard.md#progress).
[Regression 52615059301](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52615059301/job/162814869506)
confirmed a stale fifth vote after a matching link arrived first.
[Crawler 52617773723](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52617773723)
passed the four combinations of timing and order and the existing writer and cost assertions.
[API 52617010618](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52617010618)
passed on the same SQL, including role isolation and the 100,000-job comparison.

| Requirements | Implementation in 048 | Store tests |
|---|---|---|
| CR-7/8, LJ-14, AL-2 | `legacy_job_candidates` checks every current Lever link. `refresh_legacy_dates` drops a disputed creation inference at the current job, employer and stamp. The preview, creation counts and companion agree. | `TestLeverSiblingCutoverOrder`, `TestLeverSiblingEdits`, `TestLeverSiblingMissingAndLiveEvidence` |
| CR-3/7/8/9, LJ-11/14 | `capture_legacy_dates` revisits source moves and surviving siblings. Only canonical expiry transfers a proved vote. Explicit proof, private exclusions and batch undo remain independent. | `TestLeverSiblingRekeyAndExpiry`, `TestLeverConflictNoExpiryCredit`, `TestLeverSiblingUndoAndRealPosting`, `TestLeverSiblingRiskAndIndependentProof` |

## Shared career JSON preview across 048 · 2026-12-30

[Crawler 52627799080](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52627799080)
passed on `a56784b5`. The [equal-clock extension](reports/posting-dates-shared-preview.md#equal-clock-controls-under-cr-7-and-lj-14)
checks changed JSON and stored discovery in two independent cutovers.

[Crawler 52616375505](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52616375505)
passed on `e649b530`. See [fixture, Actions evidence and limits](reports/posting-dates-shared-preview.md).

| Requirements | Boundary | Store coverage |
|---|---|---|
| CR-7/8, RL-4 | Distinct 047 source and job IDs, identical landing URL and instant, genuine 048 source and job history | `SharedPreview047`, `InsertShared047`, `TestSharedPreviewCutover` |
| CR-3/7/9/17, LJ-11/14 | Incomplete JSON, read-only review, changed response rejection, seven reviewed bounds, four controls and exact logical undo | `TestSharedPreviewCutover` checks raw dates, confirmation, card and matching visibility, three eligibility flags and the restored review token |
| CR-7/8, LJ-14 | Equal creation and update fields, differing edits, non-UUID keys, indirect and duplicate claims | `TestSharedPreviewEqualEdits` checks seven existence bounds, refusal with only four proven jobs, stale replay, unchanged control row versions, no freshness credit and exact logical undo |

## Legacy writer guard in unreleased 048 · 2026-12-30

See [writer guard results and rollback limits](reports/posting-dates-writer-guard.md).
[Crawler 52606511016](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52606511016)
and [API 52604635673](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52604635673)
passed on identical 048 SQL. The original cutover evidence below describes the earlier migration.

| Requirements | Implementation in 048 | Store tests |
|---|---|---|
| CR-3/7/17, LJ-11/14, AL-2 | `bind_date_fact` separates supplied proof from inherited JSON. `capture_legacy_dates` records risky source and job stamps without changing raw or discovery fields. | `TestCutoverLegacyWriter`, `TestCutoverLegacyClocks`, `TestCutoverInheritedEvidence`, `TestCutoverConfirmation` |
| CR-7/8/9, LJ-14 | `legacy_source_candidates` and `legacy_job_candidates` check identity, exact stamps and independent proof. The companion and preview use the same private keys. | `TestCutoverSourceChanges`, `TestCutoverWriterSourceIdentity`, `TestCutoverLiveCorroboration`, `TestLegacyLeverProofExpiryAndBoundaries` |
| CR-7, RL-4, LJ-11/14 | File retry skips the initial capture after commit. Existing rollback, ACLs, raw readers and guarded undo remain in effect. | `TestCutoverMigration`, `TestCutoverInterruptedVersionRecord`, `TestCutoverWriterBetweenFileAndMarker`, `TestCutoverWriterRecoveryUndo`, `TestCutoverReaders` |
| CR-7/10, LJ-14, MA-6 | Keyed capture and date basis, no history writes for undated attachments, partial index for legacy creation votes, unchanged public view SQL | `TestCutoverWriterCost`, `TestCutoverUndatedWriterCost`, `TestPublicationVisibility` |

## Posting date cutover · 2026-12-30

Synthetic PostgreSQL 18 checks in `crawler/internal/store`. [Run 52593740727](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52593740727/job/162741612861)
at `19c70bf5` failed only `TestCutoverLegacyWriter`. Six risky stamps qualified after old writes and again after repeat.
Old reads retained raw dates. See [048 cutover results and limits](reports/posting-dates-cutover.md).

| Requirements | Boundary | Tests |
|---|---|---|
| CR-7, RL-4 | 047 fixture, real 048 migrator, rollback, separate version record, repeat and private history | `TestCutoverMigration`, `TestCutoverInterruptedVersionRecord` |
| RL-4, LJ-1/11/14 | Old view signatures, access and raw reads, staged grants, visibility before and after legacy inserts | `TestCutoverReaders`, `TestCutoverConfirmation` |
| CR-3/7/17, LJ-11/14, AL-2 | Legacy source-only updates, changed canonical dates, new rows, discovery clocks and three eligibility flags | `TestCutoverLegacyWriter`, `TestCutoverLegacyClocks` |

## City names · 2026-12-30

| Requirement | Implementation | Evidence |
|---|---|---|
| CR-3, CR-5 | Rules v8, `filter/city_names.go`, `crawl/convert.go`, `crawl/run.go`, `store/apply.go`, `JudgeFacts.java` | `TestCityNames`, `TestDisplayCityDoesNotChangeScope`, `TestReuseListCities`, `TestPresenceCityRepair`, `TestJudgeCityAliases`, web city search. [190 decisions](reports/city-names.md) |
| CR-5, EX-A2 | Rules v11, `filter/location.go`, SuccessFactors address fields, list reuse and stored country reconciliation | `TestJuniperLoomStoredCountries`, `TestFableBreezyWarmCountries`, `TestFableMillStateFields`, `TestFableMillCountryRefresh`, `TestSuccessFactorsIN`, `TestSuccessFactorsFixtureCountries`, `TestEnterpriseFixtureCountries`, `TestModernINCountries`, `TestRippleINList`, [report](reports/india-codes.md) |

## MA-12 stored-job update cost · 2026-12-30

[TestCompanyLadderCost/ReextractWithVectors measurement and join inventory](reports/vector-trigger-measure.md) covers migration 039 and the 400-job re-extraction check.

## Role retention · 2026-12-31

- **CR-6, MA-12 to MA-14.** `crawler/tools/roles/fit.py` includes hidden-b3 in
  [seed 3 results](reports/role-table.md#combined-decision). `TestContract`, `TestParity`
  and `TestLeadParity` pin the refit. `store/job_roles.go` retains only previously qualifying
  unsure leads in [0.15, 0.20) before change detection. `TestStoredRoleLead` checks both
  boundaries. `TestRoleRetentionRefresh` checks stored picks, gap, level, text eligibility,
  a winning none, version changes and zero repeat writes. See the
  [40,000-job measurement](reports/role-table.md#actions-measurements).

## Role table · 2026-12-30

- **U-20.** `web/browser/admin-dashboard.spec.ts` observes the unlock POST and open dashboard during the connected check. [Failure evidence](reports/role-table.md#connected-browser-failure).

- **MA-12 to MA-14, CR-6.** [Fit and measurements](reports/role-table.md).
  `crawler/tools/roles/fit.py` refits both scores, compares the combined decision on four company shuffles, uses fixed cutoffs of 1.90 for technical fit and 0.20 for role margin. `TestCombinedLead` checks equality, the next float below 0.20 and a role-only return. See the [per-source comparison](https://github.com/yashkumarvaibhav/naukri247/blob/7efb2dc5/docs/reports/role-table.md#combined-decision).
  `internal/roles/{table,technical}.go` and `store/job_roles.go` score descriptions only for unsure jobs.
  `TestParity`, `TestLeadParity`, `TestContract`, `TestTechnicalLead`, `TestCombinedLead`, `TestUnsureDescriptionScoring`,
  `TestLevelParity` and `TestHiddenTechPublication` cover the fit, stored evidence and unchanged publication contract.
  `TestCompanyLadderCost/RoleRefresh/RoleTable40K` measures the full role and level pass and checks zero repeat writes for 20,000 ordinary and 20,000 unsure jobs. [Measured in Actions](reports/role-table.md#actions-measurements) on `e5dfa949` for the earlier fit.

## City evidence · 2026-12-31

| Requirement | Implementation | Evidence |
|---|---|---|
| CR-5, EX-A2 | `filter/city_text.go` uses leading place lists, clause checks and isolated title qualifiers. `store/{city_text,apply,city_backfill}.go` and `extract/details.go` keep provenance and search IDs separate from source identity and geographic decisions. `crawl/run.go` counts conflicts and foreign labels. | `TestCityText`, `TestCityFieldForms`, `TestCityTitleForms`, `TestCityEligibility`, `TestCityAbstentionCounts`, `TestCityTextStorage`, `TestBackfillCityText`, `TestLabeledBenchmark/city_cost`. [Sample review and stored jobs](reports/city-text.md) |

## Place scope · 2026-12-27

| Requirement | Implementation | Evidence |
|---|---|---|
| CR-1, CR-3, CR-5 | `crawl/{run,enterprise}.go`, `platform/careerpage/{reader,optional}.go` share DetailBudget across card and link rechecks | `TestLinkPlaceMarkBudget`, `TestCardFallbackWithOldPlaceMark`, `TestCardBudgetEndsBeforePlaceRecheck` and [merge checks](reports/place-scope-main.md) |
| CR-3, CR-4, CR-5 | `crawl/run.go`, `platform/careerpage/reader.go`, `filter/office.go` — versioned place exclusions and explicit India/worldwide offers | `store/TestPlaceMarkRecovery`, `crawl/TestLinkPlaceMarkBudget`, `TestEnterprisePlaceMarkBudget`, `TestSharedPlaceMarkPriority`, `TestPlacePriorityBeyondWorkerCount`, `TestRemoteLabelAtHeadOffice`. [Version change and reader evidence](reports/place-scope-office.md) |
| CR-3, CR-5 | Rules v8 in `crawler/internal/filter/{office,location,version}.go`, `crawl/convert.go`, platform location mapping and SuccessFactors office lists | `crawl/TestReaderOfficeScope` and `TestOfficeLabelBoundaries` exercise reader responses through postingPlace for both employer settings. [Office label report](reports/place-scope-office.md) |
| CR-3, CR-5 | `crawl/run.go` ownPagePlaces, `store/store.go` KnownSources | `TestOwnPageKnownPlaces`, `TestOwnPageStoredPlaces` (two crawls with PostgreSQL). [Progress](reports/place-scope.md) |
| CR-3, CR-4, CR-5 | `crawler/internal/filter/{location,place_scope,version}.go` (rules v7) | `TestPlaceScopeComparison` (main `b040d921`), `TestPlaceFieldPrecedence`, `TestStructuredPlaceDetails`, `TestRegionalOfficeWording`, `TestJoinedRemoteScope`, `TestJoinedRemoteLimits`, `TestPlaceLimitsAndOffices`, `TestStateContext`, `TestTownStateContext`, `TestPlaceScope`, `TestRepeatedWorldwidePlace`, `TestHomeBasedAndRepeatedWorldWording`, `TestWorldwideOrIndiaBesideForeignOffice`, `TestBareRemoteBesideForeignOffice`, `TestMexicoAndUSOfficeTowns`, `TestLocationTable`, Teamtailor `TestLocaleFeedMapsFieldsAndRemoteFlag`. [Stored location limits](reports/place-scope.md) |

## Late retries for lists and feeds · 2026-12-30

- **CR-2 / CR-3 / CR-9 / LJ-11.** Follow-up from `39b38cbd`.
  `crawler/internal/crawl/detail_transport_test.go` covers partial confirmation
  on job detail failures, the company budget, reader-specific stops and
  recovery after a later list page fails. `crawl/run.go` limits transport
  eligibility to list reads and records detail issues separately. `platform/types.go`,
  `platform/careerpage/reader.go` and `platform/jsonld/jsonld.go` distinguish
  individual job reads within Fetch. `TestSFForwardQueue` checks a deferred timeout.
  The tests failed first on `9a147fb8` in run 52644281808, crawl job 162913491063.
  All six jobs passed on `07fe594e` in [run 52644822884](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52644822884),
  including the crawl and store race suites. [Checks and confirmation counts](reports/crawl-transient-retry.md#follow-up-verification).

- **CR-2 / CR-3 / CR-9.** [Report](reports/crawl-transient-retry.md).
  Regression tests in `crawler/internal/crawl/transport_late_test.go` cover job list
  transport failures, final board accounting, valid empty lists and refusal cases.
  `httpclient/{job_failure,transport,client,challenge}.go` mark only failed job hops
  and recheck challenges. `crawl/run.go` limits the transport queue and elapsed
  time, preserves the shared budgets and records one outcome. `TestJobTransportEvidence`,
  `TestLateJobTransportBurst` and `TestLateJobTransportStop` check eligibility and limits.
  Tests failed as expected on `83ec0931` (crawl job 162906143152). All six checks passed
  on `35b96ce7` in [run 52642678650](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52642678650).

## Partial lists and Oracle offices · 2026-12-26

| Requirements | Implementation under `crawler/internal/` | Evidence |
|---|---|---|
| LJ-11, CR-1, CR-5, CR-6, CR-9, CR-17 | `crawl/run.go`, `store/apply.go`, `store/store.go` | `TestPartialListConfirmation`, `TestPartialEnterpriseStoredText`, `TestCareerPageRefreshAndAdmission`, `TestPartialPhenomPublication`, `TestPartialListVisibilityAndClosure` |
| CR-1, CR-3, CR-4, CR-5 | `platform/enterprise/oracle.go`, `crawl/run.go`, `crawl/enterprise.go` | `TestOracleOfficeTowns`, `TestOracleTownCatchup`, [report](reports/partial-lists.md) |
| CR-1, CR-3, CR-4, CR-5 | `platform/enterprise/oracle.go` (unchanged; verified at `871aa32e` in run [52675752038](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52675752038)) | `TestOracleOfficeTownScenarios`, `TestOracleListCountry`, `TestOracleOfficeDetailRetryable`, [report](reports/oracle-office-check.md) |

## Site publication dates · 2026-12-27

| Requirement | Implementation | Synthetic evidence |
|---|---|---|
| LJ-11/14, SF-4/5, MA-6/7/9 | `MatchingJobsRead.candidates` and `ordinaryCandidates` take the original statement clock and one full visible maximum before the date join, exclusions and cap. | `ordinaryRankingReadsTheVisibleInputOnce`, `watermarkPrecedesFiltersTrackerLookaheadAndCap`, missing companion, empty catalogue and concurrent arrival tests. `broadReadyPublicationBudget` and `CandidateTransferProbe` verified 100k rows in one window on 17 and 2065 boards. [52606587585](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52606587585) at `c3637867` passed all 56 steps and 382 JUnit tests. Ordinary medians 2795.5 and 2963.5 ms. Both plans spilled 20,990 kB for the window. [Earlier failures, plans, allocations and limits](reports/posting-dates-watermark.md) |
| LJ-11/14, MA-6/7/9 | API tests only. `MatchingJobsIntegrationTest.broadReadyPublicationBudget`, `CandidateTransferProbe`, `SqlGate` | 52596699333 passed at `6ae21648`. Mixed cards and both cursors, 100k ordered IDs, posting and confirmation instants, keyed reads after same-backend commit and rollback. Watermark took 28–29% of two extra mixed calls. Mixed service median 2280 ms, previously 3283.5 ms in 52594895182. [Raw timings, failed gate and limits](reports/posting-dates-transfer.md) |
| LJ-11/14, MA-6/7/9 | [API test order](reports/api-test-order.md) | CandidateTransferProbe checks 2,049 then 1 board for the synthetic company in broadReadyPublicationBudget. Shared totals remain diagnostics. |
| RL-4, LJ-1, CR-7 | `api/verify-publication-role.sql`, `Publication`, 048 companion only | `JobSeed.publicationAccess`, `publicationGrantsAreColumnOnly`, existing closed role checks |
| LJ-2/3/14, SF-4/5, MA-6/7/9/11, AL-2 | `Jobs`, `MatchingJobsRead`, `MatchingJobs`, `Matching` | `JobsIntegrationTest` cursor and discovery cases, `publicationBeforeCapsWindowsAndAlertsOnBothProjections`, 20k fixture, recorded searches and digest suites |
| LJ-11/13/14, TR, U-11/13/15 | `OutageCatalog`, `JobsController`, `Tracker`, web publication, labels, render, panel, live, for-you, tracker, snapshot and filter modules | `facts.test.ts`, `filter.test.ts`, `snapshot.test.ts`, `live-jobs.spec.ts`, `publication.spec.ts`, tracker and outage integration tests |

The local follow-up uses the revised 048 from `fd4790a`. The following coverage awaits Actions.

| Requirement | Implementation | Synthetic regression |
|---|---|---|
| LJ-2/3/13/14, TR | `Publication`, `OutageCatalog`, `JobsController`, `accounts.ts`, `publication.ts`, `live.ts` | `PublicationCalendarTest`, `literalPeriodSurvivesTrackerAndUpgradeOfTheOldCopy`, `facts.test.ts`, `snapshot.test.ts`, `http.test.ts` |
| SF-4/5, MA-6/7/9, AL-2 | Shared SQL evidence gate, `MatchingJobsRead` discovery and ID window, unchanged UTC search bounds | `calendarEvidenceControlsBothReadersAndNotificationWindows`, `allPostingWindowsKeepTheUtcSearchCutoffAndIgnoreDisplayOnlyEvidence`, `nextIndiaDayQualifiesButOldAndReclassifiedJobsCannotReopenTheDigest`, existing broad timing fixture |
| U-11/13/15 | `render.ts`, `styles.ts`, `panel.ts`, `tracker.ts`, `for-you.ts` | `publication.spec.ts` checks the rendered token's text range and horizontal fit at 360 and 1280 in light and dark |

[API contract, checks and staged rollback](reports/posting-dates-site.md)

### Publication visibility cost · 2026-12-29

| Requirement | Implementation | Synthetic evidence |
|---|---|---|
| LJ-14, MA-6/7/9/13/14/15, RL-4, CR-7 | 048 `published_job_dates` carries the date basis on the visible job and shares its two India days. Same barrier, legacy identity, independent confirmation and global creation counts. | `publicationReadsDateBasisFromTheVisibilityScan` failed in 52481120212 and passed at `ef1a7f15` in 52482338877. One / two executed source checks, every ordered ID, two pages, cap, grants and fallback passed. **Ready 1,374.5 ms passed. Ordinary 4,329.5 ms missed MA-9. Combined +42 ms failed and stopped both judge timings.** [Plans, other budgets and limits](reports/posting-dates-view-cost.md#one-scan-for-visibility-and-date-evidence) |
| LJ-14, MA-6/7/9/13/14/15, RL-4, SF-4/5 | `MatchingJobsRead.candidates` uses `Publication.RANKING_KEYS` to reuse checked evidence within the existing scan. Keyed reads and the order oracle retain the original projection. | `calendarEvidenceControlsBothReadersAndNotificationWindows` saw six planned predicate copies on each path in 52478185952 and one in 52479258086 at `bc33437f`. Both confirmed all 100,000 positions, source and board work, two pages, cap and fallback. **Ready 1,647 ms failed** the 1,500 ms gate. Ordinary 4,421.5 ms missed MA-9. Combined +58 ms stopped both judge timings. [Runs and plans](reports/posting-dates-view-cost.md#ranking-date-validation) |
| LJ-14, MA-6/7/9/13/14/15, RL-4 | `MatchingJobsIntegrationTest.BroadConfirmation` enables confirmation before the seed count and restores the original singleton state. The real ready trigger, source deadlines and executed candidate plan filters are checked. | `broadConfirmationExcludesStaleSourcesBeforeCounting` reproduced the missing marker in 52475427589 and passed both starting states with forced failure in 52476473425 at `d98966f7`. All 100,000 IDs, order, two pages, cap, fallback, role and judge checks passed in JUnit. Ready median **1,739 ms failed** the 1,500 ms gate. Ordinary 4,543 ms missed MA-9. Separate API-login step skipped. [Controlled measurement and plans](reports/posting-dates-view-cost.md#controlled-post-backfill-measurement) |
| LJ-14, MA-6/7/9/14/15, RL-4, SF-4/5 | `MatchingJobsRead.CandidateArrays` reuses each equal adjacent text array only within one candidate scan. SQL, snapshot, date and permission gates are unchanged. | `JobsIntegrationTest.candidateScanReusesRepeatedArrayValuesAndPreservesPerJobFacts` compares eleven openings with point reads in both modes. Failed on distinct strings in 52464420173. At `df6e82c8`, 52465378241 passed all 374 JUnit tests including both judge checks, cap and full ordered parity. Ready 1,027 ms and ordinary 2,134 ms before confirmation backfill. [Plans and post-backfill limitation](reports/posting-dates-view-cost.md#api-candidate-read-follow-up) |
| CR-6/7/17, LJ-1/11/14, RL-4, MA-6/9 | 048 `published_job_dates` evaluates 032/040 visibility and statement-time source membership independently of matching readiness | `TestPublicationVisibility` compares IDs and multiplicity through expiry and policy changes. `broadReadyPublicationBudget` and `checkOrdinaryPublication` compare both paths and keyed plans. [Plans, parity and limits](reports/posting-dates-view-cost.md) at `b837b7d5`. Crawler passed. Ready median 1,331.5 ms passed. API failed the 27 ms judge delta against 20 ms. |

### Publication performance · 2026-12-29

| Requirement | Implementation | Actions evidence |
|---|---|---|
| LJ-14, SF-4/5, MA-6/7/9 | `MatchingJobsRead.candidates` keeps the repeatable-read watermark, companion, joined filters and order before the cap. | `broadReadyPublicationBudget` checks a fresh statement per ranking, two pages, canonical membership and all 100,000 ordered IDs. `readyRankingAppliesPublicationOrderBeforeTheFullCap` covers 100,005 eligible rows with five edits. [Plans and timing results](reports/posting-dates-site.md#publication-performance-follow-up-2026-12-29-ist) |
| MA-1/1b, MA-3/4, MA-13/14 | `MatchingJobs.Ranking` owns a `Matching.RankingScorer` per search. Equal adjacent skill and role inputs can share only that component. `ProfileCatalog.norm` reuses compiled patterns. | `MatchingRankingTest.adjacentEqualSkillsNeedOneEvaluationButOtherFactsStillChangeTheScore`, recorded scoring comparisons and `meaningStaysWithinItsLimitsForTwentyThousandJobs` |

## Radancy · 2026-12-26

| Requirements | Implementation under `crawler/` | Evidence |
|---|---|---|
| CR-1, CR-2, CR-8 | `internal/platform/{types,enterprise/source,enterprise/radancy}.go`, `internal/seed/seed.go`, `internal/store/migrations/047_radancy.sql` | `TestRadancyLayout`, `TestRadancyRobots`, `TestFreshExtractionMigration` |
| CR-3, CR-4, CR-5, CR-6 | `internal/platform/enterprise/radancy.go`, `internal/crawl/{run,enterprise,admission}.go` | `TestRadancyPages`, `TestRadancyCountTech`, shared `TestRippleBacklog` |
| CR-5, CR-7, CR-8 | `internal/platform/enterprise/{radancy,small_inspect}.go`, `cmd/naukri247-inspect/main.go` | `TestRadancyDetail`, `TestRadancyInspect`, [report](reports/radancy.md) |

## For you with five saved skills · 2026-12-26

| Requirements | Implementation | Evidence |
|---|---|---|
| PR-5, SF-1–SF-6, MA-11, MA-15, AL-1–2 | `Profiles.readyForMatching` in `MatchingJobs` and `SearchPreferences`. Browse, alert and sweep readers reuse the latter. | `MatchingJobsIntegrationTest.fiveSkillsAloneUnlockRankingBrowseAndSearches`, `AlertPublisherIntegrationTest.fiveSkillsAloneCanReceiveADigest`. Sweep uses the shared reader by inspection. |
| MA-1, MA-4, MA-14 | `Matching.locationPart` in both scorers | `MatchingTest.unrestrictedPlaceAndModeEarnFullCreditInBothScorers`, `unknownLocationIsHalfAndUnknownModeBeatsAKnownMiss` |
| PR-5, SF-2 | Matching and search controllers, `web/src/accounts.ts`, `for-you.ts`, `search-preferences.ts` | `web/browser/for-you.spec.ts` keyboard paths and both themes at 390 and 1280. [Report](reports/for-you-for-all.md) |

## SuccessFactors sitemap and changing totals · 2026-12-26

| Requirements | Implementation under `crawler/` | Evidence |
|---|---|---|
| CR-1, CR-5, CR-7, CR-8 | `internal/platform/enterprise/{sitemap,sf_detail,sf_layout,sf_date,successfactors}.go`, `internal/filter/location.go` | `TestSFLocalizedForward`, `TestSFLayoutPlaces`, `TestSFBrandPlaceBeforePlainFields`, `TestSFLayoutDate` in `sf_layout_test.go`. See [layout verification](reports/enterprise-readers.md#successfactors-locales-and-unlabelled-places). |
| CR-1, CR-2, CR-3, CR-4, CR-5, CR-8 | `internal/platform/enterprise/{sf_detail,sf_read,source,successfactors,sitemap}.go`, `internal/filter/location.go`, `internal/crawl/{run,admission,convert,enterprise}.go` | `TestSFForwardQueue`, `TestSFForwardTitle`, `TestSFQueue700`, `TestSFListTransport`, `TestSFListStops` and [follow-up](reports/sf-sitemap.md#progress) |
| CR-1, CR-3, CR-4 | `internal/platform/enterprise/sitemap.go`, `internal/platform/types.go`, `internal/crawl/enterprise.go` | `TestSitemapTitleOnly`, `TestSFSitemapTitleOnlyWaiting` and [reader report](reports/enterprise-readers.md#title-only-sitemaps-and-phenom-prefixes) |
| CR-1, CR-3 | `internal/platform/types.go`, `internal/platform/phenom/phenom.go` | `TestPhenomInvalidPrefix`, `TestPublicEmbeddedListAndJobPosting`, `TestPhenomJobPrefixCanonical` |
| CR-1, CR-2, CR-5 | `internal/platform/enterprise/{sitemap,successfactors,inspect}.go`, `internal/filter/location.go`, `internal/httpclient/{client,enterprise,transport}.go` | `TestSuccessFactorsRobotsForbidsServices`, `TestSitemapAddressTriageChinesePostcodeAndBrand`, `TestSitemapHalfMissingAndLimits`, `TestInspectSitemapFolder`, `TestSFSitemapForeignPageIndianAddress`, `TestSFSitemapVerifyCountTech` |
| CR-3, CR-4, CR-8 | `internal/platform/enterprise/source.go`, `internal/platform/types.go`, `internal/crawl/{enterprise,run,admission}.go`, `internal/store/store.go` | `TestPagesChangingTotal`, `TestRipplePages`, `TestSFSitemap6000AddressesMultiRun`, `TestSFSitemapGonePageTwoMisses`, `TestSFSitemapHalfMissingClosesNothing` and [report](reports/sf-sitemap.md) |

## Robots cache · 2026-12-26

| Requirement | Implementation under `crawler/internal/httpclient/` | Evidence |
|---|---|---|
| CR-2 | `robots_cache.go` | `TestRobotsNoStoreRedirectFloor`, `TestRobotsRefreshFloor`, `TestRobotsShortDiskLifetime` and [report](reports/robots-floor.md) |

## Folded jobs · 2026-12-25

| Requirements | Implementation under `crawler/` | Evidence |
|---|---|---|
| CR-3, CR-4 | `internal/filter/version.go`, `internal/crawl/{run,convert}.go`, `internal/store/store.go` | `TestQuillRefreshBefore304` exercises a version 4 validator and subsequent 304 |
| CR-8 | `internal/normalize/url.go`, `internal/store/{folded,apply}.go`, `internal/store/migrations/045_source_facts.sql` | `TestJobNumbers`, `TestDistinctQuillLinks`, `TestQuillTitles`, `TestQuillBoardBridge`, `TestQuillNearText`, `TestQuillCitiesAndReplacement`, `TestHealQuillSavedJob` |
| CR-8 preview | `cmd/naukri247/main.go`, `internal/store/folded_preview.go` | `TestQuillPreviewAndCrossBoardText` and [report](reports/folded-jobs.md) |

## Small readers · 2026-12-25

| Requirements | Implementation under `crawler/` | Evidence |
|---|---|---|
| CR-1, CR-5, CR-7, CR-8 | `internal/platform/enterprise/{ripple,boards,kula,small_inspect}.go`, `cmd/naukri247-inspect/main.go`, `internal/seed/seed.go`, `internal/crawl/convert.go` | `TestRipplePages`, `TestSmallLists`, `TestSmallDetails`, `TestSparseRippleCapture` |
| CR-2 | `internal/platform/types.go`, `internal/httpclient/{public,enterprise,transport,client}.go`, `internal/platform/careerpage/reader.go` | `TestSmallGates`, `TestCareerPagePrivatePeer`, `TestSignedAndPaced`, `TestEnterpriseGuards`, `TestSmallIncomplete` |
| CR-3, CR-4, CR-6, CR-8 | `internal/platform/enterprise/source.go`, `internal/crawl/{enterprise,cohorts,run}.go`, `internal/store/migrations/046_small_readers.sql` | `TestSmallVerificationRouting`, `TestRippleBacklog`, `TestRipplePages`, `TestSmallIncomplete`, `TestFreshExtractionMigration` |

## Enterprise readers · 2026-12-25

| Requirements | Implementation under `crawler/` | Evidence |
|---|---|---|
| CR-1, CR-4, CR-5, CR-8 | `internal/platform/enterprise/{oracle,source}.go`, `internal/store/apply.go` | `TestOracleCountry`, `TestOracleUnknownFacet`, `TestOracleCountrySwitch` |
| CR-1, CR-5, CR-7, CR-8 | `internal/platform/enterprise/{oracle,successfactors,places,inspect}.go`, `cmd/naukri247-inspect/main.go`, `internal/seed/seed.go` | `TestOraclePublicText`, `TestOracleReadFailure`, `TestSuccessFactorsEmptyDetail`, `TestSuccessFactorsPublicLinkIdentity`, `TestOracleFacet`, `TestOracleIdentity`, `TestClassic`, `TestSuccessFactorsPaging`, `TestClassicPageWidths`, `TestModernPlaces`, `TestModernDateFallback`, `TestInspectLocalOnly` |
| CR-2 | `internal/platform/types.go`, `internal/httpclient/{enterprise,client,transport}.go` | `TestSeedBoundaries`, `TestEnterpriseGuards`, `TestModernRefusal` |
| CR-3, CR-4, CR-6, CR-8 | `internal/platform/enterprise/source.go`, `internal/crawl/{cohorts,enterprise,run,admission}.go`, `internal/store/{apply,store}.go`, `internal/store/migrations/042_enterprise_readers.sql` | `TestEmptyOracleRefresh`, `TestEmptyOracleExcluded`, `TestEmptyOracleCount`, `TestOracleEmptyTextAllowsExpiry`, `TestEnterprisePages`, `TestEnterpriseCohortAndLimit`, `TestEnterpriseBacklog`, `TestEnterpriseConfirmation` |

## Fill missing skills · 2026-12-25

| Requirements | Implementation | Evidence |
|---|---|---|
| EX-15, MA-1b | `extract/coverage.go`, `extract/skill_sections.go`, `extract/skill_employer.go`, `crawl/convert.go` | `TestFailureAnalysisOwnership`, `TestFillThreshold`, `TestFillManagerRequiresDutyEvidence`, `TestFillPrimaryAndStoredRole`, `TestFillStoredCraftDuties`, `TestFillMissedLines`, `TestFillContexts` |
| EX-F3, EX-F6, MA-2 | `skills/registry.json`, `skills/registry.go`, generated API profile catalog | `TestUATStageOrEnvironment`, `TestFillGeneralSkillOverlaps`, `TestFillOverlapBands`, `TestFillVocabulary`, `TestFillSpecificWithinField`, `TestLiteralSkillsInsidePhrases`, `TestFillAmbiguousMeanings`, `TestRegistryIntegrity`, `TestClassifierIsolation`, `ProfileCatalogTest` |
| CR-7, CR-10, CR-16 | `normalize/title.go`, `crawl/convert.go`, `crawl/run.go`, `store/apply.go`, `store/reextract.go`, `store/reextract_hash.go` | `TestIncomingTitleOnce`, `TestTitleBackfillKeepsListing`, `TestCrawlAfterReextract`, `TestCompanyLadderCost/ReextractBatchTrips` |

## Stored job refresh · 2026-12-24

| Requirements | Implementation | Evidence |
|---|---|---|
| CR-7, CR-10, CR-16 | `store/reextract.go`, `store/reextract_hash.go`, `store/apply.go` | `TestCompanyLadderCost/ReextractBatchTrips`, `TestCrawlAfterReextract`, `TestCompanyLadderCrawlAndReextract`, `TestReextractUnprovenHashAndRollback`, `TestReextractPreviewAndResume` |
| EX-10, EX-15, CR-16 | `parse/experience.go`, `parse/structured.go`, `extract/skill_sections.go` | `TestMixedExperienceRange`, `TestSkillFactLabels`, `TestStructuredExperience`, `TestSkillSectionBoundaries` |
| CR-2, CR-12 | `crawl/run.go` | `TestRobotsRetryDiscardsPartialDecisions`, `TestDetail429LateRetryDoesNotDuplicateDiagnosticRows` |

## Skills from duties · 2026-12-24

| Requirements | Implementation | Evidence |
|---|---|---|
| EX-15, MA-1b | `extract/ignored_clauses.go`, `ignored_clauses.json`, `skill_sections.go`, extraction-only `skills/registry.go` | `TestAuditHoldoutSkills/ReviewedClauses`, `TestReviewedClauseLoader`, `TestReviewedClauseBoundaries`, `TestWorkAfterEmployerReview` |
| EX-0, EX-15, MA-1b | `extract/skill_employer.go`, `extract/skill_sections.go` | `TestAuditHoldoutSkills/CompanyLines`, `TestEmployerProseInEverySection`, `TestRoleEvidenceBesideEmployerText`, `TestCandidateHeadings` |
| EX-F3, EX-15, CR-6 | `skills/registry.json` Context and `skills/registry.go` | `TestIndustryMeanings`, `TestClassifierIsolation`, `TestRoleEvidenceBesideEmployerText` |
| EX-0, EX-15, MA-1b | `extract/skill_sections.go`, `coverage.go`, `details.go` | `TestSkillsFromDutiesPostings`, `TestSkillSectionBoundaries`, `TestLongSkillListsNeedRoleEvidence`, `TestAuditHoldoutSkills/DutiesDev` |
| CR-6, EX-10, EX-19 | Shared JD and experience path unchanged | `TestSkillExpansionDoesNotChangeJDClassifierOrExperience`, `TestClassifierIsolation` |
| CR-7, EX-15 | `store/reextract.go` preview counters and `CoverageDetails` refresh | `TestReextractNoSkillToSomeAndDutiesRecompute`, `TestReextractPreviewAndResume` |

[Progress and dev score](reports/skills-from-duties.md)

## Shared skill registry · 2026-12-24

| Requirements | Implementation | Evidence |
|---|---|---|
| EX-F3, EX-F6, EX-15, CR-6 | `crawler/internal/skills/registry.json`, `registry.go`, frozen classifier in `catalog.go` | `TestClassifierIsolation`, `TestRegistryIntegrity`, `TestRegistryPhrases`, `TestOccurrenceCuesAndListBoundaries`, `TestLiveAuditFixes`, `TestExtractionVocabulary/dev` |
| CR-7, CR-16 | `extract/coverage.go` v7, `store/migrate.go`, `store/reextract.go` | `TestSyncRepairsAliasOwnerOnce`, `TestSkillChangesPerJob`, `TestReextractPreviewAndResume`, experience and fresher suites |
| MA-2, PR-1 | `tools/export-profile-catalog.go`, `profile-catalog.json`, `ProfileCatalog`, `Profiles`, `ResumeRules` | `TestRegistryNames`, `ProfileCatalogTest`, `profileCatalogCoversAllSourceSkillsRolesAndAliases`, CI export comparison |

[Review decisions and clause results](reports/skill-registry.md)

## Experience reading · 2026-12-24

- **CR-7 / EX-10 / EX-15 / EX-19 / MA-5 / D-077 / D-083 / D-084.**
  `crawler/internal/parse/experience.go` collects required and preferred statements.
  `parse/requirements.go` resolves degree paths, real alternatives, simultaneous floors and role
  bands. `extract/coverage.go` and `extract/details.go` store bounded private evidence and derive
  eligibility and suggestion inputs. See `TestExperienceDecisions`, `TestExperienceRequirements`,
  `TestStoredExperienceReading`, `TestAuditHoldoutYears/Context` and
  `TestTitleScopeAndOptionalDurations`.
- **EX-10 / EX-19 follow-up.** `parse/experience_scope.go` and `parse/structured.go`
  apply applicant, month, preference and minimum checks. `TestApplicantScope`,
  `TestExperiencePreferencesInContext`, `TestCampusExperience` and
  `TestSimultaneousScopeAndAlternatives` cover the live-trial regressions.
  `TestKeepExperienceDecisions` guards the 42 marked controls and one additional correct
  trial decision. Both contextual samples are scored against unmodified labels in CI.
- **EX-10 / EX-19, third sample.** `parse/education_paths.go`, `parse/experience.go` and
  `parse/requirements.go` bind education paths while retaining independent role requirements.
  `TestEducationPathsInContext`, `TestDegreePathEvidence` and `TestExperienceLabelsAndActivities`
  cover both orders, fallback credentials, activity wording and list headings.
  `TestAuditHoldoutYears/Context` scores both original bound pairs and the third sample’s
  minimums, with prior decisions checked per row. Version stays at 6.
- **CR-16 / CR-12.** Version 6, `store/reextract.go` and `cmd/naukri247/main.go`.
  `TestYearChanges` and `TestReextractPreviewAndResume` check paired published counts and read-only
  preview. See the [report and labelled misses](reports/experience-reading.md).

## New-board admission · D-188 · 2026-12-23

- **CR-5** Greenhouse mode-only places and unchanged fixtures are covered by `TestCloudflareLocations` and `TestUnchangedGreenhouseLocations` ([report](reports/companies-greenhouse-place.md)).
- **CR-3 / CR-5 / CR-8 / CR-11 / CR-12 / CR-13 · Greenhouse admission follow-up.**
  `crawler/internal/crawl/admission.go` checks geography before and after detail and records
  unresolved locations separately. `internal/platform/greenhouse/greenhouse.go` reconciles available
  application URLs during full verification. `TestGreenhouseCandidateExport` and
  `TestGreenhousePromotion` run the same [fake boards](../crawler/internal/admissiontest/greenhouse.go)
  through both outputs and check request counts, proposal costs and existing rows.
  Greenhouse `TestFetchAndDetail` protects the ordinary list URL. Version 1 holds are covered
  by `TestKeepRequiresFullEvidence` and `TestPromoteReviewsUnprovenBoards`.
  [Reproduction and limits](reports/board-admission-quality.md#greenhouse-detail-follow-up)
- **CR-3 / CR-5 / CR-6 / CR-11.** `crawler/internal/crawl/{run,admission}.go` and verification-only
  signals in `internal/platform` cover distinct eligible counts and final detail checks.
  See `TestAdmissionBoundaries`, `TestAdmissionFullList`, `TestAdmissionReaderEvidence`,
  `TestAdmissionFinalLocation`, `TestAdmissionUnfinishedDetail` and `TestLegacyReceiptIsDiagnosticOnly`.
- **CR-11 / CR-12 / CR-13.** `crawler/cmd/naukri247/main.go` and
  `crawler/cmd/naukri247-discover/promote.go` gate candidate exports and offline proposals.
  See `TestKeepRequiresFullEvidence`, `TestPromoteReviewsUnprovenBoards` and
  `TestBudgetCostsRetainCadenceAndElapsedFloor`. [Report and limitations](reports/board-admission-quality.md)

## Scheduled crawler startup — 2026-12-23

- **CR-12 / CR-13 / SE-4.** `crawler/internal/store/{store,open_error}.go` reduces
  database failures to fixed stages and causes, discards driver details and closes
  failed pools. See `TestOpenParseFailure` and `TestPingOrClose`.
- **CR-13 / AS-4.** `crawler/cmd/naukri247/{main,crawl_startup}.go` limits a
  scheduled crawl to one extra open within its existing deadline. Migration,
  housekeeping, pause, roster, crawl and health checks are outside the retry.
  `TestCrawlStartup`, `TestScheduledCrawlScope` and `TestWaitForDatabase` cover
  ordering, cancellation, failure, recovery, output and the two-second delay.
  [Evidence and limits](reports/crawler-startup.md).

## D-180 — 2026-12-14

- **CR-5** — `filter/location.go`, `crawl/run.go`, `crawl/convert.go`, `store/apply.go` and migration 036. See `TestAuditLocations`, `TestStateContext`, `TestIndustrialTowns`, `TestTownStateContext` and `TestStoredLocationRecheckedOnListing`.
- **CR-6** — migration 035 keeps unsure jobs out of publication. See `TestStoredLocationRecheckedOnListing` and `JobsIntegrationTest.unsureJobKeepsSavedSnapshotButLeavesAlertsAndDetail`. [Audit and assumptions](reports/unsure-hide-location.md).

## relevance-rules — 2026-12-11 (D-033, D-034, D-169)

- **CR-6.** `crawler/internal/jd`, `filter/tech.go` and `filter/relevance.go` limit evidence to the
  role, suppress repeated employer prose, require corroboration for weak titles and departments,
  and apply the revised exclusion, electronics, AI/ML, gig, support and analytics rules.
  Coverage includes `TestRelevanceDuties`, `TestClassificationIgnoresEmployerCohortAndRepeatedPhrases`,
  the 354-row `TestLabeledBenchmark`, and the existing incident, neighbor and holdout suites.
  `TestCommercialEngineeringTitleWaitsForDuties` and `TestWorkdayReadsMixedCommercialEngineeringDetail`
  verify the mixed commercial title rule and the Workday detail fetch for JR103810.
- **CR-6 audit fix.** `filter/scope_evidence.go` and `filter/tech.go` require affirmative non-tech
  evidence for a hide. Sparse role evidence produces an unsure keep. The 39 labelled audit misses
  run alongside the 28 second-audit cases in `TestRelevanceAuditRegressions`. The second fix protects
  technical delivery for customers, separates freelance engineering from data gigs, and refines physical-work
  exclusions. `TestCustomerTechnicalWorkAndScopeBoundaries` covers those decisions. The audit owner draws the
  next hidden sample separately.
- **CR-12.** `reclassify --dry-run --manifest-out` reads the visible catalog in one read-only
  transaction and produces bounded publication-holds plan input. See `TestReclassifyPreviewAndPlan`,
  `TestReclassifyManifestsRespectPlanLimit` and `TestReclassifyFilesUseHoldManifestFormat`.
- **CR-7 / CR-16 / EX-F3.** Contextual aliases and extraction version 5 update skill detection.
  `reextract --dry-run` reports the published-job count per reviewed skill before and after.
  See `TestContextReviewedSkills` and `TestReextractReportsDictionaryChanges`.
- [Implementation and audit report](reports/relevance-rules.md)

## admin-suite-crawler — AS-6 and AS-7

- **AS-6.** Migration `032_admin_catalog_crawl.sql` adds job moderation, apply-link overrides, board
  quarantine and staged sources. `jobs.published_jobs_facts` is replaced in place: hidden jobs drop out,
  a job drops out when every source sits on an active quarantine, and the served apply URL is the override
  when one is stored. The outer `jobs.published_jobs` view is left untouched so a publication hold added
  on another branch still applies. `noteApplyOverride` sets `needs_review` when a later crawl sees a
  different source apply URL. Scheduled and targeted crawls skip quarantined boards and never request a
  staged source. Source rows, canonical ids, absence counters and closure rows are not removed by a hide
  or a skip.
- **AS-7.** `jobs.crawl_runs.partial` and `jobs.crawl_run_boards` record each run, its board failures and
  its published changes. `naukri247 controls` expires unclaimed requests after two hours, keeps at most
  ten queued, refuses a fourth retry of one board on the same Asia/Kolkata day, and claims one row with
  `FOR UPDATE SKIP LOCKED`. A live catalog lease defers the claim. `retry_board` uses the existing runner
  and lease. A full crawl claims `graceful_stop` between boards, finishes boards already in flight, saves
  a partial run and releases the lease. A scheduled run checks `jobs.admin_controls` before it starts; a
  missing table is not a pause. The crawler role is granted `SELECT` on `admin_controls` only when that
  table and role already exist. Wave 2 grants are listed in the task report and are not applied here.
- **Tests.** `TestNextCrawlRespectsModeration`, `TestCrawlControls`, `TestRetryBoardWritesTheRun`,
  `TestScheduledRunHonorsCrawlPause`, `TestGracefulStopFinishesTheBoardInFlight`.
  [Task report](reports/admin-suite-crawler.md)

## admin-suite-ops-api — AS-6, AS-7 and AS-8 (API)

- **AS-6.** `AdminCatalog` hides and restores jobs, stores an apply-link override only when both URLs are https on the employer domain or that job's ATS host, quarantines and releases boards, resolves reports, stages sources and proposes bulk changes. Migration `033_admin_catalog_views.sql` adds security-barrier views `catalog_admin_jobs`, `catalog_admin_sources` and `catalog_admin_boards` so staff can read hidden rows without `SELECT` on `jobs.jobs`. `ops/api-catalog-grants.sql` only grants. Publication stays on `jobs.published_jobs`.
- **AS-7 staff crawl progress.** AdminCatalog keeps saved totals separate from nullable currentBoardsDone. Dashboard shows `Running` with `<done> boards so far` below it (or `Running` alone) and unbroken `Status unavailable`; Progress and runs keeps the combined live heading, gives the degraded status card a `28px` bottom gap before `Recent runs`, and labels stacked phone run cells with `.adm-cell-label` (`Took`, `Failed`, `New`, `Updated`, `Closed`). AdminSuiteIntegrationTest, admin-suite.test.ts and admin-gallery.spec.ts (including `360×844` crawl-state captures) cover the change. See [report](reports/admin-crawl-progress.md).
- **AS-7.** Crawl status, runs and control requests read the 032 tables. A retry is refused while `crawl_scheduled` is paused, after 3 counted retries of that board on the Asia/Kolkata day, or when 10 requests are already queued. The API writes the request row. It does not call the crawl host.
- **AS-4 executors.** `CatalogBulkExecutor` and `BoardEnrollmentExecutor` run the stored payload after owner approval. Enrollment sets `staged_sources.status` to `enrolled`. `EnsureBoard` stays in the crawler; this API does not insert `companies` or `boards`.
- **AS-8.** Catalog and crawl routes are on `AdminApi` under `/api/admin`, with the existing guard, reason, CSRF header and AS-2 permissions. Lists return `{items, next}`.
- **Tests.** `AdminSuiteIntegrationTest` extends the permission matrix and checks that a hidden job, an
  overridden link and a quarantined board change `GET /api/jobs/{id}` in the next request, and that bulk
  hide and enrollment wait for approval. `JobsIntegrationTest` lists the new relations and still forbids
  base-table reads. [Task report](reports/admin-suite-ops-api.md)

## admin-suite-web — Admin suite, wave 1 (web)

Web only, against the AS-8 contract in `docs/ADMIN-SUITE.md`. The API and crawler are owned by other branches.
`GET /api/admin/session` returning 404 keeps the existing owner dashboard (`web/src/admin.ts`).

| ID | Where | Tests |
|---|---|---|
| AS-2 / AS-3 lock, TOTP unlock, idle 15 min, absolute 8 h, step-up once, permission nav, denied copy | `web/src/admin-suite.ts` (`decideAdmin`, `renderLocked`, `renderOpen`, `adminExpiry`), `web/src/admin-script.ts`, `web/src/http.ts` `/admin` | `web/src/admin-suite.test.ts` |
| AS-3 dashboard.read keeps the overview panels | `dashboardPanel` uses `parseOwnerOverview` / `ownerDashboardMain` | `web/src/admin.test.ts`, `web/src/http.test.ts` (404 session falls through) |
| AS-8 owner, support, privacy, catalog, crawl screens; reason 10–500; confirm on destructive and bulk | section renderers in `web/src/admin-suite.ts` | `web/src/admin-suite.test.ts` |
| AS-8 writes proxied only with `Origin` and `X-Naukri247-Admin: 1` | `web/src/accounts.ts` `adminWriteAllowed` | `web/src/accounts.test.ts` |
| AS-5 active announcement banner | `ANNOUNCEMENT_SCRIPT` in `web/src/admin-script.ts`, injected by `htmlResponse` | `web/src/admin-suite.test.ts` |
| AS-6 report this job for a signed-in job panel | `jobReportForm` in `renderJobPanel`, `REPORT_SCRIPT` | `web/src/admin-suite.test.ts` |
| WE-1 no error page; a failed read keeps shown data or a calm note | fragment 503, `renderSuiteUnavailable`, client `exchange` / `load` | `web/src/admin-suite.test.ts`, `web/src/http.test.ts` |

## admin-ui-rebuild — Admin UX (AU-1 to AU-7)

Supersedes the `/admin` visual shell and copy from wave 1 while preserving `AS-1`–`AS-9`, `AS-1b`, the `/api/admin` contract (plus `AU-3` additions), and signed-out/job-seeker pages. [Task report](reports/admin-ui-rebuild.md) · [Polish report](reports/admin-polish.md) · [Icons report](reports/admin-icons.md)

| ID | Where | Tests |
|---|---|---|
| AU-1 shell, top header (`Account settings`, `Sign out`, desktop staff role chips & `Jobs site`, compact single-row `<1024px` header with drawer role summary and two-row `<1024px` `.adm-mobile-strip-locked` header on locked/invite pages keeping staff role + `Jobs site` in `.adm-unlock-staff`, owner admin-only), left rail (`Announcements` under `SUPPORT` for non-owner staff, `OWNER` for owner) + `<1024px` mobile drawer & status strip, dark + light `#9a3412`/`#ff7438` themes, `roles` -> `staff` redirect, `safeAdminNext` section-preserving `/signin?next=` redirects, badge counts (`0` shown) | `web/src/render.ts`, `web/src/styles.ts` (`.adm-*`), `web/src/admin-suite.ts` (`ADMIN_SECTIONS`, `navLinksHtml`, `headerForOpen`, `renderLocked`), `web/src/http.ts` (`safeAdminNext`, `[data-admin-signout]`) | `web/src/admin-suite.test.ts`, `web/src/http.test.ts`, `web/browser/admin-dashboard.spec.ts`, `web/browser/owner-admin-only.spec.ts`, `web/browser/admin-gallery.spec.ts` |
| AU-2 / WE-1 page heads, list+panel stacks, unified change panels with 10–500 char reason counter, 5-min step-up hint, 8s toast + Undo, inline error keeping input & focus, visible `>=3:1` light & dark `#9a3412`/`#ff7438` focus outlines, 300ms skeleton, degraded last-good view, in-place dimmed idle lock (`#admin-lock-overlay` & locked header/strip), 5-wrong-code countdown clearing mismatch status, live bulk `title · company` preview with plain no-op labels (`Already hidden · no change`, etc.) and accurate change counts while pending, short audit target UUIDs, `HH:MM IST` / `9 Dec` formatting, no banned jargon | `web/src/admin-suite.ts` (`bulkTargetOutcome`, `renderBulkSection`), `web/src/admin-script.ts` (`bulkTargetOutcome`, `bulkPreviewSummary`, `refreshBulkPreview`), `web/src/time.ts` (`formatIstTime`, `formatIstDay`, `formatIstDayTime`), `web/src/styles.ts`, `api/src/main/java/tech/naukri247/accounts/AdminSuite.java` (`bulkPreview`, `noOpEffectPhrase`) | `web/src/admin-suite.test.ts`, `web/browser/admin-dashboard.spec.ts`, `web/browser/admin-gallery.spec.ts`, `AdminSuiteIntegrationTest.approvalsListBatchesPreviewsAndMarksPendingNoOpTargets` |
| AU-3 22 admin sections (`dashboard`..`backup-codes`) + `runs?run=` + `jobs?panel=apply-link` matching `docs/design/admin/*.dc.html`, aligned `jobs.crawl_runs` board OK/failure counts and unrecorded-failure fallback message across Dashboard/Runs/Failures (`AdminCatalog.runItems` `boardsOk`/`boardsFailed`, `runFailureCount`, `runOkCount`), plus allowed additions: `GET /api/admin/summary`, optional `NAUKRI247_CRAWL_SCHEDULE_IST`, `034_admin_session_device.sql` (`jobs.admin_sessions.device_label` via `AdminGuard.coarseDevice` and `User-Agent` forward on unlock), `/admin/invite`, and batched `GET /api/admin/approvals` / `/{id}` `summary`/`changes`/`reason`/masked `proposedByEmail` (`AdminSuite.approvalViews`) | `api/src/main/java/tech/naukri247/accounts/AdminApi.java`, `AdminSuite.java`, `AdminCatalog.java`, `AdminGuard.java`, `Settings.java`, `api/.env.example`, `crawler/internal/store/migrations/034_admin_session_device.sql`, `web/src/accounts.ts`, `web/src/admin-suite.ts` | `AdminSuiteIntegrationTest.summaryFiltersCountsByPermissionAndSessionStoresCoarseDevice`, `AdminSuiteIntegrationTest.approvalViewsIncludeSummaryChangesReasonAndMaskedEmails`, `AdminSuiteIntegrationTest.approvalsListBatchesPreviewsAndMarksPendingNoOpTargets`, `AdminSuiteIntegrationTest.crawlRunSummaryAndListAgreeWhenPerBoardRowsAreMissing`, `TestFreshExtractionMigration`, `web/src/accounts.test.ts`, `web/src/admin-suite.test.ts`, `web/browser/admin-gallery.spec.ts` |
| AU-4 owner-only `/admin` unlock screen without staff-invite form, and `/admin/invite#<token>` client fragment extraction (`history.replaceState`), checklist + TOTP accept or paste fallback | `web/src/admin-suite.ts` (`renderLocked`, `renderInvite`), `web/src/admin-script.ts`, `web/src/http.ts` | `web/src/admin-suite.test.ts`, `web/browser/admin-dashboard.spec.ts`, `web/browser/admin-gallery.spec.ts` |
| AU-5 screenshot gallery in connected Worker CI (`owner`, `catalog`, `support-privacy` roles; empty states; unrecorded-failures state; 1440×900 & 390×844; dark & light with focus preservation across `switchTheme`; `index.html`; `CiServer.clearOutageCatalog` resetting outage catalog after capture) + 390/360px locked-header & overflow checks, card-containment, input-label & focus/palette contrast checks (`naukri247-admin-gallery-<sha>`) | `web/browser/admin-gallery.spec.ts`, `.github/workflows/api.yml`, `api/src/test/java/tech/naukri247/accounts/CiServer.java` & `FakeProviders.java` | CI step `Production Worker admin UI rebuild gallery and assertions at 1440px and 390px` |
| AU-6 `AS-1`–`AS-9` & `AS-1b` permissions, masking (including approval `summary`, `changes`, `reason`, `proposedByEmail` and absent raw `payload`), step-up, audit, approvals, data boundaries & job-seeker UI preserved (`Account settings` header label in `e1eca2f`) | `web/src/accounts.ts`, `web/src/render.ts`, `web/src/admin-suite.ts`, `api/` | `AdminSuiteIntegrationTest`, `AdminOnlyOwnerIntegrationTest`, `web` unit & browser suites |
| AU-7 23 inline Tabler Icons outline SVGs (`18×18`, `stroke-width="1.75"`, `currentColor`, `aria-hidden="true"`, `focusable="false"`) in `navLinksHtml` (sidebar + mobile drawer, icon-free group labels, `--muted` rest / `--text` hover / `--accent` active, `44 px` height, right-side badges, no wrap at `256 px`, no overflow at `360/390 px`, MIT notice in `THIRD_PARTY_NOTICES.md`) | `web/src/admin-icons.ts`, `web/src/admin-suite.ts`, `web/src/styles.ts`, `THIRD_PARTY_NOTICES.md` | `web/src/admin-suite.test.ts` (`AU-7 every ADMIN_SECTIONS id...`), `web/browser/admin-gallery.spec.ts` |

## catalog-relevance-repair — publication holds and per-posting scope

Audit follow-up on `task/catalog-relevance-repair`. Finding-to-test coverage:

- **Outage fallback.** `OutageCatalog.latest` serves a digest-bound `publication-fence` when the jobs
  revision read fails, and withholds a mixed revision/file pair, an interrupted fence, and a restarted
  reader. A crawler eligibility change bumps the same revision. Tests:
  `JobsIntegrationTest.outageFallbackServesAFenceBoundExportWhenJobsReadsFail` and
  `publicationHoldHidesEverySurfaceUntilACleanExport`.
- **Deduped scope.** One source decision cannot erase another. Identical repeats and HTTP 304 do not
  rewrite canonical labels or bump the revision. The last source still expires; a remaining rejection
  unpublishes without deleting the job. Tests: `TestDedupedScopeAndRepeatDoNotChurn`,
  `TestLastSourceDisappearanceStillExpires`, `TestPresentSourceDoesNotAccrueAbsence`,
  `TestScopeUpdateUnpublishesWithoutDeleting`.
- **Hold and relabel.** Relabel-only stays published under the reviewed domain. A stale basis fails
  before a write. An exact retry does not bump the revision. `jobs.published_role_evidence` is the
  read-only Stage 2 projection, including legacy rows. Tests: `TestRelabelStaysPublishedAndRejectsAStaleBasis`,
  `TestPublicationHoldPlanApplyRollback`, the API-role allowlist, and `ops/verify-api-role.sql`.
- **Incident evidence.** The 13 fixtures use production-shaped titles and duties, including the aerospace
  tool list and the ASML false India label. Neighbors are a separate contrast set. The holdout stays an
  author-split synthetic regression. Tests: `TestCatalogIncidentFixtures`, `TestCatalogNeighbors`,
  `TestCatalogHoldout`.

- **CR-5.** Explicit on-site evidence in a non-India country is dropped before a company-India or
  `location_unknown` keep. A bare India label with no city does not outrank an on-site workplace named
  only in the description. A named India city stays. Two-letter codes that collide with a foreign
  abbreviation (CT, TN, UT) do not count as India when the text names that country and no India city.
  `crawler/internal/filter/location.go`. Tests: `TestLocationTable` (`wilton ct`, bare India, Bengaluru).
- **CR-6.** Scope is the main duties and mandatory qualifications. Weak department placeholders do not keep
  an ambiguous title. Contrary duties overturn a weak keep. Generic or preferred tools do not outvote
  those duties. Decisions record reason, evidence strength, and typed primary, co-primary, and secondary
  role labels. `crawler/internal/filter/tech.go`. A co-op in the role title is an internship even when
  structured employment says full-time. `crawler/internal/parse/parse.go`.
  Tests: `TestTaxonomyTitles`, `TestScopeExclusionsAndEvidence`, `TestLabeledBenchmark`,
  `TestCatalogIncidentFixtures`, `TestCatalogNeighbors`, `TestCatalogHoldout`, and the job-type cases in
  `parse_test.go`. Fixtures: `crawler/internal/filter/testdata/catalog_relevance/`.
- **CR-8 / CR-9.** Source presence and the source's scope decision are separate. Canonical labels are
  chosen from live source evidence. `crawler/internal/store/scope.go` and `apply.go`. A source that
  remains in a complete response does not accrue an absence miss. HTTP 304 confirms the board and does
  not reclassify. Two genuine absences still expire the last source.
- **CR-12.** `publication-holds plan|apply|rollback` supports hold-only and relabel-only. Migration
  `029_publication_holds.sql` adds the hold table, per-source scope columns, the revision, the
  `published_jobs` exclusion, and `published_role_evidence`. The API may select the revision view and
  the role-evidence view. It may not select the hold table or its identity sequence. The outage file
  stays schema version 1. The publication fence binds the revision to the payload digest.
  [Task report](reports/catalog-relevance-repair.md)

## admin-live-dau-mau — Jobs activity

- **AD-2 / U-20.** `UsageActivity` and `UsageActivityController` store an account-level opt-in and one
  IST day per opted-in account that opens `/jobs` or a signed-in job page. Collection stays off
  until `NAUKRI247_USAGE_ACTIVITY_COLLECTION` is true. The server owns the account id and the day.
  Withdrawal and account deletion remove the days. Rows older than 45 IST days expire.
  `naukri247-backup` omits the day, observation, intake-gap, heartbeat and recording-generation
  data on every dump and keeps the tables, the consent row, the collection-start marker and the
  synthetic witness marker. A day is observed only after the configured Worker delivers an
  authenticated opt-in request. A no-consent SQL probe does not certify it. The witness is
  excluded from the reported counts and the owner account totals.
  `GET /api/admin/overview` adds owner-only `usageActivity` when the Worker sends
  `X-Naukri247-Overview: 2`, and omits it otherwise. Missing coverage is not zero. `/admin` renders
  that section outside the account KPI grid and stays readable when the field is absent. Privacy
  and Account settings describe the choice. No analytics cookie, search text or profile field is
  stored.
- **Tests.** `UsageActivityIntegrationTest` covers default-off, opt-in, one row across devices and
  retries, prefetch, CSRF, IST boundaries, the audited 5/7/9 window, withdrawal during an open
  write, withdrawal between the coverage read and the 1/7/30 counts, account deletion, 45-day
  expiry, a beat hole versus a measured zero, a failed intake versus a measured zero, a
  collection-start value that survives beat deletion, a restored opt-in that does not record until
  a fresh opt-in, a broken activity route while the database probe succeeds, a failed canary while an
  ordinary heartbeat commits, a committed canary acknowledged after a lost response, a delivered
  quiet day whose synthetic witness is excluded from the usage and owner counts, and owner versus
  ordinary access including the overview header.
  `ops/tests/test-backup-roundtrip.sh` covers unconditional excludes, retained consent, start
  marker and witness marker, omitted generation, and an empty restore. `admin.test.ts`,
  `http.test.ts`, `accounts.test.ts`, `profile.test.ts`, `browser/admin-dashboard.spec.ts` and
  `browser/usage-intake.spec.ts` cover the section, a missing usage field, the private page, the
  gated Jobs beacon, a broken route and a Worker delivery that does not count.
  [Task report](reports/admin-live-dau-mau.md)

## owner-admin-only — AS-1b

- **AS-1b.** `GET /api/auth/me` returns `adminOnly` from the existing `OwnerId` (`NAUKRI247_OWNER_ACCOUNT_ID`).
  The owner lands on `/admin`. The Worker sends a signed-in owner from `/`, `/accounts/welcome`, `/jobs`,
  `/jobs/<slug>`, `/profile` and `/tracker` to `/admin` (`private, no-store`). The header is Admin, Account
  settings and Sign out. Account settings keeps security and sessions, hides email alerts, Jobs activity and
  profile editing, and refuses delete with `403 owner_account`. Job-seeker API routes return
  `403 admin_only_account` and write nothing. The alert sender skips the owner. Signup, DAU, MAU, profile
  and alert counts leave the owner out. Changing the setting makes the previous owner ordinary on the next
  request. Staff accounts are unchanged. Signed-out pages, including the public job preview, are unchanged.
- **Tests.** `AdminOnlyOwnerIntegrationTest` covers the flag, each job-seeker route group for the owner,
  an ordinary account and a staff account, the owner change, the KPI exclusion and the alert skip.
  `http.test.ts`, `admin.test.ts` and `browser/owner-admin-only.spec.ts` cover landing, redirects and the
  header. The connected browser file is in the production API workflow list.
  [Task report](reports/owner-admin-only.md)

## admin-v1 — Owner dashboard

- **AD-1 / U-20.** `OwnerId` reads optional `NAUKRI247_OWNER_ACCOUNT_ID` on each `GET /api/admin/overview`.
  `AdminOverview` and `AdminController` return aggregate account and published-catalog values with
  `private, no-store`. `/admin` in the Worker renders the KPI cards, 30-day IST signup chart and hiring-system
  donut, and uses the existing sign-in route. Missing, invalid, ordinary, expired and revoked access is denied.
  A client header or query does not grant access. Account totals, sign-in activity and the 30 signup
  days are one repeatable-read snapshot. A rejected or interrupted overview body is the private
  unavailable page.
- **Tests.** `OwnerId` and `AdminOverviewIntegrationTest` cover the access codes, cache headers, IST window
  boundaries, account deletion, and a committed deletion between the two account reads.
  `GatewaySecurityTest` covers the gateway on `/api/admin/overview`.
  `admin.test.ts`, `accounts.test.ts` and `http.test.ts` cover the parser, private HTML, the cookie-only
  read, and an interrupted overview body. `browser/admin-dashboard.spec.ts` covers signed-out redirect,
  the ordinary-account page, and 360 px and 1280 px in both themes with multi-day signups, an unavailable
  freshness value and a populated freshness value. The same browser check asserts that numeric KPI values
  in one row share a top edge when the labels differ in length. Synthetic owner id `424242424242` is CI-only.
  [Task report](reports/admin-v1-dashboard.md)

## 08a — Signed-in Jobs, Profile and Tracker accessibility

- **WE-2 / UX-SPEC §7 and §10.** No product behavior change. Existing connected Playwright suites
  keep the synthetic account and the 360 px and 1280 px projects. Added checks: the open job dialog's
  accessible name (`workspace.spec.ts`), Profile section focus on the new field and Escape returning
  to **Edit profile** with a visible ring, the conflict review dialog name (`profile.spec.ts`),
  Profile loading status and the keyboard focus ring on **Profile** (`profile-view.spec.ts`),
  tracker and share status roles, tracker keyboard movement, reduced motion, and Escape focus
  (`tracker.spec.ts`, `live-jobs.spec.ts`), and For you status plus a visible ring on **Locations**
  (`for-you.spec.ts`). Home and the dashboard are outside this pass.
  [Evidence](reports/08a-app-accessibility.md).

## Admin crawl history panel (D-151)

- Standalone owner-dashboard panel for schema 1 output from `ops/crawl_operations.py`. `web/src/crawl-history-panel.ts` and `web/src/crawl-history-panel.css.ts` render run dates, durations, board outcomes, jobs added, updated, and expired, and recorded failure reasons. Unavailable, malformed, and partial states stay visible. A missing or unreadable summary has no `data-value`, so it is not a zero-result run. The panel does not add totals again and does not import into the Worker.
- Synthetic preview: `web/fixtures/crawl-history/example-preview.html`, built from `ops/tests/fixtures/crawl-operations/example`. Tests: `web/src/crawl-history-panel.test.ts` and `web/browser/crawl-history-panel.spec.ts`. [Task report](reports/admin-crawl-history-panel.md).

## Admin crawl operations (D-149)

- Read-only summary of saved `crawl.Summary` JSON files. `ops/crawl_operations.py` reads a caller-supplied
  directory of `report-YYYYMMDD-HHMM.json` files and prints schema version 1. It does not crawl, schedule,
  publish, or add a dashboard route. Zeros stay zeros. Missing fields, null failure lists on a failed run,
  malformed JSON, duplicate ` (N)` copies, and the older last-checked fixtures are covered by
  `ops/tests/test_crawl_operations.py`. [Task report](reports/admin-crawl-operations.md).

## Admin analytics metrics (D-149, no SPEC id yet)

- No SPEC requirement id covers this round. The calculator is intentionally outside the Worker.
- **Active-user counts.** `web/src/analytics-metrics.ts` computes DAU, WAU, and MAU for IST calendar days.
  Windows are the report day, seven days, and thirty days, all ending on that day. Identity is the test
  account id. Qualifying events are page views, submitted searches, job opens, Apply clicks, saves, and
  tracker actions. A signup is not activity. Apply clicks stay clicks.
- **States.** A gap in `observedDays` makes the covering window and that day's totals missing. A fully
  observed zero stays zero. DAU/MAU is undefined when MAU is observed as zero. D1/D7 retention is immature
  when the return day is after the report day.
- **Tests.** `web/src/analytics-metrics.test.ts` and `web/fixtures/analytics/example-activity.json`.
  The collection proposal is `docs/analytics-collection-proposal.md`. The privacy notice is the audited
  Jobs activity text: off by default, no analytics cookie, and no search text. The calculator stays outside the Worker.
  Web task run 47735898209 on `7f307726396f8e65bf919a67cc5feb6a19dd97b2` passed 131 unit tests and failed 0.
  [Task report](reports/admin-analytics-metrics.md).

## 02d-c — Homepage catalog activity

- **LJ-7.** `updatedAt` remains `jobs.catalog_status.refreshed_at`, the qualifying full sweep.
  Coverage and the outage export still read that view. `Jobs.stats` loads counts, that timestamp,
  `activityAt` and `liveUntil` in one statement, with a 15-second cache. A cached lease is dropped
  when the API clock passes `liveUntil`. A missing `jobs.catalog_activity` falls back to the counts
  and `updatedAt`. A failed refresh keeps today's totals and does not serve yesterday's after midnight.
- **LJ-8.** `crawl.Run` starts, renews and clears `jobs.catalog_leases` (75s, heartbeat 25s, one row
  per run). Migration `028_catalog_activity` defines `jobs.catalog_activity` from `boards.last_ok_at`,
  `updated_at` of jobs in `jobs.published_jobs`, `job_closures.catalog_at` for a published closure
  (source expiry records that before the last source is removed, in the same transaction),
  and `coverage_roster.changed_at` for a real roster change. The hero says “Live · scanning employers”
  for an unexpired lease and “Last catalog activity … ago” when idle. `GET /home/catalog` is the
  same-origin aggregate refresh, including a page opened from the saved list. An older stats payload
  keeps “Updated X ago”, including after an edge-cache hit.
  [Report](reports/02d-c-home-live-crawl.md).

| ID | Status | Code | Tests | Notes |
|---|---|---|---|---|
| LJ-7 | done (CI, this branch) | `Jobs.HERO_SNAPSHOT_SQL` (one published-jobs aggregate), `Jobs.stats` (coalesced refresh, same-day fallback, IST-midnight cutoff), `CoverageController`, `OutageCatalog` | `JobsIntegrationTest` activity, published closure, rolled-back edit, lease expiry inside the cache window, missing view, expanded plan, coalesced refresh, same-day fallback, midnight read failure, coverage `updatedAt` unchanged | Qualifying sweep is not the homepage activity age. Cache 15s. A failed refresh does not serve the previous IST day's totals. |
| LJ-8 | done (CI, this branch) | migration `028_catalog_activity`, `apply.go` `expire` (publication captured before the last source is removed), `coverage.go` `PublishCoverageRoster`, `catalog_lease.go`, `crawl/lease.go`, `store.go` `EnsureBoard` / `Housekeep`, `web/src/stats.ts`, `render.ts` `homeTotals`, `http.ts` `/home/catalog` | `catalog_activity_test.go` (`TestSourceExpiryKeepsAPublishedClosure`), `lease_test.go`, `stats.test.ts`, `stats-home.spec.ts` | Lease 75s / beat 25s. API and edge cache 15s. Visible poll 30s, gap 20s. Saved homepage polls. Badge ends at `liveUntil` without a new fetch. |

## 22d — Scroll-led public homepage

- **U-1 / WE-2.** `renderHome` and `LANDING_CSS` render the hero and the example listing in the initial HTML.
  One sheet moves from the opening through source collection, duplicate collapse and ranking with an example
  reason. `landing.spec.ts` checks continuity of the same element, all phase states, mouse and keyboard,
  360 px composition, reversal, reduced motion and no JavaScript.
- **WE-3.** The walkthrough records the built 22d baseline and candidate Workers at 1280 × 900 and 360 × 900,
  packages a portable preview and captures both themes. The production mobile LCP probe covers first render.
- **LJ-7 / LJ-8 / D-045 / D-064.** Home keeps the same hero layout. The status line follows LJ-8:
  a live lease, otherwise last catalog activity. The signed-out HTTP and browser contracts cover
  aggregate-only disclosure and direct account and Coverage entry.
  [22d review and CI evidence](reports/22d-landing-scroll-redesign.md).
  [Catalog activity](reports/02d-c-home-live-crawl.md).

## 02c-19 Recruitee live envelope

- **CR-1 / CR-9 / CR-17.** `platform/recruitee` `Parse` accepts a root `offers` element or a `hash` whose only
  element child is one `offers` container. A second container, another hash child, a nested wrapper, or any
  other root fails the document. Empty shells, unknown status, off-host links, trailing content and a second
  root still fail, so an incomplete observation does not close stored jobs. Synthetic cases are
  `TestHashWrapperUsesOneOffersContainer` and the hash rows in `TestIdentityAndIncompleteDocumentsFail`.
  No seed, migration, schedule or production change. [Task report](reports/02c-19-recruitee-live-envelope.md)

## 02c-14 Recruitee and Teamtailor integration

- **CR-1 / CR-2 / CR-9 / CR-17.** Both readers use the shared HTTP client. `platform/recruitee` still reads
  `GET https://{company}.recruitee.com/api/offers.xml`. `platform/teamtailor` reads the public
  `{jobs page}.rss` URL with `offset` and `per_page`. Dispatch, `--platform`, board validation and seed
  validation accept `teamtailor`. Migration 027 adds that platform and keeps every previous value.
  Migration 026 is unchanged. Migration 025 is not created. `data/seed_boards.csv` is unchanged.
- A document with trailing content or a second root is rejected. Teamtailor also rejects more than one
  channel, and an empty channel that has no title. An empty Recruitee `<offers>` shell still fails the
  board. `closed` and `draft` stay out of the open set because the offer says so. Any other Recruitee
  status fails the document, so no stored job is closed from it.
- `TestRecruiteeCrawlClosesOnlyACompleteDocument` and `TestTeamtailorCrawlClosesOnlyACompleteFeed` run
  the crawler against PostgreSQL. Invalid observations do not change `missed_runs` or `last_ok_at` and
  do not expire rows. A second complete observation still expires the absent job. A titled empty
  Teamtailor channel is that complete observation. Package tests cover the same document shapes, and
  `TestRecruiteeXMLPassesThroughTheCrawler` and `TestTeamtailorRSSPassesThroughTheCrawler` use the
  existing location and tech filters. No live feed, enrollment, merge or production migration.
  Crawler checks passed on `9852878693502621debfd65cb66c4bb05168c4f1`,
  [run 47634557082](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47634557082).
  API checks, including migration 027: same commit,
  [run 47634557262](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47634557262).
  [Task report](reports/02c-14-connector-integration.md)

## 02c-11 Recruitee company XML

- **CR-1 / CR-2 / CR-5 / CR-9 / CR-11.** `platform/recruitee` reads `GET https://{company}.recruitee.com/api/offers.xml`
  through the shared HTTP client. `TestParseFixtureMapsHyphenatedFields` maps stable ids, `published` status,
  `published-at`, description, locations, workplace and same-host career links. `TestRecruiteeXMLPassesThroughTheCrawler`
  runs that fixture through `crawl.Run` and `Verify`. `TestRecruiteeCrawlClosesOnlyACompleteDocument` expires a
  closed offer only after two complete documents, and leaves stored rows in place for 401, 429, a challenge,
  truncated XML, an empty document and an off-host link. A remote flag with no place is dropped.
  `TestIndiaHRBoardIdentity` and `TestRecruiteeSeedIdentity` accept only a lowercase company host.
  Migration 026 admits `recruitee`. Migration 025 is not created. `data/seed_boards.csv` is unchanged and no
  board is enrolled. Passing crawler checks: `5ec139aa5b98e5a8372688765fc959ce635b6b5a`,
  [run 47624792486](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47624792486).
  API checks, including migration 026: `81d5eb78c9d736a53180b5cb5eef6b97ff55905f`,
  [run 47624395164](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47624395164).
  [Task report](reports/02c-11-recruitee-xml.md)

## 05g — Personal scores in All jobs

- **MA-11 / D-115.** `JobsController` annotates Browse after `Jobs.list` fixes the page and cursors.
  `MatchingJobs.browseMatches` reads the current profile, resolves the effective saved default,
  and scores typed facts for at most 20 returned IDs. `MatchingJobsIntegrationTest` covers parity,
  outside-range bands, keyset navigation, incomplete profiles, unavailable scoring and stale sessions.
- **SF-7 / CR-6.** The SQL experience predicate and Java receipt validation use the same company
  cohorts, including VP, AVP, director and head. The executive receipt integration test covers
  opt-in filtering, invalid and global lookalike receipts, employer precedence and display seniority.
- The Worker renders scores on private live lists and results fragments. `for-you.spec.ts` covers
  cross-view evidence, mobile layout, updates after a Profile save, session loss and sign-out.
  `jobs-fallback.spec.ts` checks the outage list. [05g report and CI evidence](reports/05g-all-jobs-match-score.md)
- GitHub Actions passed on `2c480630fe9ef525900db4c99fc71ef11235e6c4`. The API ran 175 tests,
  both connected Worker suites and both jobs-only outage suites. The web workflow passed 121
  unit tests, typecheck, the Worker build and standalone browser checks.
  [API workflow](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47600693429) ·
  [Web workflow](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47600693456).
- **Release K fix / MA-11.** A Profile save in this tab dispatches `naukri247:profile-saved` and posts `saved` for other tabs. The All-jobs listener counts that post as its own and refreshes once. A second refresh used to abort the first while `MatchingJobs` still held its single browse-score worker, so the page that landed could have no `.match-score`. `for-you.spec.ts` expects one results fragment after the Profile save. [Report](reports/release-k-fix.md)
- **05g-b / MA-11.** The optional annotation gets 200 ms total after the ordinary page query
  and uses one worker with zero queue capacity. Only the request thread attaches results.
  A PostgreSQL lock test verifies slow and saturated scoring with an available Browse page.
  Exact API CI at `3aca32a` passed 176 tests, both connected Worker suites and outage checks.
  [API workflow](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47603099805) ·
  [05g-b report](reports/05g-b-bounded-score-fallback.md)

## 05f — For you experience controls

- **PR-2 / SF-2 / SF-7.** The Profile Experience section shows the saved matching total and
  puts the existing override before the work entries. For you shows the total and active
  filter range. `MatchingFilters.savedDocument` omits both year bounds when following Profile.
  Explicit values, including null bounds in old saved searches, remain custom.
- **SF-5 / SF-7 / AL-2.** `MatchingJobsRead` uses the same experience predicate for the ranked
  list and digest candidates. Employer years take precedence, calibrated estimates are opt-in,
  and the unknown-experience control still applies to openings without usable years.
- **MA-3a / MA-4 / MA-6.** Role points come from target-role overlap. A title can describe
  seniority. Unverified experience caps the band at Possible match and keeps the weighted
  percentage. Matching snapshots retain the band across pages. For a deliberately unbounded
  range, experience contributes neutral points and credible employer years retain their
  provenance. [05f-b regression and digest evidence](reports/05f-b-unbounded-experience.md)
- Cases and CI evidence are in [05f](reports/05f-for-you-experience.md).

## 02c-6 — Recover missing Zoho descriptions

- **CR-1 / CR-2 / CR-7 / LJ-3 / LJ-9.** A usable Zoho list description is stored directly.
  An omitted or empty description sets `NeedsDetail`. `zohorecruit.Source.Detail` reads only
  `/jobs/{portal}/{id}/{slug}` through the existing robots-checked client, accepts one
  `var jobs = JSON.parse('...')` payload, and requires the requested numeric id.
  The stored text is `htmltext` plain text. The detail literal decodes JavaScript
  `\xNN` escapes as Unicode scalars and a `\u` surrogate pair as one supplementary
  character. A lone surrogate or truncated escape is an unreadable payload.
  A challenge, robots denial, HTTP failure, empty payload or identity mismatch
  returns an error and does not change the posting.
  A full list response fills an existing empty description without a new canonical id or
  a new first-seen time. A 304 does not. `TestDetailPayloadBecomesPlainText`,
  `TestDetailUnicodeEscapes`, `TestDetailKeepsPostingOnBadPayload`,
  `TestDetailChallengeAndRobotsStop` and `TestZohoDetailRepairsEmptyDescription`
  cover the `.com` and `.in` shapes, encoded non-ASCII text, saved text,
  the signed-in `published_jobs.description` column and the title/company preview projection.
  [Report and repair plan](reports/02c-6-zoho-job-descriptions.md)

## 02e-f — Employer experience evidence

- **EX-10 / D-077 / D-084 / LJ-3 / SF-5.** `parse.ParseExperience` recovers overall title and description
  years, does not let a skill, leadership, or preferred duration narrow a title range, and records
  `details.experience_provenance` when the title contributes. `estimateCohort` separates VP, AVP,
  director, and head/chief. Associate and Assistant Vice President are AVP. Mixed executive grades
  such as VP / Director and AVP / VP are in no cohort. Mixed technical titles and cohorts below the existing sample gates stay
  unstated. Employer years still precede `suggested_experience`. Extraction version 4 refreshes stored
  rows. `TestSeniorExperienceEvidence`, `TestTitleScopeAndOptionalDurations`,
  `TestTitleSkillDoesNotNarrowOverall`, `TestTitleAndDescriptionProvenance`,
  `TestExecutiveCohortsNeedTheirOwnEvidence`, `TestExecutiveGradeAliases`, and the existing re-extract and matching projections
  cover it. [Report](reports/02e-f-senior-experience-evidence.md)

## 02c-5 — Ashby posting dates

- **CR-1 / LJ-1 / LJ-11.** The Ashby connector reads `publishedAt` and accepts the compatible
  `publishedDate` fallback. `TestFetch` and `TestPostedAt` cover parsing and missing values.
  `TestAshbyFullRefreshRepairsExistingPublicationDate` exercises the crawler against PostgreSQL,
  including date-only repairs, public sorting, canonical identity, first-seen and 304 confirmation.
  `web/src/facts.test.ts` covers IST date display and missing-date copy.
- **AL-2.** `AlertPublisherIntegrationTest` checks that a repaired posting date after opt-in
  leaves the old job out of the actual digest candidate window. [Report and refresh plan](reports/02c-5-ashby-posting-dates.md)

## 02c-15 — Freshteam, Zoho Recruit and Keka posting dates

- **CR-1 / CR-7 / CR-8 / CR-10 / LJ-1 / AL-2.** Freshteam `datePosted` accepts the public
  `YYYY-MM-DD hh:mm:ss UTC` timestamp. Zoho `Detail` copies `Date_Opened` from the matching
  public record without replacing list text or a date the list already supplied. Keka
  `publishedOn` still uses the absolute timestamp, and a year-1 sentinel stays unknown.
  A normal crawl fills a null date only from a list or from a detail page it already
  fetches for a new or changed listing. `--recover-publication-dates` is the bounded pass
  that omits `If-None-Match` and reads a detail for an already-known Freshteam or Zoho
  listing with no date. An ordinary failure of that optional page does not truncate the
  board. A rate, robots or challenge response still stops the board, and a truncated or
  failed board does not confirm closure. The date-only write fills only a null canonical
  `posted_at` and the search date. Known dates, canonical IDs and `first_seen_at` stay put,
  including when a later response omits the date or repeats the sentinel. A 304 does not
  invent a date. Digest selection still uses `first_seen_at` (`MatchingJobsRead`).
  `TestParsePublicationTime`, `TestFreshteamPublicationDate`, `TestDetailPublicationDate`,
  `TestPublishedOnSentinelStaysUnknown`, `TestPublicationDateNeedsDetail`,
  `TestFreshteamFetchesOnlyNewOrChangedIndiaDetails`,
  `TestFreshteamFullReadFillsNullPublicationDate`, `TestZohoDetailFillsNullPublicationDate`
  and `TestKekaSentinelStaysUnknownAndRealDateFillsNull` cover valid, absent, malformed and
  sentinel inputs, repeated ordinary crawls of a known undated listing, the explicit
  recovery path, and the null-date repair.
  [Report and recovery proposal](reports/02c-15-posting-date-coverage.md)

## 22b — Public landing page

- **U-1 / WE-2.** `renderHome` and `LANDING_CSS` render the first-screen product explanation,
  Sign up, Sign in and Coverage, plus the original inline SVG sequence. `landing.spec.ts` checks
  the 360 px and desktop layouts, both themes, entry paths, keyboard, touch, reduced motion,
  and native navigation with JavaScript disabled. `theme-palette.spec.ts` checks contrast.
- **WE-3.** The first view is server-rendered with local fonts and no intro overlay. The decorative
  accent starts after load on eligible viewports. `landing-performance.spec.ts` records a throttled
  Chromium LCP sample on the CI production build. Real-phone performance is a separate measurement.
- **LJ-7 / LJ-8 / D-045 / D-064.** Home still reads through `homeStats` and renders only aggregate
  counts and the LJ-8 status line. `stats.test.ts`, `stats-home.spec.ts` and `http.test.ts` cover
  live, cached, fallback and unavailable totals, and the session and data boundaries. The existing
  private job, account, share and public Coverage browser checks still exercise their routes.
  Both exact-revision task workflows passed. See [22b verification evidence](reports/22b-landing-page.md)
  for the captures, build sizes and CI LCP samples.

## 22c — Restore the public homepage scale

- **U-1 / WE-2.** `renderHome` and `LANDING_CSS` restore the large desktop hero, the rings, sheets
  and panels illustrations, and the multi-section page. Copy stays within the live catalog.
  Sign up, Sign in and Coverage stay direct. `landing.spec.ts` checks both viewports, both themes,
  keyboard entry, reduced motion, no JavaScript, and full-page captures. `theme-palette.spec.ts`
  and `polish.spec.ts` cover the restored type and contrast.
- **WE-3.** The first view is server-rendered. There is no intro overlay. Illustration motion
  starts after load only on a large desktop that allows motion. `landing-performance.spec.ts`
  still samples the production build. The compact Release H page is captured from `c50e440` by
  the `landing-before` job for comparison.
- **LJ-7 / LJ-8 / D-045 / D-064.** Home still uses `homeStats` only. The status line is LJ-8.
  Private Browse scoring,
  profile editing and job detail are unchanged. See [22c verification](reports/22c-landing-restore.md).

## 07 — Email alerts

- **AL-1 / U-20.** `EmailAlertsController`, `EmailAlerts`, `V009` and the Account settings card
  implement private session-bound consent, prerequisites and opt-out. `AlertPublisherIntegrationTest`
  covers isolation and eligibility. `AccountIntegrationTest` exercises account erasure, including
  alert rows. `web/browser/accounts.spec.ts` covers the control and feedback on mobile and desktop.
- **AL-2 / MA-10.** `AlertPublisher` uses `SearchPreferences`, `MatchingJobsRead`, `Matching` and
  the published view. `AlertPublisherIntegrationTest` covers 79/80, saved overrides, profile-derived
  reset, freshness, hidden and not-interested jobs, unpublished and closed jobs, and empty results.
- **AL-3 / AL-4.** `AlertPublisher`, `V009`–`V010` and `ResendEmailSender` implement a daily IST
  guard, provider budget, recoverable planning lease and durable handoff with canonical links
  and private state. `AlertPublisherIntegrationTest` exercises restart before and after handoff,
  IST rollover, overlapping workers, provider outcomes, late rejection fencing, current email,
  match caps and provider capacity. A blocked synthetic send leaves HTTP account reads, job
  reads and opt-out responsive.
  See [the implementation report](reports/07-email-alerts.md) for CI and owner activation.

## 14g — Refreshable outage catalog

- **LJ-7 / LJ-13.** `OutageCatalog.java` reads the existing qualifying timestamp and the explicit published
  projection in a repeatable-read transaction. It validates and atomically replaces a private, bounded version.
  `JobsIntegrationTest.savedCatalogAdvancesOnlyAfterCompleteQualifyingExports` and the connected API workflow
  exercise the database projection, publication order, invalid and failed candidates, lock contention and corruption.
- **LJ-5 / LJ-9 / LJ-11 / WE-1.** `JobsController.java`, `web/src/live.ts`, `snapshot.ts` and `http.ts` gate
  fallback on the current session and a jobs failure. HTTP tests cover corruption, usable and unusable dates,
  midnight in IST, live precedence, account/session failures and public routes. `jobs-fallback.spec.ts` exercises
  saved browse and detail in both Worker builds. `account-unavailable.spec.ts` exercises a stopped API.
- **RL-1 / RL-3 / LJ-13.** `GatewaySecurityTest` covers the new internal route. `build-snapshot.ts`,
  `snapshot-guard.ts`, the web workflow and their tests check the empty release input, explicit artifact paths
  and build isolation. Release and rollback use the existing owner-only policy. See
  [the 14g report](reports/14g-fresh-fallback-snapshot.md) for branch evidence and the proposed activation.

### 14g-b — Audit corrections

- **TR-1 / LJ-5 / WE-1.** Saved Browse and the saved side list require a validated hidden-job array.
  `fetchSavedSuppressions` preserves session denials and refuses an unavailable or malformed lookup.
  HTTP regressions cover full documents, results fragments, waiting streams and detail shells. The connected
  outage flow exercises persisted Hide and Not interested while the published jobs view is unreadable.
- **LJ-13.** `OutageCatalog.inspect` validates every serialized row before the atomic replacement.
  The producer uses the same blank-text rule as the Worker's JavaScript trim. The connected PostgreSQL
  drill checks Unicode labels in rendered saved jobs and verifies the previous file digest when a newer
  candidate is refused. Both checks passed on `2bd028f`.
  [API Actions run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47554205957) ·
  [Web Actions run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47554205938) ·
  [14g report](reports/14g-fresh-fallback-snapshot.md#14g-b-audit-corrections)

| ID | Status (todo / partial / done) | Code | Tests | Notes |
|---|---|---|---|---|
| RL-1 | done (source/CI; no rollout) | `HealthController.java`, Maven build-info, `release-candidate.ts`, `release-preview.ts`, `cf-args.ts`, API/web workflows | `GatewaySecurityTest`, `release.test.ts`, `approved-release.test.ts`, `cf-flags.test.ts`, `ops/test_release_policy.py`; web CI `check-cf-flags.ts` against the locked cf 0.15.0 help; SHA-named jar/checksum and sealed Worker artifacts | Same audited SHA; prebuilt upload only after strict live API health. Deploy flags `--prebuilt --mode production --secrets-file` verified against real CLI help (`--no-provision` removed: absent in cf 0.15.0). Worker ID printed after upload; no upload exercised. |
| RL-2 | done (CI) | `playwright.config.ts`, `.github/workflows/api.yml` | Connected account/profile/private-jobs/origin/preview/privacy suites against dev and built Worker; both stopped-API runs | Production stage selects applicable suites explicitly; no production skips. Synthetic identities/providers only. |
| RL-3 | done (source/CI) | `Security.java`, `Gateway.java`, `Settings.java`, loopback bind, `ops/cloudflared.yml.example` | `GatewaySecurityTest` missing/wrong/duplicate/right key; no account/DB calls on denial; health success/failure | Production-only mandatory key including health; tunnel final 404. Runtime/NSG/TLS still operator rollout checks. |
| RL-4 | done (CI template proof) | `ops/api-role.sql`, `ops/verify-api-role.sql`, `ops/verify-api-admin.sql`, Azure-like `ops/ci-azure-roles.sql`, V001 schema check, pool=4 | Non-superuser admin provisioning + atomic unsafe-PUBLIC refusals; crawler-owned jobs read/write survive; API V001–V003 and jobs/DB/public denial proof | No Azure mutation. Temporary SET grant removed; unavoidable PG bootstrap ADMIN-only grant documented. Production verify-full + JRE trust store. |
| RL-5 | done (source/CI) | `renderPrivacy`, signup acceptance/link, shared footer | `privacy.spec.ts` both widths including production and outage; public response unit test | In-app deletion at Account settings → Delete account. Mailbox fallback and backup retention retained. See the 04g release checks. |
| RL-6 | done (source/CI; no rollback) | `rollback-worker.yml`, `approved-release.ts`, `cf-args.ts`, `docs/RELEASE.md` | `approved-release.test.ts`, `cf-flags.test.ts`, policy/workflow tests, actionlint; CI help check of `cf workers deployments create --worker --strategy --versions` | Owner-only manual `rollback-worker.yml` (UUID only), previous jar; first API release has no older live jar. No rollback executed. |
| RL-7 | done (runbook/templates only) | `docs/RELEASE.md`, manual release/rollback workflows, `ops/release_policy.py`, `approved-release.ts`, systemd/tunnel/role templates, `api/.env.example` | CI migrations/builds; actionlint (incl. web.yml); `test_release_policy.py` (every gate refusal + happy path), `test_release_workflows.py`, `release_gate_probe.py`; stub upload/rollback tests; production verify-full/JRE factory test | 04r-b owner-only gate (no environment): manual `workflow_dispatch` on `refs/heads/main` of this repo, `GITHUB_ACTOR` and `GITHUB_TRIGGERING_ACTOR` = owner, collaborators API shows the owner as the only push/maintain/admin account (errors refuse); repeated in `approved-release.ts` before secrets. Web CI `release-gate-probe` proves the `contents: read` token can read collaborators. Exact-SHA sealed artifact ID; four repository Actions secrets, temporary file scrub; pinned port 8788. No resources/secrets/real providers. |
| RL-8 | done (source/CI) | `profile.ts` dirty navigation/unload guard, completion/error actions | `profile.spec.ts` navigation cancel/accept, unload cancel, Save, pagehide, dirty sign-out and zero unknown-duration checks | Existing explicit save, session recheck and no browser draft persistence retained. |
| BK-1 | done (Azure setting; not code) | Azure Flexible Server automatic backups, 7-day PITR | — | Existing provider setting (`docs/RELEASE.md` §2); remains the first recovery path. Not re-verified in 04s. |
| BK-2 | done (source/CI; not installed) | `ops/bin/naukri247-backup`, `ops/bin/naukri247-ops-lib.sh`, `ops/systemd/naukri247-backup.{service,timer}`, `ops/examples/*.example`, `docs/BACKUP.md` | `ops.yml`: `ops/tests/test-backup-roundtrip.sh` (real pg_dump 18 as `naukri247_api` after V001–V003, age + gzip + local rclone remote, manifest sha256/size/release SHA/row counts vs DB, app-only dump, no plaintext/temp files, partial-upload cleanup, argv/log secret scans), `ops/tests/test-retention.sh` (14 daily + 8 Sunday-IST weekly vs independent model `retention_expected.py`) | Local folder remote now; R2 by `backup.env` + `rclone.conf` only. Resumes not in scope (no resume storage yet). No bucket/key/topic created. |
| BK-3 | todo | | | Public `jobs` dump on Mudit's server + weekly R2: later task. |
| BK-4 | done (source/CI; first live drill pending) | `ops/bin/naukri247-restore-drill`, `docs/BACKUP.md` "Monthly restore drill" | `test-backup-roundtrip.sh`: PASS as non-superuser CREATEDB admin (identity on stdin and as file, explicit id), wrong identity, sha256 tamper refused before any DB is created, manifest count mismatch, scratch DB always dropped | Monthly by hand on the VM; identity and admin password supplied at run time only. |
| BK-5 | done (source/CI; not installed) | `ops/bin/naukri247-heartbeat`, `ops/systemd/naukri247-heartbeat.{service,timer}`, backup failure trap | `ops/tests/test-heartbeat.sh` with fake loopback/tunnel API, site, ntfy and Healthchecks: 2-strike alert, no spam, single recovery, retry while ntfy is down, 503/502/no-response/bad body/wrong key, key never sent to the site, no secrets in argv/output; backup failure ntfy + `/fail` in round trip | ntfy topic and Healthchecks checks are owner setup later. |
| CR-1 | done | `crawler/internal/platform/greenhouse`, `lever`, `ashby`, `smartrecruiters`, `workday`, `platform/jsonld`, `platform/eightfold`, `platform/phenom`, `platform/recruitee`, `platform/teamtailor`, migrations 019, 020, 026 and 027 | `greenhouse_test.go`, `lever_test.go`, `ashby_test.go`, `smartrecruiters_test.go`, `workday_test.go`, `TestPublicSearchAndDetail`, `TestPublicEmbeddedListAndJobPosting`, `TestOverlappingPagesRecoverUnstableBoundaries`, `TestUnreliableSearchDoesNotConfirmExpiry`, `TestMigrationFillsPlatformGapAfter016`, `recruitee_test.go`, `teamtailor_test.go`, `TestRecruiteeXMLPassesThroughTheCrawler`, `TestTeamtailorRSSPassesThroughTheCrawler`, `TestRecruiteeCrawlClosesOnlyACompleteDocument`, `TestTeamtailorCrawlClosesOnlyACompleteFeed` | Live crawl used Greenhouse, Lever, Ashby, and Workday. SmartRecruiters is implemented and not called: its API robots.txt disallows every crawler except LinkedIn's. The Eightfold pilot verified the AstraZeneca replacement and the supplemental Eightfold and Fortive boards. A complete live Phenom crawl qualified Mastercard. Recruitee company XML and Teamtailor RSS are implemented and not enrolled. [02f-e evidence](reports/02f-e-own-career-sites.md) · [02f-g evidence](reports/02f-e-own-career-sites.md#02f-g-phenom) · [02c-11](reports/02c-11-recruitee-xml.md) · [02c-14](reports/02c-14-connector-integration.md) |
| CR-2 | implemented | `crawler/internal/httpclient/{curl,challenge,transport,robots_cache,career}.go`, `config/config.go` | `TestOnlyWorkdayHopsUseTheCurlWire`, `TestMissingOrImpersonatingCurlFailsClosed`, `TestCurl*` (real curl against local servers), `TestWorkdayChallengeStopsFamilyOnly`, `TestChallengeHeaderStopsBeforeFollowingRedirect`, `TestRobotsChallengeSkipsHost`, `TestWorkdayRetryAfterBlocksOtherTenantAndLeavesOtherHostsRunning`, `TestCareerRequestsCannotReachWorkdayOrLegacyEightfold`, `TestCareerRequestsStopOnRefusalRateLimitOrChallenge`, `TestPhenomStopsOnChallenge` | Workday hops go through the curl program (D-100); other platforms stay on the Go client. Challenges stop the affected host and any challenge during a Workday crawl stops the entire Workday family. Capped retries and per-origin robots policies. [02f-i evidence](reports/02f-i-curl-workday.md) |
| CR-3 | done | platform fetchers send `If-None-Match`; `crawler/internal/store/apply.go` `NotModified`; `crawler/internal/crawl/run.go` fetches a description for a new India posting that is kept or still ambiguous, and `reuseStoredBody` keeps the stored JD fields when it does not | `greenhouse_test.go` `TestFetchAndDetail`; `store_test.go` `TestHookRollbackAnd304AndTruncation`; `run_test.go` `TestDetailOnlyForNewFiltered`, `TestStoredLabelsSurviveWithoutDetail`, `TestDecisionsFileAndEmptyAttachment`, `TestEightfoldFetchesOnlyNewOrChangedIndiaDetails`, `TestPhenomOnlyFetchesChangedIndiaDetails` | A `--decisions` run skips `If-None-Match`. On 2026-11-03 the repeat crawl (same binary, default concurrency) got 67 boards at 304 and `updated=0`. Eightfold and Phenom use the shared list-signature history for detail fetches. |
| CR-4 | done | `crawler/internal/platform/workday/workday.go` `indiaFacet`, page cap | `TestFacetPaginationAndDetail`, `TestManyCityFacetsStillFilter`, `TestNestedIndiaCityFacet`, `TestPageCapTruncatesWithoutIndiaFacet`, `TestTruncatedBoardIsReported` | Nested facets and city names such as `Bangalore, In`. Second crawl truncated 0 boards. First crawl truncated 5, before this fix. |
| CR-5 | done | `crawler/internal/filter/location.go` | `location_test.go` `TestLocationTable` | A city or an India country no longer sets work mode to onsite (EX-F1). Onsite, hybrid, and remote are set only from those words or from a remote scope. |
| CR-6 | done | `crawler/internal/filter/tech.go` `Classify`; `crawler/internal/jd` section splitter (EX-0); `crawler/internal/htmltext` `Normalize`; `crawler/internal/skills` ambiguous aliases (EX-F3) | `tech_test.go` `TestTaxonomyTitles`, `TestJDDecidesAmbiguousAndRefines`, `TestChipsJD`; `tech_bench_test.go` `TestLabeledBenchmark`; `jd/sections_test.go`; `htmltext_test.go` `TestNormalizeEscapedHTMLAndLeavesGenerics`; `skills_test.go` `TestAliases` | 240-row file: precision 100%, recall 99.3% (133/134), domain 99.3%, sub-domain micro-F1 0.953. Bar is 95/95/95/0.90. CI prints the score line (`go test -v -run TestLabeledBenchmark`). |
| CR-7 | partial | `crawler/internal/extract`, `crawler/internal/parse`, `crawler/internal/crawl/convert.go`, `crawler/internal/store/migrations/006_extraction.sql` | `extract/extract_test.go` `TestFieldSnippets`, `extract/sample_test.go` `TestFixedSample`, `parse_test.go`, `store/extraction_migrate_test.go` | Part 1 of D-039 is on main. Migration 006 adds filter columns and `jobs.details`. Migrations 004 and 005 are not in this tree. D-058 approved Azure 006/007 during 02a; one full crawl populated details on 4,409 jobs (read-only evidence in the 02a report). Accuracy limits remain those of 01g; website publishing is separate. The older salary, plain-text, and domain behaviour remains. |
| CR-8 | done | `crawler/internal/store/folded.go` `findDup` and `apply.go` same-source update. Repeated source IDs in one batch are kept once | `store_test.go` `TestDedupAndChurn`, `TestDuplicateSourceIDInOneBatch`, `TestEightfoldReconfirmsPausedWorkdayJobsWithoutDuplicates`, `TestPhenomReconfirmsPausedWorkdayJobsWithoutDuplicates`; `run_test.go` `TestRepeatedSourceIDStoredOnce`; `normalize/url_test.go` | The PostgreSQL fixture attaches by requisition and normalized URL and restores one published row per canonical job. |
| CR-9 | done | `crawler/internal/store/apply.go` `missUnseen`, `expire`; `store.go` `EnsureBoard`; `platform/recruitee`; `platform/teamtailor` | `store_test.go` `TestExpiryHookAndFingerprint`, `TestCompanyRenamePreservesExpiryFingerprints`, `TestRecruiteeCrawlClosesOnlyACompleteDocument`, `TestTeamtailorCrawlClosesOnlyACompleteFeed` | A listing is removed only after two successful misses. Incomplete Recruitee and Teamtailor observations do not advance absence. The company upsert carries expiry fingerprints across a rename. |
| CR-10 | done | `apply.go` updates only when the stored hash or fields differ; `reuseStoredBody` stops a list-only crawl from looking different; `hashPosting` includes extraction fields and canonical `details` | `store_test.go` `TestDedupAndChurn`, `TestExtractionSearchParityAndNoRewrite`; `run_test.go` `TestStoredLabelsSurviveWithoutDetail` | 2026-11-03 repeat crawl: `updated=0`. An unchanged extracted posting keeps the same `jobs` ctid. |
| CR-11 | implemented | `data/seed_boards.csv`, `data/research/02f-f/names.csv`, `data/research/02f-e/{survey,supplemental}.csv`, `data/research/02f-g/sites.csv`, `crawler/internal/seed`, `crawl.selectBoards` | `TestRoundTrip`, `TestRepositoryCoverageSeeds`, `TestRepositoryCompanyDisplayNames`, `TestFailureSummaryAndInactiveSeeds`, `TestOwnCareerSitesMatchPausedWorkdaySurvey` | D-091 records display-name provenance for the 576 pre-02f-e rows. CI checks names and shared-domain agreement. 02f-e adds AstraZeneca on its existing domain and name, plus Eightfold and Fortive on their own domains, for 524 active boards. 02f-g qualifies Mastercard on its existing domain, bringing the total to 525. All 52 Workday boards stay paused under D-090. [02f-f evidence](reports/02f-f-company-names.md), [02f-c evidence](reports/02f-c-curl-workday.md) |
| CR-12 | implemented | `crawler/cmd/naukri247/main.go`, `crawler/internal/crawl/run.go` | `TestChallengedDetailStopsLatePassOnSameHost`, `TestFailureSummaryAndInactiveSeeds`, `TestDeadlineReportsEveryUnstartedBoard` | Failed-board reasons, per-platform `Challenged`, summary `challenged=N`, and per-board request effort. [02f-c evidence](reports/02f-c-curl-workday.md) |
| CR-16 | implemented (CI and preview evidence in report) | `extract/coverage.go`, `store/reextract.go`, `store/apply.go`, migration 015 | `TestReextractPreviewAndResume`, `TestCrawlRefreshesCoverageFromStoredBody`, `TestArchivedCoverage`, `ProfileCatalogTest` | Versioned public-job archive refresh with read-only preview. See [02e-d](reports/02e-d-experience-skills-coverage.md). |
| CR-13 | implemented for scheduled crawls | `crawler/cmd/naukri247/main.go`, `crawl.selectWorkdayCohort`, `crawl.splitBoards` | `TestWorkdayCohorts`, `TestDeadlineReportsEveryUnstartedBoard` | 4 h 45 min deadline and stable daily Workday cohorts. Production seeds are paused. [02f-c estimate](reports/02f-c-curl-workday.md), [02f-e estimate](reports/02f-e-own-career-sites.md#scheduled-run-budget), [02f-g estimate](reports/02f-e-own-career-sites.md#02f-g-scheduled-run-budget) |
| CR-14 | done | `scripts/mudit_run.sh`, `docs/reports/01-crawler.md` | GitHub Actions `crawler` workflow | Two timed crawls on Mudit's server. Second crawl: 6,446 open jobs, 1h47m43s, 77s CPU, 92 MB peak RSS, database 41,342,655 bytes, 3,019.5 bytes average job row. |
| DM-1 | done | `crawler/internal/store/migrations/001_init.sql`, `migrate.go` | `store_test.go` `TestMigrateLivesInJobsSchema` | Migrated on Azure with the crawler login before the first crawl. D-058 later approved 006/007: both applied and confirmed in the 02a read-only snapshot; 4,757 jobs/search rows, zero orphan/missing rows. No app-schema or user-data changes in 02a. |
| EX-F1 | done | `filter/location.go`; `extract/extract.go` `workMode` | `location_test.go`; `extract_test.go` `TestFieldSnippets`; `extract/public_sample_test.go` | Work mode needs a role-level policy cue. "Hybrid cloud", "remote support", "remote work is not allowed", "no hybrid work", and a company-wide remote-first sentence do not set a workplace. |
| EX-F2 | done | `parse/parse.go` `ParsePay`; `crawl/convert.go` | `parse_test.go`; `extract/public_sample_test.go` | A bare lakh amount is not salary. "USD 100k–120" is scaled once. A funding amount such as "$200 million" is not a pay range. |
| EX-F5 | done | `parse/parse.go` `ParseExperience` | `parse_test.go`; `extract_test.go`; `extract/seniority_test.go` | Minimum, at least, ranges, months, and N+ years. Bond, notice and internship duration are excluded from numeric experience. See 02e-d for separate early-career eligibility provenance and conflict handling. |
| EX-F6 | done | `skills/registry.go` `LoadExtraction`, `skills/registry.json` | `skills/extraction_test.go` `TestClassifierCatalogFrozen`, `TestExtractionVocabulary` | Classifier dictionary stays 161 skills. The extraction vocabulary includes enterprise applications, developer tools and electronics terms added in 02e-d. `filter/tech.go` still calls `skills.Load()`. |
| EX-2 | done | `extract/extract.go` `seniority`; `extract/seniority.go` `titleSeniority` | `extract_test.go`; `extract/seniority_test.go` `TestTitleSeniorityAndSuggestions` | Title beats years. Years-only seniority is confidence medium. Role-qualified Senior/Sr/Sr., staff, technical lead, team lead/leader, principal, junior/Jr., trainee, and the listed similar forms. Lead generation and generic support staff are not evidence. |
| EX-4 | done | `parse/parse.go` `JobType`; `extract/extract.go` `durationMonths` | `parse_test.go`; `extract_test.go` | Structured employment wins over the title. A full-time "Internship Program Manager" stays full-time. |
| EX-5 | done | `extract/extract.go` `workMode` | `extract_test.go` | API workplace and structured location mode win over text, including negated text. Office days still fill when the API already set the mode. |
| EX-6 | done | `extract/extract.go` `shiftOf` | `extract_test.go` | Day, night, US shift, UK shift, rotational, flexible. |
| EX-10 | done | `parse/parse.go` `ParsePay` | `parse_test.go`; `extract_test.go` | Stipend is not copied into salary. |
| EX-11 | done | `extract/eligibility.go` `educationLevel` | `extract_test.go` | Several degrees joined by "or" keep the lowest. |
| EX-12 | done | `extract/eligibility.go` `educationFields` | `extract_test.go` | CS, IT, ECE, EE, any engineering, MCA, any degree. Bare "IT" is not a field. |
| EX-13 | done | `extract/eligibility.go` `cgpa` | `extract_test.go` | Only when a CGPA is stated. |
| EX-14 | done | `extract/eligibility.go` `percent` | `extract_test.go` | Only when a percentage is stated. |
| EX-15 | done | `parse/parse.go` `ParseExperience`; `extract/extract.go` `buildDetails`; `extract/suggest.go` | `parse_test.go`; `extract_test.go`; `extract/seniority_test.go`; `crawl/run_test.go` `TestSuggestedYearsStayOutOfExperienceColumns`, `TestEmployerNumericExperienceArchive` | Numeric extractions add `details.employer_numeric_experience`. The month facts retain the original bounds. `exp_min` / `exp_max` still contain the year buckets, and D-077 suggestions stay in `details.suggested_experience`. |
| D-077 | done (source/CI; presentation in 03f, not crawled, not on Azure) | `extract/suggest.go`; `extract/seniority.go`; `crawl/convert.go` writes only `Exp.Known`; `011_published_job_facts.sql`; `Jobs.facts`; `render.ts` `experienceFact` | crawler `TestTitleSeniorityAndSuggestions`, `TestSuggestedYearsStayOutOfExperienceColumns`, `TestPublishedJobFacts`; `JobsIntegrationTest`; `facts.test.ts`; `job-facts.spec.ts` | Global fallback bands from the 2026-12-02 employer-median middle half: senior 5–7 (39 employers, 100 posts), lead/staff 6–9 (33, 101), principal 10–14 (29, 97). See 02e-e for company-only cohorts. The exact label `Naukri24x7 suggested` requires the absence of an employer number and ambiguous legacy years. |
| EX-16 | done | `extract/skills_extra.go` `skillYears` | `extract_test.go` | "N years in/with/using a skill". |
| EX-17 | done | `extract/extract.go` `skillSplit` | `extract_test.go` | Recognized headings, explicit qualification prose, and inline required or optional cues. A required occurrence takes precedence. |
| EX-18 | done | `extract/eligibility.go` `batchYears` | `extract_test.go` | 2025/2026 batch and class of 2026. |
| EX-19, MA-5, D-084 | done (crawler/CI) | `extract/fresher.go`, `extract/coverage.go`, `parse/experience.go`, `store/reextract.go` | `TestFresherEligibilityReasons`, `TestAuditFresher`, `TestReextractPreviewAndResume` | Version 3 stores the affirmative reason. Senior titles and stated 2+ year minima veto, including a narrower requirement that was not selected as the overall years range. Dry run counts legacy and revised flags and violations. |
| EX-21 | done | `extract/eligibility.go` `backlogs` | `extract_test.go` | Only when backlogs are stated. |
| EX-22 | done | `extract/eligibility.go` `noticeDays` | `extract_test.go` | Immediate joiners are 0 days. |
| EX-24 | done | `extract/skills_extra.go` `certs`, `spokenLanguages` | `extract_test.go` | Named certificates and spoken languages. |
| EX-28 | done | `skills/skills.go` `Extract` | `skills/extraction_test.go`; `skills_test.go` `TestAliases` | Go, R, C, and the other ambiguous names stay contextual. |
| EX-30 | done | `extract/terms.go` `bond` | `extract_test.go` | Months and amount. "No bond" is 0. A service agreement is a bond, not experience. |
| EX-32 | done | `extract/terms.go` `agency` | `extract_test.go` | Client or third-party wording. The company name itself is not used. |
| EX-33 | done | `extract/extract.go` `ExplicitInternalOnly`; `crawl/run.go` `finish` | `extract_test.go`; `run_test.go` `TestExplicitInternalOnlyIsDropped` | Explicit internal-only drops the posting. "Internal and external" does not. |
| EX-34 / CR-7 / CR-16 | done | `extract/terms.go` (start), `extract/closing.go`, `platform/jsonld`, `crawl/convert.go`, `store/reextract*.go` | `extract_test.go`, `closing_test.go` in extract, crawl and store, `TestValidityIncludesIndiaDay`, `TestUnusableValidityKeepsCompleteJob`, `TestPartialBoardClosingEvidence`, `TestStructuredDeadlineSurvivesBodyReuse`, `MatchingJobsIntegrationTest.closingDayIsInclusiveInIndia` | [v9 closing dates](reports/closing-dates.md) including applications close, closing date and apply before. Ambiguous numbers need consistent same-format evidence. No inference from shared forms or general drives. Ignore contradictory or far validity. A partial list can still carry complete job evidence. |
| EX-35 | done | `extract/extract.go` `jdLength`, `jdLanguage`; `jd.EmptyWithAttachment` | `extract_test.go` | Length, English or Hindi, and an attachment link. |
| WE-1 | partial | `web/src/http.ts`, `web/src/render.ts`, `web/scripts/release-preview.ts`, `web/scripts/prepare-snapshot.ts` | `web/src/http.test.ts`, `web/src/prepare.test.ts`, `web/src/release.test.ts`; CI before/after data hashes | Branded fallback pages remain. Test preparation is isolated; the supported release command refuses missing/fixture/tampered bytes before an uploader is called. Per-user outage lists remain later scope. |
| WE-2 | partial | `web/src/styles.ts`, `web/src/render.ts`, `web/src/http.ts` | `web/src/http.test.ts`, `web/browser/preview.spec.ts`, `web/browser/theme-palette.spec.ts` | CI browser checks at 360px and 1280px cover horizontal overflow, keyboard disclosure/search/apply focus, remembered theme and reduced motion, with screenshots. D-072 palette contrast for home, sign-in, jobs, the job panel and profile is in `theme-palette.spec.ts` (dev and production, both themes). That spec also samples the painted checkbox mark in both themes. No pause-motion control per the user's 2026-11-04 choice. Not a full WCAG audit. |
| WE-3 | partial | `web/src/styles.ts`, `web/src/render.ts`, `web/src/http.ts` | `web/src/http.test.ts`, `web/browser/preview.spec.ts` | Existing homepage scenes and static browse/detail are unchanged. Reduced-motion cards are checked in Chromium; responsive screenshots are saved in CI. Phone LCP remains unmeasured. |

## 04a-r — separate signup/signin (2026-11-04)

This section supersedes the retained 04a checkpoint description. Status means implementation
and CI evidence, pending the orchestrator's independent audit of the entire diff from `7c55499`;
no production rollout or profile/matching completion is claimed.

| ID | Status | Code | Tests | Notes |
|---|---|---|---|---|
| DM-1 (app slice) | done | `V001__account_core.sql`, `V002__separate_auth.sql`, API Flyway starter | `freshMigrationsAndLegacyPasswordlessRoutesFailClosed`; fresh CI Postgres 18 | API owns `app`; crawler code/schema unchanged. Azure migration and separate deployed role remain unperformed. |
| DM-2a | done | V002; `AuthFlows`, `Accounts` | ordered signup, duplicate-email, Google linking, username/claim races | Complete users require immutable username/full name, verified email, numeric ID; pending states are separate expiring flows. Password nullable only for Google accounts. Encrypted TOTP, recovery hashes, auth version and profile-nudge acknowledgement implemented. |
| AU-1 | done | `AuthFlows`, `GoogleLogin`, `AccountController`; `web/src/accounts.ts` | ordered signup, Google alternative, password/factor API tests; all connected browser cases | Separate screens; email signup username → credentials → OTP → optional TOTP → automatic signin → profile nudge. No legacy passwordless-code entry point. |
| AU-2 | done | `Passwords`, password/reset handlers, V002 | weak/mismatch rejection, aliases/throttling, protected reset, reset/version races, session invalidation | Argon2id 19 MiB/t2/p1; common-password hashes and common suffix variants; confirmation checked server-side. Reset returns to signin, never creates a session. |
| AU-3 | done | `AuthFlows.reserve/claim/availability`, `username_claims`, immutable DB trigger | reserved words, scoped/expired claims, collision and final immutability tests; username-first browser screen | 3–30 lowercase allowed chars, live suggestions exclude active claims. Pending claim max 30 minutes, unique final user. Public profile URLs remain future. |
| AU-4 | done | `Totp`, signup/factor state machine, recovery tables | RFC vector/window/AES context tests, encrypted setup, restricted ticket, replay/cross-user/expiry, concurrent recovery, guessing and rollback tests; TOTP browser flow | Real local QR/manual key, ten hashed recovery codes, explicit save confirmation. No full password-login session before the factor. Google relies on Google's security. |
| AU-5 | implemented | `AccountStepUp`, V006, settings screens | Cross-session and cross-purpose rejection, expiry, wrong proof and reuse tests | Password, two-step on/off, recovery rotation and deletion use a session-bound grant. With two-step on, the API requires an authenticator or unused recovery code. Email change remains deferred. |
| AU-6 | done | `EmailCodes`, `EmailSender`, `ResendEmailSender` | exact cooldown/hour boundary, attempts, expiry/one-use, send failure, resends/verification races, SQL-failure durability | Signup, reset and settings step-up share send quotas. CSPRNG/HMAC codes, purpose/flow binding, five attempts, ten minutes, 60 seconds and rolling five/hour/email/IP; failed sends consume quota and cannot verify. |
| AU-7 | done | `Accounts`, `Security`, controller, fixed Worker proxy | Origin/CSRF mutation matrix, arbitrary cookie, sliding expiry/status/ownership/revoke/signout tests; connected browser session checks | Hashed opaque 256-bit sessions; sliding secure cookie + DB; server validation and revocation. Restricted flows are not sessions. |
| AU-8 | partial | `AuthLimits`, durable request/attempt/claim records | password aliases/IP caps/concurrency/growing delays, factor limits across tickets, forwarded-IP rejection | Settings step-up, password and delete admission use persistent per-account/IP limits and growing delays. Turnstile remains conditional on observed abuse. |
| AU-9 | done | `GoogleLogin`, expiring one-use state/cookie flow | signature/issuer/audience/expiry/nonce/verified-email/unsigned/replay/PKCE/link rejection, documented issuers, mixed identity race; connected OIDC browser case | Authorization code + PKCE, stable sub only; access tokens discarded. New identities remain restricted until username/name and optional security choice. Real Google rollout unverified. |
| U-3 / U-3a / U-4 / U-4b / U-5 / U-5a / U-6 | done | Worker account renderer/client, API state machine | connected 360px/1280px ordered signup, back/refresh, TOTP/recovery download, password signin/reset, Google and profile Skip | Each stage is API-enforced. Nudge acknowledgement persists; no profile-builder or matching result is fabricated. |
| U-16 | implemented | `web/src/account-settings.ts`, `/accounts`, `/account-deleted` | `accounts.spec.ts`, 360 and 1440 in the built Worker, both themes, with overflow also checked at 1920 | Identity, sign-in and security, signed-in devices and separate deletion section. |
| AU-10 | implemented | `AccountSettings`, V006, `ResumeDeletionQueue` | `deleteAccountCoversEveryUsersForeignKeyAndRetriesPrivateObjectDeletion` and connected account deletion | Cascades and explicit deletes in one transaction, with an R2 outbox. Username released. Live release checks pending. |
| DM-2 | partial | `V003__manual_profiles.sql`, `V004__resume_uploads.sql`, `V005__search_preferences.sql`; `Profiles`, `Resumes`, `SearchPreferences` | profile and search HTTP/Postgres persistence, ownership, invalid-save rollback and concurrent first-save tests | App storage includes the profile, private résumé metadata and saved searches. Tracker remains deferred. |
| PR-1 | done | `Profiles`, `ProfileController`, `ProfileCatalog`; `web/src/profile.ts`; `docs/PROFILE.md` | API round trips for every section and all roles; shared catalog parity; connected `profile.spec.ts` add/edit/reorder/remove/clear/save/reload at 360px/1280px | Manual editor only, no inert upload controls. 2,005 shared canonical skills, original categories/aliases, explicit custom skills, all 31 stable roles including ECE/both. |
| PR-2 | done | `Profiles.computed`; experience editor | fixed-clock inclusive union months, ongoing/unknown/internship/override API tests; experienced browser case | Whole calendar months, overlaps counted once per type, unknown periods exposed, override separate; detailed rules in PROFILE.md. |
| PR-5 | partial | `Profiles.computed`; saved-state completion display | meaningful/empty completion tests; connected student 100% and nonblocking partial-profile browse | Four completion checks are advisory for Browse. For you requires a ready profile and derives the initial default. See 05d for U-10 and saved defaults. |
| U-5a / U-7 / U-9 | done (source/CI) | account nudge Build profile/Skip, account Profile link; `renderProfile`, `profile.ts` | connected nudge→editor→save→reload, sections and error/conflict captures | Manual start/editor and résumé start/review implemented in 04c. |

## 2026-11-04 access revision — jobs require an account

The later explicit user instruction supersedes public browsing for this build. `web/src/http.ts`
validates `/api/auth/me` before every job list/detail response, requires completed onboarding,
redirects to separate signin with a safe intended path, and fails closed on API failure. Private
HTML uses `private, no-store` and `Vary: Cookie`; bfcache restoration reloads through the guard.
The public landing now contains generic explanation/aggregate counts only, without individual
snapshot samples or embedded job data. Snapshot data stays inside the Worker bundle; no public
asset directory or job JSON endpoint is configured.

Tests: guarded HTTP/alternate-route/homepage absence and safe-return tests; full existing
filter/dataset tests; `private-jobs.spec.ts` actual signup/session/acknowledgement, filtered
return/detail, invalid cookie, revocation/bfcache, expiry and malicious return target checks.
`account-unavailable.spec.ts` covers missing configuration and a stopped real CI API with a
previously validated session. Connected browser filters/detail remain tested under actual auth.
Production remains undeployed; live-site public preview behavior was not changed by this task.

Password-visibility refinement (2026-11-04): every actual signin/signup/reset password and
confirmation field has an independent 44px inline eye button, masked by default, clear
Show/Hide labels and pressed state. Connected tests prove pointer/keyboard toggles, value/
focus/caret preservation, independent confirmation fields, no submit/URL/storage mutation,
and masked/empty fields after refresh. Final screenshots are recaptured and checked.

## 04a-s — canonical origin and owned signup switching (2026-11-05)

- AU-7 / AU-9: `canonicalOriginResponse` in `web/src/accounts.ts`, called by the Worker
  handler before rendering/cookies and independently by the API proxy. One configured public
  origin matches API exact Origin and fixed Google callback. GET/HEAD aliases (www, workers.dev,
  version previews) redirect 308 with path/query; mutations return 403 without forwarding or
  cookies. Host-only cookies and API CSRF are unchanged. `http.test.ts` covers aliases,
  methods/callbacks, no upstream/state, fixed staging/CI origins, invalid config and redirect
  safety; `accounts.test.ts` covers direct forwarding; `origin-alias.spec.ts` drives a real
  loopback alias → canonical Worker/API/fake OIDC callback → private job return at both widths.
- AU-1 / AU-3 / AU-6 / AU-8: signup boot awaits the existing owned `/api/auth/flow/cancel`
  transaction before clearing a pending reset/restricted-login state. API regressions
  `switchingResetToSignupRequiresOwnedCsrfCancellationAndInvalidatesOldProof`,
  `switchingRestrictedLoginToSignupPreservesDurableAttemptsAndClaimExpiry`, and
  `cancellingConsumedResetProofCannotRestoreRecoveryOrRefundRequestQuota` cover CSRF/ownership,
  stale IDs, invalid proofs, no-refund attempts/quotas and fixed claim lifetime. New connected
  `accounts.spec.ts` cases cover reset/factor → signup → credentials/OTP/completion/filtered
  return, cross-browser/stale cancellation and refresh/resume at 360px/1280px.
- Existing private-job, outage, ordered signup, Google, real TOTP/recovery, independent password
  eyes, full-dataset filtering, server-only snapshot and guarded-release checks remain active.
  No API runtime/schema/crawler/profile implementation changed. Evidence and limits:
  `docs/reports/04a-s-auth-flow-fixes.md`. Awaiting independent audit; no rollout is claimed.

## 04r-c — D-051 display name (2026-11-05)

User-facing copy uses **naukri24x7**; internal names and `naukri247.tech` remain unchanged.
WE-1/WE-2, RL-5, AU-1/AU-3/AU-4/AU-6 and U-3…U-9/U-16 copy:
`web/src/render.ts`, `accounts.ts`, `http.ts`, `profile.ts`; API `Accounts`,
`ResendEmailSender`, `Totp`. Both brand usernames reserved. BRAND §6 defines the mark.
Regression coverage: `http.test.ts` titles/header/status/favicon; `preview.spec.ts`
both-theme header colour/fit captures at 360/1280; `DisplayNameTest` intercepted email
payload and decoded real QR issuer/label; username integration test. Implementation
SHA `0a3cc7a` passed API/web/crawler CI (55 Java + 55 web unit tests; 30 production
browser cases without skips). Header/privacy/profile captures inspected at both
widths. Evidence: `docs/reports/04r-c-display-name.md`; no rollout claimed.

## 04c résumé import and live-check fixes (2026-11-05)

| Requirement | State | Implementation | Evidence / limits |
|---|---|---|---|
| PR-3 / U-7 / U-8 | implemented (audit pending); CI in report | ResumeController, ResumeParser, ResumeExtraction, ResumeRules; profile.ts review/merge/editor | ResumeRulesTest, ResumeExtractionTest, ResumeParserTest; HTTP draft→versioned save; resume.spec.ts at 360/1280 on dev and production |
| PR-4 | implemented (audit pending); CI in report | Content sniffing, bounded PDF/DOCX parsing; exact UX §6 file messages; partial/no-section drafts | synthetic wrong/large/locked/scanned/corrupt/many-page/bomb/partial fixtures; timeouts, concurrency, rate limits; no real résumés |
| DM-2 résumé portion | implemented (audit pending); CI in report | V004 metadata + durable per-user admission; ResumeStorage.None and S3; owner-only delete | none production default, fake S3 real client, explicit copy only after saved version, no text stored; unconfirmed writes remain deletable |
| D-052 (1)–(2) | implemented (audit pending); CI in report | inline privacy ending; signed-in app nav, native account disclosure, sign out, /→/jobs | header/privacy browser checks at both widths; signed-out marketing header retained; release bindings unchanged |

Timeout cancellation is cooperative in the requested in-process design. A stuck parser holds the one slot until
it exits or the API restarts; it cannot spawn replacement parses. This limitation and the optional child-JVM
isolation question are explicit in docs/PROFILE.md and the report; CI is not proof against every hostile file.

## 04c-a privacy copy and résumé polish (2026-11-05)

- RL-5 / SE-3: `web/src/render.ts` removes the stale upload prohibition and states Azure's
  7-day restore points plus encrypted nightly account/profile backups in private Cloudflare R2 in
  Asia-Pacific, up to about 8 weeks (14 daily + 8 weekly) with a 70-day bucket deletion rule, including
  deleted-record persistence. Optional résumé copies also use private R2 in Asia-Pacific (opt-in off
  by default, deletable; production storage enabled per the owner's live-switch update).
  The résumé storage/consent notice and all other privacy claims are preserved. SPEC RL-5
  now requires accurate backup retention and a notice matching the résumé storage setting.
- U-8 / PR-4: `web/src/profile.ts` formats review counts from parser section states; no Empty
  advice when all eight are filled, an explicit count otherwise. The unsupported-layout warning
  remains unchanged. `web/src/styles.ts` adds 24px of space between the upload actions and review heading.
- WE-2 / D-051 / D-052: the native Account disclosure uses the existing button style, with
  browser markers suppressed and the dropdown positioned below it; keyboard behavior retained.
- Coverage: `web/src/profile.test.ts` privacy/storage assertions and zero/some/singular Empty
  summaries; `web/browser/privacy.spec.ts` and `resume.spec.ts` capture both themes at 360/1280,
  check layout/overflow, summary text, menu appearance and keyboard open/Escape.
  CI and visual review evidence: `docs/reports/04c-a-privacy-copy.md`. No deploy or merge.

- 2026-11-05 R2 follow-up: RL-5 privacy tests assert both R2 location statements, the 70-day
  rule and absence of the interim server-storage claim. `ops/examples/rclone.conf.example`
  includes `no_head = true`; BACKUP's R2 switch note records rclone 1.60's HEAD/501 behavior,
  retained Content-MD5 and the existing remote-size check. No backup script changes.

## 04d-b profile page v2 (2026-11-06, D-056 / D-057 / D-060 / D-061)

| Requirement | State | Implementation | Evidence / limits |
|---|---|---|---|
| D-056 focus bug / U-9 | implemented (audited Pass, `audits/04d-b-profile-page.md`) | `web/src/profile.ts` `revalidate()`: silent `/api/auth/me` at most every 60 s on focus/visibility; never hides; scrubs only on 401/403 or a different session; BroadcastChannel sign-out unchanged | `profile.spec.ts` "window focus and visibility…": repeated blur/visibility/focus keep the editor shown with 0 checks, one click opens the file chooser (twice, and during an in-flight check), one check after 61 s (Playwright clock), 503 → quiet notice with draft kept, changed session → scrubbed |
| D-056 first paint / WE-1 | implemented (audited Pass, `audits/04d-b-profile-page.md`) | `PROFILE_MAIN` server frame (title, rail, nav, resume box, preview placeholders, "Loading your profile…"); `load()` one `Promise.all` wave (me, profile, catalog, copies); catalog kept in memory for Try again; `http.ts` sends the profile client only on `/profile` | `profile.spec.ts` "frame paints first…": 800 ms injected per call, all four in flight together, total < 2.4 s (sequential ≥ 3.2 s), loading-frame capture; unit test asserts the frame markup |
| D-056 layout / U-7 / U-9 | implemented (audited Pass, `audits/04d-b-profile-page.md`) | `profile.ts` `rail()`, `mainColumn()`, preview `refreshLive()`; `styles.ts` `.profile-shell` grid (200/1fr/300 at 1024, 232/1fr/30% at 1280), sticky rail and preview, Edit/Preview toggle < 1024 px | `profile.spec.ts` layout test at 360 (project), 1024 and 1280 (desktop project) × dark/light: column order, sticky, container width, no horizontal scroll, preview toggle |
| D-056 structured preview + review / U-8 | implemented (audited Pass, `audits/04d-b-profile-page.md`) | shared `entry()`, `skillsBlock()`, `facts()`, `basicsBlock()`, `sectionBody()`; review cards keep status chips, merge selects and Edit buttons; empty sections → "+ Add …" | layout test asserts education/experience/project/achievement/preference lines, links, bullets, chips, empty prompts, live name/certification updates; `resume.spec.ts` asserts structured review cards for the synthetic PDF; DOCX merge test unchanged |
| D-056 profile links | implemented (audited Pass, `audits/04d-b-profile-page.md`) | `linkEditor()`; helpers `withDefaultLinks`, `cleanLinks`, `suggestLinkLabel`, `safeHttpUrl` (mirrors the API's `java.net.URI` rule) | unit tests for URL/label/default/clean rules; `profile.spec.ts` links test: defaults, picker, host suggestion, Other label, `javascript:` blocked, bare host → https, preview anchors (`_blank`, `noopener noreferrer`), saved payload without empty rows, Remove, 10-row cap |
| D-057 spelling | implemented (audited Pass, `audits/04d-b-profile-page.md`) | profile client strings, privacy page | unit tests assert no "résumé" in the profile script, frame or privacy HTML; browser privacy test |
| U-8 summary (04c-a finding 1) | implemented (audited Pass, `audits/04d-b-profile-page.md`) | `resumeReviewSummary()` computed from section states; all Empty → "couldn't find clear sections" | unit tests; `resume.spec.ts` partial/unknown/all-filled |
| D-060 footer | implemented (audited Pass, `audits/04d-b-profile-page.md`) | `render.ts` `FOOTER_DISCLAIMER` in `shell()` footer | `http.test.ts` every page × both themes + failure page; `privacy.spec.ts` (/privacy both themes, /), `profile.spec.ts` (/jobs, /profile signed in) |
| D-061 / RL-5 | implemented (audited Pass, `audits/04d-b-profile-page.md`) | privacy page: "If our hosting region changes, we will update this notice first." replaces the India-move sentence; SPEC/QUESTIONS/RELEASE notes | `profile.test.ts`, `privacy.spec.ts` |

No API, crawler, workflow, release-gate, Worker binding or body-cap change. CI evidence: `docs/reports/04d-b-profile-page.md`.

## 04e saved profile view and Jobs panel (2026-12-02, D-075 / PR-6)

| Requirement | State | Implementation | Evidence / limits |
|---|---|---|---|
| D-075 / PR-6 saved view | implemented | `/profile` serves `PROFILE_VIEW_MAIN` (identity header, "Loading your profile…", skeleton) inside a 920 px column. `load()` waits only for `/api/auth/me` and `/api/profile`, then `renderSaved()`. Populated sections only. One empty card: "Nothing else is saved yet" plus **Add the missing sections**, or "Some sections are still empty" naming the gaps. Headline hint: "Add a headline that describes what you do." Wide screens put narrative sections beside supporting ones. **Edit profile** stays the primary action. | `profile.test.ts` view-frame markup; `http.test.ts` view HTML has no editor frame before the script; `profile-view.spec.ts` empty and populated page captures, both themes, 360 and 1280, including the contained width |
| D-075 direct editor | implemented | `/profile?edit=1` still serves the §3a editor. Onboarding **Build profile** and account **Edit profile** use that URL. Any other `/profile` query 303s before the session gate; a lone extra `edit=1` keeps `/profile?edit=1`. Direct-editor Save stays in the editor. | `http.test.ts` edit HTML and the name/email query redirects; existing `profile.spec.ts` and `resume.spec.ts` now open `?edit=1` |
| D-075 Jobs panel | implemented | Signed-in Jobs header: `<a href="/profile" id="open-profile">`. Unmodified primary click opens `#profile-panel` (Close, Edit profile, Open full page). `aria-label` is "Your profile" before the profile arrives, then the person's name. Identity type is 22 px. Desktop: under the header, 440 px. ≤720 px: full screen. Body scroll is locked while the panel is open, and the jobs scroll is restored on close. Escape and Close return focus to Profile. Cancel returns focus to `#profile-panel-edit`. One listener set (`dataset.profileListeners`) and one panel. | `profile-view.spec.ts` loading accessible name, populated, empty and editing captures; keyboard Enter opens Edit and reopens the panel; pointer Close and Open full page; URL, card count and scroll held |
| D-075 shared editor | implemented | Page and panel mount the same `profileClient`. The page keeps the rail, upload and preview. The panel hides the preview, puts fields first, keeps section chips in one row, and parks completion and resume inside a closed **Resume and progress** disclosure. Save and Cancel stick to the bottom of the panel. Save from the view or panel returns to the saved view; Cancel discards (confirm if dirty) unless a save is in flight. | `profile-view.spec.ts` first-screen field and action boxes, hidden upload until the disclosure, page upload still visible; existing resume import, review, copies, validation, conflict and link tests unchanged except the edit URL |
| D-075 in-flight save | implemented | `saveProfile` sets `busy` and "Saving…" before the PUT. `leaveBlocked` makes Cancel, Close, Escape, Open full page and other plain links keep the draft and say "Still saving your profile. It stays here until that finishes." They do not confirm and do not bump `generation`. A finished save still returns to the saved view. | `profile-view.spec.ts` delayed PUT: keyboard Cancel, pointer Close, Escape and Open full page leave the field in place and raise no confirm; the saved headline appears after the response |
| D-075 loading split / private data | implemented | Saved view does not request `/api/profile/catalog` or `/api/profile/resume`. Editor entry shows "Loading the editor…" before those return. Responses stay `private, no-store`. Personal state stays in memory; pagehide, BroadcastChannel, 401/403 and a changed session call `ended()`. | `profile-view.spec.ts` catalog/copy counts stay 0 until Edit, held catalog shows the editor loading line, 503 then Try again, sign-out from another tab scrubs the panel; URL and storage assertions |

No API, schema, dependency or storage change. CI evidence: `docs/reports/04e-profile-view-and-edit.md`.

## 04d-a — resume accuracy (D-056 / D-057)

- PR-1 / PR-3 / U-8: `ResumeExtraction.LinkedPdfText`, DOCX paragraph/hyperlink traversal and table rows;
  `ResumeRules` heading normalization, entry boundaries, contact links, structured fields and skills categories.
  `ResumeAccuracyFixtures` generates a fake annotated PDF, hyperlink DOCX with alternate headings, and varied
  plain single-column content. `ResumeAccuracyTest` asserts structured fields, link placement and section counts;
  `ResumeBoundaryTest` covers heading aliases, unknown sections, unsafe/duplicate/excess links and new budgets.
- PR-4: existing `ResumeExtractionTest`, `ResumeParserTest`, HTTP/Postgres and browser safety cases run unchanged;
  size/page/decoded/text/ZIP/XML limits, timeout/single-slot and upload quota are retained. Targets are never fetched.
- PR-5: section states and eight-section message count remain derived from parsed content; no default-search change.
- No `web/`, crawler, schema or deployed-resource changes. Audit fix round restores the original ops paths;
  API/web/crawler are the required exact-SHA gates. The Code360 label is limited to the Naukri `/code360`
  namespace and Coding Ninjas, with positive/negative host/path cases in `ResumeBoundaryTest`.
  Final evidence: `docs/reports/04d-a-resume-parser.md`.
## 02a — wider coverage (2026-11-06)

One corrected full Azure crawl completed under D-058 approval of 006/007. Latest user instruction cancelled the repeat; **no live conditional-refresh/no-churn acceptance is claimed**. Stored canonical jobs 3,494 → 4,757; 3,861 have a complete successful backing observation, 896 depend on partial/failed/missing observations. Audit pending; no schedule, classifier/GPU, app-schema/user-data, merge or deployment work.

| ID | Status | Code / artifacts | Tests / evidence | Notes |
|---|---|---|---|---|
| CR-1 | implemented; full live run complete | `platform/workable`, `platform/jsonld`, `007_coverage_sources.sql` | connector fixtures, CI cross-builds; `data/research/02a/02a-live-run1.json` | Workable 58 / JSON-LD 58 stored jobs (platform counts overlap). Keka/Darwinbox/Zoho research did not establish a usable public robots-allowed JSON endpoint; no connector for them. |
| CR-2 | implemented / live measured | shared `httpclient`, `MinimumHostDelay`, `ReserveDiscoveryPage`, `crawl/finish` | host-budget/rate tests, forbidden-detail regression; `live-host-results.csv` | Workable ≤1 request/s; honest UA, robots and bounded backoff. Run1: four board robots refusals, 24 HTTP 429, zero 403; no bypasses/browsers. |
| CR-3 | implemented; live repeat cancelled by user | Workable conditional fetch, guarded pagination; JSON-LD omits aggregate-index ETag | `workable/TestPublicWidgetPaginationAnd304`, existing cache/detail tests | `--decisions` refetched extraction details; 0/8,361 HTTP 304 and 0/138 board 304. No claim of measured conditional savings. |
| CR-5 / CR-6 | unchanged rules; live sources use same pipeline | both sources enter existing `finish`, `filter` | `TestCoverageSourcesUseExistingIndiaTechFilters`, frozen benchmark | Classifier/vocabulary diffs empty, no GPU work; witness counts are not full coverage. |
| CR-7 | D-058-approved live extraction fill complete | existing 006 / extract pipeline; read-only helper | `02a-live-after1.json`, `02a-live-after1-stats.txt`, unchanged curated extraction tests | Details nonempty 4,409; seniority 4,025; education 2,929; experience 3,629; office days 137; search mismatches zero. Internal values, no new accuracy/generalization claim. |
| CR-8 / CR-9 / CR-10 | tests pass; live merge/expiry measured, repeat unmeasured | shared store; `ApplyResult.Merged`; partial observations cannot advance misses | `TestCoveragePlatformsDedupExpiryAndIncompleteObservations`; existing hook/fingerprint/churn tests; before/after snapshots | 11 merged attachments across diagnostic+run1; 30 canonical expiries; fingerprints 64→94; duplicate URL/requisition groups zero. Workable unions repeated per-city shortcodes before filtering. |
| CR-11 | verified / seeds updated / full run measured | `seed_boards.csv` 138; `seed_discovered_02a.csv`; per-row provenance/outcomes | `TestRepositoryCoverageSeeds`; remote verify receipts, 138 board-result rows | Original 458 records (459 lines), 74 accepted all existing. Discovery +27: GH2, WD9, Ashby1, Workable11, JSON-LD4. Strict new-board increment 996 surviving IDs; 997 new IDs have any new-board source. |
| CR-12 | implemented / live receipts committed | verify/crawl `--report`, `stats`, public `naukri247-inspect`, read-only `naukri247-measure` | crawl/HTTP/store/seed/helper tests; `live-board-results.csv`, `live-host-results.csv` | 128 complete successes +5 partial +5 failures; stored 4,757 / sources 4,976. Report separates failure flags, board outcomes and freshness. |
| CR-13 | excluded by user | no scheduler changes | — | No crontab, timers or schedule. |
| CR-14 | completed one full run; repeat cancelled | isolated remote `app/02a/`, env.sh, nice19, CPUs0,1, GOMAXPROCS2 / GOMEMLIMIT768MiB | run1 time/receipt: 1h48m50s wall, 361.62s CPU, 109,388 KiB RSS, exit0 | 8,361 client attempts, 0%304, 60,918,430 wire bytes. No tests/builds/crawls on laptop; no GPU/user data; nothing outside allowed folder. Interrupted diagnostic measured separately. |
| DM-1 | approved 006/007 applied and read-only confirmed | jobs-only numbered migrations; existing limited crawler role | Azure versions 001,002,003,006,007 each count1; CI Postgres18 migrations/store tests | Jobs/search 4,757/4,757; missing/orphan/no-source/search-extraction mismatches all zero. 004/005 and app schema untouched. |

Commands, source/binary/seed receipts, eight-file cleanup and retained leftover helper, final-SHA CI handoff convention, freshness limits and 25,243–35,243 stored-job shortfall: `docs/reports/02a-wider-coverage.md`. The target is not reached; full completeness and live repeat remain explicit limits for audit.

## 03b-lite — live jobs, lite (2026-11-06, D-068)

| ID | Status | Code | Tests | Notes |
|---|---|---|---|---|
| LJ-1 | done (CI; 009 and 011 not applied to Azure) | `crawler/internal/store/migrations/009_published_jobs.sql`; `011_published_job_facts.sql` appends typed pay and suggestion columns | `published_jobs_test.go`; `published_job_facts_test.go` `TestPublishedJobFacts` (provenance, column list, API role cannot read `details`); `JobsIntegrationTest.apiLoginReadsOnlyTheJobsViewsAndCannotWrite`; `ops/verify-api-role.sql` in api CI | Grant skipped with a notice where `naukri247_api` doesn't exist (crawler CI/local). `docs/RELEASE.md` §4a: run 009, then 011, before an API that selects the new columns. 010 is unused here. |
| LJ-2 | done (CI) | `api/.../Jobs.java` (`query`, `list`), `JobsController.java` | `JobsIntegrationTest` paging/total/hidden rows, every filter incl. internship + not-stated, bad input 400, signed-out/locked/unanswered/expired | Seed `JobSeed.java` (crawler login) mirrors the web fixture + internships, remote, hidden rows. |
| LJ-3 | done (CI) | `Jobs.job`, `Jobs.facts`, `Jobs.description` | `JobsIntegrationTest.jobPageHasTextDescriptionTypeAndEmployerLink` and `detailProjectsEmployerPayAndKeepsSuggestionsOutOfFilters`; `http.test.ts` escaped paragraphs and saved-list jobs without pay; `live-jobs.spec.ts`; `job-facts.spec.ts` | Slug is the numeric job id; id 0 is queried for anything else so a broken read is a 503, not 404. Fact columns are selected only on the private detail. |
| LJ-4 | done (CI) | `Jobs.admit`, `read.setQueryTimeout(3)`, `Security.java` unchanged | `searchRateLimitAnswers429WithRetryAfter`; `GatewaySecurityTest` now includes `/api/jobs` and `/api/jobs/9001` | In-memory window (single API process). No logging added. |
| LJ-5 | done (CI) | `web/src/live.ts`, `accounts.ts` `readApi`, `http.ts` live/saved views | `http.test.ts` live list, API query, cursors, fallback for 503/500/400/offline/garbage, 401/403/409/429; `jobs-fallback.spec.ts` (dev + production, grant revoked in CI); `account-unavailable.spec.ts` (whole API stopped still fails closed) | `/api/jobs` stays off the browser forwarding allowlist (404 through the Worker). |
| LJ-6 | done (CI) | `render.ts` filters/badge/job page, `filter.ts` `type`/cursors, `labels.ts`, `styles.ts` | `filter.test.ts`, `http.test.ts`, `live-jobs.spec.ts` list → Internship / Full-time → job page → apply link, both themes, 360/1280 | Apprenticeship/contract/part-time reachable by URL only (owner asked for Full-time / Internship). |
| WE-1 | partial → saved list now also covers a failed live jobs read | as LJ-5 | as LJ-5 | Whole-API outage stays fail-closed (D-045). |

## 03b panel — signed-in job panel and share (2026-12-01, D-052)

| ID | Status | Code | Tests | Notes |
|---|---|---|---|---|
| U-13 panel | done (CI) | `web/src/render.ts` `renderJobPanel`, `web/src/http.ts` `jobsListContext` / `safeListReturn` and standalone frame, `web/src/panel.ts` focus trap | `http.test.ts` list-only `from`, saved-detail notice on the page and fragment, standalone frame; `live-jobs.spec.ts` viewport captures, mobile Tab trap, Apply above an open Share menu, paging, Escape, focus, Back/Forward | Same LJ-3 read and LJ-5 fallback. Apply stays the first control in the detail and stays on screen when Share is open. A saved detail carries the dated notice even beside a live list. Closing a frameless job navigates to the list. Below 960px Tab stays in the sheet, including a direct visit. `jobsListContext` is also the sign-in return's list rule. |
| U-13 share | done (CI) | `web/src/share.ts`, share menu in `renderJobPanel` | `share.test.ts`; `http.test.ts` canonical URL only; `live-jobs.spec.ts` copy, six destinations, phone share sheet | Canonical origin + `/jobs/<id>`. No filters, employer apply URL, or account state. Native share only when `navigator.share` exists. |
| U-1 crawl card | done (CI) | `renderHome` Crawl card | `http.test.ts` home no longer says "saved snapshot" | The sentence that signed-in browsing reads the saved snapshot is removed. No new freshness claim. |
| D-064 | integrated on this branch | see LJ-9 below | `shared-preview.spec.ts` sign-in opens `#job-panel` | A shared link with no session is title and company only. Sign-in opens this panel for that job. |

## 03c — live landing-page numbers (2026-11-07, D-069)

| ID | Status | Code | Tests | Notes |
|---|---|---|---|---|
| LJ-7 | done (CI); homepage age replaced by 02d-c | `api/.../Jobs.java` `stats()` (15-second cache, one published-jobs aggregate, coalesced refresh, same-day fallback, IST-midnight cutoff, absolute lease expiry), `StatsController.java` `GET /api/stats` | `JobsIntegrationTest.statsAreAggregateTotals…`, `statsFollowCommittedCatalogActivityAndDropAnExpiredLease`, `statsAggregatePublishedJobsOnceAndCoalesceRefreshes`, `statsStayUsefulWhenCatalogActivityIsMissing`, `statsKeepTodaysTotalsAndDropYesterdaysAfterAFailedMidnightRefresh`; `GatewaySecurityTest` includes `/api/stats` | Counts from one aggregate of `jobs.published_jobs`. `updatedAt` is still `jobs.catalog_status`. `activityAt` and `liveUntil` are `jobs.catalog_activity`. A failed refresh after IST midnight does not return the previous day's totals. |
| LJ-8 | done (CI); activity line added by 02d-c | `web/src/stats.ts`, `accounts.ts` `readApi` (`/api/stats`: gateway key, no cookie), `http.ts` `/home/catalog`, `render.ts` `homeTotals` | `stats.test.ts` (legacy Updated line, edge-cache legacy hit, 15-second cache, live badge, expired lease, cached fallback, snapshot recovery, aggregate refresh); `stats-home.spec.ts` (open page, absolute expiry, hidden tab, legacy payload, abort, snapshot recovery, stored lease on the Worker route) | Edge cache 15s. Visible poll 30s, gap 20s. A saved homepage replaces its sentence when the poll returns. `/api/stats` is not a browser route. |
| WE-1 | partial, unchanged | as LJ-8 | as LJ-8 | Home no longer says "snapshot"; numbers are never hand-written. |

## 03b — signed-out shared job preview (2026-12-01, D-064)

| ID | Status | Code | Tests | Notes |
|---|---|---|---|---|
| LJ-9 | integrated (CI; not deployed) | `Jobs.preview` `SELECT title, company` only; `Jobs.PreviewLimiter` (256 clients, 60 each, 1,024 overall, separate from signed-in windows); `JobsController` `GET /api/jobs/{slug}/preview`; `web/src/live.ts` `parseSharedPreview`; `http.ts` `jobsListContext` and `jobSignInReturn`; `render.ts` `renderSharedJob` | `JobsPreviewLimitTest`; `JobsIntegrationTest.publicPreviewSelectsTitleAndCompanyOnly`, `publicPreviewRateLimitAnswers429WithRetryAfter` (Retry-After, title/company only, signed-in windows untouched); withdrawn row in `crawlerChangesShowUpOnTheNextRequest`; `GatewaySecurityTest` includes `/api/jobs/9001/preview`; `http.test.ts` signed-out contract, shared context, normal/invalid/overlong sign-in into the panel, including an expired session; `accounts.test.ts` no cookie and no browser forward; `shared-preview.spec.ts` viewport capture of the panel after sign-in; `jobs-fallback.spec.ts` signed-out; `account-unavailable.spec.ts` signed-out; `private-jobs.spec.ts` prompt and expiry | No session cookie → title, company, noindex, OG title + company. Sign-in opens the signed-in panel for that job. One jobs-list context: supported filters and the page stay, other parameters are omitted, a repeated parameter is dropped. The original return is kept only when it fits in 500 characters. Expired, locked, onboarding and unanswered prompt still redirect and use the same return. Preview is not a browser route. Search and full detail stay gated. No snapshot fallback for the signed-out read. |

## 03b resize — desktop job panel divider (2026-12-02, D-071)

Evidence: `docs/reports/03b-resizable-job-panel.md`.

| ID | Status | Code | Tests | Notes |
|---|---|---|---|---|
| D-071 | integrated (CI) | `styles.ts` desktop flex split and contained panel scroll; `render.ts` separator beside a list; `panel.ts` drag, arrows, wheel | `http.test.ts` separator on a list page, absent from the fragment, standalone frame and signed-out preview; `live-jobs.spec.ts` drag both ways, keyboard value, desktop and phone scroll, 959 and 960 | Phone sheet stays full screen. Standalone detail has no divider. Apply, Share, focus, Back/Escape and the saved notice stay. |

## 03b integrated — panel and shared preview (2026-12-02)

Ancestors: signed-in panel `936ee4fee91c52703487739cf79bbf824fcccd75` and signed-out preview `73a9459a7aa6c31ec57ce06e35c540ed80f93ef1`. Integrated behavior `65295e0ad15cac5a45f38b73dc55fc0e6f514ce8` (api, web, and crawler Actions passed, including dev and production browsers). Branch `task/03b-integrated-job-view`. Evidence: `docs/reports/03b-integrated-job-view.md`.

## 03d — USS 360 black and orange (2026-12-02, D-072)

Palette only, from `551dcf3` on `task/03d-uss360-black-orange`. Layout, motion and panel behaviour are unchanged. Panel resizing stays on its own branch.

| ID | Status | Code | Tests | Notes |
|---|---|---|---|---|
| D-072 | implemented (CI contrast) | `web/src/styles.ts` tokens, `web/src/render.ts` `theme-color` and `FAVICON_SVG`, `docs/BRAND.md`, `docs/design/screens.html` | `http.test.ts` token/theme-color/favicon; `web/browser/theme-palette.spec.ts` both themes at 360 and 1280 for home, sign-in, jobs, job panel, profile, and the saved list while the jobs read is off. Dev browsers via `web.yml` and `api.yml`; production browsers via the explicit `api.yml` list | Dark default `#101012` / `#18181b` / `#202024` / `#ff7438`. Light surfaces `#f4f4f5` / `#ffffff` / `#e4e4e7` with text accent `#9a3412` because `#ff7438` is below 4.5:1 as text on white. Orange fills keep `#ff7438` and `#101012` labels. Theme cookie behaviour is unchanged. The combined branch below quiets static borders and replaces the data-URL check. |

## 03d combined — resizable panel and USS 360 palette (2026-12-02, D-071, D-072)

Ancestors: resize `1176c83514ba25b9d09e981d76e33ca1fd0748d8` and theme `8ce1f237822882e31192578df18ada0fbb0af579`. Merge `08c42ab9869730adbcdbe4406baf9219ccb43a02`. Product commit `6a75061105f4424d3a810130f619dcfb8c9e9893` (web, api, and crawler Actions passed). Branch `task/03d-combined-ui-review`. Evidence: `docs/reports/03d-combined-ui-review.md`.

| ID | Status | Code | Tests | Notes |
|---|---|---|---|---|
| D-071 | kept | `styles.ts` divider and contained scroll; `render.ts` separator; `panel.ts` drag, arrows, wheel | existing `http.test.ts` separator cases; `live-jobs.spec.ts`; `jobs-fallback.spec.ts` | Phone sheet stays full screen. Standalone detail has no divider. Public preview, sign-in return, Apply, Share, focus, Back/Escape and the saved notice stay. |
| D-072 | corrected | `--line` `#303035` / `#d4d4d8` on static cards and panels; `--edge` `#8a8a96` / `#6a6a74` on fields, buttons and checks; focus stays `--accent` plus `--accent-glow`; `/check.svg` and `/check-light.svg` | `http.test.ts` tokens, both check assets, and `img-src 'self'` without a data URL; `theme-palette.spec.ts` reads pixels from a checked box in both themes | A blocked image leaves a solid orange square, which the pixel samples reject. |

## 05a — matching score core (2026-12-02)

Scoring only. No route, migration, UI, personal-data write, or production read. Evidence: `docs/reports/05a-matching-core.md`.

| ID | Status | Code | Tests | Notes |
|---|---|---|---|---|
| MA-1 | partial | `Matching` weights 50/20/20/10; employer years suppress `suggested_experience` | `MatchingTest` band edges, validated suggestion receipt, employer 0–1 / one-sided / zero suppression | Percentage and compact reasons only. The estimate is soft and never a hard years filter. No on-demand SQL or snapshot. |
| MA-1b | partial | required weight 3, preferred weight 1; must-have reads the job’s skill facts; education checks behind `educationEligibility` | alias collapse, two listings on one profile, unknown when the job states no skills | Catalog names, not `jobs.skills` serial IDs. Level and years on a profile skill are ignored. |
| MA-3 | partial | `Matching.band` | 80/79, 60/59, 40/39 via `percentage`; score fixtures 3, 42, 43, 50, 59, 60, 79, 80, 100 | Strong / Good / Possible / Show more. No match badge in the UI. |
| MA-4 | partial | `Matching.Reasons`; suggestion label is the crawler string `Naukri24x7 suggested` | employer line versus labelled estimate; title seniority without a year estimate | A stored 0–1 cannot be told from the retired synthetic 0–1. Typed callers supply that provenance. |

## 05b — private on-demand matching API (2026-12-03)

Evidence: `docs/reports/05b-private-matching-api.md`.

| ID | Status | Code | Tests | Notes |
|---|---|---|---|---|
| PR-5 / SF-1 / SF-2 | API | `POST /api/matching/jobs`, `Profiles.computed`, `MatchingFilters` | Missing and incomplete profiles, session identity, and hostile request checks | Defaults come from the ready saved profile. Filter edits are request-scoped. Your search UI and persisting defaults remain later. |
| SF-2–SF-6, MA-1 / MA-4 / MA-11 / MA-14 | API | `Matching.anywhereInIndia`, `locationCheck`, `locationPart`, `MatchingJobsRead.location` | `nationwide*` cases in MatchingTest, MatchingJobsIntegrationTest and AlertPublisherIntegrationTest | [India-wide searches](reports/anywhere-in-india.md) skip SQL city comparisons and keep named-city reasons. |
| SF-4 / SF-5 / SF-6, MA-1 / MA-1b / MA-5 | API | 014 typed view, `MatchingJobsRead` SQL followed by `Matching.scorePrepared` | Employer marker and suggestion, missing skills versus alias matches, role, location, work mode, pay, and education fixtures | Employer years and recorded must-have skills gate candidate selection. Suggestions remain soft. Uses extracted fresher-friendly flag. |
| MA-3 / MA-4 | API | `MatchingJobs` band ordering and compact card reasons | Two profiles rank the same jobs differently, stable freshness and ID ties, minimum match and Show more | The web view and match badge remain later. |
| MA-6 / MA-7 | API | Account-signed cursor, bounded in-process snapshot, and live lookup by ranked ID | Two-account replay refusal, tampered and expired cursor, changed filters and profile, expired/deleted job, new backdated listing, storage eviction | Twenty cards per page. New jobs are reported without inserting them into an existing snapshot. Infinite scroll and refresh pill remain later. |
| MA-9 | partial | 20,000 scoring cap plus one SQL lookahead sets `narrowed` | 20,005-row synthetic CI fixture narrows to two with location and posted-within | Free-server latency target and the UI notice remain open. |
| RL-3 / RL-4 / LJ-2 / LJ-3 / LJ-9 | verified in CI | Shared gateway and private session checks, matching-only SELECT grant | Gateway deny cases, least-privilege grants, and existing private list, detail and anonymous preview tests | Matching reads a separate view. Existing routes use their established projection. |
| MA-2 / MA-8 / MA-10 | later | | | Database skill dictionary, saved outage copy, embeddings and alerts remain outside 05b. |

## 03e — job panel interaction (2026-12-02)

Branch `task/03e-job-panel-interaction` from `60962d9`. Evidence: `docs/reports/03e-job-panel-interaction.md`. USS 360 tokens are unchanged. Actions on `8ad8a6b`: web, api, and crawler passed.

| ID | Status | Code | Tests | Notes |
|---|---|---|---|---|
| U-13 panel | updated | `render.ts` toolbar, heading and detail scroller; `styles.ts` collapse, anchored share menu, phone wrap, 16px About heading; `panel.ts` pending, abort, in-place retry, closed and rate-limit states, Hide/Show results | `http.test.ts` toolbar order and standalone frame; `live-jobs.spec.ts` detail scroll and share anchor; `panel-interaction.spec.ts` collapse, 959/960, pending, stale reply, retry, 404, 429, both themes | Results stay mounted. Collapse keeps the selection, query, scroll and divider width. An ordinary failure retries in place. A closed job does not offer Try again. Auth loss still goes to sign-in. |
| U-13 share | updated | `shareMenu` Copy link, then native share, then the six destinations; canonical URL unchanged | `share.test.ts`; `http.test.ts`; `panel-interaction.spec.ts` keyboard, Escape, outside click, canonical link on the standalone tab | Open job in new tab uses `layout=job` and is not the shared URL. Sign-in from that tab keeps `layout=job`. |
| LJ-3 / LJ-5 / LJ-9 | kept | `http.ts` starts the signed-in detail read and the signed-in list read with the session check and renders only after it; `layout=job` skips the list read; public preview stays title and company; `jobSignInReturn` keeps `layout=job` | `http.test.ts` overlap gates, 401 and profile-prompt bodies, standalone list-read count, signed-out and expired `layout=job` | Saved fallback and employer URL checks are unchanged. A presented session is still validated before private or saved text is written. No session cookie does not start the private list read. Filters and paging show "Loading jobs" and stay document navigations. |
| Theme | updated | `PAGE_SCRIPT` paints the theme before the preference POST and shows a save failure; `POST /theme` is handled before the account lookup, returns 204 for `x-naukri247-theme: 1`, and still 303 for the form | `http.test.ts` 204 without `/api/auth/me`, 303 and a rejected origin; `preview.spec.ts` script-off form; `panel-interaction.spec.ts` held request, ordered clicks, failed save, reload | The open panel, scroll and URL stay. The last successful click is the stored theme. |

## 04f — Jobs and Profile together (2026-12-02)

Ancestors: Jobs `a5100d09294a5e4cd17a875922f9a42e6efb6970` and Profile `56e0ab99edfd7ca8bc4b85603dd17187eaf3dfff`. Branch `task/04f-combined-job-profile`. Evidence commit `e331839d42e484fa478f84b66c37135716eb7c25`: web run 46796427354, crawler run 46796427339, api run 46796427406, all success. Production pngs are in artifact `naukri247-release-review-e331839d42e484fa478f84b66c37135716eb7c25`. Report: `docs/reports/04f-combined-job-profile.md`. No production merge or deployment.

| ID | Status | Code | Tests | Notes |
|---|---|---|---|---|
| Combined heads | integrated | Merge keeps both heads. Production Playwright runs `profile-view.spec.ts` and `panel-interaction.spec.ts` with the existing résumé, theme and privacy suites. Release-review stays on the small png globs, including `profile-view-*.png` and `panel-*.png`. | `.github/workflows/api.yml` | Auth, provenance, saved fallback and public preview are unchanged. |
| Scrolled collapse | updated | Collapsed desktop detail is fixed just under the measured header, so Show results, Share and Back to results stay visible. The stored list scroll is restored on Show results. The detail body still scrolls inside `.job-panel-scroll`. | `panel-interaction.spec.ts` scrolled collapse | The phone sheet still hides Hide results and traps focus. |
| Pending sheet | updated | `showPending` paints Close and a four-bar skeleton before the fragment returns, on the phone and on desktop. | `panel-interaction.spec.ts` held detail | Close uses the existing Back path. |
| Share rows | updated | Quiet rows. Copy link stays first. Utility icons for Copy, Email and the device sheet. Inlined Simple Icons marks for WhatsApp, LinkedIn, X, Facebook and Telegram, with the CC0 source note in the page. No external image request. | `http.test.ts` share block; `panel-interaction.spec.ts` order, fit and keyboard | Canonical links, compact Apply and open-in-new-tab stay. |
| Job then Profile | updated | Desktop: open a job, then Profile. Escape closes Profile only, returns focus to Profile, and keeps the job, selection and scroll. Theme changes in place, including over a dirty draft. Save returns to the saved view; Open full page goes to `/profile`. | `profile-view.spec.ts` combined flow | The phone job sheet still marks the header inert, so Profile is opened from the list there. Profile remains the higher layer (`z-index` 40). |
| Resume vs save | updated | A resume read that is still in flight blocks Close, Cancel and navigation with "Still reading your resume…", and does not say the profile is saving. An in-flight save still says "Still saving your profile…". | `resume.spec.ts` held upload; existing delayed-save panel test | |
| Saved stacks | updated | Wide saved view places narrative and supporting sections in two stacks on the same first row. Phone and the Jobs panel keep that document order in one column. The empty-sections card spans both columns. | `profile-view.spec.ts` bounding boxes of the first main section, first support section and empty card | `c80e9deaa679f2a4800d40a780e62dae03388232`: web 46799561557, crawler 46799561377, api 46799561362, all success. Production `profile-view-page-populated-*.png` shows Summary level with Skills. |
| Panel sign-out | updated | No screen change. The jobs panel already showed the signed-out copy when the production timeout fired. | `profile-view.spec.ts` holds release in `finally`, `revealInPanel` and `answerConfirm` name a miss within 15s, and the accounts sign-out click waits for the `/signin` commit and the Sign in heading | `46796427406` attempt 2 (mobile) and `46801662435` (desktop) both reached `panel-editing-light`, then sat for 180s on the sign-out click. Fix head `50ede6d1623d7cf9f1c88134e7bd3c9097c35f8a`: web 46806847383, crawler 46806847459, api 46806847368, all success. Connected and production browsers both passed. |

## 03f — employer job facts and suggested experience (2026-12-02, D-077)

Branch `task/03f-job-fact-presentation`, based on audited 02e-b `e6a8fc3`. Evidence: `docs/reports/03f-job-fact-presentation.md`. Not applied to Azure and not deployed.

| ID | Status | Code | Tests | Notes |
|---|---|---|---|---|
| D-077 | presented (CI) | `011_published_job_facts.sql`; `Jobs.facts`; `live.ts` `parseJobFacts`; `render.ts` `experienceFact` / `payFacts` | `TestPublishedJobFacts`; `JobsIntegrationTest` covers malformed bounds returning 200, legacy and marked 0–1, months, hard filters and preview; `facts.test.ts`; `job-facts.spec.ts` in both themes at 360 and 1280 | The detail displays stated months and suppresses ambiguous legacy 0–1 years and their suggestions. The 009 list fields, hard filters, eligibility and saved fallback retain their behaviour. The signed-out preview returns title and company. |

## 03f-c — live 04f integration and walkthrough (D-080)

| ID | Code | Evidence |
|---|---|---|
| D-077 / 04f | `renderJobPanel` places experience and pay in the 04f detail list | `job-facts.spec.ts` in both themes at 360 and 1280, `panel-interaction.spec.ts` and `profile-view.spec.ts` in the production run |
| D-080.1 / D-080.5 | The intro leads the results column. The detail and divider are viewport-pinned, with an independent scroller and a padded head border. | `owner-walkthrough.spec.ts` alignment and wheel geometry at 1280, 1440 and 1920, scrolled-head captures in both themes |
| D-080.2 | `panel.ts` restores results on close or history navigation | `owner-walkthrough.spec.ts` ×, Escape and browser Back after collapse |
| D-080.3 | Explicit standalone layout is full width with a centred reading column | `owner-walkthrough.spec.ts` actual popup in both themes and signed-out standalone preview |
| D-080.4 | Profile uses the same separator bounds and pointer and keyboard handling. Profile navigation wraps. | `owner-walkthrough.spec.ts` separator assertions and horizontal fit at 360, 1280, 1440 and 1920 |
| Sign-in gate check | `panel-interaction.spec.ts` waits for the sign-in document request | Exact path and `next` are verified without racing the bootstrap |

## 03g — panel feel

- **Behaviour and speed.** `web/src/panel.ts` implements replace-on-close, result-page navigation,
  private speculative reads, the card-first shell and in-place list updates. `render.ts` and `http.ts`
  keep server-rendered links and forms. The production `panel-interaction.spec.ts` exercises request
  counts, pending and loaded heading geometry, browser history, 429, and the no-script list.

- **D-081 slots and layout.** The Jobs workspace uses a list, detail and context slot at the width
  thresholds in UX-SPEC §5a, with separate filter and results collapse, pane resizing, URL restoration,
  keyboard focus, and expandable reading surfaces. `workspace.spec.ts` exercises each action in the model
  at the production Worker boundary. Existing walkthrough specs still run.
- **EX-5 / LJ-3.** Migration 012 and the private job detail publish supported work mode with its provenance.
  `JobsIntegrationTest` and `job-facts.spec.ts` check both present and withheld values.
- **PR-6 / D-081 profile.** The context pane uses the shared profile forms in dialogs, with saved identity,
  section controls, versioned saves and the existing CSRF and unsaved-changes checks.

- **D-081 waiting states.** `waiting.ts` and `styles.ts` provide the delayed, nonce-compatible waiting mark
  and reduced-motion styles. `http.ts` streams slow verified Jobs documents and presents the Google callback
  screen while preserving the API's cookies and validated destination. `waiting.spec.ts` checks the delay,
  no-flash path, static outline, geometry, and sign-in, Jobs, Profile and resume states in the production suite.

## 03h — visual polish (D-082)

- **WE-2 / WE-3 / UX-SPEC §5 and §7.** The desktop filter width, shorter Field labels, local
  typography, squircle enhancement and reduced-motion feedback live in `web/src/styles.ts` and
  `web/src/render.ts`. The home hero and section headings use the updated BRAND §3 typography.
- **PR-6 / D-081.** `web/src/profile.ts` keeps the saved status concise and the version in the
  save protocol. Profile facts use normal-case labels. Job facts retain provenance (D-077).
- **Production evidence.** `polish.spec.ts` covers horizontal fit, rendered typography,
  filter width and label wrapping, keyboard focus, hover and press, and reduced motion.
  Both themes and all four widths are captured by the built Worker. Existing slot, privacy,
  shared-preview, and outage coverage stays in the production runs.
- **03h review follow-up.** The Profile identity starts with its heading. The production polish and
  waiting specs cover the saved and loading headers. The polish matrix also measures the INR pay
  range and its period/basis at two lines across the supported viewport captures.

## 02e-d experience and skills coverage (D-083)

| ID | Status | Code | Tests | Notes |
|---|---|---|---|---|
| CR-7, CR-10, CR-12, CR-16 | implemented | `cmd/naukri247`, `store/reextract.go`, `store/apply.go`, migration 015 | `TestReextractPreviewAndResume`, `TestCrawlRefreshesCoverageFromStoredBody` | Job, skill links and search fields update in one batch transaction. Version zero is the legacy archive default. The dry run can run before migration. |
| EX-0, EX-2, EX-10, EX-19, EX-F5, D-077 | implemented | `jd/sections.go`, `parse/parse.go`, `extract/coverage.go`, `extract/suggest.go` | `TestCoverageExperienceProvenance`, `TestFullDescriptionExperienceContext`, `TestAuditHoldoutYears`, `TestArchivedCoverage`, `TestTitleSeniorityAndSuggestions`, `TestPublishedJobFacts` | Literal numbers retain the numeric marker. Employer early-career cues have separate provenance. Calibrated title bands remain suggestions. Bare level codes with insufficient comparable experience evidence yield no years. |
| EX-F3, EX-F6, EX-15, MA-2, MA-1b | implemented | `extract/coverage.go`, `skills/registry.go`, `profile-catalog.json` | `TestCoverageSeparatesSkillEvidence`, `TestAuditHoldoutSkills`, `TestArchivedCoverage`, `TestClassifierCatalogFrozen`, `ProfileCatalogTest`, API catalog regeneration | Qualified skill names are canonical across jobs and profiles. Ranking weights remain defined by MA-1. |

## 02e-e company-calibrated suggested years (D-084)

| ID | Status | Code | Tests | Notes |
|---|---|---|---|---|
| D-084, CR-7, EX-10 | implemented on task branch | `extract/company_ladder.go`, `store/company_ladder.go`, `crawl/run.go`, `store/apply.go` | `TestCompanyLadderNearestRank`, `TestCompanyLadderCrawlAndReextract`, `TestLate429RetryRechecksRobotsBeforeCrawling` | One snapshot per run. Five numeric minima in a canonical company/title cohort enable the company band. The existing global receipt is the fallback. |
| CR-10, CR-12, CR-16 | implemented on task branch | `cmd/naukri247/main.go`, `store/reextract.go` | `TestCompanyLadderLeaveOneOut`, `TestCompanyLadderCost`, `TestCompanyLadderCrawlAndReextract`, `TestReextractPreviewAndResume` | Read-only leave-one-out report and archive change count. Current-version refresh writes suggestion details only. See [02e-e](reports/02e-e-company-calibrated-years.md). |

## 03i — fresher-friendly jobs (D-084)

- **LJ-1 / EX-19 / MA-5.** Migration `016_published_fresher.sql` appends the flag and whitelisted
  reason to the 012 view. `TestFreshExtractionMigration`, `TestPublishedJobFacts` and
  `ops/verify-api-role.sql` cover migration order, column order, reason projection and grants.
- **LJ-2 / LJ-3 / LJ-9.** `Jobs.query` and `Jobs.list` bind the fresher predicate once for the count and
  cursor queries. The signed-in card mapper includes both fields. `JobsIntegrationTest` covers combined
  filters, invalid input, paging in both directions, detail, and title/company-only preview of a flagged job.
- **LJ-10 / U-11 / U-12 / U-13.** `filter.ts`, `live.ts`, `panel.ts`, `labels.ts` and `render.ts`
  handle the GET toggle, reason labels, and clear action. `facts.test.ts` and `http.test.ts` cover
  known and unknown reasons, saved fallback and URL propagation. `fresher-filter.spec.ts` runs the
  connected feature on the built Worker with browser checks in both themes at 360–1920 CSS px.
  [03i implementation and CI evidence](reports/03i-fresher-filter.md)

## 02d — catalog freshness evidence (2026-12-02)

Source contract only. Evidence: `docs/reports/02d-catalog-freshness.md`.

| ID | Status | Code | Tests | Notes |
|---|---|---|---|---|
| LJ-7 / D-086 | implemented; homepage uses LJ-8 | `crawl.Run`, `catalogRefresh`, `Store.SaveRun`, `Store.Housekeep`, migration `013_catalog_status`, `Jobs.CATALOG_REFRESHED_SQL`, Coverage and outage export | `freshness_test.go` (49%, 50%, 100%, all failed, 304, truncation and scope), `catalog_status_test.go` (retention and role isolation), `JobsIntegrationTest` (mixed history, and coverage `updatedAt` unchanged by activity) | Only unfiltered passes completing at least half of their scheduled boards advance this timestamp. Housekeeping preserves it. The homepage activity line does not read it. |

## 05c — For you

- **PR-5 / SF-1 / SF-2 / MA-6 / U-10.** The profile's saved defaults open the private view in
  `web/src/for-you.ts`. The API remains authoritative for readiness. Private overrides start a fresh
  search and leave the profile version alone. `for-you.spec.ts` covers incomplete and ready profiles,
  filtering and the profile-save reset. 05d adds named and persisted defaults to this view.
- **MA-3 / MA-4 / MA-5 / U-11 / U-13.** Ranked cards use the API bands, compact reasons, suggestion
  provenance and the 016 fresher reason. `web/src/panel.ts` uses the same detail, slots and pager.
  `for-you.spec.ts` covers the selected reasons, pager and responsive captures in both themes.
- **MA-7 / MA-9.** The browser appends with the same filters and `next`, surfaces arrivals and the
  candidate cap, and offers refresh when the cursor expires. `for-you.spec.ts` uses the CI API clock
  for expiry and verifies stable append order. The API integration tests cover the actual candidate cap
  and arrival detection. Release-environment latency evidence is pending.
- **MA-8 / WE-1 / SE-1.** `accounts.ts` forwards the same-origin POST without URL parameters or caching.
  `accounts.test.ts` covers forwarding, origin, method, query and body limits. `for-you.spec.ts` covers
  account switching, sign-out and the tab-only ranked state. Outages offer an in-page retry and All jobs.
  [05c report and release order](reports/05c-for-you.md)

## 05d — Search preferences

- **SF-1 / SF-2 / SF-3 / AU-10.** `V005__search_preferences.sql` and `SearchPreferences` store one default
  and up to five named records per session owner, with unique folded names and optimistic versions.
  `MatchingJobsIntegrationTest` checks account isolation, concurrent admission, stale writes, profile
  independence and cascade deletion. `for-you.spec.ts` checks default persistence, reset, create, switch,
  rename, delete and the limit.
- **SF-4 / SF-5 / SF-6 / MA-6 / MA-7 / U-10 / U-11.** `search-preferences.ts` shows editable summary lines,
  a picker and removable chips. It uses the existing matching filter rules. Connected Playwright checks
  chip removal from the first page, layout, the picker, reset confirmation and both themes at 360 and 1440 CSS px.
- **MA-4 / U-13 / SE-1.** `Matching` formats equal experience as one value and ranges with an en dash.
  `for-you.ts` anchors the match pill in the header. API and Worker tests cover CSRF, no-store, request caps,
  rate limits and the forwarding allowlist. `for-you.spec.ts` checks URL and browser-storage privacy.
  [05d report and release order](reports/05d-search-preferences.md)

## 05e — For you polish

- **MA-3 / MA-6 / MA-7.** `MatchingFilters` validates the sort and includes it in the search digest.
  `MatchingJobs` sorts within bands by percentage for Best match and retains listing recency and job ID
  for ties. Newest keeps the previous within-band order. `MatchingJobsIntegrationTest` covers both
  orders, same-band score differences, stable ties, pagination and a cursor submitted with the wrong sort.
- **SF-2 / SF-3 / SE-1.** V005 search documents store the order for the default and named searches.
  The browser sends the sort in the private matching body on every page. API and connected
  `for-you.spec.ts` checks cover invalid values, saved sort, switching and the browser privacy boundary.
- **U-10 / U-11 / U-13.** `search-preferences.ts` renders one compact filter-chip summary and the
  on-demand editor. `panel.ts` preserves the detail pager and the All jobs rail. Connected Playwright
  captures Best match, Newest and the editor in both themes at 360 and 1440 CSS px and checks the
  layout at 1920 CSS px. [05e report and joint release order](reports/05e-for-you-polish.md)

## 02c-1-lite — Keka and Zoho Recruit preparation (2026-12-01, D-067)

Source preparation only. Carried forward from paused `6e7db8a` onto `7ae00af`. No live board requests, no database writes, no seed promotion, no Darwinbox or Freshteam connector. A green crawler run does not increase coverage.

| ID | Status | Code | Tests | Notes |
|---|---|---|---|---|
| CR-1 | prepared; not live-verified | `platform/keka`, `platform/zohorecruit`, `010_platforms_keka_zoho.sql` | `keka_test.go`, `zohorecruit_test.go`, `crawl/india_hr_test.go`, `platform/inventory_test.go` | Public careers routes only. Keka list is one JSON array. Zoho list is the jobs hidden input on `/jobs/{portal}`. An empty list needs a jobs-section marker; a title is optional. Malformed portal JSON or an unrecognized Publish value fails the board. `/recruit/v2` is not called. |
| CR-2 | prepared; shared client | connectors call `MinimumHostDelay` of 1s; honest UA; robots before the list | connector robots, 403 and 429 tests; existing `httpclient` RFC 9309 tests | 429/503 stay failures (`ErrRetriesExhausted`), never an empty board. Reserved Keka product hosts are rejected before a request. |
| CR-3 | prepared | `If-None-Match` on the single list response | `TestFetchUsesPublicListAnd304`, `TestFetchPortalPathAnd304` | No paging. A list over 5,000 jobs is `Truncated`. |
| CR-5 / CR-6 | unchanged filters | both connectors enter `crawl.finish` | `TestIndiaHRConnectorsPipeline` | Fixture witness only. Not a coverage count. |
| CR-7 | prepared | `parse.StructuredExperience`; source field wins over the description | `structured_test.go`, `structured_exp_test.go` | "1 year 6 months" and "1 year and 6 months" are 18 months. A mixed-unit range or "or" falls back to the description. Unstructured text such as "Experienced" still uses the description rules. |
| CR-8 / CR-9 | prepared; store behaviour unchanged | `010` admits the two platforms; `apply.go` still skips misses when truncated or failed | `india_hr_store_test.go`; `TestFreshExtractionMigration` keeps `009` then `010` and `security_barrier` | 009's view, indexes and grant are not rewritten. |
| CR-11 | not promoted | `data/02c-1-lite/candidates.csv` (299 Keka + 410 Zoho rows) | `TestPreparedCandidateInventory` | Offline dedupe of the saved Common Crawl files. Portal names are whole decoded path segments. `seed_boards.csv` is unchanged. |
| CR-12 | names accepted by `crawl --platform` | `cmd/naukri247` | connector wiring in `crawl/run.go` | `seeds verify` was not run. The 2026-12-02 dispatch stopped before any live request: Mudit was unreachable. Resume from `docs/reports/02c-1-lite-coverage-dispatch.md`. |
| CR-13 / CR-14 | out of scope | — | — | No schedule, no Mudit access, no crawl. |
| DM-1 | `010` ordered after `009` | `migrations/009_published_jobs.sql`, `010_platforms_keka_zoho.sql`, `migrate.go` filename sort | fresh and upgrade migration tests | Versions `001,002,003,006,007,009,010`. Paused platforms stay out of the check. |

## 02c-1-lite coverage dispatch (2026-12-02, D-067)

The frozen 709-row file was recounted offline and matches the audited inventory. No board was requested, `data/seed_boards.csv` is unchanged at this dispatch checkpoint, and the live feed baseline is still the 2026-11-06 scheduled-crawl row in the orchestration coverage log (136 companies, 138 boards, 4,584 open jobs). That baseline was not re-read from Azure.

## 02c-2 — Keka and Zoho Recruit activation (2026-12-03, D-082)

| ID | Code and evidence |
|---|---|
| CR-1 / DM-1 / LJ-1 | Migration `010_platforms_keka_zoho.sql` admits Keka and Zoho alongside the existing platforms. `TestFreshExtractionMigration`, `TestUpgradeFrom003PreservesRows` and `TestMigrationFillsPlatformGapAfter016` cover versions 009–016, including late application of 010 and the existing publication view. |
| CR-2 / CR-12 / CR-13 | `httpclient/transport.go` and `robots_cache.go` give each family one in-flight request, a 1 s minimum start gap, origin-specific persistent robots policies and shared Retry-After. `TestIndiaHRFamiliesPaceEveryHopThroughBodyClose`, `TestIndiaHRRetryAfterIsSharedOnlyWithinFamily`, `TestRobotsCacheReuseAndExpiry` and `TestWorkdayRotation` cover those paths and queues. The 4 h 45 min deadline continues to report unfinished boards. |
| CR-5–CR-9 / CR-16 | `TestIndiaHRBoardsPublishAndKeepJobsOnEmptyOrInvalidPortal` checks full crawls with fixture responses and PostgreSQL. It checks company, city, domain, employer experience, and apply link from `jobs.published_jobs`, and stable sources through repeats and empty or invalid responses. `TestKekaAndZohoBoardsDedupAndExpire` covers cross-source dedup and the existing successful-miss lifecycle. `TestStructuredExperienceWinsOverDescription` checks API precedence and re-extraction from stored facts. |
| CR-11 | `TestVerifiedKekaAndZohoSeedsMatchCheckpoint` checks the 197 scheduled rows against the 709-row checkpoint, including the 198 eligible rows before domain deduplication. |
| LJ-7 | The qualifying ratio still uses complete successes and 304s over all scheduled boards. The [activation report](reports/02c-2-keka-zoho-activation.md) records the wider denominator, estimates, and first scheduled-crawl checks. |

## 02f-b — family pacing and late 429 recovery (2026-12-03)

- **CR-2 / CR-13.** All three family gates apply at least 2 s between starts. Family 429s set a
  minimum 15 s shared cooldown and defer the board to one bounded late pass. The late pass
  rechecks rate-limited robots origins before requesting jobs. `TestWorkdayFamilyCompletesRequestsBelowFakeEdgeRate`
  and `TestFamily429WithoutRetryAfterDefersInsteadOfRetryingInline` cover the HTTP behaviour.
- **CR-9 / CR-12 / LJ-7.** `TestLate429RetryHonorsRetryAfterForUnchallengedJobs`,
  `TestLate429RetrySkipsWhenRetryAfterExceedsRemainingBudget` and
  `TestDetail429LateRetryDoesNotDuplicateDiagnosticRows` cover safe recovery, deadline handling
  and single-count board outcomes. The [02f-b report](reports/02c-2-keka-zoho-activation.md#02f-b--workday-rate-limits)
  records the workday receipt comparison, timing and capacity estimate.

## 04g — Account settings and self-service deletion

- **AU-2 / AU-4.** `AccountSettings` uses `Passwords` and the signup TOTP QR, factor consumption and recovery hashing
  routines. Integration tests cover Google-only password setup, current-password verification, staleness, session
  revocation, enrollment acknowledgement, replay, recovery rotation and disable. Enrollment needs a fresh
  `two_step_on` email grant at setup, confirmation and finish. Finish consumes it atomically.
- **AU-5 / AU-6 / AU-7 / AU-8.** `AccountStepUp`, `EmailCodes`, `AuthLimits` and `Security` enforce
  session and purpose binding, shared send limits, expiry, rate limits, exact Origin and CSRF.
  The API rejects email proof and send requests with `factor_required` while two-step is on. Integration tests
  cover matching email codes, session and purpose binding for enrollment, grant expiry at confirm/finish, and
  successful factor proof. Connected browser tests cover step-up before QR display, authenticator-only step-up
  after enrollment, and the signed-out confirmation. The deletion test also proves recent IP-only quota survives erasure.
- **AU-10 / RL-5 / SE-3 / SE-4 / BK-2.** The deletion transaction removes account rows, releases the username
  and retains only the object keys and scheduling timestamps needed for R2 retry and alerting. The privacy notice
  explains in-app deletion, the email fallback and the retention of encrypted backups. Release procedure, CI evidence
  and the throwaway-account smoke plan are in [the 04g report](reports/04g-account-settings.md).

## 02b-lite bounded board coverage (D-067)

- **CR-1 / CR-2.** `crawler/cmd/naukri247-discover` and `crawler/tools/coverage-02b-*` cover the latest two Common Crawl archives and permitted signed-out link sources. The source register records robots and terms. Workday and unsupported ATS identities are counted without verification requests. SmartRecruiters reaches the verifier's robots gate. `TestCDXLines`, `TestOutboundLinks` and `TestBoardIdentity` cover discovery parsing.

- **CR-5 / CR-6 / CR-7 / CR-12.** `seeds verify --count-tech` uses the existing India and tech filters and employment-type parser. `--checkpoint` records each finished board for resume. `TestVerifyRequiresTechWitnessAndReportsFailures` covers ordinary witness mode and `TestVerifyCountsAllIndiaTechJobTypes` checks full counts and request accounting.
- **CR-11 / CR-13.** `TestCompanyIdentity` covers shared ATS hosts, cross-system aliases and employer domains. Promotion consults the current seed list and the deadline budget. The verification runner checks for scheduled crawler processes and pauses at schedule boundaries. [02b-lite run and receipts](reports/02b-lite.md)

## 02f-c Workday challenge handling and daily cohorts

- **CR-3 / CR-4 / CR-10.** Workday lists come before details. `workday.go` hashes stable list metadata. Migration 017 stores signatures for kept sources and for postings filtered out after reading the detail. `TestWorkdayWarmCrawlOnlyFetchesChangedDetails` and `TestWorkdayWarmCrawlReusesDetailExclusions` cover cold and warm request counts. `TestWorkdayListSignaturePersistsIndependentlyOfJobContent` covers both paths through the PostgreSQL applier. [02f-c evidence](reports/02f-c-curl-workday.md)

## 02f-d — source confirmation and public crawler policy (D-088, D-089, D-091)

- **CR-17 / DM-1.** Migration 018 adds board and source confirmation times. The crawler stamps
  complete 200 and 304 passes in the board transaction. `TestLastCheckedTracksCompletePassesAndNewestSource`
  covers deduplication, incomplete and failed passes, age, and republication. `TestReportConfirmations` uses
  scheduled receipts with and without platform names, ambiguous failure keys, active rosters, and companion
  logs. `TestLastCheckedBackfillIsReadOnlyThenPreservesLiveEvidence` checks dry-run, the epoch fallback,
  and repeat execution after a live confirmation on CI PostgreSQL.
  `TestMigration018ActivatesOnlyAfterCommittedBackfill` upgrades a populated 017 database and checks
  identical browse and matching results through migration, dry-run, and an injected final-write failure.
  A successful backfill enables the age rule and keeps 2/4-day jobs while hiding the 8-day and unknown rows.
  `JobsIntegrationTest` also checks list, detail, preview and totals with the marker absent.
- **LJ-11 / LJ-2 / LJ-3 / LJ-9 / MA-6.** The private and public publication views share the IST cutoff.
  `JobsIntegrationTest` checks 2/4/8-day fixtures across search totals, facts, shared links, stats
  and reappearance. Browser tests in `last-checked.spec.ts` and `for-you.spec.ts` cover both job lists,
  job detail and the shared-link state. `last-checked.test.ts` checks aging over IST midnight and saved data.
- **CR-2 / WE-5 / U-18.** Public `/bot` uses the app shell and footer. Crawler config caps the rate at
  one request per second per host. Browser tests exercise both themes and the opt-out text, with overflow
  checks at 360, 1440 and 1920 CSS px. The [02f-d report](reports/02f-d-last-checked.md) has the rollout
  commands and CI evidence.

## 02c-3 Freshteam preparation and Darwinbox source review (D-093)

- **CR-1 / CR-2 / CR-3 / CR-5 / CR-9.** `platform/freshteam` reads signed-out lists and same-tenant
  JobPosting details. `TestPublicListDetailAndPagination` covers the default template, closed scope,
  pagination and the cap. `TestFreshteamStopsAtChallengesAndRefusals` and `TestFreshteamRejectsSignInRobots`
  exercise stop responses. `TestFreshteamFetchesOnlyNewOrChangedIndiaDetails` covers India triage and
  signature reuse through the crawler entry point. Migration 021 admits Freshteam and the existing
  fresh-install and upgrade tests check the publication view. Darwinbox has no connector because its
  surveyed robots URL served a sign-in handoff.
- **CR-11 / CR-12 / CR-13.** `naukri247-discover career-leads` reuses the Common Crawl identity parser.
  `TestCareerLeadsReusesArchiveAndSeedIdentities` covers capture provenance, seed exclusions and URL
  scrubbing. D-094 authorizes the Freshteam-only promotion. `TestFreshteamDepartmentCanContainSeveralJobs`
  covers the grouped-list structure found live. The detail fixture covers canonical URLs with encoded
  job titles while preserving the linked apply URL. The [D-094 live receipts](../data/research/02c-3/d094-live.jsonl)
  cover 201 tenant checks and a final cold pass for all 12 promotions. The roster is 537 active boards
  and the forecast is 15,993 s against 17,100 s. [Task report](reports/02c-3-darwinbox-freshteam.md)

## 03b — public coverage (D-060, D-093)

- **LJ-12 / DM-1 / RL-4.** Migration 022 and `PublishCoverageRoster` publish the active seed roster.
  `TestCoverageRosterFollowsTheConfiguredSeeds` counts the active boards in the configured CSV and
  checks inactive exclusion, roster replacement and historical board retention. `ops/verify-api-role.sql` checks the
  read-only view grant and isolation from underlying jobs tables.
- **LJ-12 / D-045.** `CoverageController` reads the published job, coverage and freshness views.
  `publicCoverageMatchesPublishedJobsAndIncludesOnlyTheActiveRoster` checks aggregate counts, the
  paused/expired fixtures, the company/system-only directory and identical results for missing,
  forged and valid session cookies. `GatewaySecurityTest` covers the origin key.
- **U-19 / WE-1 / WE-5.** The Worker renders `/coverage` with the shared footer and an A–Z company
  search. `coverage.test.ts` checks the cookie-free upstream request, cache TTL, public projection,
  and the IST day boundary. `coverage.spec.ts` checks live navigation, search, API-down rendering
  and layout at 360, 701, 1440 and 1920 CSS px. [Task report](reports/03b-coverage-page.md)

## 02f-h Own career sites under the D-096 terms exception

- **CR-1 / CR-3 / CR-5.** Phenom supports the public global locale and a signed-out embedded
  detail when the page omits JobPosting. It requires the matching posting and requisition and
  checks the publisher's open, external and end-date fields. The Radancy reader uses the existing
  JSON-LD platform, follows only links to the next India country page, and validates detail identity
  and location. `TestPublicEmbeddedDetailRequiresMatchingOpenExternalJob` and
  `TestRadancyReadsIndiaPagesAndOnlyFetchesNewOrChangedDetails` cover those paths and unchanged,
  changed and non-India postings.
- **CR-2 / CR-8 / CR-11.** Both readers use the same career HTTP guard.
  `TestRadancyReconfirmsPausedWorkdayJobsWithoutDuplicates` joins replacement postings to existing
  jobs by requisition and normalized apply URL. The seed uses each existing display name and
  domain and records D-096 and the terms URL. The company display-name and paused Workday guards
  run in crawler CI. SPEC §4 records the one-line opt-out and crawler update.
- **CR-12 / CR-13 / LJ-12.** [Live board receipts](../data/research/02f-h/live.csv) record bounded
  JSONL crawls and [scheduled receipts](../data/research/02f-h/scheduled.csv) preserve the baseline
  read from the server. `TestCoverageRosterFollowsTheConfiguredSeeds` derives the count from the
  seed and checks removal of an opted-out board. [Task report](reports/02f-h-terms-exception-boards.md)

### 02f-h audit follow-up and D-098

- **CR-11 / CR-12 / CR-17.** Phenom receipts expose the declared list size in `BoardEffort.ListedTotal`.
  The historical qualification audit required at least 95% of the declared India list and HTTP 200 on list requests.
  Detail-level 404 and 410 responses count as closed postings for qualification. Thermo Fisher's
  receipt covers this exception.
  `TestPartialPhenomConfirmsOnlyObservedSources` shows that the retained sources become visible
  while the board's last complete check and unseen misses stay intact.
- **CR-1 / CR-2 / CR-3 / CR-8.** The Paradox reader keeps the India facet through public HTML
  pagination and uses the existing JobPosting and requisition pipeline.
  `TestParadoxPreservesIndiaAcrossPagesAndOnlyReadsChangedDetails` covers the India filter, detail
  identity and warm signatures. `TestParadoxListRetriesATransient500Only` covers ordinary retry
  and the stop responses. [Scoped follow-up receipts](../data/research/02f-h/followup-live.csv)
- **CR-2 / CR-3 / CR-12 / CR-13.** Eightfold requests share a platform-scoped gate, including
  robots, redirects and custom domains. `TestEightfoldPacesCustomDomainsAndRobotsRedirectsTogether`
  covers gap and in-flight limits. `TestEightfoldRefusalStopsHostAndHonorsFamilyRetryAfter` covers
  403, 429, challenge handling and the report headers. `TestEightfoldScheduledCompaniesSpreadAcrossSlots`
  and `TestEightfoldFetchesOnlyNewOrChangedIndiaDetails` cover cohort assignment and warm details.
  [Task report](reports/02f-h-terms-exception-boards.md#2026-12-05-audit-follow-up)

## 02f-i Workday challenge stop and capacity review

- **CR-2 / CR-12.** `TestWorkdayChallengeStopsFamilyOnly` covers a challenge on the first robots
  response, a later list POST, an HTML detail response with HTTP 200 and a robots redirect. The fixture
  verifies that requests to other Workday tenants stop and other platforms can continue.
- **CR-8 / CR-11 / CR-13.** The 52 Workday seeds remain paused. Adobe's Phenom board and Citi's Radancy
  board remain active on their existing company domains. The report records the offline cohort model
  and the scope of deduplication verification. Workday reactivation and fresh live measurements are
  pending. [Task report](reports/02f-i-curl-workday.md)

## 02f-i-b curl for Workday and the 14-day Workday window (D-100)

- **CR-2.** `httpclient/curl.go` sends every Workday hop through the system curl program (no shell, argument
  list, `-q`, `--http1.1`, `--noproxy '*'`, no `-L`, no cookies, no `--compressed`, minimal environment). Other platforms
  stay on the Go transport. `TestOnlyWorkdayHopsUseTheCurlWire` and `TestNewSendsWorkdayThroughCurlAndOthersThroughGo`
  cover dispatch. `TestMissingOrImpersonatingCurlFailsClosed` and `TestMissingCurlIsReportedAndBlocksTheBoard` cover
  fail-closed behaviour (`curl_unavailable`). Real-curl tests against local servers cover headers, POST body, gzip, cookies,
  `.curlrc`/proxy isolation, 304, size caps, same-host redirects, 429 + Retry-After, `cf-mitigated`, timeout and
  connection failure. `TestCurlArgumentsStayHonestAndLiteral` checks the argument list. The family stop and pacing tests run on the
  Workday wire through `fakeWires`.
- **LJ-11 / UX Last checked.** Migration 023 gives Workday sources 14 IST days and other systems 7.
  `TestWorkdaySourcesStayVisibleFourteenDays` checks 6/7/8/13/14/15 days for both and a mixed-source job.
  `last-checked.test.ts` checks the note through day 14.
- **WE-5 / U-18 / U-19.** `/bot` and `/coverage` copy per D-100. `last-checked.spec.ts` and `coverage.spec.ts` assert it.
- **CR-8 / CR-13.** Live probe (`data/research/02f-i/`): 3 robots and 3 full Workday boards over curl, 324 requests,
  all HTTP 200, `challenged=0`, 118 India tech postings, 702 s. The 52 Workday seeds are active again.
  `TestOwnCareerSitesMatchPausedWorkdaySurvey` checks that. [Task report](reports/02f-i-curl-workday.md#02f-i-b-curl-for-workday-claude-implementor-d-100)

## 06 — Application tracker (D-093)

- **TR-1 / U-13.** `TrackerController`, `Tracker`, Jobs Browse and matching queries, and the job panel.
  HTTP integration exercises visibility and Undo per account. `tracker.spec.ts` checks optimistic rollback,
  reload persistence and Undo in Browse and For you. The signed-out route returns through sign-in.
- **TR-2 / TR-3 / U-15.** `V007` and `V008`, `Tracker`, `TrackerController` and the private editor.
  `AccountIntegrationTest` verifies migration and legacy-row reads, dated status changes, corrections,
  unchanged recording timestamps, display order, ISO/date bounds, stale edits and ownership.
  `tracker.spec.ts` backdates Rejected, corrects Rejected and Applied in place, checks status hints and
  verifies the Applied fallback and local-day defaults west of UTC. The API workflow tests the production
  Worker against the fixture API and keeps the tracker screenshots at 360 and 1440 CSS px.
  [06-c report](reports/06-c-tracker-applied-date.md) · [06-d report](reports/06-d-tracker-status-dates.md)
- **TR-4.** Crawler migration `024`, the API snapshot at entry creation, and `Tracker.clean`.
  `trackerKeepsTheSnapshotUntilSixCalendarMonthsFromActualDeletion` deletes the source row with the
  crawler role, reads the snapshot through the API and checks the expiry boundary, history cleanup and
  seven-month marker pruning with a delayed sweep.
- **TR-5 / U-15 / D-105.** `Tracker` computes eligibility from the newest displayed status date and
  persists dismissal on the application. The HTTP and connected browser tests cover the 29/30-day
  boundary, dismissal across reads, resetting after a correction, and recording No reply.
- **U-14 / D-081.** `panel.ts`, `tracker.ts` and the existing profile slot. Browser tests check panel swaps,
  focus restoration, retry, responsive widths and captures. `tracker.test.ts` covers status grouping,
  link handling and Worker request guards.
- **AU-7 / AU-10.** Session and CSRF checks match profile. The existing 04g deletion test seeds and verifies
  application rows with snapshots, status history and hidden jobs. The API role check permits only the
  public closure projection and the seven-month pruning function, and verifies the underlying jobs
  tables remain isolated. The tracker HTTP integration asserts no browser cookie renewal. The original
  private-jobs and shared-preview browser scenarios cover expiry, revocation and signed-out navigation.

See [the task report](reports/06-application-tracker.md) for the CI and evidence links.

## 02f-j — Web Bot Auth (D-104)

- **CR-2 / CR-12.** `crawler/internal/httpclient/webbotauth.go` and the per-hop transport sign accepted requests on both wires.
  `webbotauth_test.go` covers RFC 9421 base bytes, RFC 8037 thumbprint, signature verification, changed authority,
  private key loading, signed robots redirects and POST bodies, signed Go connection reuse, and curl argument isolation. The crawl summary reports
  signing state. Public-key and fixed-endpoint probe commands are in `crawler/cmd/naukri247/webbotauth.go`.
- **WE-5 / U-18.** `web/src/web-bot-auth.ts` serves the signed public JWK directory. `web-bot-auth.test.ts` verifies
  the proof and digest using an independent verifier, including a workerd run, and tests quiet 404s.
  `web/browser/last-checked.spec.ts` covers the identity copy and directory link in both themes.
- **RL / owner-only Worker release.** `release-worker.yml` and `approved-release.ts` pass the optional Web Bot Auth
  key through the private binding file. `approved-release.test.ts` checks file mode, cleanup, fixture value,
  and the owner gate. See the [task report](reports/02f-j-web-bot-auth.md) for CI, live probe, and BotBase steps.

## AS — Admin suite wave 1 (API core)

- **AS-1.** `AdminGuard` opens a separate `__Host-n247_admin` session (hash only, Path=`/`, Secure, HttpOnly, SameSite=Strict, no Domain) after TOTP, or an owner backup code.
  Idle is 15 minutes and the absolute life is 8 hours. The admin session dies with its regular session, on
  logout, revocation, password reset and account erasure. Step-up is a five-minute TOTP window.
  Five bad unlocks lock the account for 15 minutes. The owner gets ten single-use backup codes, shown once.
  Writes require `X-Naukri247-Admin: 1`. `GET /api/admin/overview` keeps the AD-1 payload and now also
  requires admin mode plus `dashboard.read`.
- **AS-2.** `AdminPermissions` defines support, privacy, catalog and crawl_ops. `AdminGuard.authorize` is the
  one guard. Lookup masks email. Support actions cannot target staff or the owner, and nobody can change
  their own grant.
- **AS-3.** `AdminAudit` writes the success event in the caller's transaction. Denied and failed attempts
  commit on their own. State-changing routes require a reason of 10–500 characters. `GET /api/admin/audit`
  is filtered and cursor-paged. CSV export requires step-up. The audit table is append-only.
- **AS-4.** `AdminSuite` invites staff by email through `EmailSender`, changes roles and removes staff while
  revoking their admin sessions. Approvals store the payload and its SHA-256, run a registered executor, and
  expire after 7 days. `privacy_request` and `announcement` executors are registered. `digest_scheduled`
  pause is enforced by `AlertPublisher`. Feature settings are the allowlisted keys in `AdminFlags`.
- **AS-5.** Masked lookup, email delivery events (no address and no body), resend verification, ordinary
  session revocation, suspend and restore, pilot invites, and privacy export/erasure. Export and erasure
  run only through `AccountSettings.exportAccount` and `eraseAccount`, after owner approval and step-up.
  Signup calls the pilot gate only while `pilot.invite_only_signup` is on.
- **AS-8 / AS-9.** Wave-1 routes live in `AdminApi` and `AdminController`. Public routes are
  `GET /api/announcements/active` and `POST /api/jobs/{id}/report`. Tables are migration
  `031_admin_core.sql`. The API role gets INSERT and SELECT only on `admin_audit_events`. The crawler role
  gets SELECT on `admin_controls`. Catalog and crawl routes are in the admin-suite-ops-api section above.
- **Tests.** `AdminSuiteIntegrationTest` covers the permission matrix, audit rollback, idle and absolute
  timeouts, revocation, step-up, unlock lockout, suspension, masking, a personal-data response scan,
  announcement publish, privacy export, the pilot gate, digest pause and the activity flag.
  `AdminOverviewIntegrationTest` and `UsageActivityIntegrationTest` open an admin session before the
  unchanged overview payload. See [the task report](reports/admin-suite-core.md).

## AS-10 — Owner profile view (`D-168`, `admin-profiles`)

- **Permission & switch.** `AdminPermissions.OWNER_ONLY` adds `"profiles.read"` (not grantable to staff roles);
  `AdminFlags` adds `"owner_profile_view"` (default `false`), toggled in Feature settings with step-up and reason
  and returning `409 profile_view_off` on profile endpoints while off. No DB migration added.
- **API routes & data boundary.** `AdminProfiles` (`GET /api/admin/profiles?q=&cursor=`,
  `GET /api/admin/profiles/{accountId}?reason=`) excludes owner and staff (`jobs.admin_grants`) accounts, pages
  newest-first at 25/page, masks emails on list rows (`AdminPermissions.maskEmail`), searches username/name/skills
  (`>= 2` chars), enforces `support` / `safety` / `matching` / `other:<10-200 chars>` reasons on detail views,
  shows full contact details and whitelisted saved profile sections with section update days, never returns résumés,
  tracker rows, saved searches, For you filters, matches, activity, sessions, or two-step data, and audits
  `profiles.list` (`qLength`, `pageSize`) and `profiles.view` (`targetId`, `reason`).
- **UI & privacy notice.** `web/src/admin-suite.ts` / `admin-script.ts` / `styles.ts` add the owner-only
  `"User profiles"` section (`profiles`), `"Owner profile view"` switch, off-state card, masked list, AU-2 reason
  prompt, and read-only detail view; `web/src/render.ts` updates `/privacy` to the `AS-10` owner profile view
  wording (`Updated 2026-12-11`) while preserving the tracker sentence.
- **Tests & gallery.** `AdminSuiteIntegrationTest.ownerProfileViewEnforcesSwitchMaskingReasonBoundaryAndAudit`,
  `web/src/admin-suite.test.ts`, `web/src/profile.test.ts`, `web/browser/privacy.spec.ts`, `CiServer.java`, and
  `web/browser/admin-gallery.spec.ts` (`profiles-off`, `profiles`, `profiles-reason`, `profiles-detail`,
  `profiles-no-permission` across dark/light and 1440/390; plus `AU-7`/mobile follow-up in `admin-icons.md`:
  `Joined`/`Profile` stacked `.adm-cell-label`s, `.adm-skill-chip` contrast on `--surface-2`, and `<1024 px`
  scroll-into-view + `#pf-reason-kind` focus in `web/src/admin-script.ts`). See [the task report](reports/admin-profiles.md)
  and [the icons report](reports/admin-icons.md).

## D-173 — 2026-12-12 landing and account screens
- U-1 — web/src/landing.ts, render.ts, stats.ts, styles.ts and http.ts. Landing, performance, walkthrough, stats-home, polish and theme-palette browser specs cover both layouts, catalog fallback, privacy and motion.
- U-3–U-6 — web/src/accounts.ts and styles.ts, with the existing profile upload target in profile.ts. Accounts, account-unavailable, privacy, profile and resume browser specs retain D-044 transitions. landing-v2-gallery.spec.ts exercises visual states in both themes with synthetic responses. See [report](reports/landing-v2.md).
- D-173 follow-up — landing.spec.ts checks real drag followed by Enter, touch and mouse return paths. username-feedback.spec.ts covers late responses, clearing, suggestions and rejected retries. The CI gallery adds account feedback and all hero theme, width and motion combinations.
- U-1 footer follow-up (2026-12-13) — landing.spec.ts verifies the four retained links, notice navigation, disclaimer and absence of placeholder Terms. D-174 owns the future Terms page and link.

## D-174 — 2026-12-13 Terms, privacy and consent

- **U-21 / UX §9b** — `web/src/legal.ts`, `render.ts`, `styles.ts`, `accounts.ts` and `http.ts` serve public legal pages, footer links and the shared affirmative checkbox. Authenticated sessions awaiting acceptance go through `/accept` before onboarding or private pages. D-176's temporary four-link assertion is superseded by the five destinations in `landing.spec.ts`.
- **SE-3** — V012, Consent, AccountController, AuthFlows, Accounts and Security bind server dates and time to the pending signup, insert with account creation, restrict pending sessions and record reacceptance once per account and Terms version. Account deletion cascades. No consent history endpoint. Optional preferences remain separate.
- **Evidence** — AccountIntegrationTest, legal.test.ts, http.test.ts, profile.test.ts and the legal, landing, privacy and connected accounts browser specs. See [legal-pages.md](reports/legal-pages.md) for CI and the image review.
- **U-21 × admin AU-4 (staff invite return)** — `web/src/accounts.ts` captures an AU-4-valid fragment for the validated `/admin/invite` destination before Terms clears the URL. The form keeps it through a failed save, clears it on sign-out and returns it only as a fragment for the existing invite handler. `http.test.ts` covers the redirect destination. `terms-invite.spec.ts` exercises pickup, retry, sign-out, paste fallback, invalid fragments, a different destination and checks for accidental disclosure.

## D-180 · experience levels and typing

| Requirements | Implementation | Verification |
| --- | --- | --- |
| MA-5, LJ-2, LJ-3 | 037 appends the tier to both published views. Jobs binds the same selection to totals and pages and returns the tier. | TestPublishedJobFacts, JobsIntegrationTest |
| SF-4, For you | MatchingFilters, SearchPreferences, MatchingJobsRead and Matching preserve legacy reads and use tier-aware experience passes. | MatchingTest, MatchingJobsIntegrationTest |
| LJ-10, UX 03i and in-place refresh | filter.ts, live.ts, render.ts, for-you.ts, search-preferences.ts, panel.ts and landing.ts | facts.test.ts, http.test.ts, fresher-filter.spec.ts and for-you.spec.ts. [Report and gallery](reports/fresher-tiers.md) |

### D-180 · 03i release polish

LJ-10 and UX 03i use desktop rows and a phone strip in `styles.ts`, a shared ≤1 yr ceiling in `render.ts` and `for-you.ts`, and month-aware detail copy in `labels.ts`. `facts.test.ts` checks the 12-month boundary. `fresher-filter.spec.ts` checks the layout and captures the [gallery](reports/fresher-tiers.md#release-polish-after-the-9d53174-audit).

### D-180 · rules recheck

- **CR-3 / CR-5 / CR-6.** Migration 038, `filter.RulesVersion`, `crawl/run.go` and `store.touchBoard` gate ETag reuse on a complete apply. See [rules recheck](reports/rules-recheck.md), `TestStoredLocationRecheckedOnListing` and `TestLastCheckedTracksCompletePassesAndNewestSource`.

- **CR-5 / CR-6 (D-169, D-180).** `filter.DecidePosting`, `ClassifyListing`, `occupations.go`
  and `store.classifyStored` cover title worksites, business duties, courses and legacy previews.
  Rules version 2 requests a fresh list. See `TestSpotRelevance`, `TestTitleWorksite`,
  `TestOccupationDutyBoundary`, `TestPreviewLegacyTitleEvidence` and the
  [reviewed sample report](reports/nontech-titles.md).

- **CR-5 / CR-3 (D-180, rules v3).** `filter.ConfirmedWorksite` requires a matching employee
  worksite before overriding an Indian feed city. `crawl.confirmedWorksite` and `store.classifyStored`
  cover current bodies, rechecks, technical witnesses, previews and hold plans.
  `TestWorksiteHybridTitle` in filter, crawl and store protects a title-only hybrid option
  while retaining the foreign exclusion for Hybrid Cloud roles with matching evidence.
  `TestWorksiteJobLocation` in filter and store covers a matching employee job location
  with three Indian feed cities and no foreign feed country. See
  `TestMixedWorksite`, `TestWorksiteAlternatives`, `TestWorkableMixedWorksiteRecheck`,
  `TestWorksiteRefreshUnchangedList`, `TestWorksiteRemoteDetailProtectsIndia` and
  `TestMixedWorksitePreviewAndPlan` in the [worksite report](reports/nontech-worksite-fix.md).

- **CR-5 / CR-6 (D-169, D-180, rules v4).** `filter/implementation.go`, `relevance.go`
  and `tech.go` separate prospecting, procedural quality and routine platform use from
  engineering, analytics and enterprise configuration. `TestConflictingDepartmentReachesDetail`
  follows an India listing through detail. `TestStoredDutyDecisions` checks listing,
  joined department/team, full classification and compressed-body preview.
  `TestAmbiguousDuties` and `TestImplementationRequiresRoleEvidence` cover sparse,
  conflicting and boilerplate evidence. `TestSpotRelevance` logs per-row visibility.
  See the [duty review](reports/nontech-duties.md) for transitions, benchmark results,
  hardware ambiguity and read-only review instructions. Worksite and hidden unsure
  publication safeguards are unchanged.

- **CR-5 / CR-6 follow-up (rules v4 unchanged).** After independent preview,
  `filter/tech.go` uses the `1a93aa6` signal and corroboration functions again.
  `filter/implementation.go` and `filter/relevance.go` distinguish lifecycle design
  and configuration, interface validation, enterprise rollouts and dashboard creation
  from routine use and procedural QA. `TestConflictingDepartmentReachesDetail` covers
  Core Operations Technology. `TestStoredDutyDecisions` checks paired listings,
  full JD and gzip preview, including separate analytics duties and required tools.
  `TestStoredImplementationWorksite` preserves worksite precedence. See the
  [follow-up evidence and remaining preview gap](reports/nontech-duties.md#independent-preview-follow-up).

- **CR-5 / CR-6, 2026-12-22 (rules v4 unchanged).** `filter/implementation.go`
  covers quality program lists, interface validation plans with executed tests,
  qualified system rollouts and development versus test ownership.
  `filter/relevance.go` protects pipeline and product ownership when analytics
  duties compete. `TestReclassifyPreviewAndPlan/mixed_duties` compares listing,
  full JD and compressed preview, including the primary duty label. See the
  [pre-fix evidence and paired cases](reports/nontech-duties.md#punctuation-and-competing-duties).
  Existing worksite, Pega, MES, outreach and unsure checks remain in force.

- **CR-5 / CR-6, 2026-12-22 (rules v4, remaining preview cases).**
  `filter/implementation.go` distinguishes software release quality from generic
  audits and sprint development from product-owner collaboration.
  `filter/relevance.go` checks feature delivery and ownership alongside experiment
  analysis. `TestReclassifyPreviewAndPlan/mixed_duties` checks listing, full JD,
  primary role and compressed preview. `TestAmbiguousDuties` covers CMMI and
  preferred-only evidence. See the [paired results and limitations](reports/nontech-duties.md#release-quality-growth-and-sprint-delivery).

- **CR-5 / CR-6, 2026-12-23 (rules v4 unchanged).**
  `filter/implementation.go` recognizes coordinated lifecycle metrics with
  independent release-quality duties. `filter/relevance.go` links feature
  creation to shipping the same object and checks direct ownership.
  `TestReclassifyPreviewAndPlan/mixed_duties` covers the supplied headings,
  bullet styles, punctuation, paraphrases and negative controls at listing,
  full JD and gzip preview. See [coordinated duties](reports/nontech-duties.md#coordinated-duties).

- **CR-2 / CR-9, 2026-12-23 (robots diagnostics).**
  `httpclient/robots_cache.go` and `robots_failure.go` retain safe categories
  from Go and curl and report cache faults independently. `crawl/run.go`
  and `cmd/naukri247/main.go` keep status and reason stable and restrict
  failure log output. `TestRobotsTransportDiagnostics`,
  `TestRobotsCallerCancellation`, `TestRobotsCacheDiagnostics`,
  `TestRobotsRedirectChallengeRedaction`, `TestRobotsBoardDiagnostics` and
  `TestRobotsHTTPDiagnosticAndWrapperRedaction` cover both wires, redaction,
  no job request on failure, capped retries and no application or closure.
  See [findings and scheduled receipt checks](reports/robots-diagnostics.md).

- **CR-2 / CR-9, 2026-12-23 (robots late retry).** `crawl/run.go` defers only eligible
  transport failures and records one final outcome. `httpclient/robots_failure.go` and
  `robots_cache.go` share the eligibility check and reopen failed origins once per late pass.
  `TestLateRobots`, `TestLateRobotsSharedAndRateLimited`, `TestLateRobotsStop` and
  `TestRobotsTransportDiagnostics` cover both wires, final skips, policy enforcement,
  shared lookups, separate counts and stop controls. [Report](reports/robots-late-retry.md).

## MA-C1 · Offline scoring comparison (2026-12-23)

| Requirement | Implementation | Evidence |
|---|---|---|
| MA-1, MA-3a, MA-6, SF-7 | Live and test control share `MatchingJobs.Ranking` with `Matching.scorePrepared`. Fixtures parse effective inputs with `MatchingFilters` and reproduce `MatchingJobsRead` listed time and ID order. | `MatchingRankingTest`, `ScoringComparisonTest` and existing `MatchingJobsIntegrationTest` |
| MA-C1, EX-15, D-161 | Test-only `ScoringComparison.Order`, `StructuredScoring`, `SyntheticSlates`. Separate reference documents, uncertainty, role and skill gates, verified month differences. | `ScoringComparisonTest` pairs both orders on the same facts. No production v2 switch. |
| MA-C1 audit, MA-3a, D-161 | Test-only `StructuredScoring` gates Good at 0.25 required coverage, excludes inactive weights, distinguishes missing evidence, credits India-eligible remote and relocation, and reduces points through the twelve-month grace. | `StructuredScoringTest` starts with four failing checks at `0871ff8`. Includes 5- and 14-skill fixtures and the exact 80-to-40 boundary. `ScoringComparisonTest` checks paired orders. [Formula and before/after examples](reports/scoring-v2-comparison.md#trial-formula) |
| MA-C1 tie ordering | Test-only `StructuredScoring.Score` retains required coverage and rounded pre-cap points. `ScoringComparison.proposed` uses them only after equal final points, preserving listed time and descending ID for full ties. | `ScoringComparisonTest` covers no, partial and full coverage, unverified minimum, stretch, higher final points and true ties. `BlindPoolTest` checks ballot separation. [Examples](reports/scoring-v2-comparison.md#ordering-equal-trial-points) |
| MA-C1 evaluation | `BlindPool` builds a seeded union, blank ballots and separate keys. | `BlindPoolTest` checks separation, pooled toy metrics and exports. [Instructions and limits](reports/scoring-v2-comparison.md) |

## Skill marks (2026-12-25)

Evidence in [skill-marks.md](reports/skill-marks.md). These rules supersede the earlier scoring examples.

| Requirement | Implementation | Verification |
|---|---|---|
| MA-1, MA-1b, MA-4 | `Matching.skillPart` checks empty profile (500) before empty job (150), bounds total weight to 9–18 and caps at 1000. `rolePart` gives 1000 for unrestricted searches. | `SkillMarksTest` covers 260 examples, both fixed totals, evidence and all four role combinations. `MatchingTest` checks aliases, strengths and unchanged reason lists. |
| MA-3, MA-3a, MA-6, MA-11, §11 | `MatchingJobs.Ranking.add`, card refresh, `scoreBrowse` and `AlertPublisher` share `Matching.scorePrepared`. | `MatchingJobsIntegrationTest` checks page parity, caps, ordering and the 20,000-candidate path. `AlertPublisherIntegrationTest` checks 79/80 and long lists in the digest. |
| MA-C1 | Only the live control follows the new marks. | `ScoringComparisonTest` and `BlindPoolTest` check order, visibility, ties and toy grades. |

## Small fixes 1

- PR-3 / PR-4 / U-7 / U-8 — ResumeParser and ResumeReader isolate extraction and rules.
  ResumeParserTest checks five endless loops, recovery, cancellation, shutdown and exclusive admission.
  ResumePackagedIT checks the Boot jar, full drafts, timing, memory and error codes during Maven verify.
  See [small fixes report](reports/small-fixes-1.md).
- MA-3 / U-11 — For you card header wrapping in styles.ts. The connected for-you.spec.ts
  checks company and heading rectangles and text ranges against the score, with gallery captures.

## Match by meaning · 2026-12-25

Evidence: `docs/reports/match-by-meaning.md`. Off by default.

| ID | Status | Code | Tests | Notes |
|---|---|---|---|---|
| MA-12 job vectors | done (crawler/CI) | `039_job_vectors.sql`, `store/job_vectors.go`, `internal/meaning/run.go`, `cmd/naukri247/job_vectors.go`, `tools/meaning/` | `TestJobVectorsFollowTheJobText`, `TestCompanyLadderCost/ReextractWithVectors`, `TestVectorRevisionsAppearInCommitOrder`, `TestVectorReaderMissesNothingUnderConcurrentWrites`, `TestVectorRunStateCountsPublishedJobs`, `TestHiddenJobsShowOnlyThatTheirVectorIsGone`, `TestVectorMigrationGivesUpQuickly`, `TestEveryWriterOfJobTextTakesTheLock`, `TestStoredJobUpdateClearsOnlyCorrectedTitles`, `TestJobVectorsRunFillsTheDatabase`, `TestRun*`, `TestTheModelGetsNoCredentials`, `TestRecipe` | CI replaces the model with a stand-in. The real model runs only on Mudit's server. |
| MA-12 score | done (API/CI) | `Meaning`, `JobVectors`, `Matching.scorePrepared`, `MatchingJobs`, `MatchingJobsRead`, `AlertPublisher` | `MeaningTest`, `JobVectorsTest`, `MatchingRankingTest`, `MatchingJobsIntegrationTest` (`meaning*`, `laterPages*`, `switchedOff*`, `aChangedText*`, `deletedAndHidden*`, `aSlowReload*`, `aHalfRead*`, `aNewText*`, `editedJobsUseCurrentFacts*`, `aFullReloadAccepts*`, `aStalledRefresh*`, `aBlockedVectorTable*`, `aHiddenJob*`, `aLoadThatBreaks*`, `tooManyJobs*`), `AlertPublisherIntegrationTest` (`digestsUseTheMovedPercent`, `aBlockedVectorTable*`, `switchedOff*`) | Switched off, no vector query runs and the answers are those recorded from d7387fd. |
| RL-4 | done (CI) | SELECT on the two 039 views only | `TestVectorViewsAreTheOnlyAPIAccess`, `apiLoginReadsOnlyTheJobsViewsAndCannotWrite`, `ops/verify-api-role.sql` | |

## Branded emails (D-208) · 2026-12-25

Evidence: `docs/reports/branded-emails.md`. Off by default.

| ID | Status | Code | Tests | Notes |
|---|---|---|---|---|
| AL-6 switch | done (CI) | `Settings.brandedMails`, `ResendEmailSender`, `AdminSuite`, `AlertPublisher` | `MailRequestsIntegrationTest.switchedOffEveryRequestIsTheRecordedOne` against `mail-requests-before-branding.json` | Recorded from `f7a7a62` code |
| AL-6 templates | done (CI) | `resources/mail/`, `MailTemplate`, `BrandedMails`, `Mail` | `BrandedMailsTest`, `branded-emails.spec.ts` | Real mail apps not tested |
| AU-6 purpose | done (CI) | `EmailCodes.send`, `EmailSender.sendCode`, `BrandedMails.code` | `BrandedMailsTest`, `MailRequestsIntegrationTest.switchedOnEveryMailHasItsPurposeAndTheSameContentTwice` | |
| AL-4 content and size | done (CI) | `AlertPublisher.mail`, `BrandedMails.jobAlert` | `BrandedMailsTest.theBiggestAlertStaysBelowTheLimitWithEveryJob`, `MailRequestsIntegrationTest` | Same matches as the plain digest |
| AL-5 link and API | done (CI) | `AlertLinks`, `EmailAlerts.change`, `AlertLinkController`, `Security` | `AlertLinksTest`, `AlertLinkIntegrationTest` | No database change |
| AL-5 / U-22 page and one click | done (CI) | `web/src/alerts-off.ts`, `http.ts` `alertsOff`, `accounts.ts` `changeAlerts` | `alerts-off.test.ts`, `alerts-off.spec.ts` | A provider's real one-click request not tested |

## Role labels · 2026-12-25

[Design, checks and release steps](reports/role-labels.md). API reads default off.

| Requirements | Implementation | Evidence |
|---|---|---|
| MA-13, MA-12 completion | `internal/roles/table.go`, `meaning.Run`, `store/job_roles.go`, `cmd/naukri247/job_vectors.go` | `TestParity`, `TestContract`, `TestFailedRolesLeaveFinishedVectors`, `TestRunFillsEveryPendingJobInBatches` |
| MA-13 storage, CR-6 preservation | `040_job_roles.sql`, `Store.RefreshRoles` | `TestRoleRefresh`, `TestCompanyLadderCost/RoleRefresh` |
| MA-13, SF-4, MA-1, MA-4 | `RoleLabels`, `MatchingJobsRead`, `Matching`, `MatchingJobs.page` | `RoleLabelsTest`, `rolesControlEligibilityCreditsCardsAndAllJobsWithRuleFallback` |
| MA-6, MA-7, MA-11, §11 | ranked snapshot, shared browse and alert scoring path | `laterPagesKeepPositionsAndExplainTheNewRoleScore`, `measureRolePages`, `digestsFilterAndScoreTheSameRolesAsForYou`, recorded searches and digests with SQL counters |

## Combined scoring · 2026-12-25

[Design, measurements and release steps](reports/scoring-f.md). Default off.

| Requirements | Implementation | Evidence |
|---|---|---|
| MA-14 job level, MA-13 write rules | `roles/level.go`, `roles/table.go`, `store/job_roles.go`, `040_job_roles.sql` | `TestLevelParity`, `TestRoleRefresh`, `TestRoleInvalidationRollsBackWithText`, `TestCompanyLadderCost/RoleRefresh` |
| MA-14, MA-1b, MA-4, MA-11, AL-2 | `Matching.skillPart` uses full credit only for combined searches, retaining strengths for reasons | `combinedGivesFullCreditForHeldSkillsButKeepsReasonOrder`, `combinedPagesKeepTheirScaleAcrossSafetyStopAndRecovery`, `combinedDigestUsesTheSameCutoffAsForYouAndBrowse` |
| MA-14, MA-1, MA-3, MA-3a, MA-4, SF-4 | `ScoringF`, `Matching.scorePrepared`, `Meaning`, `RoleLabels`, `MatchingJobsRead` | `ScoringFTest`, `combinedScoreDrivesCardsOrderBandsMinimumAndBrowse` |
| MA-6, MA-7, MA-12 safety stop and MA-14 paging | `JobVectors`, `MatchingJobs.Ranking`, `MatchingJobs.Snapshot`, `MatchingJobs.page` | `combinedPagesKeepTheirScaleAcrossSafetyStopAndRecovery`, `meaningStaysWithinItsLimitsForTwentyThousandJobs`, `measureCombinedPages` |
| MA-11, AL-2, MA-14 off | `MatchingJobs.scoreBrowse`, `AlertPublisher.scan` | `combinedDigestUsesTheSameCutoffAsForYouAndBrowse`, recorded `switchedOffEveryAnswerIsTheOneFromBeforeTheFeature` and `switchedOffTheDigestsAreTheOnesFromBeforeTheFeature` with SQL counters |
| MA-14, MA-3a, MA-6 pre-cap Best match order | `Matching.Scored.rankPercent`, `MatchingJobs.Ranking.add` | `bestMatchOrdersCappedJobsByFullFitEvenOnLaterPages` checks three capped scores shown at 59, stated 72, Newest, minimum 60 and continuation |
| MA-14 level coverage, independent MA-12 deadline | `039_job_vectors.sql`, `Store.RefreshRoles`, `CheckVectorsAndRoles`, `job-vectors --check`, `JobVectors.next` | `TestLevelCompletionSurvivesFailure`, `combinedNeedsFreshLevelCoverageButStandaloneMeaningDoesNot` cover missing, expired, 89%, 90%, failure, recovery and both earlier deadlines |

## Hidden tech publication

[Design, measurements and release steps](reports/hidden-tech.md). Migration 040 defaults off.

| Requirement | Implementation | Checks |
|---|---|---|
| CR-6, MA-12 to MA-14 | `roles.Table.Predict`, `meaning.Run`, `Store.PendingVectors`, `RefreshRoles`, `040_job_roles.sql` | `TestParity`, `TestLeadParity` (60 examples each, scores and leads within 0.0005, exact picks and lead decisions), `TestContract` (final vocabulary), `TestHiddenTechPublication`, `TestHiddenTechDuringCrawl`, `TestRoleInvalidationRollsBackWithText` (two predictions, one shown), `TestLevelCompletionSurvivesFailure`, `TestJobVectorsRunFillsTheDatabase` (199/200 Unicode characters and queue order) |
| CR-12, SF-4, LJ-1, LJ-11, holds | `hidden-tech`, `PreviewHiddenTech`, `SetHiddenTech`, private candidates and picks, published views | `TestHiddenTechFile`, `TestHiddenTechPublication`, `TestHiddenTechDuringCrawl`, `TestVectorViewsAreTheOnlyAPIAccess` |
| LJ-8, LJ-12, LJ-13, AD-1, staff catalog | `published_jobs`, `published_hold_revision`, `OutageCatalog`, `AdminCatalog`, `admin-suite.ts` | `hiddenTechUsesCurrentFieldsButNeverEntersTheSavedCopy` (switch on, both reads unavailable, restart), `publicationHoldHidesEverySurfaceUntilACleanExport`, `outageFallbackServesAFenceBoundExportWhenJobsReadsFail`, `admin-suite.test.ts` |
| MA-6, AL-2, recorded answers and cost | `MatchingJobsRead.newJobs`, `alertCandidates`, `published_matching_jobs` | `aResolvedJobAboveTheAlertCheckpointIsNotNew`, recorded matching and digest tests |
| CR-6, LJ-2, MA-6, AL-2, staff catalog cost | `publication_candidates.canonical_id`, `hidden_tech_roles`, `hidden_tech_picks`, `catalog_admin_jobs` | `TestCompanyLadderCost/RoleRefresh/HiddenTech` verifies JIT off, the off-state scan and answers, four public readers and staff list, count and Published count against main. Only the enabled search scales the baseline by 20,500 / 20,000 |

## Card information (2026-12-25)

| Requirement | Implementation | Checks |
|---|---|---|
| MA-1, MA-3, MA-3a, MA-4, MA-7, MA-11, MA-14 | `Matching.cardInformation` and `MatchingJobs` expose job facts separately from ranking. `for-you.ts`, `live.ts` and `render.ts` share the explanation. | `MatchingTest` covers both scoring modes, required and preferred skills and empty profiles. `MatchingJobsIntegrationTest` compares recorded searches excluding the new field and checks Browse parity. `facts.test.ts`, `for-you.spec.ts` and `card-information.spec.ts` cover compatibility, suggested ranges, signed-out views, all four messages and responsive screenshots. |
| Admin Jobs publication | `admin-suite.ts` places the hint under the company in both permission paths. | `admin-suite.test.ts` checks published content. `card-information.spec.ts` checks unpublished placement and captures the card. |

## Employer career pages (044)

- **CR-1, CR-2, CR-3.** `crawler/internal/platform/careerpage` reads links, inline sections and
  JSON. Seed checks live in `platform/types.go` and `seed/seed.go`. Migration 044 extends the board
  check. `TestSeeds`, `TestSignedAndPaced`, `TestLimits` and `TestCareerPageRefreshAndAdmission`
  cover allowlisting, signed and paced requests, caps, redirects, robots and signature reuse.
- **CR-5, CR-6, CR-7, CR-8, CR-9.** `crawl/run.go` and `crawl/admission.go` pass proven jobs through
  the existing filters. `crawl/convert.go` excludes shared destinations from URL matching.
  `TestSections`, `TestRows`, `TestLinks`, `TestReject`, `TestLocalEvidence`, `TestNoSlugOrPortalHandoff`,
  `TestLinksTitleMatchingAndMarkupFallback`, `TestPageSectionsPageWideApplyAndEvidence`,
  `TestJSONTwoFieldsWithoutDuties`, `TestLocationCleaning`, `TestLiveFixTitlesAndCutMetadata`,
  `TestLiveFixNotJobs`, `TestLiveFixPlaces`, `TestLiveFix2Places`, `TestLiveFix2CellBordersAndRowIdentity`,
  `TestLiveFix2TitlesAndNotJobs`, and `store/TestCareerPageClosesOnlyComplete`
  cover proof, cell borders, places, title cleanup, identity, and expiry. `crawler/internal/store/extraction_migrate_test.go:12`
  expects migrations `040,041,042,044`. `cmd/naukri247-inspect/TestInspectCareerFiles` covers rooted
  offline replay and Unicode output. See [implementation report](reports/own-page-reader.md).

## Match judge · MA-15 (2026-12-25)

| Requirement | Implementation | Evidence |
|---|---|---|
| MA-15, SE-1, AU-10 | `JudgeFacts`, `MatchJudge`, crawler 041 and API V013 | `JudgeFactsTest`, `judgePrivacyRotationAndVersions`, `ops/verify-api-role.sql` |
| MA-6, MA-7, MA-11, MA-14, MA-15 | `MatchingJobs.Ranking.review`, `page`, `scoreBrowse`, `JudgeSweep` | `drain387InSevenLooksAndEraseOnDeletion`, recorded off answers |
| MA-15 pilot and AS-1b | `MatchJudge.parsePilots`, `enabled`, `JudgeSweep` | `pilotConfigurationIsAllOrNothing`, `judgePrivacyRotationAndVersions`, `AdminOnlyOwnerIntegrationTest` |
| MA-15 five fact sets, shared 60 slots and invalidation | V013 composite key, `last_used`, `MatchJudge.refill` | `fiveSearchesShareOneBudgetAndEvictOnlyLeastRecentlyUsed`, `judgePrivacyRotationAndVersions`, `drain387InSevenLooksAndEraseOnDeletion` |
| MA-15 first and later page cost | `MatchingJobs`, `MatchJudge.load` | `measureJudgePages` in the 20,000-job test, 400 answers, 100 moved, page 1 and page 16 |
| MA-15 remote inference, pause and start budget | `judgeOptions`, `judge.Remote`, `judge/state.go` | `TestJudgeOptions`, `TestRemoteWire`, `TestRemoteReply`, `TestRemoteColdStart`, `TestRemotePause`, `TestRemoteSlowAndDamagedState`, `TestJudgeEmptyAndAccountDeletion` |
| MA-15 privacy notice 2027-01-01 | `legal.ts`, `render.ts`, `Consent.PRIVACY` | `legal.test.ts`, `profile.test.ts`, `privacy.spec.ts`, `AccountIntegrationTest` |
| MA-15 GPU and deadline | `Model.GPUReady`, `JudgeRunLimit`, `runMatchJudge` | `TestGPUZeroOnly`, `TestJudgeConsumption` |
| MA-15, SE-2, SE-4 | `Store.RunJudge`, `internal/judge`, `tools/judge/model.py` | `TestJudgeConsumption`, `TestPipe`, `TestPromptParity` |
| AL-2, AL-3 | `AlertPublisher.scan` and persisted `judge_until` | `judgeWaitsOnceThenOmitsMovedAndSendsUnanswered` |
| MA-4, MA-11, MA-15 | `for-you.ts`, `live.ts`, `render.ts` | `web/browser/card-information.spec.ts` |

[Design, measurements and release steps](reports/match-judge.md)

## Room for jobs · 2026-12-25

| Requirements | Implementation | Evidence |
|---|---|---|
| CR-7, LJ-1, LJ-11, SF-2…6, MA-6 | Migration 043, statement triggers, private typed projection and inclusive IST dates, crawler `check-matching` and scheduled repair | `TestReadyMatchingPublication`, `TestMatchingDeadlinesWithoutAnotherCrawl`, `TestMatchingCheckAndRepair`, `ReadyAccessTest` |
| MA-1…7, MA-11…15, AL-2 | `MatchingJobsRead` selection and fallback, original scorer and judge | `readyRankingTracksChangesAndFallsBackWithoutMixingPartialRows`, `readyRecordedSearchesAndBrowse`, `readyRecordedDigests`, `readyJudgeKeepsAllPrivacyAndVersionChecks`, `readyJudgeDigest` |
| MA-6, MA-7, MA-9, MA-12 | `MatchingJobs` entry budget, `JobVectors`, `for-you.ts` | `ReadyLimitsTest`, `JobVectorsTest`, `MatchingSnapshotsTest`, connected For you browser test, manual `tools/RoomBenchmark.java` |
| LJ-13 | `OutageCatalog`, `snapshot.ts`, `http.ts`, `render.ts` | `BoundedCatalogTest`, `JobsIntegrationTest`, `http.test.ts` |

[Measurements, migration and switch-over](reports/room-for-jobs.md)

### Phenom detail and list recovery

- CR-1, CR-2, CR-4 — `internal/platform/phenom` and `internal/crawl` use the existing
  HTTP client and waiting queue. `TestDetailEvidence`, `TestPhenomWaitsForOneDetail`
  and `TestBoundedPageRepair` cover identity, per-job deferral, HTTP failure and list
  completeness. See [Phenom recovery](reports/phenom-fix.md).

Parallel crawler CI and coverage evidence for the crawler requirements are documented in [crawler-tests-parallel](reports/crawler-tests-parallel.md).
Parallel API CI (6 jobs), crawler `store` split via `-run`/`-skip` on `TestCompanyLadderCost` (7 jobs), and Playwright Chromium caching with before/after test and artifact parity are documented in [ci-parallel](reports/ci-parallel.md).

## Career cards and publication dates

- **CR-1, CR-2, CR-3, CR-7.** `crawler/internal/platform/careerpage/{cards,html,reader}.go`
  and `internal/crawl/run.go` handle bounded detail proof within page and links seeds.
  `TestCousinCards`, `TestMixedCardFailure`, `TestLocalActionsStayInline`, `TestCardProgress`
  and `TestReorderedEqualCards` cover direct queries, isolation, cache reuse and identity.
- **CR-4, CR-7.** `internal/platform/publication*.go` and the individual readers parse
  publication fields, labelled text and scoped structured evidence. See `TestJobPageSources`,
  `TestAdjacentPublicationDays`, `TestExplicitAliases`, `TestFirstPublicationOnly`,
  `TestFacetPaginationAndDetail`, `TestPreferPublished` and `TestNoAgeOrEpoch`.
- **CR-5 to CR-9, CR-17, LJ-1, LJ-11.** `cmd/naukri247/main.go`,
  `internal/crawl/publication.go` and `internal/store/{publication,apply}.go` separate
  date repair from board observations. `TestPublicationAssessment` and
  `TestStoredCareerCardAndRecovery` check first seen, preserved IDs, hold, search date,
  preview, idempotence and confirmation. [Reader matrix and runbook](reports/career-card-details.md).

### Publication dates on reposted jobs

- **CR-3, CR-4, CR-7.** `platform.Posting.OfferTime` and `MergeDate` retain the
  earliest explicit job publication and annotate distinct days with `+reposted`.
  `TestRepostedPhenom`, `TestEmbeddedAndMarkupRepost`, `TestRepostedBreezy`,
  `TestRippleRepost`, `TestModernDateFallback` and `TestRepostOrderAndFallback`
  check both orders and matching. Ashby keeps its separate `publishedAt` rule.
- **CR-1, CR-7.** `publication_fact.go`, `publication_state.go` and careerpage's
  HTML and JSON readers bind neighbouring facts to one job. See
  `TestLocalPublicationLabels`, `TestNeighbourDatesStayLocal`,
  `TestEmptyLabelCannotBorrowDeadline`, `TestOwnCreationFallback`,
  `TestInlineJobStateFallback` and `TestCreationIsNotGenericPublication`.
- **CR-7, CR-8, CR-17.** `TestRepostPreviewProtectsStoredDate` distinguishes a
  proposed fill with repost evidence from a protected stored-date mismatch.
  [Per-reader audit and recovery outcomes](reports/career-card-details.md).

### Optional page actions and WordPress dates

- **CR-1, CR-2, CR-3.** `platform/careerpage/{cards,html,optional,reader}.go` and
  `crawl/run.go` bind actions to one card, preserve query IDs, reuse direct or
  inline-only outcomes and share the employer budget. `TestPageActionDetails`,
  `TestWholeLinkedCard`, `TestAvoidApplicationDestinations`,
  `TestOptionalDetailProofAndCache`, `TestProtectionStopsDetailsOnly`
  and `TestOptionalProgressAndMixedPage` check discovery, rejection and reuse.
- **CR-7.** `careerpage/json.go` and `platform/publication_fact.go` scope
  WordPress dates to published REST rows and nested facts to adjacent wrappers.
  See `TestWordPressPublication` and `TestDeepPublicationPair`.
- **CR-8, CR-9, CR-17.** `TestSameLabelDifferentActionURLs` distinguishes
  same-title actions. `TestStoredCareerCardAndRecovery` follows one held source
  across an inline form, verified Apply detail, warm reuse and failed refresh.
  [Runbook and results](reports/career-card-details.md).

### Employer page card coverage

- **CR-1, CR-3, CR-7.** `careerpage/{cards,card_proof,html}.go` associate
  title, overlay and action links and verify titles, work and metadata.
  `TestCardLayouts`, `TestQueryCards`, `TestCardTitleBoundaries`, `TestCardFactGroup` and `TestRejectNonDetails`
  cover presentation differences, technology titles, queries and negative proof.
- **CR-2, CR-3, CR-8, CR-9, CR-17.** `careerpage/optional.go` applies detail
  results after comparing responses. `TestDisallowedCardPaths` checks the
  transport. `TestProtectionStopsDetailsOnly`, `TestMixedCardFailure`,
  `TestCardProgress`, `TestRepeatedDetailBody`, `TestSharedAddressAcrossWorksites`
  and `TestSelfLinkListReplay` cover fallback, caching and destination ownership.
  See the [task report](reports/career-card-details.md).
- **CR-2, CR-9, CR-12, CR-17.** `platform.Result.DetailStop` carries the
  optional refusal from `careerpage/optional.go` to `crawl/run.go`.
  `TestCareerCardSecondPageStop` checks requests, reporting, stored outcomes
  and freshness, including a cancelled board. `TestExpiredCardBoard` checks
  board expiry. `TestCareerCardRequestTimeouts`, `TestOfflineCardRequestErrors`
  and `TestCardTimeoutBudgetAcrossLists` cover individual request deadlines,
  the two-timeout stop, shared pacing timeouts and a fresh crawl.
  `TestCardStopSharedWithLatePass` checks employer isolation across passes.
  `TestCardCooldownReport` checks the family reason.

### Career card regressions on saved layouts

- **CR-1, CR-3, CR-5, CR-8.** `platform/careerpage/{cards,card_proof,html,panels}.go`
  bind headings to local evidence, keep full panel text and reject unusable
  locations. In `layouts_test.go`, `TestSavedLayouts` checks each title, URL,
  place, experience and minimum description length. `TestUnusableDetailLocation`,
  `TestUnmarkedCategoryColumn`, `TestCardAndBodyBoundaries`,
  `TestIndependentInlineVacancies` and `TestCardSharedDestinationConflicts`
  cover misleading labels, repeated titles and conflicting job facts.
- **CR-2, CR-3, CR-8.** `httpclient/{career,client}.go` and
  `careerpage/{reader,card_request,optional}.go` expose one optional redirect,
  validate the destination and charge the second request. See
  `TestOverlayCanonicalRedirect`, `TestMixedOverlayDestinations`,
  `TestCanonicalDetailScope`, `TestNegativeCardRedirects` and `TestRedirectBudgetBoundary`.
- **CR-2, CR-9, CR-12, CR-17.** `careerpage/card_request.go` and `crawl/run.go`
  share the employer pause and stop, order deferred requests and keep the list
  successful. `TestIntermittentServerStop`, `TestCardFailuresAndRecovery` and
  `crawl/TestCareerServerStopAndResume` cover timing, reporting and the next crawl.
  See the [layout results and limits](reports/career-card-details.md).

### Complete entries and repeated card renderings

- **CR-1, CR-3, CR-8.** `platform/careerpage/{entries,cards,html,panels}.go`
  keep accordion content local, require evidence for short headings, check
  panel ownership and group repeated cards before enrichment. In
  `boundaries_test.go`, `TestCompleteCardLists` checks ordered titles, exact
  whitespace-normalized sizes and row markers. `TestFeaturedAndTable` checks
  the complete roster, proved URLs, length floors and one read per job.
  `TestDistinctPanelTitles`, `TestEquivalentCardLinks` and
  `TestLocalCardEvidence` check conflicting controls, URL variants and
  linkless cards. [Inputs and verification limits](reports/career-card-details.md#entry-boundaries).

## Posting dates across readers (2026-12-27)

The [bounded runbook](reports/posting-dates-all.md) and SPEC §4 supersede the older
age, creation and recovery rules above. No change to API or website code.

| Requirements | Implementation | Synthetic evidence |
|---|---|---|
| CR-1, CR-3, CR-7, CR-8, EX-A3, EX-31 | `platform/publication_{fact,html}.go` bounds indented disclosure values and reads a delimited multipart JOB reference only on a complete line within the selected career role. The reference cannot establish identity. | `careerpage.TestReadDetailPublicationFields` covers raw and meaningful limits, line and node splits, valid and ambiguous days, age precedence, edits, hidden fields, other cards and table ownership. `TestReadCachedInlineBodyCannotSupplyDay` checks signature reuse. See [Progress](reports/posting-dates-all.md#progress). |
| CR-1, CR-3, CR-7, CR-8, EX-A3, EX-31 | `platform/publication_{html,fact,text}.go`, `platform/publication.go` and `platform/careerpage/{html,panels}.go` bind disclosure fields to a heading, table fields to a local title and extra inline dates to the selected section after identity assignment. | `TestReadDetailPublicationFields`, `TestReadInlinePublicationFields`, `TestReadCachedInlineBodyCannotSupplyDay`, `TestStoredPublicationTextDays` |
| CR-7, LJ-1, matching, AL-2 | Uninstalled 048 checks timestamps against discovery and preserves the separate India day comparison. | `TestPublicationViewDiscoveryBoundary` starts with 047 history and checks all flags, raw and effective clocks, literal days, discovery fallback, Workday and lower bounds. |
| CR-3, CR-7, EX-A3, EX-31 | `crawler/internal/platform/{publication*,observed}.go`, job-specific aliases, previously scoped card and detail parsers, Workday and Keka ages, `crawl/convert.go` | `TestCoarseAgesAndStrongerLocalLabels`, `TestObservedAgesAndJobText`, `TestReaderPrecisionPreservesClockAndCalendar`, `TestSingleJobMetadataAndUnrelatedCreation`, `TestCreationOnlyOnJobRecord`, `TestPublicationMetadataRequiresOwnURL`, original Lever, WordPress and heading cases |
| CR-1, CR-2, CR-7 | `platform/enterprise/successfactors.go` accepts additional verified detail property IDs and posting labels without changing the request path | `TestHCLTechPublication`, `TestHeadingDayRespectsFieldSemantics`, `TestSFLayoutDate`, `TestModernDateFallback`. HCLTech evidence is synthetic only. |
| CR-7, CR-8, LJ-1, matching, AL-2 | Migration 048, `store/{apply,date_choice,folded}.go`. Read effective date and flags by ID from `jobs.published_job_dates`. Private until the coordinated API grant. | `TestPublicationMigrationPreservesLegacyRows`, `TestPublicationHistoryAndProjection`, `TestPublicationAgeIsDisplayOnly`, `TestCoarsePeriodAndStrongerPosting`, `TestDuplicateSourceEvidenceOrder`, `TestCreationThresholdAcrossWindows`, `TestCreationFirstSeenAndStrength`, `TestPublicationSameDayFutureInstant` |
| CR-3, CR-9, CR-17, LJ-11 | `cmd/naukri247/main.go`, `crawl/publication.go`, `store/publication.go` and `jobs.undo_publication`. Preview, source cursor, explicit apply, transactional undo and no observation writes. | `TestStoredCareerCardAndRecovery`, `TestStoredOnlyPublicationAndUndoConflict`, `TestFirstSeenGuards` and existing Freshteam, Zoho, Keka and Ashby full-refresh tests |

### D-238 to D-240 follow-up from 303aee7

- **LJ-1, matching, AL-2.** Migration 048 gates all three eligibility flags with
  the same condition as the effective posting. `TestPublicationMigrationPreservesLegacyRows`,
  `TestPublicationAgeIsDisplayOnly`, `TestCoarsePeriodAndStrongerPosting` and
  `TestStoredOnlyPublicationAndUndoConflict` cover migrations, ingestion and recovery.
- **CR-7, CR-8.** `store/date_choice.go` distinguishes the proved original from
  a possible repost. `TestOriginalVersusRepostAfterCreation`,
  `TestOriginalPublicationRecoveryAndRepeat` and `TestRetainEarlierPublicationAcrossWeakerRepeat`
  cover first seen, timestamp ties, repeated evidence and stronger sources.
- **CR-3, CR-9, CR-17.** Migration 048 and `store/publication.go` use the same
  employer-day totals for publication and preview. `TestCreationClusterSurvivesExpiry`
  covers real two-miss deletion with a 304 and one-row previews.
  `TestCreationClusterUndoAfterAnotherExpiry` and `TestCreationThresholdAcrossWindows`
  distinguish a guarded correction from expiry, including the 40-row boundary.

### Historical writer and India calendar follow-up from b2f61c1

| Requirement | Implementation | Synthetic verification |
|---|---|---|
| CR-3, CR-7, CR-8, LJ-1, AL-2 | Migration 048 snapshots the affected legacy evidence once. `store/{apply,date_choice,folded}.go` preserve exclusions and verified postings after repeat observation. | `TestLegacyBeforeFetchAnd304`, `TestLegacyMatchingAndUnchangedCrawl`, `TestLegacyLiveJSONProofAndProtectedEarlierDate` |
| CR-7, CR-9, CR-17 | Live, migrated and expired creation evidence shares the same employer/IST-day count. Recovery uses raw facts for its optimistic write check and effective facts for selection. | `TestLegacyLeverProofExpiryAndBoundaries`, `TestMigratedLeverAndNewCreationShareOneGroup`, `TestLegacyRecoveryAndUndo` |
| CR-7, EX-A3, EX-31 | `platform/careerpage/json.go` compares old edit aliases without adding them to publication evidence. `store/publication.go` distinguishes proof, edit exclusion, correction and outstanding review. | `TestLegacyJSONEditOnlyForComparison`, `TestLegacyMixedPreviewAndReproof`, `TestSameStampRecoveryRecordsEvidence`, `TestLegacyEditComparisonRequiresExactProof` |
| CR-7, LJ-1, matching | `platform/{observed,publication}.go` and `jobs.published_job_dates` distinguish IST instants, literal calendar days and periods. The existing public columns and role boundary stay unchanged. | `TestIndiaDayPreservesLiteralAndInstant`, `TestEmployerPeriodNeverInventsInstant`, `TestCoarseAgesAndStrongerLocalLabels` |

### Job-local text days from e417f155

| Requirements | Implementation | Repository fixtures |
|---|---|---|
| CR-3, CR-7, EX-A3, EX-31 | `platform/{publication,publication_text,observed}.go` bind a posting label to an exact day on the same or next nonempty line. The day wins over an age. Stored preview supplies no observation. | `TestExactPublicationText`, `TestPublicationTextBoundary`, `TestDescriptionDayBeforePublishedAge`, `TestStoredPublicationTextDays` |
| CR-3, CR-7, CR-8, CR-17 | `platform/{publication_fact,publication_html}.go` keep detail scope. `enterprise/sf_date.go` retains field and address locale order. `careerpage/{html,json}.go` keep new matches out of inline keys and row admission. | `TestScopedPublicationTextDays`, `TestSFPublicationTextDay`, `TestSFLayoutDate`, `TestPublicationTextDoesNotAdmitRowsOrChangeCardKeys` |

### Workday posting history at 048

| Requirements | Implementation | Synthetic verification |
|---|---|---|
| CR-3, CR-7, CR-8, LJ-1, matching, AL-2 | Migration 048 independently excludes unproved Workday clocks on sources and jobs. Only independent matching publication evidence can protect a mixed legacy posting. | `TestWorkdayHistoryBeforeFetchAnd304`, `TestWorkdayHistoryOrdinaryRepeat` and `TestWorkdayIndependentPostingSurvives` cover drift, absent stamps, risky siblings, matching proof, raw values and eligibility. |
| CR-3, CR-4, CR-7, EX-A3, EX-31 | `platform/workday/workday.go` scopes detail dates to the listing. `store/date_choice.go` requires absolute evidence for a timestamp. | `TestWorkdayListAgePrecision` and `TestWorkdayOrdinaryPostingEvidence` cover India days, reporting units, lower bounds, ordinary cold and warm reads, detail counts, conflicts and original posting start. |
| CR-7, CR-9, CR-17 | `store/publication.go` reports withheld history and shares the Workday evidence guard with ingestion. | `TestWorkdayUnprovedClockCannotVerifyHistory` and `TestWorkdayHistoryPreviewAndUndo` cover bare clocks, discovery guards, shared and divergent rows, stale preview, repeat and exact undo. |

### Calendar markers and incomplete career JSON

| Requirements | Implementation | Synthetic verification |
|---|---|---|
| CR-3, CR-7, EX-A3, EX-31 | `platform/publication{,_html,_fact}.go` bounds marked dates to a labelled line and checks the job heading on a document. | `TestCalendarPublicationLines`, `TestCalendarNeedsJobScope` |
| CR-1, CR-2, CR-9, CR-17 | `platform/careerpage/{reader,json,json_review}.go` preserves direct IDs before deduplication for review. `crawl/publication.go` and `cmd/naukri247/main.go` keep the [opt-in](reports/posting-dates-all.md#reviewed-partial-json) separate from the default refusal. | `TestSignedAndPaced`, `TestJSONReviewDoesNotTrustDerivedIdentity`, `TestPartialJSONDefaultRefusesAndReportsDuplicate`, `TestPartialJSONInsufficientEvidence`, `TestPartialJSONCommandGuards` |
| CR-7, CR-8, CR-17, LJ-1, AL-2 | `store/{partial_json,publication}.go` binds the whole response, selected rows and stored identity, rechecks under lock and shares the existing transaction and undo. | `TestPartialJSONReviewedWindow`, `TestPartialJSONCreationAndMissingNeighbor` |
| CR-1, CR-3, CR-7, CR-8, CR-9, CR-17, LJ-1, AL-2 | [Shared careers page confirmation](reports/posting-dates-all.md#confirming-a-job-on-a-shared-careers-page) in `platform/careerpage/json_landing.go`, `crawl/publication.go` and `store/partial_json.go`. The explicit-link case requires a reviewed partial list, direct ID, retained requisition and reproduced posting hash for an identical legacy instant. The normalized URL stays empty. | `TestJSONLandingProof` and `TestPartialJSONLandingConfirmation` cover two independent jobs, refusals, request counts, stale replay, unchanged observations, projection and atomic undo. |
| CR-1, CR-3, CR-7, CR-8, CR-9, CR-10, CR-17, LJ-1, AL-2 | [Ordinary JSON fallback](reports/posting-dates-all.md#confirming-a-job-on-a-shared-careers-page) in `platform/careerpage/json_{review,fallback}.go` and `store/partial_json.go`. One opaque key, absent requisition and links, exact converted content and one job clock matching both withheld stamps. Shared URLs supply no identity or date. | `TestJSONFallbackLanding` checks field presence, duplicate claims, clocks and board binding. `TestPartialJSONOrdinaryLanding` runs ordinary ingestion through PostgreSQL, then checks refusals, replay, unchanged observations and visibility, idempotence and atomic undo. |
| CR-1, CR-3, CR-7, CR-8, CR-9, CR-10, CR-17, LJ-1, AL-2 | [Bulk creation review](reports/posting-dates-all.md#bulk-creation-review) in `platform/careerpage/json_{bulk,review,landing}.go` and `store/{partial_json,publication,date_choice}.go`. Count newly proved canonical jobs by employer and IST day within one review. Migration 048 preserves the explicit lower bound in `date_kind` after a cluster shrinks. | `TestJSONBulkCreation` rejects ambiguous IDs, fields and clocks. `TestPartialJSONBulkCreation` covers ordinary ingestion, withheld snapshots, short groups, stale locked replay, guarded undo, repeat ingestion and effective view exclusions before and after loss of a vote. |

## Posting dates on the site (LJ-14)

[Reader contract, measurements, gallery and rollback](reports/posting-dates-site.md).
Migration 048 owns the source decision. These readers have column-only access.

| Requirements | Implementation | Synthetic verification |
|---|---|---|
| LJ-1, LJ-14, EX-A3, EX-31 | `Publication`, `Jobs`, `Tracker`, `OutageCatalog` and `web/src/publication.ts` distinguish IST instants, employer days, literal and approximate periods, creation bounds and discovery. | `PublicationCalendarTest`, `discoveryIsEvidenceEvenWithoutAPosting`, `literalPeriodSurvivesTrackerAndUpgradeOfTheOldCopy`, `facts.test.ts`, `snapshot.test.ts` |
| SF-4, SF-5, MA-1, MA-6, MA-7, AL-2 | `MatchingJobsRead` applies the effective UTC window and publication order before the limit. `MatchingJobs` keeps snapshot order, and `AlertPublisher` advances the covered ID independently of posting eligibility. | `calendarEvidenceControlsBothReadersAndNotificationWindows`, `publicationBeforeCapsWindowsAndAlertsOnBothProjections`, `nextIndiaDayQualifiesButOldAndReclassifiedJobsCannotReopenTheDigest` |
| MA-9, MA-13…15 | Candidate and card reads, cap, scoring and memory budgets | `narrowsTheFullTwentyThousandCandidatePathAfterSqlFilters`, `readyRankingAppliesPublicationOrderBeforeTheFullCap`, `ReadyLimitsTest`, `meaningStaysWithinItsLimitsForTwentyThousandJobs` |
| LJ-13, LJ-14, MA-8 | Strict legacy and extended saved copies, fences, per-response digests, backward paging and restarted old cursors | `publicationGrantsAreColumnOnly`, `api/verify-publication-role.sql`, `newestFirstCursorPagesOfTwentyAndHiddenRows`, `BoundedCatalogTest`, `filter.test.ts`, `http.test.ts` |
| LJ-14, MA-11, tracker, UX §5 | `render.ts`, `for-you.ts`, `panel.ts`, `tracker.ts`, `styles.ts` keep only the calendar token together. | `web/browser/publication.spec.ts` exercises list, loading, detail, tracker and outage in both themes and layouts. Connected Worker tests use `JobSeed` and the saved export. |

### Elapsed age on job dates

[Progress and Actions evidence](reports/posting-dates-age.md)

| Requirement | Web implementation | Verification |
|---|---|---|
| LJ-14, EX-A3, EX-31, UX §5 | `publication.ts` and `labels.ts` use the validated display calendar, including discovery, approximate periods, lower bounds and explicit legacy evidence. A raw clock alone produces Date unavailable. `render.ts` keeps the detail term separate. | `facts.test.ts` fixes the clock for India midnight, leap day, year rollover, legacy agreement, future dates, contradictory and missing evidence. `snapshot.test.ts` preserves ten-field rows and `http.test.ts` checks live and saved Worker HTML before scripts run. |
| LJ-13, LJ-14, UX §5 | `filter.ts` validates saved dates with `validPostingTime` and `validPublication` before paging. Confirmed timestamps lead, then calendar facts, then unavailable dates. Original rows and ID ties are preserved. | `filter.test.ts` covers disagreements, edits, offsets, microseconds, literal prefixes, lower bounds, discovery and ties across pages. `http.test.ts` exercises a jobs 503 with a mixed v1 catalog, identical raw clocks, both pages and the detail side list. |
| WE-1, WE-2, MA-11, tracker, UX §5 | `panel.ts`, `for-you.ts` and `tracker.ts` keep card, pending, mounted, restored and saved labels current without fetching. | `browser/publication.spec.ts` checks names, terms, wrapping, JavaScript-disabled pages, in-page navigation, outage rollover and restoration in a non-India timezone. The Web preview gallery covers both themes on phone and desktop. |

## Combined posting dates and ages · 2026-12-29

[Integration scope, Actions and rollback limits](reports/posting-dates-combined.md).
The two merge commits preserve the crawler and site histories above.

| Requirements | Integrated code | Existing evidence to check on this candidate |
|---|---|---|
| CR-7, CR-17, LJ-11 | Oracle offices and aliases, Phenom routes and dates, partial confirmation in crawl and store | `TestOracleOfficeTowns`, `TestPhenomInvalidPrefix`, `TestPhenomJobPrefixCanonical`, `TestRepostedPhenom`, `TestEmbeddedAndMarkupRepost`, `TestPartialListConfirmation` |
| CR-7, LJ-14, AL-2 | 048 historical exclusions and discovery cutoff in the single-scan visibility view | `TestWorkdayHistoryBeforeFetchAnd304`, `TestPublicationViewDiscoveryBoundary`, `TestPartialJSONBulkCreation`, `TestPublicationVisibility` |
| LJ-13/14, MA-6/7/9/14/15, UX §5 | Pinned age API and Worker, ordinary and ready publication order and saved-list age | `broadReadyPublicationBudget`, `meaningStaysWithinItsLimitsForTwentyThousandJobs`, Worker outage ordering, browser publication and connected API checks |

## Publication evidence in four readers · 2026-12-30

[Reader audit and Actions results](reports/posting-dates-reader-gaps.md). Tests and documentation only. Actions 52604484893 left four SuccessFactors and two Zoho Recruit subtests failing. The four-platform store checks passed. No production coverage was measured.

| Requirements | Path under `crawler/internal/` | Regression evidence |
|---|---|---|
| CR-1, CR-3, CR-7, CR-8, EX-A3, EX-31 | `platform/enterprise/{successfactors,sf_detail,sf_date,sitemap}.go` through `crawl/{run,convert}.go` | `TestSuccessFactorsReaderDates` checks classic rows, detail provenance, locale, unrelated and hidden dates and precision. `TestSuccessFactorsRobotsForbidsServices` checks that sitemap lastmod supplies no fact. |
| CR-1, CR-3, CR-7, CR-8, EX-A3, EX-31 | `platform/{freshteam,jsonld,zohorecruit,keka}` through `crawl/reader_dates_test.go` | `TestFreshteamReaderDates`, `TestZohoReaderDates` and `TestKekaReaderDates` check fixture fields, synthetic conflicts and omissions, precision, warm reads, selected details and age anchors as applicable. |
| CR-7, CR-10, LJ-14, EX-A3, EX-31 | `store/{apply,date_choice,publication}.go` | `TestReaderStoredDates` checks rejection of a future input and stored-only preview of labelled, conflicting, future, edited, relative, unrelated and unlabelled text on all four platforms. |

### SuccessFactors and Zoho reader fixes · 2026-12-30

[Progress and reader changes](reports/posting-dates-reader-gaps.md#progress). The six crawl assertions from the original audit are unchanged. [Actions 52612037213](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52612037213) passed all six jobs on `6b40fb3c`, including those assertions and the added controls.

| Requirements | Path under `crawler/internal/platform/` | Regression evidence |
|---|---|---|
| CR-1, CR-3, CR-7, CR-8, EX-A3, EX-31 | `enterprise/{successfactors,sf_publication}.go` | `TestSFClassicDateScope`, `TestSFDateBoundaries` and `TestSFForwardPublicationIdentity` cover hidden and related elements, conflicting URLs and IDs, script state and localized destination identity. `TestSFDateContainers` checks valid evidence beside navigation and non-job headings as well as isolation from competing jobs. |
| CR-7, LJ-14, EX-A3, EX-31 | `enterprise/sf_publication.go`, `zohorecruit/zohorecruit.go` | `TestSFVerifiedDateFields` and `TestDateOpenedPrecision` preserve full dates, month and year precision, and reject malformed values. `crawl.TestSuccessFactorsReaderDates` and `crawl.TestZohoReaderDates` check actual store input and detail counts. |

### SuccessFactors nested same-title cards

[Reproduction and fix](reports/posting-dates-reader-gaps.md#nested-same-title-successfactors-cards) from `6c3c7622`. The first [test-only run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52614320988) confirmed both a borrowed day and replacement of the selected day with an incorrect repost. That package job failed before the store job was cancelled. [Actions 52615910030](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52615910030) passed all six jobs on `357b39c7` with 25 nested-card cases.

| Requirements | Path under `crawler/internal/platform/enterprise/` | Regression evidence |
|---|---|---|
| CR-1, CR-3, CR-7, CR-8, EX-A3, EX-31, LJ-14 | `sf_publication.go` scopes nested job links before reading detail fields or scripts. | `sf_publication_test.go` · `TestSFNestedSameTitleCard` checks missing and present dates, both field orders, title and location wrappers, month-only evidence, navigation, headings and isolated sibling cards. |

### SuccessFactors plain title and location wrappers

[Actions 52623865566](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52623865566) passed all six jobs on `6dedf347` after 10 of 15 new cases failed on `52708d43`.

| Requirements | Path under `crawler/internal/platform/enterprise/` | Regression evidence |
|---|---|---|
| CR-7, CR-8, LJ-14, EX-A3, EX-31 | `sf_publication.go` carries a foreign same-title link past a location-only group to its sibling date without changing fetch logic. | `sf_publication_test.go` · `TestSFPlainLocationWrapper` covers both field orders, missing and present selected dates, month precision, navigation and separate records. [Diagnostics and checks](reports/posting-dates-reader-gaps.md#plain-title-and-location-wrappers). |

### SuccessFactors wrapper ownership

[Reproduction and verification](reports/posting-dates-reader-gaps.md#successfactors-wrapper-ownership) from `613c62d2`. [Test-only job 162852162147](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52626004653/job/162852162147) failed 34 of the 40 new cases before the fix. [Run 52626539309](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52626539309) passed all six jobs on `000b699e`, including the complete regression matrix.

| Requirements | Path under `crawler/internal/platform/enterprise/` | Regression evidence |
|---|---|---|
| CR-7, CR-8, LJ-14, EX-A3, EX-31 | `sf_publication.go` uses isolated publication parsing to decide whether an unmarked wrapper holds a date. | `sf_publication_test.go` · `TestSFWrapperDateOwnership` checks unrelated metadata, scripts, prose, style classes, edits and deadlines in both orders with and without a selected date. It also verifies structured records, navigation, separate cards and month evidence. |

### Stored missing dates across four readers · 2026-12-30

[Connected recovery tests](reports/posting-dates-reader-gaps.md#connected-recovery-tests) from `65f92570`. [Actions 52628843662](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52628843662) passed all six jobs on `80d7d74c`, including [PostgreSQL store 162861883991](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52628843662/job/162861883991). Tests and documentation only.

| Requirements | Path under `crawler/internal/` | Regression evidence |
|---|---|---|
| CR-3, CR-7, CR-8, CR-10 | `store/reader_recovery_test.go` through `crawl.Run`, `crawl.PublicationBatch` and `store.StoredPublication` | `TestReaderRecovery` seeds undated SuccessFactors, Freshteam, Zoho Recruit and Keka jobs. It checks ordinary reuse, preview, explicit recovery, another ordinary read, list and detail counts, foreign IDs, stored identity, discovery and body preservation. |
| CR-7, LJ-14, EX-A3, EX-31 | `store/reader_recovery_test.go` through `jobs.job_search`, `jobs.published_jobs` and `jobs.published_job_dates` | `TestReaderRecovery` compares source and canonical facts, India day versus UTC search, literal periods, discovery fallback, rejected late evidence, effective timestamp and all three eligibility flags. `TestKekaRecoveryDisagreement` checks the earlier explicit day with repost provenance. |

## Historical Lever creation votes · 2026-12-30

| Requirements | Existing implementation | Synthetic evidence |
|---|---|---|
| CR-7, CR-8, LJ-14, EX-A3, EX-31 | 048 source and canonical snapshots, `creation_day_counts`, `published_job_dates` and store publication preview | [TestLegacyLeverConflicts](../crawler/internal/store/lever_conflicts_test.go) covers 18 pre-048 cases. A disputed legacy job casts zero votes alongside four or five verified peers. Concordant links count once. [Fixture failure 52605135204 and passing run 52606712236](reports/posting-dates-lever-conflicts.md) |

## Ordinary candidate SQL · 2026-12-29

| Requirements | Scope | Regression evidence |
|---|---|---|
| CR-7, LJ-14, MA-6, MA-7, MA-9 | [Ordinary matching](reports/posting-dates-broad-fix.md) | `ordinaryConfirmationParity`, `broadReadyPublicationBudget` and `ConfirmationProbe` compare visibility, stamps, exact candidate order and broad versus small plans with mixed boards. |
| CR-7, LJ-14, MA-6, MA-9 | `MatchingJobsRead.candidates` after watermark and `049_broad_confirmation.sql` select grouped or keyed confirmation within the same private view. | `checkConfirmationPlan`, `compareOrdinaryPlans`, `checkSmallPlans`, migration inventory and existing 20k and 100k service benchmarks. |

2026-12-30 · [Measured results and limits](reports/posting-dates-broad-fix.md#final-measurements)
at `ef9c2a07`. Crawler 52585752974 passed. API 52585753033 passed
visibility, ordered IDs, timestamps, caps and page comparisons, failed
the +42 ms combined scoring delta and skipped connected checks. MA-9
met at 20k, missed at 100k. Small plans avoided the broad scan with
0.011–0.042 ms higher execution medians.

## Java ranking cost · 2026-12-29 to 2026-12-30

[Progress and Actions samples](reports/posting-dates-java-fix.md). Run 52583243464
passed Java parity, heap and latency checks. Four connected last-checked browser
assertions failed after midnight IST. Later workflow steps were skipped.

| Requirements | Path | Evidence |
|---|---|---|
| LJ-14, MA-1/3a/4/6/7/9/12–15 | `Matching.RankingScorer.rank` shares the full score calculation, reuses adjacent equal experience and place inputs and defers card assembly in `MatchingJobs.Ranking.add` | `RankingParityTest` compares whole scores and ranked rows across modes, levels, absent and changed text versions. `meaningStaysWithinItsLimitsForTwentyThousandJobs` measures the existing page, heap and judge budgets before a separate Java loop diagnostic. |

## Connected confirmation ages · 2026-12-30

- **LJ-11 / UX Last checked.** [Progress and connected evidence](reports/posting-dates-midnight.md).
  `JobSeed` records the setup and source timestamps. `confirmation-fixture.ts`,
  `last-checked.spec.ts` and `for-you.spec.ts` check exact IST ages, preview privacy,
  card and detail notes, ranked counts and exclusion across the day boundary.

## Partial details for HCLTech and Yubi · 2026-12-30

[Regression evidence and confirmation trace](reports/partial-detail-review.md). Paths below start at `crawler/internal/platform/`.

| Requirements | Reader | Evidence |
|---|---|---|
| CR-1, CR-3, CR-4, CR-9, CR-17, LJ-11 | `enterprise/sitemap.go` flags repeated sitemap files | `enterprise/sitemap_test.go` · `TestSitemapRepeatedChild` covers identical and reordered files, overlap and distinct locale URLs. `partial_detail_test.go` · `TestHCLTechDetailQueue` checks request order, persisted backlog and retry. `TestHCLTechRepeatedFilesAndClosure` checks a failed recheck, partial confirmations, missed runs and final deletion. |
| CR-1, CR-3, CR-7, CR-8, CR-9, CR-17, LJ-11 | `zohorecruit/zohorecruit.go` | `partial_detail_test.go` · `TestYubiPartialDetail` checks duplicate IDs, a mismatched detail, repeated capped lists, recovery, dates, canonical identity and two complete misses. |

### Listing integrity

| Requirement | Coverage | Evidence |
|---|---|---|
| CR-1, CR-2, CR-7, CR-8, CR-9 | `careerpage/{stories,html,optional}.go` removes local employee stories before identity, date and link proof. Shared budgets and incomplete lists retain their existing rules. | `TestEmployeeStoryBesideOpenings`, `TestLocalStoryBoundaries`, `TestStoryCannotProveDetail`, `TestStoryAmongRequiredLinks`, `TestVacancyWithEmployeeQuote`, `TestStoryDoesNotSpendLastDetailOrClaimKnownID` |
| CR-6, EX-1 | `filter/implementation.go` separates enterprise implementation from routine accounting using duties | `careerpage.TestEnterpriseDutiesFromCard`, `filter.TestSystemIntegrationVersusAccounting`, `TestEnterpriseDeliveryEvidence`, [progress](reports/listing-integrity.md) |
| CR-2, CR-6, CR-7, CR-9, CR-17 | `filter/{implementation,version}.go` pairs purchasing configuration, integrated posting flows and interface repair under rules v6. `careerpage/{stories,reader,html,optional}.go` isolates neighboring stories and versions HTML detail decisions separately from source IDs. | `TestIntegratedModuleDuties`, `TestPersonalStoriesAdjacentToJobs`, `TestStoryNavigationBesideRealLinks`, `TestCareerPriorDecisions`, [cache limits](reports/listing-integrity.md#follow-up-behavior-and-remaining-cache-limits) |
| CR-2, CR-6, CR-7, CR-9 | `filter/{questions,implementation,tech,commercial,occupations,version}.go` checks enterprise delivery combinations and excludes clearly bounded visitor questions from duty evidence. `careerpage/{ui_chrome,stories,html,optional,card_proof}.go` retains duty question headings and excludes employee stories. RulesVersion remains 9. | `TestQuestionsNeverCountAsDuties`, `TestEnterpriseSystemsCombinationDuties`, `TestApplicationRoutesAndVisitorQuestions`, `TestQuoteFirstAndGroupedStories`, `TestStripQuestionsPreservesUnpunctuatedText`, `TestBrandAssistantPanel` |
| CR-1, CR-2, CR-7, CR-8, CR-9 | `careerpage/{html,stories,optional}.go` reads lists and required details through forms without listing UI cleanup. Optional proof retains the older form removal and inline fallback. | `TestFormJobLists`, `TestFormDetails`, `TestListingsWithPageControls`, `TestRejectNonDetails`, [round 2 and retired checks](reports/listing-integrity.md#career-forms-round-2) |
| CR-7, CR-8, CR-9, EX-A5 | `store/{apply,store,clean_end}.go` finds form and footer starts in fresh career descriptions only at compression, preserving original inputs through identity and extraction. | `TestCareerEdges`, `TestCareerKeepsEvidence`, `TestCareerBoundary`, `TestCareerMaterialize`, `TestCareerForwardBoundary`, `TestCareerDoNotCrossEvidence`, `TestCareerSeparatedForm`, `TestCareerUploadAndNavigation`, `TestCareerKeepsTitleAndWorkplace`, `TestCareerStableContact`, `TestCareerProtectCompactCard`, `TestCareerConsentEdges`, `TestCareerApplicationSentences` and [split review](reports/clean-end.md) |
| CR-7, CR-8, CR-9, EX-A5 | `store/{apply,store,clean_start}.go` computes order-independent shared-prefix cuts per `careerpage` board before `cleanCareerText`, keeping full `Plain` for all other decisions and preventing partial-read flapping. | `TestSharedStartCommonClutter`, `TestSharedStartTitleLineRules`, `TestSharedStartProtectedLines`, `TestSharedStartGuardsAndOrder`, `TestSharedStartBoard1000Speed` (74.86 ms under `-race`), `TestSharedStartMaterializeAndHash`, `TestSharedStartPartialNoFlap` and [report](reports/clean-start-shared.md) |
| CR-7, CR-8, CR-9, EX-A5 | Rules 12 display repairs in `jobtext.Stored`, `htmltext.Storage`, `crawl.toStore` and `store.materialize`. | `storedCareerText` in the original career tests, `TestMaterializeDisplayOnly`, `TestStored`, `TestPreserve`, `TestExactPassages`, `TestStorageBoundaries`, `TestComposedStorage`, `TestListCellDisplay` and [report](reports/text-clean-2.md) |

## Post-crawl date check · 2026-12-31

| Requirements | Implementation | Synthetic Actions evidence |
|---|---|---|
| CR-7, LJ-14, SF-4, MA-6 | `cmd/naukri247/main.go`, `internal/store/date_check.go` and `date_compare.go` under crawler | [Operator guide and measurement method](reports/date-check.md). `date_check_test.go` covers comparison boundaries, multiple systems, India midnight, schema and file failures, CLI exits, output limits and resource budgets. F1 and F2 add console priority and coverage aggregation, JSON preservation and deferred losses across version 1 snapshots. |

## Identical openings · 2026-12-31

| Requirements | Implementation | Verification |
|---|---|---|
| LJ-2/3/13/14/15, MA-7/9/11, AL-2, U-11/13/14 | 051 published sibling IDs with +/# preserved, OpeningIndex, OpeningGroups, Jobs, MatchingJobs/Read, AlertPublisher, OutageCatalog, Tracker, Worker filter, panel and For you | MatchingJobsIntegrationTest (selection, visibility, closures, cursors, concurrent refresh, failure and recovery, 100k with 801 groups), AlertPublisherIntegrationTest, TestPublicOpeningMembership, filter.test.ts and connected for-you.spec.ts (direct sibling position, missing group, counts). [Measurements and captures](reports/same-openings.md) |

## Posting age · 2026-12-31

| Requirements | Implementation | Verification |
|---|---|---|
| LJ-14/15/16, CR-7/9, MA-7 | 052_old_jobs.sql, store/old_jobs.go, publication_hold.go, crawl/run.go, cmd/naukri247/main.go | TestOldJobDays, TestOldJobLifecycle, TestOldJobBoardCorrection, TestCutoverReaders, TestCompanyLadderCost/PostingDateUpgrade |
| TR-1/4, U-14/15, coverage | web/src/tracker.ts and render.ts, existing private snapshot response | AccountIntegrationTest.trackerKeepsTheSnapshotUntilSixCalendarMonthsFromActualDeletion and browser/tracker.spec.ts. [Operator commands, measurements and screenshots](reports/old-jobs.md) |

### Selective browse latency

- **LJ-2, LJ-4, LJ-14.** `Jobs.list` counts matching IDs and pages by publication key in one statement.
  `JobsIntegrationTest.selectiveBrowseIncludesCountWithinThreeSeconds` covers two selective searches.
  `browseMatchesOrderedReferenceAcrossFiltersAndMissingBoundary` checks cards, totals and both cursors
  against sorted reference slices. [SQL and CI evidence](reports/list-speed.md).

### All jobs with ready matching and identical openings

- **LJ-2, LJ-14, LJ-15, MA-6.** `Jobs.listSnapshot`, `MatchingJobsRead.readyForScan`,
  `jobs.published_openings` and `Publication.BROWSE_KEYS` share the list snapshot.
  `JobsIntegrationTest` compares ordinary and ready windows, checks grouped counts and
  invalidates ready data mid-request. `MatchingJobsIntegrationTest.broadReadyPublicationBudget`
  times five searches with 100,000 openings. [SQL and results](reports/fast-list.md).

## Application closing day · 2026-12-31

| Requirements | Implementation | Verification |
|---|---|---|
| EX-30, LJ-1/2/3/9/13/14/15/17, MA-7, TR-1/4 | 054_closed_by_date.sql, OpeningIndex, OutageCatalog, existing 043 matching_current and 051 published_openings | TestClosingMidnight, TestPublicationVisibility, TestPartialBoardClosingEvidence, TestCompanyLadderCost/PostingDateUpgrade, ConfirmationProbe, AccountIntegrationTest, JobsIntegrationTest and MatchingJobsIntegrationTest. [Design, preview, rollback and Actions evidence](reports/closed-by-date.md) |

### CR-6 / MA-13 · [Second judge](reports/second-judge.md)

Migration 055, `store/second_judge.go`, `job_roles.go` and `roles/table.go` implement
the optional hold. `TestJudgePreviewReadFailure` covers interrupted reads.
`TestSecondJudge` covers preview, switch, calibration and coexistence.
`AccountIntegrationTest` checks owner access. `TestLeadParity`, `TestRoleRetentionRefresh`
and `TestCompanyLadderCost/RoleRefresh/RoleTable40K` cover returns and refresh cost.

## Job detail without a description · 2027-01-01

U-13 / CR-6 · The crawler and `web/src/render.ts` share `crawler/internal/filter/description_headings.json`.
`TestEmptyDescription` and `facts.test.ts` exercise the same 52 cases. `http.test.ts` covers the empty
truncated response and share metadata. `browser/live-jobs.spec.ts` captures both themes at 360 and
1280 px. See [the job detail report](reports/no-description-note.md).

## Technical titles with blank descriptions · 2026-12-31

CR-6 / D-284 · `crawler/internal/filter/title_only.go` resolves observed uncertain jobs.
`crawl/run.go` uses the same evidence for partial JSON confirmation. The scoped
`reclassify` command includes hidden jobs. `TestEmptyDescription` covers placeholders. See `TestMissingDescriptionEvidence`,
`TestMissingTitleReview`, `TestLaterDutiesDecide`, `TestObservedJSONTitle` and
`TestReclassifyTitleOnly` in the respective packages and [the report](reports/title-only.md).

CR-6 / D-284 follow-up · `TestMissingTitleFamilies` and `TestMissingEngineeringDepartment`
exercise technical grades, exclusions and department context. `TestMissingTitleSample`
checks every public review row and the totals for promotions and openings in Actions.

### Employer posting days · 2027-01-01
CR-7, EX-A3, EX-31, D-238 — `platform/publication_{career,html,fact,state}.go` and
`careerpage/json.go`. Synthetic coverage in `own_page_days_test.go` and
`careerpage/own_days_test.go`. [Offline expectations and checks](reports/own-page-days.md).

D-238 follow-up F1–F4 — `publication_schema.go`, `careerpage/html.go`, employer label
and state readers. See `own_page_followup_test.go`, `careerpage/own_followup_test.go`
and store `TestPublicationHistoryAndProjection` for protection against advancing dates.

CR-7, EX-A3, EX-31, LJ-11 — [Posting labels](reports/date-labels.md), platform
TestJobDescriptionLabelScope, TestCareerLabelScope, Zoho TestEmbeddedDateWithCompleteListText,
store TestDescriptionDayHistory and TestLabelRulesUpgrade, tools/date-labels TestKnownLabels.
### Freshteam reader repair (CR-2, CR-3, CR-6 and empty-board protection)

`crawler/internal/platform/freshteam/path_test.go` exercises the linked ID-only
route and matching canonical identity (TestFreshteamCard28), rejected links and
partial pagination (TestFreshteamPartialPages), empty or unusable lists
(TestFreshteamNoUsableCards) and wrong or ambiguous detail identities
(TestFreshteamDetailIdentity). See [report](reports/companies-freshteam-path.md).
### Phenom display and file evidence, 2027-01-01

- **CR-1, CR-5, CR-8, EX-A2.** [Companies report](reports/companies-ntt-city.md).
  `store.PreviewLocations` and canonical writes share `displayLocations`.
  `filter.PhenomCityText` applies only after acceptance. See `TestPhenomDisplay`
  and `TestFileDisplayParity` for guard cases, other platforms and source hash stability.
  `TestMatchedEmployer`, `TestPhenomFileEvidence` and `TestPhenomReviewOnly`
  cover detail identity, separate corroboration, raw locations and review flags.
  `TestPhenomPreservesExistingCity` checks title and labelled origins against the
  generic parser. `TestPhenomFileEvidence` exercises list and detail through Run
  and JSONL for plain and coded invitations, conflicts, remote and structured
  sites, including India, mode, posting date, Disney and Niveus controls.
  In the same display path, `TestPhenomDisplay` covers marked and damaged state
  labels, case variants, both Hyderabad codes, exact uncoded states after
  diacritic removal, and rejection of lists, wrong codes and invalid suffixes.

## Crawler rules 13 · 2027-01-01

CR-5, EX-A3 — [Joint release](reports/release-three.md) covers labelled days, Freshteam links and NTT DATA invitation cities with reader-to-store repeat checks.
### Crawl database load · 2027-01-01
CR-6, CR-8, CR-9 · `store/reclassify_preview.go` checks publication per canonical
employer job. `TestCrawlEmployerRows` compares the prior cohort and
`TestCrawlEmployerLoad` measures prepared plans and other board reads.
See [crawl database load](reports/crawl-db-load.md).

## Wide places

U-13, CR-5, EX-A2 · Employer place lines and checked towns · migration 059, filter/WidePlace, TestWideRefresh, TestBrowseSpeed, panel-interaction.spec.ts · [report](reports/wide-places.md)

- **AS / AU · 2027-01-02** — Lock now success, revocation and retry on failure in `web/browser/admin-dashboard.spec.ts`. See [last small fixes](reports/last-small-fixes.md).
- **CR-3 · 2027-01-02** — Radancy label and stored day repair in TestRadancyShownDay, TestRadancyShownDayFallback and TestRadancyRereadCorrectsOnlyEarlier. See [last small fixes](reports/last-small-fixes.md).

### Workday employer refusal holds (companies-release-2)

- **CR-2, CR-8, CR-12, D-152.** `crawl/workday_limit.go` orders present boards first and gates new reads across runs. `httpclient/challenge.go` distinguishes bot evidence on a 403. `store/workday_intake.go` persists holds and review beside initial state. `TestWorkdayIntake*` covers refusal order, exact expiry, reset, repeated employers, storage errors and skipped requests and applies. `TestWorkdayListSignaturePersistsIndependentlyOfJobContent` checks marker retention. [Evidence and review procedure](reports/companies-release-2.md)

### Six offline reader checks (CR-2, CR-3, CR-6)

[Reader evidence and validation limits](reports/companies-readers-2.md).
Freshteam TestFreshteamRequiresPublisherIdentity checks the explicit URL
requirement. TestSmartXPublicRoutes and TestSmartXBoundaries cover host,
card, robots and redirect boundaries. Zoho Recruit TestColruytPublicRoutes
checks exact portal, Apply and detail query, host isolation and denied paths.
No company enrollment or change to shared transport.

### Robots outages and tenant cooldowns (companies-release-3)

- **CR-2, 2027-01-02.** `httpclient/{robots_cache,robots_failure,challenge,client,transport}.go`
  → TestRobotsRulesBeforeHTML, TestRobotsPageEvidence, TestRobotsRefreshFloor,
  TestRobotsOutageRestart, TestRobotsLate503SingleAttempt,
  TestTenantCooldown and crawl TestLateRobots. TestWorkdayChallengeStopsFamilyOnly,
  TestWorkdayShareBounds and TestWorkdayIntakePause cover the retained stops and caps.
  [Decision and test evidence](reports/companies-release-3.md).

### Avature career pages (companies-release-3)

- **CR-1, CR-2, CR-3, CR-5, CR-6, CR-7, CR-9, 2027-01-02.** `platform/avature.go`,
  `platform/careerpage/avature*.go`, `httpclient` and `crawl/run.go` → TestAvatureSeed,
  TestAvatureSaved, TestAvaturePaging, TestAvaturePlaceAndTitle, TestAvatureBudget and TestAvatureStops.
  [Offline evidence and candidate seeds](reports/companies-avature.md).

## Crawler rules 14 · 2027-01-02

CR-1, CR-5, CR-7 — [Career page gaps](reports/career-page-gaps.md) covers labelled inline panels, inactive lists, regression fixtures in `careerpage/gaps_test.go` and offline source ID comparison in `crawler/cmd/careercompare`.

## Crawler rules 15 · 2027-01-02

CR-1, CR-2, CR-5, CR-7 and EX-A5 — [Saved career pages](reports/companies-reader-gaps.md).
`platform/careerpage/{placement,vacancy,gaps,panels}.go` → TestExplicitPlacement,
TestLocationBadges, TestBoundedVacancies, TestPreviewYears and careercompare TestSavedReader.
`platform/avature.go` and `careerpage/avature*.go` → TestAvatureSaved, TestAvatureZero,
TestAvatureRemovedDetail, TestAvatureStops, TestReviewedWidget and TestFilteredOffsetsAndStops.
Moving lists and partial reads → TestAvatureMoving, TestAvaturePaging and TestAvatureUnreadableCard ([report](reports/companies-avature-moving.md)).
`store/career_text.go`, migration 060 and `naukri247 career-text preview` → TestCareerTextVisibility.

### Second saved career page set · 2027-01-02

CR-1, CR-5, CR-7 and EX-A5 — [Second replay and remaining gaps](reports/companies-reader-gaps-2.md).
`careerpage/{placement,html,vacancy}.go` → TestVacancyPlaces, TestJobMetadataPlaces,
TestLocationContext and TestVacancyCaptions. `cmd/careercompare` → TestSavedReader
checks both fixture indexes and the expected posting IDs without network access.

### Reviewed Eightfold sitemaps (2027-01-02)

- CR-1, CR-3 through CR-6 and CR-8. `platform/{sitemap,eightfold/sitemap,jsonld/jsonld}.go`
  and `crawl/run.go` reuse complete XML parsing, single-record JobPosting extraction, detail
  signatures and the career-page budget. `TestIndiaTrailingDashes` and
  `TestSavedIndiaCountsBeforeTitleFilter` cover the saved place endings. `TestBangaloreSiteTitle`
  checks that MG and BTP qualify only with Bangalore and stay out of title triage.
  `TestEightfoldNewestAcrossWaiting`
  checks newest-first selection across the backlog, stable ties and invalid or absent lastmod.
  See also `TestReviewedSitemaps`,
  `TestIndiaSuffix`, `TestSingleIndiaPosting` and `TestEightfoldMapBudget`.
- CR-2, CR-12 and CR-13. `httpclient/{career,transport}.go`, `crawl/{cohorts,eightfold}.go`
  and `store/{workday_intake,apply,store}.go` enforce Qualcomm request scope, one shared
  queue, separate daily slots and persistent pauses across both readers.
  See `TestQualcommNeverRequestsAPI`, `TestEightfoldPauseAndReview`, `TestEightfoldDetailStop`
  and `TestEightfoldIntakeSurvivesApply`. [Report](reports/companies-qualcomm.md).
