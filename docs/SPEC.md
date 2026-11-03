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
  **SmartRecruiters' API robots.txt disallows all crawlers except LinkedIn's (checked 2026-11-02) → skipped**; its
  companies come later via their own career pages / JSON-LD where allowed.
- **CR-2 Politeness (hard rule):** user agent `naukri247-bot/<version> (+https://naukri247.tech/bot)`; obey
  `robots.txt` for every host (cached per run); ≤2 parallel requests and ~2 requests/second per host; global
  concurrency limit (default 16); timeouts; on 429/503 obey `Retry-After` and retry at most 3 times with back-off;
  on 403 stop that board for the run. If a platform's robots.txt disallows its job API, skip it and report it.
  No workarounds of any kind. **robots.txt status codes follow RFC 9309:** 2xx → obey the rules; 3xx → follow up to 5
  redirects; 4xx other than 429 → no rules (e.g. Ashby's API host answers 401); 429 → back off and treat the host as
  disallowed for this run; 5xx / timeout / unreachable → treat as fully disallowed for this run. Honour `Crawl-delay`
  (Lever asks for 1 s).
- **CR-3 Conditional requests:** use `ETag`/`If-None-Match` where supported; 304 = successful run, no changes.
  Fetch descriptions only for **new** postings that pass the India filter and are either kept or **ambiguous** by
  title (CR-6 stage 2) — Greenhouse list without content, Workday detail calls; Lever and Ashby lists include them.
- **CR-4 Workday:** `POST …/wday/cxs/{tenant}/{site}/jobs`, 20 per page; use location facets for India when the
  tenant offers them, otherwise page and filter; configurable page cap per tenant.
- **CR-5 India / remote filter:** keep a posting if it has an Indian location, or is remote and open to India
  (scope India, APAC/Asia, or worldwide/anywhere). Plain "Remote" with no country: keep only if the company is
  India-based or a structured field says India. Prefer structured location/country fields over text. Normalise
  cities (Bangalore→Bengaluru, Gurgaon→Gurugram, Bombay→Mumbai, New Delhi/Delhi NCR→Delhi NCR, …). Postings with
  **no location at all** from an India-based company are kept with `location_unknown = true` (see SF-6).
- **CR-6 Tech classifier — two domains, multi-label sub-domains (D-033, `docs/TAXONOMY.md`):** keep jobs in
  **Software & IT** and/or **Chips & Electronics**; tag each kept job with one or more sub-domains from the taxonomy
  (e.g. `ai_ml` + `full_stack`, or `data_science` alone). Drop the taxonomy's Excluded list (non-software,
  non-electronics engineering such as mechanical/civil/power; and non-tech families) unless the title clearly names a
  kept sub-domain; a bare "Engineer" proves nothing. **Ambiguous titles are decided from the JD text** (stage 2 in
  `docs/TAXONOMY.md`: distinct dictionary skills and domain signals in the requirements vs non-tech signals), and
  sub-domains are refined from strong JD signals. `unsure` only when title, department and JD all fail to decide. **Quality bar:** on the hand-labelled benchmark
  `crawler/internal/filter/testdata/labeled_titles.csv`: keep/drop precision ≥ 95% and recall ≥ 95%, domain accuracy
  ≥ 95%, sub-domain micro-F1 ≥ 0.90 — checked in CI; no one-off words fitted to single titles. Log drops per reason.
- **CR-7 Job fields (full list and methods in `docs/EXTRACTION.md`, EX-0…EX-35 + fixes EX-F1…F6):** title, company, locations (normalised list), country codes, work mode
  (onsite/hybrid/remote), remote scope, **job type** (full-time / internship / contract / part-time / unknown),
  **experience range** in years when stated (parse "2-4 years", "0-1 yrs", "3+ years", "fresher", "new grad",
  "intern"), salary/stipend when stated, posted date, first seen, apply URL, plain-text description (HTML →
  text, keep line breaks and bullets, compressed), description hash, **skills found** (from the skill dictionary,
  MA-2), `fresher_friendly` (MA-5), **`domains[]`, `subdomains[]`, `tech_unsure`** (CR-6; replaces the single
  `tech_category`).
- **CR-8 Dedup (layers 1–2 now):** same board + source job ID → update in place; same company + requisition ID or
  same normalised apply URL (lower-case host, no trailing slash, strip `utm_*`, `gh_src`, `lever-source`,
  `source`, `ref`, `src` and similar) → another source of the same canonical job. One job in 5 cities = one job.
  Later layers: near-duplicate text (MinHash) and agency reposts.
- **CR-9 Expiry:** a posting missing from **2 consecutive successful** crawls of its board is removed; a job with
  no sources left is **deleted right away** after calling the pre-delete hook (the tracker snapshots jobs users
  applied to, TR-4) and writing a ~0.1 KB fingerprint to `jobs.expired_jobs` (kept 90 days). A pending classify
  row for that job is cancelled and its payload is cleared. Failed crawls never
  count as missing. A board failing 3 runs in a row is marked failing and reported.
- **CR-10 No write churn:** unchanged postings cause no row writes (small disk, avoid bloat).
- **CR-11 Seed list:** `data/seed_boards.csv` (company, domain, platform, token/tenant/site, how found) with ≥100
  boards verified to return 200 and at least one India/India-remote job, across the allowed platforms. Source it
  **India-first**: Indian product companies, unicorns and funded startups, and the big global capability centres
  (GCCs) — not US new-grad lists.
- **CR-12 CLI:** `naukri247 migrate | crawl [--platform P] [--board T] [--limit N] [--jsonl PATH] | stats |
  seeds verify`. Each crawl stores and prints a summary: boards ok/304/failed, postings seen, kept, new/updated/
  expired, bytes downloaded, duration. Optional `HEALTHCHECKS_PING_URL`.
- **CR-15 Model-assisted classification on Mudit's GPU (D-036):** rules decide the clear cases (clear keep / clear
  drop by title or department). **Every posting the rules can't decide clearly** (ambiguous title, JD-stage decisions)
  and every kept posting's sub-domain tagging go to a **free open-source instruct model** (permissive licence,
  e.g. Apache-2.0/MIT, ~7–14B, fits in ≤ ~24 GB VRAM) run in **batch bursts after each crawl** on Mudit's server:
  - queue table in `jobs` (posting id, title, department, plain-text requirements + responsibilities). The cache
    key is an **inference key**, not `jobs.description_hash`: it hashes the title, department, requirements and
    responsibilities the prompt actually reads, plus the pinned model revision and the prompt and taxonomy
    versions. The same JD text for two different roles is two decisions. `description_hash` stays the plain-text
    hash used for storage and dedup. Output is schema-validated JSON (keep, domains[], subdomains[], confidence,
    short reason) using the taxonomy + labelling principles + a few examples.
  - a listing the board still returns is observed even when the rules would drop it. Absence (CR-9) counts
    source misses, not "the classifier did not keep it". A cached label is applied before the row is written,
    and an unchanged decision does not rewrite the job.
  - an answer whose job expired, whose rescue listing disappeared, or whose title, department, or text changed
    is cancelled. That gate covers a keep, a drop, and the invalid-answer fallback: a stale drop does not delete
    the edited job, and two malformed answers do not restore the old labels. One stale answer does not roll back
    the rest of the batch, and it does not insert a closed listing. The check and the write are conditional in
    the database, so a second connection that commits a new key or a new posting in between is left alone.
  - every transaction that writes jobs, sources, or the classify queue takes one shared transaction-level
    advisory lock before it reads or materializes a posting. The lock releases on commit or rollback. Cache
    lookup, export, and scoring do not take it. Writers therefore cannot lock the queue and the job, or a
    source and the job, in opposite orders. A writer that arrives while the lock is held waits, then continues
    after the holder commits.
  - until the model answers, the rules decision stands; if the GPU or server is unavailable, rules alone continue
    (`tech_unsure` marks undecided ones) — nothing user-facing depends on the GPU.
  - postings the rules would drop but that are only *ambiguous* are kept in the queue so the model can rescue them
    (recall).
  - the model version is `<id>@<snapshot>+<prompt>+<taxonomy>`. The snapshot is the cached Hugging Face commit
    (`539535859b135b0244c91f3e59816150c8056698` for Qwen2.5-14B-Instruct-AWQ,
    `5c7cb76a268fc6cfbb9c4777eb24ba6e27f9ee6c` for Qwen2.5-32B-Instruct-AWQ), not a calendar date. The loader,
    cache, prompts, export, apply, burst record, and scorer use that same string. A supplied version that does
    not match is rejected before inference. The loader always passes `revision` and `tokenizer_revision`.
    Both are required. A loader that rejects either fails the burst; neither is removed to make loading start.
  - a fresh burst moves an existing output aside and writes a run manifest. `--resume` appends only when that
    manifest matches the run id, model version, and input hash. `classify score` requires `--csv`, `--prompts`,
    and `--results`. It recomputes the inference key of every non-clear-drop row from the current CSV and the
    selected model. The prompt file must contain exactly that set of rows, each with that key, the selected
    model, one run id, and the sha256 of those CSV bytes. A custom run id is kept. It does not replace the
    dataset hash. An older prompt file, including one whose dataset field was rewritten to the new file, does
    not count. A completion counts only when its inference key, model version, and run id match that prompt.
    `ModelPass` needs full coverage of those rows, and the model score must clear the bar. The rules score is
    printed as `fallback`. `Combine` still uses the rules when a live answer is missing. Empty, partial, and
    wrong-run result files still fail.
  - done, fallback, and cancelled queue rows are kept for 14 days and their payloads are cleared when they leave
    `pending`. Pending rows and `jobs.expired_jobs` are not part of that cleanup. `classify prune` is the command;
    it is not run against Azure from this task.
  - **GPU etiquette:** GPU 0 only (`CUDA_VISIBLE_DEVICES=0`); start only if GPU 0 has < 2 GB used and < 10%
    utilisation, else skip and retry next burst; cap GPU memory (e.g. 60%); load → classify → unload (never hold
    the GPU between bursts); `nice -n 19`. A parent process records the burst's process group at start and reaps
    that group on every exit: timeout, parent SIGINT or SIGTERM, worker failure, and a leader that has already
    exited. NaN and other non-finite limits are rejected. The hard ceiling stays 60 minutes. Partial output is
    kept. The summary says timeout, interruption, cleanup failure, skip, or failure truthfully. The kill never
    targets another user's processes, and required device and memory options are never dropped to make loading start.
    Log GPU minutes, items and throughput per burst.
  - everything (Python via uv, model files, caches: `HF_HOME`, pip/vLLM caches) inside `~/Crypto_Paper_2/naukri247/`;
    public job data only.
  - **quality:** the model path must reach the CR-6 bar on the repo benchmark, run on Mudit's server (CI can't use a
    GPU; CI tests the queue, prompt building and JSON parsing with fixtures); the orchestrator re-checks on hidden sets.
  - **01f-q evaluation:** use the approved cached 14B snapshot. Label a separate development set before inference
    and use it to compare up to three prompt versions, including the p1 baseline. Freeze one candidate before
    scoring the frozen 240-row benchmark. The orchestrator evaluates the frozen candidate on the hidden set and a
    separate unseen sample. Keep prompt/result/summary files per run and record the snapshot, candidate commit,
    prompt version, input hashes, coverage, confusion counts and GPU time. Allow 20 GPU minutes for development
    and benchmark, with 10 reserved for independent evaluation. A candidate needs full model coverage and the
    CR-6 bar on the benchmark and independent evaluation before a separate live rollout task.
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
- **DM-2a Users table (`app.users`)** — users are identified by an **internal numeric id**; other tables reference
  `users.id`: `id` (bigint identity), `email` (lowercase, unique, **required**), `email_verified_at`, `username`
  (**required**, unique, lowercase, set on first sign-in), `password_hash` (Argon2id, nullable), `google_sub` (unique, nullable),
  `totp_secret_enc` (encrypted, nullable), `totp_enabled_at`, `created_at`, `last_login_at`, `status` (active / locked /
  deleting). Related: `recovery_codes`, `sessions`, `email_codes` (AU-6), `security_log`.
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
- **SF-4 Filters** (plus the extraction-based ones in `docs/EXTRACTION.md` §5: seniority, shift, education level,
  batch year, max notice period, no bond, stipend): **Field** (Software & IT · Chips & Electronics, either or both) and **sub-domains**
  (multi-select chips from `docs/TAXONOMY.md`, OR within the list); experience (years range) and a **fresher-friendly** switch; job types
  (full-time, internship, contract, part-time); work mode (remote, hybrid, onsite); locations (multi) plus
  "include remote jobs open to India"; posted within (1/3/7/30 days); minimum salary (with "hide jobs without
  salary"); companies include/exclude; must-have skills; minimum match %.
- **SF-5 Hard filters:** jobs that fail an active filter are never shown.
- **SF-6 Unknown location:** jobs without a location are shown by default with a "Location not stated" tag; a
  filter "Hide jobs without a location" removes them.

## 8. Matching v1 — rules, no AI (milestone M5)

- **MA-1 Score** (0–100) for each job that passes the hard filters:
  skills 50% (weighted overlap of job skills with profile skills; skills used in projects/experience count more,
  recent use counts more) · role fit 20% (overlap of the job's sub-domains with the search's chosen sub-domains, plus
  title seniority) · experience fit 20% (inside the search's range = full, falling off
  outside) · location/work-mode fit 10% (unknown location = half). Freshness is not part of the %, it orders jobs
  inside a band.
- **MA-2 Skill dictionary:** a curated list of ~2–3k tech skills with aliases (JS→JavaScript, k8s→Kubernetes,
  Postgres→PostgreSQL, …), shared by job skill extraction and resume parsing; stored in `jobs` schema, editable.
- **MA-3 Bands:** 80%+ "Strong match", 60–79% "Good match", 40–59% "Possible match", below 40% hidden behind
  "Show more". The % is shown on every job card.
- **MA-1b Extraction-aware:** required skills (EX-15) weigh more than preferred; education/batch eligibility
  (EX-11…EX-14) can be switched on as a hard filter.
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

## 9. Accounts and security (milestone M4) — D-030

- **AU-1 Ways in (sign up = sign in):** **Continue with Google** (OpenID Connect, scopes `openid email profile`) or
  **Continue with email** (we send a 6-digit code; no password needed). The account is identified by its **verified
  email**; a Google sign-in whose verified email matches an existing account signs into that same account and links
  Google to it.
- **AU-2 Optional password:** after signing in, a user may set a password (≥ 10 characters, common-password check, no
  composition rules) and then sign in with **email + password** without waiting for a code. Stored only as Argon2id
  (Spring Security `Argon2PasswordEncoder`, ~19 MiB, t=2, p=1). Forgot password = an email code.
- **AU-3 Username (required):** chosen right after the first sign-in (Google or email code), before the profile;
  pre-filled with a free suggestion from the Google name / email (e.g. `yash.vaibhav`). 3–30 chars, lowercase letters,
  digits, `.` `_` `-`, unique, reserved words blocked, can't be changed later. Uses: a public profile link
  (`naukri247.tech/u/<username>`), referral requests between users and community posts — people can be found or
  credited **without exposing their email**; it can also be used instead of the email for password sign-in.
- **AU-4 Optional two-step (TOTP):** RFC 6238, 6 digits, 30 s, ±1 step, secret encrypted at rest; QR + manual key;
  confirm with a code; then **10 one-time recovery codes** (hashed). When on, it's asked after email-code and password
  sign-ins (Google sign-ins rely on Google's own security).
- **AU-5 Step-up:** changing email, setting/changing the password, turning two-step off and deleting the account need
  a fresh email code (or a TOTP / recovery code when two-step is on).
- **AU-6 Email codes:** 6 digits, valid 10 minutes, 5 tries, "resend" after 60 s, at most 5 codes per hour per email
  and per IP, stored hashed, one active code per purpose. Mail from `no-reply@naukri247.tech` via **Resend** (free plan
  to start) behind a small interface so the provider can be swapped; SPF, DKIM and DMARC set on the domain. Messages
  never reveal whether an account exists ("If this email can be used, we've sent a code").
- **AU-7 Sessions:** Secure, HttpOnly, SameSite=Lax cookie; 30-day sliding expiry (so codes are mostly needed on new
  devices); list and sign out other sessions; CSRF protection on every state-changing request.
- **AU-8 Abuse limits:** per-IP and per-email limits on code requests, password tries and step-up; growing delays;
  Turnstile (Cloudflare's free bot check) on the "send code" form if abuse appears.
- **AU-9 Google OAuth details:** authorization-code flow with PKCE and `state`/`nonce`; only accept ID tokens whose
  `email_verified` is true; store Google's stable `sub` id, never Google access tokens. Redirect URI
  `https://naukri247.tech/api/auth/google/callback` (the website forwards `/api/*` to the API).
- **AU-10 Delete account:** removes the profile, resumes (R2), searches, tracker, sessions and linked sign-in methods
  within 24 hours.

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
M4 accounts (Google or email code, required username, optional password/two-step) + profile + resume parsing → M5 search preferences + matching → M6 tracker →
M7 email alerts.
