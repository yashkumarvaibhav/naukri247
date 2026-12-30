# Backups, restore drill and down alerts — runbook

Prepared 2026-11-05 for SPEC §13a BK-1…BK-5 (task 04s). **Operator runbook, not install approval.** The code is
proven only in GitHub Actions (`.github/workflows/ops.yml`). Nothing here has been installed on the VM, and no bucket,
ntfy topic, Healthchecks check or key exists yet. The owner/orchestrator does these steps after audit and approval.

| Tool | What it does | Schedule |
|---|---|---|
| `ops/bin/naukri247-backup` | `pg_dump` of schema **app only**, as the API login → gzip → **age** (public recipient) → rclone upload → manifest → prune 14 daily + 8 weekly. ntfy on failure; optional Healthchecks start/success/fail. | `naukri247-backup.timer`, 02:30 IST nightly (≤10 min jitter, catches up after downtime) |
| `ops/bin/naukri247-restore-drill` | Fetch latest (or named) backup, check size + sha256, decrypt with a key given **at run time**, restore into a scratch database, compare row counts with the manifest, drop it, print `RESTORE DRILL PASS/FAIL`. | By hand, monthly (BK-4) |
| `ops/bin/naukri247-heartbeat` | Keyed health on loopback and through `https://api.naukri247.tech`, plus `https://naukri247.tech/`. ntfy after **2** failures in a row, once; one recovery message. Optional Healthchecks ping each run. | `naukri247-heartbeat.timer`, every 5 min |

BK-1 (Azure automatic backups, 7-day point-in-time restore) stays on and is the first line of recovery.
BK-3 (public `jobs` data from Mudit's server) is **not** part of this task.

## How the backup is protected

- **Only `app`.** `pg_dump --schema=app --no-owner --no-privileges`, connected as `naukri247_api` (which owns `app`
  and cannot read `jobs`). CI proves the decrypted dump has no `jobs` objects.
- **Jobs activity rows stay out.** Every dump passes `--exclude-table-data` for
  `app.usage_activity_days`, `app.usage_observed_days`, `app.usage_collection_beats`,
  `app.usage_intake_gaps` and `app.usage_recording_generation`. The flags are not conditional on a
  prior existence check, so a migration that creates one of those tables before the dump snapshot
  still omits its rows. `CREATE TABLE` remains, so a restore has the tables and the excluded ones
  are empty. `app.usage_activity_consent`, `app.usage_collection_start` and
  `app.usage_intake_canary` are included. The canary marker is the synthetic witness account, not
  its activity. A dump
  taken before those tables exist still restores. The manifest counts an excluded table as 0
  because the row counter also records each `CREATE TABLE`.
- **Point-in-time recovery is not this dump.** Azure PITR restores consent, activity and the
  recording generation together, so a withdrawn opt-in can match again. Keep
  `NAUKRI247_USAGE_ACTIVITY_COLLECTION` unset or false during the recovery and do not set
  `NAUKRI247_USAGE_ACTIVITY_ROUTE` yet. The check before reactivation is: if this was PITR, bump
  the generation so every restored choice must opt in again
  (`UPDATE app.usage_recording_generation SET generation = generation + 1 WHERE id`) or confirm each
  account has opted in again, and confirm the route is the public origin. Only after that check
  may a later approval turn collection on. A nightly logical restore does not need that bump: the
  generation rows were omitted, the application mints a newer generation, and the restored consent
  does not match.
- **Plaintext never on disk.** pg_dump → row counter → gzip → age run as one pipe; only the encrypted file is
  written (private temp dir, removed on exit). The restore drill decrypts in a pipe straight into `psql`.
- **Encryption.** age to the public recipient(s) in `/etc/naukri247/backup-recipients.txt`. The matching private
  key is **never on the VM**: the owner keeps it offline (password manager + an offline copy). Losing it means
  every backup is unreadable — store two copies.
- **No secrets in argv or logs.** The DB password reaches libpq through a 0600 passfile in the private temp dir;
  the ntfy and Healthchecks URLs reach curl through `--config -` on stdin; the gateway header through
  `--config /etc/naukri247/health.curl`. CI wraps every tool (pg_dump, psql, age, rclone, gzip, awk, curl) to log
  its full argv and fails if any secret value appears there or in the output.
- **TLS.** A non-loopback database must use `sslmode=verify-full` (taken from the JDBC URL in `api.env`);
  `sslrootcert=system` uses the OS CA store (libpq ≥ 16). The script refuses anything weaker.
- **Manifest** `naukri247-app-<UTC id>.manifest.json`: UTC time, release SHA (from keyed loopback health, `null` if
  unavailable), size, sha256 of the encrypted file, pg_dump version, and per-table row counts taken from the
  dump stream itself (so they match the dump's snapshot exactly). Uploaded after the data object; a data object
  without a manifest is never treated as a backup and a failed run deletes its partial upload.
- **Connections.** One extra connection as `naukri247_api` (pool 4 + backup 1 ≤ role limit 6).

## Retention (14 daily + 8 weekly)

After each successful upload the remote is pruned. Kept: the **newest backup overall**; the newest backup of each
of the **14 most recent local days** (Asia/Kolkata) that have one; the newest of each of the **8 most recent
Sundays** (IST) that have one. Everything else is deleted (manifest first, then data). Counting is by backups that
exist, not by calendar, so a month of failed runs never deletes the last good backups. Data objects without a
manifest are removed when older than two days; manifests without data are left for inspection. A second run on
the same day replaces the earlier one. `naukri247-backup --prune-only` applies the rule without dumping.
At about 0.1–1 MB per encrypted nightly dump today, 22 objects stay far inside R2's free 10 GB.

## Install on the VM (after approval)

Run on the VM only. Ubuntu 24.04 ships psql 16; the server is **PostgreSQL 18**, so install the **PGDG
`postgresql-client-18`** (the scripts refuse a client older than 18 and default to `/usr/lib/postgresql/18/bin`):

```sh
sudo apt-get install -y postgresql-common
sudo /usr/share/postgresql-common/pgdg/apt.postgresql.org.sh   # adds apt.postgresql.org (PGDG) for noble
sudo apt-get install -y postgresql-client-18 age rclone jq curl
/usr/lib/postgresql/18/bin/pg_dump --version                    # expect 18.x
```

Copy the audited `ops/` folder to `/opt/naukri247/ops/` (as for the API in `docs/RELEASE.md` §3). Then create the
config files with a protected editor, all **root 0600** in `/etc/naukri247/` (the folder is 0700):

| File | Content | Template |
|---|---|---|
| `api.env` | existing; the backup reads only `NAUKRI247_DATABASE_URL/_USER/_PASSWORD` | `api/.env.example` |
| `backup.env` | remote, retention, optional Healthchecks URL, PG bindir | `ops/examples/backup.env.example` |
| `backup-recipients.txt` | the age **public** key(s) `age1…` (the script refuses a private key) | — |
| `rclone.conf` | `[naukri247-local] type = local` now; R2 later | `ops/examples/rclone.conf.example` |
| `alerts.env` | `NAUKRI247_NTFY_URL=https://ntfy.sh/<private topic>`, optional heartbeat Healthchecks URL | `ops/examples/alerts.env.example` |
| `health.curl` | existing; only the `X-Naukri247-Gateway` header line | `docs/RELEASE.md` §5 |

Key pair — make it **on the owner's own machine, not the VM** (one-off, `age-keygen` from the age package):
`age-keygen -o naukri247-backup-identity.txt` prints the public key; put only that `age1…` line in
`backup-recipients.txt`. Store the identity file in the password manager plus one offline copy, then delete it.

ntfy: pick a long random topic (≥ 24 random characters; anyone who knows it can read/post), subscribe in the ntfy
phone app, and put the full URL in `alerts.env` only. Healthchecks (optional, free): two checks — *naukri247 backup*
(period 1 day, grace 2 h) and *naukri247 heartbeat* (period 5 min, grace 10 min) — with ntfy/email integrations.

```sh
sudo install -m 644 /opt/naukri247/ops/systemd/naukri247-{backup,heartbeat}.{service,timer} /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl start naukri247-backup.service && sudo journalctl -u naukri247-backup -n 20 --no-pager
sudo ls -l /var/lib/naukri247-backup/archive/      # one .sql.gz.age + one .manifest.json
sudo systemctl start naukri247-heartbeat.service && sudo journalctl -u naukri247-heartbeat -n 5 --no-pager
sudo systemctl enable --now naukri247-backup.timer naukri247-heartbeat.timer
systemctl list-timers 'naukri247-*'
```

Expected: backup log ends `backup complete: naukri247-app-…`; heartbeat logs `ok:` for `api-loopback`, `api-tunnel`,
`site`. Then run the restore drill once (below) before relying on it.

The units use `DynamicUser=yes`, receive the root-only files read-only through `LoadCredential=` (no access to
`/etc/naukri247` itself), and are hardened like the API unit (`ProtectSystem=strict`, no capabilities,
`NoNewPrivileges`, `PrivateTmp`, memory caps 256 MiB backup / 64 MiB heartbeat, idle I/O for the backup). The
interim local remote is `/var/lib/naukri247-backup/archive` (state directory). **It is on the same VM — not
off-site**; Azure BK-1 remains the real disaster copy until R2 is configured.

## Switch to Cloudflare R2 later (config only)

1. Owner (separate approval): create a **private** R2 bucket `naukri247-backups` and an R2 API token with
   *Object Read & Write* on that bucket only. Optionally add an R2 lifecycle rule deleting objects after 70 days as a
   backstop (the script's pruning is the main rule).
2. Add the `[naukri247-r2]` section from `ops/examples/rclone.conf.example` to `/etc/naukri247/rclone.conf` with the
   keys typed privately; set `NAUKRI247_BACKUP_REMOTE=naukri247-r2:naukri247-backups/app` in `backup.env`.
3. `sudo systemctl start naukri247-backup.service`, check the journal, then run a restore drill against R2.
   Optionally copy the latest local backup first: `sudo env RCLONE_CONFIG=/etc/naukri247/rclone.conf rclone copy
   /var/lib/naukri247-backup/archive naukri247-r2:naukri247-backups/app`.

Keep `no_head = true` in `[naukri247-r2]` (see the example). With rclone 1.60 from Ubuntu 24.04,
its post-upload HEAD includes `?versionId`; R2 returns 501, so a successful upload can look failed
until a retry. This setting skips that HEAD. Uploads still send Content-MD5, and the backup script
re-checks the uploaded encrypted file's remote size before writing its manifest.

No code change is needed. Backups are never copied to Mudit's server or the laptop (BK-2).

## Monthly restore drill (BK-4)

Run on the VM as root (it reads `backup.env` and `rclone.conf`). Admin credentials (`naukri247admin`, CREATEDB) are
supplied **at run time** through a temporary passfile in RAM, and the age identity is pasted on stdin:

```sh
sudo -i
umask 077
# Temporary admin passfile in RAM (type the admin password with an editor, never on the command line).
install -m 600 /dev/null /dev/shm/n247-admin.pgpass && nano /dev/shm/n247-admin.pgpass   # *:*:*:naukri247admin:PASSWORD
export PGPASSFILE=/dev/shm/n247-admin.pgpass PGHOST=naukri247-db2.postgres.database.azure.com PGPORT=5432 \
  PGDATABASE=naukri247 PGUSER=naukri247admin PGSSLMODE=verify-full PGSSLROOTCERT=system
/opt/naukri247/ops/bin/naukri247-restore-drill --identity -      # paste the AGE-SECRET-KEY line, then Ctrl-D
shred -u /dev/shm/n247-admin.pgpass; exit
```

(An existing `PGSERVICE=naukri247-admin` setup from `docs/RELEASE.md` §3 works the same way.) Expected last line:
`RESTORE DRILL PASS: backup <id> (created …, release <sha>): N tables, M rows match the manifest; sha256 verified;
scratch database dropped`. `--backup YYYYMMDDTHHMMSSZ` picks a specific backup. The scratch database is
`naukri247_drill_<time>_<pid>`, restored without owners/privileges, and dropped on pass **and** fail; if the drop
fails the script says so — drop it by hand. A sha256 mismatch stops before any database is created. Record the date
and PASS line (no data) in the ops log. The same backup + `psql` restore is the path for moving to Oracle or any new
PostgreSQL 18 (restore, then recreate roles/grants with `ops/api-role.sql`).

### Restoring the jobs catalogue

The nightly app-only drill skips this step. For a jobs restore, pause crawls,
apply migrations through 050 before the first board write, and let the load
commit before refreshing planner statistics on the restored jobs, sources and
ready matching tables. A concurrent sample can see occupied pages but zero
committed jobs. Run `naukri247 check-matching` with the updated crawler.
If incomplete or different, review the counts, run `naukri247 check-matching --apply`
and recheck for zero differences and `complete=true` before enabling ready reads.
See the [restore measurements](reports/matching-lookup.md).

## Alerts

| Event | Message | Where |
|---|---|---|
| Backup fails (any step, exit ≠ 0) | `naukri247 backup FAILED` with step and exit code | ntfy (high) + Healthchecks `/fail` |
| Backup never runs (VM down, timer broken) | Healthchecks "down" after the grace period | Healthchecks (optional) |
| A check fails twice in a row | `naukri247 DOWN` listing each failing check and reason | ntfy (urgent), once per outage |
| It passes again | `naukri247 recovered` with the approximate downtime | ntfy, once |
| Heartbeat stops (VM down) | Healthchecks "down" | Healthchecks (optional) |

A failed ntfy push is retried on the next 5-minute run, so alerts and recoveries are not lost. Heartbeat state is
in `/var/lib/naukri247-heartbeat/state.tsv`; deleting it resets the counters. The gateway key goes only to the two
API URLs; redirects are never followed. If the heartbeat itself alerts often, check
`journalctl -u naukri247-heartbeat` before changing the threshold (`NAUKRI247_HEARTBEAT_FAILS_BEFORE_ALERT`).

## Secret custody (names and locations only)

- DB password, gateway key: `/etc/naukri247/api.env`, `/etc/naukri247/health.curl` (existing, root 0600).
- ntfy topic URL, Healthchecks URLs: `/etc/naukri247/alerts.env`, `/etc/naukri247/backup.env` (root 0600).
- R2 keys (later): `/etc/naukri247/rclone.conf` (root 0600).
- age **private** key: owner's password manager + one offline copy only. Never on the VM, laptop repo, chat or git.
- Restore-drill admin password: in a RAM passfile during the drill only, shredded afterwards.
- CI uses only ephemeral values and a throwaway age key generated in each run.
