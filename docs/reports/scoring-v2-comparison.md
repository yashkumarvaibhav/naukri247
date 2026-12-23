# Structured scoring comparison

## Progress

- Ordering follow-up from `a1c2c6a` · Added regression tests for capped and stretch ties before changing the trial order.
- [Tests first, 6f42c6b](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51372513803)
  failed exactly the two new ordering assertions. The points checks passed. The
  correction changes only the test-source tie order and analysis evidence.

- Audit follow-up from `bc0c0d0` · [Tests first, 0871ff8](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51358752813) produced exactly four assertion failures on the unchanged scorer. The Surefire artifact recorded all before scores below.
- `be4adfb` revises only the test-source trial and tests. Added explicit checks for the 0.25 boundary, open searches, remote scope, relocation and Show more. Five and fourteen required skills represent the owner-supplied median and 90th percentile. All names and combinations are synthetic.

- 2026-12-23 · Started from clean `c9de79c` on `task/scoring-v2-comparison`. Traced the read and scoring paths. Updated the baseline to live Best match after the owner's clarification.
- Extracted the live ranking loop in `baca257`. Added the test-only comparison in `36fa0d4` and the blind export and toy metrics in `78ae141`.
- Checked the normalisation of city preferences and applied it to trial job cities too. The test for the month boundaries now pins the location component and final points.

## What the baseline measures

The control is **live Best match**, because it determines the ordering users see.
Both the production path and the test control feed `MatchingJobs.Ranking`, extracted
from `MatchingJobs.rank`. Prepare skills once as of the search date. For each candidate
in SQL order call `Matching.scorePrepared`. Discard rows below the minimum score before
handling hidden Show more rows. Stably sort by band, then score descending. Ties retain
`listed_at DESC, id DESC`. Listed time is posted time with first-seen fallback (migration 011).
The separate `Matching.compare` helper skips within-band score and lacks that fallback.
It is never used for ranking, pooling or evaluation here.

The live weights for skills, role, experience and location are 50/20/20/10. Required
versus preferred is 3:1. Missing evidence earns half credit. Unverified experience
limits the band to Possible even when the points are higher. The paired tests also
check returned control points and bands against `Matching.score` on the same facts.

### Where the simulation starts and ends

- `MatchingFilters.parse` resolves preferences, defaults to Best match and derives
  0 through ceil(profile years), capped at 60, unless either year bound is explicit.
  An omitted other end then stays open. Fixtures call that parser.
- `MatchingJobsRead.filters` applies visibility, role, year overlap (optionally estimates),
  locations and other constraints in SQL before the 20,000 candidate limit.
  `candidates` streams in listed time and ID order. `opening` uses year buckets and
  treats either populated bound as employer evidence. It cannot prove an exact mandatory
  minimum in months. The synthetic minimum-only examples use floor(months / 12) for
  the v1 bucket and supply the verified months separately for v2.
- Both orders receive the same small slate in place of the SQL result. Some rows
  intentionally violate live SQL filters to probe wrong roles and stretch. This compares
  ranking conditional on supplied candidates. It cannot measure live retrieval or recall.
  `Matching.evaluate` would remove some probes via prerequisites before scoring.
- Newest still retains SQL order inside each band. Snapshots still carry IDs, scores and
  bands into cursor paging with card rechecks. All jobs scores its returned IDs using the
  effective default. `AlertPublisher` checks Strong on its own default-search read.
  No request or configuration selects the trial. Only the shared ranking extraction
  touches production code.

## Trial formula

`ScoringComparison.Order` selects BEST_MATCH or STRUCTURED_V2 in test sources.
Each held skill represents ongoing project use. Both sides use the same catalog names.
The following constants are experimental choices. Points are internal ranking units.

1. Deduplicate required and preferred separately, then remove every required name from
   preferred. Sum in sorted name order. For the four fixed synthetic reference documents
   in `StructuredScoring`, use document frequency `df` and
   `w = min(2, 1 + ln((N + 1) / (df + 1)))`. Java occurs in all four and weighs 1.
   Unseen VHDL weighs 2. The candidate slate and grades never update frequencies.
2. Coverage for each list is `sum(matched w) / (1 + sum(listed w))`. Use required
   coverage R alone when there are no preferred names, `0.8 R + 0.2 P` when both
   exist and `0.5 P` for preferred alone. An empty list has zero coverage. Unmatched
   names are unconfirmed. Missing inputs are separately listed as uncertainties.
3. Role is the fraction of distinct job subdomains selected by the search. Missing role
   evidence earns zero. Skills and role each carry 35 points. Place and mode each carry
   5. Follow the live normalized city match. A remote opening scoped to India, APAC or
   worldwide qualifies when remote India is enabled or remote mode is selected. A
   matching city or qualifying remote job earns all 5 place points. A known outside
   city earns 3 with relocation enabled. A missing city alone cannot earn relocation.
4. Report unused criteria in `notApplied`. Omit the 5 place points without a city or
   remote preference, 5 mode points without chosen modes and 20 experience points for
   an open maximum. Job facts missing for active criteria stay in the denominator and
   earn zero. Report those in `uncertainty`. A verified minimum fits an open maximum.
   Even with an open maximum an unverified minimum is uncertain and caps at Possible.
   An estimate, legacy bucket, optional years or conflicting evidence cannot supply a
   verified minimum. Only the separate verified month fact can establish a cutoff.
5. Compute B for the same opening assuming no stretch. Include 20 experience points
   only when the maximum is active and a verified minimum exists. Round
   `100 × earned / active weight` to the nearest integer, halves up. Cap a disjoint
   known role at 39, unknown role or unverified minimum at 59. Below 0.25 required
   coverage cap at 59, including no listed skills, no overlap and preferred-only lists.
   Below 0.50 cap at 79. Both coverage thresholds are **trial constants**. The cap
   uses R before preferred blending. Retain the 80/60/40 band cuts.
6. With both bounds verified, use `gap = max(0, minimum months − 12 × search maximum years)`.
   With no positive gap keep B. At 1–12 months use
   `max(0, min(59, B − 29) − (gap − 1))`. This single penalty replaces both removal
   of experience credit and the old extra deduction. A minimum Strong score of 80
   yields 51 at month one and 40 at month twelve. Scores of 88 and above yield
   59 through 48. Every otherwise Strong job stays Possible and loses one point per
   additional month. Weaker jobs can fall below 40. Exclude verified gaps above 12.
   Apply minimum score and Show more to the final points and band before sorting.

### Ordering equal trial points

Sort by final points descending. For equal points, compare full-precision smoothed
required coverage R, then rounded pre-cap points, both descending. R excludes
preferred skills. Pre-cap points are the normalized integer from step 5 before any
caps or stretch deduction. This also resolves ties on the stretch curve. A stable
sort preserves the input order of newer listed time and then higher ID for true ties.
Only the analysis key gets the extra evidence. The blind ballot contains neither value.

The first synthetic probe has six 59-point jobs. ID 1 matches all listed requirements
but has an unverified minimum. ID 2 covers two of five requirements. ID 3 covers
only preferred skills. IDs 4, 5 and 6 have no overlap. The first two jobs outrank
ID 3 by R even though its preferred matches help its blended skill score. Among
zero-required-overlap jobs, ID 3 wins on pre-cap points. ID 4 then wins on listed
time and ID 6 precedes ID 5 by ID.

In the second probe a 74-point row stays first even though the three one-month
stretch jobs have higher pre-cap points. The two matching five-skill stretch rows
beat the two-skill row on R. Of those two, the matching city wins on pre-cap points.

| Synthetic probe | Prior IDs | Revised IDs |
|---|---|---|
| Six jobs at 59 | 4, 6, 5, 3, 2, 1 | 1, 2, 3, 4, 6, 5 |
| One 74 and three stretch jobs at 59 | 1, 4, 3, 2 | 1, 2, 3, 4 |

The new probes exercise the ranker separately from the four grading pools. The
existing pool orders and expected ballots stay the same. No formula, eligibility
rule, band, grade or live order changes. More varied pools can change membership
if an evidence tie-break moves an item across the top-three cutoff.

### Earlier formula audit · trial before and after

Both columns below are v2 points. The live Best match control is unchanged.

| Probe | Before | After |
|---|---:|---:|
| Java and SQL held, only Python required | 65 | 59 |
| No skills listed, other facts supported | 65 | 59 |
| Switcher holds only Java from 16 required skills | 66 | 59 |
| Verified minimum and open maximum | 59 | 86 |
| No city, work mode or maximum preference | 59 | 84 |
| Wanted remote, India scope, no city on the job | 84 | 89 |
| Bengaluru requested, Pune offered, willing to relocate | 84 | 87 |
| Fresher at 0 / 1 / 12 / 13 months | 89 / 48 / 37 / excluded | 89 / 59 / 48 / excluded |

The open-maximum examples use a verified zero minimum and full Java and SQL overlap.
The respective denominators are 80 and 70. An unknown minimum still prevents Strong
and Good. With only Java held, both the five- and fourteen-required lists stay at
Possible. Holding all five of the first five names yields Strong on the five-skill job
and Good on the fourteen-skill job.

**No previously asserted paired order changed.** With Show more enabled the same IDs
remain in the same positions. The Python-only and sixteen-skill jobs lose their Good
bands. In the required/preferred fixture the preferred-only row now ties the row
without required overlap at 59. Both have zero required coverage. The preferred-only
row retains its lead on pre-cap points (74 versus 69) under the updated ordering. In the fresher
example the twelve-month row now clears the default 40-point visibility boundary.
The thirteen-month row remains excluded. No judgments were collected.

## Reproduce and grade

The existing `api (task)` push workflow runs `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify`
on Actions. The comparison itself needs no database, network, model, wall clock or account.
`BlindPoolTest` writes into the existing Surefire upload. From this branch retrieve
the exact-tip artifact with these read-only GitHub commands while retained (seven days).

```sh
sha=$(git rev-parse HEAD)
gh run list --commit "$sha" --workflow api-task.yml --json databaseId,headSha,conclusion,url
run=$(gh run list --commit "$sha" --workflow api-task.yml --status success --json databaseId --jq '.[0].databaseId')
gh run download "$run" -n "naukri247-api-$sha" -D "/tmp/naukri247-$sha"
```

1. Give graders **only** `comparison/blind/*.tsv` from that directory. For each query,
   take the union of both top threes with Show more on and no minimum, deduplicate
   within query by job ID, sort IDs, shuffle with Java Random seed 20261223 and assign
   neutral tokens. Tokens are local to each file. No IDs, points, ranker labels, ranks,
   bands, exclusions or grades are supplied. Keep the source, analysis and this report
   away from graders.
2. Fill the blank grade column independently. Use 0 for unsuitable, 1 for weak or
   uncertain, 2 for plausible and 3 for an excellent supported fit. Freeze judgments
   before joining on file name and token. The test uses **toy grades only**.
3. `comparison/analysis/*-key.tsv` contains the full orders, token joins, v2 evidence
   and omissions. Empty token means outside the pool. `*-toy.txt` has synthetic grades
   and per-order metrics. `BlindPool.evaluate` takes one complete token-to-grade map
   per query. Missing, extra and out-of-range values fail. Precision@3 counts grades
   ≥2 divided by three, with empty slots worth zero. DCG uses `(2^grade − 1) / log2(rank + 1)`
   from rank one. Both nDCGs divide by the same best three grades from the pooled
   union. A zero ideal returns zero. No unjudged items beyond the cutoff are evaluated.

## Synthetic examples

| Query | Best match IDs | Trial IDs | What drives the order |
|---|---|---|---|
| Software | 2, 1, 3, 5, 4 | 1, 2, 5, 3, 4 | Two full live matches tie. Smoothing rewards the two-skill match. Empty facts earn 50 live and zero in v2. |
| Electronics | 3, 2, 1 | 3, 1, 2 | UVM has higher reference weight than Java when both rows also ask for SQL. |
| Fresher | 2, 1, 4, 3 | 1, 2, 3 | A maximum of zero and verified minima of 0, 1, 12 and 13 months yield 89, 59, 48 and exclusion. |
| Switcher | 2, 1, 3 | 1, 3, 2 | Complete frontend skill overlap is bounded at 39 for a backend target. |

For a separate two-item arithmetic check, give software ID 1 grade 3 and ID 2 grade 1.
Both orders get precision@2 of 0.5. With `d = 1/log2(3)`, Best match nDCG@2 is
`(1 + 7d)/(7 + d)` and trial nDCG@2 is 1. These labels only exercise the calculation.

## Limits

- The grace curve compresses otherwise excellent jobs into point ties at 88 or above. Its zero
  floor also ties very weak jobs. A separate minimum-match filter can still hide a
  Possible job. Removing unused dimensions makes the remaining evidence count more.
  Preferred-only jobs cannot reach Good under the trial required-coverage rule.
- Smoothing discounts short lists and many unsupported requirements dilute coverage.
  Rarity can amplify extraction mistakes. The rarity cap limits that effect. Role and
  missing-evidence caps can bury good jobs with sparse or inaccurate tags. The
  12-to-13-month discontinuity is deliberate. The trial checks minimum versus maximum
  only and does not resolve other forms of eligibility.
- Until the skill registry exists, assume exact current canonical strings, uniform
  ongoing use and correctly separated required and preferred facts. Stable IDs,
  alias collisions, renames, versions, families, transferable skills, custom names,
  confidence, recency and representative frequency estimates need separate validation.
- A real rollout would require verified mandatory month provenance before candidate
  budgeting and consistency across personalized surfaces. This experiment establishes
  neither production readiness nor calibration. A tiny pooled set misses anything both
  orders omit. Independent hidden judgments on broader slates are still needed.

## Verification record

- The unchanged trial failed only the four new regressions in run
  [51358752813](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51358752813).
  After the scorer changes, the Java suite in [51359553375](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51359553375)
  passed all 246 tests with no skips. Compared those two Surefire exports with
  `diff -qr` on the blind directories and `diff` on the first four columns of each
  analysis key. All four blank ballots and every ID, token, order and rank agreed.
  Added one further exact-boundary check for the tip. A synthetic two-year search,
  Java required and SQL, Go and Rust preferred with Java and SQL held starts at 80
  and reaches 40 after twelve months of stretch.

- Local read-only checks included `git status -sb`, `git rev-parse HEAD c9de79c`,
  source and workflow inspection, and `git diff c9de79c --check` (clean). No local
  build, formatter, test suite, database, browser or crawler. Used the Actions
  formatted-source artifact for Java style. Pushed with
  `git push origin HEAD:refs/heads/task/scoring-v2-comparison`.
- Only `api-task.yml` matches the changed paths on this task branch. Superseded
  intermediate runs can be cancelled by its concurrency policy. Use the exact SHA
  query above for the final result. The existing integration suite covers snapshot
  order, cursor sort binding, minimum score and hidden rows. Check the Surefire reports
  for `StructuredScoringTest`, `MatchingRankingTest`, `ScoringComparisonTest`, `BlindPoolTest` and
  `MatchingJobsIntegrationTest` as well as the four grading sheets and separate key and toy files.
  The final run ID and results are reported with the pushed SHA outside this commit.
