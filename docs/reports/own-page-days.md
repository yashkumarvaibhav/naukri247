# Employer posting days · 2027-01-01

**Progress** · Synthetic cases first, then scoped employer HTML, embedded state and JSON row changes on `task/own-page-days`. No real page fixtures. The reader reaches `CareerDates` through detail proof or scoped cards and scripts. JSON-LD also uses `JobDates` on a verified single detail.

| File | Expected Posted day | Why the original read missed it or should abstain |
|---|---|---|
| 34506 | 2026-05-06 | The title is a job-title div. The icon and ISO label already parse once bound. |
| 34588 | 2026-12-11 | A device notice adds an H1 before the explicit job heading, suppressing the label and span. |
| 34974 | 2026-11-25 | Doubled title whitespace breaks exact state matching. The compact zone already parses. The direct JSON-LD path may already succeed. |
| 43515 | 2026-12-09 | No heading tag. The application metadata corroborates the visible title div before the ordinal sibling. |
| 45959 | 2025-09-09 | A generic H1 precedes the job H1. The emoji and bold label already parse. |
| 45978 | 2025-10-08 | A parenthesized experience range and repeated role label make the headings look like competing jobs. |
| 34919 | None | The only publication belongs to site settings. A numeric ID collision with the job query cannot bind it. |
| 45942 | 2026-12-23 | Capitalized title and slug keys were missed. The record was published under two minutes after creation. |
| 52713 | None | The shared URL does not identify the entry. Publication follows the edit by 19 ms, 15 days after creation. |
| 33647 | None | The indexed caption describes a category. December 29 belongs to a different role in the jobs array. |

For the three abstentions there is no reliable online-since bound. The CMS rule treats a save within five minutes of publication more than 24 hours after creation as an edit. Ambiguous slash days require Indian locale or domain evidence.

**Checks** · Inspected bounded saved snippets with Python, formatted changed Go with `gofmt -w` and ran `git diff --check`. Builds and tests are Actions-only. For owner replay from `crawler/`, run `NAUKRI247_OWN_DAYS=/path/to/input go test ./internal/platform -run '^TestSavedOwnDays$' -count=1 -v`. This logs evidence by filename for the indexed title and address, without running list admission. The ten predictions and broader sample await offline replay.
