# 03d — combined job panel and USS 360 palette

## Progress

2026-12-02. Branch `task/03d-combined-ui-review`. No local build or test. No merge to main. No deploy.

- [x] Both reviewed heads are ancestors. Resize `1176c83514ba25b9d09e981d76e33ca1fd0748d8`. Theme `8ce1f237822882e31192578df18ada0fbb0af579`. Merge `08c42ab9869730adbcdbe4406baf9219ccb43a02` has those two parents and no other changes.
- [x] Static cards and panels use USS 360 `#303035` in the dark theme and `#d4d4d8` in the light theme (`--line`). Fields, buttons, checks and the filter control keep the stronger `--edge` (`#8a8a96` / `#6a6a74`). Focus stays a 2px accent outline plus the accent halo.
- [x] The checked box paints a two-stroke geometric check from `/check.svg` (ink `#101012`) or `/check-light.svg` (ink `#ffffff`). The page policy is still `img-src 'self'` with no `data:` source. `theme-palette.spec.ts` loads that image under the page policy and samples the painted arms.
- [x] Divider drag, keyboard resize, independent scroll, the phone sheet, standalone detail, the public title/company preview, the sign-in return, Apply and Share are the resize and preview behavior already on the two parents.
- [ ] GitHub Actions on the exact tip SHA. The tip is the commit that adds this report. Record the run URLs after that push.

## What changed after the merge

The merge keeps the desktop divider and the charcoal/orange tokens. The correction on top of `08c42ab` is the border split, the same-origin check, the rendered-pixel regression, and these notes.

Dark surfaces stay `#101012`, `#18181b`, `#202024`, with orange `#ff7438`. Light text accent stays `#9a3412`. Orange fills stay `#ff7438` with `#101012` labels.

## Commands

Not run on the laptop. The push to `task/03d-combined-ui-review` runs `.github/workflows/api.yml`, `.github/workflows/web.yml` and `.github/workflows/crawler.yml`. `.cursor/` is not part of the commit.

## CI evidence

Pending the Actions run on this commit.

## Open issues

- Not merged to main and not deployed.
