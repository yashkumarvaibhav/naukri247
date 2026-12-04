# 02f-c Workday challenge handling and daily cohorts

2026-12-04 · `task/02f-c-curl-workday` · base `45a2974`

## Progress

- Challenge handling, report counts, stable Workday cohorts and change-driven detail fetches are implemented. The crawler uses the Go HTTP client (curl transport deferred, D-090). All 52 Workday rows stay paused. Production warm timings remain unmeasured.
- **521 active boards out of 576 seed rows.** All 101 previously budget-held 02b-lite boards were promoted after the original candidates and receipts were supplied. The 52 Workday pauses and three other inactive rows remain in the seed file.

## Crawler behavior

- A `cf-mitigated` response header at any status, a 403 or 429 in the robots fetch, or an identifiable challenge page on a jobs 403 or 429 closes that host for the current run. The response stops redirects and retries. Boards on that host that were already deferred on an ordinary 429 skip the late pass. A challenge on the first Workday HTTP attempt closes the Workday family for the rest of the run. A later challenge closes its host.
- The stdout summary includes `challenged=N`. The JSON report gives `Platforms.<platform>.Challenged`, `Failures`, `HTTP` status histograms per host and `BoardEffort` request counts and elapsed duration per board. `Challenged` counts affected boards on challenged hosts. Other Workday boards skipped after a first-request challenge use `workday_challenge_stop`. An ordinary 429 still honours `Retry-After`.
- The unfiltered database crawl assigns active Workday boards by a stable hash of their company domain, with a tenant fallback for an absent domain. The UTC slots at 00:00, 08:00 and 16:00 match 05:30, 13:30 and 21:30 IST. Different sites on the same company domain share a cohort. Explicit diagnostic selections and JSONL exports retain their selected active boards.
- All list pages are fetched before details. Migration 017 stores the list signature for each Workday source after a successful detail fetch and records signatures for postings rejected after evaluating their descriptions. Legacy sources start with an empty signature and establish a baseline when eligible. The signature uses the title, source path, location text and bullet fields. It excludes the relative posting-age string. Description-only edits that leave list metadata unchanged are invisible to this comparison. A JSONL-only crawl has no database source history, so it can exercise cold request counting against an explicitly selected active seed.

## Requests and runtime

`TestWorkdayWarmCrawlOnlyFetchesChangedDetails` exercises one board against an HTTP fixture. It asserts three requests on the first run (robots, page, detail), one on the unchanged warm run (page) and two after a title change (page and detail). A second fixture verifies that an unchanged internal-only posting also takes one warm request. The fixtures use a persistent robots cache and supply the previous list signature on warm passes. A separate PostgreSQL test checks persistence when the canonical job has no content change and when a filtered posting leaves the list. Production warm requests per board and live runtimes remain unmeasured.

The 02a host receipt contains 6,912 Workday attempts across 52 hosts, or about 133 per board. Applying the stable cohort assignment to that receipt gives the following estimates at the two-second request-start floor. Responses that take longer, cooldowns and database work add elapsed time. [Host receipt](../../data/research/02a/live-host-results.csv)

- 05:30 IST would contain 20 boards and 3,677 historical attempts, or 7,354 s.
- 13:30 IST would contain 15 boards and 1,253 attempts, or 2,506 s.
- 21:30 IST would contain 17 boards and 1,982 attempts, or 3,964 s.

The 101 promoted boards accounted for 809 confirmed India-tech postings at verification. Their receipts forecast 945 cold requests and 7,547 s of serial runtime allowance. The paused-Workday planning estimate is the 2,894 s observed baseline plus 3,275 s for the first 139 additions and 7,547 s for the next 101. The total is **13,716 s (3 h 48 min 36 s)**, with **3,384 s (56 min 24 s)** of headroom against the 17,100 s deadline. The baseline run had 52 unsuccessful Workday boards. These figures use the 02b-lite planning model and historical receipts. [02b-lite budget basis](02b-lite.md#scheduled-run-impact)

## 02b-lite promotion evidence

- Promoted 47 Greenhouse, 31 Ashby, 14 Workable and nine Zoho Recruit boards. All 101 matched one original candidate and one complete, successful receipt. The source candidate and receipt agreed on case, host, site and provenance. The receipt counts and job types agreed with the ledger. The capitalized Ashby token is `Diagrid`, and all nine Zoho portal names are `Careers`.
- Checked for existing boards and company/domain aliases using the discovery tool's matching rules, including aliases from inactive seeds and from earlier promotions in this batch. Zero rows were excluded. The appended seed rows use ten fields, contain no quotes, and carry the original sources followed by `seeds verify 2026-12-04`. The prior 475 seed rows are byte-for-byte unchanged.
- [Original candidate subset](../../data/research/02b-lite/held-candidates.csv) contains the 101 source rows copied byte for byte. The operator supplied `candidates.csv` and `progress.jsonl` locally. The [outcome ledger](../../data/research/02b-lite/results.csv) changes exactly those 101 rows from `budget` to `promoted`.

## Checks

- Local work used source inspection, `gofmt`, `git diff --check` and offline CSV and JSONL checks against the base seed file, original candidates, verification receipts and outcome ledger. The crawler tests and builds run in GitHub Actions.
- Crawler CI passed in 2 min 28 s on `de07b3311be5941b66abe05d7fea5520351c7665`, the latest commit touching `crawler/` or `data/`. The run passed linting, race tests, classifier and extraction checks, and the Linux amd64 and arm64 builds. [Promotion CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47261791333)
- Crawler CI passed in 2 min 28 s on `86ff54dea71499e32fcf0e0e96c003c5524380ad`, the crawler implementation commit. The run passed vet, staticcheck, gosec, govulncheck, race tests with the PostgreSQL service, classifier and extraction checks, and both Linux builds. [Exact-SHA crawler run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47259907506)
- Migration 017 ran against the GitHub Actions PostgreSQL service. Mudit's server, Azure, cron and deployment were untouched. Pushes targeted only the task branch.
- To locate the crawler check for the newest crawler or data commit, run the following from the worktree.

```bash
gh run list --branch task/02f-c-curl-workday --event push \
  --commit "$(git log -1 --format=%H -- crawler data)" \
  --json headSha,workflowName,status,conclusion,url
```
