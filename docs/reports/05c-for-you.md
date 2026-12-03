# 05c — For you

Branch `task/05c-for-you`, based on `50715da` on 2026-12-03.

## Progress

- Merged the audited private matching API `031d303`, fresher filter `826c8bf`, Workday pacing
  `bf77444`, and catalog freshness `e03be89`, in that order. The integration merge is `867f10b`.
- Reconciled the crawler's migration assertion through 016 and combined the three read-only views
  in the API-role checks. Web, crawler and ops passed on the merge.
- The first API run returned 503 on five matching fixture cases. The 03i card mapper expected the
  fresher reason, which was absent from the 014 matching projection. `7ecbc4e` reads that reason from
  the existing 016 view when building the ranked page. The migration files retain their audited contents.
- The integration gate passed before the view work. `33b2d4f` adds the ranked workspace and reuses the
  detail panel. The first connected run verified the incomplete-profile prompt, then found a missing
  required headline in the ready-profile fixture. `18006f3` supplies it and exercises the later states.
- The next run found a Worker type declaration conflict and a race between account reset and navigation
  in the mobile captures. `0b2bf24` uses DOM node methods and leaves the ranked document before the
  test changes accounts. The web workflow and connected dev browser suite passed on that candidate.
- The first production pass captured both themes and widths. Its two sign-out assertions expected a
  bare `/signin` when the app used the safe `/signin?next=%2Fjobs` return. `e7d916e` checks the signed-out
  screen and private-data boundary on both valid destinations.
- The first `e7d916e` API attempt was cancelled during slow Ubuntu browser dependency downloads.
  Attempt 2 passed on the same SHA with a fresh runner.

## Integration evidence

- [Web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47036508699)
- [Crawler](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47036508650)
- [Ops](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47036508616)
- [Initial API failure](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47036508623)
- [API rerun with the projection fix](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47036950671)

## What changed

Open **For you** beside **All jobs**. The first POST uses the saved profile. **Edit search** opens
the request-scoped filters, including Posted within and Locations. **Show more** includes scores below
40%. The ranked list and cursor live in one tab. Selecting a card opens the existing detail panel with
its match percentage and reasons above the posting. The pager follows the loaded ranked cards.

Scrolling loads further pages through the same signed cursor and filters. New arrivals offer explicit
refresh. Cursor expiry keeps the list visible and offers **Refresh results**. A successful profile save
or filter apply clears the list and requests a fresh first page. Account changes scrub ranked data.
MA-8 saved outage results and saved searches are tracked as later slices. The MA-9 latency target
requires a release-environment measurement.

## Verification

All builds, tests and browser captures run in GitHub Actions. The API workflow runs Maven verification
and role checks on its isolated fixture, then Playwright on the development and built Worker. The web
workflow runs unit tests, type checking, the Worker build and browser tests. The crawler workflow ran
its race suite and both architecture builds on the last commit that changed crawler files.

- The API Maven gate runs `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify`.
- Connected dev browsers run `npm run test:browser -- --output=test-results/connected` in `web/`.
- The built Worker uses `npx playwright test` with the production spec list in `.github/workflows/api.yml`,
  including `browser/for-you.spec.ts`, and `NAUKRI247_WORKER_BUILD=production`.
- The web gate runs `npm test`, `npm run typecheck`, `npm run build`, `npm run test:browser`,
  private-output and release-policy checks.
- The crawler gates run `go vet`, `staticcheck`, `gosec`, `govulncheck`, `go test -race ./...`, classifier
  and extraction suites, and `GOOS=linux` builds for `GOARCH=amd64` and `GOARCH=arm64`.

The production `for-you.spec.ts` uses the real matching endpoint and advances the CI API clock to
exercise cursor expiry. It modifies the arrival and cap flags on one real paged browser response to
exercise both notices. The underlying arrival and cap behaviors are tested against the API's SQL
fixtures. Error handling also uses controlled 400, 409, 429 and 503 browser responses.

### Final evidence

- API and web passed on `e7d916ecd9a9043d5a18a8c47c903057392cb347`. The API run's second attempt
  passed 136 Maven tests, 146 connected dev browser cases, and 146 production connected cases. The
  saved-list and stopped-API scenarios also passed. The dev and production project selections
  skipped 18 and 8 cases respectively. [API attempt 2](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47043124769/attempts/2) · [Web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47043124622)
- Crawler passed on `867f10b339226721fb1173d7577f8a0a2bb93659`, the last commit that changed the
  crawler suite's input paths. [Crawler](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47036508650)
- The production bundle has 20 distinct captures at 360 × 900 and 1440 × 900, in dark and light.
  It includes the list, Why this job, incomplete profile, cursor expiry with Refresh results, and
  the New jobs and narrowed notices. The suite also checks horizontal fit at 1280 and 1920 CSS px.
  [Production captures](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47043124769/artifacts/15690716208)

```bash
git diff --check origin/main...HEAD
git log --first-parent --oneline
gh run list --branch task/05c-for-you --event push \
  --json headSha,workflowName,status,conclusion,databaseId,url
gh run download API_RUN_ID -n "naukri247-for-you-CANDIDATE_SHA"
```

## Release order

During an authorised release, apply crawler migrations 013, 014 and 016 before starting the API jar.
Run the normal migration sequence, including 015 where needed. Confirm the API can read the three
published views, install the jar and check its health and candidate SHA, then release the Worker
from that same candidate. Use the crawler build with 02f Workday pacing and the 02d freshness writer
on Mudit's server once 013 is present. The catalog age advances after a qualifying crawler pass.
