# Admin UI polish (`AU-1`, `AU-2`, `AU-3`, `AU-5`)

## Progress

- **Status**: Verified green on code tip `2d5cd54` (`2d5cd54f65aa7c50f96ca80bc738046e4a887908`, branched from `main` `275a7db`), followed by docs-only report and traceability updates.
- **Passing CI runs on `2d5cd54f65aa7c50f96ca80bc738046e4a887908`**:
  - `web (task)`: run `48634657416` (`web / release-gate-probe` & `web / preview` passed).
  - `api (task)`: run `48634657318` (`api / accounts` passed, including `mvn verify`, connected Worker specs, AU-5 gallery capture, outage-catalog drill, and `Committed Java source matches CI formatting`).
- **Gallery artifact**: `naukri247-admin-gallery-2d5cd54f65aa7c50f96ca80bc738046e4a887908` (artifact ID `16453475906`, `19296897` bytes, `215` PNG screenshots, `problems.txt` empty at `0` bytes).
- **Gallery screens visually checked (all 4 variants `dark`/`light` × `1440`/`390` unless noted) and compared against `docs/design/admin/*.dc.html` and `naukri247-admin-gallery-cca7eb5`:
  - `unlock-owner-*`, `unlock-catalog-*`, `unlock-support-privacy-*`, `unlock-lockout-owner-*`, `unlock-totp-off-owner-*`, `invite-catalog-*`
  - `bulk-owner-*`, `bulk-catalog-*`, `states-idle-lock-owner-*`
  - `approvals-owner-*`, `dashboard-owner-*`, `runs-owner-*`, `run-detail-owner-*`, `failures-owner-*`, `failures-unrecorded-owner-*`
  - Spot-checked `mobile-drawer-owner-{dark,light}-390` and `states-empty-owner-dark-1440`
- **Commits on `task/admin-polish`**:
  - `264a22f` — explain why `outage-catalog.v1` appeared after gallery (`docs/reports/admin-ui-rebuild.md`)
  - `dfae753` — compact locked header on mobile and keep staff role on unlock page (`web/src/{render,styles,http,admin-suite,admin-script}.ts`, `web/src/admin-suite.test.ts`)
  - `55ece25` — batch approval views, handle pending no-op bulk targets, expose run board counts (`AdminSuite.java`, `AdminCatalog.java`, `CiServer.java`, `AdminSuiteIntegrationTest.java`)
  - `c3d278c` — plain no-op status and accurate counts in bulk preview (`web/src/admin-suite.ts`, `web/src/admin-script.ts`, `web/src/admin-suite.test.ts`)
  - `c1866c2` — preserve focused field across theme switch in admin gallery (`web/browser/admin-gallery.spec.ts`)
  - `e63be14` — preserve allowed admin section path across sign-in redirect (`web/src/http.ts`, `web/src/admin-suite.ts`, `web/src/http.test.ts`, `web/src/admin-suite.test.ts`, `web/browser/owner-admin-only.spec.ts`)
  - `421da14` — align crawl failure counts across dashboard, runs, and failures + add gallery checks (`web/src/admin-suite.ts`, `web/src/admin-suite.test.ts`, `web/browser/admin-gallery.spec.ts`)
  - `2d5cd54` — add `java.util.Set` import, `"unrecorded-failures"` mode in `seedGallery`, and match CI `google-java-format` formatting

## Summary of changes

1. **Locked header on phones (`AU-1`)**:
   - `web/src/render.ts` renders `.adm-mobile-strip-locked` below `.adm-header` when `!showMenu` (`Locked` + `Account settings` + `Sign out` `[data-admin-signout]`).
   - `web/src/http.ts` (`PAGE_SCRIPT`) attaches the `[data-admin-signout]` click handler so Sign out works on locked SSR/invite views (replacing the duplicate binding removed from `web/src/admin-script.ts`).
   - `web/src/styles.ts` makes `.adm-wordmark` and `.adm-pill` non-wrapping and adds `@media (max-width: 1023px)` rules hiding `.adm-top-actions > :not(.adm-theme-form)` when `data-has-menu="0"`, while sizing `.adm-strip-link` and `.adm-unlock-staff a` to `min-height: 44px`. Desktop (`>=1024px`) stays unchanged.
   - `web/src/admin-suite.ts` (`renderLocked`) renders `.adm-unlock-staff` on `<1024px` for non-owner staff so their role names and `Jobs site` link remain visible on unlock screens.
   - `web/browser/admin-gallery.spec.ts` (`assertLockedHeaderFits`) asserts no mid-group wrap, no horizontal overflow, and `>=44 px` touch targets at `360 px` and `390 px` across owner unlock, staff unlock, lockout, TOTP-off, and invite views.

2. **Approvals list queries (`AS-2`, `AU-3`)**:
   - `api/src/main/java/tech/naukri247/accounts/AdminSuite.java` replaces per-row queries inside `approvalView` with `approvalViews(List<Map<String, Object>>)` and `ApprovalLookup`, parsing row payloads once and issuing at most one `= ANY(?)` batch lookup per table (`catalog_admin_jobs`, `catalog_admin_boards`, `staged_sources`, `privacy_requests`, `admin_announcements`, `app.users`, `admin_audit_events`).
   - Single-item `approval` endpoints delegate to the same `approvalViews` path and preserve `summary`, `changes`, `reason`, and AS-2 email masking (`proposedByEmail` and `maskEmailsInText`).
   - `api/src/test/java/tech/naukri247/accounts/AdminSuiteIntegrationTest.java` keeps the per-type approval view test passing and adds `approvalsListBatchesPreviewsAndMarksPendingNoOpTargets` covering multiple rows of all four types in `GET /api/admin/approvals` alongside single-GET parity.

3. **Pending no-op targets (`AU-2`, `AU-3`)**:
   - `AdminSuite.java` (`bulkPreview`, `noOpSummaryPhrase`, `noOpEffectPhrase`) detects pending `catalog_bulk_change` targets already in the requested state and formats them in plain language (`"Already hidden · no change"`, `"Already live · no change"`, `"Not hidden · no change"`, `"Already quarantined · no change"`, `"Already active · no change"`), keeps completed/decided approvals showing transition labels, excludes no-ops from the change count in `summary`, and updates the overflow `N more` row accordingly.
   - `web/src/admin-suite.ts` (`bulkTargetOutcome`, `renderBulkSection`) and `web/src/admin-script.ts` (`bulkTargetOutcome`, `bulkPreviewSummary`, `refreshBulkPreview`) mirror the same no-op outcome labels and update both the submit button label (`Send 1 change for approval` vs `Nothing will change`) and summary note (`1 will change · 1 already hidden...`) without overstating actual changes.

4. **Report wording (`AU-5`)**:
   - Updated `docs/reports/admin-ui-rebuild.md` to explain why `outage-catalog.v1` and `publication-fence` existed right after the gallery: `CiServer` enables `OutageCatalog.refreshScheduled()` every `1 s` (`--naukri247.outage-catalog.poll-delay=PT1S`, `NAUKRI247_OUTAGE_CATALOG_ENABLED=true`), and `seedAdminGallery` wrote `jobs.crawl_runs` rows with past `catalog_refreshed_at`, causing the next 1 s poll to export `jobs.published_jobs` to `STATE_DIRECTORY`.

5. **Light-theme focus visibility (`AU-2`, `AU-5`)**:
   - Verified in `web/src/styles.ts` that light `--accent` (`#9a3412`) meets WCAG 1.4.11 (`>= 3:1`) against `--surface` / `--bg` / `--surface-2`; the missing light focus ring in `cca7eb5` was caused by `switchTheme` clicking the header theme button without returning focus.
   - `web/browser/admin-gallery.spec.ts` (`switchTheme` and `screenQualityProblems`) now restores focus after switching themes and asserts `outlineStyle !== "none"`, `outlineWidth >= 2`, and `>= 3.0` focus outline contrast when an input/textarea/select is active. Visually confirmed clear `#9a3412` focus rings in `bulk-owner-light-{1440,390}.png` (`#bk-list`) and `states-idle-lock-owner-light-{1440,390}.png` (`#admin-relock-code`).

6. **Deep link after sign-in (`AU-1`, `AU-6`)**:
   - `web/src/http.ts` (`safeAdminNext`) preserves `/admin`, `/admin/invite`, and `/admin/sections/<id>` across `/signin?next=...` redirects while rejecting external URLs, query strings, hashes, and non-admin paths.
   - `web/src/admin-suite.ts` (`decideAdmin`) uses `safeAdminNext` on client-side 401/`account_unavailable` redirects.
   - Covered in `web/src/http.test.ts`, `web/src/admin-suite.test.ts`, and `web/browser/owner-admin-only.spec.ts`.

7. **Consistent crawl failure counts (`AU-3`, `AU-5`)**:
   - `api/src/main/java/tech/naukri247/accounts/AdminCatalog.java` (`runItems`) includes `boardsOk` and `boardsFailed` from `jobs.crawl_runs`.
   - `web/src/admin-suite.ts` (`runFailureCount`, `runOkCount`, `unrecordedFailureMessage`) aligns Dashboard `Needs you` / `Last crawl`, `Progress and runs`, `Run detail`, and `Board failures` with `jobs.crawl_runs.boards_failed` / `boards_ok` / `boards_not_modified` / `lastRunTotalBoards` when `jobs.crawl_run_boards` has no per-board rows (pre-Release-K runs): computes OK boards as `total - N` (`1062` for `1063` total with `1` failed) and explains missing per-board rows in plain text instead of `"finished cleanly"` / `"Zero failures"`.
   - Covered by `AdminSuiteIntegrationTest.crawlRunSummaryAndListAgreeWhenPerBoardRowsAreMissing`, the matching unit test in `web/src/admin-suite.test.ts`, and the `"unrecorded-failures"` seed + `failures-unrecorded-owner-*` screenshots in `CiServer.java` and `web/browser/admin-gallery.spec.ts`.

## Verification

All checks ran in GitHub Actions against `2d5cd54f65aa7c50f96ca80bc738046e4a887908` (no test suites or builds run on the local laptop):

- **`web (task)` (`48634657416`)**:
  - `npm test` (fixture + web suite): `18` fixture tests passed and `161` web tests passed (`0` failed, `0` cancelled).
  - `npm run typecheck` and Worker builds: passed.
  - Disconnected browser preview suite: `44 passed`, `220 skipped` (connected-only specs skipped without API); fallback check `4 passed`; landing performance `1 passed`.
- **`api (task)` (`48634657318`)**:
  - `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha=... verify`: `Tests run: 218, Failures: 0, Errors: 0, Skipped: 0` (including `AdminSuiteIntegrationTest`: `Tests run: 12`, `AdminOnlyOwnerIntegrationTest`: `Tests run: 4`, `AdminOverviewIntegrationTest`: `Tests run: 5`).
  - `Production Worker connected accounts, profile, private jobs and privacy`: `206 passed`, `16 skipped`.
  - `Production Worker admin UI rebuild gallery and assertions at 1440px and 390px`: `browser/admin-gallery.spec.ts` `--project=desktop-1280`: `1 passed (42.2s)`, uploading `naukri247-admin-gallery-2d5cd54f65aa7c50f96ca80bc738046e4a887908` (`215` PNGs, `problems.txt` empty).
  - Outage catalog check immediately after gallery (`test ! -e "$catalog"`): passed.
  - `Committed Java source matches CI formatting` (`google-java-format` v1.37.0): passed.

## How to run

- Push commits on a task branch to run `.github/workflows/web-task.yml` (`web (task)`) and `.github/workflows/api-task.yml` (`api (task)`), watch both with `gh run watch <id> --exit-status`, and inspect `naukri247-admin-gallery-<sha>`.
- No database migrations, new tables, or new columns were added.
- Open issues: none.
