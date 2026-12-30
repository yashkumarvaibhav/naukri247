# Combined posting dates candidate

## Progress

2026-12-30 · Test-only follow-up from b37955fe. The two failures below
reproduce the outdated fixture assumptions. First follow-up SHA
`e454188997dc4dc0386ed478da2336134ed44148` passed web 52643801374.
[API 52643801376, accounts 162911868593](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52643801376/job/162911868593)
failed two timing gates (383 tests, 2 failures, 0 errors). [Artifact 18197695007](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52643801376/artifacts/18197695007)
shows ordinaryConfirmationParity passed including the Workday demotion.
Ready 2057, 1770, 1559, 1554 ms gave 1664.5 median against ≤1500 at
measureBroadReady:1773, preventing the 2,065-board comparison. Ordinary
3145, 3012, 2994, 3010 gave 3011 median. MA-14 at measureCombinedPages:3993
was +42 against ≤40 (off 517,530,516,523,557,538 and on 558,559,595,566,584,580).
MA-12/13/15 deltas +17/+17/+1/0 passed. Connected tests skipped.
Crawler 52643801394 still running when the new tests were prepared.

Group the unchanged ready assertion and full comparison with assertAll to
retain both results on a timing failure. Separate the migration and history
diagnostics and record the verified connected result per theme and clock.
Combined verification pending.
The shared studies now accept max(version) >= 048 with the original historical
checks intact. The small and broad fixtures give dated synthetic jobs explicit
jsonld.datePosted instants with India dates. Generated broad rows use their
insert clock for discovery so the newest instants cannot postdate discovery.
Both layouts still compare every position directly. A separate case checks
the newer legacy stamp on 100001 first, then its demotion behind 100003
after a bare Workday link. The connected browser checks the two returned
matches as well as the two displayed cards on both sides of midnight.

### Original candidate

2026-12-30 · Starting at d9387efb (contains b040d921), merged the six
pinned commits with git merge --no-ff in order. Only TRACEABILITY conflicted.
Kept both sections in all four conflicts. All three Actions runs used
`5576cd95b0b907e597666d5e9bd078831a2ad9a1`. **Blocked on API ordering and shared preview.**
[Web 52640932562](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52640932562)
passed preview and release-gate-probe. Both landing-only jobs skipped by design.
[API 52640932500, accounts 162902265999](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52640932500/job/162902265999)
failed in API suites and fresh schema migrations. The connected browser checks
were skipped. [Crawler 52640932545, store 162902266604](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52640932545/job/162902266604)
failed only the shared studies. Build, crawl, samples, lint and other passed.
The original shared preview expected the highest recorded version to be 048
after Migrate, although this candidate also installs 049.

| Second parent | Merge |
|---|---|
| dbb9af34 | 09461853 |
| 0e9ac6b8 | b4fea175 |
| f5a289f0 | 50a2c2b4 |
| 90d885a4 | bf83e82a |
| 3e2d3e1f | ffca0329 |
| bd99a41f | 7b6f7246 |

## Scope

The additional TestReaderRecovery absolute cases use the existing synthetic
Freshteam instant and Zoho Recruit calendar day. Check a positive batch ID,
both stored facts, public projection, identity, discovery and content, undo
exactly one row, recheck the original NULL dates and preview again before
ordinary recovery. No product edits beyond the merges. Push the whole stack
together so all three task workflow path filters see their changes.

## Original store evidence

Store finished in 736.321 seconds without a timeout. The separate
[samples job 162902266846](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52640932545/job/162902266846)
passed TestCompanyLadderCost in 58.65 seconds including ReextractWithVectors
in 5.70 seconds. No changes to the test, timeout or slow inserts.

Both TestSharedPreviewCutover (3.50 s) and TestSharedPreviewEqualEdits
(7.08 s, both numeric and hexadecimal controls) failed with
`048 captured both histories failed: <nil>`. The common predicate at
shared_preview_test.go:160 requires max(version) = '048' after all
migrations. That conjunct is false with 049 installed. The compound
failure cannot independently establish the history counts or contents.
The 047 setup ran. Later review, stale response, apply and undo assertions
remain unverified on this SHA. The initial run left that predicate intact.

The nonverbose store command completed with only these failures. On that
basis the Freshteam and Zoho Recruit apply/undo paths, cutover checks below,
legacy writer guards and migration inventory passed in the disposable
Actions database. There are no individual success timings for those tests.

## Migration and rollback boundaries

- `TestCutoverMigration` starts at 047 as the restricted crawler. A late
  SQLSTATE 42P13 inside 048 must leave the catalogue, ledger and rows intact.
  Clean migration and a second pass compare original rows, catalogue, version
  ledger and history including xmin. `TestFreshExtractionMigration` checks
  the full ordered inventory through 049. The 049 view replaces the private
  ordinary candidate definition without rewriting stored jobs.
- `TestCutoverInterruptedVersionRecord` interrupts the separate marker
  insert (P0480). The committed 048 objects and triggers are already active.
  Retrying must preserve history. A previously recorded development version
  is skipped, so editing a recorded migration cannot upgrade it.
- `TestCutoverReaders` compares the old view contracts, grants and four
  rows across two passes. Before grants and after transactional rollback it
  expects six reads to fail with 42501. The staged API receives SELECT on
  exactly 14 companion columns and EXECUTE on creation_day_threshold().
  The role proof rejects table-wide reads, writes, grant options, private
  relations, the batch sequence and undo execution. Only one of the four
  synthetic rows should qualify under the staged filter.
- A Worker revert needs a compatible API serving the older copy. Keep ingestion
  and digest delivery paused across incompatible transitions. Legacy reads
  can still treat edits as postings. Application rollback leaves grants,
  timestamps, history, triggers and saved copies in place. Drain readers
  before revoking access. Reverting ordinary SQL stops opting into 049 once
  transactions drain. Restoring the old view requires a forward migration.
  Guarded batch undo only restores unchanged reviewed writes. It cannot
  reverse unrelated legacy writes or downgrade the schema. No live downgrade
  or release was attempted.

## Original API failures and measurements

[Surefire artifact 18195167908](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52640932500/artifacts/18195167908)
on the code SHA above. Maven reported 383 tests, 2 failures, 0 errors and
0 skipped. Both failures were in MatchingJobsIntegrationTest (63 tests).

- `ordinaryConfirmationParity:1501` reached ConfirmationProbe.checkFixtures.
  All 11 IDs matched as a set, all checked values were null. After the first
  four positions the actual order puts 100002, 100001 and 100015 ahead of
  100006 through 100003. Those last four are precisely the Workday additions.
- `broadReadyPublicationBudget:1657 → measureBroadReady:1760 →
  compareOrdinaryPlans:1841` failed ordered ID equality after adding 2,048 boards
  and 98,304 sources. Both layouts matched 100,000 ID/confirmation pairs
  between 040 and installed SQL. All original 100,000 positions matched on
  17 boards. On 2,065 boards the sets still matched but 99,436 positions
  differed, starting at position 565 (expected 198282, actual 199903).
  The comparison reuses the order from before the source additions.
  In 048, capture_legacy_dates revisits bare Workday attachments and
  legacy_job_candidates can assign first_seen to uncorroborated dates.
  This is a plausible interaction with the fixture's assumption of unchanged
  evidence. Neither a product defect nor a fixture-only cause is established.
  No fix, assertion change or rerun.

### Matching and companion reads

All timings in ms. MA-9 uses <800 at 20k and <3000 at 100k.
The ready 100k median also has a separate ≤1500 assertion.

| Workload | Samples | Assessment |
|---|---|---|
| 20,005 eligible, 20k ordinary / ready first page | 360 / 169 | Both below 800 |
| 100k ordinary, 17 boards | 1897, 1861, 1862, 1847 | Median 1861.5, all below 3000 |
| 100k ready | 933, 911, 830, 792 | Median 870.5, both limits met |
| 100k ordinary, 2,065 boards | No service samples | Ordering failure before timing loop |
| 100,005 eligible ready | 791 | Ranked exactly 100,000 |

The 20k projection took 45, candidate reads off/on 293/116, seek 10,
browse 160. At 100k the verification scan took 720 in six statements.
The ready fixture had 100,000 distinct candidates, verified LJ-14 order
and 40 unique slugs over two pages. Four first pages allocated
1,058,051,720 calling-thread bytes for ordinary matching and 1,054,471,976
for ready matching. Standalone
installed candidate reads took 2024 and 2006 on 17 and 2,065 boards.
These exclude service work. The mixed service median remains unknown.

SQL diagnostics from publication-room-plans, keyed and comparison, in ms.
Listed control 103.864, ready 532.343, keys 326.235, companion 199.930,
ready allowing nested loops 684.540. One and twenty IDs took 0.282 and 0.670 respectively. Neither plan
scanned job_sources sequentially.
These are separate measurements with no independent MA-9 page gate.

| Boards and view | Candidate | Point median of 5 | Range median of 5 | Changing keys median of 5 | Range with companion |
|---|---:|---:|---:|---:|---:|
| 17, 040 | 1840.719 | 0.085 | 0.234 | 0.259 | 292.159 |
| 17, 049 | 1702.267 | 0.108 | 0.286 | 0.294 | 297.486 |
| 2065, 040 | 12571.959 | 0.087 | 0.259 | 0.303 | 354.313 |
| 2065, 049 | 1813.922 | 0.104 | 0.280 | 0.333 | 349.947 |

### Scoring at 20k

| Gate | Off ms | On ms | Fastest on minus fastest off | Limit ms |
|---|---|---|---:|---:|
| MA-12 meaning | 328,330,336,337,345,348 | 336,337,338,341,344,360 | +8 | <100 |
| MA-13 role labels | 344,341,333,342,324,333 | 336,338,350,352,354,357 | +12 | ≤25 |
| MA-14 combined | 337,344,336,336,351,342 | 358,365,352,352,362,367 | +16 | ≤40 |
| MA-15 judge page 1 | 357,360,371,357,353,353 | 355,361,360,356,372,355 | +2 | ≤20 |
| MA-15 judge page 16 | 10,9,12,10,10,9 | 10,10,10,10,10,12 | +1 | ≤20 |

All five passed. RankingParityTest also passed (1/1). During background replacement the six pages took 389,
502, 459, 403, 408 and 474. Vectors plus table held 9.7 MB, rising to
14.07 MB after replacements (≤15). Reload plus 64 lists held 33.91 MB
and combined scoring 33.89 MB (≤35). After background work 13.7 MB (<25).

API role provisioning rejected all four unsafe PUBLIC grant classes. The
crawler migration and owner grant steps passed. Surefire recorded passes
for publicationGrantsAreColumnOnly, missingCompanionCannotLowerTheVisibleMaximum
and onlyTheOriginalMatchingFieldsAndAReadinessFlagAreGranted.

## Reproduction and verification

Local work used repository inspection, Git and Actions evidence only.
No local builds, tests, database or live sources. The existing push workflows
ran the synthetic suites, including Go store with -race and -timeout=25m,
Maven verify with -Xmx384m and web preview. API measurements used
PostgreSQL 18.7, JIT off and work_mem 4 MB.

```sh
git push -u origin HEAD:refs/heads/task/posting-dates-candidate
gh run list -b task/posting-dates-candidate --limit 3 --json databaseId,headSha,conclusion,workflowName
gh run watch 52640932545 --interval 35 --exit-status
gh run watch 52640932500 --interval 35 --exit-status
gh run watch 52640932562 --interval 35 --exit-status
gh api repos/{owner}/{repo}/actions/jobs/162902266604/logs | grep -E 'FAIL|_test.go:' | cut -c1-245
git diff --check d9387efb
```

Initial watches used 45 seconds, resumed watches 35 seconds on the same IDs.
Inspected the API job, publication reports and JUnit XML in memory. Checked
all six second parents and compared added traceability lines against the
merged file. The subsequent report and traceability push is outside the three
task path filters. No rerun, PR, release or change to the gates.
