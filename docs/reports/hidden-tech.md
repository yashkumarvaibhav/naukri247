# Hidden tech jobs

## Progress

**Stopped at the enabled search budget.** The fastest enabled search was 434.264 ms against a ceiling of 433.090 ms. No threshold, sampling or query changes were made after the failure. [Main plan](#main-search-plan) and [enabled plan](#enabled-search-plan) are included below.

- 2026-12-25 · `task/hidden-tech` from `bbb0666`. Publication defaults off. No live work.
- `9a24992` adds the Unicode boundary, queue priority and permission tests. `27f789d` checks that a successful rollback restores both predictions and that the subsequent refresh covers just the one shown job in both safety records.
- `3f88c44` excludes returned jobs from saved copies. `5831ed4` moves the gate to the canonical scan. `0b84def` verifies the plan, pins JIT off and measures the staff catalog.
- The single input check after pushing the staff benchmark found only RECIPE.md. Main's MA-13 table and its existing parity fixture remain in use. No new role or lead parity results are claimed.

## Design

1. Extend uninstalled 040 alongside the role table and matching projection. Share the ordinary publication checks with a private candidate read. Keep the existing apply-by behavior for ordinary jobs and enforce it for every returning job. Resolve only tech_unsure with 200 or more characters, a current vector, picked labels and best real score minus none at least 0.2. Derive fields from the union of those labels. Preserve rule data and all dates.
2. Fill shown vectors first, then eligible hidden ones. Score from rule inputs under the existing revision and job-write guards. Measure coverage only over published jobs. Expose read-only preview and status plus transactional switch changes. Use the same decision in preview, admin and publication.
3. Invalidate predictions with the vector. Omit every resolved job from outage exports and preserve the ordinary publication fence and fallback. Check all readers including counts, filters and alerts.
4. Use the existing Actions suites for synthetic lifecycle, concurrent writes, recorded answers and 20,000-job comparisons. Record measurements, release order and rollback here before handoff.

## Implementation

The initial design went up first in `c380447`. The branch extends uninstalled migration 040 because it already creates the per-vector prediction and replaces the matching view. That avoids another full replacement of that view and keeps the eligibility certificate beside the prediction. Apply through the standard transactional migrator. Do not replay 040 against a database with a previous 040 recorded.

### Selection and timing

- The private candidate view factors out 037's common checks. It inherits the facts view's domain, India, remote, unknown location, moderation and board quarantine policy. It retains the confirmation backfill gate and the normal seven or Workday fourteen IST days, then excludes active holds. A closed canonical job disappears. The vector queue and matching require an unexpired or absent apply-by date. The ordinary Browse projection retains main's behavior for that date. The resolver applies it to **every** return.
- Vector batches count Unicode code points of the decoded description, excluding the title. The role pass uses the stored rule labels, even after a return. It stores the best real score minus the score for `none` without rounding, separately from the top-two gap. This also gives a nonpositive lead when `none` wins. The 0.2 cutoff is inclusive. A near second role is retained by the existing MA-13 rule. Both fields apply to embedded firmware and to a mixed pair.
- The prediction trigger checks model, recipe, text hash, bytes and length on write. Both the foreign key and the invalidation triggers are important. A vector deletion cascades. Replacing any checked input deletes the prediction. The 039 title/hash trigger clears the vector first in the same transaction. No search, digest or Browse query needs a lock on the embedding table. These readers must still finish while the background reader is blocked.
- The two completion records are snapshots of shown matching jobs at their respective completion times. Filling a hidden vector cannot inflate their numerator or denominator. A returned job participates after publication. A limited pass retains MA-12's previous finished timestamp. As on main, a failed role pass leaves the committed vector run and previous level measurement in place.
- A switch change takes the same (247, 13) transaction lock as a crawl and reissues revisions for candidate vectors, so the background reader sees the change. The normal incremental refresh can take about a minute. Prediction writes use job xmin and vector revision to reject stale work. A changed unsure prediction with the switch on also announces a vector revision. Neither operation advances the hold revision. An identical switch command is a no-op.
- Published domains and matching subdomains change only for a returned row. CR-6 columns, source information, first-seen, posted, listed and updated timestamps do not change. A returned job can have a higher ID than the last published ID even when old. Exclude resolved rows from the new-jobs banner and digest scan, including that case. Keep the original listing order, score, alert checkpoint policy and templates. Homepage activity receives no new timestamp from a switch or prediction. Public aggregate caches retain their existing expiry windows.

### Saved copies and permissions

The only difference in `OutageCatalog.java` from main is `WHERE NOT resolved_tech` in the export. This keeps returned jobs out of every new file. Switching off, editing the job or losing a prediction cannot leave a previously resolved row in that file. The export schema, payload digest, hold revision and fallback logic remain unchanged. A regular publication hold still invalidates the old copy when the new revision is visible. A switch requires no new export.

The API fixture publishes 24 live jobs including a resolved embedded firmware job. It exports 23, revokes both read grants and reopens the catalog from disk. The saved copy must remain available with an ordinary job and without the resolved one. Revoking the two grants simulates unavailable jobs and revision reads. The test does not shut down PostgreSQL. The existing separate authenticated fallback and ordinary hold tests continue to check session handling, rejection of stale copies and a clean replacement export.

The API still sees only the granted projections. Prediction data on the staff view is limited to the reason, roles and lead for published returns. The catalog distinguishes unpublished jobs from explicit staff hides, which have a separate restore action. Neither the candidate view nor the switch is granted to the API.

## Measurement method

The original [run on 9f6835e](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51763912801) exceeded the public reader budget for lists, search and alerts. That comparison left JIT at the runner default. It also referenced the facts ID and the canonical uncertainty flag in the same predicate. The revised view exposes `j.id` privately as `canonical_id` so both parts of the gate refer to the same scan. An uncorrelated subquery supplies qualifying IDs when enabled. A returned row reads its fields from the private role projection and its labels by role primary key. Ordinary rows use the original fields and labels.

The Actions store fixture uses the 20,000 shown rows from RoleRefresh and 2,900 additional synthetic unsure rows. Of those, 500 qualify. No production total is estimated. A single transaction runs `SET LOCAL jit = off` and asserts `SHOW jit` before constructing the comparison views or measuring any query. The reference reproduces main's 037 Browse, 039 matching with the original 040 label and level join, and 033 staff view. All readers share the same tables and statistics. The transaction rolls back.

The fixture compares ordered off-state public answers, checks the jobs scan with `EXPLAIN ANALYZE`, and verifies 20,500 visible jobs when enabled. Each timing is PostgreSQL planning plus execution time from `EXPLAIN (ANALYZE, TIMING OFF, FORMAT JSON)`. One warm-up precedes five rotating samples per mode. Compare the minima. The list fetches 21 rows, search caps at 20,001 and alerts fetch 200. Staff reads include a 50-row page plus lookahead, an unfiltered total and the Published total. Main's staff Published filter checked only moderation and quarantine, so its count need not match the corrected one.

## Actions results

[Crawler run 51768275216](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51768275216) at `0b84def7b7dc4bbca2723fded0af572e55009a75` failed the enabled search budget in `TestCompanyLadderCost/RoleRefresh/HiddenTech` during `go test -race ./...`. This was the only failing subtest. The workflow stopped before its separate verbose cost run and architecture builds. The earlier rollback assertion failure did not recur. The role and level pass with GOMAXPROCS=2 took 5.538934567 s for 20,000 writes and 4.705557592 s for zero writes, both below 10 s.

The benchmark logged `SHOW jit=off`. All four ordered public comparisons matched main when off. All four off plans had a canonical jobs scan returning 20,000 rows in one loop with 2,900 removed by the scan filter. The separate facts scan still processes its ordinary geography and source checks. The enabled view counted 20,500 jobs. The values below are milliseconds, including planning.

| Reader | Main | Off | On | Off extra | On extra | Allowed extra | Outcome |
|---|---:|---:|---:|---:|---:|---:|---|
| Public counts | 174.652 | 173.802 | 180.804 | −0.850 | 6.152 | 20.000 | Pass |
| Field-filtered list | 187.201 | 190.910 | 193.717 | 3.709 | 6.516 | 20.000 | Pass |
| Search candidates | 412.467 | 428.388 | 434.264 | 15.921 | 21.797 | 20.623 | **Fail on** |
| Alert candidates | 317.252 | 328.326 | 327.257 | 11.074 | 10.005 | 20.000 | Pass |
| Staff list | 198.557 | 397.124 | 413.787 | 198.567 | 215.230 | 300.000 | Pass |
| Staff total | 10.204 | 184.646 | 191.261 | 174.442 | 181.057 | 300.000 | Pass |
| Staff Published count | 54.313 | 188.446 | 192.041 | 134.133 | 137.728 | 300.000 | Pass |

The search increase is 5.285% (21.797 ms). The greater of 20 ms and 5% of 412.467 ms is 20.62335 ms. The miss was 1.17365 ms. The staff list and both totals stayed within their individual 300 ms allowances, so publication reasons remain in the staff view.

The two diagnostic plans below were captured by the test **after** the timed samples. Their individual timings differ from the minima used for the gate. Both plans use a hash join and an external merge sort. In the enabled plan the picks subplan runs once, reads 22,900 role rows and keeps 500. The canonical scan drops 2,400 rows and passes 20,500 into the hold and last-confirmation checks. The keyed subdomain lookup runs 500 times. The search query does not request domains. It sorts 20,500 rows before returning 20,001. Main sorts and returns 20,000. With per-node timing disabled, the plans alone cannot apportion the 21.797 ms between those changes.

## Operator guide for a later approved release

1. Keep the switch off. Confirm that 039 and 040 are absent. Outside a crawl run `naukri247 migrate` through the normal crawler login. The two-second migration lock timeout leaves no partial 040. Verify `naukri247 hidden-tech status`.
2. Install the corresponding crawler, API and Worker while off. Keep all existing mail and scoring settings. Run the unrestricted `naukri247 job-vectors --python <interpreter>`, then `naukri247 job-vectors --check`. Check both safety records. Repeat the unrestricted pass on stable inputs and check for zero changed role rows.
3. Run `naukri247 hidden-tech preview --out <new-private-file.json>`. Review the counts and the UTF-8 JSON array of IDs, titles, companies, roles, fields and leads. The file is created mode 0600 and the command refuses to overwrite it. It always describes the full qualifying set regardless of current setting. Jobs can count in multiple groups. Keep the file outside Git.
4. Only after separate approval run `naukri247 hidden-tech on`. Recheck status, coverage, software and hardware filters, the staff reason, dates and the next private export. Allow existing homepage and coverage caches to expire. Recheck vector and level coverage at the next unrestricted pass. Verify live latency separately.
5. For an immediate rollback run `naukri247 hidden-tech off` and verify status. The committed views immediately withdraw returned jobs. The saved copy already omits them. If reverting binaries, disable the switch before reinstalling an earlier API that lacks the export condition. Leave the additive schema and predictions in place. No rescoring switch or mail setting needs to change.

## Main search plan

```text
Limit (actual rows=20000.00 loops=1)
  Buffers: shared hit=84752, temp read=417 written=418
  ->  Sort (actual rows=20000.00 loops=1)
        Sort Key: baseline_matching_jobs.listed_at DESC, baseline_matching_jobs.id DESC
        Sort Method: external merge  Disk: 3336kB
        Buffers: shared hit=84752, temp read=417 written=418
        ->  Subquery Scan on baseline_matching_jobs (actual rows=20000.00 loops=1)
              Buffers: shared hit=84752
              ->  Hash Join (actual rows=20000.00 loops=1)
                    Hash Cond: (j_2.id = j.id)
                    Buffers: shared hit=84752
                    ->  Nested Loop Left Join (actual rows=20000.00 loops=1)
                          Filter: ((NOT (InitPlan 3).col1) OR (s.last_seen_at IS NOT NULL))
                          Buffers: shared hit=83447
                          InitPlan 3
                            ->  Seq Scan on last_checked_backfill (actual rows=1.00 loops=1)
                                  Buffers: shared hit=1
                          ->  Nested Loop Anti Join (actual rows=20000.00 loops=1)
                                Join Filter: (h.job_id = j_1.id)
                                Buffers: shared hit=3445
                                ->  Hash Join (actual rows=20000.00 loops=1)
                                      Hash Cond: (j_2.id = j_1.id)
                                      Buffers: shared hit=3445
                                      ->  Nested Loop (actual rows=22900.00 loops=1)
                                            Join Filter: (j_2.company_id = c.id)
                                            Buffers: shared hit=2140
                                            ->  Seq Scan on companies c (actual rows=1.00 loops=1)
                                                  Buffers: shared hit=1
                                            ->  Nested Loop Anti Join (actual rows=22900.00 loops=1)
                                                  Join Filter: (m.job_id = j_2.id)
                                                  Buffers: shared hit=2139
                                                  ->  Seq Scan on jobs j_2 (actual rows=22900.00 loops=1)
                                                        Filter: ((domains && '{software_it,hardware_electronics}'::text[]) AND (('IN'::text = ANY (country_codes)) OR (remote_scope = ANY ('{india,apac,worldwide}'::text[])) OR location_unknown) AND ((NOT (ANY (id = (hashed SubPlan 5).col1))) OR (ANY (id = (hashed SubPlan 7).col1))))
                                                        Buffers: shared hit=2139
                                                        SubPlan 5
                                                          ->  Seq Scan on job_sources s_1 (actual rows=22900.00 loops=1)
                                                                Buffers: shared hit=417
                                                        SubPlan 7
                                                          ->  Nested Loop Anti Join (actual rows=22900.00 loops=1)
                                                                Join Filter: (q.board_id = s_2.board_id)
                                                                Buffers: shared hit=417
                                                                ->  Seq Scan on job_sources s_2 (actual rows=22900.00 loops=1)
                                                                      Buffers: shared hit=417
                                                                ->  Seq Scan on board_quarantine q (actual rows=0.00 loops=22900)
                                                                      Filter: active
                                                  ->  Seq Scan on job_moderation m (actual rows=0.00 loops=22900)
                                                        Filter: hidden
                                      ->  Hash (actual rows=20000.00 loops=1)
                                            Buckets: 32768  Batches: 1  Memory Usage: 5256kB
                                            Buffers: shared hit=1305
                                            ->  Seq Scan on jobs j_1 (actual rows=20000.00 loops=1)
                                                  Filter: (NOT tech_unsure)
                                                  Rows Removed by Filter: 2900
                                                  Buffers: shared hit=1305
                                ->  Seq Scan on publication_holds h (actual rows=0.00 loops=20000)
                                      Filter: active
                          ->  Limit (actual rows=1.00 loops=20000)
                                Buffers: shared hit=80001
                                InitPlan 8
                                  ->  Seq Scan on last_checked_backfill last_checked_backfill_1 (actual rows=1.00 loops=1)
                                        Buffers: shared hit=1
                                ->  Sort (actual rows=1.00 loops=20000)
                                      Sort Key: s.last_seen_at DESC
                                      Sort Method: quicksort  Memory: 25kB
                                      Buffers: shared hit=80001
                                      ->  Result (actual rows=1.00 loops=20000)
                                            One-Time Filter: (InitPlan 8).col1
                                            Buffers: shared hit=80001
                                            ->  Nested Loop (actual rows=1.00 loops=20000)
                                                  Join Filter: ((b.id = s.board_id) AND (s.last_seen_at >= (((((statement_timestamp() AT TIME ZONE 'Asia/Kolkata'::text))::date - CASE WHEN (b.platform = 'workday'::text) THEN 14 ELSE 7 END))::timestamp without time zone AT TIME ZONE 'Asia/Kolkata'::text)))
                                                  Buffers: shared hit=80000
                                                  ->  Index Scan using job_sources_job on job_sources s (actual rows=1.00 loops=20000)
                                                        Index Cond: (job_id = j_1.id)
                                                        Index Searches: 20000
                                                        Buffers: shared hit=60000
                                                  ->  Seq Scan on boards b (actual rows=1.00 loops=20000)
                                                        Buffers: shared hit=20000
                    ->  Hash (actual rows=22900.00 loops=1)
                          Buckets: 32768  Batches: 1  Memory Usage: 5974kB
                          Buffers: shared hit=1305
                          ->  Seq Scan on jobs j (actual rows=22900.00 loops=1)
                                Filter: ((apply_by IS NULL) OR (apply_by >= ((statement_timestamp() AT TIME ZONE 'Asia/Kolkata'::text))::date))
                                Buffers: shared hit=1305
                    SubPlan 1
                      ->  Limit (actual rows=3.00 loops=20000)
                            ->  Function Scan on jsonb_array_elements item (actual rows=3.00 loops=20000)
                                  Filter: ((jsonb_typeof(value) = 'string'::text) AND (length((value #>> '{}'::text[])) >= 1) AND (length((value #>> '{}'::text[])) <= 160))
                    SubPlan 2
                      ->  Limit (actual rows=1.00 loops=20000)
                            ->  Function Scan on jsonb_array_elements item_1 (actual rows=1.00 loops=20000)
                                  Filter: ((jsonb_typeof(value) = 'string'::text) AND (length((value #>> '{}'::text[])) >= 1) AND (length((value #>> '{}'::text[])) <= 160))
Planning:
  Buffers: shared hit=21
Planning Time: 2.138 ms
Execution Time: 423.876 ms
```

## Enabled search plan

```text
Limit (actual rows=20001.00 loops=1)
  Buffers: shared hit=90256, temp read=424 written=425
  ->  Sort (actual rows=20001.00 loops=1)
        Sort Key: published_matching_jobs.listed_at DESC, published_matching_jobs.id DESC
        Sort Method: external merge  Disk: 3392kB
        Buffers: shared hit=90256, temp read=424 written=425
        ->  Subquery Scan on published_matching_jobs (actual rows=20500.00 loops=1)
              Buffers: shared hit=90256
              ->  Hash Join (actual rows=20500.00 loops=1)
                    Hash Cond: (j_2.id = j.id)
                    Buffers: shared hit=90256
                    ->  Nested Loop Left Join (actual rows=20500.00 loops=1)
                          Filter: ((NOT (InitPlan 4).col1) OR (s.last_seen_at IS NOT NULL))
                          Buffers: shared hit=87451
                          InitPlan 4
                            ->  Seq Scan on last_checked_backfill (actual rows=1.00 loops=1)
                                  Buffers: shared hit=1
                          ->  Nested Loop Anti Join (actual rows=20500.00 loops=1)
                                Join Filter: (h.job_id = j_1.id)
                                Buffers: shared hit=5449
                                ->  Hash Join (actual rows=20500.00 loops=1)
                                      Hash Cond: (j_2.id = j_1.id)
                                      Buffers: shared hit=5449
                                      ->  Nested Loop (actual rows=22900.00 loops=1)
                                            Join Filter: (j_2.company_id = c.id)
                                            Buffers: shared hit=2140
                                            ->  Seq Scan on companies c (actual rows=1.00 loops=1)
                                                  Buffers: shared hit=1
                                            ->  Nested Loop Anti Join (actual rows=22900.00 loops=1)
                                                  Join Filter: (m.job_id = j_2.id)
                                                  Buffers: shared hit=2139
                                                  ->  Seq Scan on jobs j_2 (actual rows=22900.00 loops=1)
                                                        Filter: ((domains && '{software_it,hardware_electronics}'::text[]) AND (('IN'::text = ANY (country_codes)) OR (remote_scope = ANY ('{india,apac,worldwide}'::text[])) OR location_unknown) AND ((NOT (ANY (id = (hashed SubPlan 8).col1))) OR (ANY (id = (hashed SubPlan 10).col1))))
                                                        Buffers: shared hit=2139
                                                        SubPlan 8
                                                          ->  Seq Scan on job_sources s_1 (actual rows=22900.00 loops=1)
                                                                Buffers: shared hit=417
                                                        SubPlan 10
                                                          ->  Nested Loop Anti Join (actual rows=22900.00 loops=1)
                                                                Join Filter: (q.board_id = s_2.board_id)
                                                                Buffers: shared hit=417
                                                                ->  Seq Scan on job_sources s_2 (actual rows=22900.00 loops=1)
                                                                      Buffers: shared hit=417
                                                                ->  Seq Scan on board_quarantine q (actual rows=0.00 loops=22900)
                                                                      Filter: active
                                                  ->  Seq Scan on job_moderation m (actual rows=0.00 loops=22900)
                                                        Filter: hidden
                                      ->  Hash (actual rows=20500.00 loops=1)
                                            Buckets: 32768  Batches: 1  Memory Usage: 5284kB
                                            Buffers: shared hit=3309
                                            ->  Seq Scan on jobs j_1 (actual rows=20500.00 loops=1)
                                                  Filter: ((NOT tech_unsure) OR (ANY (id = (hashed SubPlan 6).col1)))
                                                  Rows Removed by Filter: 2400
                                                  Buffers: shared hit=3309
                                                  SubPlan 6
                                                    ->  Result (actual rows=500.00 loops=1)
                                                          One-Time Filter: (InitPlan 5).col1
                                                          Buffers: shared hit=2004
                                                          InitPlan 5
                                                            ->  Seq Scan on hidden_tech (actual rows=1.00 loops=1)
                                                                  Buffers: shared hit=1
                                                          ->  Nested Loop (actual rows=500.00 loops=1)
                                                                Buffers: shared hit=2003
                                                                ->  Seq Scan on job_roles r (actual rows=500.00 loops=1)
                                                                      Filter: (eligible_text AND (labels IS NOT NULL) AND (best <> 'none'::text) AND (lead >= '0.2'::double precision) AND (cardinality(array_remove(ARRAY[CASE WHEN (labels && '{software_general,backend,frontend,full_stack,mobile,ai_ml,data_science,data_engineering,data_analytics,devops_cloud,qa_test,security,it_systems,product_management,ui_ux,technical_program,engineering_management,solutions_architecture,devrel_techwriting,embedded_firmware}'::text[]) THEN 'software_it'::text ELSE NULL::text END, CASE WHEN (labels && '{hardware_general,asic_digital_design,design_verification,physical_design,dft,analog_mixed_signal,post_silicon_validation,fpga,embedded_firmware,board_hardware,semiconductor_process,cad_eda}'::text[]) THEN 'hardware_electronics'::text ELSE NULL::text END], NULL::text)) > 0))
                                                                      Rows Removed by Filter: 22400
                                                                      Buffers: shared hit=503
                                                                ->  Index Scan using jobs_pkey on jobs j_3 (actual rows=1.00 loops=500)
                                                                      Index Cond: (id = r.job_id)
                                                                      Filter: (tech_unsure AND ((apply_by IS NULL) OR (apply_by >= ((statement_timestamp() AT TIME ZONE 'Asia/Kolkata'::text))::date)))
                                                                      Index Searches: 500
                                                                      Buffers: shared hit=1500
                                ->  Seq Scan on publication_holds h (actual rows=0.00 loops=20500)
                                      Filter: active
                          ->  Limit (actual rows=1.00 loops=20500)
                                Buffers: shared hit=82001
                                InitPlan 11
                                  ->  Seq Scan on last_checked_backfill last_checked_backfill_1 (actual rows=1.00 loops=1)
                                        Buffers: shared hit=1
                                ->  Sort (actual rows=1.00 loops=20500)
                                      Sort Key: s.last_seen_at DESC
                                      Sort Method: quicksort  Memory: 25kB
                                      Buffers: shared hit=82001
                                      ->  Result (actual rows=1.00 loops=20500)
                                            One-Time Filter: (InitPlan 11).col1
                                            Buffers: shared hit=82001
                                            ->  Nested Loop (actual rows=1.00 loops=20500)
                                                  Join Filter: ((b.id = s.board_id) AND (s.last_seen_at >= (((((statement_timestamp() AT TIME ZONE 'Asia/Kolkata'::text))::date - CASE WHEN (b.platform = 'workday'::text) THEN 14 ELSE 7 END))::timestamp without time zone AT TIME ZONE 'Asia/Kolkata'::text)))
                                                  Buffers: shared hit=82000
                                                  ->  Index Scan using job_sources_job on job_sources s (actual rows=1.00 loops=20500)
                                                        Index Cond: (job_id = j_1.id)
                                                        Index Searches: 20500
                                                        Buffers: shared hit=61500
                                                  ->  Seq Scan on boards b (actual rows=1.00 loops=20500)
                                                        Buffers: shared hit=20500
                    ->  Hash (actual rows=22900.00 loops=1)
                          Buckets: 32768  Batches: 1  Memory Usage: 5974kB
                          Buffers: shared hit=1305
                          ->  Seq Scan on jobs j (actual rows=22900.00 loops=1)
                                Filter: ((apply_by IS NULL) OR (apply_by >= ((statement_timestamp() AT TIME ZONE 'Asia/Kolkata'::text))::date))
                                Buffers: shared hit=1305
                    SubPlan 1
                      ->  Index Scan using job_roles_pkey on job_roles h_1 (actual rows=1.00 loops=500)
                            Index Cond: (job_id = j_2.id)
                            Index Searches: 500
                            Buffers: shared hit=1500
                    SubPlan 2
                      ->  Limit (actual rows=2.93 loops=20500)
                            ->  Function Scan on jsonb_array_elements item (actual rows=2.93 loops=20500)
                                  Filter: ((jsonb_typeof(value) = 'string'::text) AND (length((value #>> '{}'::text[])) >= 1) AND (length((value #>> '{}'::text[])) <= 160))
                    SubPlan 3
                      ->  Limit (actual rows=0.98 loops=20500)
                            ->  Function Scan on jsonb_array_elements item_1 (actual rows=0.98 loops=20500)
                                  Filter: ((jsonb_typeof(value) = 'string'::text) AND (length((value #>> '{}'::text[])) >= 1) AND (length((value #>> '{}'::text[])) <= 160))
Planning:
  Buffers: shared hit=33
Planning Time: 2.685 ms
Execution Time: 430.928 ms
```
