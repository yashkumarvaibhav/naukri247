# Role labels

## Progress

- 2026-12-25 — Design on task/role-labels from f7a7a62. Reads default off. No deployment.
- Initial design pushed in `92dd3af`. Implementation and CI checks pushed through `d2a1ea2`.
- [First database run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51728117872) at `b8a885f` passed the Go parity package, then the store suite timed out. The dump put the 20,000-job role test at 9m44s in pgx reading the SELECT. No plan was captured. The revised query drives one bounded lookup per published ID. The fixture refreshes statistics for the publication tables after loading as in JobSeed, and an individual pass has a 15s test cancellation deadline in addition to the unchanged 10s assertion.
- Awaiting the two workflows at the latest code commit.

## Design

1. Embed the supplied table in Go and identify each version by its file digest. After the MA-12 writes and run record commit, score all published current vectors again, including on an empty vector pass. Use the signed vector, title tokens and pairs, distinct skills from all three lists and rule labels. Keep the winner and gap for audit. A winning `none` yields no replacement labels.
2. Migration 040 adds a job-keyed table, transactional text invalidation and a nullable final column on the matching view. Use 039's lock timeout and job-write lock. Guard against stale writes and skip identical results. Leave publication and rule data alone.
3. Only `NAUKRI247_READ_ROLES=on` selects replacement labels with a rules fallback. Use one policy for SQL eligibility, Java checks, role points, reasons and cards across ranked searches, All jobs scores and alerts. Derive fields from effective labels. Only Full stack ↔ Backend and Full stack ↔ Frontend earn half. Keep ranked positions on page reads and retain MA-12's text checks.
4. Verify the supplied 60 examples, table contract, migration, refresh, recorded off outputs and enabled paths in existing Actions. Measure two-core refresh and repeat writes at 20,000 jobs, and compare alternating off/on For you searches at that size.

## Recipe and ownership

Only the three supplied files in the input directory were used. The embedded `crawler/internal/roles/role-table.json` is the supplied first fit. Its SHA-256 identifies the fit. The 60 examples are in `testdata/role-parity.json` and are excluded from the binary. They test agreement with that fit, not accuracy against a human evaluation.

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

## Release and way back

These steps are for a later approved release. No migration, crawl, API change or setting was applied to a live system.

1. Leave `NAUKRI247_READ_ROLES` unset. With 039 in place, apply 040 using the crawler owner's usual `migrate` command outside a crawl. The two-second lock timeout rolls the migration back on contention. Retry after the writer or reader finishes. The previous API and crawler can continue to run.
2. Install the new crawler. Run the existing MA-12 `job-vectors --python <interpreter>` command from the crawler directory without a limit. No additional process or schedule is needed. An idle vector pass still fills roles. Check `job-vectors --check` and repeat the normal command with stable inputs to confirm `roles_written=0`.
3. Install the API with reads off. Check representative searches, coverage and latency. After approval, set `NAUKRI247_READ_ROLES=on` and restart the API. The MA-12 settings stay independent. Check Backend and Full stack in both directions, hardware and dual-field cards, personal All jobs scores and alert selection.
4. To revert, unset the setting and restart the API first. That also clears in-memory ranked lists. Leave 040 and the rows in place. An older crawler can run again. To restore an earlier table, deploy the matching crawler binary and run the same fill and check before enabling reads again.

## Verification method

All execution is on GitHub Actions using its ephemeral PostgreSQL service. The laptop was used for editing, reading, formatting, Git and retrieving CI evidence. No local compilation or tests. No live jobs, live accounts, model calls, mail delivery, release, merge or pull request.

- Branch pushes run the unchanged task workflows. Crawler checks include `go vet ./...`, `staticcheck ./...`, `gosec ./...`, `govulncheck ./...`, `go test -race ./...`, the existing verbose samples and Linux amd64/arm64 builds. The verbose measurement runs in the existing `go test -count=1 -v -run '^(TestCompanyLadderCost|TestReclassifyPreviewAndPlan|TestRemoteRelabelBatchPreservesPublicationAndMetadata)$' ./internal/store` step. The RoleRefresh subtest sets GOMAXPROCS to 2 and times the full read, Go computation, guarded writes, commit and statistics refresh, then repeats. This limits Go concurrency. It does not pin the separate database service.
- API verification uses `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify` followed by the existing connected browser checks. Role timing follows the MA-12 comparison. After one warm-up for each mode, alternate six fresh first-page searches per mode against the same 20,000 candidates. Every round checks the count and all 20 card scores. The timed roles are Full stack against Backend, worth ten percentage points less than the exact rules. MA-12 points are off during this measurement. Compare the fastest times and keep all samples visible.
- The parity check compares 1,920 scores at absolute tolerance 0.0005, the ordered picks before removing `none`, and the published labels. Contract tests check the taxonomy, role column order, input order including vocabulary rows not exercised by the examples, vector length and weight dimensions. Missing canonical skill names are nonfatal test logs. On a refit, replace the table and parity examples together and review the ordered vocabulary digest in `TestContract` if its inputs changed.
