# Scoring F (MA-14)

## Progress

- 2026-12-25 — Design on `task/scoring-f` from `dc430a2`. Default off. No rollout.

- Design pushed in `4af4e94`, crawler in `5377355`, marks in `c46b6f7`, search and alerts in `8330cb6`. Actions verification in progress.

## Design

1. Use the existing role pass and shared feature reader for the embedded five-outcome level fit. Store the weighted level on the same guarded row in 040 and append it to the matching view. Share text invalidation, changed-only writes and the job-write lock.
2. Select one scoring policy for each search. With `NAUKRI247_SCORING=2`, require the MA-12 safety checks and the extended matching view before using MA-13 roles, the new continuous meaning adjustment, level penalties and the shifted score. Otherwise use MA-1 throughout the search. Keep the older switches independent outside mode 2.
3. Use one final percentage and matching reasons for ranking, cards, personal Browse scores and alerts. Keep the ranked order, full text versions and bounded 40-ID card read already in MA-13. Preserve one scale through paging even if the safety stop changes.
4. Verify the supplied 60 fits and 120 marks, stored row lifecycle, recorded off paths and enabled consumers in Actions. Measure 20,000 jobs with the existing two-core crawler and 384 MiB API fixtures, including the retained paging and reload overlap.

## Calculation and storage

The approved input consists of RECIPE.md and the level fit, 60 level examples and 120 percentage examples. Only the fit ships in the Go binary. Tests use the exact supplied fixtures. No refit, model call or change to the role vocabulary.

The crawler shares the signed-byte normalization, distinct title tokens and pairs, three skill lists and table decoder with MA-13. Its additional two half-weight inputs are `y0` through `y12` (12 or more), or `y?` without a stated minimum, and `l_` followed by rule seniority, or `l_none`. The fit's columns are entry, intern, lead, mid, senior, so their numeric values are 1, 0, 4, 2, 3. Each contributes in proportion to exp(6 × (score − best)). The stored value retains double precision. The table version on the row remains the role fit digest. A new level fit recomputes every level and writes only changed results.

The ranker takes one ready vector generation before choosing SQL filters. MA-12 checks for a recent covered run, a current cache and a usable profile table. In mode 2 the background reader also checks the extended view. No usable generation or profile vector means rule labels and MA-1 throughout that search. An individual missing prediction falls back to stored roles, missing meaning contributes zero, and missing level or missing search years costs zero. The fixed shift still applies to those jobs.

| Part | MA-14 |
|---|---|
| Base | Skills 45, role 20, years 25, place 10, using existing per-mille components |
| Meaning | 250 × (cosine − 0.73), clipped to ±30, replacing standalone 125 and ±15. With no targets, use 0.86 × cosine + 0.169 first |
| Person | Search upper bound, else lower. Years 0, 1, 2–3, 4–5, 6–8, 9+ give levels 0.7, 1.2, 1.7, 2.4, 3.0, 3.6 |
| Cost | Ignore the first 0.6 levels of difference. Subtract 16 per excess level above the person or 12 below |
| Result | Subtract 13. Round half up once, clamp to 0–100, then cap at 59 without employer years |

Use the shown value for ranking, band, minimum, Show more, Browse and digest selection. Keep the role explanation. Add the requested sentence after a newline in the existing experience explanation at a cost of five points or more. This keeps both API consumers on the same text and requires no web or email template change. The client controls whether the newline renders as a line break.

## Paging and memory

An old list retains its scale even if the next search must fall back, or if a paused service recovers. MA-14 reads current facts including labels and level. It only reuses the ranked cosine for the same 64-bit text version. A title or description edit invalidates the stored vector and prediction in the same transaction. A later replacement vector cannot put the earlier meaning contribution back on an edited card. The 40-ID lookahead was already present on the base branch. Both enabled paths retry the full seek when at most 20 survive the window.

The MA-12 vector dot product and length are floats. Between 0.5 and 1 their float quotient is an exact multiple of 2⁻²⁴. Below 0.5 the meaning adjustment is already −30 even after the no-role transformation. Above 1 it is +30. Three bytes therefore retain the significant range exactly, including a separate code for no vector. Combined cards always rescore, so those bytes replace the score, band and integer adjustment. Each entry retains 19 bytes of array payload including ID and text version, 9 more than off. That adds 11.52 decimal MB for 64 × 20,000 entries. No list retains a profile or vector generation.

## Release and way back

1. Leave all switches unset. With 039 installed, apply the extended 040 through the normal crawler migration command outside a crawl. This assumes the earlier 040 has never been installed. A two-second lock timeout rolls the change back.
2. Install the crawler, run the regular unrestricted `job-vectors --python <interpreter>` pass, then `job-vectors --check`. Confirm coverage, count non-null `job_level` values in the matching view, and check that a stable rerun reports `roles_written=0`. A winning `none` can still have a level.
3. Install the API with the switches unset. After owner approval set only `NAUKRI247_SCORING=2` and restart. Wait for the first successful refresh. Compare representative ranked and Browse scores, alert eligibility, coverage and live latency. No change to alert delivery consent or enablement.
4. To return to MA-1, unset the scoring, meaning and role switches and restart the API first. This clears ranked lists. Leave 039, 040 and the derived rows in place. The previous API can run on this view.
