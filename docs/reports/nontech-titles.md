# Non-tech titles and foreign worksites

## Progress

2026-12-14 · CR-5 and CR-6 · D-169 and D-180. Rules version 2, the reviewed fixture,
regression tests and catalog source digest are prepared. No live run or deployment.

## What changes

- The crawler checks parenthesized places and trailing dash qualifiers against its country names,
  Dubai and Abu Dhabi. Only a complete place qualifier counts. An Indian place in the title or
  location protects the posting from this exclusion. A foreign worksite beats an India-based
  employer fallback. The stored preview and hold planner use normalized cities and country codes.
- Sales and pre-sales executives, telecalling, admissions, recruitment and talent acquisition,
  PR, social media and marketing executives, data entry, operations associates and management
  trainees in operations, service planning, insurance and loan sales, NGO programme roles,
  delegate acquisition and growth internships require technical duties. Expert sourcing
  distinguishes commercial research associates from technical researchers. Related families
  include business research, prospect database generation, economics consulting, merchant
  onboarding, industrial design, factory quality and optical engineering.
- Count distinct duty clauses. Software or systems work must outweigh explicit business work.
  Prefer responsibilities and otherwise use unheaded role text with employer introductions removed.
  AI, CRM, Excel and generic qualification lists cannot establish those duties. Sales engineers
  and pre-sales solutions engineers get a description check at listing time even though the
  standalone title lookup excludes the sales label. Unresolved engineering hybrids stay
  `tech_unsure`. IT support, SAP consulting, implementation engineering and SQL/BI analytics
  remain eligible.
- Voice or language-led frontline desks, paid courses, simulated projects and mandatory candidate
  training or placement fees are exclusions. A paid training benefit alone does not disqualify a job.
- The preview reads each published row regardless of previous role evidence. The old reason only
  contributes to the before counts. The preview does not backfill missing evidence.

## Reviewed sample

The JSONL projection retains title, department, description excerpt and label from
`../research/relevance/spot-2026-12-14/fixture.jsonl`. The test uses an India-based employer
with no location to exercise the fallback. A dual-label row must fail both checks. Keep means
retained by the classifier, including uncertain rows, which D-180 excludes from publication.

| Reviewed label | Rows | Retained | Dropped |
| --- | ---: | ---: | ---: |
| keep | 281 | 281 | 0 |
| non_tech | 33 | 0 | 33 |
| non_tech_foreign | 1 | 0 | 1 |
| foreign | 2 | 0 | 2 |
| Total asserted | 317 | 281 | 36 |

## Borderline observations

All 19 are logged without pass/fail assertions. The first rules run (49214087887) retained
16 confidently, retained two as unsure and dropped one.

- Title evidence retained Creative Developer Trainee, Trainee Technical Support Representative,
  Production Data Analyst and Tech Associate, Service Desk.
- Department evidence retained both Research Analyst rows, Associate Energy Market Analyst (Data)
  and GRC Certification Analyst.
- Description evidence retained Ph D/Research Intern, College Intern, Intern – Product,
  Product Solutions Expert I, Project Associate (Technology), AI Development Associate,
  Freshers Hiring and Hardware Lab Technician (Servers).
- Internship – Engineer and Senior Game Mathematician were unsure. Senior Energy Market Analyst
  (Support) dropped for its non-tech department.

## Verification

Actions runs the crawler race suite (`go test -race ./...`), the verbose classifier benchmark
including `TestSpotRelevance`, publication preview checks and both architecture builds. The API
workflow exports the catalog and checks its diff. No local build or test was run.

Run 49214087887 caught two false drops. Automation work paired with web or scripting evidence
and dataset analysis paired with experimental design now supply direct technical evidence.
Restored the existing JD exclusion reason for operations incidents. The Workday integration test
now fetches pre-sales solutions engineering duties and separately verifies a pure sales manager
gets no detail request. Existing relevance labels are unchanged.

## Expected live effect and operator preview

The target is 32 of 186 reviewed Freshers + Software & IT rows (17.2%), including 21 admitted
from descriptions, seven from IT systems titles and four without role evidence. Four additional
required drops are in the random sample. These are sample counts. Full descriptions, employer
boilerplate, Indian locations and inventory changes can change live decisions. A version bump
refreshes board lists after successful complete passes. Stored descriptions can still be reused.

From the configured crawler environment, with a fresh output path, run

```sh
naukri247 reclassify --dry-run --manifest-out out/naukri247-nontech-titles.json
```

Review proposed holds and relabels, including numbered overflow files. This command reads the
published catalog and writes local manifests. It was not run during implementation.
