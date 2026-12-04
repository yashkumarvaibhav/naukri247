# naukri24x7 02b-lite company coverage

2026-12-04 · `task/02b-lite-more-companies` · base `78e766e` · D-067

## Progress

- Verification finished at 08:42 IST. All 3,000 queued candidates have an outcome. Of 241 boards with a live India-tech witness, 139 were promoted, 101 were held for the scheduled runtime budget, and one matched an existing company.
- The seed list increases from **333 to 472 active boards**. The 139 additions had **1,018 India-eligible tech postings**, including **761 full-time**, **23 internships**, **132 other stated types**, and **102 with unknown type** at verification.
- The implementation and seed changes are on `task/02b-lite-more-companies`. The orchestrator retains the Release C rollout and first scheduled-run measurement.

## Source policy and discovery

Common Crawl listed `CC-MAIN-2026-47` and `CC-MAIN-2026-43` as its latest two indexes. Its robots file explicitly permits CDX API clients, and its FAQ asks clients to pause between serial requests. The downloader used a five-second pause and direct HTTPS. It reused completed pages at restart. For API gateway failures, it used the same crawls' published CDXJ range files on the Common Crawl download host. Each fallback range covers the blocks crossing that pattern's key boundaries. [Common Crawl index catalog](https://index.commoncrawl.org/collinfo.json) · [API guidance](https://www.commoncrawl.org/faq) · [Public CDXJ downloads](https://www.commoncrawl.org/cdxj-index)

- **engineerHUB** returned a signed-out feed for jobs and internships. Four pages per type were sampled. The license restricts copying or republishing engineerHUB material. The receipt retains independently hosted employer board identities and company domains from `applyLink`. [Terms](https://www.engineerhub.in/terms-and-conditions)
- **InternDoor** was skipped. Its fair-use terms prohibit bot and scraper access. [Terms](https://interndoor.com/terms)
- **Jobfound** was limited to its home page and up to 24 signed-out job pages with a two-second request gap. Its terms prohibit scraping beyond reasonable use. [Terms](https://jobfound.org/terms-of-services)
- **Hirastra** was sampled from its signed-out public pages. Its published disclaimer and privacy policy contain no automated-access clause. Its robots file allows those pages and blocks `/api/` and `/admin`. [Disclaimer](https://hirastra.com/disclaimer) · [Privacy](https://hirastra.com/privacy)
- **SmartRecruiters** hosted URLs could identify boards. Its jobs API disallows this crawler in robots.txt. Verification records the robots outcome. [API robots.txt](https://api.smartrecruiters.com/robots.txt)

The [source register](../../data/research/02b-lite/sources.csv) records dated findings. The link parser retains board identities and employer domains. It discards listing bodies, tracking parameters and excluded job-site URLs. Workday and unsupported ATS leads contribute distinct counts only.

Both archives are covered across all 42 pattern-and-crawl combinations. Three used the cached CDX pages. The other 39 used 41 successful range reads and 64,676,243 compressed bytes, after two index lookup tables totaling 210,391,951 bytes. The 101 archived Lever captures matching the HTTP 200 filter were robots files. Its one candidate came from engineerHUB.

The archive and public link samples identified 11,934 distinct new supported board identities, 3,689 Workday board identities, 10,604 unreadable ATS identities, and 95 company domains whose outbound link did not identify a supported ATS. The 3,000-board cap applied to the verification queue. Existing seed board identities are excluded from these totals.

## Verification and budget method

Verification used the existing `seeds verify` path with `--count-tech` on Mudit's server. The flag counts each confirmed India-eligible tech posting once per board with the existing location and tech filters, and groups those jobs using the existing job-type parser. Unknown employment types stay unknown. Candidates with truncated or failed verification cannot be promoted. Each completed receipt records board identity, status, counts, wire attempts and wall duration.

The verification runner uses an honest crawler user agent, robots policies, one concurrent request and at most one request start per second per host. Keka and Zoho share their usual two-second minimum gaps within each family. The runner resumes from completed JSON or JSONL receipts and carries forward any recorded 429 deadline. The first 144 receipts used a 30-second wire timeout. The per-board pass used a 12-second timeout and interleaved independent ATS queues. It reused both prior batch receipts and already completed per-board receipts after the queue was reordered. It checks `pgrep -x naukri247-crawl` before and during work and pauses before the 05:30, 13:30 and 21:30 IST slots. The scripts ran inside `~/Crypto_Paper_2/naukri247/app/02b-lite/` with `source ../../env.sh`, `nice -n 19`, a two-CPU affinity and an address-space limit under 2 GB.

The latest starting production line, at **2026-12-04 06:18:20 IST**, reports **2,894 s**, exit code 0 and source `78e766e`. Its companion report lists 333 scheduled boards and 52 Workday failures. The estimates therefore use the latest baseline and also bound promotion against the 02f-b healthy-volume planning case of 6,912 Workday attempts at two seconds each, or **13,824 s**. The resulting headroom against 17,100 s is **3,276 s**. [02f-b volume and pace](02f-workday-politeness.md)

The conservative cold-run estimate takes each board's observed wire attempts plus one extra robots allowance. The time model uses the higher of request pacing and observed board elapsed time with that allowance, adds 10% for extra production work, and sums boards serially. Production queues can overlap. The warm scenario assumes existing robots policy and list checks with no new detail work. The resulting figures are forecasts using the observed public verification receipts.


## Candidate funnel

Each line gives **queued and checked → India-tech witness → promoted**. The archive and source-level numbers can overlap when multiple sources found the same board. [Full source-by-system funnel](../../data/research/02b-lite/funnel.csv) · [All 3,000 outcomes](../../data/research/02b-lite/results.csv) · [Archive coverage](../../data/research/02b-lite/archive-coverage.csv)

- **Keka** 189 → 67 → 67, with 425 India tech postings among promoted boards.
- **Ashby** 793 → 74 → 43, with 359 India tech postings.
- **Greenhouse** 507 → 64 → 16, with 105 India tech postings.
- **Zoho Recruit** 219 → 17 → 8, with 103 India tech postings.
- **Workable** 499 → 18 → 4, with 19 India tech postings.
- **Lever** 1 → 1 → 1, with seven India tech postings.
- **SmartRecruiters** 792 → 0 → 0, all stopped at robots.

Of the 3,000 outcomes, 1,711 had no confirmed witness, 256 returned a fetch or parsing failure, 792 were stopped by robots, and 241 had a confirmed witness. AlphaSense's second Greenhouse token was withheld because AlphaSense India is already seeded. Board identities collapse host and case variants. Company matching compares normalized company names, ATS tokens and registrable domains against existing and newly promoted companies. Shared-host boards use the ATS host and board path as the company key in the seed domain field when an employer domain is unavailable.

The source samples made 49 HTTP attempts including robots and redirect hops. Jobfound made 26, Hirastra 14, and engineerHUB nine. The verifier made **3,625 wire attempts** over about **61 minutes 27 seconds** across its three recorded phases. The final interleaved phase took 39 minutes 48 seconds and reached a peak RSS of 89,268 KiB. The earlier phases ended at checkpointed handoffs. Verification ran after the 05:30 crawl finished and before the 13:30 slot. The verifier logged one HTTP 429-related outcome. The per-host limit stayed at one request start per second, with 0.5 per second across each Keka and Zoho family and any stricter robots delay.

### Discovery by source and system

Each entry gives **discovered → queued → India-tech witness → promoted**. Each source can take credit for the same board, so source counts do not sum to the distinct totals.

- **CC-MAIN-2026-47** Ashby 870 → 589 → 55 → 38. Greenhouse 3230 → 504 → 62 → 14. Keka 146 → 146 → 63 → 63. SmartRecruiters 792 → 643 → 0 → 0. Workable 3725 → 499 → 18 → 4. Zoho Recruit 54 → 54 → 8 → 3.
- **CC-MAIN-2026-43** Ashby 1050 → 623 → 60 → 39. Greenhouse 3018 → 503 → 61 → 13. Keka 65 → 65 → 0 → 0. SmartRecruiters 752 → 603 → 0 → 0. Workable 3656 → 498 → 18 → 4. Zoho Recruit 162 → 162 → 5 → 1.
- **engineerhub.in** Ashby 5 → 5 → 5 → 5. Greenhouse 5 → 5 → 4 → 4. Keka 5 → 5 → 5 → 5. Lever 1 → 1 → 1 → 1. SmartRecruiters 1 → 1 → 0 → 0. Zoho Recruit 3 → 3 → 2 → 2.
- **hirastra.com** Greenhouse 2 → 2 → 2 → 2. SmartRecruiters 2 → 2 → 0 → 0. Zoho Recruit 3 → 3 → 2 → 2.
- **jobfound.org** Ashby 1 → 1 → 1 → 1. Greenhouse 1 → 1 → 0 → 0.
- **interndoor.com** 0 → 0 → 0 → 0 across the supported systems.

### Count-only coverage

Workday contributed **3,689** distinct new tenant-and-site identities. Unsupported hosts contributed **10,604** identities across the patterns checked, including BambooHR 5,240, iCIMS 2,966, Teamtailor 1,035, Recruitee 989, Freshteam 204, Darwinbox 143, SuccessFactors 25, Oracle HCM 1 and Taleo 1. The 95 company-domain leads do not supply a supported board token from the outbound link. These are archive and link observations. [Inventory](../../data/research/02b-lite/inventory.csv)

## Scheduled-run impact

The **05:30, 13:30 and 21:30 IST** slots each get the same 139 additions. That is **139 warm list checks at minimum** or a conservative **479 cold wire attempts** with details and robots allowance. The latter comprises 201 Keka, 156 Greenhouse, 87 Ashby, 24 Zoho Recruit, eight Workable and three Lever requests.

The serial runtime allowance is **3,275 s (54 min 35 s)**. The latest measured baseline plus that allowance is **1 h 42 min 49 s**. The historical Workday-volume case plus the allowance is **4 h 44 min 59 s**. The latter determines the promotion limit. The 10% overhead reserve is already included in the added-time model. The first scheduled run with these seeds will measure the actual duration and request volume. [Promoted seed rows](../../data/seed_boards.csv)

**101 confirmed boards were held for the original runtime budget.** They comprise 47 Greenhouse, 31 Ashby, 14 Workable and nine Zoho Recruit boards. The 02f-c follow-up promoted them under D-090 with Workday paused, using the original case-preserving candidate rows. [02f-c promotion evidence](02f-c-curl-workday.md#02b-lite-promotion-evidence) · [Outcome ledger](../../data/research/02b-lite/results.csv)

<details>
<summary>Board identities held for the scheduled runtime budget</summary>

- **Ashby** `adaption`, `airbound`, `alan`, `allwyn-corp`, `altimate`, `anagram`, `anyone-ai`, `aspora`, `atlys`, `atob`, `augrade`, `ava-labs`, `cardboard`, `certifyos`, `ciroos`, `claritypay`, `clipboard`, `collinear-ai`, `composio`, `cube`, `cyberhaven`, `ddn`, `diagrid`, `ema`, `span`, `supabase`, `tekion`, `tempo-xyz`, `uipath`, `whitecircle`, `zapier`.
- **Greenhouse** `addepar1`, `agency`, `agoda`, `aidashinc`, `airtrunk`, `alpaca`, `alphagrepsecurities`, `anaplan`, `apexcompanies`, `apexit`, `appdirect`, `appian`, `arcesiumllc`, `arenaclub`, `armorcode`, `ashfieldadvisory`, `asteralabs`, `atariinc`, `aurosglobal`, `avathon`, `axicorpfinancialservicesptyltd`, `b12`, `backblaze`, `banyansoftware`, `baublebar`, `bitgo`, `blackduck`, `blinkhealth`, `bloomreach`, `bottomlinetechnologies`, `brave`, `bridgewater89`, `britive`, `bugcrowd`, `bybit`, `canopytax`, `capco`, `catawiki`, `celonis`, `chainguard`, `charlesriverassociates`, `clearstreet`, `clearviewhealthcarepartners`, `coherehealth`, `commvault`, `conga`, `connectwise`.
- **Workable** `ajaia`, `arcsen`, `autofleet`, `avomind`, `awesomemotive`, `blackstone-eit-2`, `bystadium`, `capgemini-insurance`, `careers-at-sleek`, `caxton`, `centralapp`, `civica-uk-ltd-1`, `codeninjapk`, `commercial-lending`.
- **Zoho Recruit** `careme.zohorecruit.in/careers`, `cheq.zohorecruit.in/careers`, `fci-ccm.zohorecruit.in/careers`, `ganitinc.zohorecruit.in/careers`, `gladowl.zohorecruit.in/careers`, `incubyte-incubyte.zohorecruit.in/careers`, `klodev.zohorecruit.in/careers`, `prodevans.zohorecruit.in/careers`, `vigaet.zohorecruit.in/careers`.


</details>

## Reproduction and checks

The following commands are relative to the task directory on Mudit's server or to its `crawler/` subdirectory. The live workflow copied files with `rsync` to this directory and sourced the server's existing `env.sh`. Its discovery and verification processes used `nice -n 19 taskset -c 0,1` and an address-space limit of 1,900,000 KiB.

- Built both `./cmd/naukri247` and `./cmd/naukri247-discover` there with `go build -p 2`. The first remote test pass covered the parser fixtures and the existing witness test. Later tests ran in GitHub Actions.
- Used `bash crawler/tools/coverage-02b-index.sh` for CDX pagination and `python3.12 -B crawler/tools/coverage-02b-zipnum.py CC-MAIN-2026-47 CC-MAIN-2026-43` with the publisher's downloaded lookup tables for incomplete patterns.
- Used the discovery command `harvest sources.csv SOURCE OUTPUT` for the three permitted link samples. The inventory command was `inventory seed_boards.csv run02b/index run02b/links run02b/final 3000 run02b/stage1/candidates.csv`.
- Used `python3.12 -B crawler/tools/coverage-02b-verify.py run02b/final/candidates.csv` for the complete queue. It invokes `seeds verify --count-tech` and resumes from `run02b/receipts/`.
- Used `promote seed_boards.csv run02b/final/candidates.csv run02b/receipts run02b/final 2026-12-04 2894`. A separate audit checked that all 42 archive entries were complete, there were 3,000 distinct receipts, and every promoted row had a positive complete receipt with matching type totals. The prior 336 seed rows were preserved byte for byte. The resulting 475 total rows include the existing three inactive rows.
- Crawler CI passed in 2 min 28 s on the latest crawler/data commit `ed7b1021a44db6c707e06b9d175f09c1730273eb`. The task workflow ran vet, staticcheck, gosec, govulncheck, race tests with the CI PostgreSQL service, classifier and extraction checks, and Linux amd64 and arm64 builds. [Exact-SHA crawler CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47257515064)
