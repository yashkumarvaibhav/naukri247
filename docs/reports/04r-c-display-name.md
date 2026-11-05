# 04r-c — display name naukri24x7

## Progress

2026-11-05: implementation and regression checks prepared on `task/04r-c-display-name`,
created directly from accepted main `f666de6daf3aff19c8dc367f85dde1550d56da04`.
Implementation SHA `0a3cc7a44cc8783776ef450dfe3a1855508636ab` passed all three CI
workflows, including production-build browsers. Requested screenshots inspected.
Ready for independent audit after the report-only branch head also completes CI;
its exact SHA and run links are supplied in the handoff reply. No deployment or merge.

## Scope

D-051 changes the visible service name to naukri24x7: shared header, favicon, page
titles, intro/account/recovery copy, privacy notice, lifecycle title resets, email
subject/body and TOTP issuer/label. Both old and new names remain reserved usernames.
The recovery download's contents use the new name; its artifact filename stays unchanged.
BRAND, SPEC, UX-SPEC, QUESTIONS and design reference copy reflect D-051.

Domain, email addresses, callback, cookies/headers, environment variables, Java package,
Worker and DB identities, workflows/artifacts remain naukri247. Crawler untouched.
There are no existing users, so the TOTP issuer/label change needs no migration.
Google app console name/logo changes belong to the owner release steps, outside this
code-only task; no settings were changed here.

## Regression coverage

- `web/src/http.test.ts`: all page families, job detail/missing job, signin/factor,
  signup/credentials, reset/verify, welcome, account, profile, privacy, missing page,
  missing snapshot and rendering failure; both themes use the new title/header.
  The favicon response must contain `24x7`.
- `web/browser/preview.spec.ts`: exact header text, computed text/accent colours,
  viewport fit and screenshots in both themes at 360px/1280px. Included in the
  existing production-build browser command without changing workflow names.
- `DisplayNameTest`: intercepts the actual Resend request without network access,
  checks exact subject/body and unchanged sender. Decodes the real generated QR
  matrix and checks the URL-decoded label (including a plus-address), issuer and
  unchanged algorithm/digits/period.
- `AccountIntegrationTest.usernameRulesCollisionAndFinalImmutability`: both
  `naukri247` and `naukri24x7` are refused as usernames.

## Validation and exact commands

All suites/builds/browsers ran only in GitHub Actions. On implementation SHA:

- [API run 41992386046](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41992386046):
  **success**, 55 Java tests (48 integration + 5 gateway + 2 display-name), zero
  failures/errors/skips; fresh Postgres migrations and database-isolation checks.
  `mvn -B -f api/pom.xml -Drelease.sha="$GITHUB_SHA" verify`.
  CI `google-java-format` output was applied and the committed-source check passes.
- [Web run 41992386057](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41992386057):
  **success**, 55 unit tests passed; `npm run typecheck`, `npm run build`,
  private-output/release-input checks and release policy/workflow checks passed.
  Standalone `npm run test:browser`: 8 passed, 26 connected-only cases skipped
  as designed because this job has no API; those cases run in API CI.
- [Crawler run 41992386223](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41992386223):
  **success**, `go vet ./...`, `staticcheck ./...`, `gosec ./...`,
  `govulncheck ./...` (no vulnerabilities found), `go test -race ./...`,
  classifier/extraction checks and linux/amd64 + linux/arm64 builds.
- API connected development build: `NAUKRI247_ACCOUNT_CI=1 npm run test:browser
  -- --output=test-results/connected` passed.
- API production build: `npm run build`, then `NAUKRI247_ACCOUNT_CI=1
  NAUKRI247_WORKER_BUILD=production npx playwright test browser/accounts.spec.ts
  browser/profile.spec.ts browser/private-jobs.spec.ts browser/origin-alias.spec.ts
  browser/preview.spec.ts browser/privacy.spec.ts --output=test-results/production-connected`:
  **30 passed, zero skips** at 360px/1280px.
- Existing outage-session setup ran in development/production (1 passed each);
  stopped-API development checks passed (2), production outage/privacy checks passed
  (4). These use the workflow's isolated loopback API/fake mail/OIDC providers.

Local commands were read-only inspection/editing, `git diff --check`,
`git diff --quiet f666de6 -- crawler .github ops web/wrangler* web/cloudflare.config.ts`,
`git log`, `git status`, `git add/commit/push`, `gh run list/view`, `gh api` artifact
listing and `gh run download`. No local test suite, build, browser, database or crawler.
First test CI exposed a request-body subscriber mismatch and a Cloudflare/DOM
`append` type collision; both test adapters were fixed in `0a3cc7a`. Older initial
implementation-only runs were cancelled to save minutes. No product logic changed.

## Screenshot review

Downloaded and visually inspected CI PNGs (not locally generated screenshots):

- Web artifact `naukri247-preview-browser-0a3cc7a44cc8783776ef450dfe3a1855508636ab`:
  `header-privacy-dark-{mobile-360,desktop-1280}.png` and
  `header-privacy-light-{mobile-360,desktop-1280}.png`.
- API artifact `naukri247-release-review-0a3cc7a44cc8783776ef450dfe3a1855508636ab`,
  `production-connected/`: `privacy-{mobile-360,desktop-1280}.png`,
  `profile-01-unsaved-basics-{mobile-360,desktop-1280}.png`, and
  `profile-09-saved-student-{mobile-360,desktop-1280}.png`.

The full new wordmark is visible, text-colour `naukri` and orange `24x7` in both
themes. At 360px navigation wraps within the viewport with no clipping/overflow;
at 1280px it stays on one row. The signed-in profile header also fits at both
widths. Privacy names naukri24x7 while retaining the real domain/contact address.
Profile basics and saved-state captures retain readable layout and controls.
No branding/layout issue found in the requested captures.

## Boundaries and handoff

`git diff f666de6 -- crawler .github ops` is empty, as is deployment configuration.
No resources, secrets, settings, migrations, deploy or merge. Real email delivery,
Google console branding and a live authenticator app are not exercised; email
payload and actual QR content are covered in CI. No existing users, so no TOTP
migration is required. Owner/orchestrator audits this branch before any release.
