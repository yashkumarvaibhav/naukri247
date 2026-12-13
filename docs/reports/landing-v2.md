# Landing v2 — D-173
## Progress
- Done — 2026-12-13 follow-up from 4624c8d removed only the landing footer Terms placeholder in web/src/render.ts. The real page and link remain with D-174.
- Runs — [web 49117107229](https://github.com/yashkumarvaibhav/naukri247/actions/runs/49117107229) and [API 49117107250](https://github.com/yashkumarvaibhav/naukri247/actions/runs/49117107250) passed on `5840cbf64ad63a346bc6431463c29dceb08f37df`. Only this report follows that commit.
- Left — no outstanding footer work. No merge or deployment.

The new landing.spec.ts regression ran on mobile-360 and desktop-1280 in preview, connected and production Worker checks. It rejects Terms text and the placeholder URL, checks all four remaining labels and destinations plus the exact D-060 disclaimer, and follows Privacy to /privacy and the Privacy notice heading.

I inspected all eight Worker footer PNGs from the [gallery](https://github.com/yashkumarvaibhav/naukri247/actions/runs/49117107229/artifacts/16678075921). At 390, 820, 1366 and 1920 px in dark and light, all four links fit on one line and the full disclaimer remained visible. The reference mock is unchanged.

```sh
gh run watch 49117107229 --exit-status
gh run watch 49117107250 --exit-status
gh run download 49117107229 -n naukri247-landing-v2-gallery-5840cbf64ad63a346bc6431463c29dceb08f37df -D /tmp/footer-5840cbf
gh run list -b task/landing-v2 --limit 2 --json databaseId,headSha,conclusion
```

## Previous follow-up through 4624c8d
- Done — follow-up from 1c0ef30. Fixed drag click handling and username feedback, expanded the synthetic gallery and reviewed all 17 sheets.
- Left — no outstanding requested change. No merge or release.
- Runs — [web 48980216113](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48980216113) and [API 48980216179, attempt 2](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48980216179/attempts/2) passed on `e64fade778337e9aaec001265909d8642990b631`. Only this report follows that SHA.
- Assumptions — kept the approved 40 px phone heading. For states without a separate hash view, the sheets use the matching base screen as the reference. Light uses BRAND tokens. Browser checks ran on CI Chromium with emulated touch.

## Follow-up verification

- A mouse drag consumes only its pointer-generated click. A new press stops inertia. Both Playwright widths test a real drag, positive scroll, no navigation on release, then Enter, touch tap or a fresh click. Each verifies the exact sign-in URL and the account panel return path `/jobs?q=backend`. The offline case also requires the unavailable notice.
- Username edits invalidate the timer and response generation immediately. Clearing removes stale status, errors and chips. Choosing a suggestion focuses the input and starts a new check. Submission invalidates pending reads. Field errors add a reference alongside the live description and correction removes the error reference. Tests include clearing during a request, out-of-order and post-submit replies, two rejected submissions and a held reply during the 250 ms debounce.
- [Gallery 16618824480](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48980216113/artifacts/16618824480) contains 373 PNGs including references, 17 JPEG review sheets and two scroll recordings. Reviewed the PNGs through the comparison sheets. The feedback sheets cover checking, available, password mismatch, invalid name, weak password, enabled resend, wrong factor, account unavailable and service unavailable at 390 and 1440 in dark and light. The static hero sheets cover JS off and reduced motion at 390×844, 820×1180, 1366×768 and 1920×1080 in both themes. No new layout issue observed. The review compares layout and states, not pixel equality.
- Web CI passed 164 unit tests and 54 browser tests in the preview batch. The home script measured 20,444 bytes raw and **7,396 bytes gzip**, plus 1,423 bytes gzip for catalog refresh. Cold mobile LCP samples were 928, 920, 900, 844 and 892 ms, median **900 ms** against 2,500 ms.
- API attempt 1 returned 503 in MatchingJobsIntegrationTest.narrowsTheFullTwentyThousandCandidatePathAfterSqlFilters. Rerunning unchanged passed 219 tests with zero skips or failures. Connected browser batches recorded 236 passed / 48 skipped and 212 passed / 12 skipped. The cause of the initial 503 was not established. No backend or workflow edits.
- Earlier web run 48979409429 exposed the offline notice missing from the new test expectation. The next push superseded API run 48979409447.

```sh
git diff 1c0ef30 --check
gh run watch 48980216113 --exit-status
gh run watch 48980216179 --exit-status
gh run rerun 48980216179 --failed
gh run watch 48980216179 --exit-status
gh run download 48980216113 -n naukri247-landing-v2-gallery-e64fade778337e9aaec001265909d8642990b631 -D /tmp/n247-e64fade
gh run list -b task/landing-v2 --limit 2 --json databaseId,headSha,conclusion
```

## Original delivery through 1c0ef30

- Done — U-1 and U-3 through U-6, traceability, connected checks and gallery review. Inherited commits through a255c1c remain intact.
- Left — no implementation work planned. No merge or deployment authorized.
- Runs — [web 48976663658](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48976663658) and [API 48976663703](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48976663703) passed on `5f8a47288c260f5ba818f56897dd4ec90ffded32`. The follow-up report commit is documentation only.
- Assumptions — hiring system names are distinct. The approved index.html sets the phone heading minimum at 40 px versus 44 px in UX prose. Followed the mock to keep the two-line headline. Existing account wording and security steps take precedence over simulated hash views.

## Progress history
- a255c1c — web 48966709837 passed, API 48966709790 failed on the fixed marquee total. Check two identical ordered copies of a nonempty list of distinct nonblank names.
- 446b532 — web 48968086678 passed. API 48968086746 passed the marquee but polish counted hidden scene widths. Check clipping and viewport bounds on hero/product and retain scrollWidth checks on their copy, document and remaining sections.
- 45e7219 — web 48969330655 and API 48969330668 passed.
- 769cc1b — web 48971209696 found account client copy on Privacy. Include ACCOUNT_SCRIPT only where its panel exists. Account gallery uses synthetic loopback responses, including a nonfunctional QR pattern and sample codes.
- Account implementation — split wall, aggregate-only count, responsive forms, progress, feedback, display-only strength and existing recovery gating. Profile cards use the existing prompt acknowledgement and editor, with a fragment targeting the upload label. The user still chooses the file in Profile. Factor keeps the combined recovery/authenticator input. No new validation.
- b0186c0 — web 48971459187 and API 48971459120 caught phone entry animation bleed and selectors for the previous privacy, profile and signup links. Constrain motion to the form column and check panel width after settling. Match the reference pill, password row and wall details.
- 81b3446 — web 48972878345 caught the CSS marquee running without JavaScript and the second source at 0.977 opacity when Collect stops. Disable no-script animation, finish the source fade earlier, and measure individual form controls against the column after entry.
- d52051b — web 48973392900 passed. Downloaded 325 PNGs and two recordings, inspected all 13 review sheets. API 48973392853 failed the exact profile button name. Use explicit names, decorative icons and choice descriptions. Improve pills, feedback, step readability, mobile stage framing and tall-section capture.
- bf01337 — web 48974704847 and API 48974704826 passed. Reviewed the regenerated 325 PNGs on 13 sheets. A global squircle selector still outranked the landing link rule. Scope the pill override to landing anchors and check the computed radius. Require exact fallback text inside its label.

## Implementation and test mapping

| Previous assertion or surface | D-173 equivalent |
| --- | --- |
| 22d headline, intro, signup and anchor actions | Check the two-line hero, lede, both actions in the first viewport, keyboard skip and focus, sign-in, signup and Coverage destinations. |
| Role groups, paired scene art and the two experience examples | Check the 18 authored cards, software and chips band, six feature cards, fresher toggle, two-thumb overlap result, 12 role links and signed-out return path. Opt-in digest copy is now part of the approved design. |
| Pinned pairs, opening sheet, three-step controls and reverse scroll | Check sticky desktop and unpinned phone layouts, ring rotation, four stages, keyboard activation, one persistent example through merge and ranking, two sources becoming one, explanation, employer action and reverse steps. The narrow layout now uses tappable phases. |
| Static scenes and walkthrough captures | Match state with visible steps, reason and list, no marquee motion, full server sections, native FAQ, links and theme without JS. CI captures the four phases and the return to the hero. |
| Previous hero/section size bounds, artwork fit and fonts | Match mock fluid sizes, 72/52 px maxima and both self-hosted families. Check clipped stage bounds and copy separately from document overflow. Keep keyboard, CSP, external request and signed-out data checks. |
| Old combined totals and timestamp group | Read the status line separately from open tech jobs and companies hiring. Preserve live lease, catalog activity, older API age, unknown activity, cached/saved data, failure and polling checks. The LCP fixture checks the exact unavailable label because the group also contains the three-checks figure. |
| 22d palette selectors | Shared palette helper under web/browser checks rendered text at 4.5:1 and control edges at 3:1 in both themes, including landing components and account views. |
| Previous signup link, consent link, profile button and signed-out header | Check segmented Create account, the consent sentence link, both profile choices and the same editor URL after Start from scratch. Account-unavailable also checks Home and retry. Retain signup order, reset, Google, TOTP, recovery, signout, outage and private access tests. |

The Worker retains server-rendered landing copy, aggregate polling, inline role art and self-hosted assets. The account count reads /home/catalog without credentials when the page opens. Missing totals leave the line empty. The four-part password meter is client-side guidance only. The code boxes retain paste, backspace and auto-advance. TOTP setup still requires the existing setup action. Recovery still requires acknowledgement before Finish signup. No backend, rate limit or session changes.

## Original evidence and reproduction

I ran the following commands from the worktree, using the corresponding IDs for earlier runs as well. All builds, suites, browser work and gallery generation ran in Actions.

```sh
git log --oneline e6abe48..HEAD
git status
gh run list -b task/landing-v2
git diff e6abe48 --check
git push
gh run watch 48976663658 --exit-status
gh run watch 48976663703 --exit-status
gh api repos/yashkumarvaibhav/naukri247/actions/jobs/150639597338/logs
gh api repos/yashkumarvaibhav/naukri247/actions/jobs/150639597759/logs
gh run download 48976663658 -p 'naukri247-landing-v2-gallery-*' -D /tmp/n247-approved
```

- Web passed 164 unit tests, 44 browser checks, four additional checks and the performance gate. Home script 20,059 bytes raw and **7,316 bytes gzip**. Catalog refresh separately measures 1,423 bytes gzip.
- Cold production Worker preview on loopback, no API, 360×800, 4× CPU throttling and 150 ms latency. LCP samples were 872, 880, 860, 884 and 844 ms. Median **872 ms**, below 2,500 ms. This is a lab result.
- API build succeeded. Connected browser batches recorded 226 passed / 48 skipped and 206 passed / 12 skipped across the configured scenarios. The workflow also passed its production, refresh and outage gates. No workflow checks were removed.
- [Original gallery](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48976663658/artifacts/16618215835) contains 325 PNGs including references, 13 review sheets and 1440/390 WebM scroll recordings. Reviewed every PNG via the sheets, with selected originals opened separately. The sheets compare the local mock pages used by sizes.html with the Worker. The reference is dark only. The light theme follows BRAND. Tall element captures hide the fixed header to prevent it covering content. Full-page desktop stills include the pinned scroll distance. Separate phase shots show what fills it during scrolling.
- Checked 390×844, 820×1180, 1366×768 and 1920×1080, both themes, full pages, hero, ring, totals, product, Collect, Merge, Match, Apply, features, band, roles, FAQ, close and footer. Also checked JS-off and reduced-motion heroes.
- Checked both themes at 390 and 1440 for sign-in, failure, busy, challenge, forgot, reset code, new password, username, taken suggestions, Google onboarding, details, four meter levels, email verification, countdown, wrong code, optional setup, QR, recovery generation, unchecked and checked recovery, and profile choices. Synthetic images show layout only. Connected CI exercises the real isolated flows.
