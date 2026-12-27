# Posting dates across readers

## Progress

Started on task/posting-dates-all at 302ecc5. Synthetic regression cases first.
No live observations, backfill, migration or deployment.

The first test push was 44c9d06. Owner correction 5aefddf restores baseline reader
expectations including Ashby, heading days and creation. Migration 048 and the
[SQL contract](../SPEC.md#cr-crawler) are available for downstream development.
Implementation and Actions verification continue.

The owner’s creation exception is in migration 048. The contract in SPEC §4 now
includes raw_posted_at, effective_posted_at, creation_cluster and mandatory flags
for posted-within, freshness and newness. Use the companion join on every read path.
