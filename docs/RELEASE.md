# Account + manual profile pilot release

Prepared 2026-11-05 for RL-1–RL-8, D-047/D-048; updated for audit follow-up 04r-a. **This is an operator runbook, not deployment approval.**
04r changes code and documentation only. The owner and orchestrator perform these steps after independent
audit and explicit approval to create resources, merge and deploy. Q-02's proposed VM still needs that approval.
Sign-up is open; real personal data will be stored in Azure East Asia (Hong Kong) during this pilot (Q-01).
Move to an India region and re-check the privacy/DPDP requirements before broad launch. No legal-compliance
claim is made here. Résumé import, in-app deletion, R2 backups and search/matching are later slices.

## 1. Freeze and obtain one candidate (no provider changes)

Record the audited full 40-character SHA, its three green Actions URLs (api/web/crawler), jar SHA256, approved
snapshot SHA256, and previous Worker version ID in the release record. Use the **same SHA** for API and Worker.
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
SHA and every output-file hash. The compressed `web/release/approved-snapshot.json.gz` contains public job
records only, copied from the accepted 2026-11-04 review snapshot. Actions checks the original digest
`51eac8f6f64776b7fabf84f97bcb762045446860707c49a411257006c16e45c2` and 3,494 jobs before building it.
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
R2 dumps and restore drills remain unimplemented. Do not copy any `app` data to the laptop or Mudit's server.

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

## 6. Owner-approved manual Worker release (Actions only)

Order remains **database role → API → keyed live health → environment secrets → Worker**. Keep the public preview
serving until these pass. The checked-in manual workflows are `.github/workflows/release-worker.yml` and
`.github/workflows/rollback-worker.yml`; neither runs on push/PR. They use the same non-cancelling production
concurrency group, the fixed account `606d0096e033a770d2bf92ce8e4501b4`, and Worker `naukri247-preview`.

**Owner setup later, not performed by the implementor:** after audit/merge/resource approval, repository
Settings → Environments → create **`naukri247-production`**. Set **Required reviewers** to **only
`yashkumarvaibhav`** and disable administrator bypass. Allow the owner to approve a run they initiated (do not
select Prevent self-review if the sole reviewer initiates it). Restrict deployment branches to **main**.
Do not put these production values in repository/organization secrets or Actions variables. Create exactly
these **environment secrets** directly through the protected settings UI, never in chat or command arguments:

- `NAUKRI247_RELEASE_CLOUDFLARE_API_TOKEN`: narrowly scoped token described below.
- `NAUKRI247_RELEASE_PUBLIC_ORIGIN`: `https://naukri247.tech`.
- `NAUKRI247_RELEASE_API_ORIGIN`: `https://api.naukri247.tech`.
- `NAUKRI247_RELEASE_GATEWAY_KEY`: the same private gateway key as `/etc/naukri247/api.env`.

**Plan prerequisite:** [GitHub documents required-reviewer protections for private repositories as plan-restricted](https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments).
This repository is private. Verify that this account/repository can configure that rule before creating the
environment or token. Free/Pro/Team private repositories may lack it; do not buy a plan, make the repo public,
remove approval, or substitute repository secrets automatically. If unavailable, stop for the owner's separate
hosting/approval-plan decision. Preflight fails closed on missing/unreadable/unsupported protection, other
reviewers or administrator bypass, before the environment job can run; the workflows cannot supply a missing
GitHub platform capability. No settings or subscription changes are authorized by 04r-a.

**Cloudflare token minimum for the current build configuration:** use the existing account only, and restrict
the Worker resource to `naukri247-preview` where granular resource selection is offered. Grant **Workers Scripts:
Edit** (the Workers **Editor** equivalent) for script/versions/deployments and secrets. Because the sealed config
also declares the existing apex/www custom domains, the deploy CLI needs **Zone: Workers Routes: Edit** and
**Zone: Zone: Read**, restricted to **naukri247.tech only**, to reconcile/resolve them. Rollback itself needs only
Worker deployment Edit, so the same environment token suffices. No DNS Edit, Account Settings Edit, KV/R2,
Access, billing or other-account permissions. Do not use a Global API Key or a broad all-account token. See
[Workers permission rules](https://developers.cloudflare.com/workers/authorization/workers/) and
[Workers granular authorization](https://blog.cloudflare.com/workers-granular-authorization/).
These minimum permissions are source/documentation-based; no real-token operation has been tested here.

After the owner has separately approved actual rollout, dispatch from the laptop using only the existing `gh`
CLI (or Actions UI → release-worker → Run workflow → main → audited SHA):

```sh
export NAUKRI247_RELEASE_SHA=REPLACE_WITH_AUDITED_40_CHARACTER_SHA
gh workflow run release-worker.yml --ref main -f sha="$NAUKRI247_RELEASE_SHA"
gh run list --workflow release-worker.yml --event workflow_dispatch --json databaseId,headSha,status,url
# Inspect preflight output: audited SHA, successful API/web/crawler run IDs and immutable artifact ID.
# Open the run URL -> Review deployments -> approve naukri247-production as the owner.
gh run watch RELEASE_RUN_ID --exit-status
```

The input SHA is the **candidate**; the workflow's own headSha is the trusted main revision implementing the
runner, which may be newer. Record both. Preflight (`ops/release_policy.py`) requires manual dispatch on main,
verifies the environment rule and the latest exact-SHA API/web/crawler **push** runs are successful, then selects
one unexpired `naukri247-worker-release-SHA` artifact from that web run. It pins its immutable artifact ID and
run ID before approval; there is no branch-name, fixture, artifact override, build or deployment-mode input.
If the artifact expired, rerun that SHA's ordinary Actions workflows and use the newly successful artifacts.

After approval, Actions checks out that candidate SHA, restores its artifact (including hidden `.cloudflare`),
and installs its locked CLI with `npm ci --ignore-scripts` **there**. Trusted runner code rechecks environment
protection, then verifies the sealed output targets the fixed account/Worker/production mode. It writes only
the three Worker binding values to a 0600 file in RUNNER_TEMP outside both checkouts, and removes it in `finally`.
The Cloudflare token is a process environment value only, never in the binding file, arguments or bundle.

`approved-release.ts` calls the existing snapshot/file-hash/SHA guard and live API health/SHA probe, using the
same API origin/key as the uploaded bindings. Wrong SHA, tampering, redirect, false DB, non-200, timeout or
malformed response refuses before invoking `cf deploy --prebuilt --mode production --no-provision --secrets-file`.
It never rebuilds or prints credentials/CLI failure bodies. Successful upload must yield a Worker UUID, which is
printed with the candidate SHA. Record it with the jar SHA256 and workflow run URLs. If upload happened but the
UUID is missing, inspect deployments before retrying. Build and test CI use no environment or provider secrets.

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
- With owner agreement briefly `sudo systemctl stop naukri247-api`: jobs/detail/profile fail closed, signin shows a
  calm retry message, generic home/privacy stay available. `sudo systemctl start naukri247-api` restores access after
  new validation. Never claim success from a cached job page alone.
- Verify deployed Worker version ID, API SHA, jar SHA256, Flyway V001–V003, loopback bind, memory/restart pressure and
  DB pool. Record results and limitations without emails, cookies, codes, headers or personal screenshots in git.
  Keep deployment approval, source audit, live smoke and the owner's acceptance as separate recorded states.

## 8. Rollback commands and first-release caveat

Roll back Worker traffic first, then API, retaining the newer schema and stable secrets. Use the matching
manual workflow from the laptop's existing `gh` CLI (or Actions UI). It has one input: a version UUID, uses the
same owner-approved environment and main-only preflight, and never needs a laptop npm/npx installation:

```sh
gh workflow run rollback-worker.yml --ref main -f version_id=71644a0a-8c91-4663-ac65-3d1c795976fd
gh run list --workflow rollback-worker.yml --event workflow_dispatch --json databaseId,status,url
# Open the run URL -> Review deployments -> approve naukri247-production as the owner.
gh run watch ROLLBACK_RUN_ID --exit-status
```

The approved runner invokes the locked `cf workers deployments create --worker naukri247-preview --strategy
percentage --versions` with that UUID at 100%, the account fixed in code and token only in process environment.
It prints the deployed target version ID. It does not run the new-candidate health/SHA gate, which would defeat
an emergency rollback to the previous API/Worker pair. Invalid UUIDs, missing token or unprotected environments
refuse without a provider call. The provider must accept the version for this Worker; no other Worker/account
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
  Actions RUNNER_TEMP JSON file (0600) and removed after release; source is only the three named GitHub environment secrets.
- Cloudflare deployment API token: `NAUKRI247_RELEASE_CLOUDFLARE_API_TOKEN` in `naukri247-production`, mapped only to the approved step's process environment; never committed or bundled.
- Tunnel credential JSON: `/etc/cloudflared/UUID.json`, root 0600; config there 0600, no token in unit arguments.
  Tunnel login certificate: owner's private admin credential store/location only.
- Database administrator password/service: protected operator VM administration files during provisioning only;
  remove temporary admin files after successful role/ownership checks. No app runtime admin credentials.
- Root-only health curl config: `/etc/naukri247/health.curl`, 0600 (contains only the gateway header for operator
  checks). Do not enable curl verbose output, shell tracing or request-body/header logging.
- CI Postgres and fake-provider credentials: ephemeral synthetic values, never production secrets. Test screenshots
  contain only authored examples and expire with Actions artifacts. Real pilot support evidence stays private.
