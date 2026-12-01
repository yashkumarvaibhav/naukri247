# 03b — integrated job view

Branch `task/03b-integrated-job-view`. 2026-12-02. CI only; nothing run on the laptop; no merge to main, no deploy, no production access.

## Progress (for a fresh chat)

- [x] Confirmed the audited heads: signed-in panel `936ee4fee91c52703487739cf79bbf824fcccd75` and signed-out preview `73a9459a7aa6c31ec57ce06e35c540ed80f93ef1`. Both stay ancestors of this branch.
- [x] Merged the preview into the panel head. Conflicts were only in `docs/SPEC.md`, `web/src/http.ts`, `web/src/http.test.ts` and `web/src/render.ts`.
- [x] One jobs-list context (`jobsListContext`) serves the panel return and the sign-in return. A normal list keeps filters and page. An invalid value keeps the job and drops that context. An overlong original return does the same.
- [x] Merge commit `619b4771f5bfb4a8766bd06b3fc3121c68a94bd6`. Parents are the two audited heads.
- [x] `5f31776` web and crawler passed. API browsers failed on mobile: the open sheet covers Account, so sign-out now closes the panel with Escape first (`65295e0`).
- [x] `65295e0ad15cac5a45f38b73dc55fc0e6f514ce8` api, web, and crawler Actions passed, including connected and production browsers, jobs-down, the stopped API, and Java format. Combined-flow viewport captures are in the release-review artifact.

## What changed

The signed-out `/jobs/<id>` page is still title and company only, with `noindex`, Open Graph title and company, branding, the footer disclaimer, and no description, location, pay, employer Apply link, or saved snapshot. The preview read stays gateway-only, off the browser allowlist, and on its own limiter (256 clients, 60 each, 1,024 overall per minute).

A presented session is still checked first. An active complete session gets the signed-in panel: the list stays up, Apply is first, Share uses the canonical `/jobs/<id>`, a saved detail keeps its dated notice, and a phone sheet keeps keyboard focus inside. Expired, locked, onboarding and unanswered-prompt sessions still redirect and do not see the preview.

`jobsListContext` is the only list parser. A value is kept when it is a same-origin `/jobs` URL within 500 characters, with no credentials, hash, backslash or repeated parameter. Supported filters and the page are canonical; any other parameter is omitted. The panel uses `/jobs` when that fails. Sign-in always names the same job, and adds the context only when the original assembled return still fits in 500 characters.

Signing in from the shared link opens that job in the panel. A short list such as `/jobs?q=paypal&page=2` keeps the filters, the page and Back to results. `/profile`, a repeated parameter, or a non-list URL keeps the job and closes to `/jobs`. A list whose original return exceeds 500 characters does the same.

## Tests

- `web/src/http.test.ts` — signed-out title/company and Open Graph, the shared context, and a follow-through for a normal, invalid and overlong return into `#job-panel`. Panel checks for the saved-detail notice, standalone frame, Apply and share stay.
- `web/browser/shared-preview.spec.ts` — shared link, sign-in, the exact job panel, Back to results with `q` and `page`, then the same job without context for `/profile` and for a 480-character query. Viewport capture `shared-03-panel` at 360 and 1280. The signed-out captures stay full page.
- Existing API, web, crawler, and dev/production browser suites are unchanged in what they run. Production browsers include `shared-preview.spec.ts`.

## Commands

Not run on the laptop. GitHub Actions on the pushed SHA runs `.github/workflows/api.yml`, `.github/workflows/web.yml` and `.github/workflows/crawler.yml`. No production or live-provider commands. `.cursor/` is not part of the commit.

## CI evidence

Merge `619b4771f5bfb4a8766bd06b3fc3121c68a94bd6`. Parents, both still ancestors:

- signed-in panel `936ee4fee91c52703487739cf79bbf824fcccd75`
- signed-out preview `73a9459a7aa6c31ec57ce06e35c540ed80f93ef1`

`5f31776e398eaf83c04a1f8bd6d6a242685c9cf7` (report only, before the phone sign-out fix):

- web passed: https://github.com/yashkumarvaibhav/naukri247/actions/runs/46719519753
- crawler passed: https://github.com/yashkumarvaibhav/naukri247/actions/runs/46719519693
- api failed: https://github.com/yashkumarvaibhav/naukri247/actions/runs/46719519942 — connected browsers, mobile `shared-preview.spec.ts`. The sheet was open, so the Account menu click never reached the header. Desktop passed. Java format and the API suites passed. Production browsers, jobs-down, and the stopped API did not run.

`65295e0ad15cac5a45f38b73dc55fc0e6f514ce8` (exact SHA, integrated behavior):

- web passed: https://github.com/yashkumarvaibhav/naukri247/actions/runs/46722165640
- crawler passed: https://github.com/yashkumarvaibhav/naukri247/actions/runs/46722165189
- api passed: https://github.com/yashkumarvaibhav/naukri247/actions/runs/46722164987 — connected Worker browsers at 360 and 1280, production Worker browsers (including `shared-preview.spec.ts`), jobs-down for dev and production, the stopped API, and `git diff --exit-code -- api/src`.

That production browser step writes the combined-flow captures: `shared-01-dark` and `shared-02-light` stay full page; `shared-03-panel` is the viewport (`fullPage: false`) at mobile-360 and desktop-1280. The release-review artifact is `naukri247-release-review-65295e0ad15cac5a45f38b73dc55fc0e6f514ce8` (`web/test-results/production-connected/**/shared-*.png`). The full browser output is `naukri247-accounts-browser-65295e0ad15cac5a45f38b73dc55fc0e6f514ce8`.

Nothing was built, linted, or browsed on the laptop. Pushes were `git add` of the named paths, then `git commit`, then `git push origin HEAD:task/03b-integrated-job-view`. `.cursor/` stayed untracked.

This report is docs-only on top of `65295e0ad15cac5a45f38b73dc55fc0e6f514ce8`. That parent is the SHA Actions verified.

## Open issues

- Not merged to main and not deployed.
- The public preview limiter is still in memory on the single API process. A restart clears it.
