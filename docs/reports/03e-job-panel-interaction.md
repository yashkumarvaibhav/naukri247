# 03e — job panel interaction

Branch `task/03e-job-panel-interaction` from `60962d9`. 2026-12-02. CI only; nothing built or tested on the laptop; no merge, no deploy, no production access.

## Progress

- [x] Compact detail toolbar, prominent title and company, compact Apply, independent detail scroll
- [x] Desktop Show/Hide results keeps selection, query, scroll and divider width
- [x] Anchored Share menu: Copy link, native share, then the existing destinations
- [x] Open job in new tab uses the standalone frame and does not read the results list
- [x] Theme paints immediately, then the existing same-origin preference POST; the form still redirects
- [x] Job selection paints a pending detail, aborts an older read, and retries an ordinary failure in place
- [x] Session check and signed-in detail read overlap; private and saved text wait for the checks
- [x] SPEC, UX-SPEC, TRACEABILITY
- [x] Standalone `layout=job` survives signed-out and expired sign-in; share links stay canonical
- [x] Closed fragment has no Try again; rate limit and transient failure keep their own feedback
- [x] Theme saves before any account lookup and says when it cannot be remembered
- [x] Signed-in filters and paging overlap the list read with the session check and show "Loading jobs"
- [x] `panel-*.png` is included in the release-review artifact
- [x] Actions results recorded below after the push

## What changed

The signed-in detail keeps the USS 360 black and orange palette. The toolbar is four icon controls: Hide results, Share (an arrow leaving a tray), Open job in new tab, and Back to results. Each has an accessible name. The title is the heading, the company sits under it, and Apply is a compact primary button beside them from 960px and on the next line below that. The description scrolls in `.job-panel-scroll`; the toolbar and heading stay put.

Hide results, from 960px, sets `data-results-collapsed` on the shell. The results and the divider are hidden and not removed, so the selected card, the query, the window scroll and `--job-panel-width` remain. Show results restores them. At 959 the control and the divider are not shown; at 960 they return.

Share is a small menu anchored to the Share button. Copy link is first, then Phone share sheet when `navigator.share` exists, then WhatsApp, LinkedIn, X, Facebook, Telegram and Email. Escape returns focus to Share. A click outside closes the menu. The copied address is still the canonical origin plus `/jobs/<id>`.

Open job in new tab goes to `/jobs/<id>?layout=job`. That response is the standalone frame. It does not call the results list. Back to results still uses the list context. The shared URL does not include `layout`. A signed-out visit, including `layout=job`, is still title and company only. Sign-in from that visit returns to `/jobs/<id>?layout=job`. An expired session on the same URL does too. A valid `from` list context is kept with it. Any other `layout` value is dropped.

Choosing a job inserts "Loading this job" before the fragment returns and leaves the results mounted. A newer choice aborts the previous fetch. A 500, a network error, or a fragment without a panel becomes "This job didn't load. Try again." and does not navigate. A 404 becomes "This job isn't open any more, or the link is out of date." with Back to results and no Try again. A 429 becomes "You're searching very quickly. Please wait a minute, then try again." and Try again repeats the fragment. A redirect, such as a lost session, still leaves for sign-in.

For a signed-in job GET, the Worker starts the job read and `/api/auth/me` together. A signed-in jobs list does the same with the list read. The HTML is written only after the session and profile checks succeed. A 401 or an unanswered profile prompt redirects and does not include the job or list body, even if that read already returned text. With no session cookie the private job and list routes are not called. `layout=job` skips the list read. The saved-list fallback is unchanged and still happens only after a valid session.

Filters and paging still navigate to a new document, so history is unchanged. The page shows "Loading jobs" as soon as the filter form is submitted or Previous, Next or Clear is clicked. Modified clicks are left to the browser.

The theme button updates `data-theme` and `theme-color` before the preference request returns. The request is the same `POST /theme` with the same origin check, and it is answered before any account lookup. Script sends `x-naukri247-theme: 1` and the response is 204 with `naukri247_theme`. The form without that header still returns 303. Clicks are posted in order, so an earlier response cannot overwrite a later choice. If the save fails, the page says "This theme couldn't be saved. It will reset when you leave this page." The open panel, scroll position and URL stay.

Inside the panel, About the job is 16px with a normal line height. Long titles, company names and description lines wrap.

## How each interaction behaves

| Action | What you see | What is requested |
|---|---|---|
| Choose a job | The detail becomes "Loading this job" immediately. The list stays. | One fragment, `x-naukri247-panel: 1`. The session check and the job read overlap. |
| Choose another job before the first returns | On a wide page the detail stays pending and the first job cannot appear afterwards. On a phone the sheet covers the list, so Back or Escape closes it and drops that read; the next card is chosen from the list. | The first fragment is aborted. |
| Fragment fails | "This job didn't load. Try again." The list stays. | Try again repeats the fragment. No second document load. |
| Closed job | "This job isn't open any more, or the link is out of date." No Try again. | The fragment was 404. |
| Rate limit | "You're searching very quickly. Please wait a minute, then try again." | The fragment was 429. Try again repeats it. |
| Session lost on that read | The page goes to sign-in. | The redirect is followed. No job text is shown. |
| Hide results | The list and divider collapse. Show results restores the same selection, query, scroll and width. | None. |
| Share | A small menu under the button. Copy link, then the device sheet, then the six destinations. | None until a destination is opened. The link is canonical. |
| Open job in new tab | A new tab with the job and no results list. | One document, `layout=job`. No results read. |
| Back to results | The list, with the opened card focused. | None when the list is already on the page. |
| Theme | The other palette immediately. Panel, scroll and URL stay. | `POST /theme`, in click order, with no account lookup. Reload keeps the last choice. |
| Theme save fails | The new palette stays on this page, and the page says it could not be saved. | The preference POST failed. Reload uses the last stored theme. |
| Theme with script off | The form posts and the next page is in the chosen theme. | `POST /theme` with a 303. |
| Filters or paging | "Loading jobs" immediately, then the new list. | One document navigation. The session check and the list read overlap. |

## Other controls

Filters and paging still load a new document. They show "Loading jobs" first, and a signed-in list read overlaps the session check. A modified click on a card still opens the split URL, which does read the list; the toolbar control is the one that skips it. Sign-out still reads `/api/auth/me` for the CSRF token and then posts sign-out. A full `/jobs/<id>` visit that is not `layout=job` still reads the list after the detail so the split view can be drawn. The in-page fragment does not.

## How to run

GitHub Actions on this branch runs the web unit tests and browsers, and the API workflow runs the connected and production browsers, including `web/browser/panel-interaction.spec.ts`. Nothing was run on the laptop.

## Tests

- `web/src/http.test.ts` — toolbar and share order, `layout=job` with no list read and a rejected employer URL, signed-out and expired `layout=job` returning to that layout, canonical copy link, session and detail overlap, session and list overlap, a 401 and a profile prompt with an empty body, theme 204 before any account lookup, the 303 form, and origin rejection.
- `web/browser/panel-interaction.spec.ts` — collapse and restore, 959/960, phone wrap, long-description heading size, pending and stale detail, in-place retry, closed job, rate limit, sign-in redirect, theme held, ordered and failed, share keyboard and canonical link, new tab, signed-out preview, filter and paging pending state. Screenshots: collapsed, pending, share open, desktop and phone, both themes. The release-review artifact includes `panel-*.png`.
- `web/browser/preview.spec.ts` — the theme form with script off.
- `web/browser/live-jobs.spec.ts` — the detail scroller and the anchored share menu.

## Actions

Code `8ad8a6b` (`8ad8a6b726cde826b140d8979ebe7a06c8c879dd`). All three workflows passed. No laptop builds or tests. Earlier runs on `a97de38` and `39cfae7` are not the evidence: the filter check was waiting on the next page, and the mobile sheet was measured before its contents had loaded.

| Workflow | Run | What it proved |
|---|---|---|
| web | https://github.com/yashkumarvaibhav/naukri247/actions/runs/46785848835 | Unit tests and typecheck. Signed-out browsers, including the theme form with script off and the palette reload after `POST /theme` returns 204. |
| crawler | https://github.com/yashkumarvaibhav/naukri247/actions/runs/46785848805 | Crawler checks, unchanged by this task. |
| api | https://github.com/yashkumarvaibhav/naukri247/actions/runs/46785848876 | Connected and production browsers at 360 and 1280, including the held fragment, closed job, rate limit, failed theme save, and held filter and paging. Then the saved-list fallback and the stopped-API checks. |

The API browsers hold the fragment and the theme POST. A delayed fragment paints "Loading this job" with the 20 results still mounted, then the loaded title. On desktop a second click aborts the first fragment, ignores its body, retries a 500 in place, shows a closed job without Try again, shows the rate-limit sentence and retries that fragment, and follows a sign-in redirect. The theme button paints before the held POST returns, the later click is the one stored after reload, and a failed save says the choice will reset on leaving the page. Collapse keeps the card, the URL, the scroll and the divider width. Share stays on `/jobs/<id>`, including from the standalone tab. Open job in new tab is `layout=job` with no results list. A signed-out `layout=job` page is title and company, and sign-in returns to `/jobs/<id>?layout=job`. Filters and paging show "Loading jobs" while the next document is held.

Screenshots from `web/browser/panel-interaction.spec.ts`, saved in artifact `naukri247-accounts-browser-8ad8a6b726cde826b140d8979ebe7a06c8c879dd` under `test-results/connected/` and `test-results/production-connected/`:

- `panel-collapsed-dark-desktop-1280.png`, `panel-collapsed-light-desktop-1280.png`
- `panel-desktop-dark-desktop-1280.png`, `panel-desktop-light-desktop-1280.png`
- `panel-phone-dark-mobile-360.png`, `panel-phone-light-mobile-360.png`
- `panel-pending-desktop-1280.png`, `panel-pending-mobile-360.png`
- `panel-share-dark-desktop-1280.png`, `panel-share-light-desktop-1280.png`
- `panel-share-dark-mobile-360.png`, `panel-share-light-mobile-360.png`

The release-review artifact `naukri247-release-review-8ad8a6b726cde826b140d8979ebe7a06c8c879dd` has the production theme, live-job and shared-preview captures, and the same `panel-*.png` files. They are viewport shots. The phone panel shots are about 40 KB and the wide ones about 140 KB. The long PayPal description wraps under a 16px About heading in both themes, and Apply stays beside the title from 960px and on the next line on the phone.

## Open

No merge and no deploy. The full split-view document still reads the list after the detail. Filters and paging still navigate; they overlap the list read with the session check and show "Loading jobs" first.
