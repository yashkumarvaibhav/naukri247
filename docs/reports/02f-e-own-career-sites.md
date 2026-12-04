# 02f-e Own career sites for paused Workday companies

2026-12-04 · `task/02f-e-own-career-sites` · base `8b9c50d`

## Progress

- The survey covers all **52 paused Workday companies**. AstraZeneca qualified through its public Eightfold career site. Its cold crawl kept **16 India-tech postings** from 26 India results. The seed grows from 521 to **524 active boards**. The original 576 rows are byte-for-byte preserved.
- The 02f-e-b follow-up promotes Eightfold and Fortive from the existing all-200 JSONL runs, adding two boards with 45 previously observed India-tech postings.
- Migration 019 admits Eightfold boards. CI confirms shared-company deduplication and publication after fresh source confirmation. Release C remains the point for measuring the change in published coverage.

## Survey

[Survey of 52 paused companies](../../data/research/02f-e/survey.csv) · [Exact path and HTTP receipts](../../data/research/02f-e/http-requests.csv) · [Supplemental candidates](../../data/research/02f-e/supplemental.csv)

Each survey row gives the employer career site, system, assessed URL, robots result, HTTP observation, India count if visible and the terms or notice reviewed. The count basis identifies provider totals, country-filtered listings and official indexed evidence. A blank count is unavailable. `not_requested` includes terms holds, unavailable or disallowing robots, and hosts closed after protection responses. `workday_route_excluded` covers an HTTP redirect, a Workday-only outbound route or a page that relies on Workday for its posting data. The wire receipts include the observed destination and the attempted flag. The survey time stamps mark dispatch to the per-host pacing step. The survey made 204 direct HTTP attempts across six passes. It recorded zero requests to Workday hosts, to the Workday API, or to the retired Eightfold jobs endpoint.

- **AstraZeneca** qualified through `astrazeneca.eightfold.ai`. The separate Radancy India site exposed JSON-LD on details and carried different page and legal constraints. The production seed selects the verified PCSX feed.
- **NVIDIA** reported 232 and **Micron** 308 India results through PCSX. **Qualcomm**, outside the paused roster, reported 509. NVIDIA's linked terms restrict crawler access. Qualcomm's linked terms restrict extracting and copying content. Micron's terms set a human-rate constraint and include a public search-index exception. The scope of that exception for displaying full descriptions in this product was unverified. NVIDIA and Micron each yielded one sample detail during the survey before the linked terms review closed the route for this task. [NVIDIA terms](https://www.nvidia.com/en-us/about-nvidia/terms-of-service/) · [Micron terms](https://in.micron.com/legal/terms-of-use) · [Qualcomm terms](https://www.qualcomm.com/site/terms-of-use)
- **Cisco** returned 362 results in the Phenom India search payload. The country page includes some multi-location jobs whose primary location is outside India. Phenom remains survey-only. A complete Phenom read would require additional listing and detail handling, and the candidate sites have material board sizes or access restrictions.
- **JSON-LD** was verified on employer details from AstraZeneca, Boeing, Gartner, Hitachi, Novartis, Palo Alto Networks and Stryker. The surveyed HTML routes fell under terms holds or lacked a qualified complete production list. Capital One already has an active JSON-LD seed on its canonical company domain. [Boeing site terms](https://www.boeing.com/terms-of-submission-and-privacy-policy/site-terms) · [Gartner site terms](https://www.gartner.com/en/about/policies/terms-of-use)
- **17 companies** were classified as Workday redirects or Workday-only job destinations. **Six hosts** stopped on a 403 or challenge, including Broadcom's HTTP 200 challenge page. The CSV records the site-level decisions and distinguishing evidence.

## Crawler and deduplication

The connector requests `GET /api/pcsx/search` with `domain`, `location=India`, `query` and `start`. It checks the public result envelope, counts and IDs across the bounded list before starting details. It filters each posting again with the shared India and tech rules. A stable list signature controls `GET /api/pcsx/position_details`. Changes to the title, location, requisition or other list metadata can refresh the detail. Description-only edits require a list-visible change or an update timestamp supplied by the publisher. A malformed response, incomplete pagination or a challenge leaves the previous confirmation protected.

The ordinary Go client identifies itself as `naukri247-bot/0.1 (+https://naukri247.tech/bot)`. It applies robots rules and the one-request-start-per-second host cap. Career redirects are checked before network access, including robots redirects. An ordinary 403 or 429 closes the host to subsequent career requests in the run. This also stops the usual late retry for a career 429.

The seed uses the existing AstraZeneca company name and `astrazeneca.com` domain. The store uses the same `jobs.companies` row and attaches by the employer requisition ID or normalized apply URL. In the PostgreSQL fixture, two old Workday jobs were hidden by the age gate. Eightfold restored both existing job IDs, one by requisition and one by URL, with two published rows from four source rows. All 52 Workday seeds retain their inactive marker.

## Live verification on Mudit's server

All three board checks used `crawl --jsonl` in `~/Crypto_Paper_2/naukri247/app/02f-e` and completed with zero truncations, transport errors or challenge responses. [Live receipt](../../data/research/02f-e/live.csv)

- **AstraZeneca** · 40 requests, all HTTP 200 · 39.541 s · 26 India rows · 16 India-tech rows.
- **Eightfold** · 26 requests, all HTTP 200 · 25.670 s · 17 source-filtered rows · 14 India rows · 11 India-tech rows.
- **Fortive** · 78 requests, all HTTP 200 · 80.021 s · 41 India rows · 34 India-tech rows.

The measurements use the crawler source at `ea7313b58581a79955eb3740fd1c14e4d72e3123`. The earlier pilot and the final repeat each made 144 HTTP requests. The final AstraZeneca export contained 16 unique Eightfold IDs and 16 distinct employer requisition IDs. The supplemental promotions use these existing receipts. The isolated runs have no stored source history. CI covers the warm path, where an unchanged list takes no detail request, and an updated India job triggers one detail request.

The source was copied to the task directory with `rsync`. The existing server Go toolchain built the CLI with `nice -n 19 go build -p 2 -trimpath -o ../probe/naukri247-02f-e-final ./cmd/naukri247` from its staged `crawler/` directory. The task-local guard ran `pgrep -x naukri247-crawl` before and every two seconds during each run and denied starts near 05:30, 13:30 and 21:30 IST. It applied `nice -n 19` to the child. The probe runner, isolated three-row seed and guard are in the task's `probe/` directory. The published receipts contain URLs, statuses, timings and counts.

```bash
source ~/Crypto_Paper_2/naukri247/env.sh
cd ~/Crypto_Paper_2/naukri247/app/02f-e/probe
for company in AstraZeneca Eightfold Fortive; do
  bash guard.sh env -u DATABASE_URL -u NAUKRI247_ENV_FILE -u HEALTHCHECKS_PING_URL \
    N247_HOME="$PWD" ROBOTS_CACHE_DIR="$PWD/crawl-robots-final" \
    HOST_RPS=1 HOST_CONCURRENCY=1 GLOBAL_CONCURRENCY=2 HTTP_TIMEOUT_SECONDS=20 \
    ./naukri247-02f-e-final crawl --platform eightfold --board "$company" \
    --seed eightfold-pilot.csv --jsonl "$company.final.jobs.jsonl" \
    --report "$company.final.report.json"
done
```

## Scheduled-run budget

Each daily slot gets all three Eightfold boards. Their cold runs sum to **145.232 s and 144 wire attempts**. The 02b-lite serial model budgets one additional robots request per board, applies a 10% reserve to the higher of paced wire starts and elapsed time with that allowance, and rounds each board up to a whole second. The allowances are **46 s** for AstraZeneca, **30 s** for Eightfold and **90 s** for Fortive. Together they budget **166 s per run**, including **120 s** for the two supplemental boards.

- 02f-c paused-Workday baseline and promotions account for **13,716 s**.
- The 02f-d 1 request/s cap gets a **1,500 s** planning allowance. As a volume proxy, the historical non-Workday host receipts contain 1,449 attempts and the 240 promoted boards carry 1,424 cold attempts in the 02b-lite planning ledgers. Charging the whole proxy a further 0.5 s per attempt gives 1,436.5 s, rounded up. This also charges families that already had stricter pacing. [02f-c calculation](02f-c-curl-workday.md#requests-and-runtime) · [02f-d cap](02f-d-last-checked.md#changes) · [Historical host receipt](../../data/research/02a/live-host-results.csv)
- **Total 15,382 s (4 h 16 min 22 s)**, with **1,718 s (28 min 38 s)** of planning headroom against the 17,100 s deadline. The projection combines historical workload receipts and the targeted cold run. Release C will provide the first measurement of the combined scheduled roster.

## Checks

- Offline checks confirmed that the original 576 seed rows were byte-identical, the survey maps exactly to the 52 paused domains and names, each promoted board matches its survey or supplemental row, and no stopped host received another survey request.
- The first crawler run surfaced discovery fixture regressions from a change to the shared URL validator. The fix keeps the validator available to offline discovery and enforces the Workday exclusion at the career HTTP boundary. The next run passed linting, PostgreSQL race tests, classifier and extraction checks and both Linux builds. [First crawler run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47300297042) · [Corrected crawler run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47301702522)
- Crawler CI passed in 2 min 8 s on `9a15385eccfa02566eda22ac94cbad03ae82c260`, the original AstraZeneca promotion commit. It ran `go vet ./...`, `staticcheck ./...`, `gosec ./...`, `govulncheck ./...`, and `go test -race ./...` with the isolated PostgreSQL 18 service. The workflow also passed the classifier benchmark, extraction sample, company calibration timings and Linux amd64 and arm64 builds. The existing GitHub Actions Node.js 20 deprecation notice was the only annotation. [Final crawler run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47303086899)
- The 02f-e-b promotion reused the committed live receipts. Crawler CI passed in 2 min 39 s on `40ad79200c0198073b93a96d63440175d016f8a5`, the latest commit touching `crawler/` or `data/`. The seed test checked both survey inventories. Lint, race tests, classifier and extraction checks, and both Linux builds passed. [02f-e-b crawler run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47303994762)
