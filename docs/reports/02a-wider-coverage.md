# 02a — wider job coverage

## Progress / resume point

2026-11-06. Branch `task/02a-wider-coverage`, base `c14bb45` (no rebase onto the web/docs-only main changes). **D-058 approved; migrations 006/007 applied; corrected run1 is finishing. The latest user instruction cancels the repeat. No merge/deploy/schedule.**

The seed list grows **111 → 138 boards**, adding 27 verified identities. Workable and bounded schema.org JobPosting connectors are implemented. Original candidates, additional discovery, platform research, outcomes, resource receipts and the read-only Azure baseline are committed under `data/research/02a/`.

**2026-11-06 resumption:** D-058 and the owner's direct instruction approve migrations 006 and 007 and filling job extraction fields. The earlier prerequisite wait is resolved. Measurement preparation is in progress; no merge, deployment, schedule, users' data or app-schema work is authorized.

### Research-file cleanup before measurement

Of the eight leftover paths (including the modified outcome CSV), retained and committed:

- `discovery-outcomes.csv`: latest reason/evidence pointer for all 518 discovered candidates.
- `02a-discovery-error-rechecks.json`: 106 complete recheck records, compacted to reduce size; one authentication redirect diagnostic omits its query string.
- `02a-discovery-error-rechecks.time`: resource receipt for that pass.
- `discovery-error-rechecks.csv`: the exact recheck input.

Dropped four redundant/obsolete files: `02a-discovery-error-rechecks-kept.csv` (header only; no accepted boards), `02a-final-binary.sha256`, `02a-final-build.time`, `02a-final-stats.txt` (stale pre-approval build/baseline duplicates; fresh measurement receipts will replace them). Detailed rechecks found no additional boards: 105 unavailable/redirect/transport failures and one robots refusal. Latest distinct discovery outcomes are 27 accepted, 224 without a witness, 148 unavailable, 46 forbidden and 73 robots blocked.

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

| Platform | Existing seed boards | Added | Final seed boards | Stored jobs before this task |
|---|---:|---:|---:|---:|
| Greenhouse | 55 | 2 | 57 | 522 |
| Workday | 43 | 9 | 52 | 2,845 |
| Lever | 7 | 0 | 7 | 63 |
| Ashby | 6 | 1 | 7 | 64 |
| Workable | 0 | 11 | 11 | 0 |
| JSON-LD | 0 | 4 | 4 | 0 |
| Total | 111 | 27 | **138** | **3,494** |

The final column is the read-only stored baseline, **not** a refreshed active-job count or a projection from verification's India counts. Platform job counts can overlap once cross-platform sources are attached.

## Keka / Darwinbox / Zoho Recruit

No connector was added: these checks did **not establish a public, robots-allowed JSON job endpoint**. This is bounded evidence, not a claim that every tenant lacks a public endpoint. Raw response metadata is in `public-probes.json`.

- **Keka:** the official [Get all jobs API](https://developers.keka.com/reference/get_v1-hire-jobs) uses OAuth2 and includes confidential/archived jobs. The public `www.keka.com/careers` HTML answered 200; `careers.keka.com` robots disallowed the root, so no page/endpoint there was requested. A `keka.keka.com/careers/` sample was HTML saying Invalid Tenant, not job JSON. No authenticated/private API was used.
- **Darwinbox:** [official API docs](https://api-docs.darwinbox.com/) describe privileged/request-only access and Basic/OAuth authentication; `JobsApiv3/Joblist` requires credentials/API key. Public Darwinbox and Swiggy candidate-page samples answered HTML shells, not job JSON. No credentials, fake sessions or browser probing.
- **Zoho Recruit:** the [official Records API](https://www.zoho.com/recruit/developer-guide/apiv2/get-records.html) requires authorization. The robots-allowed unauthenticated `/recruit/v2/JobOpenings` probe answered **401 `AUTHENTICATION_FAILURE`**. A sampled tenant careers URL answered an HTML error page. Other public tenant HTML/embedded data may exist, but these checks did not establish a public JSON endpoint suitable for this task.

## Remote operations and measurements

All builds/network research ran within `~/Crypto_Paper_2/naukri247/` after sourcing `env.sh`. Code/data were rsynced into **`app/02a/`**; binaries in `bin/`, logs in `logs/`, evidence and timing in `out/`. The first attempted build in the shared `app/crawler` detected stale classifier files and failed; the isolated copy avoids deleting or building those files. No classifier/GPU commands ran. Go cache/tool paths and telemetry remain constrained by `env.sh`.

Builds used `nice -n 19 taskset -c 0,1`, `GOMAXPROCS=2`, `GOMEMLIMIT=768MiB` or `1024MiB`, and `go build -p 2`. Live verification/research processes also used niceness 19 and CPU affinity 0,1. No tests, builds, databases, browsers or crawlers ran on the laptop; local work was reading/editing, gofmt, small CSV/JSON processing, git/gh, ssh and rsync. No files/schedules were created outside the allowed remote folder. Existing crawler env/login stayed in its secret file and was never printed or copied into git.

| Measurement | Original verification | Company-list verification | Full Azure crawl | Repeat Azure crawl |
|---|---:|---:|---|---|
| Wall time | 8m06.05s | 8m10.31s | Pending 006 decision | Pending first crawl |
| User + system CPU | 7.57s | 25.39s | Pending | Pending |
| Peak RSS | 29,476 KiB | 143,176 KiB | Pending | Pending |
| Exit status | 0 | 0 | Not run | Not run |
| Unique refreshed active jobs | Not measured by verify | Not measured by verify | Pending | Pending |
| Jobs/source; duplicates merged; failures/host; requests; 304 share | Verification outcomes only | Verification outcomes only | Pending; counters implemented | Pending; same-binary evidence required |

Before-state `stats`: migrations 001–003, 3,494 stored jobs, 0 failing boards, zero duplicate normalized-URL/requisition groups, average job row 3,114.7 bytes. This is read-only and does not prove freshness. No unchanged-repeat or live-expiry result is claimed here.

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

Green source checkpoint `4a4912a`: [crawler CI 42014744754](https://github.com/yashkumarvaibhav/naukri247/actions/runs/42014744754). Subsequent source/data/final-HEAD CI is checked in the handoff; this checkpoint alone is not a final-SHA claim. Earlier red runs exposed a wrong cap-test expectation and the migration version-list expectation; both were corrected and later passed. New tests cover Workable pagination/304/bad shapes/unsafe next links, JSON-LD graph/arrays/remote/expired/broken fixtures, sitemap discovery/host isolation/caps/robots, shared host budgets, metrics snapshots, both connectors' India/tech filtering, forbidden-detail stop, repository CSV validity/provenance, and new-platform cross-source dedup plus failed/truncated/two-good-miss expiry, hook and fingerprint behavior. The only extraction-test edit adds 007 to the expected schema-version list.

Classifier and vocabulary diffs from `c14bb45` are empty. The frozen classifier and extraction tests run unchanged in CI; this is regression evidence, not a new hidden-set/generalization claim.

## What still stands between this and 30,000–40,000

1. Resolve 006's separate-rollout conflict, then execute the full and repeat Azure crawls with the **same final binary**, using the existing limited login. Record final source/unique-job counts, new/update/merge/expiry counts, failures by host, CPU/RSS/wall, request counts and both board-304 and HTTP-304 shares. Until then, 3,494 is only the unchanged stored baseline: the numerical gap is 26,506–36,506, and no fresh coverage claim is justified.
2. The original guessed tokens added no boards. Continue evidence-led career-page → actual ATS-link discovery; migrating companies and case/site/tenant errors make blind token guessing low-yield. Several new useful Workday identities were found this way, including Genpact wd108 and Palo Alto Networks' own tenant.
3. Most company pages have no directly usable JobPosting JSON-LD within the initial eight-page budget, are client-rendered, redirect across hosts, fail transport or disallow robots. A capped negative is not proof of zero jobs. Review allowed sitemap paths or actual public APIs per company; leave bot protection intact. No headless browser work was added.
4. Keep measuring **canonical unique eligible tech jobs**, not worldwide counts, witness counts or platform/source rows. Requisition/normalized-URL dedup spans platforms within the same corporate identity; MinHash and cross-company agency-repost layers remain outside CR-8's implemented scope.
5. Refresh scheduling is still absent by explicit request. Once manual acceptance is complete, a separately authorized schedule/freshness task is needed; no crontab/timer was added. The live site's existing snapshot and all deploy state are unchanged.

## 2026-11-06 measurement checkpoint

- Read-only before snapshot (`data/research/02a/live-before.json`): Azure `naukri247-db2`, database `naukri247`, role `naukri247_crawler`; versions 001–003, 3,494 canonical jobs, 3,711 source rows, 3,494 search rows, no missing/orphan search rows or jobs without sources, and zero duplicate URL/requisition groups.
- The automatic migrator has applied 006 and 007, confirmed with a read-only snapshot. Existing descriptions are forced through extraction by `--decisions` on the first crawl. The second crawl uses ordinary ETags and the same crawler binary.
- Frozen measurement input: 138 boards / 27 promoted identities, global HTTP concurrency 16, host concurrency/rate capped at 2 / 2 req/s (Workable 1 req/s), request timeout 60s, Workday page cap 500, JSON-LD shared host cap 100. `nice -n 19`, CPU affinity 0,1, GOMAXPROCS=2, GOMEMLIMIT=768MiB. Code/data copied only into `app/02a/`; persistent logs/receipts stay under the allowed folder.
- `naukri247-measure` is a read-only repeatable-read jobs-schema snapshot command. It checks the approved server and limited role, never queries app, and compares canonical job IDs against the before snapshot. Its attribution separates new IDs backed by new boards from the stricter unique coverage increment (new IDs available exclusively through the new boards). A shared job found by both old and new boards is not counted as exclusive incremental coverage. Baseline reads use os.Root; CI tests early refusal of unapproved hosts/insecure TLS and missing baseline IDs.
- D-058 aggregator research: `aggregator-discovery.json` records public root/terms/about response metadata and ATS link hints only. Three allowed Jobfound pages yielded Twilio (already seeded) and `xohealthinc` (eligibility unverified; not promoted). Canonical EngineerHub root was a JS shell; Hirasta robots was unavailable, so skipped. No aggregator listings were ingested and no JS/headless browser was used. The measurement seed set stays frozen.

### Interrupted diagnostic and corrections

The first migration-enabled diagnostic was deliberately stopped after real public widget data exposed repeated per-city rows for a Workable shortcode. JoVE's response contained 135 rows for 47 shortcodes (88 additional city rows). The old generic repeated-ID guard retained only the first city's location. `workable-city-evidence.json` preserves a small field-only real example. No first-foreign/later-India shortcode occurred in that sampled response; an authored regression covers that risk. The connector now combines all locations across bounded pages before India filtering, emits one posting per shortcode, and avoids an early verification stop that could cache a foreign-only intermediate page. Pipeline and cross-page regressions passed CI.

The initial cloud catalog sync also spent approximately eight minutes issuing no-op per-skill/per-alias round trips. Warm sync now reads the existing catalog/aliases once and retains the original guarded upserts only for missing/changed entries, preserving IDs, category repair, alias ownership and unchanged row ctids. The dictionary definitions and classifier are unchanged. Store integration regressions passed.

Diagnostic state after a clean process stop: 3,631 canonical jobs / 3,858 sources / 3,631 search rows, no missing/orphan rows or extraction-search mismatches, all original 3,494 IDs survived, 137 new canonical IDs, 113 new IDs exclusive to new boards, 8 new/existing shared jobs. Migrations remain 001,002,003,006,007. `diagnostic-interrupted.time` records this incomplete run separately; it is not a completed full crawl. The original 3,494-job snapshot remains the attribution baseline. The corrected acceptance pair uses the same rebuilt binary and frozen 138-board input; its first run refetches descriptions and its repeat uses normal ETags.

Corrected source checkpoint `9e72abb`: [crawler CI 42104620412](https://github.com/yashkumarvaibhav/naukri247/actions/runs/42104620412), including the new Workable city regressions and warm-catalog integration test.

### Usage-limit recovery: run1 only

The latest user instruction explicitly says to let the existing run1 finish and **not start a second full run**. The waiting supervisor was terminated without signaling its foreground `/usr/bin/time` / crawler child; the same run1 PID continued. No repeat was launched. Final snapshots and stats are collected manually after run1 exits.

At recovery, 137/138 boards had finished; Genpact remained. Its decisions CSV had stopped changing because fetching/classification had completed earlier, but a read-only view of **only the crawler role's own sessions** showed a live, unblocked board transaction issuing fresh `INSERT INTO jobs.job_sources` statements. This was progressing database work, not grounds to kill the crawl.

The leftover measurement-helper change is retained: it measures stored multi-city Workable jobs to verify the live city-union correction. The helper also adds the requested normalized job-type split and read-only own-role activity diagnostics; it never queries application tables. Repeat-specific 304/no-churn acceptance remains unmeasured by explicit request.
