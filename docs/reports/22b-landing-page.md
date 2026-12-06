# 22b — Public landing page

## Progress

- 2026-12-06. Started on `task/22b-landing-page` at spec commit `e641a97` on Release G `a049415`.
- Implemented the public home and added browser, aggregate fallback, and session-boundary checks.
- The first web run found a test that searched for account wording inside an unused client script.
  Removed the account client and waiting overlay from the home response and narrowed the test to
  rendered controls. Shortened the illustration captions after inspecting the 360 px captures.
  [First web run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47584900463)
- The first connected production run reached the username step and found a race in the new
  test's URL assertion. The test now waits for the settled sign-up and sign-in screens and checks
  their /jobs return path. The landing implementation is identical to that run.
  [First connected production run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47585243805)
- Verified both task workflows on `e8aec52b02b5e2a18239455b2ece7c142f61c669` and inspected all eight connected production-build captures. The evidence commit updates this report and traceability.

## Implementation

- The first screen explains the India tech jobs catalog, direct employer applications, and profile-based matching. Sign up and Sign in link to the existing separate account routes. Coverage is in the header.
- Three server-rendered steps illustrate how listings are collected, merged, and ranked. Desktop artwork gets a brief accent pulse after page load. Small screens, reduced motion, and JavaScript-disabled browsers show the same content in place. The previous full-screen intro and pinned scenes were retired.
- Home uses the current live, cached, dated saved aggregate, and unavailable states. If the packaged fallback is unreadable, the generic home can still use live stats or its calm unavailable message. Session validation and signed-in redirect precede rendering.
- The copy follows what is live in Release G. The site's Coverage directory and For you ranking are available. Digest delivery is paused.

## Verification

### GitHub Actions

- **Web (task), passed.** `npm test` passed all 120 tests. Typecheck and the fixture and empty
  release builds passed, with zero public build assets in both privacy output checks. Playwright
  passed 32 browser tests in the disconnected suite and all four cold production home/Coverage
  fallback tests. The release gate probe and performance run passed.
  [Run 47586820806](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47586820806)
- **API (task), passed.** `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify`
  passed 164 tests. The connected development Worker passed 188 browser tests and the connected
  production Worker passed 174, including all 12 landing cases in each. The production tracker
  pass, jobs-only outage drills, and stopped-API account and privacy drills also passed. Mode-specific
  cases ran in their designated lanes.
  [Run 47586820884](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47586820884)

Both workflows are triggered by pushes to `task/22b-landing-page`. Browser and backend tests
ran on GitHub Actions with an isolated fixture. The laptop was used for edits, Git, and visual
inspection of the CI screenshots.

### Build size and mobile paint

The sealed empty-fallback release output under `.cloudflare/output/v0` totals **674,123 bytes**
uncompressed, including the **673,303-byte** Worker JavaScript bundle. Release G's equivalent
artifact totaled 681,201 bytes. The new output is 7,078 bytes smaller.
[Release G build run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47581343315)

Five cold Chromium 156.0.8078.4 navigations measured LCP at **568, 548, 556, 544, and 580 ms**,
with a **556 ms median**. The decoded homepage HTML was 74,844 bytes in each sample. The test used
a 360 × 800 viewport, DPR 2, 4× CPU slowdown and network emulation configured for 150 ms latency,
1.6 Mbit/s down and 0.75 Mbit/s up. This is a loopback measurement of the built Worker with the
empty release fallback and no upstream API. Production edge and upstream latency, and the
mid-range phone target in WE-3, still need measurement on a physical device.
[Raw performance samples and per-file build bytes](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47586820806/artifacts/15960287872)

To reproduce on an Actions runner from `web/`, install the locked dependencies and Chromium,
then run the empty production build and the same test. The runner uses this loopback origin and
points to no API.

```sh
npm ci --ignore-scripts
npx playwright install --with-deps chromium
printf 'NAUKRI247_PUBLIC_ORIGIN="http://127.0.0.1:4173"\n' > .dev.vars
npm run prepare:empty
npm run build
find .cloudflare/output/v0 -type f -printf '%s %P\n' | sort -k2
NAUKRI247_WORKER_BUILD=production NAUKRI247_LANDING_PERF=1 \
  npm run test:browser -- browser/landing-performance.spec.ts --project=mobile-360 --output=test-results/landing-performance
```

### Captures

The production Worker connected to the isolated API for these eight full-page PNG captures.
The two viewport sizes were 360 × 900 and 1280 × 900. Each has light and dark captures with both
normal and reduced-motion settings. The mobile PNGs include content below the viewport. The first
screen links and product explanation also passed the narrower 360 × 640 browser check.
[Download all eight captures](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47586820884/artifacts/15960918916)

Files follow `landing-{dark,light}-{standard,reduced}-{mobile-360,desktop-1280}.png`.
The connected screenshots show synthetic CI aggregate totals. The disconnected browser evidence shows
the dated saved-list fallback.
[Disconnected browser evidence](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47586820806/artifacts/15960034569)

This work was pushed only to `task/22b-landing-page`. Release and production digest activation
remain separate owner decisions.
