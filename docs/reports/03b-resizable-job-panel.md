# 03b — resizable job panel (D-071)

Branch `task/03b-integrated-job-view`, starting from `551dcf392022262885c08a0b279eabc71452c552`. 2026-12-02. CI only; nothing run on the laptop; no merge to main, no deploy, no production access.

## Progress (for a fresh chat)

- [x] Desktop divider in the list-and-detail layout. Drag left widens the detail and drag right narrows it. Both sides stay inside the viewport.
- [x] The divider is a vertical separator named "Resize job detail". Arrow keys move it and `aria-valuenow` follows the rendered width. Escape still closes the panel.
- [x] The description scrolls inside the panel. A wheel over the panel does not move the results or the page, at the default width, after a drag, and at both scroll ends.
- [x] Below 960px the sheet stays full screen, scrolls on its own, and has no divider. A standalone detail has no divider.
- [x] `d2339fe` web and crawler passed. API browsers failed on desktop at 959px: a wheel over the sheet moved the page. The phone sheet now locks document scroll as well as the body.
- [ ] Actions evidence for the fix is recorded after the push.

## What changed

From 960px the signed-in job view is a row: the list, a 20px divider, and the detail. The detail starts at 400px, will not go under 280px, and leaves the list at least 548px so the filters and a card remain usable. The divider is in the page when a list is beside the job. Opening a job from a card adds the same control. A phone width hides it. A job with no list does not include it.

Pointer dragging and Left/Right arrows share one width. Home and End jump to the narrow and wide limits. The separator's value is the panel's rendered width. The description keeps scrolling in the panel; a wheel whose target is inside the panel scrolls that panel and does not chain to the page. The phone sheet still fills the viewport, traps focus, and closes with Escape.

Signed-out title and company, the sign-in return, Apply, Share, the saved-detail notice, and Back to results are unchanged.

## Tests

- `web/src/http.test.ts` — the separator is on a list page and absent from a panel fragment, a standalone frame, and the signed-out preview.
- `web/browser/live-jobs.spec.ts` — drag both directions, keyboard resize, wheel at both scroll ends for the default and a dragged width, the phone sheet, and viewports 959 and 960. Captures: `live-06-resize-wide`, `live-07-resize-narrow`, `live-08-resize-sheet`, `live-09-resize-960`.
- `web/browser/jobs-fallback.spec.ts` — a saved detail beside the list still shows the divider on desktop and hides it on a phone.

## Commands

Not run on the laptop. GitHub Actions on the pushed SHA runs `.github/workflows/api.yml`, `.github/workflows/web.yml` and `.github/workflows/crawler.yml`. No production or live-provider commands. `.cursor/` is not part of the commit.

## CI evidence

`d2339fe65e3e52129f7ba5e8c89039a0e29a729e`:

- web passed: https://github.com/yashkumarvaibhav/naukri247/actions/runs/46732341968
- crawler passed: https://github.com/yashkumarvaibhav/naukri247/actions/runs/46732342241
- api failed in the connected browser step: https://github.com/yashkumarvaibhav/naukri247/actions/runs/46732341978 — desktop `live-jobs.spec.ts` at 959px, `window.scrollY` moved from 16 to 56 during a wheel over the sheet. Mobile passed. 59 passed, 1 failed, 12 skipped.

The parent of this work is `551dcf392022262885c08a0b279eabc71452c552`. The fix's run URLs are added when those runs finish.

## Open issues

- Not merged to main and not deployed.
