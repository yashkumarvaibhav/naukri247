# 02a — wider job coverage

## Progress

2026-11-05. Branch `task/02a-wider-coverage`, base `c14bb45`. In progress; not an audit pass.

- Read task checklist, crawler audit, SPEC CR-1–CR-14, taxonomy and decision gates.
- Mudit SSH reachable; all remote work stays in `~/Crypto_Paper_2/naukri247/`.
- Seeds verification now requires an India tech witness, applies the existing rules and internal-only exclusion, preserves `how_found`, and records every outcome. No classifier/vocabulary changes.
- Migration 006 is present on main and automatically runs before a database crawl. Extraction rollout is excluded by the checklist; prerequisite authorization was requested before any database mutation. Read-only verification can proceed independently.
- No local tests/builds/crawls, schedules, GPU work, merge or deployment.

## Validation

Pending GitHub Actions and remote verification.

## Checkpoint — source verification

- Original candidate file has **458 records** (459 lines including its header). All were checked: 74 accepted, 24 without an India tech witness, 357 unavailable/invalid endpoints, 3 robots disallowed. The 74 accepted identities already occur in the original 111-board list, so this pass adds **zero** boards. Four transient Lever body timeouts were rechecked with 60-second timeouts and failed again; supplementary evidence records the exact error.
- Original pass: 8m06s wall, 7.57s CPU, 29,476 KiB maximum RSS. Public-list pass: 491 candidates, 8 accepted; 217 without a witness, 194 unavailable/invalid (including forbidden), 72 robots blocked. Career discovery used a strict initial 8-page **shared per-host** budget. Capped negatives remain inconclusive.
- A separate eight-board Workable search pass accepted all eight. Public career-page observations yielded 20 additional ATS identities; their verification is in progress. All discovery provenance is retained in `data/seed_discovered_02a.csv` and evidence JSON.
- Crawler CI on `4a4912a` passed: https://github.com/yashkumarvaibhav/naukri247/actions/runs/42014744754 (vet/staticcheck/gosec/govulncheck, race tests with Postgres 18, frozen classifier/extraction checks, amd64 + arm64 builds).
- Read-only preflight: Azure remains at schema versions 001,002,003; 3,494 stored jobs, zero duplicate URL/requisition groups. No database crawl or migration has run. The 006 prerequisite question is still pending.
