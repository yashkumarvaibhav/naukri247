# naukri247 — traceability

_Implementors keep this table current: every requirement ID from `docs/SPEC.md` you implement gets a row with where
the code is and which tests prove it. Auditors check it against the code._

| ID | Status (todo / partial / done) | Code | Tests | Notes |
|---|---|---|---|---|
| CR-1 | done | `crawler/internal/platform/greenhouse`, `lever`, `ashby`, `smartrecruiters`, `workday` | `greenhouse_test.go`, `lever_test.go`, `ashby_test.go`, `smartrecruiters_test.go`, `workday_test.go` | Live crawl used Greenhouse, Lever, Ashby, and Workday. SmartRecruiters is implemented and not called: its API robots.txt disallows every crawler except LinkedIn's. |
| CR-2 | done | `crawler/internal/httpclient`, `crawler/internal/robots`, `crawler/internal/config` | `client_test.go` (`TestRobots4xxMeansNoRules`, `TestRobots429BacksOffAndSkipsHost`, `TestRobots5xxAndTimeoutSkipHost`, `TestCrawlDelayIsHonoured`), `robots_test.go`, `config_test.go` `TestLoadCapsPoliteness` | RFC 9309. Ashby 401 is no rules. Lever crawl-delay was 1s on both live runs. Host cap stays 2 and 2 req/s. |
| CR-3 | done | platform fetchers send `If-None-Match`; `crawler/internal/store/apply.go` `NotModified` | `greenhouse_test.go` `TestFetchAndDetail`; `store_test.go` `TestHookRollbackAnd304AndTruncation` | Second crawl: 55 boards returned 304 (Greenhouse 43, Lever 6, Ashby 6). Workday has no ETag. |
| CR-4 | done | `crawler/internal/platform/workday/workday.go` `indiaFacet`, page cap | `TestFacetPaginationAndDetail`, `TestManyCityFacetsStillFilter`, `TestNestedIndiaCityFacet`, `TestPageCapTruncatesWithoutIndiaFacet`, `TestTruncatedBoardIsReported` | Nested facets and city names such as `Bangalore, In`. Second crawl truncated 0 boards. First crawl truncated 5, before this fix. |
| CR-5 | done | `crawler/internal/filter/location.go` | `location_test.go` `TestLocationTable` | |
| CR-6 | done | `crawler/internal/filter/tech.go` | `tech_test.go` `TestTechTable` | |
| CR-7 | done | `crawler/internal/crawl/convert.go`, `crawler/internal/parse`, `crawler/internal/store/migrations/001_init.sql` | `run_test.go` `TestConvertSalary`, `parse_test.go`, `htmltext_test.go` | Descriptions stored gzipped. |
| CR-8 | done | `crawler/internal/store/apply.go` `findDup`, same-source update; repeated source id in one batch is kept once | `store_test.go` `TestDedupAndChurn`, `TestDuplicateSourceIDInOneBatch`; `run_test.go` `TestRepeatedSourceIDStoredOnce`; `normalize/url_test.go` | After both crawls `dup_url=0` and `dup_req=0`. Open jobs rose only by the `new` count (2,680 then 3,766). |
| CR-9 | done | `crawler/internal/store/apply.go` `missUnseen`, `expire` | `store_test.go` `TestExpiryHookAndFingerprint` | Both live runs expired 0. A listing is removed only after two successful misses. |
| CR-10 | done | `apply.go` updates only when the stored hash or fields differ | `store_test.go` `TestDedupAndChurn` | |
| CR-11 | done | `data/seed_boards.csv` | `seed_test.go` `TestRoundTrip` | 111 verified boards with an India or India-remote job. Greenhouse 55, Workday 43, Lever 7, Ashby 6. |
| CR-12 | done | `crawler/cmd/naukri247/main.go` | crawl and store tests cover the commands those tests drive | `migrate`, `crawl`, `stats`, `seeds verify`. `stats` supplied the size and duplicate figures. |
| CR-13 | todo | | | Scheduling is a later task. |
| CR-14 | done | `scripts/mudit_run.sh`, `docs/reports/01-crawler.md` | GitHub Actions `crawler` workflow | Two timed crawls on Mudit's server. Second crawl: 6,446 open jobs, 1h47m43s, 77s CPU, 92 MB peak RSS, database 41,342,655 bytes, 3,019.5 bytes average job row. |
| DM-1 | done | `crawler/internal/store/migrations/001_init.sql`, `migrate.go` | `store_test.go` `TestMigrateLivesInJobsSchema` | Migrated on Azure with the crawler login before the first crawl. |
