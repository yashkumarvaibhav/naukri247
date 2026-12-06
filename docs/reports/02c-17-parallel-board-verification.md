# 02c-17 — Parallel board verification

2026-12-06. Branch `task/02c-17-parallel-board-verification`. Reader and checkpoint code `1d28d10`. Live binary SHA-256 `e0f1f2646c6fc0eba71e4cd1558770df8d515c9ad2021d08bb66a1e7d2ab26aa`.

## Progress

- Reconciliation, the 240-board manifest, and the restartable checkpoint were committed in `1d28d10` before any live request.
- GitHub Actions crawler task run [47642027725](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47642027725) succeeded for that commit (vet, staticcheck, gosec, govulncheck, test, benchmarks, amd64 and arm64 builds) before the server binary was built.
- The shared crawl lock was held by the release-k fourth-candidate crawl until 16:45 IST. This batch waited and then ran 16:45:21–17:11:27 IST. State `completed`. Both phases exited 0.
- Evidence is mirrored in `docs/reports/02c-17-evidence/`. The server copy remains under `~/Crypto_Paper_2/naukri247/app/02c-17-parallel-board-verification/run/`.

## What this does not decide

Production seed, migrations, enrollment, schedule, and rollout stay separate decisions. No row was added to `data/seed_boards.csv`. The live command was `seeds verify` in first-witness mode, with a placeholder database URL and healthchecks disabled.

## Reconciliation

Canonical identity is `platform:board_id`. The ten-system registry (15,749 rows) and the Recruitee and Teamtailor directory (2,045 rows) give 17,794 identities. No canonical key collided.

| Class | Rows | What happened |
|---|---:|---|
| Live batch | 240 | Requested in this run |
| Queued | 14,221 | Frozen tail in `docs/reports/02c-17-queue.csv` |
| Reused receipt | 2,625 | Earlier conclusive checks, not requested again |
| Carried deferred | 7 | Earlier inconclusive checks, not requested again |
| Excluded settled | 665 | Already on the production seed, or an earlier settled disposition |
| Excluded hold | 18 | Access or terms hold |
| Excluded uncertain | 18 | Vendor or reserved hosts, the GlobalFoundries PCSX miss, and one Teamtailor feed that is not `jobs.rss` |
| Excluded duplicate | 0 | |

The runner manifest carries 51 of those earlier receipts (02c-16, 02c-10-d, and the 02c-9 samples already inside them) so a restart cannot request them. The other historical receipts stay in `docs/reports/02c-17-reconciliation.csv`. Ashby `flux` remains a carried complete-empty receipt. Its 02c-16 detail, a 401 beside a 200, is in that pilot report; this batch did not request it again.

Live seats follow the permitted mix, with Workday capped at 60. Even indexes went to four workers and odd indexes to eight, so the two phases differ by at most one board per platform.

| Platform | Permitted | Live | Four workers | Eight workers | Still queued |
|---|---:|---:|---:|---:|---:|
| Workable | 4,482 | 75 | 38 | 37 | 4,407 |
| Workday | 3,682 | 60 | 30 | 30 | 3,622 |
| Greenhouse | 3,429 | 57 | 29 | 28 | 3,372 |
| Teamtailor | 1,034 | 17 | 9 | 8 | 1,017 |
| Recruitee | 986 | 16 | 8 | 8 | 970 |
| Ashby | 704 | 12 | 6 | 6 | 692 |
| Freshteam | 104 | 2 | 1 | 1 | 102 |
| Zoho Recruit | 39 | 1 | 1 | 0 | 38 |
| Lever | 1 | 0 | 0 | 0 | 1 |
| Keka, Eightfold, Phenom | 0 | 0 | 0 | 0 | 0 |

Lever’s one permitted lead stayed in the queue because its proportional share is below one seat. Keka, Eightfold, and Phenom have no permitted unverified lead left. Ownership text is the registry `evidence_url` or the directory `careers_url` already on file.

Input hashes are in `docs/reports/02c-17-inputs.sha256`. The server checked them before the first request. Manifest SHA-256 `c035265b528e5201a9e699c632f711914abd34a768b3f9b82b3d69f314d0747c`.

## How the live run was bounded

One `seeds verify` process per phase. That process builds one HTTP client and shares it across the board workers, so host RPS, host concurrency, and provider-family pauses apply to the whole phase. Phase one used `--workers 4` (122 boards). Phase two used `--workers 8` (118 boards). The seeds were disjoint subsets of the frozen live seed.

Host limits: `nice -n 19`, CPUs 0 and 1, `GOMAXPROCS=2`, `GOMEMLIMIT=768MiB`, `HOST_CONCURRENCY=2`, `HOST_RPS=1`, `WORKDAY_PAGE_CAP=100`. The shared lock was `$N247_HOME/run/crawl.lock`. Each phase could run 45 minutes. The batch could run 90 minutes and had to stop 15 minutes before the 21:30 IST crawl. Neither cap was reached. The slot buffer was 21:15 IST.

The checkpoint has 771 complete JSON lines: 51 carried receipts, 240 start lines, 240 verify lines, and 240 outcome lines. A restart drops a partial final line and skips a key that already finished or has a start without a finish. This run ended with every live key finished. No line was cut off.

The server’s system Python is 3.8. `crawler/tools/02c17/launch.sh` now runs the in-folder CPython 3.12.13 and exits if that binary is missing. The Go binary does not depend on that script.

## Live result

Clock time 16:45:21.104–17:11:27.419 IST (26 minutes 6 seconds). The two phase walls sum to 1,565.8 seconds. Rates below use that sum and count only boards this run requested. The 51 carried receipts are listed apart from the hourly rates.

| Measure | Four workers | Eight workers | Both phases |
|---|---:|---:|---:|
| Boards attempted | 122 | 118 | 240 |
| Wall seconds | 923.0 | 642.8 | 1,565.8 |
| Attempted boards/hour | 475.8 | 660.9 | 551.8 |
| Conclusive decisions | 111 | 109 | 220 |
| Conclusive decisions/hour | 432.9 | 610.5 | 505.8 |
| HTTP requests | 537 | 396 | 933 |
| Requests/hour | 2,094 | 2,218 | 2,146 |
| Deferred | 11 | 9 | 20 |
| Exit code | 0 | 0 | |
| Peak verify-tree RSS | 44,496 kB | 39,784 kB | 44,496 kB |
| Peak verify-tree CPU | 7.3% of one core | 3.9% of one core | 7.3% of one core |

Eight workers finished a similarly weighted phase at 1.39 times the four-worker board rate. Request throughput rose only from 2,094 to 2,218 per hour. The four-worker phase included Workday `abercrombie|anf|wd108`, which used 200 requests and 685 seconds on one worker and then stopped at the page cap with no India tech witness. That single board is 200 of the 537 four-worker requests.

The verify-tree RSS peak, 44,496 kB, is the sum of `VmRSS` for the `seeds verify` process and its children, sampled every two seconds. CPU percent is that tree’s processor time over the sample interval, where 100% is one core. The 2 GB budget and the 768 MiB heap soft limit were not approached.

No live check returned 403, 429, a challenge, or a provider-family cooldown. The run was not stopped early. `robots.txt` refused nothing in this batch. HTTP 422 on the two AAH Workday boards (`aah|external|wd5` and `aah|scotland-external|wd5`) is a deferred board result. `api.ashbyhq.com` returned one 401 and six 200s during the four-worker phase. The only Ashby board with two requests in that phase is `forgd-ai`; it still finished as a complete empty check of 7 jobs. Greenhouse returned four 404s. Those boards are recorded as absent.

### Outcomes requested in this run

| Outcome | Four workers | Eight workers | Total |
|---|---:|---:|---:|
| Confirmed eligible witness | 5 | 7 | 12 |
| Complete empty | 102 | 102 | 204 |
| Board absent (HTTP 404) | 4 | 0 | 4 |
| Deferred, page cap | 1 | 0 | 1 |
| Deferred, inconclusive | 10 | 9 | 19 |

### Carried receipts, not requested

| Outcome | Rows |
|---|---:|
| Confirmed eligible witness | 27 |
| Complete empty | 16 |
| Deferred, inconclusive | 6 |
| Deferred, page cap | 1 |
| Disallowed access | 1 |

The carried disallowed row is Teamtailor `123pousse` (`robots_unavailable` from 02c-16). The carried page-cap row is Phenom `jobs.cvshealth.com`.

### Platform totals for the 240 live boards

Duration here is the sum of each board’s own fetch time. Boards overlapped, so these seconds are larger than the phase wall.

| Platform | Boards | Requests | Summed seconds | Eligible | Empty | Absent | Deferred |
|---|---:|---:|---:|---:|---:|---:|---:|
| Workday | 60 | 708 | 5,822.1 | 6 | 51 | 0 | 3 |
| Workable | 75 | 76 | 404.6 | 0 | 75 | 0 | 0 |
| Greenhouse | 57 | 61 | 299.5 | 2 | 51 | 4 | 0 |
| Recruitee | 16 | 32 | 51.4 | 0 | 0 | 0 | 16 |
| Ashby | 12 | 13 | 36.3 | 2 | 10 | 0 | 0 |
| Teamtailor | 17 | 34 | 27.7 | 1 | 16 | 0 | 0 |
| Freshteam | 2 | 7 | 5.7 | 1 | 0 | 0 | 1 |
| Zoho Recruit | 1 | 2 | 4.2 | 0 | 1 | 0 | 0 |

Workday is 60 of 240 boards and 708 of 933 requests. Its summed fetch time is 5,822 of 6,651 seconds. The frozen queue is also about one quarter Workday (3,622 of 14,221), so this mix is close to the remaining queue.

All 16 Recruitee boards returned a body the reader rejected as not an offers document (`invalid_portal`). Each took two requests and about 2.3–4.0 seconds. They are deferred, not empty and not an access block. The same rejection was already on the carried receipts for `11bitstudios` and `adalvo`. The 970 queued Recruitee leads are still unchecked. Freshteam `acceleratechangenetwork.freshteam.com` was deferred for a missing list envelope. Freshteam `affinity-talent.freshteam.com` found a witness.

## Revised estimate for the remaining queue

These are measured rates applied to the frozen queue. They are not a schedule change.

The queue file has 14,221 permitted leads. This batch also left 20 boards unsettled (19 inconclusive and one page-cap), so 14,241 leads still need a conclusive visit if those 20 are retried.

| Pace | Boards/hour | Hours for 14,221 | Hours for 14,241 |
|---|---:|---:|---:|
| Eight-worker attempted | 660.9 | 21.5 | 21.5 |
| Eight-worker conclusive | 610.5 | 23.3 | 23.3 |
| Four-worker attempted | 475.8 | 29.9 | 29.9 |
| Four-worker conclusive | 432.9 | 32.8 | 32.9 |

The 02c-16 sequential pilot attempted 320.8 boards/hour. The eight-worker phase attempted 660.9 boards/hour, about twice that pilot, on a shared client with the same host pacing. A scenario of 12 runner-hours a day is about 1.8 days at the eight-worker attempted rate and about 2.5 days at the four-worker rate.

Workday still dominates the clock. One capped Workday board can occupy a worker for most of a phase, as Abercrombie did. Recruitee in this alphabetical slice added requests and no listing decision. If later Recruitee boards behave the same way, they are a small part of the hours and a separate reader question. Keka, Eightfold, and Phenom add no remaining permitted leads. Lever adds one.

## Shortlist for a later enrollment decision

A witness means first-witness mode saw at least one India tech role and stopped. It is not a full count of openings. None of these 12 tokens appear in `data/seed_boards.csv`.

| Canonical key | Phase | Tech | India | Total | Requests | Seconds |
|---|---|---:|---:|---:|---:|---:|
| `workday:abbott\|abbottcareers\|wd5` | 4 | 1 | 40 | 40 | 34 | 273.0 |
| `workday:abb\|external_career_page\|wd3` | 4 | 1 | 16 | 20 | 6 | 48.2 |
| `workday:abglobal\|alliancebernsteincareers\|wd1` | 4 | 1 | 19 | 20 | 6 | 47.5 |
| `workday:accenture\|avanadecareers\|wd103` | 4 | 1 | 16 | 20 | 6 | 48.0 |
| `workday:acronis\|acronis_careers\|wd502` | 4 | 1 | 4 | 5 | 6 | 47.9 |
| `workday:abcfinancial\|abcfinancialservices\|wd5` | 8 | 1 | 9 | 9 | 6 | 92.9 |
| `ashby:fourier` | 8 | 1 | 1 | 4 | 1 | 3.4 |
| `ashby:freehand` | 8 | 1 | 7 | 12 | 1 | 5.4 |
| `greenhouse:acryldata` | 8 | 1 | 1 | 4 | 2 | 16.0 |
| `greenhouse:aechelontechnology` | 8 | 1 | 1 | 23 | 2 | 15.0 |
| `freshteam:affinity-talent.freshteam.com` | 8 | 1 | 21 | 23 | 5 | 4.4 |
| `teamtailor:73strings` | 8 | 1 | 5 | 11 | 2 | 2.0 |

Twenty-seven older eligible receipts were carried into the checkpoint and not requested again. Three of those employers are already on the production seed: Eightfold AstraZeneca, Eightfold Fortive, and Phenom Adobe. The other 24 carried keys are still outside `data/seed_boards.csv`:

`greenhouse:emergentlabsinc`, `greenhouse:endorlabs`, `greenhouse:lookout`, `greenhouse:project44`, `greenhouse:smartsheet`, `greenhouse:zetaglobal`, `keka:automios`, `keka:metaplore`, `keka:pointo`, `keka:theomdata`, `lever:acceldata`, `lever:hevodata`, `lever:neuron7`, `lever:paytm`, `lever:paytmpayments`, `lever:portcast`, `lever:safe`, `recruitee:framestore`, `recruitee:tether`, `teamtailor:tinubu`, `teamtailor:veoneerin`, `workable:a2mac1`, `workday:aliaxis|aliaxis_indiaashirvad1|wd3`, `workday:alliancedata|breadfinancial_india|wd5`.

Empty, absent, capped, and deferred rows are not proposed for enrollment.

## Evidence

Server directory: `/home/mudit25073/Crypto_Paper_2/naukri247/app/02c-17-parallel-board-verification/run/`.

Local mirror: `docs/reports/02c-17-evidence/`.

| File | SHA-256 |
|---|---|
| `checkpoint.jsonl` | `c5d21a3af660034ce46ad89188fb2f1943447a1cfc30f0e18253a7c1fd072c13` |
| `summary.json` | `faeef9c3158eb6d00bd29bddda15ce5c489bbce2d2484385325695c8fdcdd22d` |
| `status.json` | `c1e0b73237a933cf08b2e8e297b36aa6dbdb7cf8da955bbeb3ae7e35589b58f8` |
| `phases.jsonl` | `a038964b47da44b048fd6138b6caf1e4db3626c8b506bde11241aeed33b60b90` |

Also mirrored: `resources.jsonl`, `phases/w4/` and `phases/w8/` (`seed.csv`, `verify.json`, `verify.log`, `http.json`). The robots cache stayed on the server. HTTP response bodies were not copied.

Frozen inputs already on the branch: `docs/reports/02c-17-manifest.csv`, `02c-17-live-seed.csv`, `02c-17-queue.csv`, `02c-17-reconciliation.csv`, `02c-17-selection-summary.json`, `02c-17-inputs.sha256`.

After this batch released the lock, a separate driver in the same task directory started a later wave at 17:12:09 IST (`full-run/001`). Those requests are not in the totals above.
