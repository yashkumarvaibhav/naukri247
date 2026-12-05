# 14g refreshable outage snapshot

## Progress

- 2026-12-05. Started on `task/14g-fresh-fallback-snapshot` at spec commit `2a172a0`, based on Release E `bec557a`.
- `15d2d17` replaced the historical build input with the exact empty production input. The [web run for that commit](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47542792544) passed.
- `4df8915` added the private publisher and the authenticated Worker fallback. [The first web run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47543255237) exposed older offset-form timestamps in the synthetic runtime fixture. The fixture now uses the publisher's canonical UTC format.
- `bc0fe7d` passed the web gate and all API and browser behavior checks. The final source-format comparison found differences in two Java files. [First connected API run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47543731048)
- `82918f6` applied the formatter output and passed the full API rerun, including the committed-source comparison. All 68 Java files also matched the earlier CI-formatted source artifact byte-for-byte.
- 2026-12-06. Both audit corrections passed API and web CI on `2bd028f`. See [14g-b audit corrections](#14g-b-audit-corrections).
- Production activation is pending a separate owner decision.

## What changes

The opt-in publisher on the existing API VM checks `jobs.catalog_status.refreshed_at` at startup and every five minutes. It reuses LJ-7's qualifying-crawl marker. A missing or unchanged marker leaves a valid current copy in place. A new marker and the published jobs are read in one read-only, repeatable-read transaction through the existing API role. It reads only these columns from `jobs.published_jobs`:

`id`, `title`, `company`, `domains`, `apply_url`, `posted_at`, `locations`, `experience_min`, `experience_max`, `last_checked_at`.

The v1 envelope records the qualifying finish time, actual export time and row count. Each row carries its original confirmation timestamp or null. The publisher checks IDs, row count, dates and the byte limit before publishing. It caps an export at 20,000 jobs and 8 MiB. A lock serializes publishers. The publisher writes the digest and complete payload to a mode-0600 temporary file, syncs it, then atomically replaces the current file in the private state directory. Failed exports leave the current file in place. An empty, complete export can replace a previous version and will give the calm unavailable result. The lock and directory must be on the same local filesystem as the current file.

The Worker reads the catalog through `GET /api/jobs/outage/catalog` only after validating the browser's current session and receiving an eligible jobs error. The API requires the production gateway key and revalidates the session and profile-prompt state. The Worker verifies the digest, size, schema and dates and reapplies the seven-calendar-day IST cutoff on each read. Day seven is included. Day eight, null confirmation and future confirmation cannot appear. The displayed age is the export age. A list with eligible rows but zero filtered matches uses the normal empty state. Missing or unusable data uses the existing unavailable copy.

Production still uses live jobs when available. A confirmed detail 404 remains closed and rate limits and session denials retain their existing screens. Signed-out sharing uses only the separate title/company preview. Home and Coverage use their public aggregate or directory responses and their existing caches. This fallback covers a jobs-only failure while the API and session data remain available. A full VM, API or session-database outage still fails closed.

## Source, artifacts and logs

- The 2026-11-04 input had 3,494 rows and no confirmation timestamps. The historical compressed copy was tracked and its bytes were carried in earlier Worker release artifacts. It is removed from the current tree and import path. Prior commits, prior Actions artifacts and previously uploaded Worker versions have separate lifetimes. This task made no history or provider changes.
- Release CI accepts and uploads only the empty input and its metadata alongside the hashed Worker build. Test builds may use only the authored fixture. The build verifies the exact input bytes. Public asset inspection checks that there are no generated static assets carrying job data. The ordinary workflows have no live catalog credentials or network path to a production catalog.
- Connected tests produce only synthetic rows in a mode-0700 directory under Actions runner temporary storage, outside the checkout and artifact paths. Browser tests verify public routes omit the synthetic private marker. CI checks the build output and API log for that marker. The API reports refresh success or failure without payloads, row fields, paths or exception details. Worker application request logs omit job IDs.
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

On the laptop I ran `git diff --check bec557a..HEAD`, checked the tracked and ignored paths, and inspected the Actions release artifact. All builds and suites ran in Actions on authored data.

- **Web at `bc0fe7db8b6527c0b6794a0bd9610b0a681531e0`.** `npm test` passed 113 tests. `npm run typecheck`, the build and asset checks, owner-only policy tests and release-gate probe passed. Playwright passed 22 preview checks and 4 production home/Coverage checks. [Web Actions run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47543731107)
- **Uploaded release artifact.** Verified the candidate SHA, all four sealed output-file hashes, zero static assets and zero packaged jobs. Empty-input SHA-256 is `5643095b4e9462cb93f645a473bef06247447d1b18af45a657e54a6514bd420e`. The inspected files contained neither the synthetic private marker nor the historical input digest. [Exact Worker artifact](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47543731107/artifacts/15941704503)
- **API at `82918f671f83213d477f80c30e33b1c8a4dadefe`.** `mvn -B -f api/pom.xml -DargLine=-Xmx384m -Drelease.sha="$GITHUB_SHA" verify` passed 152 tests with zero skips, failures or errors. The connected Worker suites passed 178 development and 164 production tests. The jobs-only drill ran `npx playwright test browser/jobs-fallback.spec.ts browser/theme-palette.spec.ts` with both builds and passed 8 tests per build. The stopped-API checks and committed Java formatting check also passed. This commit changed Java formatting only after the green web run. [API Actions run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47545468024) · [Browser evidence](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47545468024/artifacts/15943976953)
- **Ops at `4df8915`.** The existing backup, restore and role-isolation checks passed. Later commits did not change the unit. [Ops Actions run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47543255238)

## 14g-b audit corrections

Resumed from `36d0b89` on the same task branch. Saved Browse and its side list now require a valid hidden-job array. A valid empty array permits the saved list. When all eligible jobs are suppressed, the ordinary empty state applies. Transport failures, non-success responses and malformed preferences produce the calm unavailable view. An explicit 401, 403 or 409 uses the existing closed response, including when a document has already streamed its loading shell. Saved detail also finishes that lookup before sending its panel.

Hide and Not interested use the existing account-local visibility records. An eligible, validated catalog row can establish the job while the live view is unreadable. The connected browser tests exercise both mutations and confirm the persisted preferences filter saved Browse and the side list.

The publisher trims the same whitespace characters as the Worker, supplies fallback text for blank titles and companies, and omits blank location labels. It validates the full serialized row contract before the atomic rename. In Actions the synthetic database supplies NBSP, narrow NBSP, ideographic space and BOM padding. Both Worker builds render the normalized rows. A subsequent qualifying candidate with a future confirmation timestamp fails validation. CI compares the previous file digest and then renders that prior catalog through the Worker during the jobs-only outage.

The first connected attempt on `34cbd15` encountered a timeout in the existing theme walkthrough. Its rerun passed the Unicode and visibility outage drill with 10 tests per Worker build. The following stopped-API setup failed because the Unicode fixture had changed its expected live card count. The final CI checkpoint resets the synthetic database fixture before the stopped-API setup and waits for the saved theme cookie before changing viewport. [Earlier API run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47551040895)

### 14g-b verification

- **Web at `2bd028f19d6be97cc5b1665ddb64a6ea726656bc`.** `npm test` passed 117 tests. Type checking, the 22 browser preview checks, 4 cold-cache production checks, release-policy tests and the sealed Worker build passed. [Web Actions run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47554205938)
- **API at `2bd028f19d6be97cc5b1665ddb64a6ea726656bc`.** Maven verify passed 152 tests. The connected browser suites passed 178 development and 164 production tests. The jobs-only drill ran `npx playwright test browser/jobs-fallback.spec.ts browser/theme-palette.spec.ts` with 10 tests passing per build. The fixture reset, stopped-API drills and committed Java formatting check also passed. [API Actions run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47554205957) · [Browser evidence](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47554205957/artifacts/15948010526)
