# 01g — rules-based extraction (CI phase)

Date: 2026-11-04. Branch `task/01g-extraction`, cut from `task/01-crawler` at `2b36f59`. Worktree: `naukri247-01g`. The classifier worktree `naukri247-01f-s` was not changed. This phase does not migrate Azure, backfill rows, or run a live crawl.

## What changed

Part 1 of `docs/EXTRACTION.md` now runs in the crawler before a posting is stored.

- Work mode is onsite, hybrid, or remote only when the API or the text says so. A city no longer implies onsite. Office days are stored when the text gives a number. One to four office days set hybrid, five or more set onsite, and zero sets remote, unless the API already named a mode. The API workplace wins. Office days are still stored in that case.
- India yearly pay stays in `salary_min` / `salary_max` (INR per year). A stipend stays in `stipend_min` / `stipend_max` and is not copied into salary. USD, EUR, GBP, SGD, CAD, AUD, and AED ranges go to `details.foreign_pay_range` and are not shown as the salary.
- Experience accepts a range, "N+", "at least" / "minimum", "up to N", months, and fresher wording. A service-agreement or notice-period window is not experience. "Up to N years" sets a maximum only and does not mark the job as fresher.
- The classifier dictionary is unchanged: `skills.Load()` still returns the 161 catalog skills, and `filter/tech.go` still calls `Load()`. Extraction uses `skills.LoadExtraction()`, which is those 161 plus a separate vocabulary. The extraction list is 2,005 canonical skills in the families software, data, cloud, tools, chips_electronics, and certification. Ambiguous names (Go, R, C, and the extra short names added for extraction) still need a nearby cue. Bare English tokens such as Make, Flash, and Heap are dropped.
- Part-1 fields are filled with source `api` or `rules` and confidence high or medium. Title seniority beats a years-only guess. Years-only seniority is medium. A value that is not stated is omitted. "Unknown" work mode and job type are omitted.
- Filter columns live on `jobs.jobs` and are copied onto `jobs.job_search`. The same values, plus the non-filter facts and their provenance, live in `jobs.details` as `{value, source, confidence}`. `details` is remarshalled to a stable key order so an unchanged posting does not hash as changed.
- Migration `006_extraction.sql` is the only new migration. Versions 004 and 005 are not on this branch. Existing rows are not rewritten. New columns use empty defaults. `bond_months` 0 means the text said there is no bond. `via_agency` false means the text did not flag an agency.
- A posting that says it is internal-only is dropped (`drop_reason=internal_only`) and is not stored. "Internal and external" is kept.

## How to run

From `crawler/`, with `DATABASE_URL` pointing at Postgres (CI provides this):

```bash
go test -race ./...
go test -count=1 -v -run '^TestLabeledBenchmark$' ./internal/filter
go test -count=1 -v -run '^(TestFixedSample|TestClassifierCatalogFrozen|TestExtractionVocabulary)$' ./internal/extract ./internal/skills
```

`cmd/naukri247 migrate` applies `001`, `002`, `003`, and `006`. Do not run that against Azure until the rollout after review.

## Commands run on the laptop

These are format, vet, and the packages that do not need Postgres. The Postgres suite was not run here.

```bash
gofmt -w internal/skills/*.go internal/extract/*.go internal/parse/*.go \
  internal/filter/location.go internal/filter/location_test.go \
  internal/crawl/convert.go internal/crawl/run.go internal/crawl/run_test.go \
  internal/store/store.go internal/store/apply.go internal/store/extraction_migrate_test.go
go vet ./...
go test -count=1 ./internal/skills ./internal/extract ./internal/parse ./internal/filter \
  ./internal/crawl ./internal/htmltext ./internal/jd ./internal/normalize \
  ./internal/platform/... ./internal/httpclient ./internal/robots ./internal/config ./internal/seed
go test -count=1 -v -run '^(TestFixedSample|TestLabeledBenchmark|TestExtractionVocabulary)$' \
  ./internal/extract ./internal/filter ./internal/skills
go test -count=1 -run 'TestExplicitInternalOnlyIsDropped' ./internal/crawl
```

`go vet ./...` passed. The package tests above passed. `staticcheck` and `gosec` are not installed on the laptop; GitHub Actions runs them.

## Evidence

Frozen classifier benchmark, same line as `docs/TRACEABILITY.md` for CR-6:

```text
benchmark precision=1.000 recall=0.993 domain=0.993 subdomain_f1=0.953 keep_tp=133 keep_fp=0 keep_fn=1 sub_tp=163 sub_fp=5 sub_fn=11
```

Extraction vocabulary:

```text
extraction_skills=2005 classifier_skills=161
```

Fixed 30-posting sample (`TestFixedSample`). The "before" counts are the previous rules on the same text: a city counted as onsite, the old experience patterns, and any `₹` or `$` counted as pay. The "after" counts are part-1 extraction. Precision is the labelled work mode on all 30 rows plus the labelled salary-known rows.

```text
extraction sample jobs=30 details_avg=249 precision=1.000 before_mode=29 after_mode=3 before_exp=7 after_exp=9 before_pay=5 after_pay=3
```

Work-mode fill fell from 29/30 to 3/30 because a city is no longer treated as onsite. The three filled modes are hybrid ("3 days a week in office"), remote ("this role is remote"), and onsite ("5 days a week in office"). Experience fill rose from 7/30 to 9/30. India salary fill is 3/30. The two rows that the old counter treated as pay and the new one does not are the stipend and the US-only USD range.

Mean `details` JSON on this sample is 249 bytes. The test fails if that mean exceeds 1,100 bytes. Azure row size was not measured.

### Key facts on the 30 pattern postings

| # | Title | Fact the new rules keep |
|---|---|---|
| 1 | Software Engineer | City only. Work mode unknown. |
| 2 | Backend Engineer | Hybrid, 3 office days. |
| 3 | Platform Engineer | Remote. |
| 4 | SRE | Onsite, 5 office days. |
| 5 | Support Engineer | US shift. Work mode unknown. |
| 6 | Data Engineer | 3+ years in Kubernetes. |
| 7 | Analyst | 0–2 years. |
| 8 | Backend Engineer | Minimum 5 years. |
| 9 | Data Scientist | 18 months → 1 year. |
| 10 | Software Engineer | At least 2 years in Go. |
| 11 | Fresher Software Engineer | Batch 2025 and 2026. B.Tech, CS. Fresher. |
| 12 | Backend Intern | 6 month internship. Stipend ₹25,000. Not a salary. |
| 13 | Software Engineer | 18–24 LPA CTC. USD range stored as foreign pay. |
| 14 | Software Engineer | US-only USD range. Salary empty. |
| 15 | QA Engineer | ₹80,000 per month → yearly salary. |
| 16 | Designer | 12 LPA fixed. |
| 17 | Associate | Notice period 0 (immediate joiner). |
| 18 | Engineer | Notice period 30 days. |
| 19 | Engineer | Bond 24 months. Not experience. |
| 20 | Engineer | Bond 0 ("no bond"). |
| 21 | Network Engineer | CCNA. Spoken language English. |
| 22 | Security Engineer | CISSP and PMP preferred. Night shift. |
| 23 | Program Manager | Apply by 2026-03-15. Start 2026-07-01. |
| 24 | Consultant | Via agency (hiring for a client). |
| 25 | Software Engineer | Go and Python required. Kubernetes preferred. |
| 26 | Staff Engineer | 10+ years. UK shift. Not a fresher. |
| 27 | Junior Engineer | Class of 2026. CGPA 7.5. 60%. No active backlogs. |
| 28 | Engineer | Master's, ECE, equivalent experience. Flexible shift. |
| 29 | Engineer | Rotational shift. Any degree. |
| 30 | Data Apprentice | 12 month apprenticeship. Japanese. |

## Fixture coverage

The repo has no saved public job-description corpus. `TestFieldSnippets` and `TestFixedSample` use authored pattern text, including the edge cases from `docs/EXTRACTION.md`: 3+ years, 0–2 years, a 2025/2026 batch, immediate joiners, a two-year service agreement, a US shift, a US-only salary, and ambiguous skill names. Each part-1 field has more than five of these snippets. They are not a public crawl, so the 95% Tier B figure is not claimed against live postings. Real public snippets are missing for every field.

Postgres coverage, executed in GitHub Actions, is:

- `TestFreshExtractionMigration` — empty database ends at schema versions `001,002,003,006` and has `jobs.details`.
- `TestUpgradeFrom003PreservesRows` — a database at 001–003 keeps the existing job title, salary, and description. New columns are empty defaults. The search-row salary is unchanged.
- `TestExtractionSearchParityAndNoRewrite` — filter columns match between `jobs` and `job_search`. A second apply of the same posting reports unchanged and keeps the same `jobs` ctid.

## CI

The workflow is `.github/workflows/crawler.yml`.

The first push, `4ba3b6f`, failed in gosec on six integer conversions ([41739839402](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41739839402)). `77df4d4` bounds those values. That run is green ([41740544719](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41740544719)): vet, staticcheck, gosec, govulncheck, `go test -race` with CI Postgres, both builds, and these lines:

```text
benchmark precision=1.000 recall=0.993 domain=0.993 subdomain_f1=0.953 keep_tp=133 keep_fp=0 keep_fn=1 sub_tp=163 sub_fp=5 sub_fn=11
extraction sample jobs=30 details_avg=249 precision=1.000 before_mode=29 after_mode=3 before_exp=7 after_exp=9 before_pay=5 after_pay=3
extraction_skills=2005 classifier_skills=161
```

## Open issues

- Azure still has migrations 001–003 only. 006, backfill, and a live crawl wait for the rollout after review.
- No public JD corpus, so fill rates and precision above are on the 30 pattern postings and the snippet table.
- If the API says remote and the text says three office days, the stored mode is remote and `office_days` is still 3.
- Years-only seniority is a medium-confidence guess. It is not a title match.
- The extraction vocabulary can still match a product name that is also an English word when that name was not on the drop list. The classifier list is isolated from that risk.
- `docs/EXTRACTION.md` says the first dictionary is about 155 skills. The code on this branch has 161. Extraction is measured at 2,005.
