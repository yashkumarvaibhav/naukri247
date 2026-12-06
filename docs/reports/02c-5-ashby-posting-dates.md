# 02c-5 Ashby posting dates

## Progress

- Branch `task/02c-5-ashby-posting-dates` starts from Release G `a049415` plus spec `ad5be41`.
- Implementation and regression tests are ready for GitHub Actions.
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

Run the task-branch crawler, API and web workflows in GitHub Actions. The crawler
uses a loopback Ashby fixture and the Actions PostgreSQL service. The API test
covers the actual digest candidate query with an older listing whose recovered
date falls after opt-in. The web test covers the IST date and absent-date copy.

## Bounded production refresh plan

The read-only triage on 2026-12-06 at 05:37 IST found **638 visible Ashby-linked
jobs, 0 dated and 638 undated**. All 638 had source confirmations. This is the
historical baseline. The release operator must collect a fresh baseline and
compare it with the post-run counts once separately authorized.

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
   the configured robots rules, honest user agent, and retry/backoff. The commands
   below assume the operator has created the approved batch CSV in `out/02c-5/`.

   ```bash
   cd ~/Crypto_Paper_2/naukri247
   source env.sh
   refresh_batch=01
   (
     flock -n 9 || exit 3
     umask 077
     export NAUKRI247_ENV_FILE="$PWD/config/crawler.env"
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

For each export, report total visible IDs, dated, undated and last-checked
counts. Join the before and after exports on ID. For each initially undated
ID, count a non-null after date as recovered, a null date on a surviving row
as still undated, and an absent after row as no longer visible Ashby-linked.
Compare `first_seen_at` for matching IDs. New visible IDs appear only in the
after export and are outside the recovery count.
