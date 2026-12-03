# 05d — Search preferences

2026-12-04. Branch `task/05d-search-preferences`, based on `6e84ee7`.

## Progress

- V005, the private search endpoints, and the For You controls are implemented. API and web
  CI passed on `f8e3f5d935f845c8e27c8470feadeb79844ce17c`, the latest commit that touched either gate.
- The first API attempts exposed fixture assumptions about the Flyway migration count,
  experience copy and account-row deletion. The new cascade test removes the fixture's
  existing session and security-log references before deleting its account row.
- The initial Worker typecheck exposed a DOM and Worker type declaration conflict. The
  controls now use the existing ranked view's node methods. The final typecheck passed.

## What changed

In signed-in Jobs, open **For you**. **Your search** describes the active filters with one
**Edit** control per line. The chips above the ranked list remove filters immediately.
The matching request starts again at the first page on chip removal, filter apply, a
search switch or reset. Paging within a search keeps the existing signed cursor, filter
digest, profile version, ordering and expiry rules.

**Save as my default** persists the current filters, including any cleared profile-derived
values. Until then, the default follows the complete saved profile. **Reset to my profile**
clears the saved default and selects the current profile-derived search. It confirms
before discarding unapplied or unsaved edits. The **Saved searches** picker creates,
switches, updates, renames and deletes up to five named searches. It shows a limit message
when all five slots are used. The selection and drafts live in the open For You view.

Search writes leave the profile document and version intact. The profile still supplies
skills, qualifications and scoring context. Match pills sit in the top-right of every
ranked card. A zero-to-zero employer range reads **0 years** and year ranges use an en dash.

### SF-4 coverage

- **Available** — Field (both fields together or one field at a time), one or more target
  sub-domains, employer experience range, include fresher-friendly, include or hide unknown
  experience, job types (including apprenticeship), work modes, locations, remote openings
  available from India, hide unknown location, posted within 1/3/7/30 days, minimum employer
  salary in INR per year, hide unstated salary, include/exclude companies, must-have skills
  and minimum match percentage.
- **Other matching controls** — qualification eligibility from the saved profile, relocation
  as a scoring preference, and Show more to include matches below 40%. The education switch
  checks available degree, branch, graduation batch and grade evidence against the profile.
- **Deferred** — standalone seniority, shift, education level, graduation batch, notice
  period, no-bond, and internship stipend filters. The field selector reuses the API's
  both-or-one model.

### API and data lifecycle

- `GET /api/search/preferences` reads the library and profile-derived filter values.
  `PUT /api/search/default` saves the default with a version and filters.
  `DELETE /api/search/default` takes the version and returns fresh profile-derived filters.
- `POST /api/search/saved` takes a name and filters. `PUT /api/search/saved` takes an ID,
  a version and a name or filters. `DELETE /api/search/saved` takes an ID and version.
  The API uses 0 for a missing default and returns `409 search_conflict` for a version
  mismatch. The session locks the owner during writes, including first-save and name/cap
  checks. Named rows are compared case-insensitively after trimming. Names are limited
  to 60 characters.
- Requests use the active session and existing signed-in profile gate. Mutations require
  the application origin, session CSRF token, and an 8 KiB JSON body. The matcher validates
  filter fields and values. Saved filters leave room in the matching body for a page cursor.
  The search routes admit up to 60 reads and 24 writes per account
  per minute. The Worker only forwards the six method/path pairs above. Bodies carry private
  names, IDs, versions and filters. Responses are `private, no-store`.
- V005 creates `app.search_preferences` on the primary database. Deleting the owner row
  cascades to its saved default and named searches. The product's account-deletion flow
  and data export are still future work. Search state is kept out of signed-out pages,
  URLs, local/session storage and shared caches.

## Verification

All builds, tests and captures run in GitHub Actions. The API workflow runs Maven verification
against the CI Postgres 18 fixture and tests the dev and built Worker against that API.
The web workflow runs unit tests, type checking, the Worker build, browser tests and
private-output checks.

```bash
git diff --check 6e84ee7...HEAD
gh run list --branch task/05d-search-preferences --event push \
  --json headSha,workflowName,status,conclusion,databaseId,url

# CI API gate
mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify

# CI web gates, from web/
npm test
npm run typecheck
npm run build
npm run test:browser
node --experimental-strip-types scripts/check-private-output.ts
```

The API fixture checks CSRF, rate limits, the JSON cap and validation, concurrent admission
at the limit, duplicate names, stale writes, owner isolation, search deletion and profile
independence. The connected browser suite exercises the actual Worker and API. It checks
the search UI, cursor resets, the match pill alignment and no horizontal overflow. The
production-connected workflow saves the chips, summary, picker, limit and reset
confirmation in dark and light at 360 and 1440 CSS px. It also checks the layout at 1920 CSS px.

### Final evidence

- **API** — 138 Maven tests passed. The database-role and jar checks passed. The connected
  dev and production Worker suites each passed 148 browser cases. The saved-list fallback
  and stopped-API scenarios passed. [API workflow](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47180503635)
- **Web** — 101 unit tests, type checking, the Worker build, the browser gates and
  private-output checks passed. [Web workflow](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47180503887)
- **Captures** — Verified all 20 requested filenames and their 360 × 900 or 1440 × 900
  PNG dimensions. The screenshots use the production Worker and synthetic CI accounts.
  [Production screenshots](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47180503635/artifacts/15764891762)

The task diff passed `git diff --check`. The added-line scan for private keys, GitHub/OpenAI
tokens, AWS access keys and credential-bearing URLs found zero matches. The laptop was used
to edit files, run Git and inspect CI evidence. Only the task branch was pushed.

## Release order

1. Back up the primary Azure PostgreSQL database and verify the restore point.
2. Install and start the API jar. Flyway applies `V005__search_preferences.sql` to the app schema
   on startup. Confirm API health, the release SHA and successful V005 migration before proceeding.
3. Release the Worker from the same verified candidate. Smoke-check an authenticated For You
   session and the private search endpoints.

The task branch has no production release. MA-8 outage snapshots and the MA-9 live-server latency
measurement remain open.
