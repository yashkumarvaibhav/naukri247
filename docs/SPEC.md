# naukri247 — technical spec

**Display copy (D-051, 2026-11-05):** the service users see is **naukri24x7**.
All page titles, header/visible copy, privacy copy, email subject/body and authenticator
issuer/label use this name; see BRAND §6. Domain, email addresses and internal identifiers
stay naukri247. Both names are reserved usernames.


_v0.1, 2026-11-02. Owner: Yash. Read with `docs/UX-SPEC.md` (what users see), `docs/BRAND.md` (look and feel)
and `AGENTS.md` (rules for agents). Requirement IDs (CR-, DM-, PR-, SF-, MA-, AU-, TR-, WE-, SE-) are referenced by
prompts and audits; record where each is implemented and tested in `docs/TRACEABILITY.md`. Open points are in
`docs/QUESTIONS.md` — if something here is unclear, ask, don't guess._

## 1. Product in one paragraph

naukri24x7 collects **tech jobs in India and remote jobs open to India** from every company career site and hiring
system it can reach (LinkedIn/Indeed/Naukri only through legitimate routes, later), refreshes them 3 times a day,
removes duplicates, and deletes jobs as soon as they close. Each user builds a **profile** (by hand or from a parsed
resume), keeps **search preferences** separate from the profile, sees jobs ranked by a visible **match %** with
"why this job", and tracks jobs they applied to (status, referrals, notes) for 6 months after the job closes.
Everything runs on free tiers.

## 2. Where things run

| Part | Where | Notes |
|---|---|---|
| Crawler (public jobs, plus the limited MA-15 projection for match-judge only) | Crawler server, with optional MA-15 inference at Modal in the European Union | Outbound only. May disappear any time: nothing user-facing depends on it. |
| Database | Azure Database for PostgreSQL 18, free tier (B1ms: 1 vCore, 2 GB RAM, 32 GB) | Region East Asia (Hong Kong). D-061 (2026-11-06): launch from here; no India move before launch (revisited only if a free Oracle Hyderabad server lands; DPDP cross-border rules re-checked at the launch gate). See QUESTIONS Q-01. |
| API — Spring Boot (accounts, profile, resume parsing, matching, tracker) | Azure free Arm VM (B2pts v2, 2 vCPU, 1 GB) behind a Cloudflare Tunnel — proposed, QUESTIONS Q-02 | No open web ports. |
| Website | Cloudflare Workers + static assets on `naukri247.tech` | Job data is gated by live API session validation; generic landing remains available during auth outages. |
| Files (resumes) and backups | Cloudflare R2 (private bucket) — see §13a | Users' data never on Mudit's server; public job-data backups may also be kept there. |
| Tests | GitHub Actions | Never on the user's laptop. |

**Languages (D-010, chosen by the user 2026-11-02):** **Go** for the crawler and any later public-data workers on
Mudit's server (single static binary, built there). **Java (current LTS) + Spring Boot is the main backend** — the
whole API the website talks to, on Azure:
accounts and security (Spring Security), profile, resume parsing in-process (Apache PDFBox for PDF, Apache POI for
DOCX), search, matching and tracker. **TypeScript** for the website on Cloudflare Workers. Database migrations are
plain numbered SQL files (the Go crawler owns `jobs`, the Spring Boot app owns `app`). The API must fit the 1 GB
server: tuned JVM (heap ≤ ~384 MB, virtual threads) or a GraalVM native image built in CI.

## 2a. Releases and the live pilot (RL-) — D-047 / D-048, added 2026-11-05

Every user-visible part goes live at `naukri247.tech` for the owner's review after its audit (D-047). The first
live release is the accepted accounts + manual profile build. **Sign-up is open** during this pilot (D-048);
the database stays in East Asia until Q-01's move before broad launch.

- **RL-1 One release candidate.** A release is one audited git SHA. The API jar and the Worker are built from
  that SHA in GitHub Actions; the release records the SHA, the Worker version ID and the jar's SHA256.
  The Worker release refuses to upload unless the live API reports the same SHA and is healthy.
- **RL-2 Test what ships.** Connected browser checks also run against the **production build** of the
  Worker (not only the dev server), because the page scripts are generated at build time.
- **RL-3 API only through the Worker.** The API listens on `127.0.0.1` behind a Cloudflare Tunnel (no open
  inbound ports). In production every `/api` request must carry the Worker's gateway key; requests without it
  are refused before any account logic runs. A health/version endpoint reveals only the build SHA and whether
  the database is reachable.
- **RL-4 Database role.** The API uses its own login that owns only the `app` schema (Flyway runs V001+ at
  start). In `jobs` it has read-only access to the crawler's `jobs.published_jobs`, `jobs.catalog_status`,
  `jobs.published_matching_jobs`, `jobs.published_coverage_boards` and `jobs.catalog_activity` views
  (LJ-1, LJ-7, LJ-8, LJ-12 and §8). Migration 043 adds column-level SELECT on
  `jobs.published_ready_matching_jobs` (the 040 matching columns) and
  `jobs.published_matching_status.complete`. The private table and maintenance functions
  stay under crawler ownership. The staged 048 rollout permits only the column and function privileges
  in §4. Use the [staged role procedure](reports/posting-dates-site.md#rollout-and-rollback).
  Role SQL in the repo uses placeholders for passwords.
- **RL-5 Privacy notice (SE-3, first part).** A plain `/privacy` page linked from sign-up and the footer:
  what is stored, where (Azure East Asia, Cloudflare; email via Resend; Google only if the user picks it),
  that nothing is sold or used for ads, and that users can delete their account from Account settings
  → Delete account (AU-10). Keep `privacy@naukri247.tech` as a fallback for deletion and privacy requests.
  State backup retention: Azure automatic restore points for 7 days
  and our encrypted nightly account/profile backups in private Cloudflare R2 storage in Asia-Pacific for
  up to about 8 weeks (14 daily + 8 weekly copies), with a bucket rule deleting anything older than
  70 days; removed records may remain until backups age out.
  The resume notice must match the storage setting: read in memory, nothing saved before confirmation,
  and an optional private R2 copy in Asia-Pacific only when storage is configured (enabled in production)
  and the user opts in (off by default); copies are deletable;
  otherwise discard the file after reading. Sign-up states that creating an account accepts this notice.
  D-061: the notice states the East Asia (Hong Kong) location and "If our hosting region changes, we will update
  this notice first." (no promise to move to India before launch).
- **RL-6 Rollback.** Worker: roll back to the previous version ID (currently public preview `71644a0a…`).
  API: keep the previous jar and restart it. Migrations are forward-only and additive, so the previous jar
  still works on the newer schema. The runbook states the exact commands.
- **RL-7 Runbook.** `docs/RELEASE.md` lists, in order, what the owner/orchestrator does on Azure, Cloudflare,
  Google Cloud and Resend, the deploy order (database role → API → health check → Worker secrets → Worker),
  smoke checks with expected results, the rollback steps and where each secret lives.
- **RL-8 Pre-release fixes from audit 04b.** Warn before leaving the profile editor with unsaved changes;
  tidy the completion copy (no "0 … unknown duration" line at zero; spacing in error states).

## 3. Never show an error page (WE-1)

**2026-11-04 user revision: jobs require a verified account session.** The Worker must validate
an authoritative API session for every `/jobs`, job detail and job-data response. Anonymous,
invalid/expired/revoked, locked/deleting and restricted signup/username/TOTP flows receive no
job HTML or metadata; redirect to separate signin with a safe same-origin intended job/search
path. D-064 (LJ-9) is the one exception: a visitor with no session cookie may open a single
`/jobs/<id>` and see that job's title and company only. Finish mandatory auth/onboarding and the profile prompt acknowledgement before the full job.
Missing/unreachable API fails closed with a calm signin/unavailable flow. Never unlock jobs from
an arbitrary cookie or serve cached job data without current server validation. The public home
may show generic explanation and aggregate counts, but no individual snapshot samples, company/
posting metadata or embedded job payloads. The public Coverage page has its own company-only
directory and aggregate job totals (LJ-12). This supersedes the previous public-browsing/outage
fallback rule for the new build; filtering and the release guard remain unchanged.


If the identity API or database is unavailable, show the calm signin/unavailable flow without
individual job data. The generic landing remains available. A missed/failed crawl can be hidden
from authenticated users by the saved snapshot only after current session validation succeeds.
Mudit's server is never in the path of a user request. Future cached personalized lists (MA-8)
cannot bypass this authentication gate.

The page behind a mail's "Turn off job alerts" link (`/alerts/off`, AL-5) is public. The Worker draws it without
asking the API or looking at a session. If the API can't be reached, the page says so and offers another try.

## 3a. Live jobs, lite (LJ-) — D-068, added 2026-11-06

Today's jobs UI reads live from the database. LJ-13 supplies the private outage catalog. The signed-in job panel and
share controls are in (U-13, D-052): `/jobs/<id>` still uses the LJ-3 read and LJ-5 fallback, and paints that job
beside the current list (full screen below 960px). From 960px a labelled divider drags left or right to resize that detail and keeps both sides usable (D-071). Hide results collapses that list and its filters in place; the selection, query, scroll position and divider width stay. The detail toolbar is Show/Hide results, Share, Open job in new tab, and Back to results. The title and company lead, with a compact Apply beside them from 960px and on the next line below that. The description scrolls in its own area inside the panel. Share is a small menu anchored to its button: Copy link, the device share sheet where the browser has one, then WhatsApp, LinkedIn, X, Facebook, Telegram and Email. Every shared link is the canonical origin plus `/jobs/<id>` only. Open job in new tab asks for `layout=job`, which draws the standalone frame and does not read the results list. Choosing a job paints "Loading this job" immediately and keeps the results mounted; a newer choice aborts the previous fragment. An ordinary fragment failure stays on the page with "This job didn't load. Try again." A confirmed closed job says "This job isn't open any more, or the link is out of date." and does not offer Try again. A rate limit says "You're searching very quickly. Please wait a minute, then try again." and Try again repeats the fragment. The session check and the job read run together; a signed-in list read for filters and paging does the same. Private and saved fields are written only after the session and profile checks succeed, and a list read is not started without a session cookie. Filters and paging update the results in place and show "Loading jobs" while the read is pending. Without JavaScript they use the GET form and page links. The theme control paints the other theme immediately and stores `naukri247_theme` with the same-origin preference POST, before any account lookup. If that save fails, the page says "This theme couldn't be saved. It will reset when you leave this page." That POST still redirects when script is off. Rapid theme clicks are saved in click order. The signed-out single-job preview is LJ-9 (D-064), including a `layout=job` visit. Sign-in from that visit, including an expired session, returns to the same job with `layout=job`. Shared links stay the canonical `/jobs/<id>` with no `layout`. Still deferred: facet counts.

- **LJ-1 Read-only view.** Crawler migration `009_published_jobs` creates `jobs.published_jobs`
  (`security_barrier`): open India / India-remote tech jobs (CR-5: an `IN` country code, remote scope india / apac /
  worldwide, or `location_unknown`; at least one known domain) with id, title, company, domains, locations,
  experience range, `job_type`, `posted_at`, `listed_at = COALESCE(posted_at, first_seen_at)`, apply URL and the
  gzip description (CR-7). Migration `011_published_job_facts` appends a typed
  projection: India pay (`pay_min` / `pay_max`, `pay_unit` `INR/year` or `INR/month`, `pay_basis` `ctc` or `fixed`),
  stipend (`INR/month`), `foreign_pay`, `employer_numeric_experience`, `experience_months_min` /
  `experience_months_max`, and `suggested_min` / `suggested_max` / `suggested_label`. India pay and stipend
  require matching jobs columns and archive values with explicit units. Suggested years require null filter-year
  bounds and no employer numeric experience in the archive. Filter-year bounds are unchanged. The view still
  does not expose `details`. Migration `012_published_work_mode` adds the detail-only work mode when the canonical
  column and archived API/rules value agree at high or medium confidence. The API receives the mode and whether it
  came from the description. Migration `016_published_fresher` appends `fresher_friendly` and `fresher_reason`
  to the same view. The flag comes from jobs extraction v3 (D-084), and the reason comes from
  `details.fresher_friendly_reason.value` when the flag is true and the value is `low_experience_minimum`,
  `internship`, `early_career_title`, `entry_level_eligibility`, `freshers_can_apply`,
  `graduate_eligibility`, `eligible_batch`, `apprenticeship` or `no_experience_required`. Otherwise
  the reason is null. 016 keeps the 012 eligibility rule and view grants and has
  no dependency on 013 (catalog status) or 014 (matching). Indexes are `(listed_at, id)`,
  `(job_type, listed_at, id)`, and GIN `domains`. `naukri247_api` has `USAGE` on schema `jobs` and
  `SELECT` on `jobs.published_jobs`, `jobs.catalog_status` (013), `jobs.catalog_activity` (028),
  `jobs.published_matching_jobs` (014), `jobs.published_coverage_boards` (022), and
  `jobs.published_job_vectors` and `jobs.published_job_vector_state` (039, MA-12).
  Apply 013, 014, 016 and 018 with the crawler (`naukri247 migrate`) before installing the API jar
  (`docs/RELEASE.md` §4a and §4b). Apply 028 before the jar that reads `jobs.catalog_activity` (§4c).
- **LJ-2 `GET /api/jobs`** (signed in: complete active session and answered profile prompt, else 401 / 403 / 409).
  Filters: `q` (≤200 chars, up to 8 words, each must appear in title, company or a location; `%`/`_` literal),
  `field` (`software_it` / `hardware_electronics`), `ymin`/`ymax` 0–60 and `unknown=0` (the saved-list overlap rule),
  `type` (repeatable: `full-time`, `internship`, `contract`, `part-time`, `apprenticeship`, `not-stated` = anything
  else). `fresher=1` keeps Fresher-tier jobs and `fresher=early` keeps both tiers, that is up to 1 year (MA-5,
  D-180). Old `fresher=1` links therefore get the stricter list. Omission or `fresher=0` leaves that filter
  off. Any other value returns 400 `invalid_fresher`. The flag predicate combines with the other filters
  and applies to both the total and the cursor page. Use LJ-14 order with 20 per page. Opaque keyset cursors
  `after` / `before` carry the order key and ID. A legacy timestamp cursor restarts at the first page.
  The total counts all visible matches before the cursor restriction, even for an empty page.
  Read both in one statement. CI checks the three-second limit with 20,000 extra jobs for two words
  and separately for field, fresher tier and job type together.
  Keep LJ-15 membership, source choice, filtering, totals and page facts in one
  read-only repeatable-read snapshot. Optional 056 prepares public LJ-2 filter fields
  and LJ-14 order, verified and discovery keys. Run `prepare-browse` every five minutes
  as the crawler and after matching checks with apply. Evaluate inclusive deadlines
  on the statement's India day. Replace affected IDs and creation peers from current
  publication in the request until refreshed. Both MA-6 modes use the same keys.
  Read actual page facts, confirmations and LJ-15 membership in the page statement.
  With 057, use unexpired prepared IDs for unchanged candidates only. Intersect
  the journal with candidate IDs and check those changes against current publication.
  Read 051 on a structural change or when preparation cannot certify membership.
  Never store account choices in this projection.
  See [inputs and rollback](reports/prepared-order.md). Set `NAUKRI247_PREPARED_ORDER=off`
  and restart to disable. Target less than 800 ms per prepared search including
  count in the 100,000-job Actions fixture. On the live catalogue target under
  500 ms alone and under 1,500 ms each with three simultaneous searches. In CI
  require at most 60,000 shared blocks per prepared search in the 41,853-job fixture.
  If disabled, unavailable, incomplete or over the change limit, use the existing query with
  the MA-6 ready switch, installation, grants and completeness check. The ready
  projection excludes past apply-by dates and can normalize years to unknown. Use LJ-2
  facts for missing published IDs and uncertain experience bounds when years matter.
  Without ready data, filter published jobs directly. Compute LJ-14 keys once independently
  of filter selectivity. Target less than 1.5 seconds per ready search including totals
  on the 100,000-job Actions fixture.
  Return `jobs`, `total`, `next`, `prev`. Bad input → 400.
  Each signed-in card includes boolean `fresherFriendly`, nullable `fresherReason`, nullable
  `fresherTier` (`fresher` / `early_career`), and nullable ISO
  timestamp `lastCheckedAt` (LJ-11).
- **LJ-3 `GET /api/jobs/{slug}`**: slug = the job id. Card fields plus `applyUrl` (the employer link; the Worker
  shows it only for public https URLs), `description` (gunzipped plain text, control characters removed, at most
  20,000 characters, `descriptionTruncated`) — always text, never HTML; the Worker escapes it into paragraphs.
  The same read adds the 011 projection: `payMin`, `payMax`, `payUnit` (`INR/year` or `INR/month`), `payBasis`
  (`ctc` or `fixed`), `stipendMin`, `stipendMax`, `stipendUnit` (`INR/month`), `foreignPay`, `experienceMonthsMin`,
  `experienceMonthsMax`, `suggestedMin`, `suggestedMax`, and `suggestedLabel` (exactly `Naukri24x7 suggested` when
  shown). The private detail prefers the employer's original month bounds. An unmarked legacy 0–1 year bucket
  has null year bounds on detail and suppresses suggestions. The list keeps the stored year bounds and does not
  select the detail projection. Unknown or hidden ids → 404.
- **LJ-4 Limits.** Gateway key, Origin/CSRF and session rules as RL-3 / AU-; per-user fixed one-minute windows: 60
  list and 120 job-page reads (429 + `Retry-After`); 3 s statement timeout; the existing pool of 4; no query text,
  user or SQL in logs.
- **LJ-5 Website.** After the usual session check (§3), `/jobs` and `/jobs/<id>` call the API from the Worker
  (`/api/jobs` is not a browser route). If the jobs read fails or answers badly, the Worker can show the private saved
  catalog (LJ-13) with "We can't reach our servers right now. You're seeing the saved list, updated X ago." Only rows
  that meet LJ-11's confirmation cutoff can be shown. A job missing from the eligible saved list shows a
  calm "Job unavailable right now" page. Session answers (401 / 403 /
  409) fail closed like `/api/auth/me`; 429 shows a calm "Too many searches" page. If the whole API is down the session
  check fails first, so §3's signin/unavailable flow applies (no jobs without current validation). A single job
  with no session cookie is LJ-9 instead of this check.
- **LJ-6 Job type in the UI.** Filter "Job type: Any type / Full-time / Internship" (other values work from the URL);
  a job-type badge on cards when stated. The job detail shows the job type when known. The snapshot has
  no job types, so in the saved list the filter is paused with a note.
- **LJ-9 Shared job preview (D-064).** `GET /api/jobs/{slug}/preview` is gateway-only: the RL-3 key, no session and
  no visitor cookie. It runs `SELECT title, company FROM jobs.published_jobs WHERE id=?` and returns only those two
  fields. A non-numeric slug still queries id 0. An empty result is 404 `not_found`; a failed read is 503
  `jobs_unavailable`. Unknown, hidden or withdrawn ids → 404 `not_found`. Preview rate limits are separate from signed-in list and detail windows: 60 per client and 1,024 overall each minute, remembering at most 256 clients. Each check scans at most those 256 slots (429 + `Retry-After`). The client
  address is `X-Naukri247-Client-IP` only when the gateway key matches, otherwise the API connection address. No query
  text, user or SQL in logs. `/api/jobs` and `GET /api/jobs/{slug}` stay signed-in, and the preview path is not on the
  browser forwarding allowlist.
  The website shows that preview only for `/jobs/<id>` when no session cookie is present: title, company, naukri24x7
  branding, the footer disclaimer, `noindex`, and Open Graph title + company (`og:description` is the company name,
  not the posting). "Sign in to see the full job and apply" (and Sign up) return to that exact job and open it in the signed-in panel. The jobs-list `from` is the same context the panel uses: supported filters and the page, with any other parameter omitted, and a repeated parameter is not a list. Sign-in keeps that context only when the original assembled return still fits in 500 characters; otherwise the job path is kept and the panel returns to `/jobs`. The same destination is used when an expired, locked, onboarding or unanswered-prompt session is redirected. No description, location, pay, employer Apply link, other jobs, or saved-snapshot fallback. A presented
  session that is active and complete still gets the signed-in panel. Expired, invalid, locked and onboarding
  sessions still redirect to sign-in (welcome, if the profile prompt is unanswered) and receive no preview HTML.
  If the preview read fails, the page is a calm "Job unavailable right now" with no job fields.
- **LJ-10 Experience level in the UI (03i, D-084, D-180).** One **Experience level** control (Any / Freshers /
  Early career) uses `fresher` absent / `1` / `early` in the signed-in list's GET form and in-place navigation.
  The card chip and job fact show the tier, and the fact adds the validated reason. The saved list pauses this
  filter with a note. A results refresh never changes the field being typed in (UX-SPEC §5). See UX-SPEC
  03i for labels and empty states.
- **LJ-7 Catalog freshness (02d, D-086).** `GET /api/stats` takes `updatedAt` from the one-column
  `jobs.catalog_status` view. It is the finish time of the latest unfiltered crawl to complete at least half
  of its scheduled boards. An untruncated success or a 304 completes a board even when there are zero
  new listings. Failed and truncated boards count toward the scheduled total. A scoped, limited, empty,
  cancelled or below-threshold pass leaves the last qualifying time in place. Housekeeping keeps the last
  qualifying row beyond the usual 14-day retention. Rows predating migration 013 stay null.
  Coverage (`GET /api/coverage`) and the outage export keep reading this timestamp. It is not the
  homepage activity age. The signed-in saved-list notice uses the actual export time from LJ-13.
  `GET /api/stats` reads the counts, `updatedAt`, `activityAt` and `liveUntil` in one statement.
  The four counts are one aggregate over `jobs.published_jobs`. `activityAt` and `liveUntil` come
  from `jobs.catalog_activity` (migration 028). The response stays aggregate: counts and timestamps
  only. A database that has not applied 028 still returns the counts and `updatedAt`, with
  `activityAt` and `liveUntil` null. Other read failures keep the last good payload from the same
  IST day. A failure after midnight does not return the previous day's totals. The in-memory
  cache is 15 seconds, and concurrent misses share one refresh. A cached `liveUntil` is omitted
  once the API clock passes it, even when the cache entry is still fresh.

- **LJ-8 Homepage catalog activity.** While a catalog-writing crawl holds an unexpired lease, the hero
  says “Live · scanning employers”. The lease is one row per run in `jobs.catalog_leases`, started,
  renewed and cleared from `crawl.Run`. Scheduled crawls and limited or manual production runs take a
  lease. File-only verification, a JSONL run, an empty schedule slot and a failed start do not leave
  one. Finish and cancellation delete only that run's row. A crash or a stalled heartbeat stops
  renewing the 75-second expiry, so the badge ends at `liveUntil`. One run ending does not hide
  another run whose lease is still valid. Heartbeats are about every 25 seconds and also delete other
  runs' expired rows.
  When nothing is live, the hero says “Last catalog activity … ago”. That time is the newest committed
  successful company-board scan (`jobs.boards.last_ok_at`, including HTTP 304 and rows already stored)
  or a real change to the public catalog: a visible job edit, a closure of a job that was published,
  or a real change to the published employer roster. Source expiry records that publication before
  the last source is removed and keeps the public closure time in that same transaction.
  Hidden-only edits and deletes, a failed or
  truncated check, a no-op roster sync and a rolled-back transaction do not. The roster writer stamps
  `jobs.coverage_roster.changed_at` only when the published boards change.
  An API that does not send the activity keys keeps the older “Updated X ago” line from `updatedAt`
  and never says Live. A cached copy of that older payload stays on the older line, including on an
  edge-cache hit. When the keys are present and both times are null, the hero says catalog
  activity is temporarily unavailable instead of relabelling the qualifying sweep.
  The Worker reuses the same aggregate read for about 15 seconds and serves `GET /home/catalog` on
  the same origin. That response is counts, timestamps and status only, `private, no-store`, and it
  does not forward a visitor cookie. A visible homepage refreshes about every 30 seconds, and not
  more often than every 20 seconds, including when the tab becomes visible again. The open page also
  clears the badge when its own clock passes `liveUntil`, without another fetch. A hidden tab does
  not poll. A homepage opened from the saved list uses that same poll. When the aggregate returns,
  it replaces the saved-list sentence and the counts. If the refresh cannot be read, the page keeps
  the last calm line.

- **LJ-11 Source confirmation and visibility (D-088, D-091).** Migration 018 adds `last_checked_at` to
  `jobs.published_jobs` from the newest `last_seen_at` across each job's sources. Migration alone
  preserves the eligible feed and returns null for `lastCheckedAt`. The backfill commits its publication
  marker with the source timestamps. Once that transaction commits, the view includes only jobs confirmed
  within seven IST calendar days, including day seven. Migration 023 (D-100) extends a source on a Workday
  board to 14 IST calendar days, including day 14. The newest source inside its own window supplies
  `last_checked_at`. The date advances at read time. All jobs,
  matching candidates and cursor pages, keywords, detail and public preview, and aggregate counts inherit
  this rule. Individual confirmations from incomplete lists (CR-17) use the same windows.
  A stale job returns the existing 404 for an unlisted job. A new confirmation can republish the
  same ID. Signed-in cards and details expose `lastCheckedAt` and show “Last checked N days ago” on
  days four through 14. Only Workday jobs reach days 8–14. Public previews retain the LJ-9 projection. Stats caches and ranked snapshots
  expire at the IST day boundary. The private fallback evaluates per-job `lastCheckedAt` with the seven-day cutoff because saved jobs do
  not record their hiring system. Null confirmation is ineligible.

- **LJ-12 Public coverage (D-060, D-093).** The shared footer links to `/coverage`. The Worker reads
  gateway-only `GET /api/coverage` without forwarding session cookies. The JSON contains a unique company
  total, a directory of company display names and hiring systems, counts of active boards per system,
  aggregate visible-job counts (all, full-time and internship) and the latest qualifying catalog
  timestamp from `jobs.catalog_status` (LJ-7). The response has no individual job fields or
  per-company job counts. The Worker does not forward browser calls to the origin endpoint.
  Company counts use seed domains as the identity, while the directory exposes display names only.
  A company with multiple boards contributes once to the company count. Each active board contributes
  once to its system count. A listing that still passes LJ-11 counts toward the overall job totals,
  including one whose only source board has since been paused.
  Migration 022 creates a read-only projection of the active configured roster. An unfiltered
  database-backed crawl using the configured seed file replaces it atomically. Paused, held and
  removed boards stay outside that directory and board counts. The historical boards and source
  records still supply job confirmation evidence. Scoped runs, alternate seed files and JSONL
  exports leave the roster in place.
  The Worker reuses the public response at the edge for five minutes and can show a dated saved
  copy during an outage on the same IST day. Before the first roster publication or when no eligible
  copy exists, the page shows the methodology and a retry link. The cache stops counting old
  snapshots at IST midnight. Rendered HTML follows the normal private/no-store shell policy.

- **LJ-13 Refreshable outage catalog (14g).** Export a versioned minimal job projection
  from `jobs.published_jobs` with the actual export time, the qualifying refresh timestamp from
  LJ-7 and each row's `lastCheckedAt`. Refresh after qualifying scheduled crawls without requiring
  a new Worker or API release for each export. Publish a complete validated version atomically.
  Take the leading prefix in LJ-14 order up to 20,000 jobs and 8 MiB
  of UTF-8 JSON including the envelope. For a bounded subset only, include `partial: true`
  in the v1 envelope. Keep `jobCount` equal to the records actually saved. The API and
  Worker accept the original five fields or the same fields with that exact marker.
  Append a subset notice on saved lists and details. A failed, interrupted, invalid or
  older export must leave a newer valid version available. Reject
  unknown schemas, malformed timestamps and invalid payloads. Protect live snapshots with private
  server-side storage and keep them out of source, public CI artifacts, static assets and logs.
  Public CI uses authored fixture data. Retain the owner-only exact-SHA release and rollback checks.
  Read this catalog for signed-in browse/detail only after a current valid session and an eligible
  jobs-read failure under LJ-5. Reapply LJ-11's saved-list cutoff at read time. Show the dated saved-list
  notice only when serving eligible rows. Missing or unusable data uses the existing calm empty or
  unavailable result. Browse and its side list require a successful read of the account's hidden-job IDs.
  An unavailable or malformed lookup leaves the list unavailable, and an explicit session denial closes
  the response. Before publishing, validate the complete Worker row contract. Use a shared Unicode
  whitespace rule for text, default blank required labels and omit blank locations. Signed-out previews retain the separate LJ-9 response. Public landing statistics
  and coverage use only their permitted aggregate or directory fields.
  From migration 040 onward, export only rows with `NOT resolved_tech`. This excludes every
  job shown through the hidden tech switch even while the switch is on. Keep the normal hold
  revision and file digest checks, including fallback to a validated, fence-bound copy during
  simultaneous jobs and revision read failures. Authentication and hidden-ID checks still apply.

- **LJ-14 Publication evidence (2026-12-27).** Signed-in All jobs, For you, detail, tracker
  list and entry, and the dated outage copy expose `publication` with `kind`, `source`, `value`,
  `precision` and `approximate` from §4. Use `date_value` or its exact `date_period` when null.
  India days apply to instants, legacy timestamps and original discovery. A written
  employer day keeps its encoded UTC calendar date. A literal YYYY or YYYY-MM has
  `approximate=false` and an observed age has `approximate=true`. Neither kind of period
  carries a timestamp. Weeks always indicate an approximation. Reject malformed evidence.
  Show discovery for known edits, missing evidence, a later calendar day, or an instant
  or unknown stamp later than discovery even within one India day. Never compare an encoded
  literal midnight to the discovery clock. Tracker rows without public evidence return null.
  Preserve the signed-out title/company boundary.
  The existing nullable `postedAt` carries only a confirmed effective timestamp. A legacy
  timestamp retains `legacy.posted_at` only when the companion permits it. A null live fact
  can have a private exclusion. Missing evidence alone never proves publication.
  On a rules version change, recheck unchanged JSON-LD, Phenom and careerpage details
  when the source has a raw stamp, no live fact and a Workday sibling. On partial
  boards remember completed unproved detail reads per signature and rules version.
  Require fresh publication evidence under the same India-day and repost checks.
  Do not publish fallback dates as structured `datePosted` or search metadata.

  Require `date_kind='posted'`, a non-null `effective_posted_at`, no approximation, late day or
  creation cluster, and the corresponding positive eligibility flag. Check these independently
  of `newness_eligible` so a stale or inconsistent flag alone can never qualify a row. Order confirmed postings first
  by descending effective timestamp, then other evidence by descending display period with
  less precise prefixes after their more specific dates. Break ties by descending numeric ID.
  Sort before the SQL cap and in the saved list. No age changes match percentages or catalog health.
  Roll out the API with the existing Worker first, then the updated Worker, then the corrected
  writer. The updated Worker requests `X-Naukri247-Publication: 2`. Absent, unknown or earlier
  reader versions receive the strict ten-field row. Keep the v1 envelope and accept old files.
  Both representations share the hold fence and have individual response digests.
  Upgrade old data at the next successful export without changing the qualifying refresh timestamp.

- **LJ-17 Application closing day (054).** At each statement, use the calendar day in
  Asia/Kolkata. An accepted EX-30 `jobs.apply_by` before that day excludes the opening
  from LJ-1 and the LJ-14 companion before grouping, counting, filtering or paging.
  Apply this to lists, employer totals, details, shared previews, matching, alerts and
  the outage catalog. Keep the whole closing day. Null supplies no exclusion. No crawl,
  sweep or deletion is required. An extension or removal restores the same ID subject to
  every other gate. Keep the private saved or tracked snapshot as for LJ-16, without
  starting closure retention. Keep existing EX-30 evidence rules for incomplete reads.
  For LJ-13 bind the exported deadlines to the private publication fence. Filter each
  representation and tracker fallback at read time, including after an offline restart.
  A changed deadline invalidates the fence and group cache. Check pre-054 files against
  current publication before use and upgrade on export. See [rollout](reports/closed-by-date.md).

- **LJ-16 Posting age (2026-12-31).** Before LJ-15 grouping, exclude each opening whose
  latest defensible posting day is strictly earlier than the India calendar day minus 365.
  Keep day 365. Count only visible siblings. Use LJ-14 accepted evidence, including the
  day of an Online since at least bound. Take the final day of a month or year. For ages in
  days or weeks use the stored upper day from the original observation. Ignore rejected dates
  and discovery as age evidence. Apply this to the public catalog, search, counts, coverage,
  employer pages, matching, shares, details and exports. Use ordinary unpublished-link behavior.
  Migration 052 installs a disabled policy for review. After enablement, check new and corrected
  evidence in the writer transaction and sweep even unchanged jobs before recording a completed
  crawl. Finalize duration, metrics, board outcomes and catalog eligibility before the sweep.
  If it fails (including missing 052), still save the normal run record, write the unchanged
  requested JSON report and print all summary lines. Log the sweep failure separately, exit
  nonzero and retry on the next crawl. Hold and release only the automatic reason under
  the job writer lock. Preserve other
  exclusions, source reads, identity, discovery, dates, alert inputs and CR-9 expiry behavior.
  Disable and release in one transaction. See [preview and rollback](reports/old-jobs.md).

- **LJ-15 Identical openings.** In signed-in All jobs, For you and the eligible saved copy,
  keep one card for openings with the same company ID, title after lowercasing and collapsing
  runs of punctuation and whitespace to one space (keep `+` and `#`), set of stored locations and exact stored
  description hash. Require a nonempty description. Migration 051 exposes only public member IDs
  through a column-granted view. C, C++ and C# remain distinct.
  Share only public IDs across API requests. All jobs reads current families with the page keys
  in its count statement. Other readers use IDs in
  representative order without tracker preference. Refresh on a changed catalog
  timestamp or after five minutes. One caller reads the view while others use the last
  complete copy or individual results on cold start. Missing access or a failed read
  yields individual results. Retry without restarting the API. Check publication,
  account visibility, filters and saved or tracked choices independently on each request.
  The scheduled saved export reads membership inside its own consistent snapshot.
  Each opening retains its own ID, link, facts, publication, actions and report history.
  Public previews, coverage, homepage totals, staff tools and search metadata keep their old scope.
  After all eligibility checks, prefer an opening the account saved or tracked. Within that set,
  or across all eligible members if none qualify, choose the newest verified posting day,
  then newest first-seen day in India, then lowest numeric ID. A report alone has no visibility effect.
  Keep the chosen opening's existing list position, score and details. Apply card pagination
  after selection. Return card totals in `total` or `snapshotCount` with optional `openingTotal`
  when the two differ. Only multi-opening cards carry `openingCount`.
  Keep LJ-2 cursor grammar and restart rules. Short-lived private continuation state can
  suppress an already displayed sibling that moves past the cursor when its representative closes.
  LJ-3 keeps the requested ID, including for a sibling. For a group, return up to ten public
  and account-visible application links with individual LJ-14 evidence, in representative
  order without tracker preference. Include `openingIds` for all currently visible siblings
  on the first signed-in detail response so a list representative outside the first ten links
  can still be selected. The internal `openingOffset` selects subsequent batches.
  The saved copy keeps the LJ-13 prefix, job and UTF-8 byte caps including any group metadata.
  With the openings header the Worker receives file-local labels and ranks on grouped rows.
  Apply current visibility, preferences and filters independently at read time. No account
  information goes into the shared file. Older Workers receive their original row shapes.

- **LJ-17 General Apply links (U-13).** Signed-in LJ-3 detail and each returned LJ-15
  opening may carry `careersPage: true`. Migration 053 returns a boolean for a published ID and
  matching Apply URL where a nonempty matching `careerpage` source exists and every attached
  source has an empty CR-8 `apply_url_norm`. RippleHire fragment links are direct.
  Check the target again against the detail URL. Omit the flag for any direct source,
  unknown target, missing function or missing permission. Read all displayed IDs in one
  batch with at most 2 ms additional warm median time at 100,000 jobs. Keep list reads,
  public previews, saved formats, existing limits and Apply destinations unchanged.

## 4. Crawler (milestone M1)

- **CR-1 Sources (v0):** Greenhouse, Lever, Ashby, SmartRecruiters and Workday (endpoints in `AGENTS.md`),
  Workable and schema.org `JobPosting` JSON-LD. Never LinkedIn, Indeed or Naukri pages.

  An incomplete employer list can establish individual source freshness under CR-17.
  Generic JSON-LD discovery follows links and sitemaps that may lead to orphan job
  pages, so it cannot do this. The dedicated Radancy and Paradox lists can.

  **Radancy / TalentBrew (047).** For `radancy`, use the bare lowercase careers host
  as `token` and the numeric list site ID as `site`, optionally prefixed by a two-letter
  lowercase language and slash (e.g. `en/77`). Leave tenant and wd blank. Under that
  language prefix GET `/location/india-jobs/{id}/1269750/2`, then append `/2`, `/3`
  and so on. Never use `/search-jobs/`. Apply CR-2 and reject redirects. Count distinct
  final job URL IDs only within `section#search-results`. Follow updated page bounds.
  Same-host job links may carry a separate numeric organization ID and a language
  prefix absent from the list. Changed totals or page counts, missing pages and count
  mismatches prevent closure.
  Use the enterprise daily slot, title triage, signatures, ordered queue and 300-detail
  company budget. Require an explicit India or IN job address. Keep the job page as the
  application URL. Project only JobPosting title, datePosted, identifier (requisition),
  employmentType, jobLocation and description. See [reader report](reports/radancy.md).

  **RippleHire, BambooHR, Breezy and Kula (046).** Use one employer label under
  `ripplehire.com`, `bamboohr.com` or `breezy.hr` as the bare host in `token`. For
  `ripplehire`, set `site` to the public career site ID. Leave it blank for `bamboohr`
  and `breezy`. For `kula`, use `careers.kula.ai` with the employer path segment in
  `site`. Leave `tenant` and `wd` blank. Apply CR-2 including robots, signing and
  refusal handling. Check the resolved peer before connecting on every fresh connection,
  including employer career pages. Keep redirects on the seed origin. Serialize the
  RippleHire family and each other host with a minimum one-second gap.

  RippleHire requests JSON with a form POST to `/candidate/candidatejobsearch`. Project
  only `jobVO` from the detail response. Retain the fragment in the public link and use
  `jobSeq` as the source ID. Exclude the shared pre-fragment URL from CR-8 matching.
  Use `jobCode` as the requisition. Treat IND as India and 0–0 years as unspecified.
  BambooHR uses `/careers/list` and `/careers/<id>/detail`. Check both location fields.
  Breezy reads `/json` and retains all work locations. Kula uses only the employer HTML
  page and its job pages, never `/api/`. Reject Kula redirects. Read JobPosting data
  on Breezy and Kula detail pages.

  Decode pages by HTTP charset, then HTML meta, then UTF-8 or Windows-1252. Preserve valid UTF-8 under single-byte declarations, honor multibyte encodings and skip locale menus and codes while keeping short roles.
  **Employer career pages (044).** A `careerpage` seed uses the full public HTTPS list address
  (including its query) in `token`. Set `site` to `links`, `page`, `json` or `avature`. Only JSON requires
  `tenant`, the public careers page. Leave `wd` blank. Read at most five additional same-origin
  list pages linked from HTML in links mode and at most 40 new or changed details per employer
  per run, including CR-5 location rechecks. Reuse a matching proven list signature
  unless the stored body is empty or its location rejection is stale under CR-5.
  For `page`, `links` and `json`, preserve the entire 51c76709 result if it returns any posting before filtering,
  otherwise allow expanded rules on the same loaded responses unless a refusal, bot check or robots restriction stopped the read.
  For `page` and `links`, retry a matching detail with an empty stored body under
  the same budget. Inline content is read afresh. Prefer JobPosting on the detail. Inline
  sections end at the next job heading. JSON fields belong to one row. Require a source title,
  duties or requirements and an application route. Take location from the job. When absent, accept a clear,
  unambiguous statement covering all openings on the page. Exclude footer addresses.
  Apply CR-5. Use a detail address, row ID or stable title and location hash. A shared landing page
  cannot establish a CR-8 match. Apply CR-2. Refuse redirects except for the single
  canonical card hop below. Only explicit vacancy-free
  notices count as empty. Unreadable lists fail and incomplete observations cannot confirm absence.

  **Avature (careerpage).** Use only the exact reviewed search tokens in
  `platform.ReviewedAvature`. Leave tenant and wd empty. Read each advertised range
  with job or folder offsets up to `--career-pages` (default 100). Require a consistent first
  page with unique numeric detail IDs. An unreadable card invalidates page one.
  On later pages skip that card, count its slot and mark the read incomplete.
  Log `unreadable_card` without card or page content. Changes in total, range
  mismatches or repeated IDs make the read incomplete. Keep each valid ID once,
  advance by page width to the latest total and stop on a non-list response or
  a page with no new IDs. Log the first anomaly per board with page and reason.
  Incomplete reads cannot trigger expiry or missing-job checks. Refusals, bot
  checks and robots stops still abort. Reject redirects and qtvc
  addresses. Apply CR-2 on every request, at least one second apart per host.
  Screen list titles and locations before the shared 40-detail budget. Resolve
  multiple or absent locations on the detail. Require matching title, job body and
  detail location. Use JobPosting datePosted or explicit Posted since / Date Published
  fields. Never infer the day from RSS pubDate or the location from search terms.
  A removed detail (404 or 410) skips only that vacancy. A zero-result legend
  with no cards on the first page proves an empty list. A widget shell does not.
  Missing detail proof or a page cap makes the result incomplete for expiry.

  **Career text visibility (060).** On refresh, hold a job supported only by career
  pages when the stored description contains fewer than 100 Unicode characters
  after collapsing whitespace. Release this hold when the body grows or another
  platform supports the job. Other publication holds remain independent.
  `naukri247 career-text preview` lists affected currently published IDs by employer
  in a read-only transaction and works before migration 060.

  **Employer posting days (D-238).** Bind labelled dates to the selected job block.
  A peer job heading ends a label block. Resolve ambiguous numeric days only with
  explicit Indian page evidence. Match JobPosting by title or job-specific address
  across scripts, independently of expiry. Conflicting matching days give no date.
  Require a matching
  title and address for CMS publication. Withhold both clocks when publication tracks
  an edit within five minutes more than 24 hours after creation.

  **Stored career descriptions (CR-7, EX-A5).** Only when compressing a fresh
  accepted `careerpage` body, look for the beginning of a form or footer. Nearby
  name and contact fields, upload controls with supporting evidence, inline
  fields and distinctive consent, newsletter, copyright and navigation blocks
  can start a cut. Include a directly preceding form introduction. Unknown
  trailing labels need no individual rule. Preserve application contacts and
  directions. Later job or company evidence prevents cutting through it.
  A clearly bounded field-only form can be removed between retained sections.
  Remove leading furniture only with a distinct main body. Keep ambiguous
  checklists and any original whose remainder would be under 100 characters
  or 12 words. Use the original for reading, admission, extraction, dates,
  identity, duplicate lookup and links. A storage-only edit follows the existing
  content update path and never establishes a posting or reopening date.
  See [measurements and limits](reports/clean-end.md).
  Before `cleanCareerText`, `careerpage` boards also strip any word-for-word
  prefix (within the first 9,000 bytes, at least 3 words) shared with at least
  two other fresh distinct-title postings on the same board, up to the job's own
  standalone title line (starting `len(title)` before to 12 words after the
  shared end, no letter or digit before it, at most 4 words after it). Cuts stop
  at the first protected line (place/experience/pay/CTC/stipend/shift/date/ID/
  company/outage/apply cues, years, own place, or a 12+-word sentence naming the
  employer or starting with "We are" / "At") and do nothing if fewer than 15
  characters would go or fewer than 200 would stay. Role, skills, dates,
  duplicates and links keep the full text. On partial or incremental reads,
  existing descriptions are kept if the candidate only adds a line-aligned
  prefix over the stored body. See [shared start report](reports/clean-start-shared.md).
  **Description display (CR-7, EX-A5, rules 12).** After existing career cuts and cache
  decisions, repair stray characters, remove empty trailing SuccessFactors requirements
  and collapse adjacent exact copies of whole passages of at least 70 characters within
  one section. Preserve headings. On fresh reads restore spaces at verified structural
  HTML boundaries. See [text cleaning](reports/text-clean-2.md).
  **Missing JSON descriptions (CR-1, CR-2, CR-3, CR-6, CR-7, CR-8, CR-9).**
  Choose the list and identify each vacancy before recovering text. Keep a nonempty
  body. Otherwise consider one unambiguous text in a description object or a
  unique long job-related field in the same row. A single job-owned object
  one level down may provide one known description field, such as `career.content`.
  Reject competing bodies and conflicting identities. Exclude employer, department,
  page, form and settings objects and shared copy. Never derive identity, place
  or publication from this text.

  For remaining India candidates that pass title triage, use a unique detail
  link or a single item route supported by the list structure. Confine employer
  reads to the seeded list or careers origin. Off-origin apply links remain
  application destinations only. Respect robots.txt before reading a detail.
  Stop optional reads after a refusal under the shared card rules. Require matching job identity
  or the same title and place. A slug alone is insufficient. Take only the
  body, retaining list fields and the usual classification and storage rules.

  Share the 40-detail employer budget, host limits, refusal stops, timeout
  handling and deferred queue with card reads. Retry an unchanged stored empty
  body unless a completed decision or verified empty response covers this
  signature. The signature includes the row, target and rules version. Keep
  failures and deferrals retryable. List presence controls expiry. Preserve
  existing text and decisions when no new body is proved. Publication reviews
  do not request these details.

  **Career card details (CR-1, CR-2, CR-3, CR-7, CR-8).** In `page` mode the list
  establishes the opening. Preserve its title, listing identity and inline fallback
  before enriching it. Reuse an established direct address to distinguish same-title
  jobs. A shared list address cannot identify a posting. Keep fragment, script and
  same-page actions inline. A title link, whole card, empty overlay with local facts,
  Apply or description link can identify a same-origin detail. Keep its query. Prefer
  Details when Apply leads elsewhere. Group repeated renderings of one card and skip
  common destinations, forms, login, downloads and off-origin targets.

  An optional job page may redirect once to the same HTTPS site with the same
  path and query. Allow a final slash change, a www change or an HTTPS upgrade.
  Never downgrade or switch jobs. Reject a list, home page or second redirect.
  Send the second request through the same client with a separate budget slot,
  robots check, pacing and signing. Use the final address only on proof.

  Ignore filter options, category and state tiles, rotating words, description
  captions and counts or units before a bracketed role. Prefer a role heading
  over metadata next to an action. A short title can also stand on its own
  beside local years and place. Each accordion item owns its header facts
  (including a place before its title) and its entire content. A shared
  application route suffices. Email actions, downloads and local View More
  switches supply no job URL.

  A description can extend a separate card only with a unique control or an
  unambiguous title match in a panel. Never pair a section with itself or
  another job title. A directly controlled dialog may use a regional prefix
  in its caption when it has no independent job facts or application action.
  Keep the first position and longest text of repeated renderings. Match
  featured cards to rows across final slash, www and HTTP/HTTPS variants,
  using only an independently eligible same-origin link for a read. Conflicting
  places, experience, dates, links or independent duties distinguish jobs.
  A location label can span lines or include “of posting” or “of work”. Take
  only a recognizable place. If detail metadata supplies none, keep the list
  location. Apply the same check to structured job page locations.

  Require the same title and actual work or qualifications outside forms and related
  jobs. Ignore case, layout spacing, quotes and dash style. Treat an ampersand like
  “and”. Preserve distinguishing words, levels and technical symbols such as + and #.
  A generic career heading may be supplemented by the document title, breadcrumb or
  a smaller heading. Short technology labels require local job facts. Substantive
  prose under a matching primary heading can describe the work without a duties
  heading. Reject conflicting jobs, list replays, service pitches, expired notices
  and identical responses observed for different titles. Only a proved detail can
  supply replacement text, location, experience or publication evidence.

  Keep the inline text and list URL on negative proof. Cache the completed decision
  by list signature. Transport failures and deferrals remain retryable. Retain a
  previously proved detail for the same address on transient failure. When a unique
  anchor encloses the title and card, its URL can stand on its own if the page
  cannot be read. CR-2 protections stop further detail reads without discarding
  observed page jobs. All reads use the existing client and shared 40-detail cap.
  A refusal closes that employer's remaining detail budget for the run, including
  late retries. It never schedules a list retry. Only cancellation or expiry of
  the board context passed to `Fetch` aborts enrichment for context reasons.
  With a live board, a single optional request timeout (including host pacing)
  leaves that job retryable and the reader continues. On the second timeout
  for the employer in one run, stop further details across boards and late passes.
  Log `detail_issue=timeout` without a failure or challenge. Preserve the list
  and any proved details. A fresh crawl starts with a fresh budget.
  After a job page returns 5xx or a connection fails, leave about five seconds
  before the employer's next detail request. Continue honoring Retry-After and
  the existing refusal and timeout rules. After three consecutive server or
  connection errors, close the employer's remaining detail budget across passes.
  Keep the list successful and report only `detail_issue=server`. Put unattempted
  listing IDs first on the next crawl using the existing board queue. Preserve
  the original list order in the result.
  Unreadable or incomplete lists and required `links` details retain their existing
  CR-9 and CR-17 safeguards.

  **Oracle Recruiting and SAP SuccessFactors.** Migration 042 admits `oracle` and
  `successfactors`. Oracle seeds use a host under `oraclecloud.com` as token and the public
  site number as site. Read the locations facet first. A missing or null facet is an error.
  When India appears, request the selected India facet in batches of 25 and check that
  each response echoes the selection. Otherwise a site total of zero confirms an empty
  list. For 1–5,000 jobs read the entire site in batches of 200 with secondary locations.
  Check the site total from discovery through paging and reconcile distinct IDs before
  filtering. Keep every location on jobs with `IN` in `PrimaryLocationCountry` or a
  secondary `CountryCode`. Only a complete scan establishes the Indian `ListedTotal`.
  Above 5,000 jobs, or on a page cap, failure, ambiguous country data or unresolved gap,
  the fallback cannot confirm absence. Both paths use the requisition number as source ID
  and link to `/hcmUI/CandidateExperience/en/sites/<site>/job/<Id>`.
  If the job locations name only one country and no town, append distinct
  `TownOrCity` values from `workLocation` and `otherWorkLocations` with that same
  explicit `Country`. Keep the original job locations and apply normal CR-5 city
  aliases. Office addresses never establish eligibility. On each scheduled read,
  revisit up to 40 unchanged legacy country-only sources without a stored city per
  Oracle company domain within the 300-detail budget. Mark successful reads in
  the stored signature even if no office was supplied.
  SuccessFactors uses the employer's careers host as token with an empty site. Look for
  HTML job links at `/search/?q=&locationsearch=India` and advance startrow by the
  main results range or the observed first-page width. Ignore featured sub-lists.
  Distinguish result counts from page counts. When `/search/` shows no jobs of its own,
  read `GET https://<host>/sitemap.xml` (accepting only seed-host `/job/...` or
  `/<brand>/job/...` addresses, capped at 20 MB, 50,000 addresses, and a sitemap index
  of at most 10 same-host files; `lastmod` is not a change signal). Triage addresses by
  India cues (`IND`, `India`, listed Indian cities, or an Indian state code paired with a
  fitting 6-digit Indian postcode) plus the title step. Queue sure technical titles
  with Indian or missing locations first, then unclear Indian titles. For at least
  200 distinct valid job IDs with fewer than 1% showing any existing Indian or
  foreign place cue (including postal and numeric cues), queue unclear placeless
  titles last. Count cues even on rejected titles. Exclude sales hunters and
  recruiting titles from this last group. Within each group, saved waiting IDs
  precede new arrivals in publisher order. Keep the shared 300-page company limit.
  Extract title, places, date, number,
  and description strictly from the job page, and let the page decide India and tech.
  Strip only a terminal language and country suffix such as `-en_GB` from a numeric
  public ID. Keep the list identity across a validated forward and retain the destination
  path for applying. Prefer labelled, structured and brand-configured places. If none
  supplies a place, consider only whole unlabelled `joblayouttoken` fields between
  the title and description. Combine a known country with a recognized city and state
  or country into one location. Keep the state alone for `Others` and preserve a lone
  country when the city is blank. For numeric slash dates, accept a unique calendar
  reading. Resolve ambiguous dates by field locale, then job address locale, leaving
  the date empty if neither establishes the order.
  In every run check up to 40 stored open jobs of the company on their own page, longest
  unchecked first, inside the budget of 300; a 404/410, redirect away from the job,
  unavailable notice, or disappearance from the sitemap counts as one miss (two misses
  close it). An empty, broken, or >50%-shrunk sitemap is incomplete and closes nothing.
  Use the public link ID
  for identity and read any employer requisition separately. Apply CR-5 to actual locations
  on both platforms. An India search can match an unrelated word in a foreign posting.
  CR-2 applies to every hop including robots. Reject private peers and off-origin redirects.
  Space requests at least one second apart per host and serialize the Oracle family with
  the same minimum gap.

  **Publication dates (CR-3, CR-7, CR-9, CR-17, owner correction 2026-12-27).**
  Preserve all posting evidence accepted at 302ecc5. Use explicit structured job and feed
  fields, job-local labels, then clear posting labels in the title or description. For
  differing explicit days on one verified job keep the earliest and mark `+reposted`.
  Equal instants are one observation. Do not merge ambiguous identities. Ashby's documented
  RFC3339 `publishedAt` retains precedence. A regular Ashby crawl can still preserve a later
  last-publication day in the raw compatibility field as in 302ecc5. It is flagged
  `after_first_seen`, excluded from all three eligibility flags, and cannot authorize a
  later recovery write. No creation timestamp has this exception.
  Keep the earlier defensible observation on subsequent refreshes. A proved original
  publication for the same job can replace a creation fallback even if it falls later,
  subject to the first-seen guard. A later Ashby last-publication or a winning field
  marked `+reposted` without original evidence cannot advance that fallback.
  `original.*+reposted` retains the explicit original. A later original claim cannot
  displace a true earlier posting. On equal instants prefer original provenance.
  A creation-only repeat cannot demote a verified posting. The owner confirms a
  whole day immediately below the matching title or first in its metadata row (Path Infotech),
  the job record’s own `createdAt` / `created_at` (including Lever and career pages) as Posted fallbacks.
  Preserve their provenance. No general creation, edit, joining, deadline, copyright or
  discovery timestamp is a publication. Never borrow another job's or a shared page's date.
  Require one matching detail for page `article:published_time` or `datePublished`.
  On an ordinary career detail, a brand heading can precede the matching job
  heading. A visible label and adjacent value inside a disclosure form one
  field. A short date in the adjacent value may have substantial template
  indentation. Bound the raw input separately and require the padded date
  to occupy one intact text node and line. A two-cell title row matching
  the selected role can establish scope for that table alone. Reject
  competing titles, unrelated sections, hidden text, deadline fields
  and ambiguous numeric order. A delimited job code
  can precede the label but supplies no identity. A bare multipart numeric
  JOB code requires hyphens between parts, an explicit separator and the
  complete posting label and unambiguous day-first date on the same line.
  Keep extra inline label evidence out of section grouping and duplicate
  keys. Never recover a scoped HTML date from a flattened or cached description.
  For a top-level WordPress REST job under `/wp-json/wp/v2/` require publish status, type,
  link, date and modified. Use UTC date_gmt or the local date day, never modified.

  Preserve Freshteam JobPosting UTC datePosted, Zoho Date_Opened on the selected record,
  Keka publishedOn, Workday posting start and existing locale rules. Ambiguous slashes
  need corroboration. Reject sentinels, future dates and new fills later than first seen
  in India except the raw Ashby rule above. Compare a verified instant to first_seen_at
  itself and a calendar day to the first-seen day. Leave established dates intact on omissions,
  invalid observations and 304s. The old `crawl --recover-publication-dates` remains a
  crawl. No new ordinary detail requests. Keep failures, pacing, expiry, confirmation,
  holds, identity and alerts independent of date recovery.

  **Ages supersede EX-A3.** Resolve a job-specific posted/published age once against
  the observation. Never substitute a 304, backfill time or current clock for a missing
  historic observation. Today, yesterday, minute, hour and day ages give approximate
  India days. Week, month and year ages retain their reporting unit. An approximate year or month
  supplies only a period. For example “Posted 3 years ago” observed during 2026 IST
  supplies `2023` and never a January 1 date. A number with a plus
  sign gives only `online_since`. An age cannot overwrite an absolute date. Do not
  convert an age into a timestamp, a listing event or an alert. No archive lookup.

  **SQL contract for cards, search and matching (048).** Join
  `jobs.published_job_dates d ON d.id=p.id` from `jobs.published_jobs`,
  `jobs.published_matching_jobs` or `jobs.published_ready_matching_jobs`. Use
  `d.id=q.job_id` for crawler-side `jobs.job_search q`. This security-barrier
  view returns one row per visible job. Keep current columns, filters and grants on the
  existing views. Migration 048 leaves the companion private until the API rollout
  adds this view and function to its access policy. The jobs owner then grants only the
  following permissions. Keep existing reads until both installation and grants are confirmed.

  ```sql
  GRANT EXECUTE ON FUNCTION jobs.creation_day_threshold() TO naukri247_api;
  GRANT SELECT (id,date_kind,date_source,date_value,date_precision,approximate,
                first_seen_at,after_first_seen,creation_cluster,
                effective_posted_at,posted_within_eligible,freshness_eligible,newness_eligible,date_period)
    ON jobs.published_job_dates TO naukri247_api;
  ```

  | Column | Type | Meaning |
  |---|---|---|
  | id | bigint | Canonical job ID |
  | date_kind | text | `posted` (Posted), `online_since` (Online since at least, evidence of existence only), `first_seen` (First seen by us) |
  | date_source | text | Evidence field or label, `legacy.posted_at` for unverified history, `first_seen_at` for discovery. Treat as an open vocabulary. |
  | date_value | date nullable | Display day. Asia/Kolkata for instants, legacy timestamps, discovery and observation-based days. Preserve employer calendar dates literally. NULL for months and years. |
  | date_period | text nullable | YYYY-MM for month precision or YYYY for year precision. Preserve employer periods literally. Derive relative periods in Asia/Kolkata. NULL otherwise. Never append a day. |
  | date_precision | text | `instant`, `day`, `week`, `month`, `year` or `unknown` for historical stamps. Display only the supplied precision. |
  | approximate | boolean | True for rounded ages, including lower bounds. False does not confer instant precision. |
  | first_seen_at | timestamptz | Original discovery, independent of every other field. Use for new-job alerts. |
  | publication_instant | timestamptz nullable | Only for an absolute posted instant. Never reconstruct one from a day or an age. |
  | observed_at | timestamptz nullable | Observation anchoring a relative age. No recalculation at read time. |
  | after_first_seen | boolean | Stored posting day later than discovery in India. Surface for review without clearing history. |
  | creation_cluster | boolean | True only for verified creation-only evidence in a possible employer system move. Overrides raw Posted to Online since at least. |
  | raw_posted_at | timestamptz nullable | Preserved absolute value including clustered creation dates and legacy rows. |
  | effective_posted_at | timestamptz nullable | Raw value only when eligible for posting filters. Includes exact calendar days encoded at UTC midnight. |
  | posted_within_eligible | boolean | Required for posting date windows. Compare against effective_posted_at only. |
  | freshness_eligible | boolean | Required for freshness scores and boosts. No substitution of listed_at or discovery when false. |
  | newness_eligible | boolean | Required alongside LJ-14 confirmation and the original discovery window. Never sufficient by itself. |

  **Post-crawl monitoring (CR-7, LJ-14, SF-4).** Run
  `naukri247 date-check --state FILE [--report FILE]` after a crawl. Read
  published_jobs and published_job_dates in one bounded read-only snapshot.
  Keep the verified day only for an exact Posted value consistent with the
  effective timestamp, including permitted unknown-precision legacy stamps.
  Use the 048 result for job_date_basis evidence and creation_day_threshold
  exclusions. Never infer a verified day from a period, approximate age or text.

  Compare canonical jobs with the previous successful snapshot. Report missing
  labels, verified losses following source confirmation, later verified days,
  unsupported freshness or posted-within eligibility, and future India days.
  Flag an employer-day newly covering at least 20 jobs and at least half of
  shown jobs, and a platform losing over ten percentage points of verified
  coverage with at least 50 shown jobs in each snapshot. Count distinct jobs
  per platform and once across platforms for employer totals. The initial run
  only establishes state. Exit 0 or 3 advances the private compressed state
  atomically, 3 indicates findings and 1 preserves the prior state on failure.
  If a day disappears without a reread, preserve the last verified day in
  version 1 state separately from current coverage and concentration. The
  next confirmation from any linked system resolves it for the entire job.
  Report a still-missing day once or compare the returned day with the kept
  day. Drop history when the job closes. Reject malformed kept dates and
  disagreements between links to the same job.

  Print up to 40 details in order of missing, lost, invalid_eligibility,
  future, later, concentration and coverage_drop. Reserve one line for each
  nonempty category. Sort by descending count, then employer and system.
  Combine coverage drops into one line per system with verified shares before
  and now and the affected employer count. Append an omitted-line count when
  truncated. JSON retains all original employer groups and job IDs.
  See the [operator guide](reports/date-check.md) for output and triage.

  **Historical dates at the 048 cutover.** The predecessor for this migration is
  `b040d92`. Capture only affected evidence in private source and job snapshots.
  Keep every raw value. Do not equate an unchanged list, an equal day or an old
  source link with proof of a particular field. Use indexed lookups on the saved
  identities and matching stamps. A live verified fact overrides the snapshot.
  Undo restores the original facts, including NULL, so the same snapshot applies again.

  Workday formerly stored both literal postedOn values and the list clock minus
  a displayed age, including 30+ days. Neither the label nor its observation
  survived. Withhold unproved source stamps and evaluate the canonical stamp
  separately, even when the current source stamp differs or is absent. Retain
  raw values and show original first discovery with all three flags false.
  A 304, midnight, an equal timestamp on another risky reader or a repeated
  relative label cannot prove publication. Independent matching publication
  evidence still protects the canonical date. On a fresh read, check the
  identity and discovery guards above before accepting an absolute field
  such as Workday posting start. Never backdate an observation to explain history.

  Greenhouse formerly used only updated_at. Without independent publication proof,
  show first seen for these edits. Career JSON mixed publication, creation, generic
  dates and edit aliases. Unresolved JSON rows use first seen pending a bounded
  reader preview. Keep page and links evidence including single-role heading days
  and metadata. An independent matching publication protects the canonical job.
  Lever formerly used only createdAt in milliseconds. Attribute a canonical creation
  only for concordant Lever sources with positive identity and exact timestamp
  evidence before discovery. Count those jobs once with new creation-only jobs
  on the same IST day. A mixed or unproved origin cannot cast a creation vote.
  See the [cutover and recovery rules](reports/posting-dates-all.md#historical-cutover)
  for the checks, private reasons, preview actions and limits.

  A raw stamp with no reliable link to an edit-capable reader or Workday stays legacy evidence.
  An unknown or absent precision gets the same inclusive clock cutoff as
  an instant. A stamp after discovery is ineligible even on the same India
  day. Only an explicit literal day may use UTC midnight later than discovery
  on that day. Keep `after_first_seen` as the India day comparison. Use
  `coalesce(effective_posted_at, first_seen_at)` for listing recency without
  conferring posting eligibility. Never infer a time from a literal date
  or partial period. For timestamps, 18:29:59 UTC and 18:30:00 UTC fall on consecutive
  India days. The search column retains its legacy UTC encoding. Public day comparisons
  use date_value and eligibility, never the UTC search day.

  **Eligibility invariant (D-238 to D-240).** Each of the three flags equals
  `effective_posted_at IS NOT NULL`. A first-seen result, rounded estimate, online-since
  bound, late day or creation cluster cannot qualify. A retained non-late legacy posting keeps
  its raw timestamp and unknown precision unless its origin is proved. Discovery alone never provides eligibility.
  An eligible date is necessary for newness. The original discovery window still applies.

  **Rollout order.** Apply crawler migrations through the final 048 before starting
  a writer or recovery binary built here. The migration creates the private companion.
  Update the role allowlist and grant the permissions above as the jobs owner in the
  coordinated API rollout. Verify the API role can read the named columns and cannot read
  base tables, creation_clusters or publication_undo. Only then enable the join and
  eligibility predicates. Do not enable clustered recovery ahead of compatible readers.
  The migration runner skips versions already recorded. An intermediate development
  copy of 048 must not be used as a release migration.

  **Possible system moves.** The initial reviewable threshold is
  `jobs.creation_day_threshold() = 5` distinct canonical job IDs per `jobs.jobs.company_id`
  per Asia/Kolkata creation day. Count only verified creation-only winners across the stored
  catalogue, including other boards and held rows. Duplicate links count once. Explicit
  postings neither count nor change kind. The group is evaluated at read time, independent
  of ingestion order, preview cursor or 40-row limit. The fifth qualifying identity changes
  all five effective kinds immediately. Once the threshold is reached, canonical
  expiry transfers the departing creation-only member's contribution to a private
  employer-day count, capped at the threshold. A source disappearing while another
  source still supports that job adds nothing. Expiry therefore cannot make the
  remaining members new. A correction or a guarded recovery undo changes the live
  evidence without adding expiry credit. It can reverse an erroneous classification.
  Preview and publication both use `jobs.creation_day_counts`. The stored aggregate
  has no job ID, content or link and is removed with the employer.
  Do not classify a legacy timestamp by coincidence. Require job-level proof and reject
  creation instants after first observation, including later on the same day.
  Clustered creation dates retain date_value, source, precision and raw_posted_at.
  Their publication_instant and effective_posted_at are NULL and all three flags false.
  No time window, freshness or newness may use raw dates directly. This applies to **both**
  matching views, published cards and search. Existing projections and job_search.posted_on
  remain raw for compatibility. Join the companion by ID even on the ready path. The API
  must consume these flags before enabling the exception in production. An older binary
  cannot distinguish a clustered stamp. Do not substitute a date when the flag is false.

  Only absolute Posted evidence populates `posted_at`, `source_posted_at` and UTC
  `posted_on`. A date-only value keeps the existing midnight UTC encoding.
  Use approximate periods only for the secondary evidence order in LJ-14. `listed_at` remains
  `COALESCE(posted_at,first_seen_at)`. Migration 048 adds nullable `date_fact jsonb`
  on jobs and job_sources without rewriting base rows. Excluded legacy edits remain
  raw historical values and cannot serve as an effective posting. No provenance can be inferred from
  an old midnight value. See [bounded recovery and undo](reports/posting-dates-all.md).

  **02c-6 Zoho description recovery (D-113):** Use a usable description from the public board
  record when available. Resolve teasers from a unique same-ID detail payload or a budgeted page.
  Reuse completed unchanged reads. A teaser alone stays retryable and cannot replace known full text.
  Eligible retained listings with missing text may fetch the original
  robots-allowed detail page through the bounded crawler detail flow. Verify the specific listing's
  identity and send sanitized plain text through the usual description pipeline. A failed, empty or
  ambiguous detail response cannot replace known good text or imply a job's removal. Existing
  canonical IDs and first-seen values remain stable. The signed-out preview keeps its limited
  title/company projection. An existing-row refresh is a separate production operation.
  **02c-2 (D-082):** Keka `GET https://{tenant}.keka.com/careers/api/jobs/default/active`
  and Zoho Recruit `GET https://{account}.zohorecruit.{com|in}/jobs/{portal}` (portal defaults to `Careers`).
  Migration `010` widens the platform check and leaves `jobs.published_jobs` intact. The migrator also applies
  010 when 011–016 are already recorded.
  **SmartRecruiters' API robots.txt disallows all crawlers except LinkedIn's (checked 2026-11-02) → skipped**; its
  companies come later via their own career pages / JSON-LD where allowed.
  **02f-e (D-089/D-090).** Eightfold boards use a verified HTTPS career origin as the seed `token`
  and the employer's domain as `site`. AstraZeneca, Eightfold and Fortive retain `GET /api/pcsx/search` and
  `GET /api/pcsx/position_details`. Migration 019 admits `eightfold` boards in the existing jobs schema.
  **Reviewed Eightfold sitemaps (owner, 2027-01-02).** Qualcomm, Ericsson and Infineon use
  `GET /careers/sitemap.xml?domain=<site>` once per scheduled observation, directly from the
  reviewed index target. Qualcomm is a sitemap and job page exception to D-098. Never request
  `/api/` on careers.qualcomm.com, including redirects and robots handoffs. No API fallback.
  Employer career pages with schema.org `JobPosting` use the existing JSON-LD connector when their
  robots policy, terms and complete listing permit the crawl.
  **02f-g (D-092).** Phenom boards use a verified HTTPS careers list URL as the seed `token`.
  The connector reads the site's embedded search JSON and each selected posting's public
  schema.org `JobPosting` detail page. The path ends in
  `/<country>/<language>/<page>`, including the public `/global/en/` locale.
  Allow zero to two fixed prefix segments of ASCII letters, digits or hyphens.
  Preserve them for every list offset and for `/<country>/<language>/job/<id>`.
  Keep the same origin and optional `qcountry=India` list filter.
  If a page omits JobPosting, its embedded Phenom detail must identify the same posting and requisition,
  explicitly mark it open and external, and include a current description. Migration 020 admits
  `phenom` boards.

  **Phenom detail and list recovery.** Check all JSON-LD blocks for the matching requisition.
  A single unidentified JobPosting requires matching embedded job data and a same-origin
  canonical job address with the exact job or sequence number. Accept external and combined
  internal/external listings. Defer unusable successful responses individually and preserve
  list presence. HTTP failures, refusals and challenges stop the board. With a stable total and
  a shortfall, retry duplicate-bearing offsets first, then the original offsets, once each within
  one quarter of the first pass (rounded down) and the board page cap. Preserve the existing
  two-page midpoint probe. Stop at the declared distinct count. Changed totals, conflicting
  signatures and unresolved gaps leave the observation incomplete.


  **02c-3 (D-093).** The Freshteam connector accepts a tenant hostname in `token` and reads its
  signed-out `GET /jobs` HTML and linked `/jobs/{id}/{slug}` JobPosting detail pages. Migration 021
  admits `freshteam`. **D-094** authorizes promotion of verified Freshteam boards as a Freshteam-only
  exception to D-092. Remove the affected board promptly if Freshworks or the employer objects.
  Darwinbox stays paused. The survey found a sign-in handoff at `/robots.txt` for every checked origin.
  **02c-11.** Recruitee boards use the lowercase company host `{label}.recruitee.com` as `token` and read
  `GET /api/offers.xml` with the shared HTTP client. No Careers API token is sent. The reader keeps stable
  numeric offer ids, rows whose `status` is `published`, `published-at`, the description, locations,
  workplace flags and career links on that same host. A remote flag does not make a job India-eligible.
  An empty offers shell, malformed XML, trailing content, a second root, an unknown offer status,
  an unauthorized, challenged or rate-limited document fails the board and does not expire stored jobs.
  `published` stays open. `closed` and `draft` are inactive only because the offer element says so, and
  those rows can leave after two complete passes. Migration 026 admits `recruitee`. Migration 025 stays
  reserved and is not created. This change does not enroll a board.
  **02c-14.** The normal crawler registers both readers. Teamtailor boards use the public feed URL as
  `token`: `https://{host}/jobs.rss` or `https://{host}/{locale}/jobs.rss`. Tenant, site and Workday
  fields stay empty. Pages use `offset` and `per_page` on that same path through the shared HTTP client.
  A channel with a title and no items is a complete list. Trailing content, a second root, more than one
  channel, or an empty channel without a title fails the board and does not advance absence. Migration
  027 admits `teamtailor` and leaves 026 and the reserved number 025 unchanged. No live feed is called
  and no board is enrolled.
  **02f-h (D-096).** The owner authorized a terms exception for the 21 surveyed employers and
  Qualcomm. A board generally needs a complete, permitted India-tech crawl to qualify. The Phenom
  historical qualification audit accepted a rerun that reads at least 95% of the declared India list with HTTP 200
  on list requests and HTTP 200, 404 or 410 on posting details. A detail-level 404 or 410 counts as
  a closed posting for qualification. HTTP 403, HTTP 429 and challenges still stop the host.
  Each promoted seed records D-096 and its terms URL. Radancy's public India HTML reader uses `platform=jsonld` and
  `site=radancy`. Paradox (D-098) uses `platform=jsonld` and `site=paradox`.
  [Scope and verification](reports/02f-h-terms-exception-boards.md)
- **CR-2 Politeness (hard rule, D-087):** use `naukri247-bot/<version> (+https://naukri247.tech/bot)`, obey
  `robots.txt` and stricter `Crawl-delay`, and use direct connections. **Wire (D-089, D-099, D-100, 02f-i):**
  every Workday hop goes through the system `curl` program: robots, list POST, detail, retries and the redirect
  hops of a Workday robots fetch. Every other platform uses the Go HTTP client. Only the sender changes. Pacing,
  family gates, robots, ETag/304, size caps, gzip, timeouts, redirect policy, Retry-After, request counting and
  challenge detection stay in the Go client. curl runs without a shell. Its arguments are a list and the URL follows
  `--url`. It gets `-q` (no `.curlrc`), `--http1.1`, `--globoff`, `--noproxy '*'`, `--proto =http,https`,
  `--max-time`, the client's own headers and a minimal environment. It never gets `-L`, cookies or a cookie jar,
  `--compressed`, browser headers, a proxy or another address. A missing or unusable curl, or a build that
  reports `impersonate`, fails closed: no Workday request is sent (`curl_unavailable`). There is no fallback to
  the Go client. The JSON report records `HTTP.<host>.Via = "curl"` and `WorkdayCurl` (curl's version line).
  **Web Bot Auth (D-104).** With `NAUKRI247_WBA_KEY_FILE` set, both transports sign each outgoing
  request just before sending it, including robots, retries and allowed redirects. Ed25519 signatures
  use RFC 9421, cover `"@authority" "signature-agent"`, expire after 60 seconds, and use a fresh
  nonce and the RFC 7638 public JWK thumbprint as `keyid`. The `Signature-Agent` structured string is
  `"https://naukri247.tech"`. curl reads the signature headers from a temporary 0600 file that is
  unlinked after use. The key is a PKCS#8 Ed25519 PEM in an owner-only file. A missing setting leaves
  signing off and logs that once at startup. An unreadable, invalid or group/world-accessible file
  stops startup. The text summary reports `web_bot_auth_signing` and the JSON report records
  `WebBotAuthSigning`. `naukri247 web-bot-auth public-key` prints the JWK and thumbprint.
  The Worker serves a public, signed GET/HEAD directory at
  `/.well-known/http-message-signatures-directory` and derives its only JWK from the optional
  `NAUKRI247_WBA_PRIVATE_KEY` secret. An absent or invalid secret returns an empty 404.
  The directory signs the request's authority (`"@authority";req`) and the response's
  `Content-Digest`, with tag `http-message-signatures-directory` and a 60-second expiry. The
  response uses `Cache-Control: public, max-age=0, no-store, no-transform`.
  [Release and verification](reports/02f-j-web-bot-auth.md)

  The defaults are ≤2 parallel requests and
  at most 1 request/second per host, with global concurrency 16. Workday's `myworkdayjobs.com` and its subdomains share
  one in-flight slot through response-body close and a gap of at least 2 s between request starts
  (`WORKDAY_MIN_GAP_MILLIS`, 2000 or higher). Keka uses one such gate for `keka.com` and its subdomains.
  Zoho Recruit uses one gate across both `zohorecruit.com` and `zohorecruit.in` and their subdomains.
  Under D-098, Eightfold jobs use one shared in-flight slot through body close, including on
  custom domains. The configurable gap (`EIGHTFOLD_MIN_GAP_MILLIS`) defaults to 5 s and can be
  increased. The first 403, 429 or bot check stops the entire Eightfold queue for the run,
  including robots and details. No late retry or missing-job pass for the interrupted board.
  Database crawls persist a family pause for 24 hours or longer when Retry-After requires it.
  Two consecutive refusals by the same employer require manual reactivation. A successful
  complete read resets only that employer's first refusal. A storage failure stops reading.
  The JSON receipt records the wire status line and `Retry-After` and `X-RateLimit-*` headers
  for Eightfold 403 and 429 responses.
  Each gate includes robots, list and detail requests,
  redirects and retries. Each network hop has a timeout.
  A family 429 defers the board at the first response and pauses the family for at least 15 s or a
  longer `Retry-After` (seconds or HTTP date). Other 429s outside the own career sources below and all 503s keep exponential backoff
  with at most three request retries and honour a longer `Retry-After`. A wait above the cap (default
  120 s) skips the request. An ordinary jobs 403 stops the board. On every platform, a `cf-mitigated`
  header, any 403 or 429 on the robots fetch, or a 403 or 429 carrying a challenge page closes the host
  for the run. Challenge detection precedes redirects and retries. A challenge at any stage of a
  Workday crawl closes the entire Workday family for the run. This includes recognizable HTML
  challenge pages served with HTTP 200 and challenges encountered on a robots redirect. Other
  platforms can continue. [02f-i verification](reports/02f-i-curl-workday.md)
  **Robots per origin (RFC 9309):** follow up to five redirects. Successful policies and the existing
  no-rules policy for 4xx other than 403 and 429 are cached across invocations for up to 24 h, shortened by
  `Cache-Control` / `Age`. `ROBOTS_CACHE_DIR` defaults to `out/robots-cache` under `N247_HOME` when set,
  otherwise under the working directory. A robots 503 may retry robots only. An unresolved fetch
  failure without usable prior rules disallows jobs for that origin and supplies no reusable policy. After all first-pass boards finish,
  the existing 429 late pass also gives each board blocked by a robots `tls`, `connection`, `dns` or `timeout`
  failure one more attempt within the run deadline and stop controls. Boards sharing an origin
  share one fresh robots lookup. Apply the returned policy before jobs. Keep certificate checks,
  identity, spacing and host limits unchanged. HTTP answers, challenges, cooldowns, HTML, disallow,
  cancellation and unknown errors do not qualify for this transport retry. The existing 429 path
  still rechecks origins held by a 429 family cooldown and excludes challenged hosts.
  Within a run, keep usable rules in memory for at least one hour after reading them, capped at
  24 hours from the original fetch. This floor never extends disk freshness or permits storing a
  no-store response. If a refresh fails with TLS, connection, DNS, timeout or HTTP 5xx, record the
  failure and retention in the finding and enforce the previous rules until the run ends or the
  original 24-hour limit is reached. A new disallow or bot check applies immediately. Without usable
  prior rules or at the 24-hour limit, require a successful fetch. No bot-protection workarounds.
  **Own career sources.** Eightfold, Phenom and JSON-LD reject Workday hosts, `/wday/cxs/` and the retired
  Eightfold `/api/apply/v2/jobs` path before any request or redirect, including robots redirects.
  An ordinary 403 or 429 also closes that host to career requests for the run. A recognizable HTML
  challenge stops the host even at HTTP 200.
  Freshteam uses the same hard stop and enforces a minimum one-second gap for the tenant. It declines
  redirects, including robots handoffs, and treats an HTML robots response as unavailable.
- **CR-3 Conditional requests:** use `ETag`/`If-None-Match` where supported. A 304 is a successful run against
  the existing list. Fetch descriptions for new or missing descriptions when the posting passes the India
  filter and is kept or ambiguous by title (CR-6 stage 2). Lever and Ashby include descriptions in their list.
  Workday uses the source-list signature in CR-4 to decide when to fetch a detail.
  Eightfold PCSX queries `location=India` at the source and applies CR-5 against the returned locations.
  It reads all list pages before details and uses the existing stored signatures and detail exclusions
  to fetch new or changed India postings that pass title triage. A signature reflects list metadata,
  including the publisher's update timestamp when present. Description-only edits without a
  list-visible change are outside that signal. An invalid envelope fails the board. Duplicate IDs,
  incomplete pagination or the 60-page bound prevent a complete confirmation.
  For reviewed Eightfold sitemaps, parse the entire XML through EOF. Only same-origin HTTPS
  `/careers/job/<number>-<slug>` entries count. Reject empty, broken, duplicate-ID or more than
  50% smaller lists without advancing misses or lowering the previous count. Use the number
  as source ID. Ignore trailing dashes when matching a final India or known Indian city
  in the slug. Recognize BTP and MG as site suffixes only after Bangalore, with or without
  a final India. Remove the city and site together before title triage. The JobPosting must
  still confirm India. For these three sitemaps
  order waiting and newly eligible IDs together by lastmod, newest first. Keep publisher
  order for equal timestamps and put missing or unreadable timestamps last in publisher
  order. Read at most 40 new or changed details per employer per run. Preserve unread IDs
  and rank them again with the next list. Other readers retain their own ordering.
  Require one JobPosting with its own description, explicit matching numbered URL or careers
  pid, and Indian job location. Take title, text, place and posting day from the record, honor
  validThrough and never use lastmod for publication. Cache confirmed exclusions by signature.
  Phenom preserves the source's India country selection across `from` offsets where supported.
  Overlapping pages can recover repeated positions across page boundaries. The crawler requires
  the same declared total and a matching count of distinct job IDs. A conflicting row, lost
  country filter, incomplete list or 100-page bound prevents a complete confirmation.
  The persisted Phenom list signature includes locations and the description teaser, so only new
  or changed eligible listings fetch details. A valid detail must carry the list's requisition ID.
  Radancy follows the next numbered link on the India country listing, checks the stated totals and
  distinct posting IDs, and hashes the visible list card and job URL. It reads public JobPosting
  details for new or changed candidate postings. The detail confirms India eligibility and supplies the
  employer requisition for CR-8. An incomplete list or unverified detail cannot confirm the board.
  Paradox starts at `/jobs` with the public India country filter. Each page must display the India
  selection and a contiguous range against the same declared total. The reader follows only the
  linked next `/jobs/page/N`, carrying the India filter. A list-card signature gates the same-origin
  JobPosting detail, which confirms the job identity, employer requisition and location.
  The reader retries a list timeout or an HTTP 500 without `Retry-After` once on the same page.
  Freshteam applies the India filter and title triage from the visible list before fetching details.
  The default template serves its filters in the HTML. The reader accepts only an explicit same-tenant
  next page with the next numeric `page` value, within a 40-page cap. Invalid pages, repeated IDs and
  a reached cap with more pages prevent complete confirmation. The signature includes the posting URL,
  visible title, location, remote and job-type markers, and teaser. Description-only edits without a
  corresponding list change are outside this signal.
- **CR-4 Workday:** `POST …/wday/cxs/{tenant}/{site}/jobs`, 20 per page; use location facets for India when the
  tenant offers them, otherwise page and filter. The page cap is configurable per tenant. The crawler reads the
  lists before details. A new or changed eligible posting gets a detail fetch. Migration 017 stores a signature
  of stable list metadata with each Workday source after its detail succeeds. It also stores signatures on the
  board for postings filtered out after reading their description. Existing sources establish their signature
  on the next eligible fetch. The signature reflects list-visible edits and excludes relative posting age.
  **Enterprise cohorts and details.** Oracle, SuccessFactors, RippleHire, BambooHR,
  Breezy and Kula share Workday’s daily company slot. Read the list before details.
  BambooHR and Breezy return a single list. An explicit empty array is valid. Check
  any declared count against distinct IDs. A cut-off Kula document, a further page
  or a malformed card cannot prove absence. RippleHire starts at page zero, requests
  ten jobs and measures the returned width. Require the newest declared total and matching
  distinct source IDs on paginated boards (continuing with the newest total when it changes
  mid-run and keeping the newer read if a row's list text changes; incomplete when distinct
  IDs do not match the newest total or any page is missing). If rows shift, reread suspect
  pages first and then any other pages once
  until the gap closes. Stop at 1,000 initial pages. A partial or failed observation cannot
  count as a miss. A complete list confirms presence even for a deferred detail.
  Apply title triage and list signatures before spending up to 300 detail reads per
  company per run. Use migration 042’s ordered board queue to process previously deferred
  IDs before new arrivals. Report `waiting=N` in the board line. A changed list signature
  permits a fresh detail. Edits visible only in the description do not trigger one.
  Verification marks a capped sample incomplete. Offline inspection reports list coverage
  separately from the number of missing descriptions.
- **CR-5 India / remote filter:** keep a posting if it has an Indian location, or is remote and open to India
  (scope India, APAC/Asia, or worldwide/anywhere). Plain "Remote" with no country: keep only if the company is
  India-based or a structured field says India. Prefer structured location/country fields over text. Normalise
  cities (Bangalore→Bengaluru, Gurgaon→Gurugram, Bombay→Mumbai, New Delhi/Delhi NCR→Delhi NCR, …). Postings with
  **no location at all** from an India-based company are kept with `location_unknown = true` (see SF-6).
  When Greenhouse `location.name` contains only Hybrid, In-Office, Remote or Distributed modes separated by semicolons, keep the work mode and use each entry in a valid nonempty `Job Posting Location` string list as one place.
  **City fallback after acceptance.** For an already kept India posting (including the
  India-employer unknown-location fallback), with no source cities, remote scope or remote
  work mode, read the longest place prefix after a job location label or explicit
  role statement, including inside flattened text or across a label/value line break.
  Allow bounded address components, city lists, states, India and postal codes. Normalize
  aliases and deduplicate cities. Ignore trailing prose only after checking the same
  clause for a different city, foreign place or remote work. Check repeated fields
  for agreement. Fall back to an isolated title qualifier. Reject
  unresolved alternatives, foreign labels, conflicting city sets and unrelated contexts.
  Record `details.city_source` as `source`, `text` or `title` for newly written non-remote city sets.
  Only canonical locations and search city IDs gain inferred names. They supply no scope,
  identity or work-mode evidence. A source city displaces any inference. Preserve country
  codes and the unknown-location flag. Preview stored published gaps with
  `naukri247 backfill-cities` and fill them once with `--apply` after release approval.
  **Place scope (rules v8).** Evaluate each listed place independently, including `/;|`
  alternatives inside one combined place field. **A label beside an address** adds an
  eligible place when it pairs India with a known Indian city in either order (including
  in a list of country–city offices), explicitly offers remote work in India or worldwide
  (`Remote (India)`, `Remote - India`, `Remote (Global)`, `Remote - Worldwide`), or offers
  APAC/Asia remote work beside an office in that region. For regional offers a remote
  flag counts, including for a region followed by a list of member countries.
  “Anywhere” beside an address does not establish worldwide scope. A worker restriction
  or exclusion still governs. Otherwise
  keep the address fields together and prefer them over conflicting display text.
  Split free text only when each part has independent
  place or scope evidence. Building numbers, N/A, work modes, TS/SCI and weak town/state
  suffixes do not establish alternatives. A restriction such as “US only” or “excluding
  India” limits the whole label. A separate office imposes no such restriction.
  One Indian place or one remote alternative open to India suffices. An Indian city can
  share a list with a foreign country, and an APAC remote label can accompany an APAC
  office. A remote list joining APAC or Asia with a country in that region by “or”,
  “and” or a comma retains the region. Regional time zones that include India qualify
  alone or in a list with other regions. A country-specific remote requirement still
  governs, including a requirement to reside there.
  A limit after “anywhere” governs eligibility, including comma-separated limits.
  India and APAC/Asia qualify. A narrower foreign region does not. Worldwide scope requires an
  unrestricted work location statement, including home-based wording, repeated global/anywhere
  tokens, and a remote or hybrid work mode joined to the worldwide wording. “Global” and “world” inside an office, company, park or street
  name supply no worldwide evidence. Recognised foreign cities (including common Mexico and US
  office towns, after hyphen/spacing normalisation), states and countries block the employer
  fallback even without a work-mode word, including a bare remote marker beside that office.
  Prefer an Indian place of the same name unless its country identifies a foreign location.
  Unrecognised or misspelled locations at Indian employers retain the unknown-location fallback.
  Apply the same rules to original list locations for new and stored jobs before detail selection.
  A scope change established from the list alone needs no additional detail request.
  A cached detail-only rejection follows the version rule below.
  An explicit on-site location in a non-India country is dropped before that company-India guess, including
  when a two-letter foreign abbreviation collides with an Indian state code and the text names the foreign
  country. The same check applies to a fetched description when the list location was unknown, only a
  company-India remote guess, or a bare India label with no city. A named Indian city protects
  against this description-only check.
  **CR-5 v11.** Retain every structured country across list and detail reuse, including India from recognised source cities without a conflicting country or an `IN KA - …` office. Keep Indiana and Indian subdivisions separate from countries. Preview candidates with `naukri247 backfill-cities --preview-countries`.
  Indian cities, India labels, ISO subdivisions (IN-KA) and structured IN establish India. A bare Indian
  state code requires an India-based employer. For an unlisted town, accept only KA, DL, WB, GJ, JH, OD,
  HP or MH after a comma at the end of a location segment with no foreign country in the text.
  A US city and postal state pair blocks the employer fallback (D-180).
  A foreign worksite in a parenthesis or trailing dash qualifier overrides employer and remote
  fallbacks unless the title or location names India or an Indian place. Market references alone
  do not count. Use the same guard against stored cities and country codes in the publication preview.
  **Mixed worksites (D-180, rules v3).** An Indian feed location can be a sourcing city.
  Override it only when one distinct foreign title qualifier agrees with an explicit employee
  work location or requirement to work there in the same posting. A country title can agree
  with a known city in that country. A city title requires that city. Keep the India guard
  for Indian alternatives in title or description, remote or hybrid options, conflicting sites,
  missing evidence and ambiguous wording. Employer offices, clients, markets and travel alone
  cannot establish the worksite. Recheck conflicting detail-only listings with a fresh body
  even when the list signature is unchanged. On failed refresh retain prior scope. Apply this
  rule in crawl, technical witness verification, published reclassification preview and hold planning.
  After a `filter.RulesVersion` bump, re-read each board without If-None-Match until a complete list commits.
  A list refresh alone cannot re-evaluate a detail-only location. Track the rules version
  on each location exclusion separately. A legacy or older mark needs one fresh detail
  decision even if a stored list signature matches. Give new and changed jobs priority
  across sites sharing the same employer budget of 40 link details or 300 enterprise
  details per run. Leave deferred marks pending. Commit each new decision with the
  board observation, even on a partial list.
  Clear a recovered mark and reuse the existing source and job ID. A confirmed foreign
  job stays marked for the current version. Keep non-location marks and the normal
  SuccessFactors checks of published jobs independent of this recovery.
- **CR-6 Tech classifier — two domains, multi-label sub-domains (D-033, `docs/TAXONOMY.md`):** keep jobs in
  **Software & IT** and/or **Chips & Electronics**; tag each kept job with one or more sub-domains from the taxonomy
  (e.g. `ai_ml` + `full_stack`, or `data_science` alone). Drop the taxonomy's Excluded list (non-software,
  non-electronics engineering such as mechanical/civil/power; and non-tech families) unless the title clearly names a
  kept sub-domain; a bare "Engineer" proves nothing. **Ambiguous titles are decided from the JD text** (stage 2 in
  `docs/TAXONOMY.md`: distinct dictionary skills and domain signals in the requirements vs non-tech signals), and
  sub-domains are refined from strong JD signals. Scope comes from the main duties and mandatory qualifications.
  A weak department or board placeholder (bare platform, engineering, helpdesk, analytics, security, or AI)
  supplies supporting evidence. When observed role evidence is insufficient, retain the posting as
  `tech_unsure` with the appropriate general sub-domain. Keep it unpublished unless the resolver below accepts it (D-180).
  Under D-284, after observing blank text, an otherwise unsure job may qualify by the technical
  title rule in TAXONOMY. Require a technical area plus a compatible function or grade. Engineering
  managers qualify only for explicit data, cloud, platform or software engineering lines.
  Keep requesting required details. Recompute normally on any nonblank
  description. Use `reclassify --title-only --dry-run` to preview stored promotions, then omit
  `--dry-run` to apply. Existing missing-text copy, skills and For you rules still apply.
  For the business occupations in TAXONOMY, require core software or systems duties to override
  the title. Tools alone cannot do so. Request duties for sales and pre-sales engineers. Exclude
  voice or language-led L1 desk trainees and paid course or simulated placement listings.
  Re-evaluate published rows from current inputs even when `details.role_evidence` is missing.
  A definitive exclusion requires an exclusion family, gig evidence,
  contrary duties, or a non-tech department without technical duties. Customer-facing technical deployment,
  integration and support are in scope. Industry terms and customer relationships alone cannot establish
  contrary duties for an engineering or technical role. Generic or preferred tools, including
  Python, SQL, NumPy, and pandas, do not outvote those duties. Each decision records a reason and an
  evidence strength and, when the posting is refetched, writes `details.role_evidence` (version 1) with
  primary, co-primary, and secondary role labels for Stage 2. A missing object means the stored flat
  `subdomains[]` are legacy lower-confidence evidence; this rollout does not backfill them and does not use
  the destructive `reclassify` command.
  **Quality bar:** on the hand-labelled benchmark
  `crawler/internal/filter/testdata/labeled_titles.csv`: keep/drop precision ≥ 95% and recall ≥ 95%, domain accuracy
  ≥ 95%, sub-domain micro-F1 ≥ 0.90 — checked in CI; no one-off words fitted to single titles. The same bar
  is checked on the separate mixed-board holdout in `crawler/internal/filter/testdata/catalog_relevance/`.
  Log drops per reason.
- **CR-6 Second judge (055, off by default).** On ordinary jobs only, require a current
  r1 BGE vector, ≥200 text characters, usable description, the calibrated MA-13 table
  and a winning `none`. For `jd_role` enter at lead ≤ −0.40 and retain through −0.39
  with description lead ≤ −0.04. For strong `title_role` use −0.50, −0.49 and ≤ 0.06.
  Preview only new public exclusions. Recheck held jobs and release on loss of eligibility
  or disable. Preserve owner records, age and reviewer holds. See [second judge](reports/second-judge.md).
- **CR-6 Hidden tech resolver (040, off by default).** The single row in `jobs.hidden_tech`
  controls publication independently of API scoring settings. Only `tech_unsure` may be resolved.
  Require the ordinary domain, India or eligible remote or unknown location, source confirmation,
  moderation, quarantine and hold checks. Also require an absent or unexpired apply-by date
  in IST, even for Browse. Keep ordinary publication unchanged.
  - Require at least 200 Unicode characters of stored description, a current MA-12 vector, picked
    MA-13 labels and **stored lead ≥ 0.2** before rounding. The scorer subtracts the score of
    `none` from the best real score. MA-13 may retain a prior return at 0.2 on refresh.
    A winning `none` cannot qualify. Use the picked labels and their field union
    for every published reader, including SF-4 with all scoring settings off. Preserve all CR-6
    columns. A title or description hash edit invalidates the vector and prediction transactionally.
  - Keep first seen, posted and listed timestamps. Return to the original Newest position. Exclude
    resolved jobs from the MA-6 new jobs prompt and AL-2 even when their IDs exceed the checkpoint.
    LJ-8, LJ-12 and the admin overview count them normally. The staff catalog identifies the decision,
    picked roles and lead while keeping moderator actions separate.
  - `naukri247 hidden-tech status|preview|on|off` reads or changes the setting without a release.
    Preview lists the eligible set regardless of switch position, groups counts by field and role,
    and creates a review file (`--out PATH`). It does not write the database. A change of setting
    takes the job-write lock and announces vector changes to the background reader. The switch
    and prediction changes leave the hold revision alone.
  - **Cost.** At 20,000 shown jobs plus 2,900 unsure, compare both settings to main in the same
    transaction with JIT disabled. Filter unsure rows at the canonical job scan when off. For
    search with the switch off, use main's time as the baseline. With it on, use main's time
    multiplied by 20,500 / 20,000 for the additional candidates processed before the limit.
    Allow the greater of 20 ms or 5% over the respective baseline. All other public readers
    use unscaled main with the same allowance in both modes. The staff list and counts each
    allow 300 ms over unscaled main. See the [report](reports/hidden-tech.md).
- **CR-7 Job fields (full list and methods in `docs/EXTRACTION.md`, EX-0…EX-35 + fixes EX-F1…F6):** title, company, locations (normalised list), country codes, work mode
  (onsite/hybrid/remote), remote scope, **job type** (full-time / internship / contract / part-time / unknown),
  **experience range** in years from an employer's numeric statement ("2–4 years", "0–1 yrs", "3+ years",
  months) with `details.employer_numeric_experience` and original month bounds where applicable. Numeric
  evidence can occur throughout the description. A degree may precede or follow the years.
  Prefer the bachelor path and retain an ordinary path alongside a graduate-degree discount.
  Use the lowest graduate path when neither is present. For ordinary alternatives use the
  lowest minimum. Take the highest applicable minimum across
  simultaneous requirements including skills and leadership. Intersect overlapping role bands.
  Only conflicting statements about the same overall duration leave the result unknown.
  Ignore narrower ceilings when a higher overall band applies. Overall requirements apply
  to every degree path. School, diploma, associate and equivalent-experience alternatives
  cannot replace a bachelor or independent ordinary requirement. A sole Desired Experience list counts, but a
  separate required list makes it optional. A preference about a technology leaves the years
  required. Keep explicitly labelled experience bands even with a parenthetical preference.
  Exclude preferred and nice-to-have sections, company and team history, mentor and founder
  claims, award streaks, benefits, contracts, bonds, notice periods and relative time windows.
  Description months require experience wording. Reject minima of 25 years or more across
  all sources. Retain a parsed employer experience field for replay. It wins unless the existing
  reader selects a clear, required whole-job description statement with known, conflict-free
  bounds strictly disjoint from the field. Compare inclusively in months with open ends.
  Require an experience header or broad career or role requirement. Keep the field for
  specialties, leadership alone, optional or non-applicant durations, competing overall
  years in the title or body, different locations or levels with their own ranges, or a
  header overlapping the field. Derive seniority, eligibility and selected requirements
  from the winner. Store both values and the reason `text over site field` on override. Explicit
  JD eligibility for freshers, new grads, entry-level applicants, or an internship may use the 0–1 filter
  bucket with `details.employer_early_career_cue` (D-083). Conflicting eligibility cues leave the inferred
  range empty. A calibrated title cohort may add a separate `Naukri24x7 suggested` range to extraction
  details (D-077). Each run builds a company ladder from stored numeric employer minima, grouped by canonical
  company ID and title cohort (D-084). With at least five posts in that cohort, suggestions use the nearest-rank
  25th–75th percentile band. Otherwise they use the existing global receipt where available. Suggestions
  never set fresher eligibility. They enter experience filtering only through the For you opt-in in SF-7.
  Salary/stipend when stated, posted date,
  first seen, apply URL, plain-text description (HTML →
  text, keep line breaks and bullets, compressed), description hash, **skills found** (from the skill dictionary,
  MA-2), `fresher_friendly` (MA-5), **`domains[]`, `subdomains[]`, `tech_unsure`** (CR-6; replaces the single
  `tech_category`).
  - **Application closing day (EX-30 in EXTRACTION).** A JobPosting's valid `validThrough`
    takes priority. Otherwise read the latest job-specific date immediately following
    “application deadline”, “last date to apply”, “last date of application”, “last date”,
    “closing date”, “apply by”, “apply before” or “applications close on”.
    Accept ISO, English months in either order, ordinals, two-digit years
    (20xx) and numeric day/month or month/day with dots, dashes or slashes.
    For unequal ambiguous numbers, require at least one valid date in the same description
    with the same separator and year width that proves the order, and none proving the opposite.
    Leave impossible, unresolved, pre-posting and beyond-two-calendar-year dates empty.
    Exclude contract, project, event, financial-year, other-job, careers-page and general
    drive deadlines and labels for joining, interviews, notice, batches, courses, passports,
    permits or offers. Ignore labels whose preceding line or trailing date context names
    another subject, such as a training event, referral programme or tender. A bounded job section or record can establish a deadline
    even when several jobs share an application form. Shared forms alone do not identify a job. A truncated list still provides valid
    evidence for each job read in full. Accept first, earlier and later deadlines from
    fresh job text or structured data. Preserve the stored day when neither was read.
    Keep a JSON-LD job without a deadline when validity precedes posting or exceeds
    the two-year horizon. Unparseable validity remains malformed. Valid past deadlines
    still expire the listing. Version 9 refreshes stored text dates and search copies together.
    All publication, including Browse and matching, includes the entire closing day in
    Asia/Kolkata and ends at the next midnight (LJ-17). See [coverage and limits](reports/closing-dates.md).
- **CR-8 Dedup.** Match by board and source ID first. Within a company, another source can match
  by nonempty requisition or normalized apply URL. Lowercase the host, remove fragments, trailing
  slashes, `utm_*`, `gh_src`, `lever-source`, `lever-origin`, `source`, `ref` and `src`. Keep
  `gh_jid`, `jid`, `job_id`, `jobId`, `id`, `req`, `reqid`, `requisitionId` and `posting` unless
  the same value is a full path component. Compare keys case-insensitively.
  Two different source IDs on one board require matching title words even for a shared key.
  Across boards a shared key can establish identity. Text alone always requires matching title
  words, including seniority and numbers, ignoring case, order and punctuation except + and #.
  Check long, similar descriptions for alternate boards, city copies and replacements of absent
  sources. Keep the city union. Agency repost matching remains future work.
  On a full observation, partition shared jobs using fresh source facts before updating the job.
  Prefer the closest title to the existing job, then its link and oldest source. Retain that job ID
  for saved and tracked references. Move incompatible sources with their first-seen dates and
  known publication dates. Migration 045 retains source titles, dates and locations going forward.
  Rules version 5 invalidates older list validators once. Legacy shared sources need fresh details.
  `naukri247 folded-jobs --dry-run` estimates splits from stored sources and flags missing titles.
  Each live source keeps its own scope
  decision, separate from source presence. When those decisions disagree, the canonical labels come from
  the eligible source with the stronger evidence and then the lower board and source id. Rejecting one
  source does not erase another source's keep or create an expiry. An identical repeat does not rewrite
  the canonical classification or bump the publication revision.
- **CR-9 Expiry:** a posting missing from **2 consecutive successful** crawls of its board is removed; a job with
  no sources left is **deleted right away** after writing a ~0.1 KB fingerprint to `jobs.expired_jobs` (kept
  90 days). Crawler migration 024 records canonical removal times in the same transaction for TR-4.
  Failed crawls never count as missing. A deferred robots failure contributes no miss or closure.
  Count only the final board outcome. A recovered board has no failure mark. A second robots
  failure keeps the normal skip reason and diagnostic category and cannot trigger a third pass.
  Report deferred, retried and recovered robots boards separately from 429s.
  A posting that is still present but rejected or held does not accrue an absence miss.
  Hide a source only for its own whole status line or element (“Position closed”,
  “Applications closed”, “Applications are now closed”, “This position/role/job is closed”,
  “No longer accepting applications”, “This position has been filled”), or “Closed” immediately
  after place or job type in the card header if the block has no “Open”. Only “No other resource should be assigned on this PRF” and
  minor variants establish a reservation. Keep the ID. Rotate hidden detail requests within
  one tenth of the career-page or enterprise domain budget. A full unmarked replacement
  on the list can reopen the job. Failed probes cannot.
  A complete repeat, a changed detail, a missing description, and an HTTP 304 confirmation keep that source
  present. Two genuine absences still expire it. If that was the last source, the canonical job is deleted.
  If a rejecting source remains, the job stays and is unpublished. An in-place scope update can unpublish a
  canonical job without deleting it or its tracker snapshot. A crawler change to publication eligibility
  bumps the same publication revision as a hold, so a stalled crawl timestamp cannot leave a stale outage
  export eligible. A company rename updates matching expiry fingerprints in the same transaction and
  preserves their original expiry timestamps. An empty or invalid Keka or Zoho portal is a board failure
  and contributes no misses. Freshteam also treats an empty list or invalid portal as a failure.
  A Recruitee offers shell with no offer elements, trailing content, a second root, or an offer status
  other than `published`, `closed` or `draft` is a board failure and contributes no misses. A Teamtailor
  response with trailing content, a second root, more than one channel, or an empty channel without a
  title is a board failure and contributes no misses. A titled Teamtailor channel with no items is a
  complete list. A board failing 3 runs in a row is marked failing and reported.
- **CR-10 No write churn:** unchanged postings cause no row writes (small disk, avoid bloat).
- **CR-11 Seed list:** `data/seed_boards.csv` (company, domain, platform, token/tenant/site, how found) with ≥100
  boards verified to return 200 and at least one India/India-remote job, across the allowed platforms. Source it
  **India-first**: Indian product companies, unicorns and funded startups, and the big global capability centres
  (GCCs) — not US new-grad lists. An optional `inactive_reason` keeps the historical row and excludes it from
  crawl and seed verification. Inactive seeds do not generate missing-job observations. 02c-2 adds 197 active
  boards (181 Keka and 16 Zoho Recruit) from the 2026-12-02 verified checkpoint after deduplication by domain
  and token. Each promoted row records `verified 2026-12-02` in `how_found`. D-090 keeps all 52 Workday
  seeds paused under D-088. **02f-f (D-091):** `company` is the employer's display name for every seed,
  including inactive rows. Prefer a published ATS employer name, then the employer site's title on an
  owned domain, then a reviewed manual name. Strip recruitment headings and collapse whitespace.
  Boards sharing a domain must use the same name. CI rejects raw lowercase board or domain slugs,
  except documented brand spellings, as well as recruitment headings and repeated whitespace.
  The 02f-f names have row-level provenance in `data/research/02f-f/names.csv`. The crawler upserts
  names by domain, so changing a display name preserves company and board identity.
  **02f-e.** The [survey](../data/research/02f-e/survey.csv) covers all 52 paused Workday companies.
  AstraZeneca's Eightfold seed reuses the existing `astrazeneca.com` company and name.
  Eightfold retains the employer ATS requisition, using the display requisition when the ATS field is absent.
  The existing CR-8 merge attaches alternate sources by company and requisition or normalized apply URL.
  The supplemental survey qualified Eightfold and Fortive on their own domains. The seed now has 524
  active boards before 02f-g, including the three Eightfold sources. 02f-g adds the verified
  Mastercard Phenom board using its existing `mastercard.com` domain and name, for 525 active
  boards. All 52 Workday rows stay paused. [Phenom site review](../data/research/02f-g/sites.csv)
  **02c-3 (D-094).** The Common Crawl inventory records 143 Darwinbox and 204 Freshteam leads, including
  three possible company duplicates held against current seeds. Seed promotion requires a complete
  India-tech verification, a reviewed employer name and identity, and room in the 4 h 45 min forecast.
  Twelve Freshteam boards qualified with 137 India-tech postings at verification, bringing the roster to
  537 active boards and the scheduled forecast to 4 h 26 min 33 s.
  [Candidate and source receipts](../data/research/02c-3/)
  **D-188 · New-board admission.** Existing rows, including paused boards, retain their status.
  A new automatic proposal needs a successful, untruncated `seeds verify --count-tech` sample with
  an explicit completion marker, current evidence format and `filter.RulesVersion`, started within
  the preceding 24 hours (inclusive, Unix seconds, measured at promotion). The CLI date is provenance
  only. A future timestamp, missing evidence, conflicting receipts, ambiguous identity or location,
  a failed or incomplete required detail, or inconsistent totals means review with no addition.
  A witness or historical aggregate cannot establish completeness. Count identical source IDs once.
  Recheck eligibility after available detail (CR-5), including confirmed foreign worksites. Count all
  distinct eligible postings, including unsure and non-tech, before applying the technical threshold.
  Require **at least five** and **strictly more than half** confidently technical (CR-6 keep,
  strong or corroborated, resolved and external). A tie fails. Keep source restrictions, duplicate
  and employer checks, job-type and request validation, and the strict 4 h 45 min forecast. Review
  rows consume no budget. No extra network calls, scheduled seed filtering or publication changes.
  Historical exceptions do not relax the new automatic proposal rule.
  [Decision examples, receipt fields and manual paths](reports/board-admission-quality.md)
  **Company opt-out.** Set `inactive_reason=company_opt_out_YYYY-MM-DD` in the affected active line
  of `data/seed_boards.csv`, using the request date, then run the standard crawler update with the
  approved commit (`bash tools/release/crawler-update.sh <full-sha>` from the orchestration folder).
  The updated crawler skips that board and replaces the public coverage roster at the next scheduled
  run. Historic sources follow CR-17 and LJ-11. The public `/bot` policy gives companies the
  `privacy@naukri247.tech` opt-out address and the crawler-specific robots.txt directive.
- **CR-12 CLI:** `naukri247 migrate | crawl [--platform P] [--board T] [--limit N] [--jsonl PATH] | stats |
  reextract [--dry-run [--calibration-report]] [--batch-size N] | seeds verify |
  publication-holds plan|apply|rollback`.
  `seeds verify` defaults to one diagnostic witness. `--count-tech` adds full evidence to JSON reports
  and JSONL checkpoints. `--keep` requires that mode and exports only quality-screened candidates.
  `naukri247-discover promote` evaluates receipts offline, writes a proposed seed CSV and records
  per-candidate counts, reasons and cost in `results.csv`. Only that step applies the roster and
  runtime budget. The publication-hold command `plan` writes nothing and prints source ids, before/after
  classification, geography, and job type, reasons, reviewed role evidence, and impact counts for at most
  500 jobs. Action `hold` unpublishes the job. Action `relabel` keeps an in-scope job published under the
  reviewed labels. `apply` rejects a stale reviewed basis before any write. An exact retry does not bump
  the publication revision. `rollback` releases the hold or restores the captured labels. Both are reviewed
  catalog writes and need a separate owner approval. Stage 2 reads `jobs.published_role_evidence`, including
  the legacy synthesis for rows without typed evidence. The API does not receive the hold table.
  `reclassify` remains the destructive path and is outside this rollout. Each crawl stores and prints a summary: boards ok/304/failed, postings seen, kept, new/updated/
  expired, bytes downloaded, duration. Stdout and `--report PATH` list every failed board with company,
  platform, board identity and reason (such as `challenged`, `workday_challenge_stop`, `http_403`, `http_404`, `timeout`,
  `empty_portal`, `invalid_portal` or a family cooldown). Workday and Zoho Recruit identities include the site.
  `--report PATH` includes per-platform `Challenged` board counts and per-board HTTP attempts and duration.
  For optional career card pages, report a refusal in the board line and
  `Failures` with the note “list read, job pages refused”. Use `challenged`,
  `http_403`, `http_429`, the family cooldown or `retry_after_too_long`.
  Count challenges in the run and platform totals. A robots exclusion only adds
  `detail_issue=robots` to the board line. The list still determines board
  success, closing, stored counts and freshness. Thus `Failures` can include
  detail refusals beyond the number of failed boards.
  A pending robots or rate-limit retry discards partial decision and JSONL rows.
  The final attempt supplies the diagnostics.
  The summary line includes `challenged=N`. Optional `HEALTHCHECKS_PING_URL`.
- **CR-16 Versioned experience and skills (D-083):** crawler and `reextract` use the same rules for
  experience, seniority, fresher eligibility, and required/preferred skills. Every change to those rules
  increments `extract.Version`. Re-extraction uses stored descriptions and migrates older open job rows in
  independent batches, committing the version with the job, skill links and search fields. It preserves
  listing dates, descriptions, URLs, source links and unrelated facts. A read-only dry run can run before
  migration 015 and prints stable before/after counts for the published feed.
  Use one pgx write batch per locked transaction. A missing search row or failed statement
  rolls back the whole batch. Resume skips completed version upgrades.
  Advance a source hash together with the canonical hash only when the stored inputs reproduce
  both previous hashes with the normal crawl encoder. Use the original description hash,
  refreshed coverage and sorted skill IDs. Leave unverified hashes and geo-rejected sources
  alone. A subsequent full crawl still checks every hashed field, publication dates and
  calibrated suggestions. Pipeline the writes for any necessary replacement.
  Version 8 decodes complete HTML character references in titles once at the shared
  posting-to-storage boundary. Keep source identifiers, URLs and list signatures intact.
  During the upgrade, decode earlier titles in the same batched update, retaining job and
  source IDs, first-seen and publication dates. Reusing a version 8 title never decodes
  it a second time. Short metadata labels such as Location and Job ID leave the current
  skill section open, including when the same line continues into qualifications.
  A stated range such as “6 Months - 2 Years” retains the 6 and 24 month endpoints
  and uses 0 and 2 for year filtering.
  Version 7 compares required and preferred skill names together for each published job.
  The preview counts jobs with any gain and any loss independently and prints up to 20 names
  per direction by distinct job count, breaking ties by name. A rename appears in both
  directions. A change of band alone does not affect these counts.
  Version 6 adds paired counts of jobs gaining or losing all filter-year evidence and jobs
  whose stated filter minimum rose or fell when both sides have one. A maximum alone counts as
  evidence. A missing minimum is never treated as zero. Company calibration is refreshed
  in `details.suggested_experience` even on current-version rows. With `--dry-run --calibration-report`, each
  stored stated minimum is held out before its company's band is computed. The report shows per-cohort coverage,
  mean band width and prediction counts for company and global bands, plus the number of archive suggestions
  the re-extraction would change.
- **CR-15 Model-assisted classification on Mudit's GPU (D-036):** rules decide the clear cases (clear keep / clear
  drop by title or department). **Every posting the rules can't decide clearly** (ambiguous title, JD-stage decisions)
  and every kept posting's sub-domain tagging go to a **free open-source instruct model** (permissive licence,
  e.g. Apache-2.0/MIT, ~7–14B, fits in ≤ ~24 GB VRAM) run in **batch bursts after each crawl** on Mudit's server:
  - queue table in `jobs` (posting id/hash, title, department, plain-text requirements + responsibilities); results
    cached by `description_hash` + model version (each JD labelled once); output is schema-validated JSON
    (keep, domains[], subdomains[], confidence, short reason) using the taxonomy + labelling principles + a few examples.
  - until the model answers, the rules decision stands; if the GPU or server is unavailable, rules alone continue
    (`tech_unsure` marks undecided ones) — nothing user-facing depends on the GPU.
  - postings the rules would drop but that are only *ambiguous* are kept in the queue so the model can rescue them
    (recall).
  - **GPU etiquette:** GPU 0 only (`CUDA_VISIBLE_DEVICES=0`); start only if GPU 0 has < 2 GB used and < 10%
    utilisation, else skip and retry next burst; cap GPU memory (e.g. 60%); load → classify → unload (never hold
    the GPU between bursts); `nice -n 19`; max ~60 min per burst; log GPU minutes, items and throughput per burst.
  - everything (Python via uv, model files, caches: `HF_HOME`, pip/vLLM caches) inside `~/Crypto_Paper_2/naukri247/`;
    public job data only.
  - **quality:** the model path must reach the CR-6 bar on the repo benchmark, run on Mudit's server (CI can't use a
    GPU; CI tests the queue, prompt building and JSON parsing with fixtures); the orchestrator re-checks on hidden sets.
- **CR-13 Schedule (D-087):** the helper cron runs at 05:30, 13:30 and 21:30 IST with a 5 h limit.
  The crawler CLI gives the run 4 h 45 min before cancellation and summary output. Workday, Eightfold,
  Keka and Zoho Recruit each have a sequential queue alongside the other platforms. An unfiltered
  database crawl assigns each eligible Workday and Eightfold company domain to one stable eight-hour
  UTC slot. The three reviewed Eightfold sitemaps occupy separate slots in order of
  Qualcomm, Ericsson and Infineon. Targeted crawls and diagnostic exports use the explicitly selected active boards.
  After the first pass, boards deferred on an ordinary
  429 outside Eightfold are eligible for one late pass within the same deadline and wait cap. The summary counts each scheduled board once and reports the final outcomes and
  late recoveries by platform. Unfinished work cannot advance missing-job counters.
  Separate browser sweeps and company discovery remain planned.
- **CR-14 Runs on Mudit's server:** a Go binary built there with a user-space Go toolchain in
  `~/Crypto_Paper_2/naukri247/go/` (`source env.sh` sets GOROOT/GOPATH/GOCACHE inside the folder), code copied with
  rsync, run with `nice -n 19`, under ~1 GB RAM, secrets from `config/crawler.env`.

- **CR-17 Board and source confirmation (D-088).** The crawler sets board `last_ok_at` and source
  `last_seen_at` together after a complete 200 or 304. A 200 confirms only retained source IDs present
  in that response. A 304 confirms sources that belong to the last complete list and have no pending miss.
  Truncation clears the ETag and leaves the board's confirmation time and unseen sources untouched.
  A Recruitee or Teamtailor document the reader rejects is a failure: it does not move `last_ok_at`
  and it does not advance absence.
  At any coverage, a truncated employer list confirms only IDs observed on that list
  that pass the location and tech gates and have nonempty text read now or validly
  reused, with the following D-284 exception. For `careerpage` JSON only, a
  current identified job with an independently decisive technical title may be
  confirmed without text. Apply this to new and stored jobs. Keep the location,
  internal-only and exclusion checks. A department, weak title, unresolved decision,
  missing ID or failed required detail cannot qualify. A refused optional request
  cannot change a stored decision. Use the board run time for confirmed IDs.
  Keep duplicate or rejected rows as partial-list evidence. They cannot establish
  absence, and do not prevent other valid rows from confirming their own presence.
  Never advance misses, close jobs, save a validator or advance the board rules
  version on truncation. Failed reads, challenges and lost country filters confirm
  nothing. Age alone only affects publication (LJ-11). CR-9 still handles confirmed closures.
  The release backfill reconstructs board successes from scheduled report rosters and outcomes. Older
  reports can use the exact historical seeds and, when needed, the corresponding crawl log. For sources,
  estimate from the board's last success when the row was already present at run start and has no pending
  miss. With no evidence, use the Unix epoch. See [release commands](reports/02f-d-last-checked.md).

### Employer-stated experience from title and description (02e-f)

Recognize clear overall experience requirements in the employer's title and description, including
open-ended and abbreviated years, whole-number decimals, field or role durations without
the word experience and explicit experience-level labels. Optional sections end at required
headings even inline. The combined “Requirements and preferred experience” heading is required.
Keep up to eight private statements under `details.experience_requirements` as specified in
EXTRACTION §4. Recompute eligibility, the 24-month veto and suggestion eligibility after
resolving alternatives. Keep evidence separate for an overall minimum and for skill-specific,
preferred or leadership requirements. When a title range and a description statement of role or overall rank both exist, keep their
provenance and apply the overlap of the two ranges. A skill-specific, leadership, or preferred
description does not narrow that title range. An empty overlap, or an unresolved role-level conflict
inside the description, stays unstated, and the original bounds stay in `details.experience_provenance`.
A duration the title marks preferred or optional is not a requirement. Leave uncertain text
unstated. Numeric employer evidence takes precedence over a title-level estimate. Associate and
Assistant Vice President share the AVP calibration cohort; Senior and Executive Vice President stay VP.
A title that names two different executive grades is not in a calibration cohort. Display seniority is
unchanged. Any new estimate
cohort must meet the existing evidence gates and keep the estimate label. Test legacy data and
provide a bounded re-extraction plan for previously stored listings.

## 5. Data model

- **DM-1 Schemas:** `jobs` (owned by login `naukri247_crawler`: companies, boards, jobs, job_sources,
  expired_jobs, crawl_runs, coverage_roster, skills dictionary) and `app` (owned by a separate app login, created in a later
  milestone: everything about users). The crawler login can never read `app`. The API login reads the published
  jobs, matching, catalog and coverage views in LJ-1.
- **DM-2 Users' data (`app`):** users, sessions, totp_secrets (encrypted), recovery_codes (hashed), profiles and
  their sections (education, experience, projects, skills, achievements, links, preferences), resume_uploads
  (private-copy metadata only; no extracted text), search preferences, job actions (hidden / not interested),
  applications with embedded job snapshots and status history (TR-4), and the security event log.
- **DM-2a Users table (`app.users`)** — users are identified by an **internal numeric id**; other tables reference
  `users.id`: `id` (bigint identity), `email` (lowercase, unique, **required**), `email_verified_at`, `username`
  (**required**, unique, lowercase; chosen first in email signup), `full_name`, `password_hash` (Argon2id;
  required for email signup, nullable for Google-only accounts), `google_sub` (unique, nullable),
  `totp_secret_enc` (encrypted, nullable), `totp_enabled_at`, `created_at`, `last_login_at`, `status` (active / locked /
  deleting), first-sign-in profile-prompt state. Related: `recovery_codes`, `sessions`, `email_codes` (AU-6),
  `security_log`. Pending signup/Google-onboarding records are expiring, restricted authentication state;
  they are not completed users or ordinary signed-in sessions.
- **DM-3 Size:** ~10 KB per open job all-in; database ~7–13 GB at 0.5–1M open jobs. Keep under 25 GB (alert).
- **DM-4 Compact search table:** `jobs.job_search` holds only what filtering and scoring need (job id, domain
  bits, sub-domain ids, experience range, job type, work mode, city ids, location_unknown, fresher_friendly, posted date, salary
  range, skill ids as an int array) — ~150–200 bytes per job so the whole table stays in the database's RAM. Full
  descriptions are read only for the job page.
- **DM-5 Same region:** the API server runs in the same Azure region as the database (East Asia today).

## 6. Profile (milestone M4)

- **PR-1 Sections** (mirrors how the owner builds resumes): basics (name, headline, current city, contact email
  optional, phone optional, links: GitHub, LinkedIn, portfolio, LeetCode/Codeforces, other); summary; education
  (institute, degree, branch, start, end / expected graduation, CGPA or %, coursework); experience (company, role,
  type: full-time / internship / contract / freelance, start–end, location, work mode, tech used, bullet points);
  projects (title, one-liner, **tech stack**, role, team or solo, dates, links, bullet points); **skills — exhaustive**
  (grouped: languages, frameworks/libraries, databases, cloud/DevOps, ML/AI, tools, concepts; each with optional
  level beginner/intermediate/advanced and years); awards and achievements; certifications; publications;
  availability (notice period, earliest joining date, graduation date); work preferences (**target roles picked from
  the taxonomy's sub-domains**, job types wanted,
  work modes, preferred locations, open to relocate, expected salary/stipend, company types).
- **PR-2 Years of experience** are computed from full-time experience (internships shown separately); the user can
  override.
- **PR-3 Resume upload:** PDF or DOCX, ≤ 2 MB, read in memory. A private copy is kept only after
  an explicit profile save, only when the user opts in and storage is configured (production default: none).
  R2 uses the S3-compatible storage interface; resume_uploads contains metadata only. Users can delete copies. Extract text (PDF text layer / DOCX XML),
  split into sections with rules (in a single-use JVM launched by the Spring Boot API on Azure — PDFBox for PDF, POI for DOCX; never on
  Mudit's server), map to PR-1 fields, match skills against the skill dictionary (MA-2), and show a
  **draft profile for review** — nothing is saved until the user confirms; every field stays editable.
  Link targets come from PDF URI annotations, DOCX hyperlink relationships and visible URLs; no URL is fetched.
  `mailto:`/`tel:` fill contact email/phone; safe http(s) profile links receive familiar host labels (LinkedIn,
  GitHub, LeetCode, Codeforces, Code360, Kaggle, etc.), personal-site roots use Portfolio, other anchors retain
  their visible label. Links inside a project stay with that project; lists deduplicate and cap at ten.
  Headings tolerate case, punctuation and `&`/`and`, including contract/freelance work, professional experience,
  work history, personal/academic/key projects and awards/achievements/honors. Skills-table category cells are
  excluded from the flat skills list and do not become sections. Clear entry headers, date lines, labels and
  bullets fill the existing structured PR-1 fields. Month dates stay `YYYY-MM`; year-only dates are retained for
  review without inventing a month. Uncertain text stays editable and marked Check this; section boundaries
  prevent experience from being appended to projects. All 04c input, expansion, text, timeout and admission
  limits remain in force. One slot covers admission through child exit. Extraction and rules share a five-second
  deadline. Kill and reap the child on timeout, interruption or shutdown. Pass data only through pipes with
  an empty child environment and bounded memory. A timeout permits the next upload without an API restart.
  User-facing API copy uses **resume** (D-057).
  **No AI parsing in v1** (no AI budget; future feature, QUESTIONS Q-05).
- **PR-4 Parse failures** give a specific message and a way forward (copy in UX-SPEC §6): wrong file type, too large,
  password-protected, scanned image with no text, empty/unsupported layout, partial parse (show what was found and
  highlight empty sections). The user can always continue manually.
- **PR-5 Completion:** the profile page keeps four equal checks for basics, at least one of
  experience/projects/education, ≥5 skills, and work preferences. All four make it complete.
  Matching requires only ≥5 skills in a saved profile. This applies to For you, personal scores
  in All jobs and details, default and named searches, alerts and the MA-15 sweep. With fewer
  skills, For you says “Add at least 5 skills to your profile to see your matches.” and links
  “Add skills” to `/profile?edit=1`. Keep the existing prompt when no profile has been saved.
- **PR-6 Saved view (D-075):** `/profile` shows the saved profile in a contained column: a compact identity
  header, only the sections that have saved content, profile links, one actionable empty treatment, and a
  labelled **Edit profile** action. The empty-headline hint describes the headline without saying an
  employer can see the private profile. `/profile?edit=1` opens the existing editor directly (onboarding
  "Build profile" and account "Edit profile"). Any other `/profile` query is redirected away before the
  session gate, keeping only a lone `edit=1`. From signed-in Jobs, **Profile** opens the same saved view in
  a side panel (full screen under 720 px) with Close, Edit and Open full page. The panel names itself while
  loading. Its editor keeps the fields, Save and Cancel on the first screen; resume and completion stay in
  a closed disclosure. Cancel, Close and Open full page do not drop a save that has already been sent; they
  wait and say so. Page and panel share one client. The full-page editor keeps its rail, upload and preview.
  The saved view renders from the session and profile responses; catalog and resume copies load only when
  editing. No new API, schema or storage.

## 7. Search preferences — separate from the profile (milestone M5)

- **SF-1 Independence:** V005 stores search preferences as session-owned rows in `app.search_preferences`.
  Search edits never write to the profile. The profile still supplies matching skills, qualifications and other
  scoring context. Profile edits are a separate action.
- **SF-2 Default search:** For you uses the current matching-ready profile (PR-5). Empty roles,
  job types, cities or work modes impose no restriction of their own. Explicit empty lists
  clear profile choices. When roles, cities and modes are empty and remote India is off, show
  “Showing any role, place and work mode. Choose yours in Edit search.” above the list.
  The default follows the profile until the user selects
  **Save as my default**. Removable chips summarise the active filters. **Edit search** opens **Your search**,
  with one editable line per active filter. The stored default keeps the selected sort and explicit filter
  values, including cleared profile-derived controls. **Reset to my profile** removes the stored default
  and rebuilds the active search from the current profile with **Best match**.
  Confirm before discarding unapplied form edits or unsaved search changes.
- **SF-3 Saved searches:** up to five named searches besides the default. Users can create, edit, rename,
  delete and switch searches in For you. Names are trimmed, limited to 60 characters and compared
  case-insensitively within an account. **Default search** is reserved. The cap is enforced for concurrent writes.
  Each saved search stores its sort in the same JSON document as its filters. Older documents without a sort
  use **Best match**.
- **SF-4 Filters** (plus the extraction-based ones in `docs/EXTRACTION.md` §5: seniority, shift, education level,
  batch year, max notice period, no bond, stipend): **Field** (Software & IT · Chips & Electronics, either or both) and **sub-domains**
  (multi-select chips from `docs/TAXONOMY.md`, OR within the list); experience (years range) and an **experience level** (Any / Freshers / Early career, MA-5); job types
  (full-time, internship, contract, part-time); work mode (remote, hybrid, onsite); locations (multi) plus
  "include remote jobs open to India"; posted within (1/3/7/30 days); minimum salary (with "hide jobs without
  salary"); companies include/exclude; must-have skills; minimum match %.
  05d exposes the existing matching API controls. Qualification eligibility uses the profile. Standalone seniority,
  shift, education level, batch year, notice period, no bond and stipend controls are future work.
  For N days the existing inclusive cutoff is UTC midnight of the search day minus N days.
  Exclude the next UTC day and later. SQL and in-memory comparisons use the same bounds on
  eligible effective timestamps. Pin the search day for appended pages. Literal partial periods
  remain display-only even with `approximate=false`. India display boundaries do not shift this filter.
- **SF-5 Hard filters:** jobs that fail an active filter are never shown.
- **SF-7 Experience source and estimate filter (05f, D-112/D-115).** Show the profile's effective
  full-time years and make the existing override directly editable from Experience. In For you,
  make it clear whether the active range follows the current profile or is a custom search range.
  A follow-profile control restores profile years without clearing other saved settings. Preserve
  old saved ranges, including deliberately open ends, and keep records without the new option compatible.
  The **Use estimated experience in filters** option defaults off. When on, use a validated numeric
  suggestion as an alternate range only for listings without employer-stated years, and apply
  the active overlap rule. Preserve the estimate label and the separate truly unknown-experience
  control. Effective default search applies the same eligibility for browsing and digests.
- **SF-6 Unknown location:** jobs without a location are shown by default with a "Location not stated" tag; a
  filter "Hide jobs without a location" removes them.
  After `ProfileCatalog.norm`, a whole location entry of `anywhere in india`, `anywhere india`,
  `anywhere`, `india`, `all india`, `all over india`, `across india`, `pan india`, `any city`,
  `any city in india`, `any location` or `any location in india` matches every stated city.
  Keep it as one entry. Give the same place credit as a named city in both scoring modes.
  Prefer the named-city reason when one matches, otherwise use “<City> is in India, as in your search.”
  Preserve unknown-place, remote, relocation and work-mode rules across For you, All jobs and alerts.
- **05d API:** `GET /api/search/preferences` loads the profile-derived filters and saved records for the session.
  `PUT` and `DELETE /api/search/default` save or reset the default. `POST`, `PUT` and `DELETE /api/search/saved`
  create, update and remove a named record. Writes require the application origin, session-bound CSRF, and JSON
  bodies capped at 8 KiB. Updates and deletes require the current version and return `409 search_conflict`
  when it differs. Reads and writes have separate per-account limits. Responses use `private, no-store`.
  Names, IDs, versions, filter values, sort and cursors stay out of URLs and browser storage. The ranked session keeps
  its working copy in memory. Search rows are private app data on the primary database.

## 8. Matching — rules by default and optional signals (milestone M5)

- **MA-1 Score** (0–100) for each job that passes the hard filters:
  skills 50% (MA-1b), role fit 20%, experience fit 20% (full inside the search range,
  falling off outside) and location/work-mode fit 10%.
  In both scoring versions, place and mode each contribute half of that component.
  With no city and no remote wish (remote mode or remote India), give full place credit
  and say “You chose no city, so any place fits.” With no mode selected give full mode
  credit. Both rules apply even without job evidence. An unstated selected component earns
  half. When both are selected and the place is unknown, keep half for the whole component.
  Role fit is the fraction of the job's stated sub-domains selected in the search.
  With no target roles in the search, give full role credit even if the job states none.
  With targets but no stated job roles, give half credit. Keep missing evidence and
  explanations in both cases. Title seniority describes the opening as in MA-3a.
  Freshness affects ordering within a band only.
- **MA-2 Skill registry** uses `crawler/internal/skills/registry.json` for job extraction,
  résumé parsing and profile lookup. Each normalized name and spelling has one owner.
  Retain merged names as aliases for earlier jobs and profiles. Combine duplicate known
  skills within each profile, project or experience list, keeping the highest level and
  most years independently. Keep unmatched retired profile names editable as custom text.
  CI regenerates `profile-catalog.json` with the registry SHA-256 and checks canonical and
  alias parity. Keep Name, Category and Aliases for the editor. Stable ID, Kind, Families and
  Implies are additive metadata. Families and implications do not affect matching.
  The crawler synchronizes names and alias owners without deletions or repeat writes.
  Classification stays on its existing 161-skill dictionary. See EX-F3, EX-F6 and EX-15.
- **MA-3 Bands:** 80%+ "Strong match", 60–79% "Good match", 40–59% "Possible match", below 40% hidden behind
  "Show more". MA-3a limits the band when experience is unverified. The % is shown on every job card.
  In For you, keep the percentage badge clear of company and title text across one to four columns
  at 320–1920 px, including long unbroken words and both panel states.
- **MA-1b Extraction-aware:** Use per mille. If the profile has no skills, award 500 on
  every job. Otherwise, award 150 when the job lists no skills (58% at most overall).
  Both cases have missing skill evidence. Otherwise count each distinct skill once,
  with weight 3 for required (EX-15) and 1 for preferred. Required takes precedence.
  For each held skill use its highest strength, 700 for listed, 850 for project or
  experience use, 1000 for ongoing use or use ending within the last 24 months.
  Sum weight times strength over matches. Divide by the total job weight clamped
  to 9–18, discarding the remainder, and cap at 1000. Keep the full lists for MA-4.

  Qualifications can be stated under headings or in explicit prose. Inline optional cues
  count as preferred. Ambiguous aliases require nearby skill evidence.
  A separate crawler pass reads qualification clauses under duties or unfamiliar headings.
  In every section exclude exact normalized clauses reviewed as employer boilerplate
  (EX-15), plus clear company introductions, perks and applicant notices. Repetition
  across four or more distinct titles at one employer queues a clause for manual review.
  Keep actual work, explicit stacks and requirements even when repeated. Match the
  reviewed digest across employers and keep the source text unchanged.
  Store at most 40 distinct duty skills internally. Fields and crafts count as preferred,
  except that primary product management and technical program roles keep craft evidence
  in its ordinary band. Exclude names forced to preferred by this rule from both counts below. Include eligible duties
  as medium-confidence requirements if no direct requirement remains or if the two direct
  lists together contain fewer than three distinct names. When filling an empty required
  list with three or more preferences, keep those preferences even if repeated in duties.
  See EX-15 and TAXONOMY. The score formula and profile handling stay unchanged.
  Keep `skills_duties` out of API responses
  and screens. The read-only re-extraction preview counts jobs gaining their first skill,
  split by direct qualification evidence (including headings and preferred) and duty fallback.
  Education/batch eligibility (EX-11…EX-14) can be switched on as a hard filter.
- **MA-3a Experience evidence and bands (05f, D-115).** When experience is unverified for the
  active range, explain the uncertainty and withhold the Good and Strong bands. Do not use title
  confidence itself as a measure of fit. A title may indicate a more senior role without providing
  a defensible years requirement. Inferred fresher friendliness cannot override conflicting
  employer-wide years. An unbounded search retains a neutral experience score. Employer years
  remain verified evidence when the search has no years bounds, and missing or estimated years
  still limit the band. When a post gives no employer years (and no unusable range) but carries
  `fresher_tier` `fresher` or `early_career`, it counts as 0–1 years of verified employer evidence
  ahead of `suggested_experience`, with reason `"Fresher role."` or `"Early career role."` (plus the
  usual outside-range suffix). Cards and the job page omit `"0–1 years"` for such jobs, and branded
  alert emails show `"Fresher"` or `"Early career"` instead of `"Experience not stated"`.
- **MA-4 Why this job:** up to 3 matched skills, up to 2 missing skills, and one line each for experience and
  location fit.
  Return `cardInformation` on ranked cards and inside the personal MA-11 `match` only.
  No skills means both required and preferred lists on the current job are empty, independent
  of the profile and any hits or misses. Unusable employer years take priority (`unclear_years`).
  Missing or suggested years give `no_years` or, with neither skill list populated,
  `no_years_or_skills`. With verified employer years return `no_skills` or `complete`.
  This is display information only. Preserve MA-1 and MA-14 percentages, bands, reasons,
  filtering, ordering, MA-7 paging and alerts. Keep the existing fields for older clients.
- **MA-5 Fresher tiers (D-084, D-180):** flag a job on an employer-stated minimum of 0–1 years, affirmative
  applicant eligibility (including eligible graduation batches), or a title that names an early-career
  role. An employer minimum of 2+ years, a senior title, or conflicting eligibility prevents the flag.
  References to mentoring or working with early-career employees supply no eligibility evidence.
  Record the qualifying reason in `details.fresher_friendly_reason`. Each flagged job has one tier.
  **Fresher:** internship, apprenticeship, no experience required, freshers can apply, graduate or
  entry-level eligibility, an eligible batch, a graduate or entry-level title, or a stated minimum of 0 months.
  **Early career:** a stated minimum of 1–12 months, or a junior title with no stated minimum. The Early
  career filter returns both tiers. The published view appends `fresher_tier` (`fresher` / `early_career`,
  null when unflagged), computed from stored facts, so existing jobs need no re-extraction.
- **MA-6 Score on demand, only for active users (user's rule, 2026-11-02):** nothing is scored in the background for
  inactive users. When a user opens the job list or changes filters, the API (1) applies the hard filters in SQL
  (indexed), (2) scores the candidates in the API (not in the database — the database is the scarcest resource),
  (3) sorts by band and the selected order, and (4) keeps the ranked list of job IDs as a **snapshot** for
  ~30 minutes, bound to the user and the hash of the effective search inputs, including sort.
  **Best match** orders each band by descending percentage and breaks ties using LJ-14.
  **Newest** orders each band by LJ-14. The stable sort retains the SQL evidence order on ties.
  Rank up to 1,00,000 eligible candidates. Keep up to four lists per account and 64
  overall, evicting the oldest lists to remain within 1,280,000 ranked entries.
  - **Ready matching facts (043).** Store the typed output of `published_matching_jobs`
    with each job's inclusive apply-by date and latest qualifying source deadline
    (maximum of each source's IST date plus 7 or 14 days). Before the confirmation
    backfill the latter has no limit. Compare both dates with the current IST day
    at read time. Preserve the canonical view for comparison and rollback.
    Update on job, source, company name, platform, moderation, quarantine, hold,
    role, level, hidden-tech switch and backfill changes in the writing transaction.
    Use `NAUKRI247_READY_MATCHING=on` after a restart for candidate, page, watermark,
    browse score and digest reads. Default off. Without the projection or a complete
    fill, serve the original view. Keep tracker visibility and all scoring rules.
    Run `naukri247 check-matching` to compare both forms. Report missing, extra,
    date and fact differences. Use `--apply` to repair and recheck in one transaction.
    Scheduled crawls perform this check and repair before the completion ping.
- **MA-7 Infinite scroll:** the first page shows ~20 jobs; scrolling loads the next 20 from the snapshot (cursor
  paging, no OFFSET). Band headers appear as the user scrolls into them. If a crawl lands meanwhile, a small
  "New jobs — refresh" pill appears only for a confirmed, newness-eligible job above the
  captured ID with both discovery and posting after the snapshot. For a literal posting day,
  require a strictly later India day than the snapshot. Exclude resolved tech jobs.
  Apply LJ-15 after the candidate cap, ranking, score floor, band visibility and judge review.
  Keep all eligible IDs and their scoring data within the same entry budget. Paginate by card
  and recheck each requested group for surviving matches before advancing past that group.
- **MA-8 Saved copy for outages (WE-1, later slice):** each time a user's **default** search is scored, the first ~50 results
  (cards only) are written to Cloudflare KV, so a returning user still sees their last list if the API or database is
  down.
- **MA-9 Budget:** target <800 ms for ≤20k candidates. Through 1,00,000 candidates,
  the ready path in use stays under 3 seconds and the ordinary fallback
  (`NAUKRI247_READY_MATCHING` off) stays under 3.6 seconds.
  Above that cap rank the newest eligible jobs and offer posted-within and location filters.
- **For you browser contract (05c–05e).** The Jobs workspace exposes **For you** alongside **All jobs** after the signed-in
  gate. It uses a same-origin, CSRF-checked `POST /api/matching/jobs`, with a JSON body and no query string.
  The saved profile must satisfy PR-5. The API uses its typed matching projection (014), the published
  fresher reason (016) and tier (MA-5). Matching and saved-search filters accept `fresherLevel`
  (`fresher` / `early_career`). A stored `fresherFriendly: true` reads as `fresher` (D-180). The matching body and saved-search filter documents accept `filters.sort` of
  `best_match` or `newest`. Omitting it selects `best_match`. A supplied invalid value returns
  `400 invalid_matching_filters`. Each append sends the same filters and sort with the last `next` cursor.
  A cursor with a different sort returns `409 matching_filters_changed`. Refresh, profile saves, filter apply,
  chip removal, sort changes, search switches and resets start at the first page. A
  cursor expiry offers refresh. Profile or filter conflicts restart a paged search. Rate limiting respects
  `Retry-After`. The 1,00,000-candidate cap offers posted-within and location controls.
  The ranked view holds its data in the tab while open. Session loss and account changes clear it.
  Matching responses use `Cache-Control: private, no-store`. Cursors, search overrides, sort, profile data and
  explanations stay out of URLs, browser storage and shared caches. A job opened from this view uses its
  ordinary job URL. All jobs remains available during incomplete-profile, empty and unavailable states.
  The latency target remains to be measured in a release environment.
  [API contract and web handoff](reports/05b-private-matching-api.md)
- **MA-11 Personal scores in All jobs (05g, D-115).** A signed-in account with a ready matching profile
  sees its score on the current page of All jobs. Use the effective saved default and the current
  profile with the same scorer as For you. Fetch typed facts in a bounded batch for returned IDs
  only. Keep All jobs order, filtering and pagination. Show an outside-range explanation for a
  disjoint employer requirement, without a Good or Strong badge. Show unverified experience
  consistently. A profile below the PR-5 matching threshold or an unavailable score path leaves Browse usable. Never
  put personal score fields in signed-out previews, metadata, shared caches or logs.
- **MA-10 Later:** AI resume parsing when there is budget (Q-05). Alerts (§11) score only users who opted in,
  once a day. Text embeddings are MA-12.
- **MA-12 Match by meaning (off by default).** Adds STEP x (cosine - ZERO) points to the MA-1 percentage, at most
  MOST either way, then limits it to 0-100. The cosine compares a job vector with a profile vector. The standalone
  tested numbers are 125, 0.73 and 15. MA-14 replaces these with 250, 0.73 and 30 and rounds only at the end.
  Bands (MA-3), the MA-3a limit, the minimum-match filter, Show more, the order, All jobs (MA-11) and alerts all use the moved percentage. Reasons (MA-4) and API fields stay as they are.
  - **Settings:** `NAUKRI247_MEANING_MATCH` (`true` switches it on), `NAUKRI247_MEANING_STEP` (0-400),
    `NAUKRI247_MEANING_ZERO` (0-1) and `NAUKRI247_MEANING_MOST` (whole number, 0-30). There are no built-in
    numbers. Anything missing or wrong means off, with one log line at the start. A restart applies a change.
  - **Job vectors:** migration 039 stores 384 signed bytes per job with model, recipe, text hash and a rising
    `revision`. The crawler command `job-vectors` fills them on Mudit's server from title, duties and
    requirements (`crawler/tools/meaning/recipe.py`). A trigger clears the vector in the transaction that changes
    `title` or `description_hash`. Every writer of these two columns or of a vector first takes the job-write lock
    (247, 13), so revisions appear in commit order. The API login sees vector bytes only of jobs the site shows. A
    hidden job keeps its row without them, so a text that changes in the meantime is still announced.
  - **Text version:** points belong to one version of a job's text. `jobs.published_matching_jobs` and
    `jobs.published_job_vectors` carry the same `text_version`, a number made from title and description hash. A
    vector counts only when its number is the one of the job row that is being scored.
  - **Profile vector:** a weighted sum of ready-made vectors for canonical skills and target roles
    (`meaning-table.json`, written by `crawler/tools/meaning/refit.sh`). It exists only during a search and is
    never stored, logged or sent. Custom skills and catalog skills without a vector are left out. CI fails when
    more than 1% of the catalog has none.
  - **In the API:** job vectors are held in memory, at most 1,00,000 jobs. One background step a minute reads them:
    all at the start and once a day, otherwise those with a higher `revision`. It builds the next state from one
    database snapshot and publishes it when it is complete. Searches, All jobs and alerts take the published state
    and never query the vector tables. So a new vector counts within about a minute, a changed text at once.
  - **Paging:** retain the full 64-bit text version for every ranked job when meaning is active.
    A list keeps its order and the points of its ranking while the job texts stay the same, also when
    vectors arrive or go. A job whose text changed after the ranking, on any page including the first, keeps its
    place and shows the MA-1 score and band of its current facts, including when the previous
    adjustment was zero or the job had no vector.
  - **Safety stop:** the API uses the signal only while the last finished `job-vectors` run is at most 3 days old and
    covers at least 90% of the published jobs. It reads that record in the background, at most once a minute. A run
    cut short by `--limit` does not count as finished. Above 1,00,000 jobs the feature pauses for 6 hours at a time.
    Each new search checks the published state's monotonic deadline in memory. It expires 72 hours after
    the last finished run or 10 minutes after the last successful refresh, whichever is earlier. A stalled
    refresh cannot renew it. Only the refresh connection gets a 65-second network timeout, restored before
    return to the pool. A complete reload may lower the highest revision after deletion.
  - **Rollback:** switch meaning off and restart the API first. Only then remove anything from the database.
    An API restart discards paged lists that still need the text version. No database removal is required.
  - **Failure:** no vector, a changed text, a failed read, an unusable profile table or a paused feature give the MA-1
    score, never an error and never a missing score.
  - **Model process:** separate, started by `job-vectors`, with a time limit for the start and for each batch and a
    size limit for answers. It gets a short list of environment variables and no credentials.

- **MA-13 Role labels (off by default).** Outside MA-14, only `NAUKRI247_READ_ROLES=on` enables reads after
  API restart. Independent of the MA-12 points switch. When off, no API query selects or filters
  on the new column and MA-1, SF-4 and alerts keep their existing behavior.
  - **Writer.** After every successful vector pass, including zero pending vectors and limited
    passes, score all published jobs with a current MA-12 vector. The vector, label and level
    passes also process otherwise eligible unsure jobs after ordinary jobs, even with publication
    off. Use the stored rule labels as inputs. Count only published matching jobs in both safety
    records and in `job-vectors --check`. Preserve the MA-12 completion
    rules and commit the vector work first. A role failure fails the command independently.
    Use the unit vector, distinct lowercase title tokens and adjacent pairs, distinct skills
    from required, preferred and duties, and CR-6 labels. For unsure jobs only, take
    the larger of the role and technical leads. Use the original best real role minus
    its own `none` score directly. The fixed role cutoff is 0.2. The technical model uses the vector
    and distinct words from the first 6,000 description characters with 1.90 mapped
    to 0.2. Either cutoff qualifies at equality for the CR-6 lead check. Neither changes
    MA-12 vector readiness or MA-14 level scoring. Set `none` to best real minus the combined lead. Missing or corrupt text
    blocks both routes. Ordinary jobs keep the raw role scores.
    During refresh, only for unsure jobs with a stored lead ≥ 0.2 and a new lead in
    [0.15, 0.2), store 0.2 before comparing for changes. Keep the new picks, winner, gap
    and level. The stored 0.2 counts again across table versions. A missing or lower
    previous lead gives no tolerance. Below 0.15 store the actual lead.
    See [the fit and rollback](reports/role-table.md) and [original contract](reports/role-labels.md).
    Retain the best two when their scores differ by less than the fitted gap, otherwise the first.
    Table order settles ties. A winning `none` gives no replacement and a second-place `none` is omitted.
  - **Storage.** Migration 040 adds `jobs.job_roles` keyed by job with labels, winner, gap and
    table version. Only changed predictions or versions are written under (247, 13). Text edits
    clear roles through 039's vector invalidation in the same transaction. The published matching
    view supplies nullable `role_labels`. The prediction also stores lead and whether its vector
    and text meet CR-6. Only the separate hidden tech switch may affect publication.
  - **Readers.** When enabled use the replacement labels, falling back to rule labels when null.
    Use their field union (both fields for embedded firmware), retaining stored fields if no label
    is known. Apply these labels for SF-4, MA-1, MA-4, ranked cards, MA-11 scores and alert selection.
    Full stack and Backend, and Full stack and Frontend, are the only near pairs, in either direction.
    Near roles pass the role filter. For each distinct job label award 1000 for exact, else 500
    for near, else 0. Divide by the number of labels, discarding the remainder. Keep MA-1's
    unrestricted and missing-role cases. With only a near match use the real names, for example
    “Full stack is close to your Backend role.”
  - **Paging and cost.** Keep MA-6 ranked positions. Refresh cards with current labels and scores
    while preserving the MA-12 adjustment only for unchanged text. Retain visibility and hard filters.
    At 20,000 jobs allow at most 25 ms extra per For you page and 10 seconds on two cores for the
    role pass. A repeat without changes writes zero role rows.

- **MA-14 Combined scoring (off by default).** Only `NAUKRI247_SCORING=2` selects it at API
  startup. It owns both MA-12 and MA-13, ignoring their settings even during fallback. With
  all three off, use MA-1 and omit the optional columns and vector reads. With MA-14 off,
  the standalone MA-12 and MA-13 switches retain their earlier behavior.
  - **Job level.** Extend migration 040 with nullable `job_roles.job_level` (0–4) and append
    it to `published_matching_jobs`. Score every published current vector on the MA-13 pass,
    even a winning `none`. Share its locks, invalidation, change detection and feature weights.
    Use the embedded level fit with two rule inputs, the stated minimum year bucket (0–12,
    capped at 12, or unknown) and rule seniority (or none). Map intern, entry, mid, senior
    and lead to 0 through 4. Average these numbers with weights exp(6 × (score − best)).
  - **Search level.** Use the maximum search years, otherwise the minimum. For 0, 1, 2–3,
    4–5, 6–8 and 9+ years use 0.7, 1.2, 1.7, 2.4, 3.0 and 3.6 respectively.
  - **Percentage.** Use MA-13 roles for SF-4 and score components. In MA-1b count every
    held skill at 1000 for MA-14 only. Keep the original strengths for MA-4 ordering
    and for MA-1 scoring, including whole-search fallback. Multiply the per-mille
    skills, role, years and place by 45, 20, 25 and 10 respectively and divide the sum by
    1000. Without chosen roles first replace cosine with 0.86 × cosine + 0.169. Add
    250 × (cosine − 0.73), limited to ±30. Subtract 16 × max(0, job − person − 0.6)
    and 12 × max(0, person − job − 0.6). Subtract 13, round half up once and bound to
    0–100. Cap the displayed percentage itself at 59 without employer-stated years.
    Use the shown percentage for MA-3 bands, minimum match, Show more, MA-7 cards,
    MA-11 personal scores and §11 alert eligibility. Within a band, MA-6 Best match
    compares the rounded percentage before the 59 cap, then listing time and ID.
    Keep Newest, Browse order and ranked positions on later pages unchanged.
  - **Reasons.** Preserve MA-4 evidence. At a level cost of at least five points append
    “The work looks more senior than your years.” or “The work looks more junior than your
    years.” according to the deduction. No search years or no job level means no deduction
    and no such reason. A missing current job vector gives zero meaning. Keep the shift.
  - **Level coverage.** Extend 039's state table and published state view with
    `levels_finished_at`, `level_published_jobs` and `jobs_with_level`. After each successful
    role and level pass, even with zero changes, record completion and both counts from
    one snapshot. A failed pass preserves the previous level record. A limited vector run
    cannot renew vector completion. `job-vectors --check` reports current `with_level`.
  - **Availability and paging.** Require MA-12 readiness, a usable profile vector, the
    extended view and a completed level pass within 72 hours covering at least 90% of
    published jobs at that pass. Check both records only in the background. The in-memory
    deadline is the earliest of the two 72-hour expiries and MA-12's ten-minute refresh
    deadline. Standalone MA-12 and MA-13 have no level requirement. If either combined
    check fails, use MA-1 and rule filters throughout a new search. Keep the
    chosen scale and order for the whole list across a stop or recovery. Refresh facts,
    labels, level and reasons on each page. Keep the ranked cosine only for matching full
    text versions. A changed text gets zero meaning at its original position. Keep MA-13's
    40-ID first lookup and full seek if there is insufficient lookahead.
  - **Budget.** At 20,000 jobs compare the fastest of six alternating For you pages per
    setting after one warm pair. Fastest on minus fastest off must be at most the greater
    of 40 ms times the machine factor and 12% of fastest off. Apply the factor only to
    the fixed allowance. Keep the independent machine check. Allow 15 MB retained
    for vectors and profile table and 35 MB total extra with a simultaneous reload and 64
    full snapshots under `-Xmx384m`. Allow 10 seconds for the two-core role and level pass.
    See [measurements and rollout](reports/scoring-f.md).

- **MA-15 Strong match review (off by default).** Only active MA-14 rankings qualify.
  `NAUKRI247_JUDGE` accepts `off` (default), `pilot` and `on`. Missing and unknown
  values disable review. In pilot mode require membership in `NAUKRI247_JUDGE_ACCOUNTS`,
  a comma-separated list of positive decimal account IDs in canonical signed 64-bit range.
  Empty lists, empty entries, spaces, signs, leading zeros, overflow or any malformed item
  disable the whole list. Never log pilot IDs. Use the same gate for search, background
  work and alerts. Disabled accounts create no keys or requests. AS-1b remains unchanged.
  - Keep up to five fact sets per account in app. Reuse the same random key and answers
    on return to a retained set. Using it again refreshes its recency even when all answers
    are present. A sixth set evicts the least recently used one with its requests and answers.
    A profile or saved-default change or account deletion erases all sets and related work.
    No common identifier, account link, usage order or fingerprint enters jobs.
  - Apply the same decision in For you, All jobs, Why this job and AL-2. A Strong result
    with a current `qwen3-8b-awq/facts-1` grade plus 1e-9 below 2 becomes Good.
    Require a matching private facts fingerprint, opaque key and MA-12 text version.
    Keep every percentage, hard filter, minimum match, sort within each band, Browse order
    and existing snapshot positions. A missing or obsolete grade has no effect.
    Only a moved card has `judgeMoved: true`. Show “The skills add up, but the full post
    looks like a weaker fit” on that card and under Why this job.
  - After ranking, queue unanswered Strong jobs in descending percentage order with at most
    60 requests outstanding per person across all keys. Subsequent rankings fill the next vacancies.
    Never wait for the writer or inference. Retry dropped work on a later ranking.
    Once per qualifying catalog refresh also rank the effective default for active accounts
    with alerts or a login or session visit in the preceding 30 days. This is a bounded
    exception to MA-6. Skip profiles below the PR-5 matching threshold and MA-14 fallback.
  - `naukri247 match-judge` takes a single database lock. Start no model without work.
    Limit each batch to 32, a run to 10 minutes and commits to 10,000 answers per UTC day.
    Choose exactly one backend. In both cases keep request keys and database access on the crawler.
  - Remote mode uses `--url HTTPS_BASE --state DIR [--daily-runs N]`. POST to
    `/grade` under that base with Modal-Key and Modal-Secret from NAUKRI247_JUDGE_MODAL_KEY
    and NAUKRI247_JUDGE_MODAL_SECRET. Verify TLS, disable proxies and redirects.
    Send Version, Batch and Inputs (facts, title, experience_min, experience_max, locations,
    work_mode, text). Accept only a 200 response of at most 64 KiB with matching Version and
    Batch and one numeric value in [0,3] per input in Grades. Allow two minutes per attempt.
    Retry only 503 every three seconds within six minutes. On 401, 402, 403 or 429 log only
    the number and block starts for one hour across runs. Reserve one start per nonempty
    run before sending, including failed attempts. Default to 12 per UTC day. Persist both
    limits in the same private state file and fail closed on corruption.
  - Local mode uses `--python PATH --adapter DIR` and an offline process on GPU 0.
    Limit startup to 3 minutes and batches to 1 minute. Before taking work check
    GPU 0 used memory. Above 15,000 MiB or on an unreadable measurement, return success
    with only `judge waits: GPU busy`. Preserve the entire queue and last run timestamp.
    Consume the current request
    atomically with its answer. See [design and release steps](reports/match-judge.md).
  - On the MA-14 benchmark with 20,000 jobs, 400 current answers and 100 below the
    line, allow at most 20 ms extra on both the first and a later page. Keep scoring 2
    on in both arms and compare the fastest of six alternating samples after warm-up.

### MA-C1 · Offline structured scoring comparison (D-161 experiment)

Keep the live contract above. The only order switch lives under API test sources. Given
the same bounded synthetic candidates, use the **Best match** loop from `MatchingJobs.rank`
as the control, including MA-1b bounded skill scoring, MA-1 unrestricted role credit,
prepared strengths, minimum score, Show more, band, score,
listed time and ID. `Matching.compare` is a separate helper with a different order.

The test-only trial uses canonical names, deduplicated required-first evidence and
smoothed coverage with capped weights from independent synthetic documents. Start with
35 skill, 35 role, 20 experience, 5 place and 5 work-mode points. Good requires at
least 0.25 smoothed required coverage and Strong requires 0.50. These are trial
thresholds. No listed skill, no overlap or only preferred evidence permits at most
Possible. A known wrong role stays below Possible. Strong requires supported role and
verified experience fit.

Report an unset city, mode or maximum as not applied. Remove its weight and scale
the active total to 100 before applying caps. A wanted India-eligible remote job
earns full place credit and willingness to relocate earns 60% for a known outside city.
Unknown facts for active components earn zero with explicit uncertainty. A verified
mandatory minimum fits an open maximum. An unverified minimum limits the band to
Possible even for an open search (MA-3a).

Compare verified mandatory minimum months with 12 times the effective maximum years.
For a gap of 1–12 months use the otherwise eligible no-gap points B and score
`max(0, min(59, B − 29) − (gap − 1))`. Every otherwise Strong job stays Possible
through month 12. Exclude larger verified gaps. Never infer a cutoff from a title or
year bucket.

After visibility filters, sort descending by final trial points, smoothed required
coverage R (before preferred blending), rounded points before caps, listed time and ID,
in that order. The third key is the normalized integer before any band cap or stretch
deduction. Use these same keys for stretch ties. Neither evidence key changes points,
bands or eligibility, or overrides a higher final score. Keep both out of blind sheets.

Pool both top lists for blind 0–3 grading. Keep points, ranker identity, positions, toy
grades and exclusion reasons out of ballots. The [comparison report](reports/scoring-v2-comparison.md)
defines trial constants, fixtures, metrics and limits. These numbers have no calibration
or release status. No change to saved searches, cursors, Browse, cards, alerts or SQL.

## 9. Accounts and security (milestone M4) — D-044, revised 2026-11-04

D-044 supersedes D-030's combined screen, password-optional email route and post-login username sequence.
Sign up and sign in are separate. The account identity remains the normalized **verified email**.

- **AU-1 Separate ways in:**
  - **Email sign up:** choose username → full name, email, password and confirm password → email OTP
    verification → optional TOTP setup or Skip for now → automatically sign in → first-sign-in profile prompt.
    Each arrow is a distinct screen/state enforced by the API; URL parameters or an arbitrary cookie cannot
    skip verification. Pending signup is short-lived server-side state, never a full session.
  - **Sign in:** username **or** verified email plus password, with **Continue with Google** as an alternative.
    Passwordless email-code primary sign-in is removed. Codes remain for signup verification and recovery/security.
  - **Google:** OpenID Connect, scopes `openid email profile`. Google supplies verified email/name; do not ask
    for a local password or another email OTP. New Google users must complete required username onboarding
    (and full name if the provider omitted it), then may set up TOTP and are signed in automatically.
    A verified Google email matching an existing account signs into that same account and links Google.
  - **First sign-in**, including automatic sign-in after signup, shows **Complete your profile for personalized
    job matching**, with a working Skip for now path to authenticated jobs. Persist acknowledgement so this first-time
    prompt is not shown on every page/login. The profile editor/resume flow is PR-1…PR-5, a separately delivered slice;
    no fabricated parsed/completed profile or matching result is acceptable in account onboarding.
- **AU-2 Password:** required during email signup, not required for Google-only accounts. Minimum 10 characters,
  common-password check, no composition rules; confirm password is checked server-side as well as in the UI.
  Every password/confirmation field starts masked and has an independent accessible local-eye
  Show/Hide button. Toggling preserves value, focus/caret, never submits, and never persists or
  sends visibility/password contents through URLs, logs or client storage.
  Store only Argon2id (Spring Security `Argon2PasswordEncoder`, ~19 MiB, t=2, p=1), never plaintext in pending
  state, cookies, URLs or logs. Sign-in accepts email or username. Forgot password uses a fresh email code;
  if TOTP is enabled require its code or a one-time recovery code too (U-6). Reset does not become a hidden
  passwordless-login route; invalidate existing sessions after a successful reset and return to sign-in.
  In Account settings, prove the current password and complete step-up to change it. A Google-only
  account can set a local password after step-up. Both actions keep the current session and revoke the others.
- **AU-3 Username (required):** the **first step of email signup**, with availability/suggestion and the immutable
  warning before credentials are collected. New Google users choose it during restricted onboarding, before
  normal access. 3–30 chars, lowercase letters, digits, `.` `_` `-`, unique, reserved words blocked, can't be
  changed later. Expiring signup reservations cannot hold names indefinitely; final claiming and identity
  creation must be race-safe. Account deletion frees the username for reuse, with no username tombstone.
  Uses: public profile links/referrals/community without exposing email, and password sign-in.
- **AU-4 Optional two-step (TOTP):** offered after signup email verification and before the automatic full sign-in;
  **Skip for now** is a real server-validated choice. RFC 6238, 6 digits, 30 s, ±1 step, secret encrypted at rest;
  generate QR + manual key in-process, confirm with a code, then **10 one-time recovery codes** (hashed), with
  copy/download and confirmation that they were saved. Never send the secret to an external QR service.
  When enabled, password sign-in requires the TOTP/recovery factor before any full session. Google sign-ins
  rely on Google's own security. First-factor/onboarding tickets are short-lived, purpose-bound and cannot
  access normal account/business routes. Recovery consumption is atomic; TOTP replay and guessing are bounded.
  In Account settings, a fresh email step-up for `two_step_on` is required to start and continue enrollment.
  Confirm the authenticator and acknowledge saving the ten recovery codes. The API consumes the grant in the same
  transaction that enables two-step. Turning two-step off and replacing recovery codes require authenticator or
  recovery-code step-up. Replacement invalidates the old set immediately.
- **AU-5 Step-up:** changing email, setting/changing the password, turning two-step on or off,
  replacing recovery codes and deleting an account require fresh proof. With two-step off, use a fresh email code.
  With two-step on, use a current authenticator code or an unused recovery code. Email requests and submissions
  in that state return `400 factor_required`.
  Email changes are deferred. The API records a grant tied to the current session and exactly one action,
  with a lifetime of at most 10 minutes. The delete grant is consumed in the deletion transaction.
  Proofs and grants stay out of the URL and browser storage.
- **AU-6 Email codes:** signup verification and recovery/security only, not primary sign-in. 6 digits, valid
  10 minutes, 5 tries, "resend" after 60 s, at most 5 codes per hour per email
  and per IP, stored hashed, one active code per purpose. Mail from `no-reply@naukri247.tech` via **Resend** (free plan
  to start) behind a small interface so the provider can be swapped; SPF, DKIM and DMARC set on the domain. Messages
  never reveal whether an account exists ("If this email can be used, we've sent a code").
  With branded mails on (AL-6), each code mail names the purpose stored with its code: sign-up, recovery, password,
  two-step on, two-step off, new recovery codes or account deletion. An unknown purpose sends nothing. The code is
  never in the subject or the inbox preview line.
- **AU-7 Sessions:** Secure, HttpOnly, SameSite=Lax cookie; 30-day sliding expiry in cookie and database;
  list and sign out individual sessions or every other session; CSRF protection on every state-changing request, including signup,
  anonymous login initiation and onboarding. Email verification and optional TOTP completion/skip must precede
  an ordinary signup session; a TOTP-enabled password login has no ordinary session before the second factor.
  The Worker and API share one configured `NAUKRI247_PUBLIC_ORIGIN` (default apex). Served
  aliases, including www and enabled workers.dev/version-preview URLs, redirect GET/HEAD
  before issuing or using browser auth state. Alias mutations are refused without replay;
  callback GETs reach the canonical cookie-bound endpoint. Safe paths/queries survive while
  job return targets remain allowlisted; exact Origin and host-only cookies remain required.
  Entering signup from an owned reset/restricted-login flow first cancels its exact ID through
  the CSRF-protected server transition. Only successful cancellation clears client state;
  stale/cross-browser IDs cannot cancel a replacement. Durable quotas/attempts and consumed
  proofs are retained, and refreshing ordinary signup/Google onboarding resumes its stage.
- **AU-8 Abuse limits:** per-IP and per-email/account limits on code requests, password tries, step-up and
  delete confirmation; growing delays. Settings email codes share AU-6's send limits with signup and
  password recovery. Deletion clears account-bound attempts and preserves short-lived IP-only limits. Turnstile (Cloudflare's free bot check) on the "send code" form if abuse appears.
- **AU-9 Google OAuth details:** authorization-code flow with PKCE and `state`/`nonce`; only accept ID tokens whose
  `email_verified` is true; store Google's stable `sub` id, never Google access tokens. Redirect URI
  `https://naukri247.tech/api/auth/google/callback` (the website forwards `/api/*` to the API).
- **AU-10 Delete account:** after step-up and exact username confirmation, delete the user and their
  account data in one transaction. This includes the profile, resume metadata, default and named searches,
  tracker entries, snapshots, status history and job actions, sessions, sign-in methods (including Google), security records, two-step and
  recovery data, pending codes and MA-15 keys, refresh markers, requests and answers. A schema test enumerates every foreign key referencing `app.users` and
  requires a cascade or a tested explicit delete. Clear the browser session and open the deletion confirmation
  page. The username becomes available again, with no tombstone.
  Queue resume object keys in the same transaction and delete them from private R2. The retry queue holds
  object keys and scheduling timestamps only. Retry storage failures, alert when a copy is still queued
  at 24 hours, and keep retrying until it is gone. Encrypted backup copies age out under RL-5 and BK-2.
  A future account export includes default and named searches.

## 10. Tracker (milestone M6)

- **TR-1 Job actions.** Save starts one private application per account and job. Applied starts an Applied
  entry or advances a Saved entry to Applied, sets the applied date if needed, and opens the editor.
  Hide and Not interested exclude the job from both Browse and For you, including ranked cursor reads. Undo
  restores it. An eligible private catalog row can establish the job for Hide and Not interested when
  browsing saved jobs. These visibility actions are independent of application status. Signed-out visitors see a
  sign-in prompt.
- **TR-2 Entry fields.** The owner may update or remove their own entry. Statuses are Saved, Applied,
  Assessment, Interview, Offer, Rejected, Withdrawn and No reply. Date fields use `YYYY-MM-DD`.
  Applied and status dates run from 1 Jan 2000 through today. The browser supplies its time zone for
  these checks. The next step date can be in the future. Where applied accepts an absolute HTTP or HTTPS URL with a host and without credentials
  (2,000 characters). Referral fields are person (120), contact (254), and Asked, Referred or Declined.
  Notes allow 4,000 characters, next step 240, and resume version 120.
- **TR-3 Timeline.** Statuses are user-set. Creation and each actual status change append a timestamp in
  the same transaction. V008 adds a date to each history row. A new step takes the date the browser sends,
  which defaults to the user's local day. If the caller omits the date, the API uses the India calendar day.
  The owner can correct a step's date in place while its recorded timestamp remains available for audit.
  Applied steps share the entry's applied date. Editing either updates both. Clearing the Applied date
  restores the latest Applied step's recorded UTC day. Legacy steps without a date use their recorded UTC
  day. The API returns steps by displayed date, newest first, with newest recording first for ties.
  Corrections use the entry version. A stale edit can reload the current entry before saving again.
- **TR-4 Closed jobs.** An LJ-16 hold keeps Saved and all other tracker snapshots available
  to their owner. With null publication and no closure, say “Not listed here any more.
  One possible reason: it was posted more than a year ago.” The response gives no specific
  cause. It starts no retention clock. Only actual deletion supplies a closure marker.
  The API copies the title, company, location, employer link and up to 1,000 characters
  of plain-text description when it starts the entry. Crawler migration `024_published_job_closures` records
  the canonical ID and closing timestamp when a job is deleted. A read-only view lets the API distinguish
  closure from feed eligibility changes and outages. Both schemas keep their own write privileges.
  The entry shows “Closed on … · kept until …”, stops being available after six calendar months from
  deletion (UTC), and is removed with its snapshot and history by scheduled API cleanup. The same
  transaction prunes closure markers older than seven calendar months through a jobs-owned function
  with a fixed age cutoff. The API login has no direct write privileges on the underlying jobs tables.
- **TR-5 No reply suggestion.** An Applied entry is eligible when its newest displayed status date is
  at least 30 calendar days before today in India. The owner can mark it No reply, dated today in the
  browser, or choose Still waiting. Dismissal is stored on the application and lasts until the status
  or a displayed status date changes. Both actions use the entry version.
- **Ownership and session.** Flyway `V007` stores the tracker and job actions in `app`. API reads and writes
  are scoped to the active account. Another account's entry returns 404. Mutations use the profile's
  Origin and CSRF checks. Responses are private and no-store. Tracker background reads and writes
  leave the browser session cookie to the document and account flows. Request logs omit tracker payloads and entry
  identifiers. Account deletion cascades to application rows, snapshots, timeline and visibility actions.

## 11. Email alerts (milestone M7)

- **AL-1 Consent.** Email alerts default off. A signed-in account can opt in or out in Account settings.
  The link in an alert mail can opt out, and opt in again on the same page (AL-5).
  Use the account's current verified email and a profile ready for matching under PR-5. Pause delivery when a
  prerequisite is missing or the account is unavailable. Use the existing private account session,
  origin and CSRF rules. Account deletion removes alert preferences and account-bound delivery records.
- **AL-2 Matching.** The digest uses the effective default search, including its saved overrides
  or the profile-derived default after reset. Reuse the existing hard filters, score and Strong (80% and up)
  plus Good (60% to 79%) bands, and respect hidden, not-interested, closed and unpublished jobs. Strong matches
  take priority; Good matches fill only the remaining places up to the 20-match digest cap, highest percent first,
  and unplaced Good matches are dropped rather than carried over. Include only jobs newly
  seen in the eligible catalog above the covered ID with original discovery and confirmed posting
  after opt-in. For a literal posting day, compare against the opt-in India day. The same day
  cannot establish a later posting. For timestamp evidence compare the actual timestamps.
  Require LJ-14 and `newness_eligible` before the scan limit. Keep the high ID
  independent of date eligibility so later corrections cannot reopen a covered ID. A change to
  an old posting is not a new job. A digest with zero matches produces no email. This is MA-10's
  bounded opt-in exception to MA-6's on-demand scoring. Exclude every job moved by MA-15.
  Only formula-Strong matches need a judge answer: with missing Strong answers and a successful judge run
  less than 24 hours old, defer the digest once for up to two hours. Good matches never stop the scan,
  hold back `covered`, request judge answers or delay a mail. Preserve its checkpoint and provider budget.
  Re-evaluate before sending and use ordinary scores for answers still missing.
  Within each digest, include one eligible link per LJ-15 group, preferring Strong when a group holds both.
  Apply the ordinary score, date and review checks first. Keep the original ID scan limit, Strong-only stop at 20,
  checkpoint and delivery rules.
- **AL-3 Delivery.** Schedule at most one digest per opted-in account per IST day, with bounded
  work and a separate delivery guard so digest traffic leaves room for account security email.
  Record delivery state on the primary database and make runs safe to retry or overlap. Prevent
  duplicate sends after a confirmed or ambiguous provider result, and keep undelivered eligible
  work visible to retry under the documented policy. Recheck consent and the current eligible
  verified address before sending. Keep live delivery disabled by default until approved.
- **AL-4 Email content.** The digest can show the public listing title and company and link to the
  canonical site. With branded mails on it also shows the place, the years as the site words them and the match
  percent and group ("Strong match" / "Good match"), best match first. Subject and heading name the counts for
  each group present ("3 new Strong matches", "1 new Good match", or "3 new Strong and 4 new Good matches"),
  and the intro explains only the group(s) in that mail. A missing fact is named ("Experience not stated"), never guessed. The whole mail stays
  below 100 KB. Long names are shortened if needed, a match is never dropped. Link to Account settings for
  opt-out. Keep addresses, profile details, filters, delivery credentials and email payloads out of logs, public
  artifacts and URLs. Named-search alert selection and web push are outside this slice.
- **AL-5 Turning alerts off from the mail (D-208).** Every branded alert mail has a link that works without signing in.
  Its key holds the account number and an expiry time 60 days ahead, encrypted and authenticated (AES-256-GCM) with a
  key derived from the auth pepper for this purpose only. It opens nothing but this switch.
  - Mail scanners open links, so `GET /alerts/off?key=…` changes nothing. The page's script then sends the
    change, once per opening and not on a reload. Without script there is a button.
  - The same address accepts the mail provider's one-click `POST` (RFC 8058). The mail names it in `List-Unsubscribe`
    and sets `List-Unsubscribe-Post`.
  - "Turn them on again" is on that page. It needs what Account settings needs: an active account, a verified
    address, a profile ready for matching under PR-5 and the current Terms. Otherwise the page points to Account settings.
  - Old, changed, foreign and deleted accounts' links get one identical answer that points to Account settings.
  - The key stays in the query, because the Worker's request logs redact the query and keep the path. The page
    sends `Referrer-Policy: strict-origin` and preloads its fonts without a referrer, because Chromium otherwise names the
    full address in the font requests of an inline stylesheet. The Worker passes the key to the API in a request body.
- **AL-6 Branded mails (D-208).** `NAUKRI247_BRANDED_MAILS=on` sends every mail as HTML with a plain-text version of
  the same content. Off by default: subjects, texts and provider requests are then exactly those from before.
  - Mails are template files in the API's resources. Every value is escaped, links are http or https only, and a
    missing, empty or left-over value stops the mail. A subject can't hold a line break or control character.
  - No pictures, no tracking, nothing loaded from outside. Light and dark colours, see `docs/BRAND.md` §8.
  - The "We've updated our privacy notice" mail exists as a template only. Nothing sends it.

## 11a. Owner dashboard (AD-1)

> **Superseded for `/admin` writes by `docs/ADMIN-SUITE.md` (AS-, D-164, 2026-12-09):** admin mode with TOTP,
> scoped staff roles, audit trail and write actions. The overview below stays as the `dashboard.read` payload.

Read-only aggregates for one optional server-configured account. This is not an admin product: there is no
account list, no catalog row, no write action and no new cookie.

- **Access.** `GET /api/admin/overview` uses the existing gateway and the completed sign-in session.
  `NAUKRI247_OWNER_ACCOUNT_ID` is optional. It is read on each request and is not required for the rest of
  the API. Only a canonical positive account id matches (no sign, space, leading zero or exponent). A
  missing or invalid setting, an ordinary account, or an expired or revoked session is denied. A missing
  session is `401 signed_out`. A locked or deleting account is `403 account_unavailable`. Any other
  non-owner is `403 forbidden`, including when the setting is unset, so the response does not reveal
  whether an owner id is configured. A client header, cookie or query cannot grant access. A query on an
  owner session is `400 invalid_request` and is checked only after the owner check. The page is `/admin`.
  It is not linked from public navigation. Signed-out visitors use the existing sign-in return path
  `/signin?next=%2Fadmin`. A query on `/admin` is discarded before the read.
- **Cache.** The API and the Worker send `Cache-Control: private, no-store` on the overview and on its
  errors, and on the dashboard HTML, including denied and unavailable pages. API responses vary on
  `Cookie` and send `Referrer-Policy: no-referrer`. Dashboard HTML does the same. A rejected,
  interrupted or malformed overview body is that private unavailable page. The partial body is not
  shown.
- **Windows.** Dates are inclusive Asia/Kolkata calendar dates. Seven days is today and the previous six
  dates. Thirty days is today and the previous twenty-nine dates. A timestamp belongs to the IST date of
  that instant. The response includes the window start and end, `generatedAt`, and `timezone`
  `Asia/Kolkata`.
- **Accounts.** Verified accounts are current `app.users` rows. Pending sign-up is not an account.
  Locked rows and rows marked deleting remain until deletion removes the row. New verified accounts use
  `email_verified_at`. Sign-in activity is the number of current accounts whose latest recorded sign-in
  (`last_login_at`) falls in the window. It is not a session count: extra, expired or revoked sessions
  do not add an account, and opening the dashboard does not change `last_login_at`. Deleting an account
  removes it from the current total, every signup day and sign-in activity. These aggregates keep no
  tombstone. The verified total, both sign-in windows and the 30 signup days are read from one
  PostgreSQL snapshot, so a deletion that commits during that read cannot put a signup day ahead of
  the current total. The daily series always has one count for each of the 30 IST dates, including
  zeros. The 7-day new-account total is the sum of the latest seven days. The 30-day total is the sum
  of the series.
- **Catalog.** Published jobs, companies with a published job, full-time, internships and catalog
  freshness use the same relations as `GET /api/stats`. Companies tracked and boards by hiring system use
  `jobs.published_coverage_boards`, the same relation as `GET /api/coverage`. The board total is the sum
  of `systems[].boards`. The onboarding queue is not included. A field that cannot be read is null. The
  whole `catalog` value is null only when the job, freshness and coverage reads all fail. Responses
  contain aggregate numbers and timestamps only.
- **AD-2 Jobs activity (DAU, WAU, MAU).** Collection is off until
  `NAUKRI247_USAGE_ACTIVITY_COLLECTION` is exactly true. The setting is read on each request and on
  the collector. Default off. An account turns collection on in Account settings; the choice is off
  until then. A qualifying event is an authenticated open of `/jobs` or a signed-in job page
  `/jobs/<id>`. Prefetch, prerender and background refresh do not count. The server stores only
  `user_id` and the IST calendar day, and it chooses both. One account has one row per day across
  devices and retries. The request body is an empty object. Consent changes and writes lock the
  account row. Turning the choice off deletes that account's days. Deleting the account deletes
  them too. Days older than 45 IST days are deleted; the day that is exactly 45 days ago is kept.
  Those days, the observation rows, the intake gaps and the heartbeats are left out of the encrypted
  app backup. The recording generation is left out too, so a restored opt-in does not match the
  generation minted after that restore and cannot resume counting until the account opts in again.
  The tables are still created on restore. Consent and the collection-start marker are backed up.
  The exclude flags are unconditional, so a table created between the start of the dump and the
  snapshot is still omitted. An older dump that has no such tables still restores.
- **Observation.** While collection is on, about every 10 minutes the server runs the activity
  insert and then, when `NAUKRI247_USAGE_ACTIVITY_ROUTE` is the public origin, asks that Worker to
  deliver one authenticated opt-in request. A direct insert for an account with no matching consent
  does not write a heartbeat and cannot close a day. A heartbeat is written only when that request
  reaches the collector for an account whose opt-in matches the current generation. The scheduled
  request stores an id on the synthetic witness and sends that id with the request. The collector
  acknowledges the id only when this witness's request commits. Another account's heartbeat does
  not acknowledge it. A committed acknowledgement still counts when the HTTP response is lost. If
  this request never commits, the check records a gap. The synthetic
  witness used for the check is excluded from DAU, WAU, MAU and the owner account totals. Its
  marker is kept in the logical backup so a restore still excludes that account; its activity rows
  are omitted with the other activity rows. A known failure, including a Worker that does not
  deliver the request, is an intake gap. A finished IST day is observed only when those heartbeats
  cover from its start through its end with no gap longer than 25 minutes and no intake gap falls
  inside the day. A healthy database probe with a broken or older activity route cannot close the
  day as a measured zero. A fully covered day with no real opted-in activity is a measured zero.
  The current IST day stays open and is never reported as zero. DAU is the latest finished IST day.
  WAU is that day and the six before it. MAU is that day and the 29 before it. The observed days
  and the three counts are read in one repeatable-read snapshot. A window is measured only when
  every day in it was observed. A measured count may be zero. If any day is missing, the window is
  missing and has no count. DAU/MAU is missing when either count is missing, undefined with reason
  `zero_denominator` when MAU is measured as zero, and otherwise the two measured counts. The
  population label is `opt_in_jobs_open`. `collectionStartedAt` is the stable first successful
  intake, not the earliest heartbeat still retained.
- **Owner section.** The same `GET /api/admin/overview` adds `usageActivity` only when the Worker
  sends `X-Naukri247-Overview: 2`. Without that header the previous JSON shape is unchanged. The
  new Worker accepts a response that omits the field and still shows the account figures. It uses
  the existing owner check, `private, no-store`, `Vary: Cookie, X-Naukri247-Overview` and
  `Referrer-Policy: no-referrer`. A failed usage read is `usageActivity: null` and does not drop
  the account or catalog aggregates. The payload has no account id, email, username or search text.
  `/admin` shows the four figures outside the running account KPI grid. Missing is "Not measured".
  Measured zero is "0". A zero MAU shows DAU/MAU as "Undefined".

## 12. Web app quality

- **WE-2** Mobile-first, works on 360 px wide; WCAG 2.2 AA; keyboard reachable; honours `prefers-reduced-motion`.
- **WE-3** Homepage LCP < 2.5 s on a mid-range phone; app pages fast and calm; rich scroll motion only on the
  homepage (BRAND §5).
- **WE-4 Capacity watch:** before launch, load-test N simulated users; in production alert when database CPU credits
  run low, p95 search > 1 s, connections > 40, or database size > 25 GB. Those are the triggers to move to Oracle or a
  paid server (orchestration RESEARCH §3.2).
- **WE-5 Public crawler policy (D-089, D-100).** The footer links to `/bot`, which is available without sign-in.
  It states the honest user agent, source scope, robots.txt opt-out, per-host rate, IST schedule,
  response to site challenges, and `privacy@naukri247.tech` contact. It uses the site theme at 360–1920 CSS px.
  Every sentence must stay literally true. A challenge stops our requests to that site for the rest of the crawl.
  We never solve challenges, imitate a browser or switch IP addresses. Some sites, including Workday career
  sites, are read with the standard curl program under the same `naukri247-bot` user agent. `/coverage` says
  the same and names the once-a-day Workday and Eightfold checks and the 14-day Workday window.

## 13. Privacy and security

- **SE-1** Account and profile data stay on Azure and Cloudflare. The sole MA-15 projection
  outside app is canonical registry skills, known role names, searched years, cities from
  our own list, supported work modes and remote preference. Relocation may distinguish
  facts but is kept inside the private fingerprint for facts-1. Never send unknown typed
  skills or places, free text, names, contacts, links, employers, colleges, resumes or account
  identifiers. Keep the random per-person, per-facts key mapping in app only. Erase evicted keys
  and their work transactionally. Erase all keys and work on profile or saved-default
  changes and account deletion. Pass only projected facts and public posting fields
  to the model. Local inference uses stdin without credentials or external network access.
  Remote inference uses the MA-15 HTTPS endpoint at Modal in the European Union.
  No prompt files or input logging. Never include judge rows in a public job export.
- **SE-2** Secrets only in env files / platform secrets; never in git or logs.
- **SE-3** India DPDP Act: consent notice at sign-up, privacy page, deletion (AU-10), breach plan, before launch; Terms page, grievance officer and recorded sign-up consent (D-174, UX-SPEC U-21, `docs/legal/`)
  (main duties from 2027-05-13).
- **SE-4** Logs carry no resume text, passwords, email/authenticator/recovery codes, TOTP secrets or tokens.
  Settings responses are private and uncached. Cleanup alerts contain no object keys or account data.

## 13a. Backups — nothing gets lost (BK-)

- **BK-1 Azure automatic backups** (already on): daily full + point-in-time restore for 7 days, free up to 32 GB.
- **BK-2 Users' data (`app` schema) and resumes:** nightly encrypted dump from the API server to Cloudflare R2
  (keep 14 daily + 8 weekly, up to about 8 weeks, with a 70-day bucket lifecycle rule). Deleted account
  records can remain in these encrypted dumps until they expire. Jobs activity days, observation
  rows, intake gaps, collection heartbeats and the recording generation are omitted from these dumps
  (AD-2); the empty tables are restored and the opt-in choice is kept. A logical restore therefore
  does not resume counting. Azure point-in-time recovery restores the generation row together with
  consent and activity. Before reactivation, `NAUKRI247_USAGE_ACTIVITY_COLLECTION` stays false until
  the operator bumps the generation or confirms a fresh opt-in, and confirms the Worker route.
  Optional private resume copies live
  in their own R2 bucket and are removed under AU-10. **Never** copied to Mudit's server.
- **BK-3 Public job data** (exclude MA-15 request and answer data from jobs dumps) — nightly compressed dump from Mudit's server into
  `~/Crypto_Paper_2/naukri247/backups/` (keep 7) **and** weekly to R2. Job data can also be rebuilt by re-crawling.
- **BK-4 Restore drill:** monthly, restore the latest dumps into a scratch database and compare row counts; also
  the scripted move to Oracle (or any new Postgres) uses exactly these dumps.
- **BK-5 Alerts:** a missed backup pings Healthchecks.io / ntfy (when set up).

## 14. Milestones

M1 crawler (prompt 01) → M2 schedule + backups (BK-) + monitoring + more sources → M3 website shell + saved job browsing (account-gated in the new build) →
M4 accounts (separate email signup/password signin or Google, required username, optional two-step) + profile + resume parsing → M5 search preferences + matching → M6 tracker →
M7 email alerts.
