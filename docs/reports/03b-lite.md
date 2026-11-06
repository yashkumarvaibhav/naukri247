# 03b-lite — live jobs, lite (D-068)

Branch `task/03b-lite` from main `5d25d87`. 2026-11-06. CI only; nothing run on the laptop; no merge, no deploy,
no Azure / Cloudflare / Mudit's server changes.

## Progress (for a fresh chat)

- [x] `669c3ac` crawler migration 009 + Go test (crawler CI green).
- [x] `447d452` API `/api/jobs` + `/api/jobs/{slug}`, seed, integration tests, CI wiring (mvn verify green; browser
  step failed on the base's known `resume.spec.ts` no-sections test).
- [x] Cherry-picked main's two test-only fixes for that resume test (`ff03a2d`, `1108956` → `fe102ee`, `cc383e6`).
- [x] `b6361b8` website live list/job page + fallback, job-type filter and badge, unit and browser tests, docs
  (web unit: two assertion mistakes; api: `origin-alias.spec.ts` still opened the fixture slug).
- [x] `9616365` fixes (list notes escaped like every other copy; origin-alias returns to seeded job 9001):
  api / web / crawler all green; captures reviewed.
- [x] This report's final commit — exact-SHA CI listed below.

## What changed

**Data (crawler, LJ-1).** `crawler/internal/store/migrations/009_published_jobs.sql`: `jobs.published_jobs`
(`security_barrier`) = open India / India-remote tech jobs (an `IN` country code, remote scope india / apac /
worldwide, or `location_unknown`; at least one of the two known domains). Columns: id, title, company, domains,
locations, experience min/max, job_type, posted_at, `listed_at = COALESCE(posted_at, first_seen_at)`, apply_url,
description (the crawler's gzip text). Indexes on `jobs.jobs`: `(listed_at expr, id)`, `(job_type, listed_at expr, id)`,
GIN `domains`. `REVOKE ALL … FROM PUBLIC`; `GRANT USAGE ON SCHEMA jobs` + `GRANT SELECT ON jobs.published_jobs` to
`naukri247_api` only, inside a `DO` block that skips (with a notice) where the role doesn't exist.
Expired jobs are already deleted by the crawler, so every remaining row is open.

**API (LJ-2…LJ-4).** `Jobs.java` + `JobsController.java`:
- `GET /api/jobs`: needs a complete active session with the profile prompt answered (401 / 403 / 409 otherwise).
  Filters `q`, `field`, `ymin`/`ymax`/`unknown` (same overlap rule as the saved list), repeatable `type`
  (`full-time`, `internship`, `contract`, `part-time`, `apprenticeship`, `not-stated`). Newest first by
  `(listed_at, id)`, pages of 20, keyset cursors `after` / `before` (`<epoch-micros>_<id>`), `total`, `next`, `prev`.
  Invalid input → 400.
- `GET /api/jobs/{slug}` (slug = job id): card fields + `applyUrl` + `description` (gunzipped, control characters
  removed, ≤ 20,000 chars, `descriptionTruncated`). Plain text only. Anything that isn't a positive id queries id 0,
  so a broken jobs read is always a 503 rather than a misleading 404.
- Per-user one-minute windows (60 list / 120 job reads) → 429 + `Retry-After`; 3 s query timeout; same pool (4);
  errors answer `{"code":"jobs_unavailable"}` (503) with nothing logged. Gateway/CSRF/session filter unchanged.

**Website (LJ-5, LJ-6).** `web/src/live.ts` (strict, bounded JSON parsing; bad cards are skipped),
`accounts.ts` `readApi` (Worker-internal, cookie + gateway key, 4 s timeout; `/api/jobs` is **not** added to the
browser forwarding allowlist), `http.ts` live and saved views, `render.ts`/`filter.ts`/`labels.ts`/`time.ts`/`styles.ts`:
- After the unchanged `/api/auth/me` session gate, `/jobs` and `/jobs/<id>` read the API. Live lede "Live jobs from
  company career sites, newest first. …"; Previous/Next via cursors; "Showing 21–40 of N".
- Filters rail gains **Job type: Any type / Full-time / Internship**; cards show a job-type badge when stated; the job
  page adds a "Job type" row and "About the job" (escaped paragraphs, truncation / empty notes).
- Jobs read fails (503/500/400, timeout, bad JSON) → the packaged snapshot with "We can't reach our servers right now.
  You're seeing the saved list, updated X ago."; the type filter is paused with a note (snapshot has no types); a job
  not in the snapshot → calm "Job unavailable right now" (503). 401/403/409 from the jobs API fail closed (signin /
  welcome redirect); 429 → calm "Too many searches".
- Signed-out behaviour unchanged; a whole-API outage still fails closed at the session check (SPEC §3, D-045).

**CI.** `api.yml`: crawler login runs `naukri247 migrate` on the test DB (after the API role exists) and on the
browser DB (new `jobs` schema owned by the crawler) and `JobSeed` seeds the browser DB; `mvn verify` gets the
ephemeral crawler password to seed; new step revokes the view grant, runs `jobs-fallback.spec.ts` on dev and the
production build, then re-grants; `live-jobs.spec.ts` joins the production run; review artifact includes `live-*`
and `fallback-*` captures. `ops/verify-api-role.sql` now expects exactly USAGE + SELECT on the view.

**Docs.** SPEC §3a (LJ-1…LJ-6), RL-4/DM-1 wording; UX-SPEC 03b-lite notes + copy; TRACEABILITY 03b-lite rows;
RELEASE §4a (migration 009 by the crawler **before** the API release, grant check, rollback note) and smoke checks.

## Tests

- Crawler: `TestPublishedJobsView` (3 of 5 rows published; API role denied on jobs/companies/job_sources/crawl_runs,
  view writes, table writes, DDL); fresh-migration versions now `001,002,003,006,009`.
- API: `JobsIntegrationTest` (7) on CI Postgres with Azure-like roles, jobs seeded by the crawler login: paging +
  total + hidden rows, every filter (internships and not-stated included), bad input, session states, job page
  (text description, truncation, not-stated, 404s), live insert/delete, rate limit, grant/write denial.
  `GatewaySecurityTest` covers `/api/jobs*` without the key.
- Web unit: `http.test.ts` (fake API from the fixture; live list, API query mapping, cursors, fallback for every
  failure kind, fail-closed answers, escaped description), `filter.test.ts` (type/cursor parsing).
- Browser: `live-jobs.spec.ts` (dev + production, 360 + 1280), `jobs-fallback.spec.ts` (dev + production, 360 +
  1280), updated `preview` / `private-jobs` / `outage-session` for the 20-card live first page.

## CI evidence

Code SHA `96163651d0b9403d0766d8bf73e8f07d25219599`: api run `42154945567` success, web `42154945557` success,
crawler `42154945601` success. In the api run: `JobsIntegrationTest` 7/7, connected dev browser 52 passed
(6 skipped = the outage/fallback-only specs), production connected 52 passed (no skips), jobs-down dev 2 + production
2 passed, stopped-API outage runs passed, Java format check clean. The report-only commit after it re-ran the same
workflows; its run ids are in the final reply.

Earlier rounds: `669c3ac` / `447d452` api runs failed only on the base's `resume.spec.ts` no-sections test (same
failure on the crawler-only commit) — fixed by cherry-picking main's test-only commits `ff03a2d` and `1108956`.

**Captures reviewed** (production build, `naukri247-release-review-<sha>` artifact): `live-01-list` 1280 (20 cards,
newest first, Internship / Full-time / Contract / Part-time badges, no badge on not-stated, "Showing 1–20 of 24",
Next), `live-02-internship` 360 (Hide filters open, Job type radios, 2 internship cards), `live-03-job-dark` 360 and
`live-04-job-light` 1280 (Job type row, About the job, `<script>`/`<b>` shown as literal text, Apply button, footer
disclaimer), `fallback-01-list` 1280 (notice "…saved list, updated 2 days ago.", 14 fixture jobs, no badges),
`fallback-03-job` 360 (notice above the saved job, Apply link), `fallback-04-not-saved` 360 (calm "Job unavailable
right now"). No horizontal scroll (asserted in every capture), both themes, header/footer unchanged.

## Open issues / notes

- "API stopped → snapshot" is implemented as "jobs read failed after a valid session → snapshot". With the whole API
  stopped the session can't be validated, so SPEC §3 / D-045 keep the calm signin/unavailable flow (existing
  `account-unavailable.spec.ts`). Showing jobs without validation would contradict D-045; owner call if wanted.
- Cards show no badge when the type isn't stated (the job page says "Not stated"). Contract / part-time /
  apprenticeship filters exist in the API and by URL, not as radios.
- Text search is `ILIKE` over title/company/locations (no trigram index: the crawler role can't create extensions).
  Fine at today's few thousand jobs; the 50k latency test is deferred to full 03b.
- Rate-limit windows are in memory (one API process); a restart resets them.
- The approved release snapshot (`release/approved-snapshot.json.gz`, 2026-11-04) is the fallback; its ids are job
  ids, so saved job pages line up with live ones.
- Remote jobs with no city (e.g. seeded "Remote Go Developer", remote scope worldwide) still read "Location not
  stated" on cards — same as the snapshot UI today. A small follow-up: expose `remote_scope` in the view and label
  "Remote (India / APAC / worldwide)".
- Main now has migration 007 (02a merge). On merge, `TestFreshExtractionMigration` expects
  `001,002,003,006,007,009`.
