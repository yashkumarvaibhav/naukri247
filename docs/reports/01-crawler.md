# 01 — crawler

## Progress (checkpoint 2026-11-02)

Code is on `task/01-crawler` at `0067761`. GitHub Actions run [41427924820](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41427924820) is green: vet, staticcheck, gosec, govulncheck, `go test -race` on Postgres 18, and linux/amd64 + linux/arm64 builds.

### Done

- Go crawler under `crawler/`: Greenhouse, Lever, Ashby, SmartRecruiters, and Workday connectors; India and tech filters; plain-text descriptions; jobs schema; dedup (same source id, or same company plus requisition id or normalised apply URL); expiry after two successful misses, with a pre-delete hook and a fingerprint; CLI `migrate | crawl | stats | seeds verify`.
- Politeness: user agent `naukri247-bot/0.1 (+https://naukri247.tech/bot)`, robots.txt, at most 2 parallel and 2 requests/second per host, Retry-After on 429/503, stop the board on 403.
- Unit tests for those pieces. Database tests ran in CI, not on the laptop.
- Go 1.27.3 is already in `~/Crypto_Paper_2/naukri247/go/` on Mudit's server. A binary was built at `~/Crypto_Paper_2/naukri247/bin/naukri247`.

### Left (CR-1 to CR-14)

| ID | State |
|---|---|
| CR-1–CR-10, CR-12 | Code and tests are in. No full crawl has been written to Azure yet. |
| CR-11 | Not met. `data/seed_boards.csv` is still the candidate list (779 rows, `how_found=candidate`). The verify run kept 77 boards: 35 Greenhouse, 1 Lever, 41 Workday, no Ashby, no SmartRecruiters. |
| CR-13 | Not this task. Scheduling comes later. |
| CR-14 | Build path works. The timed full crawl, the second crawl, and the size numbers are not done. |
| Report numbers and `docs/TRACEABILITY.md` | Not filled in yet. |

### Mudit's server right now

The seed verify job is **not running**. It had already exited when this checkpoint was made. Nothing was restarted.

- Command: `naukri247 seeds verify --seed data/seed_boards.csv --keep ~/Crypto_Paper_2/naukri247/out/kept.csv`
- Pid file: `~/Crypto_Paper_2/naukri247/out/seed-verify.pid` (pid 700127, process gone)
- Log: `~/Crypto_Paper_2/naukri247/out/seed-verify.txt` (108 lines)
- Last line: `verify ok=77 empty=29 dead=173 robots=500` then `wrote 77 boards`
- Kept file: `~/Crypto_Paper_2/naukri247/out/kept.csv` (78 lines, header plus 77). Not committed.

That run used `WORKDAY_PAGE_CAP=8` and `SR_PAGE_CAP=3`.

### Decisions and assumptions

- HTTP/1.1 only. HTTP/2 connections from Mudit's network stayed open until the client timeout and stalled the host.
- A rate-limit wait longer than `RETRY_AFTER_MAX_SECONDS` (120) fails that request instead of sleeping forever. Crawl-delay from robots.txt is capped at the same value.
- Hitting a page cap marks the board truncated and does not delete jobs. A Retry-After over 120 seconds skips the board. A 403 stops that board. robots.txt 401/5xx skips the host.
- SmartRecruiters `robots.txt` is `User-agent: *` / `Disallow: /` (LinkedInBot is allowed). Those boards were skipped, not worked around.
- Ashby `https://api.ashbyhq.com/robots.txt` returned 401, so those boards were skipped.
- Descriptions are gzip bytes in `jobs.jobs.description`. The skill list is a short v0 dictionary. `jobs.job_search` is included.
- "Engineering Manager" is kept as software. "Sales Engineer" is dropped.
