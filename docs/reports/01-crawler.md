# 01 — crawler

## Progress (2026-11-02, second crawl running)

`origin/main` is merged. CI is green on the verified list ([41437821928](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41437821928)), the duplicate-source fix ([41442549985](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41442549985)), and the nested Workday facet fix ([41444166754](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41444166754), commit `1002b01`).

`data/seed_boards.csv` is the verified list: **111 boards**. Greenhouse 55, Workday 43, Lever 7, Ashby 6. SmartRecruiters is not in the list: its API robots.txt disallows every crawler except LinkedIn's, so neither crawl contacts it.

`naukri247 migrate` with the crawler login printed `migrated schema jobs` before the first crawl.

The first crawl used the binary from before the duplicate-id and nested-facet fixes. It kept 2,985 postings (2,680 new rows, 305 attached to an existing job). Wall time 1h42m28s, CPU 133.5s, peak RSS 106 MB. 23 Workday boards rolled back on a repeated source id (`status=error apply`) and Marsh McLennan returned HTTP 502. Five boards were truncated at 2,000 listings. `dup_url=0` and `dup_req=0`. Database 24,860,351 bytes, average `pg_column_size` 3,160 bytes per job.

The second crawl is running on the rebuilt binary (pid 772397, `nice -n 19`, `HTTP_TIMEOUT_SECONDS=180`, `GLOBAL_CONCURRENCY=4`). Log: `out/crawl2.txt`.

Still to do: wait for the second crawl, compare duplicates and job counts, and fill the final numbers.

### Done

- Go crawler under `crawler/`: Greenhouse, Lever, Ashby, SmartRecruiters, and Workday connectors; India and tech filters; plain-text descriptions; jobs schema; dedup (same source id, or same company plus requisition id or normalised apply URL); expiry after two successful misses, with a pre-delete hook and a fingerprint; CLI `migrate | crawl | stats | seeds verify`.
- Politeness: user agent `naukri247-bot/0.1 (+https://naukri247.tech/bot)`, robots.txt, at most 2 parallel and 2 requests/second per host, Retry-After on 429/503, stop the board on 403.
- Unit tests for those pieces. Database tests ran in CI, not on the laptop.
- Go 1.27.3 is already in `~/Crypto_Paper_2/naukri247/go/` on Mudit's server. A binary was built at `~/Crypto_Paper_2/naukri247/bin/naukri247`.

### Left (CR-1 to CR-14)

| ID | State |
|---|---|
| CR-1–CR-10, CR-12 | Code and tests are in. The first Azure crawl has finished. The second crawl is running. |
| CR-11 | Verified list is in `data/seed_boards.csv`: 111 boards (Greenhouse 55, Workday 43, Lever 7, Ashby 6), each with an India or India-remote job. SmartRecruiters is skipped because its API robots.txt disallows crawlers. |
| CR-13 | Not this task. Scheduling comes later. |
| CR-14 | First timed crawl is done. The second crawl is running. Final size numbers are not written up yet. |
| Report numbers and `docs/TRACEABILITY.md` | Not filled in yet. |

### Mudit's server right now

The second crawl is running (`nice -n 19`, pid 772397) from the binary built after commit `1002b01`. `source ~/Crypto_Paper_2/naukri247/env.sh` was used, and `NAUKRI247_ENV_FILE` points at `config/crawler.env`. The first crawl's log is `out/crawl1.txt`.

### Decisions and assumptions

- HTTP/1.1 only. HTTP/2 connections from Mudit's network stayed open until the client timeout and stalled the host.
- A rate-limit wait longer than `RETRY_AFTER_MAX_SECONDS` (120) fails that request instead of sleeping forever. Crawl-delay from robots.txt is capped at the same value.
- Hitting a page cap marks the board truncated and does not delete jobs. A Retry-After over 120 seconds skips the board. A 403 on a job API stops that board.
- robots.txt follows RFC 9309. A 4xx other than 429 means no rules, so Ashby's API 401 does not block Ashby. 429 backs off and skips that host for the run. 5xx or a timeout skips the host for the run. Crawl-delay is honoured (Lever asks for 1 second).
- SmartRecruiters `robots.txt` is `User-agent: *` / `Disallow: /` (LinkedInBot is allowed). Those boards are skipped, not worked around. The earlier Ashby skip was the old reading of a 401, which RFC 9309 does not treat as a ban.
- Descriptions are gzip bytes in `jobs.jobs.description`. The skill list is a short v0 dictionary. `jobs.job_search` is included.
- "Engineering Manager" is kept as software. "Sales Engineer" is dropped.
