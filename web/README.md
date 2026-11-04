# naukri247 website preview

Authenticated browsing uses one approved snapshot, packaged into the Worker from gitignored `web/data/`. GitHub Actions
uses the 14-job `fixtures/preview-snapshot.json`; the 3,494-job review snapshot is never committed.

## Validation — GitHub Actions only

Do not run builds, test suites or browsers on the laptop. `.github/workflows/web.yml` runs these in `web/`:

```sh
npm ci
npm run prepare:fixture
npm test
npm run typecheck
npm run build
npx playwright install --with-deps chromium
npm run test:browser
```

The workflow hashes `data/preview-snapshot.json` and `data/snapshot-meta.json` before/after unit tests. Snapshot
preparation tests use their own temporary directories through `--out-dir`; they preserve normal review inputs,
including on a rejected preparation. Browser tests run the actual Worker handler through the local Cloudflare
Vite environment in CI and save six screenshots plus the Playwright report as a seven-day Actions artifact.
These cover 360px/1280px layouts, keyboard filtering/apply focus, remembered theme and reduced motion. They do not
establish full WCAG compliance or a phone LCP measurement.

## Review and later release

The allowlisted source is `../research/preview/naukri247-jobs-preview-2026-11-04.json` relative to the repo root
(override the source path with `NAUKRI247_SNAPSHOT`). `npm run prepare:review` accepts only schemaVersion 1,
3,494 jobs and SHA-256 `51eac8f6f64776b7fabf84f97bcb762045446860707c49a411257006c16e45c2`.

After review and a separate publishing authorization, use the guarded command in an authorized release environment:

```sh
npm run prepare:review
npm run deploy:preview
```

`deploy:preview` recomputes the actual packaged input's digest, parses its schema and counts its jobs, then checks
the metadata sidecar against those bytes. Missing files, fixtures, tampered bytes or stale metadata are refused
before invoking `cf deploy`. There are no policy override flags. CI tests refusal with an injected stub uploader;
CI never uploads and needs no Cloudflare credentials. A raw `cf deploy` bypasses this supported release entry point
and must not be used as the release procedure.

The configured Worker is `naukri247-preview` on account `606d0096e033a770d2bf92ce8e4501b4`, already associated with
`https://naukri247.tech` and `https://www.naukri247.tech`. This task does not deploy or change any route/DNS/email
record. The recovered public-only Worker stays serving until a later authorized release.

The current UI retains cards, mobile filter disclosure, orange controls, reduced motion and a remembered light
theme. The detailed timestamp/hash panel and pause button remain removed per the user's 2026-11-04 choices.
Export time and last full crawl remain separate in the snapshot; the list is not a live feed or personalized search.


## Separate authentication (04a-r, not deployed)

`/signup` starts with username, then credentials, email verification, optional real TOTP and
recovery-code save, automatic signin and the first-signin profile nudge. `/signin` accepts
username/email + password or Google; `/reset-password` performs protected recovery. All state
comes from the API; legacy passwordless email-code login routes are not forwarded.

Configure fixed `NAUKRI247_API_ORIGIN` and matching `NAUKRI247_GATEWAY_KEY` through the declared
Worker secret bindings at a separately authorized deployment. Missing API configuration is a
calm unavailable auth screen, while `/jobs` requires live API session validation. See `api/README.md` for state,
CSRF, code/password/factor limits, encryption and rollout prerequisites.

The API workflow additionally drives the real Worker → Spring → isolated Postgres flow with
a recording sender/local OIDC provider. Test-only loopback isolation/time endpoints reset each
browser case and advance clocks; production JAR exclusion is checked. External browser page
requests, including Google/fonts, are blocked. Account screenshots mask generated test secrets,
passwords and recovery codes while preserving actual UI/state. No static mock account pages.

Later access revision (2026-11-04): actual job lists/details/data require authoritative API
session validation and completed onboarding on every response. Anonymous/stale/revoked/blocked
sessions redirect to signin with a safe job/search return path; an unavailable API fails closed.
Only generic landing content and aggregate counts are public. No individual snapshot samples,
job JSON assets or cached job responses are exposed without validation. Private responses are
no-store with Cookie variation, and back/forward restoration reloads the server guard.
