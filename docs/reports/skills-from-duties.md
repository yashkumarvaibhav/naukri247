# Skills from duties and outside recognized sections

## Progress
- Resumed at `99371a8` for the hand-reviewed repeated-clause list. Added regression cases for the twelve work examples, the 447 keep clauses and 175 negative digest references before changing production code.

- [Crawler run 51611517689](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51611517689) passed at `a693712`. The final test addition also replays the supplied heading and preceding line. Production extraction stays at the measured revision.
- Resumed from `9254ab4` for employer prose. Added the supplied company sample, section regressions, industry meanings and candidate headings before implementation.
- [Regression run 51610187353](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51610187353) at `0482a6b` reproduced 50/50 false positives and retained 33/33 keep lines. It failed the section, team, heading and industry context tests. Added clause filters and isolated vocabulary cues after the test commits.

- 2026-12-24: Started on `task/skills-from-duties` from `main` (`51484fc`).
- Commit 1 (`50e6a83`): Fixed the three registry audit leftovers in `crawler/internal/skills/registry.go` with regression tests in `registry_test.go` (official certificate colons such as `Microsoft Certified: Azure Data Engineer Associate` and `Microsoft Certified: Power BI Data Analyst Associate` while keeping `Languages: Python, Go` and `AWS: VPC, EC2`; `SWIFT` rejected next to payments, SEPA, ISO 8583, ISO 20022, and IBM MQ while preserving mobile `Swift` with iOS cues; `excel` verb forms). `registry.json` skill entries and `profile-catalog.json` are unchanged.
- Commit 2 (`674da8d`): Added failing tests first (`crawler/internal/extract/skills_duties_test.go`, `TestAuditHoldoutSkills/DutiesDev` against `crawler/internal/extract/testdata/duties-dev.jsonl`, and `TestReextractNoSkillToSomeAndDutiesRecompute` in `crawler/internal/store/reextract_test.go`). Red CI run [51584198600](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51584198600) confirmed baseline failures (`duties_dev total=80 right=27 (33.8%) none_with_skills=0`, all `TestSkillsFromDutiesPostings` subtests, and `TestReextractNoSkillToSomeAndDutiesRecompute`).
- Commit 3: Added dedicated skill section pass (`crawler/internal/extract/skill_sections.go`), `details.skills_duties` (`details.go`), Rules 1–5 skill splitting and duty fallback (`coverage.go`), and `reextract --dry-run` no-skill-to-some Rule 2 / Rule 4 breakdown (`store/reextract.go`).

- Resumed at `947c6df`. Removed the unused initial assignment in skillSplit to unblock staticcheck and obtain the first implementation test result.
- Added regression tests before changing behavior. They compare all three buckets, including main's standalone headings, and contrast long employer catalogs with explicit requirements.
- [First implementation run 51604327499](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51604327499) at `c3441e5` passed lint but failed the race suite. Preferred lists were swallowed in both coverage and preview. The new fixtures also assumed bare Go next to gRPC or PostgreSQL was enough language context, an ambiguous Engineer posting was dropped, and PostgreSQL emitted compact JSON. Use unambiguous Golang in section fixtures, compare the actual weak classifier decisions, and decode stored JSON before comparing both skill lists and provenance. No classifier or vocabulary change.
- [Regression run 51605438327](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51605438327) at `de39d3c` failed 17 section cases and all three long catalog negatives before the fix. Anchored heading alternatives, restored legacy headings, bounded employer and team matching, and kept the posting order for the 40 duty slots. Added exits from ignored text for role evidence and unfamiliar heading shapes.

- [Crawler run 51606615960](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51606615960) passed on `b02bcb6`, including the database-backed race suite, benchmarks and both builds. Final evidence changes add duty ordering, non-skill coverage checks across all 80 examples, and a separate direct qualification metric alongside the original holdout score.

## Employer prose results and every miss

The baseline at `9254ab4` was measured by the owner on 9,063 postings. Jobs without skills fell from 2,033 to 215, with unchanged years, fresher, level and classifier. The owner confirmed the long requirement lists and preferred assignments. Five of 14 hidden negatives leaked skills. Those live and hidden results belong to the prior revision. Neither set is available for a new run here.

On the supplied `company.jsonl`, **82/83 correct (98.8%)**. Of 50 negatives, 49 stayed empty and one gave a skill. All 33 positives retained every labelled skill. Before the change all 50 negatives gave skills and the same 33 positives passed. Score each target sentence in isolation across required, preferred and duties. For a second check, replay the heading and previous line, counting only new skill names on negatives. No names, title frequencies or labels feed the production rules.

- **Only company miss, n=63.** “This is true across their entire digital landscape ... emerging technologies like agentic ai” gives `AI agents` as a duty and medium-confidence fallback. The excerpt has no heading or prior line identifying the subject. It reads as background, but a broad ban on descriptions of technologies would also threaten actual stacks.

`skill_employer.go` checks employer and product predicates, investor and award language, benefits and recruiting notices within each clause. Team engineering work and direct candidate evidence remain eligible. Recruiter contact warnings take precedence over team wording. The context rules for ECR, CISA and FishEye reject unrelated industry meanings. An extraction-only programming cue recognizes capitalized Go in “services in Go”. The classifier and skill entries are unchanged.

## Current dev results and every miss

**78/80 (97.5%), zero negative leaks** against the original unedited labels. The earlier score was 79/80. With only the newly requested interpretation of row 24 applied to scoring, the result is **79/80**. No fixture labels were changed.

- **n=14** remains the other-team disagreement described below.
- **n=24** expects required under “Ideally, you’ll have”. Bash, CI/CD and Python are all present as preferred per the new heading instruction. The original label conflicts with that instruction.

Direct qualification precision and recall remain 77.50% and 76.86% on the 128 older excerpts. Inspect the measured run with `gh run view 51611517689` and `gh api repos/yashkumarvaibhav/naukri247/actions/jobs/159524838134/logs`. The extraction sample runs both `TestAuditHoldoutSkills/CompanyLines` and `TestAuditHoldoutSkills/DutiesDev`.

## Prior dev results at 9254ab4

**79/80 (98.75%, displayed as 98.8%), 0 none rows with a skill.** The original main-based test run scored 27/80. The fixture retains every supplied field except job ID. Score the heading and text together using the supplied title. A positive needs an accepted band and all named skills in it. A duty promoted by fallback still counts as duty. A negative checks all lists. This measures label coverage, not exact-set precision.

- **Only miss, n=14.** Key Responsibilities, “working with Physical Design teams to optimize clock topology”. Expected duty `Physical design`, got none. This appears inconsistent with the other-team rule. The work described is clock planning with that team. No exception was added.

The older 128-excerpt audit scores the resulting required and preferred lists against qualification-only labels. Precision was 67.88% with recall 76.86% (93 correct, 44 extras, 28 missed), versus 77.50% and 76.86% (93/27/28) in the registry report. That fixture has empty qualification labels even for explicit work with MATLAB, Python or gRPC. Keep the raw score and log fallback rows and direct-only results separately. Archived direct skills scored 91.18% precision and 100% recall on 56 snippets.

## Verification

Push only `git push origin HEAD:refs/heads/task/skills-from-duties`. Inspect with `gh run view 51606615960` and the job log via `gh api repos/yashkumarvaibhav/naukri247/actions/jobs/159508221085/logs`. CI runs `go vet ./...`, `staticcheck ./...`, `gosec ./...`, `govulncheck ./...`, `go test -race ./...`, the classifier, extraction and publication samples in `.github/workflows/crawler.yml`, then CGO-disabled Linux amd64 and arm64 builds. The extraction sample includes `TestAuditHoldoutSkills/DutiesDev`. No local build or test, database access, external job request, deployment or merge.

## What changed

Only the crawler and docs changed. The shared `jd.Split`, classifier, vocabulary, profile catalog, API, web, schedules, workflows, schema, RulesVersion and extraction version 7 stay unchanged. The isolated skill pass reads one line at a time. It preserves inline heading content, including trailing plus signs in C++, and splits optional prose by clause. A new role heading, an unfamiliar title or colon heading, or a clear candidate requirement or work instruction can resume extraction after ignored text. Product descriptions, benefits and other boilerplate also have clause filters outside ignored sections.

Duty evidence is stored separately in `details.skills_duties` (first 40 distinct names, sorted). Only an empty required list borrows it at medium confidence with source `duties`. Explicit requirements stay high confidence. The required/preferred union supplies job skill IDs. Re-extraction clears stale duty evidence. The read-only preview adds `jobs_no_skill_to_some` and two mutually exclusive counts. `no_skill_to_some_rule4` means required source duties. `no_skill_to_some_rule2` covers the remaining gains, including headings and preferred-only evidence. No live preview was run here.

## Before and after

The before column uses the regression run on the 947c6df logic after the staticcheck-only fix. R means required, P preferred and D duties. Empty means all three lists were empty.

| Posting excerpt | Before | After |
|---|---|---|
| Solid SQL skills; PostgreSQL preferred. / Python | P Python | R SQL, Python · P PostgreSQL |
| CCNA required; CCNP preferred / Linux | P Linux | R CCNA, Linux · P CCNP |
| Experience with Kafka is preferred. / Redis / Docker is a strong plus. / SQL | P Redis, SQL | R Redis, SQL · P Kafka, Docker |
| You must also have Python skills. / SQL | P SQL | R Python, SQL |
| About 3 years of experience with Python / SQL | Empty | R Python, SQL |
| Validate JSON values / PostgreSQL | Empty | R JSON, PostgreSQL |
| Experience with SQL / Must-haves / Python and Docker | R SQL · D Python, Docker | R SQL, Python, Docker |
| What we would love / Redis | R from D Redis | P Redis |
| About Adobe / What we are looking for in you / SQL | Empty | R SQL |
| What we offer / What you’ll bring to the table / Java | Empty | R Java |
| About us / You are likely to succeed if you / Know Python | Empty | R Python |
| What we offer / Your first assignment / Build services with Python. / Experience with Redis. | Empty | R Redis · D Python |
| Working with Jira and Confluence for work management and team coordination | Empty | R Jira, Confluence |
| Experience working with Kafka and Spark in agile teams | Empty | R Agile, Kafka, Spark |
| SQL / platform integrations / Our products / Maintain Linux servers | R SQL plus 11 catalog names · D Linux | R SQL · D Linux |

## Prior limits at 947c6df and 9254ab4

The owner measured 2,033 → 262 jobs without skills and unchanged years, fresher, level and suggested ranges on 9,063 jobs at 947c6df. Those are historical results. The allowed input has headings and 80 labeled snippets, so the final full-catalog counts, all main-to-tip skill losses and the actual 55–78-skill postings remain unverified. No employer-wide frequency data is available in these inputs. The long-list regression holds the vocabulary constant across explicit experience, a platform catalog, customer usage and training benefits. Heading and employer detection remain heuristic. At 9254ab4 the language cues rejected ambiguous bare Go in “Design APIs with Go and gRPC” while accepting Golang. The first implementation's archived precision test compares direct requirements against the old qualification labels, excluding medium-confidence duty fallback. The separate dev and posting tests exercise that fallback.
