# 04b manual profile editor

2026-11-05. Branch `task/04b-profile-editor`; accepted base `1756cc3f442beffa621f5ea68736cddcf54d534a`.

## Progress

Implementation in progress. All compilation, migrations, suites, formatting and browser runs are CI-only.
No production database, providers, infrastructure, crawler runtime or deployment changes are authorized.
Shared skill catalog will be exported from `LoadExtraction().Skills()` in Actions, checked for parity and packaged
in the API. Profile data is session-owned JSONB with an explicit optimistic version and atomic replacement.
