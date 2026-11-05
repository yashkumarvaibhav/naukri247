# 04c-a — privacy copy and résumé polish

## Progress

2026-11-05: implementation and regressions ready; CI and capture review pending.
Branch `task/04c-a-privacy-copy`, based on main `c14bb453f26ea8184f0daecaa1e6c1f8c27b415f`.
No merge or deployment authorized or performed.

## Changes

- Privacy: removes the obsolete résumé-upload prohibition; states both Azure's 7-day restore
  points and encrypted nightly account/profile backups on the API server in East Asia for up
  to about 8 weeks (14 daily + 8 weekly), including removed records until backups age out.
  Removes the R2 backup promise. All other paragraphs/claims, including conditional résumé
  storage and explicit consent, are unchanged. Because the existing date was already today,
  the notice's Updated line now includes the same-day revision time, 2026-11-05, 22:45 IST.
- Account: styles the native disclosure as an existing pill button, hides browser disclosure
  markers and places its popup below the button. Enter/Escape behavior stays native/existing.
- Résumé: review summary uses parser states, says all eight are filled without Empty advice,
  and names the empty count otherwise (singular/plural). Unsupported-layout advice preserved.
  Adds 24px above the review heading. No API message or parser change.
- SPEC RL-5 and TRACEABILITY record notice accuracy requirements and regression evidence.

## Validation

Pending GitHub Actions. Tests/builds/browsers run only in CI per D-018; no local suite,
server, database, browser, dependency installation or crawl is used.

## Scope and limitations

Only web implementation/tests and requested docs change. API, crawler, workflows, release
policy, Worker bindings and body caps remain unchanged. No live service or personal records
are accessed. Operational deployment claims follow the user's supplied current-state facts;
BACKUP.md is an install runbook whose introductory not-installed status predates those facts.
