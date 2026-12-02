# 04f — Jobs and Profile together

Branch `task/04f-combined-job-profile`. 2026-12-02. CI only; nothing built or tested on the laptop; no production merge, deploy, or production access.

## Progress

- [x] Merge Jobs `a5100d09294a5e4cd17a875922f9a42e6efb6970` and Profile `56e0ab99edfd7ca8bc4b85603dd17187eaf3dfff` with both commits as parents
- [x] Production Playwright runs `panel-interaction.spec.ts` and `profile-view.spec.ts`; release-review stays on the small png globs
- [x] Scrolled collapsed desktop toolbar stays under the header, and the detail body still scrolls
- [x] Pending detail, including the phone sheet, shows Close and a compact skeleton
- [x] Quieter share rows, Copy link first, utility icons, inlined social marks, menu fits a phone
- [x] Desktop job-then-Profile flow: topmost Escape and focus, job state, in-place theme, save, navigation
- [x] Resume reading is not described as a save
- [ ] Actions evidence recorded below after a green run. `46791154691` (`8e1198d`) stopped in connected browsers. `46793397072` (`c1ffd0e`) stopped there again: the collapse check scrolled the short first card, the phone profile editor called smooth `scrollIntoView`, and the job URL check rejected `?from=`. The next commit opens the long PayPal description, scrolls profile fields inside the panel, and allows that query. Production screenshots still require the connected suite to pass.

## What changed

The merge commit `111ab38` has both reviewed heads as parents. The only textual conflict was the production Playwright list in `.github/workflows/api.yml`. The resolved step runs the résumé, account, profile, profile-view, private jobs, live jobs, panel-interaction, shared preview, origin alias, preview, privacy and theme suites. The release-review artifact still uploads the named png globs, including `profile-view-*.png` and `panel-*.png`, not the whole browser output.

A collapsed desktop detail is `position: fixed` just below the measured site header, so Show results, Share and Back to results stay on screen after a scrolled Hide results click. Show results restores the list scroll that was stored before the collapse. The description keeps scrolling in `.job-panel-scroll` and the toolbar does not move with it.

While a job fragment is in flight, the panel shows **Close** and four skeleton bars as well as "Loading this job". Close uses the existing results return.

Share rows are quiet 36px rows with an icon and a label, not outlined buttons. Copy link stays first, then Phone share sheet when the browser has it, then WhatsApp, LinkedIn, X, Facebook, Telegram and Email. Copy, Email and the device sheet use original utility icons. The five social marks are the Simple Icons glyphs (CC0-1.0, https://github.com/simple-icons/simple-icons), inlined in the page with that source note. The page does not request those images from another host. The menu's max height follows the viewport so the rows fit a 360×900 phone. Compact Apply, canonical links, open-in-new-tab, auth gates, provenance and the saved fallback are unchanged.

On a wide page, Profile opened from an already selected job is the higher layer (`z-index` 40). Escape closes that dialog, focus returns to Profile, and the job id, selected card and both scroll positions remain. Theme still changes on the current page, including over an unsaved headline. Save returns to the saved view without leaving the job URL. Open full page goes to `/profile`.

If a resume upload is still being read, Close, Cancel and navigation stay put and say "Still reading your resume. It stays here until that finishes." They do not say the profile is saving. An in-flight profile save still says "Still saving your profile. It stays here until that finishes."

## How to run

GitHub Actions on this branch runs the web unit tests and browsers, and the API workflow runs the connected and production browsers, including both new suites. Nothing was run on the laptop.

## Tests

- `web/src/http.test.ts` — share order, inlined marks, source note, and no `<img>` in the share menu.
- `web/browser/panel-interaction.spec.ts` — scrolled collapse keeps Show results, Share and Back to results under the header while the detail body scrolls; pending Close and skeleton; share rows each have a mark and sit inside the viewport.
- `web/browser/profile-view.spec.ts` — desktop job, then Profile, Escape, focus, preserved job and scroll, in-place theme, dirty draft, save, and Open full page.
- `web/browser/resume.spec.ts` — a held resume read is not reported as a save.

## Actions

Not recorded yet. This section is updated after the push.

## Limitations

- The phone job sheet still marks the header inert and traps focus, so Profile cannot be opened on top of an open phone job by a normal click. The combined layer check is the desktop project. Profile opened from the jobs list is covered by the existing phone panel tests.
- Social marks are the CC0 Simple Icons glyphs, not files taken from each company's brand-kit download. The source note is in the page, `docs/BRAND.md` and `docs/UX-SPEC.md`.
- The commit stays on `task/04f-combined-job-profile`. There is no production merge or deployment. A visual walkthrough by the owner is still separate from this CI evidence.
