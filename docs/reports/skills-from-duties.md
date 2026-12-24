# Skills from duties and outside recognized sections

## Progress

- 2026-12-24: Started on `task/skills-from-duties` from `main` (`51484fc`).
- Commit 1 (`50e6a83`): Fixed the three registry audit leftovers in `crawler/internal/skills/registry.go` with regression tests in `registry_test.go` (official certificate colons such as `Microsoft Certified: Azure Data Engineer Associate` and `Microsoft Certified: Power BI Data Analyst Associate` while keeping `Languages: Python, Go` and `AWS: VPC, EC2`; `SWIFT` rejected next to payments, SEPA, ISO 8583, ISO 20022, and IBM MQ while preserving mobile `Swift` with iOS cues; `excel` verb forms). `registry.json` skill entries and `profile-catalog.json` are unchanged.
- Commit 2: Added failing tests first (`crawler/internal/extract/skills_duties_test.go`, `TestAuditHoldoutSkills/DutiesDev` against `crawler/internal/extract/testdata/duties-dev.jsonl`, and `TestReextractNoSkillToSomeAndDutiesRecompute` in `crawler/internal/store/reextract_test.go`).
