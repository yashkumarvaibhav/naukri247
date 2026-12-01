# 03d — combined job panel and USS 360 palette

## Progress

2026-12-02. Branch `task/03d-combined-ui-review`. No local build or test. No merge to main. No deploy.

- [x] Both reviewed heads are ancestors. Resize `1176c83514ba25b9d09e981d76e33ca1fd0748d8`. Theme `8ce1f237822882e31192578df18ada0fbb0af579`. Merge `08c42ab9869730adbcdbe4406baf9219ccb43a02` has those two parents and no other changes.
- [x] Static cards and panels use USS 360 `#303035` in the dark theme and `#d4d4d8` in the light theme (`--line`). Fields, buttons, checks and the filter control keep the stronger `--edge` (`#8a8a96` / `#6a6a74`). Focus stays a 2px accent outline plus the accent halo.
- [x] The checked box paints a two-stroke geometric check from `/check.svg` (ink `#101012`) or `/check-light.svg` (ink `#ffffff`). The page policy is still `img-src 'self'` with no `data:` source. `theme-palette.spec.ts` loads that image under the page policy and samples the painted arms.
- [x] Divider drag, keyboard resize, independent scroll, the phone sheet, standalone detail, the public title/company preview, the sign-in return, Apply and Share are the resize and preview behavior already on the two parents.
- [x] GitHub Actions passed on `6a75061105f4424d3a810130f619dcfb8c9e9893` (web, api, and crawler). This note records that SHA. The branch tip is this documentation commit; its push re-runs the same three workflows.

## What changed after the merge

The merge keeps the desktop divider and the charcoal/orange tokens. The correction on top of `08c42ab` is the border split, the same-origin check, the rendered-pixel regression, and these notes.

Dark surfaces stay `#101012`, `#18181b`, `#202024`, with orange `#ff7438`. Light text accent stays `#9a3412`. Orange fills stay `#ff7438` with `#101012` labels.

## Commands

Not run on the laptop. The push to `task/03d-combined-ui-review` runs `.github/workflows/api.yml`, `.github/workflows/web.yml` and `.github/workflows/crawler.yml`. `.cursor/` is not part of the commit.

## CI evidence

Product commit `6a75061105f4424d3a810130f619dcfb8c9e9893` (one line after `bc247f0ae48df83d6eba4a6f3a9c32e0a0be73bb`, which failed web typecheck on `document.body.append`):

| Workflow | Run | Result |
|---|---|---|
| web | [46741849399](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46741849399) | passed |
| api | [46741849245](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46741849245) | passed |
| crawler | [46741849279](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46741849279) | passed |

The api production browser step saved `theme-home-*`, `theme-signin-*`, `theme-jobs-*`, `theme-panel-*`, `theme-profile-*`, `theme-saved-jobs-*`, `theme-saved-panel-*`, and `live-06-resize-wide`, `live-07-resize-narrow`, `live-08-resize-sheet`, `live-09-resize-960` at 360 and 1280 (960 for the breakpoint shot). Copies are in the orchestration log `logs/evidence-03d-combined-6a75061/` from artifact `naukri247-release-review-6a75061105f4424d3a810130f619dcfb8c9e9893`.

Dark cards use the quiet `#303035` rule. The keyword field keeps the stronger edge. The wide desktop capture shows the orange divider, a usable list, and Apply / Share. The checked-box pixels were sampled in `theme-palette.spec.ts` during those runs.

## Open issues

- Not merged to main and not deployed.
