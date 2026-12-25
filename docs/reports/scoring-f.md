# Scoring F (MA-14)

## Progress

- 2026-12-25 — `task/listed-skills` gives every held skill 1000 in the MA-14 sum only. MA-4 ordering and MA-1 (including fallback) keep actual strengths. The alert fixture now uses listed skills alone and still expects 89/83 in both views with only 89 sent.
- Listed Go, Java and React in the combined cards fixture (IDs ending 003, 001, 005, 002) move 96→100, 94→100, 74→87 and 68→82. With Go alone required, active coverage moves 72→77. Recorded MA-1 values stay unchanged.
- Capped-order fixture 004 moves 58→72 ahead of the three 59s and passes minimum 60. Its first page moves 74→87. Across a safety stop the saved first page moves 94→100 and its tail (003, 002, 001) moves 74→87, 58→72, 94→100.
- The 20,000-job MA-14 fixture moves 21→35 for negative meaning and 51±1→65±1 for aligned vectors. MA-1 remains 83.
- [API run 51795942510](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51795942510) passed on `4f7b4e3` (341 tests plus 2 verification tests, no skips, connected browser checks and formatting). The first run on `5abf222` caught an incomplete alert profile and stale benchmark expectations. Both fixture issues are fixed.

- 2026-12-25 — Design on `task/scoring-f` from `dc430a2`. Default off. No rollout.
- Review follow-up in `403293f` (order), `0ade772` (level completion) `15d12ac` (background safety stop) and `8d44bc6` (view permissions test and formatting). See [current results](#results-for-8d44bc6).
- Design pushed in `4af4e94`, crawler in `5377355`, marks in `c46b6f7`, search and alerts in `8330cb6`. Measurement fixture in `df5165d`, optimized scorer in `25cfd9a`, initial verification in `1bfac75`.

## Design

1. Use the existing role pass and shared feature reader for the embedded five-outcome level fit. Store the weighted level on the same guarded row in 040 and append it to the matching view. Share text invalidation, changed-only writes and the job-write lock.
2. Select one scoring policy for each search. With `NAUKRI247_SCORING=2`, require the MA-12 safety checks, level coverage and the extended matching view before using MA-13 roles, the new continuous meaning adjustment, level penalties and the shifted score. Otherwise use MA-1 throughout the search. Keep the older switches independent outside mode 2.
3. Use the shown percentage for bands, filters, cards, personal Browse scores and alerts. Order Best match within each band by the percentage before the 59 cap. Keep the ranked order, full text versions and bounded 40-ID card read already in MA-13. Preserve one scale through paging even if the safety stop changes.
4. Verify the supplied 60 fits and 120 marks, stored row lifecycle, recorded off paths and enabled consumers in Actions. Measure 20,000 jobs with the existing two-core crawler and 384 MiB API fixtures, including the retained paging and reload overlap.

## Calculation and storage

The approved input consists of RECIPE.md and the level fit, 60 level examples and 120 percentage examples. Only the fit ships in the Go binary. Tests use the exact supplied fixtures. No refit, model call or change to the role vocabulary.

The crawler shares the signed-byte normalization, distinct title tokens and pairs, three skill lists and table decoder with MA-13. Its additional two half-weight inputs are `y0` through `y12` (12 or more), or `y?` without a stated minimum, and `l_` followed by rule seniority, or `l_none`. The fit's columns are entry, intern, lead, mid, senior, so their numeric values are 1, 0, 4, 2, 3. Each contributes in proportion to exp(6 × (score − best)). The stored value retains double precision. The table version on the row remains the role fit digest. A new level fit recomputes every level and writes only changed results.

The ranker takes one ready vector generation before choosing SQL filters. MA-12 checks for a recent covered run, a current cache and a usable profile table. In mode 2 the background reader also checks the extended view. No usable generation or profile vector means rule labels and MA-1 throughout that search. An individual missing prediction falls back to stored roles, missing meaning contributes zero, and missing level or missing search years costs zero. The fixed shift still applies to those jobs.

| Part | MA-14 |
|---|---|
| Base | Skills 45, role 20, years 25, place 10, using full credit for held skills |
| Meaning | 250 × (cosine − 0.73), clipped to ±30, replacing standalone 125 and ±15. With no targets, use 0.86 × cosine + 0.169 first |
| Person | Search upper bound, else lower. Years 0, 1, 2–3, 4–5, 6–8, 9+ give levels 0.7, 1.2, 1.7, 2.4, 3.0, 3.6 |
| Cost | Ignore the first 0.6 levels of difference. Subtract 16 per excess level above the person or 12 below |
| Result | Subtract 13. Round half up once, clamp to 0–100, then cap at 59 without employer years |

Use the shown value for band, minimum, Show more, Browse and digest selection. Only Best match within a band uses the rounded pre-cap percentage. It occupies the existing temporary ranking byte and adds no snapshot fields. Equal full percentages retain date and ID order. Keep the role explanation. Add the requested sentence after a newline in the existing experience explanation at a cost of five points or more. This keeps both API consumers on the same text and requires no web or email template change. The client controls whether the newline renders as a line break.

## Level safety stop

Migration 039 records `levels_finished_at`, `level_published_jobs` and `jobs_with_level` on the existing singleton and exposes them through its published state view. Each successful role pass counts published jobs and non-null levels together. A zero-write pass renews the level record. A failure leaves the prior measurement intact even after a successful vector run. A limited first pass can record levels while vector completion remains null. Subsequent vector runs preserve the level denominator, so a change in catalog size cannot rebase the previous measurement.

Only scoring 2 checks both records in the existing background query. Each needs a positive denominator, at least 90% coverage and a completion within 72 hours. Missing either timestamp fails the check. The in-memory deadline uses the earlier completion plus 72 hours, bounded by ten minutes from refresh start. An unavailable generation uses MA-1 throughout a new search, including role filters. Standalone MA-12 and MA-13 retain their previous rules.

## Paging and memory

An old list retains its scale even if the next search must fall back, or if a paused service recovers. MA-14 reads current facts including labels and level. It only reuses the ranked cosine for the same 64-bit text version. A title or description edit invalidates the stored vector and prediction in the same transaction. A later replacement vector cannot put the earlier meaning contribution back on an edited card. The 40-ID lookahead was already present on the base branch. Both enabled paths retry the full seek when at most 20 survive the window.

The MA-12 vector dot product and length are floats. Between 0.5 and 1 their float quotient is an exact multiple of 2⁻²⁴. Below 0.5 the meaning adjustment is already −30 even after the no-role transformation. Above 1 it is +30. Three bytes therefore retain the significant range exactly, including a separate code for no vector. Combined cards always rescore, so those bytes replace the score, band and integer adjustment. Each entry retains 19 bytes of array payload including ID and text version, 9 more than off. That adds 11.52 decimal MB for 64 × 20,000 entries. No list retains a profile or vector generation.

## Release and way back

1. Leave all switches unset. Apply the extended 039 and then 040 through the normal crawler migration command outside a crawl. Neither previous migration may already be installed. A two-second lock timeout rolls the change back.
2. Install the crawler, run the regular unrestricted `job-vectors --python <interpreter>` pass, then `job-vectors --check`. Compare `with_vector` and `with_level` with `published`. Check both timestamps and both coverage ratios in `jobs.published_job_vector_state` before enabling. Each must be within 72 hours and at least 90% covered. Confirm a stable rerun reports `roles_written=0`. A winning `none` can still have a level.
3. Install the API with the switches unset. After owner approval set only `NAUKRI247_SCORING=2` and restart. Wait for the first successful refresh. Check Best match order among capped cards, the 60% minimum, ranked and Browse scores, alert eligibility, coverage and live latency. No change to alert delivery consent or enablement.
4. To return to MA-1, unset the scoring, meaning and role switches and restart the API first. This clears ranked lists. Leave 039, 040 and the derived rows in place. The previous API can run on this view.

## Verification method and first run

Only GitHub Actions ran builds and tests. Branch pushes use the repository's existing task workflows with PostgreSQL 18. Local commands were source and fixture inspection, edits including `gofmt -w`, Git, `gh run watch`, `gh run download` and `gh api` for Actions evidence. Java formatting came from the workflow's source artifact. No live jobs, actual accounts, outbound alerts, merge, pull request, release or deployment.

- The crawler runs `go vet ./...`, `staticcheck ./...`, `gosec ./...`, `govulncheck ./...`, `go test -race ./...`, the existing verbose cost suite and Linux amd64 and arm64 builds. The timed subtest runs in the race suite and again in `go test -count=1 -v -run '^(TestCompanyLadderCost|TestReclassifyPreviewAndPlan|TestRemoteRelabelBatchPreservesPublicationAndMetadata)$' ./internal/store`. It sets GOMAXPROCS to 2, times through commit and statistics refresh, and repeats with the same inputs. This bounds Go concurrency. The PostgreSQL service runs separately.
- The API runs `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify`, followed by connected browser tests and the formatting comparison. The timing fixture uses the existing 20,000-candidate cap, the same public rows in both modes, stated years, three required skills, Full stack versus Backend and a 9.6-point level deduction. One warm-up per setting precedes six alternating samples each. Compare fastest first pages as in MA-12 and MA-13. The measured path includes eligibility, ranking, card reads and response handling. The background vector refresh finishes before the clock starts.
- Heap is the additional retained Java heap in decimal MB against off, using the minimum of four readings after GC. The overlap includes 11,024 replaced entries before compaction, one stalled reader, a full replacement held before commit and 64 independent 20,000-entry lists. It excludes native memory and PostgreSQL. The MA-14 sample uses packed cosines instead of cached scores, bands and integer adjustments.
- [Initial crawler run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51742726968) at `5377355` passed parity but took 11.336490966 seconds for the first fill under the race detector. The 10-second assertion failed. The revised pass prepares unit vectors and title features once, lays out dense weights by outcome for a local sum and splits each batch of at most 256 jobs between two workers. It keeps the same fixture, threshold, lock and write checks. The initial [API run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51743147070) at `8330cb6` passed the marks, search and digest suites before the next code push superseded it.

## Results for 8d44bc6

Last code commit `8d44bc65d6300b43843c3d581c9519623bd0f297`. The review changes keep the formula, level fit and snapshot size unchanged.

- [Crawler 51750668042](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51750668042) passed including the race suite, static checks, PostgreSQL tests and both Linux builds. `TestLevelCompletionSurvivesFailure` injects a zero vector after a good pass. The prior record survives a vector completion followed by a failed role pass. The live count falls to two, an unchanged successful pass renews the measurement and recovery restores three. The API login reads the new fields only via the published state view.
- [API 51750668092](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51750668092/attempts/2) passed two verification tests and 308 Surefire tests with no skips, including 42 matching integration tests. `bestMatchOrdersCappedJobsByFullFitEvenOnLaterPages` checks full percentages 85, 70 and 62 in reverse listing order, all shown at 59 ahead of a stated 58, both on the first page and after twenty stronger jobs. Newest retains listing order. A minimum of 60 excludes all four. `combinedNeedsFreshLevelCoverageButStandaloneMeaningDoesNot` checks missing and expired passes, 89% and 90%, MA-1 fallback including role eligibility, refresh recovery and both directions of the in-memory deadline.

| 20,000 jobs | Result | Limit |
|---|---:|---:|
| Two-core role and level pass including coverage, 20,000 writes | 1.697761033 s | 10 s |
| Repeat including coverage, zero prediction writes | 1.194463287 s | 10 s |
| Fastest For you page, 897 ms off and 504 ms on | −393 ms | ≤40 ms extra |
| Cache with profile table, full load in 139 ms | 9.7 MB | 15 MB |
| Before compaction | 14.06 MB | 15 MB |
| With reload and 64 maximum lists under `-Xmx384m` | 33.86 MB | 35 MB |

On the green attempt, first-page times in order were 915, 898, 911, 897, 902, 899 ms off and 520, 517, 532, 515, 504, 519 ms on. These synthetic results measure the relative CI budget. Live MA-9 latency remains unmeasured.

[API attempt 1](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51750668092/attempts/1) passed the Java suites with fastest pages of 1,891 ms off and 1,020 ms on and a 33.92 MB combined heap increase. It later failed the desktop sign-in check at `web/browser/waiting.spec.ts:127` with `route.continue: Route is already handled!` at `web/browser/ci-test.ts:7`. Rerunning the failed job on the identical commit passed, including both connected browser suites (266 passed / 52 skipped and 220 passed / 12 skipped) and the Java formatting comparison. No browser or sign-in code changed.

## Earlier results for 1bfac75

Original code commit `1bfac75d4a99dbc9716cac9a03e2f1e01fe08111` on `task/scoring-f`.

[Crawler run 51745240668](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51745240668) passed the race suite, database tests, static checks and both Linux builds. The 60 level examples check all 300 column scores and all 60 final levels to absolute tolerance 0.0005. The original 60 role examples and role selection checks also passed. The database tests cover a missing level, an experience and seniority edit, unchanged inputs, text invalidation, rollback and the final published column.

| 20,000 jobs, GOMAXPROCS=2 | Elapsed | Writes | Limit |
|---|---:|---:|---:|
| Roles and levels, initial fill | 2.005834220 s | 20,000 | 10 s |
| Stable repeat | 1.485929804 s | 0 | 10 s |

These values come from the verbose cost run. The separate race run enforces the same limit and prints no duration for passing subtests.

[API run 51745240673](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51745240673) passed all 306 Surefire tests with zero skips, including 40 matching integration tests, 18 alert integration tests and 5 scoring tests. All 120 supplied cases matched both the exact rounded percentage and the exact displayed percentage. Tests check unrestricted roles, no years, one-sided ranges, absent vectors and levels, the 59 ceiling, both penalty explanations, SQL eligibility, stopped and resumed paging, re-scoring edited cards and recorded off outputs with zero optional column reads. The synthetic digest checks an 89% cutoff against 89% and 83% cards, both Strong.

Maven also passed two verification tests, with zero skips. The two main connected browser invocations reported 266 passed and 52 skipped, then 220 passed and 12 skipped. The connected workflow and the final comparison with the CI Java formatter passed.

| For you at the 20,000-candidate cap | Six first pages in order (ms) | Fastest | Median |
|---|---|---:|---:|
| Off | 1957, 1978, 1951, 1947, 1971, 1985 | 1,947 | 1,964 |
| Scoring 2 | 1078, 1061, 1080, 1083, 1062, 1038 | 1,038 | 1,070 |

The difference between minimums was −909 ms against a maximum increase of 40 ms. The enabled path includes the bounded MA-13 card lookup. These timings compare the whole first page and do not isolate the arithmetic. The fastest enabled result here exceeded 800 ms. This is a synthetic Actions comparison and cannot establish the separate MA-9 live-server goal.

| Extra retained heap under `-Xmx384m` | Measured | Limit |
|---|---:|---:|
| Profile table and full vector cache, loaded in 372 ms | 9.7 MB | 15 MB |
| Cache before compaction | 14.05 MB | 15 MB |
| MA-14 with simultaneous replacement and 64 full lists | 33.90 MB | 35 MB |

For comparison, the [preceding API run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51743939880) at `25cfd9a` measured 874 ms off and 512 ms on, a 362 ms reduction, and 33.98 MB combined. Its Java suites passed before a test-only push superseded it. The [preceding crawler](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51743939936) passed at 2.116 s and 1.551 s. Absolute timings vary by runner.

## Open items

No implementation decision is pending. Owner approval, migration, vector and prediction coverage checks and live timings remain release work. Parity checks agreement with the supplied examples. This task did not measure relevance against independent judgments.
