# 05d — Search preferences

2026-12-04. Branch `task/05d-search-preferences`, based on `6e84ee7`.

## Progress

- V005, private search preference endpoints and integration cases are ready for the first API CI run.
- For You controls and connected browser evidence are in progress.

## Release order

1. Back up the primary Azure PostgreSQL database and verify the restore point.
2. Install and start the API jar. Flyway applies `V005__search_preferences.sql` to the app schema on startup.
   Confirm API health and the release SHA.
3. Release the Worker from the same verified candidate.
