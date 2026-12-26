# Public profiles — Part 1 (data, rules and API)

Branch: `task/public-profiles` (starts at `main` `67ff868`).
Switch: `NAUKRI247_PUBLIC_PROFILES` (`on` enables; anything else/unset keeps existing behavior unchanged).

## Progress

- [x] Read repo docs, approved mocks (`docs/mocks/profile`, `docs/mocks/emails/privacy-change.{html,txt}`), `docs/legal/privacy-notice-new.md`, and API code.
- [x] Added additive migration `V014__public_profiles.sql` — verified older API compatibility in CI run `51917242146` (360/361 passed; only `AccountIntegrationTest.freshMigrationsAndLegacyPasswordlessRoutesFailClosed` expected `13` migrations instead of `14`).
- [x] Added failing tests (`cff674b`) — red CI run `51917964444` failed at compile time on missing new API symbols as expected.
- [x] Implemented switch (`NAUKRI247_PUBLIC_PROFILES`), consent (`Consent.java`, `Security.java`, `AccountStepUp.java`), visibility settings, `ResumeStorage.get`, and public profile/resume endpoints.
- [x] Implemented 3-state alert choices, `AlertEntitlement`, `email_alert_default_schedule`, fair 70/day cap, `JudgeSweep` isolation, `BrandedMails.privacyChange()`, and owner-only two-step `PrivacyMailCampaign` admin endpoints.
- [ ] Verify green CI run, then finalize `docs/SPEC.md`, `docs/TRACEABILITY.md`, and complete this report with exact line numbers, full route table, switch on/off steps, and open questions.

## Prior alert opt-out observability (finding)

Before `V014`, turning job alerts off ran `DELETE FROM app.email_alert_preferences WHERE user_id = ?` with no entry in `app.security_log` or any audit table.

- **What can still be known:**
  1. `app.email_alert_deliveries` retains rows (`reserved`, `accepted`, `uncertain`, `cancelled`, `rejected`) for 30 days (`AuthCleanup.java`).
  2. `jobs.email_delivery_events` is append-only (no `AuthCleanup` pruning) and records `account_id` + `type = 'digest'` for every digest submission.
  - Any account with a row in either table and no active row in `app.email_alert_preferences` definitely had alerts before and no longer does. `V014` records those accounts as `choice = 'off'` in `app.email_alert_choices`, and `EmailAlerts.startDefault` also checks both tables so they stay off.
- **What cannot be known:**
  - An account that turned alerts on, never had a single delivery attempt (for example, zero Strong matches, incomplete profile, or `NAUKRI247_EMAIL_ALERT_DELIVERY=false`), and then turned alerts off leaves zero trace in the database.

## Planned sections (to fill after implementation)

- What changed (file and line)
- Complete route table and pending-account response
- How to switch on and off (including rollback)
- CI runs and test results
- Open questions
