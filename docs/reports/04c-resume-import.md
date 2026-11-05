# 04c — résumé import

## Progress

2026-11-05: implemented on `task/04c-resume-import`, base `1e0caea`, in small pushed commits.
Ready for the orchestrator's source/CI audit; no merge or release. The handoff message identifies the
final branch SHA and its exact API/web/crawler runs after the final documentation/formatting commit.
No tests, fixture generation, databases or browsers ran on the laptop. No resources, secrets, cloud
settings, real database migrations, merge or deployment changes.


## Changes

- Binary upload only on `POST /api/profile/resume`, PDF/DOCX content validation, in-memory extraction
  with PDFBox/POI, bounded rules mapping to shared skills and editable review cards.
- Existing-profile per-section Keep mine / Use résumé / Add résumé items; explicit versioned PUT,
  unchanged conflict/session protection. No profile or private file autosave.
- One admitted parser, five-second future deadline; bounded input, pages/text, scratch/zip/array sizes,
  read work, bounded PDF stream decoding / XML structure before object construction, and DB-backed ten-attempt/hour user limit. Timeouts retain the parse slot until actual exit.
- None storage by default, real S3 adapter tested against a fake in CI, consent off by default,
  metadata-only V004, five retained copies maximum, owner-only delete. Copy after confirmed saved version. PUT and delete use the same account lock, so deletion cannot orphan an in-flight write.
- Truthful privacy notice, inline signup sentence ending, signed-in app header + home/logo→jobs.
- Synthetic fixtures only; both CI browser builds and viewport sizes exercise import, review, merge,
  saves/reloads, storage on/off/delete, exact messages, headers, keyboard, privacy and overflow captures.

## Verification

The fully green code checkpoint `e1d9a2514cdcd9a31d4c8f6038c323426fd35d2c` passed
[API](https://github.com/yashkumarvaibhav/naukri247/actions/runs/42006592951),
[web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/42006593178) and
[crawler](https://github.com/yashkumarvaibhav/naukri247/actions/runs/42006592934).
The later DOCX inline-page regression also passed in
[API verification](https://github.com/yashkumarvaibhav/naukri247/actions/runs/42008272770).
The final same-SHA runs, including final layout/capture corrections and formatting, are linked in the handoff.

- API: **79 tests**, zero failures/errors/skips, under `-Xmx384m`: 56 account/profile/resume integration,
  7 extraction, 3 parser, 3 rules, 3 storage, 5 gateway/security and 2 display-name tests.
- Connected dev Worker: **40 passed**, 4 intentionally excluded outage/setup cases; those run separately.
- Connected production Worker: **40 passed, zero skipped**, at 360 and 1280. Includes real API PDF/DOCX
  upload→review→edit→save→reload, per-section existing-profile merge, optional private-copy PUT/delete,
  storage-off UI, every UX file message, partial/no-section drafts, headers, keyboard and privacy line.
- Outage proof: one dev + one production setup, two dev outage and four production outage/privacy cases passed.
- Standalone web: **57 Node tests passed**, typecheck/build/private-output/release checks passed; **8 browser
  tests passed**, 36 connected-only/setup cases intentionally skipped in the no-API job and covered above.
- Crawler vet/static/security/vulnerability/race/benchmark checks and both architecture builds passed.

Timeout/concurrency use deterministic fault injection, including an interruption-resistant extractor that keeps
its one admission slot. A real stalled HTTP body proves read timeout, busy admission and ordinary profile access.
PDF/DOCX content, macro/entity, byte/page/text/zip/XML bounds use generated files; the PDF bomb expands from a
small compressed stream. Private-copy tests use the real S3 adapter with fake signed HTTP storage, exact byte
comparison, no-store/default-none, failed PUT/deletion handles, quota and concurrent PUT/delete. Browser timeout,
busy, rate and outage message variants are injected responses; API suites verify the underlying enforcement.
Commands executed by GitHub Actions (none executed locally):

- API: catalog provenance generation/parity, `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify`,
  fresh PostgreSQL 18 Flyway migrations, Azure-like API-role isolation/refusal SQL, jar build SHA/checksum and fake-provider exclusion,
  CI Google Java Format 1.37.0 and final clean source comparison.
- Connected browser: `npm ci`, `npm run prepare:fixture`, generated synthetic fixtures using `ResumeFixtures`,
  `npm run build`, `npm run test:browser -- --output=test-results/connected`; production selection includes
  `browser/resume.spec.ts browser/accounts.spec.ts browser/profile.spec.ts browser/private-jobs.spec.ts
  browser/origin-alias.spec.ts browser/preview.spec.ts browser/privacy.spec.ts`, both viewport projects.
- Stopped-API setup/dev/production browser checks and public privacy checks run through the existing workflow.
- Web: `npm test`, `npm run typecheck`, `npm run build`, private-output checks, release gate and CLI refusal tests,
  browser checks with screenshots, and packaging the approved release candidate without uploading it.
- Crawler: `go vet ./...`, `staticcheck ./...`, `gosec ./...`, `govulncheck ./...`, `go test -race ./...`,
  labelled classifier/extraction checks, and `CGO_ENABLED=0` builds for linux/amd64 and linux/arm64.

Read-only/local work: required documents and code reads, git diff/status/check, editing, commits/pushes,
`gh` CI log/artifact inspection and viewing CI-generated PNGs. No local suite/build/install/browser/database/crawler.
Final SHA and same-SHA API/web/crawler run URLs are supplied in the handoff message, after the final report commit.


## Material limits for audit

The requested in-process parser uses cooperative Java cancellation. A library call that never yields can
quarantine the single import slot until restart; no replacement parser threads are created. A future timeout
is not a hard process/heap boundary. This follows the requested in-process design; the proposed child-JVM isolation change was not applied.
CI does not prove safety against every possible hostile file. Real Arm/1 GB footprint and real R2/Tunnel/provider behavior
are not measured; no real résumé accuracy claim. This is an explicit audit caveat, not a claim of a hard kill boundary.

DOCX limits use its page metadata/breaks and paragraph bounds; the API does not render Word pagination.
Rules are deliberately conservative; unsupported layouts need manual correction. Retained-copy write
failures leave pending metadata so ambiguous external writes remain deletable; disabling storage does not erase
old objects. Reconfigure the original backend to delete old copies. No download route is provided.

## Review evidence and how to use

The API workflow publishes `naukri247-release-review-<SHA>` with production PNGs and
`naukri247-accounts-browser-<SHA>` with dev/production reports and captures (7-day retention). The API release
artifact includes `release-sha.txt` and the jar SHA256. Synthetic generators live in test sources and are
excluded from the production jar. Both width projects assert no horizontal page overflow. Exact UX error
text and privacy-ending geometry are asserted, not inferred from screenshots.

Visual inspection covered the production review/merge, saved private copy, signed-in/out headers, sign-up
privacy line and error captures. The review uses two desktop columns / one mobile column, the picker has one
visible upload control, and captures settle at the page top so sticky chrome cannot cover error/review text.
Inspect `resume-review-*`, `resume-merge-*`, `resume-saved-copy-*`, `resume-partial-*`, `resume-error-*`,
`resume-app-header-*`, `resume-signed-out-header-*` and `resume-privacy-line-*` in the final artifact.

Use `/profile` while signed in. Pick Upload résumé or Start from scratch; review/edit section cards and the
existing editor. Existing profiles keep their own sections by default; choose each replacement/append explicitly.
Only Looks good — save profile writes the versioned profile. If storage is configured, opt-in is off by default;
a copy is kept only after that save. Copy deletion leaves the profile intact. `api/README.md` and `PROFILE.md`
describe server-only configuration. Pushes run all checks in Actions; do not run the suites on this laptop.

## Scope preserved

Release gate and its three Worker bindings unchanged. No crawler changes, R2 bucket, credentials,
cloud configuration, migration on a real database, merge or deploy. `TRACEABILITY` and `PROFILE` document
source coverage and the limitations above. D-052 job-panel/sharing work, search and matching remain deferred.


Implementation references: PDFBox [read-side filter buffering](https://github.com/apache/pdfbox/blob/3.0.8/pdfbox/src/main/java/org/apache/pdfbox/filter/Filter.java)
and [optimized page reads](https://github.com/apache/pdfbox/blob/3.0.8/pdfbox/src/main/java/org/apache/pdfbox/pdmodel/PDPage.java)
explain why the guard covers raw reads, stream views and filter output. The S3 adapter follows the
[Cloudflare R2 Java SDK example](https://developers.cloudflare.com/r2/examples/aws/aws-sdk-java/) and
[AWS checksum configuration](https://docs.aws.amazon.com/sdk-for-java/latest/developer-guide/s3-checksums.html),
with bounded non-chunked request bodies. Real R2 behavior is explicitly untested.
