# Structured scoring comparison

## Progress

- Audit follow-up from `bc0c0d0` · Added four regression tests against the unchanged trial before revising its formula. Includes synthetic five- and fourteen-skill requirements.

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
3. Role is the fraction of distinct job subdomains selected by the search. Unknown gives
   zero. A normalized exact city match and a matching work mode give 5 points each.
   Each unknown contributes zero. No remote-scope, relocation or fuzzy city heuristic.
4. Gap is `max(0, verified mandatory minimum months − 12 × effective search maximum years)`.
   Either input missing makes the gap unknown. Only zero gap earns 20 experience points.
   Inference, legacy year buckets, optional years and conflicting evidence cannot supply
   a verified minimum. The fixtures represent such uncertainty with a null minimum.
5. Round `35 × skills + 35 × role + experience + location` to nearest whole point,
   halves up. For 1–12 months subtract another `20 + gap` points, floor at zero and
   cap at 59. Exclude verified gaps above 12. Cap unknown experience or role at 59,
   known disjoint roles at 39 and required coverage below 0.5 at 79. Thus Strong requires
   positive role overlap, required evidence and verified fit. Use existing 80/60/40
   band cuts. Apply minimum score and Show more, then order by points, listed time and
   higher ID. No band sort for v2.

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
| Fresher | 2, 1, 4, 3 | 1, 2, 3 | A maximum of zero and verified minima of 0, 1, 12 and 13 months yield 89, 48, 37 and exclusion. |
| Switcher | 2, 1, 3 | 1, 3, 2 | Complete frontend skill overlap is bounded at 39 for a backend target. |

For a separate two-item arithmetic check, give software ID 1 grade 3 and ID 2 grade 1.
Both orders get precision@2 of 0.5. With `d = 1/log2(3)`, Best match nDCG@2 is
`(1 + 7d)/(7 + d)` and trial nDCG@2 is 1. These labels only exercise the calculation.

## Limits

- Smoothing discounts short lists and many unsupported requirements dilute coverage.
  Rarity can amplify extraction mistakes. The cap limits that effect. Role and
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

- Local read-only checks included `git status -sb`, `git rev-parse HEAD c9de79c`,
  source and workflow inspection, and `git diff c9de79c --check` (clean). No local
  build, formatter, test suite, database, browser or crawler. Used the Actions
  formatted-source artifact for Java style. Pushed with
  `git push origin HEAD:refs/heads/task/scoring-v2-comparison`.
- Only `api-task.yml` matches the changed paths on this task branch. Superseded
  intermediate runs can be cancelled by its concurrency policy. Use the exact SHA
  query above for the final result. The existing integration suite covers snapshot
  order, cursor sort binding, minimum score and hidden rows. Check the Surefire reports
  for `MatchingRankingTest`, `ScoringComparisonTest`, `BlindPoolTest` and
  `MatchingJobsIntegrationTest` as well as the four pairs of grading and analysis files.
  The final run ID and results are reported with the pushed SHA outside this commit.
