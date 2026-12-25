# Scoring F (MA-14)

## Progress

- 2026-12-25 — Design on `task/scoring-f` from `dc430a2`. Default off. No rollout.

## Design

1. Use the existing role pass and shared feature reader for the embedded five-outcome level fit. Store the weighted level on the same guarded row in 040 and append it to the matching view. Share text invalidation, changed-only writes and the job-write lock.
2. Select one scoring policy for each search. With `NAUKRI247_SCORING=2`, require the MA-12 safety checks and the extended matching view before using MA-13 roles, the new continuous meaning adjustment, level penalties and the shifted score. Otherwise use MA-1 throughout the search. Keep the older switches independent outside mode 2.
3. Use one final percentage and matching reasons for ranking, cards, personal Browse scores and alerts. Keep the ranked order, full text versions and bounded 40-ID card read already in MA-13. Preserve one scale through paging even if the safety stop changes.
4. Verify the supplied 60 fits and 120 marks, stored row lifecycle, recorded off paths and enabled consumers in Actions. Measure 20,000 jobs with the existing two-core crawler and 384 MiB API fixtures, including the retained paging and reload overlap.
