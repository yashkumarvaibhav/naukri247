# Employer job links

## Progress

2026-12-30, part 1 on `task/own-job-links` from `c1ce7972`. Matched 1,928 rows to 463 distinct seed tokens. Added synthetic tests first for offline selection, refusal reasons, shared destinations, cold budget, JSON precedence, required details, identity and invalid pages. The saved-page sample is pending. No seed or production changes.

- Red contract commit `8ed164c61c635417379dce13265044f3a75998dc`, [run 52648404701, crawler / lint 162927353485](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52648404701/job/162927353485). Vet failed at `main_test.go:14:12: undefined: run` and `diagnose_test.go:17:15: undefined: Diagnose`. This establishes missing entry points only. Pushing the implementation immediately per D-266.
