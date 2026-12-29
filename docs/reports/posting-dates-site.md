# Posting dates on the site

## Progress

### Publication performance follow-up, 2026-12-29 IST

**Stopped after one implementation round. The 1,500 ms budget remains blocked.**
[`485be00ef4cfe8ad072125c8ede30d57fe53aae4`, API 52431574484](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52431574484)
passed 372 of 373 tests with zero errors or skips. Only `broadReadyPublicationBudget`
failed, at 2,248 ms. The [API artifact](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52431574484/artifacts/18107082686)
contains the plans, service samples and JUnit results. The five changed Java
files matched the [formatted source](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52431574484/artifacts/18107351410).

Base `522fdce586820c25f25b4433b3681649b0c62980` failed two of 372 tests
in [API 52379505667](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52379505667).
The [API artifact](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52379505667/artifacts/18085257608)
shows 4,099 ms on the first call and 3,374, 3,313 and 3,398 ms on the next three.
The 3,386 ms median missed 1,500 ms. Role minima were 966 / 992 ms (+26 against
25). The role assertion stopped that method before the combined and judge comparisons.

#### Where the time goes

The four plans below are separate executions on the same data. Their times overlap.
The control omits publication and cannot implement LJ-14. The ready query reads
the companion once, materializes narrow keys, joins by ID and sorts the filtered
rows by publication key and numeric ID before taking the extra row for narrowing.
Its estimate of 12,431,857 rows at the sort was high. It actually sorted 100,000,
spilling 22,928 KiB. The keys also spilled at 4,097 KiB.

Inside the companion, 100,003 job rows yielded 100,001 source checks and one
failed confirmation, leaving 100,000 visible rows. Each check looked up sources
by job ID and joined to boards to apply the platform deadline before taking the
latest confirmation. The board side read all **17** rows 100,001 times, or
1,700,017 row visits and 100,001 shared buffer hits. These were database loops
inside one statement. The whole per-job confirmation subtree accounted for
400,005 shared hits. With node timing off there is no isolated board time.
The fixture reuses a board per synthetic company. The plan does not predict the
access method or cost for a larger board table.

The application can choose the outer join shape but cannot replace this internal
visibility check through its existing column grants. Ready matching alone lacks
the evidence needed to detect edits, legacy exclusions, clusters and corrections.
Limiting it before the join would change which jobs survive the cap.

#### Test-first measurement and round one

[`c38afec9`, API 52430649213](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52430649213)
failed three of 373 tests. The new regression saw the catalog resolution count
rise from six to eight for identical adjacent skills. The two timing failures
were 3,851 ms and +29 ms. The [API artifact](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52430649213/artifacts/18106813262)
adds a fifth plan after all four measurements. Allowing nested loops with
merge joins still off kept the same board scans and took 2,077 ms versus
2,016 ms. Keep the outer join safeguards.

Round one keeps the ranking SQL and transaction unchanged. `Matching.RankingScorer`
belongs to a single ranking with a fixed profile and search. It reuses at most
the last skill and role components independently. Each component sees exactly
the immutable inputs in its equality check, including the applicable scoring
switch. Experience, location, text version, vector effects, level, score, band
and cutoffs still run per job. Cards score independently. No inputs or components
are shared across rankings. `ProfileCatalog` compiles the same normalization
patterns once and uses a fresh matcher for each string.

#### Comparable Actions results

PostgreSQL 18.7 x86-64, JIT off, 4 MB work memory, Java heap capped at 384 MiB.
Same exact 100,000-job test, filters, ranking, timing boundaries and four samples
including the first. Cold means first for this fixture. The suite has already used
the database and JVM. These are separate runners. The control and companion vary
even without SQL edits, so the entire latency difference cannot be attributed to Java.
All timings below are milliseconds.

| Run | Cold | Warm in order | Median | Verification scan without scoring | Role off / on minima | Extra |
|---|---:|---|---:|---:|---:|---:|
| 52379505667 base | 4,099 | 3,374 / 3,313 / 3,398 | 3,386 | — | 966 / 992 | 26 |
| 52430649213 tests only | 4,399 | 3,830 / 3,872 / 3,772 | 3,851 | 2,477 | 1,018 / 1,047 | 29 |
| 52431574484 round one | 2,612 | 2,243 / 2,197 / 2,253 | 2,248 | 2,050 | 844 / 857 | 13 |

| Run | Listed control | Ready | Keys | Companion | Ready allowing nested loops |
|---|---:|---:|---:|---:|---:|
| 52379505667 | 131.582 | 1,736.156 | 1,480.605 | 1,244.508 | — |
| 52430649213 | 157.963 | 2,015.772 | 1,662.757 | 1,393.148 | 2,077.250 |
| 52431574484 | 149.132 | 1,712.645 | 1,436.739 | 1,263.732 | 1,775.110 |

All ready plans kept the same hash join, 17 × 100,001 board scan, sort order and
spill sizes. Every timed call executed the ready candidate statement exactly once.
The separate verification scan measured through JDBC mapping and ID collection.
Its unfiltered `SqlGate.counter("")` observed 6 then 9 executions. This gate watches
all wrapped data sources across threads. It cannot identify the extra three.
The unchanged ready path issues six explicit statements for installation, completeness,
watermark, two transaction-local join preferences and the candidate read. No new
SQL was added to the service. The verification counter is not a per-request total.

| Run | Four calls, thread allocation (decimal GB) | 20k vector table + vectors (MB) | Reload + 64 lists / combined (MB) | 20k original / ready page (ms) | 100,005 ready (ms) |
|---|---:|---:|---:|---:|---:|
| 52379505667 | — | 9.7 | 33.96 / 33.91 | 1,007 / 563 | 2,340 |
| 52430649213 | 15.402 | 9.7 | 34.04 / 34.03 | 1,074 / 550 | 2,676 |
| 52431574484 | 2.347 | 9.7 | 33.97 / 33.99 | 914 / 450 | 2,214 |

The calling thread allocated 15,401,642,440 then 2,347,006,200 bytes across
the four calls and their checks, down 84.8%. This counts cumulative allocations,
including garbage. The retained heap deltas come from the separate existing 20k
test. Peak 100k heap and process RSS were not measured. The fixture repeats
skill lists heavily. More varied inputs may see less reuse. Round one reached
combined scoring (+33 of 40 ms allowed) and judge (+6 and +1 of 20 ms allowed).
The 20k original path still missed the 800 ms target. The ready path met it.

Every run confirmed 100,000 distinct candidates, equality to canonical membership
and every position against the full evidence order. The 40 slugs on the first two
pages matched across runs. The separate five-edit fixture still narrowed 100,005
to 100,000 with 200000 first. The recorded response, fallback, calendar, eligibility
and permission tests passed in round one.

#### Remaining blocker and verification

The median fell 1,138 ms from the requested base but still needs 748 ms.
The last ready plan alone exceeded the service budget by 213 ms. Even the
separate evidence projection took 1,437 ms before the matching join, sort,
transfer, scoring and cards. Changing the outer join preference did not eliminate
the per-job confirmation work. No safe API-only change identified can close this
gap while retaining the companion and the complete ordered eligible set.
Stopped without a speculative second round. Reducing that database work would
require separate review of how the companion supplies confirmed public evidence.
No schema, grant, fixture, timing gate or resource changes were made.

Only branch-push Actions ran builds and tests, using the Maven command in the next
section. Watched `gh run watch 52379505667 --exit-status`, `gh run watch 52430649213
--interval 30 --exit-status` and `gh run watch 52431574484 --interval 30 --exit-status`.
Verified run SHAs with `gh run view` and read the API artifact ZIPs in memory with
`gh api`. Compared `publication-room.txt`, `publication-room-plans.txt`,
`publication-cost.txt`, `publication-limit.txt` and the JUnit reports. Used
`git diff --check` locally. No restarts, local builds, local tests or live data.

### Broad ready latency investigation, 2026-12-29 IST

Started at `74b341f31d3b9734744e208e4ec3a4f74ec9689b`. All three attempts of
[API 52362834321](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52362834321)
used that SHA. The first two each failed only the role comparison in
`meaningStaysWithinItsLimitsForTwentyThousandJobs`. The third was already
complete. No attempts were restarted for this investigation.

| Attempt and API artifact | 20k role off / on minima (ms) | Extra vs 25 ms | Companion (ms) | 20k ready scan / page (ms) | 100,005 ready page (ms) |
|---|---:|---:|---:|---:|---:|
| [1](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52362834321/artifacts/18077558561) | 582 / 612 | +30 | 174 | 282 / 346 | 1,814 |
| [2](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52362834321/artifacts/18078492966) | 984 / 1,010 | +26 | 311 | 467 / 588 | 2,943 |
| [3](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52362834321/artifacts/18079717107) | 470 / 482 | +12 | 129 | 221 / 300 | 1,603 |

The role test takes the minimum of six measured samples on each side.
It never switches publication off. An overhead miss there cannot identify
a date regression. Companion, broad read and both role arms also slowed in
attempt 2. The companion counted 20,029 rows on attempts 1 and 2 and 20,005
on 3. The 100,005 test makes one HTTP request with company and profile
filters, Newest sort, five edit stamps and a 100,000 cap. It proves
narrowing and first position. These observations span separate runners.

#### Comparable service measurement

Tests first in `522fdce586820c25f25b4433b3681649b0c62980`,
[API 52379505667](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52379505667).
Use the API task workflow on a branch push. It runs
`mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify`.
The API artifact includes `publication-room.txt`, `publication-room-plans.txt`,
`publication-cost.txt`, `publication-limit.txt` and the JUnit reports.

[Room for jobs](room-for-jobs.md#measurements) recorded 1,130, 1,093, 1,055
and 1,055 ms, median 1,074 ms. Its ready SQL plan took 95.045 ms.
Use the same broad search with cleared role, experience, work mode, job type
and location filters, Show more, default Best match, two years of experience
and five skills. Count the whole service call through snapshot creation and
cards. Each call starts a new ranking. Report the first call as cold for
this fixture only. The JVM and database can already be warm. Take the
middle pair of all four samples, including the first, against **1,500 ms**.

The API fixture reuses the room job distribution, retains any existing
published test jobs and fills to exactly 100,000. It uses the normal suite,
without the manual benchmark's preceding 10k stage, alternating original
view calls, vector memory exercise or forced garbage collections. Measure
the ready path directly. Collect plans after timing. Compare the earlier
listed-at SQL only as a diagnostic on the same data. It cannot serve
publication-ordered results. The other plans separate the actual ready
statement from evidence keys and the underlying public companion. Plan
times omit JDBC transfer, scoring, snapshot and card creation.


### Actions repair from cdf19c6, 2026-12-28 to 2026-12-29 IST

Work stayed on `task/posting-dates-site`. Only Actions ran tests, builds,
synthetic PostgreSQL fixtures and browsers. No live reads, rollout or grant changes.

- Web 52108242356 failed at http.test.ts lines 120 and 337. Both looked
  through the inline source of `validPublication` for the word updated.
  API 52108242231 measured 1,450 / 1,496 ms for combined scoring off / on,
  46 ms extra against 40 allowed. Run 52107700655 measured 41 ms extra.
- Tests first in `1da2d001`. Web 52358430650 reproduced both failures,
  accepted dateUpdated and ordered offset timestamps at millisecond precision.
  API 52358430675 returned posted instead of first_seen for an edit and
  measured +26 ms for role labels against 25 allowed.
- `9410e17c` exempts only the serialized validator inside a nonce script.
  The markup checks still cover notices, attributes and other script copy.
  Playwright checks actual visible body text in live and offline states.
  Both validators reject dateUpdated, lastEditedAt and modified_gmt alongside
  the existing aliases. Sorting keeps offset fractions for preview inputs.
  The strict outage file still requires UTC timestamps.
- `15592f44` and `df3f9d54` distinguish a missing ranked timestamp from a
  tracker-only fact. The inline client rejects an unconfirmed exact posting
  and keeps a literal month. Detail checks assert the term and value separately.
  Web 52359375475 passed unit tests, then exposed TS2554 on the three-argument
  append. `6aef32b3` appends the two pieces of text and the calendar span
  separately without changing their order.
- `a1d81059` adds 100,005 synthetic jobs to exercise the ready path with
  the actual cap. The five newest IDs carry edit stamps. Check that the
  page starts at 200000, has a continuation and reports exactly 100,000
  ranked jobs and narrowing. The ordinary and ready 20,005-job fixtures
  still run separately with the 20,000 test cap.

### Timing investigation

All times below are elapsed milliseconds on synthetic Actions fixtures.
The columns off and on refer to the original and ready matching views.

| API run | Visible | Companion | Scan off / on | Seek | First page off / on | Browse | Ready 100k |
|---|---:|---:|---:|---:|---:|---:|---:|
| 52108242231 | 20,029 | 310 | 943 / 454 | 174 | 1307 / 709 | 669 | — |
| 52358430675 | 20,029 | 305 | 1034 / 512 | 197 | 1294 / 745 | 710 | — |
| 52359375426 | 20,029 | 323 | 1020 / 491 | 199 | 1329 / 804 | 763 | 4054 |
| 52360619085 | 20,029 | 312 | 975 / 486 | 209 | 1281 / 783 | 776 | 4007 |
| 52361926673 | 20,029 | 174 | 535 / 272 | 11 | 591 / 333 | 389 | 1669 |

The first two 100k runs missed the three-second target. The 20k original
path also exceeded 800 ms. Combined scoring measured +63 and +61 ms.
An experiment in 52359375426 evaluated the same date acceptance predicate
once per row. The identical aggregates took 348 and 345 ms versus 357 and
352 ms inline. That small difference did not justify a projection change.

The [synthetic plans](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52360619085/artifacts/18077912540)
show why a small card read was expensive. For 40 IDs, ANY restricted the
date basis but PostgreSQL materialized all 20,029 visible rows and discarded
801,120 join pairs. The probe took 264 ms. The candidate plan sorted both
inputs by ID for a merge, then sorted again by publication order, spilling
3,176 KiB. Both scoring settings use these reads. This does not attribute
the entire difference between settings to dates.

`3868c2ff` uses a bounded equality lookup inside the same statement for up
to 40 IDs and keeps the set scan for longer seeks. The broad ranking
transaction prefers a hash join. The optional scoring settings, six timed
samples per arm, assertions, timeouts and query limits remain unchanged.
The temporary plan and aggregate comparisons are preserved in the Actions
artifacts. The permanent timing probes run with the tests.

[Web 52360618780](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52360618780)
passed at `4fa4f3f6` with the [browser gallery](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52360618780/artifacts/18077841817).
Verified all four indexes and 380 PNGs in memory. Inspected light mobile
all-5, light desktop saved-5 and tracked-detail-5. The entire day stayed
on one line, including in the narrow lane. [Web 52361926576](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52361926576)
also passed, including a negative test for visible and accessible update claims.
The gallery now requires 95 distinct entries per project and theme.

[API 52361926673](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52361926673)
at `9cc226cc` passed the date and cap tests and measured 722 / 746 ms
for combined scoring (+24 ms). The judge comparison on page 1 measured
679 / 700 ms (+21 against 20), the only failure in 371 tests. Page 16
measured 10 / 10. The [timing artifact](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52361926673/artifacts/18078502045)
includes the 100k case. The seek improvement agrees with the plan.
The companion time also changed substantially without a change to that
query, so the whole improvement cannot be attributed to this patch.
Runner variation remains a risk for the paired thresholds.

### Reproducing verification

Used `git diff --check cdf19c6a`, `git push origin HEAD:task/posting-dates-site`,
`gh run list -b task/posting-dates-site` and numeric watches such as
`gh run watch 52361926673 --exit-status --interval 35`.
Read Actions job output and artifact ZIP entries through `gh api` in
memory. Use the two task checks on the final commit for exact-tip results.
Both workflows use path filters. A subsequent report-only push would
leave that new commit without checks. The web check runs the fixture,
unit, type, build, Playwright and release package checks. The API check
runs formatting, synthetic database tests, role isolation, connected
Worker checks and outage exercises. See the run steps for their commands.

### Local follow-up on 2026-12-27

Local only. Started at the orchestrator's integration `b1839cc` of `5c63f8f`
and the revised 048 from `fd4790a`. No push, build, tests, gallery generation,
live access, grant or deployment in this follow-up. Previous green runs do
not verify the changes below.

- `b784e1c` added the regression cases first, including literal periods, both
  India midnight edges, notification windows and date wrapping. The Java
  validator became package-visible for synthetic tests. Failures on the
  previous implementation were expected from inspection at that point.
- `0ce8b02` and `956e0a9` corrected evidence and calendar validation.
  `7392812` keeps only the calendar token together so labels still wrap.
- `e788987` covers the old file upgrade, tracker, UTC filters and a simulated
  digest checkpoint. `f4116ee` and `7817b29` add the corrected outage reader
  capability while preserving the strict response for older Workers.
- `176ffb0` checks the revised private relations are installed and unavailable
  to the API. `fb07bb1` and `7e9ee3b` cover the missing null field on live
  responses and India-day parity with timestamp-only clients. Outage files
  still require the exact row shape, including the nullable `postedAt` key.

### Reading the CI evidence

The API test artifact contains `publication-cost.txt`, `publication-limit.txt`
and the JUnit reports. The cost file covers the companion, candidate scans,
page seek, both first pages and browse. The limit file measures a full
ready first page. MA-9 targets 800 ms through 20k and three seconds at
100k. The three-second JDBC timeout is unchanged.

In the preview browser artifact open each
`test-results/publication-publication-gallery-{dark,light}-{desktop-1280,mobile-360}/index.html`.
There are 13 examples on seven surfaces and four additional panel states
per layout and theme, 95 images per index. The line checks measure the
calendar text against its parent and viewport after fonts load.

### Previous site milestone at 5c63f8f

[API run 52086991516](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52086991516)
passed at `cb66998`. [Web run 52084857402](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52084857402)
passed at `eb04449` with identical web sources. The final report is documentation only.
No PR, merge, deployment, live traffic or live privilege change.

Started on `task/posting-dates-site` at `303aee7`. The first push `b33185d` added
synthetic regressions. Web run 52083122278 failed at test. The JUnit report from
API run 52083122259 identified the missing publication object on the discovery detail.
The first implementation at `9fe638a` passed web run 52083762746. API run
52083762572 exposed an independent tracker test context, the existing judge_state
column grant, an old digest fixture, recorded responses and SQL probes tied to the
old projection, and two failures on 20,005 rows. The next push at `4151e97`
materialized narrow publication keys once per candidate query, bounded the first
page seek on both paths, and added timing, rollback and screenshot coverage.

Web run 52084304592 passed. API run 52084304546 still failed two large
catalog cases. Run 52084857364 completed both raw candidate reads with the
transaction-local planner change but still failed the complete requests.
At `c7e11f5` a bounded ID restriction inside the card date projection removed
both failures. Run 52085493352 passed all 364 Java tests and the role proof
before a later push superseded its connected steps. Run 52086372310 at
`9969dba` removed the planner setting as a comparison and returned both 503s.
`cb66998` restored the same application source as `c7e11f5` and retained the
new timing checks.

## Earlier measured checks before revised 048

All builds, database fixtures, tests and browser work for that earlier milestone ran on Actions. Local
work used repository reads and edits, Git, numbered watches and in-memory
inspection of Actions test reports, formatted Java source and artifact entries.
The commands included `git diff --check 303aee7`, `git push origin HEAD:task/posting-dates-site`,
`gh run watch 52084857402 --exit-status --interval 35` and
`gh run watch 52086991516 --exit-status --interval 35`.

[Web run 52084857402](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52084857402)
passed at `eb04449`. The [browser artifact](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52084857402/artifacts/17966505693)
contains 324 publication PNGs. Open
`test-results/publication-publication-gallery-{dark,light}-{desktop-1280,mobile-360}/index.html`
in the extracted archive. Each index covers eleven fixtures on All jobs, For you,
outage list, saved tracker cards, tracked detail, direct link and outage detail,
plus both views loading and open on a clustered creation date. These are
loopback fixtures rendered with the site templates. The artifact inventory
and Playwright assertions were checked. No local browser was used.

API Actions passed 364 Java tests, fresh schema setup, the API role proof,
connected mobile and desktop flows, production Worker connected checks,
two saved-copy refreshes followed by a jobs-only outage, and Java formatting.
The [test artifact](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52086991516/artifacts/17967546141)
records synthetic elapsed milliseconds in
`publication-cost.txt` alongside the JUnit reports. The fixture has
20,005 candidates and a 20,000 test cap. The full application cap remains
100,000. The tiny and large tests cover different things. `ReadyLimitsTest`
exercises the 100,000-ID snapshot size and eviction budget in memory. No
100,000-row database latency claim follows from this measurement.

| Actions API run | Visible rows | Companion | Ordinary scan | Ready scan | Page seek | Ordinary first page | Ready first page | Browse |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| 52085493352 | 20,029 | 277 | 927 | 410 | 192 | 1,242 | — | 705 |
| 52086372310, planner comparison | 20,029 | 258 | 966 | 423 | 193 | HTTP 503 | — | — |
| 52086991516 | 20,005 | 98 | 413 | 205 | 61 | 586 | 285 | 254 |

The last pre-follow-up ordinary and ready first pages met the 800 ms target. An earlier
ordinary page with the same application source exceeded it. These are single
CI samples with different fixture counts. Runner load was not measured. They establish no
percentile or production guarantee. Neither the three-second statement timeout
nor the candidate ceiling was relaxed. The broad query materializes only the
ID, posting and order key for the visible catalog, with a transaction-local
preference against nested loops. Small reads bind their ID arrays separately
inside the date query. No cross-request evidence cache is needed.

## API contract

Signed-in cards, detail, matching cards and extended outage rows add this object.
The same object accompanies a public job in tracker summaries and entries.

```json
{
  "postedAt": null,
  "publication": {
    "kind": "posted",
    "source": "relative",
    "value": "2026-11",
    "precision": "month",
    "approximate": true
  }
}
```

- Consume `date_kind`, `date_source`, `date_precision`, `approximate` and
  `date_value` from revised 048. Use `date_period` when the day is null.
  An employer period uses the same shape as above with its actual source
  and `approximate=false`. Neither period carries a timestamp or qualifies
  as new. Weeks require approximation. Compare written employer days to
  the UTC calendar encoding and keep their literal day. Validate instants
  and unknown legacy timestamps against the supplied India day. 18:29:59 UTC
  and 18:30 UTC fall on consecutive days in India.
- Preserve heading and metadata days, Lever and career creation provenance.
  A null live fact can still have private historical evidence. Respect the
  view's exclusions of historical edits and unresolved JSON. Keep
  `legacy.posted_at` only when the companion permits it. Discovery replaces
  missing evidence, edits and late stamps including unverified clocks later
  than discovery within the same India day. Literal UTC midnight may be
  later than the original discovery clock on the same India day.
- A confirmed `posted` row requires a non-null effective time, no approximation,
  no cluster and no late day. The SQL projection also requires posted-within
  eligibility to populate `postedAt` and the opening. Freshness eligibility gates
  primary order. Both notification paths also require newness eligibility.
  Clustered creation produces `online_since` even with a populated raw timestamp.
  Original `first_seen` displays in India. A closed or unavailable tracker job
  has null evidence. Old missing dates stay unavailable. A title/company-only
  signed-out preview remains private by design. No structured datePosted is emitted.
- Confirmed order uses epoch microseconds plus 2 × 10^16. Remaining evidence uses
  a calendar prefix plus 10^16, with omitted units padded with zeros for
  comparisons only. These are numeric sort keys only. Both break ties by descending
  numeric ID. Older unshifted browse cursors restart. Browser page numbers follow
  the returned previous cursor. Profile snapshots still pin IDs, scores, search day,
  sort and filters. Pages reread visible evidence. Replacing a list or switching
  views clears prefetched details. The next full ranking reflects corrections.
- SF-4 retains the inclusive UTC midnight boundary N days before the search date
  and excludes later days. It runs before candidate and digest limits. Ranking
  keeps match bands and the existing Best match percentage. The refresh prompt
  requires an ID above the snapshot watermark with discovery and posting after
  the snapshot. Digest candidates require discovery and posting after consent
  and an ID inside the uncovered interval. The checkpoint covers ineligible
  IDs too. Reclassification cannot reopen a completed window. For literal
  days require a strictly later India day than the checkpoint. A same-day
  clock cannot be inferred. SF-4 keeps its UTC search boundaries.
- The new Worker requests `X-Naukri247-Publication: 2` for the authenticated outage
  catalog. The API validates the fenced bytes before deriving a strict ten-field
  legacy representation and its own SHA-256 for earlier Workers. An existing
  old file can be re-exported at the same qualifying refresh. The 20,000-row
  and 8 MiB bounds still include JSON overhead. More bytes per job can reduce
  the number saved. Health, last checked, age cutoffs and hold revisions remain
  independent. No per-job network reads were added.

## Rollout and rollback

These are instructions for a separately authorized release. No live grants were made.

1. Confirm the historical writer assumptions in [the migration handoff](posting-dates-all.md#historical-cutover).
   Pause old ingestion and digest delivery. Install final 048 under that
   boundary. An intermediate 048 is unsafe. Do not restart a writer that
   can insert unclassified edits after the private snapshot. Keep recovery off.
2. Retain `ops/verify-api-role.sql` in isolated CI in the original privilege
   state. It includes write probes and rejects a second function. Never use it
   as a live diagnostic. The active 048 state has a separate read-only proof.
3. As jobs owner grant only the threshold function, then the named columns
   in one transaction. No table-wide or raw timestamp access is required.

```sql
BEGIN;
GRANT EXECUTE ON FUNCTION jobs.creation_day_threshold() TO naukri247_api;
GRANT SELECT (id,date_kind,date_source,date_value,date_precision,approximate,
  first_seen_at,after_first_seen,creation_cluster,effective_posted_at,
  posted_within_eligible,freshness_eligible,newness_eligible,date_period)
  ON jobs.published_job_dates TO naukri247_api;
COMMIT;
```

4. As `naukri247_api` from the repository root run the exact proof below.
   Expect a successful block and the initial threshold of five. Require
   column-only access with no grant option. No access to legacy tables,
   job_date_basis, creation_day_counts, creation_clusters, expired_creation_counts,
   undo objects or the retention trigger function. Only the existing prune
   function and the threshold function may be executable in jobs. Stop
   cutover on any mismatch.

```sql
\set ON_ERROR_STOP on
BEGIN READ ONLY;
\i api/verify-publication-role.sql
SELECT jobs.creation_day_threshold();
ROLLBACK;
```

5. **API first, existing Worker.** Drain the previous API and ranking snapshots.
   Start the new API with the verified grants. Check ordinary and ready queries.
   The existing Worker ignores additional fields and sees only confirmed
   `postedAt`. An absent, unknown or version 1 reader header gets the strict
   ten-field saved row. Version 1 of the reader expected UTC display days
   and rejected literal periods. The envelope stays schemaVersion 1.
   Retain the digest and visibility fence on a valid older ten-field file.
   Its timestamps alone cannot establish historical provenance. Regenerate
   from 048 at the same qualifying refresh and verify before relying on
   corrected offline dates. An intermediate extended copy with a mismatched
   UTC day fails validation and requires regeneration. Never bypass its fence.
6. **Updated Worker second.** Confirm that reader version 2 receives the
   full evidence and matching digest. Verify both response shapes, visibility,
   backward paging, old-cursor restart, detail, tracker and alert checkpoint.
   Timestamp-only responses retain India rendering. Missing evidence remains
   unavailable. An earlier API can return the strict copy to the new reader.
   This compatibility does not make the earlier API safe for classified data.
7. **Corrected writer last.** Activate only after both consumers and the
   refreshed copy are verified. Resume delivery with the effective gates
   active. Bounded recovery needs separate authorization.
8. For Worker rollback keep the compatible API serving the strict copy.
   For writer rollback pause ingestion and retain the effective API and schema.
   An old API can expose hidden edit stamps and cannot read an extended file.
   Before full rollback pause affected delivery, establish a compatible data
   state and validate a compatible saved copy with its matching current fence.
   Never restore stale visibility. Drain all readers of 048 before revoking
   the columns and then the threshold function.

```sql
BEGIN;
REVOKE SELECT (id,date_kind,date_source,date_value,date_precision,approximate,
  first_seen_at,after_first_seen,creation_cluster,effective_posted_at,
  posted_within_eligible,freshness_eligible,newness_eligible,date_period)
  ON jobs.published_job_dates FROM naukri247_api;
REVOKE EXECUTE ON FUNCTION jobs.creation_day_threshold() FROM naukri247_api;
COMMIT;
```

After revocation the following API login checks must both return false.
CI separately re-runs its original role isolation proof after teardown.

```sql
SELECT has_any_column_privilege(current_user,'jobs.published_job_dates','SELECT'),
       has_function_privilege(current_user,'jobs.creation_day_threshold()','EXECUTE');
```

## Limits

There is no historical publication column on the retained tracker snapshot.
Keeping a publication label after withdrawal would need a separate storage
decision. No schema change is needed for current public openings. This work
does not recover source data, establish live coverage or validate production
latency. It leaves the writer and all baseline reader fixtures untouched.
