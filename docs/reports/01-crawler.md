# 01 — crawler

## Progress (2026-11-03, bar met, repeat crawl updated 0 rows)

Commit `3de4820`. Binary sha256 `65e60e51f8088c2eb673ad0908430030b93387dd75ede2206438a540204a7e6c`. CI for that commit is green ([41566502911](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41566502911)). The labelled file scores precision 100%, recall 99.3%, domain 99.3%, sub-domain micro-F1 0.953. Reclassify took open jobs from 4,502 to 3,412 (deleted 1,090). The timed pair is `out/crawl8.txt` then `out/crawl9.txt`: the second crawl, same binary, default concurrency, wrote `new=0 updated=0 expired=0`.

Details are in the next section. The sections under "Numbers" are the earlier 2026-11-02 crawls and the morning decisions file.

## Classifier and the 2026-11-03 pair

The hand-labelled file is `crawler/internal/filter/testdata/labeled_titles.csv` (240 India postings). `TestLabeledBenchmark` scores it and fails under the taxonomy bar. CI runs that test again with `-v` so the score line is in the log. On commit `3a1b203` the line was:

`benchmark precision=1.000 recall=0.993 domain=0.993 subdomain_f1=0.953 keep_tp=133 keep_fp=0 keep_fn=1 sub_tp=163 sub_fp=5 sub_fn=11`

The readme's baseline on the previous classifier was precision 94.2%, recall 84.3%, domain 99.1%, sub-domain micro-F1 0.52. The bar is 95%, 95%, 95%, and 0.90. The one missed keep is a BizOps title whose 800-character excerpt is only the company introduction. Domain accuracy here counts every gold keep, including that miss. The 14 label mismatches that remain are a missing second family (the excerpt did not have two signals) or a general tag the taxonomy keeps, such as `software_general` on a principal engineer. No title was special-cased to this file.

Greenhouse bodies are unescaped and turned into plain text before the section split, so a requirements heading inside the company introduction is visible. A systems, application, ERP, SAP, or Workday title is a keep even when the title also says finance or HR.

### Reclassify

`naukri247 reclassify` ran on the stored descriptions before the timed pair. Label counts are occurrences, so a job with two sub-domains is counted twice.

| | |
|---|---|
| jobs_before / jobs_after | 4,502 / 3,412 |
| deleted | 1,090 |
| unsure | 1.4% → 0.5% |
| wall clock | 6m47s |
| CPU | 40.41s user + 0.56s system |
| peak RSS | 57,896 kB |

The table had 4,502 open rows when this started. That is the count after the morning decisions crawl, not the 6,446 left on 2026-11-02.

Biggest sub-domain moves: `software_general` 1,903 → 874, `devops_cloud` 1,055 → 659, `backend` 579 → 395, `ai_ml` 381 → 473, `it_systems` 363 → 426, `frontend` 205 → 102, `hardware_general` 100 → 18, `board_hardware` 19 → 57, `analog_mixed_signal` 32 → 77. Full before/after lists are in `~/Crypto_Paper_2/naukri247/out/reclassify.txt`.

Two later passes touched the same rows before the timed pair, and both were stopped. The first repeat crawl classified the title alone when the list had no JD, and rewrote stored labels. The second wrote the list's shorter location and requisition over the detail fetch, so every Workday job looked updated. `reuseStoredBody` keeps the detail's labels, pay, experience, location, requisition, and apply link when the description is not fetched again. A restore reclassify after the first stop changed no job count (`jobs_before=3491 jobs_after=3491 deleted=0`, 1m45s) and put the thinned labels back.

### Timed pair

Same binary, default concurrency. `crawler.env` does not set `GLOBAL_CONCURRENCY`, `HOST_CONCURRENCY`, `HOST_RPS`, or `HTTP_TIMEOUT_SECONDS`, so the process used 16 global, 2 per host, 2 requests/second per host, and a 60s HTTP timeout. `nice -n 19`. The first command passed `--decisions` and did not send `If-None-Match`. The second command did not.

| | Decisions crawl (`crawl8`) | Repeat (`crawl9`) |
|---|---|---|
| Boards ok / 304 / failed | 110 / 0 / 1 | 44 / 67 / 0 |
| Truncated | 0 | 0 |
| Postings seen / kept | 15,006 / 3,700 | 7,140 / 2,854 |
| Jobs new / updated / expired | 1 / 254 / 0 | 0 / 0 / 0 |
| Decisions rows | 7,390 | 0 (flag not set) |
| Bytes | 29,988,710 | 11,780,542 |
| Crawler duration | 13m38s | 6m29s |
| Wall clock | 14:37 | 7:32 |
| CPU (user + system) | 116.2s (113.04 + 3.13), 13% | 36.5s (35.22 + 1.29), 8% |
| Peak RSS | 89,056 kB | 49,388 kB |
| empty_jd_attachment | 0 | 0 |

`decisions.csv` has 7,390 India rows: 3,700 kept, 3,690 dropped. Stage: title 4,492, jd 2,646, department 252. The one failed board on the first run was `lever/zeta status=error` (the log line has no further reason). The repeat sent its stored ETag and got 304.

After the repeat, `stats` reported `open_jobs=3494 failing_boards=0 db_bytes=43128511 avg_job_bytes=3114.7 dup_url=0 dup_req=0`. By platform: Workday 2,845, Greenhouse 522, Ashby 64, Lever 63. The stopped crawl before this pair had expired one row; crawl8's one new job brought the open count back to 3,494, and crawl9 did not change it.

The 254 updates on the decisions crawl are the live pages being written back onto rows whose stored text or location had drifted (including rows the stopped crawl had rewritten). The repeat then changed nothing.

### Where the time goes

Almost all of the wall clock is waiting on HTTP. The decisions crawl used 116 seconds of CPU in 14.6 minutes. The repeat used 37 seconds in 7.5 minutes.

Requests on the decisions crawl: 6,215. Workday 5,182, Greenhouse 1,013, Ashby 12, Lever 8. Workday has no ETag, and that run also fetched each kept or still-ambiguous description. The repeat did not fetch descriptions again: Workday 2,364 requests (list pages only), Greenhouse 72, Lever 14, Ashby 11. Of the 67 not-modified boards, Ashby was 6/6, Lever 7/7, Greenhouse 54/55. `greenhouse/coinbase` answered 200 and still updated 0 rows. Workday was 43/43 fetched.

A board's `duration_ms` includes time waiting for a free slot under the global cap of 16, so the sum (20,149,790 ms, about 5.6 hours) is not the wall clock (14.6 minutes). Median board clock on the decisions crawl: Workday 187s, Greenhouse 150s, Lever 49s, Ashby 14s. The long clocks are boards that started early and sat behind the cap, and boards with hundreds of requests (Amgen 667, Citi 611, Hitachi 478, Greenhouse Okta 101). On the repeat the medians fell to Workday 47s, Greenhouse 16s, Lever 13s, Ashby 12s, and every Greenhouse board made at most a couple of requests.

Per-board clock and request count after the decisions crawl, longest first. Seconds are rounded. The same figures are in `out/stats8.txt`.

| Board | Seconds | Requests |
|---|---|---|
| workday/amgen | 641 | 667 |
| greenhouse/canonical | 625 | 81 |
| greenhouse/databricks | 623 | 81 |
| greenhouse/okta | 593 | 101 |
| workday/citi | 571 | 611 |
| greenhouse/zscaler | 504 | 68 |
| greenhouse/mongodb | 489 | 61 |
| greenhouse/inmobi | 484 | 50 |
| workday/hitachi | 472 | 478 |
| greenhouse/purestorage | 459 | 59 |
| greenhouse/alphasenseindia | 402 | 30 |
| greenhouse/gitlab | 401 | 28 |
| greenhouse/glance | 400 | 27 |
| workday/cisco | 397 | 249 |
| workday/cvshealth | 379 | 172 |
| workday/gevernova | 357 | 238 |
| workday/gehc | 353 | 142 |
| greenhouse/pubmatic | 346 | 29 |
| greenhouse/stripe | 336 | 37 |
| workday/amat | 333 | 119 |
| greenhouse/sigmoid | 331 | 37 |
| greenhouse/rubrik | 330 | 28 |
| workday/hpe | 321 | 331 |
| workday/analogdevices | 318 | 93 |
| greenhouse/fivetran | 311 | 21 |
| greenhouse/hackerrank | 302 | 21 |
| greenhouse/zenoti | 291 | 26 |
| workday/intel | 282 | 100 |
| workday/micron | 267 | 294 |
| greenhouse/druva | 261 | 20 |
| workday/mastercard | 238 | 211 |
| workday/nvidia | 233 | 189 |
| workday/asml | 221 | 94 |
| workday/medtronic | 220 | 87 |
| workday/mmc | 218 | 58 |
| workday/novartis | 215 | 70 |
| workday/motorolasolutions | 210 | 45 |
| workday/adobe | 193 | 31 |
| workday/globalfoundries | 188 | 69 |
| workday/broadcom | 187 | 63 |
| workday/hp | 182 | 64 |
| greenhouse/doordashindia | 178 | 12 |
| greenhouse/coinbase | 176 | 12 |
| greenhouse/elastic | 172 | 11 |
| greenhouse/lyft | 169 | 11 |
| workday/capitalone | 166 | 22 |
| greenhouse/airbnb | 163 | 11 |
| workday/kla | 162 | 46 |
| greenhouse/sofi | 160 | 12 |
| greenhouse/razorpaysoftwareprivatelimited | 153 | 11 |
| greenhouse/cleoindia | 152 | 10 |
| greenhouse/twilio | 151 | 12 |
| greenhouse/pay2dc | 150 | 10 |
| workday/thermofisher | 147 | 229 |
| greenhouse/cloudsek | 139 | 9 |
| workday/stryker | 138 | 73 |
| workday/blackrock | 133 | 25 |
| workday/shell | 129 | 13 |
| workday/trimble | 127 | 14 |
| workday/unisys | 125 | 82 |
| workday/workday | 119 | 23 |
| workday/onehealthineers | 117 | 4 |
| greenhouse/azuritypharmaceuticalsindia | 113 | 8 |
| greenhouse/observeai | 112 | 7 |
| workday/paypal | 106 | 18 |
| workday/pfizer | 106 | 16 |
| workday/rockwellautomation | 101 | 35 |
| greenhouse/blenheimchalcotindia | 100 | 7 |
| workday/salesforce | 100 | 30 |
| workday/browserstack | 99 | 19 |
| greenhouse/groww | 98 | 6 |
| greenhouse/slice | 93 | 6 |
| lever/zeta | 93 | 1 |
| workday/astrazeneca | 86 | 18 |
| greenhouse/jfrog | 80 | 5 |
| greenhouse/anthropic | 76 | 5 |
| lever/Sprinto | 72 | 1 |
| greenhouse/bswiftindia | 72 | 5 |
| lever/meesho | 65 | 1 |
| greenhouse/india | 57 | 4 |
| workday/flsmidth | 53 | 7 |
| workday/iqvia | 50 | 25 |
| lever/pocketfm | 50 | 1 |
| greenhouse/mixpanel | 48 | 3 |
| lever/netomi | 44 | 1 |
| greenhouse/figma | 42 | 3 |
| greenhouse/bluevineindia | 41 | 4 |
| lever/mindtickle | 36 | 1 |
| greenhouse/grafanalabs | 35 | 2 |
| greenhouse/thoughtworks | 33 | 2 |
| greenhouse/pippintitleindia | 33 | 2 |
| greenhouse/formaaiinc3 | 33 | 2 |
| greenhouse/newrelic | 33 | 2 |
| greenhouse/planetscale | 32 | 2 |
| greenhouse/launchdarkly | 32 | 2 |
| greenhouse/datadog | 31 | 2 |
| greenhouse/hudlindia | 31 | 2 |
| workday/boeing | 30 | 5 |
| greenhouse/cockroachlabs | 27 | 2 |
| workday/autodesk | 27 | 3 |
| lever/cred | 23 | 2 |
| greenhouse/vercel | 17 | 1 |
| greenhouse/pinterest | 17 | 1 |
| greenhouse/fastly | 16 | 1 |
| greenhouse/klaviyo | 16 | 1 |
| ashby/sarvam | 16 | 2 |
| ashby/Meraki-Labs | 15 | 2 |
| ashby/kaigentic | 14 | 2 |
| ashby/avoca | 13 | 2 |
| ashby/aiprise | 13 | 2 |
| ashby/atlan | 10 | 2 |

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

That morning file was written before the labelled benchmark existed. The scores for `labeled_titles.csv` are in the progress section above.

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

### 2026-11-03 commands

On the laptop, from the repo: `gofmt` on the touched Go files, `go vet` on those packages, and `go test -count=1` of `./internal/filter`, `./internal/jd`, `./internal/htmltext`, `./internal/platform/greenhouse`, and the crawl tests named `TestStoredLabelsSurviveWithoutDetail`, `TestKnownJobTypeIsKept`, `TestDetailOnlyForNewFiltered`, `TestDetailDepartmentReclassifies`, and `TestWorkdayUnknownTypeReadsDetail`. The Postgres suite was not run on the laptop. CI ran it: [41552223587](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41552223587), [41560979571](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41560979571), [41566502911](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41566502911).

On Mudit's server, after `source ~/Crypto_Paper_2/naukri247/env.sh` and `export NAUKRI247_ENV_FILE=$N247_HOME/config/crawler.env`. The binary was built with `scripts/mudit_run.sh build`. No `GLOBAL_CONCURRENCY` override.

```bash
/usr/bin/time -v -o "$N247_HOME/out/reclassify.time" \
  nice -n 19 "$N247_HOME/bin/naukri247" reclassify \
  > "$N247_HOME/out/reclassify.txt" 2>&1
```

Two later crawls were stopped before they finished (`out/crawl4.txt`, `out/crawl5.txt`, `out/crawl6.txt`, `out/crawl7.txt`). They used earlier binaries of the same day and are not the pair below. The pair used sha256 `65e60e51f8088c2eb673ad0908430030b93387dd75ede2206438a540204a7e6c`.

```bash
/usr/bin/time -v -o "$N247_HOME/out/crawl8.time" \
  nice -n 19 "$N247_HOME/bin/naukri247" crawl \
  --seed "$N247_HOME/app/data/seed_boards.csv" \
  --decisions "$N247_HOME/out/decisions.csv" \
  > "$N247_HOME/out/crawl8.txt" 2>&1

nice -n 19 "$N247_HOME/bin/naukri247" stats > "$N247_HOME/out/stats8.txt"

/usr/bin/time -v -o "$N247_HOME/out/crawl9.time" \
  nice -n 19 "$N247_HOME/bin/naukri247" crawl \
  --seed "$N247_HOME/app/data/seed_boards.csv" \
  > "$N247_HOME/out/crawl9.txt" 2>&1

nice -n 19 "$N247_HOME/bin/naukri247" stats > "$N247_HOME/out/stats9.txt"
```

## Requirement state

| ID | State |
|---|---|
| CR-1–CR-5, CR-7–CR-12, CR-14 | Done. The 2026-11-03 pair used commit `3de4820`. The repeat updated 0 rows. |
| CR-6 | Done on the 240-row file: precision 100%, recall 99.3%, domain 99.3%, sub-domain micro-F1 0.953. |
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
- The labelled file's one missed keep is a BizOps title whose excerpt is only the company introduction. A fresh sample can still miss a family the excerpt does not repeat twice.
- `empty_jd_attachment` was 0 on the 2026-11-03 crawl. The count only covers India postings whose text this run read. A clear title drop does not fetch a missing description.
