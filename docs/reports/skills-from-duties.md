# Skills from duties and outside recognized sections

## Progress

- 2026-12-24: Started on `task/skills-from-duties` from `main` (`51484fc`).
- Commit 1 (`50e6a83`): Fixed the three registry audit leftovers in `crawler/internal/skills/registry.go` with regression tests in `registry_test.go` (official certificate colons such as `Microsoft Certified: Azure Data Engineer Associate` and `Microsoft Certified: Power BI Data Analyst Associate` while keeping `Languages: Python, Go` and `AWS: VPC, EC2`; `SWIFT` rejected next to payments, SEPA, ISO 8583, ISO 20022, and IBM MQ while preserving mobile `Swift` with iOS cues; `excel` verb forms). `registry.json` skill entries and `profile-catalog.json` are unchanged.
- Commit 2 (`674da8d`): Added failing tests first (`crawler/internal/extract/skills_duties_test.go`, `TestAuditHoldoutSkills/DutiesDev` against `crawler/internal/extract/testdata/duties-dev.jsonl`, and `TestReextractNoSkillToSomeAndDutiesRecompute` in `crawler/internal/store/reextract_test.go`). Red CI run [51584198600](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51584198600) confirmed baseline failures (`duties_dev total=80 right=27 (33.8%) none_with_skills=0`, all `TestSkillsFromDutiesPostings` subtests, and `TestReextractNoSkillToSomeAndDutiesRecompute`).
- Commit 3: Added dedicated skill section pass (`crawler/internal/extract/skill_sections.go`), `details.skills_duties` (`details.go`), Rules 1–5 skill splitting and duty fallback (`coverage.go`), and `reextract --dry-run` no-skill-to-some Rule 2 / Rule 4 breakdown (`store/reextract.go`).

- Resumed at `947c6df`. Removed the unused initial assignment in skillSplit to unblock staticcheck and obtain the first implementation test result.
- Added regression tests before changing behavior. They compare all three buckets, including main's standalone headings, and contrast long employer catalogs with explicit requirements.
