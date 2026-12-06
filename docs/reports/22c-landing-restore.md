# 22c — Restore the public homepage scale

## Progress

- 2026-12-06. Started from Release H `c50e440` on `task/22c-landing-restore`.
- Restored the large desktop hero, the rings / sheets / panels illustrations, and the
  multi-section page. Accurate copy, direct Sign up and Sign in, live totals, Coverage,
  and the no-intro first render stay. Private Browse scoring and profile editing are untouched.
- The first web preview on `34a004e` passed. Its compact-page job failed before
  Playwright started because that checkout had no packaged fixture. The sheets
  illustration was also hidden behind the how-it-works cards.
- `74204ba` keeps that illustration above the cards and packages the fixture first.
  Web and API task workflows passed on that commit. Evidence is below.

## What changed

The public homepage again has the scale and structure of the Release G page at `a049415`:

- A large desktop hero, with the headline up to 72 px, direct Sign up and Sign in, live
  catalog totals, and three concept panels.
- Three sections with the original illustrations: rings for role groups, sheets for
  collect / merge / match, and panels for overlapping years. A closing band repeats the
  sign-up path.
- On a phone the same sections stack in document order. The illustrations sit inside each
  section instead of a pinned scene.

The compact Release H page had put that story into one small panel. This change puts it
back into separate sections with the earlier illustration language.

These Release H behaviors stay:

- The headline and body do not say that naukri24x7 covers every tech job or every career page.
- Sign up and Sign in go to the account screens. Coverage stays in the header and the footer.
- Totals and freshness still come from `homeStats`, including the saved-list and unavailable states.
- The public page has no real job cards and no intro overlay.
- Reduced motion, a narrow screen, and JavaScript disabled all show the same readable content.
  The illustration accent runs only after load, and only on a large desktop that allows motion.
- Signed-in Browse scores, profile editing, and job detail are unchanged.

## Comparison captures

The corrected full-page screenshots come from `web/browser/landing.spec.ts` in the task web
and API workflows. Names follow `landing-{dark,light}-{standard,reduced}-{mobile-360,desktop-1280}.png`.

The compact page is captured by the `landing-before` job on this branch. That job checks out
`c50e440f784da08448af860e4534e70fad393269` and runs only the homepage browser test from that
revision. Artifact: `naukri247-landing-before-c50e440`.

To reproduce the compact captures on a GitHub Actions runner, check out that revision, then
from `web/`:

```sh
npm ci --ignore-scripts
npx playwright install --with-deps chromium
printf 'NAUKRI247_PUBLIC_ORIGIN="http://127.0.0.1:4173"\n' > .dev.vars
npm run prepare:fixture
npm run test:browser -- browser/landing.spec.ts --output=test-results/landing-before
```

The corrected page uses the same command on this branch. The production-build paint sample
is unchanged:

```sh
npm run prepare:empty
npm run build
NAUKRI247_WORKER_BUILD=production NAUKRI247_LANDING_PERF=1 \
  npm run test:browser -- browser/landing-performance.spec.ts --project=mobile-360 --output=test-results/landing-performance
```

Tests run in GitHub Actions only. This branch is not deployed.

## Verification

Both task workflows passed on `74204ba2ee7f49f705c2d0f12afac0c35d5560d4`. The laptop
was used for the edit, git, and inspection of the CI screenshots. Tests ran on GitHub
Actions. This branch was not deployed.

- **Web (task), passed.** Unit tests, typecheck, both builds, the disconnected browser
  suite, the cold production home/Coverage fallback, the release-gate probe, and the
  mobile paint sample passed. The compact-page comparison job passed in the same run.
  [Run 47613173660](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47613173660)
- **API (task), passed.** The API suites and the connected Worker browser suite passed,
  including the homepage cases.
  [Run 47613173650](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47613173650)

### Captures

The connected production Worker wrote eight full-page PNGs, 1280×3253 on desktop and
360×4045 on a 360 px phone, in both themes and both motion settings. The hero shows
the live fixture totals, 24 open jobs and 14 companies. Sign up and Sign in are on
the first screen. The sections and the rings, sheets, and panels illustrations are
in the page.
[Connected captures](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47613173650/artifacts)

The compact Release H page from `c50e440` is in the same web run, eight PNGs at
1280×900 and 360×1215. That page fits the hero and the small how-it-works panel in
one desktop screen.
[Compact comparison captures](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47613173660/artifacts)

### Build size and mobile paint

The empty production output totals **685,612** bytes. The homepage HTML in the paint
sample was 79,944 bytes. Five cold Chromium 156.0.8078.4 navigations measured LCP at
576, 560, 568, 552, and 564 ms, median **564 ms**. The sample used a 360×800 viewport,
device pixel ratio 2, 4× CPU slowdown, 150 ms latency, 1.6 Mbit/s down and 0.75 Mbit/s
up, against the loopback production Worker with the empty fallback and no API.
[Performance artifact](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47613173660/artifacts)

Dated and cached freshness wording is covered by `stats.test.ts` and `stats-home.spec.ts`
in these same runs. The connected screenshot's fixture returned counts without an age.
