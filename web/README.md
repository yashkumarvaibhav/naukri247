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

After audit, merge and separate environment/provider rollout approval, use the checked-in manual Actions runner:

```sh
gh workflow run release-worker.yml --ref main -f sha=REPLACE_WITH_AUDITED_40_CHARACTER_SHA
# Approve naukri247-production through the run's Review deployments UI.
```

It pins that SHA's sealed artifact and requires green API/web/crawler CI, owner-only environment approval,
snapshot/file hashes and same-SHA live API health. Actions installs the locked CLI and runs `cf deploy --prebuilt`;
nothing is installed or executed on the laptop. `rollback-worker.yml` accepts only a version UUID under the same
environment. Full prerequisites, exact secret names, token permissions, GitHub private-plan limits and commands
are in root `docs/RELEASE.md`. No environment or production secret was created by this source task.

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

## Canonical auth origin and changing flows (04a-s, not deployed)

Set `NAUKRI247_PUBLIC_ORIGIN` on both the Worker and API to the same exact origin
(no path, query, fragment or credentials). Both default to `https://naukri247.tech`.
The Worker declares the public-origin binding alongside its API/gateway bindings; it is an
identifier, not a credential. Isolated CI supplies `http://127.0.0.1:4173` through `.dev.vars`;
only that HTTP loopback host is permitted. Staging may choose its own explicit HTTPS origin
with a matching API and OAuth callback. Never infer this value from incoming Host/proxy headers.

All served noncanonical origins, including `www`, workers.dev and enabled version-preview
URLs, redirect GET/HEAD with 308 to the configured origin before rendering, cookies, private
job validation or API forwarding. Path and query bytes survive the redirect; return-to values
still pass the job-path allowlist at canonical. Google callback GETs follow the same redirect,
then only the canonical cookie-bound API callback consumes state. Noncanonical mutations
(including API, Google initiation and preferences) return 403 without redirect, forwarding or
cookies: clients must open the canonical page first. Cookies remain host-only and the API's
exact Origin/CSRF checks are unchanged. Invalid origin configuration fails closed with 503.
This rule applies to every request to this Worker; preview URLs are canonical aliases rather
than independent places to hold auth state.

Entering signup with an owned pending password reset or restricted password-login flow first
POSTs its exact flow ID to the existing CSRF-protected cancellation endpoint. Only success
replaces client state with username selection. Failure leaves a calm retry screen; retry fetches
current server state. Existing signup/Google onboarding refreshes resume their saved stage.
Cancellation invalidates the abandoned flow/code and releases its claim without deleting durable
code/password/factor/claim admission records or restoring consumed recovery proofs. A stale or
cross-browser ID cannot cancel a replacement flow. Reselecting an existing signup username
continues to rotate its ID without extending the original claim expiry.

## Application tracker

In Jobs, **Tracker** opens the context panel. **Save** or **Applied** on a posting creates the application.
The connected API workflow runs `browser/tracker.spec.ts` against the production Worker and a fresh
PostgreSQL fixture. The `naukri247-tracker-<sha>` artifact contains the 360 px and 1440 px captures
in both themes. See [the tracker report](../docs/reports/06-application-tracker.md) for the database
migration order and retention behavior.
