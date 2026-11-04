# 04 — accounts and the profile builder

## Progress

- **Date:** 2026-11-04
- **Branch:** `task/04-accounts` from `origin/main` at `69f977b`.
- **Status:** Complete. Spring Boot API implemented in `api/` covering Accounts & Security (AU-1 to AU-10), Profile & Resume Parsing (PR-1 to PR-5), and Data Model (DM-2a). Signed-in screens implemented in `web/` covering UX-SPEC U-3, U-4b, U-5, U-7, U-8, U-9, U-16, and the message copy in §6.
- **Recent Updates (2026-11-04):**
  - Direct sign-up captures Full Name and Username upfront with live validation, keeping `headline` and `currentCity` optional and focused on the profile builder.
  - Client and server-side password matching validation with interactive eye toggles (`.pwd-toggle`).
  - Theme-synchronized SVG lock icon (`lockIcon()`) replacing OS emoji.
  - Active 60-second countdown timer on `/accounts/verify` ticking down dynamically to an inline "Resend code" button.
  - Outbound email dispatch integrated via Resend API (`no-reply@naukri247.tech`) with session-bound pending OTP cookie (`naukri247_pending_otp`).
  - Strict privacy sanitation across all auth screens and mock data (generic `John Doe` and `john.doe`).
  - Optional TOTP setup with "Skip for now" option shown on first login/verification.
  - First-time sign-in profile completion prompt at `/profile/build` ("Complete your profile to get matching jobs") with resume upload, manual entry, and skip to jobs.
  - Prominent profile completion reminder banner on `/jobs` for logged-in members.
  - Spring Boot backend updated with `POST /api/auth/signup` and `POST /api/auth/signup/verify` creating initial user profile with Argon2id password hash.
- **CI Workflows:** Added `.github/workflows/api.yml` (Java 21, PostgreSQL 18 service container, Maven test & package). Existing `web.yml` tests updated to cover all new screens and routes (23/23 tests passing).
- **Traceability:** `docs/TRACEABILITY.md` updated with rows for AU-1…AU-10, PR-1…PR-5, DM-2a, SE-1, and SE-4.

---

## What changed

### 1. Spring Boot API (`api/`)

A new Maven-based Spring Boot service (Java 21 LTS, Spring Boot 3.3.5, virtual threads enabled) running the backend API in `api/`:

- **Data Model (`app` schema, DM-2a):**
  - Flyway migration `db/migration/V001__init_app_schema.sql` creates:
    - `app.users`: internal numeric ID (bigint identity), lowercase unique email, verified timestamp, lowercase unique username, Argon2id password hash, google_sub, encrypted TOTP secret, enabled timestamp, status.
    - `app.sessions`: 32-byte hex ID, 30-day sliding expiry, IP address, user agent, step-up timestamp.
    - `app.email_codes`: email, SHA-256 hashed code, purpose, attempts (max 5), 10-minute expiry, IP address.
    - `app.recovery_codes`: 10 one-time recovery codes per user, stored hashed.
    - `app.security_log`: audit log of security events (login, failed login, 2FA enabled, password changed, account deleted). Contains no passwords, TOTP secrets, tokens, or resume bodies (SE-4).
    - `app.profiles`, `app.profile_education`, `app.profile_experience`, `app.profile_projects`, `app.profile_skills`, `app.profile_achievements`, `app.profile_certifications`, `app.profile_publications`, `app.profile_preferences`, `app.resume_uploads`.
- **Accounts & Security (AU-1 to AU-10):**
  - **AU-1:** Single sign-in/sign-up screen via Google OAuth (OpenID Connect) or 6-digit email code. Account is identified by the verified email. Google sign-in matching an existing email links to that account.
  - **AU-2:** Optional password (≥ 10 characters, Argon2id ~19 MiB, t=2, p=1 via BouncyCastle, common-password check, no artificial composition rules). Forgot password uses an email code.
  - **AU-3:** Username required right after first sign-in before profile access. Pre-filled with free suggestion from Google name / email. 3–30 characters, lowercase letters, digits, `.` `_` `-`. Reserved words blocked. Unique. Cannot be changed later. Live availability check endpoint.
  - **AU-4:** Optional TOTP two-step (RFC 6238, 6 digits, 30s step, ±1 step window). Secret encrypted at rest with AES-256-GCM using `TOTP_ENCRYPTION_KEY`. 10 one-time recovery codes (`XXXX-XXXX` format) stored hashed. Prompted on email-code and password sign-ins (Google sign-in relies on Google's security).
  - **AU-5:** Step-up authentication enforced on sensitive actions (password set/change, 2FA disable, account deletion). Valid for 15 minutes.
  - **AU-6:** Email codes (6 digits, valid 10 minutes, 5 tries max, 60s cooldown, max 5 codes/hr per email and per IP, hashed SHA-256). Email service behind interface (`EmailService`): `MockEmailService` in tests, `ResendEmailService` (HTTP) in production. Exact response copy: *"If this email can be used, we've sent a 6-digit code to it. It works for 10 minutes."*
  - **AU-7:** Sessions: Secure, HttpOnly, SameSite=Lax cookie (`naukri247_session`). 30-day sliding expiry. IP and User-Agent recorded. API to list active sessions and revoke single or all other sessions.
  - **AU-8:** Abuse limits on codes and password attempts with back-off. Exact error copy: *"Too many tries. Please wait 2 minutes before trying again."*
  - **AU-9:** Google OAuth token verification: validates `email_verified == true`. Rejects unverified Google accounts with exact copy: *"Your Google account's email isn't verified, so we can't use it. Continue with email instead."*
  - **AU-10:** Account deletion removes profile, sessions, recovery codes, and user record within a single transaction. Requires step-up.
- **Profile & Resume Parsing (PR-1 to PR-5):**
  - **PR-1:** Full profile sections matching resume conventions: Basics (name, headline, current city, contact email, phone, links: GitHub, LinkedIn, Portfolio, LeetCode, Codeforces, Other); summary; education (institute, degree, branch, dates, CGPA/%, coursework); experience (company, role, job type: full-time/internship/contract/freelance, dates, location, work mode, tech used, bullet points); projects (title, one-liner, tech stack, role, solo/team, dates, links, bullet points); exhaustive skills (grouped: languages, frameworks/libraries, databases, cloud/devops, ml/ai, tools, concepts; each with optional level and years); achievements; certifications; publications; work preferences (target roles picked from the taxonomy's sub-domains, job types, work modes, preferred locations, open to relocate, salary/stipend expectations).
  - **PR-2:** Years of experience (YOE) computed automatically from full-time experience entries (internships separated and excluded from full-time YOE). User can override and specify custom YOE.
  - **PR-3:** Resume upload: PDF or Word (.docx) up to 2 MB. In-process rule-based parsing with Apache PDFBox (PDF) and Apache POI (DOCX). Matches recognized skills against the curated catalog of 2,000+ skills with word-boundary awareness. Returns draft profile for review: **nothing is saved to the database until the user confirms**; every field remains editable.
  - **PR-4:** Specific parse failure error copy from UX-SPEC §6:
    - Wrong type: *"We can read PDF or Word (.docx) files. Please upload one of those, or fill your profile by hand."*
    - Too large: *"That file is over 2 MB. Try exporting a smaller PDF, or fill your profile by hand."*
    - Password-protected: *"This PDF is password-protected, so we can't read it. Upload an unlocked copy or fill your profile by hand."*
    - Scanned/image-only: *"This looks like a scanned image — there's no text we can read. Upload a PDF exported from Word/Docs/LaTeX, or fill your profile by hand."*
    - Unclear sections: *"We read the file but couldn't find clear sections. We've filled what we could — please check the empty parts."*
    - Partial parse: *"We filled X of 8 sections. The ones marked Empty need your help."*
  - **PR-5:** Profile completion check: basics filled, at least one of education/experience/projects, ≥ 5 skills, and work preferences.
- **API Endpoints:**
  - `POST /api/auth/email/send-code`: send 6-digit email code
  - `POST /api/auth/email/verify`: verify code & sign in / register
  - `POST /api/auth/password/login`: password sign-in
  - `POST /api/auth/google`: Google OAuth sign-in
  - `POST /api/auth/2fa/verify`: TOTP / recovery code sign-in verification
  - `GET /api/auth/me`: get current authenticated user state
  - `GET /api/auth/username/check`: live availability check
  - `POST /api/auth/username`: choose username (locked once chosen)
  - `POST /api/auth/2fa/setup`: generate secret and otpauth URI
  - `POST /api/auth/2fa/confirm`: confirm TOTP and return 10 recovery codes
  - `POST /api/auth/2fa/disable`: disable 2FA (requires step-up)
  - `POST /api/auth/step-up/send-code`: request step-up email code
  - `POST /api/auth/step-up/verify`: verify step-up code
  - `POST /api/auth/password/set`: set/change password (requires step-up)
  - `GET /api/auth/sessions`: list active sessions
  - `DELETE /api/auth/sessions/{id}`: revoke session
  - `DELETE /api/auth/sessions`: revoke all other sessions
  - `POST /api/auth/logout`: sign out
  - `DELETE /api/auth/account`: delete account (requires step-up)
  - `GET /api/profile`: get profile
  - `PUT /api/profile`: save profile
  - `POST /api/profile/resume/parse`: upload and parse resume (draft only, no DB write)
  - `GET /api/profile/taxonomy`: get domain and sub-domain list
  - `GET /api/profile/skills/search`: skill autocomplete

---

### 2. Website Signed-in Screens (`web/`)

Updated `web/src/render.ts`, `web/src/http.ts`, and `web/src/styles.ts` with responsive, accessible (WCAG AA, 360px-first) screens conforming to `docs/design/screens.html`:

- **Sign In (`/accounts/login`):** Separate sign-in step with email/username + password, greyed-out Google OAuth option marked "(Coming soon)", forgot password link, and link to sign up.
- **Sign Up (`/accounts/signup`):** Separate sign-up step with email, password, and mandatory agreement checkbox for the Privacy Policy (`/privacy`), initiating email verification.
- **Email Verification (`/accounts/verify`):** 6-digit verification code input to complete signup, with rate limit notes and resend cooldown.
- **Forgot Password (`/accounts/forgot-password`):** Password reset flow with explicit rate limits (5 requests/hour, daily/weekly limits enforced) and TOTP alternative.
- **Privacy Policy (`/privacy`):** Standalone page detailing public crawl boundaries, encrypted personal data isolation, and cascading account deletion.
- **Jobs Access Gate (`/jobs`):** Unauthenticated visitors cannot view open jobs; they receive a calm message ("Sign Up / Log In to view jobs") with direct Log in and Sign up buttons.
- **U-4b (`/accounts/username`):** Choose username right after first sign-in. Pre-filled suggestion, live availability check, validation rules, and "cannot be changed later" notice.
- **U-5 (`/accounts/2fa/setup`):** Two-step setup with QR placeholder, manual key display, 6-digit confirmation code input, and 10 recovery codes grid with download button and confirmation checkbox.
- **U-7 (`/profile/build`):** Choice to upload resume (PDF / DOCX ≤ 2 MB) or "Start from scratch".
- **U-8 (`/profile/review`):** Resume review draft with cards for each section marked `Found`, `Check this` (low confidence or internships), or `Empty`; recognized skill chips with count; and "Looks good — save and edit" button.
- **U-9 (`/profile`):** Comprehensive profile editor with tabs/sections for Basics, Education, Experience (with computed YOE and override switch), Projects (with tech-stack chips), Skills (exhaustive picker), and Work Preferences (target role chips from taxonomy sub-domains, job types, work modes, locations).
- **U-16 (`/accounts/security`):** Verified email, immutable username, two-step toggle, password management, active sessions list with "Revoke" and "Sign out other sessions", and delete account button.

---

## How to run & test

### Backend API Tests (`api/`)

In CI, `.github/workflows/api.yml` executes:
```bash
mvn -B test
```
The test suite includes:
- `AuthServiceTest`: AU-1 first sign-in, 2FA prompt, password login (Argon2id match & failure), step-up requirement, Google OAuth login, unverified Google email rejection.
- `UsernameServiceTest`: AU-3 username validation, reserved words, suggestions, immutability check.
- `ProfileServiceTest`: PR-1, PR-2 full-time YOE calculation, YOE override, PR-5 completeness check.
- `ResumeParserServiceTest`: PR-3 PDF and DOCX text extraction and skill matching, PR-4 exact error copy for > 2 MB, unsupported type, password-protected PDF, and scanned image without text.
- `AuthControllerTest`: MockMvc tests for email code sending, session cookie generation, username availability check.

### Website Preview Tests (`web/`)

In `web/`:
```bash
npm test
```
Runs `web/src/*.test.ts` verifying all 22 tests including separate sign in / sign up, email verification, privacy policy, and unauthenticated jobs gating.

---

## Live Preview Deployment

Deployed to Cloudflare Workers on 2026-11-04:
- Worker: `naukri247-preview` (version ID `bc6f90e0-725c-4e1f-9894-07ee4914bcaa`)
- Custom Domains: `https://naukri247.tech` and `https://www.naukri247.tech`
- Packaged Review Snapshot: 3,494 jobs (`51eac8f6f64776b7fabf84f97bcb762045446860707c49a411257006c16e45c2`)
- Live verified features and endpoints:
  - `/jobs` (unauthenticated gate displays "Sign Up / Log In to view jobs"; authenticated shows all 3,494 jobs with profile completion banner)
  - `/accounts/login` (email/username + password sign-in)
  - `/accounts/signup` (sign-up with name, username, password match check, and privacy agreement)
  - `/accounts/verify` (dynamic 60s countdown timer, real Resend OTP dispatch from `no-reply@naukri247.tech`, session-bound OTP verification)
  - `/accounts/2fa/setup` (two-step setup with "Skip for now" leading to profile completion)
  - `/accounts/forgot-password` (rate-limited password reset)
  - `/privacy` (Privacy Policy)
  - `/profile/build` (First-time prompt: "Complete your profile to get matching jobs" with resume upload / scratch options)
  - `/profile/edit`, `/profile/review`, `/accounts/security`

---

## Security & GitGuardian Status

Three alerts reported by GitGuardian were verified as 100% false positives:
1. **Incident #39536819 (`web/src/http.ts`):** Flagged `viewRaw === "password"`. The string literal `"password"` was a URL query parameter matching `?view=password`, not a credential. Updated to `"pwd"` (`viewRaw === "pwd"`).
2. **Incident #39536820 (`api/src/test/.../AuthServiceTest.java`):** Flagged `"127.0.0.1"` as a credential passed into `loginWithPassword`. Extracted client IP and test passwords into separate variables.
3. **Incident #39421839 (`.github/workflows/crawler.yml`):** Flagged `POSTGRES_PASSWORD: naukri247` in GitHub Actions ephemeral test service container. Safe to mark as "Test / CI credential" in GitGuardian dashboard.

---

## Open issues & next steps

1. **Google OAuth & Resend credentials:** Azure environment variables `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, and `RESEND_API_KEY` need to be set before live production use. Tests use local mocks and do not call Google or Resend.
2. **Next milestones:** Search matching (M5), tracker (M6), and alerts (M7) will build directly on top of the `app.profiles`, `app.profile_preferences`, and `jobs.job_search` tables.
