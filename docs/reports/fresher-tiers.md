# Fresher tiers and in-place editing · D-180

## Progress

### Release polish after the 9d53174 audit

The desktop rail uses three full-width rows at 900px and above. The phone sheet keeps one horizontal group. CSS alone changes the layout, so native radios, keyboard navigation and GET submission are unchanged. On desktop the level fact gets extra width and its reason inherits the value font size without the note border or inset.

Both All jobs and For you show **Early career · ≤1 yr**. A minimum below 12 months gets **Asks for up to 1 year**. A 12-month or year-only one-year minimum keeps **Asks for at least 1 year**. The Experience fact still displays the stated units.

The [polish API runs](https://github.com/yashkumarvaibhav/naukri247/actions/workflows/api-task.yml?query=branch%3Atask%2Ffresher-tiers) publish the SHA-specific gallery described below. The connected browser checks row geometry, right-aligned hints, one-line desktop labels, reason styling and the six-month detail. The gallery adds `six-month-detail` to the existing views at both sizes and in both themes. Unit coverage checks 1, 6, 11, 12 months and the year-only fallback. Use the exact run IDs and artifact link in the handoff to distinguish this revision from the [audited gallery](https://github.com/yashkumarvaibhav/naukri247/actions/runs/49177804761/artifacts/16704350094).

### Original implementation

Implementation and regression coverage are on `task/fresher-tiers` from `dfdf064`. The initial [crawler run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/49177207146) passed. Check the final SHA in the [branch runs](https://github.com/yashkumarvaibhav/naukri247/actions?query=branch%3Atask%2Ffresher-tiers) for the release evidence. No deployment, production migration, or re-extraction is part of this task.

## View diff and tier table

[037](../../crawler/internal/store/migrations/037_fresher_tiers.sql) replaces the two security-barrier views in place, preserving ownership and grants. Relative to 035, the browse projection adds a one-row calculation for minimum months and appends nullable text `fresher_tier` after `last_checked_at`. All prior columns, the last-seen window, backfill gate, `NOT j.tech_unsure` and active-hold exclusion remain. Relative to 014, matching appends the same column after `suggested_posts` and retains the application deadline. Neither view exposes the details document.

| Stored evidence on a flagged row | Tier |
| --- | --- |
| internship, apprenticeship, no_experience_required, freshers_can_apply, graduate_eligibility, entry_level_eligibility, eligible_batch | fresher |
| early_career_title for graduate or entry roles | fresher |
| low_experience_minimum at zero months | fresher |
| low_experience_minimum at 1–12 months, including six months rounded to zero years | early_career |
| early_career_title for Junior or Jr. with no stated minimum | early_career |
| Missing flag or unsupported reason | null |

The stored extraction reason already incorporates the eligibility vetoes. Validated month facts take precedence over years multiplied by 12.

## API and browser contract

`GET /api/jobs` uses the same predicate for counts and cursor pages. Omission and `0` disable the filter, `1` selects only fresher, and `early` selects both tiers. Other API values return HTTP 400 `invalid_fresher`. Signed-in cards and details add nullable `fresherTier`. The public preview stays title and company only.

Matching and saved searches accept `fresherLevel` of `fresher` or `early_career`. Legacy true maps to fresher on read. Matching uses the selected tier for its existing missing-years pass after employer ranges and opted-in estimates. Ranking weights are unchanged.

The GET form, sheet, pager and detail return use the same query. Saved data pauses the filter. The fact shows a reason separately from the stated experience. The two empty states keep unrelated filters.

## Caret regression

Replacing the browse subtree detached the active input. Focusing the response copy restored older text with the insertion point at the beginning. During an edit, panel.ts now replaces the header, filter label and results around the connected rail. Input cancels prior requests, including while reading the body. Composition waits for completion before submitting. The connected browser test waits for the browse refresh, types rstack, checks browserstack at offset 12, the original node and final results, then checks selections in both year boxes.

## CI and gallery

Only GitHub Actions runs tests. Push the branch with crawler and web changes to trigger all three workflows. The crawler race suite exercises the view and grants. API integration covers totals, paging, legacy documents and matching. Web runs type checks, unit and browser tests. The API workflow runs [fresher-filter.spec.ts](../../web/browser/fresher-filter.spec.ts) with the connected Worker and again with the production build.

Open the [API run artifacts](https://github.com/yashkumarvaibhav/naukri247/actions/workflows/api-task.yml?query=branch%3Atask%2Ffresher-tiers) for the matching tip and download `naukri247-fresher-filter-<sha>` (seven-day retention). The PNG names identify filter-off, freshers, early, fresher-chip, early-chip, detail, empty and early-empty, each at 1440 and 360 in light and dark. The final handoff links the exact run and artifact.

Local commands were limited to source inspection, editing, Git commits and pushes, and GitHub CLI status and artifact queries. No local tests, build, database, browser or remote server session.
