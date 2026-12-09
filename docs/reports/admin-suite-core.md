# Admin suite wave 1 — API core

## Progress

- Branch `task/admin-suite-core`. Migration `031_admin_core.sql`, role SQL, admin mode, roles, audit,
  owner controls, support actions, public announcement and job report, and Postgres tests are in this
  branch. Catalog and crawl HTTP routes are wave 2.
- Not merged, not deployed, and not run on Mudit's server.
- The role script looks the new tables up in the catalog. It does not resolve `jobs.*` names,
  because that admin cannot use the jobs schema. Migration 031 applies the grants.
- JSON hashing uses the Jackson 3 mapper (`tools.jackson`). A failed unlock is `Opened.none()`,
  because a record cannot have a static method and an instance method with the same name.
- API run `48218261089` on `f8c9b27` passed the Java suites and the API role proof. The same run
  failed in the connected Worker step: `/admin` still treats `401 admin_mode_required` as signed
  out, so the existing owner-dashboard browser checks do not see the AD-1 page. That page is owned
  by `task/admin-suite-web`.

## What changed

- `crawler/internal/store/migrations/031_admin_core.sql` adds the AS-9 tables, including `admin_controls`
  with the two pause keys. The API role can INSERT and SELECT `admin_audit_events` and cannot update or
  delete it. The crawler role can SELECT `admin_controls`.
- `ops/api-role.sql` and `ops/verify-api-role.sql` record the same grants for a database that already
  has the role.
- `AdminGuard` is the only admin gate: separate cookie, TOTP unlock, backup codes, 15-minute idle,
  8-hour absolute life, step-up, lockout, CSRF header, and session revocation when the regular session
  goes away.
- `AdminPermissions` holds the four roles. `AdminSuite` implements staff, approvals, pause, settings,
  announcements, lookup, delivery events, suspension, pilot invites and privacy requests.
- `GET /api/admin/overview` still returns the AD-1 body. It now requires an open admin session and
  `dashboard.read`.
- `GET /api/announcements/active` and `POST /api/jobs/{id}/report` are public. The report route requires
  a signed-in account and stores only the reason and an optional note.
- Digest sending checks `digest.enabled` and `digest_scheduled`. Signup checks
  `pilot.invite_only_signup`. Jobs activity checks `jobs_activity.enabled`.

## How to run

GitHub Actions runs the API tests on this branch. Locally, do not start Postgres or Maven verify on the
laptop. Push the branch and read the `api` workflow.

## Tests

`AdminSuiteIntegrationTest` checks every wave-1 admin route for the owner, support, privacy, catalog,
crawl_ops and an account with no grant. It also checks audit rollback, idle and absolute expiry,
revocation, step-up, unlock lockout, suspension, masked lookup, and that admin responses do not contain
planted résumé, profile, saved-search, preference, match or tracker values. Announcement approval,
privacy export, the pilot gate, digest pause and the activity flag are covered in the same class.

## Open issues

- Catalog and crawl routes, and their approval executors, are wave 2.
- A lost authenticator plus lost backup codes is an operator action. See `docs/RELEASE.md`.
