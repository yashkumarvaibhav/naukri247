# CR-6 trade titles · 2026-12-26

## Progress

2026-12-27 follow-up. Added synthetic title, duty and technical-domain regressions before changing the filter. Run 52023642813 failed at the race test step. Added further action-object checks and a stored-text parity test. Implementation ready for CI.

Synthetic regressions and benchmark rows pushed first. Rules and stored-job preview passed CI on 567700a. No release.

## Why the eight examples could appear

Source trace at a81f63a with a neutral department. Only titles were supplied. The historical descriptions, department evidence and resolver results are unknown. A software mention alone does not guarantee acceptance.

| Example by discipline | Original route |
|---|---|
| Roads engineering | No matching discipline exclusion. Description decides, otherwise unsure. |
| Principal engineering for bridges | Principal engineering supplied a weak software label. Duties could corroborate it or leave it unsure. |
| Plumbing and fire protection | Neither specialty matched. Description decides, otherwise unsure. |
| Structures associate | Only narrower structural engineering wording matched. Description decides, otherwise unsure. |
| BIM technician | No BIM rule. Description decides, otherwise unsure. |
| Field sales executive | The sales executive occupation requested duties before commercial exclusion. More technical than business clauses produced a JD keep, otherwise a drop. |
| Lease administration | No lease rule. Office exclusions covered other titles. Description decides, otherwise unsure. |
| Vigilance and security | Guard and physical security wording missed vigilance. Bare security supplied no conclusive title role. Description decides, otherwise unsure. |

See the original filter/tech.go lines 281–296, 339–378, 381–419, 531–567 and filter/occupations.go lines 39–59. Unsure rows require separate resolution for publication. None of these eight was a strong title keep.

## Changes and review

The trade gate runs before occupation scoring and description refinement. Explicit technical work wins. Bare test engineering previously matched QA immediately and now needs evidence. GIS and Oracle modules map to IT systems. Rules 6 invalidates the board ETag for the next complete list. A decisive title drop happens before normal detail scheduling (crawl/run.go lines 734, 1058–1068, 1090). No new page fetch or backfill was added. Existing reuse at lines 1255–1268 may retain old labels for kept detail-only jobs without fresh text. A version bump is not a bulk rewrite.

Before rollout, run `naukri247 publication-preview > preview.jsonl` with a configured database and check the exit status before reviewing the file. It streams one row per jobs.jobs ID, including hidden and unchanged rows. Compare old and new decision (keep, unsure or drop), reason, domains and subdomains. Published is current visibility. Old comes from stored labels and uncertainty, with legacy for missing reasons. New uses stored text, worksite checks and the same published employer cohorts as reclassify dry-run. Previously discarded listings absent from jobs.jobs cannot be compared. No live database, site, or employer requests were made.

## Verification

Only GitHub Actions ran tests. Used `git push` and `gh run watch RUN_ID --interval 30 --exit-status` (20 seconds for the first run), with job logs from `gh api repos/yashkumarvaibhav/naukri247/actions/jobs/JOB_ID/logs`. Locally used `git diff --check`.

- c29b81b / 51903267294 failed the new trade, technical and generic title tests and extended benchmark before implementation.
- 52ddc29 / 51904231994 exposed a physical security overlap and a 12.53 s role refresh against a 10 s limit. The fix removes guarding phrases before checking independent technical work. The timing test is unchanged.
- 567700a / [51905270461](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51905270461) passed lint, race tests, classifier benchmark, extraction, preview and calibration, and Linux amd64 and arm64 builds. Benchmark precision 0.960, recall 0.988, domain accuracy 0.988, subdomain micro-F1 0.955. Role refresh took 4.04 s for 20,000 writes in calibration.

Open questions are limited to the actual catalog impact and historical decision evidence. No private material was added to fixtures or the benchmark.
