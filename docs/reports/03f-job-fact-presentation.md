# 03f employer job facts and suggested experience

Date: 2026-12-02. Branch `task/03f-job-fact-presentation`, based on audited 02e-b `e6a8fc3a9d18ef245a5f6eaff7cbc9aeae40f689`. No production migration, crawl, or deploy.

## Progress

- Audit follow-up from `caaf3c1` covers safe archive projection, legacy 0–1 provenance and stated month formatting. Exact CI receipts for the follow-up are recorded below as the runs finish.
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

The private detail shows employer years as it did ("4–7 years", "7+ years", "Up to 2 years", "Experience not stated", "Experience range unclear"). When only a suggestion exists, the same year wording is followed by the exact text `Naukri24x7 suggested` in a separate element with a left border. Annual pay reads "₹24,00,000–₹36,00,000 a year", with ", CTC" or ", fixed pay" when the archive recorded that basis. A monthly salary column reads "a month" under Pay. Stipend is its own row, "a month". A foreign range is "Stated pay" plus "Not converted to INR". If none of those are supported, the detail says "Pay not stated". Cards still use employer years only, so a suggestion does not look like a stated range in the list.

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
- The crawler already stores a monthly India salary as an annual INR figure (`period = year`). This screen labels that stored unit "a year". It does not multiply again. A row whose salary period is literally `month` is labelled "a month" and is not called a stipend.
- Suggestions are not on the card. The card still says "Experience not stated" when the employer left years blank, including when the detail shows a suggestion. Hard filters keep that unknown-years behaviour.
- The full Key facts box, match score, and "from the description" hints for other extracted fields are still not on the page.
- Screenshot fonts are the CI fallback fonts. Production was not opened. At 1280 the sticky panel shows the new rows; the job-type value can sit on the bottom edge and the panel scrolls for the rest.
- 04f is on its own worktree. These captures cover the panel layout on 03f. The integrated 04f layout will need its own evidence.
- Migration numbers 010, 012 and 013 are outside this change. No production queries, deployment or merge were run.
