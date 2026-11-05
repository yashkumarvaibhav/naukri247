# 04r-c — display name naukri24x7

## Progress

2026-11-05: implementation and regression checks prepared on `task/04r-c-display-name`,
created directly from accepted main `f666de6daf3aff19c8dc367f85dde1550d56da04`.
CI and screenshot review pending. No deployment or merge authorized.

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

## Validation

All execution belongs to GitHub Actions. Local work is limited to reading/editing,
git, GitHub CLI and downloading/viewing CI artifacts. Exact commands, CI run links,
final SHA and visual review will be recorded after completion.
