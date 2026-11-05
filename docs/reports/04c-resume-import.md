# 04c — résumé import

## Progress

2026-11-05: implemented on `task/04c-resume-import`, base `1e0caea`. Small commits pushed.
API/Worker connected dev and production browser suites at 360/1280 passed on `913ad81`;
that run failed only its final committed-Java-format parity check. Applying the CI-generated formatting
and finishing the latest security/evidence run. No tests, fixture generation, databases or browsers
ran on the laptop. No resources, secrets, merge or deployment changes.

## Changes

- Binary upload only on `POST /api/profile/resume`, PDF/DOCX content validation, in-memory extraction
  with PDFBox/POI, bounded rules mapping to shared skills and editable review cards.
- Existing-profile per-section Keep mine / Use résumé / Add résumé items; explicit versioned PUT,
  unchanged conflict/session protection. No profile or private file autosave.
- One admitted parser, five-second future deadline; bounded input, pages/text, scratch/zip/array sizes,
  read work and DB-backed ten-attempt/hour user limit. Timeouts retain the parse slot until actual exit.
- None storage by default, real S3 adapter tested against a fake in CI, consent off by default,
  metadata-only V004, five retained copies maximum, owner-only delete. Copy after confirmed saved version.
- Truthful privacy notice, inline signup sentence ending, signed-in app header + home/logo→jobs.
- Synthetic fixtures only; both CI browser builds and viewport sizes exercise import, review, merge,
  saves/reloads, storage on/off/delete, exact messages, headers, keyboard, privacy and overflow captures.

## Verification in progress

API: Maven verify with PostgreSQL 18, fake S3, PDF/DOCX generators, security/ownership/CSRF/Origin,
rate limits, content errors, page/text/zip bounds, timeout and noncooperative concurrency fault injection.
Latest run also uses `-Xmx384m` and tests a stalled HTTP upload body while ordinary profile requests continue.
Web: Node tests, typecheck, build, private-output/release checks, Playwright. Crawler unchanged; standard CI.
Exact final SHA, commands, counts, run URLs and inspected captures will be recorded before handoff.

## Material limits for audit

The requested in-process parser uses cooperative Java cancellation. A library call that never yields can
quarantine the single import slot until restart; no replacement parser threads are created. A future timeout
is not a hard process/heap boundary. The optional child-JVM isolation question remains unanswered. The report
must not claim proof against all hostile files. Real Arm/1 GB footprint and real R2/Tunnel/provider behavior
are not measured; no real résumé accuracy claim. The owner should evaluate this limit during audit.

DOCX limits use its page metadata/breaks and paragraph bounds; the API does not render Word pagination.
Rules are deliberately conservative; unsupported layouts need manual correction. Retained-copy write
failures leave metadata so ambiguous external writes remain deletable; disabling storage does not erase
old objects. Reconfigure the original backend to delete old copies. No download route is provided.

## Scope preserved

Release gate and its three Worker bindings unchanged. No crawler changes, R2 bucket, credentials,
cloud configuration, migration on a real database, merge or deploy. `TRACEABILITY` and `PROFILE` document
source coverage and the limitations above. D-052 job-panel/sharing work, search and matching remain deferred.
