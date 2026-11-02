# 01 — crawler

## Progress (2026-11-02, after the audit)

`origin/main` is merged (robots.txt per RFC 9309, SmartRecruiters skipped, India-first seed list). The checkpoint at `4cd5048` still stands: CI run [41427924820](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41427924820) was green, and no crawl has been written to Azure.

Fixes in progress before the live runs:

1. Replace the US new-grad candidate list with an India-first list (Indian product companies, unicorns, funded startups, and GCC Workday boards) and commit only the boards that verify with an India job. The old verify kept 77 (35 Greenhouse, 1 Lever, 41 Workday, no Ashby).
2. robots.txt status codes now follow RFC 9309: 2xx obeys the file, 3xx follows up to 5 redirects, 4xx other than 429 means no rules (Ashby's API 401 is allowed), 429 backs off and skips the host, 5xx or a timeout skips the host. Crawl-delay is honoured. SmartRecruiters still disallows everyone, so those boards stay skipped.
3. Workday applies an India location facet when the tenant offers one, including a long city list, and the crawl summary counts truncated boards.
4. `migrate` against Azure with the crawler login, then the full crawl and a second crawl, are not done yet.

`data/seed_boards.csv` is still the old candidate list. The crawl waits until that file is the verified India-first list.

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
- Hitting a page cap marks the board truncated and does not delete jobs. A Retry-After over 120 seconds skips the board. A 403 on a job API stops that board.
- robots.txt follows RFC 9309. A 4xx other than 429 means no rules, so Ashby's API 401 does not block Ashby. 429 backs off and skips that host for the run. 5xx or a timeout skips the host for the run. Crawl-delay is honoured (Lever asks for 1 second).
- SmartRecruiters `robots.txt` is `User-agent: *` / `Disallow: /` (LinkedInBot is allowed). Those boards are skipped, not worked around. The earlier Ashby skip was the old reading of a 401, which RFC 9309 does not treat as a ban.
- Descriptions are gzip bytes in `jobs.jobs.description`. The skill list is a short v0 dictionary. `jobs.job_search` is included.
- "Engineering Manager" is kept as software. "Sales Engineer" is dropped.
