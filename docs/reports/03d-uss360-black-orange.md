# 03d — USS 360 black and orange

## Progress

2026-12-02. Final source `76bf7f9c4309c730b52e37aca09f19a047c50705` on `task/03d-uss360-black-orange` from `551dcf3`. Palette, contrast checks and viewport captures are in. GitHub Actions on that commit: [web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46734303402) passed, [api](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46734303526) passed, [crawler](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46734303421) passed. No local build or test was run. Nothing was merged or deployed. USS 360 was not edited.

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

GitHub Actions on `76bf7f9`, not this machine.

| Workflow | Run | Result |
|---|---|---|
| web | [46734303402](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46734303402) | passed |
| api | [46734303526](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46734303526) | passed |
| crawler | [46734303421](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46734303421) | passed |

The web browser step ran the signed-out home and sign-in contrast test at 360 and 1280. Signed-in cases skip there because that workflow has no API. The API workflow ran the same pages with a real sign-in form, then live jobs, the job panel and profile, in dev and production, and the saved list and saved panel while the jobs read was revoked. Each of those checks reloads after the theme control and measures text at 4.5:1 and borders, checks and the focus outline at 3:1.

Viewport files are `theme-home-*`, `theme-signin-*`, `theme-jobs-*`, `theme-panel-*`, `theme-profile-*`, `theme-saved-jobs-*` and `theme-saved-panel-*`, each with `mobile-360` or `desktop-1280`.

- [Preview browser artifact](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46734303402) `naukri247-preview-browser-76bf7f9c4309c730b52e37aca09f19a047c50705`
- [Account browser artifact](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46734303526) `naukri247-accounts-browser-76bf7f9c4309c730b52e37aca09f19a047c50705`

I looked at the connected captures for dark and light home at 1280, dark and light sign-in at 360, dark jobs and the light job panel at 1280, the dark phone sheet, light profile at 1280, dark profile at 360, the light saved list at 1280, and the production dark panel at 1280. The page background, panels and orange fills match the USS tokens. Light text and the wordmark accent are the deeper orange. Orange buttons keep dark labels. The phone sheet still covers the screen. The theme control’s focus ring is in those captures because the contrast check focuses it before the shot.

`http.test.ts` locks the four USS values, the light text accent, both `theme-color` values and the favicon, and rejects the old warm-brown literals.

## Out of scope

No merge, deploy, crawler, API behaviour, or USS 360 change. Resize and scroll behaviour of the job panel were not edited.
