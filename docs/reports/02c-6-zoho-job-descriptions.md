# 02c-6 Zoho job descriptions

## Progress

- Branch `task/02c-6-zoho-job-descriptions` starts from audited Ashby `8935ebd` plus Zoho spec `fa36f92`.
- The connector now reads a public detail payload only when the list has no usable description.
- JavaScript `\xNN` escapes above U+007F and UTF-16 surrogate pairs in that payload are decoded as Unicode scalars. A malformed escape does not replace stored text.
- Crawler GitHub Actions passed on `bd2f830` for the first recovery, and on `175ff2f` for the Unicode correction. No live refresh and no deployment were run.

## Implementation

Zoho's public list page stays the source of membership. When `Job_Description` already yields plain text, the listing is stored from that list and no detail request is made. When the list omits it, or the text is only markup, the posting is marked for the existing detail step. That step runs for a new kept listing, a retained listing whose stored description is empty, or a decisions run. It does not run for a listing that already has text unless the list itself has no text and this crawl is in decisions mode.

`Detail` requests `https://{account}.zohorecruit.{com|in}/jobs/{portal}/{id}/{slug}` with the same HTTP client as the list. The client applies the honest user agent, robots policy, per-host delay, Zoho family gate, size cap and challenge stop. The page is accepted only when it contains one `var jobs = JSON.parse('...')` payload, the JSON is a list, and exactly one record has the numeric id that was requested. The description is passed through the existing HTML-to-text converter, which drops script and style. The detail call does not change the id, title, apply URL or dates.

A challenge response closes that host for the run and fails the board before any write. A robots denial, 403, 429 or exhausted retry does the same. An empty, mismatched, repeated or unreadable payload is not a removal: the board is truncated, the previous description is kept, and first-seen stays. A 304 confirms the board and does not open detail pages, so an unchanged list etag cannot fill old empty descriptions.

The signed-in job projection reads `jobs.published_jobs.description`. The shared preview remains `SELECT title, company FROM jobs.published_jobs`. This branch does not change either query.

The single-quoted detail argument is a JavaScript string. `\xNN` is the Unicode scalar U+00NN, so `\xE9` is é and `\xA0` is a non-breaking space, not a raw byte. A `\u` escape is one UTF-16 code unit. A high surrogate and the immediately following low surrogate become one supplementary character. A lone surrogate, a surrogate that is not paired, or a truncated escape rejects the literal. The posting is left unchanged, the same as any other unreadable detail page. Plain text still goes through `htmltext`, which turns the non-breaking space into a normal space and drops script. A doubled backslash still leaves a JSON `\u` escape for the JSON decoder, including a supplementary pair.

## Evidence matrix

Read-only triage on 2026-12-06 around 05:42 IST, live Release G `a049415`. Counts are the affected rows at that check, not a claim that every empty row still has a public description.

| Live job | Employer | Board | Source id | Stored text | Public detail |
|---|---|---|---|---|---|
| 16710 | AgileEngine | `agileengine.zohorecruit.com` / Careers | `248544000265927930` | gzip of empty text | Robots allow `/jobs/`. One public page returned 200 with an embedded `Job_Description`. |
| 16283 | Viga Entertainment Technology | `vigaet.zohorecruit.in` / Careers | `126521000007364873` | zero-character text | Robots allow the public page. It returned 200 with an embedded description. |

Of 319 published Zoho-linked rows, 214 had empty stored text. This branch's seed file has 33 `zohorecruit` rows, including both boards above. CI uses those two source ids on synthetic `.com` and `.in` hosts. The fixture sentences are not the live job text. Each test shows the sentence in the signed-in description column and absent from the title and company preview columns.

## Verification

Tests run in GitHub Actions on this branch. Task pushes use `.github/workflows/crawler-task.yml`, which calls `.github/workflows/crawler.yml`. The crawler job is:

- `go vet ./...`
- `staticcheck ./...`
- `gosec ./...`
- `govulncheck ./...`
- `go test -race ./...` with PostgreSQL 18 (`postgres:18`, database `naukri247`)
- classifier benchmark, extraction sample and company-calibration checks
- `CGO_ENABLED=0` Linux builds for `amd64` and `arm64`

`TestZohoDetailRepairsEmptyDescription` is the database proof. For each host it stores two listings from list text, clears one description without changing its id, shows that a 304 leaves it empty, shows that a 503 leaves it empty, then reads a full list and stores the detail sentence. A later mismatched payload and a later 503 keep that sentence. Canonical id, both first-seen columns and the peer listing stay put.

`TestDetailUnicodeEscapes` is the non-ASCII proof. Its fixture is a single-quoted JSON payload, not live job text. `\xE9` becomes é, `\xA0` becomes a non-breaking space that plain text stores as a normal space, `\u2013` becomes an en dash, and `\uD83D\uDE00` becomes one supplementary character. The script tag is absent from the plain text. The same page is read for the synthetic `.com` and `.in` hosts. `TestDetailKeepsPostingOnBadPayload` refuses a lone surrogate, a low surrogate, a split pair and a truncated `\x` escape, and leaves the saved description in place. This correction was not exercised with a local test suite.

- **Crawler passed** on `bd2f83058cd0739e5d1ec69dc2acb0b5da15c682`.
  [Crawler Actions run 47595720533](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47595720533)
- **Unicode correction passed** on `175ff2fe4a6d46b7a51828863d552718d4d001a8`.
  [Crawler Actions run 47597223421](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47597223421), job `145916950595`, success, about 3m3s. Same crawler job as above: vet, staticcheck, gosec, govulncheck, `go test -race` with PostgreSQL 18, classifier, extraction, calibration, and `linux/amd64` plus `linux/arm64` builds. This report commit does not change `crawler/`.

The first push, `92edf11`, failed in `go test` because pgx cannot prepare two SQL commands at once. `bd2f830` splits those updates. `go vet`, `staticcheck`, `gosec` and `govulncheck` had already passed on the earlier commit. The report commit `727b4d1` does not change `crawler/`.

## Bounded repair plan

Do not run this as part of the branch. It needs a separate production approval after the crawler that contains this fix is the deployed crawler. A 304 will not fill existing empty rows. The one-time repair uses decisions mode so each selected board returns a full list. Normal expiry and the Zoho family gate still apply. A detail failure truncates that board, so it must not be counted as a complete confirmation.

1. After approval, export the visible empty cohort with the read-only query below and a UTC timestamp. Keep distinct board tokens that are both in that export and in the deployed Zoho seed. Copy the original seed rows, unchanged, into a batch file. Record tokens that have empty rows but are not in the seed. Start with one board: `agileengine.zohorecruit.com`, then `vigaet.zohorecruit.in`. Continue in batches of at most five. This branch's seed has 33 Zoho rows; only the empty-description subset is in the campaign.
2. On Mudit's server, inside `~/Crypto_Paper_2/naukri247/`, take `run/crawl.lock` between scheduled passes. Use a 15-minute limit, the deployed binary, and a mode-600 env file that does not contain the Healthchecks URL. Leave the Zoho family gap at its built-in two seconds. The commands assume the approved batch CSV is already in `out/02c-6/`.

   ```bash
   cd ~/Crypto_Paper_2/naukri247
   source env.sh
   refresh_batch=01
   (
     set -eu
     flock -n 9 || exit 3
     umask 077
     refresh_env=$(mktemp "$PWD/out/02c-6/crawler-env.XXXXXXXX")
     trap 'rm -f "$refresh_env"' EXIT
     sed -E '/^[[:space:]]*(export[[:space:]]+)?HEALTHCHECKS_PING_URL[[:space:]]*=/d' \
       config/crawler.env > "$refresh_env"
     unset HEALTHCHECKS_PING_URL
     export NAUKRI247_ENV_FILE="$refresh_env"
     export GOMAXPROCS=2 GOMEMLIMIT=768MiB GLOBAL_CONCURRENCY=1 HOST_CONCURRENCY=1 HOST_RPS=1
     timeout --kill-after=1m 15m nice -n 19 bin/naukri247-crawler crawl \
       --platform zohorecruit --limit 5 --seed "out/02c-6/seed-${refresh_batch}.csv" \
       --decisions "out/02c-6/decisions-${refresh_batch}.csv" \
       --report "out/02c-6/report-${refresh_batch}.json"
   ) 9>run/crawl.lock
   ```

3. Read the JSON report before the next batch. A complete board is one full response that is not truncated and not failed. For the batch, `BoardsFailed` must be 0 and `BoardsOK - BoardsTruncated` must equal the number of planned boards. Description updates are expected. Stop on a timeout, challenge, 403, 429, missing list, truncation, or any new row, merge or expiration. A truncated board kept its previous descriptions and did not confirm removals; reconcile it before retrying that board once. Do not repeat a board that already returned a complete full response.
4. Export the same query after the pilot and after the campaign. Join by the frozen ids. Count recovered text, rows that are still visible but empty, rows that are no longer visible, and any first-seen change. Keep a row empty when the detail page does not return that listing's own description. Record the reports and counts in the separate release evidence.

### Cohort query

Run this with the orchestration runbook's read-only operator connection. `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` is the SHA-256 of an empty description. The public projection defines visibility.

```sql
SELECT p.id, s.source_job_id, b.token, b.site, m.first_seen_at, p.last_checked_at
FROM jobs.published_jobs p
JOIN jobs.jobs j ON j.id = p.id
JOIN jobs.published_matching_jobs m ON m.id = p.id
JOIN jobs.job_sources s ON s.job_id = p.id
JOIN jobs.boards b ON b.id = s.board_id AND b.platform = 'zohorecruit'
WHERE j.description_hash = decode(
  'e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855', 'hex')
ORDER BY p.id, b.token;
```

Compare the exported CSVs by job id, or load them as `zoho_before` and `zoho_after` in an approved scratch database. `description_empty` below follows the same hash. Report distinct visible Zoho-linked ids, how many are empty, and how many of the original empty ids changed first-seen.

```sql
SELECT count(*) AS baseline_empty,
       count(*) FILTER (WHERE a.id IS NOT NULL AND NOT a.description_empty) AS recovered,
       count(*) FILTER (WHERE a.id IS NOT NULL AND a.description_empty) AS still_empty,
       count(*) FILTER (WHERE a.id IS NULL) AS no_longer_visible_zoho_linked,
       count(*) FILTER (
         WHERE a.id IS NOT NULL AND a.first_seen_at IS DISTINCT FROM b.first_seen_at
       ) AS changed_first_seen
FROM zoho_before b
LEFT JOIN zoho_after a ON a.id = b.id;
```
