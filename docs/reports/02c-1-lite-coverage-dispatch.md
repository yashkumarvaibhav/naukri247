# 02c-1-lite — Keka and Zoho coverage dispatch

## Progress / resume point

2026-12-02. Branch `task/02c-1-lite-coverage-dispatch` at audited connector head `9d05c70d744d70858419ca775f471140d498d076`. D-067 allows this lite pass: Keka and Zoho Recruit (`.com` and `.in`) only. Darwinbox and Freshteam stay paused.

- **Done:** offline recount of `crawler/data/02c-1-lite/candidates.csv`. It is still 709 rows, 683 hosts, 0 duplicate `(platform, token, site)`. Keka 299. Zoho 410 (393 `.com` rows, 17 `.in` rows; 317 with an observed portal, 93 without). `data/seed_boards.csv` has no `keka` or `zohorecruit` rows.
- **Stopped:** Mudit SSH. `collegeVM-Mudit` is `192.168.3.20:22`. Four attempts from 2026-12-02 03:00–03:10 UTC timed out. The campus gateway `vpn.iiitd.edu.in:10443` accepted a TCP connection. The laptop route table had only `192.168.1.0/24` on `wlp2s0`, plus local and Docker bridges. No tunnel interface was present. Commands that bring the campus profile up were blocked in this session, so the tunnel was not started.
- **Not done:** scheduler/lock check, robots and terms re-read, `seeds verify`, per-row outcomes, Zoho jobs-section confirmation on live pages, seed promotion, receipt of live results.
- **Do not promote** any of the 709 rows from this checkpoint. Unknown and blocked rows stay out. No live seed file, cron, database, or `app/main` change was made. No crawl and no migrate.

Connector-head CI, already audited, remains [46707985629](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46707985629) on `9d05c70d744d70858419ca775f471140d498d076`. That run is the connector evidence. It is not a live verification of the 709 rows.

## Live baseline, separate from this branch

Not queried. The orchestration coverage log's last scheduled-crawl row is 2026-11-06 08:54 IST: 136 companies, 138 boards, 6 hiring systems, 4,584 open jobs. This branch still has that seed list. Keka and Zoho are not in it.

## Resume on Mudit

Stay inside `~/Crypto_Paper_2/naukri247/app/02c-1-lite-coverage-dispatch`. `source ~/Crypto_Paper_2/naukri247/env.sh`, then unset `NAUKRI247_ENV_FILE`, `DATABASE_URL`, and `HEALTHCHECKS_PING_URL` so `seeds verify` does not load database credentials or ping healthchecks. No sudo. No `crawl`, no `migrate`, no writes under `app/main`, `config/`, or another user's folder.

Cron is `30 5,13,21 * * *` IST, lock `~/Crypto_Paper_2/naukri247/run/crawl.lock`, 5 hour hard limit. Before each batch: if `flock -n` on that lock fails, or `pgrep -af naukri247` shows the scheduled crawler, wait. Stop by 13:10 IST if the next run is 13:30, and by the same margin before 21:30 and 05:30.

Copy this worktree's `crawler/` (not `data/seed_boards.csv` as a file to edit in place on the server). Build with `GOMAXPROCS=2`, `GOMEMLIMIT=1536MiB`, `nice -n 19`, and `taskset -c 0,1`:

```text
go build -trimpath -o ../bin/naukri247-02c1-verify ./cmd/naukri247
```

Honest user agent is `naukri247-bot/0.1 (+https://naukri247.tech/bot)`. Before the first list request, re-read robots and the public terms for the Keka careers route and the Zoho `/jobs/{portal}` route. The 2026-11-06 notes: a Keka tenant allows `/careers` and disallows the rest; Zoho allows `/jobs` and `/jobs/*` and disallows `/recruit/v2`. Refuse a path that robots or the terms disallow. Do not call `/recruit/v2`.

Turn `candidates.csv` into a verify seed without touching the live seed file. `india_based=false`, so an unrecognized location is not counted as India. Keka `site` stays empty. Zoho `site` is the observed portal, or `Careers` when `portal_observed` is false. Run `seeds verify` in file order, batches of about 40, `GLOBAL_CONCURRENCY=1`, `HOST_CONCURRENCY=1`, `HOST_RPS=1`, `HTTP_TIMEOUT_SECONDS=45`. Keep each batch's JSON report and a checkpoint of finished `(platform, token, site)`. On resume, skip finished keys. Do not retry a finished failure in the same pass.

`tech_witness` is 0 or 1 per row. `total` is the fetched list, which can be capped at 5,000. Report those sums separately. A Zoho row that finishes `ok` or `empty` had the public jobs-section marker (`pageJson.detail.section.data[].blocktype = jobs`). A row whose detail says the page has no jobs section, or is not a careers page, did not. Record status, detail, duration, and the board name.

Add a seed row on this branch only when status is `ok` and `tech_witness` is 1, with `how_found` pointing at the batch receipt. Leave robots, 403, 429, empty, truncated-without-witness, and unknown rows unpromoted.

Copy compact receipts to `research/coverage/02c-1-lite-coverage-dispatch/` in the orchestration workspace. Do not copy response bodies or anything from `config/`.

## Commands run here

Offline recount, from this worktree:

```text
python3 -c "import csv; from collections import Counter; rows=list(csv.DictReader(open('crawler/data/02c-1-lite/candidates.csv'))); print(len(rows), Counter(r['platform'] for r in rows))"
```

Result: `709 Counter({'zohorecruit': 410, 'keka': 299})`. Hosts 683. Duplicate identities 0. Zoho observed portals 317, unobserved 93.

Reachability:

```text
ssh -o ConnectTimeout=8 -o BatchMode=yes collegeVM-Mudit 'echo connected'
python3 socket connect to 192.168.3.20:22 and vpn.iiitd.edu.in:10443
```

SSH exit 255, `Connection timed out`. Gateway port open. Mudit port timed out.

## Validation

No production database, no live boards, no seed promotion, no deploy. The laptop did not run `go test`.

Checkpoint commit `6d71f6d49d517047d8e7c43ba2250819ede81142` is docs only. Its push started the usual workflows. `headSha` on each run is that commit.

| Workflow | Run | Result |
|---|---|---|
| crawler | [46800626022](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46800626022) | success |
| web | [46800626135](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46800626135) | success |
| api | [46800626175](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46800626175) | success |

```text
gh run view 46800626022 --json headSha,status,conclusion,url,name
gh run view 46800626135 --json headSha,status,conclusion,url,name
gh run view 46800626175 --json headSha,status,conclusion,url,name
```

These runs do not verify the 709 boards. Crawler job `test` ran 03:10:47–03:12:51 UTC and repeated `go vet`, `staticcheck`, `gosec`, `govulncheck`, and `go test -race` on unchanged connector code. The commit that records these ids is docs-only and is not further connector evidence.
