# 02c-11 Recruitee company XML

## Progress

- Branch `task/02c-11-recruitee-xml` starts at `948fe42e3c4dd38ad8d6659150aaaa980ddaf08f`.
- `81d5eb78c9d736a53180b5cb5eef6b97ff55905f` adds the reader, platform registration, seed validation and migration 026.
- Crawler Actions on that commit failed `TestRecruiteeCrawlClosesOnlyACompleteDocument`: one HTTP client carried the career-host stop from the 429 crawl into the later challenge crawl. [Run 47624395151](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47624395151).
- `5ec139aa5b98e5a8372688765fc959ce635b6b5a` starts a new client for each crawl. Crawler Actions passed on that commit. [Run 47624792486](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47624792486).
- API Actions on `81d5eb78c9d736a53180b5cb5eef6b97ff55905f` passed, including the jobs migrations. The follow-up test commit does not match the API path filter, so that run is the schema check. [Run 47624395164](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47624395164).
- No live feed, board enrollment, production write, merge or deployment.

## What changed

The crawler reads one employer's public company document at `GET https://{company}.recruitee.com/api/offers.xml`. The request uses the shared HTTP client: honest user agent, robots check, one-second host delay, and no redirects. It does not call `/api/offers` JSON, send `X-Careers-Sites-Token`, or use the partner job-board feed.

The board token is the lowercase host `{label}.recruitee.com`. Reserved labels such as `www`, `api` and `jobs` are rejected, and tenant, site and Workday fields stay empty. Every absolute careers link, guid and apply link in the document must be `https` on that same host. `company-name` and `company_name` must agree when both are present. A duplicate id fails the document.

A published offer keeps its numeric id, title, `published-at` (`published_at` is accepted too; `created-at` is not the posting date), description plus requirements, locations, workplace flags and the official career link. The link is `careers-url` when that is a URL, otherwise a URL-like guid, otherwise `careers-apply-url`, otherwise `https://{host}/o/{slug}`. Only `status=published` is returned. A `closed` or `draft` row stays out of the open set and can leave the stored job after two complete passes, which is the existing miss rule.

The remote flag is workplace evidence. It does not create a place and does not make the role India-eligible. The existing location and tech filters decide what is kept. The synthetic fixture keeps an on-site Mumbai software role, a remote Bengaluru software role and a remote worldwide software role. It drops a remote flag with no place, a remote US role, a non-tech title, and the closed and draft rows.

An empty `<offers>` document, malformed XML, an off-host link, HTTP 401, HTTP 403, a challenge page and HTTP 429 fail the board. Those failures do not expire stored jobs. A document longer than 5,000 offers is truncated so the unseen tail cannot expire jobs. A 304 confirms the board through the existing client path.

Migration `026_platform_recruitee.sql` adds `recruitee` to `boards_platform_check`. Migration 025 is still reserved for Darwinbox and was not created. `data/seed_boards.csv` is unchanged. Discovery still does not enroll `recruitee.com` boards.

## How to run

GitHub Actions is the check. A push to `task/**` that changes `crawler/**` runs `.github/workflows/crawler-task.yml`, which calls `.github/workflows/crawler.yml`:

- `go vet ./...`
- `staticcheck ./...`
- `gosec ./...`
- `govulncheck ./...`
- `go test -race ./...`
- classifier, extraction and company-calibration checks
- `linux/amd64` and `linux/arm64` builds

A push that changes `crawler/internal/store/migrations/**` also runs `.github/workflows/api-task.yml`. The API job applies the crawler migrations before its suites.

This round does not call a live Recruitee host.

## Commands and results

Local formatting and focused fixture checks, from `crawler/`:

```text
gofmt -w internal/platform/recruitee/recruitee.go internal/platform/recruitee/recruitee_test.go \
  internal/platform/types.go internal/platform/types_test.go internal/seed/seed.go \
  internal/seed/seed_test.go internal/crawl/run.go internal/crawl/recruitee_test.go \
  internal/store/recruitee_crawl_test.go internal/store/extraction_migrate_test.go \
  cmd/naukri247/main.go
go test -count=1 ./internal/platform/recruitee ./internal/platform ./internal/seed ./internal/crawl \
  -run 'Recruitee|IndiaHRBoard|ParseFixture|Underscore|Identity|FetchUses|BadResponses|RobotsDisallow|InvalidHost'
```

Those four packages passed. `go test -count=0 ./internal/store -run TestRecruiteeCrawlClosesOnlyACompleteDocument` compiled the Postgres integration test and did not execute it. The integration test ran in Actions.

Crawler Actions on `5ec139aa5b98e5a8372688765fc959ce635b6b5a`: success, job `crawler / test` in 3m13s. https://github.com/yashkumarvaibhav/naukri247/actions/runs/47624792486

The earlier crawler run on `81d5eb78c9d736a53180b5cb5eef6b97ff55905f` failed the shared-client assertion and is not the passing check. https://github.com/yashkumarvaibhav/naukri247/actions/runs/47624395151

API Actions on `81d5eb78c9d736a53180b5cb5eef6b97ff55905f`: success. The schema steps `Crawler login applies jobs migrations and published views`, `API suites and fresh schema migrations`, and `Prove app migrations and jobs isolation as API login` passed inside that run. https://github.com/yashkumarvaibhav/naukri247/actions/runs/47624395164

## Remaining validation

- No employer feed was requested. No board was added to `data/seed_boards.csv`. Discovery still leaves `recruitee.com` unreadable. Production was not migrated.
- An `<offers>` document with zero offer elements fails the board. That cannot tell a genuinely empty employer board from an empty shell, so a real empty board does not clear stored jobs.
- A document that still contains offers, with a previously published id now `closed` or absent, uses the existing two-complete-pass rule. The first absence sets `missed_runs` to 1 and expires nothing.
- A remote flag with no city, region, country or location text does not establish India eligibility. An India-based company whose posting has no place still follows the shared location-unknown rule.
- A 304 confirms already-missed rows through the existing crawler logic. This round did not add a separate 304 expiry fixture.
- The source total for Recruitee is still unmeasured. Teamtailor is not part of this change. Migration 025 remains reserved and uncreated.
