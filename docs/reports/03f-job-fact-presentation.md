# 03f employer job facts and suggested experience

Date: 2026-12-02. Branch `task/03f-job-fact-presentation`, based on audited 02e-b `e6a8fc3a9d18ef245a5f6eaff7cbc9aeae40f689`. No production migration, crawl, or deploy.

## Progress

- Private job detail reads a typed projection of employer experience, India pay, stipend, foreign pay, and title-suggested years.
- Suggestions stay out of `experience_min` / `experience_max` and out of the hard years filter.
- Signed-out preview stays title and company. The saved-list fallback does not grow a pay row.
- Migration number 011 is reserved here. 010 is unused (Keka/Zoho).
- CI run IDs and screenshot artifact IDs are filled in after the implementation push. This paragraph is updated in the follow-up commit.

## What changed

`crawler/internal/store/migrations/011_published_job_facts.sql` replaces `jobs.published_jobs` and appends columns. The API login still has only `SELECT` on that view. `jobs.details` is not a view column.

A pay or stipend number is published only when the column and the matching `details` fact agree (`source` `api` or `rules`, confidence `high` or `medium`) and the unit is explicit:

- `salary_currency = INR` and `salary_period = year` → `pay_unit` `INR/year`
- `salary_currency = INR` and `salary_period = month` → `pay_unit` `INR/month` (labelled on screen as a month, not annualised again)
- empty currency or period, a non-INR salary column, a `title` source, low confidence, or a column/archive mismatch → no India pay
- stipend columns that match `details` → `stipend_unit` `INR/month`
- `foreign_pay_range` matching `USD 100000-120000` style text → `foreign_pay`, never copied into the India pay columns
- open bounds stay open (min only or max only). An inverted pair is withheld.
- amounts outside 0..1,000,000,000 are withheld

`suggested_min`, `suggested_max`, and `suggested_label` are set only when both employer year columns are null and `details.suggested_experience` has label `Naukri24x7 suggested`, source `title`, confidence `medium`, and a closed 0..60 year band. The label text is copied from that object. Cohort, method, and evidence counts stay in the archive.

`GET /api/jobs/{slug}` adds `payMin`, `payMax`, `payUnit`, `payBasis`, `stipendMin`, `stipendMax`, `stipendUnit`, `foreignPay`, `suggestedMin`, `suggestedMax`, and `suggestedLabel`. The list query does not select those columns. `GET /api/jobs/{slug}/preview` is still `SELECT title, company`. Gateway, session, and `Cache-Control: private, no-store` are unchanged.

The private detail shows employer years as it did ("4–7 years", "7+ years", "Up to 2 years", "Experience not stated", "Experience range unclear"). When only a suggestion exists, the same year wording is followed by the exact text `Naukri24x7 suggested` in a separate element with a left border. Annual pay reads "₹24,00,000–₹36,00,000 a year", with ", CTC" or ", fixed pay" when the archive recorded that basis. A monthly salary column reads "a month" under Pay. Stipend is its own row, "a month". A foreign range is "Stated pay" plus "Not converted to INR". If none of those are supported, the detail says "Pay not stated". Cards still use employer years only, so a suggestion does not look like a stated range in the list.

## How to run

No local build or test was run. GitHub Actions on push of this branch:

- crawler workflow, including `TestPublishedJobFacts`
- api workflow, including `JobsIntegrationTest` and the connected browser run
- web workflow (the new browser spec skips there because `NAUKRI247_ACCOUNT_CI` is unset)

Connected screenshots are in the api artifact `naukri247-accounts-browser-<sha>` under `web/test-results/connected/`. Names:

- `facts-pay-panel-dark` and `facts-pay-panel-light`, panel beside the list
- `facts-pay-standalone-dark` and `facts-pay-standalone-light`
- `facts-suggested-panel-dark` and `facts-suggested-panel-light`
- `facts-suggested-standalone-dark` and `facts-suggested-standalone-light`
- `facts-stipend-standalone` and `facts-foreign-standalone`

Each of those is captured at 360px and 1280px.

## Limits

- 011 is not applied to Azure. Do not install an API jar that selects the new columns until `naukri247 migrate` has applied 011. Until then the detail read fails and the site uses the saved list. This task does not migrate or deploy.
- Stored rows are unchanged. Legacy synthetic 0–1 year columns still display as employer years, and a suggestion on those rows stays hidden, until a later crawl rewrites them.
- The crawler already stores a monthly India salary as an annual INR figure (`period = year`). This screen labels that stored unit "a year". It does not multiply again. A row whose salary period is literally `month` is labelled "a month" and is not called a stipend.
- Suggestions are not on the card. The card still says "Experience not stated" when the employer left years blank, including when the detail shows a suggestion. Hard filters keep that unknown-years behaviour.
- The full Key facts box, match score, and "from the description" hints for other extracted fields are still not on the page.
- Screenshot fonts are the CI fallback fonts. Production was not opened.
