# Owner account is admin-only

## Progress

- Branch `task/owner-admin-only`. The API is the guard (`313800e`). The Worker only routes (`f63b3c3`).
- No migration. No deploy. Nothing on Mudit's server.
- CI: the api workflow (including the connected Worker step) and the web workflow on the branch tip.
  Run ids are added here once those runs finish.

## What changed

`GET /api/auth/me` (and the other account views that use the same payload) now include `adminOnly`.
It is true only when the session account is the canonical `NAUKRI247_OWNER_ACCOUNT_ID` read through
`OwnerId`. Everyone else, including staff and a missing or invalid setting, gets false. For the owner
the same payload sets `profilePrompt` to false without writing `profile_prompt_ack_at`.

After password, Google or the two-step step, the account page sends the owner to `/admin`. A `next`
of `/admin` or `/admin/sections/<name>` is kept. Any other `next` is ignored. A signed-in owner who
opens `/`, `/accounts/welcome`, `/jobs`, `/jobs/<slug>`, `/profile` or `/tracker` gets 303 to `/admin`
with `Cache-Control: private, no-store`. A speculative prefetch of a job gets the existing empty 401
instead of the job page. Signed-out pages, including the public single-job preview, are unchanged.
Staff and ordinary accounts still use the job-seeker product.

The owner's header is Admin, Account settings and Sign out. Account settings keeps password, two-step,
backup codes, sessions and sign out. It hides email alerts, Jobs activity and Edit profile. Delete is
refused with 403 `owner_account` before step-up is consumed. The page says ownership is moved on the
server. The same refusal is on the shared erase path.

Job-seeker API routes return 403 `admin_only_account` for the owner and do not write. That covers
profile and résumé, search preferences and saved searches, matching, the jobs list and job actions,
tracker, email alerts, usage activity and the profile prompt. `GET /api/jobs/{slug}/preview` stays
open. Security routes such as sessions stay open. The email-alert sender does not claim the owner.
If a claim exists and the account is now the owner, the claim is cleared and nothing is sent.

Signup counts, DAU, WAU, MAU, saved-profile counts and email-alert counts leave the owner out.
Verified-account and sign-in activity totals still include the owner. Profile and alert counts are
two fields inside the existing `accounts` object. The Worker shows them as one note under the KPIs.
An older overview without those two fields still parses. The API and this Worker ship together:
an older Worker fails closed if `accounts` gains keys it does not know.

Changing `NAUKRI247_OWNER_ACCOUNT_ID` takes effect on the next request. No rows move. The previous
owner is an ordinary account again. The new owner's stored job-seeker rows stay in the database and
are not served while that account is the owner.

## How to run

No new command. The API tests run in the api workflow. The Worker unit tests and the browser file
run in the web workflow. The connected browser step runs `browser/owner-admin-only.spec.ts` when
`NAUKRI247_ACCOUNT_CI=1`. Without that variable the file skips.

## Tests

- `AdminOnlyOwnerIntegrationTest` — flag, owner change, each job-seeker read and write group for the
  owner versus an ordinary account and a staff account, unchanged row counts, delete refusal,
  signup / DAU / MAU / profile / alert deltas, and the alert sender skip.
- `http.test.ts` — owner 303s, prefetch, header, signed-out preview, and an `/admin/sections/` return path.
- `admin.test.ts` — profile and alert counts parse and render, and a payload with only one of them fails.
- `browser/owner-admin-only.spec.ts` — owner landing from sign-in, page redirects, header, hidden
  settings, and an ordinary account that still opens Jobs.

## Open

The profile and alert counts are new fields on `accounts`. Release them with this Worker. Do not
deploy the API alone onto the current production Worker.
