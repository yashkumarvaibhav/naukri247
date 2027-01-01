# Prepared All jobs order

## Progress

### 057 prepared search speed

The two supplied live plans spent 32.46 ms and 9.22 ms finding the matches
(1,003 and 991 shared blocks). Total execution took 469.64 ms and 770.40 ms
(242,168 and 404,153 blocks). Both probed 3,771 candidates individually.
The role scan joined 26,347 predictions to jobs and returned 1,916 **permitted**
unsure IDs. It ran once for Java and three times for internship. Each plan
also looked up 1,061 legacy creation voters 21 times (67,348 blocks).
Single-client samples included a 1,191.3 ms experience outlier. The slowest
of the three synchronized clients reached 2,145.3 ms for field.

057 replaces three security-barrier views and private browse_changes
in place. Each evaluation of browse_changes reads the journal heap once,
then expands only the distinct affected boards and companies. No new relations,
grants, triggers, indexes, write columns, builder changes or API flags.
The verifier also checks barrier options. The same journal, generation,
row-count, threshold, privilege, maintenance and change-limit checks as
056 certify the candidate lists. Only unchanged IDs present in browse_order
and within their inclusive India-day deadline can pass from that table.
Changed siblings, including newly released ones, must pass published_jobs.
Recompute the minimum visible ID and drop groups smaller than two.
Structural edits or incomplete certification select 051. The API retains
its existing fallback and snapshot checks.

Cards and labels remain live. For unsure rows published_jobs tests
membership in the enabled, positive-domain role set. Its candidate row
already carries the unsure flag and passes the 054 deadline, so this
avoids joining the role set back to jobs. The date view checks the current
ID in hidden_tech_picks. Only eligible creation dates consult the set of
clustered company-days.
The vote definition, including legacy and expired votes, is unchanged.
Account omissions, representative choice, ordering and cursors stay in
the original query.

**Actions comparison.** TestBrowseSpeed runs the rollback script and 057 in
one rolled-back transaction on PostgreSQL 18. It checks the 41,853 jobs,
40,209 roles, 43,081 sources, 7,612 holds, 26,308 public jobs, 3,771
candidates and 841 groups with 2,326 visible members. It includes 1,916
role recoveries and another 1,916 role rejections, wide descriptions and
1,061 legacy voters across 769 dates and 99 current voters. The test sets random_page_cost to
1.1 to model cached index probes and clears bulk-load events before the
forced full build. The adapted comparison SQL uses empty temporary
action and application tables in the isolated store database. It compares
the packed 21-row window, totals, exclusions, member arrays, card facts,
date evidence and every ordered ID against the ordinary answer on both
versions. The separate API tests exercise real grants and user state.
Time is one prepared execution with JSON packing. Buffers are root shared
hits plus reads from a separate EXPLAIN ANALYZE with timing off.
Only 057 is subject to the 60,000-block ceiling.

[Store-2](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53153863497/job/164598952111)
passed all eleven comparisons on `fa9b92d08156377d919932cd41effde284cbb057`.
The synthetic baseline is heavier than the live plans by 16% for Java
and 9% for internship. CI checks that the old jobs_pkey loop counts
cover at least 21 × 1,061 legacy lookups plus one or three sets of
26,347 role lookups respectively. Observed loops fell from 56,233 to
63 for Java and from 108,927 to 64 for internship. These are fixture
measurements only. Live latency alone and with three clients remains open.

| Search | 056 blocks | 056 ms | 057 blocks | 057 ms |
|---|---:|---:|---:|---:|
| none | 440,333 | 248.35 | 13,697 | 76.78 |
| one word | 280,998 | 155.57 | 8,831 | 45.88 |
| two words | 280,999 | 157.14 | 8,832 | 46.83 |
| three words | 281,000 | 159.39 | 8,833 | 52.33 |
| no match | 191,026 | 113.40 | 7,773 | 46.59 |
| field | 281,000 | 158.77 | 8,833 | 46.92 |
| fresher | 440,345 | 240.01 | 13,709 | 64.52 |
| experience | 440,333 | 246.23 | 13,697 | 74.49 |
| type | 440,334 | 238.13 | 9,462 | 57.21 |
| field+fresher+type | 440,337 | 236.36 | 9,463 | 60.41 |
| word+field+fresher | 440,345 | 235.40 | 13,709 | 62.35 |

With both versions journaling, the median of three batches of 40 concurrent
sites × 50 jobs was 3.797 s on 056 and 3.696 s on 057 (ratio 0.974,
limit 1.10). The ranges overlap. Each site edits a title and advances all
confirmations across midnight. These timings exclude preparation.

All seven [crawler checks](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53153863497)
passed. Only the benchmark changed after the installation code at
`abc4573ddcda0a1afc4800516d9d515e137c7caa`, which passed
[crawler](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53149234208),
[ops](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53149234189)
and [API](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53149234383).
[Core](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53149234383/job/164584573058)
passed 416 tests with zero skips. The 100,000-job fixture with 2,000
pending edits took 461.42, 506.67, 432.90, 448.10, 408.39 and 443.63 ms
in the six-search order below. Builds and tests ran only in Actions.
Used `gh run watch <run-id> --interval 60 --exit-status` for each run,
retrieved the job logs and checked `git diff --check 4aac3820`.

The [test-only push](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53145602397)
was superseded. On `68f778ce1fcce8dadd33d35d4cd48ed28a23d984`,
[store-1](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53146130178/job/164574722158)
and [samples](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53146130178/job/164574722475)
found that using correlated EXISTS for both views caused 22,900 index
lookups on ordinary counts. Store-1 measured 169.178 ms with roles
off against 162.330 ms allowed. The hashable card predicate fixed this.
[Store-2](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53146130178/job/164574721857)
also reported a short moderation reason and a standalone fixture SQL
writer. The fixture now takes the writer lock in test code and supplies a
valid reason. The initial one-day distribution understated the old cost
(139,138 Java and 161,331 internship buffers).
[API core](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53146983379/job/164579302640)
on `8c132429e802caa193028491aef3dba08ddb49b5` measured 861.89, 801.82
and 804.64 ms against the separate 800 ms pending-edit budget. This
motivated the journal change. The baseline fixture also now spreads
legacy voters across the heap instead of using consecutive low IDs.

**Installation from 056.** Keep API 19e716f4 and crawler 4aac3820.
Use the existing authenticated connections from the repository root.
Run the first command as jobs owner and the second as the website login.

```sh
psql -X -v ON_ERROR_STOP=1 -1 -f crawler/internal/store/migrations/057_prepared_speed.sql
psql -X -v ON_ERROR_STOP=1 -f api/verify-publication-role.sql
```

The version marker commits with the views. The two-second lock timeout
aborts a busy install. Retry the whole file in a quieter window.
A generation mismatch sends reads to the ordinary path. As crawler run
`naukri247 prepare-browse` and require `browse prepared=true`. As API run
`SELECT complete,live_regroup FROM jobs.published_browse_status` and require
true,false for measurement. Repeat preparation if a concurrent structural
change intervened. Run the eleven release comparisons alone and with three
synchronized clients. No live connection or deployment was used here.

**Return to 056.** Keep the 056 crawler as the migration runner so 057
will stay removed. Before any later migration, as jobs owner run
`psql -X -v ON_ERROR_STOP=1 -1 -f ops/rollback-057.sql`. This restores
040 cards, 048 dates with 054 open_jobs, and 056 opening membership and
journal expansion. It removes only marker 057. Repeat the verifier, preparation, status and
comparison steps above. No truncation, journal clearing or grant changes.
TestBrowseSpeedRollback exercises a blocked install, rollback, reinstallation,
repeat application, date expiry and moderation before refresh.

### Joined with 19e716f4

Merge `1e555261021f18df27f6199c8b30dbe8afda50e3` joined `ee032350` and `19e716f4`.
The only conflict was at the top of TRACEABILITY. Both sets of entries appear once.
No silent conflicts found. Compared CLI dispatch, usage and apply hook, LJ and CR/EX
requirements, traceability, and reader and store changes since `5281450f`.
Main changed the values written to canonical jobs, including domains, apply_by
and description, with no API or publication schema changes. RulesVersion remains
12. Only 056 follows 055, byte-identical to `ee032350`.

All checks passed on `109e38135b1af4988f0d8e3a81c24308fe3f9ab4`
([crawler](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53125465394),
[API](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53125465270),
[web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53125465272)).
[Store tests](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53125465394/job/164509992127)
in `crawler/internal/store/browse_test.go` check the journal and compare prepared
IDs with `published_jobs` before and after refresh. `TestBrowseClosedMark` (83)
removes a keep changed to drop with empty domains. `TestBrowseWithoutText` (99)
adds a reclassified title with empty text. `TestBrowseLastDay` (121) journals
the extracted deadline and verifies expiry at India midnight without another write.

[API core](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53125465270/job/164509991904)
measured the 100,000-job fixture with 2,000 pending changes. All six passed the 800 ms limit.

| Search | ms |
|---|---:|
| All | 556.41 |
| synthetic engineer | 587.43 |
| repeated apprentice | 551.27 |
| Software IT, 1–4 years, known, full-time | 509.69 |
| 1–4 years, known | 508.88 |
| missing term | 559.88 |

### Before the merge

The earlier code SHA was
`8f482663b0816b5eff53e2718368afcbeb2a7d83`.
[API core](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53093203293/job/164411320856)
passed all 416 tests with zero skips. The first
[mobile development job](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53093203293/job/164411320898)
hit the 30-second timeout in `browser/profile.spec.ts:34`.
The [mobile retry](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53093203293/job/164416061105)
passed on the same commit. [All six API jobs](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53093203293)
finished green. The retry carried forward the same core log, so the
benchmark below represents a single measurement series.
The [crawler run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53089247728)
passed all seven jobs on `73dd7a75`. The crawler tree, including 056, is
identical on the final code SHA. API-only changes did not trigger another
crawler run. Builds and tests ran only in Actions. No deployment or
crawler scheduler change.

```sh
gh run watch 53091249473 --interval 60 --exit-status
gh run watch 53092954909 --interval 60 --exit-status
gh run watch 53093203293 --interval 60 --exit-status
gh run rerun 53093203293 --failed
gh run watch 53093203293 --interval 60 --exit-status
git diff --check c514bb8e
```

## Measurements with 100,000 jobs and 2,000 pending changes

[API core](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53093203293/job/164411320856)
prepared 100,000 IDs in 3,796.10 ms. The test advanced first_seen_at by one
second for IDs 100001 through 102000, confirmed all 100,000 IDs remained
available and ran these searches before refresh. Each time includes count,
grouping and first page. Each row is one measurement.

| Search | Cards after grouping | ms |
|---|---:|---:|
| All | 98,101 | 711.90 |
| synthetic engineer | 97,276 | 741.81 |
| repeated apprentice | 801 | 650.43 |
| Software IT, 1–4 years, known, full-time | 9,757 | 662.88 |
| 1–4 years, known | 9,856 | 625.73 |
| missing term | 0 | 634.94 |

Five additional unfiltered calls took 677.75, 712.30, 693.26, 684.43 and
694.77 ms. Median of the last four was 694.01 ms. Each read the prepared
opening view once and returned 100,000 openings across 98,101 cards.

[Store-2](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53089247728/job/164396705470)
on `73dd7a75` separately measured 40 concurrent site clients with 50 jobs each, one
title edit per site and all confirmations advancing across an India day.
Median elapsed time over three batches was 4.372 s with triggers and
4.555 s without. The sample ranges overlap. ApplyBoard still serializes
writes. Each measurement covers the entire batch.

For comparison, the [previous API baseline](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53089247730/job/164396706076)
measured 344.31–445.60 ms for the same six searches and the [previous writer run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53059102386/job/164299395637)
measured 5.167 s with triggers and 5.191 s without. Different Actions runners
and short samples preclude a claim of improved throughput.

## What is prepared

Migration 056 is optional. It stores one private row per published ID at
preparation time. The public barrier exposes only the ID, filter columns,
combined lowercase search text, publication order and two representative dates. The API reads current
opening families, hidden actions, saved or tracked jobs, the totals and up to
21 current cards together. It uses the same LJ-14 projection for returned
cards on all three paths. No descriptions, links, account IDs or scores go
into the preparation. Ready matching remains independent.

### Prepared access and fallback

`Jobs.PREPARED_GATE` is the single list of 056 dependencies. One statement
reads status and names all 17 columns of the three 056 views, including
inactive filters and both membership columns. PostgreSQL resolves the
columns and checks SELECT permission even for the zero-row projection.
It does not need to fetch order rows or families for this check.

Missing views, missing columns, denied access and probe exceptions skip
both prepared and ready reads. The ordinary query uses live 051 membership
when available. A healthy gate reporting `complete=false` retains the
existing MA-6 choice, as does disabling preparation. A prepared page that
loses access or no longer has a counts row falls back to ordinary keys.
Only the final outcome is counted. The separate 051 probe still controls
whether membership is available at all.

The integration test captures the actual fully filtered grouped SQL and
the gate. It creates a view for each in a rolled-back test transaction
and compares PostgreSQL's resolved relation and column dependencies via
`pg_rewrite` and `pg_depend`, excluding the common publication views.
A second test discovers the granted columns from the catalog. With ready
enabled it revokes and restores each grant separately, then temporarily
renames each view. It checks the saved representative, counts, live 051
read and absence of a prepared page on fallback.

### Request time limits

The three-second JDBC timeout applies **per statement**. There is no
end-to-end deadline in `Jobs.list`. The longest route has seven timed
statements, a nominal **21 seconds** of SQL timeout allowances. These
include `SET LOCAL jit = off`, the 051 probe and the 056 gate, followed
by at most four more statements. Those four are either the two MA-6
probes and two page attempts, or up to two prepared attempts and two
ordinary attempts. Each page path allows one grouped read and one
individual retry. The two routes cannot stack. A failed 056 gate goes
directly to at most two ordinary attempts, five statements in all
(15 seconds nominal). Connection acquisition, transaction and savepoint
operations, cancellation, network delays and application work can make
wall time longer. The timeout allowances give no hard maximum for the
HTTP request.

### Opening membership

Every refresh repeats the identity part of 051 once for the whole catalog,
including on incremental builds. The private state holds arrays of candidate
IDs, including siblings currently hidden. The column-granted security barrier
`published_browse_openings` checks each candidate against current published jobs,
drops groups smaller than two and computes the minimum **visible** ID. Only
that ID and visible members leave the barrier. The role also needs both 051
columns. The view converts private JSON IDs to bigint before the barrier lookup so
that the equality can reach the job index. A structural edit switches grouping to live 051 for the whole request
until the next build. Account exclusions and filters precede representative
selection in either case.

### Review findings

Test-only commit `5067bba2250dff3ddfe658205f72b43f54c0cab8` failed in
[API core 164403067579](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53091249473/job/164403067579).
The page depended on 17 columns while the previous gate covered only two
(JobsIntegrationTest.java:1633). Revoking only SELECT(group_id) on
`published_browse_openings` split the saved pair at line 1645.
The final core job passed both tests, including all 17 single-grant
withdrawals and the three missing-view cases. The fixed-search mutation
test and prior probe, grouping, snapshot and counting tests passed too.

Test-only commit `bf832ecd3eb301abdaf0667db052f51e1b4d62bf` failed in
[API core 164337670805](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53070829066/job/164337670805).
The 100 ms lock timeout escaped the status probe at JobsIntegrationTest.java:1566.
A real division by zero injected at the 051 permission query escaped at line
1584. With only SELECT(live_regroup) revoked the saved pair returned two
cards instead of one at line 1614. The repair isolates both probes and
checks both 056 status columns before attempting grouped membership.
All three pass in the final API core run. The locked probe falls back to
ordinary keys with one card for two openings. A failed 051 probe returns
individual rows. With only the metadata grant missing, the saved sibling
still represents the pair through ordinary 051. A failed 051 read there
returns two individual rows. Restoring the grant restores prepared grouping.
Each tested fallback or restoration records just its final outcome.

Regression commit `0fc201e5cd97d527e3c6957870322bd646e14b58` ran before
the repairs. [Store-2](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53064287286/job/164316435830)
lost the pair after the candidate edit at browse_test.go:246. Both the
committed journal deletion and same-count edit left complete=true at line
313. Their rollback controls passed. [API core](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53064287287/job/164316436540)
propagated the injected division by zero from 051 at JobsIntegrationTest.java:1515.

The regression checks cover a clean genuine duplicate pair, split, merge
and recovery. The maintenance tests observe B blocked by A, commit another
source edit while B waits, and compare visibility after rollback or rebuild.
The API tests commit an edit between the privilege probe and failing group
read. They check the original snapshot, literal search characters, filtered
individual results, the next healthy request and one final outcome. A
separate comparison changes title and job type while prepared rows are
pending, checks both old and new filters against ordinary results, and
exercises ready, ordinary and denied base reads.

* The 100,000-job benchmark times only `jobs.list`. Building the fixture,
  preparing the order and committing 2,000 edits all finish before it starts.
  [The failing core job](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53047885479/job/164263299813)
  measured 992.72 ms for synthetic engineer. The fix moves 051 candidate
  discovery and search text assembly out of the scan, evaluates date
  acceptance once per changed row and binds each literal substring once.
  Visibility checks remain in the page statement. All six requests passed
  the unchanged strict 800 ms limit. `TestPublicOpeningMembership` compares both views through
  the API role across moderation, title, hash, employer and location edits.
* A warm browse family could outlive a split, merge or newly eligible
  sibling. The catalog timestamp and hold revision need not change for
  these writes. Concurrent cold loads could also give another request no
  families. All jobs now checks membership in the page statement.
  Other consumers retain the ordered cache.
* A repeatable-read snapshot can predate a moderation TRUNCATE but see
  the empty replacement table on first access. Its snapshot cannot see the
  reset event. [TestBrowseTruncateDuringSnapshot](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53050832782/job/164272676545)
  reproduced three ordinary IDs versus two prepared with complete=true.
  Status now compares the snapshot's pg_class file numbers with the current
  relation mappings. A mismatch forces fallback. The page statement holds
  read locks while checking the inputs and selecting results.
* An edit to the private candidate arrays can split a real pair without
  changing any job count. Updating candidates now invalidates the singleton.
  The prepared opening view uses live 051 and the next fill rebuilds the pair.
* A destructive journal edit could wait for a fill, miss the newly inserted
  singleton and leave a hidden job certified. Private order mutations, journal
  updates, deletes and truncation, and candidate updates take the builder's
  advisory lock before changing rows. Afterward an upsert marks row_count
  as −1 even for same-count changes. The unique index reaches the replacement
  row or rejects a conflicting stale snapshot. Only the builder deletes the
  marker and inserts fresh state. Rollback undoes the invalidation. Source
  inserts into the journal never take this lock.
* A successful privilege check does not guarantee a successful 051 read.
  Grouped page attempts now have a savepoint inside the list snapshot.
  A data-access failure rolls back that attempt and retries the same order
  path once with individual jobs and fresh arguments. The next request
  checks grouping again. Failure of the underlying list still propagates.
  Lost 056 access takes the ordinary path with live 051 grouping.
* A committed write or date rollover formerly removed the fast path for
  every request. Deadlines now age out separately. Committed changes replace
  the affected rows in the query until the next successful refresh.
* A source-only legacy record does not directly feed 048. Neither a role's
  input vector nor an automatic policy toggle is itself a visibility gate.
  The resulting role, canonical evidence and hold writes are the gates.

### Consistency and refresh

Source statement triggers append old and new identities in the writer's
transaction. No client call, contended counter, foreign key or lock on the
prepared rows is added to the source writer. A reader deduplicates the
committed IDs, removes those rows from the prepared set and unions current
published rows for those IDs. A missing current ID contributes nothing.
The changed-ID set includes all affected cached creation voters, even when
the changed vote came from an unpublished job. Group selection happens
after eligibility and filtering. Publication, account actions and the
current page use one read-only repeatable-read snapshot.

The builder tries advisory key (247,56) and returns false immediately if
busy. It takes no matching or crawler advisory lock. The DELETE of journal
events and the selection of affected IDs and status are in the same
data-modifying CTE statement. A transaction that started earlier but
commits later leaves its own rows for the next request. No numeric cutoff
or timestamp guesses commit order. Rollback restores both old keys and
events. Readers retain their old tuples while the builder works.

If at most 5,000 distinct IDs need recomputation and at most 50,000 journal
rows are pending, the worker reprojects those IDs and advances eligible
confirmation deadlines in a set update. A still-open row whose source only
advanced needs no new filter or posting keys. If already absent or past its
cached deadline, check publication again. At midnight, the inclusive
minimum of apply-by and the longest qualifying confirmation controls the
remaining rows. The newest qualifying confirmation for display can differ
from the one with the last deadline.

Missing state, changed schema versions, a reset, a future build day, a
different cluster threshold, a row-count mismatch or either limit forces
the ordinary/ready query. The next worker does a full build. If the worker
never runs, the post-check hook still runs after successful matching checks
with apply. If neither runs, the bounded merge remains available until a
limit or reset, then searches stay on fallback. Journal growth continues
until a successful drain. The API never refreshes data.

The mutation test compares all prepared filter columns, search text, order,
verified day and discovery day against published jobs and Java publication
keys both while dirty and after rebuilding. It transfers a confirmation
between two jobs, changes experience bounds, breaks and restores month
confidence, changes the fresher reason and switches from a valid to an
invalid publication month. One fixed search also checks a ten-day source
moving from Greenhouse to Workday, a minimum-only year edit and a
maximum-only month edit that invalidates and restores the month pair.
Each step compares the same search against ordinary results before the
edit, while dirty and after refresh. The store test independently reaches 5,000
distinct IDs and 50,000 repeated events, checks that the next event in each
case closes the public view, and verifies recovery after preparation.

## Inputs and coverage

| Input | How a request sees it |
|---|---|
| Canonical ID, company, posted_at, first_seen_at, date_fact | All jobs table DML records both identities and both company/India-day keys. 048 binds evidence and 056 applies the same acceptance, precision, discovery and microsecond ordering as Publication. |
| Country codes, remote scope, unknown location, domains, tech_unsure | All canonical writes enter the journal. 032, 040, 048, 049 and 054 remain authoritative. |
| Title, locations, job type, experience bounds, details, fresher flags and employer evidence | Canonical edits replace the filter keys, including lowercase title, company and locations joined with newlines. The 21 cards read the current published fields including fresher tier and reason. |
| Company name or ID, board platform or ID | Parent UPDATE records changed keys. Resolve dependents at read time. A new parent alone has no jobs. FK constraints require dependent changes before deletion. |
| Source job, board and confirmation timestamp | INSERT, DELETE and reassignment cover both sides. Source clock retreats and restored confirmations are checked. Same-day confirmations only change the live card. Workday lasts 14 India days, other platforms seven. |
| 048 legacy source identity, title, URL, hash and stamp | Capture and undo update the canonical job or legacy_job_dates. The historical source snapshot alone is absent from job_date_basis. Live facts win. |
| Legacy job receipts, expiry counts, threshold | Old and new receipt keys, expired company/day votes and the cached creation index cover peers. Check threshold equality per read. |
| Company ID, nonempty description, description hash, title, locations and sibling gates | Insert, delete or a change to these identity inputs switches grouping to live 051. Otherwise recheck publication of candidate IDs, including after midnight. Representative selection uses tracker preference, verified day, discovery day and ascending ID. |
| Moderation, holds and board quarantine | Direct and nested writes journal job IDs or both board IDs. Recheck mixed sources. Reviewer, automatic-age and automatic-judge holds coexist. Policy state and judge calibration take effect through actual holds. |
| Role labels, best, lead, eligible_text, vector invalidation and hidden-tech switch | 040 projects picked domains. Role writes and cascades journal job IDs. Global switch changes force full preparation. |
| Backfill, apply_by, India day | Backfill changes reset. Application edits record the job. Deadline comparisons use statement time, including role-only jobs. A 052 sweep changes actual holds. |
| COPY, cascades, multirow updates, split/merge, repair, TRUNCATE | Transition tables cover changed rows, including both halves of upsert. TRUNCATE on covered inputs resets. The migration inventory also gates reuse. |
| Hidden jobs, saved or tracked openings, filters and cursor history | Account predicates, representative preferences, scope and continuation exclusions are request-specific. A report alone has no effect. |
| Ready data, overrides, alert state and private metadata | None supplies a prepared key. A URL override changes a detail link only. Matching remains the existing optional fallback for candidate predicates. |

## Installation and reversal

Run `naukri247 migrate` as the jobs owner. This is the final definition
of 056. If a test database already recorded a draft 056, remove that draft
using its matching reversal before migration. A recorded version is skipped. The installation takes only
short DDL locks, using NOWAIT on input tables. Retry a busy install. An API
without 056 uses ordinary publication keys and live 051 when available. Existing writers need no
new calls. The crawler owns the objects. As the API role run
`api/verify-publication-role.sql` after the 048 grants. If the role was
created later, first apply the three column grants at the end of 056 as owner.
The API has no direct backing-table read, refresh, journal or DDL rights.
The security-definer trigger writes keys for existing administrative changes.

Run `naukri247 prepare-browse` once after installation and every five minutes
on the crawler scheduler under the crawler login. The command has a four-minute
refresh timeout and no matching repair. False means skipped (absent function
or overlapping builder). An error exits nonzero. The post-check hook logs a
failure without changing crawl success. Scheduling and release are separate
operations. This change installs neither a timer nor a workflow.

Inspect with the jobs owner login.

```sql
SELECT complete,live_regroup FROM jobs.published_browse_status;
SELECT built_day, threshold, row_count FROM jobs.browse_state;
SELECT count(*) AS events, count(*) FILTER (WHERE reset) AS resets FROM jobs.browse_dirty;
SELECT count(*) AS affected FROM jobs.browse_changes;
SELECT pg_total_relation_size('jobs.browse_order') AS bytes;
```

Set `NAUKRI247_PREPARED_ORDER=off` and restart the API to bypass the prepared
query. To suspend it in SQL, stop the scheduled and post-check fills and
delete the singleton from jobs.browse_state. To remove the schema change,
stop fills first and use the jobs owner outside a crawl. Reapplying 056
creates an empty copy.

```sql
BEGIN;
SET LOCAL lock_timeout='2s';
DROP VIEW jobs.published_browse_openings;
DROP VIEW jobs.published_browse_order;
DROP VIEW jobs.published_browse_status;
DROP FUNCTION jobs.prepare_browse();
DO $$
DECLARE r record;
BEGIN
  FOR r IN SELECT tgrelid::regclass AS tbl,tgname FROM pg_trigger
           WHERE tgfoid='jobs.dirty_browse()'::regprocedure LOOP
    EXECUTE format('DROP TRIGGER %I ON %s',r.tgname,r.tbl);
  END LOOP;
END $$;
DROP FUNCTION jobs.dirty_browse();
DROP VIEW jobs.browse_expected, jobs.browse_changes;
DROP TABLE jobs.browse_order, jobs.browse_dirty, jobs.browse_state;
DROP FUNCTION jobs.invalidate_browse();
DELETE FROM jobs.schema_migrations WHERE version='056';
COMMIT;
```

## Measuring the full-crawl 10% gate

The API uses its existing scheduling facility to emit one cumulative `browse_counts` INFO record per minute, identified
by a random instance UUID generated when the Jobs service starts. Only that UUID
and six aggregate integers are logged. There is no request-level telemetry,
database write or HTTP endpoint. The denominator begins after sign-in, query
validation and admission to `Jobs.list`. Each call contributes one outcome
when its list transaction returns or throws. Probes, rolled-back attempts and
subsequent scoring do not contribute separate observations.

| Counter | Meaning |
|---|---|
| prepared | Returned with 056 ordering, including overlays and live grouping. |
| ready | Returned through the ready candidate query. |
| ordinary | Returned with ordinary publication keys, including the unfiltered fallback that needs no ready predicates. |
| errors | List failed, including an unsuccessful individual retry or commit. |
| regroup | Subset of prepared where structural changes required live 051 in the successful page statement. |
| individual | Subset of successful requests that omitted optional membership after a failed probe or read. |

1. Select the last sample at or before full-crawl start and the first at or
   after completion for each serving instance. Record both timestamps and
   the extra coverage on either side. Use a complete crawl with preparation
   enabled throughout. A partial interval cannot establish the gate.
2. Subtract the first counters from the last for each UUID, then sum the
   deltas across instances. Let N = prepared + ready + ordinary + errors.
   Report order fallback as 100 × (ready + ordinary) / N, errors separately
   and the conservative percentage 100 × (ready + ordinary + errors) / N.
   Compare the fallback percentage with the 10% gate. Also report the
   conservative figure so errors cannot hide a problem. Show the raw counts
   and regroup / prepared separately when prepared is nonzero.
   Neither regroup nor individual adds to N. Zero traffic gives no verdict.
3. A new UUID starts a new series. Never subtract across a restart or a
   counter decrease. Sum only covered segments. Missing start/end samples,
   a lost shutdown tail, unknown instance coverage or a reset without
   complete boundaries make the interval inconclusive. Measure the next
   uninterrupted full crawl. A deploy or switch change starts a new window.

## Open cases

These are synthetic Actions measurements. They do not establish the fraction
of real requests served by each path, live latency, WAL, vacuum cost or
throughput on the production tier. A large repair or an unusually large
creation day can exceed the cap. Structural edits pay the cost of live
051 grouping until the next fill. The repeated-ID sets use one JSONB value
and the full grouping pass adds work to every refresh. Keep its identity
expression synchronized with 051. If triggers are disabled for a restore or
a future migration changes a publication rule, clear the state in that
transaction and update the projection before rebuilding. The version marker
is written separately by the migrator and cannot protect the interval
between a rule-changing DDL commit and its marker. Never restore a
completion record independently. No live requests or deployment.

## Executable list SQL

Use a synthetic user `-1`, years 1 through 4, exclude unknown experience, no
history, first page. Run this setup and **one** path in psql as the API role.
Use `EXPLAIN (ANALYZE, BUFFERS)` before WITH for timings without printing cards.
Run the applicable probes one at a time. The API gives each probe, the prepared
attempt and each grouped page its own savepoint. For this manual session,
on a probe error issue `ROLLBACK TO SAVEPOINT opening_probe;` or
`ROLLBACK TO SAVEPOINT order_probe;` before releasing that savepoint.
Keep the transaction open for the chosen page.

```sql
BEGIN ISOLATION LEVEL REPEATABLE READ READ ONLY;
SET LOCAL jit = off;
SET LOCAL statement_timeout = '3s';
SAVEPOINT opening_probe;
SELECT count(*)=2 FROM pg_attribute
WHERE attrelid=to_regclass('jobs.published_openings')
  AND attname IN ('members','group_id') AND NOT attisdropped
  AND has_column_privilege(current_user,attrelid,attnum,'SELECT');
RELEASE SAVEPOINT opening_probe;
-- Skip this block if prepared order is disabled.
SAVEPOINT order_probe;
SELECT complete FROM jobs.published_browse_status WHERE live_regroup IS NOT NULL
  AND NOT EXISTS (
    SELECT id,title,company,locations,domains,experience_min,experience_max,fresher_tier,
           job_type,publication_order,verified,discovered,search_text,group_id,members
    FROM jobs.published_browse_order CROSS JOIN jobs.published_browse_openings
    WHERE false
  );
RELEASE SAVEPOINT order_probe;
-- Only if disabled or complete=false, with filters and ready matching enabled
SELECT has_table_privilege(current_user,'jobs.published_matching_jobs','SELECT')
  AND has_any_column_privilege(current_user,to_regclass('jobs.published_ready_matching_jobs'),'SELECT')
  AND has_any_column_privilege(current_user,to_regclass('jobs.published_matching_status'),'SELECT')
  AND to_regclass('jobs.ready_matching') IS NOT NULL;
SELECT complete FROM jobs.published_matching_status;
```

If the order probe errors or returns no row, keep the 051 probe result
and go directly to ordinary. Do the same for lost 056 access during
the prepared page, after rolling back its savepoint.
For a grouped page run `SAVEPOINT grouped_page;` before its WITH. On a
group read failure use `ROLLBACK TO SAVEPOINT grouped_page;` and retry once
with individual rows and fresh arguments. A failed final page propagates.
If the opening permission probe fails or returns false, go straight to
individual rows. For individual rows omit
the live_regroup output and replace the membership subquery on any path with
`SELECT NULL::bigint AS family,NULL::bigint AS id WHERE false`.
An enabled 056 with a successful true gate takes priority. Only when
disabled or when the gate successfully returns false, choose ready if
available, enabled and complete, ordinary otherwise. Without catalog filters the two
fallback paths replace the matches body with
`SELECT * FROM keys published_jobs WHERE NOT EXISTS (SELECT 1 FROM app.job_actions action WHERE action.user_id=-1 AND action.job_id=published_jobs.id)`.
Prepared keeps only that account predicate on its view.

For example, a search for `Data 50%` adds one predicate per term. For
the prepared path the first is
`strpos(coalesce(search_text,lower(concat_ws(chr(10),title,company,array_to_string(locations,chr(10))))),(SELECT lower('data')))>0`.
Use `(SELECT lower('50%'))` for the second literal. PostgreSQL performs the case
conversion once per term. No characters act as wildcards in strpos. The fallback paths use
`concat_ws(chr(10),title,company,array_to_string(locations,chr(10))) ILIKE '%data%' ESCAPE '!'`
and the same expression with `'%50!%%'`. For ready, repeat the predicates
in both the ready and missing/uncertain branches. The column grant check
withholds combined text if access to any constituent column is withdrawn.

For a forward cursor add `AND (publication_order,id) < (21790000000000000::bigint,12345)`
before the page ORDER BY. For backward use `>` and ASC in both page and result.
Replace the empty history array with the bound continuation IDs if present.
SQL total counts matching jobs before grouping. Subtract excluded for cards. A null page ID means
no rows. Drop the 21st result before reversing backward results.

### Prepared, including unrefreshed writes

```sql
WITH matches AS MATERIALIZED (
  SELECT id,publication_order,verified,discovered
  FROM jobs.published_browse_order published_jobs
  WHERE NOT EXISTS (SELECT 1 FROM app.job_actions action
       WHERE action.user_id=-1 AND action.job_id=published_jobs.id)
    AND (((experience_min IS NULL AND experience_max IS NULL) AND false)
      OR (NOT (experience_min IS NULL AND experience_max IS NULL)
        AND NOT (experience_min IS NOT NULL AND experience_max IS NOT NULL
                 AND experience_min > experience_max)
        AND COALESCE(experience_min,-32768) <= 4 AND 1 <= COALESCE(experience_max,32767)))
), families AS MATERIALIZED (
  SELECT array_agg(id ORDER BY EXISTS (
    SELECT FROM app.applications a WHERE a.user_id=-1 AND a.job_id=m.id
  ) DESC,verified DESC NULLS LAST,discovered DESC,id) AS members
  FROM matches m JOIN (SELECT group_id AS family,unnest(members) AS id FROM jobs.published_browse_openings) g USING(id)
  GROUP BY family HAVING count(*)>1
), omitted AS MATERIALIZED (
  SELECT unnest(members[2:]) AS id FROM families
), page AS MATERIALIZED (
  SELECT id,publication_order FROM matches
  WHERE id NOT IN (SELECT id FROM omitted)
    AND id NOT IN (SELECT unnest('{}'::bigint[])) ORDER BY publication_order DESC, id DESC LIMIT 21
)
SELECT total,excluded,page.*,members,job.*,evidence.*,
       (SELECT live_regroup FROM jobs.published_browse_status) AS live_regroup
FROM (SELECT count(*) AS total,(SELECT count(*) FROM omitted) AS excluded FROM matches) counts
LEFT JOIN (
  page LEFT JOIN families ON members[1]=page.id
  CROSS JOIN LATERAL (
    SELECT title,company,domains,locations,experience_min,experience_max,job_type,
           fresher_friendly,fresher_reason,last_checked_at,fresher_tier
    FROM jobs.published_jobs WHERE id=page.id LIMIT 1
  ) job
  CROSS JOIN LATERAL (
    SELECT posting,date_kind,date_source,date_value,date_period,date_precision,approximate,discovery,use_discovery FROM (
  SELECT id, date_kind, date_source, date_value, date_period, date_precision, approximate,
         first_seen_at AS discovery, NOT accepted AS use_discovery,
         CASE WHEN confirmed AND posted_within_eligible THEN effective_posted_at END AS posting,
         confirmed AND newness_eligible AS can_notify,
         CASE WHEN confirmed AND freshness_eligible THEN
           20000000000000000 + (extract(epoch FROM effective_posted_at)*1000000)::bigint
         ELSE 10000000000000000 + CASE WHEN accepted AND date_period IS NOT NULL
           THEN rpad(replace(date_period,'-',''),8,'0')::bigint
           ELSE extract(year FROM evidence_day)::bigint*10000
              + extract(month FROM evidence_day)::bigint*100 + extract(day FROM evidence_day)::bigint
           END
         END AS publication_order
  FROM (
    SELECT checked.*,
           accepted AND date_kind='posted' AND NOT approximate AND NOT creation_cluster
             AND date_precision IN ('day','instant','unknown')
             AND effective_posted_at IS NOT NULL AS confirmed,
           CASE WHEN accepted THEN date_value ELSE seen_day END AS evidence_day
    FROM (
      SELECT facts.*,
             (NOT after_first_seen AND date_kind IN ('posted','online_since')
              AND date_source <> 'first_seen_at'
              AND length(btrim(date_source)) BETWEEN 1 AND 256
              AND (date_source='legacy.posted_at' OR date_source !~* '(^|[._:/ -])(last[_ -]?)?(date[_ -]?)?(updated|modified|edit|edited)([_ -]?(at|on|date|time|gmt))?($|[.+:/ -])')
              AND CASE
                WHEN date_precision IN ('year','month') THEN
                  effective_posted_at IS NULL AND date_value IS NULL
                  AND (approximate OR date_kind='posted')
                  AND left(date_period,4) <> '0000'
                  AND date_period <= to_char(seen_day,'YYYY-MM')
                  AND CASE WHEN date_precision='year' THEN date_period ~ '^[0-9]{4}$'
                           ELSE date_period ~ '^[0-9]{4}-(0[1-9]|1[0-2])$' END
                WHEN approximate THEN date_precision IN ('day','week')
                  AND effective_posted_at IS NULL AND date_value <= seen_day
                WHEN date_kind='online_since' THEN
                  date_precision IN ('instant','day') AND date_value <= seen_day
                WHEN date_precision='day' THEN
                  date_value=(effective_posted_at AT TIME ZONE 'UTC')::date AND date_value <= seen_day
                ELSE date_precision IN ('instant','unknown') AND effective_posted_at <= first_seen_at
                  AND date_value=(effective_posted_at AT TIME ZONE 'Asia/Kolkata')::date
              END) IS TRUE AS accepted
      FROM (
        SELECT id,date_kind,date_source,date_value,date_period,date_precision,approximate,
               first_seen_at,after_first_seen,creation_cluster,effective_posted_at,
               posted_within_eligible,freshness_eligible,newness_eligible,
               (first_seen_at AT TIME ZONE 'Asia/Kolkata')::date AS seen_day
        FROM jobs.published_job_dates
      ) facts
    ) checked
  ) evidence
) dates WHERE id=page.id LIMIT 1
  ) evidence
) ON true WHERE (SELECT complete FROM jobs.published_browse_status)
ORDER BY publication_order DESC, id DESC;
ROLLBACK;
```

### Ready fallback

```sql
WITH keys AS MATERIALIZED (
  SELECT unnest(d.ids) AS id,p.* FROM (
  SELECT array_agg(id) AS ids,date_kind,date_source,date_value,date_period,date_precision,
         approximate,first_seen_at,after_first_seen,creation_cluster,effective_posted_at,
         posted_within_eligible,freshness_eligible,NULL::boolean AS newness_eligible
  FROM jobs.published_job_dates
  GROUP BY date_kind,date_source,date_value,date_period,date_precision,approximate,
           first_seen_at,after_first_seen,creation_cluster,effective_posted_at,
           posted_within_eligible,freshness_eligible
) d CROSS JOIN LATERAL (
SELECT publication_order,CASE WHEN posting IS NOT NULL THEN date_value END AS verified,
       (discovery AT TIME ZONE 'Asia/Kolkata')::date AS discovered FROM (
  SELECT id, date_kind, date_source, date_value, date_period, date_precision, approximate,
         first_seen_at AS discovery, NOT accepted AS use_discovery,
         CASE WHEN confirmed AND posted_within_eligible THEN effective_posted_at END AS posting,
         confirmed AND newness_eligible AS can_notify,
         CASE WHEN confirmed AND freshness_eligible THEN
           20000000000000000 + (extract(epoch FROM effective_posted_at)*1000000)::bigint
         ELSE 10000000000000000 + CASE WHEN accepted AND date_period IS NOT NULL
           THEN rpad(replace(date_period,'-',''),8,'0')::bigint
           ELSE extract(year FROM evidence_day)::bigint*10000
              + extract(month FROM evidence_day)::bigint*100 + extract(day FROM evidence_day)::bigint
           END
         END AS publication_order
  FROM (
    SELECT checked.*,
           accepted AND date_kind='posted' AND NOT approximate AND NOT creation_cluster
             AND date_precision IN ('day','instant','unknown')
             AND effective_posted_at IS NOT NULL AS confirmed,
           CASE WHEN accepted THEN date_value ELSE seen_day END AS evidence_day
    FROM (
      SELECT facts.*,
             (NOT after_first_seen AND date_kind IN ('posted','online_since')
              AND date_source <> 'first_seen_at'
              AND length(btrim(date_source)) BETWEEN 1 AND 256
              AND (date_source='legacy.posted_at' OR date_source !~* '(^|[._:/ -])(last[_ -]?)?(date[_ -]?)?(updated|modified|edit|edited)([_ -]?(at|on|date|time|gmt))?($|[.+:/ -])')
              AND CASE
                WHEN date_precision IN ('year','month') THEN
                  effective_posted_at IS NULL AND date_value IS NULL
                  AND (approximate OR date_kind='posted')
                  AND left(date_period,4) <> '0000'
                  AND date_period <= to_char(seen_day,'YYYY-MM')
                  AND CASE WHEN date_precision='year' THEN date_period ~ '^[0-9]{4}$'
                           ELSE date_period ~ '^[0-9]{4}-(0[1-9]|1[0-2])$' END
                WHEN approximate THEN date_precision IN ('day','week')
                  AND effective_posted_at IS NULL AND date_value <= seen_day
                WHEN date_kind='online_since' THEN
                  date_precision IN ('instant','day') AND date_value <= seen_day
                WHEN date_precision='day' THEN
                  date_value=(effective_posted_at AT TIME ZONE 'UTC')::date AND date_value <= seen_day
                ELSE date_precision IN ('instant','unknown') AND effective_posted_at <= first_seen_at
                  AND date_value=(effective_posted_at AT TIME ZONE 'Asia/Kolkata')::date
              END) IS TRUE AS accepted
      FROM (
        SELECT NULL::bigint AS id,date_kind,date_source,date_value,date_period,date_precision,approximate,
               first_seen_at,after_first_seen,creation_cluster,effective_posted_at,
               posted_within_eligible,freshness_eligible,newness_eligible,
               (first_seen_at AT TIME ZONE 'Asia/Kolkata')::date AS seen_day

      ) facts OFFSET 0
    ) checked
  ) evidence
) dates OFFSET 0) p
), matches AS MATERIALIZED (
  SELECT k.* FROM keys k LEFT JOIN (
    SELECT id, (NOT EXISTS (SELECT 1 FROM app.job_actions action
       WHERE action.user_id=-1 AND action.job_id=published_jobs.id)
    AND (((experience_min IS NULL AND experience_max IS NULL) AND false)
      OR (NOT (experience_min IS NULL AND experience_max IS NULL)
        AND NOT (experience_min IS NOT NULL AND experience_max IS NOT NULL
                 AND experience_min > experience_max)
        AND COALESCE(experience_min,-32768) <= 4 AND 1 <= COALESCE(experience_max,32767)))) IS TRUE AS keep,
           experience_min IS NULL OR experience_max IS NULL AS uncertain
    FROM jobs.published_ready_matching_jobs published_jobs OFFSET 0
  ) r USING(id)
  WHERE CASE WHEN r.id IS NULL OR r.uncertain THEN EXISTS (
    SELECT FROM (SELECT * FROM jobs.published_jobs WHERE id=k.id LIMIT 1) published_jobs
    WHERE NOT EXISTS (SELECT 1 FROM app.job_actions action
       WHERE action.user_id=-1 AND action.job_id=published_jobs.id)
    AND (((experience_min IS NULL AND experience_max IS NULL) AND false)
      OR (NOT (experience_min IS NULL AND experience_max IS NULL)
        AND NOT (experience_min IS NOT NULL AND experience_max IS NOT NULL
                 AND experience_min > experience_max)
        AND COALESCE(experience_min,-32768) <= 4 AND 1 <= COALESCE(experience_max,32767)))
  ) ELSE r.keep END
), families AS MATERIALIZED (
  SELECT array_agg(id ORDER BY EXISTS (
    SELECT FROM app.applications a WHERE a.user_id=-1 AND a.job_id=m.id
  ) DESC,verified DESC NULLS LAST,discovered DESC,id) AS members
  FROM matches m JOIN (SELECT group_id AS family,unnest(members) AS id FROM jobs.published_openings) g USING(id)
  GROUP BY family HAVING count(*)>1
), omitted AS MATERIALIZED (
  SELECT unnest(members[2:]) AS id FROM families
), page AS MATERIALIZED (
  SELECT id,publication_order FROM matches
  WHERE id NOT IN (SELECT id FROM omitted)
    AND id NOT IN (SELECT unnest('{}'::bigint[])) ORDER BY publication_order DESC, id DESC LIMIT 21
)
SELECT total,excluded,page.*,members,job.*,evidence.*
FROM (SELECT count(*) AS total,(SELECT count(*) FROM omitted) AS excluded FROM matches) counts
LEFT JOIN (
  page LEFT JOIN families ON members[1]=page.id
  CROSS JOIN LATERAL (
    SELECT title,company,domains,locations,experience_min,experience_max,job_type,
           fresher_friendly,fresher_reason,last_checked_at,fresher_tier
    FROM jobs.published_jobs WHERE id=page.id LIMIT 1
  ) job
  CROSS JOIN LATERAL (
    SELECT posting,date_kind,date_source,date_value,date_period,date_precision,approximate,discovery,use_discovery FROM (
  SELECT id, date_kind, date_source, date_value, date_period, date_precision, approximate,
         first_seen_at AS discovery, NOT accepted AS use_discovery,
         CASE WHEN confirmed AND posted_within_eligible THEN effective_posted_at END AS posting,
         confirmed AND newness_eligible AS can_notify,
         CASE WHEN confirmed AND freshness_eligible THEN
           20000000000000000 + (extract(epoch FROM effective_posted_at)*1000000)::bigint
         ELSE 10000000000000000 + CASE WHEN accepted AND date_period IS NOT NULL
           THEN rpad(replace(date_period,'-',''),8,'0')::bigint
           ELSE extract(year FROM evidence_day)::bigint*10000
              + extract(month FROM evidence_day)::bigint*100 + extract(day FROM evidence_day)::bigint
           END
         END AS publication_order
  FROM (
    SELECT checked.*,
           accepted AND date_kind='posted' AND NOT approximate AND NOT creation_cluster
             AND date_precision IN ('day','instant','unknown')
             AND effective_posted_at IS NOT NULL AS confirmed,
           CASE WHEN accepted THEN date_value ELSE seen_day END AS evidence_day
    FROM (
      SELECT facts.*,
             (NOT after_first_seen AND date_kind IN ('posted','online_since')
              AND date_source <> 'first_seen_at'
              AND length(btrim(date_source)) BETWEEN 1 AND 256
              AND (date_source='legacy.posted_at' OR date_source !~* '(^|[._:/ -])(last[_ -]?)?(date[_ -]?)?(updated|modified|edit|edited)([_ -]?(at|on|date|time|gmt))?($|[.+:/ -])')
              AND CASE
                WHEN date_precision IN ('year','month') THEN
                  effective_posted_at IS NULL AND date_value IS NULL
                  AND (approximate OR date_kind='posted')
                  AND left(date_period,4) <> '0000'
                  AND date_period <= to_char(seen_day,'YYYY-MM')
                  AND CASE WHEN date_precision='year' THEN date_period ~ '^[0-9]{4}$'
                           ELSE date_period ~ '^[0-9]{4}-(0[1-9]|1[0-2])$' END
                WHEN approximate THEN date_precision IN ('day','week')
                  AND effective_posted_at IS NULL AND date_value <= seen_day
                WHEN date_kind='online_since' THEN
                  date_precision IN ('instant','day') AND date_value <= seen_day
                WHEN date_precision='day' THEN
                  date_value=(effective_posted_at AT TIME ZONE 'UTC')::date AND date_value <= seen_day
                ELSE date_precision IN ('instant','unknown') AND effective_posted_at <= first_seen_at
                  AND date_value=(effective_posted_at AT TIME ZONE 'Asia/Kolkata')::date
              END) IS TRUE AS accepted
      FROM (
        SELECT id,date_kind,date_source,date_value,date_period,date_precision,approximate,
               first_seen_at,after_first_seen,creation_cluster,effective_posted_at,
               posted_within_eligible,freshness_eligible,newness_eligible,
               (first_seen_at AT TIME ZONE 'Asia/Kolkata')::date AS seen_day
        FROM jobs.published_job_dates
      ) facts
    ) checked
  ) evidence
) dates WHERE id=page.id LIMIT 1
  ) evidence
) ON true ORDER BY publication_order DESC, id DESC;
ROLLBACK;
```

### Ordinary fallback

```sql
WITH keys AS MATERIALIZED (
  SELECT unnest(d.ids) AS id,p.* FROM (
  SELECT array_agg(id) AS ids,date_kind,date_source,date_value,date_period,date_precision,
         approximate,first_seen_at,after_first_seen,creation_cluster,effective_posted_at,
         posted_within_eligible,freshness_eligible,NULL::boolean AS newness_eligible
  FROM jobs.published_job_dates
  GROUP BY date_kind,date_source,date_value,date_period,date_precision,approximate,
           first_seen_at,after_first_seen,creation_cluster,effective_posted_at,
           posted_within_eligible,freshness_eligible
) d CROSS JOIN LATERAL (
SELECT publication_order,CASE WHEN posting IS NOT NULL THEN date_value END AS verified,
       (discovery AT TIME ZONE 'Asia/Kolkata')::date AS discovered FROM (
  SELECT id, date_kind, date_source, date_value, date_period, date_precision, approximate,
         first_seen_at AS discovery, NOT accepted AS use_discovery,
         CASE WHEN confirmed AND posted_within_eligible THEN effective_posted_at END AS posting,
         confirmed AND newness_eligible AS can_notify,
         CASE WHEN confirmed AND freshness_eligible THEN
           20000000000000000 + (extract(epoch FROM effective_posted_at)*1000000)::bigint
         ELSE 10000000000000000 + CASE WHEN accepted AND date_period IS NOT NULL
           THEN rpad(replace(date_period,'-',''),8,'0')::bigint
           ELSE extract(year FROM evidence_day)::bigint*10000
              + extract(month FROM evidence_day)::bigint*100 + extract(day FROM evidence_day)::bigint
           END
         END AS publication_order
  FROM (
    SELECT checked.*,
           accepted AND date_kind='posted' AND NOT approximate AND NOT creation_cluster
             AND date_precision IN ('day','instant','unknown')
             AND effective_posted_at IS NOT NULL AS confirmed,
           CASE WHEN accepted THEN date_value ELSE seen_day END AS evidence_day
    FROM (
      SELECT facts.*,
             (NOT after_first_seen AND date_kind IN ('posted','online_since')
              AND date_source <> 'first_seen_at'
              AND length(btrim(date_source)) BETWEEN 1 AND 256
              AND (date_source='legacy.posted_at' OR date_source !~* '(^|[._:/ -])(last[_ -]?)?(date[_ -]?)?(updated|modified|edit|edited)([_ -]?(at|on|date|time|gmt))?($|[.+:/ -])')
              AND CASE
                WHEN date_precision IN ('year','month') THEN
                  effective_posted_at IS NULL AND date_value IS NULL
                  AND (approximate OR date_kind='posted')
                  AND left(date_period,4) <> '0000'
                  AND date_period <= to_char(seen_day,'YYYY-MM')
                  AND CASE WHEN date_precision='year' THEN date_period ~ '^[0-9]{4}$'
                           ELSE date_period ~ '^[0-9]{4}-(0[1-9]|1[0-2])$' END
                WHEN approximate THEN date_precision IN ('day','week')
                  AND effective_posted_at IS NULL AND date_value <= seen_day
                WHEN date_kind='online_since' THEN
                  date_precision IN ('instant','day') AND date_value <= seen_day
                WHEN date_precision='day' THEN
                  date_value=(effective_posted_at AT TIME ZONE 'UTC')::date AND date_value <= seen_day
                ELSE date_precision IN ('instant','unknown') AND effective_posted_at <= first_seen_at
                  AND date_value=(effective_posted_at AT TIME ZONE 'Asia/Kolkata')::date
              END) IS TRUE AS accepted
      FROM (
        SELECT NULL::bigint AS id,date_kind,date_source,date_value,date_period,date_precision,approximate,
               first_seen_at,after_first_seen,creation_cluster,effective_posted_at,
               posted_within_eligible,freshness_eligible,newness_eligible,
               (first_seen_at AT TIME ZONE 'Asia/Kolkata')::date AS seen_day

      ) facts OFFSET 0
    ) checked
  ) evidence
) dates OFFSET 0) p
), matches AS MATERIALIZED (
  WITH filtered AS MATERIALIZED (SELECT id FROM jobs.published_jobs
    WHERE NOT EXISTS (SELECT 1 FROM app.job_actions action
       WHERE action.user_id=-1 AND action.job_id=published_jobs.id)
    AND (((experience_min IS NULL AND experience_max IS NULL) AND false)
      OR (NOT (experience_min IS NULL AND experience_max IS NULL)
        AND NOT (experience_min IS NOT NULL AND experience_max IS NOT NULL
                 AND experience_min > experience_max)
        AND COALESCE(experience_min,-32768) <= 4 AND 1 <= COALESCE(experience_max,32767))))
  SELECT k.* FROM keys k JOIN filtered USING (id)
), families AS MATERIALIZED (
  SELECT array_agg(id ORDER BY EXISTS (
    SELECT FROM app.applications a WHERE a.user_id=-1 AND a.job_id=m.id
  ) DESC,verified DESC NULLS LAST,discovered DESC,id) AS members
  FROM matches m JOIN (SELECT group_id AS family,unnest(members) AS id FROM jobs.published_openings) g USING(id)
  GROUP BY family HAVING count(*)>1
), omitted AS MATERIALIZED (
  SELECT unnest(members[2:]) AS id FROM families
), page AS MATERIALIZED (
  SELECT id,publication_order FROM matches
  WHERE id NOT IN (SELECT id FROM omitted)
    AND id NOT IN (SELECT unnest('{}'::bigint[])) ORDER BY publication_order DESC, id DESC LIMIT 21
)
SELECT total,excluded,page.*,members,job.*,evidence.*
FROM (SELECT count(*) AS total,(SELECT count(*) FROM omitted) AS excluded FROM matches) counts
LEFT JOIN (
  page LEFT JOIN families ON members[1]=page.id
  CROSS JOIN LATERAL (
    SELECT title,company,domains,locations,experience_min,experience_max,job_type,
           fresher_friendly,fresher_reason,last_checked_at,fresher_tier
    FROM jobs.published_jobs WHERE id=page.id LIMIT 1
  ) job
  CROSS JOIN LATERAL (
    SELECT posting,date_kind,date_source,date_value,date_period,date_precision,approximate,discovery,use_discovery FROM (
  SELECT id, date_kind, date_source, date_value, date_period, date_precision, approximate,
         first_seen_at AS discovery, NOT accepted AS use_discovery,
         CASE WHEN confirmed AND posted_within_eligible THEN effective_posted_at END AS posting,
         confirmed AND newness_eligible AS can_notify,
         CASE WHEN confirmed AND freshness_eligible THEN
           20000000000000000 + (extract(epoch FROM effective_posted_at)*1000000)::bigint
         ELSE 10000000000000000 + CASE WHEN accepted AND date_period IS NOT NULL
           THEN rpad(replace(date_period,'-',''),8,'0')::bigint
           ELSE extract(year FROM evidence_day)::bigint*10000
              + extract(month FROM evidence_day)::bigint*100 + extract(day FROM evidence_day)::bigint
           END
         END AS publication_order
  FROM (
    SELECT checked.*,
           accepted AND date_kind='posted' AND NOT approximate AND NOT creation_cluster
             AND date_precision IN ('day','instant','unknown')
             AND effective_posted_at IS NOT NULL AS confirmed,
           CASE WHEN accepted THEN date_value ELSE seen_day END AS evidence_day
    FROM (
      SELECT facts.*,
             (NOT after_first_seen AND date_kind IN ('posted','online_since')
              AND date_source <> 'first_seen_at'
              AND length(btrim(date_source)) BETWEEN 1 AND 256
              AND (date_source='legacy.posted_at' OR date_source !~* '(^|[._:/ -])(last[_ -]?)?(date[_ -]?)?(updated|modified|edit|edited)([_ -]?(at|on|date|time|gmt))?($|[.+:/ -])')
              AND CASE
                WHEN date_precision IN ('year','month') THEN
                  effective_posted_at IS NULL AND date_value IS NULL
                  AND (approximate OR date_kind='posted')
                  AND left(date_period,4) <> '0000'
                  AND date_period <= to_char(seen_day,'YYYY-MM')
                  AND CASE WHEN date_precision='year' THEN date_period ~ '^[0-9]{4}$'
                           ELSE date_period ~ '^[0-9]{4}-(0[1-9]|1[0-2])$' END
                WHEN approximate THEN date_precision IN ('day','week')
                  AND effective_posted_at IS NULL AND date_value <= seen_day
                WHEN date_kind='online_since' THEN
                  date_precision IN ('instant','day') AND date_value <= seen_day
                WHEN date_precision='day' THEN
                  date_value=(effective_posted_at AT TIME ZONE 'UTC')::date AND date_value <= seen_day
                ELSE date_precision IN ('instant','unknown') AND effective_posted_at <= first_seen_at
                  AND date_value=(effective_posted_at AT TIME ZONE 'Asia/Kolkata')::date
              END) IS TRUE AS accepted
      FROM (
        SELECT id,date_kind,date_source,date_value,date_period,date_precision,approximate,
               first_seen_at,after_first_seen,creation_cluster,effective_posted_at,
               posted_within_eligible,freshness_eligible,newness_eligible,
               (first_seen_at AT TIME ZONE 'Asia/Kolkata')::date AS seen_day
        FROM jobs.published_job_dates
      ) facts
    ) checked
  ) evidence
) dates WHERE id=page.id LIMIT 1
  ) evidence
) ON true ORDER BY publication_order DESC, id DESC;
ROLLBACK;
```
