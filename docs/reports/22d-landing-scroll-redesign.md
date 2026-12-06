# 22d — Scroll-led homepage redesign

## Progress

- Branch `task/22d-landing-scroll-redesign` starts at Release I `948fe42` on 2026-12-06.
- Recorded Release G `a049415` and Release I `948fe42` before the redesign, in the built Workers with the same
  fixture setup, Chromium, and 1280 × 900 and 360 × 900 viewports. [Baseline run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47619551102)
- The candidate uses three progress-linked scenes and a separate touch layout. Actions verification and visual review are in progress.

## Baseline comparison

Release G pinned each stage at 88 px on desktop for a 900 px scroll interval. In the baseline recording,
the same 370 px wheel sweep took each scene from approximately 0.019 to 0.430 progress and the second card
from zero to 0.431 opacity. The stage stayed at 88 px. The rings rotated, the sheets and panels translated,
and the phase buttons moved the document to the corresponding part of the scene. The phone had stacked
cards, hidden art and visible controls that did not advance the scene. The recordings open on the homepage
content with Release G's first-visit intro already dismissed.

Release I restored the larger sections and artwork. Its desktop stages moved with the document throughout
the same sweep. Both cards stayed fully opaque, and the section artwork had the same transform before and
after the sweep. The only art transition was a one-time load accent.

## Candidate design

- The first-screen diagram shows career sites and hiring systems feeding a single index, then a ranked view
  with the employer apply link. Sign up, Sign in and aggregate totals sit alongside the diagram.
- The role-group rings show how the lists can overlap. The source sheets show where duplicates go and how
  the listing enters For you. The experience panels plot an example employer range and search range on one axis.
- On roomy desktops, all three sections pin and progress through card reveals, including the third Match
  card. Each phase button scrolls to its card. On narrow and short viewports, artwork responds as it enters
  view and the cards stay readable in normal document flow. Reduced motion and script-disabled sessions
  keep every card and diagram in place in the initial HTML.
- Home continues to use the existing aggregate catalog path and published coverage scope. Sign-in, sign-up,
  Coverage, signed-in routing and the signed-out disclosure rules use their existing routes.

## Review and verification

The recording workflow runs the actual built Worker over loopback. It uses the saved fixture and no
production API. The candidate artifact includes an offline Home preview that uses the same rendered
markup, fonts, styles and motion. Extract the artifact and open `branch-preview/home-dark.html` or
`branch-preview/home-light.html`. Account, Coverage and policy links in those files lead to the live site.
The Actions browser checks exercise those routes on the Worker.

Run only in GitHub Actions. The branch push runs `web (task)` and the comparison runs
`npm ci --ignore-scripts`, `npx playwright install --with-deps chromium`, `npm run prepare:fixture`,
`npm run build` and `npm run test:browser -- browser/landing-walkthrough.spec.ts --output=test-results/landing-walkthrough`
for each exact revision. The regular Web job runs the unit tests, typecheck, build checks, browser suite,
production fallback and mobile LCP sample. The branch push also triggers the connected API checks.

The handoff is for independent review and the owner's visual approval.
