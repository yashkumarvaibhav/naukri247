# 02f-i Workday challenge stop and capacity review

2026-12-05 · `task/02f-i-curl-workday` · base `5ecc768`

## 02f-i-b curl for Workday (Claude implementor, D-100)

Built on Codex's `ce07a53` hardening, which stays: any challenge on a Workday robots, list or detail
request stops the whole Workday family for the run.

### Progress

- [x] curl transport for Workday only (`d4634ba`, test fix `1f909cc`).
- [x] 14 days for Workday jobs, migration 023 (`61585cb`).
- [x] `/bot` and `/coverage` reworded, browser and unit tests updated (`e3744f7`).
- [x] CI green: crawler on `d6405ea` (includes the seed change), web and API on `e3744f7`. See [Checks](#checks).
- [x] Live probe on Mudit's server: robots 3/3 HTTP 200, then 3 full boards with 324 requests, all
      HTTP 200, `challenged=0`.
- [x] The probe was clean, so the 52 Workday seed rows are active again.
- [x] Budget with measured Workday timing (below).
- [x] SPEC §4 CR-2, LJ-11, WE-5; UX-SPEC §§ Last checked, 8, 9; TRACEABILITY.

### Safety check before building

I found nothing beyond what the owner already weighed in D-089/D-099/D-100. The three probed
`robots.txt` files allow the career sites and disallow only `/refreshFacet/`. The `/wday/cxs/` API path
is not disallowed. curl sends exactly the client's headers: `User-Agent: naukri247-bot/0.1
(+https://naukri247.tech/bot)`, `Accept`, `Accept-Encoding: gzip`, plus `Content-Type` and
`Content-Length` on the list POST. It sends no cookies, browser headers or proxy, and every request
leaves from Mudit's server's own address. The `/bot` page now says openly that Workday is read with curl.

### Transport

- `crawler/internal/httpclient/curl.go` adds `curlTransport`, an `http.RoundTripper` that runs the system
  `curl` with `exec` (no shell). Its arguments are a list and the URL follows `--url`. It uses `-q` (no
  `.curlrc`), `--silent --show-error --include --http1.1 --globoff`, `--noproxy '*'`,
  `--proto =http,https`, `--max-time <timeout>`, the method, `--header Expect:`, then exactly the
  client's headers. The POST body goes in with `--data-binary @-` on stdin. The environment is only
  `LC_ALL=C`, so proxy variables and `CURL_HOME` never reach curl. Header names and values are checked
  for CR/LF before curl starts. Never: `-L`, `-b`/`-c` (cookies or jar), `--compressed`, `-A`, `-x`,
  `--resolve`/`--connect-to`, `--interface`, `-k`. `TestCurlArgumentsStayHonestAndLiteral` asserts that list.
- curl's `--include` output becomes an `http.Response`: 1xx blocks are skipped, the head is capped at
  256 KiB and the body streams as received, with gzip still on the wire. A curl exit after the head turns into
  a read error instead of a clean EOF. Closing the body early (size cap, 429, redirect) kills curl and reaps it.
  Exit 28 is reported as a network timeout. The wire timeout context also kills curl.
- `politeTransport` picks the wire per hop before any request is counted. Workday hosts and every
  hop of a Workday robots fetch use curl. Everything else uses the Go `http.Transport`. All existing
  logic stays in Go and runs unchanged on top: the Workday family gate (one in flight, 2 s gap), per-host pacing,
  robots, ETag/304, the 32 MiB body cap and the 512 KiB robots cap, gzip, same-host redirects through
  `CheckRedirect` (curl never follows), 429/503 with `Retry-After`, request counting, and challenge detection,
  including the family stop.
- **Fail closed.** curl is resolved once, on the first Workday request (`CurlPath` option, default `curl` on
  `PATH`), and `curl -q --version` must start with `curl ` and must not mention `impersonate`. If curl is
  missing or unusable, every Workday request returns `ErrCurlUnavailable` before it is counted. The robots
  failure wraps it, so the board reports `curl_unavailable`. That status blocks the board and is not marked
  dead in `seeds verify`. There is no Go fallback.
- Evidence in the JSON report: `HTTP.<host>.Via = "curl"` and `WorkdayCurl` (curl's version line).

Tests (CI, real curl against local `httptest` servers): `TestCurlSendsHonestHeadersPostBodyAndNoCookies`
(exact header set, POST body, gzip, `Set-Cookie` never returned, wire bytes),
`TestCurlIgnoresCurlrcAndProxySettings`, `TestCurlConditionalRequest304`,
`TestCurlBodySizeCapStopsTheTransfer` (32 MiB + 1 and robots 512 KiB + 1),
`TestCurlRedirectsAreFollowedByGoOnTheSameHostOnly`, `TestCurl429HonoursRetryAfter`,
`TestCurlChallengeClosesTheHost` (`cf-mitigated`), `TestCurlTimeoutAndConnectionFailures`,
`TestReadCurlHeadSkipsInformationalBlocks`. Dispatch and fail-closed tests use fake wires:
`TestNewSendsWorkdayThroughCurlAndOthersThroughGo`, `TestOnlyWorkdayHopsUseTheCurlWire` (Workday robots,
list, detail and the robots redirect go to curl; Greenhouse and Eightfold go to Go), and
`TestMissingOrImpersonatingCurlFailsClosed` (missing binary, an `impersonate` build, a non-curl binary: zero
requests counted, other platforms continue). `TestMissingCurlIsReportedAndBlocksTheBoard` covers the crawl
status. The existing fake-wire politeness tests now set both wires (`fakeWires`), so
`TestWorkdayChallengeStopsFamilyOnly` and the pacing tests run on the Workday wire.

### 14 days for Workday jobs

The 7-day rule lives in SQL (`jobs.published_jobs`, migration 018). New additive migration
`023_workday_last_checked.sql` replaces only that view's lateral join. It joins the source's board, and the
cutoff is `IST today - 14` for `platform = 'workday'` and `- 7` otherwise. The newest source still inside its
own window supplies `last_checked_at`. Columns, grants, the 018 backfill gate and the matching view are
unchanged. `TestWorkdaySourcesStayVisibleFourteenDays` checks ages 6/7/8/13/14/15 for Greenhouse and
Workday sources: visible are Greenhouse 6, 7 and Workday 6, 7, 8, 13, 14, in both the browse and matching
views. It also checks a job with both sources, where a 9-day Greenhouse source is ignored, the 12-day Workday
source counts, and a fresh Greenhouse source then wins. The web note now runs from day 4 to day 14
(`checkedLabel`, `last-checked.test.ts` at 4/7/8/13/14/15). The packaged fallback keeps seven days because
saved jobs do not record their hiring system. Test updates: the 018 upgrade fixture now installs a true 017
database, because 023 depends on 018. The paused-Workday reconfirmation fixtures age to 16 days (past the new
window). `crawlerMigrationVersions` adds 023.

### Public wording

`/bot` · Site controls: "If a site answers one of our requests with a bot challenge, we send it no more
requests for the rest of that crawl. We do not solve challenges, imitate a web browser or switch IP
addresses." A new section, **How requests are sent**, says: "Our crawler sends most requests with its own
built-in HTTP client. Some sites, including Workday career sites, are read with the standard curl program
instead. Every request carries the same naukri247-bot user agent and follows the same robots.txt, rate and
challenge rules."

`/coverage`: "Scheduled checks run about three times a day. Workday and Eightfold career sites are checked once
a day. We hide listings once we confirm they are closed, or when more than seven days pass without confirmation
(14 days for Workday listings)." and "We follow robots.txt, identify ourselves as naukri247-bot on every
request and keep requests slow. If a site answers with a bot challenge, we stop requesting it for the rest of
that crawl." The old "stop when a site blocks us" is gone. `last-checked.spec.ts` and `coverage.spec.ts`
assert the new text and the absence of the old.

### Live probe (Mudit's server, 2026-12-05)

The probe ran in `~/Crypto_Paper_2/naukri247/app/02f-i/` only, after crawler CI passed on `1f909cc`. The binaries were built there from an
rsync of `crawler/` and `data/` with `taskset -c 0,1 nice -n 19`. `run/guard.sh` copies `app/02f-h/run/guard.sh`.
It unsets `DATABASE_URL`, `NAUKRI247_ENV_FILE`, `HEALTHCHECKS_PING_URL` and the proxy variables, sets
`N247_HOME=run` (so the robots cache is local), uses 1 req/s per host, global concurrency 1 and a 60 s timeout, refuses ±3 min around 05:30/13:30/21:30 IST
and while `naukri247-crawl` runs, and runs `nice -n 19` on two cores. `pgrep -x naukri247-crawl` was empty
before each step. There was no database, no crontab, and `app/main` and `bin/` were untouched. The server has curl 7.68.0 (OpenSSL 1.1.1f).

1. **robots.txt**, 02:05:30 IST, `naukri247-02f-i-inspect` (robots fetch + the URL itself = 2 curl requests per
   tenant, 6 in 11.5 s): `salesforce.wd12`, `broadcom.wd1` and `motorolasolutions.wd5` all returned HTTP 200 with no
   challenge, and all allow the career sites. [log](../../data/research/02f-i/robots-probe.log)
2. **Three full boards**, 02:06–02:18 IST, `crawl --platform workday --seed probe-seed.csv --jsonl` (one run,
   one Workday family gate, cold, no database history): 3 OK, 0 failed, `challenged=0`, 702 s.

| Board | Requests (all HTTP 200, via curl) | Time | India postings seen | India tech kept | 02a attempts |
|---|---|---|---|---|---|
| Broadcom `External_Career` | 178 | 403.7 s | 83 | 61 | 66 |
| Motorola Solutions `Careers` | 88 | 181.3 s | 44 | 36 | 41 |
| Salesforce `External_Career_Site` | 58 | 116.6 s | 104 | 21 | 31 |
| **Total** | **324** | **701.7 s** | 231 | **118** | 138 |

The run averaged 2.166 s per request start (the 2 s family gap plus response time). The report records `Via: curl` on
all three hosts and `WorkdayCurl: curl 7.68.0 …`. Receipts: [run log](../../data/research/02f-i/boards.log),
[JSON report](../../data/research/02f-i/boards.report.json), [probe seed](../../data/research/02f-i/probe-seed.csv).
There were no retries and no escalation.

### Seed

`paused_bot_challenge_2026-12-04` is removed from all 52 Workday rows in `data/seed_boards.csv`. The file now has
604 rows, 601 active, 52 of them Workday. Nothing else in the file changed. Workday still runs in once-a-day cohorts by company domain.
The own-site boards for the same companies (02f-e/02f-h, for example Adobe Phenom and Citi Radancy) stay active.
Their postings merge with Workday postings by requisition or normalized apply URL
(`Test{Eightfold,Phenom,Radancy}ReconfirmsPausedWorkdayJobsWithoutDuplicates`). `TestOwnCareerSitesMatchPausedWorkdaySurvey`
now requires the 52 surveyed Workday boards to be active.

Release note for the orchestrator: the live server's `app/main/data/seed_boards.csv` still carries the pause.
`crawler-update.sh` (rsync of `data/`) clears it only when this branch is released.

### Budget against 17,100 s

The rate is measured at 2.166 s per Workday request. The other inputs come from the earlier part of this report: the 6,692.138 s
additive subtotal for everything except Workday (scheduled baseline, the 02f-h and follow-up D-096 cold runs,
the slowest Eightfold cohort) and the 21,968 s serial model. Workday cohort sizes use the 02a attempt counts.

| Cohort (IST) | 02a attempts | Workday at 2.166 s | Additive | Headroom | Serial model `21,968 + ceil(1.10 × 2.166 × (A+1))` |
|---|---|---|---|---|---|
| 05:30 | 3,677 | 7,963 s | 14,655 s | 2,445 s | 30,730 s (13,630 over) |
| 13:30 | 1,253 | 2,714 s | 9,406 s | 7,694 s | 24,956 s (7,856 over) |
| 21:30 | 1,982 | 4,292 s | 10,984 s | 6,116 s | 26,692 s (9,592 over) |

**Cold-run risk.** The three cold boards needed 2.35× their 02a attempts (324 against 138). Broadcom has no
India facet and pages its global list. The first database run after the unpause is also cold, because legacy
sources have empty list signatures. If a whole cohort scaled the same way, Workday alone would need ~18,700 s at
05:30 (over the deadline), 6,371 s at 13:30 and 10,077 s at 21:30. The additive figures would be 25,388 s, 13,063 s
and 16,770 s (330 s headroom). Workday is one serial queue, so it alone decides whether its cohort finishes. The
4 h 45 min crawl deadline reports unfinished boards instead of failing, and their jobs stay visible for 14 days.
The serial model was already over the deadline before Workday (21,968 s). It sums queues that run in parallel.
The three boards are a small sample, so a cohort's real cold time is unmeasured. Splitting the 20-board 05:30
cohort, or watching its first Release C run, would settle it.

### Checks

- Laptop: editing, `gofmt`, `git`, `ssh`/`rsync`/`scp` only. Two slips to report: I ran `go vet ./internal/httpclient`
  once on the laptop by mistake. It only compiled the package and ran no tests. On the server I used the system
  `python3` (3.8) once, to write the 3-row probe seed CSV.
- Crawler CI (vet, staticcheck, gosec, govulncheck, `go test -race` with PostgreSQL, builds) **passed** on
  `1f909cc` ([run 47419399032](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47419399032)). The first
  run on `61585cb` failed on two `Via` assertions and the three paused-Workday fixtures (9 days is now inside
  the window). `1f909cc` fixed both. The seed unpause (`59032cb`) passed with its push head `d6405ea`
  ([run 47422855251](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47422855251)). That is the
  newest commit touching `crawler/` or `data/`.
- Web CI **passed** on `e3744f7` ([run 47418991578](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47418991578)).
- API CI on `e3744f7` (migration 023 against the connected browser suites): the first attempt had 1 of 184 browser
  tests fail. That was `owner-walkthrough.spec.ts:67` at desktop-1280, a "Light theme" click timeout on the job panel, which
  this branch does not touch. The other 163 passed, including `last-checked.spec.ts` and `coverage.spec.ts`. The
  re-run of the failed job **passed** ([run 47418992064](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47418992064)).
  No later commit touches `api/`, `web/` or migrations.

### Open points

- `/bot` does not say *why* Workday uses curl (Cloudflare challenged the Go client). The owner may want that
  sentence added.
- The verified-bot / Web Bot Auth route (D-095/D-099) is still the recognized long-term path. If curl is
  challenged in production, the family stops for that run. Re-pausing on repeated challenges is still an
  operator step (D-099), not code.
- curl's command line, including the public URL and UA, is visible in `ps` on the shared server. It carries no secrets.

## Codex 02f-i (hardening only)

Codex wrote the text below before 02f-i-b; it describes the state at `ce07a53`.

### Progress

- The Go crawler now stops the entire Workday family when any tenant returns a recognized challenge.
- The curl transport and live probe were declined because their purpose was to get past the active
  Cloudflare challenge. This task sent **zero live requests** to Workday and made no connection to
  Mudit's server or Azure. The 52 Workday rows retain `paused_bot_challenge_2026-12-04`.
- The offline model uses the existing 02a, 02f-c and 02f-h receipts. A combined live run time is
  still unmeasured.

### Challenge behavior

The previous policy stopped the family only when the first request was challenged. The updated
Go transport closes the Workday family on a challenge to robots, a list, or a detail. It also
recognizes HTML challenge pages served with HTTP 200. A challenge following a robots redirect
closes the original robots host as well. The response that tripped the stop retains its HTTP
status in the challenge and wire metrics. Later tenants report `workday_challenge_stop` without
making a request. Other platforms can continue. Ordinary jobs 429 responses still follow
the existing `Retry-After` policy. [Crawler specification](../SPEC.md#4-crawler-milestone-m1)

### Seed and deduplication checks

The base seed file has 604 rows, 549 active boards and 52 paused Workday boards. It has 15 active
own-site boards across 15 paused Workday company domains, including the 12 additions in 02f-h.
Adobe's Phenom board and Citi's Radancy board share `adobe.com` and `citi.com`, respectively, with
their paused Workday boards. The 02f-h receipts record 33 India-tech postings from Adobe and 322 from
Citi. The existing Phenom and Radancy Postgres fixtures each prove that a matching requisition and
a matching normalized apply URL attach to existing Workday jobs as separate sources. The Adobe and
Citi receipts are aggregate counts. A current cross-source join for actual Adobe or Citi postings
remains unverified. [Seed roster](../../data/seed_boards.csv) · [02f-h receipts](../../data/research/02f-h/live.csv)

### Capacity against the 17,100 s deadline

The upper additive estimate uses the slower 1,135 s observed scheduled baseline, 2,117.303 s
for the original 02f-h cold runs, 3,049.835 s for the follow-up cold runs, and 390 s for the slowest
modeled Eightfold cohort. That subtotal is **6,692.138 s**. The observed scheduled baseline covered
281 boards and predates the 549-board roster. The offline calculation joined all 52 Workday hosts
to their 02a attempt counts and used the existing company-domain cohort hash. The Workday allowance
charges two seconds per historical attempt. The serial model starts at **21,968 s** and adds
`ceil(1.10 × 2 × (attempts + 1))` for each cohort, rounding once per cohort and allowing one extra
paced request and 10% reserve. Both calculations add Workday in series even though the crawler runs
separate queues. [02f-h budget](02f-h-terms-exception-boards.md#updated-scheduled-run-budget) · [02a host receipts](../../data/research/02a/live-host-results.csv)

- **05:30 IST** has 20 boards and 3,677 historical attempts. The additive estimate is **14,046.138 s**
  with **3,053.862 s** of headroom. The serial model is **30,060 s**, or **12,960 s** over.
- **13:30 IST** has 15 boards and 1,253 historical attempts. The additive estimate is **9,198.138 s**
  with **7,901.862 s** of headroom. The serial model is **24,727 s**, or **7,627 s** over.
- **21:30 IST** has 17 boards and 1,982 historical attempts. The additive estimate is **10,656.138 s**
  with **6,443.862 s** of headroom. The serial model is **26,331 s**, or **9,231 s** over.

The estimates use historical requests and partial-roster timings. Current Workday responses, warm detail
request counts, cooldowns and full-roster wall times are unmeasured. The project records Web Bot Auth
and Cloudflare verified-bot recognition in D-095 as the planned path to resume Workday coverage.

### Verification

- Local checks used `gofmt -d`, `git diff --check`, source inspection and a Python standard-library
  CSV reconciliation of the seed pause markers, company domains and cohort request receipts. The
  seed CSV is byte-for-byte identical to `5ecc768`.
- `TestWorkdayChallengeStopsFamilyOnly` exercises four cases without live requests. GitHub Actions
  passed vet, staticcheck, gosec, govulncheck, `go test -race ./...` with its Postgres service,
  the classifier and extraction checks, company calibration timings and both Linux builds on
  `984b7ff8d3d79d6a872ec8ccac5c0bcbaa9c0a5d`, the newest commit touching `crawler/` or `data/`.
  [Crawler task CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47413358715)
