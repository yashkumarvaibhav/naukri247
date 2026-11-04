# 04a-s — canonical authentication origin and owned flow switching

Progress / handoff (2026-11-05): F1/F2 are implemented on `task/04a-account-core`.
The regressions were pushed first and failed for the audited reasons in Actions. Existing
API cancellation guarantees pass focused tests; no API runtime/schema change was necessary.
Final passing checks and screenshot inspection are recorded below before handoff. Independent
orchestrator audit remains required; no account merge or deployment is authorized.

## Scope and implementation

Verified the clean starting branch and exact approved base
`9b2353544c2f3df271c779efa9942c53d9a640e4` before edits. Read the full approved
`../codex-prompts/04a-s-auth-flow-fixes.md`, checklist, `../audits/04a-r-separate-auth.md`,
implementation AGENTS/current specs/reports and relevant Worker/API/test source. Continued
this branch without rebasing/merging. Accepted main remains `9a6e949`; other worktrees,
rejected `task/04-accounts`/Gemini and GPU work were not inspected or changed.

F1: `canonicalOriginResponse` runs before any Worker rendering, cookie issuance, private-job
validation or API forwarding, and also protects direct `forwardAccount` calls. Worker and API
share `NAUKRI247_PUBLIC_ORIGIN`, default `https://naukri247.tech`; CI explicitly uses
`http://127.0.0.1:4173`. Staging can use a separately configured HTTPS origin with its matching
API/OAuth callback. Never infer the public origin from incoming Host/forwarding headers.

Every served noncanonical origin, including www, workers.dev and enabled version-preview
URLs, redirects GET/HEAD to the fixed origin with 308, preserving path/query. The concatenated
fixed origin prevents `//` paths from becoming external hosts. Redirects have private/no-store
and no-referrer headers, no body/cookies, and no upstream lookup. This also covers callback GET:
Google state is consumed only after reaching the canonical cookie-bound callback. Alias
mutations return 403 without redirect/body replay/forwarding/cookies. Invalid configured
origins fail closed with 503. API exact Origin, PKCE/state/nonce and host-only cookies remain
unchanged. Job `next` values still pass the existing local job-path allowlist at canonical.
Enabled previews are aliases of the configured environment, not independent auth origins.

F2: entering signup while an owned reset/restricted-password-login flow is pending awaits a
POST of the exact flow ID to the existing CSRF/ownership-protected cancellation transaction.
Only success clears client state and shows username selection. A stale/cross-browser ID cannot
cancel a replacement flow. Failure shows a calm retry screen without revealing signup fields;
retry bootstraps the current server state. Normal signup/Google-stage refreshes still resume.
Cancellation deletes the abandoned flow/code and cascades pending claims/recovery setup,
while durable request/password/factor/claim admissions and consumed recovery proofs persist.
Reselecting a live signup username retains its original expiry and rotates its UUID as before.

Preserved: username-first email signup → credentials/confirmation → OTP → optional real TOTP/
recovery or Skip → automatic signin/profile nudge; password/Google signin; authoritative
opaque sessions; private job gates and fail-closed outages; accessible independent password
eyes; filters, server-only snapshot and release guard. No profile/parser/matching or later
account-settings expansion. API production classes/migrations, crawler, styles, renderer and
release scripts have an empty diff from the approved base.

## Expected failures before runtime repairs

Regression-only commit: `426d2bf3b5884e2ba2ea9b7f8b0666c3f0f89cce`.

- [Web expected-failure run 41923695658](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41923695658):
  **33 existing unit tests passed, three new origin regressions failed**. Aliases were served/
  forwarded instead of 308/403, and the configured canonical origin was ignored.
- [API/connected expected-failure run 41923695665](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41923695665):
  **37 API tests passed**, including three focused tests of the existing server cancellation
  guarantees. Connected browser: **12 existing cases passed, six new cases failed, four purpose
  skips**. Both widths remained on localhost after alias entry; reset→signup and factor→signup
  displayed username selection while bootstrap still returned the abandoned flow UUID.
  This reproduces F1 and F2 against the unfixed runtime, not a formatting/setup failure.
- That first CI commit temporarily formatted the new Java tests in Actions, uploaded their
  formatted source, and still ran the format gate/suites. The next commit imported that exact
  source and removed the temporary replace command. Final CI only checks formatting.

Repair commit: `95343d7fc626ae3ce724af54f6ab5cd97a7745c9`.

## Validation — Actions only

All builds, suites, migrations and browsers ran in GitHub Actions with existing isolated
Postgres 18, separate browser database, generated keys and test-bytecode-only fake email/OIDC.
No local suites/builds/browser/Docker/large installs, actual provider calls/credentials,
Mudit/VPN/Azure/DNS/email/resources, merge or deployment. Local work was source/docs editing,
lightweight reads, git/gh operations and downloaded-artifact/image inspection.

Exact CI commands (workflow setup supplies paths/flags and ephemeral configuration):

```sh
# Java 25 / google-java-format 1.37.0 in the Actions runner only:
java -jar "$RUNNER_TEMP/naukri247-java-format.jar" --dry-run --set-exit-if-changed $(find api/src -name '*.java')
mvn -B -f api/pom.xml verify
# Fail if FakeProviders/CiServer/AccountIntegrationTest occurs in the production JAR:
jar tf api/target/naukri247-api-0.1.0.jar
mvn -B -f api/pom.xml dependency:build-classpath -Dmdep.outputFile=target/ci-classpath
# Workflow starts CiServer (-Xmx384m) using the fresh isolated browser DB.
cd web
npm ci
npm run prepare:fixture
# Connected .dev.vars has API http://127.0.0.1:8788 and public http://127.0.0.1:4173.
sha256sum data/preview-snapshot.json data/snapshot-meta.json > "$RUNNER_TEMP/naukri247-snapshot-before-tests.sha256"
npm test
sha256sum --check "$RUNNER_TEMP/naukri247-snapshot-before-tests.sha256"
npm run typecheck
npm run build
node --experimental-strip-types scripts/check-private-output.ts
npx playwright install --with-deps chromium
NAUKRI247_ACCOUNT_CI=1 npm run test:browser -- --output=test-results/connected
# Workflow supplies setup/storage flags; then stops only the isolated API process:
npx playwright test browser/outage-session.spec.ts --project=desktop-1280 --output=test-results/outage-setup
npx playwright test browser/account-unavailable.spec.ts --output=test-results/outage
# Default web job: missing API and reduced motion, with canonical loopback .dev.vars.
npm run test:browser
```

Unit origin tests explicitly cover www/workers.dev/version aliases, GET/HEAD, API mutations,
callback paths/queries, staging/CI origins, invalid configuration, no upstream or alias cookies,
redirect safety and no canonical loops. The connected alias test uses the actual Worker
localhost alias, canonical 127.0.0.1, real test-only OIDC start/authorize/callback and job return;
it verifies the fixed callback URI and host-only initiating cookie, rejects alias mutation,
redirects the actual callback through the alias, and sanitizes an external intended destination.
No real Cloudflare/DNS/provider call is needed or claimed.

Connected reset/factor switching cases at both widths traverse credentials/OTP/completion to
the preserved filtered job return, refresh before/after switching, reject cross-browser and
stale cancellation, and assert no restricted session. A stale UUID submitted to the real API
also exercises the cancellation-failure/retry UI. API regressions additionally prove failed/
consumed email/recovery proofs cannot carry into the new signup, cancellation does not refund
quota/attempt records or restore consumed recovery, and reselection cannot extend claim expiry.
Existing auth races, rejection matrix, private jobs, outage and eye checks remain active.

## Passing CI and rendered evidence

First repair's [web run 41924053280](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41924053280)
passed **36 unit tests**, typecheck/build, matching before/after snapshot hashes, zero public
asset files and four browser cases (18 purpose skips). Its
[web artifact](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41924053280/artifacts/13367878705)
is retained for seven days. [The first repair API run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41924053211)
passed 37 API tests and reached the repaired flows; three new browser cases exposed test
sequencing races between the identically labelled security/profile Skip buttons. The next
commit waits for each distinct server-owned heading before clicking. Assertions remain intact;
no runtime relaxation was needed. It also adds a real stale-cancellation failure/retry check
and captures that new state at both widths. Final run/capture results follow below.


All repaired runtime and final browser-test source is validated at
**`919185f4b3a66199ec4144fc00fcdbf9f32bd62e`**. The subsequent completion commit updates
this report only; exact completion-head run URLs/SHA are in the final handoff (avoiding a
self-referential commit hash here).

- [API 41924728267](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41924728267):
  **37 tests, zero failures/errors**, fresh migrations, Java format gate and production-JAR
  fake-provider exclusion passed; **18 connected browser cases passed** at both widths,
  four purpose skips; **one valid-session setup and two stopped-backend cases passed**.
- [Web 41924728275](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41924728275):
  **36 unit tests passed**, typecheck/build/private output, preserved snapshot hashes and
  **four default browser cases passed**, 18 purpose skips. Public build asset files: **0**.
- [Crawler 41924728257](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41924728257)
  passed. Crawler source is unchanged.
- Seven-day artifacts: [connected/accounts/outage captures and HTML reports](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41924728267/artifacts/13367809921),
  [web unavailable captures/report](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41924728275/artifacts/13368906788),
  [API suite reports](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41924728267/artifacts/13368911724).
  [Expected-failure browser artifact](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41923695665/artifacts/13368710744)
  preserves the original six failures.

Downloaded/inspected evidence: ignored `out/04a-s-final/` and `out/04a-s-final-web/`.
There are **46 primary PNG captures** (excluding duplicated attachments/report images):
30 original account views + four new switch-credentials views + two new cancellation-retry
views + six home/browse/detail views + four unavailable/outage views. Compared with the 40 already inspected
04a-r captures, **31 are byte-identical, nine changed and six are new**. All 15 changed/new
captures were visually inspected in five labelled contact sheets; full-size credential/retry
views were additionally inspected. Hash manifest: `out/04a-s-capture-manifest.json`; contact
sheets: `out/04a-s-changed-sheet-1.jpg` through `-5.jpg`.

The views show intact mobile wrapping, complete credential controls and independent eye
buttons, contained long handles, masked generated QR/manual/recovery values, readable session
controls and the new calm cancellation-retry state. Changed existing images contain fresh
session timestamps, generated-secret mask/capture differences or homepage motion timing;
styles/renderer are unchanged. Browser assertions separately check no horizontal overflow,
state ownership, actual successful transitions, saved-job destinations and privacy.
All 31 identical images are accounted for by SHA-256 against the previous inspected set;
no local browser was run. The screenshots use fallback fonts as before.

Read-only local checks: `git diff --check 9b23535..HEAD` passed. The diff for
`api/src/main`, `crawler`, `web/scripts`, `web/src/styles.ts` and `web/src/render.ts` is empty.
All source changes are bounded to F1/F2 plus focused regression/configuration/docs support.

## Remaining limits

This is CI Chromium on 360px/1280px with external fonts blocked; it does not establish full
WCAG/phone LCP, real Google/mail delivery, live Cloudflare aliases/cookies or arm64/1 GB capacity.
Before rollout, independently verify matching Worker/API public-origin configuration and real
provider callback, primary/India-region hosting, reviewed DB role/migration, stable encryption/
pepper backup, TLS/Tunnel/trusted-IP, provider secrets/domain/delivery and monitoring/backups.
Those were neither changed nor exercised. Independent orchestrator audit, account merge and
publishing remain separate authorization steps. Main and the deployed public preview are unchanged.
