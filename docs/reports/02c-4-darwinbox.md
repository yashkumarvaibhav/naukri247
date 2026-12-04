# naukri24x7 02c-4 Darwinbox public careers

2026-12-05 · `task/02c-4-darwinbox` · Release C base `1d610af` · D-097

## Progress

- Shared robots handling and the Darwinbox connector are implemented. Migration 025 admits the
  connector in the crawler's board table.
- **Zero Darwinbox boards qualified.** All 143 archived leads have a disposition. The guarded
  `seeds verify --count-tech` run covered 138, with five held before that run. The existing seed
  roster remains at **601 active boards**.
- The signed-out Straive feed was reachable and empty. A scoped cold `crawl --jsonl` reproduced
  that outcome. The requirement for three live promoted boards is blocked by the lack of qualifying
  public India-tech postings on this run.

## Robots and connector

The shared client follows up to five redirects, including across authorities. The resulting rules
apply to the original origin. It checks the escaped path and query on each jobs request.
An HTML landing page or successful response with no valid rules supplies no rules. Ordinary
4xx responses mean the policy is unavailable and permit access. The crawler's existing protection
stop takes precedence at 403, 429 or a recognized challenge. A 5xx or network failure disallows
the origin for the run. A chain exceeding five redirects also fails closed for the run.
[RFC 9309 §2.3](https://www.rfc-editor.org/rfc/rfc9309.html#section-2.3)

Darwinbox uses the direct Go client with the standard `naukri247-bot/0.1 (+https://naukri247.tech/bot)`
user agent and a one-second minimum gap per host, including robots hops. Its jobs requests reject
redirects and use no cookie jar or authorization headers. The robots policy may land on a public
login page, with a stop before a recognized identity-provider handoff. The public list route is
`/ms/candidatev2/{site}/careers/allJobs`. Its signed-out frontend feed is
`POST /ms/candidateapi/job/alljobs?companyId={site}` with pages of 50. The live route and feed
were confirmed independently on Straive. [Original public feed observation](https://github.com/career-ops-hq/career-ops/issues/6403)

The verified public request exposes pagination and sorting. It supplies no verified India or tech
selector, so the crawler runs the existing India and tech filters on listed postings. A list row
with an inline description needs no detail request. For eligible rows missing a description, the
stored list signature gates requests to the same tenant's public posting detail. Extra pages,
duplicates and declared totals are checked before treating a list as complete. The fixture tests
exercise a cold pass, an unchanged pass and a changed-posting pass through the normal crawler
entry point. There was no live nonempty JSON payload with which to verify extraction.

## Lead dispositions and live evidence

The [input roster](../../data/research/02c-4/verify-seed.csv) contains the 143 Darwinbox leads from
[02c-3](../../data/research/02c-3/candidates.csv), including 90 with career-path or detail evidence
and 53 with origin evidence. Verification used the archived Candidate V2 site ID when available,
then an archived legacy site ID, with `main` for leads without a named site. When there were several
archived IDs, the input preferred `main` if present and otherwise the first sorted ID. It used
one row per host and conservative location eligibility for unreviewed employers. The input names
are verification placeholders. No candidate
was eligible for the employer identity, duplicate and display-name promotion checks.

The preliminary route checks stopped 1mg, ESDS and Kale at the first jobs HTTP 403. The 3Pillar
robots chain reached a public Google sign-in handoff before the early probe exhausted its redirect
limit. The survey client rejects a known SSO handoff before requesting it. Lighthouse was held
because a published probe recorded a 403 with a challenge on its job feed. The five were carried
as inactive in the verification input. Preliminary route checks also sampled five hosts outside the
archived roster (Swiggy, Magicpin, IIFL, MobiKwik and Porter). Swiggy and Magicpin were robots-only
checks. IIFL and MobiKwik returned 403 on the feed, and Porter stopped at robots after reaching
the public SSO handoff. The preliminary probes used no sign-in submission or cookie jar.
[Lighthouse challenge observation](https://github.com/career-ops-hq/career-ops/issues/6879)

- **138 attempted via `seeds verify`**, 02:59:13–03:01:52 IST on 2026-12-05. There were **112
  HTTP 403 stops**, **17 unavailable robots chains**, six careers-page 404s, one careers-page 500,
  one jobs redirect rejected before following it, and one empty public feed. The run recorded **744
  requests** across all authorities, including **351 HTTP 200, 272 HTTP 302, 112 HTTP 403, eight
  HTTP 404 and one HTTP 500**, with zero transport errors. [All 143 lead dispositions](../../data/research/02c-4/verification.csv) · [Per-host HTTP receipts](../../data/research/02c-4/verification-http.json)
- **Straive**, 03:02:32–03:02:39 IST. The isolated cold crawl used **six requests** (four HTTP 200
  and two HTTP 302), took **5.283 s** inside the crawler, and found **zero jobs and zero India-tech
  postings**. The list verifier recorded a complete empty JSON list. The normal crawler reported
  `empty_portal` and wrote a zero-row JSONL file. [Cold crawl receipt](../../data/research/02c-4/straive-cold.json)

## Terms and opt-out

The platform Terms of Use restrict service access to authorized purposes and the applicable contractual
arrangement. The India and Singapore subscriber terms both expressly restrict automated crawling.
D-097 scoped this task to signed-out public careers access with protection stops. There are no
promoted employers for which to record an employer terms URL or D-097 seed note.
[Platform Terms of Use](https://darwinbox.darwinbox.in/images/darwinbox/Darwinbox-Terms-of-Use.pdf) · [India subscriber terms](https://darwinbox.com/legal-terms-and-conditions-v2/in) · [Singapore subscriber terms](https://darwinbox.com/legal-terms-and-conditions-v2/sg)

The opt-out procedure is the same as 02f-h. Set `inactive_reason=company_opt_out_YYYY-MM-DD` on the
affected seed line and apply the standard crawler update for the approved commit. The next scheduled
pass skips that source and updates the coverage roster. Existing postings age out under LJ-11.
[02f-h opt-out procedure](02f-h-terms-exception-boards.md#opt-out)

## Scheduled-run budget

The two measured scheduled runs used in 02f-h took **854 s** and **1,135 s** of wall time on
2026-12-04. They ran the then-deployed 281-board roster. Adding the measured cold times of the
zero promoted boards adds **0 s** and gives **854–1,135 s** on that observed baseline, or **15,965 s**
of headroom at its slower end against the **17,100 s** deadline.
[Scheduled wall-time receipts](../../data/research/02f-h/scheduled.csv)

The unreleased Release C model from 02f-i-b includes the Workday and Eightfold cohorts. With a
zero Darwinbox increment, its additive estimates remain **14,655 s**, **9,406 s** and **10,984 s**
for the 05:30, 13:30 and 21:30 IST slots. The serial model also adds **0 s** and remains **30,730 s**,
**24,956 s** and **26,692 s**, respectively. The serial estimates exceed the deadline by **13,630 s**,
**7,856 s** and **9,592 s**. The cold Straive check was a qualification expense outside the
scheduled roster. [Release C budget inputs and assumptions](02f-i-curl-workday.md#budget-against-17100-s)

## Commands and verification

The live runs used the task work directory on Mudit's server. The CLI was built from the connector
source committed as `a42a08a`, which matches the final runtime source. A shell guard checked
`pgrep -x naukri247-crawl` before starting and every two seconds during the CLI runs, and excluded
starts within ten minutes of each scheduled slot. The process ran at `nice -n 19`, with
`GOMAXPROCS=2`, `GOMEMLIMIT=768MiB`, `HOST_RPS=1`, `HOST_CONCURRENCY=1`,
`GLOBAL_CONCURRENCY=4` and `HTTP_TIMEOUT_SECONDS=12`. The guard unset database, env-file,
Healthchecks and proxy variables. A separate robots cache made the Straive crawl cold.

```bash
source ~/Crypto_Paper_2/naukri247/env.sh
cd ~/Crypto_Paper_2/naukri247/app/02c-4
pgrep -x naukri247-crawl
export GOCACHE="$PWD/gocache" GOMODCACHE="$PWD/gomodcache" GOPATH="$PWD/gopath" TMPDIR="$PWD/tmp"
export GOMAXPROCS=2 GOMEMLIMIT=768MiB
(cd crawler && nice -n 19 go build -p 2 -o ../naukri247-02c-4 ./cmd/naukri247)

ROBOTS_CACHE_DIR="$PWD/verify.robots" bash guard.sh ./naukri247-02c-4 seeds verify \
  --platform darwinbox --seed verify-seed.csv --count-tech --workers 4 \
  --report verify.json --http-report verify.http.json --checkpoint verify.jsonl

ROBOTS_CACHE_DIR="$PWD/straive.robots" bash guard.sh ./naukri247-02c-4 crawl \
  --platform darwinbox --board straive.darwinbox.com --seed verify-seed.csv \
  --jsonl straive.jobs.jsonl --report straive.report.json
```

`git diff --check` passed. The seed file was byte-for-byte identical to the base and contains
601 active boards. The evidence reconciles all 143 leads and 744 survey requests across the
per-lead and per-host receipts. The final server process check found neither a scheduled crawler
nor the task crawler running.

Crawler CI passed in **2 min 55 s** on `3aad07a46fdb4f2fbeb0a70ab89a09c5ad349e72`, the newest commit
touching `crawler/` or `data/`. GitHub Actions passed vet, staticcheck, gosec, govulncheck,
the race tests with PostgreSQL 18, the classifier and extraction checks, company calibration and
Linux amd64 and arm64 builds. The two earlier runs exposed fixture assertions for a redirect with
challenge markup and for a replacement signature on an unchanged posting. The corrected fixtures
exercise login redirection and challenge stops separately and check the store's existing signature
preservation behavior. GitHub emitted its Node.js runtime warning for the existing checkout and Go
setup actions. [Exact-SHA crawler CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47430286585)
