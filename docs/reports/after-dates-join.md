# After the date release · 2026-12-30

## Progress

Five separate two-parent merges on `task/after-dates-join` from `task/dates-final` at `25c87cb8b3b6b5d0f5ce89e8b33a37fae7ced828`. The order below follows the first parents. The integration commit adds the cross-checks and this inventory. GitHub Actions results for the pushed tip are reported in the handoff so recording them does not change the tested SHA.

## Merge decisions

1. City names (`af9194ef`). Kept both trace sections. Closed the base pagination loop and test before appending the city search test with its own closing braces. The API change is confined to JudgeFacts aliases. The final diff excludes the assumed e6data.com exception from the city branch to preserve the original seed test. The city search test also checks the same job without locations.
2. Partial detail review (`b2455550`). Clean merge of the repeated sitemap guard and SuccessFactors and Zoho coverage.
3. Phenom reorder (`abb3620a`). Kept both trace sections. The boundary retry queue merged cleanly.
4. Oracle office check (`0c88c97b`). Clean merge. The integration test file retains the original inline decision and checks the new helper with region against it. No Oracle reader changes.
5. Listing integrity (`c33a235d`). Kept both trace sections. Reconciled rules 8 and 7 at 9 because city and listing results changed. Only the branch delta from `d9387efb` belongs here. The career page reader and optional details merged with the final date logic intact.

## Verification

- `TestCardFallbackWithOldPlaceMark` supplies a v7 mark. `TestPlaceMarkRecovery` checks the current version prefix from the filter. The v9 key makes earlier marks eligible for one fresh decision.
- `TestCityNamesWithPlaceAlternatives` rejects unqualified Gwalior beside a London office and keeps Remote APAC beside Thrissur in India.
- `TestPresenceCityPreservesPublication` uses the migrated store including 048 and 050. It checks the city on the source, job and search index. It compares all remaining fields except the normal update and confirmation clocks, including the deadline, missed runs, first seen and both date facts. It requires no closure record and continuing visibility in published jobs, published dates and ready matching.
- Reviewed `git log --first-parent -5 --format='%h %p'`, `git diff --check 25c87cb8`, test deletions and the path union from each `git diff --name-only 25c87cb8...origin/task/<part>`. Builds and tests run only on the task push in GitHub Actions. Check crawler, API and web with `gh run list --commit "$(git rev-parse HEAD)"` and `gh run view` with each numeric ID.
- No live validation or release. The individual reports retain their original limitations and historical versions.

## Files relative to the base

45 paths. City names includes the two new integration tests in its filter and store test files. Oracle includes the original inline check.

### city-names · `d1f0bb3c`

- `api/src/main/java/tech/naukri247/accounts/JudgeFacts.java`
- `crawler/internal/crawl/convert.go`
- `crawler/internal/crawl/enterprise_test.go`
- `crawler/internal/crawl/run.go`
- `crawler/internal/crawl/run_test.go`
- `crawler/internal/filter/city_names.go`
- `crawler/internal/filter/city_names_test.go`
- `crawler/internal/filter/city_parity_test.go`
- `crawler/internal/filter/location.go`
- `crawler/internal/store/apply.go`
- `crawler/internal/store/location_crawl_test.go`
- `crawler/internal/store/store.go`
- `docs/reports/city-names.md`
- `web/src/filter.test.ts`

### partial-detail-review · `4bb30df5`

- `crawler/internal/platform/enterprise/sitemap.go`
- `crawler/internal/platform/enterprise/sitemap_test.go`
- `crawler/internal/platform/partial_detail_test.go`
- `docs/reports/partial-detail-review.md`

### phenom-reorder · `d723d7d0`

- `crawler/internal/platform/phenom/phenom.go`
- `crawler/internal/platform/phenom/reorder_test.go`
- `docs/reports/phenom-reorder.md`

### oracle-office-check · `724791b9`

- `crawler/internal/platform/enterprise/oracle_town_test.go`
- `docs/reports/oracle-office-check.md`

### listing-integrity · `c1ce7972`

- `crawler/internal/filter/commercial.go`
- `crawler/internal/filter/enterprise_delivery_test.go`
- `crawler/internal/filter/implementation.go`
- `crawler/internal/filter/implementation_test.go`
- `crawler/internal/filter/module_delivery_test.go`
- `crawler/internal/filter/occupations.go`
- `crawler/internal/filter/questions.go`
- `crawler/internal/filter/tech.go`
- `crawler/internal/filter/ui_questions_test.go`
- `crawler/internal/platform/careerpage/adjacent_test.go`
- `crawler/internal/platform/careerpage/card_proof.go`
- `crawler/internal/platform/careerpage/html.go`
- `crawler/internal/platform/careerpage/listing_integrity_test.go`
- `crawler/internal/platform/careerpage/optional.go`
- `crawler/internal/platform/careerpage/reader.go`
- `crawler/internal/platform/careerpage/stories.go`
- `crawler/internal/platform/careerpage/ui_chrome.go`
- `crawler/internal/platform/careerpage/ui_chrome_test.go`
- `docs/reports/listing-integrity.md`

### Shared integration files

- `docs/TRACEABILITY.md`
- `crawler/internal/filter/version.go`
- `docs/reports/after-dates-join.md`
