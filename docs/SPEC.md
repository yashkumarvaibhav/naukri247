# naukri247 — technical spec

_v0.1, 2026-11-02. Owner: Yash. Read with `docs/UX-SPEC.md` (what users see), `docs/BRAND.md` (look and feel)
and `AGENTS.md` (rules for agents). Requirement IDs (CR-, DM-, PR-, SF-, MA-, AU-, TR-, WE-, SE-) are referenced by
prompts and audits; record where each is implemented and tested in `docs/TRACEABILITY.md`. Open points are in
`docs/QUESTIONS.md` — if something here is unclear, ask, don't guess._

## 1. Product in one paragraph

naukri247 collects **tech jobs in India and remote jobs open to India** from every company career site and hiring
system it can reach (LinkedIn/Indeed/Naukri only through legitimate routes, later), refreshes them 3 times a day,
removes duplicates, and deletes jobs as soon as they close. Each user builds a **profile** (by hand or from a parsed
resume), keeps **search preferences** separate from the profile, sees jobs ranked by a visible **match %** with
"why this job", and tracks jobs they applied to (status, referrals, notes) for 6 months after the job closes.
Everything runs on free tiers.

## 2. Where things run

| Part | Where | Notes |
|---|---|---|
| Crawler (public job data only) | Mudit's server, inside `~/Crypto_Paper_2/naukri247/` | Outbound only. May disappear any time: nothing user-facing depends on it. |
| Database | Azure Database for PostgreSQL 18, free tier (B1ms: 1 vCore, 2 GB RAM, 32 GB) | Region East Asia for now; moves to an India region before real users' data (see QUESTIONS Q-01). |
| API — Spring Boot (accounts, profile, resume parsing, matching, tracker) | Azure free Arm VM (B2pts v2, 2 vCPU, 1 GB) behind a Cloudflare Tunnel — proposed, QUESTIONS Q-02 | No open web ports. |
| Website | Cloudflare Workers + static assets on `naukri247.tech` | Keeps a cached copy of each user's list (KV) so the site works when the API is down. |
| Files (resumes) and backups | Cloudflare R2 (private bucket) — see §13a | Users' data never on Mudit's server; public job-data backups may also be kept there. |
| Tests | GitHub Actions | Never on the user's laptop. |

**Languages (D-010, chosen by the user 2026-11-02):** **Go** for the crawler and any later public-data workers on
Mudit's server (single static binary, built there). **Java (current LTS) + Spring Boot is the main backend** — the
whole API the website talks to, on Azure:
accounts and security (Spring Security), profile, resume parsing in-process (Apache PDFBox for PDF, Apache POI for
DOCX), search, matching and tracker. **TypeScript** for the website on Cloudflare Workers. Database migrations are
plain numbered SQL files (the Go crawler owns `jobs`, the Spring Boot app owns `app`). The API must fit the 1 GB
server: tuned JVM (heap ≤ ~384 MB, virtual threads) or a GraalVM native image built in CI.

## 3. Never show an error page (WE-1)

If the API or database is down, the website shows the user's last saved list from Cloudflare (MA-8) with "updated X
ago" and disables actions that need the server with a calm message. A missed or failed crawl is invisible to users:
they keep seeing the existing jobs with the time of the last refresh. Mudit's server is never in the path of a user
request (it only writes to the database).

## 4. Crawler (milestone M1)

- **CR-1 Sources (v0):** public job APIs of Greenhouse, Lever, Ashby, SmartRecruiters and Workday (endpoints in
  `AGENTS.md`). Later: Workable, Keka, Darwinbox, Zoho Recruit, schema.org `JobPosting` JSON-LD, sitemaps, custom
  sites' own JSON APIs. Never LinkedIn, Indeed or Naukri pages.
- **CR-2 Politeness (hard rule):** user agent `naukri247-bot/<version> (+https://naukri247.tech/bot)`; obey
  `robots.txt` for every host (cached per run); ≤2 parallel requests and ~2 requests/second per host; global
  concurrency limit (default 16); timeouts; on 429/503 obey `Retry-After` and retry at most 3 times with back-off;
  on 403 stop that board for the run. If a platform's robots.txt disallows its job API, skip it and report it.
  No workarounds of any kind.
- **CR-3 Conditional requests:** use `ETag`/`If-None-Match` where supported; 304 = successful run, no changes.
  Fetch descriptions only for **new** postings that pass the filters (Greenhouse list without content;
  SmartRecruiters and Workday detail calls); Lever and Ashby lists include descriptions.
- **CR-4 Workday:** `POST …/wday/cxs/{tenant}/{site}/jobs`, 20 per page; use location facets for India when the
  tenant offers them, otherwise page and filter; configurable page cap per tenant.
- **CR-5 India / remote filter:** keep a posting if it has an Indian location, or is remote and open to India
  (scope India, APAC/Asia, or worldwide/anywhere). Plain "Remote" with no country: keep only if the company is
  India-based or a structured field says India. Prefer structured location/country fields over text. Normalise
  cities (Bangalore→Bengaluru, Gurgaon→Gurugram, Bombay→Mumbai, New Delhi/Delhi NCR→Delhi NCR, …). Postings with
  **no location at all** from an India-based company are kept with `location_unknown = true` (see SF-6).
- **CR-6 Tech filter:** rules on title + department. Keep software, data, ML/AI, DevOps/SRE/cloud, QA/test,
  security, hardware/embedded, IT/support engineering, product management, UI/UX design, technical program
  management; drop clearly non-tech. When unsure keep it and mark it unsure. Save `tech_category`. Log drops per filter.
- **CR-7 Job fields:** title, company, locations (normalised list), country codes, work mode
  (onsite/hybrid/remote), remote scope, **job type** (full-time / internship / contract / part-time / unknown),
  **experience range** in years when stated (parse "2-4 years", "0-1 yrs", "3+ years", "fresher", "new grad",
  "intern"), salary/stipend when stated, posted date, first seen, apply URL, plain-text description (HTML →
  text, keep line breaks and bullets, compressed), description hash, **skills found** (from the skill dictionary,
  MA-2), `fresher_friendly` (MA-5).
- **CR-8 Dedup (layers 1–2 now):** same board + source job ID → update in place; same company + requisition ID or
  same normalised apply URL (lower-case host, no trailing slash, strip `utm_*`, `gh_src`, `lever-source`,
  `source`, `ref`, `src` and similar) → another source of the same canonical job. One job in 5 cities = one job.
  Later layers: near-duplicate text (MinHash) and agency reposts.
- **CR-9 Expiry:** a posting missing from **2 consecutive successful** crawls of its board is removed; a job with
  no sources left is **deleted right away** after calling the pre-delete hook (the tracker snapshots jobs users
  applied to, TR-4) and writing a ~0.1 KB fingerprint to `jobs.expired_jobs` (kept 90 days). Failed crawls never
  count as missing. A board failing 3 runs in a row is marked failing and reported.
- **CR-10 No write churn:** unchanged postings cause no row writes (small disk, avoid bloat).
- **CR-11 Seed list:** `data/seed_boards.csv` (company, domain, platform, token/tenant/site, how found) with ≥100
  boards verified to return 200 and at least one India/India-remote job, across all 5 platforms.
- **CR-12 CLI:** `naukri247 migrate | crawl [--platform P] [--board T] [--limit N] [--jsonl PATH] | stats |
  seeds verify`. Each crawl stores and prints a summary: boards ok/304/failed, postings seen, kept, new/updated/
  expired, bytes downloaded, duration. Optional `HEALTHCHECKS_PING_URL`.
- **CR-13 Schedule (later milestone):** API crawls at 06:00, 13:00, 19:00 IST; browser pages and full Workday
  sweeps at 02:00 IST; company discovery weekly.
- **CR-14 Runs on Mudit's server:** a Go binary built there with a user-space Go toolchain in
  `~/Crypto_Paper_2/naukri247/go/` (`source env.sh` sets GOROOT/GOPATH/GOCACHE inside the folder), code copied with
  rsync, run with `nice -n 19`, under ~1 GB RAM, secrets from `config/crawler.env`.

## 5. Data model

- **DM-1 Schemas:** `jobs` (owned by login `naukri247_crawler`: companies, boards, jobs, job_sources,
  expired_jobs, crawl_runs, skills dictionary) and `app` (owned by a separate app login, created in a later
  milestone: everything about users). The crawler login can never read `app`.
- **DM-2 Users' data (`app`):** users, sessions, totp_secrets (encrypted), recovery_codes (hashed), profiles and
  their sections (education, experience, projects, skills, achievements, links, preferences), resume_uploads
  (R2 key + parse result), search_presets, job_actions (saved / hidden / not interested), applications (tracker),
  application_snapshots (TR-4), audit_log of security events.
- **DM-2a Users table (`app.users`)** — users are identified by an **internal numeric id**, never by username in
  other tables: `id` (bigint identity), `username` (lowercase, unique, can't change), `password_hash` (Argon2id
  string), `email` (optional, lowercase; unique among verified emails), `email_verified_at`, `totp_secret_enc`
  (encrypted, nullable), `totp_enabled_at`, `created_at`, `last_login_at`, `status` (active / locked /
  deleting). Related tables: `recovery_codes` (user_id, code_hash, used_at), `sessions` (id hash, user_id, created,
  last seen, expires, IP prefix, device summary), `email_codes` (AU-9), `security_log`. Profile, searches, tracker
  and job actions all reference `users.id`.
- **DM-3 Size:** ~10 KB per open job all-in; database ~7–13 GB at 0.5–1M open jobs. Keep under 25 GB (alert).
- **DM-4 Compact search table:** `jobs.job_search` holds only what filtering and scoring need (job id, role
  category, experience range, job type, work mode, city ids, location_unknown, fresher_friendly, posted date, salary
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
  availability (notice period, earliest joining date, graduation date); work preferences (job types wanted,
  work modes, preferred locations, open to relocate, expected salary/stipend, company types).
- **PR-2 Years of experience** are computed from full-time experience (internships shown separately); the user can
  override.
- **PR-3 Resume upload:** PDF or DOCX, ≤ 2 MB, stored privately in R2. Extract text (PDF text layer / DOCX XML),
  split into sections with rules (inside the Spring Boot API on Azure — PDFBox for PDF, POI for DOCX; never on
  Mudit's server), map to PR-1 fields, match skills against the skill dictionary (MA-2), and show a
  **draft profile for review** — nothing is saved until the user confirms; every field stays editable.
  **No AI parsing in v1** (no AI budget; future feature, QUESTIONS Q-05).
- **PR-4 Parse failures** give a specific message and a way forward (copy in UX-SPEC §6): wrong file type, too large,
  password-protected, scanned image with no text, empty/unsupported layout, partial parse (show what was found and
  highlight empty sections). The user can always continue manually.
- **PR-5 Completion:** a profile is "complete enough" with basics, at least one of experience/projects/education,
  ≥5 skills, and work preferences. Then the app builds the default search (SF-2).

## 7. Search preferences — separate from the profile (milestone M5)

- **SF-1 Independence:** search preferences are their own records. Editing them **never changes the profile**
  unless the user ticks "Also update my profile". Example: 2 years of experience in the profile, searching
  fresher jobs — allowed.
- **SF-2 Default search:** created from the profile when it is complete (roles, experience, job types, work modes,
  locations, skills). Shown on the "Your search" summary screen: "We'll show you jobs that …" with an edit control
  per line. The user can save changes as the default.
- **SF-3 Saved searches:** up to 5 named searches besides the default.
- **SF-4 Filters:** roles/categories; experience (years range) and a **fresher-friendly** switch; job types
  (full-time, internship, contract, part-time); work mode (remote, hybrid, onsite); locations (multi) plus
  "include remote jobs open to India"; posted within (1/3/7/30 days); minimum salary (with "hide jobs without
  salary"); companies include/exclude; must-have skills; minimum match %.
- **SF-5 Hard filters:** jobs that fail an active filter are never shown.
- **SF-6 Unknown location:** jobs without a location are shown by default with a "Location not stated" tag; a
  filter "Hide jobs without a location" removes them.

## 8. Matching v1 — rules, no AI (milestone M5)

- **MA-1 Score** (0–100) for each job that passes the hard filters:
  skills 50% (weighted overlap of job skills with profile skills; skills used in projects/experience count more,
  recent use counts more) · role/title fit 20% · experience fit 20% (inside the search's range = full, falling off
  outside) · location/work-mode fit 10% (unknown location = half). Freshness is not part of the %, it orders jobs
  inside a band.
- **MA-2 Skill dictionary:** a curated list of ~2–3k tech skills with aliases (JS→JavaScript, k8s→Kubernetes,
  Postgres→PostgreSQL, …), shared by job skill extraction and resume parsing; stored in `jobs` schema, editable.
- **MA-3 Bands:** 80%+ "Strong match", 60–79% "Good match", 40–59% "Possible match", below 40% hidden behind
  "Show more". The % is shown on every job card.
- **MA-4 Why this job:** up to 3 matched skills, up to 2 missing skills, and one line each for experience and
  location fit.
- **MA-5 Fresher-friendly:** job experience minimum ≤ 1 year, or title/text says intern, graduate, new grad,
  fresher, entry level, junior, trainee, or "0–1 years".
- **MA-6 Score on demand, only for active users (user's rule, 2026-11-02):** nothing is scored in the background for
  inactive users. When a user opens the job list or changes filters, the API (1) applies the hard filters in SQL
  (indexed), (2) scores the candidates in the API (not in the database — the database is the scarcest resource),
  (3) sorts by band, then freshness, and (4) keeps the ranked list of job IDs as a **snapshot** for ~30 minutes
  (keyed by user + filter hash) so scrolling never reshuffles.
- **MA-7 Infinite scroll:** the first page shows ~20 jobs; scrolling loads the next 20 from the snapshot (cursor
  paging, no OFFSET). Band headers appear as the user scrolls into them. If a crawl lands meanwhile, a small
  "New jobs — refresh" pill appears instead of changing the list under the user.
- **MA-8 Saved copy for outages (WE-1):** each time a user's **default** search is scored, the first ~50 results
  (cards only) are written to Cloudflare KV, so a returning user still sees their last list if the API or database is
  down.
- **MA-9 Budget:** a search with ≤20k candidates returns its first page in < 800 ms on the free servers; above that,
  narrow candidates first (posted-within and location filters, newest first) and say so in the UI.
- **MA-10 Later:** text embeddings (pgvector) and AI resume parsing when there is budget (Q-05). Alerts (§11) score
  only users who opted in, once a day.

## 9. Accounts and security (milestone M4)

- **AU-1 Sign-up:** username (3–30 chars, lowercase letters, digits, `.`, `_`, `-`; unique; cannot be changed) +
  password (≥ 10 characters, no composition rules, rejected if in a common-passwords list) + optional TOTP.
  Email is optional; it is verified only once an email service exists (Q-03).
- **AU-2 Passwords:** Argon2id (Spring Security `Argon2PasswordEncoder`) with parameters that fit the 1 GB
  server (e.g. 19 MiB, t=2, p=1), never logged.
- **AU-3 TOTP:** RFC 6238, 6 digits, 30 s, ±1 step, secret encrypted at rest; set up by QR code + manual key;
  confirm with a code; then show **10 one-time recovery codes** (hashed in the database).
- **AU-4 Step-up:** forgot password, change password, delete account and turning TOTP off **require a TOTP code or
  a recovery code** — or, once email exists, a code sent to the verified email.
- **AU-5 No recovery without a factor:** a user with neither TOTP nor verified email is told plainly at sign-up
  (and must tick that they understand) that a forgotten password cannot be recovered.
- **AU-6 Sessions:** Secure, HttpOnly, SameSite=Lax cookie; 30-day sliding expiry; list and sign out other
  sessions; CSRF protection on every state-changing request.
- **AU-7 Abuse limits:** per-IP and per-username limits on sign-in, sign-up and step-up; growing delays; messages
  never reveal whether a username exists.
- **AU-8 Delete account:** removes the profile, resumes (R2), searches, tracker and sessions within 24 hours.
- **AU-9 Email (part of M4; provider Resend free plan to start, QUESTIONS Q-03):** email stays **optional**; sign-in
  stays username + password. Adding an email sends a **6-digit code**: valid 10 minutes, 5 tries, "resend" after 60 s,
  at most 5 codes per hour per user and per IP; codes stored hashed. A verified email can replace TOTP for forgot
  password, password change and delete account (AU-4). Changing the email needs step-up and verifying the new one.
  Mail is sent from `no-reply@naukri247.tech` with SPF, DKIM and DMARC on the domain; the provider sits behind one
  small interface so it can be swapped. Messages never reveal whether a username or email exists.

## 10. Tracker (milestone M6)

- **TR-1 Actions on a job:** Save, Hide, Not interested, Applied. "Applied" opens a tracker entry.
- **TR-2 Entry fields:** status (Saved → Applied → Assessment → Interview → Offer / Rejected / Withdrawn / No reply),
  applied date, where applied (link), referral (person, contact, status: asked / referred / declined), notes, next
  step and date, resume version used (free text).
- **TR-3 Statuses** are user-set; dates kept per change (timeline).
- **TR-4 Closed jobs:** when a job expires, the crawler's pre-delete hook copies a snapshot (title, company,
  location, link, short description) into the user's tracker; the entry stays **until 6 months after the job
  closed**, with a visible "Closed on … · kept until …" note, then it is deleted.

## 11. Alerts (later)

- Email alerts wait for an email service (Q-03). Plan: opt-in daily digest of new Strong matches; web push later.

## 12. Web app quality

- **WE-2** Mobile-first, works on 360 px wide; WCAG 2.2 AA; keyboard reachable; honours `prefers-reduced-motion`.
- **WE-3** Homepage LCP < 2.5 s on a mid-range phone; app pages fast and calm; rich scroll motion only on the
  homepage (BRAND §5).
- **WE-4 Capacity watch:** before launch, load-test N simulated users; in production alert when database CPU credits
  run low, p95 search > 1 s, connections > 40, or database size > 25 GB. Those are the triggers to move to Oracle or a
  paid server (orchestration RESEARCH §3.2).

## 13. Privacy and security

- **SE-1** Users' personal data never goes to Mudit's server; only Azure, Cloudflare (R2/KV) hold it.
- **SE-2** Secrets only in env files / platform secrets; never in git or logs.
- **SE-3** India DPDP Act: consent notice at sign-up, privacy page, deletion (AU-8), breach plan, before launch
  (main duties from 2027-05-13).
- **SE-4** Logs carry no resume text, passwords, TOTP secrets or tokens.

## 13a. Backups — nothing gets lost (BK-)

- **BK-1 Azure automatic backups** (already on): daily full + point-in-time restore for 7 days, free up to 32 GB.
- **BK-2 Users' data (`app` schema) and resumes:** nightly encrypted dump from the API server to Cloudflare R2
  (keep 14 daily + 8 weekly); resumes already live in R2. **Never** copied to Mudit's server.
- **BK-3 Job data (`jobs` schema, public):** nightly compressed dump from Mudit's server into
  `~/Crypto_Paper_2/naukri247/backups/` (keep 7) **and** weekly to R2. Job data can also be rebuilt by re-crawling.
- **BK-4 Restore drill:** monthly, restore the latest dumps into a scratch database and compare row counts; also
  the scripted move to Oracle (or any new Postgres) uses exactly these dumps.
- **BK-5 Alerts:** a missed backup pings Healthchecks.io / ntfy (when set up).

## 14. Milestones

M1 crawler (prompt 01) → M2 schedule + backups (BK-) + monitoring + more sources → M3 website shell + public job browsing →
M4 accounts (incl. email codes AU-9) + profile + resume parsing → M5 search preferences + matching → M6 tracker →
M7 email alerts.
