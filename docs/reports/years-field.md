# Experience field precedence · 2027-01-01

## Progress

Tests first at `d8cf86bdcd2144895aa832f06fa6e291e5959834`. [Actions 53148195078, crawler / other](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53148195078/job/164581147478) failed in `TestWholeJobOverField` at years_field_test.go:26 and :30. A 6–8 header lost to API 2–4 on ingest and replay. Both extended precedence tests failed too. First fix at `b3aba75a`, followed by stricter context checks.

## Rule and limits

CR-6 keeps a parsed field unless the selected required text statement clearly covers the whole role and is strictly disjoint in months. Endpoints count, open maxima stay open. Check the title and full text beyond the eight stored excerpts. Leave uncertain cases with the field, including numeric titles, degree paths, unlabeled bands, disputed levels or locations, ambiguous range-plus notation, company history, preferences and specialty-only durations. The gate can miss valid roles with unfamiliar wording or unrelated additional durations.

The existing reader and no-field path stay unchanged. The winning reading drives seniority, fresher and early-career flags and selected requirements. On override, details retain the raw site field, text bounds, selected quote and `text over site field`. Replay removes stale reasons. Keka, RippleHire, Zoho Recruit, BambooHR and generic career pages share this path. Extraction version is 10. **A filter.RulesVersion bump is needed before rollout** and is deliberately deferred.

## Evidence

Extended `TestStructuredExperienceWinsOverDescription` and `TestStoredExperienceReading` while retaining skill-only expectations. Updated version assertions in `TestRegistryOnlyChangesSkills` and `TestSkillsFromDutiesPostings`. Added `TestWholeJobOverField`, `TestKeepSiteYears` and `TestExportBounds`. Used gofmt, git diff --check and GitHub Actions crawler tests, lint and builds only.

Known labels counted from known.jsonl with Python JSON and Counter. 56 text, 14 field, 13 unclear, 5 overlap. **Changed right, changed wrong and left are unmeasured** pending an authorized run with the local file. The task workflow accepts no file input. No examples committed.

From `crawler/` on an authorized runner, use `go run ./tools/years-field < known.jsonl > new.jsonl`. For the baseline, copy just the same main.go under `crawler/tools/years-field/` at `4aac3820` and repeat. Output uses id, from, to, source and reason. A blank upper endpoint is open for known minima. Count an override as right only if decision is text and both bounds equal show.
