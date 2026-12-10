# Admin suite (AS-) — D-164, 2026-12-09

The owner dashboard (SPEC §11a, AD-1) becomes an admin suite with scoped staff roles and write actions.
This file is the contract the three parallel branches build against. Where it conflicts with SPEC §11a,
this file wins for `/admin` and `/api/admin/*`.
How the admin looks and reads (layout, menu, states, copy, every screen): `docs/ADMIN-UX.md` (AU-, owner-approved 2026-12-10).

**In scope:** Owner, Support, Privacy, Catalog & moderation, Crawl operations.
**Out of scope:** campus admin (D-101/D-102), any other future role, a separate admin domain, WebAuthn/passkeys,
email announcements (banner only), Resend webhooks.

## AS-1 Identity and admin mode

- **Same account system.** No new login. The owner is the dedicated account in `NAUKRI247_OWNER_ACCOUNT_ID`
  (existing `OwnerId`). The owner is not a grantable role and cannot be removed through the API. Staff are
  existing verified accounts the owner invites.
- **Admin mode is a separate session.** To open it the caller needs a live regular session, two-step (TOTP)
  turned on, and a fresh TOTP code (owner may use a backup code). The server creates an `admin_sessions` row
  bound to the regular session id and sets cookie `__Host-n247_admin` (HttpOnly, Secure, SameSite=Strict,
  Path=`/`, no Domain; amended 2026-12-09 so the `/admin` page and `/api/admin` both receive it — Path is not a
  security boundary, the `__Host-` prefix locks it to the host). Store only a hash of the token.
- **Timeouts.** Idle 15 minutes, absolute 8 hours. Ending the regular session ends admin mode.
  Removing staff or revoking a role revokes that person's admin sessions in the same transaction.
  The owner can list and revoke any admin session.
- **Fresh confirmation (step-up).** A TOTP entered within the last 5 minutes is required for: staff invite and
  removal, role changes, approval decisions, pause/resume, feature settings, privacy approval and fulfilment,
  announcement approval, and audit export. Reuse the `AccountStepUp` pattern with new purposes.
- **Unlock limits.** Reuse `AuthLimits`. 5 failed codes lock admin unlock for that account for 15 minutes.
  Every failure is audited.
- **Owner recovery.** On the owner's first unlock the server issues 10 single-use backup codes (stored hashed,
  shown once, regenerable with step-up). If the owner loses both the authenticator and the codes, recovery is
  an operator action on the API server (documented in `docs/RELEASE.md`), never an API endpoint.
- **CSRF.** Every admin write also requires header `X-Naukri247-Admin: 1`. Reuse the gateway's origin checks.

### AS-1b Admin-only owner account (amended 2026-12-10)

The owner account (`NAUKRI247_OWNER_ACCOUNT_ID`) is used only to run the site. It is not a job seeker. Staff
accounts do not change: they keep the job-seeker product and open admin mode as in AS-1.

- **Identity flag.** `GET /api/auth/me` returns `adminOnly: true` for the owner and `false` for everyone else. The
  Worker uses the flag for routing only. The API enforces the rules below.
- **Landing.** After sign-in (password, Google or the two-step step) the owner lands on `/admin`. Any `next` that
  is not an `/admin` path is ignored. A signed-in owner who opens `/` or `/accounts/welcome` gets 303 to `/admin`.
  The owner never sees the profile prompt.
- **Job-seeker pages.** A signed-in owner who requests `/jobs`, `/jobs/<slug>`, `/profile`, `/tracker` or any other
  signed-in job-seeker page gets 303 to `/admin`, with `private, no-store`. Signed-out pages, including the public
  single-job preview, do not change.
- **Header.** The owner's header shows Admin, Account settings and Sign out. It shows no Jobs, Profile or Tracker
  link.
- **Account settings.** The owner keeps sign-in and security settings: password, two-step and backup codes,
  sessions, and sign out. The job-seeker sections are hidden: email alerts, usage activity, and résumé or profile
  data. Account deletion is refused for the owner (403 `owner_account`). The page says that ownership moves on the
  server (`docs/RELEASE.md`).
- **API.** Job-seeker endpoints answer 403 `admin_only_account` for the owner and write nothing. These are
  `/api/profile` (with the résumé endpoints), `/api/search` preferences and saved searches, `/api/matching/jobs`,
  `/api/jobs` list and job actions, `/api/tracker`, `/api/account/email-alerts`, `/api/account/usage-activity`
  and `/account/profile-prompt`. The email-alert sender skips the owner.
- **Metrics.** Account and activity KPIs on the admin dashboard leave out the owner account. These are signups,
  DAU and MAU, profile and alert counts.
- **Owner change.** If `NAUKRI247_OWNER_ACCOUNT_ID` changes, the previous owner becomes an ordinary account at the
  next request. No data moves. The new owner's existing job-seeker data stays stored but is not served while it is
  the owner.

## AS-2 Roles and permissions

Roles and permissions are fixed in code. The database stores only grants.

| Role | Permissions |
|---|---|
| owner (implicit, all) | everything below plus `staff.manage`, `audit.read`, `approvals.decide`, `controls.write`, `settings.write`, `privacy.approve`, `announcements.approve`, `dashboard.read`, `admin_sessions.manage` |
| `support` | `accounts.lookup`, `accounts.verification.resend`, `accounts.sessions.revoke`, `accounts.suspend`, `invites.pilot`, `privacy.record`, `announcements.draft` |
| `privacy` | `privacy.fulfil` (granted separately; usually given with `support`) |
| `catalog` | `catalog.read`, `catalog.jobs.hide`, `catalog.apply_override`, `catalog.reports.resolve`, `catalog.boards.quarantine`, `catalog.sources.stage`, `catalog.bulk.propose` |
| `crawl_ops` | `crawl.read`, `crawl.retry`, `crawl.cancel`, `crawl.stop` |

- A staff member cannot change their own grants. Support actions never target staff or the owner.
- **Data boundary.** Except the owner profile view in AS-10, no admin view returns résumé files or text, profile text, saved searches, search
  preferences, match results, tracker entries or applications. Account lookup is by exact email or exact
  account id only, never a list or partial search.
- **Masking.** Email shows as `ya***@g***.com`. Lookup returns: account id, masked email, created date,
  verified yes/no, two-step on/off, last sign-in date (day only), active session count, suspension state,
  pilot invite state.

## AS-3 Audit trail

- Append-only table `admin_audit_events`: id, at, actor_account_id, actor_roles (snapshot), admin_session_id,
  action, target_type, target_id, reason, summary (JSON of ids, masked values and before/after states; no
  secrets, codes, tokens or full emails), outcome (`ok` | `denied` | `failed`), request_id.
- The API database role gets INSERT and SELECT only on this table (update `ops/api-role.sql`).
- Every admin write records one event in the same transaction as the change. Denied and failed attempts are
  recorded too. Writes require `reason` (10–500 characters).
- Owner reads with filters (actor, action, target, from, to), cursor-paged, newest first. CSV export needs step-up.

## AS-4 Owner controls

- **Staff.** Owner invites an existing verified account by email with roles. The invite expires after 7 days and
  is accepted on `/admin` by the invitee after turning on two-step. An email is sent through the existing
  sender. Owner can cancel invites, remove staff and change roles.
- **Approvals queue.** Types: `catalog_bulk_change`, `board_enrollment`, `privacy_request`, `announcement`.
  Each stores the exact payload and its SHA-256. Approval executes exactly that payload through a registered
  executor (an interface; catalog executors arrive in wave 2). Pending approvals expire after 7 days.
  Approve/reject need step-up and a reason.
- **Pause / resume.** `admin_controls` keys `crawl_scheduled` and `digest_scheduled` (paused yes/no, by, at,
  reason). The digest sender checks before each batch. The crawler checks `crawl_scheduled` at scheduled-run
  start and before claiming control requests (AS-7). A paused crawl blocks scheduled runs and retries.
  Exact table (031, shared by API and crawler; the crawler role gets SELECT):
  `admin_controls(key text PRIMARY KEY CHECK (key IN ('crawl_scheduled','digest_scheduled')), paused boolean NOT NULL DEFAULT false, reason text, changed_by bigint, changed_at timestamptz NOT NULL DEFAULT now())`.
  Until 031 is applied the crawler treats a missing table as not paused.
- **Feature settings.** A fixed allowlist in code with typed values, initially `jobs_activity.enabled`,
  `digest.enabled`, `pilot.invite_only_signup` (default off), `announcements.enabled`. Unknown keys are refused.
  No secrets ever.
- **Announcements.** Support or owner drafts a text-only banner (max 280 characters, optional link to a
  naukri247.tech path, start and end time). Owner approval publishes it. Public `GET /api/announcements/active`
  returns at most one. Owner can end it early.

## AS-5 Support

- Lookup, email delivery history, resend verification, revoke all ordinary sessions, suspend (reason, optional
  end) and restore, pilot invites.
- **Email delivery events.** If no send log exists, add `email_delivery_events` written by the existing sender:
  account id, type (verification, sign-in code, digest, staff invite, other), provider message id, status
  (`accepted` | `failed`), at. Never the body or the address. Show the last 20.
- **Suspension.** A suspended account cannot sign in and its sessions are revoked. Its public data is unaffected.
- **Pilot invites.** Single use, expiring (max 7 days), optionally bound to one email. List and revoke.
  Signup requires one only when `pilot.invite_only_signup` is on.
- **Privacy requests.** `privacy_requests`: type `export` | `erasure` | `correction` | `other`, channel, status
  `received` → `approved` / `rejected` → `fulfilled`. Support records them. `export` and `erasure` need owner
  approval through the approvals queue. A `privacy.fulfil` holder fulfils with step-up, only through existing
  account export/deletion code paths.

## AS-6 Catalog and moderation

Moderation is stored in the publication path, so the next crawl, the outage export and every public read respect it.

- **Hide / restore a job.** Hidden jobs leave Browse, For you, detail, previews, alerts and the outage export.
  Source presence, canonical ids and tracker snapshots stay.
- **Apply-link override.** Replacement URL plus an evidence URL, both on the employer's own domain or the same
  ATS board host. Publication serves the override. If the source's own link later changes, the override stays
  and is flagged `needs_review`.
- **Reports.** Signed-in users report a job (`scam` | `duplicate` | `broken_link` | `other`, optional note up to
  500 characters, rate-limited). Catalog staff resolve: `hidden`, `override_applied`, `duplicate_hidden`,
  `dismissed`.
- **Board quarantine.** The crawler skips a quarantined board and publication withholds its jobs until release.
- **Staged sources.** Proposed boards with evidence. The crawler never touches them. Submitting one creates a
  `board_enrollment` approval. After owner approval, the existing enrollment path enrolls it.
- **Bulk changes.** Hide/restore or quarantine/release for up to 500 targets goes through a
  `catalog_bulk_change` approval.

## AS-7 Crawl operations

- **Read.** Live progress (existing catalog lease and activity), run history, board failures per run and changes
  published per run (new, updated, closed). Runs are recorded in the database by the crawler (reuse existing
  tables when they already hold this).
- **Control requests** (`crawl_control_requests`): `retry_board` (one enrolled, verified, unquarantined board),
  `graceful_stop`, and cancel of a queued request. Status `queued` → `claimed` → `done` | `failed`, or
  `cancelled` / `expired` (unclaimed after 2 hours). Limits: 3 retries per board per IST day, 10 queued in total.
- **Pull only.** The API only writes rows. The crawler on the crawl host claims requests and runs them through
  the existing runner and catalog lease, never during another lease. A graceful stop finishes in-flight boards,
  writes a partial summary and releases the lease. The API never reaches the crawl host (ground rule 4).

## AS-8 API contract

All under `/api/admin`, JSON. Errors use the existing `ApiError` shape with codes `admin_mode_required` (401),
`forbidden` (403), `step_up_required` (428), `invalid` (422), `conflict` (409), `rate_limited` (429).
Lists are cursor-paged: `{items: [...], next: "<cursor>" | null}`.

| Method and path | Permission | Notes |
|---|---|---|
| `GET /session` | regular session | `{mode: "locked"\|"open", owner, roles, permissions, twoStepOn, idleExpiresAt, expiresAt, stepUpUntil}` |
| `POST /session` `{code}` | regular session + two-step | opens admin mode |
| `POST /session/step-up` `{code}` | admin mode | `{stepUpUntil}` |
| `DELETE /session` | admin mode | leaves admin mode |
| `GET /sessions`, `DELETE /sessions/{id}` | `admin_sessions.manage` | |
| `POST /backup-codes` | owner, step-up | regenerates, returns codes once |
| `GET /overview` | `dashboard.read` | existing payload unchanged |
| `GET /staff`, `POST /staff/invites` `{email, roles, reason}`, `DELETE /staff/invites/{id}` | `staff.manage` | |
| `POST /staff/invites/accept` `{token}` | invitee regular session + two-step | |
| `PUT /staff/{accountId}/roles` `{roles, reason}`, `DELETE /staff/{accountId}` | `staff.manage`, step-up | |
| `GET /audit?actor&action&target&from&to&cursor`, `GET /audit/export.csv` | `audit.read` (export: step-up) | |
| `GET /approvals?status`, `GET /approvals/{id}` | `approvals.decide` | proposers see their own |
| `POST /approvals/{id}/approve\|reject` `{reason}` | `approvals.decide`, step-up | |
| `GET /controls`, `PUT /controls/{crawl_scheduled\|digest_scheduled}` `{paused, reason}` | `controls.write`, step-up | |
| `GET /settings`, `PUT /settings/{key}` `{value, reason}` | `settings.write`, step-up | |
| `GET /announcements`, `POST /announcements`, `POST /announcements/{id}/submit`, `POST /announcements/{id}/end` | draft / approve | |
| `GET /accounts/lookup?email=\|?id=` | `accounts.lookup` | masked, AS-2 |
| `GET /accounts/{id}/email-events` | `accounts.lookup` | |
| `POST /accounts/{id}/verification/resend` `{reason}` | `accounts.verification.resend` | |
| `POST /accounts/{id}/sessions/revoke` `{reason}` | `accounts.sessions.revoke` | |
| `POST /accounts/{id}/suspend` `{reason, until?}`, `POST /accounts/{id}/restore` `{reason}` | `accounts.suspend` | |
| `GET /invites`, `POST /invites` `{email?, expiresInDays, reason}`, `DELETE /invites/{id}` | `invites.pilot` | |
| `GET /privacy-requests`, `POST /privacy-requests` `{accountId, type, channel, note}` | `privacy.record` | |
| `POST /privacy-requests/{id}/fulfil` `{reason}` | `privacy.fulfil`, step-up | after approval when required |
| `GET /catalog/jobs?q&company&board&state&cursor`, `GET /catalog/jobs/{id}` | `catalog.read` | detail includes evidence, moderation, override, reports |
| `POST /catalog/jobs/{id}/hide\|restore` `{reason}` | `catalog.jobs.hide` | |
| `PUT /catalog/jobs/{id}/apply-override` `{url, evidenceUrl, reason}`, `DELETE …` | `catalog.apply_override` | |
| `GET /catalog/boards?state`, `GET /catalog/boards/{id}` | `catalog.read` | verification evidence, recent runs, failures |
| `POST /catalog/boards/{id}/quarantine\|release` `{reason}` | `catalog.boards.quarantine` | |
| `GET /catalog/reports?status`, `POST /catalog/reports/{id}/resolve` `{resolution, reason}` | `catalog.reports.resolve` | |
| `GET /catalog/staged-sources`, `POST /catalog/staged-sources`, `POST /catalog/staged-sources/{id}/submit` | `catalog.sources.stage` | submit creates `board_enrollment` approval |
| `POST /catalog/bulk` `{action, targets, reason}` | `catalog.bulk.propose` | creates `catalog_bulk_change` approval |
| `GET /crawl/status`, `GET /crawl/runs?cursor`, `GET /crawl/runs/{id}` | `crawl.read` | |
| `GET /crawl/requests`, `POST /crawl/requests` `{type, boardId?, reason}`, `POST /crawl/requests/{id}/cancel` | `crawl.retry` / `crawl.stop` / `crawl.cancel` | |

Public: `GET /api/announcements/active`, `POST /api/jobs/{id}/report` `{reason, note?}` (signed in).

## AS-9 Build plan

| Wave | Branch | Owner of | Migration |
|---|---|---|---|
| 1 | `task/admin-suite-core` | API: AS-1 to AS-5, approvals framework, public announcement and report endpoints, `ops/api-role.sql` | `031_admin_core.sql` (sessions, grants, invites, audit, approvals, controls, settings, announcements, suspensions, pilot invites, privacy requests, job reports, email events) |
| 1 | `task/admin-suite-crawler` | Crawler and ops: AS-6 publication-path enforcement, AS-7 run records and control-request claiming, crawl pause check | `032_admin_catalog_crawl.sql` (job moderation, apply overrides, board quarantine, staged sources, crawl runs/failures if missing, control requests) |
| 1 | `task/admin-suite-web` | Web: `/admin` unlock, role-aware navigation, every AS-8 screen against mocked responses, announcement banner, report button | none |
| 2 | `task/admin-suite-ops-api` | API endpoints for AS-6/AS-7 over 032, approval executors, end-to-end wiring | `033_admin_catalog_views.sql` (staff read views over moderated rows; grants stay in `ops/`) |

Migration numbers 029 and 030 stay reserved for catalog relevance and matching. Releases apply them in order.

## AS-10 Owner profile view (D-168, 2026-12-10)

The owner can read users' saved profiles to run the pilot: answer support requests, check safety and abuse, and check
job matches. This changes the privacy promise, so the notice ships first and the feature stays off until the owner
turns it on.

- **Who.** Owner only, through a new permission `profiles.read` that belongs to the owner and cannot be granted to any
  staff role. Staff get 403 `forbidden` (and a `denied` audit event) on every endpoint below, and never see the menu
  item. The owner account itself and staff accounts are not listed.
- **Switch.** Admin setting `owner_profile_view`, default off, shown in Feature settings. Turning it on or off needs
  step-up and a reason (AS-3). While it is off, every endpoint below returns 409 `profile_view_off` for everyone, and
  the section explains that the setting is off.
- **List.** `GET /api/admin/profiles?q=&cursor=`: 25 per page, newest account first. Each row: account id, username,
  first name, masked email (AS-2), created day, verified yes/no, profile completeness (sections filled out of total),
  up to 5 skills. `q` matches username, name or skill (case-insensitive, at least 2 characters). No export, CSV or
  bulk endpoint.
- **Detail.** `GET /api/admin/profiles/{accountId}?reason=`: the saved profile as the user entered it: name,
  username, contact details (email and phone shown in full), education, work, projects, skills and profile
  preferences, with each section's last update day. `reason` is required: `support`, `safety`, `matching` or
  `other:<10–200 chars>`.
- **Never returned.** Résumé files or text (including retained R2 copies), tracker entries, saved searches and For you
  filters, match results and scores, jobs activity, sessions and security events, two-step data. AS-2 still applies to
  everything not listed here.
- **Audit.** Each list page writes `profiles.list` (query length and page size, not the text if it looks like an
  email). Each detail writes `profiles.view` with the target account id and reason. Owner reads with the AS-3 filters.
- **UI.** New OWNER menu item "User profiles" (after Approvals): list with search and paging, detail panel per AU-2
  (stacks under the list below 1024 px). The detail first asks for the reason (one select + optional text), then
  shows the profile. Read-only: no edit, message or delete buttons here (account actions stay in Account lookup).
- **Privacy notice.** `/privacy` replaces "Your profile is private to your account in this pilot." with: "The site
  owner can view your saved profile, including your contact details, to run this pilot: answering support requests,
  checking safety and abuse, and checking job matches. Staff can't see it, every view is logged, and we never sell or
  share it." Update the "Updated" date. The tracker sentence stays as it is.
- **No migration.** The setting uses `jobs.admin_settings`; profiles are read from the existing app tables.

