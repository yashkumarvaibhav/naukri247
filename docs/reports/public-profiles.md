# Public profiles — Part 1 (data, rules and API)

Branch: `task/public-profiles` (starts at `main` `67ff868`).
Switch: `NAUKRI247_PUBLIC_PROFILES` (`on` enables; anything else/unset keeps existing behavior unchanged).
Last code commit: `bceec28` (CI run `51921630375`, `api (task)` green, 373/373 API tests).

## Progress

- [x] Read repo docs, approved mocks (`docs/mocks/profile`, `docs/mocks/emails/privacy-change.{html,txt}`), `docs/legal/privacy-notice-new.md`, and API code.
- [x] Added additive migration `V014__public_profiles.sql` — verified older API compatibility in CI run `51917242146` (360/361 passed; only `AccountIntegrationTest.freshMigrationsAndLegacyPasswordlessRoutesFailClosed` expected `13` migrations instead of `14`).
- [x] Added failing tests (`cff674b`) — red CI run `51917964444` failed at compile time on missing new API symbols as expected.
- [x] Implemented switch (`NAUKRI247_PUBLIC_PROFILES`), consent (`Consent.java`, `Security.java`, `AccountStepUp.java`), visibility settings, `ResumeStorage.get`, and public profile/resume endpoints (`80c81bd`).
- [x] Implemented 3-state alert choices, `AlertEntitlement`, `email_alert_default_schedule`, fair 70/day cap, `JudgeSweep` isolation, `BrandedMails.privacyChange()`, and owner-only two-step `PrivacyMailCampaign` admin endpoints (`92eeac2`, `9247429`).
- [x] Stabilized integration test isolation, rate-limit minute separation, `mailDelegate` reset, admin session refresh, and CI `google-java-format` alignment (`fc35e01`, `7f7883c`, `cf50738`, `03c1028`, `bceec28`).
- [x] Full CI green on `bceec28` (run `51921630375`: 373/373 API tests, jobs-isolation migration check, production JAR check, all Playwright suites, and Java formatting check).
- [x] Updated `docs/SPEC.md` (§11b, AL-1, AL-6), `docs/TRACEABILITY.md`, `api/.env.example`, and this report.
- [x] Added failing tests for the 9 audit faults (`6a17da6`) — red CI run `51925653552` (371/380 passed; 8 failures + 1 test-setup error in `switchOffMatchesMainForConsentCompleteAndStepUpOrder`).
- [ ] Applied all 9 fixes across `V014__public_profiles.sql`, `EmailSender.java`, `ResendEmailSender.java`, `PrivacyMailCampaign.java`, `AlertPublisher.java`, `EmailAlerts.java`, `Consent.java`, `AccountStepUp.java`, `PublicProfiles.java`, `AdminOverview.java`, and updated `docs/SPEC.md` / `docs/TRACEABILITY.md` — pushing to confirm green CI.

## Prior alert opt-out observability (finding)

Before `V014`, turning job alerts off ran `DELETE FROM app.email_alert_preferences WHERE user_id = ?` with no entry in `app.security_log` or any audit table.

- **What can still be known:**
  1. `app.email_alert_deliveries` retains rows (`reserved`, `accepted`, `uncertain`, `cancelled`, `rejected`) for 30 days (`AuthCleanup.java`).
  2. `jobs.email_delivery_events` is append-only (no `AuthCleanup` pruning) and records `account_id` + `type = 'digest'` for every digest submission.
  - Any account with a row in either table and no active row in `app.email_alert_preferences` definitely had alerts before and no longer does. `V014` records those accounts as `choice = 'off'` in `app.email_alert_choices` (`V014__public_profiles.sql:63-86`), and `EmailAlerts.startDefaultInTx` also checks both tables so they stay off.
- **What cannot be known:**
  - An account that turned alerts on, never had a single delivery attempt (for example, zero Strong matches, incomplete profile, or `NAUKRI247_EMAIL_ALERT_DELIVERY=false`), and then turned alerts off leaves zero trace in the database.

## What changed (file and line)

| File | Lines | Change |
|---|---|---|
| `api/src/main/resources/db/migration/V014__public_profiles.sql` | 1–145 | Additive schema: `UNIQUE (id, user_id)` on `app.resume_uploads` (6), `app.profile_visibility` (11), append-only `app.account_privacy_consent` + trigger `protect_account_privacy_consent` (30, 48), `app.email_alert_choices` + prior-opt-out backfill (54, 63, 74), `last_sent_at` on `app.email_alert_preferences` (88), `app.email_alert_default_schedule` (93), widened `app.email_alert_budget` cap `0..70` (109–111), `app.privacy_mail_campaign` singleton (115, 126), `app.privacy_mail_deliveries` (129), `REVOKE ALL ... FROM PUBLIC` (138). Preserves `app.account_consent` PK `(user_id, terms_version)` for older API compatibility. |
| `api/.env.example` | 15–19 | Documents `NAUKRI247_PUBLIC_PROFILES=` (default off). |
| `api/src/main/java/tech/naukri247/accounts/Consent.java` | 10–16, 19–23, 30–160 | Preserves `TERMS = LocalDate.parse("2026-12-13")` and `PRIVACY = LocalDate.parse("2026-12-25")` verbatim (checked by `web/src/legal.test.ts:14-15`). Adds `PUBLIC_PROFILES_TERMS` / `PUBLIC_PROFILES_PRIVACY` placeholder `2027-01-15` (15–16). Checks both `terms_version` and `privacy_version` when switch is on (30–45); records new privacy versions append-only in `app.account_privacy_consent` even when `terms_version` is unchanged (75–155). |
| `api/src/main/java/tech/naukri247/accounts/Security.java` | 44–128 | Bypasses session consent check on `/api/public/profiles/**` (viewer cookies ignored, gateway key still enforced, `Cache-Control: no-store`, `X-Content-Type-Options: nosniff`). When switch is on, returns `403 consent_required` on all signed-in routes except method+path allowlist (`pendingAllowed`, 47–58). When off, keeps legacy `403 acceptance_required` and `LEGACY_PENDING_ALLOWED` (44–45, 119–123). |
| `api/src/main/java/tech/naukri247/accounts/AccountStepUp.java` | 30–33, 46–51 | While pending with switch on, restricts `POST /api/account/step-up/email` and `/verify` to `purpose="delete"`; other purposes return `403 consent_required`. |
| `api/src/main/java/tech/naukri247/accounts/PublicProfiles.java` | 1–600 | Switch helper `enabled(env)`, uniform single-query `PUBLIC_READ_SQL` (24–66), bounded fixed-minute limiters (`PROFILE_PER_MINUTE=30`, `PROFILE_TOTAL=300`, `RESUME_PER_MINUTE=10`, `RESUME_TOTAL=100`, 13–16, 82–149), fixed-allowlist `readProfile` (151), `readResume` (161), `loadVisibility` (209), versioned `saveVisibility` (218). Filters all URLs to `http`/`https` only; `email` reads `basics.contactEmail` only (never login email). |
| `api/src/main/java/tech/naukri247/accounts/PublicProfilesController.java` | 1–111 | `GET /api/public/profiles/{username}`, `GET /api/public/profiles/{username}/resume` (`attachment; filename="resume.pdf|.docx"`, `nosniff`, `no-store`, `no-referrer`), and `GET`/`PUT /api/profile/visibility` (`private, no-store`, `Vary: Cookie`). |
| `api/src/main/java/tech/naukri247/accounts/ResumeStorage.java` | 9, 22–25 | Adds `byte[] get(String key)` (returns `null` on `None`). |
| `api/src/main/java/tech/naukri247/accounts/ResumeStorageConfig.java` | 85–101 | Implements `get(String key)` via S3 `GetObject`. |
| `api/src/main/java/tech/naukri247/accounts/Resumes.java` | 132–142 | Clears `public_resume_id=NULL, show_resume=false, version=version+1` before `DELETE FROM app.resume_uploads` so deleting the chosen kept resume stops public serving immediately. |
| `api/src/main/java/tech/naukri247/accounts/AlertEntitlement.java` | 1–15 | Single entitlement gate `mayReceiveAlert(long)` (currently returns `true` for all accounts). |
| `api/src/main/java/tech/naukri247/accounts/EmailAlerts.java` | 16–305 | 3-state `choice` (`unset`/`on`/`off`) in `app.email_alert_choices`, versioned PUT when switch is on, `startDefault` / `startDefaultInTx` (158, 171) writing only to `app.email_alert_default_schedule` and respecting prior opt-outs in both delivery tables. |
| `api/src/main/java/tech/naukri247/accounts/EmailAlertsController.java` | 13–58 | Keeps legacy 4-field JSON and unversioned PUT when switch is off; serves versioned `choice`/`allowed` when on. |
| `api/src/main/java/tech/naukri247/accounts/AlertPublisher.java` | 25, 95, 177–313, 354–364, 422–425, 471–490 | Widens daily cap to `70` when switch is on (`10` when off); `claimPublicProfiles` unions `email_alert_preferences` and `email_alert_default_schedule` ordered fairly (`next_check_at ASC, last_sent_at ASC NULLS FIRST, user_id ASC`); checks `entitlement.mayReceiveAlert` in `claim` (282), `authorize` (355), and again right before sending in `dispatch` (423); updates `last_sent_at` on `accepted`/`uncertain`. |
| `api/src/main/java/tech/naukri247/accounts/JudgeSweep.java` | 60–94 | Keeps `candidates` taking `Collection<Long>` and reading `app.email_alert_preferences` only, so default-only inactive >30d users are never swept. |
| `api/src/main/java/tech/naukri247/accounts/BrandedMails.java` | 79–83 | Adds `privacyChange()` using approved `privacy-change.{html,txt}` templates. |
| `api/src/main/java/tech/naukri247/accounts/EmailSender.java` | 20–24 | Adds 3-arg `sendMail(email, mail, idempotencyKey)` defaulting to 2-arg `sendMail`. |
| `api/src/main/java/tech/naukri247/accounts/ResendEmailSender.java` | 50–65 | Passes `Idempotency-Key` header when present. |
| `api/src/main/java/tech/naukri247/accounts/PrivacyMailCampaign.java` | 1–352 | Owner-driven resumable campaign (`DAILY_LIMIT=40`, advisory lock `(247, 908)`, SQL `ist_day` comparison, reserves in `app.privacy_mail_deliveries` before send, idempotency key `privacy-change/<attemptId>`, keeps failed rows permanently, releases only if stopped before provider call, never sends automatically). |
| `api/src/main/java/tech/naukri247/accounts/AdminApi.java` | 31, 39–40, 47, 602–669 | Adds `GET /api/admin/privacy-mail` (`owner`, `privacy.approve`, `stepUp=false`) and `POST /api/admin/privacy-mail/{start,stop,resume}` (`owner`, `privacy.approve`, `stepUp=true`, audited reason). |
| `api/src/test/java/tech/naukri247/accounts/AccountIntegrationTest.java` | 1188 | Migration count `13` -> `14`. |
| `api/src/test/java/tech/naukri247/accounts/BrandedMailsTest.java` | 74, 381–385 | Allows `PrivacyMailCampaign.java` alongside `BrandedMails.java` to reference `privacy-change`. |
| `api/src/test/java/tech/naukri247/accounts/FakeResumeS3.java` | 49–56 | Adds `GET` support for fake S3 server. |
| `api/src/test/java/tech/naukri247/accounts/GatewaySecurityTest.java` | 57–59, 119–121 | Verifies gateway key enforcement on public profile routes. |
| `api/src/test/java/tech/naukri247/accounts/JobsIntegrationSupport.java` | 25–28, 39–112 | Adds shared `mailDelegate`, `resumeStorageDelegate`, and `alertEntitlementRule` hooks so `PublicProfilesIntegrationTest` shares the single DB pool. |
| `api/src/test/java/tech/naukri247/accounts/PublicProfilesIntegrationTest.java` | 1–1737 | 12 integration/unit tests covering switch-off parity, Dec-25-only pending, append-only privacy consent, on/off/on lifecycle, every registered signed-in route for ordinary/staff/owner pending accounts, all 32 switch combinations with zero private-field leaks, 6 equal `not_found` cases with constant single DB query, public resume serving and immediate stop on off/replace/delete, 3-state alerts + `JudgeSweep` exclusion, `AlertEntitlement` re-check right before send + fair 70/day cap, owner two-step privacy-mail campaign (count/start/stop/resume/restart/40-day cap/no duplicate), and `Limiter` bounds. |

## Complete route table and pending-account response (`NAUKRI247_PUBLIC_PROFILES=on`)

All non-exempt requests carrying a valid session for a pending account (ordinary, staff, or admin-only) are blocked in `Security.java:116-123` with **`403 {"code":"consent_required"}`** before reaching the controller (unless the account is an active `usage_intake_canary` hitting `POST /api/account/usage-activity`, which `Security.canary` exempts). When `NAUKRI247_PUBLIC_PROFILES` is unset/off, the legacy allowlist (`GET/POST /api/auth/{me,bootstrap,accept,signout}`) and `403 acceptance_required` apply.

| Controller | Method & Path | Pending account response (switch ON) |
|---|---|---|
| `HealthController` | `GET /api/health` | `403 consent_required` if session cookie sent (unauthenticated health probe unaffected) |
| `PublicProfilesController` | `GET /api/public/profiles/{username}` | Public read (viewer session cookie ignored; gateway key enforced) |
| `PublicProfilesController` | `GET /api/public/profiles/{username}/resume` | Public read (viewer session cookie ignored; gateway key enforced) |
| `PublicProfilesController` | `GET /api/profile/visibility`, `PUT /api/profile/visibility` | `403 consent_required` |
| `AccountController` | `GET /api/auth/bootstrap` | **Allowed** (`200`) |
| `AccountController` | `GET /api/auth/me` | **Allowed** (`200`, includes `consentRequired` / pending flag) |
| `AccountController` | `POST /api/auth/accept` | **Allowed** (`200`, records consent and starts default alert if eligible) |
| `AccountController` | `POST /api/auth/signout` | **Allowed** (`200`) |
| `AccountController` | `POST /api/account/step-up/email` | **Allowed only when `purpose="delete"`** (`AccountStepUp.java:30-32`); other purposes `403 consent_required` |
| `AccountController` | `POST /api/account/step-up/verify` | **Allowed only when `purpose="delete"`** (`AccountStepUp.java:46-48`); other purposes `403 consent_required` |
| `AccountController` | `DELETE /api/account` | **Allowed** (erases ordinary/staff account with delete step-up; admin-only owner still returns `403 owner_account` per `AccountSettings`) |
| `AccountController` | `GET /api/auth/username`, `POST /api/auth/signup/{username,credentials,back,totp/setup,totp/confirm,totp/recovery,totp/finish,totp/skip}`, `POST /api/auth/flow/{resend,verify,cancel}`, `POST /api/auth/{password,factor,login/complete}`, `POST /api/auth/reset/{start,finish}`, `POST /api/auth/google/{start,onboard}`, `GET /api/auth/google/callback` | `403 consent_required` if a pending session cookie is sent (pre-auth/signed-out flows have no session cookie) |
| `AccountController` | `POST /api/account/profile-prompt`, `GET /api/account/sessions`, `DELETE /api/account/sessions/{id}`, `POST /api/account/password`, `POST /api/account/totp/{setup,confirm,finish,disable,recovery}`, `POST /api/account/sessions/revoke-others` | `403 consent_required` |
| `AlertLinkController` | `POST /api/alerts/link` | `403 consent_required` if a pending session cookie is sent (mail-link callers normally have no session cookie) |
| `ProfileController` | `GET /api/profile`, `GET /api/profile/catalog`, `PUT /api/profile` | `403 consent_required` |
| `ResumeController` | `GET /api/profile/resume`, `POST /api/profile/resume`, `DELETE /api/profile/resume/{id}` | `403 consent_required` |
| `MatchingJobsController` | `POST /api/matching/jobs` | `403 consent_required` |
| `SearchPreferencesController` | `GET /api/search/preferences`, `PUT /api/search/default`, `DELETE /api/search/default`, `POST /api/search/saved`, `PUT /api/search/saved`, `DELETE /api/search/saved` | `403 consent_required` |
| `JobsController` | `GET /api/jobs/{slug}/preview`, `GET /api/jobs/{slug}`, `GET /api/jobs/outage/catalog`, `POST /api/jobs/{slug}/report` | `403 consent_required` |
| `TrackerController` | `GET /api/tracker/session`, `GET /api/tracker/suppressed`, `GET /api/tracker/{id}`, `PUT /api/tracker/{id}`, `PUT /api/tracker/{id}/timeline/{version}`, `PUT /api/tracker/{id}/no-reply-dismissal`, `DELETE /api/tracker/{id}`, `GET /api/tracker/jobs/{slug}`, `PUT /api/tracker/jobs/{slug}` | `403 consent_required` |
| `EmailAlertsController` | `GET /api/account/email-alerts`, `PUT /api/account/email-alerts` | `403 consent_required` |
| `UsageActivityController` | `GET /api/account/usage-activity`, `PUT /api/account/usage-activity`, `POST /api/account/usage-activity` | `403 consent_required` (`POST` exempted only for synthetic `usage_intake_canary`) |
| `CoverageController` | `GET /api/coverage` | `403 consent_required` |
| `StatsController` | `GET /api/stats` | `403 consent_required` |
| `AnnouncementController` (`AdminApi.java:729`) | `GET /api/announcements/active` | `403 consent_required` |
| `AdminController` | `GET /api/admin/overview` | `403 consent_required` |
| `AdminApi` | `GET/POST/DELETE /api/admin/session`, `POST /api/admin/session/step-up`, `GET /api/admin/sessions`, `DELETE /api/admin/sessions/{id}`, `POST /api/admin/backup-codes`, `GET /api/admin/summary`, `GET /api/admin/staff`, `POST /api/admin/staff/invites`, `DELETE /api/admin/staff/invites/{id}`, `POST /api/admin/staff/invites/accept`, `PUT /api/admin/staff/{accountId}/roles`, `DELETE /api/admin/staff/{accountId}`, `GET /api/admin/audit`, `GET /api/admin/audit/export.csv`, `GET /api/admin/approvals`, `GET /api/admin/approvals/{id}`, `POST /api/admin/approvals/{id}/{approve,reject}`, `GET /api/admin/controls`, `PUT /api/admin/controls/{key}`, `GET /api/admin/settings`, `PUT /api/admin/settings/{key:.+}`, `GET/POST /api/admin/announcements`, `POST /api/admin/announcements/{id}/{submit,end}`, `GET /api/admin/accounts/lookup`, `GET /api/admin/accounts/{accountId}/email-events`, `POST /api/admin/accounts/{accountId}/{verification/resend,sessions/revoke,suspend,restore}`, `GET/POST /api/admin/invites`, `DELETE /api/admin/invites/{id}`, `GET/POST /api/admin/privacy-requests`, `POST /api/admin/privacy-requests/{id}/fulfil`, `GET /api/admin/catalog/jobs`, `GET /api/admin/catalog/jobs/{id}`, `POST /api/admin/catalog/jobs/{id}/{hide,restore}`, `PUT/DELETE /api/admin/catalog/jobs/{id}/apply-override`, `GET /api/admin/catalog/boards`, `GET /api/admin/catalog/boards/{id}`, `POST /api/admin/catalog/boards/{id}/{quarantine,release}`, `GET /api/admin/catalog/reports`, `POST /api/admin/catalog/reports/{id}/resolve`, `GET/POST /api/admin/catalog/staged-sources`, `POST /api/admin/catalog/staged-sources/{id}/submit`, `POST /api/admin/catalog/bulk`, `GET /api/admin/crawl/{status,runs,runs/{id},requests}`, `POST /api/admin/crawl/requests`, `POST /api/admin/crawl/requests/{id}/cancel`, `GET /api/admin/profiles`, `GET /api/admin/profiles/{accountId}`, `GET /api/admin/privacy-mail`, `POST /api/admin/privacy-mail/{start,stop,resume}` | `403 consent_required` (staff and admin-only accounts must accept their own updated consent first) |

Note: `PublicProfilesIntegrationTest.pendingAccountBlockedOnEveryRegisteredSignedInRouteForOrdinaryStaffAndOwner` dynamically enumerates every route registered in Spring's `RequestMappingHandlerMapping` and asserts this rule for ordinary, staff, and admin-only pending accounts.

## How to switch on and off (including rollback)

### Switching ON (after Part 2 ships legal text and UI)

1. Update `Consent.PUBLIC_PROFILES_TERMS` and `Consent.PUBLIC_PROFILES_PRIVACY` (`Consent.java:15-16`) from placeholder `2027-01-15` to the real launch date (matching Part 2's legal page text). Do not alter `Consent.TERMS` (`2026-12-13`) or `Consent.PRIVACY` (`2026-12-25`) unless Part 2 updates `web/src/legal.ts` and `docs/legal/` together.
2. Deploy the API jar (Flyway applies `V014__public_profiles.sql` additively; older API instances remain compatible while `V014` runs).
3. Ensure `NAUKRI247_BRANDED_MAILS=on` if sending branded `privacy-change` emails.
4. Set `NAUKRI247_PUBLIC_PROFILES=on` in the API environment and restart the API.
5. Verify the privacy-mail campaign count first as owner: `GET /api/admin/privacy-mail`.
6. Complete fresh admin two-step (`stepUp=true`) and call `POST /api/admin/privacy-mail/start` with `{"reason":"..."}`. Use `/stop` and `/resume` (each with fresh two-step + reason) to pause or continue at any time.

### Switching OFF / rollback

1. Unset `NAUKRI247_PUBLIC_PROFILES` (or set it to anything other than `on`) and restart the API.
   - Public endpoints (`/api/public/profiles/**`) and `/api/profile/visibility` immediately return `404`.
   - Consent reverts to `TERMS >= 2026-12-13` and `403 acceptance_required`; accounts that signed up or accepted while the switch was on remain valid and are never locked out or asked again.
   - Default alert rows in `app.email_alert_default_schedule` are ignored; alert budget reverts to `10`/day; `GET/PUT /api/account/email-alerts` returns the legacy 4-field shape.
   - `PrivacyMailCampaign.sendOne()` stops immediately even if `app.privacy_mail_campaign.state` is `'running'`.
2. Rolling back to the previous API jar against `V014` also works safely (verified in CI run `51917242146`): `app.account_consent` PK `(user_id, terms_version)` is unchanged, default alerts are stored in `app.email_alert_default_schedule` (unread by the old jar), and no `'on'` rows are backfilled into `app.email_alert_choices`. Do not drop `V014` tables on rollback.

## CI runs and test results

| Commit | Run | Workflow | Result | Notes |
|---|---|---|---|---|
| `5e65d69` | `51917242146` | `api (task)` | 360/361 passed | V014 on untouched old API; only `freshMigrationsAndLegacyPasswordlessRoutesFailClosed` expected `13` migrations instead of `14`. |
| `cff674b` | `51917964444` | `api (task)` | Red (test-compile) | Failing tests pushed first before implementation as required. |
| `92eeac2` | `51918288146` | `api (task)` | Red (compile) | `JudgeSweep.candidates` `Set<Long>` vs `List<Long>`. |
| `9247429` | `51918460925` | `api (task)` | Red (pool limit) | 361 existing tests passed; extra `@ContextConfiguration` pool hit 6-connection CI role limit. |
| `7f7883c` | `51919073111` | `api (task)` | 367/373 passed | 361/361 existing + 6/12 new tests passed; 6 test-setup issues fixed in `cf50738`. |
| `cf50738` | `51919897735` | `api (task)` | 370/373 passed | 3 test bugs left (stray `mailDelegate = null`, shared `06:01` resume rate-limit minute, formatting). |
| `03c1028` | `51920803704` | `api (task)` | 372/373 passed | 1 test bug left (`AdminGuard` 15-minute idle timeout after 1-day clock advance). |
| `bceec28` | `51921630375` | `api (task)` | **GREEN** | All 373/373 API tests, jobs-isolation migration check, production JAR check, all Playwright suites, and `Committed Java source matches CI formatting` passed. |

`web.yml` / `web-task.yml` did not trigger because no `web/**` files changed. `web/src/legal.test.ts:14-15` was verified by inspection against `Consent.java:10-11` (`TERMS = LocalDate.parse("2026-12-13")` and `PRIVACY = LocalDate.parse("2026-12-25")` preserved verbatim).

## Open questions

1. **Resend free-tier daily quota (100/day UTC):** `70` daily alert mails + `40` privacy-change mails = `110`/day if both hit their caps on the same UTC day, which can crowd out sign-in and step-up codes. Should the owner pause/lower alerts while running the privacy-mail campaign, or lower the campaign cap (e.g. `20–25`/day) during rollout?
2. **Release dates placeholder:** `Consent.PUBLIC_PROFILES_TERMS` and `Consent.PUBLIC_PROFILES_PRIVACY` are set to placeholder `2027-01-15` (`Consent.java:15-16`). Replace them with the actual release date when Part 2 ships the updated legal page text.
3. **Section-level links vs `showLinks`:** Following `docs/mocks/profile/app.js`, `showLinks` gates top-level `basics.links`; links inside `projects[].links`, `achievements[].link`, `certifications[].link`, and `publications[].link` remain in their sections, all filtered to `http`/`https` only. Confirm whether `showLinks=false` should also hide section-level links.
4. **`AdminOverview` alert KPI:** Currently still counts only explicit `app.email_alert_preferences` rows, not default-on `app.email_alert_default_schedule` rows. Confirm whether Part 2 or a follow-up should split explicit vs default alert counts in `/admin`.
5. **Public `email` source:** Strictly reads `basics.contactEmail` and never falls back to the login email `app.users.email`. Confirm this matches owner intent when `showEmail=true` and `contactEmail` is blank (currently `email` is omitted).
6. **Public JSON shape details:** `GET /api/public/profiles/{username}` maps stored `experience` to `work`, omits `custom` entries on `skills`, and omits `hasResume` when `showResume` is off, no `stored` copy is chosen, or resume storage is disabled. Confirm Part 2 expects this exact contract.
