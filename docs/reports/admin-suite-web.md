# admin-suite-web — Admin suite, wave 1

## Progress

- 2026-12-09: Web suite is on `task/admin-suite-web`. It renders every AS-8 group from mocked responses, plus the public announcement banner and the signed-in job report. No deploy. API and crawler were not touched.
- `GET /api/admin/session` 404 still serves the existing owner dashboard, so the current API keeps working.
- 2026-12-09, from `web/` after `npm ci`: `npm test` 158 passed, `npm run typecheck` passed.
- CI run IDs are filled in after the push is green.

## What changed

`/admin` is the admin suite. The Worker asks `GET /api/admin/session` and then:

- 404: the old overview path (query stripped, cookie only, `X-Naukri247-Overview: 2`).
- network failure or an unreadable body: “The admin suite is temporarily unavailable.” It does not fall through to the overview.
- 401: sign-in, with `next=/admin`.
- 403 or an open session with no visible section: “This page isn't available for this account.” No “Owner”, no metrics.
- locked: explains two-step setup when it is off, and asks for an authenticator or recovery code when it is on.
- open: navigation lists only sections the session's permissions allow. An owner sees every section. Idle (15 minutes) and absolute (8 hours) expiry replace the panel with the unlock form and do not keep the previous section's data.

Section HTML loads from `GET /admin/sections/{id}` with `X-Naukri247-Admin-Fragment: 1`. A failed primary read returns 503 so the browser keeps the panel already on screen. A full page still paints the shell and a calm note.

Every write form asks for a reason of 10–500 characters. Destructive and bulk actions open a confirmation dialog first. A 428 response opens “Verify it's you”, posts the code to `/api/admin/session/step-up`, and retries the original write once. A second 428 stops. A short reason never leaves the browser. Unlock, step-up and staff-invite acceptance do not take a reason.

The announcement banner is a small script on HTML pages. It reads `GET /api/announcements/active` and inserts nothing when the call fails or the text is empty. A same-site path may be linked; other hrefs are dropped.

“Report this job” is on the signed-in job panel only. It posts `{reason, note?}` to `POST /api/jobs/{id}/report`. A failure leaves the job on screen.

Admin mutations are forwarded only when `Origin` matches the site and `X-Naukri247-Admin: 1` is set. The job report needs a matching `Origin`. The Worker does not set `n247_admin`.

## Assumed JSON

AS-8 names the routes and does not fix response bodies. The screens accept these shapes and drop anything else:

- Lists: `{items, next}`.
- Staff: `accountId` or `id`, `roles[]`, masked `email`, `status` or `kind` of `invite`, `expiresAt`.
- Audit: `at`, `actorAccountId` or `actor`, `action`, `targetType`, `targetId`, `outcome`, `reason`.
- Approvals: `id`, `type`, `status`, `createdAt`, `sha256`, and a detail `payload`. Keys that look like secrets, and unmasked emails, are not shown.
- Controls: `{key, paused}`. Settings: `{key, value}` boolean. Announcements: `id`, `text`, `href`, `status`, `startsAt`, `endsAt`.
- Admin sessions: `id`, `accountId`, `idleExpiresAt`, `expiresAt`.
- Lookup: `accountId`, masked `email`, `createdAt`, `verified`, `twoStepOn`, `lastSignIn` or `lastSignInAt`, `activeSessions`, `suspended`, `pilotInvite`. Email events: `type`, `status`, `at`, `providerMessageId`.
- Privacy: `id`, `accountId`, `type`, `channel`, `status`, `note` (hidden when it contains `@`).
- Jobs: `id`, `title`, `company`, `board`, `state`; detail may add `evidence[{label,url}]`, `moderation`, `override`, `reports`. Boards add `verification`, `recentRuns`, `failures`.
- Reports: `id`, `jobId`, `reason`, `status`, `note`. Staged sources: `id`, `company`, `platform`, `url`, `evidenceUrl`, `status`.
- Crawl status: `running`, `paused`, `boardsDone`, `boardsTotal`, `activity`, `updatedAt`. Runs add `published{new,updated,closed}` and `failures`. Requests: `id`, `type`, `boardId`, `status`, `reason`, `at`.
- Backup regenerate may return `{codes: string[]}`, shown once.
- Active announcement: `{text, href?}` or `{announcement:{text, href?}|null}` or `null`. Text is at most 280 characters. `href` must be a same-site path, no query, no backslash, at most 200 characters.

Evidence links are `https` only. Cursors are `[A-Za-z0-9_~.=-]{1,200}`.

## How to run

From `web/`: `npm ci`, then `npm test` and `npm run typecheck`. Browser admin specs stay skipped unless `NAUKRI247_ACCOUNT_CI=1`. Do not deploy.

## Open issues

- The live API does not serve `/api/admin/session` yet. Until it does, `/admin` stays the owner dashboard.
- When a real session exists, an ordinary account sees the locked or denied suite page instead of the old overview denial. Web CI does not set `NAUKRI247_ACCOUNT_CI`, so that browser spec still exercises the 404 path.
- Response bodies above are the web contract until the API branch publishes its own.
