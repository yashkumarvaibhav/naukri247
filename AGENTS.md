# naukri247 — implementation repo

You are the **implementor** for naukri247: a job search website for India (`naukri247.tech`) that collects job
postings from company career sites and hiring systems, refreshes them several times a day, removes duplicates,
and shows each user a curated list of jobs. _Starter file written 2026-11-02; the repo has no code yet._

## Read first (every new chat)

1. This file. 2. `docs/SPEC.md` (technical spec, requirement IDs). 3. `docs/UX-SPEC.md` (screens, copy, errors).
4. `docs/QUESTIONS.md` (open points and defaults). 4b. `docs/TAXONOMY.md` (job domains and sub-domains). 4c. `docs/EXTRACTION.md` (every field we pull from postings). 5. `docs/TRACEABILITY.md` (keep it current).
6. `docs/BRAND.md` + `docs/design/screens.html` for any website work.
If a prompt and these docs disagree, ask the user. Never guess on security or privacy.

## How work reaches you

- An **orchestrator** agent plans and audits from the parent folder `../` (`~/Desktop/IIITD/JobSearchEngine/`).
  Its docs are the full background: `../docs/PROJECT.md`, `../docs/ARCHITECTURE.md`, `../docs/RESEARCH.md`,
  `../docs/DECISIONS.md`. Read them if you can; this file has the essentials if you can't.
- Each piece of work comes as a **prompt pasted by the user** (one milestone step at a time). The details live in
  `docs/` in this repo, not in the prompt.
- Work on the branch the prompt names (e.g. `task/01-crawler`). Meet every acceptance criterion. If something is unclear or out of
  scope, **stop and ask** — don't guess or expand scope.
- When done, write `docs/reports/NN-name.md` (what changed, how to run, exactly what you ran, test results, open
  issues), update `docs/TRACEABILITY.md`, and reply with it. The orchestrator then audits your branch.

## Hard rules

1. **No bot-check circumvention, ever.** No CAPTCHA solving, challenge bypass, stealth/undetected browser
   plugins, fingerprint spoofing, fake accounts/logins, or proxy rotation to evade blocks. LinkedIn and Indeed
   block automated clients and forbid scraping — don't crawl them. Respect `robots.txt`, rate limits and
   `Retry-After`; back off on 429/403; use an honest user agent such as
   `naukri247-bot/<version> (+https://naukri247.tech/bot)`.
2. **No secrets in git.** `.env*` is git-ignored; commit a `.env.example` with variable names only.
   Never print secrets in logs or reports.
3. **Runs on linux/arm64 and x86_64.** Database: Azure Database for PostgreSQL Flexible Server, free tier
   (B1ms: 1 vCore, 2 GB RAM, 32 GB). Always-on app server: an Arm VM (Azure B2pts v2 now; Oracle Ampere A1 if it
   becomes available). Crawler: Mudit's server (x86_64). Everything must build and run on both architectures.
4. **Free tiers only.** Don't add paid services, paid APIs or managed databases without the user's OK.
5. **Personal data stays on the primary database (Azure now, Oracle later) and Cloudflare.** A helper machine
   ("Mudit's server", a shared university GPU server) runs crawl/enrichment workers. Code that runs there must
   only handle public job data, connect outbound only, and tolerate that machine disappearing at any time
   (the app server must be able to take over).
6. **Name things `naukri247-*`.** Dates `YYYY-MM-DD`.
7. **The website must never show an error page** — degrade to cached/saved data with "updated X ago".

## Product requirements (current understanding)

- Sources: company ATS/career sites first (Greenhouse, Lever, Ashby, Workday, SmartRecruiters, Workable,
  Keka, Darwinbox, Zoho Recruit, …, plus custom career sites via schema.org `JobPosting` JSON-LD, sitemaps,
  or the site's own JSON API). Focus: tech jobs in India and India-eligible remote jobs.
- Refresh: ATS APIs ~3×/day; browser-rendered pages + full Workday sweep nightly; company discovery weekly.
- **No duplicates** across sources (same job on a career page and on Workday, etc.): source ID → requisition
  ID / normalised apply URL → near-duplicate text (MinHash) → agency reposts. One canonical job keeps all links.
- **Expired listings deleted right away**, except jobs a user applied to/tracks: a snapshot + tracker rows are
  kept 6 months (see orchestration `docs/DECISIONS.md` D-017). Space-efficient storage (plain text, compression).
- Per-user curation: profile, search preferences and matching are specified in `docs/SPEC.md` §6–§8 and `docs/UX-SPEC.md`.

## Measured source facts

| Platform | Endpoint | Notes |
|---|---|---|
| Greenhouse | `GET https://boards-api.greenhouse.io/v1/boards/{token}/jobs` (`?content=true` adds descriptions) | Supports ETag → 304. |
| Lever | `GET https://api.lever.co/v0/postings/{company}?mode=json` | Includes descriptions, no gzip; ETag → 304. |
| Ashby | `GET https://api.ashbyhq.com/posting-api/job-board/{name}?includeCompensation=true` | ETag → 304. |
| SmartRecruiters | `GET https://api.smartrecruiters.com/v1/companies/{id}/postings?limit=100` | Paginated. |
| Workday | `POST https://{tenant}.{wdN}.myworkdayjobs.com/wday/cxs/{tenant}/{site}/jobs` `{"limit":20,"offset":0,"searchText":"","appliedFacets":{}}` | 20 jobs/page; no ETag. |

API list calls cost ~10–50 ms CPU each; a headless-browser page costs ~2.5–3 CPU-seconds and ~250 MB RAM —
use browsers only where no API exists, and record the site's own API for later direct calls.

## Tech stack (D-010, agreed 2026-11-02; docs/SPEC.md wins on details)

- **Crawler (and later public-data workers): Go** (latest stable) — `net/http`, `pgx/v5`, `golang.org/x/time/rate`,
  a robots.txt parser, plain numbered SQL migrations; CI runs `go vet`, `staticcheck`, `gosec`, `govulncheck`,
  `go test -race`. Lives in `crawler/`.
- **API: Java (current LTS) + Spring Boot** — Spring Security, JDBC/JPA on PostgreSQL, PDFBox + POI for resumes,
  Testcontainers or a CI Postgres service for tests; must fit a 1 GB Arm server (tuned JVM or GraalVM native image).
  Lives in `api/` (later milestone).
- **Website: TypeScript** on Cloudflare Workers + static assets. Lives in `web/` (later milestone).
- PostgreSQL 18 + pgvector. All tests in GitHub Actions CI. Frontend on Cloudflare Workers (static assets) behind
`naukri247.tech`; backend reached via Cloudflare Tunnel. Healthchecks.io pings for scheduled jobs.

## Where things run (orchestration decision D-018)

| Where | What happens there |
|---|---|
| **The user's laptop** (where you, the agent, run) | Edit code, use git, push. **Nothing else:** no Docker, no databases, no crawlers or browsers, no big installs, no test suites. Its disk is 94% full and it is the user's personal machine. Light commands (`git`, `ssh`, `rsync`, reading files) are fine. |
| **GitHub Actions** (`yashkumarvaibhav/naukri247`, private) | All tests and linting, on every push. Use a Postgres service container for database tests. Keep runs short (private repos have a monthly minutes allowance). |
| **Mudit's server** (`ssh collegeVM-Mudit`; needs the college VPN) | Live crawl runs. **Everything stays inside `~/Crypto_Paper_2/naukri247/`** (the user's folder; creating anything elsewhere on that machine — including crontab entries — needs the user's OK). Always `source ~/Crypto_Paper_2/naukri247/env.sh` first: it points Go (GOROOT/GOPATH/GOCACHE/GOMODCACHE), uv/pip/Playwright caches and `TMPDIR` into that folder. Copy code with `rsync` into `app/` (no Git credentials on that shared machine). Go toolchain unpacked into `~/Crypto_Paper_2/naukri247/go/` and built there (no sudo, no Docker; system Python is 3.8 — don't use it). Run with `nice -n 19`, keep under ~2 GB RAM and 2 cores. Secrets in `config/*.env` (folder 700, files 600); logs in `logs/`, outputs in `out/`. |
| **Mudit's GPU** (A100 #0 only) | Model bursts for classification (SPEC CR-15): check it's free first, cap memory, unload after, never touch GPU 1 (another user's). |
| **Azure Database for PostgreSQL** (free tier) | The real database. Connect with TLS (`sslmode=require`). The crawler uses a limited role that can only touch job tables. The firewall allows Mudit's server's public IP. |

Cloudflare: use `npx wrangler` only when a task says so; don't deploy unless the task says so.

## Repo conventions

- `docs/reports/` — one report per task. `.env.example` — settings documented. README — how to run.
- No `Co-authored-by:` trailer or other AI attribution line in commits or PR bodies, from any agent (owner, 2026-12-09).
- Tests required for new logic; keep commits small with clear messages. **Push small commits as you go** and keep a
  "progress" section at the top of your report so a fresh chat can resume. **Keep terminal output short** (`tail -n 30`,
  `grep -c`, summaries; write long logs to files and read only what you need) — long outputs fill the chat and force
  compaction.
