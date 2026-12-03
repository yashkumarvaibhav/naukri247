# 04f — Jobs and Profile together

Branch `task/04f-combined-job-profile`. 2026-12-02. CI only; nothing built or tested on the laptop; no production merge, deploy, or production access.

## Progress

- [x] Merge Jobs `a5100d09294a5e4cd17a875922f9a42e6efb6970` and Profile `56e0ab99edfd7ca8bc4b85603dd17187eaf3dfff` with both commits as parents
- [x] Production Playwright runs `panel-interaction.spec.ts` and `profile-view.spec.ts`; release-review stays on the small png globs
- [x] Scrolled collapsed desktop toolbar stays under the header, and the long PayPal detail still scrolls
- [x] Pending detail, including the phone sheet, shows Close and a compact skeleton
- [x] Quieter share rows, Copy link first, utility icons, inlined social marks, menu fits a phone
- [x] Desktop job-then-Profile flow: topmost Escape and focus, job state, in-place theme, save, navigation
- [x] Resume reading is not described as a save
- [x] Actions evidence recorded below. `e331839d42e484fa478f84b66c37135716eb7c25` is green on web, crawler and api. Production viewport pngs were inspected from the release-review artifact.
- [x] Wide saved profile stacks share a top edge. Phone and panel keep document order. The empty card stays full width. `c80e9deaa679f2a4800d40a780e62dae03388232` is green on web, crawler and api.
- [x] Panel sign-out timeout is diagnosed and bounded. Exact-head Actions for `50ede6d1623d7cf9f1c88134e7bd3c9097c35f8a` passed on web, crawler and api.

## What changed

The merge commit `111ab38` has both reviewed heads as parents. The only textual conflict was the production Playwright list in `.github/workflows/api.yml`. The resolved step runs the résumé, account, profile, profile-view, private jobs, live jobs, panel-interaction, shared preview, origin alias, preview, privacy and theme suites. The release-review artifact still uploads the named png globs, including `profile-view-*.png` and `panel-*.png`, not the whole browser output.

A collapsed desktop detail is `position: fixed` just below the measured site header, so Show results, Share and Back to results stay on screen after a scrolled Hide results click. Show results restores the list scroll that was stored before the collapse. The description keeps scrolling in `.job-panel-scroll` and the toolbar does not move with it.

While a job fragment is in flight, the panel shows **Close** and four skeleton bars as well as "Loading this job". Close uses the existing results return.

Share rows are quiet 36px rows with an icon and a label, not outlined buttons. Copy link stays first, then Phone share sheet when the browser has it, then WhatsApp, LinkedIn, X, Facebook, Telegram and Email. Copy, Email and the device sheet use original utility icons. The five social marks are the Simple Icons glyphs (CC0-1.0, https://github.com/simple-icons/simple-icons), inlined in the page with that source note. The page does not request those images from another host. The menu's max height follows the viewport so the rows fit a 360×900 phone. Compact Apply, canonical links, open-in-new-tab, auth gates, provenance and the saved fallback are unchanged.

On a wide page, Profile opened from an already selected job is the higher layer (`z-index` 40). Escape closes that dialog, focus returns to Profile, and the job id, selected card and both scroll positions remain. Theme still changes on the current page, including over an unsaved headline. Save returns to the saved view without leaving the job URL. Open full page goes to `/profile`.

If a resume upload is still being read, Close, Cancel and navigation stay put and say "Still reading your resume. It stays here until that finishes." They do not say the profile is saving. An in-flight profile save still says "Still saving your profile. It stays here until that finishes."

On a wide saved page, summary, education, experience and projects are one stack, and skills, achievements, certifications, publications, availability and preferences are another. Both stacks are placed on the first grid row, so a tall narrative card no longer pushes the supporting column down. Below 860 px, and inside the Jobs panel, the stacks stay in that same order in one column. The empty-sections card still spans the full width underneath. The populated-page screenshots are unchanged in name.

## How to run

GitHub Actions on this branch runs the web unit tests and browsers, and the API workflow runs the connected and production browsers, including both new suites. Nothing was run on the laptop.

## Tests

- `web/src/http.test.ts` — share order, inlined marks, source note, and no `<img>` in the share menu.
- `web/browser/panel-interaction.spec.ts` — scrolled collapse keeps Show results, Share and Back to results under the header while the detail body scrolls; pending Close and skeleton; share rows each have a mark and sit inside the viewport.
- `web/browser/profile-view.spec.ts` — desktop job, then Profile, Escape, focus, preserved job and scroll, in-place theme, dirty draft, save, and Open full page. Populated saved view checks the first narrative and supporting rectangles, and the full-width empty card.
- `web/browser/resume.spec.ts` — a held resume read is not reported as a save.

## Actions

The green code is `e331839d42e484fa478f84b66c37135716eb7c25` on `task/04f-combined-job-profile`. This report records those runs. Nothing was merged or deployed.

| Workflow | Run | Result |
|---|---|---|
| web | https://github.com/yashkumarvaibhav/naukri247/actions/runs/46796427354 | success |
| crawler | https://github.com/yashkumarvaibhav/naukri247/actions/runs/46796427339 | success |
| api | https://github.com/yashkumarvaibhav/naukri247/actions/runs/46796427406 | success |

The API job's connected browser step passed, so the production Playwright step ran. It includes `panel-interaction.spec.ts` and `profile-view.spec.ts`. The jobs-down and stopped-API steps also passed. The run's only annotations are the existing Node.js 20 and setup-java v4 deprecation notices.

Earlier pushes on this branch did not reach production screenshots. API `46791154691` (`8e1198d`) and API `46793397072` (`c1ffd0e`) both stopped in the connected browsers. On `c1ffd0e` the collapse check was still opening the short first card, the phone profile editor waited on smooth `scrollIntoView`, and the combined flow rejected `/jobs/9015?from=%2Fjobs`. Web and crawler had already passed those commits.

`naukri247-release-review-e331839d42e484fa478f84b66c37135716eb7c25` is the production viewport set. From `production-connected`:

- `panel-collapsed-dark-desktop-1280.png` and `panel-collapsed-light-desktop-1280.png`: after a scrolled Hide results on the long PayPal job, Show results, Share, open-in-new-tab and Back to results sit under the sticky header. The body is scrolled into paragraphs 372–387, with the company-site note at the end. Compact Apply stays on the title row. Both themes use the existing naukri24x7 surfaces.
- `panel-pending-mobile-360.png` and `panel-pending-desktop-1280.png`: Close is on the bar, the status says "Loading this job", and four skeleton bars sit under it. The phone sheet is the full viewport. The desktop pending card stays beside the list.
- `panel-share-dark-mobile-360.png` and `panel-share-light-mobile-360.png`: all eight rows fit on the 360×900 sheet. Copy link is first, then Phone share sheet, then WhatsApp, LinkedIn, X, Facebook, Telegram and Email. Social rows use the recognizable brand marks; Copy, the device sheet and Email use the utility icons. The rows are quiet, without heavy button borders.
- `panel-share-dark-desktop-1280.png`: the same menu opens over the detail. Apply remains the compact orange control.
- `profile-view-job-open-profile-desktop-1280.png`: Profile is the right-hand layer over the jobs list, showing Close, Edit profile, Open full page and "Loading your profile…". The shot is taken while that read is held, so the saved profile and the job title are not in this frame. The same test then checks Escape, focus return, the job id, both scroll positions, in-place theme, the dirty headline, save, and Open full page.
- `profile-view-panel-editing-light-mobile-360.png`: the phone editor keeps Full name, Headline and Current city on screen, with Save profile and Cancel visible.

### Saved-profile stacks

The stack change is `c80e9deaa679f2a4800d40a780e62dae03388232`. This report records that run. Nothing was merged or deployed.

| Workflow | Run | Result |
|---|---|---|
| web | https://github.com/yashkumarvaibhav/naukri247/actions/runs/46799561557 | success |
| crawler | https://github.com/yashkumarvaibhav/naukri247/actions/runs/46799561377 | success |
| api | https://github.com/yashkumarvaibhav/naukri247/actions/runs/46799561362 | success |

Connected browsers passed, so the production step ran and kept the same screenshot names. From `naukri247-release-review-c80e9deaa679f2a4800d40a780e62dae03388232`:

- `profile-view-page-populated-light-desktop-1280.png`: Summary and Skills start on the same top edge. Education, Experience and Projects continue down the left stack. Achievements and Work preferences continue down the right stack. "Some sections are still empty" spans the full width under both.
- `profile-view-page-populated-light-mobile-360.png`: the same sections stay in one column, narrative first, then Skills, Achievements and Work preferences, then the empty card. The dark captures of the same names are in the artifact.

The rectangle check in `profile-view.spec.ts` passed on both projects in the connected and production suites. The API annotations are the existing Node.js 20 and setup-java v4 notices.

### Panel timeout after the editing capture

`c80e9de` passed its API run twice. Two later production runs of the same panel test then used the whole 180s and printed only `Test timeout of 180000ms exceeded`, with no action call log. API `46801662435` is the docs tip `74c0b27` (same browser code as `c80e9de`) and failed the desktop project. API `46796427406` attempt 1, on `e331839`, passed; attempt 2 failed the mobile project. Both attached shots through `panel-editing-light`. The production file list, the 180s test timeout, and the retry count were left as they were.

The timeout snapshots are the jobs page still filtered to paypal, with the signed-in header, and the profile dialog already replaced by "Sign in to open your profile" / "Your session has ended or this account is unavailable." Focus sits on the document root. That panel body is what `ended()` writes when the accounts page posts `BroadcastChannel("naukri247-account")`, which the "Sign out this session" handler does immediately before `location.assign("/signin")`. The desktop snapshot is `46801662435` `error-context.md`. The mobile snapshot from `46796427406` attempt 2 is the same dialog. `revealInPanel` and the Close / Open full page / Cancel confirms had already run; the editor in `panel-editing-light` is still the normal Basics form. The waiter was the sign-out click. Its action timeout is the Playwright default of 0, and a click waits for a navigation that starts during it. The jobs panel had already updated, and the click never returned before the test clock ran out.

The profile-view helpers now name that sequence. A held profile or catalog request is released in `finally` and then falls through, so a failed assertion cannot leave the route parked for the rest of the test. `revealInPanel` fails within 15s with the field name if the input is gone. `answerConfirm` accepts or dismisses inside the dialog event and reports the page URL if the dialog does not open; it no longer swallows that timeout. The sign-out is still a pointer click. The click does not wait for the next document's load. The test waits until the accounts URL commits to `/signin`, then until the Sign in heading is visible, and still requires the jobs panel to show the signed-out copy. Close, Cancel, Escape, Enter and Open full page stay pointer or keyboard actions. Keyboard and page close do not accept an action timeout, so those calls are raced against a 15s timer that names the key or the close. Nothing was retried, skipped, or given a longer test timeout. The screenshots and the layout are unchanged. The product already showed the signed-out panel in both failure snapshots, so the sign-out screen was not changed.

The tested head is `50ede6d1623d7cf9f1c88134e7bd3c9097c35f8a`. `cbbef8e` pushed the same browser bounds but failed web typecheck because `keyboard.press` and `page.close` do not take `timeout` (web run `46806658354`). That commit is not the result below.

| Workflow | Run | Result |
|---|---|---|
| web | https://github.com/yashkumarvaibhav/naukri247/actions/runs/46806847383 | success |
| crawler | https://github.com/yashkumarvaibhav/naukri247/actions/runs/46806847459 | success |
| api | https://github.com/yashkumarvaibhav/naukri247/actions/runs/46806847368 | success |

On that API run the connected browser step and the production step both passed, so the jobs-down step ran as well. The production command is still the full file list, including `profile-view.spec.ts` and `panel-interaction.spec.ts`, with retries left at 0 and the 180s panel test timeout left as it was. Nothing was merged or deployed.

## Limitations

- The phone job sheet still marks the header inert and traps focus, so Profile cannot be opened on top of an open phone job by a normal click. The combined layer check is the desktop project. Profile opened from the jobs list is covered by the existing phone panel tests.
- Social marks are the CC0 Simple Icons glyphs, not files taken from each company's brand-kit download. The source note is in the page, `docs/BRAND.md` and `docs/UX-SPEC.md`.
- The commit stays on `task/04f-combined-job-profile`. There is no production merge or deployment. A visual walkthrough by the owner is still separate from this CI evidence.
