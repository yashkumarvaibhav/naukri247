# 02f-f Company display names

2026-12-04 · `task/02f-f-company-names` · base `39ef3e1`

## Progress

- Reviewed all 576 seed rows across 573 domains and changed 431 display names. The other 145 already matched the selected names. The checklist lists 573 rows.
- Verified each seed row against `39ef3e1`. Every byte after the `company` field matches the base, and all three shared domains use one display name each. There are 521 active boards, 52 paused Workday boards and three other inactive rows.
- Pushed the seed data, provenance and guard to `task/02f-f-company-names`. Crawler CI passed on `19b83da0606fa73c6f4e5957fcc18ab8d32a585f`, the newest commit touching `crawler/` or `data/`. [GitHub Actions](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47285063946)

## Source collection

The name survey ran on Mudit's server inside `~/Crypto_Paper_2/naukri247/app/02f-f/`, after sourcing `env.sh`, with `nice -n 19`. It used plain HTTPS requests with `naukri247-bot/0.1 (+https://naukri247.tech/bot)`, checked robots before content, honored applicable crawl delays, and checked `pgrep -x naukri247-crawl` before each request. It scheduled at most one content request per seed board, with separate employer-homepage fallback requests for owned domains. Homepage redirects were limited to one HTTPS hop between the same employer's apex and `www` hosts or within the same host. The collector stopped challenged hosts and recorded the fallback outcome.

The survey ran from 12:06:41 to 12:24:19 IST on 2026-12-04. The request log records 572 board attempts, 66 employer-homepage attempts including redirects, and 464 robots requests. Robots checks prevented content requests on four board rows. The shortest measured interval between starts on the same host was 1.111 s. Five employer hosts challenged the client, and the log shows zero later requests to those hosts. The survey read public metadata and ran without a database connection or a crawler process.

The receipts record the source used for each of the 576 rows. [Name receipts](../../data/research/02f-f/names.csv)

- **290 live ATS names** using board or account fields or career-page titles.
- **25 previously captured ATS names** (`ats_cached`) using Zoho portal titles from the 2026-12-02 activation checkpoint, the 02b-lite verification receipts, or the original seed label for Radcube.
- **23 first-party site names** (`company_site`), including names from the Adobe and Capital One careers pages shared by the matching Workday rows.
- **238 reviewed manual names**, including 197 Keka rows, 32 Workday rows, eight Zoho rows and one JSON-LD row. These are best-effort display labels where the available metadata lacked a usable employer name. Short Keka identifiers such as `hr` had the weakest evidence. The follow-up below records the audit's correction for `afreespace`.

All 52 Workday rows are covered. Twenty use the company-site source, and 32 retain the reviewed seed name. Their Workday pages supplied no usable HTML title or site-name tag. The existing Workday pause flag is byte-for-byte equal to the base on all 52 rows.

`TestRepositoryCompanyDisplayNames` checks raw CSV whitespace, job-portal prefixes, lowercased board and domain slugs, and shared-domain agreement. Its exceptions name the specific domain and published spelling for each lowercase brand.

## Twenty before-and-after examples

- `towerresearchcapital` → Tower Research Capital
- `tvsnext` → TVS Next
- `fynd` → Fynd
- `minfy` → Minfy
- `go-yubi` → Yubi
- `Jobs at Radcube LLC` → Radcube LLC
- `Career  at Blue5Green` → Blue5Green
- `a3c41b8b71eff8c4` → Ivanti
- `1800contacts` → 1-800 Contacts
- `alphagrepsecurities` → AlphaGrep Securities
- `arcesiumllc` → Arcesium LLC
- `bcssarl` → Bharti Soft Tech
- `bjakcareer` → BJAK
- `bridgewater89` → Bridgewater Associates
- `capgemini-insurance` → Capgemini
- `duck-duck-go` → DuckDuckGo
- `fcb` → TranZact
- `greenlandinvestmentmanagement` → Greenland Investment Management
- `Micron` → Micron Technology
- `neuralgo` → GoML

## Downstream behavior

- **Publication.** The crawler calls `EnsureBoard` before fetching any selected board. Its domain upsert updates the existing company row, and the published view joins it by company ID. A selected board can therefore update its company's display name even if the board returns 304 or fails later in the crawl. A company reachable only through paused or otherwise inactive seeds will take the new name when an active board on that domain is processed. [Board selection and upsert](../../crawler/internal/crawl/run.go#L369), [store](../../crawler/internal/store/store.go#L270), [published view](../../crawler/internal/store/migrations/011_published_job_facts.sql#L7)
- **Search.** The API and the web fallback match case-insensitive substrings across title, company and location. The new display name is searchable as soon as it reaches the feed or the refreshed fallback snapshot. Case-only changes still match the old query. A former slug with different spacing or wording may stop matching the company field. [API search](../../api/src/main/java/tech/naukri247/accounts/Jobs.java#L300), [fallback search](../../web/src/filter.ts#L114)
- **For you.** Saved include and exclude lists compare the trimmed company text case-insensitively, using exact equality in both candidate selection and evaluation. Case-only changes still match. Changes to spacing, punctuation or wording can drop jobs from an existing include list or let them pass an existing exclude list until the saved text is updated. [Candidate filters](../../api/src/main/java/tech/naukri247/accounts/MatchingJobsRead.java#L234), [matching rules](../../api/src/main/java/tech/naukri247/accounts/Matching.java#L1104)
- **Experience ladder and open-job dedupe.** The ladder groups by numeric company ID and title cohort. Repeated source jobs match by board and source ID, and cross-board dedupe looks up by company ID with requisition ID or normalized apply URL. A display rename preserves those keys. [Ladder](../../crawler/internal/store/company_ladder.go#L20), [same-source lookup](../../crawler/internal/store/apply.go#L113), [cross-board dedupe](../../crawler/internal/store/apply.go#L727)
- **Expiry fingerprints.** The 90-day suppression check for a newly seen source uses exact `company_name` along with the source ID, requisition ID or apply URL hash. The original audit identified that a rename could leave fingerprints under the old name. [02f-f-b](#02f-f-b--expiry-fingerprints-and-freespace) resolves this in the company upsert. [Fingerprint write and lookup](../../crawler/internal/store/apply.go#L664)
- **Company totals.** The live stats query and snapshot fallback count distinct display labels. Two domains that use the same label can contribute one to the company count while remaining separate company IDs. [Live stats](../../api/src/main/java/tech/naukri247/accounts/Jobs.java#L32), [snapshot stats](../../web/src/render.ts#L167)

## Commands and verification

The two metadata passes used the task-local scripts and retained request receipts in `app/02f-f/`. These were run over `ssh collegeVM-Mudit`.

```bash
base="$HOME/Crypto_Paper_2/naukri247"
source "$base/env.sh"
cd "$base/app/02f-f"
pgrep -x naukri247-crawl
nice -n 19 "$base/python/cpython-3.12.13-linux-x86_64-gnu/bin/python3" -B fetch_names.py board
nice -n 19 "$base/python/cpython-3.12.13-linux-x86_64-gnu/bin/python3" -B fetch_company_names.py company
```

Local checks used `gofmt -w crawler/internal/seed/company_names_test.go`, `git diff --check`, and offline CSV and request-log comparisons. The CSV check matched every receipt to its seed row, compared every seed field outside `company` to `39ef3e1`, and confirmed all 573 domain-to-name assignments. The request check matched the survey results to all boards and verified the per-host rate floor and challenge stops.

GitHub Actions passed in 2 min 11 s. The run passed `go vet`, `staticcheck`, `gosec`, `govulncheck`, `go test -race ./...` with the CI PostgreSQL service, the classifier and extraction checks, company calibration timings, and the Linux amd64 and arm64 builds. GitHub reported a Node.js runtime deprecation annotation for the existing checkout and Go setup actions. [Crawler CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47285063946)

```bash
gh run list --workflow crawler-task.yml --branch task/02f-f-company-names --event push \
  --commit "$(git log -1 --format=%H -- crawler data)" \
  --json headSha,status,conclusion,url
```

Production verification belongs to Release C. After the first authorized release crawl, the orchestrator can run `tools/company-name-count.sql` and spot-check five names in the feed. The task branch contains the data change and test. The production rollout remains pending.

## 02f-f-b — expiry fingerprints and Freespace

- `EnsureBoard` takes the previous name from the upsert and updates exact matches in `jobs.expired_jobs` in the same transaction while holding the company row lock. The first crawl that upserts a renamed company carries its fingerprints forward across platforms with their original timestamps. The audit counted 2,876 fingerprints in production. CI checks the behavior with fixtures. [PostgreSQL 18 upsert return values](https://www.postgresql.org/docs/18/dml-returning.html)
- `TestCompanyRenamePreservesExpiryFingerprints` checks that company and board IDs are stable, both platforms' fingerprints move, another company's fingerprint stays under its own name, and `ApplyBoard` suppresses the repost after the rename.
- Corrected the `afreespace` seed and receipt to **Freespace** using the name confirmed in the audit. The offline comparison verified every board identity field against `cf0d3f2`.
- Local verification used `gofmt`, `git diff --check`, and an offline CSV comparison against `cf0d3f2`. An earlier run caught a missing `wd` argument in two test calls. The corrected branch passed the full crawler suite on `9c4d9d4f12e8880c2920da7b4b69416ada957b5b`, the newest commit touching `crawler/` or `data/`. [Crawler CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47286405560)
