# naukri247 API — 04a

Java 25 LTS / Spring Boot 4.1.2, Spring Security, JDBC, PostgreSQL 18 and Flyway.
`mvn -B -f api/pom.xml verify` is run **only in GitHub Actions**. The API workflow uses a
fresh ephemeral Postgres and test-only email/OIDC providers with freshly generated RSA keys.
The production JAR contains no fixture endpoints, mock tokens or mail-reading endpoint.

The `app` schema is owned by this API, independently of the crawler's `jobs` schema.
`V001__account_core.sql` creates identity, code counters, sessions, expiring preauth/Google
flows and security event rows. `app.users.username = NULL` is an explicit temporary
exception to DM-2a: verified but incomplete onboarding. API session lists/revocation require
a chosen username; username availability/choice, session validation and signout are the
only account operations available during onboarding. No profile/business APIs exist in this slice.
Every future private business handler must use `Accounts.session(token, true)` inside its
transaction. Account status is checked and the user row locked before session use.

Configure eventual deployment using environment/secrets, never committed values:

- `NAUKRI247_DATABASE_URL`, `NAUKRI247_DATABASE_USER`, `NAUKRI247_DATABASE_PASSWORD`:
  JDBC primary PostgreSQL; require TLS in deployment and a dedicated app-schema role.
- `NAUKRI247_AUTH_PEPPER`: mandatory random secret of at least 32 characters, stable across
  restarts/instances. Rotation invalidates code hashes and CSRF values (refresh pages).
- `NAUKRI247_PUBLIC_ORIGIN`: exact origin, defaults to `https://naukri247.tech`.
- `NAUKRI247_GOOGLE_CLIENT_ID`, `NAUKRI247_GOOGLE_CLIENT_SECRET`: Google web OAuth client.
  Callback is `${PUBLIC_ORIGIN}/api/auth/google/callback`. Missing either makes Google
  unavailable. Production defaults use Google's HTTPS authorization, token and JWK endpoints;
  `NAUKRI247_GOOGLE_ISSUER/AUTHORIZE/TOKEN/JWKS` permit explicit provider configuration,
  with HTTP allowed only for loopback CI. No unsigned tokens or alternate mock token parser.
- `NAUKRI247_RESEND_KEY`, optional `NAUKRI247_EMAIL_FROM` (default `no-reply@naukri247.tech`):
  Resend through `EmailSender`; absent sending configuration fails closed. Deployment must
  verify domain ownership, SPF/DKIM/DMARC and free-tier delivery limits separately.
- `NAUKRI247_GATEWAY_KEY`: optional shared random secret with the Worker. Without it all
  forwarded IP headers are ignored and the socket peer is used (safe, stricter shared limits).
  With it only an exact constant-time authenticated `X-Naukri247-Gateway` header admits
  `X-Naukri247-Client-IP`; the Worker strips client-supplied headers and sources that value
  only from Cloudflare ingress metadata. Do not expose the backend through an untrusted
  intermediary that can read/replace this secret. Origin, gateway and TLS checks must be
  verified on the eventual Tunnel route before launch.

Worker secret/config: `NAUKRI247_API_ORIGIN` is one fixed HTTPS API origin;
`NAUKRI247_GATEWAY_KEY` matches the API. Authenticated responses are never cached; only
allowlisted account routes are forwarded. No API config leaves sign-in calmly unavailable
and the packaged public job list independent of the API.

Identity and verification semantics:

- Email normalization is trim + lowercase; no provider-specific alias collapsing. Codes use
  CSPRNG six digits and a keyed HMAC bound to the request UUID; raw codes go only to the
  sender, never into responses/cookies/logs. Both normalized-email and trusted-IP admission
  locks protect durable rolling-hour records. At most five accepted requests/hour, with an
  exact 60-second email cooldown, ten-minute expiry and five failed tries.
- Admission and pending-code records commit **before** sending. Failed/ambiguous delivery
  consumes its quota and cooldown; its code is not active. There is no automatic provider
  retry. After 60 seconds the user may request a new code, within the hourly quota. A crash
  before activation leaves a non-verifiable pending code; resend replaces it. Codes and
  failures never disclose account existence.
- Verification failures commit their attempt increments. Successful consumption commits
  before identity/session work, so a later SQL failure cannot refund or replay a code.
  A failed final sign-in may require a new code. Concurrent verification can accept once;
  resend replaces the single code row under the same email lock.
- Google flows use PKCE S256, nonce and state with a ten-minute server-side flow, bound to
  the secure HttpOnly preauth cookie. Callback consumption commits before token exchange.
  RS256 signature, the two documented exact Google issuers (or the single configured
  test issuer), single audience/client, authorized party (when present),
  issued-at, expiry, nonce, verified email and nonempty stable subject are required. Access
  tokens are discarded. Conflicting subject/email links fail closed rather than reassigning
  an identity. State/nonce, provider codes/tokens and raw callbacks are never logged.
- Opaque 256-bit sessions are hashed at rest. Cookies are host-only, Secure, HttpOnly,
  SameSite=Lax, Path=/ with 30-day Max-Age. Every accepted session access slides both DB
  expiry and cookie expiry. Revocation and signout remove server state; locked/deleting
  users cannot authenticate or create sessions; signout remains available to invalidate their
  own server session even when inactive/expired, and is idempotent. CSRF uses an HMAC bound to the opaque session or
  expiring preauth token plus an exact Origin check on **every API mutation**, including
  anonymous send/verify/Google initiation. Callback GET has its one-use state/cookie binding.
- Numeric internal user IDs, unique normalized email/sub/username, email/sub advisory
  locks and user row locks serialize identity linking, username choice and revocation.
  A DB trigger additionally rejects changing an already chosen username or email.

Before real users: approved primary hosting/India region, schema-role provisioning and migration,
TLS/Tunnel boundary, Worker binding/secrets, verified Google redirect/client and mail domain,
free-tier monitoring, backups and arm64 memory measurement
(`-Xmx384m` / virtual threads), and production delivery/cookie/abuse verification. None of
those infrastructure changes are part of 04a. No user data may be stored on Mudit's server.
Passwords, TOTP/recovery, step-up/account deletion, profiles/resumes and matching are deferred.

`AuthCleanup` runs every ten minutes: expired preauth/Google flows/sessions, email codes
expired for a full day, code request records older than two hours, and security events
older than 90 days. It never deletes a request within the rolling-hour quota window.
