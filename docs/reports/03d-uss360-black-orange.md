# 03d — USS 360 black and orange

## Progress

2026-12-02. Palette is on `task/03d-uss360-black-orange` from `551dcf3`. Shared tokens, visible colour literals, focus, `theme-color`, the favicon and `docs/BRAND.md` now use the D-072 black and orange set. Contrast screenshots are taken in GitHub Actions (dev and production, 360 and 1280, both themes). This checkpoint is before those Actions runs are recorded. No local build or test was run. Nothing was merged or deployed. USS 360 was not edited.

## What changed

Colour only. Layout, motion, copy, routes and the job-panel selectors are the same. Panel resizing is left to that branch.

Dark stays the default.

| Token | Dark | Light |
|---|---|---|
| Page `--bg` and `theme-color` | `#101012` | `#f4f4f5` |
| Panels `--surface` | `#18181b` | `#ffffff` |
| Raised `--surface-2` | `#202024` | `#e4e4e7` |
| Text accent `--accent` | `#ff7438` | `#9a3412` |
| Orange fill `--control` | `#ff7438` | `#ff7438` |
| Text on an orange fill | `#101012` | `#101012` |

`#ff7438` is the brand orange on both themes for buttons and the homepage band. It is readable as text on the three dark surfaces. On white it is below 4.5:1, so the light theme uses `#9a3412` for links, the wordmark accent, focus and selected checks. The light check mark is white; the dark check mark is `#101012`.

Supporting colours: dark text `#f4f4f5`, muted `#b4b4bc`, borders `#8a8a96`; light text `#18181b`, muted `#5c5c66`, borders `#6a6a74`. Status colours are `--ok`, `--warn`, `--err` and `--info` in each theme, with the error hue kept apart from the orange. The intro stays on the dark colours. The authenticator QR stays black on white.

The favicon is the same `24x7` SVG with `#101012` and `#ff7438`. No third-party artwork was copied.

`naukri247_theme` still stores `light` or `dark`. The browser test reloads after the header control and checks the attribute.

## Checks

GitHub Actions, not this machine:

- `web.yml` runs the signed-out home and sign-in contrast test in dev.
- `api.yml` runs home, sign-in, live jobs, the job panel and profile in dev and production, at the existing 360 and 1280 projects.
- The jobs-read-off step runs the saved list and saved panel in dev and production.

Viewport files are attached as `theme-home-*`, `theme-signin-*`, `theme-jobs-*`, `theme-panel-*`, `theme-profile-*`, `theme-saved-jobs-*` and `theme-saved-panel-*`, each with `mobile-360` or `desktop-1280`. Artifacts: `naukri247-preview-browser-<sha>` and `naukri247-accounts-browser-<sha>`.

`http.test.ts` locks the four USS values, the light text accent, both `theme-color` values and the favicon, and rejects the old warm-brown literals.

## Out of scope

No merge, deploy, crawler, API behaviour, or USS 360 change. Resize and scroll behaviour of the job panel were not edited.
