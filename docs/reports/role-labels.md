# Role labels

## Progress

- 2026-12-25 · `task/role-labels` · API reads remain **off by default**. No merge or deployment.
- `aea54a1` installed the supplied 2,500-label fit. Its table version is `607aa3b4458eeaf266e40369bb69889182b06c013bf35f0186b5989f956b3155`.
- `b3a207e` isolated the outage fallback test from scheduled refreshes. No product code changed in this follow-up.
- Both task workflows passed on `b3a207e`. The new fit passed parity and all timing limits. All 27 tests in `JobsIntegrationTest` passed.

## Open items

- Merge, rollout and any later decision to enable reads remain with the owner. The [release and rollback steps](#release-and-way-back) leave MA-12 independent.
- Timings use synthetic jobs in Actions. Live performance and independent accuracy on human judgments remain unmeasured. Parity evaluates agreement with the supplied fit.

## Results for the last code commit

Commit `b3a207efd611d865166625dc708cddd00c6c8e6e` on `task/role-labels`.

[Crawler (task) 51738020483](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51738020483) passed. The final fit passed the 60-job parity check for all 1,920 scores within 0.0005 and the exact role picks, the table contract, race tests, database tests, static checks and Linux amd64 and arm64 builds.

| 20,000 published jobs, GOMAXPROCS=2 | Time | Role rows written |
|---|---:|---:|
| First fill | 1.036927 s | 20,000 |
| Unchanged repeat | 0.684000 s | 0 |

Both passes met the 10 s limit. The unchanged pass wrote no role rows.

[API (task) 51738020421](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51738020421) passed, including the final Java formatting comparison. Maven reported 298 tests plus 2 verification tests with zero failures, errors or skips. All 27 tests in `JobsIntegrationTest` ran successfully, with no scheduled refresh warning during the class. The two main connected browser invocations reported 266 passed / 52 skipped and 220 passed / 12 skipped.

| For you, 20,000 candidates | Six first-page times in order (ms) | Fastest (ms) | Median (ms) |
|---|---|---:|---:|
| Off | 1402, 1421, 1441, 1403, 1453, 1399 | 1,399 | 1,412 |
| On | 725, 687, 678, 716, 671, 686 | 671 | 686.5 |

The enabled minimum was 728 ms faster than the disabled minimum, within the limit of 25 ms extra. All six enabled samples were faster. This is an end-to-end comparison that includes the bounded lookup for ranked cards. It does not measure the role join alone.

## Design

1. Embed the supplied table in Go and identify each version by its file digest. After the MA-12 writes and run record commit, score all published current vectors again, including on an empty vector pass. Use the signed vector, title tokens and pairs, distinct skills from all three lists and rule labels. Keep the winner and gap for audit. A winning `none` yields no replacement labels.
2. Migration 040 adds a job-keyed table, transactional text invalidation and a nullable final column on the matching view. Use 039's lock timeout and job-write lock. Guard against stale writes and skip identical results. Leave publication and rule data alone.
3. Only `NAUKRI247_READ_ROLES=on` selects replacement labels with a rules fallback. Use one policy for SQL eligibility, Java checks, role points, reasons and cards across ranked searches, All jobs scores and alerts. Derive fields from effective labels. Only Full stack ↔ Backend and Full stack ↔ Frontend earn half. Keep ranked positions on page reads and retain MA-12's text checks.
4. Verify the supplied 60 examples, table contract, migration, refresh, recorded off outputs and enabled paths in existing Actions. Measure two-core refresh and repeat writes at 20,000 jobs, and compare alternating off/on For you searches at that size.

## Recipe and ownership

The final table and 60 parity jobs came from `input-final/` in the supplied role-label research directory. Commit `aea54a1` replaced both files together and updated the ordered vocabulary digest in `TestContract`. The scoring code and recipe are unchanged. The crawler embeds `crawler/internal/roles/role-table.json`. The parity examples in `crawler/internal/roles/testdata/role-parity.json` stay out of the binary.

| Fit property | First | Final |
|---|---:|---:|
| Training labels, supplied count | 1,500 | 2,500 |
| Title words and pairs | 644 | 1,021 |
| Skills | 728 | 909 |
| Vector dimensions | 384 | 384 |
| Rule labels | 31 | 31 |
| Output columns including `none` | 32 | 32 |
| Gap threshold | 0.15 | 0.15 |

The stored table version is the SHA-256 of the embedded file. The separate ordered vocabulary digest is `603f00dfd54905bdceb1cf244339f723ba7d318154dcde31fa74746a32c90aab`. The parity file SHA-256 is `37795a55964446cfa2fb676c71b337523216948ea30e7d9ab6087addfb50c6d3`.

- Decode the little-endian signed 16-bit weights in vector, title, skill and rule order. Each row has one weight per outcome. Multiply by the table scale once at load time and start each job at the 32 intercepts.
- Divide the 384 signed bytes by their Euclidean norm. Lowercase title tokens match `[a-z0-9+#.]+`. Keep table unigrams and adjacent pairs joined by an underscore, once each, weighted by 1/√k. Use the distinct known skills from required, preferred and duties with weight 0.7/√k. Each group has its own k. Each known rule label gets weight 0.5.
- Take the two highest scores, earlier column first on a tie. Store the best ID and the difference even if only one label survives. Below the fitted gap of 0.15, include the second label. Never publish `none`. A winning `none` stores null labels. A runner-up `none` leaves only the winner.
- CR-6 still controls publication, stored fields and stored rule labels. No profile data goes to the crawler. No changes to the vector model, profile table or point calculation.

## Data and failure handling

Migration 040 retains the matching view's grants, security barrier and existing columns. A unique left join supplies the final nullable `role_labels` column. The API has no direct access to `jobs.job_roles`. Deleting a vector cascades to roles. The 039 text trigger clears the vector, and the 040 vector trigger deletes the prediction in that transaction, including for an old crawler. Replacing a model, recipe, text hash or vector also invalidates the prediction.

The command keeps the vector-run lock through the role step. It commits the normal MA-12 completion record first. A partial vector pass still leaves the old completion time alone. A role error returns a nonzero exit status and the next run retries with the already saved vectors. The role read is independent of how many vectors were filled. It checks publication, model, recipe, bytes and text hash. It compares all four result fields before writing. The bulk upsert takes the transaction job-write lock (247, 13) and verifies the job row's xmin and the vector revision from the read. A concurrent edit skips that result until the next pass. The upsert also rejects identical rows. Only a changed batch needs ANALYZE. The no-write requirement applies to role rows. MA-12 still renews its finished-run record.

`job-vectors --check` is read-only. Counts share a database snapshot. `with_roles` counts published jobs with a current vector and replacement labels from this binary's table. `without_roles` includes missing vectors, earlier table versions and winning `none` results. The API reads the last available labels until the crawler replaces them, with a rules fallback for null.

## Search behavior

Only the exact environment value `on` enables MA-13 at startup. Off keeps the previous SQL projection and predicates. On, the candidate, card, All jobs scoring and digest queries select the same effective labels. Field membership comes from the profile catalog's taxonomy, including both fields for embedded firmware. With no known labels the stored field remains available. Browsing All jobs still uses the MA-11 page and order. Its optional score uses the saved default. Alert scans apply the same SQL eligibility, role marks and threshold as matching.

Each job label earns 1000 for an exact target or 500 for a neighbor, otherwise zero. Divide the sum by the number of distinct known labels with integer truncation. Multiple near targets still count once. An unrestricted search earns 1000, and an opening without known roles keeps MA-1's 500 when a target is set. The reason names the first near pair when no exact pair exists. No synthetic tag is added. Fresh reads of a ranked page retain ID order, reapply visibility and hard filters and update surviving cards with the current labels, reasons, score and band. MA-12 keeps the original points for the same text, otherwise zero.

For a large enabled list, the page read now joins at most 40 ranked IDs to their current rows by primary key first. If at least 21 survive, those include the complete page and its lookahead. Otherwise the read discards the partial answer and seeks through the remaining IDs in one statement. This avoids rejoining roles for the entire ranking to show 20 cards in the common case. The candidate cap, full ranking, cursor positions, filters and disabled read are unchanged.

## Release and way back

These steps are for a later approved release. No migration, crawl, API change or setting was applied to a live system.

1. Leave `NAUKRI247_READ_ROLES` unset. With 039 in place, apply 040 using the crawler owner's usual `migrate` command outside a crawl. The two-second lock timeout rolls the migration back on contention. Retry after the writer or reader finishes. The previous API and crawler can continue to run.
2. Install the new crawler. Run the existing MA-12 `job-vectors --python <interpreter>` command from the crawler directory without a limit. No additional process or schedule is needed. An idle vector pass still fills roles. Check `job-vectors --check` and repeat the normal command with stable inputs to confirm `roles_written=0`.
3. Install the API with reads off. Check representative searches, coverage and latency. After approval, set `NAUKRI247_READ_ROLES=on` and restart the API. The MA-12 settings stay independent. Check Backend and Full stack in both directions, hardware and dual-field cards, personal All jobs scores and alert selection.
4. To revert, unset the setting and restart the API first. That also clears in-memory ranked lists. Leave 040 and the rows in place. An older crawler can run again. To restore an earlier table, deploy the matching crawler binary and run the same fill and check before enabling reads again.

## Outage fallback test isolation

In [main run 51727768029, attempt 1](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51727768029/attempts/1) at `f7a7a62`, the API log shows a `scheduling-2` refresh warning during `JobsIntegrationTest` and a false result at line 433. The old test enabled Spring's shared catalog and redirected its directory. A scheduled call could therefore compete with a manual refresh for the same file. The warning alone does not identify a lock holder.

[JobsIntegrationTest.java, lines 356–365](../../api/src/test/java/tech/naukri247/accounts/JobsIntegrationTest.java#L356) now constructs a private `OutageCatalog` with the test's PostgreSQL data source, transaction manager and JUnit temporary directory. It also constructs a tracker and jobs controller with that instance. The test leaves the scheduled bean's enabled flag, directory and cache untouched. Neither the private catalog nor the restart object is registered as a Spring bean. Only the test invokes `refresh()` on that private directory. The restart and concurrent readers only call `latest()`. Consequently [the scheduled method](../../api/src/main/java/tech/naukri247/accounts/OutageCatalog.java#L122) has no path to the fixture's `refresh.lock`, even if it fires during a manual refresh. No retry, delay, global scheduling change or product change was added.

The authenticated success request uses standalone Spring MockMvc with the real controller and cookie. With both SELECT grants revoked it checks HTTP 200 and the entire response body against the saved export containing job 9001. This request bypasses the running server's filter chain. The signed-out 401 and session 200 requests still use that server. The real tracker still checks hide during the outage and rejection after the hold. Fence mismatch, restart, concurrent reads and permission cleanup remain covered.

## Verification method

All execution is on GitHub Actions using its ephemeral PostgreSQL service. The laptop was used for editing, reading, formatting, Git and retrieving CI evidence. No local compilation or tests. No live jobs, live accounts, model calls, mail delivery, release, merge or pull request.

- Branch pushes run the unchanged task workflows. Crawler checks include `go vet ./...`, `staticcheck ./...`, `gosec ./...`, `govulncheck ./...`, `go test -race ./...`, the existing verbose samples and Linux amd64/arm64 builds. The verbose measurement runs in the existing `go test -count=1 -v -run '^(TestCompanyLadderCost|TestReclassifyPreviewAndPlan|TestRemoteRelabelBatchPreservesPublicationAndMetadata)$' ./internal/store` step. The RoleRefresh subtest sets GOMAXPROCS to 2 and times the full read, Go computation, guarded writes, commit and statistics refresh, then repeats. This limits Go concurrency. It does not pin the separate database service.
- API verification uses `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify` followed by the existing connected browser checks. Role timing follows the MA-12 comparison. After one warm-up for each mode, alternate six fresh first-page searches per mode against the same 20,000 candidates. Every round checks the count and all 20 card scores. The timed roles are Full stack against Backend, worth ten percentage points less than the exact rules. MA-12 points are off during this measurement. Compare the fastest times and keep all samples visible.
- The parity check compares 1,920 scores at absolute tolerance 0.0005, the ordered picks before removing `none`, and the published labels. Contract tests check the taxonomy, role column order, input order including vocabulary rows not exercised by the examples, vector length and weight dimensions. Missing canonical skill names are nonfatal test logs. On a refit, replace the table and parity examples together and review the ordered vocabulary digest in `TestContract` if its inputs changed.

## Earlier implementation history

- 2026-12-25 — Design on task/role-labels from f7a7a62. Reads default off. No deployment.
- Initial design pushed in `92dd3af`. Implementation and CI checks pushed through `d2a1ea2`.
- [First database run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51728117872) at `b8a885f` passed the Go parity package, then the store suite timed out. The dump put the 20,000-job role test at 9m44s in pgx reading the SELECT. No plan was captured. The revised query drives one bounded lookup per published ID. The fixture refreshes statistics for the publication tables after loading as in JobSeed, and an individual pass has a 15s test cancellation deadline in addition to the unchanged 10s assertion.
- [Crawler run at d2a1ea2](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51729963673) passed in 927 ms for the role fill and 602 ms on the repeat. [API run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51729963716) failed the 25 ms check. The quickest of six pages took 986 ms off and 1,029 ms on, an extra 43 ms. The other 296 tests passed.
- `acbeafb` bounds the page read after ranking and adds a disappearing-window test and a trigger rollback test. The workload and timing limits are unchanged.
- The [API check for acbeafb](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51730900104) passed all tests including timing (1,476 ms off and 722 ms on), then failed the final source formatting comparison. The [crawler](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51730900133) passed. Applied the Java source from the CI formatting artifact and aligned the SQL in the crawler in `539f977`. Earlier superseded runs were cancelled by the task workflows.
- The first fit passed both workflows at `539f977`. The final fit supersedes those measurements.
