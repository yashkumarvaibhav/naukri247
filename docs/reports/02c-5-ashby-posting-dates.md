# 02c-5 Ashby posting dates

## Progress

- Branch `task/02c-5-ashby-posting-dates` starts from Release G `a049415` plus spec `ad5be41`.
- Implementation and regression tests were pushed at `013fde20457eb9e39ffc36e1dfe66113fb583629`.
- Crawler, web and API GitHub Actions passed. The final API run used `96a7c74`.
- Deployment and the production refresh each await separate approval.

## Implementation

Ashby's public board sends `publishedAt` as the last-publication instant. The
connector parses it as RFC3339, including fractional seconds and UTC offsets.
A successfully parsed `publishedAt` takes precedence over the legacy `publishedDate`
field, which still accepts both dates and timestamps. Empty, invalid and non-string
values are ignored. If both fields provide no usable date, a new or previously
undated listing stays undated. A known canonical date is preserved when the Ashby
response supplies no usable date. [Ashby Job Postings API](https://developers.ashbyhq.com/docs/public-job-posting-api)

The existing content hash omits posting dates. An Ashby full response can now
write a date-only change to the canonical row and search projection in the same
board transaction, including when the description and source content hash match.
The public projection sorts by the recovered instant and the website displays
the IST calendar day. An independently confirmed source still governs freshness,
and digest candidates still use canonical ID and first-seen time.

## Verification

Tests ran in GitHub Actions. The crawler uses a loopback Ashby fixture and the
Actions PostgreSQL service. The two visible fixture jobs go from one dated and
one undated to two dated after a full response. The test confirms the initially
undated row via 304, recovers the date from the same source with an unchanged
description, and verifies public ordering, canonical ID, first-seen and the search
date. After the row ages out in the fixture, a second 304 restores visibility
and retains the recovered date. The API test
uses the actual digest candidate query with an older listing whose recovered
date falls after opt-in. The web test covers the IST date and absent-date copy.

- **Crawler passed.** `go vet ./...`, `staticcheck ./...`, `gosec ./...`,
  `govulncheck ./...`, `go test -race ./...` with PostgreSQL 18, the
  classifier/extraction/calibration checks, and Linux amd64 and arm64 builds.
  [Crawler Actions run 47589732159](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47589732159)
- **Web passed.** `npm test`, type check, production build, browser checks
  and release-gate probe. [Web Actions run 47589732220](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47589732220)
- **API passed.** `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify`,
  role and migration checks, Java formatting, and connected Worker browser checks
  ran on `96a7c7499a0de44319d175d655db31de6a3ca9df`. The Surefire report for
  `AlertPublisherIntegrationTest` recorded 12 tests, zero failures, zero errors
  and zero skips. The prior API run was superseded after the formatting correction.
  [API Actions run 47590227043](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47590227043)

The task branch was pushed with `git push -u origin task/02c-5-ashby-posting-dates`.
`gh run list -R yashkumarvaibhav/naukri247 -c <tested-sha>` and `gh run view`
confirmed the exact run commits. `96a7c74` applies the CI formatter's line wrap
to the API test. `git diff --exit-code 013fde2 96a7c74 -- crawler web data .github`
confirmed the crawler and web runs still cover these trees. Local checks included
Go formatting, `git diff --check` and parsing the refresh command block with `bash -n`.

## Bounded production refresh plan

The read-only triage on 2026-12-06 at 05:37 IST found **638 visible Ashby-linked
jobs, 0 dated and 638 undated**. All 638 had source confirmations. This is the
historical baseline. The production after count is pending. The release operator
must collect a fresh baseline and compare it with the post-run counts once
separately authorized.

1. After the fixed crawler is deployed and the refresh is approved, export the
   visible public cohort with the read-only query below. Select distinct Ashby
   board tokens linked to its undated IDs and intersect them with active Ashby rows
   from the deployed seed. Keep the original, case-preserving rows in a dedicated
   batch seed file. Record uncovered board tokens and their affected count. Start
   with one board, then batches of at most ten, with each selected board attempted
   once per campaign (at most 82 active Ashby seed rows at this branch's baseline).
2. On Mudit's server, use the approved deployed crawler and the regular
   crawler environment inside `~/Crypto_Paper_2/naukri247/`. Acquire the
   scheduled crawler's `run/crawl.lock` between scheduled passes. For each batch,
   use the existing decisions mode, which intentionally omits `If-None-Match`
   so a board can supply a full body. Set a 15-minute wall-clock limit and use
   the configured robots rules, honest user agent, and retry/backoff. Use a
   temporary mode-600 copy of the crawler config without the scheduled
   Healthchecks URL. The commands below assume the operator has created the
   approved batch CSV in `out/02c-5/`.

   ```bash
   cd ~/Crypto_Paper_2/naukri247
   source env.sh
   refresh_batch=01
   (
     set -eu
     flock -n 9 || exit 3
     umask 077
     refresh_env=$(mktemp "$PWD/out/02c-5/crawler-env.XXXXXXXX")
     trap 'rm -f "$refresh_env"' EXIT
     sed -E '/^[[:space:]]*(export[[:space:]]+)?HEALTHCHECKS_PING_URL[[:space:]]*=/d' \
       config/crawler.env > "$refresh_env"
     unset HEALTHCHECKS_PING_URL
     export NAUKRI247_ENV_FILE="$refresh_env"
     export GOMAXPROCS=2 GOMEMLIMIT=768MiB GLOBAL_CONCURRENCY=1 HOST_CONCURRENCY=1 HOST_RPS=1
     timeout --kill-after=1m 15m nice -n 19 bin/naukri247-crawler crawl \
       --platform ashby --limit 10 --seed "out/02c-5/seed-${refresh_batch}.csv" \
       --decisions "out/02c-5/decisions-${refresh_batch}.csv" \
       --report "out/02c-5/report-${refresh_batch}.json"
   ) 9>run/crawl.lock
   ```

3. Check the pilot before advancing. Read each JSON report for complete full
   responses (`BoardsOK - BoardsTruncated`), 304s, failures, challenges and
   inserts, merges or expirations. Require one complete full response per
   planned board before counting it as refreshed. Stop the campaign on a
   timeout, protection/rate error, missing/partial response or unexpected
   catalog churn and reconcile the recorded results. The real crawl applies
   normal source membership and expiry for the selected boards, and the CLI
   also performs routine crawler metadata housekeeping. The scoped run leaves
   the scheduled roster and catalog-wide freshness stamp alone. Use a regular
   conditional read again after the refresh.
4. Export the same public projection after the pilot and campaign. Compare the
   before/after totals and join by the frozen baseline IDs to count recovered
   dates, still-visible undated jobs and jobs no longer visible. Check unchanged
   first-seen for surviving IDs and inspect any visibility loss or new IDs
   separately. Keep rows with no source date unstated. Record reports and counts
   in the separate release evidence.

### Cohort query

Run this using the orchestration runbook's read-only operator connection. Export
the result from each observation with a UTC timestamp. The public projection
defines visibility. The source join supplies Ashby membership and the board
allowlist, and the matching projection supplies canonical first-seen.

```sql
SELECT p.id, p.posted_at, p.last_checked_at, m.first_seen_at,
       array_agg(DISTINCT b.token ORDER BY b.token) AS ashby_boards
FROM jobs.published_jobs p
JOIN jobs.published_matching_jobs m ON m.id = p.id
JOIN jobs.job_sources s ON s.job_id = p.id
JOIN jobs.boards b ON b.id = s.board_id AND b.platform = 'ashby'
GROUP BY p.id, p.posted_at, p.last_checked_at, m.first_seen_at
ORDER BY p.id;
```

Compare the exported CSVs by ID, or use the query below with `ashby_before`
and `ashby_after` in an existing scratch database on an approved host.
For each export, report total visible IDs, dated, undated and confirmed.
Record new visible IDs separately. These are the
cohort reconciliation counts for the original undated IDs.

```sql
SELECT count(*) AS baseline_undated,
       count(a.posted_at) AS recovered,
       count(*) FILTER (WHERE a.id IS NOT NULL AND a.posted_at IS NULL) AS still_undated,
       count(*) FILTER (WHERE a.id IS NULL) AS no_longer_visible_ashby_linked,
       count(*) FILTER (
         WHERE a.id IS NOT NULL AND a.first_seen_at IS DISTINCT FROM b.first_seen_at
       ) AS changed_first_seen
FROM ashby_before b LEFT JOIN ashby_after a ON a.id = b.id
WHERE b.posted_at IS NULL;
```
