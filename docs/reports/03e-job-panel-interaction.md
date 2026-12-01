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
- [ ] Actions results recorded below after the push

## What changed

The signed-in detail keeps the USS 360 black and orange palette. The toolbar is four icon controls: Hide results, Share (an arrow leaving a tray), Open job in new tab, and Back to results. Each has an accessible name. The title is the heading, the company sits under it, and Apply is a compact primary button beside them from 960px and on the next line below that. The description scrolls in `.job-panel-scroll`; the toolbar and heading stay put.

Hide results, from 960px, sets `data-results-collapsed` on the shell. The results and the divider are hidden and not removed, so the selected card, the query, the window scroll and `--job-panel-width` remain. Show results restores them. At 959 the control and the divider are not shown; at 960 they return.

Share is a small menu anchored to the Share button. Copy link is first, then Phone share sheet when `navigator.share` exists, then WhatsApp, LinkedIn, X, Facebook, Telegram and Email. Escape returns focus to Share. A click outside closes the menu. The copied address is still the canonical origin plus `/jobs/<id>`.

Open job in new tab goes to `/jobs/<id>?layout=job`. That response is the standalone frame. It does not call the results list. Back to results still uses the list context. The shared URL does not include `layout`. A signed-out visit, including `layout=job`, is still title and company only, and sign-in returns to `/jobs/<id>` without `layout`.

Choosing a job inserts "Loading this job" before the fragment returns and leaves the results mounted. A newer choice aborts the previous fetch. A 500, a network error, or a fragment without a panel becomes "This job didn't load. Try again." and does not navigate. A redirect, such as a lost session, still leaves for sign-in.

For a signed-in job GET, the Worker starts the job read and `/api/auth/me` together. The HTML is written only after the session and profile checks succeed. A 401 or an unanswered profile prompt redirects and does not include the job body, even if that read already returned text. With no session cookie the private job route is not called. `layout=job` skips the list read. The saved-list fallback is unchanged and still happens only after a valid session.

The theme button updates `data-theme` and `theme-color` before the preference request returns. The request is the same `POST /theme` with the same origin check. Script sends `x-naukri247-theme: 1` and the response is 204 with `naukri247_theme`. The form without that header still returns 303. Clicks are posted in order, so an earlier response cannot overwrite a later choice. The open panel, scroll position and URL stay.

## How each interaction behaves

| Action | What you see | What is requested |
|---|---|---|
| Choose a job | The detail becomes "Loading this job" immediately. The list stays. | One fragment, `x-naukri247-panel: 1`. The session check and the job read overlap. |
| Choose another job before the first returns | The detail stays pending. The first job cannot appear afterwards. | The first fragment is aborted. |
| Fragment fails | "This job didn't load. Try again." The list stays. | Try again repeats the fragment. No second document load. |
| Session lost on that read | The page goes to sign-in. | The redirect is followed. No job text is shown. |
| Hide results | The list and divider collapse. Show results restores the same selection, query, scroll and width. | None. |
| Share | A small menu under the button. Copy link, then the device sheet, then the six destinations. | None until a destination is opened. The link is canonical. |
| Open job in new tab | A new tab with the job and no results list. | One document, `layout=job`. No results read. |
| Back to results | The list, with the opened card focused. | None when the list is already on the page. |
| Theme | The other palette immediately. Panel, scroll and URL stay. | `POST /theme`, in click order. Reload keeps the last choice. |
| Theme with script off | The form posts and the next page is in the chosen theme. | `POST /theme` with a 303. |

## Other controls

Filters and paging still load a new document. The list is drawn by the server, so those controls were left as they are. A modified click on a card still opens the split URL, which does read the list; the toolbar control is the one that skips it. Sign-out still reads `/api/auth/me` for the CSRF token and then posts sign-out. A full `/jobs/<id>` visit that is not `layout=job` still reads the list after the detail so the split view can be drawn. The in-page fragment does not.

## How to run

GitHub Actions on this branch runs the web unit tests and browsers, and the API workflow runs the connected and production browsers, including `web/browser/panel-interaction.spec.ts`. Nothing was run on the laptop.

## Tests

- `web/src/http.test.ts` — toolbar and share order, `layout=job` with no list read and a rejected employer URL, signed-out `layout=job` as title and company, session and detail overlap under a held request, a 401 and a profile prompt with an empty body, theme 204 plus the existing 303 and origin rejection.
- `web/browser/panel-interaction.spec.ts` — collapse and restore, 959/960, phone wrap, pending and stale detail, in-place retry, sign-in redirect, theme held and ordered, share keyboard and canonical link, new tab, signed-out preview. Screenshots: collapsed, pending, share open, desktop and phone, both themes.
- `web/browser/preview.spec.ts` — the theme form with script off.
- `web/browser/live-jobs.spec.ts` — the detail scroller and the anchored share menu.

## Actions

Not recorded yet. This section is updated after the branch push.

## Open

No merge and no deploy. The full split-view document still reads the list after the detail. Filters and paging still navigate.
