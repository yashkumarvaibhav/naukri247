# 02c-2 Keka and Zoho Recruit activation

2026-12-03 · `task/02c-2-keka-zoho-activation` · D-082

## Progress

- Integrated dispatch `d3a31e0` into live-main base `76c57e0` as `71b9454`. The integration passed crawler CI before seed activation began.
- Promoted 197 verified boards in `90d266d`. The activation and PostgreSQL fixture tests are in `85ed7ac`;
  `62c43cd` corrects the expected Zoho hostname in the portal fixture and passes the full crawler workflow.
- The branch is for audit. The database backup, migration, crawler update and first production crawl are pending the release handoff below.

## Coverage and expiry

The [copied checkpoint](../../crawler/data/02c-1-lite/2026-12-02-verified.jsonl) is byte-identical to the
2026-12-02 orchestration checkpoint. Its SHA-256 is
`a8ca55de97e81059902f29cd0209f60f6a105cda4ee028338a3ad274db157982`.
Of 709 receipts, 198 were `ok`, each with one confirmed tech witness and a complete list. The
raw totals were 181 Keka, 17 Zoho and 3,688 India listings. Both case spellings of Intelehealth's
careers route had six listings and two India listings. The seed uses its verified default `Careers`
route once. The resulting 197 board rows represent 3,686 observed India listings before the
production tech filters and cross-source deduplication.

The [production seed](../../data/seed_boards.csv) grows from 136 to 333 active rows. All additions use
`verified 2026-12-02` in `how_found`. Keka uses the checkpoint company label. Zoho uses the board's public
title where it identifies a company, and the checkpoint label for a generic title. The India filter still
requires listed India or India-eligible location evidence for these seeds. All 339 empty, 155 dead,
16 robots-denied, and one forbidden receipts remain outside the seed.

An empty Keka or Zoho list records `empty_portal`. A malformed careers response records
`invalid_portal`. Zoho's jobs-section check still applies. Both failures leave the last good jobs,
ETag and missing-run counters alone. A nonempty, complete list can advance the usual two-successful-miss
rule. A partial list cannot advance misses. Zoho reports include the portal name, so a failure is
attributable to the exact route.

The GitHub Actions fixture starts at the public list endpoint and writes through the normal India and
tech filters, extraction and store. It reads one Pune Keka job (5–7 years) and one Bengaluru Zoho job
(4–6 years) from `jobs.published_jobs` and asserts each company, software domain and employer-hosted
apply URL. A repeat crawl preserves the same canonical IDs. Two empty and two malformed responses per
connector preserve the jobs and leave their source miss counters at zero. The store also tests
cross-source requisition deduplication. Structured experience takes precedence over JD text in
extraction v3, and the original structured field is available to `reextract`.

## Pacing and runtime

These were the initial activation settings. The 02f-b section below gives the current settings and projections.

Keka's tenant hosts share one HTTP slot. Zoho's `.com` and `.in` tenants share a different slot.
Each gate stays held through response-body close and enforces at least 1 s between request starts,
including robots, redirects and retries. Stricter per-origin robots delays still apply. A robots policy
is cached per origin for up to 24 hours. A robots fetch failure blocks that origin's jobs for the run.
The existing capped retry policy for 429 and 503 honours both forms of `Retry-After` and applies the
cooldown within that family. A jobs 403 stops the board. Workday keeps its existing family lane,
rotation and pacing. The new lanes run alongside Workday and the ordinary queue.

At 1 s between starts, 181 Keka list calls take about 3 minutes on a warm cache and about 6 minutes
with one robots fetch per board. The equivalent Zoho minimum is about 16 seconds warm or 32 seconds cold.
The selected checkpoint durations sum to 5 min 42 s for Keka and 7 min 40 s for Zoho
(8 min 18 s for all 17 original Zoho rows). Budget roughly **8–10 minutes of concurrent new-family
processing** for the extra coverage based on those observations and the pacing floors. The incremental
wall time depends on whether the new queues finish before the existing queues, plus shared bandwidth,
database writes and any retry cooldowns. The 4 h 45 min deadline and five-hour outer limit stay in place.

## Catalog freshness estimate

The prior 2026-12-03 05:30 IST receipt recorded 45 OK, 40 HTTP 304 and 53 failures. That is at most
85 completions out of 138 scheduled (61.6%, assuming every OK was complete). To compare with the
current seed, hold 85 legacy completions constant out of 136 (62.5%). The new denominator is 333,
so a qualifying run needs **167 total completions**, or **82** from the 197 new boards under that
assumption. The hypothetical undeduplicated 198-board addition would have raised the denominator to 334
with the same 167-completion threshold.

- **Repeat of the selected receipts.** If all selected boards stay complete, 282 of 333 complete (84.7%). Selection
  on one successful observation gives no independent repeat failure estimate.
- **Checkpoint hard-failure scenario.** Keka had 46 of 299 hard failures (15.4%) and Zoho had 126 of 410 (30.7%).
  Applying those rates to the selected seeds gives about 164 new completions and 249 of 333 overall (74.8%),
  assuming the rest complete.
- **Checkpoint non-OK stress case.** Counting every `empty` receipt as unavailable as well gives Keka 118 of 299
  (39.5%) and Zoho 393 of 410 (95.9%). That yields about 110 new completions and 195 of 333 overall (58.6%).
  The checkpoint's `empty` also covers nonempty boards without a qualifying India tech witness, so this is
  a conservative scenario for freshness. The live rule still counts a complete nonempty list with zero kept jobs.

Only an unfiltered, uncancelled run that completes at least half its scheduled boards can advance
`jobs.catalog_status.refreshed_at`. The current production ratio will depend on the first scheduled run,
including truncation and legacy-board outcomes under 02f pacing.

## Release handoff

After the audit, the owner or orchestrator should use the accepted SHA and keep the scheduler from
starting a competing crawl throughout the update. Keep the previous binary and seed pair available.

1. Verify a fresh compressed dump of the **`jobs` schema only** in the approved backup location
   (SPEC BK-3). Record its timestamp and checksum, verify the archive is readable, and confirm the Azure
   restore point. Keep account data and credentials off the helper and out of the receipt.
2. Stage the accepted crawler binary and its matching `data/seed_boards.csv` in the existing helper release
   layout. Source the helper's `env.sh`, use `config/crawler.env` through `NAUKRI247_ENV_FILE`, and preserve
   the stable `ROBOTS_CACHE_DIR`. Stage both files under the scheduled runner's existing lock before
   enabling the new seed.
3. With no crawl running, run the staged binary's `migrate` command as `naukri247_crawler`. Expect
   `migrated schema jobs`. Check `jobs.schema_migrations` for version `010` and confirm the platform
   constraint includes `keka` and `zohorecruit`. Existing 011–016 versions stay recorded.
4. Enable the staged pair and capture the first normal full crawl's `--report` JSON. Check 333 scheduled
   boards, Keka/Zoho board outcomes and reasons, and sample one published listing per platform for company,
   location, experience and its employer apply URL. Check that failed and empty boards preserve job sources.
   Compare the report's complete-success plus 304 count to 167 before expecting the catalog timestamp to advance.
   Record elapsed time and family HTTP metrics against the 4 h 45 min deadline.
5. If the release needs reverting, restore the previous binary and seed pair under the lock. Leave the additive
   platform constraint in place. Any cleanup of newly published observations requires a separate data decision.

## Verification

Local work used Git, source inspection, Python's JSON and CSV readers/writer, `cmp`, `gofmt` and
`git diff --check`. A pattern scan of the added lines found zero private-key markers, known token
prefixes or URLs containing credentials. The checkpoint had zero email-address or Indian phone-number
pattern matches. Tests and builds ran in GitHub Actions. Production execution is pending release.

- Integration `71b9454766b51d5c1b5915a2cfaae86764840b1c`, successful.
  [Crawler Actions](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47168276769)
- Seed `90d266d`, successful.
  [Crawler Actions](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47168928037)
- Initial activation `85ed7acc33e9aaec914c3a0c1ca4ffba31017d2d` failed one fixture assertion.
  The test expected `.in` for a seeded `.com` account.
  [Crawler Actions](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47169547212)
- Corrected activation `62c43cd24a2dd155ac84f78081181392775fe619`, successful. The run passed
  `go vet`, `staticcheck`, `gosec`, `govulncheck`, `go test -race ./...` with the CI PostgreSQL service,
  classifier and extraction checks, and Linux amd64 and arm64 builds.
  [Crawler Actions](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47170163208)

```bash
gh run list --branch task/02c-2-keka-zoho-activation --event push \
  --commit "$(git log -1 --format=%H -- crawler data)" \
  --json headSha,workflowName,status,conclusion,url
```

## 02f-b — Workday rate limits

### Cause and fix

The 2026-12-03 13:30 and 21:30 IST receipts for live SHA `76c57e0` show 47 Workday `robots_429`
failures each, plus four and three `http_429` failures, in about 23 and 22 minutes. The operator
also observed HTTP 200 for isolated Adobe and Autodesk robots requests from the same helper and
user agent at two-second spacing. Five cache files were present. This is consistent with
request-rate throttling. The vendor's sustained limit is unknown.

The live code already paces robots requests. The robots loader calls the same HTTP client and
transport as Workday listings and details. Every `*.myworkdayjobs.com` tenant, including wd1,
wd3, wd5 and wd12, shares one in-process slot and start-to-start limit across clusters. The
slot stays held through body close. `req.Close` avoids transport retries on stale idle
connections. With no `Retry-After`, three inline retries slept **1 s, 2 s and 4 s**. A fourth
429 could still set the family cooldown for 8 s. A robots 429 denied access for that origin
in memory during the run and wrote no persistent cache entry. A one-second family gap plus
those short retries sustained too much traffic for the edge observed in the live receipts.

The new floor is **2 s** across all robots, list, detail and redirect hops within each family.
That halves the Workday start rate to at most 0.5/s while leaving budget for the observed
request volume. Keka and both Zoho domains use independent 2 s gates. A configured Workday
value below 2000 ms is clamped to 2000 ms. A family 429 immediately ends the board attempt and
sets a family-wide cooldown of **at least 15 s**, or the server's longer `Retry-After`.
The 15 s floor spaces out subsequent tenants when the edge offers no recovery time. Existing
robots `Crawl-delay`, request timeouts, user agent and direct connections still apply.

The first pass finishes before the late pass starts. A board deferred on 429 gets up to one
late board attempt inside the existing 4 h 45 min deadline. If the remaining wait exceeds the
configured cap or deadline, the board keeps its recorded first failure. A 429 on robots still
blocks jobs immediately and writes no persistent policy. The late pass clears only in-memory
429-related robots failures, including a hop deferred by a 429 family cooldown. The affected
origin needs a usable robots response before its jobs can be fetched. The same family gate and
cooldown apply during the late pass. Each board contributes one final result to freshness and
failure totals. A deferred detail attempt cannot duplicate JSONL or decision rows on recovery.

### Timing and next run

- **Workday, approximately 51 boards.** The archived 02a receipt has 6,912 attempts across 52
  Workday hosts, including robots, lists, details and retries. At 2 s per start the equivalent
  volume is about **3 h 46 min for 51 boards**, or **3 h 50 min for the 52 active Workday seed
  rows**. This leaves about 55–59 minutes before the deadline at that historical request volume.
  Slow responses, database work and 429 cooldowns use that margin. A warm run with fewer detail
  calls may finish much earlier. [Host request receipt](../../data/research/02a/live-host-results.csv)
- **Keka, 181 boards.** One request per warm board or two per cold board gives about **6 min warm
  or 12 min cold** of starts. Allow approximately **12–18 min** for a cold pass before extended
  cooldowns, using the checkpoint durations and the slower gap.
- **Zoho, 17 verified rows and 16 active boards.** The pacing floor is **about 32 s warm or 1 min cold**
  for either count. Slow portal responses dominate. Budget roughly **8–10 min** before extended
  cooldowns based on the recorded 7 min 40 s across 16 boards and 8 min 18 s across all 17 rows.

The three queues run concurrently, so their durations do not add. Workday sets the critical
path if it approaches the historical request volume. For the first full run, the planning target
is roughly **90% Workday completion** (46 of 51, or 47 of 52) if the edge sustains 0.5 starts/s
and depth stays near the archived volume. The historical 02a comparison is 46 complete of 52
Workday boards, with four robots failures and two partials. The two recent receipts show 50–51
Workday failures, leaving at most two completions against the 52 active seed rows. Sustained
production behaviour at the new rate remains unmeasured. [Historical board outcomes](../../data/research/02a/live-board-results.csv)

Use the resulting `--report` JSON to check the exact scheduled count, final completion ratio,
first-pass deferrals, late recoveries, final failure reasons and wire-level 429 volume.
`OK` includes truncated observations, so subtract `Truncated` when computing completion.

```bash
jq '.Platforms.workday | . + {
  complete: (.OK - .Truncated + .NotModified),
  complete_pct: (100 * (.OK - .Truncated + .NotModified) / .Scheduled)
}' "$report"
jq '[.Failures[]? | select(.Platform == "workday")] |
  group_by(.Reason) | map({reason: .[0].Reason, count: length})' "$report"
jq '[.HTTP | to_entries[] | select(.key | endswith(".myworkdayjobs.com")) |
  (.value.Statuses["429"] // 0)] | add // 0' "$report"
```

### Workday scale check

Each board first requests 20 unfiltered jobs and the facet metadata. If the response lists a
recognizable India country or location facet, the connector starts at offset zero again with
those IDs in `appliedFacets` and paginates the filtered result. If no suitable facet is present,
it reuses the initial page and scans global pages, applying the India filter locally. A
100-page default cap limits list depth. One acquisition therefore costs:

- **Robots** of 0 on a usable cached origin or 1 fresh fetch, plus any redirects or retries.
- **Lists** of 1 unfiltered probe plus up to 100 filtered pages, or up to 100 global pages
  inclusive of the probe. Pages contain 20 postings. For example, 100 filtered results need
  about six list calls, while 1,000 global results without a facet need 50 list calls.
- **Details** of one per new or description-missing India-eligible posting with a kept or
  ambiguous tech title. The crawler also fetches an existing Workday detail if the list and
  stored row still lack the employment type. A `--decisions` run can refetch existing details.

At 2 s per request the 4 h 45 min limit offers about 8,550 start slots per run and 25,650 across
three runs. The 02a mean was **133 attempts per host** (median 61.5, 90th percentile 300, maximum
1,315). At that mean the theoretical ceiling is **64 one-board companies per run, 192 per day**
when spread across three equally loaded cohorts. Reserving 20% of the request budget for
variance, cooldowns and other crawl work gives a planning estimate of **51 per run, 153 per
day**. Multi-board companies consume each board's budget. Caching and fewer detail requests
can raise capacity. Companies with large global fallback lists or many changes lower it.
This estimate uses hypothetical once-daily cohorts. The current scheduler still selects the
eligible boards on each normal run.

### Verification

The fake Workday edge returns 429 for consecutive starts less than 1.5 s apart across wd1 and
wd5. The production 2 s gate completes six robots, list and detail requests with zero 429s.
Other fixtures verify that a family 429 with no header defers immediately, the late pass
re-fetches rate-limited robots before job requests, deadlines prevent an early retry, and a
detail 429 does not duplicate diagnostics. Production verification remains with the owner.

GitHub Actions passed on crawler SHA `48faedaa2ea3670247a309fe348c50e063ab720c`.
The run included vet, staticcheck, gosec, govulncheck, race tests with PostgreSQL, classifier
and extraction checks, and both Linux architecture builds. Local work was limited to
editing, Git, source and receipt inspection, formatting and diff checks. [02f-b crawler Actions](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47171704553)
