# 02f-h Own career sites under the D-096 terms exception

2026-12-04 · `task/02f-h-terms-exception-boards` · Release C base `5977d8c0`

## Progress

- **Eight boards qualified with 934 India-tech postings.** The seed roster moves from **537 to 545** active boards. All 52 Workday rows retain their pause marker.
- Five boards stopped on a 403 or 429. Nine stayed survey-only. The task branch contains all 22 dispositions and the live evidence.
- The coverage roster test derives active board counts from the configured seed file and exercises the company opt-out marker.

## Scope and crawler behavior

D-096 lifts the terms hold for the 18 employers in the [02f-e survey](../../data/research/02f-e/survey.csv),
Adobe, Cisco and Thermo Fisher in the [02f-g review](../../data/research/02f-g/sites.csv), and Qualcomm.
The crawler still checks robots.txt for every requested path and uses the honest
`naukri247-bot/0.1 (+https://naukri247.tech/bot)` user agent. It makes at most one request start per
second per host, with a longer gap when robots asks for one. A 403, 429 or challenge ends that host's
run, including its detail requests. The career client has no cookie jar or proxy and checks
redirect targets before any request. Workday hosts, `/wday/cxs/`, and the old Eightfold
`/api/apply/v2/jobs` stay outside the request scope.

Eightfold sends `location=India`. Phenom uses `qcountry=India` and verifies the selected country on
every page. Phenom accepts its public `/global/en/` locale alongside two-letter locales. The same
signed-out HTML sometimes omits JobPosting and supplies a public Phenom job record instead.
The reader accepts this record only when the posting is open, external, current, has a description
and carries the same posting and requisition IDs as the list.
One reader handles Radancy public India listings under the existing JSON-LD platform. It follows
only the next numbered India page linked by the listing and checks the declared page and posting
counts. It reads a selected job's description, requisition and locations from its public JobPosting
markup. The reader normalizes literal tab whitespace observed in Citi's descriptions before decoding
the markup. List signatures let supported readers reuse stored details for unchanged postings.

Each alternate board uses the employer's existing seed domain and display name. The store matches
by requisition or normalized apply URL within the company and can re-confirm an existing Workday
job under the same canonical ID. The PostgreSQL fixtures exercise both matches without a live
database. Live JSONL counts measure alternate-source postings before any production overlap.

## Board outcomes

All eight qualified boards completed with HTTP 200 throughout, zero transport errors and zero late
retries. The exports contained 934 distinct source IDs, requisitions and normalized apply URLs when
counted within each board. [Live board receipts](../../data/research/02f-h/live.csv)

- **Adobe** · 33 India-tech from 60 India-eligible · 94 requests · 93.510 s.
- **Amgen** · 216 from 554 · 493 requests · 515.421 s.
- **BlackRock** · 20 from 40 · 33 requests · 35.041 s.
- **Boeing** · 2 from 7 · 7 requests · 6.143 s.
- **Citi** · 322 from 610 · 572 requests · 576.911 s.
- **HPE** · 238 from 316 · 672 requests · 674.315 s.
- **Marsh McLennan** · 25 from 84 · 100 requests · 99.529 s.
- **Palo Alto Networks** · 78 from 123 · 105 requests · 116.432 s.

NVIDIA and Qualcomm stopped on 429. HP, Micron Technology and PayPal stopped on 403. PayPal's
response came from robots.txt. Each stopped host was excluded after its first refusal. No other
host in this task returned a 403, 429 or challenge.

Cisco, GE HealthCare and Thermo Fisher returned 294, 102 and 132 India-tech rows on their latest
passes, respectively. Each pass was incomplete. Gartner, GE Vernova, Hitachi, Novartis, Stryker and
Trimble still lack a qualified list and detail path under the supported readers. Only the 22
authorized employers were surveyed. [Company decisions and terms URLs](../../data/research/02f-h/sites.csv)

The Adobe list diagnosis reconciled all 60 results in 12 HTTP 200 requests. Its three missing
JobPosting scripts were empty and the public Phenom data for each job carried matching IDs and a
current, external posting. The targeted Citi diagnosis reconciled all 610 list rows and read
selected details with 252 HTTP 200 requests. Two matching details had invalid literal tabs in their
JobPosting descriptions. The final cold run on each board verified the respective parser correction.
[Exact paths and HTTP receipts](../../data/research/02f-h/survey-http.csv)

## Opt-out

Set `inactive_reason=company_opt_out_YYYY-MM-DD` on the affected active seed line, then run the
standard crawler update for the approved commit. The next scheduled pass skips that source and
publishes the updated coverage roster. Existing postings age out under LJ-11.

Release C's signed-out `/bot` route lists `privacy@naukri247.tech` for opt-out requests and gives
the robots.txt opt-out rule. The existing Chromium fixture checks the route and email link.
Cloudflare MX records resolved and the operations record identifies the configured privacy alias.
The deployed [public /bot URL](https://naukri247.tech/bot) returned HTTP 404 during this task.

## How the live checks ran

Each qualification run used the crawler CLI on Mudit's server with a scoped seed and `--jsonl`.
The task-local guard checked `pgrep -x naukri247-crawl` before launch and while the child was running.
It prevents starts near the 05:30, 13:30 and 21:30 IST slots and stops the child if a scheduled crawl
starts. The children ran at `nice -n 19`, with the task's processes restricted to two CPUs during
the overlapping passes. The guard used `HOST_RPS=1`, `HOST_CONCURRENCY=1`,
`GLOBAL_CONCURRENCY=1` and `HTTP_TIMEOUT_SECONDS=20`.
Cold runs had independent robots caches and no posting history. Diagnostic page samples reused the
same Go client and career restrictions. The JSONL exports and page bodies stayed on the server. The
committed evidence contains metrics and public URLs.

```bash
source ~/Crypto_Paper_2/naukri247/env.sh
cd ~/Crypto_Paper_2/naukri247/app/02f-h/run
export ROBOTS_CACHE_DIR="$PWD/boeing.robots"
bash guard.sh ./naukri247-02f-h-radancy crawl --platform jsonld --board Boeing \
  --seed radancy.csv --jsonl boeing.jobs.jsonl --report boeing.report.json
```

The staged task build used `CGO_ENABLED=0 GOPROXY=off GOSUMDB=off` with the existing Go toolchain,
`nice -n 19 go build -p 2 -trimpath`, and a task-local build cache. The guard cleared the database,
Healthchecks and proxy environment variables. No Azure connection, full crawl, schedule change or
release action was part of the verification.

## Scheduled-run budget

The 13:30 and 21:30 IST scheduled runs on 2026-12-04 took **1,135 s** and **854 s** end to end.
The matching JSON reports recorded **1,130.324 s** and **849.555 s** inside the crawler. Both runs
used the deployed `78e766e` roster of 281 scheduled boards with no Workday requests. The earlier
05:30 run included Workday and was excluded from the baseline. [Read-only scheduled evidence](../../data/research/02f-h/scheduled.csv)

The measured budget adds the isolated cold board times to both observed wall times and models the
new boards in series. The baseline predates the 537-board Release C roster, so it is a measured incremental
estimate. The separate Release C serial model starts at **15,993 s** and charges each added board
`ceil(1.10 × (max(cold elapsed seconds, wire attempts) + 1))`. The extra second is a robots allowance.
[Release C serial model](02c-3-darwinbox-freshteam.md#d-094-verification-and-promotion)

- **Measured estimate.** The promoted boards took **2,117.303 s** and **2,076 HTTP requests** in
  total. The two baseline-plus-cold estimates are **2,971.303–3,252.303 s** against **17,100 s**.
  The higher estimate leaves **13,847.697 s** of headroom.
- **Serial model.** The per-board charges sum to **2,344 s**, bringing the model to **18,337 s**,
  which is **1,237 s** over budget. Board qualification used the measured estimate and complete
  source checks.

## Verification

- Verified that the original seed file is byte-for-byte intact as the prefix of the updated CSV.
  Checked all 22 decisions, seed identity and terms markers, and reconciled all promoted JSONL counts,
  unique IDs, requisitions and application URLs with their reports.
- Read `Duration`, `Platforms` and `HTTP` with `jq` from the two scheduled JSON reports and
  cross-checked the wrapper duration against `logs/scheduled/summary.log`. The task directory
  retains the 27 CLI reports and scoped exports. The final process check found no task or scheduled
  crawler process running.
- `git diff --check` passed. Crawler CI passed in **2 min 20 s** on
  `f8c58de0767fd3ac3d89129d37f95f0b8a092030`, the newest commit touching `crawler/` or `data/`.
  GitHub Actions passed `go vet ./...`, `staticcheck ./...`, `gosec ./...`,
  `govulncheck ./...`, and `go test -race ./...` with PostgreSQL 18, including the company
  display-name guard and paused Workday assertions. The classifier benchmark, extraction sample,
  company calibration timings, and Linux amd64 and arm64 builds also passed.
  [Crawler task CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47397481846)
