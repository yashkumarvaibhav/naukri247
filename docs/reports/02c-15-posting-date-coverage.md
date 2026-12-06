# 02c-15 Freshteam, Zoho Recruit and Keka posting dates

## Progress

- Branch `task/02c-15-posting-date-coverage` starts from `2de352578c614cfdb8c60b8e0e25f3250855db05`.
- Parser, detail, crawl and persistence changes started at `76f97365559d00a90676296243edb6b3fe888629`.
- The recovery-flag fix is `0a8671fa9300b0bb13baaa50163ea2193a2c73dc`.
- Crawler GitHub Actions passed on that SHA. The run URL is in Verification.
- A normal crawl no longer adds a detail request for an already-known undated Freshteam or Zoho listing. `--recover-publication-dates` is the bounded pass.
- Production rows, seeds, schedules, merge and release stay outside this task.

## Verified causes

Read-only SQL at **2026-12-06 09:48:34 UTC** (admin login, `sslmode=verify-full`, credential removed after the session) matched the starting observation and added the stored rows that are not in the public projection.

| Platform | Stored | Stored undated | Visible | Visible undated | Visible dated |
|---|---:|---:|---:|---:|---:|
| Freshteam | 137 | 137 | 137 | 137 | 0 |
| Zoho Recruit | 337 | 240 | 324 | 227 | 97 |
| Keka | 1,560 | 3 | 1,560 | 3 | 1,557 |

Every stored job on these three platforms has one source. None share a canonical job with another board. The 13 Zoho rows that are stored but not visible are all undated, all on `go-yubi.zohorecruit.in` (63 stored, 13 hidden, 0 dated).

**Freshteam is a parser defect.** The saved fixture uses a calendar `datePosted` (`2026-11-28`), which `ParseTime` already accepted. Live JobPosting JSON-LD uses a different absolute timestamp. Signed-out pages, after `robots.txt` allowed `/jobs`, returned `datePosted` `2026-03-02 04:52:14 UTC` for go360cloud `fa7ElmBh4sT9` and `2026-01-27 09:32:46 UTC` for nxtwave `IZM4QfSpBhtB`. Neither page had `validThrough`. A sample of one stored job from each of the 12 Freshteam hosts already had a description (477–2,802 bytes), first seen 2026-12-05 and last seen 2026-12-06, so the detail page had been read at insert and the timestamp was dropped. The list cards do not carry a date. After the first insert, a matching list signature skips the detail page, so a parser fix alone would not revisit the stored rows.

**Zoho Recruit is a detail-field defect, and it is board-wide.** All 97 stored dates are UTC midnight (`2024-02-07` through `2026-12-04`), which is what a `YYYY-MM-DD` `Date_Opened` becomes. Eleven boards are entirely undated (240 stored jobs): agileengine 136, go-yubi 63, celworld 14, blue5green 11, cheq 8, beablehealth 2, xapads 2, and one each on bcssarl, incubyte-incubyte, prodevans and vigaet. Twenty-two boards are entirely dated. The public intelehealth list includes `Date_Opened` `2026-09-30` and `2026-10-05`. The public bcssarl list for `7826000000090105` omits `Date_Opened`. Its detail record, in the page's `JSON.parse` payload, includes `Date_Opened` `2024-05-16`. The agileengine detail for `248544000265755385` includes `Date_Opened` `2026-11-19`. `Detail` previously copied the description and ignored that field. `Created_Time` and `Modified_Time` were not present. A 304 returns before the posting loop, so a date on the detail page is not read until a full body arrives.

**Keka is not a format bug.** Real `publishedOn` values are ISO timestamps and are already stored: 1,552 with a clock and 5 at UTC midnight, from `2022-05-23 11:56:28.207Z` to `2026-12-05 08:48:30.7Z`. The three undated stored jobs have non-empty descriptions and dated siblings on the same boards:

| Token | Job | Source id | Last seen (UTC) | Dated siblings |
|---|---:|---|---|---:|
| asteria | 13377 | 145710 | 2026-12-06 08:23:53 | 1 |
| minfy | 13815 | 160824 | 2026-12-06 08:35:08 | 40 |
| winfosolutions | 14369 | 146231 | 2026-12-06 08:47:47 | 20 |

The signed-out active-jobs API, allowed by each host's `robots.txt`, returns `publishedOn` `0001-01-01T00:00:00` and `publishedSinceDays` 739955 for those three ids. Sibling asteria `139034` returns `2026-08-27T04:53:28.6Z`. The same sentinel also appears on asteria `148800` and winfosolutions `145539`, which are not among the three stored undated rows. The year-1 value is a .NET zero, not a publication date. The relative age is not a publication date either. A timezone-less `0001-01-01T00:00:00` already failed `ParseTime`. `0001-01-01T00:00:00Z` would have matched RFC3339, so year 1 is now rejected explicitly.

Public reads used `naukri247-research/0.1 (+https://naukri247.tech/bot; user-initiated via Claude-User)`, checked `robots.txt` first, stayed on the signed-out page or the board's own jobs API, and waited about 1.2 seconds between requests. Every response used here was HTTP 200. None was a challenge page. No login, no `/recruit/v2`, and no crawl was started.

## Implementation

`ParseTime` accepts the Freshteam layout `2006-01-02 15:04:05 UTC` and rejects a year below 2. It still ignores empty text, relative phrases, `16 May 2024`, and a timezone-less year-1 timestamp.

Zoho `Detail` copies `Date_Opened` only when the posting does not already have a date. A list description is left in place. If the detail was required for text and that text is empty, a date filled by the same call is discarded and the existing error is returned, so the stored posting is unchanged.

A normal crawl uses the same detail conditions as before this task. An already-known Freshteam or Zoho listing with no publication date does not add a detail request, so a missing date cannot make every later full crawl repeat that request or turn a complete list into a truncated board. `naukri247 crawl --recover-publication-dates` is the bounded pass. It omits `If-None-Match` and reads one detail page for each already stored Freshteam or Zoho listing whose date is null and whose list did not carry one. Keka's date stays on the list. An ordinary failure of that optional page leaves the board complete and the date unknown. A rate limit, robots denial or challenge still stops the board. A truncated or failed board does not confirm closure. A 304 still returns before the posting loop.

The content hash omits `posted_at`. For these three platforms, a full read writes `jobs.posted_at`, `jobs.updated_at` and `job_search.posted_on` only when the stored date is null and the incoming value parses. A known date is kept when a later response omits the field, repeats a sentinel, or carries a different timestamp, including when the title or description changes. Canonical ids and `first_seen_at` are not rewritten. `last_seen_at` still advances through the normal source confirmation. Digest selection still uses `first_seen_at` (`MatchingJobsRead`). Ashby's replace-when-`publishedAt`-changes rule is unchanged. `listed_at` remains `COALESCE(posted_at, first_seen_at)`, so a filled date changes public ordering and does not change alert newness.

If a recovery detail has no parseable date, that job stays null. A later recovery pass can read it again. A normal crawl does not. There is no negative-cache column.

## Verification

Tests are synthetic and use the normal crawl path against GitHub Actions PostgreSQL. They were not run on the laptop.

- `TestParsePublicationTime` accepts the Freshteam timestamp and a calendar day, and rejects empty text, relative ages, both year-1 forms, a day count, `16 May 2024` and a `GMT` suffix.
- `TestFreshteamPublicationDate` covers the live timestamp, a calendar day, a missing field, `yesterday` and `0001-01-01T00:00:00Z`.
- `TestDetailPublicationDate` keeps list text, fills `2024-05-16` from the detail record, leaves a missing or `16 May 2024` value unknown, and does not replace a list date.
- `TestPublishedOnSentinelStaysUnknown` leaves both year-1 forms unknown and keeps a sibling ISO timestamp.
- `TestPublicationDateNeedsDetail` asks for a Freshteam detail and for a Zoho detail only when the list has no date.
- `TestFreshteamFetchesOnlyNewOrChangedIndiaDetails` keeps a known undated Freshteam listing on its list signature through a repeated ordinary crawl. The recovery flag reads the detail once, and the following ordinary crawl does not.
- `TestFreshteamFullReadFillsNullPublicationDate` stores an undated detail, pins first seen, and leaves that null in place across two ordinary full crawls. An optional detail error during recovery stays a complete observation and does not fill the date. The recovery pass then fills `2026-03-02T04:52:14Z`, leaves the search date `2026-03-02`, and checks the same id, first seen, description and content hash. A later ordinary crawl does not reread the detail. A list-signature change may reread it and must keep the known date. A 429 on the recovery detail stops the board without moving its last confirmation or the stored date.
- `TestZohoDetailFillsNullPublicationDate` leaves a 304 and a later ordinary full list undated, fills `2024-05-16` from the recovery detail without replacing the list description, and keeps that date when a later list omits it and changes the title.
- `TestKekaSentinelStaysUnknownAndRealDateFillsNull` leaves the sentinel unknown through a 304, fills only the null row from a later real `publishedOn`, refuses a different later timestamp, keeps the date when a sentinel arrives with a new description, and keeps it through a following 304. The dated peer is unchanged.

The first implementation passed on `76f97365559d00a90676296243edb6b3fe888629` ([run 47637094120](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47637094120)). That run does not include the recovery-flag fix.

**Crawler passed** for the fix on `0a8671fa9300b0bb13baaa50163ea2193a2c73dc`. `gh run view 47638743108` reports `success` for that SHA. The job `crawler / test` completed in 3m46s: `go vet`, `staticcheck`, `gosec`, `govulncheck`, `go test -race` with PostgreSQL 18, the classifier benchmark, extraction sample, company calibration timings, and Linux amd64 and arm64 builds. [Crawler Actions run 47638743108](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47638743108). API and web workflows did not run. The recovery command block parses with `bash -n`. This report's CI paragraph is a later docs-only commit; `crawler/`, `data/` and `.github/` are unchanged since `0a8671f`.

## Bounded recovery proposal

Do not run this from the task branch. It needs the fixed crawler on the crawl host, a gap between scheduled passes, and a separate approval. It does not change the seed file, the cron entry, or the approved verification batch.

1. Export a fresh read-only baseline first. The 09:48:34 UTC counts above are the diagnosis, not the before-image of a later run. Record visible and stored undated ids, `first_seen_at`, and board tokens.
2. **Freshteam and Zoho Recruit.** A scheduled crawl will not add these detail requests. Use `--recover-publication-dates` on a seed of the boards that are still undated. The flag omits `If-None-Match`, so a Zoho 304 cannot hide the list, and it requests a detail only for a stored Freshteam or Zoho listing whose date is null. Do not use decisions mode: that rereads every Freshteam detail, including listings that already have dates. Start with one board (`bcssarl.zohorecruit.in` has one stored Zoho job; any one Freshteam host is the same size check). Then at most ten boards at a time, under `run/crawl.lock`, with no Healthchecks URL. Keep the original seed rows, including company and domain. Dated Zoho boards are out of the batch. A detail that also omits the date stays unknown. An ordinary detail failure leaves that board complete and the date null. Stop the campaign on a timeout, a protection or rate response, a robots stop, or a truncated board.
3. **Keka.** Do not run a backfill. The three stored nulls are sentinels and stay unknown. `publishedSinceDays` is not turned into a date. A later full body that contains a real `publishedOn` can fill a null without a special job. A 304 will not.

```bash
cd ~/Crypto_Paper_2/naukri247
source env.sh
refresh_batch=01
(
  set -eu
  flock -n 9 || exit 3
  umask 077
  refresh_env=$(mktemp "$PWD/out/02c-15/crawler-env.XXXXXXXX")
  trap 'rm -f "$refresh_env"' EXIT
  sed -E '/^[[:space:]]*(export[[:space:]]+)?HEALTHCHECKS_PING_URL[[:space:]]*=/d' \
    config/crawler.env > "$refresh_env"
  unset HEALTHCHECKS_PING_URL
  export NAUKRI247_ENV_FILE="$refresh_env"
  export GOMAXPROCS=2 GOMEMLIMIT=768MiB GLOBAL_CONCURRENCY=1 HOST_CONCURRENCY=1 HOST_RPS=1
  timeout --kill-after=1m 15m nice -n 19 bin/naukri247-crawler crawl \
    --platform zohorecruit --limit 10 --seed "out/02c-15/seed-${refresh_batch}.csv" \
    --recover-publication-dates \
    --report "out/02c-15/report-${refresh_batch}.json"
) 9>run/crawl.lock
```

The Freshteam batch is the same command with `--platform freshteam` and a seed of the undated Freshteam boards. Stop on a timeout, a protection or rate response, a partial board, or unexpected inserts, merges or expirations. Compare the frozen undated ids afterwards: recovered date, still null, no longer visible, and any changed `first_seen_at`. Leave a null where the source still has no defensible date.

## Out of scope

No production update, seed edit, schedule change, merge or release was made. The scheduled crawl and the approved verification batch were not started, and `run/crawl.lock` was not taken.
