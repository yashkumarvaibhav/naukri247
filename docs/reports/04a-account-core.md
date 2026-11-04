# 04a account core — preserved checkpoint

Progress / handoff (2026-11-04): **implementation stopped at the user's scope change**.
The original single-screen Google/email-code flow is preserved on `task/04a-account-core`.
The user now wants a different signup/signin sequence; the orchestrator is clarifying it and
preparing replacement specs/checklist/prompt. Do not extend either flow until the new Proceed.
This checkpoint is not a completion claim for the changed product flow or an audit verdict.

Base: audited `7c55499da15443789ce84dad57da969e4dcd10be`.
Last product commit: `ba6d9a93fe8c7aa3b9fdd5666a3fcdb0fd114ea3`.
This report's following docs-only commit is the handoff head; resolve with `git rev-parse HEAD`.
Rejected `task/04-accounts` was retained and never inspected/copied/cherry-picked.
`main` is unchanged at `69f977bbaa5c2cb0bae68f44cc8635a476a0016f`; no merge/deploy.
The other `naukri247-03` checkout was untouched.

## What is implemented under the original approved slice

- Java 25 LTS / Spring Boot 4.1.2 API with Spring Security, JDBC, PostgreSQL 18 and an
  API-owned Flyway `app` schema. No crawler changes.
- Real Google authorization-code/PKCE S256, state/nonce, expiring one-use server flow and
  strict RS256/JWK validation. The two documented Google issuers are accepted exactly;
  custom CI issuer is exact. Audience, authorized party, issued-at, expiry, nonce, verified
  email and stable subject are required. No unsigned/mock-token production path.
- Six-digit CSPRNG email codes behind `EmailSender`; production Resend implementation
  fails closed without configuration. HMAC hashes at rest, ten-minute expiry, five failed
  tries, exact 60-second cooldown and durable rolling five/hour per email and trusted IP.
  Admission commits before sending; failed sends consume quota and never activate a code.
  Verification consumption commits before account/session work, preventing SQL-failure refunds.
- One account per normalized verified email; Google subject/link conflicts fail closed.
  Numeric user IDs, unique immutable username, real suggestions/availability, reserved names,
  identity locks and concurrency evidence. NULL username is constrained onboarding in this
  original slice; username/session/signout gating is documented in `api/README.md`.
- Hashed 256-bit opaque sessions, host-only Secure/HttpOnly/SameSite=Lax cookies, 30-day
  sliding cookie and DB expiry, caller-owned session lists/revocation, server-side logout.
  Locked/deleting users cannot authenticate; the last product commit additionally permits
  idempotent signout to invalidate their own session even when blocked/expired.
- Exact Origin plus session/preauth-bound CSRF on every API mutation, including anonymous
  initiation. Forwarded IPs are ignored by default; a configured shared gateway secret admits
  only the Worker's Cloudflare ingress IP. No codes/tokens/raw callbacks are logged.
- Real connected TypeScript Worker screens for the original one-screen sign-in, six code
  boxes/resend, username onboarding and account/session controls. Fixed-origin allowlisted
  forwarding, private/no-store auth responses, calm missing/unreachable API handling.
  Public snapshot job browsing never calls the account API.
- Cleanup preserves the quota window while retiring expired auth state. Production JAR
  exclusion checks prove the fake provider/mail fixture endpoints are test-only.

## CI evidence and exact commands

Every build, migration, suite and browser ran only in GitHub Actions. No laptop test/build,
Docker/database/browser, Mudit access, Azure mutation, real email/provider authentication,
DNS changes, deployment, merge or large local install occurred. Test RSA keys/peppers are
freshly generated; no local sending credentials were read or reused. Browser CI blocks all
external page requests, including Google/fonts, and uses loopback fake providers only.

Commands in the API workflow:

```sh
mvn -B -f api/pom.xml verify
jar tf api/target/naukri247-api-0.1.0.jar # reject FakeProviders/CiServer/AccountIntegrationTest entries
mvn -B -f api/pom.xml dependency:build-classpath -Dmdep.outputFile=target/ci-classpath
# Start test-only CiServer with target/test-classes, generated keys, -Xmx384m and a separate fresh CI browser DB.
cd web
npm ci
npm run prepare:fixture
npx playwright install --with-deps chromium
NAUKRI247_ACCOUNT_CI=1 npm run test:browser
```

Existing web workflow also runs `npm test`, `npm run typecheck`, `npm run build` and browser
checks, with before/after packaged snapshot hashes. Crawler CI remains unchanged.
Read-only local verification: `git diff --check 7c55499` passed; `git diff --name-only
7c55499 -- crawler` was empty. Normal `git push` intermittently returned GitHub internal
server errors; retries/`git push --no-thin` succeeded without rewriting history.

Latest fully green product predecessor: `8c8b5af` (exact SHA in git), with API migration,
21 API tests, connected browser checks and web/crawler green:

- [API + connected browser run 41810863987](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41810863987)
- [Web run 41810863889](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41810863889)
- [Crawler run 41810863956](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41810863956)

At checkpoint collection, last product SHA `ba6d9a93fe8c7aa3b9fdd5666a3fcdb0fd114ea3` had:

- [API 41811074877](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41811074877): running; includes new inactive-user logout regression.
- [Web 41811075065](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41811075065): passed.
- [Crawler 41811074888](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41811074888): running.

Running CI was left alone as instructed. This docs-only checkpoint also triggers the normal
workflows; no final-SHA success is claimed until those runs finish.

API evidence covers normalized identity and mixed Google/email races, username collision and
same-user immutability races, request/IP limits and exact boundaries, failed-try durability,
resend/verify races, successful code one-use even after later SQL failure, send failure, token
signature/issuer/audience/expiry/nonce/verified-email/unsigned/missing-expiry rejection,
state/cookie/expiry/PKCE/replay races, opaque-cookie rejection, forged Origin/CSRF, sliding
expiry, locked/deleting identities, caller ownership and revoke-vs-validation concurrency.

## Browser artifacts and inspection

Connected browser cases run the actual Worker → API → fake sender/local OIDC → Postgres path
at 360px and 1280px. They assert email verification, username completion, reload/session
validation, Google redirects/linking, list/revoke/signout and final server-side session rejection.
The mobile case also uses a maximum-length 30-character username. Default web CI separately
captures calm missing-API behavior with an arbitrary cookie and successful public browsing.

[Connected browser artifacts for green UI commit 4423593](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41810559156/artifacts/13312501391)
contain five account screenshots per viewport plus public-preview evidence:
`web/test-results/accounts-*/01-signin-*.png`, `02-code-*.png`, `03-username-*.png`,
`04-sessions-*.png`, `05-google-*.png`, and the HTML Playwright report.

Earlier connected evidence was downloaded, without running a local browser, into ignored
`out/04a-b0da525/`. I visually inspected the 360px sign-in and sessions screenshots and the
1280px username screenshot: readable orange controls, code/identity screens came from live
API state, no horizontal overflow in tested captures. This exposed a full-page screenshot
scroll-position artifact and a possible maximum-username wrap issue; the UI commit above
resets capture scroll and wraps long account text, with a max-length browser assertion.
**Final mobile/desktop visual reinspection of all updated screenshots remains unfinished**
because the user requested this checkpoint. Earlier failed CI diagnostics are in ignored
`out/04a-early/`; they are not passing evidence.

## What remains / deployment prerequisites

The new separate signup/signin flow, username-first reservation, full name/password/confirm,
OTP-before-account completion, optional TOTP and first-signin profile prompt are **not
implemented**. The old optional-password/single-screen behavior is superseded product scope.
Password/TOTP/recovery/step-up/deletion, profile/resume, matching and personalized outage
lists remain deferred; no fake working controls or completion claims were added for them.

For the existing checkpoint, final-SHA CI completion and the updated complete screenshot
inspection remain outstanding. The orchestrator owns the replacement specs, prompt/checklist,
STATUS/DECISIONS and subsequent audit; this report does not change them.

Before any production rollout: approved primary/India-region hosting; dedicated app-schema
DB role and authorized migration; TLS/Tunnel and trusted-IP boundary verification; Worker
origin/gateway secrets; Google OAuth client/redirect; verified Resend domain and free-tier
limits; backups and operational monitoring; arm64/1 GB footprint measurement; and real
production cookie/provider delivery checks. None were performed. Personal data is designed
for the primary API DB/Cloudflare only, never Mudit.

Primary dependency/protocol references checked on 2026-11-04:
[Spring Boot requirements](https://docs.spring.io/spring-boot/system-requirements.html),
[Boot 4 modularity/Flyway starter](https://spring.io/blog/2025/10/28/modularizing-spring-boot/),
[Google OIDC](https://developers.google.com/identity/openid-connect/openid-connect),
[Cloudflare Vite v2 declared secrets](https://developers.cloudflare.com/workers/vite-plugin/v2-beta/).
