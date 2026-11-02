# 01 — crawler

## Progress (2026-11-02, verified list committed)

`origin/main` is merged. CI on the robots and facet fixes, run [41432036005](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41432036005), is green. No crawl has been written to Azure yet.

`data/seed_boards.csv` is now the verified list: **111 boards** that returned at least one India or India-remote job. Greenhouse 55, Workday 43, Lever 7, Ashby 6. It leads with Indian product companies (Razorpay, Groww, CRED, Meesho, PhonePe is not on a public board we could read, BrowserStack, Zeta, Sprinto, Sarvam, Atlan, and others) and keeps GCC Workday tenants. Most guessed slugs from a public India company list returned 404. SmartRecruiters is not in the list: its API robots.txt disallows every crawler except LinkedIn's.

Still to do, after CI on this commit is green: `migrate` with the crawler login, the full crawl, a second crawl, duplicate check, and the final numbers.

### Done

- Go crawler under `crawler/`: Greenhouse, Lever, Ashby, SmartRecruiters, and Workday connectors; India and tech filters; plain-text descriptions; jobs schema; dedup (same source id, or same company plus requisition id or normalised apply URL); expiry after two successful misses, with a pre-delete hook and a fingerprint; CLI `migrate | crawl | stats | seeds verify`.
- Politeness: user agent `naukri247-bot/0.1 (+https://naukri247.tech/bot)`, robots.txt, at most 2 parallel and 2 requests/second per host, Retry-After on 429/503, stop the board on 403.
- Unit tests for those pieces. Database tests ran in CI, not on the laptop.
- Go 1.27.3 is already in `~/Crypto_Paper_2/naukri247/go/` on Mudit's server. A binary was built at `~/Crypto_Paper_2/naukri247/bin/naukri247`.

### Left (CR-1 to CR-14)

| ID | State |
|---|---|
| CR-1–CR-10, CR-12 | Code and tests are in. No full crawl has been written to Azure yet. |
| CR-11 | Verified list is in `data/seed_boards.csv`: 111 boards (Greenhouse 55, Workday 43, Lever 7, Ashby 6), each with an India or India-remote job. SmartRecruiters is skipped because its API robots.txt disallows crawlers. |
| CR-13 | Not this task. Scheduling comes later. |
| CR-14 | Build path works. The timed full crawl, the second crawl, and the size numbers are not done. |
| Report numbers and `docs/TRACEABILITY.md` | Not filled in yet. |

### Mudit's server right now

Nothing is crawling. The verify runs have exited. The binary at `~/Crypto_Paper_2/naukri247/bin/naukri247` includes the RFC 9309 robots handling and the Workday India facet. `out/kept.csv` was an intermediate file; the committed list is `data/seed_boards.csv`.

### Decisions and assumptions

- HTTP/1.1 only. HTTP/2 connections from Mudit's network stayed open until the client timeout and stalled the host.
- A rate-limit wait longer than `RETRY_AFTER_MAX_SECONDS` (120) fails that request instead of sleeping forever. Crawl-delay from robots.txt is capped at the same value.
- Hitting a page cap marks the board truncated and does not delete jobs. A Retry-After over 120 seconds skips the board. A 403 on a job API stops that board.
- robots.txt follows RFC 9309. A 4xx other than 429 means no rules, so Ashby's API 401 does not block Ashby. 429 backs off and skips that host for the run. 5xx or a timeout skips the host for the run. Crawl-delay is honoured (Lever asks for 1 second).
- SmartRecruiters `robots.txt` is `User-agent: *` / `Disallow: /` (LinkedInBot is allowed). Those boards are skipped, not worked around. The earlier Ashby skip was the old reading of a 401, which RFC 9309 does not treat as a ban.
- Descriptions are gzip bytes in `jobs.jobs.description`. The skill list is a short v0 dictionary. `jobs.job_search` is included.
- "Engineering Manager" is kept as software. "Sales Engineer" is dropped.
