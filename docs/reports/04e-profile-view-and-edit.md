# 04e — profile view and edit

## Progress

2026-12-02: audit follow-up is done on `task/04e-profile-view-and-edit` at
`429cb60d5a0ad7c62d4467728d4006844eb81497`. Web, API and crawler CI passed, including the production
browser step. The parent audit of tip `1601bea` asked for a tighter saved page, a first-screen panel
editor, and protection for a save that is already in flight. Production viewport shots were inspected
for page and panel, dark and light, at 360 and 1280. No local build, test, production access, merge
or deployment.

## Changes

Website and docs only. No API, schema, dependency, storage, Worker binding or workflow body-cap change.
`.github/workflows/api.yml` only adds the new browser file to the existing production Playwright command
and the new PNG glob to the existing release-review artifact.

- **Saved view.** `/profile` paints an identity header and "Loading your profile…" before any request.
  The client then loads `/api/auth/me` and `/api/profile` only. The finished view is a column at most
  920 px wide. The identity is compact (name up to 34 px). It shows the headline, or "Add a headline
  that describes what you do." A name-and-email account gets one card, "Nothing else is saved yet",
  with **Add the missing sections**. A partly filled profile draws only the sections that have content.
  From 860 px, summary, education, experience and projects sit in a left column and skills, achievements
  and the other filled sections sit on the right. One further card, "Some sections are still empty",
  names whatever is missing and offers **Add the empty sections**. The profile stays private, so the
  empty headline does not mention employers.
- **Direct editor.** `/profile?edit=1` is the previous editor. Onboarding **Build profile** and account
  **Edit profile** use it. Save from that URL stays in the editor, so the existing resume and profile
  tests keep their flow. Any other `/profile` query is a 303 before the session gate; a single `edit=1`
  among other parameters becomes `/profile?edit=1`, and everything else becomes `/profile`.
- **Jobs panel.** Signed-in Jobs shows **Profile** with `href="/profile"`. An ordinary primary click opens
  the same view in `#profile-panel` with Close, Edit profile and Open full page. Modified clicks still
  navigate. The panel is a 440 px side panel under the header, and fills the screen at 720 px and below.
  The page behind it does not scroll while the panel is open.
  Close and Escape restore focus and the jobs scroll position. The jobs URL and list are left alone.
  Opening it again reuses one panel and one listener set.
- **Shared editing.** The full page keeps the rail, resume upload and live preview. The panel hides the
  preview. Its section list is one scrolling row, and completion plus resume upload sit in a closed
  **Resume and progress** disclosure, so the fields start on the first screen. **Save profile** and
  **Cancel** stay pinned to the bottom of the panel. Save from the view or the panel returns to the
  saved view. Cancel discards, and asks first when the draft is dirty, then focuses **Edit profile**
  (the toolbar button in the panel, `#profile-edit` on the page). Close, Escape, Open full page, other
  links and leaving `?edit=1` use that same confirm. If a save is already in flight, those actions do
  not confirm, do not close and do not navigate. The status stays "Saving…" and the action line says
  "Still saving your profile. It stays here until that finishes." The request is left to finish, and a
  successful save still opens the saved view. Escape leaves an open review dialog to the dialog. The
  panel's accessible name is "Your profile" from the moment it opens, including while the profile
  request is still running, and becomes the person's name once that view is drawn. Catalog and resume
  copies load when editing starts; the saved view does not wait for them. "Loading the editor…" shows
  immediately.
- **Private data.** Responses stay `private, no-store`. Draft, copies, catalog and CSRF stay in memory.
  pagehide, a session end, a changed session and a sign-out in another tab clear them. The panel then
  says "Sign in to open your profile".
- **Docs.** SPEC PR-6, UX-SPEC §3a (editor at `?edit=1`) and §3b (view and panel), BRAND §4, TRACEABILITY 04e.

## How to run

Tests run in GitHub Actions (D-018). This laptop only edits, commits and pushes.

```bash
git push -u origin task/04e-profile-view-and-edit
gh run list --branch task/04e-profile-view-and-edit --limit 10
```

The new browser file is `web/browser/profile-view.spec.ts`. It skips unless `NAUKRI247_ACCOUNT_CI=1`.
The production step already sets that and now includes this file. Screenshots are named `profile-view-*.png`
under `web/test-results/production-connected/` and are copied into `naukri247-release-review-<sha>`.

## Validation

Local commands were git, `gh`, and file edits only. Tests ran in GitHub Actions.

Polish `429cb60d5a0ad7c62d4467728d4006844eb81497` passed:
- [web CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46787447746): pass
- [API CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46787447661): pass. Connected and production account browsers both passed, including `profile-view.spec.ts` at 360 and 1280. The delayed-save test holds the PUT, then uses keyboard Cancel, a pointer Close, Escape and a pointer Open full page. None of them opens a confirm or leaves the jobs URL, and the saved headline appears after the response.
- [crawler CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46787447870): pass

`9c4ddae` failed the connected browser step: the page assertion matched the footer disclaimer’s “employers”, and the desktop panel test hit its 180s timeout after the editing shot. `53b96a2` fixed the assertion and locked background scroll; the desktop panel test then passed and the mobile one timed out at the same shot. `429cb60` answers the confirm as soon as it opens. That run is the one reviewed below.

Earlier implementation `29cc3f1bfce18681cf9cbe4f4a9700f4bc154425` passed:
- [web CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46777251321): pass
- [API CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46777251403): pass
- [crawler CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46777251398): pass

Reviewed capture commit `0d4e4266b23f619f0c0f6553823c45bb0b1568a9`:
- [web CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46775116914): pass
- [API CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46775116919): pass (12m7s, including the production browser step)
- [crawler CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46775116952): pass

`web/browser/profile-view.spec.ts` ran at 360 and 1280 in the connected and production browser steps.
Existing resume and profile specs still run, pointed at `/profile?edit=1` where they expect the editor.
Production PNGs are in `naukri247-release-review-0d4e4266b23f619f0c0f6553823c45bb0b1568a9`.

Screenshot review of production captures from `429cb60` (`naukri247-release-review-429cb60d5a0ad7c62d4467728d4006844eb81497`), viewport shots at 360 and 1280, dark and light:
- The saved page is a centered column. The name is a compact header with an orange **Edit profile** beside it. Populated sections are cards. From 1280 px, summary, education, experience and projects form the left column and skills, achievements and work preferences sit on the right. One dashed card at the bottom says "Some sections are still empty" and lists Certifications, Publications, Availability, with **Add the empty sections**. Empty accounts show one card, "Nothing else is saved yet", and "Add a headline that describes what you do." There is no stack of empty section cards.
- The same empty treatment is the whole phone page and the whole phone panel. The panel name is smaller than the page name. The headline does not say an employer can see the profile. The contact line wraps on spaces inside the narrow panel.
- The desktop panel is a right-hand column over the jobs list. Close, the orange **Edit profile** and Open full page are the top bar. The light populated shot shows the identity, summary, education and the start of experience. The dark populated shot was taken after Shift+Tab wrapped to the last control, so it shows skills, achievements, preferences and the empty card.
- The narrow and desktop editors show Basics & summary, Full name, Headline, city, email and phone on the first screen. **Resume and progress** is a single closed row. **Save profile** and **Cancel** sit on the bottom edge; Save is the orange button and both labels stay on one line. The jobs search is still "paypal" behind the desktop panel.
- Loading still paints "Your profile" and "Loading your profile…" before the data arrives. No horizontal overflow was reported (`scrollWidth` stayed within the viewport).

Screenshot review of the earlier set from `0d4e426` (before this polish):
- The saved page leads with the name, an orange **Edit profile**, and separate section cards. The empty
  account explains what is missing and still lists every section as "Nothing here yet." That repetition
  is what this commit removes.
- Loading paints "Your profile" and "Loading your profile…" with skeleton bars before the data arrives.
  The panel shows the same line, with Edit present and not yet active.
- The phone panel fills the screen. The desktop panel is a right-hand column under the header and leaves
  the jobs list in place. Close, Edit profile and Open full page read as the panel controls. Edit is the
  orange one.
- Editing keeps one section in view, with Save profile and Cancel together. On a 360px editor, Save profile
  wrapped inside its button because three actions shared one row. `29cc3f1` keeps that label on one line.
  The section chips scroll sideways; the last chip is clipped until scrolled, which is the existing
  narrow editor behaviour.
- A keyboard move inside the open panel drew the orange focus ring on the focused link. No horizontal
  overflow was reported by the checks (`scrollWidth` stayed within the viewport).
- The contact line wraps at spaces. Long fixture emails break across lines inside the identity card.

## Open

- Theme is still a full navigation. Panel captures close, switch theme, and open again. In-place theme
  belongs to the other session.
