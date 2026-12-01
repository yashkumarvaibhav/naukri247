# 03b — signed-out shared job preview (D-064)

Branch `task/03b-shared-job-preview` from main `7ae00af`. 2026-12-01. CI only; nothing run on the laptop; no merge, no deploy, no production access.

## Progress (for a fresh chat)

- [x] Gateway-only `GET /api/jobs/{slug}/preview` selects `title` and `company` from `jobs.published_jobs`, with a 60/minute client window.
- [x] Signed-out `/jobs/<id>` renders only those fields, noindex, Open Graph title + company, branding, footer and a safe sign-in return.
- [x] Search, full detail and browser API forwarding stay gated. Active signed-in job HTML is unchanged.
- [x] Expired, locked, onboarding and unanswered-prompt sessions still redirect. Invalid, closed and unreadable links show no other job fields.
- [x] First push `600fffc`: web and crawler green; api browser failed because the expiry check visited `/jobs` first (sign-in clears the cookie) and then treated the public preview as a miss. The job URL is now checked while the expired cookie is still presented.
- [x] `1ac1230`: web and crawler green. API stopped at the Java format download (`curl` HTTP 618). `gh run rerun` was blocked, so the next commit retriggered Actions. No Java files changed in that commit.
- [x] `6be1799`: web and crawler green. API suites and every browser step passed. The closing `git diff --exit-code -- api/src` failed. `aa68531` applies that formatter whitespace.
- [x] `aa68531`: api, web and crawler all success. Evidence is below.
- [x] Audit fixes on `242ea7a`: bounded preview limiter, and sign-in always returns to the job. `3a1ae78` web failed because a 450-character list still fitted after encoding. The test now uses a return past 500 characters. api, web and crawler succeeded.

## What changed

**API (LJ-9).** `Jobs.preview` runs `SELECT title, company FROM jobs.published_jobs WHERE id=?` and returns only those two JSON fields. A non-numeric slug still queries id 0: an empty result is 404 `not_found`; a failed read is 503 `jobs_unavailable`. No session. Public preview reads use `PreviewLimiter`, not the signed-in window map: at most 256 clients, 60 per client and 1,024 overall in the current minute. Each admit scans at most 256 slots. Over either cap the answer is 429 `too_many_searches` with `Retry-After`, and the body is still not a job. The client address is `X-Naukri247-Client-IP` only when it arrives with a matching gateway key; otherwise the API connection address is used. `GET /api/jobs` and `GET /api/jobs/{slug}` still require a complete active session. Gateway denial is unchanged.

**Website.** `/jobs/<id>` with no `__Host-naukri247_session` cookie calls that preview from the Worker and does not send the visitor's cookie. The page shows the title, company, naukri24x7 wordmark, footer disclaimer, `noindex`, and Open Graph title + company (`og:description` is the company name, not the posting). "Sign in to see the full job and apply" and Sign up return to that job, keeping only a safe `from`. Description, location, pay, the employer Apply link, other jobs and the saved snapshot are not used. The preview path is not on the browser forwarding allowlist (`/api/jobs/9001/preview` is 404 to the browser).

A presented session is still validated first. An active complete session keeps today's job page (`renderJob` is unchanged, so the panel branch can wrap it). Expired, invalid, locked and onboarding sessions redirect to sign-in; an unanswered profile prompt still goes to welcome. Those redirects, and the signed-out sign-in link, always name that job. A jobs-list `from` is added only when every parameter is a list filter and the whole return is at most 500 characters. Unsupported or overlong context is omitted. If the preview read fails, the signed-out page is "Job unavailable right now" with no job fields. A signed-in read failure still falls back to the saved list.

Responses stay `private, no-store` and `Vary: Cookie`.

## Tests

- API: `JobsPreviewLimitTest` (per-client 429 and Retry-After 55, table cap 256, overall budget 1,024, next-minute reset). `publicPreviewSelectsTitleAndCompanyOnly` (keys, hidden/malformed 404, list and detail still 401 without a session); `publicPreviewRateLimitAnswers429WithRetryAfter` (Retry-After 55, title/company absent, signed-in window map unchanged, then list and detail still allowed); withdrawn id in `crawlerChangesShowUpOnTheNextRequest`. `GatewaySecurityTest` includes `/api/jobs/9001/preview`.
- Web unit: signed-out HTML contract, escaped title, jobs-list `from` kept when it fits, dropped when the link is unsupported or the assembled return exceeds 500 characters (including an expired-session redirect), missing id, extra API fields refused, offline and 429, list still gated, onboarding/prompt/locked/expired redirects, signed-in page still has the Apply link and no preview/OG. `accounts.test.ts` checks the preview read sends no cookie and is not forwarded.
- Browser: `shared-preview.spec.ts` (dev via the full browser run, production via the explicit file list) at 360 and 1280: search stays on sign-in, preview has no location/apply/description, sign-in returns to the exact job, then the existing Apply link; closed ids have no job fields. `private-jobs.spec.ts` covers the unanswered prompt and an expired session on `/jobs/9001` while that cookie is still presented. `jobs-fallback.spec.ts` and `account-unavailable.spec.ts` cover a revoked read and a stopped API without falling back to the saved job.

## Commands

Not run on the laptop. GitHub Actions on the pushed SHA runs `.github/workflows/api.yml` and `.github/workflows/web.yml` (and crawler, unchanged). No production or live-provider commands.

## CI evidence

`600fffc581f3973452d3c1e56dd044134e5478dd` (also contains `d52dd8a`):

- web [46696494981](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46696494981) success.
- crawler [46696495095](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46696495095) success. No crawler changes.
- api [46696495125](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46696495125) failure. Java format, API suites and 54 connected browser tests passed, including `shared-preview.spec.ts` at 360 and 1280. The only failure was `private-jobs.spec.ts` expiry: `/jobs` redirected to sign-in, bootstrap cleared the expired cookie, and the following `/jobs/9001` was the public preview (`http://127.0.0.1:4173/jobs/9001`) instead of another sign-in redirect. Production browser, jobs-down and stopped-API steps did not run because that step failed first.

`1ac1230` checks `/jobs/9001` before that cookie is cleared. Same Java sources as `600fffc`.

- web [46698629255](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46698629255) success.
- crawler [46698629566](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46698629566) success.
- api [46698630196](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46698630196) failure. The format step's `curl` to the google-java-format 1.37.0 jar returned HTTP 618 and exited 22. Later API and browser steps did not run. `gh run rerun 46698630196 --failed` was rejected by the terminal check, so it was not retried.

`6be179969e40344cab6eb72fcefb0c39591c977f` retriggered the same sources:

- web [46699391174](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46699391174) success.
- crawler [46699391345](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46699391345) success.
- api [46699391106](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46699391106) failure at the last step only. Format download, API suites, connected browser (including `shared-preview.spec.ts` and the reordered expiry check), production browser, jobs-down and stopped-API steps all passed. `git diff --exit-code -- api/src` then showed blank lines around `PREVIEW_SQL`, a wrapped preview javadoc, and a wrapped `assertEquals` for "Brand New Backend Engineer". Those three edits are in the following commit.

`aa685313147b82fe9f99d66ec1159ec67426f4a0` is the formatted sources. All three workflows succeeded:

- api [46701663393](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46701663393) success. Includes API suites, connected and production browser (`shared-preview.spec.ts`, expiry while the cookie is still presented), jobs-down, stopped API, and `git diff --exit-code -- api/src`.
- web [46701663271](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46701663271) success.
- crawler [46701663583](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46701663583) success. No crawler changes.

`gh run rerun 46698630196 --failed` was rejected by the terminal check (twice), so the HTTP 618 download was not rerun in place. A local Python line-length scan of `api/src` was also rejected before the first push; formatting was taken from the CI diff instead. Nothing was run on the laptop. The commit that adds this paragraph does not change the sources those three runs built.

Audit fixes, `242ea7a0bba6e146a0aae60dc35ec59996360400` (Java and the return rule are in `3a1ae78`; this SHA only lengthens the overlong-return test):

- api [46709139057](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46709139057) success, including Java format, `JobsPreviewLimitTest`, the preview rate-limit integration test, and the browser suites.
- web [46709139140](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46709139140) success.
- crawler [46709139184](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46709139184) success. No crawler changes.

`3a1ae78` web [46708899185](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46708899185) failed in `http.test.ts`: `/jobs?q=` plus 450 `a`s encoded to 487 characters with the job path, so the return correctly kept the list. The test now requires the assembled return to exceed 500.

## Remaining gaps

- Not merged and not deployed. The panel and share menu stay on their own branch; this branch does not change signed-in job HTML.
- Reconciliation of signed-out share → sign-in → exact job with the panel branch is the checklist's follow-up, on the integrated SHA.
- The public preview rate limit is in-memory on the single API process (256 clients, 60 each, 1,024 overall per minute), keyed by the Worker-supplied client address in production. CI has no gateway key, so browser calls share the API connection address. A restart clears the windows.
