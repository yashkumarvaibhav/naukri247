# 02e-b title seniority and suggested years

Date: 2026-12-02. Branch `task/02e-b-title-seniority`. No recrawl, no production write, and no website change. Later presentation of the label is 03f.

## Progress

- Title signals and the separate suggested-year object are in the crawler. Explicit numeric experience, pay, currency, and period stay on their existing fields.
- Calibration is frozen from `research/job-details/2026-12-02-title-experience` in the orchestration workspace. Senior 5–7, lead/staff 6–9, principal 10–14. Entry, intern, mid, manager, and director+ have no numeric guess.
- Crawler Actions run the new regressions `TestTitleSeniorityAndSuggestions` and `TestSuggestedYearsStayOutOfExperienceColumns`.
- First crawler run [46801608268](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46801608268) failed two expectations: "Automation Support Staff" is no longer lead/staff, and "Senior Technical Leader" is lead/staff rather than senior. Those labels now match the title rules. Lead Generation with a stated "3 years" stays a years-only mid label and gets no suggestion.

## What changed

`ParseExperience` keeps numeric ranges, N+, minimum, up-to, months, and exact years. It no longer turns fresher, new grad, entry-level, intern, junior, Jr., or trainee wording into a synthetic 0–1 year value. That old value was stored as employer experience (`FromTitle` for intern/junior/trainee titles, and as a normal known range for fresher wording). Both were guesses. The fresher-friendly flag still follows the wording.

Title seniority accepts role-qualified forms: Senior, Sr, Sr.; staff next to an engineering role, plus Member of Technical Staff; technical/tech lead and team lead/leader; lead or leader within five tokens of a technical cue; principal; junior, Jr., fresher, trainee, new grad, entry-level, and associate engineer/developer/designer/scientist/programmer. Higher ranks still win in the existing order: intern (unless employment is already full-time, contract, or part-time), director+, principal, manager, lead/staff, senior, entry, mid.

These do not create seniority: Lead Generation / Lead Gen, growth/sales/marketing/business lead, a lead whose previous word is project or group, and staff whose previous word is support. `SRE` is not `Sr`. A trainee title is entry, not an internship, unless the title or the employment value says intern.

When the title cohort is high confidence and the employer stated no numeric experience, `details.suggested_experience` may carry a closed year band. The label field is exactly `Naukri24x7 suggested`. Source is `title`, confidence `medium`. `experience_min` and `experience_max` stay empty, including in `job_search` and `jobs.published_jobs`. Hard experience filters read those columns. Pay is unchanged: India salary stays INR per year, stipend stays monthly, and a foreign range stays `foreign_pay_range`.

## How the bands were derived

Source file: `/home/yashkumarvaibhav/Desktop/IIITD/JobSearchEngine/research/job-details/2026-12-02-title-experience/comparable-postings.csv` (329 public rows; the README's preliminary posting-level middle half was senior 5–8, lead/staff 6–10, principal 10–14; the entry bucket retained 0 rows).

Each row was classified with the same title rules as the crawler. Rows that resolve to director+ or manager, or to no supported signal, left the preliminary bucket. That removed vice-president titles, engineering managers, lead generation was not in the file, and ambiguous leftovers such as MDM Lead, Growth Lead, project leader, and manufacturing group leader.

For each remaining cohort, each employer's stated minimums collapse to one median. An even count uses the average of the two central values, rounded half up. The suggested range is the nearest-rank 25th and 75th percentile of those employer medians (`rank = ceil(p * n)`). A cohort needs at least 8 employers and 20 posts. The receipts live in `crawler/internal/extract/suggest.go` and `TestTitleSeniorityAndSuggestions` checks the percentiles.

| Cohort | Posts | Employers | Suggested years |
|---|---:|---:|---|
| senior | 100 | 39 | 5–7 |
| lead/staff | 101 | 33 | 6–9 |
| principal | 97 | 29 | 10–14 |
| entry, intern, mid, manager, director+ | — | below the bar, or not a designed sample | no number |

Manager had 11 leftover titles and director+ was one employer (Citi). Those are not cohorts this sample was built to measure, so they get no band. Staff and technical/team lead share the product value `lead/staff`, so they share one band.

## Limits

- Stored rows are untouched. A future crawl would stop writing the old synthetic 0–1 and would fill `details` for new or changed postings. This task does not run that crawl.
- The website does not render the label yet. 03f reads `suggested_experience.label`.
- No pay is inferred from a title. A senior title with a stated salary keeps the salary and, if years are absent, adds only the experience suggestion.
- An explicit year range always wins, including when the title disagrees (`Senior` with `0-2 years` stays 0–2 and gets no suggestion). "Up to N years" stays max-only and gets no suggestion.
- Years-only seniority stays medium confidence and does not create a suggestion. The employer already stated the years.
- The lead/staff band mixes staff and lead titles. It is wider than a staff-only slice would be, and narrower than the preliminary posting-weighted 6–10 band after employer medians.
- "Senior Technical Leader" is lead/staff. The technical-leader phrase outranks the word Senior. "Automation Support Staff" is not a staff level. "Lead Generation Specialist" with "3 years of experience" is the ordinary years-only mid label, not a title cohort.
- Associate engineer is treated as entry and therefore fresher-friendly. Bare "Associate" is not. Manager and director+ outrank Senior and receive no suggested years of their own.
- Suggestions are not in the published jobs view. Legacy rows that already have a synthetic 0–1 in `experience_min` stay until a later crawl.

## How to run

Crawler workflow (`.github/workflows/crawler.yml`), on push and pull request. The extraction sample step runs:

```bash
go test -count=1 -v -run '^(TestFixedSample|TestPublicSample|TestTitleSeniorityAndSuggestions|TestClassifierCatalogFrozen|TestExtractionVocabulary)$' ./internal/extract ./internal/skills
```

`go test -race ./...` also runs `TestSuggestedYearsStayOutOfExperienceColumns`. No local test suite was run.

## Exact CI

Corrected crawler run for `d6256ea86334c6c44cc6d7e3258d127e1d996359`: [crawler CI 46801923774](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46801923774). Passed vet, staticcheck, gosec, govulncheck, `go test -race ./...`, the classifier benchmark, the extraction sample including `TestTitleSeniorityAndSuggestions`, and linux/amd64 plus linux/arm64 builds. The earlier run [46801608268](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46801608268) failed the two label expectations fixed in that commit. A docs-only commit after this paragraph gets its own crawler run; that SHA and URL are in the handoff. No production crawl or deploy.
