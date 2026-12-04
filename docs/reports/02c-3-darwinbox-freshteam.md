# naukri24x7 02c-3 Darwinbox and Freshteam

2026-12-04 · `task/02c-3-darwinbox-freshteam` · Release C base `473db3d` · D-093 and D-094

## Progress

- Rebuilt **347 distinct archive leads** from the two Common Crawl indexes used in 02b-lite.
- **D-094 promoted 12 Freshteam boards** with **137 India-tech postings** on the final cold verification. The seed roster rises from 525 to **537 active boards**.
- **Darwinbox is blocked at robots.txt.** All 93 checked origins, including all 90 archived origins with candidate-career evidence, returned a 302 to `/user/login`. The research stopped there. Darwinbox has no connector or migration entry on this branch.
- The scheduled forecast rises to **4 h 26 min 33 s** with **18 min 27 s of headroom**. The [D-094 receipts](../../data/research/02c-3/d094-live.jsonl) record each lead's disposition and the final cold HTTP counts.
- **Crawler CI passed** on `27c935d22fc76775847f3dd0d6d38fe96456a1ed`, the newest crawler/data commit. The suite passed the company display-name guard, race tests with PostgreSQL, and Linux amd64 and arm64 builds in 2 min 30 s. [D-094 crawler CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47388597026)

## D-094 verification and promotion

D-094 authorizes the Freshteam-only exception to D-092 for public job ads under the tenant's
`/jobs` robots rule. The other D-092 holds and the Darwinbox pause still apply. Remove an affected
board promptly if Freshworks or the employer objects.

The inventory contained 204 Freshteam leads. Three aliases were held against the existing seed roster.
`seeds verify --count-tech` checked the other 201. Live HTML exposed grouped department cards and
posting IDs with hyphens or underscores. Detail JSON-LD sometimes used a percent-encoded display title
as its slug, and the list and schema title labels could differ. The connector now enumerates job anchors
inside each department and accepts a schema detail only when its canonical tenant and posting ID match the
linked job. The request and apply link still use the validated list URL. Fixture coverage exercises
both the grouped list and the alternate canonical slug.

The five verifier passes covered 201, 156, 14, eight, and 12 boards respectively. The middle passes
rechecked the affected parser failures after code fixes. The final cold pass used the reviewed roster
and a fresh robots cache. It ran from **23:01:14 to 23:02:20 IST** on 2026-12-04. All **308 final HTTP
responses were 200**, including one robots request per promoted host. Each robots file allowed
`/jobs`. The 137 count comprises **132 full-time roles and five internships** and sums the board
counts. The initial queue passed through five runs totaling 1,460 verification requests plus eight
separate HTTP 200 diagnostic requests. The verifier saw zero 403s, 429s or challenges.
[Per-board requests and outcomes](../../data/research/02c-3/d094-live.jsonl)

The promotion helper deduplicated against the existing board identities and normalized company/domain
aliases. Each added seed records Common Crawl provenance, the reviewed employer identity source and the
verification date. The new seeds use `india_based=false` so CR-5 does not infer India eligibility from
the employer alone. All earlier seed bytes, including the 52 paused Workday rows, match the Release C
base. [Employer identity sources](../../data/research/02c-3/d094-employers.csv) · [Seeds](../../data/seed_boards.csv)

The 192 remaining leads comprise 96 without the supported list envelope, 79 with no India-tech witness,
six with an incomplete JobPosting detail, eight with HTTP failures and three possible company duplicates.
Zero complete qualifying boards were held for runtime. The per-board allowance is the higher of elapsed
time plus one second and one second per request plus one extra robots request, increased by 10% and
rounded up. The 12 boards sum to **320 cold requests allowed** and **358 s** of serial allowance.
`15,635 + 358 = 15,993 s` against the **17,100 s** deadline leaves **1,107 s**. [Promotion and runtime ledger](../../data/research/02c-3/d094-promotion.csv)

Verification ran under `nice -n 19` in Mudit's `app/02c-3` after sourcing `env.sh`. The wrapper
checked `pgrep -x naukri247-crawl` at launch and once per second during each verifier pass, and stopped
around the scheduled slots. It unset the database, healthchecks and env-file settings. It used the
crawler's honest UA, a one-request-per-second host limit, one concurrent request per host, eight verify
workers and a separate robots cache per pass. The final commands below omit output redirection.

```bash
export HOST_RPS=1 HOST_CONCURRENCY=1 GLOBAL_CONCURRENCY=8 HTTP_TIMEOUT_SECONDS=12
export ROBOTS_CACHE_DIR="$PWD/d094/final/robots"
nice -n 19 d094/naukri247-verify seeds verify --count-tech --platform freshteam \
  --seed d094/final/queue.csv --workers 8 --checkpoint d094/final/verify.jsonl \
  --report d094/final/verify.json --http-report d094/final/http.json
nice -n 19 d094/naukri247-discover promote seed_boards.csv d094/reviewed.csv \
  d094/eligible d094/promotion 2026-12-04 15635
```

The promotion input copied the complete cold receipts after checking the explicit robots grant and
HTTP counts. The input leaves the page-title hint blank so portal headings cannot replace reviewed
display names. The first dispatch used a stale remote checkout and exited at seed loading before
sending any requests. The checkout was synchronized before the measured passes.

## Initial source rules and live observations

- **Darwinbox.** The 93 robots checks cover the archived legacy `/ms/candidate/…/careers` and candidate-v2 list and detail families where present. The sign-in handoff supplied no usable policy for those paths. The official recruitment API requires privileged access and credentials. The public Terms of Use PDF restricts service use to authorized purposes, and the published Singapore subscriber agreement explicitly restricts scraping. The India terms text was unavailable to the source review. Employer terms linked from the career pages remain unreviewed because the robots stop preceded the list request. The ledger captures the available employer-site references for Tata 1mg and ESDS. [Darwinbox Terms of Use](https://darwinbox.darwinbox.in/images/darwinbox/Darwinbox-Terms-of-Use.pdf) · [Singapore subscriber terms](https://darwinbox.com/legal-terms-and-conditions-v2/sg) · [Official API docs](https://api-docs.darwinbox.com/)
- **Freshteam.** Each of the seven sampled robots files returned 200 and explicitly allows `/jobs`. The rule covers the signed-out list and matching `/jobs/{id}/{slug}` paths. The published site terms' section 5 restricts copying and republication of website content. Freshteam documents the hosted career pages as provided by Freshteam and the embed as a feature for employers' own sites. The initial D-092 review held job ingestion and seed promotion and used public page reads to find linked terms and identify the template. D-094 superseded that Freshteam hold. [Freshworks website terms](https://www.freshworks.com/site-terms/) · [Acceptable use policy](https://www.freshworks.com/aup/) · [Official Freshteam publishing guide](https://support.freshteam.com/support/solutions/articles/19000123826-steps-to-publish-jobs-on-your-career-site)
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
- Release C's baseline before D-094 was **15,635 s (4 h 20 min 35 s)** against the **17,100 s** deadline. The 1,465 s difference was available for the Freshteam promotion. [Release C baseline](02f-e-own-career-sites.md#02f-g-scheduled-run-budget)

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
`git diff --check` and offline comparisons of archive and request receipts. The initial pre-D-094 seed
file matched the Release C base byte for byte. The task used no database
connection or full crawl on Mudit's server. Only the task branch was pushed. [Connector CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47377925461)

The pre-D-094 crawler/data SHA passed the same suite in 2 min 48 s after the receipt and CLI help commits.
GitHub reported a Node.js runtime deprecation annotation for the existing checkout and Go setup actions.
[Exact-SHA crawler CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47379088024)
