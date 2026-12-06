# 02e-f senior-role experience evidence

Date 2026-12-06. Branch `task/02e-f-senior-experience-evidence`, based on `8ea9582`.

## Progress

- Parser and calibration changes are on this branch only. Zoho connector and For you matching are untouched.
- Synthetic fixtures cover the inspected employer phrases. No production job body is in git.
- Local check: `gofmt`, `go vet`, and `go test` for `crawler/internal/parse` and `crawler/internal/extract`.
- Crawler CI for the first evidence pass passed on `a10b7d4`. [Crawler Actions run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47595754555).
- The audit fix passed crawler CI on `056a52f`. [Crawler Actions run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47596702046) (2m57s): vet, staticcheck, gosec, govulncheck, `go test -race`, the extraction sample, company-calibration timings, and linux/amd64 and linux/arm64 builds. The laptop did not run that test suite. API and web workflows did not run. Java and SQL receipt consumers stay for the combined branch. The live re-extraction below is a proposal, not a run.
- Executive aliases passed crawler CI on `423306d`. [Crawler Actions run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47600380915) (2m36s): vet, staticcheck, gosec, govulncheck, `go test -race`, the extraction sample, company-calibration timings, and linux/amd64 and linux/arm64 builds. The laptop did not run that test suite. Associate and Assistant Vice President, with a space or hyphen, are the AVP calibration cohort. Senior and Executive Vice President stay VP. VP / Director and AVP / VP are in no cohort. Display seniority stays `director+`. The All jobs scorer is unchanged on this branch.

## Evidence inspected

Public job pages expose the title and company. Descriptions were read from the employer page, then reduced to the duration clauses below. Nothing from those pages is committed.

| Listing | What the employer states | Selected range |
|---|---|---|
| Zenoti 502, Director - Product Management | "12+ years of work experience" and a separate "7+ years" in fintech | 12+ |
| Citi 8592, Assistant Vice President | "Total Experience Required: 8-10 years", then skill parentheticals such as Hadoop 5+ and Unix 7+ | 8–10 |
| Citi 8913, Senior Vice President | "Recommended Qualifications: 13+ years of relevant experience". A nearby "10+ years of … leadership" line does not say experience | 13+ |
| Thermo Fisher 3427, Sr. Staff AI Architect | "15+ years of proven industry experience", plus 8+ Python and 5+ Agile/Scrum | 15+ |
| Cisco 13045 | Title "(7+ yrs)". Description "8+ years of experience in Software Development" and "5+ years … in C++" | 8+ (overlap). Title 7+ and description 8+ are both kept |
| Cisco 13046 | Title "4 to 8 Years". Description "5+ years of experience in Software Development" and a narrower C++ line | 5–8 |
| Applied Materials 12430 | Triage: 14–20 years total, with separate people-management and development lines. The Workday board returned HTTP 429 with no `Retry-After`, so the body was not fetched | Fixture selects 14–20 |

Screened titles, not written into live rows:

- Cisco 2577 public title uses "5 years to 13Years". That posting was not in the current India search, so the body was not fetched. The fixture selects 5–13 from the title pattern.
- Thermo Fisher 3483 public title uses "3 - 5 yrs. experiance". The description was not fetched. The fixture selects 3–5 from the title, including the misspelling.
- Applied Materials 9786 public title includes "6 - 10 yrs". The same title-year pattern as 3483. The body was not fetched.

Job 55, "VP / Senior Principal Engineer", still has no numeric duration. It stays unspecified.

## What changed

Overall work, industry, total, and "Total/Overall Experience Required" outrank a skill, methodology, or leadership duration. "Relevant" and "professional" stay role-level, so two different role ranges still conflict. A preferred heading is still skipped. A lone narrower figure remains the requirement when it is the only one.

A year amount in the title is employer evidence, including `yrs` and a span whose unit is written on both ends. Word forms through twenty are read. Months in a title are ignored.

A title range overlaps the description only when that description statement won at role or overall rank. A skill, leadership, or preferred description leaves the title range as stated: "4–8 years" in the title stays 4–8 beside "6+ years with Python". The selected value is `title`, `description`, or `intersection`. An empty overlap stays unstated. A role-level conflict already present in the description is not replaced by the title. A title duration marked preferred, optional, or not required is not a requirement, and neither is a contract length or a company-age span. `details.experience_provenance` is stored when the title contributed a bound.

Display seniority is unchanged (`director+` for these executive titles). Calibration uses separate cohorts: `vp`, `avp`, `director`, and `head`. A title that mixes one of those with senior, lead/staff, principal, manager, or another executive rank is in no cohort. "VP / Senior Principal" and "Lead Java Developer - Vice President" are mixed. "Senior Vice President" is `vp`. "Director of Engineering" is `director`.

No global executive band was added. The 2026-12-02 review still supplies only senior (5–7, 39 employers, 100 posts), lead/staff (6–9, 33/101), and principal (10–14, 29/97). A company ladder may emit `Naukri24x7 suggested` for `vp`, `avp`, `director`, or `head` only when that company has at least five posts in that cohort. Four VP posts produce no band. Employer numeric years still suppress a suggestion.

Extraction version is 4. `naukri247 reextract` already refreshes rows whose stored version is lower. There is no new migration. The suggestion stays out of `experience_min` and `experience_max`.

## Before and after

Live structured years on 2026-12-06, from the triage, were empty for every listing in the table above. The same triage counted titles with neither employer years nor an estimate: VP 7 of 117, AVP 8 of 117, director 23 of 66, head/chief 4 of 21. Raw stated-minima employers were 5 for VP and 6 for AVP, under the 8-employer global floor. Director and head employer counts were not measured as meeting that floor.

Synthetic fixtures, previously empty under those phrases, now return:

| Fixture | Before | After |
|---|---|---|
| 12+ work experience, plus 7+ fintech | unstated | 12+ |
| Total experience 8–10, plus skill parentheticals | unstated | 8–10 |
| 13+ relevant experience under recommended qualifications, plus an unlabeled leadership line | unstated | 13+ |
| 15+ proven industry experience, plus Python 8+ and Agile 5+ | unstated | 15+ |
| Title 7+, description 8+ software and 5+ C++ | unstated | 8+, provenance kept |
| Title 4–8, description 5+ software and 3+ C++ | unstated | 5–8, `intersection` |
| Title "5 years to 13Years" | unstated | 5–13, source `title` |
| Title "3 - 5 yrs. experiance" | unstated | 3–5, source `title` |
| 14–20 total, plus people management and development | unstated | 14–20 |
| "four to eight" / "fourteen to twenty", with a preferred higher figure | unstated | 4–8 / 14–20 |
| Title 4–8 beside only "6+ years with Python" | would become 6–8 | 4–8, source `title` |
| Title 4–8 beside "6+ years of experience" | — | 6–8, `intersection` |
| Title marked preferred, optional, or a contract / company-age span | would be required | unstated |
| "VP / Senior Principal" with no number | unstated | unstated |

The archived 30-description sample stayed at precision 1.000, with the same 7 experience hits before and after. Company-ladder cost still sees six cohorts from its fixed title list. "Director of" is the `director` cohort, not a mixed title.

Live after-coverage is unknown until the dry run below. This branch did not query production rows.

## Supported groups and uncertainty

- Supported global receipts: senior, lead/staff, principal. Unchanged.
- Supported company receipts: any unambiguous cohort with five posts at one company, including `vp`, `avp`, `director`, and `head`.
- Unsupported: mixed executive grades such as VP / Director and AVP / VP; mixed executive and technical titles; VP, AVP, director, and head samples below five posts at that company; a new global executive band. Job 55 stays unspecified. Repeated labels of one grade, such as AVP / Assistant Vice President, share that cohort.
- Applied Materials 12430 and 9786 bodies were not read. Cisco 2577 and Thermo Fisher 3483 bodies were not read. Those fixtures follow the public title or the triage wording only.
- "Recommended Qualifications" is not treated as preferred, because the Citi SVP overall minimum sits under that heading. A heading that already says preferred is still skipped.

## Proposed re-extraction

Do not run this until a release is approved separately. It reads stored descriptions on the approved runner. It does not refetch career sites. Version 4 is the bound: only rows still below that version are rewritten.

```bash
GOMAXPROCS=2 GOMEMLIMIT=1536MiB nice -n 19 ./naukri247 reextract --dry-run --calibration-report --batch-size 100
```

Review the printed before/after experience counts and the calibration block. If that preview is accepted, run the same command without `--dry-run`.
