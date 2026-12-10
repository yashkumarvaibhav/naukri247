# Admin UI rebuild (AU-1 to AU-6)

## Progress

- Rebuilt `/admin` and `/admin/invite` to `docs/ADMIN-UX.md` (`AU-1`–`AU-6`) and `docs/design/admin/*.dc.html` while keeping `docs/ADMIN-SUITE.md` (`AS-1`–`AS-9`, `AS-1b`) security, permission, masking, approval, and audit boundaries intact.
- Merged `origin/task/owner-admin-only` (`1c9d76a`) into `task/admin-ui-rebuild` (`5076f89`) and updated admin header and drawer labels to `Account settings` (`AU-1` / `e1eca2f` / `6777cc4`).
- Added the allowed `AU-3` API additions (`GET /api/admin/summary`, optional `NAUKRI247_CRAWL_SCHEDULE_IST`, `jobs.admin_sessions.device_label` via crawler migration `034`, and `/admin/invite`).
- Added CI gallery fixture seeding (`FakeProviders` / `CiServer`, test-only) and `web/browser/admin-gallery.spec.ts` capturing `1440x900` and `390x844` in dark and light themes as `naukri247-admin-gallery-<sha>`.
- Diagnosed run `48429517501` step 32 (`admin-gallery.spec.ts`) failure (`permission denied for table job_moderation` because `ops/api-catalog-grants.sql` had only run on `naukri247_test`, not `naukri247_browser`), applied `ops/api-catalog-grants.sql` to `naukri247_browser` in `.github/workflows/api.yml`, forwarded `user-agent` solely on `POST /api/admin/session` so `device_label` populates through the Worker (`web/src/accounts.ts`, `accounts.test.ts`), tightened `boardLink` in `web/src/admin-suite.ts`, and aligned the 5-failure lockout gallery test with `AuthLimits` (`429` on next attempt) in commit `dbbee13`.
- `dbbee13` web run `48433144040` was green. API run `48433144092` failed only in the gallery: on the first light unlock screen the "Dark theme" label had contrast 1.00 because the public 170ms color transition kept the dark-theme text color while the header background had already switched.
- Theme controls on `.adm-page` no longer fade color. The gallery spec records quality problems for every capture and fails once at the end (`problems.txt`). The `naukri247-admin-gallery-<sha>` upload uses `if: always()`.
- `1202d34`: web run `48440380826` green. API run `48440380749` reached the gallery after a rerun (first attempt died on an unrelated landing scroll flake). Contrast on the light "Dark theme" control was fixed. The gallery timed out at 5 minutes after 40 passing screenshots; tables at 390 were crushing job titles to one letter per line.
- `b9dba7d` gave those tables a 720px minimum width. Titles were readable, but the page itself scrolled sideways at 390 (jobs 552px, quarantine and staged about 534px). The gallery then waited out its budget on a "Check links" button that does not exist; the preview updates as you type.
- `74dfe3e` stacks admin tables at 390 (headers hidden, each cell on its own line) so the page stays inside the viewport, and the bulk capture fills the box and checks the live counts. `0d81fe1` keeps going when one heading does not match exactly (run detail is "Run N · time"). Web run `48459334254` was green. API run `48459334383` needed a rerun because the standalone job tab's "Light theme" click lost a race with the previous width's theme save. The gallery then captured every owner screen with an empty `problems.txt` and stopped because the side menu is outside the panel, so a slow Reports click never painted the loading skeleton.
- Sidebar section links now load in place, the same way the drawer does, and a 503 fragment that already contains the delayed card is shown. Staged rows name the hiring system instead of the fallback word "Board". The job-tab theme click waits for its save. Next: the API run that includes those fixes, then the catalog, support, empty, and lockout screens.

## Summary of changes

- **AU-1 Shell**: Updated `web/src/render.ts`, `web/src/styles.ts` (`.adm-*`), `web/src/admin-suite.ts`, and `web/src/http.ts` with the sticky admin header (`naukri247` + `ADMIN` pill, session status with `Lock now`, `Account settings`, `Sign out`, and role pills + `Jobs site` for staff only), 22-section permission-filtered left rail across `OVERVIEW`, `CATALOG`, `CRAWL`, `SUPPORT`, and `OWNER` (with zero-inclusive count badges and `aria-current="page"`), `<1024px` mobile drawer sheet + one-line status strip, `/admin/sections/roles` -> `/admin/sections/staff` redirect, and dark/light tokens (`#9a3412` accent text and `#ff7438` fills in light theme).
- **AU-2 Patterns & copy**: Implemented standard page heads, list+panel responsive split, unified change panels with 10–500 character `Reason` counter and 5-minute step-up hint, 8-second toast with `Undo` (reusing the same reason for inverse actions), inline refusal alerts that preserve typed inputs and focus the field, >300 ms loading skeletons, degraded `503` recovery panels, in-place idle/absolute re-unlock modal, 5-wrong-code countdown lockout, and `Asia/Kolkata` (`HH:MM IST` / `9 Dec`) formatting via `web/src/time.ts`. Raw setting keys (`jobs_activity.enabled`, etc.), "token", and "payload" are kept out of rendered copy.
- **AU-3 Screens & allowed additions**:
  - `GET /api/admin/summary` (`AdminApi.java`, `AdminSuite.summary`) returns only caller-permitted `Needs you` counts (`approvalsWaiting`, `openReports`, `openPrivacyRequests`, `lastRunFailedBoards`, `lastRunTotalBoards`, `lastRunEndedAt`, `crawlScheduleIst`).
  - Optional non-secret `NAUKRI247_CRAWL_SCHEDULE_IST` (`Settings.java`, `api/.env.example`) drives "Next crawl at HH:MM IST" on Dashboard and Crawl Runs, falling back to last crawl end time when unset.
  - `/admin/invite` route (`web/src/http.ts`, `web/src/admin-suite.ts`, `web/src/admin-script.ts`) reads `#<token>` solely in the browser, clears the URL fragment with `history.replaceState`, shows the signed-in + two-step checklist, and posts `{token}` to `/api/admin/staff/invites/accept`.
- **AU-4 Unlock boundary**: `/admin` when locked shows only the TOTP/backup unlock card, rules, and owner recovery note — never a staff-invite form or job-seeker navigation.
- **AU-5 Gallery**: Added `web/browser/admin-gallery.spec.ts` and wired it into the connected production Worker job in `.github/workflows/api.yml`, asserting zero sideways page scroll at 390 px, card/pill containment, labelled inputs, and palette/contrast tokens before uploading `naukri247-admin-gallery-${{ github.sha }}` (14-day retention).
- **AU-6 Invariants**: Kept `AS-1`–`AS-9`, `AS-1b`, data boundaries, masking, step-up checks, approvals execution, and job-seeker pages unchanged.

## Why crawler migration `034_admin_session_device.sql` is needed

`jobs.admin_sessions` (created in crawler migration `031_admin_core.sql`) stores `id`, `token_hash`, `account_id`, `regular_session_id`, timestamps (`created_at`, `last_seen_at`, `idle_expires_at`, `expires_at`, `revoked_at`), and `step_up_until`, with no client/device column. To let `Sessions` (`AU-3`) display which browser/OS opened each admin session so the owner can distinguish "This device" from other open sessions before revoking one, `crawler/internal/store/migrations/034_admin_session_device.sql` adds a single nullable `device_label text` column (`ALTER TABLE jobs.admin_sessions ADD COLUMN IF NOT EXISTS device_label text`).

- **Privacy constraint**: `AdminGuard.coarseDevice(String userAgent)` maps the request `User-Agent` to `<Browser> · <OS>` family names only (e.g. `Chrome · Linux`, `Safari · macOS`). No IP address, version number, or raw `User-Agent` string is stored or returned; legacy rows without `device_label` render `Unknown`.
- **Grants & schema ownership**: The `jobs` schema belongs to `naukri247_crawler`; the API already holds `SELECT, INSERT, UPDATE` on `jobs.admin_sessions`, so adding an additive column requires no grant expansion and runs through `crawler/internal/store/extraction_migrate_test.go` (`TestFreshExtractionMigration`).

## Screen-by-screen comparison vs `docs/design/admin/*.dc.html`

_Pending visual inspection of the downloaded `naukri247-admin-gallery-<sha>` PNGs; items below capture structural and API-contract differences._

| Screen / Partial | Design file | Matches / Differences & Rationale |
|---|---|---|
| Shell header & light header | `Top.dc.html`, `Light.dc.html` | Top bar links, role chips for staff, `Lock now`, `Account settings`, `Sign out`. Uses `Account settings` instead of design text `Account` per `docs/ADMIN-UX.md AU-1` (`e1eca2f`) and `AS-1b`. |
| Side rail & mobile sheet | `Nav.dc.html`, `Mobile.dc.html` | 5 groups, 22 items, 4 count badges (zero shown), `aria-current="page"`, `<1024px` drawer sheet and status bar. |
| Dashboard | `Main.dc.html` | Shows `Needs you`, `Site` KPIs, `Last crawl` (`Boards OK` derived as `lastRunTotalBoards - lastRunFailedBoards`), and recent audit events. `Next crawl` uses `NAUKRI247_CRAWL_SCHEDULE_IST` when configured, otherwise `Last crawl ended`. |
| Staff landing | `StaffView.dc.html` | Staff land on first permitted section with collapsible `What can I do?` role/permission card. |
| Unlock | `Unlock.dc.html` | Authenticator/backup toggle, rules, owner recovery note; no staff-invite form (`AU-4`, `AS-1b`). Covers TOTP-off guidance and 5-wrong-code countdown lockout. |
| Accept invite | `Invite.dc.html` | Parses `/admin/invite#<token>` client-side and strips fragment via `history.replaceState` with paste fallback. Omits pre-accept role/inviter/expiry preview values because `AS-8` has no pre-accept `GET` endpoint (generic 7-day expiry note shown instead). |
| Jobs | `CatalogJobs.dc.html` | Adds checkbox selection column for `Use in Bulk changes`. `GET /api/admin/catalog/jobs` returns 50 rows per page without a global total, so caption shows loaded row count rather than `10,707`. At 390 the table stacks one field per line so titles stay readable and the page does not scroll sideways (`AU-1`). |
| Apply link | `ApplyLink.dc.html` | Client checks `https://` syntax; full employer-domain/ATS-host & evidence check runs server-side on `PUT`, returning inline refusal alert with typed inputs preserved. |
| Boards | `Boards.dc.html` | `GET /api/admin/catalog/boards` returns `{id, name, company, platform, state}` without open-job counts or server `q`/platform params; filters loaded rows client-side and omits open-job column. |
| Reports | `Reports.dc.html` | Queue filters by `open`/`resolved` and resolves with 4 outcomes. Individual report rows omit reporter identity, aggregate report count, and first-report date (not returned by `/api/admin/catalog/reports`); notes containing `@` are suppressed; step-up input omitted (`stepUp=false`). |
| Quarantine | `Quarantine.dc.html` | `GET /api/admin/catalog/boards?state=quarantined` returns `{id, name, company, platform, state}` without `since`, `by`, quarantine reason, or held-back job count; table shows board, state, and Release form. |
| Staged sources | `Staged.dc.html` | Omits the submitter column (the API does not return it). The extra fields the create API needs are behind "Extra board fields (when needed)"; the visible label is "Board id" and the word "token" is not shown. A proposed row shows the hiring system, linked when a board address exists. |
| Bulk changes | `Bulk.dc.html` | `POST /api/admin/catalog/bulk` has no dry-run lookup (`Already hidden` vs `Will hide`), so client parser summarizes valid targets, duplicates skipped, and invalid lines before queueing an approval. |
| Progress and runs | `Crawl.dc.html` | `crawl/runs` rows show `status` and failure count (`lastRunTotalBoards` is returned only for the latest run in `/summary`, not per historical run). |
| Run detail | `RunDetail.dc.html` | Omits `TRIES` and `RETRIES TODAY` columns because `/api/admin/crawl/runs/{id}` does not store per-board attempt counters (3/day retry limit enforced server-side). |
| Board failures | `Failures.dc.html` | Aggregates failing boards across loaded recent runs with fail counts and Retry/Quarantine actions. |
| Published changes | `Changes.dc.html` | Shows per-board `{jobsNew, jobsUpdated, jobsClosed}` counts from `crawl_run_boards` with links to `Jobs`, instead of individual per-job rows (`AU-3` explicit allowance). |
| Control requests | `Requests.dc.html` | Omits requester column (`GET /api/admin/crawl/requests` does not expose `actor_account_id`). |
| Account lookup | `Lookup.dc.html` | Exact email or numeric id lookup, masked `AS-2` summary, last 20 email delivery events, and support actions. |
| Pilot invites | `PilotInvites.dc.html` | Invite list, create form with one-time generated link copy box, and revoke action. |
| Privacy requests | `Privacy.dc.html` | Request queue, 3-step progress (`Recorded` -> `Owner approval` -> `Fulfil`), and owner-approval/fulfil links. |
| Approvals | `Approvals.dc.html` | Tabs (`Waiting`, `Approved`, `Rejected`, `Expired`), summary, masked proposer (`Account <id>`), requester reason, and short SHA-256; raw unexecuted JSON `payload` is intentionally excluded per `AS-4`/`AS-6` security boundary. |
| Staff and roles | `Staff.dc.html` | Active role grants (`Account <id>`, masked email, roles, granted date), invite form, role editor, and removal. API `GET /api/admin/staff` returns active `jobs.admin_grants` rows without `Last active` or pending invite rows. |
| Pause and resume | `Controls.dc.html` | `crawl_scheduled` and `digest_scheduled` pause/resume forms + recent `controls.write` audit history. |
| Feature settings | `Settings.dc.html` | Maps API allowlist keys to human labels and descriptions via `SETTING_MAP` so raw keys are never displayed. |
| Announcements | `Announcements.dc.html` | 280-char composer with live banner preview card + active/draft list (`Submit`, `End`). |
| Audit trail | `Audit.dc.html` | IST date filters, `action`, `target`, exact numeric `actor` ID filter, masked `Account <id>` cells, and step-up CSV export. |
| Admin sessions | `Sessions.dc.html` | Lists active admin sessions with `You` / `Account <id>`, `This device` chip, and `device_label` from migration `034` (`Unknown` when absent), plus `Lock now` and `End session`. |
| Backup codes | `BackupCodes.dc.html` | Step-up regeneration showing 10 codes once with `Copy`, `Download`, and confirmation checkbox. Design's unused count (`8 of 10`) and creation timestamp are omitted because the API only provides `POST /api/admin/backup-codes` (no `GET` metadata endpoint). |
| States | `States.dc.html` | Empty queues, 300 ms loading skeleton, degraded 503 recovery, idle lock in place, 5-wrong-code countdown, saved + Undo toast, inline refusal preserving focus/input, denied banner. |

## Verification & visual inspection

- Pending completion of `web (task)` run `48433144040` and `api (task)` run `48433144092` (`dbbee13fb9909ba7dbb248666b7a27fec5d23be5`) and visual review of `naukri247-admin-gallery-dbbee13fb9909ba7dbb248666b7a27fec5d23be5`.
