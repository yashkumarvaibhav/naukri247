# Board write round trips · 2027-01-01

## Progress

Measured the serial writer at [d65577d8](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53022461912) before changing production code. Run [53024706747](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53024706747) at `07a720a301e377fdbe6473895527965d2a40309f` passed parity and trip checks. Store-2 job 164186361600 failed only `TestEveryWriterOfJobTextTakesTheLock` at line 97 because its writer inventory expected `insertJob` and found `queueJob`. Restored the helper name under the same lock and left the guard intact.

| One observation of 300 synthetic jobs | Serial | Batched |
|---|---:|---:|
| Known, unchanged | 308 | 11 |
| New publication dates only | 909 | 11 |
| Changed titles | 609 | 13 |
| New, independent jobs | 1,217 | 23 |
| First complete absence | 308 | 11 |
| Second absence via HTTP 304 | 1,221 | 31 |

`TestBoardTrips` counts socket writes separated by reads, including transaction control and cold preparation. One pinged connection sees new jobs first, then the other observations in table order. These are measured client waits on Actions PostgreSQL. Network latency and full-crawl wall time were not measured.

## Changes and checks

- The existing source query carries canonical fields. The board resolves fingerprints together and loads the city dictionary on the first rewrite. Groups of up to 128 postings use pgx batches under the original mutex, transaction and advisory lock. New job IDs return before dependent writes. Expiry reads surviving links together and runs the snapshot hook before deleting jobs.
- Statement boundaries stay intact for jobs, sources and search. Matching transition tables see the same individual mutations and the existing grouped confirmations. Date binding, legacy evidence, vector invalidation, holds and closure triggers still run in the database.
- `TestBoardWriterParity` replays serial and grouped writers in fresh schemas. It compares results, hook snapshots and sorted rows of every jobs table after each observation. Clock values are labeled by the observation in which they first appeared. Publication dates and revision values remain exact. Unreferenced fingerprint sequence IDs are ignored. Cases include duplicate IDs, attachments, sibling edits, partial lists, rollback after an earlier batch, transfers, two misses, 304 and return.
- Remaining waits include a fresh canonical read after sibling writes, candidate descriptions for fuzzy matches, dependent attachment and split repairs, and uncached city IDs. Mixed inputs can break up batches.

## Reproduction

Push the task branch for the existing crawler workflow. Its store-2 command is `go test -timeout=25m -race -v -skip '^TestCompanyLadderCost$' ./internal/store` in `crawler/`. Inspect only the board measurements with `gh run view 53024706747 --log | grep 'board trips'`. No live crawl, migration or deployment.
