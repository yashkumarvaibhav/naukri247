# Admin suite ops API (AS-6, AS-7, AS-8)

## Progress

- 2026-12-09. Branch `task/admin-suite-ops-api`, based on integration `43ce2fb`. Work stays in this worktree.
- Catalog and crawl routes are on `AdminApi`. Approval executors are `catalog_bulk_change` and `board_enrollment`.
- API role grants for migration 032 are in `ops/api-catalog-grants.sql`. Migration 032 was not edited.
- 2026-12-09 audit fix. Staff catalog views moved to `crawler/internal/store/migrations/033_admin_catalog_views.sql`. The ops file only grants, and API CI still applies it after migrate.
- The admin cookie is `__Host-n247_admin` with Path=`/`, Secure, HttpOnly, SameSite=Strict and no Domain. The Worker no longer rewrites `Set-Cookie`. The rewrite lived in `web/src/accounts.ts`, not `web/src/http.ts`. `admin-dashboard.spec.ts` does not name the admin cookie, so that file is unchanged.
- Board enrollment is crawler-side. The executor sets `staged_sources.status` to `enrolled`. It does not insert `companies` or `boards`. `EnsureBoard` stays in the crawler.
- Not merged to main, not deployed, Mudit's server not contacted.
- 2026-12-09 audit-fix CI on `8a163aa`: API [48285762367](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48285762367), ops [48285762502](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48285762502), crawler [48285762312](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48285762312), web [48285762324](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48285762324). All green.

## What changed

`AdminCatalog` serves the AS-8 catalog and crawl routes over the 032 tables. Staff reads go through three security-barrier views owned by the crawler login: `jobs.catalog_admin_jobs`, `jobs.catalog_admin_sources` and `jobs.catalog_admin_boards`. Migration 033 creates those views. `ops/api-catalog-grants.sql` only grants `SELECT` on them. The public site still reads `jobs.published_jobs`, so a hide, an apply-link override and a board quarantine show up on the next public read.

Writes use the existing admin guard, the `X-Naukri247-Admin: 1` header, a reason of 10–500 characters, and the AS-2 permissions. Catalog and crawl writes do not require step-up. Pause (`PUT /api/admin/controls/crawl_scheduled`) still does. While that control is paused, a new `retry_board` is `409 conflict`. `graceful_stop` can still be queued.

Apply-link override accepts only `https` URLs, length 12–2000, on the employer domain or the same board's ATS host. Both the replacement and the evidence URL are checked. The stored `source_apply_url` is the job's current apply URL and `needs_review` is cleared. A later crawl can set `needs_review` again. Migration 032 and the crawler crawl code are unchanged. Migration 033 only adds the staff views.

Report resolution is `hidden`, `override_applied`, `duplicate_hidden` or `dismissed`. `job_reports` has no resolution column, so the resolution is stored on the audit event. `hidden` and `duplicate_hidden` also hide the job. `override_applied` requires an override row. The response does not include `account_id`.

Bulk actions are `hide`, `restore`, `quarantine` and `release`, at most 500 targets. The request only creates a `catalog_bulk_change` approval. `CatalogBulkExecutor` applies that stored payload after the owner approves it.

Staged submit creates a `board_enrollment` approval. `BoardEnrollmentExecutor` updates that staged row to `enrolled` only when every payload field still matches and the status is `submitted`. Reject sets `rejected` while the row is still `submitted`. Enrollment is crawler-side:

- `BoardCrawlBlock` skips an identity while a staged row for it is not `enrolled`.
- Once the status is `enrolled`, that skip stops.
- The board row is still created by the crawler's `EnsureBoard` when a crawl reaches that identity.
- This API has no `INSERT` on `jobs.companies` or `jobs.boards`, so it does not create the board itself.

Retry limits are checked when the request is written. A counted retry is `queued`, `claimed`, `done`, or `failed` with a detail other than `retry_limit`, `queue_limit` or `not_eligible`, on the board's Asia/Kolkata day. Queued rows count, so a fourth request is not stored. More than 10 queued requests is `429 rate_limited`. A retry names one enabled, unquarantined board that is not a staged source still waiting to be enrolled. `last_ok_at` is not required; the crawler's retry claim does not require it either.

Identity inserts (`staged_sources`, `crawl_control_requests`) use `OVERRIDING SYSTEM VALUE` and `max(id)+1` under a transaction advisory lock. The API role is not granted sequence use.

## API role

`ops/api-role.sql` includes `ops/api-catalog-grants.sql`. The include does nothing until migrations 032 and 033 and `naukri247_api` exist and the current user can act as the table owner. API CI runs the grants file as `naukri247_crawler` after migrate. Grants:

| Relation | Grants |
|---|---|
| `job_moderation`, `apply_link_overrides`, `board_quarantine`, `staged_sources` | `SELECT`, `INSERT`, `UPDATE`, `DELETE` |
| `crawl_control_requests` | `SELECT`, `INSERT`, `UPDATE` (no `DELETE`) |
| `crawl_runs`, `crawl_run_boards`, `catalog_leases` | `SELECT` |
| `catalog_admin_jobs`, `catalog_admin_sources`, `catalog_admin_boards` | `SELECT` |

No table-wide `SELECT` on `jobs.jobs`. No sequence privileges.

## How to run

Tests run in GitHub Actions (`api-task.yml`, `ops.yml`, and `crawler-task.yml` when the integration merge changes crawler files). This machine does not run the suite.

## What I ran

Git commands in this worktree only. No local database, no Maven suite, no deploy, no SSH to Mudit's server.

The admin session cookie is `__Host-n247_admin`. `AdminApi` sets Path=`/`, Secure, HttpOnly and SameSite=Strict, and does not set Domain. `AdminGuard` reads only that name. `forwardAccount` copies `Set-Cookie` unchanged.

## CI

`8a163aa` on `task/admin-suite-ops-api`:

| Suite | Run | Result |
|---|---|---|
| API | [48285762367](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48285762367) | green |
| Ops | [48285762502](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48285762502) | green |
| Crawler | [48285762312](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48285762312) | green |
| Web | [48285762324](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48285762324) | green |

The same commit on `task/admin-suite-wave1-integration` finished ops [48285776807](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48285776807) and crawler [48285776797](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48285776797). Its API and web runs were cancelled when the catalog screen merge `c5f437c` landed. That tip's API [48286090520](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48286090520) and web [48286090613](https://github.com/yashkumarvaibhav/naukri247/actions/runs/48286090613) are green. Migration 032 is unchanged.

## Open points

- A newly enrolled source becomes a board only when a crawl reaches that identity and calls `EnsureBoard`. Approving enrollment does not add the company to the seed roster.
- `job_reports` still has no resolution column. The resolution lives on `admin_audit_events.summary`.
- The facts-view performance fix was not on the integration branch yet. This branch does not edit migration 032.
