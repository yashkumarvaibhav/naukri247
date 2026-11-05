# Account + manual profile pilot release

Prepared 2026-11-05 for RL-1–RL-8, D-047/D-048. **This is an operator runbook, not deployment approval.**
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
gh run download WEB_RUN_ID -n "naukri247-worker-release-$NAUKRI247_RELEASE_SHA" -D /tmp/naukri247-release/worker
(cd /tmp/naukri247-release/api && sha256sum --check naukri247-api-0.1.0.jar.sha256)
cat /tmp/naukri247-release/api/release-sha.txt
```

Expected: checksum OK; release-sha.txt equals the audited SHA. Worker artifact restores `data/` and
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

The login owns `app`, has CONNECT but no database CREATE/TEMP, superuser, role creation, replication, RLS bypass
or inherited roles. PUBLIC loses CREATE/TEMP on this database and privileges on `public`/`jobs`; existing
explicit crawler grants and schema ownership remain. Inspect any other clients depending on PUBLIC first.
Run the default-privilege revokes as the actual `jobs` object owner too if it differs from the administrator.
The API still cannot use `jobs` even if a future table accidentally gets a table-level PUBLIC grant, because
it has no schema USAGE. Keep the pool at **4** (minimum idle 1), API role connection limit 6.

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
Use `api/.env.example` as the names-only checklist. Set `SPRING_PROFILES_ACTIVE=production`, `SERVER_PORT=8788`,
public origin `https://naukri247.tech`, database user `naukri247_api` and JDBC URL
`jdbc:postgresql://DB_HOST:5432/DB_NAME?sslmode=require`. Fill the private database password, >=32-character random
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

The unit pins the production profile and loopback address on its command line, so missing profile configuration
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

## 6. Worker secrets, then the prebuilt Worker

Order is **database role → API → keyed live health → Worker secrets → Worker**. Keep the prior public preview
serving until these gates pass. In a separately approved Actions release job/runner (never a local laptop build),
restore the audited checkout and Worker artifact to `web/`, use `npm ci` with the lockfile, and stage a protected
JSON file **outside the checkout**, containing exactly the three binding names
`NAUKRI247_PUBLIC_ORIGIN`, `NAUKRI247_API_ORIGIN`, `NAUKRI247_GATEWAY_KEY`. Values are the canonical apex,
`https://api.naukri247.tech` and the same gateway key as the API. Source it from reviewed GitHub environment secrets
or the owner's secure credential store; do not upload it as an artifact. Use a narrowly scoped Cloudflare API token
for the existing Worker in the release process environment, never in the jar or Worker bundle.

```sh
# Future approved release runner only. No new build: restore the Actions artifact's hidden .cloudflare too.
cd web
export NAUKRI247_RELEASE_SHA=REPLACE_WITH_AUDITED_40_CHARACTER_SHA
export NAUKRI247_WORKER_SECRETS_FILE=/ABSOLUTE/PROTECTED/PATH/worker-secrets.json
npm run deploy:preview
```

The existing script name is retained for compatibility; it is now the supported pilot release entry point.
It checks the approved 3,494-job input, sealed SHA and output hashes, then probes the **same API origin and gateway
key** that will be installed as Worker secrets. Non-200, false DB health, different SHA, malformed response,
redirect or timeout refuses upload. It invokes `cf deploy --prebuilt --mode production --no-provision
--secrets-file PATH`, never rebuilds, and prints `Released SHA …; deployed Worker version ID: …`. Record the ID;
if upload succeeds but the version ID is missing, inspect Cloudflare deployments before retrying. No raw `cf deploy`
bypass is supported. No provider credentials are needed to build/test ordinary push CI.

[Cloudflare's prebuilt deployment contract](https://developers.cloudflare.com/cf/projects/#deploy-a-prebuilt-build)
requires the recorded production mode. [Worker rollback documentation](https://developers.cloudflare.com/workers/versions-and-deployments/rollbacks/)
describes restoring an existing version. These commands were checked against official documentation; no deployment
or provider operation was executed in 04r.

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

Roll back Worker traffic first, then API, retaining the newer schema and stable secrets. From an approved
administration runner with Cloudflare credentials (not a laptop build), use the exact recorded previous version:

```sh
npx wrangler rollback 71644a0a-8c91-4663-ac65-3d1c795976fd --name naukri247-preview --yes
```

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
  Database/public origins, user, client ID, from-address and production profile/port live there too as configuration.
- Worker gateway/public/API origins: Cloudflare Worker secret bindings, supplied through a protected external
  release-runner JSON file and removed after release; if automated later, reviewed GitHub environment secrets.
- Cloudflare deployment API token: approved release-runner secret environment only; never committed or bundled.
- Tunnel credential JSON: `/etc/cloudflared/UUID.json`, root 0600; config there 0600, no token in unit arguments.
  Tunnel login certificate: owner's private admin credential store/location only.
- Database administrator password/service: protected operator VM administration files during provisioning only;
  remove temporary admin files after successful role/ownership checks. No app runtime admin credentials.
- Root-only health curl config: `/etc/naukri247/health.curl`, 0600 (contains only the gateway header for operator
  checks). Do not enable curl verbose output, shell tracing or request-body/header logging.
- CI Postgres and fake-provider credentials: ephemeral synthetic values, never production secrets. Test screenshots
  contain only authored examples and expire with Actions artifacts. Real pilot support evidence stays private.
