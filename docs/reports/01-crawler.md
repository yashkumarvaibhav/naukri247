# 01 — crawler

## Progress (2026-11-03, labelled bar met; Azure reclassify not run yet)

`origin/main` is merged, including the 240-row labelled file. On that file the classifier now scores precision 100%, recall 99.3% (133 kept of 134 gold keeps, 0 false keeps), domain accuracy 99.3%, and sub-domain micro-F1 0.953 (label tp 163, fp 5, fn 11). The bar is 95%, 95%, 95%, and 0.90. The one missed keep is a BizOps title whose excerpt is only the company introduction. CI prints the score line from `go test -count=1 -v -run '^TestLabeledBenchmark$' ./internal/filter`.

Laptop check this session: `go vet` on the touched packages, then `go test -count=1` of `./internal/filter`, `./internal/jd`, `./internal/htmltext`, and `./internal/platform/greenhouse`. The full Postgres suite was not run here.

Reclassify on 2026-11-03, before the live pair: `jobs_before=4502 jobs_after=3412 deleted=1090` (6m47s). A decisions crawl with that binary then finished in 54m21s (`boards_ok=110 boards_failed=1`, `lever/zeta` robots, `kept=3700`, `decisions=7392`). A follow-up crawl was stopped twice. The first time the list response has no JD, so the title was classified again and stored labels were rewritten. The second time the list's shorter location and requisition were written back over the detail fetch. Both stay as stored now (`reuseStoredBody`). The timed pair with one binary is the run after that fix. Replace this note with those timings.

Kept jobs are tagged with `domains[]` and `subdomains[]` from `docs/TAXONOMY.md`. `tech_category` is gone. A title that names a role is decided immediately; a bare title such as Engineer or Analyst is decided from the requirements section of the JD. Department and team are stored. The skill "Go" no longer matches the English word. CI for commit `4a875a1` is green ([41531280840](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41531280840)).

The decisions crawl finished on Mudit's server at 2026-11-03 04:37 IST. Exit 0. Wall clock 1:21:03, crawler duration 1h20m4s, peak RSS 72,216 kB. It did not send `If-None-Match`, so boards that would have been 304 were fetched. Output is `~/Crypto_Paper_2/naukri247/out/crawl3.txt` and `out/crawl3.time`.

`~/Crypto_Paper_2/naukri247/out/decisions.csv` has **7,278 data rows** (7,279 lines with the header). Columns: company, platform, title, department, keep, domains, subdomains, stage, drop_reason, apply_url, requirements. The requirements cell is the requirements section, or the body the classifier read when the posting had no requirements heading, cut at 800 characters. 3,408 rows are kept and 3,870 are dropped. The stage that decided them: title 4,070, jd 2,934, department 274. Postings outside India are not in the file (7,607 of those).

`empty_jd_attachment=0`. No India posting whose text this run actually read was nearly empty and linked a PDF or Word JD.

| | Decisions crawl |
|---|---|
| Binary | commit `4a875a1` |
| Boards ok / 304 / failed | 107 / 0 / 4 |
| Truncated boards | 0 |
| Postings seen / kept | 14,885 / 3,408 |
| Jobs new / updated / expired | 151 / 3,257 / 40 |
| Bytes downloaded | 29,019,108 |

The four failed boards are `lever/meesho`, `lever/cred`, and `lever/zeta` (robots disallowed that fetch; `api.lever.co` itself is allowed) and `workday/rockwellautomation` (HTTP 502). Their postings are missing from the csv.

`crawler/internal/filter/testdata/labeled_titles.csv` is not in the tree yet, so the taxonomy quality bar is not measured.

The numbers below are still the two crawls from 2026-11-02. Azure had **6,446 open jobs** after the second crawl.

Earlier the same day, both live crawls finished. The second crawl added 3,766 new rows and did not create a duplicate group: `dup_url=0`, `dup_req=0`, and `2,680 + 3,766 = 6,446`. No board failed and none was truncated on the second run.

`data/seed_boards.csv` is the verified list: **111 boards** (Greenhouse 55, Workday 43, Lever 7, Ashby 6). SmartRecruiters is not in the list. Its API `robots.txt` is `User-agent: *` / `Disallow: /` (only LinkedInBot is allowed), checked 2026-11-02, so neither crawl contacted `api.smartrecruiters.com`.

CI is green on the verified list ([41437821928](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41437821928)), the duplicate-source fix ([41442549985](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41442549985)), and the nested Workday facet fix ([41444166754](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41444166754), commit `1002b01`). The second crawl used the binary built from that commit.

## Numbers

| | First crawl | Second crawl |
|---|---|---|
| Binary | before the duplicate-id and nested-facet fixes | commit `1002b01` |
| Boards ok / 304 / failed | 87 / 0 / 24 | 56 / 55 / 0 |
| Truncated boards | 5 | 0 |
| Postings seen / kept | 30,272 / 2,985 | 11,573 / 6,027 |
| Jobs new / updated / expired | 2,680 / 305 / 0 | 3,766 / 2,177 / 0 |
| Open jobs after the run | 2,680 | 6,446 |
| Bytes downloaded | 46,961,342 | 20,638,299 |
| Crawler duration | 1h42m28s | 1h47m43s |
| Wall clock (`/usr/bin/time`) | 1:43:26 | 1:48:43 |
| CPU (user + system) | 133.5s (122.59 + 10.88) | 77.0s (68.13 + 8.91) |
| Peak RSS | 108,832 kB (106 MB) | 94,516 kB (92 MB) |
| Database size | 24,860,351 bytes | 41,342,655 bytes |
| Average `pg_column_size` of `jobs.jobs` | 3,160.0 bytes | 3,019.5 bytes |
| Whole database per open job | 9,276 bytes | 6,414 bytes |
| `dup_url` / `dup_req` | 0 / 0 | 0 / 0 |

"Whole database per open job" is `pg_database_size` divided by open jobs, so it includes indexes and the other `jobs` tables. The column-size figure is the average width of a `jobs.jobs` row. Downloaded bytes are the HTTP bodies, not the stored size.

After the second crawl, open jobs by platform: Workday 5,524, Greenhouse 741, Lever 114, Ashby 67.

The 55 not-modified boards were Greenhouse 43, Lever 6, and Ashby 6. The other 12 Greenhouse boards and 1 Lever board answered 200. Workday has no ETag, so all 43 were fetched again. Expired stayed 0 because a listing is removed only after it is missing from two successful crawls.

## Truncated boards

The first crawl, which did not yet walk nested location facets, truncated 5 boards at 2,000 listings: `workday/capitalone`, `workday/cvshealth`, `workday/gevernova`, `workday/micron`, `workday/thermofisher`. NVIDIA and Hitachi also returned `seen=2000` but the API total was not above the pages read, so they were not flagged truncated.

The second crawl truncated **0** boards. Capital One's nested facet (`Bangalore, In`) cut that board from 2,000 listings to 22. NVIDIA's `locationHierarchy1` value `India` cut it from 2,000 to 244. CVS Health, Micron, Thermo Fisher, GE Vernova, and Hitachi also finished under the page cap.

## Robots findings

| Platform | Hosts | Status | Rules | Crawl-delay |
|---|---|---|---|---|
| Greenhouse | `boards-api.greenhouse.io` | 200 | allowed | none |
| Lever | `api.lever.co` | 200 | allowed | 1s, and the crawl waited |
| Ashby | `api.ashbyhq.com` | 401 | no rules, so allowed (RFC 9309) | none |
| Workday | 43 `*.myworkdayjobs.com` hosts | 200 | allowed | none |
| SmartRecruiters | not requested | | `Disallow: /` for every crawler except LinkedIn's | |

Ashby's 401 did not skip those boards. All 6 Ashby boards were fetched on the first crawl and returned 304 on the second. Same status on both runs.

## What was run

On Mudit's server, inside `~/Crypto_Paper_2/naukri247`, after `source ~/Crypto_Paper_2/naukri247/env.sh` and `export NAUKRI247_ENV_FILE=$N247_HOME/config/crawler.env`. The crawler login uses `sslmode=require`. Nothing below prints that URL.

Migrate, before the first crawl:

```bash
nice -n 19 "$N247_HOME/bin/naukri247" migrate
```

It printed `migrated schema jobs`.

Both crawls used `HTTP_TIMEOUT_SECONDS=180`, `GLOBAL_CONCURRENCY=4`, the host caps of 2 parallel and 2 requests/second, and `nice -n 19`. Seed: `$N247_HOME/app/data/seed_boards.csv` (112 lines).

```bash
/usr/bin/time -v -o "$N247_HOME/out/crawl1.time" \
  nice -n 19 "$N247_HOME/bin/naukri247" crawl \
  --seed "$N247_HOME/app/data/seed_boards.csv" \
  > "$N247_HOME/out/crawl1.txt" 2>&1
```

The first crawl's binary was the build from before commits `a25c97e` and `1002b01`. It exited 0. Twenty-three Workday boards then rolled back with `status=error apply` because the same source id was listed twice, and Marsh McLennan returned HTTP 502.

After CI on `1002b01` was green, `scripts/mudit_run.sh build` rebuilt `$N247_HOME/bin/naukri247` and the same command was run again into `out/crawl2.txt` and `out/crawl2.time`. That run exited 0 with no failed boards. `naukri247 stats` was run after each crawl.

The decisions crawl, after CI on `4a875a1` was green, used `scripts/mudit_run.sh build` and then the same `nice` and timeout settings, with `--decisions` and no conditional requests:

```bash
nice -n 19 "$N247_HOME/bin/naukri247" crawl \
  --seed "$N247_HOME/app/data/seed_boards.csv" \
  --decisions "$N247_HOME/out/decisions.csv" \
  > "$N247_HOME/out/crawl3.txt" 2>&1
```

## Requirement state

| ID | State |
|---|---|
| CR-1–CR-5, CR-7–CR-12, CR-14 | Done, except the new classifier has not been through a live crawl yet. |
| CR-6 | Classifier, storage, and the 2026-11-03 decisions file are in. The labelled benchmark and its quality bar are not measured yet. |
| CR-13 | Not this task. Scheduling comes later. |
| DM-1 | Done. The `jobs` schema was migrated with the crawler login. |

### Decisions and assumptions

- HTTP/1.1 only. HTTP/2 connections from Mudit's network stayed open until the client timeout and stalled the host.
- A rate-limit wait longer than `RETRY_AFTER_MAX_SECONDS` (120) fails that request instead of sleeping forever. Crawl-delay from robots.txt is capped at the same value.
- Hitting a page cap marks the board truncated and does not delete jobs. A Retry-After over 120 seconds skips the board. A 403 on a job API stops that board.
- robots.txt follows RFC 9309. A 4xx other than 429 means no rules, so Ashby's API 401 does not block Ashby. 429 backs off and skips that host for the run. 5xx or a timeout skips the host for the run. Crawl-delay is honoured (Lever asks for 1 second).
- A repeated source id in one board response is kept once. Workday does this. The first crawl aborted those boards; the second crawl stored them.
- Nested Workday facets count. A value such as `Bangalore, In` is India because the city is Indian, even when the word India is not written out.
- SmartRecruiters `robots.txt` is `User-agent: *` / `Disallow: /` (LinkedInBot is allowed). Those boards are skipped, not worked around.
- Descriptions are gzip bytes in `jobs.jobs.description`. The skill list is a short v0 dictionary. `jobs.job_search` is included.
- "Engineering Manager" is kept as engineering leadership. "Sales Engineer" is dropped. A bare "Engineer" is not kept from the title alone.

### Open

- An apply error is not written onto `jobs.boards.last_error`, so `failing_boards` stayed 0 during the first crawl even while 24 boards failed. The second crawl left every board ok or not-modified.
- A Workday tenant that does not publish an India country or an Indian city in its facet can still hit the 2,000-listing cap. None did on the second crawl.
- CR-13 (the schedule) is not this task.
- The hand-labelled benchmark is not in the tree yet. The classifier's quality bar waits on that file.
- `empty_jd_attachment` was 0 on the 2026-11-03 crawl. The count only covers India postings whose text this run read. A clear title drop does not fetch a missing description.
