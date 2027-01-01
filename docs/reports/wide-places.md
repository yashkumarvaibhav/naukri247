# Wide places

## Progress

Base 8096240a. Classified 887 supplied rows before design. The first focused Go test failed on undefined WidePlace. The standalone reader uses the same decision as the store. All three workflows passed on code 671de0cabb320f8cc44eca17a155bcdbadf9c7ba. The report-only commit records the evidence below.

505a3cc24a6d703d139c7b6e21f2f559ce6401bb, crawler run 53184010732, lint 164693967818 failed gosec G703 at cmd/naukri247-wide/main.go:21 (os.Open of command argument). Read stdin and detect gzip by header.

505a3cc2 API 53184010687 core 164693967879 was cancelled. Comparing formatter artifact 18419632281 with the commit showed two SQL strings needing reflow in OutageCatalog and Tracker. Corrected both before the format gate.

## What the employer supplied

Read the original export before designing the rules. Re-read the replacement with readable descriptions, verified 887 IDs in order and measured each record once. All 887 old lines were “Location not stated”. The first raw sort was India 327, blank 267, India remote 86, generic remote 45, multiple countries 61, office/company/noise 38, global/region 27, town candidate 15, state 9, nationwide 7, other countries/conflict 5. Reviewing the boundaries moved four multi-country records (three Australia/India and one US/Portugal/India), one online work-from-home record and two APAC Singapore records. These are the reconciled counts.

| Employer field | Jobs | Output on those jobs |
|---|---:|---|
| India or IN, including repeats and mode qualifiers | 326 | 315 India · 11 Remote, India |
| Empty | 267 | 259 unstated · 5 Across India · 1 Remote · 2 cities |
| Remote with India | 82 | 70 Remote, India · 12 India |
| Several countries including India | 65 | 44 India · 21 Remote, India |
| Generic remote or mixed modes | 46 | 38 Remote · 4 Remote, India · 4 unstated |
| Office, company or unusable field | 38 | 36 unstated · 2 India |
| Global or regional scope | 25 | 10 Worldwide · 11 Remote, worldwide · 3 Remote, APAC · 1 Remote |
| Possible town or district | 15 | 11 cities · 4 India |
| State | 9 | 3 Karnataka · 2 Kerala · 1 each Gujarat, Maharashtra, Uttar Pradesh and Haryana, all with India |
| Nationwide | 7 | 6 Across India · 1 Remote, India |
| Overseas or conflicting | 7 | 7 unchanged |
| **Total** | **887** | **581 improved, 306 unchanged** |

New lines in total — 377 India, 107 Remote, India, 40 Remote, 11 Remote, worldwide, 11 Across India, 10 Worldwide, 9 state lines, 3 Remote, APAC and 13 normal cities. The latter are Thrissur (3), Shirwal (2), Ernakulam (2), Margao, Satara, Amaravati, Aurangabad, Ratnagiri and Hyderabad (one each). The last two came from explicit job fields. Existing canonical spellings apply. Sanand and Mundra already exist in the place lists. District references for the additions are [Ernakulam, Kerala](https://ernakulam.nic.in/en/) and [Ratnagiri, Maharashtra](https://ratnagiri.gov.in/en/about-district/).

## Overseas review

No visibility or eligibility action was taken. All these records retained the old line.

| ID | Evidence |
|---|---|
| 55902 | EMEA United Kingdom, Americas United States, APAC Japan |
| 17367, 17368 | Remote - APAC Singapore. Singapore is the only named country. |
| 41038 | United Kingdom followed by conflicting na KA IN |
| 41039, 41040 | USA California followed by conflicting KA IN |
| 41041 | Canada California KA IN, New York NY US and North Carolina NC US |
| 57165, 57166, 57167 | Blank source, foreign location headings only. Redmond and Phoenix, Philadelphia, Guadalajara respectively. |

15160 separately offers Remote - Singapore and Remote - APAC, so the line is Remote, APAC. 43941 contains both a Remote field and a different listing for Kobe City. The source says Remote. No Japanese city or India eligibility is inferred.

Of the 306 unchanged, 259 have empty raw fields. Other fields include an employer name ending in India (21), office addresses or HQ (8), mixed remote options (4), counts or unrelated wording (7), and the seven overseas/conflict fields. A country in a company name, readiness to travel, and a remote option with a required office day do not establish a worksite. Null or inferred mode and remote_scope alone cannot supply geography. The split is a measurement on the supplied employers only.

## How to compare

From the repository root, run the following for the cityless input format. Standard input accepts gzip or plain JSONL. Output is CSV with a header and one row per input record, in order.

```sh
(cd crawler && go run ./cmd/naukri247-wide) < jobs.jsonl.gz > places.csv
```

The reader uses the same filter.WidePlace as the database writer. It assumes the old line is unstated, as specified for both halves. It accepts readable descriptions. It does not open a database.

## Data path and rollout

Migration 059 adds nullable place_line and wide_city. It carries the 054 expiry gate and 057 publication predicates forward. The line is display-only. A checked town becomes a published location and a search city ID. The original canonical locations stay intact for 051 and 056 group identity. A real source city wins. Broad labels never enter locations, search_text, matching, work_mode, country_codes, remote scope, or visibility conditions. Existing list and ranked card queries project the label at their page lookups. Outage exports include the optional field. Older catalogs remain readable. New tracker snapshots retain the line, and empty existing snapshots can read the live published place while available.

Apply 059 before switching the API. On the authorized crawler host use `naukri247 backfill-cities --wide` to preview and add `--apply` to write batches of at most 100 published jobs under the existing writer lock. Refresh with `SELECT jobs.prepare_browse();` and verify `SELECT complete FROM jobs.published_browse_status;` before checking the fast path. The migration marker invalidates stale certification. Normal board applications refresh the employer evidence in the same transaction. Existing saved catalogs must refresh to show the new field. No production commands were run.

## Checks

Laptop — `cd crawler && go test ./internal/filter -run '^TestWidePlaces$'`, the comparison command above on the supplied gzip, a small Python count and ID check, and `git diff --check origin/main`. No local full build, database, browser or suite.

9e1e90029f22a05563c9fc910bf664fb2eef7f33, crawler 53184993039, other 164697196501. TestJudgeCityAliases reported missing Ratnagiri and Ernakulam in JudgeFacts, 217 aliases versus 219. Mirrored both names. Web 53184993005 passed.

9e1e90029f22a05563c9fc910bf664fb2eef7f33, crawler 53184993039, store-2 164697196615. TestMatchingLookupUpgrade at matching_upgrade_test.go:48, TestCutoverReaders at publication_reader_cutover_test.go:193 and TestCutoverMigration at publication_upgrade_test.go:108 detected 059 fields in whole-row 047 comparisons. Compare all original columns and row versions, allowing only the new null values and the specific text columns without column ACLs.

6a697784443b5bc341ec07628892b15498029728, API 53186126448. Core 164702667229, broadReadyPublicationBudget, ConfirmationProbe.select:58 attempted to drop 059 columns when reconstructing the 040 view. Preserved both columns. Connected browser jobs 164702666996, 164702667220, 164702667256 and 164702667267 failed. Logs for prod mobile and dev desktop showed a strict selector matching both company and location. Scoped to the metadata after the heading. Web 53186126490 passed.

6a697784443b5bc341ec07628892b15498029728 crawler 53186126345 store-2 164700801783 and 812082c19ff47d0b5976a4063eff7fe2805d8f20 crawler 53187901049 store-2 164706298923. TestPublishedJobFacts:117 expected the previous column list. TestSharedPreviewCutover:66 and TestSharedPreviewEqualEdits:12 compared pre-059 records with added null fields. Updated the exact public column list and excluded only null additions in the predecessor comparisons. 812082c1 API 53187901037 and web 53187901068 passed.

## Final verification

The [crawler](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53195555821), [API](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53195555866) and [web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53195555815) workflows all returned success for 671de0cabb320f8cc44eca17a155bcdbadf9c7ba. Used `gh run watch <run-id> --interval 60 --exit-status` and verified the head SHA on all three. The single local alias check `cd crawler && go test ./internal/filter -run '^TestJudgeCityAliases$'` also passed.

The [web browser artifact](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53195555815/artifacts/18422814586) contains all six PNG names, wide-card, wide-page and wide-panel with mobile-360 and desktop-1280 suffixes. The standalone web run uses synthetic Coral Finch data and the production rendering functions. Connected mobile and desktop checks use the seeded API, check the pending state before the network response, then check the finished panel and full page. Saved catalog and saved/applied tracker checks passed. Verified artifact filenames, without a manual visual review.

### One unfiltered prepared page

[Store job](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53195555821/job/164730730824), TestBrowseSpeed, disposable 41,853-job fixture. The two EXPLAIN (ANALYZE, BUFFERS, TIMING OFF, FORMAT JSON) calls compare the old page projection and the same query with place_line on the same migrated database. This isolates the cost of adding the field. It is not a production timing comparison.

| Plan node | Rows before / after | Shared hits before / after | Shared reads before / after |
|---|---:|---:|---:|
| Aggregate | 1 / 1 | 13,700 / 13,700 | 0 / 0 |
| Subquery Scan | 21 / 21 | 13,700 / 13,700 | 0 / 0 |
| Sort | 21 / 21 | 13,700 / 13,700 | 0 / 0 |
| Hash Join | 26,308 / 26,308 | 3,100 / 3,100 | 0 / 0 |
| Seq Scan on browse_order | 26,308 / 26,308 | 1,528 / 1,528 | 0 / 0 |

Counts are inclusive by node. The window is 20 cards plus lookahead. The 057 unfiltered measurement was 105.53 ms with 1,125 jobs_pkey probes. No additional list statement. The comparison checks ordinary versus prepared pages and full ordering. TestWideRefresh separately checks successive changes from India to Ernakulam to Gujarat, search IDs, original grouping inputs and prepared city equality. TestBrowseSpeedRollback, TestPublishedJobFacts and TestSharedPreviewCutover passed.

### Remaining limits

No hidden-half data, production migration, live backfill or release was attempted. Production totals and latency remain unmeasured. An expired tracker snapshot with no original location and no remaining published record cannot recover a label. Unknown or ambiguous sites, mixed modes without geography and the foreign records above retain the fallback. Regional labels never expand eligibility.
