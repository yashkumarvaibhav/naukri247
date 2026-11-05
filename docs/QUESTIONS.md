# naukri247 — open questions

_Updated 2026-11-04. Each item: the question, the current default (what to build if nobody says otherwise), and
status. Implementors: if you hit something not covered here or in SPEC/UX-SPEC, add it here and ask — don't guess._

| ID | Question | Default / proposal | Status |
|---|---|---|---|
| Q-01 | Database region | East Asia (Hong Kong) now because India regions had no free capacity; **move to an India region (or Oracle Hyderabad) before real users' personal data** — 2026-11-05: the owner accepted open sign-up for the live pilot while still in East Asia (D-048); the move remains required before broad launch. **Superseded by D-061 (2026-11-06):** launch from East Asia; no India move before launch (reconsidered only if a free Oracle Hyderabad server lands); the privacy notice now says "If our hosting region changes, we will update this notice first." | Decided (D-061: stay in East Asia for launch) |
| Q-02 | Where the Spring Boot API runs | Azure free Arm VM (B2pts v2, 1 GB) behind a Cloudflare Tunnel, JVM tuned or native image. If memory is too tight: a 2 GB VM from the US$100 credit, or a paid server after month 9 | Proposed |
| Q-03 | Email service for verification / OTP and alerts | **Decided 2026-11-02: email codes in M4 (accounts)** — otherwise most users (no TOTP) can't recover a forgotten password. Provider: Resend free (3,000/month, 100/day, 1 domain) to start; Brevo (300/day, adds its footer) if volume grows. Before this was: not now. Free options: Brevo 300/day, Mailjet 6,000/month (200/day), Resend 3,000/month (100/day). Cloudflare Email Sending needs Workers Paid (US$5/month, 3,000 included). Inbox on the domain: Cloudflare Email Routing (free, forwards to Gmail) or Zoho Mail free plan | Decided |
| Q-04 | Usernames | **Required**, first step of email signup; restricted onboarding for new Google users. Availability/suggestion, unique and immutable; future public profile/referrals/community without exposing email | Decided (user, D-044) |
| Q-05 | AI resume parsing and text embeddings | Deferred — no AI budget. v1 uses rules and the skill dictionary | Decided (later feature) |
| Q-06 | Match weights | Skills 50 / role 20 / experience 20 / location 10; tune with real data | Proposed |
| Q-07 | Saved searches | Default + up to 5 named | Proposed |
| Q-08 | Tracker retention | 6 months **from when the job closed** | Decided |
| Q-09 | LinkedIn / Indeed jobs | Later, only via legitimate routes (partner APIs, licensed data). Scraping services that bypass their protections are out | Decided (constraint) |
| Q-10 | Wordmark / logo | `naukri24x7`: `naukri` in text colour, `24x7` in DM Mono orange (BRAND §6) | Decided (D-051, 2026-11-05) |
| Q-11 | Passwords | **Required for email signup**, with confirmation; username/email + password sign-in, Google alternative. Google-only accounts need no local password. ≥10 characters, common-password check, no composition rules; signup verifies email OTP then optional TOTP, auto sign-in and profile prompt | Decided (user, D-044); existing password-strength policy retained |
| Q-12 | Host the database on Mudit's server until Oracle arrives? | **No — Azure stays the main database and API** (decided 2026-11-02). Mudit's server: crawler, public job-data backups and heavy public-data jobs. Move to Oracle (12 GB, Hyderabad) when it exists, or to a paid server after month 9 | Decided |
| Q-13 | Where Google redirects after sign-in | `https://naukri247.tech/api/auth/google/callback` — the website forwards `/api/*` to the API (same origin keeps cookies simple) | Proposed |
