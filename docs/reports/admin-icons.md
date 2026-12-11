# Task report — `admin-icons` (`AU-7` Sidebar icons & `AS-10` User profiles mobile/chip fixes)

## Progress

- **Status**: Complete and verified in CI on `task/admin-profiles`.
- **Verified code tip**: `89f5e6ed76a17edbda9b3548c2262e82e4fc3417`
- **`web (task)` run**: `48691800726` (success)
- **`api (task)` run**: `48691800801` (success)
- **Gallery artifact**: `naukri247-admin-gallery-89f5e6ed76a17edbda9b3548c2262e82e4fc3417` (`235` PNGs, `problems.txt` `0` bytes).

## What changed

1. **Third-party notice (`THIRD_PARTY_NOTICES.md`)**
   - No third-party notices file existed at the repo root (`THIRD_PARTY_NOTICES.md` was created).
   - Added the Tabler Icons MIT license notice (`Copyright (c) 2020-2026 Paweł Kuna`).

2. **AU-7 inline sidebar icons (`web/src/admin-icons.ts`, `web/src/admin-suite.ts`, `web/src/styles.ts`)**
   - Added [`web/src/admin-icons.ts`](../../web/src/admin-icons.ts) with `ADMIN_SECTION_ICONS` containing all 23 Tabler Icons outline SVGs keyed by section id (no icon font, no CDN, no npm dependency, no runtime fetch).
   - Each SVG renders with `width="18"`, `height="18"`, `viewBox="0 0 24 24"`, `stroke="currentColor"`, `stroke-width="1.75"`, `stroke-linecap="round"`, `stroke-linejoin="round"`, `aria-hidden="true"`, and `focusable="false"`.
   - Updated `navLinksHtml` in [`web/src/admin-suite.ts`](../../web/src/admin-suite.ts) so every sidebar and mobile drawer link includes its icon before `<span class="adm-nav-label">...</span>`, keeping the text label as the accessible name, badges on the right, and `.adm-nav-group-label` icon-free.
   - Updated [`web/src/styles.ts`](../../web/src/styles.ts): `--muted` at rest, `--text` on hover, `--accent` on `[aria-current="page"]` (all `>= 5.76:1` against their nav surface in both dark and light themes), `44 px` min link height, `margin-left: auto` on `.adm-nav-count`, and locked/dimmed nav state (`data-admin-locked="1"`) preserving its dimmed look and static icon colours.

3. **User profiles mobile & chip fixes (`web/src/admin-suite.ts`, `web/src/admin-script.ts`, `web/src/styles.ts`)**
   - **Mobile scroll & focus (`< 1024 px`)**: added `focusLoadedPanel` in [`web/src/admin-script.ts`](../../web/src/admin-script.ts) and `data-profile-detail` + `scroll-margin-top: 84px` in [`web/src/admin-suite.ts`](../../web/src/admin-suite.ts) / [`web/src/styles.ts`](../../web/src/styles.ts). Picking a profile below `1024 px` scrolls `[data-profile-reason-form]` immediately (`behavior: "instant"`) below the sticky header and focuses `#pf-reason-kind`; submitting the reason scrolls `[data-profile-detail]` into view and focuses its heading.
   - **Stacked card labels (`<= 720 px`)**: added `.adm-cell-label` (`Joined`, `Profile`) inside the User profiles table rows (`display: none` above `720 px`, so the `1440 px` table is unchanged).
   - **Chip contrast on `--surface-2`**: gave `.adm-chip.adm-skill-chip` `border: 1px solid transparent` at rest and `background: var(--surface); border-color: var(--line)` inside `tr[data-selected="1"]`, `.adm-profile-entry`, and `.adm-subcard` in both themes.

4. **Tests (`web/src/admin-suite.test.ts`, `web/browser/admin-gallery.spec.ts`)**
   - Added unit test `"AU-7 every ADMIN_SECTIONS id has an inline outline icon and group labels have none"` in [`web/src/admin-suite.test.ts`](../../web/src/admin-suite.test.ts) plus assertions for `.adm-cell-label` and `data-profile-detail`.
   - Added non-weakening browser assertions in [`web/browser/admin-gallery.spec.ts`](../../web/browser/admin-gallery.spec.ts): `1440 px` sidebar link count (`23`), `44 px` height, `18×18` icon size, single-line label height, right-side badge placement; `360 px` drawer zero horizontal overflow; and `390 px` User profiles click-to-reason focus + viewport visibility and reason-submit-to-detail viewport visibility.

## How to run

- Push commits on a `task/*` branch and watch `.github/workflows/web-task.yml` (`web (task)`) and `.github/workflows/api-task.yml` (`api (task)`):
  ```bash
  gh run watch <run-id> --exit-status
  gh run download <api-run-id> -n naukri247-admin-gallery-<sha>
  ```

## Verification and CI results

Ran in GitHub Actions on code tip `89f5e6ed76a17edbda9b3548c2262e82e4fc3417`:

- **`web (task)`** — run [`48691800726`](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48691800726) (passed):
  - Node unit tests: `163 passed, 0 failed, 0 skipped` (includes AU-7 icon coverage test).
  - `tsc --noEmit`, production Worker `cf build`, server-only bundle audit, and standalone Playwright specs passed.
- **`api (task)`** — run [`48691800801`](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48691800801) (passed):
  - `google-java-format` check and Maven Surefire (`219 passed, 0 failures, 0 errors, 0 skipped`) passed.
  - Connected Worker + PostgreSQL Playwright checks and `admin-gallery.spec.ts` passed (`235` PNGs captured, `problems.txt` empty at `0` bytes).
- **Gallery inspection & comparison vs `b7c7063` (`naukri247-admin-gallery-b7c7063d945221083ea63902b12236ba36d771eb`)**:
  - Downloaded `naukri247-admin-gallery-89f5e6ed76a17edbda9b3548c2262e82e4fc3417` and inspected:
    - Sidebar montages across all `105` `1440 px` nav captures (`53` dark, `52` light) across `owner`, `catalog`, and `support-privacy` roles.
    - Mobile drawer (`mobile-drawer-owner-dark-390.png`, `mobile-drawer-owner-light-390.png`).
    - Locked states (`unlock-owner-*`, `unlock-catalog-*`, `unlock-totp-off-*`, `unlock-lockout-*`, `states-idle-lock-*`).
    - User profiles (`profiles-*`, `profiles-reason-*`, `profiles-detail-*`, `profiles-off-*`, `profiles-no-permission-*` across `1440`/`390` and `dark`/`light`).
  - Pixel comparison against `b7c7063`: exact same `235` PNG set; all non-profiles/non-drawer `1440 px` screens kept identical dimensions and matched outside the `256 px` sidebar and dynamic CI clock/code lines.

## Open issues

None.
