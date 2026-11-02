# naukri247 — open questions

_Updated 2026-11-02. Each item: the question, the current default (what to build if nobody says otherwise), and
status. Implementors: if you hit something not covered here or in SPEC/UX-SPEC, add it here and ask — don't guess._

| ID | Question | Default / proposal | Status |
|---|---|---|---|
| Q-01 | Database region | East Asia (Hong Kong) now because India regions had no free capacity; **move to an India region (or Oracle Hyderabad) before real users' personal data** | Decided (move before launch) |
| Q-02 | Where the Spring Boot API runs | Azure free Arm VM (B2pts v2, 1 GB) behind a Cloudflare Tunnel, JVM tuned or native image. If memory is too tight: a 2 GB VM from the US$100 credit, or a paid server after month 9 | Proposed |
| Q-03 | Email service for verification / OTP and alerts | Not now. Free options: Brevo 300/day, Mailjet 6,000/month (200/day), Resend 3,000/month (100/day). Cloudflare Email Sending needs Workers Paid (US$5/month, 3,000 included). Inbox on the domain: Cloudflare Email Routing (free, forwards to Gmail) or Zoho Mail free plan | Open — user decides later |
| Q-04 | Can usernames change? | No (simpler, safer) | Proposed |
| Q-05 | AI resume parsing and text embeddings | Deferred — no AI budget. v1 uses rules and the skill dictionary | Decided (later feature) |
| Q-06 | Match weights | Skills 50 / role 20 / experience 20 / location 10; tune with real data | Proposed |
| Q-07 | Saved searches | Default + up to 5 named | Proposed |
| Q-08 | Tracker retention | 6 months **from when the job closed** | Decided |
| Q-09 | LinkedIn / Indeed jobs | Later, only via legitimate routes (partner APIs, licensed data). Scraping services that bypass their protections are out | Decided (constraint) |
| Q-10 | Wordmark / logo | `naukri247` in Bricolage Grotesque, `247` in DM Mono orange (BRAND §6) | Proposed |
| Q-11 | Minimum password length | 10 characters, common-password check, no composition rules | Proposed |
| Q-12 | Host the database on Mudit's server until Oracle arrives? | **No (recommended):** it's reachable only through the campus VPN, so the website would depend on it (breaks "never down"), users' personal data may not go there, and it can vanish without warning. Keep Azure as the main database; use Mudit's server for public job-data backups (BK-3) and heavy public-data jobs. Move to Oracle (12 GB, Hyderabad) when it exists | Open — user decides |
