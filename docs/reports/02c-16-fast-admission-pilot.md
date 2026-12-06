# 02c-16 — Fast admission pilot

2026-12-06. Branch `task/02c-16-fast-admission-pilot`. Reader code `e17d4d7`. Pilot prep `d9a7e97`.

## Progress

- Manifest frozen and committed before any live request (`d9a7e97`).
- Resume skip checked locally with a fake binary. No employer request in that check.
- Live run on Mudit's server, 15:50:33–15:57:18 IST, under the shared crawl lock. State `completed`.
- Evidence mirrored to `logs/cursor/2026-12-06/02c-16-evidence/`.

## Result

The sequential first-witness pilot attempted **36** boards in **404 seconds** and recorded **7** earlier receipts without requesting those boards again.

| Measure | Value |
|---|---|
| Wall time | 404 seconds (15:50:33.677–15:57:18.224 IST) |
| Live boards attempted | 36 |
| Attempted boards/hour | 320.8 (36 / 404 s) |
| Live conclusive decisions | 29 |
| Live conclusive decisions/hour | 258.4 (29 / 404 s) |
| HTTP requests | 319 |
| Cached receipts | 7 (6 eligible witnesses, 1 complete empty) |
| Confirmed eligible witnesses | 19 (13 live, 6 cached) |
| Complete empty responses | 16 (15 live, 1 cached) |
| Disallowed access | 1 live |
| Deferred or capped | 7 live |

The 7 cached receipts are not in the boards/hour figures. Adding them to the 29 live conclusive decisions produces 36 conclusive rows over the same 404 seconds, which is the same 320.8/hour number as the attempt rate only because seven live checks were inconclusive. That combined figure is not a request rate.

One board was in flight at a time (`--workers 1`), so this is the rate of the checkpointed pilot, not the default eight-worker verify command. The median gap from one board start to the next was 2.2 seconds. Three boards used most of the clock: CVS Health Phenom 200 seconds, Workday `2020companies` 71 seconds, and Workday `aliaxis` 35 seconds.

## Sample

43 sample rows, at most four per hiring system, from the 15,749-row registry and the 02c-13-b roster. Nineteen access and terms holds are in the manifest with `sample_member=no` and were not requested. GlobalFoundries stays off the sample: the 02f-e PCSX list returned 404 and the row remains `hold_unverified_list`.

| System | Sample | Live | Cached | Stronger | Weaker | Unknown | Why fewer than four |
|---|---:|---:|---:|---:|---:|---:|---|
| Greenhouse | 4 | 4 | 0 | 2 | 2 | 0 | |
| Lever | 4 | 4 | 0 | 2 | 2 | 0 | |
| Ashby | 4 | 4 | 0 | 0 | 0 | 4 | Archive rows have no India-evidence split |
| Workable | 4 | 4 | 0 | 0 | 0 | 4 | Archive rows have no India-evidence split |
| Workday | 4 | 4 | 0 | 2 | 2 | 0 | |
| Keka | 3 | 3 | 0 | 3 | 0 | 0 | Only three unchecked boards outside the other eligibility batch |
| Freshteam | 4 | 4 | 0 | 0 | 0 | 4 | Incomplete rows have no India-evidence split |
| Zoho Recruit | 4 | 4 | 0 | 0 | 4 | 0 | Unchecked rows are prior timeouts with `none_observed` |
| Eightfold | 2 | 0 | 2 | 2 | 0 | 0 | Remaining rows are terms holds or the unverified GlobalFoundries route |
| Phenom | 2 | 1 | 1 | 1 | 1 | 0 | Other named rows are already on the seed |
| Recruitee | 4 | 2 | 2 | 3 | 1 | 0 | |
| Teamtailor | 4 | 2 | 2 | 2 | 2 | 0 | |

Keka `theomdata` and the other seven 02c-10-d batch-1 identities were left out so this pilot would not request them. Seeded boards were not requested again. The four 02c-9 feeds (Tether, Framestore, Tinubu, Fabric Group) and the Eightfold and Adobe listing receipts were carried forward.

Official routes only: Greenhouse, Lever, and Ashby JSON APIs; Workable `apply.workable.com`; Workday CXS; Keka `/careers`; Freshteam `/jobs`; Zoho `/jobs/careers`; Phenom search HTML; Recruitee `/api/offers.xml`; Teamtailor `jobs.rss`. The Ashby 401 below was the API's own response, not a second route.

## Outcomes by hiring system

| System | Eligible witness | Complete empty | Disallowed | Deferred or capped | Requests |
|---|---:|---:|---:|---:|---:|
| Greenhouse | 2 live | 2 live | 0 | 0 | 7 |
| Lever | 4 live | 0 | 0 | 0 | 5 |
| Ashby | 0 | 4 live | 0 | 0 | 5 |
| Workable | 1 live | 3 live | 0 | 0 | 5 |
| Workday | 2 live | 2 live | 0 | 0 | 68 |
| Keka | 3 live | 0 | 0 | 0 | 6 |
| Freshteam | 0 | 0 | 0 | 4 inconclusive | 8 |
| Zoho Recruit | 0 | 4 live | 0 | 0 | 8 |
| Eightfold | 2 cached | 0 | 0 | 0 | 0 |
| Phenom | 1 cached | 0 | 0 | 1 capped | 200 |
| Recruitee | 2 cached | 0 | 0 | 2 inconclusive | 4 |
| Teamtailor | 1 live + 1 cached | 1 cached | 1 live | 0 | 3 |
| **Total** | **19** | **16** | **1** | **7** | **319** |

Live witnesses have `Tech=1`. Project44's Greenhouse list contained 5 India-located rows; the witness check stopped at the first India tech role. `--count-tech` was not used. Request totals come from `--http-report`, including robots.

Conclusive live checks are the 13 live witnesses, 15 live empty responses, and 1 robots refusal. The other 7 live checks are not conclusive:

- Freshteam `1on1english`, `7peakssoftware-hr`, `a1fed`, and `abwaab` each returned HTTP 200 and `missing Freshteam list envelope`. Same incomplete shape the registry already had.
- Recruitee `adalvo` and `11bitstudios` each returned HTTP 200 and `recruitee response is not an offers document`.
- Phenom `jobs.cvshealth.com` fetched 200 HTTP responses and stopped at the page cap with no India tech witness (`capped_without_india_tech_witness`). That one board is 200 of the 319 requests and about 200 of the 404 seconds.

Teamtailor `123pousse` is the disallowed check: HTTP 301, then `robots_unavailable`. No 403, 429, or challenge appeared. One Ashby call to `api.ashbyhq.com` for `flux` returned 401 beside a 200; the board decision stayed complete empty, and the pilot did not treat that 401 as a block.

Workday's two India site ids (`aliaxis_indiaashirvad1`, `breadfinancial_india`) were eligible witnesses. The two archive boards without an India token were complete empty. Lever's two prior timeouts, Paytm and Paytm Payments, were eligible witnesses on this pass. All four Zoho prior-timeout boards were complete empty in two requests each.

## How it ran

Server directory `~/Crypto_Paper_2/naukri247/app/02c-16-fast-admission-pilot/`. The 13:30 crawl had finished at 15:10 IST (`challenged=0`). The shared `run/crawl.lock` was free. The runner took that lock with `flock` and released it at exit. Next scheduled crawl was 21:30 IST, so the run ended well outside the 15-minute buffer. The 25-minute cap was not reached.

Isolated binary `bin/naukri247-02c-16`, SHA-256 `383fea56c61040ba176a4ce068d25106b5c38763473efb3dd2311e9304752525`. `git diff e17d4d7 -- crawler` excluding `crawler/tools` is empty. The command for each live board was `seeds verify` with `--checkpoint`, `--report`, `--http-report`, and `--workers 1`, and without `--count-tech`. Inputs were checked against `02c-16-pilot-inputs.sha256` before the run. Checkpoint and attempts logs are append-only. Status is `run/status.json`.

Limits on the child: `nice -n 19`, `taskset -c 0,1`, `GOMAXPROCS=2`, `GOMEMLIMIT=768MiB`, `HOST_CONCURRENCY=2`, `HOST_RPS=1`, `WORKDAY_PAGE_CAP=100`. The production env file supplied the existing Web Bot Auth key inside the binary. `DATABASE_URL` and the healthchecks URL were set to unused placeholders so that file could not point this process at the production database or ping. `seeds verify` does not open the database. No seed edit, migration, enrollment, or schedule change.

Resume behaviour, checked before the live run and not repeated against employers: a finished checkpoint key is skipped, a start line with no finish line is recorded as `interrupted` and is not requested again, and a cached receipt is written once. The live attempts file has 36 start lines, one per live board.

Zoho batch directories are nested (`.../batches/28-zohorecruit-*/careers/`) because that canonical key contains a slash. Their HTTP reports are there and account for 8 of the 319 requests. The other 311 are in the top-level batch `http.json` files.

## Evidence

- Manifest: `docs/reports/02c-16-pilot-manifest.csv`
- Live seed: `docs/reports/02c-16-pilot-seed.csv`
- Input hashes: `docs/reports/02c-16-pilot-inputs.sha256`
- Server run: `~/Crypto_Paper_2/naukri247/app/02c-16-fast-admission-pilot/run/` (`status.json`, `summary.json`, `checkpoint.jsonl`, `attempts.jsonl`, `batches/`)
- Local mirror: `../logs/cursor/2026-12-06/02c-16-evidence/`

## What this does not decide

These 43 rows are not enrolled. Empty, capped, and unreadable results are not promotions. The 258 live conclusive decisions/hour figure is one sequential off-slot sample of 36 boards, dominated by a single capped Phenom board and two slower Workday boards. It is not a forecast for the 15,749-row registry, for eight verify workers, or for a sweep that includes the held Eightfold routes.
