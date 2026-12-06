# 22d — Scroll-led homepage redesign

## Nisa-reference follow-up

The visual review in the [22d audit](../../../audits/22d-landing-scroll-redesign.md) identified that the
hero illustration left before Collect. This revision starts from `7862823` and uses the continuity
described in the [owner's motion reference](../../../research/design/2026-12-06-nisa-reference/README.md).

One authored sample listing persists from the opening. At Collect two source sheets spread out and show
that they carry the same firmware role. They fold into one sheet at Merge duplicates. At Match, that sheet
rises above other results and shows an example rank and a C++ skill reason. The controls and normal scroll
both drive the same progress value. On the phone the actions come first, the illustration briefly holds
below the navigation as the story advances, and the copy stays in normal document flow. Reduced-motion,
short and no-JavaScript visits retain the opening illustration and the complete written sequence.

The follow-up comparison captures the built Workers at the same 1280 × 900 and 360 × 900 sizes, with
the same fixture and Playwright input routines. The baseline is the previous 22d branch tip, `7862823`.
The existing GitHub Actions workflow also packages the rendered candidate as an interactive offline
preview in both themes. Extract the candidate artifact and open `branch-preview/home-dark.html` or
`branch-preview/home-light.html`. This copy uses fixture statistics. Account, Coverage and policy links
lead to the live site.

- **Candidate `817e90c62d9fe6363884fe52a4803a5e8863927f`.** The desktop recording scrolls through the
  opening, Collect, Merge duplicates, Match, the supporting scenes and the footer. It reverses, jumps
  to Match with the phase control, returns to Collect and then returns to the hero. The mobile recording
  shows the same story and return with touch input. [Candidate preview and paired captures](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47626245378/artifacts/15977766326)
- **Baseline `7862823`.** Same dimensions, both themes and both recordings. Its hero diagram scrolls
  away and collection gets its own artwork. [Baseline recordings and captures](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47626245378/artifacts/15977243253)
- **Exact web checks passed.** 121 unit tests, typecheck, private-output checks, 36 browser checks,
  four production fallback checks and the mobile paint sample. The Home tests verify the same listing
  element persists, the sources fade on merge, the match reason appears, reverse scroll returns to
  the source state, desktop controls work by mouse and keyboard, and static visits keep all of the prose.
  [Web run 47626245423](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47626245423)
- **Exact walkthrough passed.** The built Worker media confirms visible source copies at Collect,
  zero copy opacity at Merge, and full reason opacity at Match on both sizes. In the desktop recording
  the control restores Collect at 1.004 progress. Review at native size confirmed both source labels
  fit in the final desktop Collect pose. The browser check also measures both labels against the stage boundary. [Walkthrough run 47626245378](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47626245378)
- **Exact connected API checks passed.** 176 API tests, 200 connected browser tests,
  186 production-build connected browser tests, plus the tracker and outage checks.
  [API run 47626245471](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47626245471)

Five cold loopback Chromium navigations at 360 × 800 and 4× CPU slowdown measured LCP at 624–640 ms,
with a median of **628 ms**. Decoded HTML was 100,956 bytes, compared with 93,543 bytes for the prior
22d candidate. The loopback samples use the empty-catalog fallback.
[Performance artifact](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47626245423/artifacts/15977593100)


The final candidate is available on the task branch for owner visual approval. The evidence commit
changes this report only. The work stopped at the branch preview.

## Initial 22d progress

- Branch `task/22d-landing-scroll-redesign` starts at Release I `948fe42` on 2026-12-06.
- Recorded Release G `a049415` and Release I `948fe42` before the redesign, in the built Workers with the same
  fixture setup, Chromium, and 1280 × 900 and 360 × 900 viewports. [Baseline run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47619551102)
- Candidate code `87c3d23162c734d5d480fa172e084449480439b2` is ready for the review handoff below.
  The comparison recordings and portable preview were built from this revision.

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
  view and the cards stay readable in normal document flow. At 360 px the catalog totals fit beside each other
  and the primary actions precede the diagram. Reduced motion and script-disabled sessions
  keep every card and diagram in place in the initial HTML.
- Home continues to use the existing aggregate catalog path and published coverage scope. Sign-in, sign-up,
  Coverage, signed-in routing and the signed-out disclosure rules use their existing routes.

## Review and verification

The recording workflow runs the actual built Worker over loopback. It uses the saved fixture and no
production API. The candidate artifact includes an offline Home preview that uses the same rendered
markup, fonts, styles and motion. Extract the artifact and open `branch-preview/home-dark.html` or
`branch-preview/home-light.html`. Account, Coverage and policy links in those files lead to the live site.
The Actions browser checks exercise those routes on the Worker.

Run only in GitHub Actions. For each revision, `landing-walkthrough.yml` installs the locked dependencies
with `npm ci --ignore-scripts` and Chromium with `npx playwright install --with-deps chromium`. It sets
`NAUKRI247_PUBLIC_ORIGIN="http://127.0.0.1:4173"` in the CI-only `.dev.vars`, prepares the fixture with
`npm run prepare:fixture`, and builds with `npm run build`. It copies in the shared capture spec, sets
`NAUKRI247_WORKER_BUILD=production` and the per-revision `NAUKRI247_LANDING_WALKTHROUGH` label, then runs
`npm run test:browser -- browser/landing-walkthrough.spec.ts --output=test-results/landing-walkthrough`.
The regular Web job runs the unit tests, typecheck, build checks, browser suite, production fallback and
mobile LCP sample. The branch push also triggers the connected API checks.

The handoff is for independent review and the owner's visual approval.

## Review downloads

- **Candidate `87c3d23`** includes the two recordings, dark and light PNGs, and the interactive
  offline preview. The desktop recording scrolls to the footer, reverses to How it works,
  jumps to Match, returns to Collect, then returns to the hero. The video filenames end in
  `full-scroll-desktop-1280.webm` and `full-scroll-mobile-360.webm`.
  [Candidate recordings, captures and preview](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47621320660/artifacts/15976030993)
- **Release G `a049415`** uses the same recorded viewport sizes. The desktop recording includes the
  Crawl and No duplicates phase controls. Both mobile recordings use touch input and reach the footer.
  [Release G recordings and captures](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47621320660/artifacts/15976030973)
- **Release I `948fe42`** is the starting branch behavior.
  [Release I recordings and captures](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47621320660/artifacts/15975063943)

All three candidate desktop stages held
at 89 px during the sampled scroll. The same 370 px input moved the role and experience scenes from 0.029 to
0.616, and the collection scene from 0.022 to 0.484. Its second card reached full opacity. The Match control
revealed the third card and Collect reversed it at 0.025 progress. Mobile used the ordinary document scroll,
with artwork approaching full progress and cards at full opacity. The media was checked at the matching sizes
after capture.

## Exact candidate checks

- **Walkthrough, passed.** Three exact source revisions, six recordings, both themes and the offline preview
  phase and theme interaction. [Run 47621320660](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47621320660)
- **Web, passed.** 121 unit tests, typecheck, builds, private-output checks, 34 disconnected browser tests,
  four production fallback checks, mobile paint sample and release-gate probe. The focused Home checks
  include forward and reverse progress in all three scenes, a change in visible card opacity and art transform,
  mouse and keyboard phases, touch-width layout, reduced motion and no JavaScript.
  [Run 47621320638](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47621320638)
- **Connected API, attempt 1.** The 176 API tests, 14 production tracker tests, and every connected
  Home check passed. The full connected suite had 197 passes and one timeout in the existing standalone
  Jobs theme switch at `owner-walkthrough.spec.ts:179`. I restarted the workflow on the same SHA
  without changing Jobs. [Attempt 1](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47621320663/attempts/1)
- **Connected API, attempt 2 passed.** 176 API tests, 14 production tracker tests, 198 connected
  browser tests, 184 production-build connected browser tests, both private catalog outage checks
  and the stopped-API checks. The retry passed the standalone Jobs theme interaction.
  [Attempt 2](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47621320663/attempts/2)

The cold production Worker sample at 360 × 800, 4× CPU slowdown and 150 ms network latency measured
664–708 ms LCP over five navigations, with a median of **668 ms**. The baseline web run for the Release I
UI measured 612 ms. Decoded homepage HTML grew from 79,944 to 93,543 bytes. These measurements use
loopback and the empty catalog fallback. [Candidate performance](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47621320638/artifacts/15975343803)
[Baseline performance](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47619551123/artifacts/15975226534)

The initial connected run caught a scene typography regression. The final candidate restores the brand's
18 px card prose. [Initial connected run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47620357410)

The task branch carries the candidate and this evidence report. The evidence commit changes only this
report. Owner visual approval is pending.
