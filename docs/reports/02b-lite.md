# 02b-lite company coverage

2026-12-04 · `task/02b-lite-more-companies` · base `78e766e` · D-067

## Progress

- The source register was recorded before harvesting. Discovery resumed from completed Common Crawl pages under `run02b/`.
- Discovery covered all 42 archive-and-host combinations and selected 3,000 of 11,934 new supported board identities. The verification resumed at 07:55 IST with 144 prior receipts from `run02b/receipts/`. The active pass writes each board to `run02b/receipts/progress.jsonl`. The active queue was subsequently interleaved by ATS to overlap waits on independent hosts. Seed promotion and the final receipts are pending.
- The code passed crawler CI on `01b857562ec34cf610c673cf9a534fa734df6707`. [Crawler CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47251382437)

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

The verification runner uses an honest crawler user agent, robots policies, one concurrent request and at most one request start per second per host. Keka and Zoho share their usual two-second minimum gaps within each family. The runner resumes from completed JSON or JSONL receipts and carries forward any recorded 429 deadline. The first batches used a 30-second wire timeout. The resumed pass used a 12-second timeout and checkpointed each completed board. It checks `pgrep -x naukri247-crawl` before and during work and pauses before the 05:30, 13:30 and 21:30 IST slots. The scripts ran inside `~/Crypto_Paper_2/naukri247/app/02b-lite/` with `source ../../env.sh`, `nice -n 19`, a two-CPU affinity and an address-space limit under 2 GB.

The latest starting production line, at **2026-12-04 06:18:20 IST**, reports **2,894 s**, exit code 0 and source `78e766e`. Its companion report lists 333 scheduled boards and 52 Workday failures. The estimates therefore use the latest baseline and also bound promotion against the 02f-b healthy-volume planning case of 6,912 Workday attempts at two seconds each, or **13,824 s**. The resulting headroom against 17,100 s is **3,276 s**. [02f-b volume and pace](02f-workday-politeness.md)

The conservative cold-run estimate takes each board's observed wire attempts plus one extra robots allowance. The time model uses the higher of request pacing and observed board elapsed time with that allowance, adds 10% for extra production work, and sums boards serially. Production queues can overlap. The warm scenario assumes existing robots policy and list checks with no new detail work. The resulting figures are forecasts using the observed public verification receipts.
