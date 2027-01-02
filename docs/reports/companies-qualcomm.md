# Reviewed Eightfold sitemaps

## Progress

- Base 0d1cf1bfe057d56a994c008927f8c0754ccb466e, release-3 run 53263763122 succeeded.
- Tests first at 1332a161f1e3442168329d9ee5541bdd54c420a8. Run 53265979202, crawler / lint job 164955415812 failed with `vet: internal/platform/eightfold/sitemap_test.go:26:13: undefined: parseMap`.
- abdb235a added the reviewed route and durable refusal handling. Follow-up coverage exercises an empty intake store, stale writers, refusal on a detail, API rejection before robots, and preservation of stored place evidence.
- abdb235a24de144787ef672ce3bafd91c69f21f7, run 53266347946, crawler / lint job 164956712022. Staticcheck ST1005 flagged a capitalized error at internal/platform/eightfold/sitemap.go:117:19. Lowercased it.

## Scope and operation

Only saved public responses and synthetic tests were used. The three reviewed indexes name the direct sitemap target, so the worker skips the index. The fixtures trim the 2027-01-02 Qualcomm captures 2, 4 and 5 and the E01/E02 urlsets. The two saved job pages are Qualcomm's. No live page or company row was added.

The map uses the shared XML reader through EOF and the existing greater-than-half drop rule. Per employer it reads at most 40 new or changed records, queued IDs first. A malformed detail remains unconfirmed. A confirmed expired or non-Indian posting is excluded until lastmod changes. An edit without a lastmod change is invisible. The new employers run in UTC slots beginning at 00, 08 and 16 respectively. To extend, add one HTTPS origin, site and slot entry in the reviewed map and a trimmed fixture.

Database crawls store an eightfold-intake marker on the oldest Eightfold board using the Workday compare-and-swap pattern. Review a double refusal before clearing just that site's Refusals entry manually with LoadEightfoldIntake and SaveEightfoldIntake, retaining the pause and all other sites. Database-free diagnostics have only the in-process stop. A refused observation never applies its board. A failed marker write is reported and stops the run's Eightfold queue.

## Verification

Local formatting used `gofmt -w` on edited Go sources and `git diff --check` (also `git diff --cached --check` before commit). Tests and lint run only via the crawler task workflow on push. Use the orchestration `tools/ci-wait.sh <run-id>` to wait. The final SHA and Actions result accompany the handoff so that recording them does not change that SHA.

No seed edit, merge, deployment, live crawl or database operation was performed locally. Candidate rows for a later authorized enrollment follow.

```csv
Qualcomm,qualcomm.com,eightfold,https://careers.qualcomm.com,,qualcomm.com,,false,Reviewed Eightfold sitemap 2027-01-02,
Ericsson,ericsson.com,eightfold,https://jobs.ericsson.com,,ericsson.com,,false,Reviewed Eightfold sitemap 2027-01-02,
Infineon,infineon.com,eightfold,https://jobs.infineon.com,,infineon.com,,false,Reviewed Eightfold sitemap 2027-01-02,
```
