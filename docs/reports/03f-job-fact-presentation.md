# 03f employer job facts and suggested experience

Date: 2026-12-02. Branch `task/03f-job-fact-presentation`, based on audited 02e-b `e6a8fc3a9d18ef245a5f6eaff7cbc9aeae40f689`. No production migration, crawl, or deploy.

## Progress

- 03f-c merged live 04f from `8766ec2` as the second parent of `cb77ffd`. The 04f detail and toolbar carry the 03f facts. The D-080 walkthrough fixes and their CI checks are described below.
- Audit follow-up from `caaf3c1` covers safe archive projection, legacy 0–1 provenance and stated month formatting. All three workflows passed on the implementation commit `016a9e7`. The following report commit also narrows the screenshot artifact to the original PNGs and receives its own exact-head runs.
- Private job detail reads a typed projection of employer experience, India pay, stipend, foreign pay, and title-suggested years.
- Suggestions stay out of `experience_min` / `experience_max` and out of the hard years filter.
- Signed-out preview stays title and company. The saved-list fallback does not grow a pay row.
- Migration number 011 is reserved here. 010 is unused (Keka/Zoho).
- Implementation commit `1241fdb6d66408c5d5a7a3cb8afb42cfb7ee13fa` failed all three workflows: crawler [46806931383](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46806931383), api [46806931333](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46806931333), web [46806931297](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46806931297). The Java suites passed. The failures were the migration-version lock, a transaction left aborted after the missing `details` column, a rupee sign in a job title, and browser assertions that expected a standalone frame on a normal job URL.
- Check fix `fcb52c191e28103fbb98714fc615b634a1284b21`: crawler [46808366042](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46808366042) and web [46808366020](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46808366020) passed. Api [46808366263](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46808366263) passed the browser suite, then failed because google-java-format had not been applied. Those screenshots were reviewed.
- Code commit `7bb2bc53885fbde213b5bac9e251581b317d8053` is Java whitespace only. Green Actions for that commit:
  - crawler [46810115289](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46810115289)
  - api [46810115243](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46810115243)
  - web [46810115275](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46810115275)
- Screenshot artifact [naukri247-accounts-browser-7bb2bc53885fbde213b5bac9e251581b317d8053](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46810115243/artifacts/15571601227), artifact id 15571601227. The pixels reviewed are from api run 46808366263. `7bb2bc5` does not change the Worker, and that run's browser suite passed again.

## What changed

`crawler/internal/store/migrations/011_published_job_facts.sql` replaces `jobs.published_jobs` and appends columns. The API login still has only `SELECT` on that view. `jobs.details` is not a view column.

A JSON number must match a bounded integer pattern inside a `CASE` before PostgreSQL casts it to a suggestion or month bound. Salary and stipend validate the JSON type and canonical text against the existing bounded numeric columns, with no numeric cast of archive input. Inverted ranges are withheld. A malformed fact is omitted from the detail response.

New crawler extractions set `details.employer_numeric_experience` to `true` for stated numbers, including a literal 0–1 year range. Month facts preserve the original bounds and omit the open side. For older `N+ months` archives that duplicated the lower bound, the original open year bucket identifies the open side. The extraction leaves the filter year buckets and eligibility inputs as before.

A private detail with an unmarked legacy 0–1 year range shows “Experience not stated” and no suggestion. Valid month facts take precedence over the year bucket, including `6 months`, `18+ months`, `Up to 6 months` and `0 months`. The marked 0–1 fixture displays `0–1 years`. The filter and list still use the stored years, and the packaged fallback keeps its existing formatter and data.

A pay or stipend number is published only when the column and the matching `details` fact agree (`source` `api` or `rules`, confidence `high` or `medium`) and the unit is explicit:

- `salary_currency = INR` and `salary_period = year` → `pay_unit` `INR/year`
- `salary_currency = INR` and `salary_period = month` → `pay_unit` `INR/month` (labelled on screen as a month, not annualised again)
- empty currency or period, a non-INR salary column, a `title` source, low confidence, or a column/archive mismatch → no India pay
- stipend columns that match `details` → `stipend_unit` `INR/month`
- `foreign_pay_range` matching `USD 100000-120000` style text → `foreign_pay`, never copied into the India pay columns
- open bounds stay open (min only or max only). An inverted pair is withheld.
- amounts outside 0..1,000,000,000 are withheld

`suggested_min`, `suggested_max`, and `suggested_label` require null filter-year columns, no employer number or month fact in the archive, and a `details.suggested_experience` object with label `Naukri24x7 suggested`, source `title`, confidence `medium`, and a closed 0..60 year band. The label text is copied from that object. Cohort, method, and evidence counts stay in the archive.

`GET /api/jobs/{slug}` adds `experienceMonthsMin`, `experienceMonthsMax`, `payMin`, `payMax`, `payUnit`, `payBasis`, `stipendMin`, `stipendMax`, `stipendUnit`, `foreignPay`, `suggestedMin`, `suggestedMax`, and `suggestedLabel`. The list query does not select those columns. `GET /api/jobs/{slug}/preview` is still `SELECT title, company`. Gateway, session, and `Cache-Control: private, no-store` are unchanged.

The private detail shows employer years as it did ("4–7 years", "7+ years", "Up to 2 years", "Experience not stated", "Experience range unclear"). When only a suggestion exists, the same year wording is followed by the exact text `Naukri24x7 suggested` in a separate element with a left border. Annual pay reads "₹24,00,000–₹36,00,000 a year", with ", CTC" or ", fixed pay" when the archive recorded that basis. A monthly salary column reads "a month" under Pay. Stipend is its own row, "a month". A foreign range is "Stated pay" plus "Not converted to INR". If none of those are supported, the detail says "Pay not stated". Cards still use the stored year bounds.

## How to run

No local build or test was run. GitHub Actions on push of this branch:

- crawler workflow, including `TestPublishedJobFacts` and `TestEmployerNumericExperienceArchive`
- api workflow, including `JobsIntegrationTest` and the dev and production-build connected browser runs. The malformed archive fixture tests both sides of suggestions, salary and stipend through authenticated HTTP reads and asserts 200 with null facts.
- web workflow (the new browser spec skips there because `NAUKRI247_ACCOUNT_CI` is unset)

The original connected screenshots are in [naukri247-accounts-browser-7bb2bc53885fbde213b5bac9e251581b317d8053](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46810115243/artifacts/15571601227) under `web/test-results/connected/`. Names, each captured at 360px and 1280px:

- `facts-pay-panel-dark` and `facts-pay-panel-light`, opened from the list
- `facts-pay-direct-dark` and `facts-pay-direct-light`, a direct `/jobs/{id}` visit
- `facts-suggested-panel-dark` and `facts-suggested-panel-light`
- `facts-suggested-direct-dark` and `facts-suggested-direct-light`
- `facts-stipend-direct` and `facts-foreign-direct`

At 1280 the detail sits beside the list and the resize separator is visible. At 360 the same detail is a full-screen sheet and the separator is not shown. A successful job read does not use `data-panel-standalone`. That attribute is the rate-limit and no-list frame, covered by the Worker unit test.

## Limits

- 011 is not applied to Azure. Do not install an API jar that selects the new columns until `naukri247 migrate` has applied 011. Until then the detail read fails and the site uses the saved list. This task does not migrate or deploy.
- Stored rows receive no backfill or recrawl. Real 0–1 year statements in the older archive have the same year bucket as historical guesses. The private detail suppresses that bucket until a new extraction marks it. An existing valid month fact can still be displayed in months. The detail accepts month values from 0 through 720, consistent with the existing 60-year display ceiling.
- The older archive kept the direction of `N+ months` through the open year bucket. When older extraction stored `minimum` or `up to` as a closed exact-month fact, the detail can only show the archived exact value. New extraction records the open side for those phrases.
- The crawler already stores a monthly India salary as an annual INR figure (`period = year`). This screen labels that stored unit "a year". It does not multiply again. A row whose salary period is literally `month` is labelled "a month" and is not called a stipend.
- Suggestions are not on the card. The card still says "Experience not stated" when the employer left years blank, including when the detail shows a suggestion. Hard filters keep that unknown-years behaviour.
- The full Key facts box, match score, and "from the description" hints for other extracted fields are still not on the page.
- Screenshot fonts are the CI fallback fonts. Production was not opened. At 1280 the sticky panel shows the new rows; the job-type value can sit on the bottom edge and the panel scrolls for the rest.
- The original 03f-b captures predate 04f. The D-080 section below covers the newly integrated panel.
- Migration numbers 010, 012 and 013 are outside this change. No production queries, deployment or merge were run.

## Audit follow-up CI

- `48b571c2e9502a1a3488d798fa48ea933c2c3046` introduced the archive marker, month bounds and guarded casts. All three workflows passed. [Crawler](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46885774099) · [API](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46885774115) · [Web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46885774003)
- `3b95fa2e0f31f85b2c0a58f8ee286cc5438bed7e` added the API and Worker changes. Crawler passed. The API Java suite passed all 13 `JobsIntegrationTest` cases, including the malformed archive and provenance fixtures. Dev and production browsers passed before the final Java formatting gate failed. Web caught a browser fixture type inference error. The next push applied the CI-formatted Java source and fixed the fixture tuple typing. [Crawler](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46886675964) · [API](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46886675872) · [Web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46886675778)
- `016a9e76cfb512d4ceffc30021b6bc83c81437e6` passed crawler vet, linters, race tests, extraction checks and both architecture builds. API passed the migration and isolation checks, authenticated job API tests, dev and production browsers, fallback checks and Java formatting. Web passed unit tests, typecheck, build, Worker output checks and browsers. [Crawler](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46887124067) · [API](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46887124183) · [Web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46887124199)
- The production Worker artifact contains dark and light captures at 360px and 1280px. In addition to pay and suggestions, `facts-legacy-years-*`, `facts-marked-years-*`, `facts-exact-months-*`, `facts-minimum-months-*`, `facts-maximum-months-*` and `facts-zero-months-*` show the audit cases. [Browser captures for `016a9e7`](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46887124183/artifacts/15607292849)

The current branch tip gets a separate set of CI runs and a screenshot artifact named `naukri247-job-facts-<headSha>`. These are the read-only commands used to verify the runs after each push.

```bash
gh run list --branch task/03f-job-fact-presentation --commit "$(git rev-parse HEAD)" \
  --json name,headSha,status,conclusion,databaseId,url
gh run view RUN_ID --log-failed
```

## D-080 owner walkthrough

### 1. Detail top edge

The list heading, introduction and saved notice were above the shared shell, placing both columns below them. They now lead the results column. The job panel lines up with the content's top edge before the list scrolls. The browser checks the shell and panel rectangles and captures `walkthrough-01-aligned`.

### 2. Closing collapsed results

The collapse flag outlived the detail and kept the results hidden. Closing clears the flag, restores the list and returns focus to the initiating card when present. The browser collapses and leaves with the ×, Escape and browser Back, checking the results, URL and focus after each. Captures show both the collapsed and restored views.

### 3. Job in a new tab

`layout=job` shared a narrow, left-aligned fallback frame. The intentional standalone tab now has a full-width surface and a centred reading column. The browser opens the actual popup, measures its width and column centre, and captures both themes. A signed-out request still returns the preview with title and company.

### 4. Profile resizing and horizontal fit

The Profile dialog used a fixed width and the editor used a horizontally scrolling section nav. Profile now uses the job separator's width limits, drag and keyboard handling. Section buttons wrap inside the available width. The browser drags, presses ArrowRight, Home and End, checks the narrow and wide limits, and captures both. It checks page and panel `scrollWidth <= clientWidth` at 360, 1280, 1440 and 1920 across results, open and collapsed jobs, Profile dialog and page in saved and editor modes, and standalone jobs. The mobile collapsed check narrows an already-collapsed desktop view to 360px because the phone sheet has no collapse control.

### 5. Independent list and detail scroll

Sticky positioning constrained the job panel to the bottom of the results container, so it moved up as the footer entered the viewport. The detail and divider now stay pinned to the viewport while the document scrolls. The browser wheels the list to the footer and compares both the panel rectangle and its inner scroll offset. It then wheels the detail and checks that only its inner scroller moves.

### Sticky head edge

The header used to end at the company line. It now ends with padding and a theme border above the clipped scroller. The browser measures that seam and captures the long PayPal job while it is scrolled in both themes.

### Sign-in navigation check

The fixture keeps its session, so the sign-in bootstrap can redirect immediately back to the job. The test registers a waiter for the document navigation to `/signin?next=/jobs/9001` before clicking. The route and bootstrap behavior stay as on 04f.

The merged production suite also exposed test data sharing through the jobs rate limiter. Browser isolation truncated accounts and restarted their IDs, while the Java process kept its rate windows. The CI fixture now keeps identity sequences advancing, so independent browser sessions receive different account IDs.

The connected and production-build browser runs retain all 04f suites and include `job-facts.spec.ts` and `owner-walkthrough.spec.ts`. The fact captures cover 360px and 1280px. The desktop walkthrough runs at 1280px, 1440px and 1920px.

### 03f-c CI receipts

- The merge `cb77ffd8294ea2bf27992e06fce62e85abe78df7` has `99e7005` and live `8766ec2` as its parents. Crawler passed. Web caught the saved-pay assertion reading Profile script text, and the production browsers hit reused fixture account quotas. [Crawler](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46893905815) · [Web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46893905641) · [API](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46893905583)
- `df567bfe11902e9d633a3d774f0fc26b4ecc61b6` added the walkthrough fixes and checks. Crawler and web passed. The connected walkthrough and job facts checks passed, while one mobile preview test still hit the fixture quota issue. [Crawler](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46895365580) · [Web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46895365117) · [API](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46895365155)
- `1156089e9ffc71e5906ded1d4633b69bde917994` applies the CI account isolation fix. Crawler, web and the full connected suite passed. The linked API run records the production, fallback and stopped-API checks and publishes the two named screenshot bundles. [Crawler](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46896589662) · [Web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46896589807) · [API and browser artifacts](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46896589666#artifacts)
- All three workflows passed on report commit `0387476b1d3ff9f3f91db70db84bbbe620fc0476`. Inspecting the resulting PNGs found that the new tab used Playwright's default 1280px viewport even when its opener was wider. The follow-up explicitly sizes the popup before measuring and capturing it, and checks the viewport before each capture. [Crawler](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46898264352) · [Web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46898264169) · [API](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46898264071)

The API workflow runs Maven verification, then Playwright against the dev and production builds of the Worker connected to the CI API and PostgreSQL fixture. The separate web workflow checks TypeScript, unit tests, browser tests and Worker build output. The crawler workflow runs its race tests, extraction checks and architecture builds. All build and test commands ran in GitHub Actions. The report commit reruns the same workflows. The current push SHA and the `naukri247-job-facts-<sha>` and `naukri247-owner-walkthrough-<sha>` artifacts can be found on its [branch Actions runs](https://github.com/yashkumarvaibhav/naukri247/actions?query=branch%3Atask%2F03f-job-fact-presentation).

Production access, migration 011, backfill, crawl and release were outside the walkthrough work. The task branch contains the merge from main and the follow-up fixes.
