# 03i Fresher-friendly jobs

Branch `task/03i-fresher-filter` starts from live main `f44ebf9` on 2026-12-03.

## Progress

- Migration 016 appends the crawler flag and its whitelisted reason to the existing published view.
- The signed-in API uses the flag for the list filter and returns both fields on cards and detail.
- Worker controls, browser evidence and the final exact-commit CI gate are in progress.

## Release order

Apply migration 016 before installing the API jar. The jar selects the new columns on every
signed-in jobs read. Apply the migration using the normal crawler migration command during an
authorized release.
