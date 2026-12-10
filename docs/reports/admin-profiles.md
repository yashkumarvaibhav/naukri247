# Task report — `admin-profiles` (`AS-10` Owner profile view, `D-168`)

## Progress

- **Status**: Complete and verified in CI on `task/admin-profiles`.
- **Verified code tip**: `b7c7063d945221083ea63902b12236ba36d771eb`
- **`web (task)` run**: `48662324062` (success)
- **`api (task)` run**: `48662324284` (success)
- **Gallery artifact**: `naukri247-admin-gallery-b7c7063d945221083ea63902b12236ba36d771eb` (artifact ID `16463953463`, `235` PNGs, `problems.txt` empty at `0` bytes; visually inspected for all new `AS-10` states).

## What changed

1. **Owner-only permission, switch, and API routes (no schema migration)**
   - [`AdminPermissions.java`](../../api/src/main/java/tech/naukri247/accounts/AdminPermissions.java): added `"profiles.read"` to `OWNER_ONLY` so it belongs exclusively to the owner and can never be granted to staff roles.
   - [`AdminFlags.java`](../../api/src/main/java/tech/naukri247/accounts/AdminFlags.java): added `"owner_profile_view"` (default `false`) to `KEYS`, `defaults()`, and `ownerProfileViewEnabled()`. Managed via existing `PUT /api/admin/settings/owner_profile_view` with step-up and AS-3 audit reason.
   - [`AdminProfiles.java`](../../api/src/main/java/tech/naukri247/accounts/AdminProfiles.java) & [`AdminApi.java`](../../api/src/main/java/tech/naukri247/accounts/AdminApi.java):
     - Added `GET /api/admin/profiles?q=&cursor=` (newest account first, 25 rows/page, Base64URL `(created_at, id)` cursor; excludes owner, `jobs.admin_grants` staff, and canary rows; returns `accountId`, `username`, `firstName`, masked email per `AdminPermissions.maskEmail`, `created` IST day, `verified`, `completeness { filled, total }`, and up to 5 skill names; searches username, name, or skill case-insensitively with min 2 characters; no CSV/export/bulk endpoints). Writes `profiles.list` audit event recording `qLength` and `pageSize` without logging raw query/email text.
     - Added `GET /api/admin/profiles/{accountId}?reason=`: enforces `profiles.read` (`403 forbidden` + `denied` audit for staff/owner/staff targets), `owner_profile_view` (`409 profile_view_off` when off), and `reason` (`support`, `safety`, `matching`, or `other:<10-200 chars>`, otherwise `422 invalid`); returns full account contact details (`email`, `contactEmail`, `phone`), whitelisted saved profile sections (`basics`, `summary`, `education`, `experience`, `projects`, `skills`, `achievements`, `certifications`, `publications`, `availability`, `preferences`, `experienceOverride`), and per-section last update days while omitting résumé files/text, tracker, saved searches, For you filters, match results/scores, activity, sessions, and two-step secrets; writes `profiles.view` audit event per view with `targetType="account"`, `targetId`, and `reason`.

2. **`/privacy` notice wording (`AS-10`)**
   - [`render.ts`](../../web/src/render.ts): updated `Updated` date to `2026-12-11` and replaced `"Your profile is private to your account in this pilot."` with `"The site owner can view your saved profile, including your contact details, to run this pilot: answering support requests, checking safety and abuse, and checking job matches. Staff can't see it, every view is logged, and we never sell or share it."` while keeping the tracker sentence untouched.
   - Updated unit & Playwright checks in [`profile.test.ts`](../../web/src/profile.test.ts) and [`privacy.spec.ts`](../../web/browser/privacy.spec.ts).

3. **Worker & Admin UI (`AU-1`–`AU-6`, `AS-10`)**
   - [`admin-suite.ts`](../../web/src/admin-suite.ts), [`admin-script.ts`](../../web/src/admin-script.ts), [`styles.ts`](../../web/src/styles.ts):
     - Added OWNER navigation item `"User profiles"` (`profiles`) immediately after `"Approvals"`, restricted strictly via `profiles.read` and `ownerOnly: true`.
     - Added `"Owner profile view"` switch to Feature settings (`SETTING_KEYS`, `SETTING_META`, `WRITE_RULES`, `SETTING_MAP`) without exposing raw setting keys in rendered copy.
     - Implemented `GET /api/admin/profiles` & `GET /api/admin/profiles/{id}` allowlist rules, `profiles.list` & `profiles.view` audit labels, off-state notice card, searchable/cursor-paged read-only table, AU-2 split/stacked reason prompt (`support` / `safety` / `matching` / `other` + 10–200 char box), and read-only profile detail view with no edit/message/delete/export controls.

4. **Tests & Gallery**
   - [`AdminSuiteIntegrationTest.java`](../../api/src/test/java/tech/naukri247/accounts/AdminSuiteIntegrationTest.java): added `profiles` and `profile-detail` to `permissionMatrixCoversEveryAdminRoute` and added `ownerProfileViewEnforcesSwitchMaskingReasonBoundaryAndAudit`.
   - [`admin-suite.test.ts`](../../web/src/admin-suite.test.ts): added nav, allowlist, Feature settings, off-state, staff 403, masked list, reason prompt, and read-only detail tests.
   - [`CiServer.java`](../../api/src/test/java/tech/naukri247/accounts/CiServer.java) & [`admin-gallery.spec.ts`](../../web/browser/admin-gallery.spec.ts): seeded saved profiles in `populated` gallery mode and added captures at `1440x900` and `390x844` in dark & light themes for `profiles-off`, `profiles`, `profiles-reason`, `profiles-detail`, and `profiles-no-permission` (`support-privacy`).

## How to run

- Push commits on a `task/*` branch and watch `.github/workflows/web-task.yml` (`web (task)`) and `.github/workflows/api-task.yml` (`api (task)`):
  ```bash
  gh run watch <run-id> --exit-status
  gh run download <api-run-id> -n naukri247-admin-gallery-<sha>
  ```

## Verification and CI results

Ran in GitHub Actions on code commit `b7c7063d945221083ea63902b12236ba36d771eb`:

- **`web (task)`** — run [`48662324062`](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48662324062) (passed in `1m36s`):
  - Node unit tests: `162 passed, 0 failed` (including `AS-10` and privacy unit tests).
  - TypeScript `typecheck`, Worker production `build`, server-only bundle audit, and standalone Playwright tests (`44 passed`, `4 passed`, `1 passed`).
- **`api (task)`** — run [`48662324284`](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48662324284) (passed in `19m28s`):
  - `google-java-format` check passed (`Committed Java source matches CI formatting`).
  - Maven Surefire (`mvn verify`): `219 passed, 0 failures, 0 errors, 0 skipped` (including `13/13` in `AdminSuiteIntegrationTest`, with `ownerProfileViewEnforcesSwitchMaskingReasonBoundaryAndAudit` & updated permission matrix).
  - Connected Worker + PostgreSQL Playwright checks passed (`privacy.spec.ts`, connected account/profile/jobs/outage specs, and `admin-gallery.spec.ts` capturing `235` PNGs with `problems.txt` empty at `0` bytes).
- **Gallery screenshot review** (`naukri247-admin-gallery-b7c7063d945221083ea63902b12236ba36d771eb`): downloaded and visually inspected `profiles-off`, `profiles`, `profiles-reason`, `profiles-detail`, `profiles-no-permission`, and `settings` across `1440` and `390` viewports and `dark` and `light` themes; confirmed no placeholder clipping, clean single-line `filled / total` completeness cells, clear masked emails in list vs full contacts in detail, and clean stacked layout at `390px`.

## Open issues

None.
