# Structured scoring comparison

## Progress

- 2026-12-23 · Started on `task/scoring-v2-comparison` at clean `c9de79c`. Traced the baseline and read path. Next are the test-only rankers, paired fixtures and blind evaluation.

## What the baseline measures

Compare scorers on a common synthetic slate before live filters, including mismatches and
sparse rows. Use `Matching.score` and `Matching.compare` directly. The former prepares
skills as of the search date and calls `scorePrepared`. Skills, role, experience and location
weigh 50/20/20/10. Required vs preferred is 3:1. Missing evidence earns half credit.
Unverified experience limits the band to Possible even when the points are higher.
`compare` orders by band, then posted time descending (null last), then higher ID.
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
  paging with card rechecks. This experiment does not simulate that feed or its budget.
- All jobs scores only its returned IDs using the effective default. `AlertPublisher`
  checks Strong on its own default-search read. Both continue to use the existing scorer.
