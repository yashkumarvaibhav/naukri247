# Role labels

## Progress

- 2026-12-25 — Design on task/role-labels from f7a7a62. Reads default off. No deployment.

## Design

1. Embed the supplied table in Go and identify each version by its file digest. After the MA-12 writes and run record commit, score all published current vectors again, including on an empty vector pass. Use the signed vector, title tokens and pairs, distinct skills from all three lists and rule labels. Keep the winner and gap for audit. A winning `none` yields no replacement labels.
2. Migration 040 adds a job-keyed table, transactional text invalidation and a nullable final column on the matching view. Use 039's lock timeout and job-write lock. Guard against stale writes and skip identical results. Leave publication and rule data alone.
3. Only `NAUKRI247_READ_ROLES=on` selects replacement labels with a rules fallback. Use one policy for SQL eligibility, Java checks, role points, reasons and cards across ranked searches, All jobs scores and alerts. Derive fields from effective labels. Only Full stack ↔ Backend and Full stack ↔ Frontend earn half. Keep ranked positions on page reads and retain MA-12's text checks.
4. Verify the supplied 60 examples, table contract, migration, refresh, recorded off outputs and enabled paths in existing Actions. Measure two-core refresh and repeat writes at 20,000 jobs, and compare alternating off/on For you searches at that size.
