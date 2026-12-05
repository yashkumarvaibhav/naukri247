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

- 07-b resumed at `8bce653` after the audit identified lost work before dispatch and lock
  contention during provider I/O. `5704372` added the lease and handoff. Maven passed 163 tests,
  including 11 alert scenarios. The later push superseded the connected run.
  [Initial correction run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47578985058)
- `019b2ed` applied the CI formatting, added a check for the V009 reservation format and rejected
  calls to the dispatcher from an enclosing transaction. The full API task workflow passed,
  including both connected Worker builds. [Correction CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47579227449)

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

- A worker leases a due subscription for at most 25 seconds. The lease ends at the next IST
  or UTC day boundary if it comes sooner. It leaves the checkpoint and provider budget intact.
  A new worker can replace an expired lease and cover the same unsent window. The prior lease
  token cannot authorize a request after replacement or expiry.
- The handoff locks the owner in a short transaction with a three-second budget. It checks the
  current lease, consent, verified email, profile, effective default search and published listing
  eligibility. It commits the covered prefix, budget charge and daily reservation together.
  The resulting `reserved` delivery row marks an authorized attempt. Only the worker that receives
  the committed handoff can send. The provider call uses the authorized address and content in
  memory after the transaction and account lock have ended.
- Opt-out prevents subsequent handoffs. A request already authorized can still reach the
  provider or arrive in the inbox. The worker checks its start time before calling the provider
  and cancels attempts delayed by five seconds or past the daily cutoff. A crash at or after the
  committed handoff leaves a protected reservation because the worker cannot establish whether
  the provider received it. Future searches continue past that covered prefix.
- Definite provider rejection restores the same window after a one-hour cooldown if its consent
  and checkpoint still belong to that attempt. A late result records its outcome without rewinding
  a newer checkpoint or changing a newer subscription. Ambiguous results and failed settlement keep
  duplicate protection. Resend requests carry an opaque per-attempt idempotency key.
- Across workers, budgets allow up to 10 authorized attempts per UTC day and at least one minute
  between authorizations, with a one-hour shared cooldown after a provider rejection or uncertain
  result. The send uses a ten-second request timeout. At the cap, unsent work stays eligible for a
  later day. Check the approved Resend account's current limits before activation.
  [Resend quotas](https://resend.com/docs/api-reference/rate-limit) ·
  [Resend idempotency](https://resend.com/docs/dashboard/emails/idempotency-keys)
- Account-linked state lives in `app` on primary PostgreSQL and cascades on account deletion.
  The anonymous budget survives erasure. Auth cleanup prunes delivery records after 30 days.
  Delivery data contains account and attempt identifiers, timestamps and outcomes. The provider
  receives the current verified address and the plaintext digest. Service logs contain generic
  outcomes and the provider response body is discarded.

## Owner activation and rollback

Apply additive Flyway `V009` and `V010` with the exact audited API build during the separately approved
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
effect on startup. An already authorized or accepted provider request can still arrive. Existing consent,
checkpoints and the budget remain available for a later activation. If reverting the release,
use the prior approved API jar and Worker version per [the release runbook](../RELEASE.md).
Retain V009, V010 and the delivery records. V010 adds nullable private lease and checkpoint
columns. V009 delivery reservations remain protected on upgrade because their provider status
may be uncertain. Keep sending disabled on a rollback build and drain the new publisher before
replacing it. A later approved re-enable can reclaim expired planning leases.

## Original 07 CI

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

## 07-b CI

Code SHA `019b2ed4ecc6a6a37139b942e25e1dd717270c8b`. All builds and tests ran in GitHub Actions.
The standalone web source and workflow match the passing 07 code SHA `4fbc33f`. The new API run
also passed both Worker builds against the migrated synthetic database.
[API task run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47579227449)

- Maven verify passed 164 tests with zero failures, errors or skips, including 12 alert tests.
  The blocked-sender test completed `GET /api/auth/me`, `GET /api/jobs` and
  `PUT /api/account/email-alerts` under three-second HTTP deadlines while the sender stayed
  blocked. After opt-out and an IST rollover, the old claim and the new work could not authorize
  another send. [Surefire reports](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47579227449/artifacts/15957364452)
- The CI formatter output matched all 73 committed Java files byte for byte.
  Local verification used `git diff --check 8bce653..HEAD` and Actions artifact inspection.
- Fresh schema migration, API-role isolation, the tracker and mobile/desktop connected suites,
  the jobs-only outage drill and the stopped-API drill passed. The account settings screenshots
  come from the production-mode Worker with synthetic accounts.
  [Connected browser evidence](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47579227449/artifacts/15957827461)
  · [Settings screenshots](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47579227449/artifacts/15958825154)
