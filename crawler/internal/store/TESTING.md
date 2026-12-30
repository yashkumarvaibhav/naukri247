# Posting date integration checks

The crawler store tests exercise writes, including re-extraction with vectors.
The API workflow separately installs the crawler migrations into its disposable
PostgreSQL fixture. Its matching tests measure ordinary and ready reads and
verify the same 100,000 positions with both source layouts.

When investigating a slow store write, record the crawler job and test name
separately. The [search timing reference](../../../docs/reports/posting-dates-candidate.md#progress)
uses only generated integers in PostgreSQL and a Java loop. It cannot adjust
a crawler timeout or establish that a store write passed.
