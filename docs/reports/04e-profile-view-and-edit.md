# 04e — profile view and edit

## Progress

2026-12-02: done. `29cc3f1` passed web, API and crawler CI. Production captures reviewed from `0d4e426`;
this commit only keeps the narrow Save label on one line and dims the disabled panel Edit button.
No local build, test, production access, merge or deployment.

## Changes

Website and docs only. No API, schema, dependency, storage, Worker binding or workflow body-cap change.
`.github/workflows/api.yml` only adds the new browser file to the existing production Playwright command
and the new PNG glob to the existing release-review artifact.

- **Saved view.** `/profile` paints an identity header and "Loading your profile…" before any request.
  The client then loads `/api/auth/me` and `/api/profile` only. The result is the name, headline (or a
  prompt to add one), contact line, labelled links, primary **Edit profile**, save state, completion and
  the existing sections. A name-and-email account says nothing else is saved yet. Empty sections say
  "Nothing here yet."
- **Direct editor.** `/profile?edit=1` is the previous editor. Onboarding **Build profile** and account
  **Edit profile** use it. Save from that URL stays in the editor, so the existing resume and profile
  tests keep their flow. Any other `/profile` query is a 303 before the session gate; a single `edit=1`
  among other parameters becomes `/profile?edit=1`, and everything else becomes `/profile`.
- **Jobs panel.** Signed-in Jobs shows **Profile** with `href="/profile"`. An ordinary primary click opens
  the same view in `#profile-panel` with Close, Edit profile and Open full page. Modified clicks still
  navigate. The panel is a 440 px side panel under the header, and fills the screen at 720 px and below.
  Close and Escape restore focus and the jobs scroll position. The jobs URL and list are left alone.
  Opening it again reuses one panel and one listener set.
- **Shared editing.** The panel hides the live preview and uses one column, so one section is in focus.
  Save from the view or the panel returns to the saved view. Cancel discards, and asks first when the
  draft is dirty. Close, Escape, Open full page, other links and leaving `?edit=1` use that same confirm.
  Escape leaves an open review dialog to the dialog. Catalog and resume copies load when editing starts;
  the saved view does not wait for them. "Loading the editor…" shows immediately.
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

Implementation `29cc3f1bfce18681cf9cbe4f4a9700f4bc154425` passed:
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

Screenshot review of that set:
- The saved page leads with the name, an orange **Edit profile**, and separate section cards. The empty
  account explains what is missing and still lists every section as "Nothing here yet."
- Loading paints "Your profile" and "Loading your profile…" with skeleton bars before the data arrives.
  The panel shows the same line, with Edit present and not yet active.
- The phone panel fills the screen. The desktop panel is a right-hand column under the header and leaves
  the jobs list in place. Close, Edit profile and Open full page read as the panel controls. Edit is the
  orange one.
- Editing keeps one section in view, with Save profile and Cancel together. On a 360px editor, Save profile
  wrapped inside its button because three actions shared one row. This commit lets that label stay on one
  line. The section chips scroll sideways; the last chip is clipped until scrolled, which is the existing
  narrow editor behaviour.
- A keyboard move inside the open panel drew the orange focus ring on the focused link. No horizontal
  overflow was reported by the checks (`scrollWidth` stayed within the viewport).
- The contact line wraps at spaces. Long fixture emails break across lines inside the identity card.

## Open

- Theme is still a full navigation. Panel captures close, switch theme, and open again. In-place theme
  belongs to the other session.
- The action-row change in this commit is not in the reviewed PNG set. The rest of the layout is.
