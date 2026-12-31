# Employer posting days · 2027-01-01

**Progress** · Owner confirmed the initial ten on `383da359` (run 53021027146). Synthetic cases first, then scoped employer HTML, embedded state and JSON row changes on `task/own-page-days`. No real page fixtures. The reader reaches `CareerDates` through detail proof or scoped cards and scripts. JSON-LD also uses `JobDates` on a verified single detail.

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

## Follow-up F1–F4 · index-2 predictions

Broad CSS token matching hid theme wrappers. Ordinary section headings also closed the job prematurely. The follow-up distinguishes both from genuine editorial or neighboring blocks. JSON-LD now compares entries across scripts independently of expiry. Duplicate matching days must agree.

| File | Expected | Evidence or limit |
|---|---|---|
| 54491 | 2026-11-03 | Basic information heading and article layout hid sibling fields. |
| 34661 | 2015-10-17 | Blog layout wrapper hid the H5 and paragraph. |
| 34590 | ≈ 2026-09 | Ordinary section headings preceded a four-month age. |
| 43427 | 2026-02-19 | Body theme class hid the exact JobPosting. |
| 43464 | 2026-07-15 | Theme classes hid the heading needed for page metadata. |
| 46244 | 2023-11-23 | Theme wrappers and abbreviated specialization obscured a single job heading. |
| 34420 | 2026-04-23 | Exact title and URL. No intrinsic rejection found in the saved schema. Expiry is separate. |
| 33090 | 2025-06-20 | Indexed category, canonical detail URL and visible heading corroborate the single schema entry. |
| 34763 | 2026-12-04 | Indexed title has a middle-dot qualifier. Four schema jobs. |
| 45983 | 2026-08-18 | Two jobs share an application fragment. Match title independently of expiry. |
| 57233 | 2026-06-23 | Cities appended to title. The schema page address identifies the job. |
| 34254 | 2026-09-03 | Indian jobs heading resolves a numeric day in the title-bound table. |
| 34615 | 2026-11-17 | Streamed replacement section and abbreviated experience suffix. |
| 34334 | ≈ 2026-02 | Experience suffix before an eleven-month age. |
| 43381 | None | Indexed workforce statistic. October 28 belongs to a separate card. |
| 57220 | 2024-11-19 | The labelled date immediately precedes an explicit matching title paragraph. |
| 33393 | None | Indexed text occurs under experience in the October 15 card. December 4 belongs to another job. |
| 34798 | None | Indexed experience level differs from the actual job heading. |
| 34258 | 2026-12-31 raw | Exact schema title and URL. Moving clock unresolved. |
| 34515 | 2026-12-31 raw | Matching title and www host variant. Moving clock unresolved. |

Approximate months assume a January 2027 read. Store `TestPublicationHistoryAndProjection` applies a later day and asserts the earlier source, canonical, search and published dates survive. This does not establish the first read's accuracy.

**Checks** · Bounded Python inspection, `gofmt -w`, `git diff --check`. Builds and tests only in crawler Actions. Owner replay from `crawler/` with `NAUKRI247_OWN_DAYS=/path/to/input go test ./internal/platform -run '^TestSavedOwnDays(Second)?$' -count=1 -v` logs evidence without list admission. Follow-up and hidden holdout await replay.

D-266 · `b88f577eec15faaeb52099b9d98ee76219693624`, run 53024830977, build 164186754542. Unused priorCompetition and priorHeadings in publication_html.go:166–167 blocked compilation. Restore the saved heading state on leaving an unrelated card.
