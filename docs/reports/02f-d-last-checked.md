# 02f-d — last checked and crawler policy

## Progress

- 2026-12-04. Implemented on `task/02f-d-last-checked` from audited base `8bbd0b6`.
- API and crawler CI passed the release-safety follow-up on `47af9f1`. Web CI passed on its latest revision, `47f38cf`. The original production Worker screenshot set was reviewed in full.
- Release-safety follow-up gates the age rule on the committed backfill. Applying 018 preserves the existing eligible feed.
- The historical dry-run, migration and backfill are Release C owner actions. This branch was verified against CI fixtures.

## Changes

- Migration 018 adds nullable `jobs.boards.last_ok_at` and `jobs.job_sources.last_seen_at`. A complete 200 confirms the retained sources present in the result. A 304 confirms zero-miss sources of the complete stored list. Failed and truncated passes leave confirmation dates untouched. Migration clears old ETags once, and later truncated passes clear that board's ETag before the next request.
- Once the backfill commits, `jobs.published_jobs` uses the newest source confirmation for the canonical job. All jobs, keyword search, For you, counts, detail and public preview use this view or its matching projection. At midnight IST, a job last confirmed more than seven calendar days ago falls out of those reads. A new confirmation republishes the same row. The existing explicit closure path still handles two successful misses.
- The backfill inserts the singleton `jobs.last_checked_backfill` marker in the same transaction as the board and source updates. Migration 018 creates the empty marker table. Until the first successful backfill, the views keep the existing eligibility and return a null confirmation date.
- Signed-in cards and job details show **Last checked N days ago** from day four through day seven. The signed-out preview has the existing title and company fields. The API and edge totals caches discard previous-day entries, and For you snapshots expire at midnight IST or the existing TTL, whichever comes first.
- The packaged fallback evaluates per-job confirmation dates on read. The approved legacy snapshot lacks this field, so an outage leaves it with zero eligible cards and “Live job totals are temporarily unavailable” when no same-day stats are available. CI stamps only its synthetic fixture.
- Public `/bot` uses the brand shell and is linked from the footer. It covers the user agent, public source scope, opt-out, 05:30/13:30/21:30 IST schedule, request rate, challenge handling and contact. The crawler config caps requests at one start per second per host, including when an older scheduler still supplies `HOST_RPS=2`. ATS family gaps still apply. The longer run time under the new cap has no live timing measurement.

## Release C backfill

The owner runs this once the Release C crawler source has been staged inside the server's naukri247 directory. The dry-run can run before migration 018. Plan and apply use the same reports under the scheduled crawl lock. Apply 018 independently and check that the existing feed is still visible. Run the write backfill after approving the plan and before the new API and Worker go live. The age rule activates at the backfill commit. A skipped or failed first backfill leaves the feed in its prior publication mode.

### Prepare historical rosters

Current reports with a complete `BoardEffort` roster need only the JSON. Older reports use an exact `seed-YYYYMMDD-HHMM.csv` for the same run in a separate directory. Use the captured seed CSV for any run whose server seed was locally edited, including the Workday pause. For runs with the committed roster, use the revision recorded in `logs/scheduled/summary.log`. With a copy of that log called `summary.log`, run this in the release Git checkout and place the extracted CSVs in `out/scheduled/legacy-seeds/` on the crawler host.

```bash
mkdir -p naukri247-legacy-seeds
sed -nE 's/.* source=([0-9a-f]{7,40}) log=crawl-([0-9]{8}-[0-9]{4})\.log .*/\2 \1/p' summary.log |
while read -r stamp source_sha; do
  if git cat-file -e "${source_sha}:data/seed_boards.csv" 2>/dev/null; then
    git show "${source_sha}:data/seed_boards.csv" > "naukri247-legacy-seeds/seed-${stamp}.csv"
  fi
done
```

Keep the report and its companion `logs/scheduled/crawl-YYYYMMDD-HHMM.log` together for older reports with only a failure count. The command uses those log outcomes only if their roster and result totals reconcile. A failure with no platform excludes every matching board key in the run. A tenant-only Workday key excludes every matching site. A report with an incomplete or mismatched roster is skipped with a diagnostic.

### Preview, apply and verify

Run the following from the staged release source on the crawler host.

```bash
set -euo pipefail
naukri247_root="$HOME/Crypto_Paper_2/naukri247"
cd "$naukri247_root"
source ./env.sh
export NAUKRI247_ENV_FILE="$naukri247_root/config/crawler.env"
export GOMAXPROCS=2 GOMEMLIMIT=768MiB
(
  cd app/main/crawler
  nice -n 19 go build -trimpath \
    -o "$naukri247_root/bin/naukri247-crawler.02f-d" ./cmd/naukri247
)
naukri247_bin="$naukri247_root/bin/naukri247-crawler.02f-d"
naukri247_backfill=(
  backfill-last-checked
  --reports "$naukri247_root/out/scheduled"
  --legacy-seeds "$naukri247_root/out/scheduled/legacy-seeds"
  --legacy-logs "$naukri247_root/logs/scheduled"
  --report-timezone Asia/Kolkata
)
flock -n "$naukri247_root/run/crawl.lock" nice -n 19 "$naukri247_bin" \
  "${naukri247_backfill[@]}" --dry-run 2>&1 | tee "$naukri247_root/out/last-checked-plan.txt"
awk '/^platform=workday /' "$naukri247_root/out/last-checked-plan.txt"
```

The plan shows UTC run starts and whether each board's time came from a report, an existing stored time, or no evidence. For most paused Workday boards, D-091 expects 2026-12-01 around 21:30 IST through 2026-12-02 IST. For example, 21:30 IST prints as `2026-12-01T16:00:00Z`. Verify the legacy rosters, receipt diagnostics and unexpected `evidence=unknown` rows before applying. Run timestamps come from the minute-level report filename. The command assumes the filename clock was IST. Check the scheduler log offset before using the flag for reports copied from a host with a different clock. The source estimate covers rows already present at that time with no recorded miss. A row first created during that run is eligible for a later confirmed run. With no evidence the command uses `1970-01-01T00:00:00Z`. It preserves later stored board times and existing source confirmations.

Apply the migration from the same shell during the release window.

```bash
flock -n "$naukri247_root/run/crawl.lock" nice -n 19 "$naukri247_bin" migrate
```

Before backfilling, check that the eligible feed is still visible through browse and shared links. On a first rollout, this read-only query from a crawler-role SQL session reports `false` for `cutoff_active`.

```sql
SELECT EXISTS (SELECT 1 FROM jobs.last_checked_backfill) AS cutoff_active,
       count(*) AS currently_published
FROM jobs.published_jobs;
```

Apply the reviewed plan from the same shell. If it fails, investigate and rerun the backfill. The first successful commit turns `cutoff_active` to `true` together with the confirmation timestamps.

```bash
flock -n "$naukri247_root/run/crawl.lock" nice -n 19 "$naukri247_bin" \
  "${naukri247_backfill[@]}" 2>&1 | tee "$naukri247_root/out/last-checked-applied.txt"
```

Compare the Workday lines with the dry-run. Check a Workday-only job in the signed-in UI against the IST date of its newest inferred source. A job with a newer confirmation through another source should use that newer date. In a crawler-role SQL session, this read-only query compares the publication count with the otherwise-eligible jobs.

```sql
SELECT count(*) AS eligible_before_age,
       count(p.id) AS currently_published,
       count(*) - count(p.id) AS hidden_by_confirmation_age
FROM jobs.published_jobs_facts AS f
LEFT JOIN jobs.published_jobs AS p USING (id);
```

For a hidden ID, check the usual unlisted response on its shared URL. Check that the footer link opens `https://naukri247.tech/bot` in a signed-out browser.

## CI and captures from the original implementation

- **API passed** at `47f38cfc664475c9d1050b682279a45b06439148`. This includes migration on isolated PostgreSQL, Java tests, connected dev and production Worker browser suites, the jobs-read and API-down cases, and role isolation. [API run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47291516112)
- **Web passed** at `47f38cfc664475c9d1050b682279a45b06439148`. [Web run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47291516174)
- **Crawler passed** at `e8f060c34d838b4b67bea1991fac43b857062a05`, the latest crawler revision. [Crawler run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47289352724)
- **12 reviewed screenshots** show the job card, standalone job detail and `/bot` in both themes at 360 and 1440 CSS px. Both `/bot` themes also passed the 1920 px overflow check. [Production Worker screenshots](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47291516112/artifacts/15821450508)

The workflows ran the following commands.

- Crawler ran `go vet ./...`, `staticcheck ./...`, `gosec ./...`, `govulncheck ./...`, and `go test -race ./...` against Postgres 18. It then ran the classifier, extraction and calibration selections from `.github/workflows/crawler.yml` and built `./cmd/naukri247` for linux/amd64 and linux/arm64.
- API applied the jobs schema with `go run ./cmd/naukri247 migrate` as the isolated crawler login. It ran `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify` and the connected Worker suites in `.github/workflows/api.yml`.
- Web ran `npm run prepare:fixture`, `npm test`, `npm run typecheck`, `npm run build`, and `npm run test:browser`. It also built the approved release snapshot and checked the production Worker output.

## Release-safety verification

- **Crawler passed** at `47af9f19d3c485ebb673af3382633e26c69d91b3`. CI PostgreSQL upgraded populated 017 fixtures and compared the published browse and matching sets before and after 018. A dry-run and an injected failure at the final marker write preserved the full feed. The committed backfill kept the 2-day and 4-day rows visible and hid the 8-day and unknown rows. [Crawler run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47294060545)
- **API passed** at the same SHA. The 141 Java tests included list, detail, preview and totals before activation. The connected browser suites passed on the second attempt after a CI-only `/isolate` connection reset in the first attempt. [API run, attempt 2](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47294060890/attempts/2)
