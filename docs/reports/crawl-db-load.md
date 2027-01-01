# Crawl database load · 2027-01-01

## Progress

Tests first on `8596dbc8`. [53164416174](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53164416174) passed row equality. Store-2 job 164632074355 failed decoding PostgreSQL 18's `Actual Rows: 54.00` as an integer. `a85c2d4a` reads fractional row counts and probes the publication barrier by canonical ID with lateral LIMIT 1. Company zero retains the full preview. The same statement snapshot, board and refreshed-source exclusion still apply.

## Evidence

Actions only, PostgreSQL 18. The crawler task push runs `go test -timeout=25m -race -v -skip '^TestCompanyLadderCost$' ./internal/store`. TestCrawlEmployerRows compares sorted company/body pairs including duplicates, holds, deadlines, moderation and shared sources. TestCrawlEmployerLoad uses browseScale (41,853 jobs, 26,308 published, 43,081 sources) and EXPLAIN ANALYZE with shared hits plus reads. Forced custom and generic plans run after a 1,501-row ownership change, before and after ANALYZE. This models stale statistics without live access.

[53166443096](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53166443096) on `a85c2d4a` failed store-2 job 164638457064 at 12,375 buffers. It exposed a second full publication read. `051924b7` applies the keyed check before source removal. [53168596709](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53168596709/job/164645259906) passed six jobs and row equality, including last-source and surviving-alias cases. Only TestCrawlEmployerLoad failed the 2,000 total limit.

| Read and frequency | Estimated cost before → after | Shared buffers before → after | Execution ms before → after |
|---|---:|---:|---:|
| Employer, once per pass with refreshed descriptions, 54 candidates / 34 returned | 538497 → 164837 | 339495 → 12375 | 169.772 → 16.408 |
| publishedLosingLastSource, once per nonempty expiry batch, one last source | 476231 → 1807 | 260572 → 32 | 153.508 → 0.124 |
| loadCatalog, every full apply including partial lists, excludes 304 | 11153 | 10656 | 4.595 |
| blockedSources, once per full apply with new IDs | 1436 | 597 | 3.113 |
| rememberCities, once on first qualifying update per full apply | 16 | 6 | 0.048 |

The fixture lacks history and city counts. The last two rows use 41,853 synthetic recent fingerprints and 1,000 cities. Matching needs the employer's alternative IDs, requisitions and URL hashes. City caching intentionally reads its dictionary once. Neither has a publication barrier to narrow. A company rename can also scan those same expired names for an update. KnownSources and loadSources are board keyed. The company ladder runs once per crawl.

## Open

With stale and fresh statistics, forced generic and custom plans took 2 jobs_pkey probes for one job (10,897 buffers, 4.761–5.923 ms) and 3,000 for 1,500 (54,368 buffers, 17.000–17.459 ms). The ordinary scan used 10,490 buffers plus 1,885 for the rest. Even isolated ID discovery cost 11,011 and read 10,488 buffers. Migration 048's partial company index excludes undated jobs. Board ownership cannot establish canonical ownership. Both employer reads need an unrestricted company lookup to avoid the heap scan. The total assertion remains red. No migration or live measurements.
