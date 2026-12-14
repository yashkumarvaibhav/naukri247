# D-180 rules recheck

## Progress

Implementation and regression coverage are on `task/rules-recheck`. The migration push started crawler run 49210510948 and API run 49210510739. Crawler run 49210601834 exposed three migration checks whose shared expected list ended at 037. The follow-up adds 038 to that list. Check the exact tip for the rerun result. No live migration or crawl was run.

## Operation and cost

Bump `filter.RulesVersion` when location or relevance changes should reconsider stored listings. Migration 038 gives every board an empty version. All boards therefore need one full list on their first scheduled pass, including boards in rotating cohorts when their turn comes. No manual ETag reset is needed.

The crawler reads both values together. A mismatch suppresses If-None-Match. Only a complete list commits the new version alongside its ETag and listing changes. A failed transaction rolls back both. Truncation still clears the ETag and keeps the old version. A 304 cannot advance it. Decisions files and publication-date recovery still force a full list even after versions match.

Only boards that would have returned 304 add work. For the prior 517 validators, budget roughly one minute per extra serialized database round trip per board (517 × 115 ms), so a few extra minutes if each list adds a few such trips. This is a planning estimate. List sizes, detail requests, concurrency and network latency affect elapsed time. Boards already fetching full lists have no extra list request. Normal conditional requests resume after each successful recheck.

## Verification

Push the branch and check `gh run list --branch task/rules-recheck --commit "$(git rev-parse HEAD)"`. The crawler workflow runs `go test -race ./...` with PostgreSQL, lint, benchmarks and both Linux builds. No local tests or builds were run.

- `TestStoredLocationRecheckedOnListing` starts with a published Nashville, TN job and a stale validator, checks unpublication and the saved version, then requires a conditional 304 and continued exclusion before a Chennai update restores visibility.
- `TestLastCheckedTracksCompletePassesAndNewestSource` checks the empty migration default survives truncation.
- `TestSourceExpiryKeepsAPublishedClosure` injects a failure after the board update and checks both saved values roll back.
