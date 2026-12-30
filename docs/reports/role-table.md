# Role table · 2026-12-30

## Progress

- Started on `task/role-table-1230` from `cbcfadb1`. Read the MA-12 through MA-14 and CR-6 contracts and the earlier fits. No migration or change to publication settings.
- Added a 40,000-job Actions measurement under the existing verbose store suite. After the previous comparison rolls back, add 20,000 synthetic unsure jobs to the 20,000 ordinary jobs. Measure a complete fill and unchanged repeat, including levels and coverage, with GOMAXPROCS=2. Log cumulative Go allocations and heap at both endpoints, excluding PostgreSQL memory. Endpoint heap is not peak RSS.
- Comparing company-separated fits on the supplied 3,454 labels. Final table, parity and checks pending.
