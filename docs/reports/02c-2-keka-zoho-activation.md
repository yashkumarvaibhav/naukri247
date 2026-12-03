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
