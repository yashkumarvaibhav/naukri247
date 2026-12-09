# admin-suite-web — Admin suite, wave 1

## Progress

- 2026-12-09: Web suite is on `task/admin-suite-web`. Session, owner, support, privacy, announcement and the public report follow `origin/task/admin-suite-core` (`AdminApi`, `AdminSuite`, `AdminGuard`, `AdminAudit`). Catalog and crawl screens stay on AS-8 mocks. No deploy. `api/` and `crawler/` were not touched.
- `GET /api/admin/session` 404 still serves the existing owner dashboard, so this branch's API keeps working.
- `401 admin_mode_required` opens the locked suite. It does not send a signed-in account to sign-in. `401 signed_out` still does.
- 2026-12-09, from `web/` after `npm ci`: `npm test` 158 passed, `npm run typecheck` passed.
- The connected browser check accepts a locked page (real session) or the denied page (session endpoint absent). It never shows owner metrics. When the suite is locked, the owner test enrolls a CI authenticator, enters that code, and then checks the overview in both themes.

## What changed

`/admin` is the admin suite. The Worker asks `GET /api/admin/session` and then:

- 404: the old overview path (query stripped, cookie only, `X-Naukri247-Overview: 2`).
- network failure or an unreadable body: “The admin suite is temporarily unavailable.” It does not fall through to the overview.
- 401 `signed_out`: sign-in, with `next=/admin`. 401 `admin_mode_required`: the locked suite, not sign-in.
- 403 or an open session with no visible section: “This page isn't available for this account.” No “Owner”, no metrics.
- locked: explains two-step setup when it is off, and asks for an authenticator or recovery code when it is on.
- open: navigation lists only sections the session's permissions allow. An owner sees every section. Idle (15 minutes) and absolute (8 hours) expiry replace the panel with the unlock form and do not keep the previous section's data.

Section HTML loads from `GET /admin/sections/{id}` with `X-Naukri247-Admin-Fragment: 1`. A failed primary read returns 503 so the browser keeps the panel already on screen. A full page still paints the shell and a calm note.

Every write form asks for a reason of 10–500 characters, except backup-code regeneration. The API replaces those codes after step-up and does not read a reason. Destructive and bulk actions open a confirmation dialog first. A 428 `step_up_required` opens “Verify it's you”, posts the code to `/api/admin/session/step-up`, and retries the original write once. A second 428 stops. A short reason never leaves the browser. Unlock, step-up and staff-invite acceptance do not take a reason. `403 csrf` and `403 forbidden` stay on the page. `409 conflict` and `422 invalid` do too. `429 rate_limited` uses `retryAfter` when the body includes it.

The announcement banner is a small script on HTML pages. It reads `GET /api/announcements/active` and inserts nothing when the call fails, the announcement is null, or the text is empty. The link is `announcement.link`, a same-site path.

“Report this job” is on the signed-in job panel when the job id is a positive integer, which is what `POST /api/jobs/{id}/report` accepts. The body is `{reason, note?}`. A success is `{id, status: "received"}`. A failure leaves the job on screen.

Admin mutations are forwarded only when `Origin` matches the site and `X-Naukri247-Admin: 1` is set. The job report needs a matching `Origin`. The Worker does not set `n247_admin`.

## API shapes

Session, owner, support, privacy and the public routes use the core responses. The mocks in `web/src/admin-suite.test.ts` are copies of those objects. Catalog and crawl mocks are unchanged.

- Session: `mode`, `owner`, `roles`, `permissions`, `twoStepOn`, `idleExpiresAt`, `expiresAt`, `stepUpUntil`. The owner role string is `owner`. Navigation uses `owner: true` and the permission list.
- Staff list: `{items: [{accountId, email, roles, grantedAt}], next: null}`. Create returns `{id, expiresAt, token}` once. Cancel is `DELETE /staff/invites/{id}`.
- Audit page: `id`, `at`, `actorAccountId`, `actorRoles`, `adminSessionId`, `action`, `targetType`, `targetId`, `reason`, `outcome`, `requestId`, `summary`. `next` is base64url of `epochMillis|uuid`, or null. Other wave-1 lists send `next: null`.
- Approvals: `id`, `type`, `status`, `payloadSha256`, `proposedBy`, `proposedAt`, `expiresAt`, `decidedBy`. The detail route returns the same object.
- Controls: `key`, `paused`, `reason`, `changedBy`, `changedAt`. Settings: `key`, `value` boolean.
- Announcements: `id`, `text`, `link`, `status`, `startsAt`, `endsAt`. Draft body is `{text, link?, startsAt?, endsAt?, reason}`.
- Admin sessions: `id`, `accountId`, `createdAt`, `lastSeenAt`, `idleExpiresAt`, `expiresAt`, `current`.
- Lookup is one object: `accountId`, masked `email`, `created` and `lastSignIn` as IST dates, `verified`, `twoStep`, `activeSessions`, `suspension: {active, until}`, `pilotInvite` of `none|open|used|revoked|expired`. Email events: `{items: [{id, type, providerMessageId, status, at}], next}`.
- Pilot invites: `id`, masked `email` or null, `expiresAt`, `used`, `revoked`. Create body `{email?, expiresInDays, reason}` returns `{id, expiresAt, token}` once.
- Privacy list: `id`, `accountId`, `type`, `channel`, `status`, `recordedAt`. Record body `{accountId, type, channel, note?, reason}` returns `{id, status, approvalId}`.
- Backup regenerate returns `{backupCodes: string[]}`.
- Active announcement: `{announcement: {id, text, link} | null}`.
- Job report: `{id, status: "received"}`.

Where the API is safer than AS-8, the page follows the API:

- Approval payloads are not rendered. The page shows `payloadSha256` only.
- The staff list is grants only. Open invites are not in that response.
- Privacy notes are not in the list response, so the table does not show them.
- The public link field is `link`, not `href`.
- Backup regeneration has no reason field.
- A job report id must be a positive integer.
- The API sets the admin cookie on path `/api/admin`. The Worker keeps the name, value and flags, and stores it on path `/` so a reload of `/admin` still sends it.
- Every admin change also sends the account `X-CSRF-Token`. The API requires that header on every mutation.

Catalog and crawl screens still read the AS-8 mock fields (`title`, `company`, `board`, evidence URLs, crawl progress, runs, failures, requests).

## How to run

From `web/`: `npm ci`, then `npm test` and `npm run typecheck`. Browser admin specs stay skipped unless `NAUKRI247_ACCOUNT_CI=1`. Do not deploy.

## Open issues

- This branch's API still has no `/api/admin/session`. A 404 there keeps the owner dashboard. The core branch returns a locked session for a signed-in account, and this page shows that lock.
- Catalog and crawl HTTP routes are wave 2, so those screens are still mocked.
