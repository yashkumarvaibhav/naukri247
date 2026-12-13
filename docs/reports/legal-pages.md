# Legal pages · D-174
## Progress

- Done — staff invitation return through Terms acceptance, regression tests, CI and legal gallery review.
- Left — no implementation work pending. No deployment or live invitation acceptance.
- Runs — [web 49134149996](https://github.com/yashkumarvaibhav/naukri247/actions/runs/49134149996) and [API 49134149969](https://github.com/yashkumarvaibhav/naukri247/actions/runs/49134149969) passed on `0ebdae7693993eeadcff7c5890e4939245b2112f`. Only documentation follows this SHA.
- Assumptions — the existing AU-4 token grammar and manual paste fallback apply. The fragment survives retries within the same page only.

## Original legal pages delivery

- Done — approved public pages, footer links, consent UI, server gate and V012, tests and traceability.
- Left — no implementation or test work pending. All 44 images reviewed. The gallery packaging exception is below.
- Runs — both passed. [web 49130707931](https://github.com/yashkumarvaibhav/naukri247/actions/runs/49130707931) and [API 49130707928](https://github.com/yashkumarvaibhav/naukri247/actions/runs/49130707928) on `041d83fbda1ee6ee362a1ec7b8dae7fdae74ea77`.
- Assumptions — both version dates are 2026-12-13, the date of UX §9b. Recheck before publication. The existing web workflow fixes the outer artifact name, so the gallery has its own SHA-named directory inside browser evidence.

## What changed

- The public pages use the app shell in both themes. All 16 Terms sections and eight new privacy headings come from the approved text. The privacy table stacks at 640px and below. The old privacy copy stays, apart from the requested opening and date. The spelling assertion still protects the old content. The four accented résumé occurrences are checked against the approved additions.
- The checkbox is required at email details and Google onboarding. Its links open in new tabs. The earlier username-step privacy link remains. The Worker validates the return path and presents the same control on `/accept` for sessions missing the current Terms version. Failed checks and failed saves keep the user out of private views.
- The API requires boolean true. It stages both server dates and the acceptance instant on the owned flow before verification or optional two-step setup. Signup and permanent evidence commit together. Unfinished pre-migration flows without proof must restart signup. A privacy-only revision does not trigger reacceptance. Concurrent retries cannot duplicate a record for the same Terms version. Timestamps use PostgreSQL timestamptz.
- V012 forbids updates and direct row deletion while the account exists. Deleting the user cascades. No history is exposed in staff or user APIs. Only the signed-in user's pending flag is returned. Bootstrap, session check, sign-out and acceptance stay accessible. The existing machine probe can post only to its usage intake route as the registered canary without recording a human acceptance. No switch defaults changed.

## Reproduction and CI history

Laptop work used file edits, Git, gh and inspection of downloaded images. No local suites or browser runs. Push to `task/legal-pages` triggered the existing workflows. Commands used include `git push origin HEAD:task/legal-pages`, `gh run list -b task/legal-pages`, `gh run watch <id> --exit-status`, `gh api repos/yashkumarvaibhav/naukri247/actions/jobs/<job>/logs` and `gh run download <id> -p 'naukri247-preview-browser-*' -D <directory>`. Java formatting came from the CI formatted-source artifact.

- 49127895108 identified the migration count, direct fixtures and synthetic probe. 49128233335 caught the anchor type. 49128233206 was superseded after one matching load test returned 503. No matching threshold or behavior was changed.
- 49128432455 passed the Java suites and tracker, then was superseded during connected browser testing. 49128432569 caught the ambiguous Retry selector. The partial gallery showed that the sticky header obscured the table in the capture and the mobile landing links wrapped. The next commit addressed both and added the failed-save check.
- Web 49128913888 passed. API 49128913790 passed 221 Java tests, but the connected alias test in both viewport sizes still looked for Continue on Google onboarding. Its original cookie, origin and destination assertions remain, with explicit acceptance and Finish signup. Added a returning Google account test using an earlier Terms record. The 44 preliminary captures showed the full table but part of the mobile heading was hidden in its dedicated capture. Increased the screenshot height to clear the header.

## Final evidence

Web 49130707931 passed. The workflow ran `npm test` (166 passed), `npm run typecheck`, `npm run build`, `npm run test:browser` (62 passed, 234 skipped by environment/project), four production fallback checks and one performance test. Connected tests run in the API workflow.

Downloaded [the web browser artifact](https://github.com/yashkumarvaibhav/naukri247/actions/runs/49130707931/artifacts/16682732732) using `gh run download 49130707931 -p 'naukri247-preview-browser-*' -D /tmp/n247-041d83f`. The gallery is under `test-results/naukri247-legal-pages-gallery-041d83fbda1ee6ee362a1ec7b8dae7fdae74ea77/`. The unchanged workflow does not publish a second top-level artifact with that name. Packaged the original PNGs separately in `/tmp/naukri247-legal-pages-gallery-041d83fbda1ee6ee362a1ec7b8dae7fdae74ea77.zip` (SHA-256 `ec8d7a160ef5435e107662819a23a429a2317b8cbf2a20faec247c5e5abe285f`).

Reviewed all 44 PNGs using contact sheets, dark and light at 390 and 1440. Checked Terms top, privacy top, purposes, details error and checked, Google username, acceptance, API down, landing footer, app footer and account footer. Both mobile themes show the full table heading and all nine stacked rows. Links wrap within the account column. The error is below the checkbox, the submit button remains enabled, and the retry view exposes no private content. Gallery account states use synthetic routed API responses. Connected signup and server tests provide separate behavioral evidence.

API 49130707928 passed in 21m34s. Actions ran Maven verify against PostgreSQL (222 passed, zero failures, errors or skips), migration and role checks, production tracker (14 passed), connected Playwright (244 passed, 52 skipped), production connected (214 passed, 12 skipped despite the workflow step title), admin gallery, jobs and API outage checks, and the committed Java format gate. Both final blocking watches returned zero. No test or workflow was disabled to get a pass.

The handoff commit after the tested SHA contains only this report and TRACEABILITY. No changes to .github, no deployment, main push, live migration or university server access.

## Staff invitation return through Terms · U-21 and admin AU-4

The signed-in redirect to `/accept?next=%2Fadmin%2Finvite` inherits the browser fragment. The Terms renderer previously called `clear()` before `landingPath()` read it. The fix captures the validated fragment before rewriting the URL. Only an exact validated invite destination and 8–200 ASCII letters, digits, underscores or hyphens qualify. The value stays in the form closure on save failure, is discarded on sign-out, and is consumed on successful navigation. Refreshing after URL cleanup intentionally loses that in-memory value and leaves the existing paste fallback. No API, legal text, AU-4 handler or workflow changes.

The Worker test verifies the pending invite redirect. The browser regression uses synthetic session responses and the existing invite renderer and AU-4 script. It stops before submitting an invite. It checks pickup, a failed save followed by retry, sign-out, missing/short/oversized/malformed fragments, profile navigation, and the absence of the synthetic fragment in observed requests, console messages, cookies, history state and web storage.

### Follow-up CI and image review

Pushed with `git push origin HEAD:task/legal-pages`. Both `gh run watch 49134149996 --exit-status` and `gh run watch 49134149969 --exit-status` exited zero. Read the job logs with `gh api repos/yashkumarvaibhav/naukri247/actions/jobs/<job>/logs` for jobs 151143919300 and 151143919237.

- Web — 166 unit tests, typecheck, build, 78 browser passes (234 skips), four production fallback passes and one performance pass.
- API — 222 Java passes with no skips, 260 connected browser passes (52 skips), 214 production connected passes (12 skips), admin gallery, tracker, outage and formatting gates passed. Both the web and connected runs exercised all 16 new cases (eight scenarios at 360 and 1280). The production suite uses an existing explicit file list.
- Downloaded [web evidence](https://github.com/yashkumarvaibhav/naukri247/actions/runs/49134149996/artifacts/16685020355) with `gh run download 49134149996 -p 'naukri247-preview-browser-*' -D /tmp/n247-0ebdae7`. Inspected all 44 legal PNGs on contact sheets. No visible layout regression across both themes at 390 and 1440. The original images are also in `/tmp/naukri247-legal-pages-gallery-0ebdae7693993eeadcff7c5890e4939245b2112f.zip`.
- Downloaded [admin evidence](https://github.com/yashkumarvaibhav/naukri247/actions/runs/49134149969/artifacts/16685811636) with `gh run download 49134149969 -p 'naukri247-admin-gallery-*' -D /tmp/n247-admin-0ebdae7`. Reviewed all four invite-catalog captures at 390 and 1440, dark and light. The checklist and authenticator field are visible, the paste field is hidden after pickup, and no invite token is displayed.
