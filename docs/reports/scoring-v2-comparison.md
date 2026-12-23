# Structured scoring comparison

## Progress

- Added blind top-three union, separate audit key and toy-only evaluation to the existing Surefire artifact. Expanded evidence, visibility, month and stable-order tests.

- Added test-only rankers and initial paired software, electronics, switcher and month-boundary checks. Blind evaluation and additional evidence checks follow.

- 2026-12-23 · Started on `task/scoring-v2-comparison` at clean `c9de79c`. Traced the baseline and read path. Extracted the unchanged ranking loop for shared use and added ordering checks. Paired fixtures and blind evaluation follow.

## What the baseline measures

The baseline is **live Best match**, the order users see. Both paths feed the same
`MatchingJobs.Ranking` extracted from `MatchingJobs.rank`. Prepare skills as of the search
date and call `scorePrepared` on candidates in SQL order. Apply minimum match, then
Show more, then sort by band, score descending, listed time descending and higher ID.
Listed time is posted time with first-seen fallback (migration 011). Skills, role, experience and location
weigh 50/20/20/10. Required vs preferred is 3:1. Missing evidence earns half credit.
Unverified experience limits the band to Possible even when the points are higher.
The test helper `Matching.compare` skips within-band score and lacks the first-seen fallback.
It is never used for comparison, pooling or evaluation.
`Matching.evaluate` would remove some fixtures through prerequisites before scoring.

### Differences from a live search

- `MatchingFilters.parse` resolves roles and locations, defaults sort to Best Match and
  derives 0 through ceil(profile years), capped at 60, unless either year bound is
  explicit. An omitted other end then stays open.
- `MatchingJobsRead.filters` applies visibility, role, year overlap (optionally estimates),
  locations and other constraints in SQL before the candidate limit. `candidates` reads
  listed time descending then ID descending. `opening` uses year buckets and considers
  either populated bound employer evidence. That projection cannot prove an exact
  mandatory minimum in months. It also relies on SQL for freshness.
- `MatchingJobs` scores up to 20,000 candidates with prepared skills, checks minimum score
  and Show more, then stably sorts by band and, for Best Match, descending score. Newest
  retains SQL order within each band. Snapshots carry IDs, scores and bands into cursor
  paging with card rechecks. Synthetic slates stand in for SQL output. They deliberately include mismatches and
  stretch to probe the scorers. No SQL eligibility, truncation or paging simulation.
- All jobs scores only its returned IDs using the effective default. `AlertPublisher`
  checks Strong on its own default-search read. Both continue to use the existing scorer.
