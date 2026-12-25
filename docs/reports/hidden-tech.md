# Hidden tech jobs

## Progress

2026-12-25 · Initial design on task/hidden-tech from bbb0666. The supplied directory currently contains only RECIPE.md. Start with main's fit. Default off. No live work.

## Design

1. Extend uninstalled 040 alongside the role table and matching projection. Share the ordinary publication checks with a private candidate read. Keep the existing apply-by behavior for ordinary jobs and enforce it for every returning job. Resolve only tech_unsure with 200 or more characters, a current vector, picked labels and best real score minus none at least 0.2. Derive fields from the union of those labels. Preserve rule data and all dates.
2. Fill shown vectors first, then eligible hidden ones. Score from rule inputs under the existing revision and job-write guards. Measure coverage only over published jobs. Expose read-only preview and status plus transactional switch changes. Use the same decision in preview, admin and publication.
3. Invalidate predictions with the vector and advance the publication fence on visibility changes. Require a verifiable current fence for saved copies with resolved jobs. Preserve ordinary outage fallback. Check all readers including counts, filters and alerts.
4. Use the existing Actions suites for synthetic lifecycle, concurrent writes, recorded answers and 20,000-job comparisons. Record measurements, release order and rollback here before handoff.
