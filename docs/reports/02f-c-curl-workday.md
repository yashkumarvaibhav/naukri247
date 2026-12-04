# 02f-c Workday challenge handling and daily cohorts

2026-12-04 · `task/02f-c-curl-workday` · base `45a2974`

## Progress

- Challenge handling, report counts, stable Workday cohorts and change-driven detail fetches are implemented. The crawler uses the Go HTTP client (curl transport deferred, D-090). All 52 Workday rows stay paused. Production warm timings remain unmeasured.
- **420 active boards out of 475 seed rows.** The 101 verified candidates fit the budget with Workday paused. All 101 remain held because their original case-preserving 02b-lite verification rows are absent from Git. The existing 139 promotions and the three other inactive rows are accounted for in the totals.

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

The 101 held receipts total 809 confirmed India-tech postings at verification, 945 forecast cold attempts and a 7,547 s serial runtime allowance under the 02b-lite model. With Workday paused and 420 active boards, the planning estimate is the 2,894 s observed baseline plus 3,275 s for the 139 prior additions, or **6,169 s (1 h 42 min 49 s)**. The baseline run had 52 unsuccessful Workday boards. Adding all 101 held receipts would bring the estimate to **13,716 s (3 h 48 min 36 s)**, leaving **3,384 s (56 min 24 s)** against the 17,100 s deadline. These are planning estimates with Workday paused. [02b-lite budget basis](02b-lite.md#scheduled-run-impact) · [Held receipts](../../data/research/02b-lite/results.csv)

## Boards held for original verification rows

The committed 02b-lite results confirm the verification outcomes. Its `board` field uses `boardKey`, which lowercases tokens and portal names. The 02b-lite report identifies `run02b/final/candidates.csv` and `run02b/receipts/` as the original inputs to promotion. The 02b-lite branch history contains the aggregate inventory and results ledger, and a search of 50 committed data blobs for matching structured platform, token and portal records found only an older Supabase candidate. Commit `0067761` records `supabase` as an earlier candidate. Its original 02b-lite verified row is still missing. The earlier Tekion and Commvault records are for their JSON-LD career sites. Zero rows met the original-case requirement, so there are zero seed additions or outcome changes. Identifiers below are the lowercase audit keys from the ledger. [Original verification commands](02b-lite.md#reproduction-and-checks) · [Outcome ledger](../../data/research/02b-lite/results.csv)

- **Greenhouse (47)** `greenhouse/addepar1`, `greenhouse/agency`, `greenhouse/agoda`, `greenhouse/aidashinc`, `greenhouse/airtrunk`, `greenhouse/alpaca`, `greenhouse/alphagrepsecurities`, `greenhouse/anaplan`, `greenhouse/apexcompanies`, `greenhouse/apexit`, `greenhouse/appdirect`, `greenhouse/appian`, `greenhouse/arcesiumllc`, `greenhouse/arenaclub`, `greenhouse/armorcode`, `greenhouse/ashfieldadvisory`, `greenhouse/asteralabs`, `greenhouse/atariinc`, `greenhouse/aurosglobal`, `greenhouse/avathon`, `greenhouse/axicorpfinancialservicesptyltd`, `greenhouse/b12`, `greenhouse/backblaze`, `greenhouse/banyansoftware`, `greenhouse/baublebar`, `greenhouse/bitgo`, `greenhouse/blackduck`, `greenhouse/blinkhealth`, `greenhouse/bloomreach`, `greenhouse/bottomlinetechnologies`, `greenhouse/brave`, `greenhouse/bridgewater89`, `greenhouse/britive`, `greenhouse/bugcrowd`, `greenhouse/bybit`, `greenhouse/canopytax`, `greenhouse/capco`, `greenhouse/catawiki`, `greenhouse/celonis`, `greenhouse/chainguard`, `greenhouse/charlesriverassociates`, `greenhouse/clearstreet`, `greenhouse/clearviewhealthcarepartners`, `greenhouse/coherehealth`, `greenhouse/commvault`, `greenhouse/conga`, `greenhouse/connectwise`.
- **Ashby (31)** `ashby/adaption`, `ashby/airbound`, `ashby/alan`, `ashby/allwyn-corp`, `ashby/altimate`, `ashby/anagram`, `ashby/anyone-ai`, `ashby/aspora`, `ashby/atlys`, `ashby/atob`, `ashby/augrade`, `ashby/ava-labs`, `ashby/cardboard`, `ashby/certifyos`, `ashby/ciroos`, `ashby/claritypay`, `ashby/clipboard`, `ashby/collinear-ai`, `ashby/composio`, `ashby/cube`, `ashby/cyberhaven`, `ashby/ddn`, `ashby/diagrid`, `ashby/ema`, `ashby/span`, `ashby/supabase`, `ashby/tekion`, `ashby/tempo-xyz`, `ashby/uipath`, `ashby/whitecircle`, `ashby/zapier`.
- **Workable (14)** `workable/ajaia`, `workable/arcsen`, `workable/autofleet`, `workable/avomind`, `workable/awesomemotive`, `workable/blackstone-eit-2`, `workable/bystadium`, `workable/capgemini-insurance`, `workable/careers-at-sleek`, `workable/caxton`, `workable/centralapp`, `workable/civica-uk-ltd-1`, `workable/codeninjapk`, `workable/commercial-lending`.
- **Zoho Recruit (9)** `zohorecruit/careme.zohorecruit.in/careers`, `zohorecruit/cheq.zohorecruit.in/careers`, `zohorecruit/fci-ccm.zohorecruit.in/careers`, `zohorecruit/ganitinc.zohorecruit.in/careers`, `zohorecruit/gladowl.zohorecruit.in/careers`, `zohorecruit/incubyte-incubyte.zohorecruit.in/careers`, `zohorecruit/klodev.zohorecruit.in/careers`, `zohorecruit/prodevans.zohorecruit.in/careers`, `zohorecruit/vigaet.zohorecruit.in/careers`.

## Checks

- Local work used source inspection, `gofmt`, `git diff --check` and CSV checks against the base seed file and committed receipts. The crawler tests and builds run in GitHub Actions.
- Crawler CI passed in 2 min 28 s on `86ff54dea71499e32fcf0e0e96c003c5524380ad`, the latest commit touching `crawler/` or `data/`. The run passed vet, staticcheck, gosec, govulncheck, race tests with the PostgreSQL service, classifier and extraction checks, and both Linux builds. [Exact-SHA crawler run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47259907506)
- Migration 017 ran against the GitHub Actions PostgreSQL service. Mudit's server, Azure, cron and deployment were untouched. Pushes targeted only the task branch.
- To locate the crawler check for the newest crawler or data commit, run the following from the worktree.

```bash
gh run list --branch task/02f-c-curl-workday --event push \
  --commit "$(git log -1 --format=%H -- crawler data)" \
  --json headSha,workflowName,status,conclusion,url
```
