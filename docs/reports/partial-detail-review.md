# HCLTech and Yubi partial detail review

## Progress

- 2026-12-30 · `task/partial-detail-review` from `c0affeb5b5ea273957c9e54a55c6e08059a8ac92`. Testing repeated SuccessFactors sitemap files at the exact half-size boundary. Synthetic fixtures and GitHub Actions only.
- Test-only `91b19b9b63339ff6804f91c711c4286c878f9258`, [run 52675339329, crawler / other 163016209981](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52675339329/job/163016209981). Both `TestSitemapRepeatedChild/replay` and `reordered_replay` failed at sitemap_test.go:395 with `err=<nil> truncated=false issue="" present=[1 2] candidates=2`. A repeated child could count as a complete miss for the missing half. Pushing the adapter fix immediately under D-266.
