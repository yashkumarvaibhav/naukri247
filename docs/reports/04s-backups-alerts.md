# 04s — nightly encrypted backups, restore drill and down alerts

2026-11-05. Branch `task/04s-backups-alerts` from `main` `1e0caea` (separate worktree). Implementor: Claude (D-049).
SPEC §13a BK-1…BK-5; checklist `../audit-checklists/04s-backups-alerts.md`.

## Progress

- [x] Backup, restore drill, heartbeat scripts + shared lib (`ops/bin/`)
- [x] systemd service/timer units (`ops/systemd/`), names-only config examples (`ops/examples/`)
- [x] CI workflow `ops.yml` (paths `ops/**`, `docs/BACKUP.md`, itself): shellcheck, retention, heartbeat, round trip, unit verify
- [x] `docs/BACKUP.md` runbook, TRACEABILITY BK-1…BK-5, one-line pointer in `docs/RELEASE.md` §2
- [ ] Not done (by design): install on the VM, R2 bucket, ntfy topic, Healthchecks checks, age key — owner steps after audit

## What changed

| File | Purpose |
|---|---|
| `ops/bin/naukri247-backup` | `pg_dump --schema=app --no-owner --no-privileges` as `naukri247_api` (PG ≥ 18 client enforced) → awk row counter → gzip → `age -R recipients` → encrypted file in a private temp dir → `rclone copyto` → size check → manifest (UTC time, release SHA from keyed loopback health, bytes, sha256, pg_dump version, per-table counts from the dump stream) → prune. `--prune-only` mode. Failure trap: removes partial upload + temp dir, ntfy (high) naming the step, Healthchecks `/fail`; success pings `/start` + success. |
| `ops/bin/naukri247-restore-drill` | `--identity FILE|-` (stdin kept in memory, handed to age via a pipe), `--backup latest|ID`. Downloads manifest + data, checks size and sha256 **before** creating any database, verifies admin CREATEDB, creates `naukri247_drill_<time>_<pid>`, decrypt→gunzip→`psql --single-transaction`, compares `count(*) FROM ONLY` per app table with the manifest, checks no `jobs` schema, drops the DB on pass and fail, prints `RESTORE DRILL PASS/FAIL`. |
| `ops/bin/naukri247-heartbeat` | Keyed health on loopback + tunnel (exact body `{"sha":<40-hex>,"databaseReachable":true}`), site `/` 200. Per-check state; ntfy after 2 consecutive failures, once; one recovery; undelivered alert/recovery retried next run; Healthchecks ping each run. No redirects followed; key only via `--config health.curl` to the two API URLs. |
| `ops/bin/naukri247-ops-lib.sh` | Safe `KEY=value` reader (no `source`/eval), secret-URL curl via `--config -` on stdin, ntfy/Healthchecks helpers, PG version gate, retention rule. |
| `ops/systemd/naukri247-{backup,heartbeat}.{service,timer}` | `DynamicUser`, `LoadCredential=` for the root-0600 files, hardening like the API unit, memory caps; backup 02:30 Asia/Kolkata (+≤10 min jitter, Persistent), heartbeat every 5 min. |
| `ops/examples/{backup.env,alerts.env,rclone.conf}.example` | Names and non-secret defaults only. |
| `ops/tests/*` | CI-only: `fake_endpoints.py` (fake API/site/ntfy+Healthchecks), `common.sh` (argv-logging shims, secret scans), `synthetic-app-rows.sql`, `retention_expected.py` (independent Python model), three test scripts. |
| `.github/workflows/ops.yml` | The proof (below). |
| `docs/BACKUP.md` | Install (PGDG client 18), config files, R2 switch, key custody, monthly drill, alerts, secret locations. |

Key design choices: plaintext exists only in pipes; the DB password reaches libpq through a 0600 passfile inside the
private temp dir (not env, not argv); non-loopback DBs must use `sslmode=verify-full` (`sslrootcert=system`); row
counts come from the dump's own COPY blocks, so they are consistent with the dump snapshot; retention counts existing
backups (newest overall + newest per local day for 14 days + newest per IST Sunday for 8) so failed runs never erode
good backups; a manifest is uploaded only after the data object, and a data object without a manifest is never a
restore candidate.

## How it was run (nothing on the laptop)

Only `git`, `gh run list/view/watch` and file edits ran locally. All execution was in GitHub Actions (`ops.yml`,
`ubuntu-24.04`, `postgres:18` service; installed PGDG `postgresql-client-18` 18.6, age, rclone 1.60.1, jq,
shellcheck 0.9.0, mawk):

1. `shellcheck -x -S warning` on all scripts.
2. `test-retention.sh`: 70 nightly + 4 same-day extras + interrupted/orphan objects + a foreign file → 152 objects →
   43 remain, identical to the model (21 manifests incl. 8 IST-Sunday backups); second prune no-op; `1/0` keeps the
   newest only; `KEEP_DAILY=0` refused.
3. `test-heartbeat.sh`: 23 runs — healthy quiet + Healthchecks ping; tunnel 502 quiet once, alert on 2nd, no spam;
   site no-response alert alone; one combined recovery; 503 alert and recovery each retried while ntfy returned 500;
   bad body and wrong key (403) alert; key reached both APIs and never the site; no key/topic/HC id in argv or output.
4. Roles via `ops/ci-azure-roles.sql`, `ops/jobs-isolation.sql` (crawler), `ops/api-role.sql` (non-superuser admin);
   V001–V003 applied with psql as `naukri247_api`; synthetic rows (25 users, 10 profiles incl. a ~200 KB jsonb line,
   40 sessions, 7 log rows, 3 recovery codes; newlines/tabs/backslashes/quotes/non-ASCII).
5. `test-backup-roundtrip.sh`: backup → one age object + manifest, no plaintext or temp files on disk, manifest
   sha256/size/release SHA/PG 18 and 15 table counts equal the DB; decrypted (piped) dump has `app.users` and no
   `jobs.` references; Healthchecks start+success, no ntfy. Drill PASS ("15 tables, 85 rows match"), by stdin and by
   file+id; wrong identity FAIL; flipped byte FAIL on sha256 before any DB; manifest count +1 FAIL; scratch DBs
   always gone. Wrong DB password → exit ≠ 0, ntfy `naukri247 backup FAILED` naming step `dump`, `/fail` ping, no
   partial objects. Second same-day backup replaces the first; drill on it PASS. Every tool's argv and all logs free
   of the API/admin/bad passwords, gateway key, ntfy topic, HC id and `AGE-SECRET-KEY`.
6. `systemd-analyze verify` on the four units (ExecStart swapped for `/bin/true`) and `systemd-analyze calendar`
   (`02:30 Asia/Kolkata` → next 21:00 UTC; `*:0/5`).

Run evidence: `ops` run 42001914091 on `40b5d0e` green (earlier runs on `0190093`/`9ac481e` failed on shellcheck
warnings and a missing jobs-isolation step; fixed). Final-SHA links are in the hand-back message.

## Open issues / not verified

- **Nothing installed or exercised live**: no VM, Azure, Cloudflare, ntfy or Healthchecks contact. TLS
  `verify-full` + `sslrootcert=system` against Azure is documented, not tested in CI (CI uses loopback `disable`).
- The interim `naukri247-local` remote is on the VM itself — not off-site until R2 is configured (owner approval).
- `LoadCredential=` makes every listed `/etc/naukri247` file mandatory; a missing file stops the unit (journal shows it,
  no ntfy because the script never started). Healthchecks catches that case once configured.
- Resumes (BK-2 second half) are not in scope: no resume storage exists yet. BK-3 (jobs data) remains todo.
- Weekly copies depend on the Sunday (IST) run succeeding; a failed Sunday leaves that week without a weekly copy.
- Restore drill row counts compare tables only (sequences/functions are restored but not individually checked).
- Crawler, API and web code untouched; `api.yml`/`web.yml`/`crawler.yml` still run on every push as before.
