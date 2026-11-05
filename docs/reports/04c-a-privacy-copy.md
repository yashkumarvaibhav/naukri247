# 04c-a — privacy copy and résumé polish

## Progress

2026-11-05: original copy/polish implementation and visual review complete. Owner's subsequent
live R2 switch is reflected in the follow-up below; follow-up CI/captures are checked before
handoff, with exact final-SHA run links in the response.
Branch `task/04c-a-privacy-copy`, based on main `c14bb453f26ea8184f0daecaa1e6c1f8c27b415f`.
No merge or deployment authorized or performed.

## Changes

- Privacy: removes the obsolete résumé-upload prohibition; states both Azure's 7-day restore
  points and encrypted nightly account/profile backups in Cloudflare R2 in Asia-Pacific for up
  to about 8 weeks (14 daily + 8 weekly), with a bucket rule deleting anything older than
  70 days. Removed records can remain until backups age out. Removes the old future R2 promise.
  Optional résumé copies are also in R2 in Asia-Pacific, only with storage configured and
  explicit opt-in (off by default), and remain deletable. All other privacy claims are unchanged.
  Updated timestamp: 2026-11-05, 23:17 IST (same-day revision).
- Account: styles the native disclosure as an existing pill button, hides browser disclosure
  markers and places its popup below the button. Enter/Escape behavior stays native/existing.
- Résumé: review summary uses parser states, says all eight are filled without Empty advice,
  and names the empty count otherwise (singular/plural). Unsupported-layout advice preserved.
  Adds 24px above the review heading. No API message or parser change.
- SPEC RL-5 and TRACEABILITY record notice accuracy requirements and regression evidence.

## Validation

Tests/builds/browsers run only in CI per D-018; no local suite, server, database,
browser, dependency installation or crawl is used.

Original implementation `e710d0f75b68aabae0352beb98b29a2ec004ef42` (before the live R2 switch):
- [web CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/42073133652):
  PASS, 59/59 unit tests, typecheck/build, release-policy checks, server-only output checks,
  and 8 public browser checks (38 connected cases intentionally skipped here; API CI runs them).
- [crawler CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/42073133674): PASS.
- [API CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/42073133511): PASS,
  79 Java tests, 42 connected development-browser passes (4 outage-only cases intentionally
  skipped until the stopped-API stage), 42 production-browser passes with no skips,
  plus saved-session setup (1 dev + 1 production) and stopped-API checks (2 dev + 4 production).

Commands executed locally for inspection/evidence: `git status --short`, `git diff --check`,
`git diff c14bb45 --name-only`, `git diff c14bb45 -- api crawler .github ops`, `git log -1`,
`gh run list --branch task/04c-a-privacy-copy`, `gh run view <id> --json ...`,
`gh run watch <id> --interval 30` (logs redirected under `/tmp/naukri247-04c-a-*`),
`gh run view <id> --log` (same), `gh api .../actions/runs/<id>/artifacts`, and
`gh run download <id> --name <artifact> --dir /tmp/naukri247-04c-a-*`.
Edits used Python text replacement; changes committed/pushed with `git add`, `git commit`,
`git push origin task/04c-a-privacy-copy`. Source/docs were read with `cat`, `sed`, `rg`.
Downloaded PNGs are opened with `view_image`, without starting a browser locally.

Relevant existing CI commands (unchanged workflows):
- Web: `npm ci --ignore-scripts`, `npm run prepare:fixture`, `npm test`,
  `npm run typecheck`, `npm run build`, `npm run test:browser`, private-output checks,
  release-policy unit tests and sealed release-candidate packaging (no upload/deploy).
- API: `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify`,
  then isolated fake-provider API, synthetic fixture generation and `npm run build` in web.
  Connected development browsers: `NAUKRI247_ACCOUNT_CI=1 npm run test:browser`.
  Production browsers: `NAUKRI247_ACCOUNT_CI=1 NAUKRI247_WORKER_BUILD=production npx playwright test
  browser/resume.spec.ts browser/accounts.spec.ts browser/profile.spec.ts
  browser/private-jobs.spec.ts browser/origin-alias.spec.ts browser/preview.spec.ts
  browser/privacy.spec.ts --output=test-results/production-connected`.
  Existing saved-session/stopped-API checks run on both development and production Workers.
- Crawler: `go vet ./...`, `staticcheck ./...`, `gosec ./...`, `govulncheck ./...`,
  `go test -race ./...`, targeted classifier/extraction benchmark tests and cross-builds with
  `CGO_ENABLED=0 GOOS=linux GOARCH=amd64` and `GOARCH=arm64`. Workflow unchanged.

## R2 live-switch follow-up (2026-11-05)

The owner reports that nightly encrypted account/profile backups now go to private bucket
`naukri247-backups` in Asia-Pacific, and optional résumé storage is enabled in production
using private bucket `naukri247-resumes` in Asia-Pacific. These are supplied operational facts;
this task does not access or reconfigure either bucket or the live API.

Privacy copy, unit/browser privacy assertions, SPEC RL-5 and TRACEABILITY now match that
state, including the 70-day bucket rule and unchanged Azure 7-day restore points. The
résumé checkbox remains off by default and copies remain deletable. The account-menu,
review-summary and heading-spacing implementation is unchanged by this follow-up.

The **only ops change** is `# no_head = true` in the commented `[naukri247-r2]` example.
A short BACKUP.md switch note explains the owner's rclone 1.60 post-upload HEAD with
`?versionId` → R2 501 observation. Content-MD5 still accompanies uploads; existing
`ops/bin/naukri247-backup:220`–`:223` lists and checks the encrypted file's remote size
before uploading the manifest. No script, service, workflow or release-policy change.

Existing ops CI is triggered by the example/runbook paths and is required green along
with API/web/crawler on the final SHA. It exercises local-remote backup/restore, not a live
R2 bucket; the production rclone/R2 compatibility observation comes from the owner.
Follow-up privacy captures at 360/1280 in both themes are inspected from CI before handoff.

## Original visual review (before the R2 follow-up)

Public privacy-page captures from web CI inspected at 360 and 1280 in both dark and light.
No clipping/overflow; backup retention, optional-storage notice and contact/deletion copy
are readable. Also personally inspected **12 production-connected PNGs** from the API run:
`privacy-{dark,light}-{mobile-360,desktop-1280}.png`,
`resume-review-{dark,light}-{mobile-360,desktop-1280}.png`, and
`resume-account-menu-{dark,light}-{mobile-360,desktop-1280}.png`.
The Account control is a bordered pill with no native triangle; the popup fits within the
viewport in both themes. Review headings have visible separation below the upload controls,
and the complete résumé says “We filled all 8 sections. Check each one before saving.”
Both theme palettes remain readable; the D-051 wordmark is unchanged.

Artifact: `naukri247-release-review-e710d0f75b68aabae0352beb98b29a2ec004ef42` in the
[API run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/42073133511).
Downloaded under `/tmp/naukri247-04c-a-review-e710d0f/production-connected/`.
The new captures are in `resume-review-heading-spac-d9228--menu-button-in-both-themes-*`;
privacy captures are in `privacy-privacy-is-public--46212--and-linked-from-the-footer-*`.
GitHub artifacts expire after 7 days. These are synthetic CI users/files, no real personal data.

## Final handoff verification

For the R2 follow-up, before handoff verify ops/API/web/crawler success again for the final branch HEAD, including the
production-build browser step. The final response supplies that exact SHA and run URLs;
the implementation-run links above remain the reproducible source for this visual review.
Use `git rev-parse HEAD` and `gh run list --branch task/04c-a-privacy-copy --commit <HEAD>
--json headSha,name,status,conclusion,url`; every run must match HEAD and conclude success.
No merge, release dispatch or deploy command is part of this handoff.

## Scope and limitations

Only web privacy copy/tests, requested docs and the one rclone example setting change in the
R2 follow-up. API, crawler, workflows, release policy, Worker bindings and body caps remain unchanged. No live service or personal records
are accessed. Operational deployment claims follow the user's supplied current-state facts;
BACKUP.md is an install runbook whose introductory not-installed status predates those facts.
