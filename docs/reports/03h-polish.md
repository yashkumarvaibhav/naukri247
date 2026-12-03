# 03h — Visual polish

Branch `task/03h-polish` starts from live main `0c0445487d625f462b9b5ebb7f8f34f81ca5737f`.
Scope follows the owner's 2026-12-03 measurements and D-082 checklist.

## Progress

- The open desktop filter track is 216 CSS px from 1280 px, with even group padding and compact
  "Software & IT" and "Electronics (ECE)" labels.
- Rounded borders are the fallback. Supporting browsers draw squircles on enclosed surfaces and controls.
  Interactive surfaces use 170 ms colour, border and shadow transitions and a one-pixel lift or press on
  buttons and cards. Keyboard focus stays outlined and reduced motion disables the feedback motion.
- Headings and body use Bricolage Grotesque and DM Sans respectively. DM Mono is used for small numeric
  readouts and the waiting label. The hidden native-share button inherits the UI font.
- Home prose is 18 px and the hero caps at 72 px. Sections lead with their headings. Profile shows
  "Saved ✓" and normal-case labels. Job facts keep the original provenance text in muted type.
- The commits are confined to presentation, browser evidence, CI wiring and the corresponding docs.
  The signed-out share uses the D-064 title/company and sign-in contract. The nonce policy and local assets
  cover the same boundaries as in 03g.

## Verification and evidence

GitHub Actions runs builds and tests. The API workflow verifies the Java/API suites and the production
Worker against the isolated API. The web workflow runs unit tests, typecheck, Worker build and browser
checks, including the built Worker’s packaged totals with a cold cache. The crawler workflow runs the Go gates including the race suite and dual-architecture builds.
The branch was pushed with `git push origin HEAD:refs/heads/task/03h-polish`. No merge or deployment.

Use the exact commit's push runs to check the final gate from this branch:

```bash
git status --short --branch
gh run list --branch task/03h-polish --commit "$(git rev-parse HEAD)" --event push \
  --json headSha,name,status,conclusion,databaseId,url
gh run download API_RUN_ID -n "naukri247-polish-$(git rev-parse HEAD)"
```

The production artifact `naukri247-polish-<sha>` contains the 24 viewport captures (Jobs with the PayPal
detail panel, saved Profile and signed-out home in both themes at 360, 1280, 1440 and 1920 CSS px), two
additional captures of the Profile details panel at 1440, and `polish-hover-dark-1440.png`. The browser
spec checks rendered sizing, horizontal fit, one-line Field labels, focus geometry and no-motion mode.
The API run's Playwright report covers the production suite and the stopped-API and saved-list scenarios.

The first CI pass caught the wordmark briefly holding the old theme colour. It now changes colour
immediately with the palette. The evidence spec accepts Chromium's computed `superellipse(2)` form of
`squircle` and checks the document's width without treating the clipped offstage homepage cards as
visible horizontal overflow. The first production connected run passed on `0f6463c`. Its stopped-API
run still had recently cached homepage totals. The packaged-totals test now runs on the built Worker
in web CI, which starts without a configured API or a primed cache. The live-totals check stays in
production connected CI.

For the before and after, compare `walkthrough-01-aligned-1440.png` from the base's
[production walkthrough artifact](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46983359754/artifacts/15662490774)
to `polish-jobs-panel-dark-1440.png` from the candidate. Both show the same seeded job, theme and viewport.
The base capture has an open detail panel, so the filter track is narrower than in the owner's Jobs-only
measurement (~263 px).

[Branch Actions](https://github.com/yashkumarvaibhav/naukri247/actions?query=branch%3Atask%2F03h-polish)

## Review follow-up

The saved Profile page leads with the name. The loading frame leads with "Your profile". A stated INR
pay range has a wide cell that keeps the amounts together and places the period and pay basis on the
line below.

The production `polish.spec.ts` verifies the profile header and measures the pay value at two lines in
both themes at 360, 1280 and 1440 CSS px (and at 1920 in the existing matrix). The capture files are
`polish-profile-{theme}-{width}.png` and `polish-jobs-panel-{theme}-{width}.png` in the exact-head API
artifact listed above. The delayed-profile test also checks the loading frame.
