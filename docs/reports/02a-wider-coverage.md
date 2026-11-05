# 02a — wider job coverage

## Progress / audit handoff

2026-11-06. Branch `task/02a-wider-coverage`, base `c14bb45`; no rebase onto main's independent web/docs/ops changes. **One corrected full measurement crawl completed, exit 0. D-058-approved Azure migrations 006/007 are applied and extraction fields populated. Latest user instruction cancelled the repeat; no second full run was launched. Ready for independent audit, not merged or deployed.**

The seed list grows **111 → 138 boards**, adding 27 verified identities. Stored canonical India/India-remote tech jobs grow **3,494 → 4,757** (+1,263 net); **996 new surviving IDs are exclusive to the 27 added boards**. Of the 4,757 stored jobs, 3,861 have a complete successful backing observation; 896 depend on failed/partial observations or a source missing once. Do not describe all stored jobs as freshly reconfirmed active jobs.

Corrected run1 finished all 138 board attempts: 128 complete successes, five partial successes, four robots refusals and one body-timeout failure. Wall **1h48m50s**, CPU **361.62s**, peak RSS **109,388 KiB**. No schedule, app-schema/user-data work, GPU changes, merge or deployment occurred. The live site was not changed by this task.

### Research-file cleanup before measurement

Of the eight leftover paths (including the modified outcome CSV), retained and committed:

- `discovery-outcomes.csv`: latest reason/evidence pointer for all 518 discovered candidates.
- `02a-discovery-error-rechecks.json`: 106 complete recheck records, compacted to reduce size; one authentication redirect diagnostic omits its query string.
- `02a-discovery-error-rechecks.time`: resource receipt for that pass.
- `discovery-error-rechecks.csv`: the exact recheck input.

Dropped four redundant/obsolete files: `02a-discovery-error-rechecks-kept.csv` (header only; no accepted boards), `02a-final-binary.sha256`, `02a-final-build.time`, `02a-final-stats.txt` (stale pre-approval build/baseline duplicates; fresh measurement receipts replace them). Detailed rechecks found no additional boards: 105 unavailable/redirect/transport failures and one robots refusal. Latest distinct discovery outcomes are 27 accepted, 224 without a witness, 148 unavailable, 46 forbidden and 73 robots blocked.

## What changed

- `seeds verify` now requires a confirmed India/India-remote **tech** witness using the unchanged location/classifier rules, fetches its description when needed, rejects explicit internal-only jobs, preserves `how_found`, reports every failure, and exports all results with `--report`. `Tech=1` is a witness, **not** a count of all tech jobs. Pagination may stop after that witness; a capped negative is inconclusive.
- Workable reads `https://apply.workable.com/api/v1/widget/accounts/{account}?details=true` without credentials. It maps full descriptions, multiple locations, employment, remote flags, requisition codes and apply URLs. Optional `paging.next` is bounded and restricted to the same public account endpoint; cycles, unsafe links and malformed/missing arrays fail. Conditional 304 is supported when an aggregate ETag is offered; multi-page observations do not save a first-page ETag as an aggregate validator. The live widget probes offered **no ETag**. The connector conservatively limits its host to one request/second, retaining stricter robots delays. [Workable documents its public careers API and rate guidance](https://help.workable.com/hc/en-us/articles/4903195036183-Troubleshooting-API-issues).
- JSON-LD parses only [schema.org JobPosting](https://schema.org/JobPosting), including arrays, `@graph`, structured countries, multiple locations, telecommute applicant-location requirements, identifiers and `validThrough`. Malformed scripts do not hide valid sibling scripts, but make the observation incomplete. Expired `validThrough` entries are omitted. Missing identity uses a stable apply-URL hash. Only same-origin career links and robots-advertised/default sitemaps are fetched; external ATS links are discovery hints requiring separate verification. All requests use the shared polite client. The shared **per-host** page budget defaults to 100 and is hard-capped at 200; `--career-pages` can reduce it. Queue growth is bounded. No JavaScript or browsers.
- JSON-LD does not treat a career-index ETag as validation of every linked job page. Capped/malformed observations are `Truncated` and cannot advance expiry misses. A protected/rate-limited detail call now stops the whole board; other failed details make the observation incomplete.
- The existing store still owns normalized URL/requisition dedup, source updates, two-successful-miss expiry, pre-delete hook and fingerprints. `merged` now counts new source attachments separately from other updates. HTTP metrics record client attempts, status counts/304s and transport errors by host. `crawl --report` exports the summary/host metrics; `stats` includes schema versions. No classifier, skill vocabulary, model or GPU changes.
- `naukri247-inspect` is a small public endpoint research command using the same robots/rate/backoff client. Its output is response metadata and public bodies, never database data or credentials.

## Verification and promotion

`data/seed_candidates.csv` has **458 candidate records**: 459 lines including its header. It was preserved unchanged. The 458-result JSON and compact outcome CSV record every row.

| Pass | Candidates | Accepted | No India tech witness | Unavailable/invalid | Robots blocked | New identities promoted |
|---|---:|---:|---:|---:|---:|---:|
| Original candidate CSV | 458 | 74 | 24 | 357 | 3 | 0 |
| Public company-list career pages / directly linked boards | 491 | 8 | 217 | 194 | 72 | 8 |
| Additional official Workable search results | 8 | 8 | 0 | 0 | 0 | 8 |
| ATS links observed on allowed company pages | 20 | 12 | 7 | 1 | 0 | 11 |

The last pass repeats Sprinklr from the company-list pass. Thus 519 discovery attempts cover **518 distinct additional candidates**, and promote **27** new identities. Final discovery outcomes: 27 accepted, 224 without a witness, 148 unavailable/invalid, 46 HTTP-forbidden and 73 robots blocked. `discovery-outcomes.csv` links each distinct candidate to its evidence file and zero-based result index. These are candidate-verification counts, not full-crawl job totals.

Original accepted boards all already occur in the existing 111. Original failures: 268 HTTP 404, 82 HTTP 422, 3 HTTP 401, 4 transport/body timeouts; plus 3 robots refusals. The four transport failures (Meesho, Paytm, Paytm Payments, Zeta on Lever) failed a separate 60-second-timeout recheck as well. Existing seeds were retained; their failed checks do not expire jobs or prove the board is permanently closed.

Discovery sources were fetched on Mudit's server through the polite client:

- [moreThanFAANGM](https://github.com/Kaustubh-Natuskar/moreThanFAANGM): direct company career links.
- [List-of-companies](https://github.com/abhishek-ssingh/List-of-companies): Career Page column.
- [hiring-companies-list-2026](https://github.com/Bhanubasyan/hiring-companies-list-2026): inspected; no ATS links extracted from this list.
- Indexed official Workable employer pages; exact URLs recorded in `how_found`.

The initial JSON-LD discovery pass used **eight pages per host**, so capped negatives remain unpromoted/inconclusive. Company pages exposed 713 ATS link observations (many repeated job links), which reduced to 20 additional board identities after excluding existing seeds. The successful new JSON-LD sites are Capital One, OpenText, Teradata and Adobe. Five reviewed career/corporate-subdomain → corporate-domain mappings are recorded in `company-domain-overrides.csv` so the company identity remains consistent across platforms. Changing this metadata does not change the verified endpoint or eligibility rules.

| Platform | Before boards | Added | Final boards | Before canonical jobs | After canonical jobs | After source rows |
|---|---:|---:|---:|---:|---:|---:|
| Greenhouse | 55 | 2 | 57 | 522 | 541 | 751 |
| Workday | 43 | 9 | 52 | 2,845 | 3,978 | 3,978 |
| Lever | 7 | 0 | 7 | 63 | 65 | 65 |
| Ashby | 6 | 1 | 7 | 64 | 66 | 66 |
| Workable | 0 | 11 | 11 | 0 | 58 | 58 |
| JSON-LD | 0 | 4 | 4 | 0 | 58 | 58 |
| Unique total / all source rows | 111 | 27 | **138** | **3,494** | **4,757** | **4,976** |

Platform jobs are distinct canonical IDs within that platform and **are not additive** across platforms: nine jobs have old/new-board sources in common. Source rows include multiple links to a canonical job. All counts are read-only database snapshots, not worldwide list counts or verification witnesses. `02a-live-after1.json` includes every new board's stored job count; `live-board-results.csv` records fetched/kept/new/updated/merged/expired counts for every run1 board and each completed diagnostic board.

## Keka / Darwinbox / Zoho Recruit

No connector was added: these checks did **not establish a public, robots-allowed JSON job endpoint**. This is bounded evidence, not a claim that every tenant lacks a public endpoint. Raw response metadata is in `public-probes.json`.

- **Keka:** the official [Get all jobs API](https://developers.keka.com/reference/get_v1-hire-jobs) uses OAuth2 and includes confidential/archived jobs. The public `www.keka.com/careers` HTML answered 200; `careers.keka.com` robots disallowed the root, so no page/endpoint there was requested. A `keka.keka.com/careers/` sample was HTML saying Invalid Tenant, not job JSON. No authenticated/private API was used.
- **Darwinbox:** [official API docs](https://api-docs.darwinbox.com/) describe privileged/request-only access and Basic/OAuth authentication; `JobsApiv3/Joblist` requires credentials/API key. Public Darwinbox and Swiggy candidate-page samples answered HTML shells, not job JSON. No credentials, fake sessions or browser probing.
- **Zoho Recruit:** the [official Records API](https://www.zoho.com/recruit/developer-guide/apiv2/get-records.html) requires authorization. The robots-allowed unauthenticated `/recruit/v2/JobOpenings` probe answered **401 `AUTHENTICATION_FAILURE`**. A sampled tenant careers URL answered an HTML error page. Other public tenant HTML/embedded data may exist, but these checks did not establish a public JSON endpoint suitable for this task.

## Remote operations and measurements

All builds/network research ran within `~/Crypto_Paper_2/naukri247/` after sourcing `env.sh`. Code/data were rsynced into **`app/02a/`**; binaries in `bin/`, logs in `logs/`, evidence and timing in `out/`. The first attempted build in the shared `app/crawler` detected stale classifier files and failed; the isolated copy avoids deleting or building those files. No classifier/GPU commands ran. Go cache/tool paths and telemetry remain constrained by `env.sh`.

Builds used `nice -n 19 taskset -c 0,1`, `GOMAXPROCS=2`, `GOMEMLIMIT=768MiB` or `1024MiB`, and `go build -p 2`. Live verification/research processes also used niceness 19 and CPU affinity 0,1. No tests, builds, databases, browsers or crawlers ran on the laptop; local work was reading/editing, gofmt, small CSV/JSON processing, git/gh, ssh and rsync. No files/schedules were created outside the allowed remote folder. Existing crawler env/login stayed in its secret file and was never printed or copied into git.

| Measurement | Original verification | Company-list verification | Interrupted diagnostic | Corrected full run1 |
|---|---:|---:|---:|---:|
| Wall time | 8m06.05s | 8m10.31s | 24m50.22s | **1h48m50s** |
| User + system CPU | 7.57s | 25.39s | 203.98s | **361.62s** |
| Peak RSS | 29,476 KiB | 143,176 KiB | 78,196 KiB | **109,388 KiB** |
| Exit | 0 | 0 | SIGTERM, intentionally incomplete | **0** |
| Completed board attempts | 458 | 491 | 81 of 138 | **138 of 138** |
| New canonical IDs / merged source attachments / canonical expiries | verification only | verification only | 137 / 10 / 0 | **1,156 / 1 / 30** |
| Updated canonical jobs | verification only | verification only | 460 | **2,885** |

The diagnostic and corrected run1 together used **2h13m40.22s measured process wall time** and 565.60 CPU-seconds (this excludes discovery/builds and the gap between runs). The diagnostic's GNU time prints an exit-status field of 0 even though its first line records signal 15; it is not a successful full crawl. The corrected run's elapsed receipt includes startup; crawler summary duration is 1h48m47.412s. Low CPU and small RSS stayed within the two-core / ~2 GB constraints; long elapsed time includes polite HTTP waits and many outbound Azure round trips. Genpact finished last, with fresh unblocked inserts observed during recovery; it was allowed to finish.

**Accounting:** original 3,494 → diagnostic 3,631 → final 4,757; `3,631 + 1,156 − 30 = 4,757`. All 3,494 baseline IDs survived the diagnostic; 3,464 survive finally, with 1,293 new surviving IDs. Across both processes there were **11 merged source attachments** (10 diagnostic, one run1), not 11 extra canonical jobs. Eight attachments were from new JSON-LD boards (Capital One four, Adobe four); one was the existing Capital One Workday board attaching to a job first found by the new career-page board; two were existing MongoDB Greenhouse links. Thus nine cross-platform duplicate jobs link the old/new board sets. This metric counts newly attached links to an existing canonical ID, not unchanged existing duplicate links or Workable city-row coalescing. Read-only duplicate company/normalized-URL and company/requisition groups are both zero. Fingerprints increased 64 → 94. Failures/partial observations cannot advance misses; 205 source rows have one successful miss and remain under the existing two-miss rule.

**Attribution to the 27 new boards:** 1,005 stored canonical jobs have at least one new-board source; eight were already in the original baseline. Thus 997 new IDs have a new-board source, of which one also has an old-board source. The strict incremental coverage is **996 new IDs exclusively backed by the new boards**; nine total jobs are shared between old and new boards. This attribution spans the diagnostic and corrected run, not just the run1 `New` counter. New-board source counts: Workday 884, Workable 58, JSON-LD 58, Greenhouse four, Ashby one. Genpact contributes 581, Airbus 116 and Palo Alto Networks 94; Sprinklr contributes zero because the final robots rules refused the endpoint.

| Normalized job type | Before | After |
|---|---:|---:|
| Full-time | 3,068 | **4,276** |
| Internship | 16 | **11** |
| Other | 8 | **2** |
| Not stated / undetermined | 402 | **468** |
| Total | **3,494** | **4,757** |

“Not stated” means stored `unknown`/empty after existing extraction; it does not prove the publisher omitted the fact. Other was seven contract + one part-time before, two part-time after. Existing Workday details were refetched, so type changes are not solely new jobs/expiries.

### Errors, politeness and HTTP observations

All 138 boards were attempted. The summary's `BoardsOK=133` includes five partial successes; there were **128 complete successes, five partial, five failures**. Partial: Adobe/OpenText/Teradata JSON-LD (bounded exploration), Amgen and Mastercard Workday (incomplete detail observations). Partial results retain previously stored jobs and do not advance expiry misses. The final read-only snapshot labels these boards `truncated`.

| Host | Board outcome / exceptional response counts |
|---|---|
| `api.lever.co` | Zeta body-read timeout; other six Lever boards succeeded, including Meesho on this run. A response header can be counted HTTP 200 before its body times out. |
| `intel.wd1.myworkdayjobs.com` | robots refused jobs path; no jobs request after refusal |
| `kla.wd1.myworkdayjobs.com` | robots refused jobs path; no jobs request after refusal |
| `sprinklr.wd1.myworkdayjobs.com` | robots refused jobs path; no jobs request after refusal |
| `trimble.wd1.myworkdayjobs.com` | robots refused jobs path; no jobs request after refusal |
| `amgen.wd1.myworkdayjobs.com` | three 429, one 502; partial observation |
| `mastercard.wd1.myworkdayjobs.com` | two 429, one 502; partial observation |
| `cisco.wd5.myworkdayjobs.com`, `citi.wd5.myworkdayjobs.com` | one 429 each |
| `cvshealth.wd1.myworkdayjobs.com`, `gevernova.wd5.myworkdayjobs.com`, `hitachi.wd1.myworkdayjobs.com`, `micron.wd1.myworkdayjobs.com` | two 429 each |
| `hpe.wd5.myworkdayjobs.com`, `medtronic.wd1.myworkdayjobs.com`, `mmc.wd1.myworkdayjobs.com` | three 429 each |
| `api.ashbyhq.com` | five 401 robots-fetch responses, interpreted under the existing RFC 9309 unavailable/4xx policy; all seven job APIs succeeded |

Run1 made **8,361 client HTTP attempts across 60 hosts**: 8,326 HTTP 200, 24 HTTP 429, two HTTP 502, five HTTP 401, four attempts without a response. Those four transport-error counters occur on the four robots-refused Workday hosts; final robots fetches answered 200 and the forbidden job paths were not fetched. Counts include robots and bounded retries; redirect hops inside `net/http` are not individually counted. A body-read failure after headers is included in its HTTP status, not the transport-error counter. Wire bytes successfully read: 60,918,430. Per-host counts are in `live-host-results.csv` and the unmodified summary JSON. Honest user agent, robots, host limits and Retry-After/backoff remained active; no 403 responses occurred in this run.

**304 share: 0 / 8,361 = 0%; board-304 share: 0 / 138 = 0%.** `--decisions` deliberately refetched descriptions to fill extraction fields and disabled list validators. The latest user instruction cancelled the repeat, so this is not a conditional-refresh/no-churn measurement. CI fixtures cover that behavior; no live repeat claim is made. `stats` reports `failing_boards=0` for its persistent failure-threshold flag; this does not erase the five last-run failures above.

### Read-only Azure acceptance

`live-before.json` (2026-11-05T20:06:28Z) and `02a-live-after1.json` (2026-11-05T22:29:43Z) query Azure `naukri247-db2`, database `naukri247`, limited role `naukri247_crawler`, with TLS. The helper uses a repeatable-read **READ ONLY** transaction, checks the approved host/role and reads public jobs tables; its activity diagnostic is restricted to that same role. It never queries `app` or user data.

- Migration rows before: 001,002,003. After: **001,002,003,006,007**, one row each; no 004/005 classifier migration. The automatic migrator applied the two approved jobs-schema migrations. `stats` independently confirms each version count.
- Final jobs/search rows **4,757 / 4,757**, sources **4,976**; missing search, orphan search, jobs without sources, extraction/search field mismatches, duplicate URL groups and duplicate requisition groups all **zero**. No crawler transaction remains in the post-run snapshot.
- Extraction populated: details JSON 4,409, known seniority 4,025, education 2,929, experience 3,629, office days 137, apply-by zero. Unknown facts remain unknown. These are internal extracted values, not a new independent accuracy benchmark or a website release.
- Skill catalog remains 2,005 skills / 2,076 aliases. Live multi-city QA finds six Workable jobs with multiple cities (JoVE two, Mindera three, Navarino one), at most three cities per job, confirming the corrected union reaches storage.
- Freshness: **3,861** jobs have a source observed present on a complete successful board; **896** do not. “Complete” is the crawler's response-completeness signal, not proof that every worldwide role was exposed. Stored totals can include retained stale jobs when protection, partial results or a first miss prevents safe expiry.

Key commands actually run (paths abbreviated only by `N247_HOME`, defined by the existing `env.sh`):

```bash
source ~/Crypto_Paper_2/naukri247/env.sh
cd "$N247_HOME/app/02a/crawler"
GOMAXPROCS=2 GOMEMLIMIT=1024MiB nice -n 19 taskset -c 0,1 \
  go build -p 2 -o "$N247_HOME/bin/naukri247-02a" ./cmd/naukri247
cd "$N247_HOME/app/02a"
export NAUKRI247_ENV_FILE="$N247_HOME/config/crawler.env"
nice -n 19 taskset -c 0,1 /usr/bin/time -v -o "$N247_HOME/out/02a-candidates.time" \
  "$N247_HOME/bin/naukri247-02a" seeds verify --seed data/seed_candidates.csv \
  --keep "$N247_HOME/out/02a-candidates-kept.csv" --report "$N247_HOME/out/02a-candidates.json"
# The discovery binary includes the new connectors; same env, niceness and CPU set.
HTTP_TIMEOUT_SECONDS=20 "$N247_HOME/bin/naukri247-02a-discovery" seeds verify \
  --seed data/seed_discovered_02a.csv --career-pages 8 \
  --keep "$N247_HOME/out/02a-discovery-kept.csv" --report "$N247_HOME/out/02a-discovery.json"
# Separate polite runs checked observed-ats.csv, workable-extra.csv and transient-rechecks.csv.
"$N247_HOME/bin/naukri247-02a-next" stats > "$N247_HOME/out/02a-before-stats.txt"
```

The discovery CSV now has 518 unique candidates; its first pass was the initial 491, with the later 8 + 20 checks recorded separately. Do not mistake the current CSV for that historical invocation's exact input: evidence JSON preserves each original row. `.time` receipts record the actual binary arguments. Supplemental recheck `Detail` includes exact transport text; the first-pass generic `error` is preserved rather than rewritten.

## Tests and CI

No local test suites. GitHub Actions runs:

```text
go vet ./...
staticcheck ./...
gosec ./...
govulncheck ./...
go test -race ./...
go test -count=1 -v -run '^TestLabeledBenchmark$' ./internal/filter
go test -count=1 -v -run '^(TestFixedSample|TestPublicSample|TestClassifierCatalogFrozen|TestExtractionVocabulary)$' ./internal/extract ./internal/skills
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /tmp/naukri247-amd64 ./cmd/naukri247
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o /tmp/naukri247-arm64 ./cmd/naukri247
```

Corrected core checkpoint `9e72abb`: [crawler CI 42104620412](https://github.com/yashkumarvaibhav/naukri247/actions/runs/42104620412). Read-only helper checkpoint `cf3ce1a`: [crawler CI 42121644507](https://github.com/yashkumarvaibhav/naukri247/actions/runs/42121644507). Final report/evidence commit gets its own crawler run; its exact SHA and CI URL are supplied in the handoff (a commit cannot embed its own SHA). No later change alters the measured crawler core. Earlier red runs exposed a cap-test expectation, migration version-list expectation and helper file-read lint issue; all were corrected and later passed.

Tests cover Workable pagination/304/bad shapes/unsafe next links, cross-page city union and foreign-first India filtering; JSON-LD graph/arrays/remote/expired/broken fixtures, sitemap host isolation/caps/robots, shared host budgets, metrics, both connectors' India/tech pipeline, forbidden-detail stop, repository CSV validity/provenance, and new-platform cross-source dedup plus failed/truncated/two-good-miss expiry, hook/fingerprints. Warm catalog integration verifies unchanged IDs/row ctids and repairs missing/changed metadata without changing dictionary definitions. Read-only helper tests refuse unapproved hosts/insecure TLS and missing baseline IDs. Existing extraction migration tests include 007 in their expected version list.

Classifier and vocabulary diffs from `c14bb45` are empty. The frozen classifier and extraction tests run unchanged in CI; this is regression evidence, not a new hidden-set/generalization claim.

## What still stands between this and 30,000–40,000

1. The measured stored total **4,757** leaves **25,243–35,243** to the 30–40k target; using only the 3,861 completely observed jobs leaves 26,139–36,139. The target is **not reached**. More verified high-yield company boards and better completeness of permitted sources are still required; neither worldwide counts nor duplicate links close this gap. The one full run is complete; live repeat/conditional/no-churn acceptance is explicitly unmeasured by the latest user instruction.
2. The original guessed tokens added no boards. Continue evidence-led career-page → actual ATS-link discovery; migrating companies and case/site/tenant errors make blind token guessing low-yield. Several new useful Workday identities were found this way, including Genpact wd108 and Palo Alto Networks' own tenant.
3. Most company pages have no directly usable JobPosting JSON-LD within the initial eight-page budget, are client-rendered, redirect across hosts, fail transport or disallow robots. A capped negative is not proof of zero jobs. Review allowed sitemap paths or actual public APIs per company; leave bot protection intact. No headless browser work was added.
4. Keep measuring **canonical unique eligible tech jobs**, not worldwide counts, witness counts or platform/source rows. Requisition/normalized-URL dedup spans platforms within the same corporate identity; MinHash and cross-company agency-repost layers remain outside CR-8's implemented scope.
5. Refresh scheduling is still absent by explicit request. Once manual acceptance is complete, a separately authorized schedule/freshness task is needed; no crontab/timer was added. The live site's existing snapshot and all deploy state are unchanged.

## Measurement reproducibility and limits

- Read-only before snapshot (`data/research/02a/live-before.json`): Azure `naukri247-db2`, database `naukri247`, role `naukri247_crawler`; versions 001–003, 3,494 canonical jobs, 3,711 source rows, 3,494 search rows, no missing/orphan search rows or jobs without sources, and zero duplicate URL/requisition groups.
- The automatic migrator has applied 006 and 007, confirmed with a read-only snapshot. Existing descriptions are forced through extraction by `--decisions` on the first crawl. The originally queued repeat was disabled on the latest user instruction; it was never launched.
- Frozen measurement input: 138 boards / 27 promoted identities, global HTTP concurrency 16, host concurrency/rate capped at 2 / 2 req/s (Workable 1 req/s), request timeout 60s, Workday page cap 500, JSON-LD shared host cap 100. `nice -n 19`, CPU affinity 0,1, GOMAXPROCS=2, GOMEMLIMIT=768MiB. Code/data copied only into `app/02a/`; persistent logs/receipts stay under the allowed folder.
- `naukri247-measure` is a read-only repeatable-read jobs-schema snapshot command. It checks the approved server and limited role, never queries app, and compares canonical job IDs against the before snapshot. Its attribution separates new IDs backed by new boards from the stricter unique coverage increment (new IDs available exclusively through the new boards). A shared job found by both old and new boards is not counted as exclusive incremental coverage. Baseline reads use os.Root; CI tests early refusal of unapproved hosts/insecure TLS and missing baseline IDs.
- D-058 aggregator research: `aggregator-discovery.json` records public root/terms/about response metadata and ATS link hints only. Three allowed Jobfound pages yielded Twilio (already seeded) and `xohealthinc` (eligibility unverified; not promoted). Canonical EngineerHub root was a JS shell; Hirasta robots was unavailable, so skipped. No aggregator listings were ingested and no JS/headless browser was used. The measurement seed set stays frozen.

### Interrupted diagnostic and corrections

The first migration-enabled diagnostic was deliberately stopped after real public widget data exposed repeated per-city rows for a Workable shortcode. JoVE's response contained 135 rows for 47 shortcodes (88 additional city rows). The old generic repeated-ID guard retained only the first city's location. `workable-city-evidence.json` preserves a small field-only real example. No first-foreign/later-India shortcode occurred in that sampled response; an authored regression covers that risk. The connector now combines all locations across bounded pages before India filtering, emits one posting per shortcode, and avoids an early verification stop that could cache a foreign-only intermediate page. Pipeline and cross-page regressions passed CI.

The initial cloud catalog sync also spent approximately eight minutes issuing no-op per-skill/per-alias round trips. Warm sync now reads the existing catalog/aliases once and retains the original guarded upserts only for missing/changed entries, preserving IDs, category repair, alias ownership and unchanged row ctids. The dictionary definitions and classifier are unchanged. Store integration regressions passed.

Diagnostic state after a clean process stop: 3,631 canonical jobs / 3,858 sources / 3,631 search rows, no missing/orphan rows or extraction-search mismatches, all original 3,494 IDs survived, 137 new canonical IDs, 113 new IDs exclusive to new boards, 8 new/existing shared jobs. Migrations remain 001,002,003,006,007. `diagnostic-interrupted.time` records this incomplete run separately; it is not a completed full crawl. The original 3,494-job snapshot remains the attribution baseline. The corrected run1 uses the rebuilt binary and frozen 138-board input, refetching descriptions. It is the only completed full run; the repeat was cancelled.

Corrected source checkpoint `9e72abb`: [crawler CI 42104620412](https://github.com/yashkumarvaibhav/naukri247/actions/runs/42104620412), including the new Workable city regressions and warm-catalog integration test.

### Usage-limit recovery: run1 only

The latest user instruction explicitly says to let the existing run1 finish and **not start a second full run**. The waiting supervisor was terminated without signaling its foreground `/usr/bin/time` / crawler child; the same run1 PID continued. No repeat was launched. Final snapshots and stats were collected manually after run1 exited successfully.

At recovery, 137/138 boards had finished; Genpact remained. Its decisions CSV had stopped changing because fetching/classification had completed earlier, but a read-only view of **only the crawler role's own sessions** showed a live, unblocked board transaction issuing fresh `INSERT INTO jobs.job_sources` statements. This was progressing database work, not grounds to kill the crawl.

The leftover measurement-helper change is retained: it measures stored multi-city Workable jobs to verify the live city-union correction. The helper also adds the requested normalized job-type split and read-only own-role activity diagnostics; it never queries application tables. Repeat-specific 304/no-churn acceptance remains unmeasured by explicit request.

### Completed run command and evidence inventory

The existing supervisor had started this command at 02:07:47 IST. During recovery only the supervisor was terminated to remove its queued repeat; the existing crawler and `/usr/bin/time` children continued through completion around 03:56:37 IST. The receipt's final timestamp is the later read-only collection time, not crawl-end time.

```bash
source ~/Crypto_Paper_2/naukri247/env.sh
cd "$N247_HOME/app/02a"
export NAUKRI247_ENV_FILE="$N247_HOME/config/crawler.env"
export GOMAXPROCS=2 GOMEMLIMIT=768MiB GLOBAL_CONCURRENCY=16
export HTTP_TIMEOUT_SECONDS=60 WORKDAY_PAGE_CAP=500 HOST_CONCURRENCY=2 HOST_RPS=2
nice -n 19 taskset -c 0,1 /usr/bin/time -v \
  -o "$N247_HOME/out/02a-live-run1.time" \
  "$N247_HOME/bin/naukri247-02a-measurement" crawl \
  --seed data/seed_boards.csv --career-pages 100 \
  --decisions "$N247_HOME/out/02a-live-run1-decisions.csv" \
  --report "$N247_HOME/out/02a-live-run1.json" \
  > "$N247_HOME/logs/02a-live-run1.log" 2>&1
# After that existing process finished, only read-only collection was run:
nice -n 19 taskset -c 0,1 "$N247_HOME/bin/naukri247-02a-measure" \
  --before "$N247_HOME/out/02a-live-before.json" > "$N247_HOME/out/02a-live-after1.json"
nice -n 19 taskset -c 0,1 "$N247_HOME/bin/naukri247-02a-measurement" stats \
  > "$N247_HOME/out/02a-live-after1-stats.txt"
```

Core binary SHA-256 stayed `17f7d2cca927ea7838be02227a25e8dbf4698cf960b7e44d2d3f65c8dd20641f`; seed SHA-256 `262eade4c25605b283e6f476271dca920853de80b52ab3b04cd6a7a52a731d05` matches the committed CSV. Source after `9e72abb` changes only the separate read-only helper and documentation/evidence, not the measured main/core. No final rebuild/restart was necessary.

Committed compact evidence under `data/research/02a/`: original `live-before.json`; `diagnostic-after.json` / `diagnostic-interrupted.time`; `02a-corrected-before.json`; `02a-live-after1.json` / `02a-live-after1-stats.txt`; original `02a-live-run1.json` summary and `.time`; binary/settings/seed `02a-measurement-receipt.txt`; `live-board-results.csv` (138 full-run rows plus 81 completed diagnostic rows); `live-host-results.csv` (60 hosts). JSON was compacted without dropping fields. Raw logs and the 7.8 MB public description/decision CSV stay on Mudit's server under `logs/`/`out/`, not in git. Lightweight local accounting checked all 138 board rows, canonical arithmetic, unique IDs, job-type totals and the frozen seed hash; no local test suite ran.

The single leftover file from the last push (`crawler/cmd/naukri247-measure/main.go`) was **kept and committed in `cf3ce1a`**: its Workable city query provides live QA of the city fix, and the requested type split plus own-role activity diagnostics supplied the recovery evidence. The original eight-file keep/drop disposition is documented above. No uncommitted research remainder is intentionally left for audit.
