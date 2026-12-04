# 03b — public coverage page

## Progress

- Implemented the active roster, public aggregate endpoint, coverage page, search and outage states
  on `task/03b-coverage-page`, based on `04e4622`.
- Crawler CI and ops CI passed on `a02b365`. Web CI passed on `358155d` and API CI passed on `d816d87`.
  Reviewed the four production Worker captures from the API run.
- Audit follow-up for D-094 and D-096 updated the public collection copy to describe crawler
  identification, robots.txt, request rate, stopping on blocks and company opt-out.
  Browser assertions cover the revised copy and check both public pages for the retired claim.

## What changed

- The shared footer links to the public **Coverage** page, which uses the existing naukri24x7 shell.
  It explains where listings come from, how often they are checked and how closure and confirmation
  affect visibility. The crawler-policy link leads to `/bot`.
- The gateway-only `GET /api/coverage` sends the company directory, system board counts, visible
  job totals and catalog timestamp. The only job data in the response is aggregate counts.
  It counts each tracked company once by seed domain and counts every active board by system.
  Job totals come from `jobs.published_jobs`, so a still-visible listing from a recently paused
  board counts until the normal visibility rule hides it.
- Migration `022_published_coverage.sql` adds the read-only `jobs.published_coverage_boards` view.
  A full crawl using the configured seed file publishes all active rows atomically, before visiting
  the boards. Historical board records persist for job lifecycle tracking. The role grant is limited
  to the view.
- The Worker caches the public API payload for five minutes of freshness and can serve its dated
  same-day copy when the API is unavailable. At IST midnight a saved count can no longer reflect the
  confirmation cutoff. Without an eligible copy, the page shows the collection explanation and a
  retry link. The cache is local to a Cloudflare data centre. [Cloudflare Cache API](https://developers.cloudflare.com/workers/reference/how-the-cache-works/)
- Optional per-company job links and growth history were left out. Signed-in visitors see the same
  public coverage fields, with their usual account navigation.

## Running and checking

During an authorized release, the crawler owner applies migration 022 with `naukri247 migrate`.
The ordinary full, database-backed `naukri247 crawl --seed data/seed_boards.csv` uses the configured
seed file by default and publishes the roster. Until the first publication, the page shows the
unavailable state. The release's existing migration 018 backfill enables the seven-day visibility
gate. The API uses the usual gateway key and the Worker uses its existing API origin configuration.

The implementation was exercised in GitHub Actions. Local commands were limited to file inspection
and editing, `gofmt` on changed Go files, `git diff --check`, branch commits and pushes,
and GitHub CLI checks and artifact downloads. There were zero SSH sessions, Azure database
connections and deployments.

CI commands include `go test -race ./...` in crawler CI, `mvn -B -f api/pom.xml -DargLine=-Xmx384m
-Drelease.sha="$GITHUB_SHA" verify` with the isolated PostgreSQL service, the API role check using
`ops/verify-api-role.sql`, and the Worker `npm test`, `npm run typecheck`, `npm run build`,
and Playwright suites. The connected production Worker runs `browser/coverage.spec.ts` with the
CI API. The standalone web workflow runs its cold-cache fallback against the production build.

## Validation evidence

- Crawler and ops CI passed on `a02b365723750c48db3dd68f6946a624b0d0df46`. The crawler test checks the
  real 525-board seed roster in isolated PostgreSQL and exercises pause, replacement and zero-active
  cases. [Crawler CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47380698891)
  · [Ops CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47380698979)
- Web CI passed on `358155dcff41ecd8d7e0c90925f9e1c8acd799ea`. All 104 Node tests passed, followed by
  type checking, the production build and the cold-cache browser checks.
  [Web CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47382096995)
- API CI passed on `d816d8724c928f779bd279ed8a24912541285fab`. All 148 Java tests passed, as did
  the view grant check and the connected development and production browser suites. The coverage
  integration test matched fixture counts against `jobs.published_jobs` and checked the full
  signed-out shape. Browser tests verified search, footer navigation and horizontal fit from
  360 to 1920 CSS px.
  [API CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47382440536)
- The production Worker artifact includes `coverage-dark-360.png`, `coverage-light-360.png`,
  `coverage-dark-1440.png` and `coverage-light-1440.png`. These show isolated CI data. The browser
  fixture has no qualifying crawl timestamp. The API integration and Worker unit test verify
  the known-timestamp case separately.
  [Four coverage captures](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47382440536/artifacts/15869520134)
