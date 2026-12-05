# 14g refreshable outage snapshot

## Progress

- 2026-12-05. Started on `task/14g-fresh-fallback-snapshot` at spec commit `2a172a0`, based on Release E `bec557a`.
- `15d2d17` replaced the historical build input with the exact empty production input. The [web run for that commit](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47542792544) passed.
- `4df8915` added the private publisher and the authenticated Worker fallback. Final branch verification is in progress.
- Production activation is pending a separate owner decision.

## What changes

The opt-in publisher on the existing API VM checks `jobs.catalog_status.refreshed_at` at startup and every five minutes. It reuses LJ-7's qualifying-crawl marker. A missing or unchanged marker leaves the current copy in place. A new marker and the published jobs are read in one read-only, repeatable-read transaction through the existing API role. It reads only these columns from `jobs.published_jobs`:

`id`, `title`, `company`, `domains`, `apply_url`, `posted_at`, `locations`, `experience_min`, `experience_max`, `last_checked_at`.

The v1 envelope records the qualifying finish time, actual export time and row count. Each row carries its original confirmation timestamp or null. The publisher checks IDs, row count, dates and the byte limit before publishing. It caps an export at 20,000 jobs and 8 MiB. A lock serializes publishers. The publisher writes the digest and complete payload to a mode-0600 temporary file, syncs it, then atomically replaces the current file in the private state directory. Failed exports leave the current file in place. An empty, complete export can replace a previous version and will give the calm unavailable result. The lock and directory must be on the same local filesystem as the current file.

The Worker reads the catalog through `GET /api/jobs/outage/catalog` only after validating the browser's current session and receiving an eligible jobs error. The API requires the production gateway key and revalidates the session and profile-prompt state. The Worker verifies the digest, size, schema and dates and reapplies the seven-calendar-day IST cutoff on each read. Day seven is included. Day eight, null confirmation and future confirmation cannot appear. The displayed age is the export age. A list with eligible rows but zero filtered matches uses the normal empty state. Missing or unusable data uses the existing unavailable copy.

Production still uses live jobs when available. A confirmed detail 404 remains closed and rate limits and session denials retain their existing screens. Signed-out sharing uses only the separate title/company preview. Home and Coverage use their public aggregate or directory responses and their existing caches. This fallback covers a jobs-only failure while the API and session data remain available. A full VM, API or session-database outage still fails closed.

## Source, artifacts and logs

- The 2026-11-04 input had 3,494 rows and no confirmation timestamps. The historical compressed copy was tracked and its bytes were carried in earlier Worker release artifacts. It is removed from the current tree and import path. Prior commits, prior Actions artifacts and previously uploaded Worker versions have separate lifetimes. This task made no history or provider changes.
- Release CI accepts and uploads only the empty input and its metadata alongside the hashed Worker build. Test builds may use only the authored fixture. The build verifies the exact input bytes. Public asset inspection checks that there are no generated static assets carrying job data. The ordinary workflows have no live catalog credentials or network path to a production catalog.
- Connected tests produce only synthetic rows in a mode-0700 directory under Actions runner temporary storage, outside the checkout and artifact paths. Browser tests verify public routes omit the synthetic private marker. CI checks the build output and API log for that marker. The API reports refresh success or failure without payloads, row fields, paths or exception details. Worker request logs omit job IDs.
- The private response uses `Cache-Control: private, no-store, no-transform` and stays outside the browser API allowlist. Public app responses never read the private catalog.

## Proposed owner activation

1. Audit the branch and review its Actions results. After separate merge and rollout approval, select the exact audited main SHA, its green API/web/crawler push runs, the API jar checksum and the previous approved Worker version and jar. Follow [the release runbook](../RELEASE.md#6-owner-approved-manual-worker-release-actions-only) for the owner-only release. The branch's Actions runs are implementation evidence.
2. On the existing VM, verify the API role can read the existing `jobs.published_jobs.last_checked_at` and `jobs.catalog_status.refreshed_at` projections. Use the protected API login configuration. Record grant and timestamp checks only. This slice needs no schema migration, crawler change or additional database grants when Release E's projections are present.
3. Install the audited systemd unit and same-SHA API jar per the existing runbook. Set `NAUKRI247_OUTAGE_CATALOG_ENABLED=true` in the protected `/etc/naukri247/api.env`. Run `sudo systemctl daemon-reload` and restart `naukri247-api` during the approved release. Systemd supplies `STATE_DIRECTORY` at `/var/lib/naukri247-outage-catalog` (0700). Verify API health and the exact SHA. Then dispatch the approved Worker release from `main`.
4. After a qualifying scheduled pass, check only the file mode and modification time with `sudo stat -c '%a %y' /var/lib/naukri247-outage-catalog/outage-catalog.v1`. Use the generic service journal outcome. Do not print or copy the payload. Observe another qualifying pass and verify the file advances while the jar SHA and Worker version stay the same. A failed or below-threshold pass should leave the version unchanged. Verify normal signed-in live browse/detail, signed-out sharing, public Coverage, and the public 404 for `/api/jobs/outage/catalog`. The jobs-only outage drill is exercised in CI with synthetic data.

## Proposed rollback

For a catalog-only rollback, remove the enable flag or set it to `false` in `api.env`, then restart the same API service. That disables refresh and private reads. The latest stored file remains within the private state directory. A later approved re-enable will verify it and refresh from the current qualifying marker as needed.

For a release rollback, use [the owner-only rollback workflow](../RELEASE.md#8-rollback-commands-and-first-release-caveat) with the recorded prior approved Worker UUID, followed by its matching API jar. Review the prior version's historical packaged-input exposure before selecting it. Keep the existing database schema and private state. No release, rollback or real-data smoke test was performed in this task.

## Verification

Checks run from the laptop were limited to Git inspection, branch pushes, and GitHub Actions evidence retrieval. GitHub Actions runs the tests and builds against synthetic fixtures.
