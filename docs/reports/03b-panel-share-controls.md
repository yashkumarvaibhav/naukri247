# 03b — signed-in job panel and share controls

Branch `task/03b-panel-share-controls` from main `7ae00af`. 2026-12-01. CI only; nothing run on the laptop; no merge, no deploy, no production access.

## Progress (for a fresh chat)

- [x] Signed-in panel, share controls, home Crawl-card sentence, unit and browser tests, traceability.
- [x] `3c59702` web unit test failed: the share-menu check treated `type="button"` as a filter. Assertion narrowed in `5f6e5ae`.
- [x] `5f6e5ae` web and crawler Actions passed. API connected browsers failed on both viewports: Share is a `summary` with `display: inline-flex`, so Chromium does not expose it as a button.
- [x] `5ec706f` web and crawler passed. API browsers: desktop live jobs passed. Mobile returned to the filter form's full query (`q=&field=all&type=internship&…`) via history, which the test had required to be exactly `/jobs?type=internship`.
- [x] `1b722a9` web, crawler, and api Actions passed, including both themes and 360/1280. Report-only `e496357` re-ran green.
- [x] Audit fixes on `a64c456`: a standalone frame navigates to the jobs list, `from` is only that list, a saved detail keeps its dated notice on the page and the fragment, and a phone sheet traps Tab. Share no longer pushes Apply off the top. Viewport captures cover both widths. web, crawler, and api Actions passed.

## What changed

Signed-in `/jobs/<id>` still uses the LJ-3 job read and the LJ-5 saved-list fallback. The page now draws that job in a panel beside the list for the `from` query (the current filters and page). From 960px the panel is a sticky column on the right. Below that it is a full-screen sheet. Apply is the first control in the detail. The description is the same escaped plain text.

The list stays mounted when a card is chosen. The address becomes `/jobs/<id>?from=<list>` via `history.pushState`. Back and Forward follow that history. Escape and Back to results close the panel and return focus to the card that opened it. A direct visit renders the list and the open panel on the server, so it works without the script. A panel refresh sends `x-naukri247-panel: 1` and returns only the panel, still after the same session check. `/api/jobs` stays off the browser allowlist.

Share offers Copy link, WhatsApp, LinkedIn, X, Facebook, Telegram, Email, and Phone share sheet when `navigator.share` exists. Every destination uses the canonical origin plus `/jobs/<id>`. Filters, the employer apply URL, and account state are not in that link.

The home Crawl card no longer says signed-in browsing reads the saved snapshot. The replacement names the sources and does not claim a crawl time. Signed-out `/jobs` still redirects to sign-in. The public title-and-company preview (D-064) is not in this branch.

If the extra list read is rate-limited after the job itself loaded, or there is no saved list to draw, the page is a standalone frame (status 200, with the existing sentence). Back and Escape navigate to the jobs list instead of removing the panel and leaving that frame empty. `from` is accepted only when it is the jobs list; valid filters and the page are kept, and every other path becomes `/jobs`.

A job read that falls back to the packaged snapshot shows "We can't reach our servers right now. You're seeing the saved list, updated X ago." inside the panel, on the full page and on the panel fragment, including when the list beside it is live.

Below 960px the open sheet is focused on a direct visit. Header, footer and the list are inert, and Tab and Shift+Tab stay inside the sheet until it closes. The share menu overlays the description, so Apply remains on screen while Share is open. Panel screenshots are the viewport, not the full document.

## Tests

- `web/src/share.test.ts` — canonical URL and the six destinations.
- `web/src/http.test.ts` — panel order, escaped description, share block excludes the apply URL and filters, `from` is only a jobs list, a saved detail notice on the page and the fragment even when the list is live, a standalone frame has no list, home Crawl sentence.
- `web/browser/live-jobs.spec.ts` — paging preserved, panel beside the list at 1280 and full screen at 360, both themes, copy, six share links, phone share sheet, Escape, focus return, Back/Forward, direct link. Viewport captures. A direct visit checks the list-only return path, the mobile Tab trap, and that Apply stays above an open Share menu in both themes.
- `preview.spec.ts` tab reach and `origin-alias.spec.ts` heading scope updated for the list that stays on the page.

## CI evidence

`5f6e5ae` (exact SHA):

- web passed: https://github.com/yashkumarvaibhav/naukri247/actions/runs/46696188811
- crawler passed: https://github.com/yashkumarvaibhav/naukri247/actions/runs/46696188866
- api failed in the connected browser step: https://github.com/yashkumarvaibhav/naukri247/actions/runs/46696188904 — `live-jobs.spec.ts` timed out waiting for a button named Share, on mobile-360 and desktop-1280. The same step's other 52 tests passed and 8 skipped.

`5ec706f` (exact SHA):

- web passed: https://github.com/yashkumarvaibhav/naukri247/actions/runs/46699107920
- crawler passed: https://github.com/yashkumarvaibhav/naukri247/actions/runs/46699108080
- api failed in the connected browser step: https://github.com/yashkumarvaibhav/naukri247/actions/runs/46699107851 — mobile `live-jobs.spec.ts` reached the light panel, then Back restored the filter form's full query string. Desktop passed. 53 passed, 1 failed, 8 skipped.

`1b722a9d44caf9af3eb5bcfce1b34c6b20968743` (exact SHA, panel behavior):

- web passed: https://github.com/yashkumarvaibhav/naukri247/actions/runs/46701220068
- crawler passed: https://github.com/yashkumarvaibhav/naukri247/actions/runs/46701219605
- api passed: https://github.com/yashkumarvaibhav/naukri247/actions/runs/46701219363
  - connected browsers: 54 passed, 8 skipped (fallback and outage specs, which run in later steps)
  - production browsers, including `live-jobs.spec.ts` at 360 and 1280: 52 passed
  - jobs read revoked, dev and production: 2 passed each
  - stopped API fails closed: setup 1 + 1, then 2 and 4 passed

Nothing was built, linted, or browsed on the laptop. Pushes were `git add` of the named paths, then `git commit`, then `git push origin HEAD:task/03b-panel-share-controls`. Blocked and not run: a local `node --experimental-strip-types` syntax check, `gh run cancel` of the superseded api/crawler runs, `gh run download`, and `gh api` for the artifact list.

`a64c456c7dc0ecfda7a2c6b337873c81f86cc134` (exact SHA, audit fixes):

- web passed, including unit tests, typecheck and browser checks: https://github.com/yashkumarvaibhav/naukri247/actions/runs/46708932250
- crawler passed: https://github.com/yashkumarvaibhav/naukri247/actions/runs/46708931977
- api passed: https://github.com/yashkumarvaibhav/naukri247/actions/runs/46708931912 — connected browsers, production browsers (live jobs at 360 and 1280), saved-list fallback, and the stopped API all succeeded.

The signed-out preview stays on its own branch.

## Open issues

- Public signed-out preview remains D-064 on its own branch.
- Opening a direct job link also reads the list, so it spends one list request as well as the job request.
- The phone sheet covers the header below 960px. Theme and account stay available after the sheet closes.
- Match %, bands, Key facts, coverage counts, and the large synthetic latency check are still later.
