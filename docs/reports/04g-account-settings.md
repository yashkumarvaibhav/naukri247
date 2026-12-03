# 04g — Account settings and self-service deletion

2026-12-04. Branch `task/04g-account-settings`, based on `origin/main` at `78e766e`. Release C.

## Progress

- Implemented the API, Flyway V006, settings screens, privacy copy and CI coverage.
- GitHub Actions verification and production Worker captures are in progress.
- Implementation and CI only. The live checks below are for the authorized release operator.

## What changed

`/accounts` now opens Account settings. It shows the verified email and immutable username, the
Google link status, password, two-step verification, recovery codes and signed-in sessions.
The Delete account section is visually separate. Each password input uses its own Show/Hide control.

Sensitive changes use a 10-minute server-side grant bound to a session and one purpose. Email proofs
share signup/reset send quotas. When two-step is enabled, the user may prove the action with an
authenticator code or an unused recovery code. Password change also checks the current password.
Setting and changing a password keep the current session and revoke other sessions. Enrollment shares
signup's local QR, manual key and recovery-code generator. Recovery-code replacement invalidates the old set.

The delete endpoint checks exact username confirmation and consumes the grant in the same transaction
that deletes the identity and dependent app rows. There is no username tombstone. The transaction
records private resume object keys for removal, even if R2 is unavailable. Recent abuse counters
retain only the network hash, attempt time and outcome until the short-lived quota records are purged. The scheduled worker leases
due keys and retries failures about every five minutes. It emits a generic error and, when configured,
an ntfy notification for copies still queued after 24 hours. Work continues after the alert.
The queue stores object keys and scheduling timestamps. The browser clears account cookies and opens
`/account-deleted`. Backups age out under the existing retention policy.

## Verification

Run these from an isolated Actions runner, using the GitHub Actions fixtures and production Worker
build configured by [api.yml](../../.github/workflows/api.yml) and [web.yml](../../.github/workflows/web.yml).

```bash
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

## Release order

1. **Backup.** Use the existing [backup runbook](../BACKUP.md). Take a fresh encrypted app backup and
   record its successful manifest and checksum before installing the jar. Confirm the private backup
   bucket's lifecycle rule and the existing 7-day Azure restore points. Record the current Worker
   version and jar for rollback.
2. **API jar and Flyway.** Use the checksum-verified jar from the audited release SHA, following
   [RELEASE.md §5](../RELEASE.md#5-install-api-check-health-then-enable-the-tunnel). Start it with the existing private R2
   configuration. Set `NAUKRI247_NTFY_URL` in the protected API environment to the approved HTTPS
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
   Turn on two-step from Account settings, confirm a current authenticator code, and save the test
   recovery codes. Rotate them, check one old code fails, and check a replacement code works.
4. Open **Delete account**, complete step-up, and enter an incorrect username once. Confirm the account
   stays usable, then enter the exact throwaway username. Verify the success page, expired session on
   revisit, and availability of the username during signup. Check the privacy page's in-app path,
   fallback email and stated backup retention.
5. The authorized operator checks the throwaway's user and related app rows, pending codes and private
   R2 object are gone. If R2 had a transient failure, confirm the queue drains within 24 hours and
   contains no account identifiers apart from any legacy storage key format. Report counts and outcomes
   without recording object keys, recovery codes, passwords or private addresses in the audit.
