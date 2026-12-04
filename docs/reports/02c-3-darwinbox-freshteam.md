# naukri24x7 02c-3 Darwinbox and Freshteam

2026-12-04 · `task/02c-3-darwinbox-freshteam` · Release C base `473db3d` · D-093

## Progress

- Rebuilt **347 distinct archive leads** from the two Common Crawl indexes used in 02b-lite.
- Prepared the **Freshteam connector** and migration **021**. The survey confirmed the public HTML template on three boards. The production roster stays at **525 active boards** while republication is on hold.
- **Darwinbox is blocked at robots.txt.** All 93 checked origins, including all 90 archived origins with candidate-career evidence, returned a 302 to `/user/login`. The research stopped there. Darwinbox has no connector or migration entry on this branch.
- **Zero boards advanced to `seeds verify --count-tech` or promotion.** Live India-tech counts and the requested three complete live board verifications per system remain pending.
- **Crawler CI passed** on `baefc3abd4ff1af16323024216634ada62a0b6af`, the newest commit touching `crawler/` or `data/`. [Final crawler CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47379088024)

## Source rules and live observations

- **Darwinbox.** The 93 robots checks cover the archived legacy `/ms/candidate/…/careers` and candidate-v2 list and detail families where present. The sign-in handoff supplied no usable policy for those paths. The official recruitment API requires privileged access and credentials. The public Terms of Use PDF restricts service use to authorized purposes, and the published Singapore subscriber agreement explicitly restricts scraping. The India terms text was unavailable to the source review. Employer terms linked from the career pages remain unreviewed because the robots stop preceded the list request. The ledger captures the available employer-site references for Tata 1mg and ESDS. [Darwinbox Terms of Use](https://darwinbox.darwinbox.in/images/darwinbox/Darwinbox-Terms-of-Use.pdf) · [Singapore subscriber terms](https://darwinbox.com/legal-terms-and-conditions-v2/sg) · [Official API docs](https://api-docs.darwinbox.com/)
- **Freshteam.** Each of the seven sampled robots files returned 200 and explicitly allows `/jobs`. The rule covers the signed-out list and matching `/jobs/{id}/{slug}` paths. The published site terms' section 5 restricts copying and republication of website content. Freshteam documents the hosted career pages as provided by Freshteam and the embed as a feature for employers' own sites. I held full job ingestion and seed promotion under D-092 pending clarification or permission covering the public tenant content. This is a republication hold. The policy review's public page reads were limited to finding linked terms and identifying the template. [Freshworks website terms](https://www.freshworks.com/site-terms/) · [Acceptable use policy](https://www.freshworks.com/aup/) · [Official Freshteam publishing guide](https://support.freshteam.com/support/solutions/articles/19000123826-steps-to-publish-jobs-on-your-career-site)
- **Per-board evidence.** Affinity, Credit Saison India and NxtWave each returned 200 on `/jobs`. The sampled list pages exposed no employer legal link. The one NxtWave detail template read also returned 200 and exposed a JobPosting schema. Employer corporate terms were reviewed separately where accessible. The receipts retain status codes, attempt counts, elapsed milliseconds and template metadata. `india_tech_count` is null because these were policy and format checks. The 106 tenant requests include 93 Darwinbox robots reads, seven Freshteam robots reads, and six Freshteam policy or template reads. The sample had zero 403/429 or challenge responses. [Live JSONL](../../data/research/02c-3/live.jsonl) · [System rules](../../data/research/02c-3/sources.csv) · [Employer terms](../../data/research/02c-3/employer-terms.csv)

The checks ran on Mudit's server from 21:55:02 to 22:03:04 IST. Requests used the honest
`naukri247-bot/02c-3 (+https://naukri247.tech/bot)` user agent, direct HTTPS and at least one second
between starts on a host. Redirect following, cookie storage and replay, browser headers and credentials
were disabled. I checked `pgrep -x naukri247-crawl` before each review dispatch and within the survey loops.
The scheduled process was absent at those checks. The work ran inside
`~/Crypto_Paper_2/naukri247/app/02c-3` with the server environment sourced and `nice -n 19`.

## Freshteam implementation

The connector reads the default server-rendered list template. Job IDs come from linked detail routes. The
existing CR-5 and CR-6 path uses the visible list location and title before requesting a detail. The list
signature includes visible title, URL, location, remote and job-type markers, and the description teaser.
The stored signatures and detail exclusions prevent refetches on an unchanged listing. Edits that do not
change the list signal are outside this refresh mechanism. The observed template offered local filters
and no next-page link. An explicit next-page link is covered by synthetic fixtures, limited to a sequential
`page` query on the tenant's list path and capped at 40 pages. Detail parsing requires a matching public
JobPosting. Custom templates without that schema are unverified.

Freshteam reuses the career request stop on any 403, 429 or recognizable challenge. It declines
redirects and an HTML robots response. A malformed or truncated listing cannot advance missing-job
counters. Migration 021 admits Freshteam in the crawler's platform constraint. [Connector](../../crawler/internal/platform/freshteam/freshteam.go) · [Migration](../../crawler/internal/store/migrations/021_platform_freshteam.sql)

## Candidate rebuild and scheduled budget

The 02b-lite CDXJ recovery tooling read six HTTP 206 ranges totaling **1,967,622 bytes** after the
two publisher lookup tables totaling **210,391,951 bytes**. The recovery yielded **2,218 HTTP 200 archive
captures** from `CC-MAIN-2026-47` and `CC-MAIN-2026-43`. The board inventory collapses Darwinbox
`.in` and `.com` by tenant, retains both origins where observed, keeps the archive IDs as provenance,
and uses the existing company and domain matching against the exact Release C seeds. The resulting
company matches are preliminary because the index records ATS hostnames. Promotion still needs
verified employer names and domains. The archive receipt omits job IDs and query strings. [Archive coverage](../../data/research/02c-3/archive-coverage.csv) · [Candidate inventory](../../data/research/02c-3/candidates.csv)

- **Darwinbox** had 90 of 143 leads with a captured career list or detail route. The remaining 53 had origin evidence.
- **Freshteam** had 172 of 204 leads with career evidence that cleared the seed alias comparison. Another 29 had origin evidence. Three possible duplicates were held for Amber, Scrut Automation and The/Nudge Institute.
- All candidate rows remain on hold under the source decisions above. There are zero budget-only holds, since zero candidates advanced to promotion. The forecast for each daily slot is **15,635 s + 0 s = 15,635 s (4 h 20 min 35 s)**. The **17,100 s** deadline leaves **1,465 s (24 min 25 s)** available. A later promotion needs complete cold verification receipts before calculating each board's allowance. [Release C baseline](02f-e-own-career-sites.md#02f-g-scheduled-run-budget)

## Commands and checks

After checking Common Crawl's robots policy and current catalog, the remote archive rebuild downloaded
each published `cluster.idx` with plain direct curl, a five-second pause and the task user agent.
It imported the existing `crawler/tools/coverage-02b-zipnum.py`, selected the `darwinbox-in`,
`darwinbox-com` and `freshteam` patterns from `missing_patterns`, and called `manifest` and `recover`.
Local module, build and temporary paths for that remote build were under `app/02c-3`.
The resulting CDX files were processed on Mudit's server with these commands.

```bash
base="$HOME/Crypto_Paper_2/naukri247"
source "$base/env.sh"
cd "$base/app/02c-3"
pgrep -x naukri247-crawl
export GOCACHE="$PWD/gocache" GOMODCACHE="$PWD/gomodcache" GOPATH="$PWD/gopath" TMPDIR="$PWD/tmp"
export GOMAXPROCS=2 GOMEMLIMIT=768MiB
(cd crawler && nice -n 19 go build -p 2 -o ../naukri247-discover ./cmd/naukri247-discover)
nice -n 19 ./naukri247-discover career-leads seed_boards.csv run02b/index candidates.csv
```

The crawler suite passed for the connector commit `182f1c9a6e01805fcf99aad0cc7944dbcecabc75`. It ran
vet, staticcheck, gosec, govulncheck, race tests with the CI PostgreSQL service, the company-name guard,
classifier and extraction checks, and Linux amd64 and arm64 builds. Local work used source formatting,
`git diff --check` and offline comparisons of archive and request receipts. The seed file matches the
Release C base byte for byte, so all 52 Workday rows retain their pause. The task used no database
connection or full crawl on Mudit's server. Only the task branch was pushed. [Connector CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47377925461)

The final crawler/data SHA passed the same suite in 2 min 48 s after the receipt and CLI help commits.
GitHub reported a Node.js runtime deprecation annotation for the existing checkout and Go setup actions.
[Exact-SHA crawler CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47379088024)
