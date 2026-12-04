# 04g — Account settings and self-service deletion

2026-12-04. Branch `task/04g-account-settings`, based on `origin/main` at `78e766e`. Release C.

## Progress

- The audit of `36fb752` requested two step-up fixes and three UI changes. The fixes are complete
  and verified on this branch.
- API Actions passed on `c180150134b96ac9f83c6a4ed4898003f07892dc`. Web Actions passed on
  `8cd6ae12a22032ef3c7b490288b579e1664989df` for the re-audit. The connected fixture follow-up
  below records the subsequent CI verification.
- The connected fixture follow-up passed API and web Actions on
  `0cd7c7d9e9a6893dbc0d7f7a8586315acbb14608`, the latest commit touching the fixture or workflows.
- Release C and its live smoke checks are pending.

## What changed

`/accounts` now opens Account settings. It shows the verified email and immutable username, the
Google link status, password, two-step verification, recovery codes and signed-in sessions.
The Delete account section is visually separate. Each password input uses its own Show/Hide control.

Sensitive changes use a 10-minute server-side grant bound to a session and one purpose. Email proofs
share signup/reset send quotas. With two-step on, the API accepts only an authenticator or unused recovery
code and returns `400 factor_required` for email. The UI offers the factor route in this state. With two-step
off, the API accepts a fresh email code. Turning two-step on requires a `two_step_on` grant before displaying
the QR. The grant must remain valid during confirmation and is consumed atomically at finish. Enrollment shares
signup's local QR, manual key and recovery-code generator. Recovery-code replacement invalidates the old set.

Password change also checks the current password. Setting and changing a password keep the current session and
revoke other sessions. The sessions list displays last activity in IST and offers one sign-out action per session.
The after-delete page uses the settings layout and explains encrypted backup retention.

The delete endpoint checks exact username confirmation and consumes the grant in the same transaction
that deletes the identity and dependent app rows. There is no username tombstone. The transaction
records private resume object keys for removal, even if R2 is unavailable. Recent abuse counters
retain only the network hash, attempt type, time and outcome until the short-lived quota records are purged. The scheduled worker leases
due keys and retries failures about every five minutes. It emits a generic error and, when configured,
an ntfy notification for copies still queued after 24 hours. Work continues after the alert.
The queue stores object keys and scheduling timestamps. The browser clears account cookies and opens
`/account-deleted`. Backups age out under the existing retention policy.

## Verification

Run these from an isolated Actions runner, using the GitHub Actions fixtures and production Worker
build configured by [api.yml](../../.github/workflows/api.yml) and [web.yml](../../.github/workflows/web.yml).

```bash
# Read-only branch and CI verification
git diff --check 78e766e..HEAD
gh run list --branch task/04g-account-settings --commit c180150134b96ac9f83c6a4ed4898003f07892dc
gh run list --branch task/04g-account-settings --commit 8cd6ae12a22032ef3c7b490288b579e1664989df

# GitHub Actions
mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify

cd web
npm test
npm run typecheck
npm run build
npm run test:browser
node --experimental-strip-types scripts/check-private-output.ts
```

The API workflow also checks isolated database role permissions, the release jar, connected dev and
production Worker flows, saved jobs fallback and stopped-API behaviour. The deletion integration test
queries `information_schema` for foreign keys to `app.users` and requires a database cascade or a
covered explicit delete. A loopback S3 fixture tests failed object removal, retry, the 24-hour alert
state, and successful removal. Playwright exercises real settings routes on the built Worker using
synthetic accounts and loopback providers. Capture filenames start with `account-settings-`. The QR,
manual key and recovery code values are masked in the published captures.

### Results

- **API** passed 145 Maven tests with zero failures, errors or skips. Connected Playwright passed
  154 cases against the development Worker and 154 against the production Worker. The selections
  skipped 18 and 8 conditional cases respectively. The API role-isolation, release jar, saved-list
  fallback and stopped-API checks passed. [API Actions run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47226578174)
- **Web** passed 101 unit tests, type checking, production build, private-output checks, 16 preview
  browser cases and two production fallback browser cases. [Web Actions run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47226268104)
- **Captures** include the new email proof screen before the authenticator QR, the QR setup and
  recovery code acknowledgement, delete confirmation and the resized signed-out confirmation with
  the encrypted-backup note. Each was captured at 360 and 1440 CSS px. The bundle also has both
  settings themes at both widths. The browser test checked horizontal fit at 1920 CSS px. [Download 14 production captures](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47226578174/artifacts/15784134890)
- **Audit regressions** cover an active matching email code rejected with `factor_required` while
  two-step is on, successful TOTP and recovery proofs, a grant for a different purpose or session
  rejected at enrollment, grant expiry before confirm and finish, and consumption at successful
  finish. Browser checks cover the same route boundaries, IST formatting and the single
  current-session sign-out action.

The deletion queue was verified against the loopback S3 provider. Live R2 cleanup, the production
ntfy notification and the throwaway-account smoke remain release checks.

## Connected browser fixture reliability

The failing main run `47195282984` (attempt 1) showed a browser `ECONNRESET` at
`20:25:17 UTC` on 2026-12-03. PostgreSQL logged a deadlock for the fixture's `TRUNCATE` at the same
instant. An in-flight API request was waiting on `app.users` while the reset waited on
a lock that request already held. The loopback handler let the exception escape before
sending a response. [Failed job and PostgreSQL log](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47195282984/job/144571552051)

The CI server now drains active servlet requests before taking the reset lock. Normal
requests can still run concurrently. The startup step waits for the fixture's `/ready`
endpoint and the API bootstrap endpoint before starting Playwright. Reset requests and
responses send `Connection: close` to keep reset sockets out of the reuse pool.
The helper retries only ECONNRESET, ECONNREFUSED and socket hang up
with 100, 200 and 400 ms backoffs. The server returns HTTP 500 on a reset failure, and
the helper immediately fails on an unexpected status, timeout or assertion.

The CI-only retry contract check runs with
`node --experimental-strip-types --test browser/fixture-control.unit.ts` from `web/`.
It checks transport recovery, four-attempt exhaustion and immediate failure after an
HTTP error or unrelated exception.

API attempt 2 on `0cd7c7d9e9a6893dbc0d7f7a8586315acbb14608` passed all three retry
contract tests, 145 Maven tests and 154 connected browser cases against each Worker build.
Both widths passed the For you case that hit the deadlock in the cited run. The fallback and
stopped-API checks passed as well. Web Actions also passed on the same SHA.
[API attempt 2](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47243017530/attempts/2)
· [Web run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47243017470)

## Release order

1. **Backup.** Use the existing [backup runbook](../BACKUP.md). Take a fresh encrypted app backup and
   record its successful manifest and checksum before installing the jar. Confirm the private backup
   bucket's lifecycle rule and the existing 7-day Azure restore points. Record the current Worker
   version and jar for rollback.
2. **API jar and Flyway.** Use the checksum-verified jar from the audited release SHA, following
   [RELEASE.md §5](../RELEASE.md#5-install-api-check-health-then-enable-the-tunnel). Start it with the existing private R2
   configuration. The unreleased V006 was amended for the enrollment grant. Set `NAUKRI247_NTFY_URL` in the protected API environment to the approved HTTPS
   ntfy publish URL for off-host alerts. Verify V006 success and the health response's audited SHA
   and database reachability before switching the Worker.
3. **Worker.** Use the prebuilt Worker artifact for the same audited SHA and the existing manual
   release workflow. Record its version ID. Run the smoke checks below and record only redacted results.

Rollback follows the existing Worker and jar procedure. V006 adds tables and indexes and widens the
existing code-purpose constraint. Database restoration is disaster recovery. A pre-release backup can
contain accounts deleted afterward. Restore into a scratch environment and review deletion
reconciliation before any production cutover.

## Live smoke plan

1. Use a fresh disposable email and unique **throwaway** username, with a browser profile or private
   window reserved for this test. Before the destructive step, verify that the displayed email and
   username belong to the throwaway. Never delete the owner's account.
2. Create an identifiable test profile and default and named searches. Upload a synthetic resume
   with the private-copy box selected. Open a second browser session. Confirm **Sign out everywhere
   else** revokes it while the main session stays signed in.
3. Change the throwaway password after fresh email verification and confirm the new password works.
   Turn on two-step from Account settings. Verify a fresh email code before the QR appears, then confirm
   a current authenticator code and save the test recovery codes. Rotate them, check one old code fails, and check a replacement code works.
4. Open **Delete account**, complete authenticator or recovery-code step-up, and enter an incorrect username once. Confirm the account
   stays usable, then enter the exact throwaway username. Verify the success page, expired session on
   revisit, and availability of the username during signup. Check the privacy page's in-app path,
   fallback email and stated backup retention.
5. The authorized operator checks the throwaway's user and related app rows, pending codes and private
   R2 object are gone. If R2 had a transient failure, confirm the queue drains within 24 hours and
   contains no account identifiers apart from any legacy storage key format. Report counts and outcomes
   without recording object keys, recovery codes, passwords or private addresses in the audit.
