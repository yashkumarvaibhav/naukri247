# 03b — signed-out shared job preview (D-064)

Branch `task/03b-shared-job-preview` from main `7ae00af`. 2026-12-01. CI only; nothing run on the laptop; no merge, no deploy, no production access.

## Progress (for a fresh chat)

- [x] Gateway-only `GET /api/jobs/{slug}/preview` selects `title` and `company` from `jobs.published_jobs`, with a 60/minute client window.
- [x] Signed-out `/jobs/<id>` renders only those fields, noindex, Open Graph title + company, branding, footer and a safe sign-in return.
- [x] Search, full detail and browser API forwarding stay gated. Active signed-in job HTML is unchanged.
- [x] Expired, locked, onboarding and unanswered-prompt sessions still redirect. Invalid, closed and unreadable links show no other job fields.
- [ ] Exact-SHA api and web Actions evidence (filled after the pushes below).

## What changed

**API (LJ-9).** `Jobs.preview` runs `SELECT title, company FROM jobs.published_jobs WHERE id=?` and returns only those two JSON fields. A non-numeric slug still queries id 0: an empty result is 404 `not_found`; a failed read is 503 `jobs_unavailable`. No session. Per-client fixed one-minute window of 60 (`429` + `Retry-After`). The client address is `X-Naukri247-Client-IP` only when it arrives with a matching gateway key; otherwise the API connection address is used. `GET /api/jobs` and `GET /api/jobs/{slug}` still require a complete active session. Gateway denial is unchanged.

**Website.** `/jobs/<id>` with no `__Host-naukri247_session` cookie calls that preview from the Worker and does not send the visitor's cookie. The page shows the title, company, naukri24x7 wordmark, footer disclaimer, `noindex`, and Open Graph title + company (`og:description` is the company name, not the posting). "Sign in to see the full job and apply" and Sign up return to that job, keeping only a safe `from`. Description, location, pay, the employer Apply link, other jobs and the saved snapshot are not used. The preview path is not on the browser forwarding allowlist (`/api/jobs/9001/preview` is 404 to the browser).

A presented session is still validated first. An active complete session keeps today's job page (`renderJob` is unchanged, so the panel branch can wrap it). Expired, invalid, locked and onboarding sessions redirect to sign-in; an unanswered profile prompt still goes to welcome. Those redirects carry the safe job return and an empty body. If the preview read fails, the signed-out page is "Job unavailable right now" with no job fields. A signed-in read failure still falls back to the saved list.

Responses stay `private, no-store` and `Vary: Cookie`.

## Tests

- API: `publicPreviewSelectsTitleAndCompanyOnly` (keys, hidden/malformed 404, list and detail still 401 without a session); `publicPreviewRateLimitAnswers429WithRetryAfter` (Retry-After 55, detail still allowed); withdrawn id in `crawlerChangesShowUpOnTheNextRequest`. `GatewaySecurityTest` includes `/api/jobs/9001/preview`.
- Web unit: signed-out HTML contract, escaped title, safe and evil `from`, missing id, extra API fields refused, offline and 429, list still gated, onboarding/prompt/locked/expired redirects, signed-in page still has the Apply link and no preview/OG. `accounts.test.ts` checks the preview read sends no cookie and is not forwarded.
- Browser: `shared-preview.spec.ts` (dev via the full browser run, production via the explicit file list) at 360 and 1280: search stays on sign-in, preview has no location/apply/description, sign-in returns to the exact job, then the existing Apply link; closed ids have no job fields. `private-jobs.spec.ts` covers the unanswered prompt and an expired session on `/jobs/9001`. `jobs-fallback.spec.ts` and `account-unavailable.spec.ts` cover a revoked read and a stopped API without falling back to the saved job.

## Commands

Not run on the laptop. GitHub Actions on the pushed SHA runs `.github/workflows/api.yml` and `.github/workflows/web.yml` (and crawler, unchanged). No production or live-provider commands.

## CI evidence

Pending the exact-SHA runs recorded in the next commit.

## Remaining gaps

- Not merged and not deployed. The panel and share menu stay on their own branch; this branch does not change signed-in job HTML.
- Reconciliation of signed-out share → sign-in → exact job with the panel branch is the checklist's follow-up, on the integrated SHA.
- The public preview rate limit is in-memory on the single API process, keyed by the Worker-supplied client address in production. CI has no gateway key, so browser calls share the API connection address; the window is 60 per minute.
