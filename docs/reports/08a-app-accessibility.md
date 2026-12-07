# 08a — Signed-in Jobs, Profile and Tracker accessibility

2026-12-07. Branch `task/08a-app-accessibility`, from main `9181a832d782de4b66085eb99b1359ece9425655`.

## Progress

- Re-audit code SHA `ef9d7f3283d44bc2154099b9134eab68176b2251`. Tracker status messages must be visible and keep their role and text checks. Focused For you **Locations** must have an outline style other than `none` and a width above zero.
- [API run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47754634231) passed on that SHA, including the production tracker step and the dev and production connected Playwright suites.
- [Web run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47754634051) passed on that SHA. That workflow does not sign in, so the connected checks run in the API workflow.
- Earlier evidence commit `bcc3e5cdb36298a7073de1d7de2960b719965ae6`: [API](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47749877128) and [web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47749877144) passed before this tightening.
- The first API attempt on `455d221` failed in the production tracker step because Playwright does not treat the status sentence as the role's accessible name. [Failed run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47748858208). Twelve other tracker cases passed there, including the new keyboard, focus-ring, Escape and reduced-motion checks. `bcc3e5c` reads the status element directly. No product behavior was changed.

## Result

Jobs, Profile and Tracker already had connected coverage for keyboard use, focus return, labels, status text, reduced motion and horizontal fit. This pass added assertions only where that coverage missed one of those checks. Home and the dashboard were left alone. The site behavior is unchanged; four observations are listed below for a later review.

The synthetic account is the isolated CI account (`NAUKRI247_ACCOUNT_CI=1`) used by the existing connected suites. Viewports are the existing projects: 360×900 and 1280×900. Tracker screenshots in that step use 360 and 1440. Chromium only.

## Coverage

| Check | Jobs | Profile | Tracker |
|---|---|---|---|
| Keyboard | Divider arrows, mobile Tab trap, j/k, Share Enter, filter and search keys, card Tab (`live-jobs`, `panel-interaction`, `workspace`, `for-you`, `polish`, `fresher-filter`) | Enter and Shift+Tab in the jobs panel; section dialog opens on the Company field | Date edit opens with Enter. Shift+Tab stays inside the open tracker and Tab returns to Close, at 360 and 1280 |
| Visible focus | Card outline is 2px solid (`polish`). Focused For you **Locations** has an outline style other than `none` and a width above zero | **Profile** shows a 2px outline after keyboard Escape. **Edit profile** shows a 2px outline after the section dialog closes | Close shows a 2px outline after Tab. **Tracker** in the header shows a 2px outline after Escape |
| Labels and dialogs | Open job dialog name is the heading. Share, Apply, job actions and For you dialogs keep their existing names | Panel name, section dialog names, and the review dialog name **Latest saved profile** | Dialog name **Application tracker**, form name **Edit application**, labelled fields and timeline |
| Escape and focus return | Job close, Share, account menu and For you reset already return focus | Panel Escape returns to **Profile**. Section Escape returns to **Edit profile** | Escape closes the tracker and returns to **Tracker** |
| Status | Share `#share-status` is `role="status"`. For you save feedback is `role="status"` with **Default search saved.** Job actions show a visible `role="status"` reading **Saved in your tracker.** | Loading copy sits on `#profile-save-state` with `role="status"` | **Changes saved.** is visible on `.tracker-feedback` with `role="status"` |
| Reduced motion | Card hover and press drop to a 0s transition (`polish`, desktop). The waiting mark is the same rule already checked on Profile | Slow Profile mark is static: animation `none`, stroke `none` (`waiting.spec.ts`) | With reduced motion, Close has transition `0s` and animation `none` at 360 and 1280 |
| Overflow | Existing fit checks at 360 and 1280, plus wider polish and walkthrough widths | Existing panel, page and dialog fit checks at 360 and desktop | Existing tracker capture rejects horizontal overflow at 360 and 1440 in both themes |

Suites that carry this evidence: `live-jobs.spec.ts`, `panel-interaction.spec.ts`, `workspace.spec.ts`, `for-you.spec.ts`, `polish.spec.ts`, `fresher-filter.spec.ts`, `job-facts.spec.ts`, `owner-walkthrough.spec.ts`, `waiting.spec.ts`, `profile.spec.ts`, `profile-view.spec.ts`, `tracker.spec.ts`. `theme-palette.spec.ts` still measures focus-outline contrast for jobs, the job panel and profile. That measurement was not repeated as a new audit.

New assertions, by file:

- `workspace.spec.ts` — job dialog name; Add experience focuses Company; Escape returns to **Edit profile** with a 2px outline.
- `profile-view.spec.ts` — loading status role; **Profile** outline after Escape.
- `profile.spec.ts` — review dialog name **Latest saved profile**.
- `live-jobs.spec.ts` — share status role.
- `for-you.spec.ts` — focused **Locations** outline style and positive width after Tab; default-search status role.
- `tracker.spec.ts` — visible job-action and editor status messages, with role and text; tracker keyboard move, Close outline, reduced motion, and the header outline after Escape.

## Separate review

These are observations. This branch does not change them.

1. Opening a job on a wide layout focuses the title. `.job-heading h1:focus` removes that outline. The panel ring is drawn when `#job-panel` itself is the focused element, which is what the phone sheet does. A keyboard user can land on the title without the accent ring.
2. The shared accent ring lists links, buttons, summaries and inputs. `select` and `textarea` pick it up inside `.profile-app`, which covers the profile editor and the tracker. For you **Posted within** and **Locations** are outside that list. The check now requires the focused **Locations** control to have an outline style other than `none` and a width above zero. It does not require the accent color.
3. Escape from **Add experience** focuses **Edit profile**. `cancelEdit` does that after the saved view is rebuilt, so the button that opened the section is gone. That matches the panel's existing return target.
4. Playwright could not find **Saved in your tracker.** or **Changes saved.** by the status role's accessible name. Both sentences are the text of a `role="status"` element. A live region can still announce that text. An explicit name, if wanted, is a later change.

## Outside this pass

Home, the landing specs, and the dashboard branch were not edited. This repo has no dashboard page on this branch. Account settings, coverage and the public crawler page ran inside the same API workflow and are not part of the Jobs, Profile and Tracker claim.

This is Chromium at two CSS widths. It is not a full WCAG 2.2 AA audit, a screen-reader pass, or a physical-phone check. Phone LCP stays out of WE-2's evidence here.

## Actions

Re-audit this code SHA: `ef9d7f3283d44bc2154099b9134eab68176b2251`

- API, success: https://github.com/yashkumarvaibhav/naukri247/actions/runs/47754634231
- Web, success: https://github.com/yashkumarvaibhav/naukri247/actions/runs/47754634051
- Previous passing evidence `bcc3e5c`: [API](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47749877128), [web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47749877144)
- Earlier API failure on `455d221`: https://github.com/yashkumarvaibhav/naukri247/actions/runs/47748858208
- Web on that same commit, success: https://github.com/yashkumarvaibhav/naukri247/actions/runs/47748858263

Signed-in artifacts from the passing API run, named with that SHA:

- `naukri247-accounts-browser-ef9d7f3283d44bc2154099b9134eab68176b2251` — connected and production Playwright reports
- `naukri247-tracker-ef9d7f3283d44bc2154099b9134eab68176b2251`
- `naukri247-for-you-ef9d7f3283d44bc2154099b9134eab68176b2251`
- `naukri247-polish-ef9d7f3283d44bc2154099b9134eab68176b2251`
- `naukri247-job-facts-ef9d7f3283d44bc2154099b9134eab68176b2251`
- `naukri247-owner-walkthrough-ef9d7f3283d44bc2154099b9134eab68176b2251`
- `naukri247-search-preferences-ef9d7f3283d44bc2154099b9134eab68176b2251`
- `naukri247-fresher-filter-ef9d7f3283d44bc2154099b9134eab68176b2251`

Commands ran in GitHub Actions only. The API workflow builds the isolated API and synthetic fixtures, then runs the connected Playwright suites against the dev Worker and the production Worker.
