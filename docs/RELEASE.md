# Account + manual profile pilot release

Prepared 2026-11-05 for RL-1–RL-8, D-047/D-048; updated for audit follow-ups 04r-a and 04r-b (owner-only gate). **This is an operator runbook, not deployment approval.**
04r changes code and documentation only. The owner and orchestrator perform these steps after independent
audit and explicit approval to create resources, merge and deploy. Q-02's proposed VM still needs that approval.
Sign-up is open; real personal data will be stored in Azure East Asia (Hong Kong) during this pilot (Q-01).
D-061 (2026-11-06): no India move before launch; re-check the privacy/DPDP cross-border requirements at the launch gate. No legal-compliance
claim is made here. Résumé import, in-app deletion, R2 backups and search/matching are later slices.

## 1. Freeze and obtain one candidate (no provider changes)

Record the audited full 40-character SHA, its three green Actions URLs (api/web/crawler), jar SHA256, empty catalog
input SHA256, and previous Worker version ID in the release record. Use the **same SHA** for API and Worker.
Do not rebuild on the laptop. The ordinary push workflows need no provider credentials and never deploy.
Artifacts expire after 7 days: if expired, rerun the same SHA in Actions; do not silently rebuild another commit.

On the laptop, download only (light git/gh/file operations):

```sh
export NAUKRI247_RELEASE_SHA=REPLACE_WITH_AUDITED_40_CHARACTER_SHA
# Choose successful runs whose headSha exactly equals this value.
gh run list --commit "$NAUKRI247_RELEASE_SHA" --json databaseId,name,headSha,conclusion,url
# Replace these numeric run IDs from that output.
gh run download API_RUN_ID -n "naukri247-api-release-$NAUKRI247_RELEASE_SHA" -D /tmp/naukri247-release/api
(cd /tmp/naukri247-release/api && sha256sum --check naukri247-api-0.1.0.jar.sha256)
cat /tmp/naukri247-release/api/release-sha.txt
```

Expected: checksum OK; release-sha.txt equals the audited SHA. The manual `release-worker.yml` workflow (§6)
selects and downloads the exact Worker artifact in Actions; do not install npm tooling on the laptop. It restores `data/` and
`.cloudflare/output/v0/` relative to `web/` (include hidden files). `data/release-candidate.json` records its
SHA and every output-file hash. Production Actions prepares and verifies the exact empty catalog input
using `npm run prepare:empty`. The candidate includes that input and its metadata for the release guard.
Connected browsers use synthetic jobs/accounts with fake loopback providers in both dev and production builds.
Brand fonts are bundled from pinned Fontsource packages and served on Cloudflare; ordinary page views make no
Google Fonts requests. `/fonts/licenses.txt` preserves the SIL Open Font License notices.

## 2. Azure free-tier host and database network

In the Azure portal, review the existing subscription/free allowance, then Create virtual machine: name
`naukri247-api`, **East Asia**, Ubuntu 24.04 LTS Arm64, **B2pts v2 (1 GB)**, SSH public-key administration.
Select no HTTP/HTTPS inbound rules; restrict SSH to the owner's administrative IP (or the existing approved
management path). Verify the portal's free eligibility and total VM/disk/network cost before Create. If that
size/region has no free capacity, stop for the owner's decision; do not substitute a paid size or region.
Use the equivalent Ubuntu x86_64 image only with an approved free x86 host. The jar/unit are architecture-neutral.

Keep the VM's outbound IP stable using the selected free-eligible networking configuration, and record it.
Database → Networking: add a named firewall rule for **only that IP**; retain the existing crawler rule. Do not
enable unrestricted Azure-service/public access. Verify `require_secure_transport=on` in server parameters.
Keep the existing database and crawler role. Confirm [automatic backup retention](https://learn.microsoft.com/en-au/azure/postgresql/backup-restore/concepts-backup-restore) is **7 days** and restore-point
availability before admitting users. Azure's built-in point-in-time restore is the pilot backup; BK-2 encrypted
R2 dumps and restore drills are built (04s, `docs/BACKUP.md`) but not yet installed. Do not copy any `app` data to the laptop or Mudit's server.

On the new VM, run the following host setup there, never on the laptop:

```sh
sudo apt-get update
sudo apt-get install -y ca-certificates curl wget gpg postgresql-client
sudo install -d -m 755 /etc/apt/keyrings
wget -qO- https://packages.adoptium.net/artifactory/api/gpg/key/public | sudo gpg --dearmor -o /etc/apt/keyrings/adoptium.gpg
# Ubuntu 24.04's codename is noble; this repository supports both supported CPU architectures.
printf '%s\n' 'deb [signed-by=/etc/apt/keyrings/adoptium.gpg] https://packages.adoptium.net/artifactory/deb noble main' | sudo tee /etc/apt/sources.list.d/adoptium.list
sudo apt-get update
sudo apt-get install -y temurin-25-jre
java -version
# Confirm /usr/bin/java resolves to JRE 25 for the machine's arm64 or amd64 architecture.
sudo useradd --system --user-group --home-dir /nonexistent --shell /usr/sbin/nologin naukri247-api
sudo install -d -m 755 /opt/naukri247 /opt/naukri247/releases
sudo install -d -m 700 /etc/naukri247 /etc/cloudflared
```

Use [Adoptium's Linux package instructions](https://adoptium.net/installation/linux/) for repository/key setup,
and the [official cloudflared package repository](https://pkg.cloudflare.com/) for the matching architecture.
Install only the JRE and cloudflared required by this host. Apply OS security updates and enable time sync;
TOTP needs accurate time. Keep the NSG closed to 80/443/8788. No Docker, crawler or GPU workers on this host.

## 3. Provision the app-only login before starting the API

Transfer the audited `ops/` templates and jar artifact to the VM; no Git credentials are needed there. Use a
protected administrator `PGSERVICE` configuration on the VM (TLS, password in a root-only `.pgpass`, not a URL
in shell history). Connect to the **existing job database**. Check that `app` and the `naukri247_api` role do not
already exist; this first-release template deliberately refuses to overwrite them. If they do, stop and inspect
ownership/migration history rather than dropping anything or using Flyway repair.

As root, use a protected editor to create `/etc/naukri247/api-role-input.sql` (0600). It contains a psql
`\set api_password 'OPERATOR_GENERATED_PASSWORD'` followed by `\i /opt/naukri247/ops/api-role.sql`; replace the
placeholder privately. Do not paste its content into chat, logs or git. Run with command echoing disabled:

```sh
sudo -i
umask 077
PGSERVICE=naukri247-admin psql -X -v ON_ERROR_STOP=1 -f /etc/naukri247/api-role-input.sql
rm /etc/naukri247/api-role-input.sql
exit
```

Run `ops/api-role.sql` as **naukri247admin**, the database-owning non-superuser admin with CREATEROLE/CREATEDB.
The script never assumes it owns `jobs` (owned by `naukri247_crawler`) and never issues jobs REVOKEs. It checks
schema, relation, sequence and function privileges of the new API login and aborts its entire transaction if
isolation is unsafe. The real database already has CONNECT revoked from PUBLIC; the script grants API CONNECT
explicitly. PUBLIC loses database CREATE/TEMP and `public` schema privileges, as before; crawler-owned grants
and objects remain untouched.

PostgreSQL 16+ gives the creator an implicit **ADMIN TRUE / SET FALSE / INHERIT FALSE** membership in a new role.
The script adds only temporary SET access (never INHERIT), which CREATE SCHEMA AUTHORIZATION needs. It uses
SET ROLE briefly to revoke PUBLIC on its new `app` schema, resets, and revokes that explicit SET grant before
commit. The bootstrap-created ADMIN-only membership remains: a non-superuser cannot revoke it. That is ordinary
admin role-management authority, not standing app-object access. See [PostgreSQL role attributes](https://www.postgresql.org/docs/18/role-attributes.html).
CI proves the final admin cannot SET ROLE/inherit app access and is neither superuser nor jobs owner.

If isolation fails, do **not** give the admin ownership/membership in the crawler role. Stop and review the
existing grants. A separately authenticated crawler owner may run the optional remediation snippet, using a
protected psql service on the approved management host:

```sh
PGSERVICE=naukri247-crawler psql -X -v ON_ERROR_STOP=1 -f /opt/naukri247/ops/jobs-isolation.sql
```

This owner-only file revokes PUBLIC schema/table/sequence/function access and relevant defaults. Run it only
after reviewing clients relying on those grants, then retry the admin template. Never run it through the API
login. No such live changes were made in 04r-a.

The API login owns `app`, has no database CREATE/TEMP, superuser, role creation, replication, RLS bypass or
inherited roles, and cannot touch `jobs`. Pool maximum **4**, minimum idle **1**, role connection limit **6**.
Actions mirrors Azure with a separate non-superuser admin/database owner, crawler-owned jobs table and PUBLIC
CONNECT revoked. The image superuser only builds the fixture. Provisioning, unsafe-grant refusal tests and
admin membership proof run as that admin; crawler SELECT/INSERT/UPDATE/DELETE still work afterwards; migrations
V001–V003 and account/profile tests run as the API login.

**Pre-live migration correction:** V001 now checks `to_regnamespace('app')` before CREATE SCHEMA, because even
`CREATE SCHEMA IF NOT EXISTS` needs database CREATE. This changes V001's checksum from 04b. No production app
migration has been applied in this task. Use a fresh app schema for the first release. An environment with an
older applied V001 requires separate reviewed migration-history handling; never run `repair` blindly.
V002/V003 are unchanged. CI runs all three as the limited API login and proves account/profile writes plus
denied `jobs` SELECT/INSERT/DDL and denied database/public DDL.

## 4. Configure Google Cloud and Resend, then the API env file

Google Cloud Console → Google Auth Platform: create/select the approved project, Branding (app name
`naukri247`, support/contact addresses, home `https://naukri247.tech`, privacy `https://naukri247.tech/privacy`),
Audience **External**, Data Access only `openid`, `email`, `profile`. Create a **Web application** OAuth client;
authorized redirect URI must be exactly `https://naukri247.tech/api/auth/google/callback`. Do not use the tunnel,
www, workers.dev or localhost as production callbacks. Set production publishing status as required for an
open pilot (a test-user list would contradict open Google sign-up). Follow Google's current consent/verification
requirements; if not ready, stop release rather than shipping a broken Google option. Copy the client ID/secret
directly to the protected API env file. Google-only users still finish username onboarding. See [Google's OIDC contract](https://developers.google.com/identity/openid-connect/openid-connect) for exact redirect matching.

Resend dashboard: verify `naukri247.tech`, inspect existing DNS first, add only Resend's supplied SPF/DKIM records,
retain a single coherent SPF policy and existing MX, and set/review DMARC. Do not replace working Email Routing
records. Create a [sending-only API key restricted to this domain](https://github.com/resend/resend-openapi/blob/main/resend.yaml); use `no-reply@naukri247.tech` as from-address.
Configure/verify Cloudflare Email Routing for `privacy@naukri247.tech` to the owner's inbox; confirm delivery
before launch so deletion requests have a working destination. Keep the free plan; check current quota in the
provider dashboard. Any real email/Google smoke test happens only in the later approved rollout.

Create `/etc/naukri247/api.env` with a protected editor, root-owned **0600**, outside every checkout/artifact.
Use `api/.env.example` as the names-only checklist. Set `SPRING_PROFILES_ACTIVE=production`,
public origin `https://naukri247.tech`, database user `naukri247_api` and JDBC URL
`jdbc:postgresql://DB_HOST:5432/DB_NAME?sslmode=verify-full`. Use Azure's canonical PostgreSQL FQDN for DB_HOST, never an IP or tunnel alias. The production profile fixes
`sslfactory=org.postgresql.ssl.DefaultJavaSSLFactory`, so pgjdbc uses the maintained **JRE trust store** and checks
the server hostname. Do not add a custom SSL factory/hostname verifier to the URL; production rejects those
overrides and all modes except verify-full. Update Temurin's CA store through its supported package updates if
Azure's certificate chain changes; never fall back to require or a nonvalidating factory. See [pgjdbc SSL](https://jdbc.postgresql.org/documentation/ssl/).
Fill the private database password, >=32-character random
stable auth pepper, independent base64 32-byte TOTP key, >=32-character random gateway key, Google client ID/secret,
Resend key and from-address. Keep Google's four optional endpoint variables absent to use their official defaults
(or set their documented official HTTPS values); blank values are not defaults. No fake providers in production.

Do not rotate the pepper or TOTP encryption key during an ordinary release: existing CSRF/recovery hashes and
encrypted TOTP secrets depend on them. Save recoverable copies only in the owner's secure credential store.

## 4a. Live jobs (03b-lite, D-068): crawler migration 009 **before** the API release

The live jobs list needs the crawler's migration `009_published_jobs` on the database **before** the new API jar
starts. It adds the read-only view `jobs.published_jobs` (open India / India-remote tech jobs), three indexes on
`jobs.jobs`, and grants `naukri247_api` only `USAGE` on schema `jobs` and `SELECT` on that view. The API login still
cannot read any jobs table or write anything in `jobs`.

1. Wait until no crawl is running (the indexes are built with a short lock on `jobs.jobs`).
2. On Mudit's server, sync the crawler with 009 into `~/Crypto_Paper_2/naukri247/app/`, rebuild it with the
   `build` step of `scripts/mudit_run.sh`, then run its `migrate` step (it sources `env.sh`, uses
   `config/crawler.env` and runs `nice -n 19 bin/naukri247 migrate`). Expect `migrated schema jobs`.
   It runs as `naukri247_crawler` (the jobs owner); never run 009 as the admin or the API login.
3. Check as the API login (read-only):
   `SELECT has_schema_privilege('jobs','USAGE'), has_table_privilege('jobs.published_jobs','SELECT'),
   has_table_privilege('jobs.jobs','SELECT'), has_schema_privilege('jobs','CREATE');` → `t | t | f | f`, and
   `SELECT count(*) FROM jobs.published_jobs;` returns the open-job count. If the first two are `f`, the role did
   not exist when 009 ran: as the crawler login run
   `GRANT USAGE ON SCHEMA jobs TO naukri247_api; GRANT SELECT ON jobs.published_jobs TO naukri247_api;`.
4. Only then install the new API jar (section 5) and, after its health check, release the Worker.

If the jobs read fails and the session check succeeds, the Worker tries the private outage catalog.
Eligible saved rows show "updated X ago". An empty or unavailable catalog yields the calm unavailable view (WE-1). Rollback of the API or Worker does not need a database rollback: the view and indexes are
additive and the previous jar never reads them. `ops/api-role.sql` is the first-release template and still expects
no `jobs` grants at role creation; `ops/verify-api-role.sql` (CI) expects the 009 and 013 grants.

## 4b. Catalog freshness (02d): crawler migration 013 **before** the API that reads it

Migration `013_catalog_status` adds `jobs.crawl_runs.catalog_refreshed_at` and the one-column view
`jobs.catalog_status` (`refreshed_at` only). It grants `naukri247_api` `SELECT` on that view. The API still
cannot read `jobs.crawl_runs` or any board, company, or error column. `GET /api/stats` `updatedAt` is that
timestamp. Older rows stay null; do not backfill them.

1. Apply it the same way as 009: crawler login, `naukri247 migrate`, while no crawl is running.
2. If the role was missing when 013 ran, as the crawler login run
   `GRANT SELECT ON jobs.catalog_status TO naukri247_api;`.
3. Check as the API login: `SELECT refreshed_at FROM jobs.catalog_status;` returns one row (null until a
   qualifying pass from this writer), and `SELECT catalog_refreshed_at FROM jobs.crawl_runs;` is denied.
4. Only then install the API jar that selects the view. Until 013 is applied, `/api/stats` fails and the
   landing page uses its existing fallback (last cached totals, otherwise a temporary totals-unavailable message).
   The private export also waits for a qualifying timestamp in this view. Live job list and detail reads can operate independently. Rollback of the API does not require dropping 013.

The next uncancelled, unfiltered pass that completes at least 50% of its scheduled boards sets the timestamp.
A board completes with an untruncated success or a 304. All scheduled boards count toward the total.
Below-threshold passes leave the previous time in place, and housekeeping preserves the latest qualifying
row beyond 14 days. Coverage and the outage export keep using this timestamp. The Worker uses a
new totals cache key so entries written before 013 cannot supply a listing date as crawl freshness.

## 4c. Homepage catalog activity (02d-c): migration 028, then the API, then the Worker

Do this only after the crawl that is running now has exited. Do not restart that crawl, and do not
apply 028, the API or the Worker while it is still writing.

Migration `028_catalog_activity` is a crawler startup dependency. `naukri247 crawl` migrates before
housekeeping and before it publishes the employer roster or writes a board. Housekeeping deletes
expired rows from `jobs.catalog_leases`. `EnsureBoard` writes `jobs.companies.catalog_changed_at`.
A missing lease table is only tolerated later, when a catalog lease fails to start and the crawl
logs `catalog lease not started`. That log does not cover a missing company column: the board write
fails. Do not start this crawler until migrate has applied 028.

The migration adds nullable `jobs.companies.catalog_changed_at` (default `now()` for new rows only;
existing rows stay null), nullable `jobs.job_closures.catalog_at`, nullable
`jobs.coverage_roster.changed_at`, `jobs.catalog_leases`, and the two-column view
`jobs.catalog_activity` (`live_until`, `activity_at`). It grants `naukri247_api` `SELECT` on the view
and nothing on the lease table or the roster. `jobs.catalog_status` is unchanged. Migration 025 stays unused.

1. Crawler login, `naukri247 migrate`, after the active crawl has finished and before the next crawler
   process starts. Expect `migrated schema jobs`.
2. If the API role was missing when 028 ran, as the crawler login run
   `GRANT SELECT ON jobs.catalog_activity TO naukri247_api;`.
3. Check as the API login: `SELECT live_until, activity_at FROM jobs.catalog_activity;` returns one row,
   and `SELECT run_id FROM jobs.catalog_leases;` is denied.
4. Install the API jar that reads the view. Until 028 is applied, that jar still returns counts and
   `updatedAt` and null activity fields. An older Worker ignores the new fields and keeps “Updated X ago”.
5. Release the Worker after the API is healthy. The new Worker with an older API never says
   “Live · scanning employers”. The edge cache key is `home-stats-activity`, so a previous totals entry
   is not reused.

Smoke, still without touching an in-progress crawl: an idle homepage says “Last catalog activity … ago”.
The next scheduled crawl shows “Live · scanning employers” and returns to the activity line after it
finishes. Coverage and the outage export still show the qualifying full-sweep time.

Rollback of the API or Worker does not require dropping 028. Do not drop the view while a new API
is serving. A crawler that skips 028 fails in housekeeping or on the first board write; the
lease-start message does not replace that migrate.

**011 before an API that reads job facts (03f, D-077).** Migration `011_published_job_facts` replaces
`jobs.published_jobs` and appends typed pay, stipend, foreign-pay and suggested-year columns. It does not grant
anything new and does not read or write production by itself. Apply it with the same crawler `migrate` step as
009, while no crawl is running, before installing an API jar that selects those columns. Until 011 is applied,
that jar's job-detail read fails and the site falls back to the saved list; the jobs list and the signed-out
preview do not select the new columns. 03f does not run this migration on Azure. 010 remains reserved for Keka/Zoho.

## 5. Install API, check health, then enable the tunnel

Copy artifact files to `/opt/naukri247/releases/$NAUKRI247_RELEASE_SHA/`, check the jar checksum **on the VM**,
then keep both the current and previous jar. On subsequent releases:

```sh
# On the VM with the audited SHA exported; directory already contains the verified jar artifact.
cd "/opt/naukri247/releases/$NAUKRI247_RELEASE_SHA"
sha256sum --check naukri247-api-0.1.0.jar.sha256
sudo sh -c 'readlink -f /opt/naukri247/current.jar > /opt/naukri247/previous-jar.txt'
sudo ln -sfn "/opt/naukri247/releases/$NAUKRI247_RELEASE_SHA/naukri247-api-0.1.0.jar" /opt/naukri247/next.jar
sudo mv -Tf /opt/naukri247/next.jar /opt/naukri247/current.jar
sudo install -m 644 /opt/naukri247/ops/naukri247-api.service /etc/systemd/system/naukri247-api.service
sudo systemctl daemon-reload
sudo systemctl enable --now naukri247-api
sudo systemctl restart naukri247-api
sudo systemctl is-active naukri247-api
sudo ss -ltnp '( sport = :8788 )'
sudo systemctl show naukri247-api -p MemoryCurrent -p MemoryHigh -p MemoryMax
curl -sS -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8788/api/health
```

The unit pins the production profile, loopback address and **port 8788** on its command line, so missing profile configuration
cannot silently start the service in development mode. Expected: active, **127.0.0.1:8788 only**, memory within unit budget; unauthenticated health **403**. Heap 384 MiB,
metaspace 128 MiB, code cache 64 MiB, direct memory 32 MiB; service high/max 640/720 MiB leaves headroom on 1 GB for
OS/tunnel. These are limits, not a measured capacity claim. Watch pressure/restarts under the later pilot; do not
silently increase the budget or buy a bigger VM.

For keyed health, create a root-only curl config outside the repo containing the `X-Naukri247-Gateway` header;
never put the value in CLI arguments. `curl --config /etc/naukri247/health.curl http://127.0.0.1:8788/api/health`
must return **200**, exactly `{"sha":"AUDITED_SHA","databaseReachable":true}`, no other details and no-store.
Every production `/api` route, including health and unknown routes, requires the gateway. Missing/wrong/duplicate
keys return 403 before account/CSRF/database work. No public health exception exists. Dev/test mode remains
loopback-only and does not require the gateway. An unavailable database returns only the SHA and false, status 503.

On the VM, install cloudflared and create the dedicated locally managed tunnel after the owner's approval. [Cloudflare's systemd instructions](https://developers.cloudflare.com/tunnel/features/locally-managed-tunnels/as-a-service/linux/) require an explicit config path when using sudo:

```sh
cloudflared tunnel login
cloudflared tunnel create naukri247-api
# Move only the generated tunnel credentials JSON to /etc/cloudflared (root 0600).
# Copy ops/cloudflared.yml.example to /etc/cloudflared/config.yml; replace its UUID/credentials path.
sudo cloudflared --config /etc/cloudflared/config.yml tunnel ingress validate
sudo cloudflared --config /etc/cloudflared/config.yml tunnel ingress rule https://api.naukri247.tech/api/health
sudo cloudflared --config /etc/cloudflared/config.yml tunnel ingress rule https://naukri247.tech/
cloudflared tunnel route dns naukri247-api api.naukri247.tech
sudo cloudflared --config /etc/cloudflared/config.yml service install
sudo systemctl enable --now cloudflared
```

Expected: API hostname matches loopback ingress, apex/other hosts match final 404. DNS creates only
`api.naukri247.tech`; keep existing Worker/apex/www and email records intact. Tunnel credentials remain on the VM;
the broader login certificate belongs only in the owner's secure administration location, not the service or repo.
Use the protected curl config against `https://api.naukri247.tech/api/health`: expect 200/same SHA/true. A public
request without it must be 403. Do not open port 8788 or add an apex/wildcard tunnel ingress to fix failures.

### Private outage catalog on the API host (14g)

The publisher is opt-in. It uses the existing API role, Tunnel and VM, with the systemd-managed
`/var/lib/naukri247-outage-catalog` state directory. See the [14g report](reports/14g-fresh-fallback-snapshot.md)
for activation, verification and rollback. The release input described in §1 stays empty. Scheduled
refreshes update only the private VM file.

## 6. Owner-approved manual Worker release (Actions only)

Order remains **database role → API → keyed live health → repository secrets → Worker**. Keep the public preview
serving until these pass. The checked-in manual workflows are `.github/workflows/release-worker.yml` and
`.github/workflows/rollback-worker.yml`; neither runs on push/PR. They use the same non-cancelling production
concurrency group, the fixed account `606d0096e033a770d2bf92ce8e4501b4`, and Worker `naukri247-preview`.

### The approval gate, in plain words

This is a private repository with **one collaborator, the owner (`yashkumarvaibhav`)**. GitHub only offers
"required reviewers" on private repositories with Enterprise, so there is no separate approve button. Instead:
**the owner starting the run by hand is the approval**, and the workflows check that nobody else could have.
Before any secret is touched, release and rollback both refuse unless **all** of these hold:

1. The run was started manually (`workflow_dispatch`) — never by a push, pull request, schedule or another workflow.
2. It runs from `refs/heads/main` of `yashkumarvaibhav/naukri247` — not from a task branch, tag or fork.
3. The account that started it (`github.actor`) **and** the account that triggered this attempt
   (`github.triggering_actor`, which changes on "Re-run") are both `yashkumarvaibhav`.
4. GitHub's collaborators API (`affiliation=all`) shows the owner as the **only** account with push, maintain or
   admin access. Any other writer, a custom role, a malformed answer, 100+ collaborators or **any API error refuses**.
   Read-only collaborators do not block. If you ever add a collaborator with write access, releases stop until you
   remove that access — that is deliberate, because then "the owner started it" would no longer mean "approved".
5. Release only: the latest **exact-SHA** API/web/crawler **push** CI runs are all green, and exactly one unexpired
   sealed `naukri247-worker-release-SHA` artifact exists on that web run (its ID is pinned).

`ops/release_policy.py` runs these checks in a secret-free preflight job and again in the secret-bearing job; the
runner `web/scripts/approved-release.ts` repeats checks 1–3 before reading any secret. The workflow token is
read-only (`contents: read`, `actions: read`; GitHub always adds `metadata: read`, which is what the collaborators
API needs). Ordinary push CI (`web.yml` job `release-gate-probe`) proves on every push that this minimal token can
read the collaborators API and prints whether the gate would pass, so a broken gate shows up before a release.
No GitHub environment, environment protection, paid plan or public visibility is needed or used.

### Owner setup later (not performed by the implementor)

After audit/merge/resource approval, repository **Settings → Secrets and variables → Actions → Repository
secrets → New repository secret**. Create exactly these four, typed directly into that page (never in chat,
command arguments, files or Actions variables):

| Repository secret | Value |
|---|---|
| `NAUKRI247_RELEASE_CLOUDFLARE_API_TOKEN` | Cloudflare API token with the minimum permissions below |
| `NAUKRI247_RELEASE_PUBLIC_ORIGIN` | `https://naukri247.tech` |
| `NAUKRI247_RELEASE_API_ORIGIN` | `https://api.naukri247.tech` |
| `NAUKRI247_RELEASE_GATEWAY_KEY` | the same private gateway key as in `/etc/naukri247/api.env` |

Repository secrets are readable by any workflow on this repository, so a contract test
(`ops/test_release_workflows.py`) fails CI if any workflow other than release/rollback mentions them, and only
the final runner step of each manual workflow maps them. Pull requests from forks never receive them.
Keep the repository's single-writer state: do not add collaborators with write access.

**Cloudflare token minimum permissions** (My Profile → API Tokens → Create Custom Token):

- **Account resources:** include only the account `606d0096e033a770d2bf92ce8e4501b4`.
- **Account → Workers Scripts → Edit** — upload the Worker version, its three secret bindings and deployments
  (rollback needs only this). Restrict to `naukri247-preview` if granular Worker selection is offered.
- **Zone → Workers Routes → Edit** and **Zone → Zone → Read**, with zone resources = **`naukri247.tech` only** —
  the sealed config declares the existing apex/www custom domains, which deploy reconciles.
- Nothing else: no DNS Edit, Account Settings, KV/R2/D1, Access, billing, other zones (never
  `yashkumarvaibhav.me`) or other accounts. No Global API Key. An expiry date is fine; skip client IP filtering
  (Actions runner IPs change). See [Workers permission rules](https://developers.cloudflare.com/workers/authorization/workers/)
  and [Workers granular authorization](https://blog.cloudflare.com/workers-granular-authorization/).
  These are documentation-based minimums; no real-token operation has been tested here.

### Running a release

After the owner has separately approved actual rollout, dispatch from the laptop using only the existing `gh`
CLI (or Actions UI → release-worker → Run workflow → branch **main** → audited SHA). Starting it is the approval:

```sh
export NAUKRI247_RELEASE_SHA=REPLACE_WITH_AUDITED_40_CHARACTER_SHA
gh workflow run release-worker.yml --ref main -f sha="$NAUKRI247_RELEASE_SHA"
gh run list --workflow release-worker.yml --event workflow_dispatch --json databaseId,headSha,status,url
gh run watch RELEASE_RUN_ID --exit-status
# Inspect the preflight output: audited SHA, successful API/web/crawler run IDs and immutable artifact ID.
```

The input SHA is the **candidate**; the workflow's own headSha is the trusted main revision implementing the
runner, which may be newer. Record both. There is no branch-name, fixture, artifact override, build or
deployment-mode input. If the artifact expired, rerun that SHA's ordinary Actions workflows and use the newly
successful artifacts.

The release job then checks out that candidate SHA, restores its artifact (including hidden `.cloudflare`),
and installs its locked CLI with `npm ci --ignore-scripts` **there**. Trusted runner code reruns the owner-only
gate, then verifies the sealed output targets the fixed account/Worker/production mode. It writes only the three
Worker binding values to a 0600 file in RUNNER_TEMP outside both checkouts, and removes it in `finally`.
The Cloudflare token is a process environment value only, never in the binding file, arguments or bundle.

`approved-release.ts` calls the existing snapshot/file-hash/SHA guard and live API health/SHA probe, using the
same API origin/key as the uploaded bindings. Wrong SHA, tampering, redirect, false DB, non-200, timeout or
malformed response refuses before invoking `cf deploy --prebuilt --mode production --secrets-file <file>`.
The argument lists live in `web/scripts/cf-args.ts`; every push's web CI runs the locked CLI's `--help` for
`deploy` and `workers deployments create` (no credentials, empty HOME) and fails if any flag is missing. (That
check found that cf 0.15.0 has no `--no-provision`; it was removed. Nothing is provisionable: the config declares
only three secret bindings.) It never rebuilds or prints credentials/CLI failure bodies. Successful upload must
yield a Worker UUID, which is printed with the candidate SHA. Record it with the jar SHA256 and workflow run URLs.
If upload happened but the UUID is missing, inspect deployments before retrying. Build and test CI use no
provider secrets.

No npm/npx/install/build/upload command runs on the laptop. The older `deploy:preview` script remains the
underlying guard entry point for compatibility, not an alternative operator approval path. Do not bypass the
manual workflow with raw `cf deploy`.

## 7. Live smoke checks and release record (later approved rollout)

- Signed-out `/privacy` → 200, Hong Kong/Resend/Google/deletion contact visible, footer link; signup states acceptance.
  Confirm the privacy mailbox receives an operator test. `/` stays generic; `/jobs`, detail and `/profile` redirect
  to signin without individual job data. Arbitrary cookies never unlock jobs.
- www/workers.dev GET aliases → canonical apex; alias POST → 403 without replay or cookies. Google callback uses
  only the canonical apex. Direct tunnel API missing/wrong key → 403; keyed health → same SHA and true.
- Owner creates a real pilot account through username → credentials → email OTP → optional TOTP → profile prompt.
  Resend email arrives; the owner can skip TOTP and skip profile, then see jobs. Use one explicit Google sign-in
  test, verify username onboarding and linking as applicable. These are **real provider tests**, separate approval.
- Save a small profile; reload, sign out/in, verify exact saved values and unchanged account email/username. Leave
  a dirty editor: cancel retains it; confirm discards it; Save clears warnings; sign-out from another tab clears it.
- Using a second owner-controlled account, verify no first-account profile/session data. Revoke a session and verify
  jobs/profile redirect. No saved draft in local/session storage. Inspect no-store and secure/HttpOnly/Lax cookies.
- Live jobs (D-068): `/jobs` shows "Live jobs from company career sites, newest first", no saved-list notice, Next
  pages through 20 at a time, the Internship / Full-time filter changes the list and cards show the job-type badge;
  a job page shows "About the job" as plain text and the employer Apply link. After the next 3×/day crawl, a newly
  found job appears without a Worker release.
- With owner agreement briefly `sudo systemctl stop naukri247-api`: jobs/detail/profile fail closed, signin shows a
  calm retry message, generic home/privacy stay available. `sudo systemctl start naukri247-api` restores access after
  new validation. Never claim success from a cached job page alone.
- Verify deployed Worker version ID, API SHA, jar SHA256, Flyway V001–V003, loopback bind, memory/restart pressure and
  DB pool. Record results and limitations without emails, cookies, codes, headers or personal screenshots in git.
  Keep deployment approval, source audit, live smoke and the owner's acceptance as separate recorded states.

## 8. Rollback commands and first-release caveat

Roll back Worker traffic first, then API, retaining the newer schema and stable secrets. Use the matching
manual workflow from the laptop's existing `gh` CLI (or Actions UI). It has one input: a version UUID, uses the
same owner-only manual-run gate (§6), and never needs a laptop npm/npx installation. Starting it is the approval:

```sh
gh workflow run rollback-worker.yml --ref main -f version_id=71644a0a-8c91-4663-ac65-3d1c795976fd
gh run list --workflow rollback-worker.yml --event workflow_dispatch --json databaseId,status,url
gh run watch ROLLBACK_RUN_ID --exit-status
```

The approved runner invokes the locked `cf workers deployments create --worker naukri247-preview --strategy
percentage --versions` with that UUID at 100%, the account fixed in code and token only in process environment.
It prints the deployed target version ID. It does not run the new-candidate health/SHA gate, which would defeat
an emergency rollback to the previous API/Worker pair. Invalid UUIDs, a missing token, a non-owner actor, a
non-main/non-manual run or any other writer refuse without a provider call. The provider must accept the version for this Worker; no other Worker/account
or arbitrary command can be passed as input.

That ID is the documented recovered **public-only preview**, not a live re-verification in 04r. Refresh the
previous deployment ID before rollout and substitute it for subsequent releases. This first rollback restores
anonymous access to the public job snapshot and removes account/profile UI; it does not expose account data.
Keep the privacy mailbox operating and supply the notice separately if users have already signed up. If returning
to public browsing is no longer acceptable, stop and choose a reviewed maintenance Worker instead of guessing.

On the VM, subsequent API releases use the preserved jar:

```sh
sudo systemctl stop naukri247-api
sudo sh -c 'test -s /opt/naukri247/previous-jar.txt && test -f "$(cat /opt/naukri247/previous-jar.txt)"'
sudo sh -c 'ln -sfn "$(cat /opt/naukri247/previous-jar.txt)" /opt/naukri247/rollback.jar'
sudo mv -Tf /opt/naukri247/rollback.jar /opt/naukri247/current.jar
sudo systemctl start naukri247-api
sudo systemctl is-active naukri247-api
```

Recheck keyed health for the **previous** SHA and DB true; the next Worker upload stays blocked until API and
candidate SHAs match again. On this first rollout there may be no previous production jar: after restoring the
public Worker, stop the new API, retain the jar/config/database for investigation, and record that there was no
older API to restart. Never pretend the accepted-but-unreleased 04b jar was deployed.

Migrations are forward-only: do not drop columns/tables, delete users, edit applied checksums or restore the whole
database as a routine rollback. V003 adds only `app.profiles`; previous account behavior does not depend on it.
For future releases prove previous-jar compatibility with the newer schema before approval. Azure point-in-time
restore is disaster recovery into a new server, followed by separate reviewed reconciliation/cutover, not rollback.

## Secret custody (names and locations only)

- API database password, pepper, TOTP encryption key, gateway key, Google client secret and Resend sending key:
  `/etc/naukri247/api.env`, root 0600 on the Azure VM; recoverable copies in the owner's secure credential store.
  Database/public origins, user, client ID, from-address and production profile live there too as configuration; the unit pins port 8788.
- Worker gateway/public/API origins: Cloudflare Worker secret bindings, supplied through a protected external
  Actions RUNNER_TEMP JSON file (0600) and removed after release; source is only the three named GitHub repository Actions secrets.
- Cloudflare deployment API token: `NAUKRI247_RELEASE_CLOUDFLARE_API_TOKEN` as a repository Actions secret, mapped only to the final manual-runner step's process environment; never committed or bundled.
- Tunnel credential JSON: `/etc/cloudflared/UUID.json`, root 0600; config there 0600, no token in unit arguments.
  Tunnel login certificate: owner's private admin credential store/location only.
- Database administrator password/service: protected operator VM administration files during provisioning only;
  remove temporary admin files after successful role/ownership checks. No app runtime admin credentials.
- Root-only health curl config: `/etc/naukri247/health.curl`, 0600 (contains only the gateway header for operator
  checks). Do not enable curl verbose output, shell tracing or request-body/header logging.
- CI Postgres and fake-provider credentials: ephemeral synthetic values, never production secrets. Test screenshots
  contain only authored examples and expire with Actions artifacts. Real pilot support evidence stays private.

## Admin authenticator recovery

There is no API to replace a lost authenticator and a lost set of owner backup codes. An operator with the
database administrator role deletes that account's rows in `jobs.admin_backup_codes` and sets
`app.users.totp_secret_enc` and `totp_enabled_at` only through the existing account-recovery procedure.
Do not add a bypass route. Record the operator action outside the product audit table.
