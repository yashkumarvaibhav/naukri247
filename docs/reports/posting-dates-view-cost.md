# Publication date visibility cost

## Progress

**[API 52465378241](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52465378241)
passed all 56 steps and 374 JUnit tests on the first attempt.** This includes
API login isolation, packaging, connected browser and outage checks. Ready median was
1,027 ms, ordinary 2,134 ms and judge overhead −6 ms / +1 ms. This run
measured before confirmation backfill. Consistency after backfill remains
unverified. See the plan comparison below.

### API candidate read follow-up

Started with a clean `task/posting-dates-view-cost` at
`0f052546aaf8a84792de30bc6a17455ffd07a3c9`. Only documentation differed from
the code in both attempts of API 52440453236 at `b837b7d58b53b0bb90d0501793ebe2c2c5db05d9`.
Each had one failure in 373 tests, with zero errors or skips.
[Attempt 1](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52440453236/attempts/1)
missed the first judge check.
[Attempt 2](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52440453236/attempts/2)
([artifact 18112077641](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52440453236/artifacts/18112077641))
passed both judge checks but missed the ready median. Neither run established
consistent compliance. All times below are milliseconds.

| Run | Ready in call order | Median | ID scan / statements | Four calls allocated bytes |
|---|---|---:|---:|---:|
| 52440453236 / 1 | 1486, 1394, 1269, 1131 | 1331.5 | 1132 / 6 | 2,347,003,704 |
| 52440453236 / 2 | 2292, 1912, 1856, 1859 | 1885.5 | 1752 / 9 | 2,308,602,360 |
| 52463368067 | 1366, 1114, 1065, 1055 | 1089.5 | 964 / 6 | 2,341,046,696 |
| 52464420173 | 2445, 1839, 1875, 1798 | 1857 | 1680 / 9 | 2,346,976,352 |
| 52465378241 | 1242, 1033, 1021, 991 | **1027** | 872 / 6 | 1,353,417,424 |

| Run | Ordinary in call order | Median | Four calls allocated bytes | SQL | One / twenty IDs |
|---|---|---:|---:|---:|---:|
| 52440453236 / 1 | 2933, 2894, 2823, 2829 | 2861.5 | 2,346,861,744 | 1988.435 | 0.332 / 0.557 |
| 52440453236 / 2 | 4674, 4621, 4600, 4620 | 4620.5 | 2,308,459,816 | 3161.416 | 0.388 / 0.811 |
| 52463368067 | 2250, 2259, 2256, 2271 | 2257.5 | 2,346,401,768 | 1583.532 | 0.326 / 0.469 |
| 52464420173 | 4714, 4678, 4670, 4616 | 4674 | 2,346,834,088 | 3172.768 | 0.373 / 0.782 |
| 52465378241 | 2125, 2142, 2137, 2131 | **2134** | 1,387,876,168 | 1566.504 | 0.297 / 0.431 |

| Run | Listed control | Ready SQL | Evidence keys | Companion | Nested loops allowed | Sort estimate / width |
|---|---:|---:|---:|---:|---:|---:|
| 52440453236 / 1 | 89.241 | 735.920 | 516.791 | 374.703 | 746.579 | 9,322,343 / 331 |
| 52440453236 / 2 | 158.207 | 1147.768 | 844.091 | 610.607 | 1175.252 | 9,335,576 / 358 |
| 52463368067 | 86.249 | 699.499 | 510.003 | 350.183 | 769.997 | 9,325,358 / 383 |
| 52464420173 | 130.587 | 1161.016 | 845.945 | 603.371 | 1143.340 | 9,331,891 / 331 |
| 52465378241 | 87.084 | 683.614 | 500.747 | 343.818 | 771.668 | 9,326,363 / 383 |

Both prior ready plans hashed the narrow keys and sorted 100,000 joined rows
by publication key and ID descending before LIMIT. Each external merge used
22,928 KiB. Ready temp blocks read/written were 3,354/3,775, including
488/902 below the sort. Ordinary had the same final spill, width 399 and
12,903/13,324 temp blocks. Its separate matching view still scanned 17 boards
100,001 times. Attempt 2 ordinary SQL alone exceeded the 3 s service target.
A narrow sort followed by fetching facts would need another join and an order
guarantee. Limiting the dates before matching would drop eligible replacements.

The keys plans exceeded their companion controls by 142.088 and 233.484 ms.
Ready SQL exceeded the keys plans by 219.129 and 303.677 ms including the
matching scan, join and wide sort. The separate unscored ID scans took 396
and 604 ms longer than ready SQL, including transaction setup, watermark,
transfer, row conversion and collection. These differences are indications
of scale only. The plans are separate executions with node timing disabled.
Even listed control varied by 77%. No isolated sort, key or JDBC latency
can be inferred. The verification statement counter spans threads.

| Run | 20k ordinary / ready pages | Candidate scans off / on | Seek / Browse | 100,005 ready | Meaning / role / combined extra | Judge page 1 off / on (extra) | Page 16 off / on (extra) |
|---|---:|---:|---:|---:|---:|---:|---:|
| 52440453236 / 1 | 529 / 208 | 476 / 186 | 10 / 325 | 1104 | 16 / 18 / 36 | 508 / 535 (+27) | 8 / 9 (+1 measured only) |
| 52440453236 / 2 | 887 / 360 | 818 / 312 | 19 / 557 | 1823 | 46 / 7 / 38 | 923 / 917 (−6) | 14 / 16 (+2) |
| 52463368067 | 473 / 239 | 403 / 177 | 10 / 237 | 1233 | 13 / 19 / 21 | 440 / 442 (+2) | 9 / 10 (+1) |
| 52464420173 | 967 / 369 | 829 / 298 | 14 / 579 | 1837 | 23 / 48 / — | — | — |
| 52465378241 | 492 / 230 | 377 / 174 | 11 / 238 | 1123 | 12 / 11 / 21 | 454 / 448 (−6) | 9 / 10 (+1) |

Judge uses the minima of six alternating samples per arm with combined scoring.
Both pages have a 20 ms limit. Attempt 1 failed before asserting page 16.
The 20k ordinary page missed 800 ms on attempt 2.

#### Regression and one implementation

- [API 52463368067](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52463368067)
  at `366d4c7e4b1f6c0fb741f9e1aff92680b30a7099`
  ([artifact 18120169107](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52463368067/artifacts/18120169107))
  had 373 passes and one setup failure in my new test. I assumed the matching
  suite could see the eleven seed jobs. It saw zero. The smaller benchmark had
  20,005 rows instead of 20,029 and the ordinary plan never ran its board scan.
  Its lower times cannot be used as evidence of a speedup.
- Moved the regression to `JobsIntegrationTest`, which already installs those
  rows in `@BeforeAll`, and applied the formatter wrap. No seed changes.
  [API 52464420173](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52464420173)
  at `61fd9ae6e9ab46bb58fa9cefeed70c0ce43eb7f7`
  ([artifact 18122100444](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52464420173/artifacts/18122100444))
  passed 371 of 374 tests. Point reads matched, then the new regression found
  two distinct decoded Gurugram strings for jobs 9018 and 9019. The other
  failures were the 1,857 ms ready median and +48 ms role overhead against
  25 ms. The latter stopped combined and both judge checks. This run again had
  20,029 rows and 100,001 ordinary board scans.
- [API 52465378241](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52465378241)
  at `df6e82c8f582ddebb26e7b6e70548e115f9e9bc2` is the only implementation run.

`MatchingJobsRead.candidates` keeps at most four previous array values, one
each for subdomains, locations, required skills and preferred skills. For
each column it compares the complete PostgreSQL text representation, including
element order and escaping. A change goes through the existing typed JDBC
array reader and frees the SQL array. SQL null clears that column. The opening
constructor still cleans and copies the lists. A scan owns the map and discards
it on return. A different result set, page, alert or point read cannot reuse it.
Changing arrays incur an extra string read. Benefit depends on adjacent
repetition and the driver's text conversion cost.

No SQL changed. The same repeatable-read choice and watermark, visibility and
tracker gates, posting and discovery boundaries, eligibility, hard filters,
evidence order, numeric tiebreak and cap plus one still run. Only row conversion
after the limit changed. All scalar values including posting, level, experience
and text version are still read per job. No changes to grants, settings,
fixtures, benchmarks, scoring, judge or snapshot handling.

#### What the green JUnit result proves

[Artifact 18121351874](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52465378241/artifacts/18121351874)
has 374 passes, no errors, failures or skips. The new regression compared all
eleven openings and text versions against the independent point reader in
both configured modes with combined off and on. The two pages matched across
paths and all 40 slugs matched both original attempts. Each timed search still
issued one candidate statement. Both paths returned all 100,000 distinct jobs
in canonical membership and LJ-14 order. Five edits in 100,005 jobs still
left 100,000 ranked with 200000 first. Date windows, fallback, permissions,
alerts, digest and recorded searches passed. Neither keyed plan scanned the
full source table. Both judge assertions ran. The negative difference on
page 1 is within run variation. The 20k retained vector and table delta was
9.7 MB, with reload and 64 lists at 34.10 MB or 34.00 MB combined.

**The benchmark database state varied across runs.** In 52465378241 and
52463368067, the plans show zero rows in `last_checked_backfill`. The ready
confirmation scan and ordinary lateral board scan both say `never executed`.
Both smaller cases had 20,005 rows. In both supplied attempts and 52464420173,
the ready confirmation scan saw 100,003 sources and ordinary executed 100,001
board scans. This is consistent with suite ordering. `JobsIntegrationTest`
installs the seed and inserts the backfill marker. The matching benchmark
fills around existing rows. No fixture, ordering or timing changes were made
to control this variation.

The closest comparison is 52463368067 to 52465378241. Both used the same
pre-backfill branch and nearly equal controls. Ready and ordinary allocated
42.2% and 40.9% fewer bytes over four calls. These are cumulative allocations,
including garbage, not retained heap. Ready median fell 62.5 ms, ordinary
123.5 ms and verification 92 ms across different runners. The final ready
and ordinary hash joins still sorted wide rows, spilled 22,928 KiB each and
used 3,354/3,775 and 12,903/13,324 temp blocks respectively. No evidence of a
cheaper sort or publication expression. The post-backfill budgets remain
unproven on this implementation, especially ordinary SQL and judge variance.
No further implementation or rerun.

#### Follow-up verification

Pushed each revision with `git push origin HEAD:refs/heads/task/posting-dates-view-cost`.
Used `gh api` for attempt metadata, run IDs by SHA and artifact ZIPs in memory,
and `gh run view` to verify heads and conclusions. Watched with numeric IDs only.

```sh
gh run watch 52463368067 --interval 30 --exit-status
gh run watch 52464420173 --interval 30 --exit-status
gh run watch 52465378241 --interval 30 --exit-status
```

Local watchers lagged after Actions reported completion. Used the completed
run metadata and JUnit artifacts to verify outcomes. Both changed Java
files match the [CI formatter output](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52465378241/artifacts/18120998282).
Same Actions verification command and diagnostic files as below. Local checks
were limited to source, Git and reading the synthetic Actions evidence.
Final report and traceability changes are documentation only.

### Earlier visibility work

At `b837b7d58b53b0bb90d0501793ebe2c2c5db05d9`, the first attempt of
[API 52440453236](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52440453236)
had 372 passes, one failure, no errors and no skips in 373 JUnit tests.
The first-page judge comparison cost 27 ms against 20 ms.
[API artifact 18110527614](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52440453236/artifacts/18110527614)
contains both ranking paths, the keyed plans and all measured comparisons.
[Crawler 52440453281](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52440453281)
passed on the same SHA, including the store tests and linux/amd64 and linux/arm64
builds. The subsequent report commit changes documentation only.

- Started from `b07923ef481cfdff8c72e792e8d6ae5b2c306265` on `task/posting-dates-view-cost`.
  [API 52431574484](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52431574484)
  and [artifact 18107082686](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52431574484/artifacts/18107082686)
  show the broad ready failure at 2,248 ms and 100,001 lateral source lookups.
- Tests first. Compare sorted ID lists against Browse, simulate an IST rollover without
  writing data between reads and probe missing and incomplete ready views. After
  the unchanged ready measurements, compare ordinary rankings, every candidate
  and keyed plans on the same data.
- Tests `923a60660bbe8042050fb682ca772ed0c579b753`. [API 52437594321](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52437594321)
  failed only the 1,500 ms assertion. [Artifact 18109617679](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52437594321/artifacts/18109617679)
  shows 1,718.5 ms. The 20-ID range repeated all 100,001 board probes.
  Round one extends the single-ID plan guard to that range and takes the ID
  from the facts side of the equality so both filters can reach the barrier.
  Applied the Java line wrap shown by the CI formatter.
  [Crawler 52437594194](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52437594194) passed.
- Round one `100cfee30177d1c99ab963a6c049831a4e7441a7`.
  [API 52439035430](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52439035430)
  [artifact 18109224000](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52439035430/artifacts/18109224000)
  shows one board scan, but three source scans, three full job scans for
  visibility and evidence and a 2,173.5 ms median. Ready order passed.
  The ordinary statement was canceled before the final ready assertion.
  The role comparison missed by 8 ms. Combined and judge comparisons were
  not reached.
  [Crawler 52439035415](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52439035415) passed.
- Round two folds 032 and 040 membership into one job scan inside the
  companion. It precomputes the two cutoffs per statement. Keyed plans
  are saved separately even if ordinary measurement fails.

## Why this preserves visibility

Only the companion's ID input changes. Its security barrier encloses the
company join and the same domain, location and moderation predicates as
032. Write Q for the existence of an actively quarantined source, U for
an unquarantined source. The 032 condition is no sources or U, equivalent
to (not Q) or U. With no sources both accept. With just quarantined
sources both reject. With any unquarantined source both accept.
Testing Q first avoids building two full sets when quarantine is empty.
The same job supplies the `tech_unsure` tested by 040.
An active hold excludes the ID, and an unsure job still needs both the switch
and 040's hidden-tech pick, including its apply-by check. Matching projections
exclude ordinary jobs past apply-by too, so even a complete matching projection
alone cannot represent Browse. No branch depends on 043, its health flag or a
new grant. The ordinary reader remains usable when ready reads are unavailable.

Before backfill, no confirmation is required. After backfill the old lateral
query picks the latest timestamp passing the per-board cutoff and tests that
it is non-null. A null timestamp cannot satisfy that comparison. Therefore
the test succeeds exactly when at least one joined source and board passes
the same comparison. EXISTS can hash the IDs or probe by job ID. It cannot
multiply rows. Quarantine remains independent of which source confirms.
Both gates read the same statement snapshot and IST day. There is no timestamp
cache. The companion still joins the same date basis and creation groups and
retains all date expressions, column permissions and the outer barrier.
Future changes to 032 or 040 publication gates must keep 048 in sync.

## Synthetic checks

`TestPublicationVisibility` compares each sorted ID list, including duplicates,
to Browse and explicit expectations. It covers pre-backfill missing and null
sources, late postings, ordinary apply-by, two confirmations, split quarantine
and confirmation, all quarantined, moderation, holds, hidden tech, invalidation,
absent ready views, domain and location changes, expired resolved jobs,
vector invalidation and rollback. In a disposable transaction it substitutes a
session clock for statement time in the installed definitions. Only that clock
moves between three reads spanning IST day seven for an ordinary source and
day fourteen for an older Workday source. The test rolls back all DDL.
The clock simulated midnight without an overnight wait.

The API checks a fresh candidate statement per call and compares the first
two pages and every ordinary candidate to the ready sequence checked against
canonical membership and LJ-14 order. The extra ordinary calls follow the
existing ready verification and use a warmed fixture. They are diagnostic.
The one-ID and 20-ID plans use the API projection with default join settings.
The plan guard rejects a sequential source scan on this analyzed fixture.

## Actions measurements

Milliseconds throughout. PostgreSQL 18.7 x86-64, JIT off, 4 MB work memory,
384 MiB Java heap cap. All four samples count, including the first for this
fixture. The median averages the two middle samples. Runner speed varied.
In particular, the unchanged listed control ranged from 89 to 149 ms.
The measured change cannot all be attributed to SQL.

| API run | Ready samples in order | Median | Verification scan / statements | Four-call thread allocations, bytes |
|---|---|---:|---:|---:|
| 52431574484 supplied | 2612, 2243, 2197, 2253 | 2248 | 2050 / 9 | 2,347,006,200 |
| 52437594321 tests | 2015, 1738, 1699, 1621 | 1718.5 | 1607 / 6 | 2,347,013,080 |
| 52439035430 round 1 | 2563, 2206, 2141, 2077 | 2173.5 | 2037 / 6 | 2,385,415,856 |
| 52440453236 round 2 | 1486, 1394, 1269, 1131 | **1331.5** | 1132 / 6 | 2,347,003,704 |

The ready candidate statement ran exactly once per timed search. The separate
verification counter watches all wrapped data sources, so its total can include
other threads. It does not measure the entire search request. The final ordinary
calls likewise issued four candidate statements. Allocations include garbage
and checks. Neither peak heap at 100k nor process RSS was measured.

| Run | Ordinary samples | Median | Four-call bytes | Ordinary SQL | One ID / 20 IDs |
|---|---|---:|---:|---:|---:|
| Tests | 3526, 3547, 3571, 3514 | 3536.5 | 2,346,870,344 | 2592.097 | 0.340 / 664.767 |
| Round 1 | PostgreSQL reported cancellation during ordinary search | — | — | — | not captured |
| Round 2 | 2933, 2894, 2823, 2829 | **2861.5** | 2,346,861,744 | 1988.435 | 0.332 / 0.557 |

The final ordinary samples all met the 3-second MA-9 target. Ready met the
stricter 1,500 ms median gate by 168.5 ms. The two pages (40 slugs) matched
the supplied result. Both paths produced the same 100,000 distinct IDs at every
position, with no narrowing. The separate five-edit case narrowed 100,005 to
100,000 with 200000 first. The date, grant, alert, recorded search and digest,
and missing or incomplete projection tests passed. A pass on this synthetic
fixture cannot establish deployment latency.

### Plans

| Run | Listed control | Ready SQL | Publication keys | Companion | Ready allowing nested loops |
|---|---:|---:|---:|---:|---:|
| Supplied | 149.132 | 1712.645 | 1436.739 | 1263.732 | 1775.110 |
| Tests | 90.940 | 1297.863 | 1082.745 | 926.764 | 1357.849 |
| Round 1 | 139.711 | 1439.529 | 1089.039 | 874.258 | 1503.673 |
| Round 2 | 89.241 | 735.920 | 516.791 | 374.703 | 746.579 |

These are separate overlapping executions. In round two the ready query
hashed confirmed IDs from a single scan of 100,003 sources and one scan of
17 boards. The two cutoffs became InitPlans 11 and 12. With no active quarantine,
the quarantine probe stopped after one source and the second probe never ran.
The original companion read all 17 boards 100,001 times. Shared hits on the
whole ready plan fell from 432,947 to 24,517. The remaining jobs scan for
date basis and cluster aggregation are separate from visible ID selection.

The sort still estimated 9,322,343 rows for 100,000 actual, spilled 22,928 KiB
and retained the same evidence and ID order. The ready plan used 3,354 temp
blocks read and 3,775 written. The keyed plans used job and source indexes
with one and twenty board probes respectively. The ordinary **matching**
view still has its own 100,001 board probes. That view is outside 048.
The fixture has only 17 boards and does not benchmark heavy quarantine.

### Other budgets and retained heap

| Run | 20k ordinary / ready pages | Candidates ordinary / ready | Seek / Browse | 100,005 ready | Meaning / role / combined / judge first / judge later extra |
|---|---:|---:|---:|---:|---|
| Supplied | 914 / 450 | 850 / 395 | 17 / 635 | 2214 | 19 / 13 / 33 / 6 / 1 |
| Tests | 694 / 346 | 648 / 309 | 17 / 480 | 1725 | 33 / 5 / 21 / 13 / 2 |
| Round 1 | 1117 / 505 | 857 / 373 | 16 / 641 | 2128 | 64 / **33** / — / — / — |
| Round 2 | 529 / 208 | 476 / 186 | 10 / 325 | 1104 | 16 / 18 / 36 / **27** / 1 |

Both final 20k pages met the 800 ms target. Final minima were 492 / 508
for meaning (extra <100), 492 / 510 for roles (≤25), 513 / 549 for combined
(≤40), 508 / 535 for judge page 1 (≤20) and 8 / 9 for judge page 16 (≤20).
The page 1 failure stopped the method before its page 16 assertion, so the
last comparison is measured only. The evidence does not isolate a cause for
the 7 ms miss. No scoring, thresholds, sample selection or resources changed.

| Run | 20k vector table and vectors, MB | Reload with 64 lists / combined, MB |
|---|---:|---:|
| Supplied | 9.7 | 33.97 / 33.99 |
| Tests | 9.7 | 34.01 / 34.01 |
| Round 1 | 9.7 | 34.04 / 33.96 |
| Round 2 | 9.7 | 34.06 / 33.92 |

Final retained deltas also included 14.01 MB after replacements and 12.8 MB
after background steps, within the 15 and 25 MB limits. Both reload variants
remained below 35 MB. Units are decimal MB.

## Reproduction and limits

Only branch-push Actions ran builds and tests. Used
`git push origin HEAD:refs/heads/task/posting-dates-view-cost` and
`gh run list -b task/posting-dates-view-cost`. The API task uses
`mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify`.
Watched each numeric run once.

```sh
gh run watch 52437594321 --interval 30 --exit-status
gh run watch 52437594194 --interval 30 --exit-status
gh run watch 52439035430 --interval 30 --exit-status
gh run watch 52439035415 --interval 30 --exit-status
gh run watch 52440453236 --interval 30 --exit-status
gh run watch 52440453281 --interval 30 --exit-status
```

Verified run heads with `gh run view` and read artifact ZIPs in memory with
`gh api`. Compare `publication-room.txt`, `publication-room-plans.txt`,
`publication-ordinary.txt`, `publication-keyed.txt`, `publication-cost.txt`,
`publication-limit.txt` and the matching JUnit XML. Earlier runs have only
the probes available at their revision. Used `git diff --check` locally.

The API failure skipped downstream role isolation, packaging and connected
browser steps. The changed Java test matched the [CI-formatted file](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52440453236/artifacts/18109544544)
by direct comparison. The final format step itself was skipped. No runs were
restarted. No prior migration, grants, scoring, reader or writer code changed.
No installation, live traffic, release or deployment occurred.
