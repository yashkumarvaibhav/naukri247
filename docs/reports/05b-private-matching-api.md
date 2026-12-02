# 05b — private on-demand matching API

2026-12-03. Branch `task/05b-private-matching-api`, starting at `2fcba66`.

## Progress

- Migration 014 adds the matching projection and its least-privilege grant. The deployed 011 and 012 files and the All jobs, detail, and signed-out preview paths are unchanged.
- The API, synthetic two-account tests, and cap fixture are implemented. GitHub Actions applies the migration to its own Postgres databases.
- This branch has no web changes, Cloudflare cache, saved-search records, alerts, or release changes.

## Request contract

`POST /api/matching/jobs` accepts a JSON object up to 8 KiB. Use the same Worker gateway header and active session cookie as All jobs, plus the existing application origin and session CSRF token for POST. The session must have cleared the first-sign-in profile prompt. The saved profile must pass the current PR-5 completion checks. The endpoint is read-only except for the normal session refresh. It derives the user from the session and reads that account's profile via the API's existing database login. Every response carries `Cache-Control: private, no-store`.

Start with `{}` or `{"filters":{…}}`. To continue, resend the filters and include the response's `next` string as `cursor`. The API rejects URL query parameters, unknown fields, duplicate JSON keys, and extra JSON documents. Lists accept up to 40 strings of up to 160 characters, deduplicate and sort. Matching uses canonical role IDs, normalized job type and location strings, and the existing skill aliases.

- With no overrides, the search uses the saved roles, job types, work modes, locations, relocate preference and remote-India preference. It uses 0 through the effective full-time experience rounded up and capped at 60. Supplying either `experienceMin` or `experienceMax` replaces both defaults. A missing or null end is open. An empty list clears its saved default for that search.
- Other filters are `field` (`software_it`, `hardware_electronics`, or all), `fresherFriendly`, `hideUnknownExperience`, `hideUnknownLocation`, `mustHaveSkills`, `minimumMatchPercent` (0–100), `educationEligibility`, `includeCompanies`, `excludeCompanies`, `postedWithinDays` (1, 3, 7 or 30), `minimumSalaryInr` (annual employer minimum), and `hideUnstatedSalary`. Arrays other than the saved preference lists default to empty. Other toggles default to false.
- `showMore: true` includes jobs below 40%. It starts a fresh search when changed. `hasShowMore` indicates that an otherwise eligible candidate was hidden on that snapshot by the default band floor.

The response has `jobs`, `next` (null at the end), `snapshotCount`, `snapshotAt` (UTC), `narrowed`, `hasShowMore`, and `newJobsAvailable`. Each card adds `subdomains`, `workMode`, `fresherFriendly`, `pay`, `stipend`, `matchPercent`, `band`, and `reasons` to the usual All jobs card fields. The nullable compensation objects carry `min`, `max`, `unit`, and `basis`. Reasons carry up to three matched and two missing job skills, plus experience, location, and role lines. They may be null if the listing details changed enough to invalidate the original explanation. Experience reasons omit the search's numeric bounds and the exact difference from the search range.

| HTTP | Code | Client handling |
|---|---|---|
| 401 | `signed_out` | Use the existing sign-in flow. |
| 403 | `gateway_required`, `csrf`, or account/session refusal | Apply the equivalent existing Worker auth handling. |
| 409 | `profile_prompt`, `username_required` | Run the existing onboarding step. |
| 409 | `matching_profile_required` | Offer profile completion and All jobs. |
| 409 | `matching_profile_changed`, `matching_filters_changed` | Clear the old cursor and start over with the current filters. |
| 410 | `matching_snapshot_expired` | Refresh from the first page. Idle expiry, eviction and API restarts have the same behavior. |
| 400 | `invalid_cursor` | Discard the cursor and offer a fresh search. |
| 400 / 413 | `invalid_matching_filters`, `experience_order`, `matching_request_too_large` | Keep the filter UI open and show an actionable validation message. |
| 429 | `too_many_searches` | Observe `Retry-After` and retry in place. |
| 503 | `matching_unavailable` | Use an in-page retry and keep the All jobs option. |

## Selection and paging

- Migration 014 derives eligibility from `jobs.published_jobs` and also excludes past apply-by dates using the India calendar. It exposes only typed facts. The crawler owns the view and grants the API role SELECT. No underlying jobs table, raw `details`, description, or write grant is added.
- SQL applies the hard filters before selecting the newest 20,001 eligible listings. Java reads the batch with a streaming cursor. It prepares profile skills once, scores at most 20,000 candidates, applies the score threshold and band floor, then groups by band while preserving descending listing freshness and descending ID inside each band. The extra row only sets `narrowed`. The SQL selection uses `COALESCE(posted_at, first_seen_at)` as listed freshness. An explicit posted-within filter uses the stated posted date.
- An unmarked legacy 0–1 range has unknown employer years. Marker-backed 0–1, other usable ranges, and one-sided bounds keep their employer-year semantics. A validated title estimate can affect the score and explanation only. When must-have is active, every selected alias group must occur in the listing's recorded required or preferred skills. Empty skill evidence stays eligible with that filter off. Optional education eligibility is applied in SQL from the typed degree, branch, batch and grade facts.
- A snapshot holds ranked IDs, one score byte per ID, and validation metadata in private API process memory and is valid for 30 minutes. Expired entries are discarded on snapshot access or insertion. It is capped at 64 snapshots globally and four per account. Ranking and paging share two in-flight slots and use per-account rate limits. The stored payload has no profile document, raw preference list, card or reason. Cursors are signed for the account and validated against the normalized filter digest and saved profile version.
- Each page seeks through the stored order and rechecks that jobs are open and still pass the SQL filters. It skips missing rows and tops the page up to 20 when possible. The snapshot count is the original ranked count. New jobs stay out of existing pages. The arrival flag checks hard-filtered listings against first seen time and the highest eligible ID observed in the initial database snapshot. A late commit with both an older first-seen time and a lower ID can wait until the next explicit refresh. The flag does not score arrivals.
- The cursor returns 410 after process restart or snapshot expiration. The client starts a fresh search. Two API instances would each hold their own snapshots. This slice targets the current single API process.

## CI and fixture scale

All builds, formatting, tests and fixture database work run in GitHub Actions. Laptop checks use Git and read-only Actions inspection.

```bash
git diff --check
gh run list --branch task/05b-private-matching-api --commit "$(git rev-parse HEAD)"
gh run view <api-run-id> --log-failed
```

The existing API workflow runs the following suite against Postgres 18 after the crawler migrations.

```bash
mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify
```

The scale test inserts 20,005 synthetic company jobs. Broad search reports a 20,000-job snapshot and `narrowed: true`. Location and a one-day posted window reduce that fixture to two jobs, with `narrowed: false`. This verifies the cap and narrowing path. The 800 ms MA-9 target remains unmeasured on the free servers.

At behavior commit `098473a`, the [shared-pool API run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46986280665) produced passing Surefire reports for all six matching HTTP tests, both snapshot limit tests, 20 scorer tests, 13 existing jobs tests, and five production-gateway tests. [Crawler](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46986280523) and [web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46986281358) passed at that commit. The [branch Actions history](https://github.com/yashkumarvaibhav/naukri247/actions?query=branch%3Atask%2F05b-private-matching-api) and the exact-commit command above resolve the three receipts for the final branch tip.

The initial [crawler run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46984448223) applied 014 and exposed an outdated exact migration-list assertion. The initial [matching integration run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46985787807) passed the six matching cases, then exposed a CI connection-pool limit. The jobs suites now share one Spring test context within the existing six-connection limit.

## Web handoff

1. Add the signed-in Matching view and Your search summary. Send edits through the private POST contract and keep them independent of the profile. Keep All jobs available to users who have skipped or have an incomplete profile.
2. Render the returned bands, percent and compact reasons. Handle missing reasons after listing edits. Use the selected card's reasons in the detail panel and the existing detail API for the description and apply link.
3. Append pages using `next` with identical normalized filters. Clear the cursor and results on sign-out or account switch. Reset paging for filter changes, profile saves and the Show more action. Handle 400, 409, 410, 429 and 503 in the view.
4. Show **New jobs — refresh** when the API reports `newJobsAvailable`. Refresh explicitly without reshuffling the old list while the user is scrolling. When `narrowed` is true, explain that matching used the newest 20,000 eligible jobs and offer posted-within and location controls.
5. Keep matching data out of URLs, browser storage, shared caches, and anonymous output. MA-8 saved outage data, saved searches, alerts and production rollout remain separate follow-ups. Apply 014 using the crawler migration process before enabling any future release of the endpoint.
