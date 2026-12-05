# 07 Email alerts

## Progress

- 2026-12-06. Started from Release F `13dee53` and spec commit `0fd27b5` on `task/07-email-alerts`.
- `6640a7a` added private consent, matching and reserved delivery. `d62cb96` added Account settings and synthetic integration tests.
- The first web run passed on `d62cb96`. The API run exposed a stale migration-count assertion and a synthetic cleanup foreign key. [Web run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47574673603) · [API run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47574673596)
- `d4ff40c` corrected both fixtures. The web run and all 159 Maven tests passed. Actions cancelled the superseded API run during the connected browser phase on the next push. [Web run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47574998500) · [API run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47574998527)
- `7eab1e9` applied the remaining CI formatting and checked the manage-alerts sign-in return and missing-address pause.
  Web and all 159 Maven tests passed. The connected browser trial found that the signed-out manage
  link opened the profile prompt after authentication on both mobile and desktop. The next commit
  honors the Account settings return so a person can reach opt-out with an incomplete profile.
  [Web run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47575287776) · [API run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47575287779)
- `4fbc33f` corrected the sign-in return. Both task workflows passed at that SHA, including the
  development and production-mode connected browser suites. Production delivery awaits owner approval.

## Behavior

Account settings shows Email alerts off by default. A signed-in account with a verified address
and complete matching profile can turn them on. Opt-out also works when a prerequisite has
changed. The digest links to Account settings and preserves that destination through sign-in.
`GET` and `PUT /api/account/email-alerts` require the account session. Writes use the existing
Origin and CSRF rules. Alert delivery has a separate flag, `NAUKRI247_EMAIL_ALERT_DELIVERY`,
which defaults to false. The settings card can save consent and explains when delivery is paused.

The API uses the saved default search when one exists. A reset returns the account to the same
profile-derived defaults used in For you. The digest reuses the published matching view, hard
filters, visibility records and the Strong band, including a stricter saved minimum score. Newness
uses the immutable canonical ID checkpoint and the crawler's `first_seen_at` opt-in boundary.
Canonical inserts allocate IDs under the crawler write lock. The scan covers currently published
IDs in ascending order, so a run can resume at the exact prefix it covered. An employer posting date
can predate the first crawl. Updating an already covered listing keeps its canonical ID.

The publisher processes one due subscription per 15-second tick, scores up to 256 candidates per
pass and includes up to 20 public listing titles, companies and canonical links. Work past either
cap stays eligible for later days. Empty scans advance the covered prefix and send nothing.
Account or profile pauses preserve the prior checkpoint. The first scan can run on the opt-in day.
Later scans become due at midnight IST or after a known rejection cooldown. Quota exhaustion keeps
the oldest untouched subscriptions at the front of the next available window.

## Delivery and failure policy

- A database transaction guards overlapping claims and reserves the IST day and covered prefix.
  The dispatcher re-reads the current account and verified email, consent, profile, default search and
  published listing eligibility. It holds the account row lock through the provider call to serialize
  opt-out and identity changes at dispatch. A provider request has a ten-second deadline, and a
  reservation is dispatchable for at most 25 seconds and only on the same IST and UTC days.
- Resend reuses the verified account sender. Digest requests carry an opaque per-attempt idempotency
  key. The application records provider acceptance and the covered prefix. Definitive request
  rejection restores the prefix for retry after a one-hour pause. Ambiguous outcomes and crashes
  after reservation consume the reserved prefix to avoid sending a possibly delivered digest again.
  The account can receive newly eligible listings on later days. Stale reserved and uncertain
  attempts remain closed to replay and can be counted privately for operations.
- Digests spend at most 10 attempts per UTC day across workers, with a minimum minute between
  reservations and a one-hour cooldown for provider errors. This leaves 90 slots from a
  100-send UTC daily allocation for account security mail and other usage if that allocation
  still applies. At the cap, demand can carry into the next day. Use the approved Resend account's
  current limits before activation. [Resend quotas](https://resend.com/docs/api-reference/rate-limit)
  · [Resend idempotency](https://resend.com/docs/dashboard/emails/idempotency-keys)
- All account-linked state lives in `app` on primary PostgreSQL. Account deletion cascades to
  both alert tables. The anonymous budget survives account erasure. Auth cleanup prunes delivery
  records after 30 days. Delivery records contain attempt and account IDs, timestamps and outcomes.
  The provider receives the current verified address and
  the plaintext digest. Its response body is discarded. Service logs contain generic outcomes.

## Owner activation and rollback

Apply additive Flyway `V009` with the exact audited API build during the separately approved
release. Leave the delivery flag off through release verification. Before approving activation,
check the verified sender and shared provider quota, confirm security email headroom, and account
for the oldest-due backlog at a maximum of 10 attempts per UTC day. The existing Resend sender
and API jobs grants cover activation. During the separate activation,
set `NAUKRI247_EMAIL_ALERT_DELIVERY=true` in the private API environment and restart the service.
Observe aggregate attempt counts and outcomes by IST day on the primary database, and check the
existing security mail path. Keep operational checks to counts and generic outcomes.

```sql
SELECT ist_day, outcome, count(*)
FROM app.email_alert_deliveries
WHERE ist_day >= (current_timestamp AT TIME ZONE 'Asia/Kolkata')::date - 7
GROUP BY ist_day, outcome
ORDER BY ist_day DESC, outcome;
```

To stop dispatch, set the flag to false or remove it and restart the API. The kill switch takes
effect on startup. An already accepted provider request can still arrive. Existing consent,
checkpoints and the budget remain available for a later activation. If reverting the release,
use the prior approved API jar and Worker version per [the release runbook](../RELEASE.md).
Retain V009 and the dispatch records so a later rollout keeps its duplicate protection.

## CI

All builds, database checks and browser tests used GitHub Actions at code commit
`4fbc33f50094efe5cb8f338e2e020383bddd9989`. Local verification used
`git diff --check 0fd27b5..HEAD`, Actions status and artifact inspection.

- **Web.** `npm test`, type checking, the build and private-output check, release-policy checks,
  and the sealed empty Worker build passed. Playwright passed 22 preview tests and four cold-cache
  production tests. The isolated preview run skipped 178 cases that use a connected or
  fault-injected API. [Web Actions run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47576620928)
- **API tests.** `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify`
  passed 159 tests with zero failures, errors or skips, including seven alert integration tests.
  API-role isolation, fake-provider exclusion from the production jar and committed Java formatting
  also passed. [API Actions run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47576621070)
  [Surefire reports](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47576621070/artifacts/15956313910)
- **Connected browsers.** The development and production-mode Worker runs passed the real settings
  flow against the synthetic API. The cases check the sign-in return, incomplete profile guidance,
  opt-in, reload persistence, inline save failure and retry, and opt-out at 360 px and 1440 px.
  The tracker smoke, jobs-only outage and stopped-API drills passed in the same workflow.
  [Connected browser reports](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47576621070/artifacts/15957366639)
  · [Account settings screenshots](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47576621070/artifacts/15957037316)
