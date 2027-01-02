# Reviewed Eightfold sitemaps

## Progress

- Bangalore MG tests first at 247ad69ac8f491fc364e6b43aa7816f21f7297ae, run 53271309814,
  crawler / other job 164972356658. TestSavedIndiaCountsBeforeTitleFilter got 140/1281
  instead of 148/1281 at sitemap_test.go:100. TestBangaloreSiteTitle at line 108 got
  an empty title for -bangalore-mg and retained "bangalore mg" for -bangalore-mg-india-.

- Base 0d1cf1bfe057d56a994c008927f8c0754ccb466e, release-3 run 53263763122 succeeded.
- Tests first at 1332a161f1e3442168329d9ee5541bdd54c420a8. Run 53265979202, crawler / lint job 164955415812 failed with `vet: internal/platform/eightfold/sitemap_test.go:26:13: undefined: parseMap`.
- abdb235a added the reviewed route and durable refusal handling. Follow-up coverage exercises an empty intake store, stale writers, refusal on a detail, API rejection before robots, and preservation of stored place evidence.
- abdb235a24de144787ef672ce3bafd91c69f21f7, run 53266347946, crawler / lint job 164956712022. Staticcheck ST1005 flagged a capitalized error at internal/platform/eightfold/sitemap.go:117:19. Lowercased it.

- Audit regressions first on 1f8f30c15f38088cb300ed4b5f334fe8db3c727d, run 53268468509.
  The samples job 164963294392 reported an unrelated HiddenTech alerts-off timing
  of 328.081 ms against 328.062 ms at hidden_tech_cost_test.go:205. Similar variance
  appears in run 53089833161. GitHub declined `gh run rerun 53268468509 --failed`
  while the run was active. No benchmark, limit or database changes in this correction.
  The same run failed both new tests. In crawler / other job 164963294353,
  TestIndiaTrailingDashes missed principal-system-applications-engineer-bangalore-india-
  at sitemap_test.go:68. In crawler / crawl job 164963294423, TestEightfoldNewestAcrossWaiting
  requested 42 first instead of 43 and deferred [2 1 43] at eightfold_test.go:172 and 180.

## Scope and operation

Only saved public responses and synthetic tests were used. The three reviewed indexes name the direct sitemap target, so the worker skips the index. The fixtures trim the 2027-01-02 Qualcomm captures 2, 4 and 5 and the E01/E02 urlsets. The two saved job pages are Qualcomm's. No live page or company row was added.

The map uses the shared XML reader through EOF and the existing greater-than-half drop rule. Per employer it reads at most 40 new or changed records, ranking queued IDs and new arrivals together by lastmod, newest first. Equal timestamps retain publisher order. Missing and unreadable timestamps come last in publisher order. The next run ranks outstanding IDs again. Other readers keep their previous order. A malformed detail remains unconfirmed. A confirmed expired or non-Indian posting is excluded until lastmod changes. An edit without a lastmod change is invisible. The new employers run in UTC slots beginning at 00, 08 and 16 respectively. To extend, add one HTTPS origin, site and slot entry in the reviewed map and a trimmed fixture.

Database crawls store an eightfold-intake marker on the oldest Eightfold board using the Workday compare-and-swap pattern. Review a double refusal before clearing just that site's Refusals entry manually with LoadEightfoldIntake and SaveEightfoldIntake, retaining the pause and all other sites. Database-free diagnostics have only the in-process stop. A refused observation never applies its board. A failed marker write is reported and stops the run's Eightfold queue.

## Saved list audit including Bangalore MG

The 2027-01-02 saved XML files supplied the following counts before title triage. The
`places.json` fixture groups every job by its last two decoded slug words, retaining all
trailing dashes. The count test runs the place filter on those suffixes with a neutral title.

| Employer | Saved file | Job addresses | India before title triage |
|---|---|---:|---:|
| Qualcomm | qualcomm4/pages/QCOM4-9a235503.html | 2,131 | 557 |
| Ericsson | try1/pages/E02-58e8aa29.html | 362 | 55 |
| Infineon | try1/pages/E01-29c1c2a3.html | 1,281 | 148 |

Infineon's 148 comprise 71 Bangalore BTP, 8 Bangalore MG, 48 Bangalore, 3 Ahmedabad, 2 Delhi, 2 Pune,
1 Hyderabad and 13 with explicit trailing `-india-`. The last group includes 6 Bangalore BTP,
4 Bangalore, 2 Bangalore MG and 1 Delhi. Trimming final dashes recovers all 13.
Indiana and Indianapolis remain distinct from India.

The saved Infineon addresses for 563808968539638 and 563808971417835 both end in
`-bangalore-mg-india-`. They establish MG as a Bangalore site and are already counted
in the 13 explicit India addresses. The eight additional addresses below end in
`-bangalore-mg` without a country and now qualify for title triage. The reader strips
both Bangalore and the site code from the title. Each job page must still confirm India.

| Job ID | Title from slug |
|---|---|
| 563808972532453 | Senior Engineer Embedded Software Firmware |
| 563808971982001 | Technical Writer |
| 563808972301862 | Staff Specialist Software |
| 563808972123717 | Staff Specialist Software |
| 563808972174974 | Senior Staff Engineer Software |
| 563808972301854 | Staff Engineer Software |
| 563808972321421 | Staff Engineer Design |
| 563808972552013 | Senior Project Manager Project Manager |

The ordering regression starts with 42 waiting IDs in reverse order. New ID 43 must be
read first, then waiting ID 42, then IDs 3 through 40 in publisher order. ID 41 and the
two entries with unusable dates remain waiting after 40 requests.

## Verification

Local formatting used `gofmt -w` on edited Go sources and `git diff --check` (also `git diff --cached --check` before commit). Tests and lint run only via the crawler task workflow on push. Use the orchestration `tools/ci-wait.sh <run-id>` to wait. The final SHA and Actions result accompany the handoff so that recording them does not change that SHA.

No seed edit, merge, deployment, live crawl or database operation was performed locally. Candidate rows for a later authorized enrollment follow.

```csv
Qualcomm,qualcomm.com,eightfold,https://careers.qualcomm.com,,qualcomm.com,,false,Reviewed Eightfold sitemap 2027-01-02,
Ericsson,ericsson.com,eightfold,https://jobs.ericsson.com,,ericsson.com,,false,Reviewed Eightfold sitemap 2027-01-02,
Infineon,infineon.com,eightfold,https://jobs.infineon.com,,infineon.com,,false,Reviewed Eightfold sitemap 2027-01-02,
```
