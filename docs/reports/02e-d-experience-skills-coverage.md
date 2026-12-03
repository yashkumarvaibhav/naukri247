# 02e-d experience and skills coverage

Date 2026-12-03. Branch `task/02e-d-experience-skills-coverage`, based on live main
`0c0445487d625f462b9b5ebb7f8f34f81ca5737f`.

## Progress

- The batch command, crawl integration and archived evaluation are on the task branch.
- The years review candidate `13511bb` passed the crawler race tests, migration and batch integration
  checks, the archived benchmarks, and both architecture builds. The report commit runs all three
  workflows again. [Review crawler run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47008209695) · [Branch Actions runs](https://github.com/yashkumarvaibhav/naukri247/actions?query=branch%3Atask%2F02e-d-experience-skills-coverage)
- D-084 adds the fresher-friendly corrections in extraction version 3, with reason provenance
  and three dry-run counters.
- Review reserved `015_extraction_version.sql` because the migrator records numeric versions and
  catalogue status and the matching view already use 013 and 014.
- The orchestrator's 2026-12-03 baseline counted 4,191 published jobs, 1,840 with required skills,
  917 with preferred skills, 33 legacy 0–1 ranges and 878 with neither years nor suggestions.
  The review's separate live dry run used 4,185 jobs. Any-skill coverage rose from 51% to 77.5%,
  while years or suggestions fell from 79.2% to 63.9%. The orchestrator will rerun the live preview
  against the corrected parser.

## Experience and skill evidence

Explicit numeric statements retain their original years or months and set
`employer_numeric_experience`. Explicit early-career eligibility in the JD can yield the 0–1
filter bucket with an `employer_early_career_cue` containing the matched text. The numeric marker
remains reserved for numbers. The current private-detail numeric display still requires the
literal numeric marker to show a 0–1 range. Conflicting role-level numeric ranges are withheld, as are inferred
ranges when the text and title disagree. A clear overall experience requirement wins over a
skill-specific duration. The review upgraded these rules to extraction version 2. Numeric parsing
reads the whole description in order, including flattened headings and bullets. Recognized forms
include open minima, spaced ranges, years and yrs, qualifiers after the unit, and contextual
experience, expertise and demonstrated-ability statements. Preferred and benefits headings set
aside those sections. Company history and service-duration wording are excluded. Separate
education-dependent amounts are withheld unless the employer gives an independent role range.
The 02e-b senior, lead/staff and principal bands retain their calibrated
provenance and publish with `Naukri24x7 suggested`. The archive has too few comparable examples
for a separate SDE II cohort and no calibrated L4 cross-employer cohort. A coded title can still
qualify through a compatible calibrated role-level signal, such as Senior Engineer (L4).

Requirements and eligibility sections, qualified prose, preferred sections and inline qualifiers
drive the skill bands. Required mentions win over duplicates in preferred. Context rules
distinguish Go, R, C, Swift, Rust, Spring and Excel from ordinary prose. The classifier catalog
retains its 161 entries and the extraction catalog shares all 2,037 canonical names with the
profile and résumé path. The API workflow regenerates the JSON and tests the actual resolver.
Four spelling collisions keep the profile API's already-resolved spelling.

## Operator handoff

The default batch size is 100. The operator can run this on the approved runner using its existing
environment. `--dry-run` is a single read-only snapshot and works before migration 015.

```bash
GOMAXPROCS=2 GOMEMLIMIT=1536MiB nice -n 19 ./naukri247 reextract --dry-run --batch-size 100
```

The first line is `reextract version=… dry_run=true scanned=… eligible=… updated=0`.
`scanned` and `eligible` cover the whole open archive. The `before` and `after` lines use
`jobs.published_jobs` for the displayed feed's denominator. `years_employer_stated` is the
sum of the numeric and early-career counters. The experience categories also include
`years_suggested`, `years_none`, `years_legacy_0_1` and `years_unmarked_other`. The
`years_or_suggestion` and `with_any_skill` counters can be divided by `jobs` for the
85% and 75% live coverage checks. Each skill qualification band also has its own count. Appended counters report
`fresher_friendly`, `fresher_friendly_min_2plus`, and `fresher_friendly_senior_title`.
The 2+ diagnostic uses the stored minimum year bucket for comparisons with legacy jobs.
The senior-title diagnostic uses the same title test as the version-3 veto.

After migration 015 is approved and applied, the same command without `--dry-run` refreshes
older jobs. Restart the command to resume. Each completed transaction records its version with
the derived fields and skill links. It updates no listing dates, apply links, source metadata,
or stored descriptions. It retains other archive facts including structured pay and work mode.
The live caller can repeat the read-only command after a write to confirm the before and after
counts agree. The next crawl observation may refresh an old source-content fingerprint.

Normal crawls use the same experience and skill rules for new and changed content they observe.
List-only observations can reuse the stored description without an extra ATS request. HTTP 304
responses and description edits that an ATS list does not expose remain subject to existing
detail-fetch policy. Archived jobs are eligible for the batch refresh independent of this policy.

## Archived evaluation

`crawler/internal/extract/testdata/archived-experience.csv` uses 329 snippets from
`research/job-details/2026-12-02-title-experience/comparable-postings.csv` in the orchestration
workspace. Bounds are labelled from literal expressions in the excerpts, with open maxima
retained. That source was originally selected for comparable experience evidence and is enriched
for numeric positives. `archived-skills.csv` has 56 separate archived clauses from
`research/benchmarks/01f-quality-dev.csv`. Clause labels identify required, preferred or
responsibility context, including snippets with no skill qualification. This is a development
evaluation on saved excerpts. Full live descriptions and employer prevalence can differ.

The years metric matches both bounds and numeric provenance per snippet. Skills are micro-scored
for each canonical name and required/preferred band. The CI precision minimum is 90% for years
and 85% for skills. The exact results from the original code commit were as follows.
[Crawler benchmark log](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47000836505)

```text
years snippets=329 precision=1.0000 recall=0.9970 tp=328 fp=0 fn=1
skills snippets=56 precision=0.9891 recall=0.9785 tp=91 fp=1 fn=2
mixed_years snippets=56 precision=1.0000 recall=1.0000 tp=3 fp=0 fn=0
```

The years miss was a posting with different numeric bounds in the title and description. The
skill errors involved the disambiguation of RAG and the unqualified name Spectre. The mixed-years
slice is small and includes only three positive cases. Separate tests cover qualitative evidence,
title provenance, contradictions, ambiguous aliases and mixed qualification classes.

## Review audit samples

All 80 audit records are copied to
`crawler/internal/extract/testdata/old-years-sample.csv` with LF line endings. Separate hand labels in
`old-years-labels.csv` use the archived employer text and record a reason for each of the 12
abstentions. They leave the maximum empty for an open minimum. The scoring matches both bounds
per job. Wrong bounds count as both an extra and a miss. The 80 jobs were selected for legacy
experience values and the observations are clipped excerpts, so this evaluation does not
estimate live prevalence. The older 329-snippet fixture shares 13 posting IDs with this sample.
The audit windows carry additional context and all 80 rows remain in the requested score.

The skills holdout uses 128 independently labelled clauses from the orchestration archive
`audits/data/hidden-fresh-01e.csv`. Source row and clause indexes identify the excerpts. Labels
cover requirements, duties and preferred evidence. Named qualification terms absent from
the dictionary count as misses. The labels and text were committed before scoring. Four clauses
from the initial 132-row set duplicated or contained text from the old skill fixture. Those
clauses were excluded from the held-out result. Skill rules and the remaining labels stayed
fixed.

The original extractor's first score was recorded before changing the years rules. The revised
score is a rerun of the same frozen labels after reviewing the baseline failures. Precision is
correct predictions divided by all predictions. Recall is correct predictions divided by all
positive labels. [Baseline run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47006540343) · [Revised run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47008209695)

```text
before audit_years snippets=80 precision=0.7761 recall=0.7647 tp=52 fp=15 fn=16
after  audit_years snippets=80 precision=1.0000 recall=1.0000 tp=68 fp=0 fn=0
before years snippets=329 precision=1.0000 recall=0.9970 tp=328 fp=0 fn=1
after  years snippets=329 precision=1.0000 recall=1.0000 tp=329 fp=0 fn=0
after  audit_skills snippets=128 precision=0.9432 recall=0.6860 tp=83 fp=5 fn=38
```

The 67 audit postings absent from the old years fixture moved from 41 correct, 14 extra and 15
missed to 56 correct, zero extra and zero missed. The original 56-clause skill benchmark
reproduced its prior score. The 132-row initial skills run measured 95.10% precision and 71.85% recall.
The deduplicated 128-row score above is the skills holdout result.

The dry run retains the previous counter names and semantics. Its refreshed live
years-or-suggestion coverage remains for the orchestrator to measure.

## Fresher-friendly audit (D-084)

The owner observed 676 flagged jobs out of 4,185 live postings. Of those, 365 had a minimum of
3+ years and 404 had senior titles. The previous rules accepted mentions of interns, junior staff
and trainees in general job prose. Version 3 requires an affirmative cue. It vetoes senior titles,
contradicted eligibility, conflicting experience, and explicit minima of at least 24 months.
A narrower mandatory skill requirement can veto the flag even when the stated overall minimum
is lower. A numeric positive uses the original months or years and needs a minimum of at most
12 months. Titles and explicit eligibility can qualify independently. Mentoring and working-with
references provide no evidence of applicant eligibility.

The JSON key `details.fresher_friendly_reason` carries `value`, `source` and `confidence`.
Values include `freshers_can_apply`, `graduate_eligibility`, `entry_level_eligibility`,
`eligible_batch`, `internship`, `apprenticeship`, `early_career_title`,
`no_experience_required`, and `low_experience_minimum`. A consumer can render the actual
bounds alongside `low_experience_minimum`. For example, a 0–2 years statement remains 0–2 years.
The flag and reason are updated together in the archive, and the flag is copied to `job_search`.
The presentation task can use this reason when it exposes the badge.

The frozen `heldout-fresher.csv` has 122 archived rows and 30 independently assigned positive
labels. It includes all 80 audit rows, 16 title-only records from the dated preview snapshot, 21
public classifier excerpts, and five public job snippets kept with the 01g source notes. The
preview rows use the archived title without importing legacy numeric guesses. The five 01g
snippets also appear in existing public regressions. Short excerpts and the enrichment for
positive cues limit what this benchmark can say about the full live feed.

```text
before audit_fresher snippets=122 precision=0.7632 recall=0.9667 tp=29 fp=9 fn=1
after  audit_fresher snippets=122 precision=1.0000 recall=1.0000 tp=30 fp=0 fn=0
```

The baseline was recorded before the eligibility rules changed. The crawler gates the new flag
at 95% precision and checks provenance, mentoring negatives, title vetoes, and experience
vetoes separately. The prior 80-job experience and 329-excerpt fixtures still score 100%
precision and recall. [Fresher baseline](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47010986186) · [First revised score](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47011763446)

## CI and rollout

Crawler Actions runs `go vet ./...`, `staticcheck ./...`, `gosec ./...`, `govulncheck ./...`,
`go test -race ./...`, the classifier benchmark, the archived extraction checks, and Linux amd64
and arm64 builds. The API workflow regenerates the skill catalog and runs Maven verification
and connected browser checks. Web CI runs the standalone Worker suite. All builds, tests and
database operations for verification ran in GitHub Actions against its ephemeral fixtures.
The only push destination was the task branch. The live dry run belongs to the orchestrator.

To retrieve all three receipts for the current commit:

```bash
gh run list --branch task/02e-d-experience-skills-coverage --commit "$(git rev-parse HEAD)" \
  --json name,headSha,status,conclusion,databaseId,url
```
